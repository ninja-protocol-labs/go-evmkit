package rocketpool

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
	uniswapv3 "github.com/ninja-protocol-labs/go-evmkit/protocols/uniswap/v3"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/weth"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type RocketPoolSuite struct {
	suite.Suite

	RPCURL                 string
	PrivateKeyHex          string
	StorageHex             string
	RETHHex                string
	OutdatedDepositPoolHex string
	WETHHex                string
	SwapRouterHex          string
	SwapFee                *big.Int
	ChainID                int
	Timeout                time.Duration
	ReceiptPollInterval    time.Duration
	ReceiptTimeout         time.Duration
	DepositAmount          *big.Int

	ctx    context.Context
	cancel context.CancelFunc

	client     rpc.Client
	key        *types.PrivateKey
	actor      *types.Address
	storage    *types.Address
	rethAddr   *types.Address
	pool       *types.Address
	settings   *types.Address
	outdated   *types.Address
	wethAddr   *types.Address
	swapRouter *types.Address
	startETH   *big.Int

	st     *Storage
	dp     *DepositPool
	ds     *DepositSettings
	reth   *RETH
	token  *erc20.ERC20
	weth   *weth.WETH
	router *uniswapv3.Router
}

func TestRocketPoolSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.RocketPool.Storage == "" {
		t.Skip("testenv: no Rocket Pool configured for this network")
	}

	suite.Run(t, &RocketPoolSuite{
		RPCURL:                 c.RPCURL,
		PrivateKeyHex:          c.ActorPrivateKeyHex,
		StorageHex:             c.Addresses.Protocol.RocketPool.Storage,
		RETHHex:                c.Addresses.Protocol.RocketPool.RETH,
		OutdatedDepositPoolHex: "0xDD3f50F8A6CafbE9b31a427582963f465E745AF8",
		WETHHex:                c.Addresses.Standard.WETH,
		SwapRouterHex:          c.Addresses.Protocol.Uniswap.V3.Router,
		SwapFee:                big.NewInt(500),
		ChainID:                c.Constant.ChainID,
		Timeout:                10 * time.Minute,
		ReceiptPollInterval:    c.Constant.ReceiptPollInterval,
		ReceiptTimeout:         3 * time.Minute,
		DepositAmount:          big.NewInt(10_000_000_000_000_000),
	})
}

func (s *RocketPoolSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.Require().NoError(bind.CheckChainID(s.ctx, s.client, uint64(s.ChainID)))
	s.st = NewStorage(s.client)
	s.dp = NewDepositPool(s.client)
	s.ds = NewDepositSettings(s.client)
	s.reth = NewRETH(s.client)
	s.token = erc20.New(s.client)
	s.weth = weth.New(s.client)
	s.router = uniswapv3.NewRouter(s.client)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.actor = core.PubkeyToAddress(s.key.PublicKey())

	s.storage, err = types.NewAddressFromHex(s.StorageHex)
	s.Require().NoError(err)
	s.rethAddr, err = types.NewAddressFromHex(s.RETHHex)
	s.Require().NoError(err)
	s.outdated, err = types.NewAddressFromHex(s.OutdatedDepositPoolHex)
	s.Require().NoError(err)
	s.wethAddr, err = types.NewAddressFromHex(s.WETHHex)
	s.Require().NoError(err)
	s.swapRouter, err = types.NewAddressFromHex(s.SwapRouterHex)
	s.Require().NoError(err)

	s.pool, err = s.st.GetAddress(s.ctx, nil, NewGetAddressRequest(s.storage, ContractAddressKey(ContractDepositPool)))
	s.Require().NoError(err)
	s.Require().False(s.pool.IsZero())
	s.settings, err = s.st.GetAddress(s.ctx, nil, NewGetAddressRequest(s.storage, ContractAddressKey(ContractDepositSettings)))
	s.Require().NoError(err)
	s.Require().False(s.settings.IsZero())

	var balance string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.actor.String(), rpc.BlockTagLatest, &balance)))
	s.startETH, err = encoding.Hex.DecodeBig(balance)
	s.Require().NoError(err)
}

