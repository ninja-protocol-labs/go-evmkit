package gsm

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type GSMSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	GSMHex              string
	RegistryHex         string
	StableSymbol        string
	ChainID             int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64
	SellAmount          *big.Int
	BuyAmount           *big.Int
	Write               bool

	ctx    context.Context
	cancel context.CancelFunc

	client   rpc.Client
	key      *types.PrivateKey
	actor    *types.Address
	addr     *types.Address
	gho      *types.Address
	stata    *types.Address
	stable   *types.Address
	chainID  *big.Int
	startETH *big.Int

	gsm   *GSM
	erc   *erc20.ERC20
	vault *erc4626.ERC4626
}

func TestGSMSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Aave.GSM.USDC == "" {
		t.Skip("testenv: no Aave USDC GSM configured for this network")
	}

	suite.Run(t, &GSMSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		GSMHex:              c.Addresses.Protocol.Aave.GSM.USDC,
		RegistryHex:         c.Addresses.Protocol.Aave.GSM.Registry,
		StableSymbol:        "USDC",
		ChainID:             c.Constant.ChainID,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      3 * time.Minute,
		LimitBuffer:         200,
		SellAmount:          big.NewInt(300_000),
		BuyAmount:           big.NewInt(100_000),
		Write:               c.ActorPrivateKeyHex != "",
	})
}

func (s *GSMSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.Require().NoError(bind.CheckChainID(s.ctx, s.client, uint64(s.ChainID)))
	s.gsm = NewGSM(s.client)
	s.erc = erc20.New(s.client)
	s.vault = erc4626.New(s.client)
	s.chainID = big.NewInt(int64(s.ChainID))

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.actor = core.PubkeyToAddress(s.key.PublicKey())
	s.addr, err = types.NewAddressFromHex(s.GSMHex)
	s.Require().NoError(err)
	s.gho, err = s.gsm.GhoToken(s.ctx, nil, NewGSMRequest(s.addr))
	s.Require().NoError(err)
	s.stata, err = s.gsm.UnderlyingAsset(s.ctx, nil, NewGSMRequest(s.addr))
	s.Require().NoError(err)
	s.stable, err = s.vault.Asset(s.ctx, nil, erc4626.NewAssetRequest(s.stata))
	s.Require().NoError(err)

	var balance string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.actor.String(), rpc.BlockTagLatest, &balance)))
	s.startETH, err = encoding.Hex.DecodeBig(balance)
	s.Require().NoError(err)
}

func (s *GSMSuite) TearDownSuite() {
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
		s.T().Logf("GSM TearDownSuite: actor balance: %v", err)
		return
	}
	endETH, err := encoding.Hex.DecodeBig(balance)
	if err != nil {
		s.T().Logf("GSM TearDownSuite: actor balance: %v", err)
		return
	}
	stableLeft, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.stable, s.actor))
	if err != nil {
		s.T().Logf("GSM TearDownSuite: actor %s: %v", s.StableSymbol, err)
		return
	}
	stataLeft, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.stata, s.actor))
	if err != nil {
		s.T().Logf("GSM TearDownSuite: actor stata: %v", err)
		return
	}
	ghoLeft, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.gho, s.actor))
	if err != nil {
		s.T().Logf("GSM TearDownSuite: actor GHO: %v", err)
		return
	}
	s.T().Logf("GSM TearDownSuite: actor %s native %s -> %s (spent %s wei), %s %s, stata %s, GHO %s", s.actor, s.startETH, endETH, ops.BigSub(s.startETH, endETH), s.StableSymbol, stableLeft, stataLeft, ghoLeft)
}

