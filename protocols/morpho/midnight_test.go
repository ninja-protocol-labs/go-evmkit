package morpho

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type MidnightSuite struct {
	suite.Suite

	RPCURL              string
	Write               bool
	PrivateKeyHex       string
	MidnightHex         string
	MarketIDHex         string
	MaturedMarketIDHex  string
	LenderHex           string
	BorrowerHex         string
	ChainID             int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	CollateralAmount    *big.Int
	RepayUnits          *big.Int
	AllowanceSlot       int64
	LimitBuffer         uint64
	HelperLabel         string

	ctx    context.Context
	cancel context.CancelFunc

	client    rpc.Client
	m         *Midnight
	b         *Blue
	erc       *erc20.ERC20
	key       *types.PrivateKey
	actor     *types.Address
	helper    *types.Address
	midnight  *types.Address
	id        *types.Hash
	maturedID *types.Hash
	market    *MidnightMarket
	matured   *MidnightMarket
	lender    *types.Address
	borrower  *types.Address
	head      string
	headTime  uint64
}

func TestMidnightSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	m := c.Addresses.Protocol.Morpho
	if m.Midnight == "" || m.MidnightMarket == "" || m.MidnightMaturedMarket == "" {
		t.Skip("testenv: no Morpho Midnight markets configured for this network")
	}

	suite.Run(t, &MidnightSuite{
		RPCURL:              c.RPCURL,
		Write:               c.ActorPrivateKeyHex != "",
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		MidnightHex:         m.Midnight,
		MarketIDHex:         m.MidnightMarket,
		MaturedMarketIDHex:  m.MidnightMaturedMarket,
		LenderHex:           "0x78266e3cd1d82d2dcec306a441b9691756d184c5",
		BorrowerHex:         "0x0a918fb0668cde701735f0154a40c2f5dd5444d0",
		ChainID:             c.Constant.ChainID,
		Timeout:             15 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      max(c.Constant.ReceiptTimeout, 3*time.Minute),
		CollateralAmount:    big.NewInt(10_000),
		RepayUnits:          big.NewInt(10_000),
		AllowanceSlot:       10,
		LimitBuffer:         200,
		HelperLabel:         "morpho midnight authorized helper",
	})
}

func (s *MidnightSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.Require().NoError(bind.CheckChainID(s.ctx, s.client, uint64(s.ChainID)))
	s.m = NewMidnight(s.client)
	s.b = NewBlue(s.client)
	s.erc = erc20.New(s.client)

	var err error
	s.midnight, err = types.NewAddressFromHex(s.MidnightHex)
	s.Require().NoError(err)
	s.id, err = types.NewHashFromHex(s.MarketIDHex)
	s.Require().NoError(err)
	s.maturedID, err = types.NewHashFromHex(s.MaturedMarketIDHex)
	s.Require().NoError(err)
	s.lender, err = types.NewAddressFromHex(s.LenderHex)
	s.Require().NoError(err)
	s.borrower, err = types.NewAddressFromHex(s.BorrowerHex)
	s.Require().NoError(err)
	var block core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &block)))
	s.head = encoding.Hex.EncodeUint64(block.Number)
	s.headTime = block.Timestamp
	at := bind.NewCallOptions().WithBlock(s.head)
	s.market, err = s.m.GetMarket(s.ctx, at, NewMidnightIDRequest(s.midnight, s.id))
	s.Require().NoError(err)
	s.matured, err = s.m.GetMarket(s.ctx, at, NewMidnightIDRequest(s.midnight, s.maturedID))
	s.Require().NoError(err)
	if s.Write {
		s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
		s.Require().NoError(err)
		s.actor = core.PubkeyToAddress(s.key.PublicKey())
		helperKey, err := types.NewPrivateKeyFromBytes(core.Keccak256(append(s.key.Bytes(), []byte(s.HelperLabel)...)).Bytes())
		s.Require().NoError(err)
		s.helper = core.PubkeyToAddress(helperKey.PublicKey())
		return
	}
	s.helper = types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
}

