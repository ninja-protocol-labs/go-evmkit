package safetymodule

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type SafetyModuleSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	AAVEHex             string
	StakedAaveHex       string
	AAVEPermitName      string
	AAVEPermitVersion   string
	ChainID             int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64
	StakeAmount         *big.Int
	PermitAmount        *big.Int
	SimulateAmount      *big.Int

	ctx    context.Context
	cancel context.CancelFunc

	client   rpc.Client
	key      *types.PrivateKey
	actor    *types.Address
	aaveAddr *types.Address
	stkAddr  *types.Address
	startETH *big.Int

	stk  *StakedAaveV3
	aave *erc20.ERC20
}

func TestSafetyModuleSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Aave.SafetyModule.StakedAave == "" {
		t.Skip("testenv: no Aave Safety Module configured for this network")
	}

	suite.Run(t, &SafetyModuleSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		AAVEHex:             c.Addresses.Protocol.Aave.SafetyModule.AAVE,
		StakedAaveHex:       c.Addresses.Protocol.Aave.SafetyModule.StakedAave,
		AAVEPermitName:      "Aave token V3",
		AAVEPermitVersion:   "2",
		ChainID:             c.Constant.ChainID,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      3 * time.Minute,
		LimitBuffer:         200,
		StakeAmount:         big.NewInt(30_000_000_000_000_000),
		PermitAmount:        big.NewInt(20_000_000_000_000_000),
		SimulateAmount:      big.NewInt(10_000_000_000_000_000),
	})
}

func (s *SafetyModuleSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.Require().NoError(bind.CheckChainID(s.ctx, s.client, uint64(s.ChainID)))
	s.stk = NewStakedAaveV3(s.client)
	s.aave = erc20.New(s.client)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.actor = core.PubkeyToAddress(s.key.PublicKey())
	s.aaveAddr, err = types.NewAddressFromHex(s.AAVEHex)
	s.Require().NoError(err)
	s.stkAddr, err = types.NewAddressFromHex(s.StakedAaveHex)
	s.Require().NoError(err)

	var balance string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.actor.String(), rpc.BlockTagLatest, &balance)))
	s.startETH, err = encoding.Hex.DecodeBig(balance)
	s.Require().NoError(err)
}

func (s *SafetyModuleSuite) TearDownSuite() {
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
		s.T().Logf("SafetyModule TearDownSuite: actor balance: %v", err)
		return
	}
	endETH, err := encoding.Hex.DecodeBig(balance)
	if err != nil {
		s.T().Logf("SafetyModule TearDownSuite: actor balance: %v", err)
		return
	}
	aaveLeft, err := s.aave.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.aaveAddr, s.actor))
	if err != nil {
		s.T().Logf("SafetyModule TearDownSuite: actor AAVE: %v", err)
		return
	}
	stkLeft, err := s.stk.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.stkAddr, s.actor))
	if err != nil {
		s.T().Logf("SafetyModule TearDownSuite: actor stkAAVE: %v", err)
		return
	}
	s.T().Logf("SafetyModule TearDownSuite: actor %s ETH %s -> %s (spent %s wei), AAVE %s, stkAAVE %s", s.actor, s.startETH, endETH, ops.BigSub(s.startETH, endETH), aaveLeft, stkLeft)
}