func (s *GSMSuite) Test01ReadMethods() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(latest.Number))
	req := NewGSMRequest(s.addr)

	revision, err := s.gsm.Revision(s.ctx, opts, req)
	s.Require().NoError(err)
	priceStrategy, err := s.gsm.PriceStrategy(s.ctx, opts, req)
	s.Require().NoError(err)
	feeStrategy, err := s.gsm.FeeStrategy(s.ctx, opts, req)
	s.Require().NoError(err)
	reserve, err := s.gsm.GhoReserve(s.ctx, opts, req)
	s.Require().NoError(err)
	treasury, err := s.gsm.GhoTreasury(s.ctx, opts, req)
	s.Require().NoError(err)
	canSwap, err := s.gsm.CanSwap(s.ctx, opts, req)
	s.Require().NoError(err)
	frozen, err := s.gsm.IsFrozen(s.ctx, opts, req)
	s.Require().NoError(err)
	seized, err := s.gsm.IsSeized(s.ctx, opts, req)
	s.Require().NoError(err)
	liquidity, err := s.gsm.AvailableLiquidity(s.ctx, opts, req)
	s.Require().NoError(err)
	exposure, err := s.gsm.AvailableUnderlyingExposure(s.ctx, opts, req)
	s.Require().NoError(err)
	exposureCap, err := s.gsm.ExposureCap(s.ctx, opts, req)
	s.Require().NoError(err)
	limit, err := s.gsm.Limit(s.ctx, opts, req)
	s.Require().NoError(err)
	used, err := s.gsm.Used(s.ctx, opts, req)
	s.Require().NoError(err)
	fees, err := s.gsm.AccruedFees(s.ctx, opts, req)
	s.Require().NoError(err)
	backing, err := s.gsm.CurrentBacking(s.ctx, opts, req)
	s.Require().NoError(err)
	nonce, err := s.gsm.Nonces(s.ctx, opts, NewNoncesRequest(s.addr, s.actor))
	s.Require().NoError(err)
	separator, err := s.gsm.DomainSeparator(s.ctx, opts, req)
	s.Require().NoError(err)
	want, err := eip712.DomainSeparator(NewDomain(s.chainID, s.addr))
	s.Require().NoError(err)
	buyTypehash, err := s.gsm.BuyAssetWithSigTypehash(s.ctx, opts, req)
	s.Require().NoError(err)
	sellTypehash, err := s.gsm.SellAssetWithSigTypehash(s.ctx, opts, req)
	s.Require().NoError(err)
	symbol, err := s.erc.Symbol(s.ctx, opts, erc20.NewSymbolRequest(s.stable))
	s.Require().NoError(err)
	held, err := s.erc.BalanceOf(s.ctx, opts, erc20.NewBalanceOfRequest(s.stata, s.addr))
	s.Require().NoError(err)

	s.Require().Equal("1", revision.String())
	s.Require().Equal(s.StableSymbol, symbol)
	s.Require().False(priceStrategy.IsZero())
	s.Require().False(reserve.IsZero())
	s.Require().Equal(!frozen && !seized, canSwap)
	s.Require().True(canSwap)
	s.Require().Zero(ops.BigAdd(liquidity, exposure).Cmp(exposureCap))
	s.Require().GreaterOrEqual(held.Cmp(liquidity), 0)
	s.Require().GreaterOrEqual(limit.Cmp(used), 0)
	s.Require().True(backing.Excess.Sign() == 0 || backing.Deficit.Sign() == 0)
	s.Require().Equal(want.Bytes(), separator)
	s.Require().Equal(core.Keccak256([]byte("BuyAssetWithSig(address originator,uint256 minAmount,address receiver,uint256 nonce,uint256 deadline)")).Bytes(), buyTypehash)
	s.Require().Equal(core.Keccak256([]byte("SellAssetWithSig(address originator,uint256 maxAmount,address receiver,uint256 nonce,uint256 deadline)")).Bytes(), sellTypehash)

	s.T().Logf("GSM Test01ReadMethods Result for %s at block %d", s.addr, latest.Number)
	s.T().Logf("\tGHO %s, underlying %s over %s %s, revision %s, canSwap %t (frozen %t, seized %t)", s.gho, s.stata, symbol, s.stable, revision, canSwap, frozen, seized)
	s.T().Logf("\tprice strategy %s, fee strategy %s, reserve %s, treasury %s", priceStrategy, feeStrategy, reserve, treasury)
	s.T().Logf("\tliquidity %s + exposure %s = cap %s, held %s, GHO limit %s used %s, fees %s", liquidity, exposure, exposureCap, held, limit, used, fees)
	s.T().Logf("\tbacking excess %s deficit %s, actor WithSig nonce %s, domain separator %s", backing.Excess, backing.Deficit, nonce, encoding.Hex.EncodePrefixed(separator))
}

