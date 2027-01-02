package kinetiq

import (
	"context"
	"math/big"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type KinetiqSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	StakingManagerHex   string
	ChainID             int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64
	ERC20StorageSlot    string
	StakeAmount         *big.Int
	GasReserve          *big.Int

	ctx    context.Context
	cancel context.CancelFunc

	client     rpc.Client
	key        *types.PrivateKey
	actor      *types.Address
	manager    *types.Address
	khype      *types.Address
	accountant *types.Address
	pool       *types.Address
	startHYPE  *big.Int

	staking *StakingManager
	prices  *StakingAccountant
	instant *InstantUnstakePool
	token   *erc20.ERC20
}

func TestKinetiqSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Kinetiq.StakingManager == "" {
		t.Skip("testenv: no Kinetiq StakingManager configured for this network")
	}

	suite.Run(t, &KinetiqSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		StakingManagerHex:   c.Addresses.Protocol.Kinetiq.StakingManager,
		ChainID:             c.Constant.ChainID,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      2 * time.Minute,
		LimitBuffer:         150,
		ERC20StorageSlot:    "0x52c63247e1f47db19d5ce0460030c497f067ca4cebf71ba98eeadabe20bace00",
		StakeAmount:         big.NewInt(5_000_000_000_000_000_000),
		GasReserve:          big.NewInt(20_000_000_000_000_000),
	})
}

func (s *KinetiqSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.Require().NoError(bind.CheckChainID(s.ctx, s.client, uint64(s.ChainID)))
	s.staking = NewStakingManager(s.client)
	s.prices = NewStakingAccountant(s.client)
	s.instant = NewInstantUnstakePool(s.client)
	s.token = erc20.New(s.client)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.actor = core.PubkeyToAddress(s.key.PublicKey())
	s.manager, err = types.NewAddressFromHex(s.StakingManagerHex)
	s.Require().NoError(err)
	req := NewStakingManagerRequest(s.manager)
	s.khype, err = s.staking.Token(s.ctx, nil, req)
	s.Require().NoError(err)
	s.accountant, err = s.staking.StakingAccountant(s.ctx, nil, req)
	s.Require().NoError(err)
	s.pool, err = s.staking.InstantUnstakePool(s.ctx, nil, req)
	s.Require().NoError(err)

	var balance string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.actor.String(), rpc.BlockTagLatest, &balance)))
	s.startHYPE, err = encoding.Hex.DecodeBig(balance)
	s.Require().NoError(err)
}

func (s *KinetiqSuite) TearDownSuite() {
	if s.cancel != nil {
		s.cancel()
	}
	if s.client == nil || s.startHYPE == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var balance string
	if err := s.client.Call(ctx, rpc.ETHGetBalance("balance", s.actor.String(), rpc.BlockTagLatest, &balance)); err != nil {
		s.T().Logf("Kinetiq TearDownSuite: actor balance: %v", err)
		return
	}
	endHYPE, err := encoding.Hex.DecodeBig(balance)
	if err != nil {
		s.T().Logf("Kinetiq TearDownSuite: actor balance: %v", err)
		return
	}
	held, err := s.token.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.khype, s.actor))
	if err != nil {
		s.T().Logf("Kinetiq TearDownSuite: kHYPE balance: %v", err)
		return
	}
	next, err := s.staking.NextWithdrawalID(ctx, nil, NewUserRequest(s.manager, s.actor))
	if err != nil {
		s.T().Logf("Kinetiq TearDownSuite: withdrawals: %v", err)
		return
	}
	s.T().Logf("Kinetiq TearDownSuite: actor %s kHYPE %s, %s withdrawals queued so far", s.actor, held, next)
	s.T().Logf("Kinetiq TearDownSuite: actor HYPE %s -> %s (change %s wei)", s.startHYPE, endHYPE, ops.BigSub(endHYPE, s.startHYPE))
}

