package morpho

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/weth"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type BlueSuite struct {
	suite.Suite

	RPCURL              string
	Write               bool
	PrivateKeyHex       string
	BlueHex             string
	IRMHex              string
	MarketIDHex         string
	ChainID             int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	SupplyAmount        *big.Int
	CollateralAmount    *big.Int
	BorrowAmount        *big.Int
	LimitBuffer         uint64
	HelperLabel         string

	ctx    context.Context
	cancel context.CancelFunc

	client rpc.Client
	b      *Blue
	erc    *erc20.ERC20
	key    *types.PrivateKey
	actor  *types.Address
	helper *types.Address
	blue   *types.Address
	irm    *types.Address
	id     *types.Hash
	params *MarketParams
	head   string
}

func TestBlueSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	m := c.Addresses.Protocol.Morpho
	if m.Blue == "" || m.BlueMarket == "" {
		t.Skip("testenv: no Morpho Blue market configured for this network")
	}

	suite.Run(t, &BlueSuite{
		RPCURL:              c.RPCURL,
		Write:               c.ActorPrivateKeyHex != "",
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		BlueHex:             m.Blue,
		IRMHex:              m.AdaptiveCurveIRM,
		MarketIDHex:         m.BlueMarket,
		ChainID:             c.Constant.ChainID,
		Timeout:             15 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      max(c.Constant.ReceiptTimeout, 3*time.Minute),
		SupplyAmount:        big.NewInt(10_000),
		CollateralAmount:    big.NewInt(100_000_000_000_000),
		BorrowAmount:        big.NewInt(10_000),
		LimitBuffer:         200,
		HelperLabel:         "morpho blue authorized helper",
	})
}

func (s *BlueSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.Require().NoError(bind.CheckChainID(s.ctx, s.client, uint64(s.ChainID)))
	s.b = NewBlue(s.client)
	s.erc = erc20.New(s.client)

	var err error
	s.blue, err = types.NewAddressFromHex(s.BlueHex)
	s.Require().NoError(err)
	s.irm, err = types.NewAddressFromHex(s.IRMHex)
	s.Require().NoError(err)
	s.id, err = types.NewHashFromHex(s.MarketIDHex)
	s.Require().NoError(err)
	s.params, err = s.b.GetMarketParams(s.ctx, nil, NewBlueIDRequest(s.blue, s.id))
	s.Require().NoError(err)
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("head", &s.head)))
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

func (s *BlueSuite) TearDownSuite() {
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *BlueSuite) Test01MarketAndProtocol() {
	opts := bind.NewCallOptions().WithBlock(s.head)

	id, err := s.params.ID()
	s.Require().NoError(err)
	s.Require().True(id.Equal(s.id))
	s.Require().True(s.params.Irm.Equal(s.irm))
	irmEnabled, err := s.b.IsIrmEnabled(s.ctx, opts, NewBlueAccountRequest(s.blue, s.params.Irm))
	s.Require().NoError(err)
	s.Require().True(irmEnabled)
	lltvEnabled, err := s.b.IsLltvEnabled(s.ctx, opts, NewBlueLltvRequest(s.blue, s.params.Lltv))
	s.Require().NoError(err)
	s.Require().True(lltvEnabled)
	owner, err := s.b.GetOwner(s.ctx, opts, NewBlueRequest(s.blue))
	s.Require().NoError(err)
	s.Require().False(owner.IsZero())
	_, err = s.b.GetFeeRecipient(s.ctx, opts, NewBlueRequest(s.blue))
	s.Require().NoError(err)

	separator, err := s.b.GetDomainSeparator(s.ctx, opts, NewBlueRequest(s.blue))
	s.Require().NoError(err)
	local, err := eip712.DomainSeparator(eip712.NewDomain("", "", big.NewInt(int64(s.ChainID)), s.blue, nil))
	s.Require().NoError(err)
	s.Require().True(separator.Equal(local))

	unknown, err := s.b.GetMarketParams(s.ctx, opts, NewBlueIDRequest(s.blue, types.NewHashFromBytes(make([]byte, 32))))
	s.Require().NoError(err)
	s.Require().True(unknown.LoanToken.IsZero())

	s.T().Logf("Blue %s Test01MarketAndProtocol Result at block %s", s.blue, s.head)
	s.T().Logf("\tMarket %s: loan %s, collateral %s, oracle %s, irm %s, lltv %s", s.id, s.params.LoanToken, s.params.CollateralToken, s.params.Oracle, s.params.Irm, s.params.Lltv)
}