func (s *GSMSuite) Test02RegistryListsGSM() {
	if s.RegistryHex == "" {
		s.T().Skip("testenv: no GSM registry on this network")
	}
	registry := NewRegistry(s.client)
	addr, err := types.NewAddressFromHex(s.RegistryHex)
	s.Require().NoError(err)

	list, err := registry.GsmList(s.ctx, nil, NewRegistryRequest(addr))
	s.Require().NoError(err)
	length, err := registry.GsmListLength(s.ctx, nil, NewRegistryRequest(addr))
	s.Require().NoError(err)
	s.Require().Equal(uint64(len(list)), length.Uint64())
	s.Require().True(slices.ContainsFunc(list, func(a types.Address) bool { return a.Equal(s.addr) }), "registry %s does not list %s", addr, s.addr)
	names := make([]string, 0, len(list))
	for i := range list {
		names = append(names, (&list[i]).String())
		at, err := registry.GsmAtIndex(s.ctx, nil, NewGsmAtIndexRequest(addr, big.NewInt(int64(i))))
		s.Require().NoError(err)
		s.Require().True(at.Equal(&list[i]))
	}
	_, past := registry.GsmAtIndex(s.ctx, nil, NewGsmAtIndexRequest(addr, length))
	s.Require().ErrorIs(past, ErrInvalidIndex)

	s.T().Logf("GSM Test02RegistryListsGSM Result for registry %s", addr)
	s.T().Logf("\t%d GSMs %v, index %s past the end: %v", len(list), names, length, past)
}

func (s *GSMSuite) Test03QuotesAgree() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(latest.Number))

	sell, err := s.gsm.GhoAmountForSellAsset(s.ctx, opts, NewQuoteRequest(s.addr, s.SellAmount))
	s.Require().NoError(err)
	sellBack, err := s.gsm.AssetAmountForSellAsset(s.ctx, opts, NewQuoteRequest(s.addr, sell.GhoAmount))
	s.Require().NoError(err)
	buy, err := s.gsm.GhoAmountForBuyAsset(s.ctx, opts, NewQuoteRequest(s.addr, s.BuyAmount))
	s.Require().NoError(err)
	buyBack, err := s.gsm.AssetAmountForBuyAsset(s.ctx, opts, NewQuoteRequest(s.addr, buy.GhoAmount))
	s.Require().NoError(err)
	assets, err := s.vault.ConvertToAssets(s.ctx, opts, erc4626.NewConvertToAssetsRequest(s.stata, s.SellAmount))
	s.Require().NoError(err)
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(12), nil)

	s.Require().Zero(sell.AssetAmount.Cmp(s.SellAmount))
	s.Require().Zero(ops.BigSub(sell.GrossAmount, sell.Fee).Cmp(sell.GhoAmount))
	s.Require().LessOrEqual(new(big.Int).Abs(ops.BigSub(sell.GrossAmount, ops.BigMul(assets, scale))).Cmp(scale), 0, "gross %s GHO for %s stablecoin units", sell.GrossAmount, assets)
	s.Require().LessOrEqual(sellBack.AssetAmount.Cmp(s.SellAmount), 0)
	s.Require().GreaterOrEqual(sellBack.GhoAmount.Cmp(sell.GhoAmount), 0)
	s.Require().GreaterOrEqual(buy.AssetAmount.Cmp(s.BuyAmount), 0)
	s.Require().Zero(ops.BigAdd(buy.GrossAmount, buy.Fee).Cmp(buy.GhoAmount))
	s.Require().GreaterOrEqual(buyBack.AssetAmount.Cmp(buy.AssetAmount), 0)
	s.Require().LessOrEqual(buyBack.GhoAmount.Cmp(buy.GhoAmount), 0)

	s.T().Logf("GSM Test03QuotesAgree Result at block %d", latest.Number)
	s.T().Logf("\tsell %s stata (%s %s): %s GHO gross, fee %s, get %s; back-quote %s stata for %s GHO", s.SellAmount, assets, s.StableSymbol, sell.GrossAmount, sell.Fee, sell.GhoAmount, sellBack.AssetAmount, sellBack.GhoAmount)
	s.T().Logf("\tbuy at least %s stata: %s stata for %s GHO gross + fee %s = %s; back-quote %s stata for %s GHO", s.BuyAmount, buy.AssetAmount, buy.GrossAmount, buy.Fee, buy.GhoAmount, buyBack.AssetAmount, buyBack.GhoAmount)
}

