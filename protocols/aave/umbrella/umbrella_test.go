package umbrella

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

type UmbrellaSuite struct {
	suite.Suite

	RPCURL               string
	PrivateKeyHex        string
	UmbrellaHex          string
	RewardsControllerHex string
	BatchHelperHex       string
	StkWETHHex           string
	StkUSDCHex           string
	FaucetHex            string
	StkWETHName          string
	StkUSDCName          string
	USDCPermitName       string
	USDCPermitVersion    string
	HelperLabel          string
	ChainID              int
	Timeout              time.Duration
	ReceiptPollInterval  time.Duration
	ReceiptTimeout       time.Duration
	LimitBuffer          uint64
	DepositAmount        *big.Int
	SimulateAmount       *big.Int
	USDCAmount           *big.Int

	ctx    context.Context
	cancel context.CancelFunc

	client    rpc.Client
	key       *types.PrivateKey
	actor     *types.Address
	helperKey *types.PrivateKey
	helper    *types.Address
	umbAddr   *types.Address
	rcAddr    *types.Address
	bhAddr    *types.Address
	stkWETH   *types.Address
	stkUSDC   *types.Address
	weth      *types.Address
	waUSDC    *types.Address
	usdc      *types.Address
	faucet    *types.Address
	chainID   *big.Int
	startETH  *big.Int

	umb *Umbrella
	stk *StakeToken
	rc  *RewardsController
	bh  *BatchHelper
	erc *erc20.ERC20
}

func TestUmbrellaSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Aave.Umbrella.StkWETH == "" || c.Addresses.Protocol.Aave.V3.Faucet == "" {
		t.Skip("testenv: no Aave Umbrella testnet deployment with a faucet configured for this network")
	}

	suite.Run(t, &UmbrellaSuite{
		RPCURL:               c.RPCURL,
		PrivateKeyHex:        c.ActorPrivateKeyHex,
		UmbrellaHex:          c.Addresses.Protocol.Aave.Umbrella.Umbrella,
		RewardsControllerHex: c.Addresses.Protocol.Aave.Umbrella.RewardsController,
		BatchHelperHex:       c.Addresses.Protocol.Aave.Umbrella.BatchHelper,
		StkWETHHex:           c.Addresses.Protocol.Aave.Umbrella.StkWETH,
		StkUSDCHex:           c.Addresses.Protocol.Aave.Umbrella.StkUSDC,
		FaucetHex:            c.Addresses.Protocol.Aave.V3.Faucet,
		StkWETHName:          "Umbrella Stake Wrapped Ether V1",
		StkUSDCName:          "Umbrella Stake Wrapped Aave Base Sepolia USDC V1",
		USDCPermitName:       "USD Coin",
		USDCPermitVersion:    "1",
		HelperLabel:          "umbrella cooldown operator and claimer",
		ChainID:              c.Constant.ChainID,
		Timeout:              20 * time.Minute,
		ReceiptPollInterval:  c.Constant.ReceiptPollInterval,
		ReceiptTimeout:       c.Constant.ReceiptTimeout,
		LimitBuffer:          200,
		DepositAmount:        big.NewInt(2_000_000_000_000_000),
		SimulateAmount:       big.NewInt(1_000_000_000_000_000),
		USDCAmount:           big.NewInt(10_000_000),
	})
}

func (s *UmbrellaSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.Require().NoError(bind.CheckChainID(s.ctx, s.client, uint64(s.ChainID)))
	s.umb = NewUmbrella(s.client)
	s.stk = NewStakeToken(s.client)
	s.rc = NewRewardsController(s.client)
	s.bh = NewBatchHelper(s.client)
	s.erc = erc20.New(s.client)
	s.chainID = big.NewInt(int64(s.ChainID))

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.actor = core.PubkeyToAddress(s.key.PublicKey())
	s.helperKey, err = types.NewPrivateKeyFromBytes(core.Keccak256(append(s.key.Bytes(), []byte(s.HelperLabel)...)).Bytes())
	s.Require().NoError(err)
	s.helper = core.PubkeyToAddress(s.helperKey.PublicKey())
	s.umbAddr, err = types.NewAddressFromHex(s.UmbrellaHex)
	s.Require().NoError(err)
	s.rcAddr, err = types.NewAddressFromHex(s.RewardsControllerHex)
	s.Require().NoError(err)
	s.bhAddr, err = types.NewAddressFromHex(s.BatchHelperHex)
	s.Require().NoError(err)
	s.stkWETH, err = types.NewAddressFromHex(s.StkWETHHex)
	s.Require().NoError(err)
	s.stkUSDC, err = types.NewAddressFromHex(s.StkUSDCHex)
	s.Require().NoError(err)
	s.faucet, err = types.NewAddressFromHex(s.FaucetHex)
	s.Require().NoError(err)

	s.weth, err = s.stk.Asset(s.ctx, nil, erc4626.NewAssetRequest(s.stkWETH))
	s.Require().NoError(err)
	s.waUSDC, err = s.stk.Asset(s.ctx, nil, erc4626.NewAssetRequest(s.stkUSDC))
	s.Require().NoError(err)
	s.usdc, err = s.stk.Asset(s.ctx, nil, erc4626.NewAssetRequest(s.waUSDC))
	s.Require().NoError(err)

	var balance string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.actor.String(), rpc.BlockTagLatest, &balance)))
	s.startETH, err = encoding.Hex.DecodeBig(balance)
	s.Require().NoError(err)
}

func (s *UmbrellaSuite) TearDownSuite() {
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
		s.T().Logf("Umbrella TearDownSuite: actor balance: %v", err)
		return
	}
	endETH, err := encoding.Hex.DecodeBig(balance)
	if err != nil {
		s.T().Logf("Umbrella TearDownSuite: actor balance: %v", err)
		return
	}
	wethLeft, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.weth, s.actor))
	if err != nil {
		s.T().Logf("Umbrella TearDownSuite: actor WETH: %v", err)
		return
	}
	usdcLeft, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.usdc, s.actor))
	if err != nil {
		s.T().Logf("Umbrella TearDownSuite: actor USDC: %v", err)
		return
	}
	stkWETHLeft, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.stkWETH, s.actor))
	if err != nil {
		s.T().Logf("Umbrella TearDownSuite: actor stkWETH: %v", err)
		return
	}
	stkUSDCLeft, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.stkUSDC, s.actor))
	if err != nil {
		s.T().Logf("Umbrella TearDownSuite: actor stkUSDC: %v", err)
		return
	}
	s.T().Logf("Umbrella TearDownSuite: actor %s ETH %s -> %s (spent %s wei), WETH %s, USDC %s, stkWETH %s, stkUSDC %s", s.actor, s.startETH, endETH, ops.BigSub(s.startETH, endETH), wethLeft, usdcLeft, stkWETHLeft, stkUSDCLeft)
}