func (s *KinetiqSuite) Test01ReadMethods() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(latest.Number))
	req := NewStakingManagerRequest(s.manager)

	minStake, err := s.staking.MinStakeAmount(s.ctx, opts, req)
	s.Require().NoError(err)
	maxStake, err := s.staking.MaxStakeAmount(s.ctx, opts, req)
	s.Require().NoError(err)
	minWithdrawal, err := s.staking.MinWithdrawalAmount(s.ctx, opts, req)
	s.Require().NoError(err)
	limit, err := s.staking.StakingLimit(s.ctx, opts, req)
	s.Require().NoError(err)
	delay, err := s.staking.WithdrawalDelay(s.ctx, opts, req)
	s.Require().NoError(err)
	quickDelay, err := s.staking.QuickWithdrawalDelay(s.ctx, opts, req)
	s.Require().NoError(err)
	feeRate, err := s.staking.UnstakeFeeRate(s.ctx, opts, req)
	s.Require().NoError(err)
	staked, err := s.staking.TotalStaked(s.ctx, opts, req)
	s.Require().NoError(err)
	claimed, err := s.staking.TotalClaimed(s.ctx, opts, req)
	s.Require().NoError(err)
	queued, err := s.staking.TotalQueuedWithdrawals(s.ctx, opts, req)
	s.Require().NoError(err)
	buffer, err := s.staking.HYPEBuffer(s.ctx, opts, req)
	s.Require().NoError(err)
	target, err := s.staking.TargetBuffer(s.ctx, opts, req)
	s.Require().NoError(err)
	stakingPaused, err := s.staking.StakingPaused(s.ctx, opts, req)
	s.Require().NoError(err)
	withdrawalPaused, err := s.staking.WithdrawalPaused(s.ctx, opts, req)
	s.Require().NoError(err)
	whitelist, err := s.staking.WhitelistEnabled(s.ctx, opts, req)
	s.Require().NoError(err)
	listed, err := s.staking.IsWhitelisted(s.ctx, opts, NewUserRequest(s.manager, s.actor))
	s.Require().NoError(err)
	next, err := s.staking.NextWithdrawalID(s.ctx, opts, NewUserRequest(s.manager, s.actor))
	s.Require().NoError(err)
	name, err := s.token.Name(s.ctx, opts, erc20.NewNameRequest(s.khype))
	s.Require().NoError(err)
	symbol, err := s.token.Symbol(s.ctx, opts, erc20.NewSymbolRequest(s.khype))
	s.Require().NoError(err)
	decimals, err := s.token.Decimals(s.ctx, opts, erc20.NewDecimalsRequest(s.khype))
	s.Require().NoError(err)
	supply, err := s.token.TotalSupply(s.ctx, opts, erc20.NewTotalSupplyRequest(s.khype))
	s.Require().NoError(err)
	held, err := s.token.BalanceOf(s.ctx, opts, erc20.NewBalanceOfRequest(s.khype, s.actor))
	s.Require().NoError(err)

	s.Require().Equal(uint8(18), decimals)
	s.Require().Positive(minStake.Sign())
	s.Require().Positive(delay.Sign())
	s.Require().LessOrEqual(quickDelay.Cmp(delay), 0)
	s.Require().LessOrEqual(claimed.Cmp(staked), 0)
	s.Require().Positive(supply.Sign())
	s.Require().False(s.pool.IsZero())

	s.T().Logf("Kinetiq Test01ReadMethods Result from block %d", latest.Number)
	s.T().Logf("\t%s (%s) %s at %s, supply %s; accountant %s, pool %s", name, symbol, s.khype, s.manager, supply, s.accountant, s.pool)
	s.T().Logf("\tstake min %s max %s limit %s, withdrawal min %s delay %ss (quick %ss), unstake fee %s bps", minStake, maxStake, limit, minWithdrawal, delay, quickDelay, feeRate)
	s.T().Logf("\tstaked %s claimed %s queued %s, buffer %s of %s", staked, claimed, queued, buffer, target)
	s.T().Logf("\tpaused staking %t withdrawals %t, whitelist %t (actor %t), actor holds %s kHYPE with %s withdrawals so far", stakingPaused, withdrawalPaused, whitelist, listed, held, next)
}

