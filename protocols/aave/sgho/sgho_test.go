package sgho

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type SGhoSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	GHOHex              string
	SGhoHex             string
	GHOPermitName       string
	GHOPermitVersion    string
	GHOBalanceSlot      int64
	ChainID             int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64
	DepositAmount       *big.Int
	PermitAmount        *big.Int
	SimulateAmount      *big.Int
	Elapsed             uint64

	ctx    context.Context
	cancel context.CancelFunc

	client   rpc.Client
	key      *types.PrivateKey
	actor    *types.Address
	gho      *types.Address
	vault    *types.Address
	chainID  *big.Int
	startETH *big.Int

	sgho   *SGho
	erc    *erc20.ERC20
	permit *erc2612.ERC2612
}

func TestSGhoSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Aave.SGho.SGho == "" {
		t.Skip("testenv: no Aave sGHO configured for this network")
	}

	suite.Run(t, &SGhoSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		GHOHex:              c.Addresses.Protocol.Aave.SGho.GHO,
		SGhoHex:             c.Addresses.Protocol.Aave.SGho.SGho,
		GHOPermitName:       "Gho Token",
		GHOPermitVersion:    "1",
		GHOBalanceSlot:      3,
		ChainID:             c.Constant.ChainID,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      3 * time.Minute,
		LimitBuffer:         200,
		DepositAmount:       big.NewInt(3_000_000_000_000_000_000),
		PermitAmount:        big.NewInt(2_000_000_000_000_000_000),
		SimulateAmount:      big.NewInt(5_000_000_000_000_000_000),
		Elapsed:             30 * 24 * 60 * 60,
	})
}

func (s *SGhoSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.Require().NoError(bind.CheckChainID(s.ctx, s.client, uint64(s.ChainID)))
	s.sgho = NewSGho(s.client)
	s.erc = erc20.New(s.client)
	s.permit = erc2612.New(s.client)
	s.chainID = big.NewInt(int64(s.ChainID))

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.actor = core.PubkeyToAddress(s.key.PublicKey())
	s.gho, err = types.NewAddressFromHex(s.GHOHex)
	s.Require().NoError(err)
	s.vault, err = types.NewAddressFromHex(s.SGhoHex)
	s.Require().NoError(err)

	var balance string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.actor.String(), rpc.BlockTagLatest, &balance)))
	s.startETH, err = encoding.Hex.DecodeBig(balance)
	s.Require().NoError(err)
}

func (s *SGhoSuite) TearDownSuite() {
	if s.cancel != nil {
		s.cancel()
	}
	if s.client == nil || s.startETH == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var balance string
	if err := s.client.Call(ctx, rpc.ETHGetBalance("balance", s.actor.String(), rpc.BlockTagLatest, &balance)); err != nil {
		s.T().Logf("sGHO TearDownSuite: actor balance: %v", err)
		return
	}
	endETH, err := encoding.Hex.DecodeBig(balance)
	if err != nil {
		s.T().Logf("sGHO TearDownSuite: actor balance: %v", err)
		return
	}
	ghoLeft, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.gho, s.actor))
	if err != nil {
		s.T().Logf("sGHO TearDownSuite: actor GHO: %v", err)
		return
	}
	sghoLeft, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.vault, s.actor))
	if err != nil {
		s.T().Logf("sGHO TearDownSuite: actor sGHO: %v", err)
		return
	}
	s.T().Logf("sGHO TearDownSuite: actor %s ETH %s -> %s (spent %s wei), GHO %s, sGHO %s", s.actor, s.startETH, endETH, ops.BigSub(s.startETH, endETH), ghoLeft, sghoLeft)
}