func (s *BlueSuite) Test02ExpectedMarketAndPrice() {
	opts := bind.NewCallOptions().WithBlock(s.head)

	stored, err := s.b.GetMarket(s.ctx, opts, NewBlueIDRequest(s.blue, s.id))
	s.Require().NoError(err)
	expected, err := s.b.GetExpectedMarket(s.ctx, opts, NewBlueMarketRequest(s.blue, s.params))
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(expected.TotalBorrowAssets.Cmp(stored.TotalBorrowAssets), 0)
	s.Require().GreaterOrEqual(expected.TotalSupplyAssets.Cmp(stored.TotalSupplyAssets), 0)
	s.Require().Zero(expected.TotalBorrowShares.Cmp(stored.TotalBorrowShares))
	s.Require().GreaterOrEqual(expected.LastUpdate.Cmp(stored.LastUpdate), 0)
	s.Require().LessOrEqual(expected.TotalBorrowAssets.Cmp(expected.TotalSupplyAssets), 0)

	rate, err := s.b.GetBorrowRateView(s.ctx, opts, NewBlueBorrowRateRequest(s.irm, s.params, stored))
	s.Require().NoError(err)
	s.Require().Positive(rate.Sign())
	target, err := s.b.GetRateAtTarget(s.ctx, opts, NewBlueIDRequest(s.irm, s.id))
	s.Require().NoError(err)
	s.Require().Positive(target.Sign())

	price, err := s.b.GetOraclePrice(s.ctx, opts, NewBlueRequest(s.params.Oracle))
	s.Require().NoError(err)
	s.Require().Positive(price.Sign())
	maxBorrow, err := MaxBorrow(s.CollateralAmount, price, s.params.Lltv)
	s.Require().NoError(err)
	s.Require().Greater(maxBorrow.Cmp(s.BorrowAmount), 0)
	liquidation, err := LiquidationPrice(s.CollateralAmount, s.BorrowAmount, s.params.Lltv)
	s.Require().NoError(err)
	s.Require().Negative(liquidation.Cmp(price))

	s.T().Logf("Blue %s Test02ExpectedMarketAndPrice Result at block %s", s.blue, s.head)
	s.T().Logf("\tBorrow %s -> %s, supply %s -> %s, last update %s -> %s", stored.TotalBorrowAssets, expected.TotalBorrowAssets, stored.TotalSupplyAssets, expected.TotalSupplyAssets, stored.LastUpdate, expected.LastUpdate)
	s.T().Logf("\tBorrow rate %s/s, rate at target %s/s, price %s", rate, target, price)
	s.T().Logf("\t%s collateral borrows up to %s; borrowing %s liquidates below price %s", s.CollateralAmount, maxBorrow, s.BorrowAmount, liquidation)
}

func (s *BlueSuite) Test03RevertsMapToSentinels() {
	from := bind.NewCallOptions().WithFrom(s.helper).WithBlock(s.head)
	none := new(big.Int)

	wrong := NewMarketParams(s.params.LoanToken, s.params.CollateralToken, s.params.Oracle, s.params.Irm, new(big.Int).Add(s.params.Lltv, big.NewInt(1)))
	_, err := s.b.CallSupply(s.ctx, from, NewBlueSupplyRequest(s.blue, wrong, s.SupplyAmount, none, s.helper))
	s.Require().ErrorIs(err, ErrMarketNotCreated)

	_, err = s.b.CallBorrow(s.ctx, from, NewBlueWithdrawRequest(s.blue, s.params, s.BorrowAmount, none, s.helper, s.helper))
	s.Require().ErrorIs(err, ErrInsufficientCollateral)

	_, err = s.b.CallBorrow(s.ctx, from, NewBlueWithdrawRequest(s.blue, s.params, s.BorrowAmount, none, s.blue, s.helper))
	s.Require().ErrorIs(err, ErrUnauthorized)

	s.T().Logf("Blue %s Test03RevertsMapToSentinels Result", s.blue)
	s.T().Logf("\tWrong lltv, borrow without collateral and borrow for another account map to %v, %v and %v", ErrMarketNotCreated, ErrInsufficientCollateral, ErrUnauthorized)
}