func (s *MidnightSuite) TearDownSuite() {
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *MidnightSuite) Test01RolesAndEnabledParams() {
	opts := bind.NewCallOptions().WithBlock(s.head)

	configurator, err := s.m.GetConfigurator(s.ctx, opts, NewMidnightRequest(s.midnight))
	s.Require().NoError(err)
	s.Require().False(configurator.IsZero())
	feeSetter, err := s.m.GetFeeSetter(s.ctx, opts, NewMidnightRequest(s.midnight))
	s.Require().NoError(err)
	feeClaimer, err := s.m.GetFeeClaimer(s.ctx, opts, NewMidnightRequest(s.midnight))
	s.Require().NoError(err)
	tickSpacingSetter, err := s.m.GetTickSpacingSetter(s.ctx, opts, NewMidnightRequest(s.midnight))
	s.Require().NoError(err)

	for i := range s.market.CollateralParams {
		lltvEnabled, err := s.m.IsLltvEnabled(s.ctx, opts, NewMidnightEnabledRequest(s.midnight, (&s.market.CollateralParams[i]).Lltv))
		s.Require().NoError(err)
		s.Require().True(lltvEnabled)
		cursorEnabled, err := s.m.IsLiquidationCursorEnabled(s.ctx, opts, NewMidnightEnabledRequest(s.midnight, (&s.market.CollateralParams[i]).LiquidationCursor))
		s.Require().NoError(err)
		s.Require().True(cursorEnabled)
	}
	odd, err := s.m.IsLltvEnabled(s.ctx, opts, NewMidnightEnabledRequest(s.midnight, new(big.Int).Add((&s.market.CollateralParams[0]).Lltv, big.NewInt(1))))
	s.Require().NoError(err)
	s.Require().False(odd)

	var cbps [7]uint16
	for i := range cbps {
		cbps[i], err = s.m.GetDefaultSettlementFeeCbp(s.ctx, opts, NewMidnightDefaultSettlementFeeRequest(s.midnight, s.market.LoanToken, i))
		s.Require().NoError(err)
	}
	continuousFee, err := s.m.GetDefaultContinuousFee(s.ctx, opts, NewMidnightLoanTokenRequest(s.midnight, s.market.LoanToken))
	s.Require().NoError(err)
	consumed, err := s.m.GetConsumed(s.ctx, opts, NewMidnightConsumedRequest(s.midnight, s.helper, s.id))
	s.Require().NoError(err)
	s.Require().Zero(consumed.Sign())
	locked, err := s.m.IsLiquidationLocked(s.ctx, opts, NewMidnightPositionRequest(s.midnight, s.id, s.borrower))
	s.Require().NoError(err)
	s.Require().False(locked)

	s.T().Logf("Midnight %s Test01RolesAndEnabledParams Result", s.midnight)
	s.T().Logf("\tConfigurator %s, fee setter %s, fee claimer %s, tick spacing setter %s", configurator, feeSetter, feeClaimer, tickSpacingSetter)
	s.T().Logf("\tDefault settlement fee cbps %v, default continuous fee %d for loan token %s", cbps, continuousFee, s.market.LoanToken)
}