func (s *GSMSuite) Test04CallsMapReverts() {
	from := bind.NewCallOptions().WithFrom(s.actor)
	liquidity, err := s.gsm.AvailableLiquidity(s.ctx, nil, NewGSMRequest(s.addr))
	s.Require().NoError(err)
	exposure, err := s.gsm.AvailableUnderlyingExposure(s.ctx, nil, NewGSMRequest(s.addr))
	s.Require().NoError(err)
	nonce, err := s.gsm.Nonces(s.ctx, nil, NewNoncesRequest(s.addr, s.actor))
	s.Require().NoError(err)
	domain := NewDomain(s.chainID, s.addr)
	past := big.NewInt(time.Now().Add(-time.Hour).Unix())
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	stranger := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")

	_, zero := s.gsm.CallSellAsset(s.ctx, from, NewSwapRequest(s.addr, big.NewInt(0), s.actor))
	_, noAllowance := s.gsm.CallSellAsset(s.ctx, from, NewSwapRequest(s.addr, s.SellAmount, s.actor))
	_, overLiquidity := s.gsm.CallBuyAsset(s.ctx, from, NewSwapRequest(s.addr, ops.BigAdd(liquidity, big.NewInt(1)), s.actor))
	_, overExposure := s.gsm.CallSellAsset(s.ctx, from, NewSwapRequest(s.addr, ops.BigAdd(exposure, big.NewInt(1)), s.actor))
	expiredSig, err := NewSellAssetWithSig(s.actor, s.SellAmount, s.actor, nonce, past).Sign(domain, s.key)
	s.Require().NoError(err)
	_, expired := s.gsm.CallSellAssetWithSig(s.ctx, nil, NewSwapWithSigRequest(s.addr, s.actor, s.SellAmount, s.actor, past, expiredSig))
	wrongSig, err := NewBuyAssetWithSig(s.actor, s.BuyAmount, s.actor, nonce, deadline).Sign(domain, s.key)
	s.Require().NoError(err)
	_, wrongSigner := s.gsm.CallBuyAssetWithSig(s.ctx, nil, NewSwapWithSigRequest(s.addr, stranger, s.BuyAmount, s.actor, deadline, wrongSig))

	s.Require().ErrorIs(zero, ErrInvalidAmount)
	s.Require().ErrorIs(noAllowance, erc20.ErrInsufficientAllowance)
	s.Require().ErrorIs(overLiquidity, ErrInsufficientLiquidity)
	s.Require().ErrorIs(overExposure, ErrExposureTooHigh)
	s.Require().ErrorIs(expired, ErrSignatureExpired)
	s.Require().ErrorIs(wrongSigner, ErrInvalidSignature)

	s.T().Logf("GSM Test04CallsMapReverts Result from %s", s.actor)
	s.T().Logf("\tsell 0: %v", zero)
	s.T().Logf("\tsell %s without an allowance: %v", s.SellAmount, noAllowance)
	s.T().Logf("\tbuy %s over the %s liquidity: %v", ops.BigAdd(liquidity, big.NewInt(1)), liquidity, overLiquidity)
	s.T().Logf("\tsell %s over the %s exposure left: %v", ops.BigAdd(exposure, big.NewInt(1)), exposure, overExposure)
	s.T().Logf("\tsellAssetWithSig past its deadline: %v", expired)
	s.T().Logf("\tbuyAssetWithSig signed by the actor for %s: %v", stranger, wrongSigner)
}