func (s *SafetyModuleSuite) Test01ReadMethods() {
	var head string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("head", &head)))
	opts := bind.NewCallOptions().WithBlock(head)
	req := NewStakedTokenRequest(s.stkAddr)
	one := big.NewInt(1_000_000_000_000_000_000)

	symbol, err := s.stk.Symbol(s.ctx, opts, erc20.NewSymbolRequest(s.stkAddr))
	s.Require().NoError(err)
	s.Require().Equal("stkAAVE", symbol)
	staked, err := s.stk.StakedToken(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().True(staked.Equal(s.aaveAddr))
	reward, err := s.stk.RewardToken(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().True(reward.Equal(s.aaveAddr))
	vault, err := s.stk.RewardsVault(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().False(vault.IsZero())
	vaultAllowance, err := s.aave.Allowance(s.ctx, opts, erc20.NewAllowanceRequest(s.aaveAddr, vault, s.stkAddr))
	s.Require().NoError(err)

	cooldown, err := s.stk.GetCooldownSeconds(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().Positive(cooldown.Sign())
	window, err := s.stk.UnstakeWindow(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().Positive(window.Sign())
	end, err := s.stk.DistributionEnd(s.ctx, opts, req)
	s.Require().NoError(err)
	lower, err := s.stk.LowerBound(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().Zero(lower.Cmp(one))
	maxSlash, err := s.stk.GetMaxSlashablePercentage(s.ctx, opts, req)
	s.Require().NoError(err)
	slashing, err := s.stk.InPostSlashingPeriod(s.ctx, opts, req)
	s.Require().NoError(err)

	rate, err := s.stk.GetExchangeRate(s.ctx, opts, req)
	s.Require().NoError(err)
	shares, err := s.stk.PreviewStake(s.ctx, opts, NewPreviewStakeRequest(s.stkAddr, one))
	s.Require().NoError(err)
	s.Require().Zero(shares.Cmp(ops.BigQuo(ops.BigMul(one, rate), one)))
	assets, err := s.stk.PreviewRedeem(s.ctx, opts, NewPreviewRedeemRequest(s.stkAddr, shares))
	s.Require().NoError(err)
	s.Require().LessOrEqual(ops.BigSub(one, assets).Uint64(), uint64(1))

	asset, err := s.stk.Assets(s.ctx, opts, NewAssetRequest(s.stkAddr, s.stkAddr))
	s.Require().NoError(err)
	s.Require().Positive(asset.Index.Sign())
	unconfigured, err := s.stk.Assets(s.ctx, opts, NewAssetRequest(s.stkAddr, s.aaveAddr))
	s.Require().NoError(err)
	s.Require().Zero(unconfigured.EmissionPerSecond.Sign())
	s.Require().Zero(unconfigured.Index.Sign())

	userIndex, err := s.stk.GetUserAssetData(s.ctx, opts, NewUserAssetDataRequest(s.stkAddr, s.actor, s.stkAddr))
	s.Require().NoError(err)
	s.Require().LessOrEqual(userIndex.Cmp(asset.Index), 0)
	total, err := s.stk.GetTotalRewardsBalance(s.ctx, opts, NewAccountRequest(s.stkAddr, s.actor))
	s.Require().NoError(err)
	stored, err := s.stk.StakerRewardsToClaim(s.ctx, opts, NewAccountRequest(s.stkAddr, s.actor))
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(total.Cmp(stored), 0)
	snap, err := s.stk.StakersCooldowns(s.ctx, opts, NewAccountRequest(s.stkAddr, s.actor))
	s.Require().NoError(err)

	separator, err := s.stk.DomainSeparator(s.ctx, opts, req)
	s.Require().NoError(err)
	name, err := s.stk.Name(s.ctx, opts, erc20.NewNameRequest(s.stkAddr))
	s.Require().NoError(err)
	want, err := eip712.DomainSeparator(eip712.NewDomain(name, "2", big.NewInt(int64(s.ChainID)), s.stkAddr, nil))
	s.Require().NoError(err)
	s.Require().True(separator.Equal(want), "stkAAVE separator %s, domain %q v2 gives %s", separator, name, want)
	aaveSeparator, err := s.stk.DomainSeparator(s.ctx, opts, NewStakedTokenRequest(s.aaveAddr))
	s.Require().NoError(err)
	aaveWant, err := eip712.DomainSeparator(eip712.NewDomain(s.AAVEPermitName, s.AAVEPermitVersion, big.NewInt(int64(s.ChainID)), s.aaveAddr, nil))
	s.Require().NoError(err)
	s.Require().True(aaveSeparator.Equal(aaveWant), "AAVE separator %s, domain gives %s", aaveSeparator, aaveWant)
	stkNonce, err := s.stk.Nonces(s.ctx, opts, NewAccountRequest(s.stkAddr, s.actor))
	s.Require().NoError(err)
	aaveNonce, err := s.stk.Nonces(s.ctx, opts, NewAccountRequest(s.aaveAddr, s.actor))
	s.Require().NoError(err)

	s.T().Logf("SafetyModule Test01ReadMethods Result at block %s", head)
	s.T().Logf("\t%s %s (%q): staked and reward token %s, rewards vault %s (allowance %s)", symbol, s.stkAddr, name, staked, vault, vaultAllowance)
	s.T().Logf("\tCooldown %ss, unstake window %ss, distribution end %s, lower bound %s, max slash %s bps, post-slashing %t", cooldown, window, end, lower, maxSlash, slashing)
	s.T().Logf("\tExchange rate %s, previewStake(1e18) %s, previewRedeem back %s", rate, shares, assets)
	s.T().Logf("\tEmission %s/s, index %s at %s, actor index %s", asset.EmissionPerSecond, asset.Index, asset.LastUpdateTimestamp, userIndex)
	s.T().Logf("\tActor %s rewards %s (stored %s), cooldown %s at %s, nonces stkAAVE %s AAVE %s", s.actor, total, stored, snap.Amount, snap.Timestamp, stkNonce, aaveNonce)
}

func (s *SafetyModuleSuite) Test02CallsMapReverts() {
	var head string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("head", &head)))
	opts := bind.NewCallOptions().WithFrom(s.actor).WithBlock(head)
	emptyAddr := types.NewAddressFromBytes(core.Keccak256([]byte("safetymodule empty staker")).Bytes()[12:])
	empty := bind.NewCallOptions().WithFrom(emptyAddr).WithBlock(head)
	emptyBalance, err := s.stk.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(head), erc20.NewBalanceOfRequest(s.stkAddr, emptyAddr))
	s.Require().NoError(err)
	s.Require().Zero(emptyBalance.Sign())
	allowance, err := s.aave.Allowance(s.ctx, bind.NewCallOptions().WithBlock(head), erc20.NewAllowanceRequest(s.aaveAddr, s.actor, s.stkAddr))
	s.Require().NoError(err)
	balance, err := s.aave.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(head), erc20.NewBalanceOfRequest(s.aaveAddr, s.actor))
	s.Require().NoError(err)

	zeroErr := s.stk.CallStake(s.ctx, opts, NewStakeRequest(s.stkAddr, s.actor, big.NewInt(0)))
	s.Require().ErrorIs(zeroErr, ErrInvalidZeroAmount)
	overAllowance := ops.BigAdd(allowance, big.NewInt(1))
	allowanceErr := s.stk.CallStake(s.ctx, opts, NewStakeRequest(s.stkAddr, s.actor, overAllowance))
	s.Require().ErrorIs(allowanceErr, erc20.ErrInsufficientAllowance)
	cooldownErr := s.stk.CallCooldown(s.ctx, empty, NewCooldownRequest(s.stkAddr))
	s.Require().ErrorIs(cooldownErr, ErrInvalidBalanceOnCooldown)
	redeemErr := s.stk.CallRedeem(s.ctx, empty, NewRedeemRequest(s.stkAddr, emptyAddr, big.NewInt(1)))
	s.Require().ErrorIs(redeemErr, ErrUnstakeWindowFinished)
	redeemZeroErr := s.stk.CallRedeem(s.ctx, empty, NewRedeemRequest(s.stkAddr, emptyAddr, big.NewInt(0)))
	s.Require().ErrorIs(redeemZeroErr, ErrInvalidZeroAmount)
	claimErr := s.stk.CallClaimRewards(s.ctx, empty, NewClaimRewardsRequest(s.stkAddr, emptyAddr, ops.MaxUint(256)))
	s.Require().ErrorIs(claimErr, ErrInvalidZeroAmount)
	restaked, err := s.stk.CallClaimRewardsAndStake(s.ctx, empty, NewClaimRewardsRequest(s.stkAddr, emptyAddr, ops.MaxUint(256)))
	s.Require().NoError(err)
	s.Require().Zero(restaked.Sign())
	r, _ := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
	sv, _ := new(big.Int).SetString("2222222222222222222222222222222222222222222222222222222222222222", 16)
	badSig, err := types.NewSignatureFromRSV(r, sv, 0)
	s.Require().NoError(err)
	permitErr := s.stk.CallStakeWithPermit(s.ctx, opts, NewStakeWithPermitRequest(s.stkAddr, overAllowance, big.NewInt(time.Now().Add(time.Hour).Unix()), badSig))
	s.Require().ErrorIs(permitErr, erc20.ErrInsufficientAllowance)

	s.T().Logf("SafetyModule Test02CallsMapReverts Result at block %s", head)
	s.T().Logf("\tActor AAVE %s, allowance to stkAAVE %s", balance, allowance)
	s.T().Logf("\tStake 0: %v", zeroErr)
	s.T().Logf("\tStake %s over allowance: %v", overAllowance, allowanceErr)
	s.T().Logf("\tStakeWithPermit with a bad signature: %v", permitErr)
	s.T().Logf("\tCooldown from %s without stkAAVE: %v", emptyAddr, cooldownErr)
	s.T().Logf("\tRedeem 1 without a cooldown: %v", redeemErr)
	s.T().Logf("\tRedeem 0: %v", redeemZeroErr)
	s.T().Logf("\tClaim all without rewards: %v", claimErr)
	s.T().Logf("\tClaimRewardsAndStake without rewards: %s restaked", restaked)
}

func (s *SafetyModuleSuite) Test03SimulateStakeCooldownRedeemClaim() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	head := encoding.Hex.EncodeUint64(latest.Number)
	opts := bind.NewCallOptions().WithBlock(head)
	cooldown, err := s.stk.GetCooldownSeconds(s.ctx, opts, NewStakedTokenRequest(s.stkAddr))
	s.Require().NoError(err)
	window, err := s.stk.UnstakeWindow(s.ctx, opts, NewStakedTokenRequest(s.stkAddr))
	s.Require().NoError(err)
	balance, err := s.aave.BalanceOf(s.ctx, opts, erc20.NewBalanceOfRequest(s.aaveAddr, s.actor))
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(balance.Cmp(s.SimulateAmount), 0, "actor %s holds %s AAVE, below %s", s.actor, balance, s.SimulateAmount)
	held, err := s.stk.BalanceOf(s.ctx, opts, erc20.NewBalanceOfRequest(s.stkAddr, s.actor))
	s.Require().NoError(err)
	shares, err := s.stk.PreviewStake(s.ctx, opts, NewPreviewStakeRequest(s.stkAddr, s.SimulateAmount))
	s.Require().NoError(err)

	approve, err := erc20.EncodeApprove(s.stkAddr, s.SimulateAmount)
	s.Require().NoError(err)
	stake, err := EncodeStake(s.actor, s.SimulateAmount)
	s.Require().NoError(err)
	redeem, err := EncodeRedeem(s.actor, shares)
	s.Require().NoError(err)
	claim, err := EncodeClaimRewards(s.actor, ops.MaxUint(256))
	s.Require().NoError(err)
	cooldownAt := latest.Timestamp + 12
	redeemAt := cooldownAt + cooldown.Uint64() + 1
	lateAt := redeemAt + window.Uint64() + 1
	from := s.actor.String()
	stkHex := s.stkAddr.String()
	payload := rpc.NewSimulateRequest(
		*rpc.NewSimulateBlock(
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(approve)).WithTo(s.aaveAddr.String()),
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(stake)).WithTo(stkHex),
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(EncodeCooldown())).WithTo(stkHex),
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(redeem)).WithTo(stkHex),
		).WithBlockOverrides(rpc.NewBlockOverrides().WithTime(cooldownAt)),
		*rpc.NewSimulateBlock(
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(redeem)).WithTo(stkHex),
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(claim)).WithTo(stkHex),
		).WithBlockOverrides(rpc.NewBlockOverrides().WithTime(redeemAt)),
		*rpc.NewSimulateBlock(
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(redeem)).WithTo(stkHex),
		).WithBlockOverrides(rpc.NewBlockOverrides().WithTime(lateAt)),
	)

	var blocks []rpc.SimulatedBlock
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHSimulateV1("simulate", payload, head, &blocks)))
	s.Require().Len(blocks, 3)
	s.Require().Len(blocks[0].Calls, 4)
	s.Require().Len(blocks[1].Calls, 2)
	for i := range 3 {
		s.Require().True(blocks[0].Calls[i].Status, "block 0 call %d: %v", i, blocks[0].Calls[i].Error)
	}

	earlyData, hasData := blocks[0].Calls[3].Error.RevertData()
	s.Require().False(blocks[0].Calls[3].Status)
	s.Require().True(hasData)
	s.Require().ErrorIs(DecodeError(earlyData), ErrInsufficientCooldown)
	stakedEvents, err := ExtractStaked(blocks[0].Calls[1].Logs)
	s.Require().NoError(err)
	s.Require().Equal([]StakedEvent{*NewStakedEvent(s.stkAddr, s.actor, s.actor, s.SimulateAmount, shares)}, stakedEvents)
	cooldowns, err := ExtractCooldown(blocks[0].Calls[2].Logs)
	s.Require().NoError(err)
	s.Require().Equal([]CooldownEvent{*NewCooldownEvent(s.stkAddr, s.actor, ops.BigAdd(held, shares))}, cooldowns)

	s.Require().True(blocks[1].Calls[0].Status, "redeem: %v", blocks[1].Calls[0].Error)
	redeemed, err := ExtractRedeem(blocks[1].Calls[0].Logs)
	s.Require().NoError(err)
	s.Require().Len(redeemed, 1)
	s.Require().True(redeemed[0].From.Equal(s.actor))
	s.Require().Zero(redeemed[0].Shares.Cmp(shares))
	s.Require().LessOrEqual(ops.BigSub(s.SimulateAmount, redeemed[0].Assets).Uint64(), uint64(1))
	s.Require().True(blocks[1].Calls[1].Status, "claim: %v", blocks[1].Calls[1].Error)
	claimed, err := ExtractRewardsClaimed(blocks[1].Calls[1].Logs)
	s.Require().NoError(err)
	s.Require().Len(claimed, 1)
	s.Require().True(claimed[0].To.Equal(s.actor))
	s.Require().Positive(claimed[0].Amount.Sign())

	lateData, hasData := blocks[2].Calls[0].Error.RevertData()
	s.Require().False(blocks[2].Calls[0].Status)
	s.Require().True(hasData)
	s.Require().ErrorIs(DecodeError(lateData), ErrUnstakeWindowFinished)

	s.T().Logf("SafetyModule Test03SimulateStakeCooldownRedeemClaim Result from block %d at %d", latest.Number, latest.Timestamp)
	s.T().Logf("\tBlock %d at %d: approve gas %d, stake %s AAVE -> %s shares gas %d, cooldown %s gas %d, redeem now: %v", blocks[0].Number, blocks[0].Timestamp, blocks[0].Calls[0].GasUsed, s.SimulateAmount, shares, blocks[0].Calls[1].GasUsed, cooldowns[0].Amount, blocks[0].Calls[2].GasUsed, DecodeError(earlyData))
	s.T().Logf("\tBlock %d at %d (+%ss): redeem %s shares -> %s AAVE gas %d, claim %s AAVE gas %d", blocks[1].Number, blocks[1].Timestamp, cooldown, redeemed[0].Shares, redeemed[0].Assets, blocks[1].Calls[0].GasUsed, claimed[0].Amount, blocks[1].Calls[1].GasUsed)
	s.T().Logf("\tBlock %d at %d: redeem after the window: %v", blocks[2].Number, blocks[2].Timestamp, DecodeError(lateData))
}

