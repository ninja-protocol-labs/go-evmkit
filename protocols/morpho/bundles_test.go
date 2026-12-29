package morpho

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
	"github.com/ninja-protocol-labs/go-evmkit/protocols/weth"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type BundlesSuite struct {
	suite.Suite

	RPCURL              string
	Write               bool
	PrivateKeyHex       string
	BlueHex             string
	VaultHex            string
	MarketIDHex         string
	VaultBundlesHex     string
	VaultExitHex        string
	BlueBundlesHex      string
	AllocatorHex        string
	ChainID             int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	SupplyAmount        *big.Int
	CollateralAmount    *big.Int
	BorrowAmount        *big.Int
	FeeBps              uint64
	LimitBuffer         uint64

	ctx    context.Context
	cancel context.CancelFunc

	client          rpc.Client
	bundles         *Bundles
	allocator       *PublicAllocator
	b               *Blue
	vault           *VaultV2
	erc             *erc20.ERC20
	key             *types.PrivateKey
	actor           *types.Address
	from            *types.Address
	blue            *types.Address
	vaultAddr       *types.Address
	vaultBundles    *types.Address
	vaultExit       *types.Address
	blueBundles     *types.Address
	allocatorAddr   *types.Address
	id              *types.Hash
	params          *MarketParams
	adapter         *types.Address
	liquidityParams *MarketParams
	head            string
}

func TestBundlesSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	m := c.Addresses.Protocol.Morpho
	if m.BlueBundlesV1 == "" || m.VaultBundlesV1 == "" || m.PublicAllocator == "" || m.VaultV2 == "" || m.BlueMarket == "" {
		t.Skip("testenv: no Morpho bundles, public allocator, vault or market configured for this network")
	}

	suite.Run(t, &BundlesSuite{
		RPCURL:              c.RPCURL,
		Write:               c.ActorPrivateKeyHex != "",
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		BlueHex:             m.Blue,
		VaultHex:            m.VaultV2,
		MarketIDHex:         m.BlueMarket,
		VaultBundlesHex:     m.VaultBundlesV1,
		VaultExitHex:        m.VaultExitBundlesV1,
		BlueBundlesHex:      m.BlueBundlesV1,
		AllocatorHex:        m.PublicAllocator,
		ChainID:             c.Constant.ChainID,
		Timeout:             20 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      max(c.Constant.ReceiptTimeout, 3*time.Minute),
		SupplyAmount:        big.NewInt(10_000),
		CollateralAmount:    big.NewInt(100_000_000_000_000),
		BorrowAmount:        big.NewInt(10_000),
		FeeBps:              10,
		LimitBuffer:         200,
	})
}

func (s *BundlesSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.Require().NoError(bind.CheckChainID(s.ctx, s.client, uint64(s.ChainID)))
	s.bundles = NewBundles(s.client)
	s.allocator = NewPublicAllocator(s.client)
	s.b = NewBlue(s.client)
	s.vault = NewVaultV2(s.client)
	s.erc = erc20.New(s.client)

	var err error
	s.blue, err = types.NewAddressFromHex(s.BlueHex)
	s.Require().NoError(err)
	s.vaultAddr, err = types.NewAddressFromHex(s.VaultHex)
	s.Require().NoError(err)
	s.vaultBundles, err = types.NewAddressFromHex(s.VaultBundlesHex)
	s.Require().NoError(err)
	s.vaultExit, err = types.NewAddressFromHex(s.VaultExitHex)
	s.Require().NoError(err)
	s.blueBundles, err = types.NewAddressFromHex(s.BlueBundlesHex)
	s.Require().NoError(err)
	s.allocatorAddr, err = types.NewAddressFromHex(s.AllocatorHex)
	s.Require().NoError(err)
	s.id, err = types.NewHashFromHex(s.MarketIDHex)
	s.Require().NoError(err)
	s.params, err = s.b.GetMarketParams(s.ctx, nil, NewBlueIDRequest(s.blue, s.id))
	s.Require().NoError(err)
	s.adapter, err = s.vault.GetLiquidityAdapter(s.ctx, nil, NewVaultV2Request(s.vaultAddr))
	s.Require().NoError(err)
	liquidityData, err := s.vault.GetLiquidityData(s.ctx, nil, NewVaultV2Request(s.vaultAddr))
	s.Require().NoError(err)
	s.liquidityParams, err = DecodeBlueIDToMarketParams(liquidityData)
	s.Require().NoError(err)
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("head", &s.head)))
	s.from = types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	if s.Write {
		s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
		s.Require().NoError(err)
		s.actor = core.PubkeyToAddress(s.key.PublicKey())
		s.from = s.actor
	}
}