func (s *KinetiqSuite) Test02AccountantAndPool() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(latest.Number))
	accountantReq := NewStakingAccountantRequest(s.accountant)
	poolReq := NewInstantUnstakePoolRequest(s.pool)

	minted, err := s.prices.HYPEToKHYPE(s.ctx, opts, NewAmountRequest(s.accountant, s.StakeAmount))
	s.Require().NoError(err)
	worth, err := s.prices.KHYPEToHYPE(s.ctx, opts, NewAmountRequest(s.accountant, minted))
	s.Require().NoError(err)
	staked, err := s.prices.AccountantTotalStaked(s.ctx, opts, accountantReq)
	s.Require().NoError(err)
	claimed, err := s.prices.AccountantTotalClaimed(s.ctx, opts, accountantReq)
	s.Require().NoError(err)
	rewards, err := s.prices.TotalRewards(s.ctx, opts, accountantReq)
	s.Require().NoError(err)
	slashing, err := s.prices.TotalSlashing(s.ctx, opts, accountantReq)
	s.Require().NoError(err)
	feeRate, err := s.instant.InstantUnstakeFeeRate(s.ctx, opts, poolReq)
	s.Require().NoError(err)
	burnBps, err := s.instant.FeeDistributionBurnBps(s.ctx, opts, poolReq)
	s.Require().NoError(err)
	buffer, err := s.instant.InstantUnstakeBuffer(s.ctx, opts, poolReq)
	s.Require().NoError(err)
	quote, err := s.instant.PreviewInstantUnstake(s.ctx, opts, NewAmountRequest(s.pool, minted))
	s.Require().NoError(err)
	postFee, err := s.prices.KHYPEToHYPE(s.ctx, opts, NewAmountRequest(s.accountant, ops.BigSub(minted, quote.KHYPEFee)))
	s.Require().NoError(err)

	s.Require().Positive(minted.Sign())
	s.Require().LessOrEqual(new(big.Int).Abs(ops.BigSub(worth, s.StakeAmount)).Cmp(big.NewInt(2)), 0)
	s.Require().Zero(quote.FeeRateBps.Cmp(feeRate))
	s.Require().Zero(quote.KHYPEFee.Cmp(new(big.Int).Div(ops.BigMul(minted, feeRate), big.NewInt(10_000))))
	s.Require().Zero(quote.HYPEAmount.Cmp(postFee))
	s.Require().Equal(buffer.Cmp(quote.HYPEAmount) >= 0, quote.BufferSufficient)

	s.T().Logf("Kinetiq Test02AccountantAndPool Result from block %d", latest.Number)
	s.T().Logf("\t%s HYPE wei mints %s kHYPE, worth %s back; staked %s claimed %s rewards %s slashing %s", s.StakeAmount, minted, worth, staked, claimed, rewards, slashing)
	s.T().Logf("\tinstant unstake fee %s bps (burn %s bps), buffer %s; %s kHYPE pays %s wei after a %s kHYPE fee, covered %t", feeRate, burnBps, buffer, minted, quote.HYPEAmount, quote.KHYPEFee, quote.BufferSufficient)
}

func (s *KinetiqSuite) Test03CallsMapReverts() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	head := encoding.Hex.EncodeUint64(latest.Number)
	opts := bind.NewCallOptions().WithFrom(s.actor).WithBlock(head)
	funded := bind.NewCallOptions().WithFrom(s.actor).WithBlock(head).WithStateOverride(rpc.NewStateOverride().WithBalance(s.actor, ops.BigMul(s.StakeAmount, big.NewInt(2))))
	held, err := s.token.BalanceOf(s.ctx, opts, erc20.NewBalanceOfRequest(s.khype, s.actor))
	s.Require().NoError(err)
	next, err := s.staking.NextWithdrawalID(s.ctx, opts, NewUserRequest(s.manager, s.actor))
	s.Require().NoError(err)

	below := s.staking.CallStake(s.ctx, funded, NewStakeRequest(s.manager, big.NewInt(1_000_000_000_000_000_000)))
	s.Require().ErrorIs(below, ErrBelowMinimum)
	zeroQueue := s.staking.CallQueueWithdrawal(s.ctx, opts, NewQueueWithdrawalRequest(s.manager, big.NewInt(0)))
	s.Require().ErrorIs(zeroQueue, ErrInvalidAmount)
	tooMuch := s.staking.CallQueueWithdrawal(s.ctx, opts, NewQueueWithdrawalRequest(s.manager, ops.BigAdd(held, big.NewInt(1))))
	s.Require().ErrorIs(tooMuch, ErrInsufficientTokenBalance)
	missing := s.staking.CallConfirmWithdrawal(s.ctx, opts, NewConfirmWithdrawalRequest(s.manager, next))
	s.Require().ErrorIs(missing, ErrInvalidWithdrawal)
	instant := s.staking.CallInstantUnstake(s.ctx, opts, NewInstantUnstakeRequest(s.manager, ops.BigAdd(held, big.NewInt(1)), big.NewInt(0)))
	s.Require().ErrorIs(instant, ErrInsufficientTokenBalance)

	s.T().Logf("Kinetiq Test03CallsMapReverts Result from block %d", latest.Number)
	s.T().Logf("\tstake 1 HYPE: %v", below)
	s.T().Logf("\tqueueWithdrawal 0: %v", zeroQueue)
	s.T().Logf("\tqueueWithdrawal %s kHYPE over the balance: %v", ops.BigAdd(held, big.NewInt(1)), tooMuch)
	s.T().Logf("\tconfirmWithdrawal %s not queued yet: %v", next, missing)
	s.T().Logf("\tinstantUnstake over the balance: %v", instant)
}