func (s *SafetyModuleSuite) Test04ApproveAndStake() {
	allowance, err := s.aave.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.aaveAddr, s.actor, s.stkAddr))
	s.Require().NoError(err)
	if allowance.Cmp(s.StakeAmount) < 0 {
		signed, err := s.aave.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(s.aaveAddr, s.stkAddr, s.StakeAmount))
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "approve reverted")
		s.T().Logf("SafetyModule Test04ApproveAndStake approve tx %s (block %d, gas used %d)", hash, receipt.BlockNumber, receipt.GasUsed)
	}
	s.Require().NoError(s.stk.CallStake(s.ctx, bind.NewCallOptions().WithFrom(s.actor), NewStakeRequest(s.stkAddr, s.actor, s.StakeAmount)))

	signed, err := s.stk.Stake(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewStakeRequest(s.stkAddr, s.actor, s.StakeAmount))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "stake reverted")
	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	preview, err := s.stk.PreviewStake(s.ctx, before, NewPreviewStakeRequest(s.stkAddr, s.StakeAmount))
	s.Require().NoError(err)
	stkBefore, err := s.stk.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.stkAddr, s.actor))
	s.Require().NoError(err)
	stkAfter, err := s.stk.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.stkAddr, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(ops.BigSub(stkAfter, stkBefore).Cmp(preview))
	staked, err := ExtractStaked(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Equal([]StakedEvent{*NewStakedEvent(s.stkAddr, s.actor, s.actor, s.StakeAmount, preview)}, staked)
	accrued, err := ExtractRewardsAccrued(receipt.Logs)
	s.Require().NoError(err)

	s.T().Logf("SafetyModule Test04ApproveAndStake Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tStaked %s AAVE -> %s stkAAVE (previewStake at block-1 %s), stkAAVE %s -> %s, %d RewardsAccrued", s.StakeAmount, staked[0].Shares, preview, stkBefore, stkAfter, len(accrued))
}

