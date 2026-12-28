package rpc

import (
	"encoding/json/v2"
	"errors"
	"math/big"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type SimulateV1Suite struct {
	suite.Suite

	RPCURL          string
	ChainID         int
	TokenByteCode   string
	TokenName       string
	TokenSymbol     string
	TokenDecimals   uint8
	TokenSeed       string
	OwnerSeed       string
	SpenderSeed     string
	RecipientSeed   string
	TokenAmount     *big.Int
	OverrideBalance *big.Int
	TransferValue   *big.Int

	client Client

	token     *types.Address
	owner     *types.Address
	spender   *types.Address
	recipient *types.Address
	tokenCode []byte

	balanceSlot  [32]byte
	amountWord   [32]byte
	approveData  string
	transferData string
	ownerOfData  string
	recipOfData  string

	transferTopic string
	approvalTopic string
}

func TestSimulateV1Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)

	suite.Run(t, &SimulateV1Suite{
		RPCURL:          c.RPCURL,
		ChainID:         c.Constant.ChainID,
		TokenByteCode:   testenv.ERC20ByteCodeHex,
		TokenName:       "evmkit simulate token",
		TokenSymbol:     "EVKS",
		TokenDecimals:   18,
		TokenSeed:       "go-evmkit-rpc-simulate-token",
		OwnerSeed:       "go-evmkit-rpc-simulate-owner",
		SpenderSeed:     "go-evmkit-rpc-simulate-spender",
		RecipientSeed:   "go-evmkit-rpc-simulate-recipient",
		TokenAmount:     new(big.Int).Mul(big.NewInt(250), new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)),
		OverrideBalance: new(big.Int).Exp(big.NewInt(10), big.NewInt(24), nil),
		TransferValue:   new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil),
	})
}

func (s *SimulateV1Suite) SetupSuite() {
	s.client = NewClient(s.RPCURL, WithRetry(5, ExponentialBackoff(500*time.Millisecond, 10*time.Second)))

	s.token = types.NewAddressFromBytes(core.Keccak256([]byte(s.TokenSeed)).Bytes())
	s.owner = types.NewAddressFromBytes(core.Keccak256([]byte(s.OwnerSeed)).Bytes())
	s.spender = types.NewAddressFromBytes(core.Keccak256([]byte(s.SpenderSeed)).Bytes())
	s.recipient = types.NewAddressFromBytes(core.Keccak256([]byte(s.RecipientSeed)).Bytes())

	var probe []SimulatedBlock
	probeErr := s.client.Call(s.T().Context(), ETHSimulateV1(uuid.New().String(), NewSimulateRequest(*NewSimulateBlock(*NewCallArgs(s.owner.String(), "", "").WithTo(s.recipient.String()))), BlockTagLatest, &probe))
	if probeErr != nil {
		s.T().Skipf("eth_simulateV1 unavailable on chain %d: %v", s.ChainID, probeErr)
	}

	bytecode, err := encoding.Hex.Decode(s.TokenByteCode)
	s.Require().NoError(err)
	args, err := abi.Pack(abi.NewTypes(abi.String, abi.String, abi.Uint8), s.TokenName, s.TokenSymbol, s.TokenDecimals)
	s.Require().NoError(err)
	var runtime string
	e := ETHCall(uuid.New().String(), NewCallArgs("", "", encoding.Hex.EncodePrefixed(append(bytecode, args...))), BlockTagLatest, nil, &runtime)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.tokenCode, err = encoding.Hex.Decode(runtime)
	s.Require().NoError(err)
	s.Require().NotEmpty(s.tokenCode)

	balanceKey, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256), s.owner, big.NewInt(0))
	s.Require().NoError(err)
	copy(s.balanceSlot[:], core.Keccak256(balanceKey).Bytes())
	s.TokenAmount.FillBytes(s.amountWord[:])

	approveData, err := abi.NewFunction("approve", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Bool)).
		EncodeCall(s.spender, s.TokenAmount)
	s.Require().NoError(err)
	s.approveData = encoding.Hex.EncodePrefixed(approveData)
	transferData, err := abi.NewFunction("transferFrom", abi.NewTypes(abi.Address, abi.Address, abi.Uint256), abi.NewTypes(abi.Bool)).
		EncodeCall(s.owner, s.recipient, s.TokenAmount)
	s.Require().NoError(err)
	s.transferData = encoding.Hex.EncodePrefixed(transferData)
	balanceOf := abi.NewFunction("balanceOf", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	ownerOfData, err := balanceOf.EncodeCall(s.owner)
	s.Require().NoError(err)
	s.ownerOfData = encoding.Hex.EncodePrefixed(ownerOfData)
	recipOfData, err := balanceOf.EncodeCall(s.recipient)
	s.Require().NoError(err)
	s.recipOfData = encoding.Hex.EncodePrefixed(recipOfData)

	s.transferTopic = core.Keccak256([]byte("Transfer(address,address,uint256)")).String()
	s.approvalTopic = core.Keccak256([]byte("Approval(address,address,uint256)")).String()

	s.T().Logf("SetupSuite: chain %d, probe returned %d block(s)", s.ChainID, len(probe))
	s.T().Logf("SetupSuite: token %s (%d runtime bytes)", s.token, len(s.tokenCode))
	s.T().Logf("SetupSuite: owner %s, spender %s, recipient %s", s.owner, s.spender, s.recipient)
	s.T().Logf("SetupSuite: balance slot %x, token amount %s", s.balanceSlot, s.TokenAmount)
}