func (s *KinetiqSuite) Test04SimulateStakeAndUnstake() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	head := encoding.Hex.EncodeUint64(latest.Number)
	base, err := encoding.Hex.DecodeBig(s.ERC20StorageSlot)
	s.Require().NoError(err)
	balanceSlot := core.Keccak256(slices.Concat(make([]byte, 12), s.actor.Bytes(), base.FillBytes(make([]byte, 32)))).Array()
	ownerSlot := core.Keccak256(slices.Concat(make([]byte, 12), s.actor.Bytes(), ops.BigAdd(base, big.NewInt(1)).FillBytes(make([]byte, 32))))
	allowanceSlot := core.Keccak256(slices.Concat(make([]byte, 12), s.manager.Bytes(), ownerSlot.Bytes())).Array()
	minted, err := s.prices.HYPEToKHYPE(s.ctx, bind.NewCallOptions().WithBlock(head), NewAmountRequest(s.accountant, s.StakeAmount))
	s.Require().NoError(err)
	amount := [32]byte(minted.FillBytes(make([]byte, 32)))

	funded := bind.NewCallOptions().WithFrom(s.actor).WithBlock(head).WithStateOverride(rpc.NewStateOverride().WithBalance(s.actor, ops.BigMul(s.StakeAmount, big.NewInt(2))))
	s.Require().NoError(s.staking.CallStake(s.ctx, funded, NewStakeRequest(s.manager, s.StakeAmount)))
	holding := rpc.NewStateOverride().WithStateDiff(s.khype, balanceSlot, amount)
	held := bind.NewCallOptions().WithFrom(s.actor).WithBlock(head).WithStateOverride(holding)
	balance, err := s.token.BalanceOf(s.ctx, held, erc20.NewBalanceOfRequest(s.khype, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(balance.Cmp(minted))
	unapproved := s.staking.CallQueueWithdrawal(s.ctx, held, NewQueueWithdrawalRequest(s.manager, minted))
	s.Require().ErrorIs(unapproved, erc20.ErrInsufficientAllowance)
	approved := bind.NewCallOptions().WithFrom(s.actor).WithBlock(head).WithStateOverride(rpc.NewStateOverride().WithStateDiff(s.khype, balanceSlot, amount).WithStateDiff(s.khype, allowanceSlot, amount))
	allowance, err := s.token.Allowance(s.ctx, approved, erc20.NewAllowanceRequest(s.khype, s.actor, s.manager))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Cmp(minted))
	s.Require().NoError(s.staking.CallQueueWithdrawal(s.ctx, approved, NewQueueWithdrawalRequest(s.manager, minted)))
	quote, err := s.instant.PreviewInstantUnstake(s.ctx, bind.NewCallOptions().WithBlock(head), NewAmountRequest(s.pool, minted))
	s.Require().NoError(err)
	s.Require().NoError(s.staking.CallInstantUnstake(s.ctx, approved, NewInstantUnstakeRequest(s.manager, minted, quote.HYPEAmount)))
	short := s.staking.CallInstantUnstake(s.ctx, approved, NewInstantUnstakeRequest(s.manager, minted, ops.BigAdd(quote.HYPEAmount, big.NewInt(1))))
	s.Require().ErrorIs(short, ErrOutputBelowMinimum)

	s.T().Logf("Kinetiq Test04SimulateStakeAndUnstake Result from block %d", latest.Number)
	s.T().Logf("\tstake %s wei with the balance overridden: ok, mints %s kHYPE", s.StakeAmount, minted)
	s.T().Logf("\tqueueWithdrawal %s kHYPE held but not approved: %v", minted, unapproved)
	s.T().Logf("\tqueueWithdrawal with balance and allowance overridden: ok")
	s.T().Logf("\tinstantUnstake for the quoted %s wei: ok; one wei more: %v", quote.HYPEAmount, short)
}