func (s *RocketPoolSuite) TearDownSuite() {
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
		s.T().Logf("RocketPool TearDownSuite: actor balance: %v", err)
		return
	}
	endETH, err := encoding.Hex.DecodeBig(balance)
	if err != nil {
		s.T().Logf("RocketPool TearDownSuite: actor balance: %v", err)
		return
	}
	rethLeft, err := s.reth.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.rethAddr, s.actor))
	if err != nil {
		s.T().Logf("RocketPool TearDownSuite: actor rETH: %v", err)
		return
	}
	wethLeft, err := s.token.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.wethAddr, s.actor))
	if err != nil {
		s.T().Logf("RocketPool TearDownSuite: actor WETH: %v", err)
		return
	}
	s.T().Logf("RocketPool TearDownSuite: actor %s ETH %s -> %s (spent %s wei), rETH %s, WETH %s", s.actor, s.startETH, endETH, ops.BigSub(s.startETH, endETH), rethLeft, wethLeft)
}

func (s *RocketPoolSuite) Test01ReadMethods() {
	var head string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("head", &head)))
	opts := bind.NewCallOptions().WithBlock(head)
	oneReth := big.NewInt(1_000_000_000_000_000_000)

	rethFromStorage, err := s.st.GetAddress(s.ctx, opts, NewGetAddressRequest(s.storage, ContractAddressKey(ContractTokenRETH)))
	s.Require().NoError(err)
	s.Require().True(rethFromStorage.Equal(s.rethAddr))
	unset, err := s.st.GetAddress(s.ctx, opts, NewGetAddressRequest(s.storage, ContractAddressKey("rocketNoSuchContract")))
	s.Require().NoError(err)
	s.Require().True(unset.IsZero())
	symbol, err := s.reth.Symbol(s.ctx, opts, erc20.NewSymbolRequest(s.rethAddr))
	s.Require().NoError(err)
	s.Require().Equal("rETH", symbol)
	decimals, err := s.reth.Decimals(s.ctx, opts, erc20.NewDecimalsRequest(s.rethAddr))
	s.Require().NoError(err)
	s.Require().Equal(uint8(18), decimals)

	rate, err := s.reth.GetExchangeRate(s.ctx, opts, NewRocketPoolRequest(s.rethAddr))
	s.Require().NoError(err)
	s.Require().Positive(rate.Cmp(oneReth))
	ethValue, err := s.reth.GetEthValue(s.ctx, opts, NewRethAmountRequest(s.rethAddr, oneReth))
	s.Require().NoError(err)
	s.Require().Zero(ethValue.Cmp(rate))
	rethValue, err := s.reth.GetRethValue(s.ctx, opts, NewEthAmountRequest(s.rethAddr, rate))
	s.Require().NoError(err)
	s.Require().LessOrEqual(ops.BigSub(oneReth, rethValue).Uint64(), uint64(1))

	collateral, err := s.reth.GetTotalCollateral(s.ctx, opts, NewRocketPoolRequest(s.rethAddr))
	s.Require().NoError(err)
	excess, err := s.dp.GetExcessBalance(s.ctx, opts, NewRocketPoolRequest(s.pool))
	s.Require().NoError(err)
	var held string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("collateral", s.rethAddr.String(), head, &held)))
	heldWei, err := encoding.Hex.DecodeBig(held)
	s.Require().NoError(err)
	s.Require().Zero(ops.BigAdd(excess, heldWei).Cmp(collateral))
	collateralRate, err := s.reth.GetCollateralRate(s.ctx, opts, NewRocketPoolRequest(s.rethAddr))
	s.Require().NoError(err)

	enabled, err := s.ds.GetDepositEnabled(s.ctx, opts, NewRocketPoolRequest(s.settings))
	s.Require().NoError(err)
	assign, err := s.ds.GetAssignDepositsEnabled(s.ctx, opts, NewRocketPoolRequest(s.settings))
	s.Require().NoError(err)
	minDeposit, err := s.ds.GetMinimumDeposit(s.ctx, opts, NewRocketPoolRequest(s.settings))
	s.Require().NoError(err)
	maxPoolSize, err := s.ds.GetMaximumDepositPoolSize(s.ctx, opts, NewRocketPoolRequest(s.settings))
	s.Require().NoError(err)
	fee, err := s.ds.GetDepositFee(s.ctx, opts, NewRocketPoolRequest(s.settings))
	s.Require().NoError(err)
	s.Require().Less(fee.Cmp(oneReth), 0)
	poolBalance, err := s.dp.GetBalance(s.ctx, opts, NewRocketPoolRequest(s.pool))
	s.Require().NoError(err)
	maxDeposit, err := s.dp.GetMaximumDepositAmount(s.ctx, opts, NewRocketPoolRequest(s.pool))
	s.Require().NoError(err)
	if !enabled {
		s.Require().Zero(maxDeposit.Sign())
	}
	rethBalance, err := s.reth.BalanceOf(s.ctx, opts, erc20.NewBalanceOfRequest(s.rethAddr, s.actor))
	s.Require().NoError(err)

	s.T().Logf("RocketPool Test01ReadMethods Result at block %s", head)
	s.T().Logf("\tStorage %s: deposit pool %s, deposit settings %s, %s %s (%d decimals)", s.storage, s.pool, s.settings, symbol, rethFromStorage, decimals)
	s.T().Logf("\t1 rETH = %s ETH wei, getRethValue of it = %s", rate, rethValue)
	s.T().Logf("\tCollateral %s = rETH balance %s + deposit pool excess %s, collateral rate %s", collateral, heldWei, excess, collateralRate)
	s.T().Logf("\tDeposits enabled %t, assignments %t, minimum %s, fee %s / 1e18, pool cap %s", enabled, assign, minDeposit, fee, maxPoolSize)
	s.T().Logf("\tDeposit pool balance %s, maximum deposit now %s", poolBalance, maxDeposit)
	s.T().Logf("\tActor %s rETH %s", s.actor, rethBalance)
}