func (s *SimulateV1Suite) Test01ApproveThenTransferFromRunInOrder() {
	override := NewStateOverride().
		WithCode(s.token, s.tokenCode).
		WithStateDiff(s.token, s.balanceSlot, s.amountWord)
	payload := NewSimulateRequest(*NewSimulateBlock(
		*NewCallArgs(s.owner.String(), "", s.approveData).WithTo(s.token.String()),
		*NewCallArgs(s.spender.String(), "", s.transferData).WithTo(s.token.String()),
		*NewCallArgs("", "", s.recipOfData).WithTo(s.token.String()),
		*NewCallArgs("", "", s.ownerOfData).WithTo(s.token.String()),
	).WithStateOverrides(override))

	var blocks []SimulatedBlock
	s.Require().NoError(s.client.Call(s.T().Context(), ETHSimulateV1(uuid.New().String(), payload, BlockTagLatest, &blocks)))
	s.Require().Len(blocks, 1)
	s.Require().True(blocks[0].Found())
	s.Require().NotNil(blocks[0].Hash)
	s.Require().Len(blocks[0].Calls, 4)

	s.Require().True(blocks[0].Calls[0].Status, "%v", blocks[0].Calls[0].Error)
	s.Require().Nil(blocks[0].Calls[0].Error)
	s.Require().Len(blocks[0].Calls[0].Logs, 1)
	s.Require().True(blocks[0].Calls[0].Logs[0].Address.Equal(s.token))
	s.Require().Equal(s.approvalTopic, blocks[0].Calls[0].Logs[0].Topics[0].String())
	s.Require().Equal(blocks[0].Number, blocks[0].Calls[0].Logs[0].BlockNumber)

	s.Require().True(blocks[0].Calls[1].Status, "%v", blocks[0].Calls[1].Error)
	s.Require().Equal(append(make([]byte, 31), 1), blocks[0].Calls[1].ReturnData)
	s.Require().Len(blocks[0].Calls[1].Logs, 1)
	s.Require().Equal(s.transferTopic, blocks[0].Calls[1].Logs[0].Topics[0].String())
	s.Require().Equal(s.amountWord[:], blocks[0].Calls[1].Logs[0].Data)

	s.Require().Equal(s.amountWord[:], blocks[0].Calls[2].ReturnData)
	s.Require().Equal(make([]byte, 32), blocks[0].Calls[3].ReturnData)
	s.Require().Positive(blocks[0].Calls[0].GasUsed)
	s.Require().Positive(blocks[0].Calls[1].GasUsed)

	s.T().Logf("SimulateV1 chain %d Test01ApproveThenTransferFromRunInOrder Result", s.ChainID)
	s.T().Logf("\tblock %d (%s), parent %s, timestamp %d, baseFee %s, %d tx hashes", blocks[0].Number, blocks[0].Hash, blocks[0].ParentHash, blocks[0].Timestamp, blocks[0].BaseFeePerGas, len(blocks[0].TxHashes))
	s.T().Logf("\toverride: code %d bytes on %s, balance[%x] = %s", len(s.tokenCode), s.token, s.balanceSlot, s.TokenAmount)
	s.T().Logf("\tapprove(%s, %s) from owner: gasUsed %d", s.spender, s.TokenAmount, blocks[0].Calls[0].GasUsed)
	s.T().Logf("\ttransferFrom(owner, %s, %s) from spender: gasUsed %d, returnData %x", s.recipient, s.TokenAmount, blocks[0].Calls[1].GasUsed, blocks[0].Calls[1].ReturnData)
	s.T().Logf("\tbalanceOf(recipient): %x", blocks[0].Calls[2].ReturnData)
	s.T().Logf("\tbalanceOf(owner): %x", blocks[0].Calls[3].ReturnData)
}