func (s *BundlesSuite) TearDownSuite() {
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *BundlesSuite) Test01AllocatorSettings() {
	opts := bind.NewCallOptions().WithBlock(s.head)

	data, err := s.allocator.GetVaultData(s.ctx, opts, NewPublicAllocatorVaultRequest(s.allocatorAddr, s.vaultAddr))
	s.Require().NoError(err)
	active, err := s.allocator.IsActiveAdapter(s.ctx, opts, NewPublicAllocatorAdapterRequest(s.allocatorAddr, s.vaultAddr, s.adapter))
	s.Require().NoError(err)
	s.Require().True(active)

	liquidityID, err := AdapterMarketID(s.adapter, s.liquidityParams)
	s.Require().NoError(err)
	liquidityAllocation, err := s.vault.GetAllocation(s.ctx, opts, NewVaultV2IDRequest(s.vaultAddr, liquidityID))
	s.Require().NoError(err)
	s.Require().Positive(liquidityAllocation.Sign())
	canPull, err := s.allocator.CanPullFromMarket(s.ctx, opts, NewPublicAllocatorMarketRequest(s.allocatorAddr, s.vaultAddr, liquidityID))
	s.Require().NoError(err)

	blueID, err := AdapterMarketID(s.adapter, s.params)
	s.Require().NoError(err)
	blueAllocation, err := s.vault.GetAllocation(s.ctx, opts, NewVaultV2IDRequest(s.vaultAddr, blueID))
	s.Require().NoError(err)
	s.Require().Positive(blueAllocation.Sign())
	blueCap, err := s.allocator.GetAbsoluteCap(s.ctx, opts, NewPublicAllocatorMarketRequest(s.allocatorAddr, s.vaultAddr, blueID))
	s.Require().NoError(err)

	s.T().Logf("Bundles %s Test01AllocatorSettings Result at block %s", s.allocatorAddr, s.head)
	s.T().Logf("\tVault %s: can pull from idle %t, penalty %d, liquidity adapter %s active", s.vaultAddr, data.CanPullFromIdle, data.Penalty, s.adapter)
	s.T().Logf("\tLiquidity market %s: allocation %s, can pull %t", liquidityID, liquidityAllocation, canPull)
	s.T().Logf("\tReference market %s: allocation %s, allocator cap %s", blueID, blueAllocation, blueCap)
}

func (s *BundlesSuite) Test02SimulationsAndReverts() {
	opts := bind.NewCallOptions().WithFrom(s.from).WithBlock(s.head)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())

	data, err := s.allocator.GetVaultData(s.ctx, opts, NewPublicAllocatorVaultRequest(s.allocatorAddr, s.vaultAddr))
	s.Require().NoError(err)
	reallocation := NewReallocation(s.vaultAddr, s.adapter, s.liquidityParams, s.adapter, s.params, big.NewInt(1), data.Penalty)
	s.Require().NoError(s.allocator.CallReallocate(s.ctx, opts, NewPublicAllocationRequest(s.allocatorAddr, reallocation)))

	wrongPenalty := NewReallocation(s.vaultAddr, s.adapter, s.liquidityParams, s.adapter, s.params, big.NewInt(1), data.Penalty+1)
	s.Require().ErrorIs(s.allocator.CallReallocate(s.ctx, opts, NewPublicAllocationRequest(s.allocatorAddr, wrongPenalty)), ErrIncorrectPenalty)
	inactive := NewReallocation(s.vaultAddr, s.blue, s.liquidityParams, s.adapter, s.params, big.NewInt(1), data.Penalty)
	s.Require().ErrorIs(s.allocator.CallReallocate(s.ctx, opts, NewPublicAllocationRequest(s.allocatorAddr, inactive)), ErrInactiveAdapter)

	expired := s.bundles.CallBlueBundlesSupply(s.ctx, opts, NewBlueBundlesSupplyRequest(s.blueBundles, s.params, s.SupplyAmount, nil, nil, big.NewInt(1)))
	s.Require().ErrorIs(expired, ErrDeadlinePassed)
	unauthorized := s.bundles.CallBlueBundlesWithdraw(s.ctx, opts, NewBlueBundlesWithdrawRequest(s.blueBundles, s.params, s.SupplyAmount, new(big.Int), nil, nil, nil, deadline))
	s.Require().ErrorIs(unauthorized, ErrUnauthorized)

	adapters, err := s.vault.GetAdaptersLength(s.ctx, opts, NewVaultV2Request(s.vaultAddr))
	s.Require().NoError(err)
	force := s.bundles.CallVaultExitForceWithdraw(s.ctx, opts, NewVaultExitForceWithdrawRequest(s.vaultExit, s.vaultAddr, s.adapter, s.SupplyAmount, new(big.Int), nil, nil, deadline))
	if adapters.Cmp(big.NewInt(1)) != 0 {
		s.Require().ErrorIs(force, ErrInvalidAdaptersLength)
	}

	s.T().Logf("Bundles %s Test02SimulationsAndReverts Result at block %s", s.blueBundles, s.head)
	s.T().Logf("\tReallocating 1 from the liquidity market to the reference market simulates; penalty %d+1 and an inactive adapter map to %v and %v", data.Penalty, ErrIncorrectPenalty, ErrInactiveAdapter)
	s.T().Logf("\tExpired deadline maps to %v, withdrawing without authorization to %v, and a force withdrawal from a vault with %s adapters to %v", ErrDeadlinePassed, ErrUnauthorized, adapters, ErrInvalidAdaptersLength)
}