func (s *RocketPoolSuite) Test02CallsMapReverts() {
	var head string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("head", &head)))
	opts := bind.NewCallOptions().WithFrom(s.actor).WithBlock(head)
	balance, err := s.reth.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(head), erc20.NewBalanceOfRequest(s.rethAddr, s.actor))
	s.Require().NoError(err)

	belowErr := s.dp.CallDeposit(s.ctx, opts, NewDepositRequest(s.pool, big.NewInt(1)))
	s.Require().ErrorIs(belowErr, ErrBelowMinimumDeposit)
	s.Require().NoError(s.dp.CallDeposit(s.ctx, opts, NewDepositRequest(s.pool, s.DepositAmount)))
	outdatedErr := s.dp.CallDeposit(s.ctx, opts, NewDepositRequest(s.outdated, s.DepositAmount))
	s.Require().ErrorIs(outdatedErr, ErrOutdatedContract)
	zeroErr := s.reth.CallBurn(s.ctx, opts, NewBurnRequest(s.rethAddr, big.NewInt(0)))
	s.Require().ErrorIs(zeroErr, ErrInvalidBurnAmount)
	overErr := s.reth.CallBurn(s.ctx, opts, NewBurnRequest(s.rethAddr, ops.BigAdd(balance, big.NewInt(1))))
	s.Require().ErrorIs(overErr, erc20.ErrInsufficientBalance)

	s.T().Logf("RocketPool Test02CallsMapReverts Result at block %s", head)
	s.T().Logf("\tDeposit 1 wei: %v", belowErr)
	s.T().Logf("\tDeposit %s: ok", s.DepositAmount)
	s.T().Logf("\tDeposit %s into outdated pool %s: %v", s.DepositAmount, s.outdated, outdatedErr)
	s.T().Logf("\tBurn 0: %v", zeroErr)
	s.T().Logf("\tBurn %s over balance %s: %v", ops.BigAdd(balance, big.NewInt(1)), balance, overErr)
}

func (s *RocketPoolSuite) Test03DepositBelowMinimumReverts() {
	signed, err := s.dp.Deposit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewDepositRequest(s.pool, big.NewInt(1)))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, ErrBelowMinimumDeposit)

	s.T().Logf("RocketPool Test03DepositBelowMinimumReverts Result")
	s.T().Logf("\tError: %v", err)
}

func (s *RocketPoolSuite) Test04BurnOverBalanceReverts() {
	balance, err := s.reth.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.rethAddr, s.actor))
	s.Require().NoError(err)
	amount := ops.BigAdd(balance, big.NewInt(1))

	signed, err := s.reth.Burn(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewBurnRequest(s.rethAddr, amount))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, erc20.ErrInsufficientBalance)

	s.T().Logf("RocketPool Test04BurnOverBalanceReverts Result")
	s.T().Logf("\tBalance %s, burn %s", balance, amount)
	s.T().Logf("\tError: %v", err)
}