func (s *GSMSuite) Test05SimulateSellThenBuy() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	head := encoding.Hex.EncodeUint64(latest.Number)
	opts := bind.NewCallOptions().WithBlock(head)
	stableHeld, err := s.erc.BalanceOf(s.ctx, opts, erc20.NewBalanceOfRequest(s.stable, s.actor))
	s.Require().NoError(err)
	deposit, err := s.vault.ConvertToAssets(s.ctx, opts, erc4626.NewConvertToAssetsRequest(s.stata, s.SellAmount))
	s.Require().NoError(err)
	deposit.Add(deposit, big.NewInt(1))
	if stableHeld.Cmp(deposit) < 0 {
		s.T().Skipf("actor %s holds %s %s, needs %s", s.actor, stableHeld, s.StableSymbol, deposit)
	}
	sellQuote, err := s.gsm.GhoAmountForSellAsset(s.ctx, opts, NewQuoteRequest(s.addr, s.SellAmount))
	s.Require().NoError(err)
	buyQuote, err := s.gsm.GhoAmountForBuyAsset(s.ctx, opts, NewQuoteRequest(s.addr, s.BuyAmount))
	s.Require().NoError(err)

	approveStable, err := erc20.EncodeApprove(s.stata, deposit)
	s.Require().NoError(err)
	depositData, err := erc4626.EncodeDeposit(deposit, s.actor)
	s.Require().NoError(err)
	approveStata, err := erc20.EncodeApprove(s.addr, s.SellAmount)
	s.Require().NoError(err)
	sellData, err := EncodeSellAsset(s.SellAmount, s.actor)
	s.Require().NoError(err)
	approveGho, err := erc20.EncodeApprove(s.addr, buyQuote.GhoAmount)
	s.Require().NoError(err)
	buyData, err := EncodeBuyAsset(s.BuyAmount, s.actor)
	s.Require().NoError(err)
	from := s.actor.String()
	payload := rpc.NewSimulateRequest(*rpc.NewSimulateBlock(
		*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(approveStable)).WithTo(s.stable.String()),
		*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(depositData)).WithTo(s.stata.String()),
		*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(approveStata)).WithTo(s.stata.String()),
		*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(sellData)).WithTo(s.addr.String()),
		*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(approveGho)).WithTo(s.gho.String()),
		*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(buyData)).WithTo(s.addr.String()),
	))
	var blocks []rpc.SimulatedBlock
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHSimulateV1("simulate", payload, head, &blocks)))
	s.Require().Len(blocks, 1)
	s.Require().Len(blocks[0].Calls, 6)
	for i := range blocks[0].Calls {
		s.Require().True((&blocks[0].Calls[i]).Status, "call %d: %v", i, (&blocks[0].Calls[i]).Error)
	}
	sells, err := ExtractSellAsset(blocks[0].Calls[3].Logs)
	s.Require().NoError(err)
	s.Require().Len(sells, 1)
	s.Require().True(sells[0].Originator.Equal(s.actor))
	s.Require().Zero(sells[0].UnderlyingAmount.Cmp(s.SellAmount))
	s.Require().Zero(sells[0].GhoAmount.Cmp(sellQuote.GrossAmount))
	s.Require().Zero(sells[0].Fee.Cmp(sellQuote.Fee))
	buys, err := ExtractBuyAsset(blocks[0].Calls[5].Logs)
	s.Require().NoError(err)
	s.Require().Len(buys, 1)
	s.Require().Zero(buys[0].UnderlyingAmount.Cmp(buyQuote.AssetAmount))
	s.Require().Zero(buys[0].GhoAmount.Cmp(buyQuote.GhoAmount))
	s.Require().Zero(buys[0].Fee.Cmp(buyQuote.Fee))

	s.T().Logf("GSM Test05SimulateSellThenBuy Result from block %d", latest.Number)
	s.T().Logf("\tapprove + deposit %s %s into %s: gas %d + %d", deposit, s.StableSymbol, s.stata, blocks[0].Calls[0].GasUsed, blocks[0].Calls[1].GasUsed)
	s.T().Logf("\tapprove + sellAsset %s stata -> %s GHO gross, fee %s: gas %d + %d", sells[0].UnderlyingAmount, sells[0].GhoAmount, sells[0].Fee, blocks[0].Calls[2].GasUsed, blocks[0].Calls[3].GasUsed)
	s.T().Logf("\tapprove + buyAsset %s stata for %s GHO, fee %s: gas %d + %d", buys[0].UnderlyingAmount, buys[0].GhoAmount, buys[0].Fee, blocks[0].Calls[4].GasUsed, blocks[0].Calls[5].GasUsed)
}