func (s *MidnightSuite) Test02MarketIDsRoundTrip() {
	opts := bind.NewCallOptions().WithBlock(s.head)

	id, err := s.market.ID()
	s.Require().NoError(err)
	s.Require().True(id.Equal(s.id))
	s.Require().Equal(int64(s.ChainID), s.market.ChainID.Int64())
	s.Require().True(s.market.Midnight.Equal(s.midnight))
	s.Require().Len(s.market.CollateralParams, 2)
	s.Require().Positive(s.market.Maturity.Cmp(new(big.Int).SetUint64(s.headTime)))
	maturedID, err := s.matured.ID()
	s.Require().NoError(err)
	s.Require().True(maturedID.Equal(s.maturedID))
	s.Require().True(s.matured.LoanToken.Equal(s.market.LoanToken))
	s.Require().LessOrEqual(s.matured.Maturity.Cmp(new(big.Int).SetUint64(s.headTime)), 0)

	touched, err := s.m.CallTouchMarket(s.ctx, opts, NewMidnightMarketRequest(s.midnight, s.market))
	s.Require().NoError(err)
	s.Require().True(touched.Equal(s.id))
	touched, err = s.m.CallTouchMarket(s.ctx, opts, NewMidnightMarketRequest(s.midnight, s.matured))
	s.Require().NoError(err)
	s.Require().True(touched.Equal(s.maturedID))

	limit := new(big.Int).Mul(big.NewInt(999_000_000_000_000_000), ops.Pow10(18))
	for i := range s.market.CollateralParams {
		lif, err := MidnightMaxLif((&s.market.CollateralParams[i]).Lltv, (&s.market.CollateralParams[i]).LiquidationCursor)
		s.Require().NoError(err)
		s.Require().LessOrEqual(lif.Cmp(new(big.Int).Mul(big.NewInt(2), ops.Pow10(18))), 0)
		if (&s.market.CollateralParams[i]).Lltv.Cmp(ops.Pow10(18)) < 0 {
			s.Require().LessOrEqual(new(big.Int).Mul((&s.market.CollateralParams[i]).Lltv, lif).Cmp(limit), 0)
		}
	}

	s.T().Logf("Midnight %s Test02MarketIDsRoundTrip Result", s.midnight)
	s.T().Logf("\tActive %s matures at %s with %d collaterals, matured %s at %s", s.id, s.market.Maturity, len(s.market.CollateralParams), s.maturedID, s.matured.Maturity)
}

func (s *MidnightSuite) Test03MaturedMarketSettlement() {
	opts := bind.NewCallOptions().WithBlock(s.head)

	state, err := s.m.GetMarketState(s.ctx, opts, NewMidnightIDRequest(s.midnight, s.maturedID))
	s.Require().NoError(err)
	s.Require().Positive(int(state.TickSpacing))
	s.Require().LessOrEqual(state.Withdrawable.Cmp(state.TotalUnits), 0)

	position, err := s.m.GetPosition(s.ctx, opts, NewMidnightPositionRequest(s.midnight, s.maturedID, s.lender))
	s.Require().NoError(err)
	s.Require().Positive(position.Credit.Sign())
	updated, err := s.m.GetUpdatedPosition(s.ctx, opts, NewMidnightMarketUserRequest(s.midnight, s.matured, s.lender))
	s.Require().NoError(err)
	mirror, err := position.UpdateView(state.LossFactor, s.matured.Maturity, s.headTime)
	s.Require().NoError(err)
	s.Require().Zero(mirror.Credit.Cmp(updated.Credit))
	s.Require().Zero(mirror.PendingFee.Cmp(updated.PendingFee))
	s.Require().Zero(mirror.AccruedFee.Cmp(updated.AccruedFee))
	s.Require().Zero(updated.PendingFee.Sign())

	face, err := updated.FaceValue()
	s.Require().NoError(err)
	s.Require().Zero(face.Cmp(updated.Credit))
	settleable, err := updated.WithdrawableUnits(state.Withdrawable)
	s.Require().NoError(err)
	s.Require().Zero(settleable.Cmp(ops.BigMin(face, state.Withdrawable)))

	for _, ttm := range []int64{0, 43_200, 259_200, 3_888_000, 8_640_000, 17_280_000, 34_560_000} {
		onchain, err := s.m.GetSettlementFee(s.ctx, opts, NewMidnightSettlementFeeRequest(s.midnight, s.maturedID, big.NewInt(ttm)))
		s.Require().NoError(err)
		offline, err := state.SettlementFee(big.NewInt(ttm))
		s.Require().NoError(err)
		s.Require().Zero(onchain.Cmp(offline), ttm)
	}

	s.T().Logf("Midnight %s Test03MaturedMarketSettlement Result", s.midnight)
	s.T().Logf("\tMarket %s at block %s: total units %s, withdrawable %s, loss factor %s, settlement fee cbps %v", s.maturedID, s.head, state.TotalUnits, state.Withdrawable, state.LossFactor, state.SettlementFeeCbps)
	s.T().Logf("\tLender %s: stored credit %s, pending fee %s, updated credit %s, settleable %s", s.lender, position.Credit, position.PendingFee, updated.Credit, settleable)
}