func (s *RocketPoolSuite) Test05Deposit() {
	minDeposit, err := s.ds.GetMinimumDeposit(s.ctx, nil, NewRocketPoolRequest(s.settings))
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(s.DepositAmount.Cmp(minDeposit), 0, "deposit %s is below the minimum %s", s.DepositAmount, minDeposit)

	signed, err := s.dp.Deposit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewDepositRequest(s.pool, s.DepositAmount))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "deposit reverted")
	beforeBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber - 1)
	beforeOpts := bind.NewCallOptions().WithBlock(beforeBlock)
	afterOpts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	s.Require().NoError(s.dp.CallDeposit(s.ctx, bind.NewCallOptions().WithFrom(s.actor).WithBlock(beforeBlock), NewDepositRequest(s.pool, s.DepositAmount)))
	fee, err := s.ds.GetDepositFee(s.ctx, beforeOpts, NewRocketPoolRequest(s.settings))
	s.Require().NoError(err)
	net := ops.BigSub(s.DepositAmount, ops.BigQuo(ops.BigMul(s.DepositAmount, fee), big.NewInt(1_000_000_000_000_000_000)))
	preview, err := s.reth.GetRethValue(s.ctx, beforeOpts, NewEthAmountRequest(s.rethAddr, net))
	s.Require().NoError(err)
	before, err := s.reth.BalanceOf(s.ctx, beforeOpts, erc20.NewBalanceOfRequest(s.rethAddr, s.actor))
	s.Require().NoError(err)
	after, err := s.reth.BalanceOf(s.ctx, afterOpts, erc20.NewBalanceOfRequest(s.rethAddr, s.actor))
	s.Require().NoError(err)
	minted := ops.BigSub(after, before)
	s.Require().Zero(minted.Cmp(preview))

	deposits, err := ExtractDepositReceived(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().True(deposits[0].Contract.Equal(s.pool))
	s.Require().True(deposits[0].From.Equal(s.actor))
	s.Require().Zero(deposits[0].Amount.Cmp(s.DepositAmount))
	mints, err := ExtractTokensMinted(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(mints, 1)
	s.Require().True(mints[0].Contract.Equal(s.rethAddr))
	s.Require().True(mints[0].To.Equal(s.actor))
	s.Require().Zero(mints[0].Amount.Cmp(minted))
	s.Require().Zero(mints[0].EthAmount.Cmp(net))

	s.T().Logf("RocketPool Test05Deposit Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tDeposited %s wei, deposit fee %s / 1e18, net %s -> %s rETH (getRethValue at block-1 %s)", s.DepositAmount, fee, net, minted, preview)
	s.T().Logf("\trETH %s -> %s", before, after)
}

func (s *RocketPoolSuite) Test06BurnOverCollateralReverts() {
	balance, err := s.reth.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.rethAddr, s.actor))
	s.Require().NoError(err)
	if balance.Sign() == 0 {
		s.T().Skipf("actor %s holds no rETH", s.actor)
	}
	value, err := s.reth.GetEthValue(s.ctx, nil, NewRethAmountRequest(s.rethAddr, balance))
	s.Require().NoError(err)
	collateral, err := s.reth.GetTotalCollateral(s.ctx, nil, NewRocketPoolRequest(s.rethAddr))
	s.Require().NoError(err)
	if value.Cmp(collateral) <= 0 {
		s.T().Skipf("collateral %s covers the actor's %s rETH worth %s", collateral, balance, value)
	}

	signed, err := s.reth.Burn(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewBurnRequest(s.rethAddr, balance))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, ErrInsufficientCollateral)

	s.T().Logf("RocketPool Test06BurnOverCollateralReverts Result")
	s.T().Logf("\tBurn %s rETH worth %s wei against collateral %s", balance, value, collateral)
	s.T().Logf("\tError: %v", err)
}