func (s *SGhoSuite) Test01ReadMethods() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(latest.Number))
	req := NewSGhoRequest(s.vault)

	gho, err := s.sgho.GHO(s.ctx, opts, req)
	s.Require().NoError(err)
	asset, err := s.sgho.Asset(s.ctx, opts, erc4626.NewAssetRequest(s.vault))
	s.Require().NoError(err)
	revision, err := s.sgho.Revision(s.ctx, opts, req)
	s.Require().NoError(err)
	maxRate, err := s.sgho.MaxSafeRate(s.ctx, opts, req)
	s.Require().NoError(err)
	rate, err := s.sgho.TargetRate(s.ctx, opts, req)
	s.Require().NoError(err)
	pending, err := s.sgho.PendingTargetRate(s.ctx, opts, req)
	s.Require().NoError(err)
	supplyCap, err := s.sgho.SupplyCap(s.ctx, opts, req)
	s.Require().NoError(err)
	index, err := s.sgho.YieldIndex(s.ctx, opts, req)
	s.Require().NoError(err)
	lastUpdate, err := s.sgho.LastUpdate(s.ctx, opts, req)
	s.Require().NoError(err)
	paused, err := s.sgho.Paused(s.ctx, opts, req)
	s.Require().NoError(err)
	totalAssets, err := s.sgho.TotalAssets(s.ctx, opts, erc4626.NewTotalAssetsRequest(s.vault))
	s.Require().NoError(err)
	maxDeposit, err := s.sgho.MaxDeposit(s.ctx, opts, erc4626.NewMaxDepositRequest(s.vault, s.actor))
	s.Require().NoError(err)
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	onChain, err := s.sgho.ConvertToAssets(s.ctx, opts, erc4626.NewConvertToAssetsRequest(s.vault, ray))
	s.Require().NoError(err)
	separator, err := s.sgho.DomainSeparator(s.ctx, opts, erc2612.NewDomainSeparatorRequest(s.vault))
	s.Require().NoError(err)
	want, err := eip712.DomainSeparator(NewDomain(s.chainID, s.vault))
	s.Require().NoError(err)
	name, err := s.sgho.Name(s.ctx, opts, erc20.NewNameRequest(s.vault))
	s.Require().NoError(err)

	s.Require().True(gho.Equal(s.gho))
	s.Require().True(asset.Equal(s.gho))
	s.Require().Equal(uint64(2), revision)
	s.Require().Equal("5000", maxRate.String())
	s.Require().LessOrEqual(rate.Cmp(maxRate), 0)
	s.Require().False(paused)
	s.Require().Equal(DomainName, name)
	s.Require().True(separator.Equal(want))
	s.Require().LessOrEqual(lastUpdate.Uint64(), latest.Timestamp)
	s.Require().GreaterOrEqual(index.Cmp(ray), 0)
	projected, err := NewYieldCheckpoint(index, lastUpdate, rate).IndexAt(new(big.Int).SetUint64(latest.Timestamp))
	s.Require().NoError(err)
	s.Require().Zero(projected.Cmp(onChain), "IndexAt %s, convertToAssets(RAY) %s", projected, onChain)

	s.T().Logf("sGHO Test01ReadMethods Result at block %d (%d)", latest.Number, latest.Timestamp)
	s.T().Logf("\tGHO %s, revision %d, paused %t", gho, revision, paused)
	s.T().Logf("\ttarget rate %s bps (max %s), pending %s at %s (scheduled %t)", rate, maxRate, pending.Rate, pending.EffectiveAt, pending.Scheduled())
	s.T().Logf("\tyield index %s at %s, now %s (IndexAt matches convertToAssets(RAY))", index, lastUpdate, projected)
	s.T().Logf("\ttotal assets %s GHO wei, supply cap %s GHO, max deposit %s", totalAssets, supplyCap, maxDeposit)
	s.T().Logf("\tdomain separator %s", separator)
}