func (s *MidnightSuite) Test04RevertsMapToSentinels() {
	from := bind.NewCallOptions().WithFrom(s.helper).WithBlock(s.head)

	err := s.m.CallWithdraw(s.ctx, from, NewMidnightWithdrawRequest(s.midnight, s.matured, big.NewInt(1), s.lender, s.helper))
	s.Require().ErrorIs(err, ErrUnauthorized)

	unknown := core.Keccak256([]byte("morpho midnight unknown market"))
	_, err = s.m.GetMarket(s.ctx, from, NewMidnightIDRequest(s.midnight, unknown))
	s.Require().ErrorIs(err, ErrMarketNotCreated)
	_, err = s.m.GetSettlementFee(s.ctx, from, NewMidnightSettlementFeeRequest(s.midnight, unknown, big.NewInt(0)))
	s.Require().ErrorIs(err, ErrMarketNotCreated)

	s.T().Logf("Midnight %s Test04RevertsMapToSentinels Result", s.midnight)
	s.T().Logf("\tWithdraw for another account and reads of an unknown market map to %v and %v", ErrUnauthorized, ErrMarketNotCreated)
}

func (s *MidnightSuite) Test05SetIsAuthorizedGrantAndRevoke() {
	if !s.Write {
		s.T().Skip("testenv: no actor key, so the suite does not send transactions")
	}

	grant, err := s.m.SetIsAuthorized(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewMidnightSetIsAuthorizedRequest(s.midnight, s.helper, true, s.actor))
	s.Require().NoError(err)
	grantHash, err := grant.Hash()
	s.Require().NoError(err)
	grantReceipt, err := tx.WaitForReceipt(s.ctx, s.client, grantHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(grantReceipt.Status, "setIsAuthorized grant transaction reverted")
	granted, err := ExtractMidnightAuthorizations(grantReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(granted, 1)
	s.Require().True(granted[0].Contract.Equal(s.midnight))
	s.Require().True(granted[0].Caller.Equal(s.actor))
	s.Require().True(granted[0].Authorized.Equal(s.helper))
	s.Require().True(granted[0].OnBehalf.Equal(s.actor))
	s.Require().True(granted[0].IsAuthorized)
	isAuthorized, err := s.m.IsAuthorized(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(grantReceipt.BlockNumber)), NewMidnightIsAuthorizedRequest(s.midnight, s.actor, s.helper))
	s.Require().NoError(err)
	s.Require().True(isAuthorized)

	revoke, err := s.m.SetIsAuthorized(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewMidnightSetIsAuthorizedRequest(s.midnight, s.helper, false, s.actor))
	s.Require().NoError(err)
	revokeHash, err := revoke.Hash()
	s.Require().NoError(err)
	revokeReceipt, err := tx.WaitForReceipt(s.ctx, s.client, revokeHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(revokeReceipt.Status, "setIsAuthorized revoke transaction reverted")
	revoked, err := ExtractMidnightAuthorizations(revokeReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(revoked, 1)
	s.Require().False(revoked[0].IsAuthorized)
	isAuthorized, err = s.m.IsAuthorized(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(revokeReceipt.BlockNumber)), NewMidnightIsAuthorizedRequest(s.midnight, s.actor, s.helper))
	s.Require().NoError(err)
	s.Require().False(isAuthorized)

	s.T().Logf("Midnight %s Test05SetIsAuthorizedGrantAndRevoke Result", s.midnight)
	s.T().Logf("\tGrant tx: %s (block %d), revoke tx: %s (block %d), helper %s", grantHash, grantReceipt.BlockNumber, revokeHash, revokeReceipt.BlockNumber, s.helper)
}

func (s *MidnightSuite) Test06SupplyAndWithdrawCollateral() {
	if !s.Write {
		s.T().Skip("testenv: no actor key, so the suite does not send transactions")
	}
	token := (&s.market.CollateralParams[0]).Token
	balance, err := s.erc.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(token, s.actor))
	s.Require().NoError(err)
	if balance.Cmp(s.CollateralAmount) < 0 {
		s.T().Skipf("actor %s holds %s of collateral %s, the supply needs %s", s.actor, balance, token, s.CollateralAmount)
	}

	approve, err := s.erc.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(token, s.midnight, s.CollateralAmount))
	s.Require().NoError(err)
	approveHash, err := approve.Hash()
	s.Require().NoError(err)
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")

	approved := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(approveReceipt.BlockNumber))
	before, err := s.m.GetPosition(s.ctx, approved, NewMidnightPositionRequest(s.midnight, s.id, s.actor))
	s.Require().NoError(err)
	held, err := s.m.GetCollateral(s.ctx, approved, NewMidnightCollateralRequest(s.midnight, s.id, s.actor, 0))
	s.Require().NoError(err)
	s.Require().NoError(s.m.CallSupplyCollateral(s.ctx, bind.NewCallOptions().WithFrom(s.actor).WithBlock(encoding.Hex.EncodeUint64(approveReceipt.BlockNumber)), NewMidnightSupplyCollateralRequest(s.midnight, s.market, 0, s.CollateralAmount, s.actor)))

	supply, err := s.m.SupplyCollateral(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewMidnightSupplyCollateralRequest(s.midnight, s.market, 0, s.CollateralAmount, s.actor))
	s.Require().NoError(err)
	supplyHash, err := supply.Hash()
	s.Require().NoError(err)
	supplyReceipt, err := tx.WaitForReceipt(s.ctx, s.client, supplyHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(supplyReceipt.Status, "supplyCollateral transaction reverted")
	supplies, err := ExtractMidnightCollateralSupplies(supplyReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(supplies, 1)
	s.Require().True(supplies[0].ID.Equal(s.id))
	s.Require().True(supplies[0].Collateral.Equal(token))
	s.Require().True(supplies[0].OnBehalf.Equal(s.actor))
	s.Require().Zero(supplies[0].Assets.Cmp(s.CollateralAmount))

	supplied := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(supplyReceipt.BlockNumber))
	after, err := s.m.GetPosition(s.ctx, supplied, NewMidnightPositionRequest(s.midnight, s.id, s.actor))
	s.Require().NoError(err)
	s.Require().Equal(uint(1), after.CollateralBitmap.Bit(0))
	grown, err := s.m.GetCollateral(s.ctx, supplied, NewMidnightCollateralRequest(s.midnight, s.id, s.actor, 0))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(grown, held).Cmp(s.CollateralAmount))
	allowance, err := s.erc.Allowance(s.ctx, supplied, erc20.NewAllowanceRequest(token, s.actor, s.midnight))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Sign())

	withdraw, err := s.m.WithdrawCollateral(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewMidnightWithdrawCollateralRequest(s.midnight, s.market, 0, s.CollateralAmount, s.actor, s.actor))
	s.Require().NoError(err)
	withdrawHash, err := withdraw.Hash()
	s.Require().NoError(err)
	withdrawReceipt, err := tx.WaitForReceipt(s.ctx, s.client, withdrawHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(withdrawReceipt.Status, "withdrawCollateral transaction reverted")
	withdrawals, err := ExtractMidnightCollateralWithdrawals(withdrawReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawals, 1)
	s.Require().True(withdrawals[0].Collateral.Equal(token))
	s.Require().True(withdrawals[0].Receiver.Equal(s.actor))
	s.Require().Zero(withdrawals[0].Assets.Cmp(s.CollateralAmount))

	withdrawn := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(withdrawReceipt.BlockNumber))
	left, err := s.m.GetCollateral(s.ctx, withdrawn, NewMidnightCollateralRequest(s.midnight, s.id, s.actor, 0))
	s.Require().NoError(err)
	s.Require().Zero(left.Cmp(held))
	final, err := s.m.GetPosition(s.ctx, withdrawn, NewMidnightPositionRequest(s.midnight, s.id, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(final.CollateralBitmap.Cmp(before.CollateralBitmap))
	back, err := s.erc.BalanceOf(s.ctx, withdrawn, erc20.NewBalanceOfRequest(token, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(back.Cmp(balance))

	s.T().Logf("Midnight %s Test06SupplyAndWithdrawCollateral Result", s.midnight)
	s.T().Logf("\tSupply tx: %s (block %d, gas used %d), bitmap %s -> %s", supplyHash, supplyReceipt.BlockNumber, supplyReceipt.GasUsed, before.CollateralBitmap, after.CollateralBitmap)
	s.T().Logf("\tWithdraw tx: %s (block %d, gas used %d), %s of %s back", withdrawHash, withdrawReceipt.BlockNumber, withdrawReceipt.GasUsed, withdrawals[0].Assets, token)
}

func (s *MidnightSuite) Test07ZeroRepayAndWithdrawMulticall() {
	if !s.Write {
		s.T().Skip("testenv: no actor key, so the suite does not send transactions")
	}
	none := new(big.Int)
	from := bind.NewCallOptions().WithFrom(s.actor)
	s.Require().NoError(s.m.CallRepay(s.ctx, from, NewMidnightRepayRequest(s.midnight, s.market, none, s.actor)))
	s.Require().NoError(s.m.CallWithdraw(s.ctx, from, NewMidnightWithdrawRequest(s.midnight, s.matured, none, s.actor, s.actor)))

	repay, err := EncodeMidnightRepay(s.market, none, s.actor)
	s.Require().NoError(err)
	withdraw, err := EncodeMidnightWithdraw(s.matured, none, s.actor, s.actor)
	s.Require().NoError(err)
	signed, err := s.m.Multicall(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewMidnightMulticallRequest(s.midnight, [][]byte{repay, withdraw}))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "multicall transaction reverted")

	repays, err := ExtractMidnightRepays(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(repays, 1)
	s.Require().True(repays[0].ID.Equal(s.id))
	s.Require().True(repays[0].Caller.Equal(s.actor))
	s.Require().True(repays[0].OnBehalf.Equal(s.actor))
	s.Require().True(repays[0].Payer.Equal(s.actor))
	s.Require().Zero(repays[0].Units.Sign())
	withdrawals, err := ExtractMidnightWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawals, 1)
	s.Require().True(withdrawals[0].ID.Equal(s.maturedID))
	s.Require().True(withdrawals[0].Receiver.Equal(s.actor))
	s.Require().Zero(withdrawals[0].Units.Sign())
	s.Require().Zero(withdrawals[0].PendingFeeDecrease.Sign())

	s.T().Logf("Midnight %s Test07ZeroRepayAndWithdrawMulticall Result", s.midnight)
	s.T().Logf("\tMulticall tx: %s (block %d, gas used %d), %d logs", hash, receipt.BlockNumber, receipt.GasUsed, len(receipt.Logs))
}

func (s *MidnightSuite) Test08HolderSimulations() {
	opts := bind.NewCallOptions().WithBlock(s.head)

	state, err := s.m.GetMarketState(s.ctx, opts, NewMidnightIDRequest(s.midnight, s.maturedID))
	s.Require().NoError(err)
	updated, err := s.m.GetUpdatedPosition(s.ctx, opts, NewMidnightMarketUserRequest(s.midnight, s.matured, s.lender))
	s.Require().NoError(err)
	face, err := updated.FaceValue()
	s.Require().NoError(err)
	settleable, err := updated.WithdrawableUnits(state.Withdrawable)
	s.Require().NoError(err)
	s.Require().Zero(settleable.Cmp(ops.BigMin(face, state.Withdrawable)))
	s.Require().Positive(settleable.Sign())
	decrease, err := updated.PendingFeeDecrease(settleable)
	s.Require().NoError(err)
	s.Require().Zero(decrease.Sign())
	s.Require().NoError(s.m.CallWithdraw(s.ctx, bind.NewCallOptions().WithFrom(s.lender).WithBlock(s.head), NewMidnightWithdrawRequest(s.midnight, s.matured, settleable, s.lender, s.lender)))
	simulated, err := s.m.CallUpdatePosition(s.ctx, opts, NewMidnightMarketUserRequest(s.midnight, s.matured, s.lender))
	s.Require().NoError(err)
	s.Require().Zero(simulated.Credit.Cmp(updated.Credit))

	position, err := s.m.GetPosition(s.ctx, opts, NewMidnightPositionRequest(s.midnight, s.id, s.borrower))
	s.Require().NoError(err)
	s.Require().Positive(position.Debt.Sign())
	healthy, err := s.m.IsHealthy(s.ctx, opts, NewMidnightMarketUserRequest(s.midnight, s.market, s.borrower))
	s.Require().NoError(err)
	collateral := make([]*big.Int, 0, len(s.market.CollateralParams))
	prices := make([]*big.Int, 0, len(s.market.CollateralParams))
	for i := range s.market.CollateralParams {
		held, err := s.m.GetCollateral(s.ctx, opts, NewMidnightCollateralRequest(s.midnight, s.id, s.borrower, i))
		s.Require().NoError(err)
		collateral = append(collateral, held)
		price, err := s.b.GetOraclePrice(s.ctx, opts, NewBlueRequest((&s.market.CollateralParams[i]).Oracle))
		s.Require().NoError(err)
		prices = append(prices, price)
	}
	maxDebt, err := s.market.MaxDebt(position.CollateralBitmap, collateral, prices)
	s.Require().NoError(err)
	s.Require().Equal(maxDebt.Cmp(position.Debt) >= 0, healthy)
	s.Require().True(healthy)

	balance, err := s.erc.BalanceOf(s.ctx, opts, erc20.NewBalanceOfRequest(s.market.LoanToken, s.borrower))
	s.Require().NoError(err)
	if balance.Cmp(s.RepayUnits) < 0 {
		s.T().Skipf("borrower %s holds %s of loan token %s, the repay needs %s", s.borrower, balance, s.market.LoanToken, s.RepayUnits)
	}
	inner, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256), s.borrower, big.NewInt(s.AllowanceSlot))
	s.Require().NoError(err)
	outer, err := abi.Pack(abi.NewTypes(abi.Address, abi.Bytes32), s.midnight, core.Keccak256(inner).Bytes())
	s.Require().NoError(err)
	units, err := abi.Pack(abi.NewTypes(abi.Uint256), s.RepayUnits)
	s.Require().NoError(err)
	override := rpc.NewStateOverride().WithStateDiff(s.market.LoanToken, core.Keccak256(outer).Array(), types.NewHashFromBytes(units).Array())
	overridden, err := s.erc.Allowance(s.ctx, bind.NewCallOptions().WithBlock(s.head).WithStateOverride(override), erc20.NewAllowanceRequest(s.market.LoanToken, s.borrower, s.midnight))
	s.Require().NoError(err)
	s.Require().Zero(overridden.Cmp(s.RepayUnits))
	s.Require().NoError(s.m.CallRepay(s.ctx, bind.NewCallOptions().WithFrom(s.borrower).WithBlock(s.head).WithStateOverride(override), NewMidnightRepayRequest(s.midnight, s.market, s.RepayUnits, s.borrower)))
	err = s.m.CallRepay(s.ctx, bind.NewCallOptions().WithFrom(s.borrower).WithBlock(s.head), NewMidnightRepayRequest(s.midnight, s.market, s.RepayUnits, s.borrower))
	s.Require().Error(err)

	s.T().Logf("Midnight %s Test08HolderSimulations Result", s.midnight)
	s.T().Logf("\tLender %s settles %s of credit %s (withdrawable %s) in %s", s.lender, settleable, updated.Credit, state.Withdrawable, s.maturedID)
	s.T().Logf("\tBorrower %s: debt %s, max debt %s, bitmap %s, repay of %s simulates with an overridden allowance", s.borrower, position.Debt, maxDebt, position.CollateralBitmap, s.RepayUnits)
}