func (s *GSMSuite) Test06DepositAndSellAsset() {
	if !s.Write {
		s.T().Skip("write flow is off")
	}
	opts := bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer))
	deposit, err := s.vault.ConvertToAssets(s.ctx, nil, erc4626.NewConvertToAssetsRequest(s.stata, s.SellAmount))
	s.Require().NoError(err)
	deposit.Add(deposit, big.NewInt(1))
	signed, err := s.erc.Approve(s.ctx, opts, erc20.NewApproveRequest(s.stable, s.stata, deposit))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approve %s reverted: %s", s.StableSymbol, hash)
	s.Require().Eventually(func() bool {
		allowed, err := s.erc.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.stable, s.actor, s.stata))
		return err == nil && allowed.Cmp(deposit) >= 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "approve not visible: %s", hash)

	signed, err = s.vault.Deposit(s.ctx, opts, erc4626.NewDepositRequest(s.stata, deposit, s.actor))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "deposit reverted: %s", hash)
	s.T().Logf("GSM Test06DepositAndSellAsset deposit %s %s tx %s (gas used %d)", deposit, s.StableSymbol, hash, receipt.GasUsed)

	signed, err = s.erc.Approve(s.ctx, opts, erc20.NewApproveRequest(s.stata, s.addr, s.SellAmount))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approve stata reverted: %s", hash)
	s.Require().Eventually(func() bool {
		allowed, err := s.erc.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.stata, s.actor, s.addr))
		return err == nil && allowed.Cmp(s.SellAmount) >= 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "approve not visible: %s", hash)
	req := NewSwapRequest(s.addr, s.SellAmount, s.actor)
	quoted, err := s.gsm.CallSellAsset(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req)
	s.Require().NoError(err)

	signed, err = s.gsm.SellAsset(s.ctx, opts, req)
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "sellAsset reverted")
	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	ghoBefore, err := s.erc.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.gho, s.actor))
	s.Require().NoError(err)
	ghoAfter, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.gho, s.actor))
	s.Require().NoError(err)
	sells, err := ExtractSellAsset(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(sells, 1)
	s.Require().True(sells[0].Originator.Equal(s.actor))
	s.Require().True(sells[0].Receiver.Equal(s.actor))
	s.Require().Zero(sells[0].UnderlyingAmount.Cmp(s.SellAmount))
	s.Require().Zero(ops.BigSub(sells[0].GhoAmount, sells[0].Fee).Cmp(ops.BigSub(ghoAfter, ghoBefore)))
	s.Require().Zero(ops.BigSub(ghoAfter, ghoBefore).Cmp(quoted.GhoAmount))

	s.T().Logf("GSM Test06DepositAndSellAsset Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tSold %s stata for %s GHO gross, fee %s (eth_call %s GHO), GHO %s -> %s", sells[0].UnderlyingAmount, sells[0].GhoAmount, sells[0].Fee, quoted.GhoAmount, ghoBefore, ghoAfter)
}