func (s *SGhoSuite) Test02CallsMapReverts() {
	from := bind.NewCallOptions().WithFrom(s.actor)
	past := big.NewInt(time.Now().Add(-time.Hour).Unix())
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	nonce, err := s.permit.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.gho, s.actor))
	s.Require().NoError(err)
	ghoDomain := eip712.NewDomain(s.GHOPermitName, s.GHOPermitVersion, s.chainID, s.gho, nil)
	held, err := s.erc.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.gho, s.actor))
	s.Require().NoError(err)
	over := ops.BigAdd(held, s.SimulateAmount)

	expired, err := erc2612.NewPermit(s.actor, s.vault, over, nonce, past).Sign(ghoDomain, s.key)
	s.Require().NoError(err)
	_, noAllowance := s.sgho.CallDepositWithPermit(s.ctx, from, NewDepositWithPermitRequest(s.vault, over, s.actor, past, expired))
	valid, err := erc2612.NewPermit(s.actor, s.vault, over, nonce, deadline).Sign(ghoDomain, s.key)
	s.Require().NoError(err)
	_, noBalance := s.sgho.CallDepositWithPermit(s.ctx, from, NewDepositWithPermitRequest(s.vault, over, s.actor, deadline, valid))
	shares, err := s.erc.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.vault, s.actor))
	s.Require().NoError(err)
	_, overRedeem := s.sgho.CallRedeem(s.ctx, from, erc4626.NewRedeemRequest(s.vault, ops.BigAdd(shares, big.NewInt(1)), s.actor, s.actor))

	s.Require().ErrorIs(noAllowance, ErrUnknown)
	s.Require().ErrorContains(noAllowance, "panic code 0x11")
	s.Require().ErrorIs(noBalance, ErrUnknown)
	s.Require().ErrorContains(noBalance, "panic code 0x11")
	s.Require().ErrorIs(overRedeem, erc4626.ErrExceededMaxRedeem)

	s.T().Logf("sGHO Test02CallsMapReverts Result from %s", s.actor)
	s.T().Logf("\tdepositWithPermit with an expired permit (swallowed, GHO allowance underflows): %v", noAllowance)
	s.T().Logf("\tdepositWithPermit with a valid permit and %s GHO held (GHO balance underflows): %v", held, noBalance)
	s.T().Logf("\tredeem more shares than held: %v", overRedeem)
}