func (s *SimulateV1Suite) Test02RevertedCallReportsErrorAndLaterCallsRun() {
	override := NewStateOverride().
		WithCode(s.token, s.tokenCode).
		WithStateDiff(s.token, s.balanceSlot, s.amountWord)
	payload := NewSimulateRequest(*NewSimulateBlock(
		*NewCallArgs(s.spender.String(), "", s.transferData).WithTo(s.token.String()),
		*NewCallArgs("", "", s.ownerOfData).WithTo(s.token.String()),
	).WithStateOverrides(override))

	var blocks []SimulatedBlock
	s.Require().NoError(s.client.Call(s.T().Context(), ETHSimulateV1(uuid.New().String(), payload, BlockTagLatest, &blocks)))
	s.Require().Len(blocks, 1)
	s.Require().Len(blocks[0].Calls, 2)

	s.Require().False(blocks[0].Calls[0].Status)
	s.Require().NotNil(blocks[0].Calls[0].Error)
	s.Require().NotEmpty(blocks[0].Calls[0].Error.Message)
	s.Require().True(blocks[0].Calls[0].Error.Reverted(), "%v", blocks[0].Calls[0].Error)
	insufficientAllowance := abi.NewError("ERC20InsufficientAllowance", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256)).Selector()
	revertData := encoding.Hex.EncodePrefixed(blocks[0].Calls[0].ReturnData)
	if len(blocks[0].Calls[0].Error.Data) > 0 {
		s.Require().NoError(json.Unmarshal(blocks[0].Calls[0].Error.Data, &revertData))
	}
	s.Require().True(strings.HasPrefix(strings.ToLower(revertData), encoding.Hex.EncodePrefixed(insufficientAllowance[:])), revertData)

	s.Require().True(blocks[0].Calls[1].Status)
	s.Require().Equal(s.amountWord[:], blocks[0].Calls[1].ReturnData)

	s.T().Logf("SimulateV1 chain %d Test02RevertedCallReportsErrorAndLaterCallsRun Result", s.ChainID)
	s.T().Logf("\ttransferFrom without approve: status %v, gasUsed %d", blocks[0].Calls[0].Status, blocks[0].Calls[0].GasUsed)
	s.T().Logf("\terror: %v", blocks[0].Calls[0].Error)
	s.T().Logf("\tbalanceOf(owner) after the revert: %x", blocks[0].Calls[1].ReturnData)
}

