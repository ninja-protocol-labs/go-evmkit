package erc2309

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC2309Suite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	NicksFactoryHex     string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64
	Salt                string
	ByteCode            string
	Constructor         *abi.Function
	Offset              uint64
	Amounts             []uint64

	ctx    context.Context
	cancel context.CancelFunc

	client        rpc.Client
	key           *types.PrivateKey
	from          *types.Address
	holder        *types.Address
	token         *types.Address
	erc2309       *ERC2309
	deployReceipt *core.Receipt
	totalFee      *big.Int
}

func TestERC2309Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &ERC2309Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             15 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
		Salt:                "go-evmkit-erc2309",
		ByteCode:            testenv.ERC2309TokenMockByteCodeHex,
		Constructor:         abi.NewFunction("constructor", abi.NewTypes(abi.String, abi.String, abi.Uint96, abi.Slice(abi.Address), abi.Slice(abi.Uint96)), nil),
		Offset:              100,
		Amounts:             []uint64{5, 0, 3, 4},
	})
}

func (s *ERC2309Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc2309 = New(s.client)
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	holderKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.holder = core.PubkeyToAddress(holderKey.PublicKey())

	code, err := encoding.Hex.Decode(s.ByteCode)
	s.Require().NoError(err)
	factory, err := types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)
	amounts := make([]*big.Int, len(s.Amounts))
	for i, amount := range s.Amounts {
		amounts[i] = new(big.Int).SetUint64(amount)
	}
	receivers := []*types.Address{s.from, s.holder, s.holder, s.from}
	deployer := deploy.NewNicksDeployer(s.client)
	salt := [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-%d", s.Salt, time.Now().UnixNano())).Bytes())
	deployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(code, s.Constructor.Inputs(), []any{"evmkit 2309", "EV2309", new(big.Int).SetUint64(s.Offset), receivers, amounts}), salt)
	signed, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, deployment))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	s.deployReceipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(s.deployReceipt.Status, "ERC2309TokenMock deploy reverted")
	s.Require().NotNil(s.deployReceipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(s.deployReceipt.EffectiveGasPrice, new(big.Int).SetUint64(s.deployReceipt.GasUsed)))
	s.token, err = deployer.DeployAddress(deploy.NewCreate2Request(factory, deployment))
	s.Require().NoError(err)
	s.Require().Eventually(func() bool {
		var codeHex string
		if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", s.token.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
			return false
		}
		return codeHex != "0x"
	}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed token %s", s.token)

	s.T().Logf("SetupSuite: deployed ERC2309TokenMock %s (tx %s, block %d, gas %d, %d logs)", s.token, hash, s.deployReceipt.BlockNumber, s.deployReceipt.GasUsed, len(s.deployReceipt.Logs))
	s.T().Logf("SetupSuite: batches from offset %d: receivers %v, amounts %v", s.Offset, receivers, s.Amounts)
}