func (s *KinetiqSuite) Test05Stake() {
	var balance string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.actor.String(), rpc.BlockTagLatest, &balance)))
	held, err := encoding.Hex.DecodeBig(balance)
	s.Require().NoError(err)
	if held.Cmp(ops.BigAdd(s.StakeAmount, s.GasReserve)) < 0 {
		s.T().Skipf("actor %s holds %s wei, stake needs %s plus gas", s.actor, held, s.StakeAmount)
	}
	req := NewStakeRequest(s.manager, s.StakeAmount)
	s.Require().NoError(s.staking.CallStake(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))
	quoted, err := s.prices.HYPEToKHYPE(s.ctx, nil, NewAmountRequest(s.accountant, s.StakeAmount))
	s.Require().NoError(err)

	signed, err := s.staking.Stake(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "stake reverted")
	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	khypeBefore, err := s.token.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.khype, s.actor))
	s.Require().NoError(err)
	khypeAfter, err := s.token.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.khype, s.actor))
	s.Require().NoError(err)
	stakes, err := ExtractStakeReceived(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(stakes, 1)
	s.Require().True(stakes[0].Staker.Equal(s.actor))
	s.Require().Zero(stakes[0].Amount.Cmp(s.StakeAmount))
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].From.IsZero())
	s.Require().True(transfers[0].To.Equal(s.actor))
	s.Require().Zero(ops.BigSub(khypeAfter, khypeBefore).Cmp(transfers[0].Value))
	s.Require().LessOrEqual(new(big.Int).Abs(ops.BigSub(transfers[0].Value, quoted)).Cmp(big.NewInt(1)), 0)

	s.T().Logf("Kinetiq Test05Stake Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tstaked %s wei for %s kHYPE (quoted %s), kHYPE %s -> %s", s.StakeAmount, transfers[0].Value, quoted, khypeBefore, khypeAfter)
}

func (s *KinetiqSuite) Test06QueueWithdrawal() {
	held, err := s.token.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.khype, s.actor))
	s.Require().NoError(err)
	if held.Sign() == 0 {
		s.T().Skipf("actor %s holds no kHYPE to withdraw", s.actor)
	}
	opts := bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer))
	allowance, err := s.token.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.khype, s.actor, s.manager))
	s.Require().NoError(err)
	if allowance.Cmp(held) < 0 {
		approve, err := s.token.Approve(s.ctx, opts, erc20.NewApproveRequest(s.khype, s.manager, held))
		s.Require().NoError(err)
		approveHash, err := approve.Hash()
		s.Require().NoError(err)
		approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(approveReceipt.Status, "approve reverted")
		s.T().Logf("\tapprove Tx %s (block %d, gas used %d, fee %s wei)", approveHash, approveReceipt.BlockNumber, approveReceipt.GasUsed, ops.BigMul(approveReceipt.EffectiveGasPrice, new(big.Int).SetUint64(approveReceipt.GasUsed)))
	}
	next, err := s.staking.NextWithdrawalID(s.ctx, nil, NewUserRequest(s.manager, s.actor))
	s.Require().NoError(err)
	req := NewQueueWithdrawalRequest(s.manager, held)
	s.Require().NoError(s.staking.CallQueueWithdrawal(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))

	signed, err := s.staking.QueueWithdrawal(s.ctx, opts, req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "queueWithdrawal reverted")
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	withdrawal, err := s.staking.WithdrawalRequest(s.ctx, after, NewWithdrawalIDRequest(s.manager, s.actor, next))
	s.Require().NoError(err)
	delay, err := s.staking.WithdrawalDelay(s.ctx, after, NewStakingManagerRequest(s.manager))
	s.Require().NoError(err)
	remaining, err := s.token.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.khype, s.actor))
	s.Require().NoError(err)
	queued, err := ExtractWithdrawalQueued(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(queued, 1)
	s.Require().True(queued[0].User.Equal(s.actor))
	s.Require().Zero(queued[0].WithdrawalID.Cmp(next))
	s.Require().Zero(ops.BigAdd(queued[0].KHYPEAmount, queued[0].FeeAmount).Cmp(held))
	s.Require().Zero(withdrawal.HYPEAmount.Cmp(queued[0].HYPEAmount))
	s.Require().Zero(withdrawal.KHYPEAmount.Cmp(queued[0].KHYPEAmount))
	s.Require().Zero(withdrawal.KHYPEFee.Cmp(queued[0].FeeAmount))
	s.Require().Zero(remaining.Sign())

	s.T().Logf("Kinetiq Test06QueueWithdrawal Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\twithdrawal %s: %s kHYPE (fee %s) for %s wei, buffer %s, confirmable from %s", next, queued[0].KHYPEAmount, queued[0].FeeAmount, queued[0].HYPEAmount, withdrawal.BufferUsed, ops.BigAdd(withdrawal.Timestamp, delay))
}