func (s *BlueSuite) Test04SupplyAndWithdraw() {
	if !s.Write {
		s.T().Skip("testenv: no actor key, so the suite does not send transactions")
	}
	balance, err := s.erc.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.params.LoanToken, s.actor))
	s.Require().NoError(err)
	if balance.Cmp(s.SupplyAmount) < 0 {
		s.T().Skipf("actor %s holds %s of loan token %s, supply needs %s", s.actor, balance, s.params.LoanToken, s.SupplyAmount)
	}
	none := new(big.Int)

	approve, err := s.erc.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(s.params.LoanToken, s.blue, s.SupplyAmount))
	s.Require().NoError(err)
	approveHash, err := approve.Hash()
	s.Require().NoError(err)
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")

	before, err := s.b.GetPosition(s.ctx, nil, NewBluePositionRequest(s.blue, s.id, s.actor))
	s.Require().NoError(err)
	simulated, err := s.b.CallSupply(s.ctx, bind.NewCallOptions().WithFrom(s.actor), NewBlueSupplyRequest(s.blue, s.params, s.SupplyAmount, none, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(simulated.Assets.Cmp(s.SupplyAmount))

	signed, err := s.b.Supply(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewBlueSupplyRequest(s.blue, s.params, s.SupplyAmount, none, s.actor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "supply transaction reverted")
	supplies, err := ExtractBlueSupplies(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(supplies, 1)
	s.Require().True(supplies[0].ID.Equal(s.id))
	s.Require().Zero(supplies[0].Assets.Cmp(s.SupplyAmount))

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	position, err := s.b.GetPosition(s.ctx, at, NewBluePositionRequest(s.blue, s.id, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(position.SupplyShares, before.SupplyShares).Cmp(supplies[0].Shares))
	market, err := s.b.GetMarket(s.ctx, at, NewBlueIDRequest(s.blue, s.id))
	s.Require().NoError(err)
	worth, err := market.SupplyAssets(NewPosition(supplies[0].Shares, new(big.Int), new(big.Int)))
	s.Require().NoError(err)
	s.Require().LessOrEqual(new(big.Int).Sub(s.SupplyAmount, worth).Int64(), int64(1))

	withdraw, err := s.b.Withdraw(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewBlueWithdrawRequest(s.blue, s.params, none, position.SupplyShares, s.actor, s.actor))
	s.Require().NoError(err)
	withdrawHash, err := withdraw.Hash()
	s.Require().NoError(err)
	withdrawReceipt, err := tx.WaitForReceipt(s.ctx, s.client, withdrawHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(withdrawReceipt.Status, "withdraw transaction reverted")
	withdrawals, err := ExtractBlueWithdrawals(withdrawReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawals, 1)
	s.Require().Zero(withdrawals[0].Shares.Cmp(position.SupplyShares))
	left, err := s.b.GetPosition(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(withdrawReceipt.BlockNumber)), NewBluePositionRequest(s.blue, s.id, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(left.SupplyShares.Sign())

	s.T().Logf("Blue %s Test04SupplyAndWithdraw Result", s.blue)
	s.T().Logf("\tSupply tx: %s (block %d, gas used %d), %s assets for %s shares", hash, receipt.BlockNumber, receipt.GasUsed, supplies[0].Assets, supplies[0].Shares)
	s.T().Logf("\tWithdraw tx: %s (block %d, gas used %d), %s shares for %s assets", withdrawHash, withdrawReceipt.BlockNumber, withdrawReceipt.GasUsed, withdrawals[0].Shares, withdrawals[0].Assets)
}

func (s *BlueSuite) Test05CollateralBorrowRepay() {
	if !s.Write {
		s.T().Skip("testenv: no actor key, so the suite does not send transactions")
	}
	loanBalance, err := s.erc.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.params.LoanToken, s.actor))
	s.Require().NoError(err)
	if loanBalance.Cmp(new(big.Int).Add(s.BorrowAmount, big.NewInt(100))) < 0 {
		s.T().Skipf("actor %s holds %s of loan token %s, repay needs the borrow plus interest", s.actor, loanBalance, s.params.LoanToken)
	}
	none := new(big.Int)
	w := weth.New(s.client)

	wrapped, err := s.erc.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.params.CollateralToken, s.actor))
	s.Require().NoError(err)
	wrapHere := wrapped.Cmp(s.CollateralAmount) < 0
	if wrapHere {
		deposit, err := w.Deposit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), weth.NewDepositRequest(s.params.CollateralToken, s.CollateralAmount))
		s.Require().NoError(err)
		depositHash, err := deposit.Hash()
		s.Require().NoError(err)
		depositReceipt, err := tx.WaitForReceipt(s.ctx, s.client, depositHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(depositReceipt.Status, "wrap transaction reverted")
	}

	for _, approval := range []struct {
		token  *types.Address
		amount *big.Int
	}{
		{s.params.CollateralToken, s.CollateralAmount},
		{s.params.LoanToken, new(big.Int).Add(s.BorrowAmount, big.NewInt(100))},
	} {
		approve, err := s.erc.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(approval.token, s.blue, approval.amount))
		s.Require().NoError(err)
		approveHash, err := approve.Hash()
		s.Require().NoError(err)
		approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(approveReceipt.Status, "approve transaction reverted")
	}

	s.Require().NoError(s.b.CallSupplyCollateral(s.ctx, bind.NewCallOptions().WithFrom(s.actor), NewBlueSupplyCollateralRequest(s.blue, s.params, s.CollateralAmount, s.actor)))
	collateralTx, err := s.b.SupplyCollateral(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewBlueSupplyCollateralRequest(s.blue, s.params, s.CollateralAmount, s.actor))
	s.Require().NoError(err)
	collateralHash, err := collateralTx.Hash()
	s.Require().NoError(err)
	collateralReceipt, err := tx.WaitForReceipt(s.ctx, s.client, collateralHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(collateralReceipt.Status, "supplyCollateral transaction reverted")
	collaterals, err := ExtractBlueSupplyCollaterals(collateralReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(collaterals, 1)
	s.Require().Zero(collaterals[0].Assets.Cmp(s.CollateralAmount))

	simulated, err := s.b.CallBorrow(s.ctx, bind.NewCallOptions().WithFrom(s.actor), NewBlueWithdrawRequest(s.blue, s.params, s.BorrowAmount, none, s.actor, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(simulated.Assets.Cmp(s.BorrowAmount))
	borrowTx, err := s.b.Borrow(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewBlueWithdrawRequest(s.blue, s.params, s.BorrowAmount, none, s.actor, s.actor))
	s.Require().NoError(err)
	borrowHash, err := borrowTx.Hash()
	s.Require().NoError(err)
	borrowReceipt, err := tx.WaitForReceipt(s.ctx, s.client, borrowHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(borrowReceipt.Status, "borrow transaction reverted")
	borrows, err := ExtractBlueBorrows(borrowReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(borrows, 1)
	s.Require().Zero(borrows[0].Assets.Cmp(s.BorrowAmount))

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(borrowReceipt.BlockNumber))
	position, err := s.b.GetPosition(s.ctx, at, NewBluePositionRequest(s.blue, s.id, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(position.BorrowShares.Cmp(borrows[0].Shares))
	s.Require().Zero(position.Collateral.Cmp(s.CollateralAmount))
	market, err := s.b.GetMarket(s.ctx, at, NewBlueIDRequest(s.blue, s.id))
	s.Require().NoError(err)
	owed, err := market.BorrowAssets(position)
	s.Require().NoError(err)
	s.Require().LessOrEqual(new(big.Int).Sub(owed, s.BorrowAmount).Int64(), int64(1))
	price, err := s.b.GetOraclePrice(s.ctx, at, NewBlueRequest(s.params.Oracle))
	s.Require().NoError(err)
	maxBorrow, err := MaxBorrow(position.Collateral, price, s.params.Lltv)
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(maxBorrow.Cmp(owed), 0)
	liquidation, err := LiquidationPrice(position.Collateral, owed, s.params.Lltv)
	s.Require().NoError(err)
	s.Require().Negative(liquidation.Cmp(price))

	repaySim, err := s.b.CallRepay(s.ctx, bind.NewCallOptions().WithFrom(s.actor), NewBlueSupplyRequest(s.blue, s.params, none, position.BorrowShares, s.actor))
	s.Require().NoError(err)
	repayTx, err := s.b.Repay(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewBlueSupplyRequest(s.blue, s.params, none, position.BorrowShares, s.actor))
	s.Require().NoError(err)
	repayHash, err := repayTx.Hash()
	s.Require().NoError(err)
	repayReceipt, err := tx.WaitForReceipt(s.ctx, s.client, repayHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(repayReceipt.Status, "repay transaction reverted")
	repays, err := ExtractBlueRepays(repayReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(repays, 1)
	s.Require().Zero(repays[0].Shares.Cmp(position.BorrowShares))

	withdrawTx, err := s.b.WithdrawCollateral(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewBlueWithdrawCollateralRequest(s.blue, s.params, s.CollateralAmount, s.actor, s.actor))
	s.Require().NoError(err)
	withdrawHash, err := withdrawTx.Hash()
	s.Require().NoError(err)
	withdrawReceipt, err := tx.WaitForReceipt(s.ctx, s.client, withdrawHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(withdrawReceipt.Status, "withdrawCollateral transaction reverted")
	left, err := s.b.GetPosition(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(withdrawReceipt.BlockNumber)), NewBluePositionRequest(s.blue, s.id, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(left.BorrowShares.Sign())
	s.Require().Zero(left.Collateral.Sign())

	if wrapHere {
		unwrap, err := w.Withdraw(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), weth.NewWithdrawRequest(s.params.CollateralToken, s.CollateralAmount))
		s.Require().NoError(err)
		unwrapHash, err := unwrap.Hash()
		s.Require().NoError(err)
		unwrapReceipt, err := tx.WaitForReceipt(s.ctx, s.client, unwrapHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(unwrapReceipt.Status, "unwrap transaction reverted")
		s.T().Logf("\tUnwrap tx: %s", unwrapHash)
	}

	s.T().Logf("Blue %s Test05CollateralBorrowRepay Result", s.blue)
	s.T().Logf("\tSupplyCollateral tx: %s, %s collateral", collateralHash, s.CollateralAmount)
	s.T().Logf("\tBorrow tx: %s, %s assets for %s shares, owed %s, max borrow %s, liquidation price %s vs price %s", borrowHash, borrows[0].Assets, borrows[0].Shares, owed, maxBorrow, liquidation, price)
	s.T().Logf("\tRepay tx: %s, %s shares for %s assets (simulated %s)", repayHash, repays[0].Shares, repays[0].Assets, repaySim.Assets)
	s.T().Logf("\tWithdrawCollateral tx: %s", withdrawHash)
}

func (s *BlueSuite) Test06AuthorizationWithSig() {
	if !s.Write {
		s.T().Skip("testenv: no actor key, so the suite does not send transactions")
	}
	chainID := big.NewInt(int64(s.ChainID))
	nonce, err := s.b.GetNonce(s.ctx, nil, NewBlueAccountRequest(s.blue, s.actor))
	s.Require().NoError(err)

	expired := NewAuthorization(s.actor, s.helper, true, nonce, big.NewInt(1))
	expiredSig, err := expired.Sign(chainID, s.blue, s.key)
	s.Require().NoError(err)
	_, err = s.b.SetAuthorizationWithSig(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewBlueSetAuthorizationWithSigRequest(s.blue, expired, expiredSig))
	s.Require().ErrorIs(err, ErrSignatureExpired)

	authorization := NewAuthorization(s.actor, s.helper, true, nonce, big.NewInt(time.Now().Add(time.Hour).Unix()))
	sig, err := authorization.Sign(chainID, s.blue, s.key)
	s.Require().NoError(err)
	signed, err := s.b.SetAuthorizationWithSig(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewBlueSetAuthorizationWithSigRequest(s.blue, authorization, sig))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setAuthorizationWithSig transaction reverted")
	events, err := ExtractBlueSetAuthorizations(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Authorized.Equal(s.helper))
	s.Require().True(events[0].IsAuthorized)
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	granted, err := s.b.IsAuthorized(s.ctx, at, NewBlueIsAuthorizedRequest(s.blue, s.actor, s.helper))
	s.Require().NoError(err)
	s.Require().True(granted)
	next, err := s.b.GetNonce(s.ctx, at, NewBlueAccountRequest(s.blue, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(next.Cmp(new(big.Int).Add(nonce, big.NewInt(1))))

	_, err = s.b.SetAuthorizationWithSig(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewBlueSetAuthorizationWithSigRequest(s.blue, authorization, sig))
	s.Require().ErrorIs(err, ErrInvalidNonce)

	revoke, err := s.b.SetAuthorization(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewBlueSetAuthorizationRequest(s.blue, s.helper, false))
	s.Require().NoError(err)
	revokeHash, err := revoke.Hash()
	s.Require().NoError(err)
	revokeReceipt, err := tx.WaitForReceipt(s.ctx, s.client, revokeHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(revokeReceipt.Status, "setAuthorization transaction reverted")
	revoked, err := s.b.IsAuthorized(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(revokeReceipt.BlockNumber)), NewBlueIsAuthorizedRequest(s.blue, s.actor, s.helper))
	s.Require().NoError(err)
	s.Require().False(revoked)

	s.T().Logf("Blue %s Test06AuthorizationWithSig Result", s.blue)
	s.T().Logf("\tGrant tx: %s (nonce %s -> %s), revoke tx: %s, helper %s", hash, nonce, next, revokeHash, s.helper)
}