func (s *UmbrellaSuite) Test01ReadMethods() {
	cooldown, err := s.stk.GetCooldown(s.ctx, nil, NewStakeTokenRequest(s.stkWETH))
	s.Require().NoError(err)
	window, err := s.stk.GetUnstakeWindow(s.ctx, nil, NewStakeTokenRequest(s.stkWETH))
	s.Require().NoError(err)
	minRemaining, err := s.stk.MinAssetsRemaining(s.ctx, nil, NewStakeTokenRequest(s.stkWETH))
	s.Require().NoError(err)
	slashable, err := s.stk.GetMaxSlashableAssets(s.ctx, nil, NewStakeTokenRequest(s.stkWETH))
	s.Require().NoError(err)
	answer, err := s.stk.LatestAnswer(s.ctx, nil, NewStakeTokenRequest(s.stkWETH))
	s.Require().NoError(err)
	stkRC, err := s.stk.RewardsController(s.ctx, nil, NewStakeTokenRequest(s.stkWETH))
	s.Require().NoError(err)
	paused, err := s.stk.Paused(s.ctx, nil, NewStakeTokenRequest(s.stkWETH))
	s.Require().NoError(err)
	separator, err := s.stk.DomainSeparator(s.ctx, nil, erc2612.NewDomainSeparatorRequest(s.stkWETH))
	s.Require().NoError(err)
	wethDomain, err := eip712.DomainSeparator(eip712.NewDomain(s.StkWETHName, "1", s.chainID, s.stkWETH, nil))
	s.Require().NoError(err)
	usdcSeparator, err := s.stk.DomainSeparator(s.ctx, nil, erc2612.NewDomainSeparatorRequest(s.stkUSDC))
	s.Require().NoError(err)
	usdcDomain, err := eip712.DomainSeparator(eip712.NewDomain(s.StkUSDCName, "1", s.chainID, s.stkUSDC, nil))
	s.Require().NoError(err)
	usdcPermitSeparator, err := s.stk.DomainSeparator(s.ctx, nil, erc2612.NewDomainSeparatorRequest(s.usdc))
	s.Require().NoError(err)
	usdcPermitDomain, err := eip712.DomainSeparator(eip712.NewDomain(s.USDCPermitName, s.USDCPermitVersion, s.chainID, s.usdc, nil))
	s.Require().NoError(err)
	s.Require().Positive(cooldown.Sign())
	s.Require().Positive(window.Sign())
	s.Require().True(stkRC.Equal(s.rcAddr))
	s.Require().False(paused)
	s.Require().Positive(answer.Sign())
	s.Require().True(separator.Equal(wethDomain))
	s.Require().True(usdcSeparator.Equal(usdcDomain))
	s.Require().True(usdcPermitSeparator.Equal(usdcPermitDomain))

	maxRewards, err := s.rc.MaxRewardsLength(s.ctx, nil, NewRewardsControllerRequest(s.rcAddr))
	s.Require().NoError(err)
	assets, err := s.rc.GetAllAssets(s.ctx, nil, NewRewardsControllerRequest(s.rcAddr))
	s.Require().NoError(err)
	rewards, err := s.rc.GetAllRewards(s.ctx, nil, NewRewardsAssetRequest(s.rcAddr, s.stkWETH))
	s.Require().NoError(err)
	assetData, err := s.rc.GetAssetData(s.ctx, nil, NewRewardsAssetRequest(s.rcAddr, s.stkWETH))
	s.Require().NoError(err)
	both, err := s.rc.GetAssetAndRewardsData(s.ctx, nil, NewRewardsAssetRequest(s.rcAddr, s.stkWETH))
	s.Require().NoError(err)
	s.Require().NotEmpty(rewards)
	s.Require().LessOrEqual(int64(len(rewards)), maxRewards.Int64())
	s.Require().Positive(assetData.TargetLiquidity.Sign())
	s.Require().Equal(assetData, both.Asset)
	s.Require().Len(both.Rewards, len(rewards))
	listed := false
	for i := range assets {
		listed = listed || (&assets[i]).Equal(s.stkWETH)
	}
	s.Require().True(listed)
	rewardData, err := s.rc.GetRewardData(s.ctx, nil, NewAssetRewardRequest(s.rcAddr, s.stkWETH, &rewards[0]))
	s.Require().NoError(err)
	emission, err := s.rc.GetEmissionData(s.ctx, nil, NewAssetRewardRequest(s.rcAddr, s.stkWETH, &rewards[0]))
	s.Require().NoError(err)
	current, err := s.rc.CalculateCurrentEmission(s.ctx, nil, NewAssetRewardRequest(s.rcAddr, s.stkWETH, &rewards[0]))
	s.Require().NoError(err)
	scaled, err := s.rc.CalculateCurrentEmissionScaled(s.ctx, nil, NewAssetRewardRequest(s.rcAddr, s.stkWETH, &rewards[0]))
	s.Require().NoError(err)
	index, err := s.rc.CalculateRewardIndex(s.ctx, nil, NewAssetRewardRequest(s.rcAddr, s.stkWETH, &rewards[0]))
	s.Require().NoError(err)
	userRewards, err := s.rc.CalculateCurrentUserRewards(s.ctx, nil, NewUserAssetRequest(s.rcAddr, s.stkWETH, s.actor))
	s.Require().NoError(err)
	userData, err := s.rc.GetUserDataByAsset(s.ctx, nil, NewUserAssetRequest(s.rcAddr, s.stkWETH, s.actor))
	s.Require().NoError(err)
	byReward, err := s.rc.GetUserDataByReward(s.ctx, nil, NewUserRewardRequest(s.rcAddr, s.stkWETH, &rewards[0], s.actor))
	s.Require().NoError(err)
	owed, err := s.rc.CalculateCurrentUserReward(s.ctx, nil, NewUserRewardRequest(s.rcAddr, s.stkWETH, &rewards[0], s.actor))
	s.Require().NoError(err)
	authorized, err := s.rc.IsClaimerAuthorized(s.ctx, nil, NewIsClaimerAuthorizedRequest(s.rcAddr, s.actor, s.helper))
	s.Require().NoError(err)
	nonce, err := s.rc.Nonces(s.ctx, nil, NewRewardsNoncesRequest(s.rcAddr, s.actor))
	s.Require().NoError(err)
	s.Require().True(rewardData.Reward.Equal(&rewards[0]))
	s.Require().Equal(*rewardData, both.Rewards[0])
	s.Require().GreaterOrEqual(index.Cmp(rewardData.Index), 0)
	s.Require().Len(userRewards, len(rewards))
	s.Require().Len(userData, len(rewards))
	s.Require().False(authorized)

	bhRC, err := s.bh.RewardsController(s.ctx, nil, NewBatchHelperRequest(s.bhAddr))
	s.Require().NoError(err)
	bhPaused, err := s.bh.Paused(s.ctx, nil, NewBatchHelperRequest(s.bhAddr))
	s.Require().NoError(err)
	s.Require().True(bhRC.Equal(s.rcAddr))
	s.Require().False(bhPaused)

	pool, err := s.umb.Pool(s.ctx, nil, NewUmbrellaRequest(s.umbAddr))
	s.Require().NoError(err)
	provider, err := s.umb.PoolAddressesProvider(s.ctx, nil, NewUmbrellaRequest(s.umbAddr))
	s.Require().NoError(err)
	recipient, err := s.umb.SlashedFundsRecipient(s.ctx, nil, NewUmbrellaRequest(s.umbAddr))
	s.Require().NoError(err)
	impl, err := s.umb.UmbrellaStakeTokenImpl(s.ctx, nil, NewUmbrellaRequest(s.umbAddr))
	s.Require().NoError(err)
	stkTokens, err := s.umb.GetStkTokens(s.ctx, nil, NewUmbrellaRequest(s.umbAddr))
	s.Require().NoError(err)
	isStk, err := s.umb.IsUmbrellaStkToken(s.ctx, nil, NewUmbrellaStakeTokenRequest(s.umbAddr, s.stkUSDC))
	s.Require().NoError(err)
	stkData, err := s.umb.GetStakeTokenData(s.ctx, nil, NewUmbrellaStakeTokenRequest(s.umbAddr, s.stkUSDC))
	s.Require().NoError(err)
	underlying, err := s.umb.LatestUnderlyingAnswer(s.ctx, nil, NewUmbrellaStakeTokenRequest(s.umbAddr, s.stkUSDC))
	s.Require().NoError(err)
	configs, err := s.umb.GetReserveSlashingConfigs(s.ctx, nil, NewReserveRequest(s.umbAddr, stkData.Reserve))
	s.Require().NoError(err)
	config, err := s.umb.GetReserveSlashingConfig(s.ctx, nil, NewReserveSlashingConfigRequest(s.umbAddr, stkData.Reserve, s.stkUSDC))
	s.Require().NoError(err)
	reserveSlashable, err := s.umb.IsReserveSlashable(s.ctx, nil, NewReserveRequest(s.umbAddr, stkData.Reserve))
	s.Require().NoError(err)
	offset, err := s.umb.GetDeficitOffset(s.ctx, nil, NewReserveRequest(s.umbAddr, stkData.Reserve))
	s.Require().NoError(err)
	pending, err := s.umb.GetPendingDeficit(s.ctx, nil, NewReserveRequest(s.umbAddr, stkData.Reserve))
	s.Require().NoError(err)
	coverage, err := s.umb.TokenForDeficitCoverage(s.ctx, nil, NewReserveRequest(s.umbAddr, stkData.Reserve))
	s.Require().NoError(err)
	s.Require().True(isStk)
	s.Require().True(stkData.Reserve.Equal(s.usdc))
	s.Require().Positive(underlying.Sign())
	s.Require().NotEmpty(configs)
	s.Require().True(config.StakeToken.Equal(s.stkUSDC))
	found := false
	for i := range stkTokens {
		found = found || (&stkTokens[i]).Equal(s.stkUSDC)
	}
	s.Require().True(found)

	s.T().Logf("Umbrella Test01ReadMethods Result")
	s.T().Logf("\tstkWETH %s: cooldown %ss, window %ss, MIN_ASSETS_REMAINING %s, max slashable %s, latestAnswer %s, domain %s", s.stkWETH, cooldown, window, minRemaining, slashable, answer, separator)
	s.T().Logf("\tRewardsController %s: MAX_REWARDS_LENGTH %s, %d assets, stkWETH target liquidity %s, %d rewards", s.rcAddr, maxRewards, len(assets), assetData.TargetLiquidity, len(rewards))
	s.T().Logf("\tReward %s: index %s -> %s, max emission %s/s, distribution end %s, current emission %s (scaled %s), emission data %+v", rewardData.Reward, rewardData.Index, index, rewardData.MaxEmissionPerSecond, rewardData.DistributionEnd, current, scaled, *emission)
	s.T().Logf("\tActor: accrued %s, by reward %+v, %d user rewards, rewards nonce %s, helper %s authorized %v", owed, *byReward, len(userRewards), nonce, s.helper, authorized)
	s.T().Logf("\tUmbrella %s: pool %s, provider %s, slashed funds recipient %s, stake token impl %s, %d stk tokens", s.umbAddr, pool, provider, recipient, impl, len(stkTokens))
	s.T().Logf("\tstkUSDC: reserve %s, oracle %s, underlying answer %s, %d slashing configs, liquidation fee %s, slashable %+v, deficit offset %s, pending deficit %s, coverage token %s", stkData.Reserve, stkData.UnderlyingOracle, underlying, len(configs), config.LiquidationFee, *reserveSlashable, offset, pending, coverage)
}