func (s *KinetiqSuite) Test07ConfirmWithdrawal() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(latest.Number))
	next, err := s.staking.NextWithdrawalID(s.ctx, opts, NewUserRequest(s.manager, s.actor))
	s.Require().NoError(err)
	delay, err := s.staking.WithdrawalDelay(s.ctx, opts, NewStakingManagerRequest(s.manager))
	s.Require().NoError(err)
	quickDelay, err := s.staking.QuickWithdrawalDelay(s.ctx, opts, NewStakingManagerRequest(s.manager))
	s.Require().NoError(err)
	now := new(big.Int).SetUint64(latest.Timestamp)
	var ready, pending *big.Int
	var withdrawal *WithdrawalRequest
	for id := big.NewInt(0); id.Cmp(next) < 0; id = ops.BigAdd(id, big.NewInt(1)) {
		w, err := s.staking.WithdrawalRequest(s.ctx, opts, NewWithdrawalIDRequest(s.manager, s.actor, id))
		s.Require().NoError(err)
		if w.HYPEAmount.Sign() == 0 {
			continue
		}
		wait := delay
		if w.BufferUsed.Cmp(w.HYPEAmount) == 0 {
			wait = quickDelay
		}
		if ops.BigAdd(w.Timestamp, wait).Cmp(now) < 0 {
			ready, withdrawal = id, w
			break
		}
		if pending == nil {
			pending = id
			s.T().Logf("\twithdrawal %s: %s wei confirmable from %s (now %s)", id, w.HYPEAmount, ops.BigAdd(w.Timestamp, wait), now)
		}
	}
	if ready == nil {
		if pending != nil {
			early := s.staking.CallConfirmWithdrawal(s.ctx, bind.NewCallOptions().WithFrom(s.actor), NewConfirmWithdrawalRequest(s.manager, pending))
			s.Require().ErrorIs(early, ErrInvalidWithdrawal)
			s.T().Skipf("withdrawal %s is still in its delay: %v", pending, early)
		}
		s.T().Skipf("actor %s has no open withdrawal", s.actor)
	}
	req := NewConfirmWithdrawalRequest(s.manager, ready)
	s.Require().NoError(s.staking.CallConfirmWithdrawal(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))

	signed, err := s.staking.ConfirmWithdrawal(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "confirmWithdrawal reverted")

	confirmed, err := ExtractWithdrawalConfirmed(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(confirmed, 1)
	s.Require().True(confirmed[0].User.Equal(s.actor))
	s.Require().Zero(confirmed[0].WithdrawalID.Cmp(ready))
	s.Require().Zero(confirmed[0].Amount.Cmp(withdrawal.HYPEAmount))
	cleared, err := s.staking.WithdrawalRequest(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewWithdrawalIDRequest(s.manager, s.actor, ready))
	s.Require().NoError(err)
	s.Require().Zero(cleared.HYPEAmount.Sign())

	s.T().Logf("Kinetiq Test07ConfirmWithdrawal Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tconfirmed withdrawal %s for %s wei", ready, confirmed[0].Amount)
}
