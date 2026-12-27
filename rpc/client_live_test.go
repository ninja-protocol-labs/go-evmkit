package rpc

import (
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

type ClientSuite struct {
	suite.Suite

	RPCURL             string
	ChainID            int
	MulticallHex       string
	Permit2Hex         string
	FixtureDepth       uint64
	FixtureSearchLimit uint64
	FeeHistoryBlocks   uint64
	OverrideSeed       string
	OverrideBalance    *big.Int
	TransferValue      *big.Int
	TokenByteCode      string
	TokenName          string
	TokenSymbol        string
	TokenDecimals      uint8
	TokenSeed          string
	OwnerSeed          string
	SpenderSeed        string
	RecipientSeed      string
	TokenAmount        *big.Int

	client Client
	funded *types.Address

	token            *types.Address
	owner            *types.Address
	spender          *types.Address
	recipient        *types.Address
	tokenCode        []byte
	balanceSlot      [32]byte
	allowanceSlot    [32]byte
	amountWord       [32]byte
	approveData      string
	allowanceData    string
	transferFromData string

	blockNumber string
	blockHash   string
	txCount     int
	txHash      string
	txFrom      string
	userFrom    string
}

func TestClientSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)

	suite.Run(t, &ClientSuite{
		RPCURL:             c.RPCURL,
		ChainID:            c.Constant.ChainID,
		MulticallHex:       c.Addresses.Standard.Multicall,
		Permit2Hex:         c.Addresses.Standard.Permit2,
		FixtureDepth:       5,
		FixtureSearchLimit: 200,
		FeeHistoryBlocks:   4,
		OverrideSeed:       "go-evmkit-rpc-client-override",
		OverrideBalance:    new(big.Int).Add(new(big.Int).Exp(big.NewInt(10), big.NewInt(24), nil), big.NewInt(7)),
		TransferValue:      new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil),
		TokenByteCode:      testenv.ERC20ByteCodeHex,
		TokenName:          "evmkit override token",
		TokenSymbol:        "EVKO",
		TokenDecimals:      18,
		TokenSeed:          "go-evmkit-rpc-client-token",
		OwnerSeed:          "go-evmkit-rpc-client-owner",
		SpenderSeed:        "go-evmkit-rpc-client-spender",
		RecipientSeed:      "go-evmkit-rpc-client-recipient",
		TokenAmount:        new(big.Int).Mul(big.NewInt(250), new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)),
	})
}

func (s *ClientSuite) SetupSuite() {
	s.client = NewClient(s.RPCURL, WithRetry(5, ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.funded = types.NewAddressFromBytes(core.Keccak256([]byte(s.OverrideSeed)).Bytes())

	var head string
	e := ETHBlockNumber(uuid.New().String(), &head)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	headNumber, err := encoding.Hex.DecodeUint64(head)
	s.Require().NoError(err)
	s.Require().Greater(headNumber, s.FixtureDepth+s.FixtureSearchLimit)

	for number := headNumber - s.FixtureDepth; number > headNumber-s.FixtureDepth-s.FixtureSearchLimit; number-- {
		var block core.Block
		tag := encoding.Hex.EncodeUint64(number)
		e = ETHGetBlockByNumber(uuid.New().String(), tag, true, &block)
		s.Require().NoError(s.client.Call(s.T().Context(), e))
		s.Require().True(block.Found(), "block %s not found", tag)
		s.Require().Len(block.Transactions, len(block.TxHashes), "block %s returned transaction hashes for fullTx=true", tag)
		user := -1
		for i := range block.Transactions {
			if block.Transactions[i].Type <= 4 {
				user = i
				break
			}
		}
		if user < 0 {
			continue
		}
		s.blockNumber = tag
		s.blockHash = block.Hash.String()
		s.txCount = len(block.Transactions)
		s.txHash = block.TxHashes[0].String()
		s.txFrom = block.Transactions[0].From.String()
		s.userFrom = block.Transactions[user].From.String()
		break
	}
	s.Require().NotEmpty(s.txHash, "no block with transactions in the last %d blocks", s.FixtureSearchLimit)

	s.token = types.NewAddressFromBytes(core.Keccak256([]byte(s.TokenSeed)).Bytes())
	s.owner = types.NewAddressFromBytes(core.Keccak256([]byte(s.OwnerSeed)).Bytes())
	s.spender = types.NewAddressFromBytes(core.Keccak256([]byte(s.SpenderSeed)).Bytes())
	s.recipient = types.NewAddressFromBytes(core.Keccak256([]byte(s.RecipientSeed)).Bytes())

	bytecode, err := encoding.Hex.Decode(s.TokenByteCode)
	s.Require().NoError(err)
	args, err := abi.Pack(abi.NewTypes(abi.String, abi.String, abi.Uint8), s.TokenName, s.TokenSymbol, s.TokenDecimals)
	s.Require().NoError(err)
	var runtime string
	params := NewCallArgs("", "", encoding.Hex.EncodePrefixed(append(bytecode, args...)))
	e = ETHCall(uuid.New().String(), params, BlockTagLatest, nil, &runtime)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.tokenCode, err = encoding.Hex.Decode(runtime)
	s.Require().NoError(err)
	s.Require().NotEmpty(s.tokenCode)

	balanceKey, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256), s.owner, big.NewInt(0))
	s.Require().NoError(err)
	copy(s.balanceSlot[:], core.Keccak256(balanceKey).Bytes())
	ownerKey, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256), s.owner, big.NewInt(1))
	s.Require().NoError(err)
	allowanceKey, err := abi.Pack(
		abi.NewTypes(abi.Address, abi.Uint256),
		s.spender,
		new(big.Int).SetBytes(core.Keccak256(ownerKey).Bytes()),
	)
	s.Require().NoError(err)
	copy(s.allowanceSlot[:], core.Keccak256(allowanceKey).Bytes())
	s.TokenAmount.FillBytes(s.amountWord[:])

	approveData, err := abi.NewFunction("approve", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Bool)).
		EncodeCall(s.spender, s.TokenAmount)
	s.Require().NoError(err)
	s.approveData = encoding.Hex.EncodePrefixed(approveData)
	allowanceData, err := abi.NewFunction("allowance", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Uint256)).
		EncodeCall(s.owner, s.spender)
	s.Require().NoError(err)
	s.allowanceData = encoding.Hex.EncodePrefixed(allowanceData)
	transferFromData, err := abi.NewFunction(
		"transferFrom",
		abi.NewTypes(abi.Address, abi.Address, abi.Uint256),
		abi.NewTypes(abi.Bool),
	).EncodeCall(s.owner, s.recipient, s.TokenAmount)
	s.Require().NoError(err)
	s.transferFromData = encoding.Hex.EncodePrefixed(transferFromData)
	s.T().Logf("SetupSuite: chain %d head %s", s.ChainID, head)
	s.T().Logf("SetupSuite: fixture block %s (%s) with %d txs", s.blockNumber, s.blockHash, s.txCount)
	s.T().Logf("SetupSuite: fixture tx %s from %s, user tx sender %s", s.txHash, s.txFrom, s.userFrom)
	s.T().Logf("SetupSuite: Multicall %s, Permit2 %s", s.MulticallHex, s.Permit2Hex)
	s.T().Logf("SetupSuite: funded %s, override balance %s", s.funded, s.OverrideBalance)
	s.T().Logf("SetupSuite: token %s (%d runtime bytes)", s.token, len(s.tokenCode))
	s.T().Logf("SetupSuite: owner %s, spender %s, recipient %s", s.owner, s.spender, s.recipient)
	s.T().Logf("SetupSuite: balance slot %x", s.balanceSlot)
	s.T().Logf("SetupSuite: allowance slot %x", s.allowanceSlot)
	s.T().Logf("SetupSuite: token amount %s", s.TokenAmount)
}