func (s *RocketPoolSuite) Test07BurnWithinCollateral() {
	balance, err := s.reth.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.rethAddr, s.actor))
	s.Require().NoError(err)
	collateral, err := s.reth.GetTotalCollateral(s.ctx, nil, NewRocketPoolRequest(s.rethAddr))
	s.Require().NoError(err)
	amount, err := s.reth.GetRethValue(s.ctx, nil, NewEthAmountRequest(s.rethAddr, collateral))
	s.Require().NoError(err)
	if amount.Cmp(balance) > 0 {
		amount = balance
	}
	if amount.Sign() == 0 {
		s.T().Skipf("collateral %s and rETH balance %s leave nothing to burn", collateral, balance)
	}
	s.Require().NoError(s.reth.CallBurn(s.ctx, bind.NewCallOptions().WithFrom(s.actor), NewBurnRequest(s.rethAddr, amount)))

	signed, err := s.reth.Burn(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewBurnRequest(s.rethAddr, amount))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "burn reverted")
	beforeBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber - 1)
	value, err := s.reth.GetEthValue(s.ctx, bind.NewCallOptions().WithBlock(beforeBlock), NewRethAmountRequest(s.rethAddr, amount))
	s.Require().NoError(err)

	burns, err := ExtractTokensBurned(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(burns, 1)
	s.Require().True(burns[0].Contract.Equal(s.rethAddr))
	s.Require().True(burns[0].From.Equal(s.actor))
	s.Require().Zero(burns[0].Amount.Cmp(amount))
	s.Require().Zero(burns[0].EthAmount.Cmp(value))
	after, err := s.reth.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewBalanceOfRequest(s.rethAddr, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(ops.BigSub(balance, after).Cmp(amount))

	s.T().Logf("RocketPool Test07BurnWithinCollateral Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tBurned %s rETH for %s ETH wei out of collateral %s", amount, burns[0].EthAmount, collateral)
	s.T().Logf("\trETH %s -> %s", balance, after)
}

func (s *RocketPoolSuite) Test08SwapRestForWETH() {
	balance, err := s.reth.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.rethAddr, s.actor))
	s.Require().NoError(err)
	if balance.Sign() == 0 {
		s.T().Skipf("actor %s holds no rETH", s.actor)
	}

	approveFee := new(big.Int)
	allowance, err := s.reth.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.rethAddr, s.actor, s.swapRouter))
	s.Require().NoError(err)
	if allowance.Cmp(balance) < 0 {
		signed, err := s.reth.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc20.NewApproveRequest(s.rethAddr, s.swapRouter, balance))
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "rETH approve reverted")
		approveFee = ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	}

	quote, err := s.router.CallExactInputSingle(s.ctx, bind.NewCallOptions().WithFrom(s.actor), uniswapv3.NewExactInputSingleRequest(s.swapRouter, uniswapv3.NewExactInputSingleParams(s.rethAddr, s.wethAddr, s.SwapFee, s.actor, balance, big.NewInt(0), big.NewInt(0)), nil))
	s.Require().NoError(err)
	minOut := ops.BigQuo(ops.BigMul(quote, big.NewInt(99)), big.NewInt(100))
	value, err := s.reth.GetEthValue(s.ctx, nil, NewRethAmountRequest(s.rethAddr, balance))
	s.Require().NoError(err)
	wethBefore, err := s.token.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.wethAddr, s.actor))
	s.Require().NoError(err)

	signed, err := s.router.ExactInputSingle(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), uniswapv3.NewExactInputSingleRequest(s.swapRouter, uniswapv3.NewExactInputSingleParams(s.rethAddr, s.wethAddr, s.SwapFee, s.actor, balance, minOut, big.NewInt(0)), nil))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "swap reverted")
	afterOpts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	rethAfter, err := s.reth.BalanceOf(s.ctx, afterOpts, erc20.NewBalanceOfRequest(s.rethAddr, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(rethAfter.Sign())
	wethAfter, err := s.token.BalanceOf(s.ctx, afterOpts, erc20.NewBalanceOfRequest(s.wethAddr, s.actor))
	s.Require().NoError(err)
	out := ops.BigSub(wethAfter, wethBefore)
	s.Require().GreaterOrEqual(out.Cmp(minOut), 0)
	left, err := s.reth.Allowance(s.ctx, afterOpts, erc20.NewAllowanceRequest(s.rethAddr, s.actor, s.swapRouter))
	s.Require().NoError(err)

	s.T().Logf("RocketPool Test08SwapRestForWETH Result")
	s.T().Logf("\tApprove fee %s wei (0 when the allowance already covered it)", approveFee)
	s.T().Logf("\tSwap tx %s (block %d, gas used %d, fee %s wei): %s rETH -> %s WETH wei, quote %s, min %s", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)), balance, out, quote, minOut)
	s.T().Logf("\tgetEthValue of the rETH %s, so the swap priced it at %s ppm of the protocol rate", value, ops.BigQuo(ops.BigMul(out, big.NewInt(1_000_000)), value))
	s.T().Logf("\trETH allowance to the router left %s", left)
}

func (s *RocketPoolSuite) Test09UnwrapWETH() {
	balance, err := s.token.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.wethAddr, s.actor))
	s.Require().NoError(err)
	if balance.Sign() == 0 {
		s.T().Skipf("actor %s holds no WETH", s.actor)
	}

	signed, err := s.weth.Withdraw(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), weth.NewWithdrawRequest(s.wethAddr, balance))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "unwrap reverted")
	after, err := s.token.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewBalanceOfRequest(s.wethAddr, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(after.Sign())

	s.T().Logf("RocketPool Test09UnwrapWETH Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, fee %s wei): %s WETH -> ETH", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)), balance)
}