func (s *SGhoSuite) Test03SimulateDepositAccrueRedeem() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	head := encoding.Hex.EncodeUint64(latest.Number)
	opts := bind.NewCallOptions().WithBlock(head)
	index, err := s.sgho.YieldIndex(s.ctx, opts, NewSGhoRequest(s.vault))
	s.Require().NoError(err)
	lastUpdate, err := s.sgho.LastUpdate(s.ctx, opts, NewSGhoRequest(s.vault))
	s.Require().NoError(err)
	rate, err := s.sgho.TargetRate(s.ctx, opts, NewSGhoRequest(s.vault))
	s.Require().NoError(err)

	balanceKey, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256), s.actor, big.NewInt(s.GHOBalanceSlot))
	s.Require().NoError(err)
	var slot [32]byte
	copy(slot[:], core.Keccak256(balanceKey).Bytes())
	var amount [32]byte
	s.SimulateAmount.FillBytes(amount[:])
	override := rpc.NewStateOverride().WithStateDiff(s.gho, slot, amount)

	depositAt := latest.Timestamp + 12
	redeemAt := depositAt + s.Elapsed
	approve, err := erc20.EncodeApprove(s.vault, s.SimulateAmount)
	s.Require().NoError(err)
	deposit, err := erc4626.EncodeDeposit(s.SimulateAmount, s.actor)
	s.Require().NoError(err)
	from := s.actor.String()
	vaultHex := s.vault.String()
	payload := rpc.NewSimulateRequest(
		*rpc.NewSimulateBlock(
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(approve)).WithTo(s.gho.String()),
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(deposit)).WithTo(vaultHex),
		).WithBlockOverrides(rpc.NewBlockOverrides().WithTime(depositAt)).WithStateOverrides(override),
	)
	var first []rpc.SimulatedBlock
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHSimulateV1("simulate", payload, head, &first)))
	s.Require().Len(first, 1)
	s.Require().Len(first[0].Calls, 2)
	s.Require().True(first[0].Calls[0].Status, "approve: %v", first[0].Calls[0].Error)
	s.Require().True(first[0].Calls[1].Status, "deposit: %v", first[0].Calls[1].Error)
	deposits, err := erc4626.ExtractDeposits(first[0].Calls[1].Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	shares := deposits[0].Shares
	s.Require().Zero(deposits[0].Assets.Cmp(s.SimulateAmount))

	redeem, err := erc4626.EncodeRedeem(shares, s.actor, s.actor)
	s.Require().NoError(err)
	payload.BlockStateCalls = append(payload.BlockStateCalls, *rpc.NewSimulateBlock(
		*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(redeem)).WithTo(vaultHex),
	).WithBlockOverrides(rpc.NewBlockOverrides().WithTime(redeemAt)))
	var blocks []rpc.SimulatedBlock
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHSimulateV1("simulate", payload, head, &blocks)))
	s.Require().Len(blocks, 2)
	s.Require().True(blocks[1].Calls[0].Status, "redeem: %v", blocks[1].Calls[0].Error)
	withdrawals, err := erc4626.ExtractWithdrawals(blocks[1].Calls[0].Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawals, 1)
	s.Require().Zero(withdrawals[0].Shares.Cmp(shares))
	s.Require().Positive(ops.BigSub(withdrawals[0].Assets, s.SimulateAmount).Sign())

	later, err := NewYieldCheckpoint(index, lastUpdate, rate).IndexAt(new(big.Int).SetUint64(redeemAt))
	s.Require().NoError(err)
	expected := new(big.Int).Div(new(big.Int).Mul(shares, later), new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil))
	s.Require().LessOrEqual(new(big.Int).Abs(ops.BigSub(expected, withdrawals[0].Assets)).Uint64(), uint64(1), "IndexAt payout %s, redeemed %s", expected, withdrawals[0].Assets)

	s.T().Logf("sGHO Test03SimulateDepositAccrueRedeem Result from block %d at %d", latest.Number, latest.Timestamp)
	s.T().Logf("\tBlock %d at %d: approve gas %d, deposit %s GHO -> %s shares gas %d", blocks[0].Number, blocks[0].Timestamp, blocks[0].Calls[0].GasUsed, s.SimulateAmount, shares, blocks[0].Calls[1].GasUsed)
	s.T().Logf("\tBlock %d at %d (+%ds): redeem %s shares -> %s GHO gas %d, yield %s at %s bps, IndexAt payout %s", blocks[1].Number, blocks[1].Timestamp, s.Elapsed, withdrawals[0].Shares, withdrawals[0].Assets, blocks[1].Calls[0].GasUsed, ops.BigSub(withdrawals[0].Assets, s.SimulateAmount), rate, expected)
}