func (s *SafetyModuleSuite) Test05StakeWithPermit() {
	nonce, err := s.stk.Nonces(s.ctx, nil, NewAccountRequest(s.aaveAddr, s.actor))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	domain := eip712.NewDomain(s.AAVEPermitName, s.AAVEPermitVersion, big.NewInt(int64(s.ChainID)), s.aaveAddr, nil)
	sig, err := erc2612.NewPermit(s.actor, s.stkAddr, s.PermitAmount, nonce, deadline).Sign(domain, s.key)
	s.Require().NoError(err)
	req := NewStakeWithPermitRequest(s.stkAddr, s.PermitAmount, deadline, sig)
	s.Require().NoError(s.stk.CallStakeWithPermit(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))

	signed, err := s.stk.StakeWithPermit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "stakeWithPermit reverted")
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	nonceAfter, err := s.stk.Nonces(s.ctx, after, NewAccountRequest(s.aaveAddr, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(ops.BigSub(nonceAfter, nonce).Cmp(big.NewInt(1)))
	allowance, err := s.aave.Allowance(s.ctx, after, erc20.NewAllowanceRequest(s.aaveAddr, s.actor, s.stkAddr))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Sign())
	staked, err := ExtractStaked(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(staked, 1)
	s.Require().True(staked[0].From.Equal(s.actor))
	s.Require().Zero(staked[0].Assets.Cmp(s.PermitAmount))

	s.T().Logf("SafetyModule Test05StakeWithPermit Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tPermit nonce %s -> %s, staked %s AAVE -> %s stkAAVE, allowance left %s", nonce, nonceAfter, staked[0].Assets, staked[0].Shares, allowance)
}

func (s *SafetyModuleSuite) Test06Cooldown() {
	balance, err := s.stk.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.stkAddr, s.actor))
	s.Require().NoError(err)
	if balance.Sign() == 0 {
		s.T().Skipf("actor %s holds no stkAAVE", s.actor)
	}
	snap, err := s.stk.StakersCooldowns(s.ctx, nil, NewAccountRequest(s.stkAddr, s.actor))
	s.Require().NoError(err)
	cooldown, err := s.stk.GetCooldownSeconds(s.ctx, nil, NewStakedTokenRequest(s.stkAddr))
	s.Require().NoError(err)
	window, err := s.stk.UnstakeWindow(s.ctx, nil, NewStakedTokenRequest(s.stkAddr))
	s.Require().NoError(err)
	if status := snap.Status(big.NewInt(time.Now().Unix()), cooldown, window); status == CooldownPending || status == CooldownRedeemable {
		s.T().Skipf("actor %s cooldown of %s from %s is %s, a new one would restart it", s.actor, snap.Amount, snap.Timestamp, status)
	}

	signed, err := s.stk.Cooldown(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewCooldownRequest(s.stkAddr))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "cooldown reverted")
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	var block core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", encoding.Hex.EncodeUint64(receipt.BlockNumber), false, &block)))
	started, err := s.stk.StakersCooldowns(s.ctx, after, NewAccountRequest(s.stkAddr, s.actor))
	s.Require().NoError(err)
	s.Require().Equal(*NewCooldownSnapshot(new(big.Int).SetUint64(block.Timestamp), balance), *started)
	s.Require().Equal(CooldownPending, started.Status(new(big.Int).SetUint64(block.Timestamp), cooldown, window))
	events, err := ExtractCooldown(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Equal([]CooldownEvent{*NewCooldownEvent(s.stkAddr, s.actor, balance)}, events)

	s.T().Logf("SafetyModule Test06Cooldown Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tCooldown of %s stkAAVE from %d, redeemable %d to %d", started.Amount, block.Timestamp, block.Timestamp+cooldown.Uint64(), block.Timestamp+cooldown.Uint64()+window.Uint64())
}