func (s *UmbrellaSuite) Test02RevertMapping() {
	from := bind.NewCallOptions().WithFrom(s.helper)
	past := big.NewInt(time.Now().Add(-time.Hour).Unix())
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())

	zeroBalance := s.stk.CallCooldown(s.ctx, from, NewCooldownRequest(s.stkWETH))
	notOperator := s.stk.CallCooldownOnBehalfOf(s.ctx, from, NewCooldownOnBehalfOfRequest(s.stkWETH, s.actor))
	sig, err := NewCooldownWithPermit(s.actor, s.helper, big.NewInt(0), past).Sign(eip712.NewDomain(s.StkWETHName, "1", s.chainID, s.stkWETH, nil), s.key)
	s.Require().NoError(err)
	expiredCooldown := s.stk.CallCooldownWithPermit(s.ctx, from, NewCooldownWithPermitRequest(s.stkWETH, s.actor, past, sig))
	_, notClaimer := s.rc.CallClaimAllRewardsOnBehalf(s.ctx, from, NewClaimAllRewardsOnBehalfRequest(s.rcAddr, s.stkWETH, s.actor, s.helper))
	nonce, err := s.rc.Nonces(s.ctx, nil, NewRewardsNoncesRequest(s.rcAddr, s.actor))
	s.Require().NoError(err)
	expiredSig, err := NewClaimAllRewardsPermit(s.stkWETH, s.actor, s.helper, s.helper, nonce, past).Sign(NewRewardsDomain(s.chainID, s.rcAddr), s.key)
	s.Require().NoError(err)
	_, expiredClaim := s.rc.CallClaimAllRewardsPermit(s.ctx, from, NewClaimAllRewardsPermitRequest(s.rcAddr, s.stkWETH, s.actor, s.helper, past, expiredSig))
	wrongSig, err := NewClaimAllRewardsPermit(s.stkWETH, s.actor, s.helper, s.helper, nonce, deadline).Sign(NewRewardsDomain(s.chainID, s.rcAddr), s.helperKey)
	s.Require().NoError(err)
	_, wrongSigner := s.rc.CallClaimAllRewardsPermit(s.ctx, from, NewClaimAllRewardsPermitRequest(s.rcAddr, s.stkWETH, s.actor, s.helper, deadline, wrongSig))
	badEdge := s.bh.CallDeposit(s.ctx, from, NewBatchDepositRequest(s.bhAddr, s.stkWETH, s.usdc, big.NewInt(1)))
	_, overRedeem := s.stk.CallRedeem(s.ctx, from, erc4626.NewRedeemRequest(s.stkWETH, big.NewInt(1), s.helper, s.helper))

	s.Require().ErrorIs(zeroBalance, ErrZeroBalanceInStaking)
	s.Require().ErrorIs(notOperator, ErrNotApprovedForCooldown)
	s.Require().ErrorIs(expiredCooldown, erc2612.ErrExpiredSignature)
	s.Require().ErrorIs(notClaimer, ErrClaimerNotAuthorized)
	s.Require().ErrorIs(expiredClaim, ErrExpiredSignature)
	s.Require().ErrorIs(wrongSigner, ErrInvalidSigner)
	s.Require().ErrorIs(badEdge, ErrInvalidEdgeToken)
	s.Require().ErrorIs(overRedeem, erc4626.ErrExceededMaxRedeem)

	s.T().Logf("Umbrella Test02RevertMapping Result from %s", s.helper)
	s.T().Logf("\tcooldown with no shares: %v", zeroBalance)
	s.T().Logf("\tcooldownOnBehalfOf without operator: %v", notOperator)
	s.T().Logf("\tcooldownWithPermit past deadline: %v", expiredCooldown)
	s.T().Logf("\tclaimAllRewardsOnBehalf without claimer: %v", notClaimer)
	s.T().Logf("\tclaimAllRewardsPermit past deadline: %v", expiredClaim)
	s.T().Logf("\tclaimAllRewardsPermit signed by the helper: %v", wrongSigner)
	s.T().Logf("\tBatchHelper deposit with USDC into stkWETH: %v", badEdge)
	s.T().Logf("\tredeem without a cooldown: %v", overRedeem)
}