func (s *SGhoSuite) Test04SimulateDepositWithPermit() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	head := encoding.Hex.EncodeUint64(latest.Number)
	opts := bind.NewCallOptions().WithBlock(head)
	nonce, err := s.permit.Nonces(s.ctx, opts, erc2612.NewNoncesRequest(s.gho, s.actor))
	s.Require().NoError(err)
	preview, err := s.sgho.PreviewDeposit(s.ctx, opts, erc4626.NewPreviewDepositRequest(s.vault, s.SimulateAmount))
	s.Require().NoError(err)
	deadline := new(big.Int).SetUint64(latest.Timestamp + 3600)
	sig, err := erc2612.NewPermit(s.actor, s.vault, s.SimulateAmount, nonce, deadline).Sign(eip712.NewDomain(s.GHOPermitName, s.GHOPermitVersion, s.chainID, s.gho, nil), s.key)
	s.Require().NoError(err)
	req := NewDepositWithPermitRequest(s.vault, s.SimulateAmount, s.actor, deadline, sig)

	balanceKey, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256), s.actor, big.NewInt(s.GHOBalanceSlot))
	s.Require().NoError(err)
	var slot [32]byte
	copy(slot[:], core.Keccak256(balanceKey).Bytes())
	var amount [32]byte
	s.SimulateAmount.FillBytes(amount[:])
	override := rpc.NewStateOverride().WithStateDiff(s.gho, slot, amount)

	shares, err := s.sgho.CallDepositWithPermit(s.ctx, bind.NewCallOptions().WithFrom(s.actor).WithBlock(head).WithStateOverride(override), req)
	s.Require().NoError(err)
	s.Require().Zero(shares.Cmp(preview), "depositWithPermit %s shares, previewDeposit %s", shares, preview)

	data, err := EncodeDepositWithPermit(s.SimulateAmount, s.actor, deadline, sig)
	s.Require().NoError(err)
	payload := rpc.NewSimulateRequest(
		*rpc.NewSimulateBlock(
			*rpc.NewCallArgs(s.actor.String(), "", encoding.Hex.EncodePrefixed(data)).WithTo(s.vault.String()),
		).WithStateOverrides(override),
	)
	var blocks []rpc.SimulatedBlock
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHSimulateV1("simulate", payload, head, &blocks)))
	s.Require().Len(blocks, 1)
	s.Require().True(blocks[0].Calls[0].Status, "depositWithPermit: %v", blocks[0].Calls[0].Error)
	deposits, err := erc4626.ExtractDeposits(blocks[0].Calls[0].Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().True(deposits[0].Owner.Equal(s.actor))
	s.Require().Zero(deposits[0].Assets.Cmp(s.SimulateAmount))
	approvals, err := erc20.ExtractApprovals(blocks[0].Calls[0].Logs)
	s.Require().NoError(err)
	s.Require().NotEmpty(approvals)

	s.T().Logf("sGHO Test04SimulateDepositWithPermit Result from block %d", latest.Number)
	s.T().Logf("\teth_call depositWithPermit %s GHO -> %s shares (previewDeposit %s)", s.SimulateAmount, shares, preview)
	s.T().Logf("\teth_simulateV1 gas %d, %d Approval and %d Deposit logs", blocks[0].Calls[0].GasUsed, len(approvals), len(deposits))
}

func (s *SGhoSuite) Test05ApproveAndDeposit() {
	allowance, err := s.erc.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.gho, s.actor, s.vault))
	s.Require().NoError(err)
	if allowance.Cmp(s.DepositAmount) < 0 {
		signed, err := s.erc.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(s.gho, s.vault, s.DepositAmount))
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "approve reverted")
		s.T().Logf("sGHO Test05ApproveAndDeposit approve tx %s (block %d, gas used %d)", hash, receipt.BlockNumber, receipt.GasUsed)
	}
	req := erc4626.NewDepositRequest(s.vault, s.DepositAmount, s.actor)
	_, err = s.sgho.CallDeposit(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req)
	s.Require().NoError(err)

	signed, err := s.sgho.Deposit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "deposit reverted")
	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	sharesBefore, err := s.erc.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.vault, s.actor))
	s.Require().NoError(err)
	sharesAfter, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.vault, s.actor))
	s.Require().NoError(err)
	deposits, err := erc4626.ExtractDeposits(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().True(deposits[0].Owner.Equal(s.actor))
	s.Require().Zero(deposits[0].Assets.Cmp(s.DepositAmount))
	s.Require().Zero(ops.BigSub(sharesAfter, sharesBefore).Cmp(deposits[0].Shares))
	index, err := s.sgho.YieldIndex(s.ctx, after, NewSGhoRequest(s.vault))
	s.Require().NoError(err)
	lastUpdate, err := s.sgho.LastUpdate(s.ctx, after, NewSGhoRequest(s.vault))
	s.Require().NoError(err)
	updates, err := ExtractYieldUpdated(receipt.Logs)
	s.Require().NoError(err)

	s.T().Logf("sGHO Test05ApproveAndDeposit Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tDeposited %s GHO -> %s sGHO, sGHO %s -> %s, yield index %s at %s, %d YieldUpdated", deposits[0].Assets, deposits[0].Shares, sharesBefore, sharesAfter, index, lastUpdate, len(updates))
}