func (s *SafetyModuleSuite) Test07RedeemDuringCooldownReverts() {
	snap, err := s.stk.StakersCooldowns(s.ctx, nil, NewAccountRequest(s.stkAddr, s.actor))
	s.Require().NoError(err)
	cooldown, err := s.stk.GetCooldownSeconds(s.ctx, nil, NewStakedTokenRequest(s.stkAddr))
	s.Require().NoError(err)
	window, err := s.stk.UnstakeWindow(s.ctx, nil, NewStakedTokenRequest(s.stkAddr))
	s.Require().NoError(err)
	if status := snap.Status(big.NewInt(time.Now().Unix()), cooldown, window); status != CooldownPending {
		s.T().Skipf("actor %s cooldown is %s", s.actor, status)
	}

	signed, err := s.stk.Redeem(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewRedeemRequest(s.stkAddr, s.actor, snap.Amount))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, ErrInsufficientCooldown)

	s.T().Logf("SafetyModule Test07RedeemDuringCooldownReverts Result")
	s.T().Logf("\tCooldown of %s from %s, redeem now: %v", snap.Amount, snap.Timestamp, err)
}

func (s *SafetyModuleSuite) Test08ClaimRewardsAndStake() {
	opts := bind.NewCallOptions().WithFrom(s.actor)
	req := NewClaimRewardsRequest(s.stkAddr, s.actor, ops.MaxUint(256))
	preview, err := s.stk.CallClaimRewardsAndStake(s.ctx, opts, req)
	s.Require().NoError(err)
	if preview.Sign() == 0 {
		s.T().Skipf("actor %s has no rewards to restake", s.actor)
	}

	signed, err := s.stk.ClaimRewardsAndStake(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "claimRewardsAndStake reverted")

	claimed, err := ExtractRewardsClaimed(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(claimed, 1)
	s.Require().True(claimed[0].To.Equal(s.stkAddr))
	staked, err := ExtractStaked(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(staked, 1)
	s.Require().True(staked[0].From.Equal(s.stkAddr))
	s.Require().True(staked[0].To.Equal(s.actor))
	s.Require().Zero(staked[0].Assets.Cmp(claimed[0].Amount))
	s.Require().GreaterOrEqual(claimed[0].Amount.Cmp(preview), 0)

	s.T().Logf("SafetyModule Test08ClaimRewardsAndStake Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tRestaked %s AAVE (simulated %s) -> %s stkAAVE", claimed[0].Amount, preview, staked[0].Shares)
}

func (s *SafetyModuleSuite) Test09ClaimRewards() {
	rewards, err := s.stk.GetTotalRewardsBalance(s.ctx, nil, NewAccountRequest(s.stkAddr, s.actor))
	s.Require().NoError(err)
	if rewards.Sign() == 0 {
		s.T().Skipf("actor %s has no rewards yet", s.actor)
	}
	req := NewClaimRewardsRequest(s.stkAddr, s.actor, ops.MaxUint(256))
	s.Require().NoError(s.stk.CallClaimRewards(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))

	signed, err := s.stk.ClaimRewards(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "claimRewards reverted")
	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	aaveBefore, err := s.aave.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.aaveAddr, s.actor))
	s.Require().NoError(err)
	aaveAfter, err := s.aave.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.aaveAddr, s.actor))
	s.Require().NoError(err)
	claimed, err := ExtractRewardsClaimed(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(claimed, 1)
	s.Require().True(claimed[0].From.Equal(s.actor))
	s.Require().True(claimed[0].To.Equal(s.actor))
	s.Require().Zero(ops.BigSub(aaveAfter, aaveBefore).Cmp(claimed[0].Amount))
	s.Require().GreaterOrEqual(claimed[0].Amount.Cmp(rewards), 0)
	left, err := s.stk.StakerRewardsToClaim(s.ctx, after, NewAccountRequest(s.stkAddr, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(left.Sign())

	s.T().Logf("SafetyModule Test09ClaimRewards Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tClaimed %s AAVE (%s owed before sending), AAVE %s -> %s", claimed[0].Amount, rewards, aaveBefore, aaveAfter)
}

func (s *SafetyModuleSuite) Test10RedeemWhenRedeemable() {
	snap, err := s.stk.StakersCooldowns(s.ctx, nil, NewAccountRequest(s.stkAddr, s.actor))
	s.Require().NoError(err)
	cooldown, err := s.stk.GetCooldownSeconds(s.ctx, nil, NewStakedTokenRequest(s.stkAddr))
	s.Require().NoError(err)
	window, err := s.stk.UnstakeWindow(s.ctx, nil, NewStakedTokenRequest(s.stkAddr))
	s.Require().NoError(err)
	if status := snap.Status(big.NewInt(time.Now().Unix()), cooldown, window); status != CooldownRedeemable {
		s.T().Skipf("actor %s cooldown of %s from %s is %s, rerun inside the unstake window", s.actor, snap.Amount, snap.Timestamp, status)
	}
	req := NewRedeemRequest(s.stkAddr, s.actor, snap.Amount)
	s.Require().NoError(s.stk.CallRedeem(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))

	signed, err := s.stk.Redeem(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "redeem reverted")
	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	preview, err := s.stk.PreviewRedeem(s.ctx, before, NewPreviewRedeemRequest(s.stkAddr, snap.Amount))
	s.Require().NoError(err)
	redeemed, err := ExtractRedeem(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Equal([]RedeemEvent{*NewRedeemEvent(s.stkAddr, s.actor, s.actor, preview, snap.Amount)}, redeemed)
	cleared, err := s.stk.StakersCooldowns(s.ctx, after, NewAccountRequest(s.stkAddr, s.actor))
	s.Require().NoError(err)
	s.Require().Equal(CooldownNone, cleared.Status(big.NewInt(time.Now().Unix()), cooldown, window))

	s.T().Logf("SafetyModule Test10RedeemWhenRedeemable Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tRedeemed %s stkAAVE -> %s AAVE, cooldown now %s at %s", snap.Amount, preview, cleared.Amount, cleared.Timestamp)
}