func (s *UmbrellaSuite) Test03SimulateDepositCooldownRedeem() {
	cooldown, err := s.stk.GetCooldown(s.ctx, nil, NewStakeTokenRequest(s.stkWETH))
	s.Require().NoError(err)
	window, err := s.stk.GetUnstakeWindow(s.ctx, nil, NewStakeTokenRequest(s.stkWETH))
	s.Require().NoError(err)
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	head := encoding.Hex.EncodeUint64(latest.Number)
	shares, err := s.stk.PreviewDeposit(s.ctx, bind.NewCallOptions().WithBlock(head), erc4626.NewPreviewDepositRequest(s.stkWETH, s.SimulateAmount))
	s.Require().NoError(err)

	wrap := bind.NewCallOptions().WithBlock(head)
	held, err := s.erc.BalanceOf(s.ctx, wrap, erc20.NewBalanceOfRequest(s.stkWETH, s.actor))
	s.Require().NoError(err)
	approve, err := erc20.EncodeApprove(s.stkWETH, s.SimulateAmount)
	s.Require().NoError(err)
	deposit, err := erc4626.EncodeDeposit(s.SimulateAmount, s.actor)
	s.Require().NoError(err)
	redeem, err := erc4626.EncodeRedeem(shares, s.actor, s.actor)
	s.Require().NoError(err)
	cooldownAt := latest.Timestamp + 2
	redeemAt := cooldownAt + cooldown.Uint64() + 1
	lateAt := redeemAt + window.Uint64() + 1
	from := s.actor.String()
	stkHex := s.stkWETH.String()
	payload := rpc.NewSimulateRequest(
		*rpc.NewSimulateBlock(
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(approve)).WithTo(s.weth.String()),
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(deposit)).WithTo(stkHex),
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(EncodeCooldown())).WithTo(stkHex),
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(redeem)).WithTo(stkHex),
		).WithBlockOverrides(rpc.NewBlockOverrides().WithTime(cooldownAt)),
		*rpc.NewSimulateBlock(
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(redeem)).WithTo(stkHex),
		).WithBlockOverrides(rpc.NewBlockOverrides().WithTime(redeemAt)),
		*rpc.NewSimulateBlock(
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(redeem)).WithTo(stkHex),
		).WithBlockOverrides(rpc.NewBlockOverrides().WithTime(lateAt)),
	)

	var blocks []rpc.SimulatedBlock
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHSimulateV1("simulate", payload, head, &blocks)))
	s.Require().Len(blocks, 3)
	s.Require().Len(blocks[0].Calls, 4)
	for i := range 3 {
		s.Require().True(blocks[0].Calls[i].Status, "block 0 call %d: %v", i, blocks[0].Calls[i].Error)
	}
	earlyData, hasData := blocks[0].Calls[3].Error.RevertData()
	s.Require().False(blocks[0].Calls[3].Status)
	s.Require().True(hasData)
	s.Require().ErrorIs(DecodeError(earlyData), erc4626.ErrExceededMaxRedeem)
	deposits, err := erc4626.ExtractDeposits(blocks[0].Calls[1].Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().Zero(deposits[0].Shares.Cmp(shares))
	cooldowns, err := ExtractStakerCooldownUpdated(blocks[0].Calls[2].Logs)
	s.Require().NoError(err)
	s.Require().Equal([]StakerCooldownUpdatedEvent{*NewStakerCooldownUpdatedEvent(s.stkWETH, s.actor, ops.BigAdd(held, shares), new(big.Int).SetUint64(cooldownAt+cooldown.Uint64()), window)}, cooldowns)

	s.Require().True(blocks[1].Calls[0].Status, "redeem: %v", blocks[1].Calls[0].Error)
	withdrawals, err := erc4626.ExtractWithdrawals(blocks[1].Calls[0].Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawals, 1)
	s.Require().Zero(withdrawals[0].Shares.Cmp(shares))
	s.Require().LessOrEqual(ops.BigSub(s.SimulateAmount, withdrawals[0].Assets).Uint64(), uint64(1))
	lateData, hasData := blocks[2].Calls[0].Error.RevertData()
	s.Require().False(blocks[2].Calls[0].Status)
	s.Require().True(hasData)
	s.Require().ErrorIs(DecodeError(lateData), erc4626.ErrExceededMaxRedeem)

	s.T().Logf("Umbrella Test03SimulateDepositCooldownRedeem Result from block %d at %d", latest.Number, latest.Timestamp)
	s.T().Logf("\tBlock %d at %d: approve gas %d, deposit %s WETH -> %s shares gas %d, cooldown %s ends %s gas %d, redeem now: %v", blocks[0].Number, blocks[0].Timestamp, blocks[0].Calls[0].GasUsed, s.SimulateAmount, shares, blocks[0].Calls[1].GasUsed, cooldowns[0].Amount, cooldowns[0].EndOfCooldown, blocks[0].Calls[2].GasUsed, DecodeError(earlyData))
	s.T().Logf("\tBlock %d at %d (+%ss): redeem %s shares -> %s WETH gas %d", blocks[1].Number, blocks[1].Timestamp, cooldown, withdrawals[0].Shares, withdrawals[0].Assets, blocks[1].Calls[0].GasUsed)
	s.T().Logf("\tBlock %d at %d: redeem after the window: %v", blocks[2].Number, blocks[2].Timestamp, DecodeError(lateData))
}