func (s *ERC2309Suite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(context.Background(), s.Timeout)
	defer cancel()

	burnFn := abi.NewFunction("burn", abi.NewTypes(abi.Uint256), nil)
	for id := int64(s.Offset); id <= int64(s.Offset)+20 && s.token != nil; id++ {
		tokenID := big.NewInt(id)
		if _, err := s.erc2309.OwnerOf(ctx, nil, erc721.NewOwnerOfRequest(s.token, tokenID)); err != nil {
			continue
		}
		burnData, err := burnFn.EncodeCall(tokenID)
		if !s.Assert().NoError(err) {
			continue
		}
		burnCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), burnData).WithGasLimitBuffer(s.LimitBuffer)
		burnHash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), burnCfg, s.key)
		if !s.Assert().NoError(err) {
			continue
		}
		burnReceipt, err := tx.WaitForReceipt(ctx, s.client, burnHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		if !s.Assert().NoError(err) {
			continue
		}
		if burnReceipt.EffectiveGasPrice != nil {
			s.totalFee.Add(s.totalFee, new(big.Int).Mul(burnReceipt.EffectiveGasPrice, new(big.Int).SetUint64(burnReceipt.GasUsed)))
		}
		s.Assert().True(burnReceipt.Status, "burn of token %s reverted (tx %s)", tokenID, burnHash)
		s.T().Logf("TearDownSuite: burned token %s (tx %s)", tokenID, burnHash)
	}

	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ERC2309Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC2309Suite) Test01DeployEmitsOneConsecutiveTransferPerBatch() {
	batches, err := ExtractConsecutiveTransfers(s.deployReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(batches, 3, "the zero-size batch emits nothing")
	transfers, err := erc721.ExtractTransfers(s.deployReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(transfers, "a ConsecutiveTransfer mint MUST NOT also emit Transfer")

	for i, want := range []struct {
		from, to int64
		owner    *types.Address
	}{
		{100, 104, s.from},
		{105, 107, s.holder},
		{108, 111, s.from},
	} {
		s.Require().True(batches[i].Contract.Equal(s.token))
		s.Require().Equal(want.from, batches[i].FromTokenID.Int64())
		s.Require().Equal(want.to, batches[i].ToTokenID.Int64())
		s.Require().True(batches[i].IsMint())
		s.Require().False(batches[i].IsBurn())
		s.Require().True(batches[i].To.Equal(want.owner))
		if i > 0 {
			s.Require().Zero(new(big.Int).Add(batches[i-1].ToTokenID, big.NewInt(1)).Cmp(batches[i].FromTokenID), "batches are consecutive")
		}
	}

	s.T().Logf("ERC2309 Test01DeployEmitsOneConsecutiveTransferPerBatch Result")
	for _, batch := range batches {
		s.T().Logf("\tConsecutiveTransfer %s..%s (%s tokens) %s -> %s", batch.FromTokenID, batch.ToTokenID, batch.Count(), batch.From, batch.To)
	}
	s.T().Logf("\tTransfer events in the deploy receipt: %d", len(transfers))
}

func (s *ERC2309Suite) Test02OwnerOfMatchesEveryExpandedToken() {
	batches, err := ExtractConsecutiveTransfers(s.deployReceipt.Logs)
	s.Require().NoError(err)
	atDeploy := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(s.deployReceipt.BlockNumber))

	checked := 0
	for _, batch := range batches {
		expanded, err := batch.Expand(5000)
		s.Require().NoError(err)
		s.Require().Len(expanded, int(batch.Count().Int64()))
		for _, transfer := range expanded {
			owner, err := s.erc2309.OwnerOf(s.ctx, atDeploy, erc721.NewOwnerOfRequest(s.token, transfer.TokenId))
			s.Require().NoError(err)
			s.Require().True(owner.Equal(transfer.To), "token %s", transfer.TokenId)
			checked++
		}
	}
	for _, outside := range []int64{99, 112} {
		_, err := s.erc2309.OwnerOf(s.ctx, atDeploy, erc721.NewOwnerOfRequest(s.token, big.NewInt(outside)))
		s.Require().ErrorIs(err, erc721.ErrNonexistentToken, "token %d", outside)
	}

	s.T().Logf("ERC2309 Test02OwnerOfMatchesEveryExpandedToken Result")
	s.T().Logf("\townerOf agrees with %d expanded tokens; 99 and 112 are outside every batch", checked)
}

func (s *ERC2309Suite) Test03BalancesCountBatchSizes() {
	atDeploy := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(s.deployReceipt.BlockNumber))
	fromBalance, err := s.erc2309.BalanceOf(s.ctx, atDeploy, erc721.NewBalanceOfRequest(s.token, s.from))
	s.Require().NoError(err)
	holderBalance, err := s.erc2309.BalanceOf(s.ctx, atDeploy, erc721.NewBalanceOfRequest(s.token, s.holder))
	s.Require().NoError(err)
	batches, err := ExtractConsecutiveTransfers(s.deployReceipt.Logs)
	s.Require().NoError(err)
	perOwner := map[string]*big.Int{s.from.String(): big.NewInt(0), s.holder.String(): big.NewInt(0)}
	for _, batch := range batches {
		perOwner[batch.To.String()].Add(perOwner[batch.To.String()], batch.Count())
	}

	s.Require().Equal("9", fromBalance.String())
	s.Require().Equal("3", holderBalance.String())
	s.Require().Zero(perOwner[s.from.String()].Cmp(fromBalance))
	s.Require().Zero(perOwner[s.holder.String()].Cmp(holderBalance))

	s.T().Logf("ERC2309 Test03BalancesCountBatchSizes Result")
	s.T().Logf("\tbalanceOf %s = %s, %s = %s; the events' counts give the same", s.from, fromBalance, s.holder, holderBalance)
}

func (s *ERC2309Suite) Test04TransferOutOfABatchEmitsPlainTransfer() {
	tokenID := big.NewInt(101)
	signed, err := s.erc2309.TransferFrom(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc721.NewTransferFromRequest(s.token, s.from, s.holder, tokenID))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "transferFrom reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	transfers, err := erc721.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().Zero(tokenID.Cmp(transfers[0].TokenId))
	s.Require().True(transfers[0].From.Equal(s.from))
	s.Require().True(transfers[0].To.Equal(s.holder))
	batches, err := ExtractConsecutiveTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(batches)
	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	moved, err := s.erc2309.OwnerOf(s.ctx, atBlock, erc721.NewOwnerOfRequest(s.token, tokenID))
	s.Require().NoError(err)
	s.Require().True(moved.Equal(s.holder))
	for _, neighbour := range []int64{100, 102} {
		owner, err := s.erc2309.OwnerOf(s.ctx, atBlock, erc721.NewOwnerOfRequest(s.token, big.NewInt(neighbour)))
		s.Require().NoError(err)
		s.Require().True(owner.Equal(s.from), "token %d", neighbour)
	}

	s.T().Logf("ERC2309 Test04TransferOutOfABatchEmitsPlainTransfer Result")
	s.T().Logf("\tToken %s moved %s -> %s with one Transfer and no ConsecutiveTransfer; 100 and 102 still with %s", tokenID, s.from, s.holder, s.from)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC2309Suite) Test05BurnInsideABatchLeavesNeighbours() {
	tokenID := big.NewInt(109)
	burnData, err := abi.NewFunction("burn", abi.NewTypes(abi.Uint256), nil).EncodeCall(tokenID)
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), burnData).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "burn reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	transfers, err := erc721.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].To.IsZero())
	batches, err := ExtractConsecutiveTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(batches)
	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	_, err = s.erc2309.OwnerOf(s.ctx, atBlock, erc721.NewOwnerOfRequest(s.token, tokenID))
	s.Require().ErrorIs(err, erc721.ErrNonexistentToken)
	for _, neighbour := range []int64{108, 110, 111} {
		owner, err := s.erc2309.OwnerOf(s.ctx, atBlock, erc721.NewOwnerOfRequest(s.token, big.NewInt(neighbour)))
		s.Require().NoError(err)
		s.Require().True(owner.Equal(s.from), "token %d", neighbour)
	}
	balance, err := s.erc2309.BalanceOf(s.ctx, atBlock, erc721.NewBalanceOfRequest(s.token, s.from))
	s.Require().NoError(err)
	s.Require().Equal("7", balance.String())

	s.T().Logf("ERC2309 Test05BurnInsideABatchLeavesNeighbours Result")
	s.T().Logf("\tBurned %s (tx %s, gas %d): ownerOf now %v; 108, 110, 111 kept, balance %s", tokenID, hash, receipt.GasUsed, erc721.ErrNonexistentToken, balance)
}