func (s *ClientSuite) Test01ChainIDMatchesConfig() {
	var result string
	e := ETHChainID(uuid.New().String(), &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.Require().Equal(encoding.Hex.EncodeUint64(uint64(s.ChainID)), result)
	s.T().Logf("Client chain %d Test01ChainIDMatchesConfig Result", s.ChainID)
	s.T().Logf("\teth_chainId: %s (config %d)", result, s.ChainID)
}

func (s *ClientSuite) Test02BlockNumberIsAtOrAboveFixture() {
	var result string
	e := ETHBlockNumber(uuid.New().String(), &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	head, err := encoding.Hex.DecodeUint64(result)
	s.Require().NoError(err)
	fixture, err := encoding.Hex.DecodeUint64(s.blockNumber)
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(head, fixture)
	s.T().Logf("Client chain %d Test02BlockNumberIsAtOrAboveFixture Result", s.ChainID)
	s.T().Logf("\teth_blockNumber: %s (%d), fixture %s (%d)", result, head, s.blockNumber, fixture)
}

func (s *ClientSuite) Test03GasPriceIsQuantity() {
	var result string
	e := ETHGasPrice(uuid.New().String(), &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	gasPrice, err := encoding.Hex.DecodeUint64(result)
	s.Require().NoError(err, result)
	s.T().Logf("Client chain %d Test03GasPriceIsQuantity Result", s.ChainID)
	s.T().Logf("\teth_gasPrice: %s (%d wei)", result, gasPrice)
}

func (s *ClientSuite) Test04MaxPriorityFeePerGasIsQuantity() {
	var result string
	e := ETHMaxPriorityFeePerGas(uuid.New().String(), &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	tip, err := encoding.Hex.DecodeUint64(result)
	s.Require().NoError(err, result)
	s.T().Logf("Client chain %d Test04MaxPriorityFeePerGasIsQuantity Result", s.ChainID)
	s.T().Logf("\teth_maxPriorityFeePerGas: %s (%d wei)", result, tip)
}

func (s *ClientSuite) Test05FeeHistoryCoversRequestedBlocks() {
	var result FeeHistory
	blockCount := encoding.Hex.EncodeUint64(s.FeeHistoryBlocks)
	e := ETHFeeHistory(uuid.New().String(), blockCount, BlockTagLatest, []float64{25, 50, 75}, &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.Require().Len(result.GasUsedRatio, int(s.FeeHistoryBlocks))
	s.Require().Len(result.BaseFeePerGas, int(s.FeeHistoryBlocks)+1)
	s.Require().NotNil(result.NextBaseFee())
	s.Require().Len(result.Reward, int(s.FeeHistoryBlocks))
	for i := range result.Reward {
		s.Require().Len(result.Reward[i], 3, i)
		s.Require().LessOrEqual(result.Reward[i][0].Cmp(result.Reward[i][1]), 0, i)
		s.Require().LessOrEqual(result.Reward[i][1].Cmp(result.Reward[i][2]), 0, i)
	}
	var head string
	s.Require().NoError(s.client.Call(s.T().Context(), ETHBlockNumber(uuid.New().String(), &head)))
	headNumber, err := encoding.Hex.DecodeUint64(head)
	s.Require().NoError(err)
	s.Require().LessOrEqual(result.OldestBlock+s.FeeHistoryBlocks-1, headNumber)
	s.T().Logf("Client chain %d Test05FeeHistoryCoversRequestedBlocks Result", s.ChainID)
	s.T().Logf("\toldestBlock %d, next base fee %s", result.OldestBlock, result.NextBaseFee())
	s.T().Logf("\tbaseFeePerGas: %v", result.BaseFeePerGas)
	s.T().Logf("\tgasUsedRatio: %v", result.GasUsedRatio)
	s.T().Logf("\tbaseFeePerBlobGas: %v, blobGasUsedRatio: %v", result.BaseFeePerBlobGas, result.BlobGasUsedRatio)
	s.T().Logf("\treward [25 50 75]: %v", result.Reward)
}

func (s *ClientSuite) Test06BalanceOfFixtureSenderIsQuantity() {
	var result string
	e := ETHGetBalance(uuid.New().String(), s.txFrom, BlockTagLatest, &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.Require().True(strings.HasPrefix(result, "0x"), result)
	s.T().Logf("Client chain %d Test06BalanceOfFixtureSenderIsQuantity Result", s.ChainID)
	s.T().Logf("\teth_getBalance(%s): %s", s.txFrom, result)
}

func (s *ClientSuite) Test07CodeOfMulticallIsDeployed() {
	var result string
	e := ETHGetCode(uuid.New().String(), s.MulticallHex, BlockTagLatest, &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.Require().Greater(len(result), 2)
	s.T().Logf("Client chain %d Test07CodeOfMulticallIsDeployed Result", s.ChainID)
	s.T().Logf("\teth_getCode(%s): %d bytes", s.MulticallHex, (len(result)-2)/2)
}

func (s *ClientSuite) Test08TransactionCountOfFixtureSenderIsQuantity() {
	var result string
	e := ETHGetTransactionCount(uuid.New().String(), s.txFrom, BlockTagLatest, &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	nonce, err := encoding.Hex.DecodeUint64(result)
	s.Require().NoError(err, result)
	s.T().Logf("Client chain %d Test08TransactionCountOfFixtureSenderIsQuantity Result", s.ChainID)
	s.T().Logf("\teth_getTransactionCount(%s): %s (%d)", s.txFrom, result, nonce)
}

func (s *ClientSuite) Test09StorageAtReturnsWord() {
	var result string
	e := ETHGetStorageAt(uuid.New().String(), s.Permit2Hex, "0x0", BlockTagLatest, &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.Require().Len(result, 66)
	s.T().Logf("Client chain %d Test09StorageAtReturnsWord Result", s.ChainID)
	s.T().Logf("\teth_getStorageAt(%s, 0x0): %s", s.Permit2Hex, result)
}

func (s *ClientSuite) Test10CallMulticallGetChainID() {
	var result string
	params := NewCallArgs("", "", "0x3408e470").WithTo(s.MulticallHex)
	e := ETHCall(uuid.New().String(), params, BlockTagLatest, nil, &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.Require().Len(result, 66)
	chainID, err := encoding.Hex.DecodeUint64(result)
	s.Require().NoError(err)
	s.Require().Equal(uint64(s.ChainID), chainID)
	s.T().Logf("Client chain %d Test10CallMulticallGetChainID Result", s.ChainID)
	s.T().Logf("\tgetChainId() on %s: %s (%d)", s.MulticallHex, result, chainID)
}

func (s *ClientSuite) Test11CallWithStateOverrideSeesOverriddenBalance() {
	data, err := abi.NewFunction("getEthBalance", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256)).EncodeCall(s.funded)
	s.Require().NoError(err)
	params := NewCallArgs("", "", encoding.Hex.EncodePrefixed(data)).WithTo(s.MulticallHex)

	var plain string
	e := ETHCall(uuid.New().String(), params, BlockTagLatest, nil, &plain)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.Require().Equal("0x"+strings.Repeat("00", 32), plain)

	var overridden string
	override := NewStateOverride().WithBalance(s.funded, s.OverrideBalance)
	e = ETHCall(uuid.New().String(), params, BlockTagLatest, override, &overridden)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	out, err := encoding.Hex.Decode(overridden)
	s.Require().NoError(err)
	s.Require().Len(out, 32)
	s.Require().Zero(s.OverrideBalance.Cmp(new(big.Int).SetBytes(out)))
	s.T().Logf("Client chain %d Test11CallWithStateOverrideSeesOverriddenBalance Result", s.ChainID)
	overrideJSON, err := override.MarshalJSON()
	s.Require().NoError(err)
	s.T().Logf("\tgetEthBalance(%s) without override: %s", s.funded, plain)
	s.T().Logf("\toverride: %s", overrideJSON)
	s.T().Logf("\tgetEthBalance(%s) with override: %s (%s)", s.funded, overridden, new(big.Int).SetBytes(out))
}

func (s *ClientSuite) Test12EstimateGasForSelfTransfer() {
	var result string
	params := NewCallArgs(s.userFrom, "0x0", "").WithTo(s.userFrom)
	e := ETHEstimateGas(uuid.New().String(), params, BlockTagLatest, nil, &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	gas, err := encoding.Hex.DecodeUint64(result)
	s.Require().NoError(err)
	s.Require().Positive(gas)
	s.T().Logf("Client chain %d Test12EstimateGasForSelfTransfer Result", s.ChainID)
	s.T().Logf("\teth_estimateGas(%s -> self, 0 wei): %s (%d gas)", s.userFrom, result, gas)
}

func (s *ClientSuite) Test13EstimateGasWithStateOverrideFundsSender() {
	value, err := encoding.Hex.EncodeBig(s.TransferValue)
	s.Require().NoError(err)
	params := NewCallArgs(s.funded.String(), value, "").WithTo(s.userFrom)

	var unfunded string
	e := ETHEstimateGas(uuid.New().String(), params, BlockTagLatest, nil, &unfunded)
	unfundedErr := s.client.Call(s.T().Context(), e)
	s.Require().Error(unfundedErr)

	var funded string
	override := NewStateOverride().WithBalance(s.funded, s.OverrideBalance)
	e = ETHEstimateGas(uuid.New().String(), params, BlockTagLatest, override, &funded)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	gas, err := encoding.Hex.DecodeUint64(funded)
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(gas, uint64(21_000))
	s.T().Logf("Client chain %d Test13EstimateGasWithStateOverrideFundsSender Result", s.ChainID)
	overrideJSON, err := override.MarshalJSON()
	s.Require().NoError(err)
	s.T().Logf("\ttransfer: %s -> %s, %s wei", s.funded, s.userFrom, s.TransferValue)
	s.T().Logf("\twithout override: %v", unfundedErr)
	s.T().Logf("\toverride: %s", overrideJSON)
	s.T().Logf("\twith override: %s (%d gas)", funded, gas)
}

func (s *ClientSuite) Test14ApproveAndTransferFromCallWithStateOverride() {
	approveParams := NewCallArgs(s.owner.String(), "", s.approveData).WithTo(s.token.String())
	var approved string
	override := NewStateOverride().WithCode(s.token, s.tokenCode)
	e := ETHCall(uuid.New().String(), approveParams, BlockTagLatest, override, &approved)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.Require().Equal("0x"+strings.Repeat("00", 31)+"01", approved)

	allowanceParams := NewCallArgs("", "", s.allowanceData).WithTo(s.token.String())
	var allowance string
	override = NewStateOverride().
		WithCode(s.token, s.tokenCode).
		WithStateDiff(s.token, s.allowanceSlot, s.amountWord)
	e = ETHCall(uuid.New().String(), allowanceParams, BlockTagLatest, override, &allowance)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.Require().Equal(encoding.Hex.EncodePrefixed(s.amountWord[:]), allowance)

	transferFromParams := NewCallArgs(s.spender.String(), "", s.transferFromData).WithTo(s.token.String())
	var unapproved string
	override = NewStateOverride().
		WithCode(s.token, s.tokenCode).
		WithStateDiff(s.token, s.balanceSlot, s.amountWord)
	e = ETHCall(uuid.New().String(), transferFromParams, BlockTagLatest, override, &unapproved)
	unapprovedErr := s.client.Call(s.T().Context(), e)
	s.Require().Error(unapprovedErr)

	var transferred string
	override = NewStateOverride().
		WithCode(s.token, s.tokenCode).
		WithStateDiff(s.token, s.balanceSlot, s.amountWord).
		WithStateDiff(s.token, s.allowanceSlot, s.amountWord)
	e = ETHCall(uuid.New().String(), transferFromParams, BlockTagLatest, override, &transferred)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.Require().Equal("0x"+strings.Repeat("00", 31)+"01", transferred)
	s.T().Logf("Client chain %d Test14ApproveAndTransferFromCallWithStateOverride Result", s.ChainID)
	s.T().Logf("\ttoken %s (injected runtime)", s.token)
	s.T().Logf("\towner %s, spender %s, recipient %s", s.owner, s.spender, s.recipient)
	s.T().Logf("\tapprove(%s, %s) from owner: %s", s.spender, s.TokenAmount, approved)
	s.T().Logf("\tallowance(owner, spender) with allowance slot %x: %s", s.allowanceSlot, allowance)
	s.T().Logf("\ttransferFrom without allowance: %v", unapprovedErr)
	s.T().Logf("\toverride: code %d bytes on %s", len(s.tokenCode), s.token)
	s.T().Logf("\toverride: stateDiff balance[%x] = %s", s.balanceSlot, s.TokenAmount)
	s.T().Logf("\toverride: stateDiff allowance[%x] = %s", s.allowanceSlot, s.TokenAmount)
	s.T().Logf("\ttransferFrom with balance+allowance: %s", transferred)
}

func (s *ClientSuite) Test15ApproveAndTransferFromEstimateGasWithStateOverride() {
	approveParams := NewCallArgs(s.owner.String(), "", s.approveData).WithTo(s.token.String())
	var approveGas string
	override := NewStateOverride().WithCode(s.token, s.tokenCode)
	e := ETHEstimateGas(uuid.New().String(), approveParams, BlockTagLatest, override, &approveGas)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	approve, err := encoding.Hex.DecodeUint64(approveGas)
	s.Require().NoError(err)
	s.Require().Positive(approve)

	transferFromParams := NewCallArgs(s.spender.String(), "", s.transferFromData).WithTo(s.token.String())
	var unapproved string
	override = NewStateOverride().
		WithCode(s.token, s.tokenCode).
		WithStateDiff(s.token, s.balanceSlot, s.amountWord)
	e = ETHEstimateGas(uuid.New().String(), transferFromParams, BlockTagLatest, override, &unapproved)
	unapprovedErr := s.client.Call(s.T().Context(), e)
	s.Require().Error(unapprovedErr)

	var transferFromGas string
	override = NewStateOverride().
		WithCode(s.token, s.tokenCode).
		WithStateDiff(s.token, s.balanceSlot, s.amountWord).
		WithStateDiff(s.token, s.allowanceSlot, s.amountWord)
	e = ETHEstimateGas(uuid.New().String(), transferFromParams, BlockTagLatest, override, &transferFromGas)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	transferFrom, err := encoding.Hex.DecodeUint64(transferFromGas)
	s.Require().NoError(err)
	s.Require().Positive(transferFrom)

	var gasPriceHex string
	e = ETHGasPrice(uuid.New().String(), &gasPriceHex)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	gasPrice, err := encoding.Hex.DecodeBig(gasPriceHex)
	s.Require().NoError(err, gasPriceHex)
	approveFee := new(big.Int).Mul(new(big.Int).SetUint64(approve), gasPrice)
	transferFromFee := new(big.Int).Mul(new(big.Int).SetUint64(transferFrom), gasPrice)
	totalFee := new(big.Int).Add(approveFee, transferFromFee)

	s.T().Logf("Client chain %d Test15ApproveAndTransferFromEstimateGasWithStateOverride Result", s.ChainID)
	s.T().Logf("\ttoken %s (injected runtime)", s.token)
	s.T().Logf("\towner %s, spender %s", s.owner, s.spender)
	s.T().Logf("\tapprove(%s, %s): %s (%d gas)", s.spender, s.TokenAmount, approveGas, approve)
	s.T().Logf("\ttransferFrom without allowance: %v", unapprovedErr)
	s.T().Logf("\toverride: code %d bytes on %s", len(s.tokenCode), s.token)
	s.T().Logf("\toverride: stateDiff balance[%x] = %s", s.balanceSlot, s.TokenAmount)
	s.T().Logf("\toverride: stateDiff allowance[%x] = %s", s.allowanceSlot, s.TokenAmount)
	s.T().Logf("\ttransferFrom with balance+allowance: %s (%d gas)", transferFromGas, transferFrom)
	s.T().Logf("\tsteps at gasPrice %s wei:", gasPrice)
	s.T().Logf("\t\tstep 1 approve (owner): %d gas, %s wei", approve, approveFee)
	s.T().Logf("\t\tstep 2 transferFrom (spender): %d gas, %s wei", transferFrom, transferFromFee)
	s.T().Logf("\t\ttotal: %d gas, %s wei", approve+transferFrom, totalFee)
}

func (s *ClientSuite) Test16BlockByNumberMatchesFixture() {
	var result core.Block
	e := ETHGetBlockByNumber(uuid.New().String(), s.blockNumber, false, &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.Require().True(result.Found())
	s.Require().Equal(s.blockHash, result.Hash.String())
	s.Require().Equal(s.blockNumber, encoding.Hex.EncodeUint64(result.Number))
	s.Require().Len(result.TxHashes, s.txCount)
	s.Require().Nil(result.Transactions)
	s.Require().Equal(s.txHash, result.TxHashes[0].String())
	s.Require().NotNil(result.ParentHash)
	s.Require().NotZero(result.Timestamp)
	s.Require().NotZero(result.GasLimit)
	s.Require().LessOrEqual(result.GasUsed, result.GasLimit)
	s.T().Logf("Client chain %d Test16BlockByNumberMatchesFixture Result", s.ChainID)
	s.T().Logf("\tblock %d: hash %s, %d txs, first %s", result.Number, result.Hash, len(result.TxHashes), &result.TxHashes[0])
	s.T().Logf("\tparentHash %s, miner %s", result.ParentHash, result.Miner)
	s.T().Logf("\ttimestamp %d, gasUsed %d / %d, baseFeePerGas %s", result.Timestamp, result.GasUsed, result.GasLimit, result.BaseFeePerGas)
	s.T().Logf("\twithdrawals %d, blobGasUsed %d, excessBlobGas %d, parentBeaconBlockRoot %s, requestsHash %s", len(result.Withdrawals), result.BlobGasUsed, result.ExcessBlobGas, result.ParentBeaconBlockRoot, result.RequestsHash)
}

func (s *ClientSuite) Test17BlockByHashMatchesFixture() {
	var result core.Block
	e := ETHGetBlockByHash(uuid.New().String(), s.blockHash, true, &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.Require().True(result.Found())
	s.Require().Equal(s.blockNumber, encoding.Hex.EncodeUint64(result.Number))
	s.Require().Len(result.Transactions, s.txCount)
	s.Require().Len(result.TxHashes, s.txCount)
	s.Require().Equal(s.txHash, result.TxHashes[0].String())
	s.Require().True(result.Transactions[0].Mined())
	s.Require().True(result.Transactions[0].BlockHash.Equal(result.Hash))
	s.T().Logf("Client chain %d Test17BlockByHashMatchesFixture Result", s.ChainID)
	s.T().Logf("\tblock %s: number %d, %d full txs", s.blockHash, result.Number, len(result.Transactions))
	s.T().Logf("\tfirst tx %s: type 0x%x, rebuilt %T", result.Transactions[0].Hash, result.Transactions[0].Type, result.Transactions[0].Tx)
}

func (s *ClientSuite) Test18TransactionByHashMatchesFixture() {
	var result core.TransactionInfo
	e := ETHGetTransactionByHash(uuid.New().String(), s.txHash, &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.Require().True(result.Mined())
	s.Require().Equal(s.txHash, result.Hash.String())
	s.Require().Equal(s.blockHash, result.BlockHash.String())
	s.Require().Equal(s.blockNumber, encoding.Hex.EncodeUint64(result.BlockNumber))
	s.Require().True(result.From.Equal(types.MustNewAddressFromHex(s.txFrom)))
	s.Require().Zero(result.TransactionIndex)
	s.Require().NotEmpty(result.Raw)
	s.T().Logf("Client chain %d Test18TransactionByHashMatchesFixture Result", s.ChainID)
	s.T().Logf("\ttx %s: type 0x%x, nonce %d, rebuilt %T", result.Hash, result.Type, result.Nonce, result.Tx)
	s.T().Logf("\tfrom %s, to %s", result.From, result.To)
	s.T().Logf("\tblock %d (%s), index %d", result.BlockNumber, result.BlockHash, result.TransactionIndex)
	s.T().Logf("\tvalue %s, gas %d, gasPrice %s", result.Value, result.Gas, result.GasPrice)
}

func (s *ClientSuite) Test19TransactionByBlockHashAndIndexMatchesFixture() {
	var result core.TransactionInfo
	e := ETHGetTransactionByBlockHashAndIndex(uuid.New().String(), s.blockHash, "0x0", &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.Require().Equal(s.txHash, result.Hash.String())
	s.T().Logf("Client chain %d Test19TransactionByBlockHashAndIndexMatchesFixture Result", s.ChainID)
	s.T().Logf("\t(%s, 0x0): %s", s.blockHash, result.Hash)
}

func (s *ClientSuite) Test20TransactionByBlockNumberAndIndexMatchesFixture() {
	var result core.TransactionInfo
	e := ETHGetTransactionByBlockNumberAndIndex(uuid.New().String(), s.blockNumber, "0x0", &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.Require().Equal(s.txHash, result.Hash.String())
	s.T().Logf("Client chain %d Test20TransactionByBlockNumberAndIndexMatchesFixture Result", s.ChainID)
	s.T().Logf("\t(%s, 0x0): %s", s.blockNumber, result.Hash)
}

func (s *ClientSuite) Test21ReceiptMatchesFixture() {
	var result core.Receipt
	e := ETHGetTransactionReceipt(uuid.New().String(), s.txHash, &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.Require().True(result.Mined())
	s.Require().Equal(s.txHash, result.TxHash.String())
	s.Require().Equal(s.blockHash, result.BlockHash.String())
	s.Require().Equal(s.blockNumber, encoding.Hex.EncodeUint64(result.BlockNumber))
	s.Require().Zero(result.TransactionIndex)
	s.Require().NotNil(result.From)
	s.Require().GreaterOrEqual(result.CumulativeGasUsed, result.GasUsed)
	s.Require().Len(result.LogsBloom, 256)
	s.Require().NotEmpty(result.Raw)
	s.T().Logf("Client chain %d Test21ReceiptMatchesFixture Result", s.ChainID)
	s.T().Logf("\treceipt %s: type %d, status %v", result.TxHash, result.Type, result.Status)
	s.T().Logf("\tfrom %s, to %s", result.From, result.To)
	s.T().Logf("\tgasUsed %d, cumulativeGasUsed %d, effectiveGasPrice %s", result.GasUsed, result.CumulativeGasUsed, result.EffectiveGasPrice)
	s.T().Logf("\tblock %d (%s), index %d", result.BlockNumber, result.BlockHash, result.TransactionIndex)
	s.T().Logf("\tlogs: %d", len(result.Logs))
}

func (s *ClientSuite) Test22BlockReceiptsMatchFixture() {
	var result []core.Receipt
	e := ETHGetBlockReceipts(uuid.New().String(), s.blockNumber, &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.Require().Len(result, s.txCount)
	s.Require().Equal(s.txHash, result[0].TxHash.String())
	for i := range result {
		s.Require().Equal(s.blockHash, result[i].BlockHash.String(), i)
		s.Require().Equal(uint64(i), result[i].TransactionIndex, i)
	}
	s.T().Logf("Client chain %d Test22BlockReceiptsMatchFixture Result", s.ChainID)
	s.T().Logf("\teth_getBlockReceipts(%s): %d receipts", s.blockNumber, len(result))
	s.T().Logf("\tfirst receipt: %s", result[0].TxHash)
}

func (s *ClientSuite) Test23LogsByBlockHashMatchReceipts() {
	var receipts []core.Receipt
	e := ETHGetBlockReceipts(uuid.New().String(), s.blockNumber, &receipts)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	want := 0
	for i := range receipts {
		want += len(receipts[i].Logs)
	}

	var result []core.Log
	e = ETHGetLogs(uuid.New().String(), NewLogFilter().WithBlockHash(types.MustNewHashFromHex(s.blockHash)), &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.Require().Len(result, want)
	for i := range result {
		s.Require().Equal(s.blockHash, result[i].BlockHash.String(), i)
	}
	s.T().Logf("Client chain %d Test23LogsByBlockHashMatchReceipts Result", s.ChainID)
	s.T().Logf("\treceipts in %s carry %d logs", s.blockHash, want)
	s.T().Logf("\teth_getLogs(blockHash): %d logs", len(result))
}

func (s *ClientSuite) Test24TransactionCountByHashMatchesFixture() {
	var result string
	e := ETHGetBlockTransactionCountByHash(uuid.New().String(), s.blockHash, &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.Require().Equal(encoding.Hex.EncodeUint64(uint64(s.txCount)), result)
	s.T().Logf("Client chain %d Test24TransactionCountByHashMatchesFixture Result", s.ChainID)
	s.T().Logf("\teth_getBlockTransactionCountByHash(%s): %s (fixture %d)", s.blockHash, result, s.txCount)
}

func (s *ClientSuite) Test25TransactionCountByNumberMatchesFixture() {
	var result string
	e := ETHGetBlockTransactionCountByNumber(uuid.New().String(), s.blockNumber, &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.Require().Equal(encoding.Hex.EncodeUint64(uint64(s.txCount)), result)
	s.T().Logf("Client chain %d Test25TransactionCountByNumberMatchesFixture Result", s.ChainID)
	s.T().Logf("\teth_getBlockTransactionCountByNumber(%s): %s (fixture %d)", s.blockNumber, result, s.txCount)
}

func (s *ClientSuite) Test26Syncing() {
	var result any
	e := ETHSyncing(uuid.New().String(), &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.Require().NotNil(result)
	s.T().Logf("Client chain %d Test26Syncing Result", s.ChainID)
	s.T().Logf("\teth_syncing: %v", result)
}

func (s *ClientSuite) Test27NetVersion() {
	var result string
	e := NetVersion(uuid.New().String(), &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.Require().NotEmpty(result)
	s.T().Logf("Client chain %d Test27NetVersion Result", s.ChainID)
	s.T().Logf("\tnet_version: %s", result)
}

func (s *ClientSuite) Test28Web3ClientVersion() {
	var result string
	e := Web3ClientVersion(uuid.New().String(), &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.Require().NotEmpty(result)
	s.T().Logf("Client chain %d Test28Web3ClientVersion Result", s.ChainID)
	s.T().Logf("\tweb3_clientVersion: %s", result)
}

func (s *ClientSuite) Test29BatchEIP1559FeeData() {
	var nonce, maxPriorityFeePerGas, gasPrice, chainID string
	s.Require().NoError(s.client.Batch(s.T().Context(), Elements{
		ETHGetTransactionCount(uuid.New().String(), s.txFrom, BlockTagLatest, &nonce),
		ETHMaxPriorityFeePerGas(uuid.New().String(), &maxPriorityFeePerGas),
		ETHGasPrice(uuid.New().String(), &gasPrice),
		ETHChainID(uuid.New().String(), &chainID),
	}))
	s.Require().NotEmpty(nonce)
	s.Require().NotEmpty(maxPriorityFeePerGas)
	s.Require().NotEmpty(gasPrice)
	s.Require().Equal(encoding.Hex.EncodeUint64(uint64(s.ChainID)), chainID)
	s.T().Logf("Client chain %d Test29BatchEIP1559FeeData Result", s.ChainID)
	s.T().Logf("\tnonce(%s): %s", s.txFrom, nonce)
	s.T().Logf("\tmaxPriorityFeePerGas: %s", maxPriorityFeePerGas)
	s.T().Logf("\tgasPrice: %s", gasPrice)
	s.T().Logf("\tchainId: %s", chainID)
}

func (s *ClientSuite) Test30UnknownMethodReturnsResponseError() {
	var result any
	e := NewElement(uuid.New().String(), "evmkit_doesNotExist", []any{}, &result)
	err := s.client.Call(s.T().Context(), e)
	s.Require().Error(err)
	re, ok := errors.AsType[*ResponseError](err)
	s.Require().True(ok, "%v", err)
	s.Require().NotZero(re.Code)
	s.Require().False(re.Reverted())
	s.T().Logf("Client chain %d Test30UnknownMethodReturnsResponseError Result", s.ChainID)
	s.T().Logf("\terror: %v", err)
	s.T().Logf("\tResponseError: code %d, message %q", re.Code, re.Message)
}

func (s *ClientSuite) Test31CallRevertWithDataIsReverted() {
	params := NewCallArgs(s.spender.String(), "", s.transferFromData).WithTo(s.token.String())
	var result string
	override := NewStateOverride().
		WithCode(s.token, s.tokenCode).
		WithStateDiff(s.token, s.balanceSlot, s.amountWord)
	err := s.client.Call(s.T().Context(), ETHCall(uuid.New().String(), params, BlockTagLatest, override, &result))
	re, ok := errors.AsType[*ResponseError](err)
	s.Require().True(ok, "%v", err)
	s.Require().True(re.Reverted(), "code %d, message %q", re.Code, re.Message)
	s.Require().NotEmpty(re.Data)
	s.T().Logf("Client chain %d Test31CallRevertWithDataIsReverted Result", s.ChainID)
	s.T().Logf("\ttransferFrom without allowance on %s: code %d, message %q, data %s", s.token, re.Code, re.Message, string(re.Data))
}

func (s *ClientSuite) Test32CallRevertWithoutDataIsReverted() {
	params := NewCallArgs("", "", "0xdeadbeef").WithTo(s.token.String())
	var result string
	override := NewStateOverride().WithCode(s.token, s.tokenCode)
	err := s.client.Call(s.T().Context(), ETHCall(uuid.New().String(), params, BlockTagLatest, override, &result))
	re, ok := errors.AsType[*ResponseError](err)
	s.Require().True(ok, "%v", err)
	s.Require().True(re.Reverted(), "code %d, message %q", re.Code, re.Message)
	s.T().Logf("Client chain %d Test32CallRevertWithoutDataIsReverted Result", s.ChainID)
	s.T().Logf("\tunknown selector on %s: code %d, message %q, data %q", s.token, re.Code, re.Message, string(re.Data))
}

func (s *ClientSuite) Test33CallAtUnknownBlockIsNotReverted() {
	params := NewCallArgs("", "", s.allowanceData).WithTo(s.token.String())
	var result string
	override := NewStateOverride().WithCode(s.token, s.tokenCode)
	err := s.client.Call(s.T().Context(), ETHCall(uuid.New().String(), params, "0xffffffffff", override, &result))
	re, ok := errors.AsType[*ResponseError](err)
	s.Require().True(ok, "%v", err)
	s.Require().False(re.Reverted(), "code %d, message %q", re.Code, re.Message)
	s.T().Logf("Client chain %d Test33CallAtUnknownBlockIsNotReverted Result", s.ChainID)
	s.T().Logf("\tallowance on %s at block 0xffffffffff: code %d, message %q", s.token, re.Code, re.Message)
}

func (s *ClientSuite) Test34LatestFullBlockDecodesEveryTransaction() {
	var block core.Block
	s.Require().NoError(s.client.Call(s.T().Context(), ETHGetBlockByNumber(uuid.New().String(), BlockTagLatest, true, &block)))
	s.Require().True(block.Found())
	s.Require().NotNil(block.Hash)
	s.Require().Len(block.Transactions, len(block.TxHashes))
	rebuilt := 0
	byType := map[uint8]int{}
	for i := range block.Transactions {
		byType[block.Transactions[i].Type]++
		s.Require().True(block.Transactions[i].Mined(), "transactions[%d]", i)
		s.Require().True(block.Transactions[i].BlockHash.Equal(block.Hash), "transactions[%d]", i)
		s.Require().Equal(block.Number, block.Transactions[i].BlockNumber, "transactions[%d]", i)
		s.Require().Equal(uint64(i), block.Transactions[i].TransactionIndex, "transactions[%d]", i)
		if block.Transactions[i].Tx == nil {
			continue
		}
		hash, err := block.Transactions[i].Tx.Hash()
		s.Require().NoError(err)
		s.Require().True(hash.Equal(&block.TxHashes[i]), "transactions[%d] rebuilt %s, reported %s", i, hash, &block.TxHashes[i])
		rebuilt++
	}

	var hashes core.Block
	s.Require().NoError(s.client.Call(s.T().Context(), ETHGetBlockByHash(uuid.New().String(), block.Hash.String(), false, &hashes)))
	s.Require().Equal(block.TxHashes, hashes.TxHashes)
	s.Require().Nil(hashes.Transactions)
	s.Require().Equal(block.Number, hashes.Number)
	s.Require().Equal(block.Timestamp, hashes.Timestamp)
	s.Require().Equal(block.GasUsed, hashes.GasUsed)

	s.T().Logf("Client chain %d Test34LatestFullBlockDecodesEveryTransaction Result", s.ChainID)
	s.T().Logf("\tblock %d (%s): %d txs by type %v, %d rebuilt and hash-checked", block.Number, block.Hash, len(block.Transactions), byType, rebuilt)
	s.T().Logf("\tbaseFeePerGas %s, gasUsed %d / %d, withdrawals %d, blobGasUsed %d, parentBeaconBlockRoot %s, requestsHash %s", block.BaseFeePerGas, block.GasUsed, block.GasLimit, len(block.Withdrawals), block.BlobGasUsed, block.ParentBeaconBlockRoot, block.RequestsHash)
}

func (s *ClientSuite) Test35UnknownBlockIsNotFound() {
	var byNumber core.Block
	s.Require().NoError(s.client.Call(s.T().Context(), ETHGetBlockByNumber(uuid.New().String(), "0xffffffffff", false, &byNumber)))
	s.Require().False(byNumber.Found())

	var byHash core.Block
	s.Require().NoError(s.client.Call(s.T().Context(), ETHGetBlockByHash(uuid.New().String(), "0x"+strings.Repeat("ab", 32), true, &byHash)))
	s.Require().False(byHash.Found())
	s.T().Logf("Client chain %d Test35UnknownBlockIsNotFound Result", s.ChainID)
	s.T().Logf("\tblock 0xffffffffff and hash 0xabab… decode to the zero Block")
}

func (s *ClientSuite) Test36LogsByRangeAddressAndTopicMatchReceipts() {
	var receipts []core.Receipt
	s.Require().NoError(s.client.Call(s.T().Context(), ETHGetBlockReceipts(uuid.New().String(), s.blockNumber, &receipts)))
	var logs []core.Log
	for i := range receipts {
		logs = append(logs, receipts[i].Logs...)
	}
	pick := -1
	for i := range logs {
		if len(logs[i].Topics) >= 2 {
			pick = i
			break
		}
	}
	if pick < 0 {
		s.T().Skipf("fixture block %s has no log with two topics", s.blockNumber)
	}
	want := 0
	for i := range logs {
		if logs[i].Address.Equal(logs[pick].Address) && len(logs[i].Topics) >= 2 && logs[i].Topics[0].Equal(&logs[pick].Topics[0]) && logs[i].Topics[1].Equal(&logs[pick].Topics[1]) {
			want++
		}
	}

	var byRange []core.Log
	filter := NewLogFilter().
		WithFromBlock(s.blockNumber).
		WithToBlock(s.blockNumber).
		WithAddresses(logs[pick].Address).
		WithTopic(0, logs[pick].Topics[0].Copy(), types.NewHashFromBytes([]byte("no such event"))).
		WithTopic(1, logs[pick].Topics[1].Copy())
	s.Require().NoError(s.client.Call(s.T().Context(), ETHGetLogs(uuid.New().String(), filter, &byRange)))
	s.Require().Len(byRange, want)
	for i := range byRange {
		s.Require().True(byRange[i].Address.Equal(logs[pick].Address), i)
		s.Require().True(byRange[i].Topics[0].Equal(&logs[pick].Topics[0]), i)
		s.Require().True(byRange[i].Topics[1].Equal(&logs[pick].Topics[1]), i)
		s.Require().Equal(s.blockHash, byRange[i].BlockHash.String(), i)
	}

	var anyFirst []core.Log
	skipFirst := NewLogFilter().WithBlockHash(types.MustNewHashFromHex(s.blockHash)).WithAddresses(logs[pick].Address).WithTopic(1, logs[pick].Topics[1].Copy())
	s.Require().NoError(s.client.Call(s.T().Context(), ETHGetLogs(uuid.New().String(), skipFirst, &anyFirst)))
	s.Require().GreaterOrEqual(len(anyFirst), want)

	var none []core.Log
	nothing := NewLogFilter().WithBlockHash(types.MustNewHashFromHex(s.blockHash)).WithTopic(0, types.NewHashFromBytes([]byte("no such event")))
	s.Require().NoError(s.client.Call(s.T().Context(), ETHGetLogs(uuid.New().String(), nothing, &none)))
	s.Require().Empty(none)

	s.T().Logf("Client chain %d Test36LogsByRangeAddressAndTopicMatchReceipts Result", s.ChainID)
	s.T().Logf("\tblock %s: %d logs; %s topic0 %s topic1 %s", s.blockNumber, len(logs), logs[pick].Address, logs[pick].Topics[0], logs[pick].Topics[1])
	s.T().Logf("\trange + address + topic0 (or unknown) + topic1: %d (receipts %d); any topic0: %d; unknown topic0: %d", len(byRange), want, len(anyFirst), len(none))
}

func (s *ClientSuite) Test37InvalidLogFilterFailsBeforeSending() {
	var result []core.Log
	filter := NewLogFilter().WithBlockHash(types.MustNewHashFromHex(s.blockHash)).WithFromBlock(s.blockNumber)
	err := s.client.Call(s.T().Context(), ETHGetLogs(uuid.New().String(), filter, &result))
	s.Require().ErrorIs(err, ErrInvalidLogFilter)
	_, isResponse := errors.AsType[*ResponseError](err)
	s.Require().False(isResponse)
	s.T().Logf("Client chain %d Test37InvalidLogFilterFailsBeforeSending Result", s.ChainID)
	s.T().Logf("\tblockHash + fromBlock: %v", err)
}

func (s *ClientSuite) Test38CreateAccessListRecordsTouchedAccount() {
	target := types.NewAddressFromBytes(core.Keccak256([]byte("rpc access list target")).Bytes()[12:])
	word := make([]byte, 32)
	copy(word[12:], target.Bytes())
	data := encoding.Hex.EncodePrefixed(append([]byte{0x4d, 0x23, 0x01, 0xcc}, word...))
	var result AccessListResult
	e := ETHCreateAccessList(uuid.New().String(), NewCallArgs(s.userFrom, "", data).WithTo(s.MulticallHex).WithGas("0x30d40"), BlockTagLatest, &result)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	s.Require().Empty(result.Error)
	s.Require().NotZero(result.GasUsed)
	found := false
	for i := range result.AccessList {
		if result.AccessList[i].Address.Equal(target) {
			found = true
			s.Require().Empty(result.AccessList[i].StorageKeys)
		}
		s.Require().False(result.AccessList[i].Address.Equal(types.MustNewAddressFromHex(s.userFrom)), "sender must not be listed")
	}
	s.Require().True(found, "getEthBalance(%s) did not list the balance read: %v", target, result.AccessList)

	var estimate string
	s.Require().NoError(s.client.Call(s.T().Context(), ETHEstimateGas(uuid.New().String(), NewCallArgs(s.userFrom, "", data).WithTo(s.MulticallHex).WithAccessList(result.AccessList), BlockTagLatest, nil, &estimate)))
	gas, err := encoding.Hex.DecodeUint64(estimate)
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(gas, result.GasUsed)

	s.T().Logf("Client chain %d Test38CreateAccessListRecordsTouchedAccount Result", s.ChainID)
	s.T().Logf("\tgetEthBalance(%s) on %s: %d entries, gasUsed %d, estimate with list %d", target, s.MulticallHex, len(result.AccessList), result.GasUsed, gas)
}

func (s *ClientSuite) Test39CreateAccessListOfRevertingCall() {
	var result AccessListResult
	e := ETHCreateAccessList(uuid.New().String(), NewCallArgs(s.userFrom, "", "0xdeadbeef").WithTo(s.MulticallHex).WithGas("0x30d40"), BlockTagLatest, &result)
	err := s.client.Call(s.T().Context(), e)
	s.T().Logf("Client chain %d Test39CreateAccessListOfRevertingCall Result", s.ChainID)
	if err != nil {
		re, ok := errors.AsType[*ResponseError](err)
		s.Require().True(ok, "%v", err)
		s.T().Logf("\tnode answered with an RPC error: code %d, message %q", re.Code, re.Message)
		return
	}
	s.Require().NotEmpty(result.Error)
	s.T().Logf("\tnode answered with error %q, gasUsed %d, %d entries", result.Error, result.GasUsed, len(result.AccessList))
}

func (s *ClientSuite) Test40BlockHashSelectsTheSameStateAsNumber() {
	unknown := "0x" + strings.Repeat("ab", 32)
	getBlockNumber := "0x42cbb15c"
	reads := []struct {
		name string
		make func(block string, result *string) Element
	}{
		{"eth_call", func(block string, result *string) Element {
			return ETHCall(uuid.New().String(), NewCallArgs("", "", getBlockNumber).WithTo(s.MulticallHex), block, nil, result)
		}},
		{"eth_getBalance", func(block string, result *string) Element {
			return ETHGetBalance(uuid.New().String(), s.MulticallHex, block, result)
		}},
		{"eth_getCode", func(block string, result *string) Element {
			return ETHGetCode(uuid.New().String(), s.MulticallHex, block, result)
		}},
		{"eth_getStorageAt", func(block string, result *string) Element {
			return ETHGetStorageAt(uuid.New().String(), s.MulticallHex, "0x0", block, result)
		}},
		{"eth_getTransactionCount", func(block string, result *string) Element {
			return ETHGetTransactionCount(uuid.New().String(), s.MulticallHex, block, result)
		}},
	}

	s.T().Logf("Client chain %d Test40BlockHashSelectsTheSameStateAsNumber Result", s.ChainID)
	s.T().Logf("\tblock %s (%s)", s.blockNumber, s.blockHash)
	for _, r := range reads {
		var byNumber, byHash, byUnknown string
		s.Require().NoError(s.client.Call(s.T().Context(), r.make(s.blockNumber, &byNumber)), r.name)
		s.Require().NoError(s.client.Call(s.T().Context(), r.make(s.blockHash, &byHash)), r.name)
		s.Require().Equal(byNumber, byHash, r.name)
		err := s.client.Call(s.T().Context(), r.make(unknown, &byUnknown))
		re, ok := errors.AsType[*ResponseError](err)
		s.Require().True(ok, "%s: unknown hash must fail, got %v", r.name, err)
		s.Require().Empty(byUnknown, r.name)
		s.T().Logf("\t%s: number and hash agree (%d chars), unknown hash: code %d %q", r.name, len(byNumber), re.Code, re.Message)
	}
}

func (s *ClientSuite) Test41CanonicalBlockRefSelectsTheSameStateAsNumber() {
	ref := NewCanonicalBlockRef(s.blockHash)
	getBlockNumber := "0x42cbb15c"

	var callByNumber, callByRef string
	s.Require().NoError(s.client.Call(s.T().Context(), ETHCall(uuid.New().String(), NewCallArgs("", "", getBlockNumber).WithTo(s.MulticallHex), s.blockNumber, nil, &callByNumber)))
	s.Require().NoError(s.client.Call(s.T().Context(), ETHCall(uuid.New().String(), NewCallArgs("", "", getBlockNumber).WithTo(s.MulticallHex), ref, nil, &callByRef)))
	s.Require().Equal(callByNumber, callByRef)

	var balanceByNumber, balanceByRef string
	s.Require().NoError(s.client.Call(s.T().Context(), ETHGetBalance(uuid.New().String(), s.userFrom, s.blockNumber, &balanceByNumber)))
	s.Require().NoError(s.client.Call(s.T().Context(), ETHGetBalance(uuid.New().String(), s.userFrom, ref, &balanceByRef)))
	s.Require().Equal(balanceByNumber, balanceByRef)

	var codeByNumber, codeByRef string
	s.Require().NoError(s.client.Call(s.T().Context(), ETHGetCode(uuid.New().String(), s.MulticallHex, s.blockNumber, &codeByNumber)))
	s.Require().NoError(s.client.Call(s.T().Context(), ETHGetCode(uuid.New().String(), s.MulticallHex, ref, &codeByRef)))
	s.Require().Equal(codeByNumber, codeByRef)

	var slotByNumber, slotByRef string
	s.Require().NoError(s.client.Call(s.T().Context(), ETHGetStorageAt(uuid.New().String(), s.MulticallHex, "0x0", s.blockNumber, &slotByNumber)))
	s.Require().NoError(s.client.Call(s.T().Context(), ETHGetStorageAt(uuid.New().String(), s.MulticallHex, "0x0", ref, &slotByRef)))
	s.Require().Equal(slotByNumber, slotByRef)

	var nonceByNumber, nonceByRef string
	s.Require().NoError(s.client.Call(s.T().Context(), ETHGetTransactionCount(uuid.New().String(), s.userFrom, s.blockNumber, &nonceByNumber)))
	s.Require().NoError(s.client.Call(s.T().Context(), ETHGetTransactionCount(uuid.New().String(), s.userFrom, ref, &nonceByRef)))
	s.Require().Equal(nonceByNumber, nonceByRef)

	var gasByNumber, gasByRef string
	transfer := NewCallArgs(s.userFrom, "0x0", "0x").WithTo(s.userFrom)
	s.Require().NoError(s.client.Call(s.T().Context(), ETHEstimateGas(uuid.New().String(), transfer, s.blockNumber, nil, &gasByNumber)))
	s.Require().NoError(s.client.Call(s.T().Context(), ETHEstimateGas(uuid.New().String(), transfer, ref, nil, &gasByRef)))
	s.Require().Equal(gasByNumber, gasByRef)

	s.T().Logf("Client chain %d Test41CanonicalBlockRefSelectsTheSameStateAsNumber Result", s.ChainID)
	s.T().Logf("\tblock %s (%s) as {blockHash, requireCanonical: true}", s.blockNumber, s.blockHash)
	s.T().Logf("\teth_call getBlockNumber %s, balance of %s %s, nonce %s", callByRef, s.userFrom, balanceByRef, nonceByRef)
	s.T().Logf("\tMulticall code %d chars, slot 0 %s, self-transfer gas %s", len(codeByRef), slotByRef, gasByRef)
}

func (s *ClientSuite) Test42UnknownHashWithRequireCanonicalIsResponseError() {
	unknown := "0x" + strings.Repeat("ab", 32)
	var strict string

	err := s.client.Call(s.T().Context(), ETHGetBalance(uuid.New().String(), s.MulticallHex, NewCanonicalBlockRef(unknown), &strict))
	re, ok := errors.AsType[*ResponseError](err)
	s.Require().True(ok, "%v", err)
	s.Require().False(re.Reverted(), "code %d, message %q", re.Code, re.Message)
	s.Require().NotEqual(CodeInvalidParams, re.Code, "the node must accept the block object")
	s.Require().Empty(strict)

	s.T().Logf("Client chain %d Test42UnknownHashWithRequireCanonicalIsResponseError Result", s.ChainID)
	s.T().Logf("\thash %s with requireCanonical: code %d, message %q", unknown, re.Code, re.Message)
}