func (s *SGhoSuite) Test06DepositWithPermit() {
	nonce, err := s.permit.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.gho, s.actor))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	sig, err := erc2612.NewPermit(s.actor, s.vault, s.PermitAmount, nonce, deadline).Sign(eip712.NewDomain(s.GHOPermitName, s.GHOPermitVersion, s.chainID, s.gho, nil), s.key)
	s.Require().NoError(err)
	req := NewDepositWithPermitRequest(s.vault, s.PermitAmount, s.actor, deadline, sig)
	preview, err := s.sgho.CallDepositWithPermit(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req)
	s.Require().NoError(err)

	signed, err := s.sgho.DepositWithPermit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "depositWithPermit reverted")
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	nonceAfter, err := s.permit.Nonces(s.ctx, after, erc2612.NewNoncesRequest(s.gho, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(ops.BigSub(nonceAfter, nonce).Cmp(big.NewInt(1)))
	allowance, err := s.erc.Allowance(s.ctx, after, erc20.NewAllowanceRequest(s.gho, s.actor, s.vault))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Sign())
	deposits, err := erc4626.ExtractDeposits(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().True(deposits[0].Owner.Equal(s.actor))
	s.Require().Zero(deposits[0].Assets.Cmp(s.PermitAmount))

	s.T().Logf("sGHO Test06DepositWithPermit Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tGHO permit nonce %s -> %s, deposited %s GHO -> %s sGHO (eth_call %s), allowance left %s", nonce, nonceAfter, deposits[0].Assets, deposits[0].Shares, preview, allowance)
}

func (s *SGhoSuite) Test07RedeemAll() {
	shares, err := s.erc.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.vault, s.actor))
	s.Require().NoError(err)
	s.Require().Positive(shares.Sign(), "actor %s holds no sGHO to redeem", s.actor)
	maxRedeem, err := s.sgho.MaxRedeem(s.ctx, nil, erc4626.NewMaxRedeemRequest(s.vault, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(maxRedeem.Cmp(shares))
	req := erc4626.NewRedeemRequest(s.vault, shares, s.actor, s.actor)
	quoted, err := s.sgho.CallRedeem(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req)
	s.Require().NoError(err)

	signed, err := s.sgho.Redeem(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "redeem reverted")
	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	preview, err := s.sgho.PreviewRedeem(s.ctx, before, erc4626.NewPreviewRedeemRequest(s.vault, shares))
	s.Require().NoError(err)
	ghoBefore, err := s.erc.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.gho, s.actor))
	s.Require().NoError(err)
	ghoAfter, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.gho, s.actor))
	s.Require().NoError(err)
	sharesAfter, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.vault, s.actor))
	s.Require().NoError(err)
	withdrawals, err := erc4626.ExtractWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawals, 1)
	s.Require().Zero(withdrawals[0].Shares.Cmp(shares))
	s.Require().GreaterOrEqual(withdrawals[0].Assets.Cmp(preview), 0)
	s.Require().Zero(ops.BigSub(ghoAfter, ghoBefore).Cmp(withdrawals[0].Assets))
	s.Require().Zero(sharesAfter.Sign())

	s.T().Logf("sGHO Test07RedeemAll Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tRedeemed %s sGHO -> %s GHO (eth_call %s, previewRedeem at block-1 %s), GHO %s -> %s", withdrawals[0].Shares, withdrawals[0].Assets, quoted, preview, ghoBefore, ghoAfter)
}