func (s *UmbrellaSuite) Test04ApproveAndDepositWETH() {
	allowance, err := s.erc.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.weth, s.actor, s.stkWETH))
	s.Require().NoError(err)
	if allowance.Cmp(s.DepositAmount) < 0 {
		signed, err := s.erc.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(s.weth, s.stkWETH, s.DepositAmount))
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "approve reverted")
		s.T().Logf("Umbrella Test04ApproveAndDepositWETH approve tx %s (block %d, gas used %d)", hash, receipt.BlockNumber, receipt.GasUsed)
	}
	req := erc4626.NewDepositRequest(s.stkWETH, s.DepositAmount, s.actor)
	preview, err := s.stk.CallDeposit(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req)
	s.Require().NoError(err)

	signed, err := s.stk.Deposit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "deposit reverted")
	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	stkBefore, err := s.erc.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.stkWETH, s.actor))
	s.Require().NoError(err)
	stkAfter, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.stkWETH, s.actor))
	s.Require().NoError(err)
	deposits, err := erc4626.ExtractDeposits(receipt.Logs)
	s.Require().NoError(err)
	updates, err := ExtractUserDataUpdated(receipt.Logs)
	s.Require().NoError(err)
	indexes, err := ExtractRewardIndexUpdated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().True(deposits[0].Owner.Equal(s.actor))
	s.Require().Zero(deposits[0].Assets.Cmp(s.DepositAmount))
	s.Require().Zero(ops.BigSub(stkAfter, stkBefore).Cmp(deposits[0].Shares))
	s.Require().LessOrEqual(ops.BigSub(preview, deposits[0].Shares).Uint64(), uint64(1))

	s.T().Logf("Umbrella Test04ApproveAndDepositWETH Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tDeposited %s WETH -> %s stkWETH (simulated %s), stkWETH %s -> %s, %d UserDataUpdated, %d RewardIndexUpdated", s.DepositAmount, deposits[0].Shares, preview, stkBefore, stkAfter, len(updates), len(indexes))
}

func (s *UmbrellaSuite) Test05CooldownOperator() {
	set := NewSetCooldownOperatorRequest(s.stkWETH, s.helper, true)
	s.Require().NoError(s.stk.CallSetCooldownOperator(s.ctx, bind.NewCallOptions().WithFrom(s.actor), set))
	signed, err := s.stk.SetCooldownOperator(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), set)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setCooldownOperator reverted")
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	approved, err := s.stk.IsCooldownOperator(s.ctx, at, NewIsCooldownOperatorRequest(s.stkWETH, s.actor, s.helper))
	s.Require().NoError(err)
	operators, err := ExtractCooldownOperatorSet(receipt.Logs)
	s.Require().NoError(err)
	onBehalf := s.stk.CallCooldownOnBehalfOf(s.ctx, bind.NewCallOptions().WithFrom(s.helper).WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewCooldownOnBehalfOfRequest(s.stkWETH, s.actor))
	s.Require().True(approved)
	s.Require().Equal([]CooldownOperatorSetEvent{*NewCooldownOperatorSetEvent(s.stkWETH, s.actor, s.helper, true)}, operators)
	s.Require().NoError(onBehalf)

	unset := NewSetCooldownOperatorRequest(s.stkWETH, s.helper, false)
	signed, err = s.stk.SetCooldownOperator(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), unset)
	s.Require().NoError(err)
	unsetHash, err := signed.Hash()
	s.Require().NoError(err)
	unsetReceipt, err := tx.WaitForReceipt(s.ctx, s.client, unsetHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(unsetReceipt.Status, "setCooldownOperator(false) reverted")
	revoked, err := s.stk.IsCooldownOperator(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(unsetReceipt.BlockNumber)), NewIsCooldownOperatorRequest(s.stkWETH, s.actor, s.helper))
	s.Require().NoError(err)
	s.Require().False(revoked)

	s.T().Logf("Umbrella Test05CooldownOperator Result")
	s.T().Logf("\tSet tx %s (block %d, gas used %d), helper %s approved %v, cooldownOnBehalfOf from the helper simulates ok", hash, receipt.BlockNumber, receipt.GasUsed, s.helper, approved)
	s.T().Logf("\tUnset tx %s (block %d, gas used %d), approved %v", unsetHash, unsetReceipt.BlockNumber, unsetReceipt.GasUsed, revoked)
}

func (s *UmbrellaSuite) Test06CooldownWithPermit() {
	nonce, err := s.stk.CooldownNonces(s.ctx, nil, NewStakerRequest(s.stkWETH, s.actor))
	s.Require().NoError(err)
	shares, err := s.erc.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.stkWETH, s.actor))
	s.Require().NoError(err)
	s.Require().Positive(shares.Sign(), "Test04 did not deposit")
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	sig, err := NewCooldownWithPermit(s.actor, s.actor, nonce, deadline).Sign(eip712.NewDomain(s.StkWETHName, "1", s.chainID, s.stkWETH, nil), s.key)
	s.Require().NoError(err)
	req := NewCooldownWithPermitRequest(s.stkWETH, s.actor, deadline, sig)
	s.Require().NoError(s.stk.CallCooldownWithPermit(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))

	signed, err := s.stk.CooldownWithPermit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "cooldownWithPermit reverted")
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	var block core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", encoding.Hex.EncodeUint64(receipt.BlockNumber), false, &block)))
	snapshot, err := s.stk.GetStakerCooldown(s.ctx, at, NewStakerRequest(s.stkWETH, s.actor))
	s.Require().NoError(err)
	nextNonce, err := s.stk.CooldownNonces(s.ctx, at, NewStakerRequest(s.stkWETH, s.actor))
	s.Require().NoError(err)
	cooldowns, err := ExtractStakerCooldownUpdated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Equal([]StakerCooldownUpdatedEvent{*NewStakerCooldownUpdatedEvent(s.stkWETH, s.actor, shares, snapshot.EndOfCooldown, snapshot.WithdrawalWindow)}, cooldowns)
	s.Require().Zero(snapshot.Amount.Cmp(shares))
	s.Require().Equal(CooldownPending, snapshot.Status(new(big.Int).SetUint64(block.Timestamp)))
	s.Require().Zero(nextNonce.Cmp(ops.BigAdd(nonce, big.NewInt(1))))

	s.T().Logf("Umbrella Test06CooldownWithPermit Result")
	s.T().Logf("\tTx %s (block %d at %d, gas used %d), cooldown nonce %s -> %s", hash, receipt.BlockNumber, block.Timestamp, receipt.GasUsed, nonce, nextNonce)
	s.T().Logf("\tCooldown %s shares, ends %s, window %ss, status %s", snapshot.Amount, snapshot.EndOfCooldown, snapshot.WithdrawalWindow, snapshot.Status(new(big.Int).SetUint64(block.Timestamp)))
}