func (s *GSMSuite) Test07BuyAssetWithSig() {
	if !s.Write {
		s.T().Skip("write flow is off")
	}
	opts := bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer))
	quote, err := s.gsm.GhoAmountForBuyAsset(s.ctx, nil, NewQuoteRequest(s.addr, s.BuyAmount))
	s.Require().NoError(err)
	signed, err := s.erc.Approve(s.ctx, opts, erc20.NewApproveRequest(s.gho, s.addr, quote.GhoAmount))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approve reverted: %s", hash)
	s.Require().Eventually(func() bool {
		allowed, err := s.erc.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.gho, s.actor, s.addr))
		return err == nil && allowed.Cmp(quote.GhoAmount) >= 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "approve not visible: %s", hash)

	nonce, err := s.gsm.Nonces(s.ctx, nil, NewNoncesRequest(s.addr, s.actor))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	sig, err := NewBuyAssetWithSig(s.actor, s.BuyAmount, s.actor, nonce, deadline).Sign(NewDomain(s.chainID, s.addr), s.key)
	s.Require().NoError(err)
	req := NewSwapWithSigRequest(s.addr, s.actor, s.BuyAmount, s.actor, deadline, sig)
	simulated, err := s.gsm.CallBuyAssetWithSig(s.ctx, nil, req)
	s.Require().NoError(err)

	signed, err = s.gsm.BuyAssetWithSig(s.ctx, opts, req)
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "buyAssetWithSig reverted")
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	nonceAfter, err := s.gsm.Nonces(s.ctx, after, NewNoncesRequest(s.addr, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(ops.BigSub(nonceAfter, nonce).Cmp(big.NewInt(1)))
	buys, err := ExtractBuyAsset(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(buys, 1)
	s.Require().True(buys[0].Originator.Equal(s.actor))
	s.Require().Zero(buys[0].UnderlyingAmount.Cmp(simulated.AssetAmount))
	s.Require().Zero(buys[0].GhoAmount.Cmp(simulated.GhoAmount))
	s.Require().GreaterOrEqual(buys[0].UnderlyingAmount.Cmp(s.BuyAmount), 0)
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	received := new(big.Int)
	for i := range transfers {
		if (&transfers[i]).Contract.Equal(s.stata) && (&transfers[i]).To.Equal(s.actor) {
			received.Add(received, (&transfers[i]).Value)
		}
	}
	s.Require().Zero(received.Cmp(buys[0].UnderlyingAmount))

	s.T().Logf("GSM Test07BuyAssetWithSig Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tWithSig nonce %s -> %s, bought %s stata for %s GHO, fee %s (quote %s GHO)", nonce, nonceAfter, buys[0].UnderlyingAmount, buys[0].GhoAmount, buys[0].Fee, quote.GhoAmount)
}

func (s *GSMSuite) Test08RedeemStata() {
	if !s.Write {
		s.T().Skip("write flow is off")
	}
	shares, err := s.erc.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.stata, s.actor))
	s.Require().NoError(err)
	if shares.Sign() == 0 {
		s.T().Skip("actor holds no stata to redeem")
	}
	req := erc4626.NewRedeemRequest(s.stata, shares, s.actor, s.actor)
	quoted, err := s.vault.CallRedeem(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req)
	s.Require().NoError(err)

	signed, err := s.vault.Redeem(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "redeem reverted")
	withdrawals, err := erc4626.ExtractWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawals, 1)
	s.Require().Zero(withdrawals[0].Shares.Cmp(shares))
	s.Require().GreaterOrEqual(withdrawals[0].Assets.Cmp(quoted), 0)

	s.T().Logf("GSM Test08RedeemStata Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tRedeemed %s stata -> %s %s (eth_call %s)", withdrawals[0].Shares, withdrawals[0].Assets, s.StableSymbol, quoted)
}