func (s *ERC2309Suite) Test06BurnedBatchTokenCanBeMintedAgain() {
	tokenID := big.NewInt(109)
	mintData, err := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil).EncodeCall(s.holder, tokenID)
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), mintData).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "re-mint reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	transfers, err := erc721.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].From.IsZero())
	s.Require().True(transfers[0].To.Equal(s.holder))
	owner, err := s.erc2309.OwnerOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc721.NewOwnerOfRequest(s.token, tokenID))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.holder))

	s.T().Logf("ERC2309 Test06BurnedBatchTokenCanBeMintedAgain Result")
	s.T().Logf("\tToken %s re-minted to %s with a plain Transfer from the zero address (tx %s, gas %d)", tokenID, s.holder, hash, receipt.GasUsed)
}

func (s *ERC2309Suite) Test07MintingALiveBatchTokenReverts() {
	mintData, err := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil).EncodeCall(s.from, big.NewInt(104))
	s.Require().NoError(err)

	_, err = tx.NewDynamicFeeTxBuilder().Build(s.ctx, tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), mintData), s.client)
	s.Require().Error(err)
	mapped := erc721.MapRevertError(err)
	s.Require().ErrorIs(mapped, erc721.ErrInvalidSender)

	s.T().Logf("ERC2309 Test07MintingALiveBatchTokenReverts Result")
	s.T().Logf("\tmint(104) while the batch still owns it: %v", mapped)
}

func (s *ERC2309Suite) Test08MintAfterConstructionUsesTransfer() {
	tokenID := big.NewInt(112)
	mintData, err := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil).EncodeCall(s.from, tokenID)
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), mintData).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "mint reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	transfers, err := erc721.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].From.IsZero())
	s.Require().Zero(tokenID.Cmp(transfers[0].TokenId))
	batches, err := ExtractConsecutiveTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(batches)

	s.T().Logf("ERC2309 Test08MintAfterConstructionUsesTransfer Result")
	s.T().Logf("\tToken %s minted after construction with a plain Transfer (tx %s, gas %d)", tokenID, hash, receipt.GasUsed)
}

func (s *ERC2309Suite) Test09BatchAboveTheMaximumCannotDeploy() {
	code, err := encoding.Hex.Decode(s.ByteCode)
	s.Require().NoError(err)
	args, err := abi.Pack(s.Constructor.Inputs(), "too big", "BIG", big.NewInt(0), []*types.Address{s.from}, []*big.Int{big.NewInt(5001)})
	s.Require().NoError(err)

	var out string
	err = s.client.Call(s.ctx, rpc.ETHCall("create", rpc.NewCallArgs(s.from.String(), "", encoding.Hex.EncodePrefixed(append(append([]byte{}, code...), args...))), rpc.BlockTagLatest, nil, &out))
	s.Require().Error(err)
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(ok)
	var revertHex string
	s.Require().NoError(json.Unmarshal(rpcErr.Data, &revertHex))
	revert, err := encoding.Hex.Decode(revertHex)
	s.Require().NoError(err)
	exceeded := abi.NewError("ERC721ExceededMaxBatchMint", abi.NewTypes(abi.Uint256, abi.Uint256))
	selector := exceeded.Selector()
	s.Require().Equal(selector[:], revert[:4])
	vals, err := exceeded.Decode(revert)
	s.Require().NoError(err)
	s.Require().Equal("5001", fmt.Sprint(vals[0]))
	s.Require().Equal("5000", fmt.Sprint(vals[1]))

	s.T().Logf("ERC2309 Test09BatchAboveTheMaximumCannotDeploy Result")
	s.T().Logf("\tA 5001-token batch reverts the constructor with ERC721ExceededMaxBatchMint(%v, %v)", vals[0], vals[1])
}