func (s *BundlesSuite) Test03VaultBundlesDepositAndWithdraw() {
	if !s.Write {
		s.T().Skip("testenv: no actor key, so the suite does not send transactions")
	}
	asset := s.params.LoanToken
	balance, err := s.erc.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(asset, s.actor))
	s.Require().NoError(err)
	if balance.Cmp(s.SupplyAmount) < 0 {
		s.T().Skipf("actor %s holds %s of %s, the deposit needs %s", s.actor, balance, asset, s.SupplyAmount)
	}
	fee := NewReferralFee(ReferralFeePctFromBps(s.FeeBps), s.actor)
	feeAssets, err := fee.Deduct(s.SupplyAmount)
	s.Require().NoError(err)
	toDeposit := new(big.Int).Sub(s.SupplyAmount, feeAssets)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	sharesBefore, err := s.erc.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.vaultAddr, s.actor))
	s.Require().NoError(err)

	preview, err := s.vault.PreviewDeposit(s.ctx, nil, erc4626.NewPreviewDepositRequest(s.vaultAddr, toDeposit))
	s.Require().NoError(err)
	quoted, err := DepositSharePriceE27(toDeposit, preview)
	s.Require().NoError(err)
	maxPrice := new(big.Int).Div(new(big.Int).Mul(quoted, big.NewInt(101)), big.NewInt(100))

	approve, err := s.erc.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(asset, s.vaultBundles, s.SupplyAmount))
	s.Require().NoError(err)
	approveHash, err := approve.Hash()
	s.Require().NoError(err)
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")

	tooTight := s.bundles.CallVaultBundlesDeposit(s.ctx, bind.NewCallOptions().WithFrom(s.actor), NewVaultBundlesDepositRequest(s.vaultBundles, s.vaultAddr, s.SupplyAmount, big.NewInt(1), nil, fee, deadline))
	s.Require().ErrorIs(tooTight, ErrSlippageExceeded)
	s.Require().NoError(s.bundles.CallVaultBundlesDeposit(s.ctx, bind.NewCallOptions().WithFrom(s.actor), NewVaultBundlesDepositRequest(s.vaultBundles, s.vaultAddr, s.SupplyAmount, maxPrice, nil, fee, deadline)))

	deposit, err := s.bundles.VaultBundlesDeposit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewVaultBundlesDepositRequest(s.vaultBundles, s.vaultAddr, s.SupplyAmount, maxPrice, nil, fee, deadline))
	s.Require().NoError(err)
	depositHash, err := deposit.Hash()
	s.Require().NoError(err)
	depositReceipt, err := tx.WaitForReceipt(s.ctx, s.client, depositHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(depositReceipt.Status, "vaultBundlesV1Deposit transaction reverted")
	transfers, err := erc20.ExtractTransfers(depositReceipt.Logs)
	s.Require().NoError(err)
	feePaid := false
	for _, transfer := range transfers {
		if transfer.Contract.Equal(asset) && transfer.From.Equal(s.vaultBundles) && transfer.To.Equal(s.actor) && transfer.Value.Cmp(feeAssets) == 0 {
			feePaid = true
		}
	}
	s.Require().True(feePaid, "no referral fee transfer of %s", feeAssets)

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(depositReceipt.BlockNumber))
	sharesAfter, err := s.erc.BalanceOf(s.ctx, at, erc20.NewBalanceOfRequest(s.vaultAddr, s.actor))
	s.Require().NoError(err)
	minted := new(big.Int).Sub(sharesAfter, sharesBefore)
	s.Require().Positive(minted.Sign())
	realized, err := DepositSharePriceE27(toDeposit, minted)
	s.Require().NoError(err)
	s.Require().LessOrEqual(realized.Cmp(maxPrice), 0)

	shareApprove, err := s.erc.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(s.vaultAddr, s.vaultBundles, minted))
	s.Require().NoError(err)
	shareApproveHash, err := shareApprove.Hash()
	s.Require().NoError(err)
	shareApproveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, shareApproveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(shareApproveReceipt.Status, "share approve transaction reverted")

	withdraw, err := s.bundles.VaultBundlesWithdraw(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewVaultBundlesWithdrawRequest(s.vaultBundles, s.vaultAddr, new(big.Int), minted, nil, fee, deadline))
	s.Require().NoError(err)
	withdrawHash, err := withdraw.Hash()
	s.Require().NoError(err)
	withdrawReceipt, err := tx.WaitForReceipt(s.ctx, s.client, withdrawHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(withdrawReceipt.Status, "vaultBundlesV1Withdraw transaction reverted")

	end := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(withdrawReceipt.BlockNumber))
	sharesEnd, err := s.erc.BalanceOf(s.ctx, end, erc20.NewBalanceOfRequest(s.vaultAddr, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(sharesEnd.Cmp(sharesBefore))
	balanceEnd, err := s.erc.BalanceOf(s.ctx, end, erc20.NewBalanceOfRequest(asset, s.actor))
	s.Require().NoError(err)
	s.Require().LessOrEqual(new(big.Int).Sub(balance, balanceEnd).Int64(), int64(2))
	for _, spender := range []struct{ token, spender *types.Address }{{asset, s.vaultBundles}, {s.vaultAddr, s.vaultBundles}} {
		left, err := s.erc.Allowance(s.ctx, end, erc20.NewAllowanceRequest(spender.token, s.actor, spender.spender))
		s.Require().NoError(err)
		s.Require().Zero(left.Sign())
	}

	s.T().Logf("Bundles %s Test03VaultBundlesDepositAndWithdraw Result", s.vaultBundles)
	s.T().Logf("\tDeposit tx: %s (gas used %d), %s assets with a %s fee, %s shares at price %s under max %s", depositHash, depositReceipt.GasUsed, s.SupplyAmount, feeAssets, minted, realized, maxPrice)
	s.T().Logf("\tWithdraw tx: %s (gas used %d), balance %s -> %s", withdrawHash, withdrawReceipt.GasUsed, balance, balanceEnd)
}

func (s *BundlesSuite) Test04BlueBundlesSupplyBorrowRepay() {
	if !s.Write {
		s.T().Skip("testenv: no actor key, so the suite does not send transactions")
	}
	loan := s.params.LoanToken
	balance, err := s.erc.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(loan, s.actor))
	s.Require().NoError(err)
	if balance.Cmp(new(big.Int).Add(s.SupplyAmount, big.NewInt(200))) < 0 {
		s.T().Skipf("actor %s holds %s of %s, the supply and repay need %s plus interest", s.actor, balance, loan, s.SupplyAmount)
	}
	fee := NewReferralFee(ReferralFeePctFromBps(s.FeeBps), s.actor)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	chainID := big.NewInt(int64(s.ChainID))
	before, err := s.b.GetPosition(s.ctx, nil, NewBluePositionRequest(s.blue, s.id, s.actor))
	s.Require().NoError(err)

	approve, err := s.erc.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(loan, s.blueBundles, s.SupplyAmount))
	s.Require().NoError(err)
	approveHash, err := approve.Hash()
	s.Require().NoError(err)
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")

	s.Require().NoError(s.bundles.CallBlueBundlesSupply(s.ctx, bind.NewCallOptions().WithFrom(s.actor), NewBlueBundlesSupplyRequest(s.blueBundles, s.params, s.SupplyAmount, nil, fee, deadline)))
	supply, err := s.bundles.BlueBundlesSupply(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewBlueBundlesSupplyRequest(s.blueBundles, s.params, s.SupplyAmount, nil, fee, deadline))
	s.Require().NoError(err)
	supplyHash, err := supply.Hash()
	s.Require().NoError(err)
	supplyReceipt, err := tx.WaitForReceipt(s.ctx, s.client, supplyHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(supplyReceipt.Status, "blueBundlesV1Supply transaction reverted")
	supplies, err := ExtractBlueSupplies(supplyReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(supplies, 1)
	feeAssets, err := fee.Deduct(s.SupplyAmount)
	s.Require().NoError(err)
	s.Require().Zero(supplies[0].Assets.Cmp(new(big.Int).Sub(s.SupplyAmount, feeAssets)))
	s.Require().True(supplies[0].OnBehalf.Equal(s.actor))

	nonce, err := s.b.GetNonce(s.ctx, nil, NewBlueAccountRequest(s.blue, s.actor))
	s.Require().NoError(err)
	sig, err := NewAuthorization(s.actor, s.blueBundles, true, nonce, deadline).Sign(chainID, s.blue, s.key)
	s.Require().NoError(err)
	authorization := NewSignedAuthorization(nonce, deadline, sig)
	s.Require().NoError(s.bundles.CallBlueBundlesWithdraw(s.ctx, bind.NewCallOptions().WithFrom(s.actor), NewBlueBundlesWithdrawRequest(s.blueBundles, s.params, new(big.Int), supplies[0].Shares, authorization, nil, fee, deadline)))
	withdraw, err := s.bundles.BlueBundlesWithdraw(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewBlueBundlesWithdrawRequest(s.blueBundles, s.params, new(big.Int), supplies[0].Shares, authorization, nil, fee, deadline))
	s.Require().NoError(err)
	withdrawHash, err := withdraw.Hash()
	s.Require().NoError(err)
	withdrawReceipt, err := tx.WaitForReceipt(s.ctx, s.client, withdrawHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(withdrawReceipt.Status, "blueBundlesV1Withdraw transaction reverted")
	withdrawals, err := ExtractBlueWithdrawals(withdrawReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawals, 1)
	s.Require().Zero(withdrawals[0].Shares.Cmp(supplies[0].Shares))
	granted, err := s.b.IsAuthorized(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(withdrawReceipt.BlockNumber)), NewBlueIsAuthorizedRequest(s.blue, s.actor, s.blueBundles))
	s.Require().NoError(err)
	s.Require().True(granted)

	maxLtv := new(big.Int).Div(s.params.Lltv, big.NewInt(2))
	native := bind.NewCallOptions().WithFrom(s.actor).WithValue(s.CollateralAmount)
	tight := s.bundles.CallBlueBundlesSupplyCollateralAndBorrow(s.ctx, native, NewBlueBundlesBorrowRequest(s.blueBundles, s.params, s.CollateralAmount, s.BorrowAmount, big.NewInt(1), nil, nil, nil, fee, deadline))
	s.Require().ErrorIs(tight, ErrLtvExceeded)
	data, err := s.allocator.GetVaultData(s.ctx, nil, NewPublicAllocatorVaultRequest(s.allocatorAddr, s.vaultAddr))
	s.Require().NoError(err)
	reallocations := []PublicAllocation{*NewReallocation(s.vaultAddr, s.adapter, s.liquidityParams, s.adapter, s.params, big.NewInt(1), data.Penalty)}
	s.Require().NoError(s.bundles.CallBlueBundlesSupplyCollateralAndBorrow(s.ctx, bind.NewCallOptions().WithFrom(s.actor).WithValue(s.CollateralAmount), NewBlueBundlesBorrowRequest(s.blueBundles, s.params, s.CollateralAmount, s.BorrowAmount, maxLtv, nil, nil, reallocations, fee, deadline)))

	borrow, err := s.bundles.BlueBundlesSupplyCollateralAndBorrow(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)).WithValue(s.CollateralAmount), NewBlueBundlesBorrowRequest(s.blueBundles, s.params, s.CollateralAmount, s.BorrowAmount, maxLtv, nil, nil, nil, fee, deadline))
	s.Require().NoError(err)
	borrowHash, err := borrow.Hash()
	s.Require().NoError(err)
	borrowReceipt, err := tx.WaitForReceipt(s.ctx, s.client, borrowHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(borrowReceipt.Status, "blueBundlesV1SupplyCollateralAndBorrow transaction reverted")
	borrows, err := ExtractBlueBorrows(borrowReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(borrows, 1)
	s.Require().Zero(borrows[0].Assets.Cmp(s.BorrowAmount))
	s.Require().True(borrows[0].OnBehalf.Equal(s.actor))

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(borrowReceipt.BlockNumber))
	position, err := s.b.GetPosition(s.ctx, at, NewBluePositionRequest(s.blue, s.id, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(position.Collateral, before.Collateral).Cmp(s.CollateralAmount))
	market, err := s.b.GetMarket(s.ctx, at, NewBlueIDRequest(s.blue, s.id))
	s.Require().NoError(err)
	owed, err := market.BorrowAssets(position)
	s.Require().NoError(err)
	onTop, err := fee.OnTop(owed)
	s.Require().NoError(err)
	maxRepay := new(big.Int).Add(new(big.Int).Add(owed, onTop), big.NewInt(100))

	repayApprove, err := s.erc.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(loan, s.blueBundles, maxRepay))
	s.Require().NoError(err)
	repayApproveHash, err := repayApprove.Hash()
	s.Require().NoError(err)
	repayApproveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, repayApproveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(repayApproveReceipt.Status, "approve transaction reverted")

	repayReq := NewBlueBundlesRepayRequest(s.blueBundles, s.params, new(big.Int), ops.MaxUint(256), maxRepay, position.Collateral, ops.MaxUint(256), nil, nil, fee, deadline)
	s.Require().NoError(s.bundles.CallBlueBundlesRepayAndWithdrawCollateral(s.ctx, bind.NewCallOptions().WithFrom(s.actor), repayReq))
	repay, err := s.bundles.BlueBundlesRepayAndWithdrawCollateral(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), repayReq)
	s.Require().NoError(err)
	repayHash, err := repay.Hash()
	s.Require().NoError(err)
	repayReceipt, err := tx.WaitForReceipt(s.ctx, s.client, repayHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(repayReceipt.Status, "blueBundlesV1RepayAndWithdrawCollateral transaction reverted")
	repays, err := ExtractBlueRepays(repayReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(repays, 1)
	s.Require().Zero(repays[0].Shares.Cmp(position.BorrowShares))

	end := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(repayReceipt.BlockNumber))
	left, err := s.b.GetPosition(s.ctx, end, NewBluePositionRequest(s.blue, s.id, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(left.BorrowShares.Sign())
	s.Require().Zero(left.Collateral.Sign())
	allowance, err := s.erc.Allowance(s.ctx, end, erc20.NewAllowanceRequest(loan, s.actor, s.blueBundles))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Sign())

	unwrap, err := weth.New(s.client).Withdraw(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), weth.NewWithdrawRequest(s.params.CollateralToken, s.CollateralAmount))
	s.Require().NoError(err)
	unwrapHash, err := unwrap.Hash()
	s.Require().NoError(err)
	unwrapReceipt, err := tx.WaitForReceipt(s.ctx, s.client, unwrapHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(unwrapReceipt.Status, "unwrap transaction reverted")

	revoke, err := s.b.SetAuthorization(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewBlueSetAuthorizationRequest(s.blue, s.blueBundles, false))
	s.Require().NoError(err)
	revokeHash, err := revoke.Hash()
	s.Require().NoError(err)
	revokeReceipt, err := tx.WaitForReceipt(s.ctx, s.client, revokeHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(revokeReceipt.Status, "setAuthorization transaction reverted")
	revoked, err := s.b.IsAuthorized(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(revokeReceipt.BlockNumber)), NewBlueIsAuthorizedRequest(s.blue, s.actor, s.blueBundles))
	s.Require().NoError(err)
	s.Require().False(revoked)
	balanceEnd, err := s.erc.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(loan, s.actor))
	s.Require().NoError(err)

	s.T().Logf("Bundles %s Test04BlueBundlesSupplyBorrowRepay Result", s.blueBundles)
	s.T().Logf("\tSupply tx: %s, %s assets after a %s fee for %s shares", supplyHash, supplies[0].Assets, feeAssets, supplies[0].Shares)
	s.T().Logf("\tWithdraw tx with signed authorization: %s, %s shares for %s assets", withdrawHash, withdrawals[0].Shares, withdrawals[0].Assets)
	s.T().Logf("\tBorrow tx with %s native collateral: %s, %s assets for %s shares", s.CollateralAmount, borrowHash, borrows[0].Assets, borrows[0].Shares)
	s.T().Logf("\tRepay tx: %s, %s shares for %s assets plus %s fee cap, max repay %s", repayHash, repays[0].Shares, repays[0].Assets, onTop, maxRepay)
	s.T().Logf("\tUnwrap tx: %s, revoke tx: %s, loan balance %s -> %s", unwrapHash, revokeHash, balance, balanceEnd)
}