func (s *UmbrellaSuite) Test07RedeemBlockedDuringCooldown() {
	snapshot, err := s.stk.GetStakerCooldown(s.ctx, nil, NewStakerRequest(s.stkWETH, s.actor))
	s.Require().NoError(err)
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	if snapshot.Status(new(big.Int).SetUint64(latest.Timestamp)) != CooldownPending {
		s.T().Skipf("cooldown is %s, not pending", snapshot.Status(new(big.Int).SetUint64(latest.Timestamp)))
	}
	head := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(latest.Number))
	maxRedeem, err := s.stk.MaxRedeem(s.ctx, head, erc4626.NewMaxRedeemRequest(s.stkWETH, s.actor))
	s.Require().NoError(err)
	_, err = s.stk.Redeem(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc4626.NewRedeemRequest(s.stkWETH, snapshot.Amount, s.actor, s.actor))
	s.Require().Zero(maxRedeem.Sign())
	s.Require().ErrorIs(err, erc4626.ErrExceededMaxRedeem)

	s.T().Logf("Umbrella Test07RedeemBlockedDuringCooldown Result at %d (cooldown ends %s)", latest.Timestamp, snapshot.EndOfCooldown)
	s.T().Logf("\tmaxRedeem %s, redeem %s shares stopped before sending: %v", maxRedeem, snapshot.Amount, err)
}

func (s *UmbrellaSuite) Test08BatchHelperPermitAndDeposit() {
	mint := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Address, abi.Uint256), abi.NewTypes(abi.Uint256))
	data, err := mint.EncodeCall(s.usdc, s.actor, s.USDCAmount)
	s.Require().NoError(err)
	mintHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), tx.NewDynamicFeeTxConfigurator(s.actor, s.faucet, nil, data).WithGasLimitBuffer(s.LimitBuffer), s.key)
	s.Require().NoError(err)
	mintReceipt, err := tx.WaitForReceipt(s.ctx, s.client, mintHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(mintReceipt.Status, "faucet mint reverted")

	nonce, err := s.stk.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.usdc, s.actor))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	sig, err := erc2612.NewPermit(s.actor, s.bhAddr, s.USDCAmount, nonce, deadline).Sign(eip712.NewDomain(s.USDCPermitName, s.USDCPermitVersion, s.chainID, s.usdc, nil), s.key)
	s.Require().NoError(err)
	permit, err := EncodeBatchPermit(s.usdc, s.USDCAmount, deadline, sig)
	s.Require().NoError(err)
	deposit, err := EncodeBatchDeposit(s.stkUSDC, s.usdc, s.USDCAmount)
	s.Require().NoError(err)
	req := NewMulticallRequest(s.bhAddr, [][]byte{permit, deposit})
	results, err := s.bh.CallMulticall(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req)
	s.Require().NoError(err)
	s.Require().Len(results, 2)

	signed, err := s.bh.Multicall(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "multicall reverted")
	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	usdcBefore, err := s.erc.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.usdc, s.actor))
	s.Require().NoError(err)
	usdcAfter, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.usdc, s.actor))
	s.Require().NoError(err)
	stkBefore, err := s.erc.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.stkUSDC, s.actor))
	s.Require().NoError(err)
	stkAfter, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.stkUSDC, s.actor))
	s.Require().NoError(err)
	nextNonce, err := s.stk.Nonces(s.ctx, after, erc2612.NewNoncesRequest(s.usdc, s.actor))
	s.Require().NoError(err)
	paths, err := ExtractAssetPathInitialized(receipt.Logs)
	s.Require().NoError(err)
	deposits, err := erc4626.ExtractDeposits(receipt.Logs)
	s.Require().NoError(err)
	var stkDeposit *erc4626.DepositEvent
	for i := range deposits {
		if deposits[i].Contract.Equal(s.stkUSDC) {
			stkDeposit = &deposits[i]
		}
	}
	s.Require().Zero(ops.BigSub(usdcBefore, usdcAfter).Cmp(s.USDCAmount))
	s.Require().NotNil(stkDeposit)
	s.Require().True(stkDeposit.Owner.Equal(s.actor))
	s.Require().Zero(ops.BigSub(stkAfter, stkBefore).Cmp(stkDeposit.Shares))
	s.Require().Zero(nextNonce.Cmp(ops.BigAdd(nonce, big.NewInt(1))))

	s.T().Logf("Umbrella Test08BatchHelperPermitAndDeposit Result")
	s.T().Logf("\tFaucet mint %s USDC tx %s (block %d, gas used %d)", s.USDCAmount, mintHash, mintReceipt.BlockNumber, mintReceipt.GasUsed)
	s.T().Logf("\tMulticall permit+deposit tx %s (block %d, gas used %d, fee %s wei), %d AssetPathInitialized", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)), len(paths))
	s.T().Logf("\tUSDC %s -> %s, stkUSDC %s -> %s (%s waUSDC in), USDC permit nonce %s -> %s", usdcBefore, usdcAfter, stkBefore, stkAfter, stkDeposit.Assets, nonce, nextNonce)
}

func (s *UmbrellaSuite) Test09BatchHelperCooldownPermit() {
	shares, err := s.erc.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.stkUSDC, s.actor))
	s.Require().NoError(err)
	s.Require().Positive(shares.Sign(), "Test08 did not deposit")
	nonce, err := s.stk.CooldownNonces(s.ctx, nil, NewStakerRequest(s.stkUSDC, s.actor))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	sig, err := NewCooldownWithPermit(s.actor, s.bhAddr, nonce, deadline).Sign(eip712.NewDomain(s.StkUSDCName, "1", s.chainID, s.stkUSDC, nil), s.key)
	s.Require().NoError(err)
	req := NewCooldownPermitRequest(s.bhAddr, s.stkUSDC, deadline, sig)
	s.Require().NoError(s.bh.CallCooldownPermit(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))

	signed, err := s.bh.CooldownPermit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "cooldownPermit reverted")

	snapshot, err := s.stk.GetStakerCooldown(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewStakerRequest(s.stkUSDC, s.actor))
	s.Require().NoError(err)
	cooldowns, err := ExtractStakerCooldownUpdated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Equal([]StakerCooldownUpdatedEvent{*NewStakerCooldownUpdatedEvent(s.stkUSDC, s.actor, shares, snapshot.EndOfCooldown, snapshot.WithdrawalWindow)}, cooldowns)
	s.Require().Zero(snapshot.Amount.Cmp(shares))

	s.T().Logf("Umbrella Test09BatchHelperCooldownPermit Result")
	s.T().Logf("\tTx %s (block %d, gas used %d), cooldown %s stkUSDC ends %s, window %ss", hash, receipt.BlockNumber, receipt.GasUsed, snapshot.Amount, snapshot.EndOfCooldown, snapshot.WithdrawalWindow)
}