func (s *SimulateV1Suite) Test03TraceTransfersAddsNativeTransferLog() {
	override := NewStateOverride().WithBalance(s.owner, s.OverrideBalance)
	value, err := encoding.Hex.EncodeBig(s.TransferValue)
	s.Require().NoError(err)
	call := NewCallArgs(s.owner.String(), value, "").WithTo(s.recipient.String())

	var traced, plain []SimulatedBlock
	s.Require().NoError(s.client.Batch(s.T().Context(), Elements{
		ETHSimulateV1(uuid.New().String(), NewSimulateRequest(*NewSimulateBlock(*call).WithStateOverrides(override)).WithTraceTransfers(), BlockTagLatest, &traced),
		ETHSimulateV1(uuid.New().String(), NewSimulateRequest(*NewSimulateBlock(*call).WithStateOverrides(override)), BlockTagLatest, &plain),
	}))

	s.Require().Len(traced, 1)
	s.Require().Len(traced[0].Calls, 1)
	s.Require().True(traced[0].Calls[0].Status, "%v", traced[0].Calls[0].Error)
	s.Require().Len(traced[0].Calls[0].Logs, 1)
	s.Require().Len(traced[0].Calls[0].Logs[0].Topics, 3)
	s.Require().Equal(s.transferTopic, traced[0].Calls[0].Logs[0].Topics[0].String())
	s.Require().True(types.NewHashFromBytes(s.owner.Bytes()).Equal(traced[0].Calls[0].Logs[0].Topics[1].Copy()))
	s.Require().True(types.NewHashFromBytes(s.recipient.Bytes()).Equal(traced[0].Calls[0].Logs[0].Topics[2].Copy()))
	var valueWord [32]byte
	s.TransferValue.FillBytes(valueWord[:])
	s.Require().Equal(valueWord[:], traced[0].Calls[0].Logs[0].Data)

	s.Require().Len(plain, 1)
	s.Require().Len(plain[0].Calls, 1)
	s.Require().True(plain[0].Calls[0].Status, "%v", plain[0].Calls[0].Error)
	s.Require().Empty(plain[0].Calls[0].Logs)

	s.T().Logf("SimulateV1 chain %d Test03TraceTransfersAddsNativeTransferLog Result", s.ChainID)
	s.T().Logf("\toverride: balance %s on %s", s.OverrideBalance, s.owner)
	s.T().Logf("\tsend %s wei to %s", s.TransferValue, s.recipient)
	s.T().Logf("\ttraceTransfers=true log: address %s, topics %v, data %x", traced[0].Calls[0].Logs[0].Address, traced[0].Calls[0].Logs[0].Topics, traced[0].Calls[0].Logs[0].Data)
	s.T().Logf("\ttraceTransfers=false logs: %d", len(plain[0].Calls[0].Logs))
}

func (s *SimulateV1Suite) Test04StateCarriesAcrossBlockStateCalls() {
	override := NewStateOverride().
		WithCode(s.token, s.tokenCode).
		WithStateDiff(s.token, s.balanceSlot, s.amountWord)
	payload := NewSimulateRequest(
		*NewSimulateBlock(*NewCallArgs(s.owner.String(), "", s.approveData).WithTo(s.token.String())).WithStateOverrides(override),
		*NewSimulateBlock(*NewCallArgs(s.spender.String(), "", s.transferData).WithTo(s.token.String())),
	)

	var blocks []SimulatedBlock
	s.Require().NoError(s.client.Call(s.T().Context(), ETHSimulateV1(uuid.New().String(), payload, BlockTagLatest, &blocks)))
	s.Require().Len(blocks, 2)
	s.Require().Equal(blocks[0].Number+1, blocks[1].Number)
	s.Require().True(blocks[1].ParentHash.Equal(blocks[0].Hash))

	s.Require().Len(blocks[0].Calls, 1)
	s.Require().True(blocks[0].Calls[0].Status, "%v", blocks[0].Calls[0].Error)
	s.Require().Len(blocks[1].Calls, 1)
	s.Require().True(blocks[1].Calls[0].Status, "%v", blocks[1].Calls[0].Error)
	s.Require().Equal(append(make([]byte, 31), 1), blocks[1].Calls[0].ReturnData)

	s.T().Logf("SimulateV1 chain %d Test04StateCarriesAcrossBlockStateCalls Result", s.ChainID)
	s.T().Logf("\tblock %d (%s): approve status %v, gasUsed %d", blocks[0].Number, blocks[0].Hash, blocks[0].Calls[0].Status, blocks[0].Calls[0].GasUsed)
	s.T().Logf("\tblock %d (parent %s): transferFrom status %v, gasUsed %d, returnData %x", blocks[1].Number, blocks[1].ParentHash, blocks[1].Calls[0].Status, blocks[1].Calls[0].GasUsed, blocks[1].Calls[0].ReturnData)
}