func (s *UmbrellaSuite) Test10Claimer() {
	set := NewSetClaimerRequest(s.rcAddr, s.helper, true)
	s.Require().NoError(s.rc.CallSetClaimer(s.ctx, bind.NewCallOptions().WithFrom(s.actor), set))
	signed, err := s.rc.SetClaimer(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), set)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setClaimer reverted")
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	authorized, err := s.rc.IsClaimerAuthorized(s.ctx, at, NewIsClaimerAuthorizedRequest(s.rcAddr, s.actor, s.helper))
	s.Require().NoError(err)
	claimers, err := ExtractClaimerSet(receipt.Logs)
	s.Require().NoError(err)
	claimed, err := s.rc.CallClaimAllRewardsOnBehalf(s.ctx, bind.NewCallOptions().WithFrom(s.helper).WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewClaimAllRewardsOnBehalfRequest(s.rcAddr, s.stkWETH, s.actor, s.actor))
	s.Require().NoError(err)
	s.Require().True(authorized)
	s.Require().Equal([]ClaimerSetEvent{*NewClaimerSetEvent(s.rcAddr, s.actor, s.helper, s.actor, true)}, claimers)

	unset := NewSetClaimerRequest(s.rcAddr, s.helper, false)
	signed, err = s.rc.SetClaimer(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), unset)
	s.Require().NoError(err)
	unsetHash, err := signed.Hash()
	s.Require().NoError(err)
	unsetReceipt, err := tx.WaitForReceipt(s.ctx, s.client, unsetHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(unsetReceipt.Status, "setClaimer(false) reverted")
	revoked, err := s.rc.IsClaimerAuthorized(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(unsetReceipt.BlockNumber)), NewIsClaimerAuthorizedRequest(s.rcAddr, s.actor, s.helper))
	s.Require().NoError(err)
	s.Require().False(revoked)

	s.T().Logf("Umbrella Test10Claimer Result")
	s.T().Logf("\tSet tx %s (block %d, gas used %d), helper %s authorized %v, claimAllRewardsOnBehalf from the helper simulates %d rewards", hash, receipt.BlockNumber, receipt.GasUsed, s.helper, authorized, len(claimed))
	s.T().Logf("\tUnset tx %s (block %d, gas used %d), authorized %v", unsetHash, unsetReceipt.BlockNumber, unsetReceipt.GasUsed, revoked)
}