func (s *SimulateV1Suite) Test05BlockOverridesSetHeaderFields() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.T().Context(), ETHGetBlockByNumber(uuid.New().String(), BlockTagLatest, false, &latest)))
	number := latest.Number + 1
	timestamp := latest.Timestamp + 3600
	gasLimit := uint64(25_000_000)
	recipient := types.NewAddressFromBytes(core.Keccak256([]byte("rpc simulate fee recipient")).Bytes()[12:])
	baseFee := big.NewInt(0)
	payload := NewSimulateRequest(*NewSimulateBlock(*NewCallArgs(s.owner.String(), "", "").WithTo(s.recipient.String())).
		WithBlockOverrides(NewBlockOverrides().WithNumber(number).WithTime(timestamp).WithGasLimit(gasLimit).WithFeeRecipient(recipient).WithBaseFeePerGas(baseFee)))

	var blocks []SimulatedBlock
	s.Require().NoError(s.client.Call(s.T().Context(), ETHSimulateV1(uuid.New().String(), payload, encoding.Hex.EncodeUint64(latest.Number), &blocks)))
	s.Require().Len(blocks, 1)
	s.Require().Equal(number, blocks[0].Number)
	s.Require().True(blocks[0].ParentHash.Equal(latest.Hash))
	s.Require().Equal(timestamp, blocks[0].Timestamp)
	s.Require().Equal(gasLimit, blocks[0].GasLimit)
	s.Require().True(blocks[0].Miner.Equal(recipient), "miner %s", blocks[0].Miner)
	s.Require().Zero(baseFee.Cmp(blocks[0].BaseFeePerGas), "baseFee %s", blocks[0].BaseFeePerGas)
	s.Require().Len(blocks[0].Calls, 1)
	s.Require().True(blocks[0].Calls[0].Status, "%v", blocks[0].Calls[0].Error)

	s.T().Logf("SimulateV1 chain %d Test05BlockOverridesSetHeaderFields Result", s.ChainID)
	s.T().Logf("\tlatest %d at %d -> simulated %d at %d", latest.Number, latest.Timestamp, blocks[0].Number, blocks[0].Timestamp)
	s.T().Logf("\tgasLimit %d, miner %s, baseFee %s", blocks[0].GasLimit, blocks[0].Miner, blocks[0].BaseFeePerGas)
}

func (s *SimulateV1Suite) Test06CanonicalBlockRefPinsTheParent() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.T().Context(), ETHGetBlockByNumber(uuid.New().String(), BlockTagLatest, false, &latest)))
	payload := NewSimulateRequest(*NewSimulateBlock(*NewCallArgs(s.owner.String(), "", "").WithTo(s.recipient.String())))

	var blocks []SimulatedBlock
	s.Require().NoError(s.client.Call(s.T().Context(), ETHSimulateV1(uuid.New().String(), payload, NewCanonicalBlockRef(latest.Hash.String()), &blocks)))
	s.Require().Len(blocks, 1)
	s.Require().Equal(latest.Number+1, blocks[0].Number)
	s.Require().True(blocks[0].ParentHash.Equal(latest.Hash))

	var unknown []SimulatedBlock
	err := s.client.Call(s.T().Context(), ETHSimulateV1(uuid.New().String(), payload, NewCanonicalBlockRef("0x"+strings.Repeat("ab", 32)), &unknown))
	_, isResponse := errors.AsType[*ResponseError](err)
	s.Require().True(isResponse, "unknown canonical hash: %v", err)

	s.T().Logf("SimulateV1 chain %d Test06CanonicalBlockRefPinsTheParent Result", s.ChainID)
	s.T().Logf("\tparent %d (%s) as {blockHash, requireCanonical: true} -> simulated %d", latest.Number, latest.Hash, blocks[0].Number)
	s.T().Logf("\tunknown hash: %v", err)
}