func (s *UmbrellaSuite) Test11ClaimRewards() {
	claimAll := NewClaimAllRewardsRequest(s.rcAddr, s.stkWETH, s.actor)
	simulated, err := s.rc.CallClaimAllRewards(s.ctx, bind.NewCallOptions().WithFrom(s.actor), claimAll)
	s.Require().NoError(err)
	signed, err := s.rc.ClaimAllRewards(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), claimAll)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "claimAllRewards reverted")
	claimedAll, err := ExtractRewardClaimed(receipt.Logs)
	s.Require().NoError(err)

	nonce, err := s.rc.Nonces(s.ctx, nil, NewRewardsNoncesRequest(s.rcAddr, s.actor))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	sig, err := NewClaimAllRewardsPermit(s.stkWETH, s.actor, s.actor, s.actor, nonce, deadline).Sign(NewRewardsDomain(s.chainID, s.rcAddr), s.key)
	s.Require().NoError(err)
	permitReq := NewClaimAllRewardsPermitRequest(s.rcAddr, s.stkWETH, s.actor, s.actor, deadline, sig)
	_, err = s.rc.CallClaimAllRewardsPermit(s.ctx, bind.NewCallOptions().WithFrom(s.actor), permitReq)
	s.Require().NoError(err)
	signed, err = s.rc.ClaimAllRewardsPermit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), permitReq)
	s.Require().NoError(err)
	permitHash, err := signed.Hash()
	s.Require().NoError(err)
	permitReceipt, err := tx.WaitForReceipt(s.ctx, s.client, permitHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(permitReceipt.Status, "claimAllRewardsPermit reverted")
	afterPermit, err := s.rc.Nonces(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(permitReceipt.BlockNumber)), NewRewardsNoncesRequest(s.rcAddr, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(afterPermit.Cmp(ops.BigAdd(nonce, big.NewInt(1))))

	rewards, err := s.rc.GetAllRewards(s.ctx, nil, NewRewardsAssetRequest(s.rcAddr, s.stkUSDC))
	s.Require().NoError(err)
	helperSig, err := NewClaimSelectedRewardsPermit(s.stkUSDC, rewards, s.actor, s.actor, s.bhAddr, afterPermit, deadline).Sign(NewRewardsDomain(s.chainID, s.rcAddr), s.key)
	s.Require().NoError(err)
	helperReq := NewClaimRewardsPermitRequest(s.bhAddr, s.stkUSDC, rewards, deadline, helperSig, false)
	s.Require().NoError(s.bh.CallClaimRewardsPermit(s.ctx, bind.NewCallOptions().WithFrom(s.actor), helperReq))
	signed, err = s.bh.ClaimRewardsPermit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), helperReq)
	s.Require().NoError(err)
	helperHash, err := signed.Hash()
	s.Require().NoError(err)
	helperReceipt, err := tx.WaitForReceipt(s.ctx, s.client, helperHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(helperReceipt.Status, "claimRewardsPermit reverted")
	afterHelper, err := s.rc.Nonces(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(helperReceipt.BlockNumber)), NewRewardsNoncesRequest(s.rcAddr, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(afterHelper.Cmp(ops.BigAdd(afterPermit, big.NewInt(1))))

	assets := []types.Address{*s.stkWETH, *s.stkUSDC}
	perAsset, err := s.rc.CallClaimAllRewardsForAssets(s.ctx, bind.NewCallOptions().WithFrom(s.actor), NewClaimAllRewardsForAssetsRequest(s.rcAddr, assets, s.actor))
	s.Require().NoError(err)
	selected, err := s.rc.CallClaimSelectedRewardsForAssets(s.ctx, bind.NewCallOptions().WithFrom(s.actor), NewClaimSelectedRewardsForAssetsRequest(s.rcAddr, assets, [][]types.Address{rewards[:1], rewards}, s.actor))
	s.Require().NoError(err)
	selectedOne, err := s.rc.CallClaimSelectedRewards(s.ctx, bind.NewCallOptions().WithFrom(s.actor), NewClaimSelectedRewardsRequest(s.rcAddr, s.stkUSDC, rewards, s.actor))
	s.Require().NoError(err)
	s.Require().Len(perAsset, 2)
	s.Require().Len(selected, 2)
	s.Require().Len(selected[1], len(rewards))
	s.Require().Len(selectedOne, len(rewards))

	s.T().Logf("Umbrella Test11ClaimRewards Result")
	s.T().Logf("\tclaimAllRewards tx %s (block %d, gas used %d), simulated %+v, %d RewardClaimed", hash, receipt.BlockNumber, receipt.GasUsed, simulated, len(claimedAll))
	s.T().Logf("\tclaimAllRewardsPermit tx %s (block %d, gas used %d), rewards nonce %s -> %s", permitHash, permitReceipt.BlockNumber, permitReceipt.GasUsed, nonce, afterPermit)
	s.T().Logf("\tBatchHelper claimRewardsPermit tx %s (block %d, gas used %d), %d rewards, nonce -> %s", helperHash, helperReceipt.BlockNumber, helperReceipt.GasUsed, len(rewards), afterHelper)
	s.T().Logf("\tSimulated ForAssets: all %+v, selected %v, selected stkUSDC %v", perAsset, selected, selectedOne)
}

func (s *UmbrellaSuite) Test12RedeemAfterCooldown() {
	snapshot, err := s.stk.GetStakerCooldown(s.ctx, nil, NewStakerRequest(s.stkWETH, s.actor))
	s.Require().NoError(err)
	if snapshot.Amount.Sign() == 0 {
		s.T().Skip("no stkWETH cooldown to redeem")
	}
	var latest core.Block
	for {
		s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
		if snapshot.Status(new(big.Int).SetUint64(latest.Timestamp)) != CooldownPending {
			break
		}
		s.T().Logf("Umbrella Test12RedeemAfterCooldown waiting: block time %d, cooldown ends %s", latest.Timestamp, snapshot.EndOfCooldown)
		select {
		case <-s.ctx.Done():
			s.FailNow("timed out waiting for the cooldown")
		case <-time.After(15 * time.Second):
		}
	}
	s.Require().Equal(CooldownRedeemable, snapshot.Status(new(big.Int).SetUint64(latest.Timestamp)))

	req := erc4626.NewRedeemRequest(s.stkWETH, snapshot.Amount, s.actor, s.actor)
	simulated, err := s.stk.CallRedeem(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req)
	s.Require().NoError(err)
	signed, err := s.stk.Redeem(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "redeem reverted")
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	withdrawals, err := erc4626.ExtractWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	cooldowns, err := ExtractStakerCooldownUpdated(receipt.Logs)
	s.Require().NoError(err)
	after, err := s.stk.GetStakerCooldown(s.ctx, at, NewStakerRequest(s.stkWETH, s.actor))
	s.Require().NoError(err)
	s.Require().Len(withdrawals, 1)
	s.Require().Zero(withdrawals[0].Shares.Cmp(snapshot.Amount))
	s.Require().LessOrEqual(ops.BigSub(simulated, withdrawals[0].Assets).Uint64(), uint64(1))
	s.Require().Zero(after.Amount.Sign())

	s.T().Logf("Umbrella Test12RedeemAfterCooldown Result")
	s.T().Logf("\tTx %s (block %d, gas used %d), redeemed %s stkWETH -> %s WETH (simulated %s), %d StakerCooldownUpdated, cooldown left %s", hash, receipt.BlockNumber, receipt.GasUsed, withdrawals[0].Shares, withdrawals[0].Assets, simulated, len(cooldowns), after.Amount)
}

func (s *UmbrellaSuite) Test13BatchHelperRedeem() {
	snapshot, err := s.stk.GetStakerCooldown(s.ctx, nil, NewStakerRequest(s.stkUSDC, s.actor))
	s.Require().NoError(err)
	if snapshot.Amount.Sign() == 0 {
		s.T().Skip("no stkUSDC cooldown to redeem")
	}
	var latest core.Block
	for {
		s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
		if snapshot.Status(new(big.Int).SetUint64(latest.Timestamp)) != CooldownPending {
			break
		}
		s.T().Logf("Umbrella Test13BatchHelperRedeem waiting: block time %d, cooldown ends %s", latest.Timestamp, snapshot.EndOfCooldown)
		select {
		case <-s.ctx.Done():
			s.FailNow("timed out waiting for the cooldown")
		case <-time.After(15 * time.Second):
		}
	}
	s.Require().Equal(CooldownRedeemable, snapshot.Status(new(big.Int).SetUint64(latest.Timestamp)))

	allowance, err := s.erc.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.stkUSDC, s.actor, s.bhAddr))
	s.Require().NoError(err)
	if allowance.Cmp(snapshot.Amount) < 0 {
		signed, err := s.erc.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(s.stkUSDC, s.bhAddr, snapshot.Amount))
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "approve reverted")
		s.T().Logf("Umbrella Test13BatchHelperRedeem approve stkUSDC tx %s (block %d, gas used %d)", hash, receipt.BlockNumber, receipt.GasUsed)
	}

	req := NewBatchRedeemRequest(s.bhAddr, s.stkUSDC, s.usdc, snapshot.Amount)
	s.Require().NoError(s.bh.CallRedeem(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))
	signed, err := s.bh.Redeem(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "BatchHelper redeem reverted")
	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	usdcBefore, err := s.erc.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.usdc, s.actor))
	s.Require().NoError(err)
	usdcAfter, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.usdc, s.actor))
	s.Require().NoError(err)
	stkAfter, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.stkUSDC, s.actor))
	s.Require().NoError(err)
	withdrawals, err := erc4626.ExtractWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	var stkWithdraw *erc4626.WithdrawEvent
	for i := range withdrawals {
		if withdrawals[i].Contract.Equal(s.stkUSDC) {
			stkWithdraw = &withdrawals[i]
		}
	}
	s.Require().NotNil(stkWithdraw)
	s.Require().True(stkWithdraw.Owner.Equal(s.actor))
	s.Require().Zero(stkWithdraw.Shares.Cmp(snapshot.Amount))
	s.Require().Positive(ops.BigSub(usdcAfter, usdcBefore).Sign())

	s.T().Logf("Umbrella Test13BatchHelperRedeem Result")
	s.T().Logf("\tTx %s (block %d, gas used %d), redeemed %s stkUSDC -> %s waUSDC -> USDC %s -> %s, stkUSDC left %s", hash, receipt.BlockNumber, receipt.GasUsed, stkWithdraw.Shares, stkWithdraw.Assets, usdcBefore, usdcAfter, stkAfter)
}
