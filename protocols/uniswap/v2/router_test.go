package v2

import (
	"context"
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
	"github.com/ninja-protocol-labs/go-evmkit/protocols/weth"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type RouterSwapSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	RouterHex           string
	MulticallHex        string
	TokenInHex          string
	TokenOutHex         string
	HopsHex             []string
	NativeIn            bool
	NativeOut           bool
	AmountIn            string
	RoundTrip           bool
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	DeadlineSeconds     int
	PriceBuffer         uint64
	LimitBuffer         uint64

	ctx    context.Context
	cancel context.CancelFunc

	client    rpc.Client
	signer    core.Signer
	from      *types.Address
	router    *types.Address
	wethAddr  *types.Address
	tokenIn   *types.Address
	tokenOut  *types.Address
	hops      []*types.Address
	multicall *types.Address
	amount    *big.Int

	v2Router *Router
	erc20    *erc20.ERC20

	totalFee *big.Int
}

func TestRouterSwapSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Uniswap.V2.Router == "" {
		t.Skip("testenv: no Uniswap V2 router configured for this network")
	}

	s := &RouterSwapSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		RouterHex:           c.Addresses.Protocol.Uniswap.V2.Router,
		MulticallHex:        c.Addresses.Standard.Multicall,
		TokenInHex:          "",
		TokenOutHex:         "",
		HopsHex:             []string{},
		NativeIn:            false,
		NativeOut:           true,
		AmountIn:            "",
		RoundTrip:           false,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		DeadlineSeconds:     600,
		PriceBuffer:         150,
		LimitBuffer:         150,
	}
	if s.AmountIn == "" || (!s.NativeIn && s.TokenInHex == "") || (!s.NativeOut && s.TokenOutHex == "") {
		t.Skip("RouterSwapSuite: AmountIn/TokenInHex/TokenOutHex not set")
	}

	suite.Run(t, s)
}

func (s *RouterSwapSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.v2Router = NewRouter(s.client)
	s.erc20 = erc20.New(s.client)

	s.totalFee = big.NewInt(0)

	privKey, err := types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.signer = privKey
	s.from = core.PubkeyToAddress(privKey.PublicKey())

	s.router, err = types.NewAddressFromHex(s.RouterHex)
	s.Require().NoError(err)

	s.Require().False(s.NativeIn && s.NativeOut, "NativeIn and NativeOut can't both be set -- that's not a swap")

	s.wethAddr, err = s.v2Router.WETH(s.ctx, nil, NewWETHRequest(s.router))
	s.Require().NoError(err)

	if s.NativeIn {
		s.tokenIn = s.wethAddr
	} else {
		s.tokenIn, err = types.NewAddressFromHex(s.TokenInHex)
		s.Require().NoError(err)
	}

	if s.NativeOut {
		s.tokenOut = s.wethAddr
	} else {
		s.tokenOut, err = types.NewAddressFromHex(s.TokenOutHex)
		s.Require().NoError(err)
	}

	s.hops = make([]*types.Address, 0, len(s.HopsHex))
	for _, h := range s.HopsHex {
		hop, err := types.NewAddressFromHex(h)
		s.Require().NoError(err)
		s.hops = append(s.hops, hop)
	}

	s.multicall, err = types.NewAddressFromHex(s.MulticallHex)
	s.Require().NoError(err)

	amount, ok := new(big.Int).SetString(s.AmountIn, 10)
	s.Require().True(ok)
	s.amount = amount

	path := []types.Address{*s.tokenIn}
	for i := range s.hops {
		path = append(path, *s.hops[i])
	}
	path = append(path, *s.tokenOut)
	amountsOut, err := s.v2Router.GetAmountsOut(s.ctx, nil, NewGetAmountsOutRequest(s.router, s.amount, path))
	s.Require().NoError(err, "no route from tokenIn to tokenOut via this router")
	s.Require().Len(amountsOut, len(path))
}

func (s *RouterSwapSuite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)

		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}

		s.T().Logf("RouterSwapSuite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *RouterSwapSuite) TestSwap() {
	tokenInMeta, err := s.erc20.MetadataWithBalance(s.ctx, nil, erc20.NewMetadataWithBalanceRequest(s.multicall, s.tokenIn, s.from, false))
	s.Require().NoError(err)
	s.T().Logf("TestSwap: TokenIn %s", s.tokenIn)
	s.T().Logf("\t %s (%s), decimals: %d", tokenInMeta.Name, tokenInMeta.Symbol, tokenInMeta.Decimals)
	s.T().Logf("\t %s amounts: %s", s.tokenIn, tokenInMeta.Balance.String())

	tokenOutMeta, err := s.erc20.MetadataWithBalance(s.ctx, nil, erc20.NewMetadataWithBalanceRequest(s.multicall, s.tokenOut, s.from, false))
	s.Require().NoError(err)
	s.T().Logf("TestSwap: TokenOut %s", s.tokenOut)
	s.T().Logf("\t %s (%s), decimals: %d", tokenOutMeta.Name, tokenOutMeta.Symbol, tokenOutMeta.Decimals)
	s.T().Logf("\t %s amounts: %s", s.tokenOut, tokenOutMeta.Balance.String())

	forwardPath := []types.Address{*s.tokenIn}
	for i := range s.hops {
		forwardPath = append(forwardPath, *s.hops[i])
	}
	forwardPath = append(forwardPath, *s.tokenOut)

	reversePath := make([]types.Address, len(forwardPath))
	for i := range forwardPath {
		reversePath[len(forwardPath)-1-i] = forwardPath[i]
	}

	received := s.swap(forwardPath, s.amount, s.NativeIn, s.NativeOut)
	if !s.RoundTrip {
		return
	}

	final := s.swap(reversePath, received, s.NativeOut, s.NativeIn)
	s.T().Logf("TestSwap: round trip %s -> %s -> %s: sent %s, received back %s", s.tokenIn, s.tokenOut, s.tokenIn, s.amount, final)

	if s.NativeOut {
		return
	}
	tokenOutBalanceAfter, err := s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.tokenOut, s.from))
	s.Require().NoError(err)
	s.Require().Zero(tokenOutBalanceAfter.Cmp(tokenOutMeta.Balance), "wallet's TokenOut balance changed (%s -> %s) after swapping it all back", tokenOutMeta.Balance, tokenOutBalanceAfter)
}

func (s *RouterSwapSuite) swap(path []types.Address, amountIn *big.Int, nativeIn, nativeOut bool) *big.Int {
	tokenIn, tokenOut := path[0], path[len(path)-1]

	if nativeIn {
		var hex string
		s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.from.String(), rpc.BlockTagLatest, &hex)))
		balance, err := encoding.Hex.DecodeBig(hex)
		s.Require().NoError(err)
		s.Require().True(balance.Cmp(amountIn) >= 0, "wallet holds %s native, less than amountIn %s", balance, amountIn)
		s.T().Logf("swap %s -> %s: wallet native balance: %s", tokenIn, tokenOut, balance)
	} else {
		balance, err := s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(tokenIn.Copy(), s.from))
		s.Require().NoError(err)
		s.Require().True(balance.Cmp(amountIn) >= 0, "wallet holds %s of tokenIn, less than amountIn %s", balance, amountIn)
		s.T().Logf("swap %s -> %s: wallet balance of tokenIn: %s", tokenIn, tokenOut, balance)

		approveTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
			WithBaseFeeMultiplier(s.PriceBuffer).
			WithGasLimitBuffer(s.LimitBuffer)
		approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, approveTmpl), erc20.NewApproveRequest(tokenIn.Copy(), s.router, amountIn))
		s.Require().NoError(err)
		approveHash, err := approveTx.Hash()
		s.Require().NoError(err)
		s.totalFee.Add(s.totalFee, approveTx.MaxFee())

		s.T().Logf("swap %s -> %s: approve %s to spend %s, broadcast tx %s", tokenIn, tokenOut, s.router, amountIn, approveHash)

		approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(approveReceipt.Status, "approve transaction reverted")
		var allowance *big.Int
		s.Require().Eventually(func() bool {
			allowance, err = s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(tokenIn.Copy(), s.from, s.router))
			return err == nil && amountIn.Cmp(allowance) == 0
		}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")
		s.T().Logf("swap %s -> %s: approve confirmed in block %d", tokenIn, tokenOut, approveReceipt.BlockNumber)
	}

	var amountOutMin *big.Int
	var swapTx core.Transaction
	var swapHash *types.Hash
	var lastErr error
	attempt := 0
	s.Require().Eventually(func() bool {
		attempt++
		amountsOut, err := s.v2Router.GetAmountsOut(s.ctx, nil, NewGetAmountsOutRequest(s.router, amountIn, path))
		if err != nil {
			lastErr = err
			return false
		}
		amountOutLast := amountsOut[len(amountsOut)-1]
		amountOutMin = new(big.Int).Div(new(big.Int).Mul(amountOutLast, big.NewInt(995)), big.NewInt(1000))
		s.T().Logf("swap %s -> %s: attempt %d: GetAmountsOut=%s amountOutMin=%s", tokenIn, tokenOut, attempt, amountOutLast, amountOutMin)

		deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())
		tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
			WithBaseFeeMultiplier(s.PriceBuffer).
			WithGasLimitBuffer(s.LimitBuffer)
		opts := bind.NewTransactOptions(s.signer, tmpl)

		var sent core.Transaction
		var hash *types.Hash
		switch {
		case nativeIn:
			sent, err = s.v2Router.SwapExactETHForTokens(s.ctx, opts, NewSwapExactETHForTokensRequest(s.router, amountOutMin, path, s.from, deadline, amountIn))
			if err == nil {
				hash, err = sent.Hash()
			}
		case nativeOut:
			sent, err = s.v2Router.SwapExactTokensForETH(s.ctx, opts, NewSwapExactTokensForETHRequest(s.router, amountIn, amountOutMin, path, s.from, deadline))
			if err == nil {
				hash, err = sent.Hash()
			}
		default:
			sent, err = s.v2Router.SwapExactTokensForTokens(s.ctx, opts, NewSwapExactTokensForTokensRequest(s.router, amountIn, amountOutMin, path, s.from, deadline))
			if err == nil {
				hash, err = sent.Hash()
			}
		}
		if err != nil {
			lastErr = err
			s.T().Logf("swap %s -> %s: attempt %d failed: %v", tokenIn, tokenOut, attempt, err)
			return false
		}
		swapTx, swapHash = sent, hash
		return true
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "swap not sendable: %v", lastErr)
	s.totalFee.Add(s.totalFee, swapTx.MaxFee())
	s.T().Logf("swap %s -> %s: swap sent after %d attempt(s), amountOutMin=%s, nonce %d, tx %s", tokenIn, tokenOut, attempt, amountOutMin, swapTx.AddressNonce(), swapHash)

	swapReceipt, err := tx.WaitForReceipt(s.ctx, s.client, swapHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(swapReceipt.Status, "swap transaction reverted")
	s.T().Logf("swap %s -> %s: swap confirmed in block %d", tokenIn, tokenOut, swapReceipt.BlockNumber)

	swaps, err := ExtractSwap(swapReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, len(path)-1)

	transfers, err := erc20.ExtractTransfers(swapReceipt.Logs)
	s.Require().NoError(err)

	lastSwap := swaps[len(swaps)-1]
	actualAmountOut := lastSwap.Amount1Out
	if actualAmountOut.Sign() == 0 {
		actualAmountOut = lastSwap.Amount0Out
	}

	s.T().Logf("Router swap %s -> %s Result", tokenIn, tokenOut)
	s.T().Logf("\tAmountIn: %s", amountIn)
	s.T().Logf("\tAmountOut: %s", actualAmountOut)
	s.T().Logf("\tTx: %s", swapHash)
	s.T().Logf("\tLogs:")
	for _, transfer := range transfers {
		s.T().Logf("\t\tTransfer: contract=%s from=%s to=%s value=%s", transfer.Contract, transfer.From, transfer.To, transfer.Value)
	}
	if nativeIn {
		deposits, err := weth.ExtractDeposits(swapReceipt.Logs)
		s.Require().NoError(err)
		for _, d := range deposits {
			s.T().Logf("\t\tDeposit: dst=%s wad=%s", d.Dst, d.Wad)
		}
	}
	if nativeOut {
		withdrawals, err := weth.ExtractWithdrawals(swapReceipt.Logs)
		s.Require().NoError(err)
		for _, w := range withdrawals {
			s.T().Logf("\t\tWithdrawal: src=%s wad=%s", w.Src, w.Wad)
		}
	}
	for _, sw := range swaps {
		s.T().Logf("\t\tSwap: contract=%s sender=%s to=%s amount0In=%s amount1In=%s amount0Out=%s amount1Out=%s",
			sw.Contract, sw.Sender, sw.To, sw.Amount0In, sw.Amount1In, sw.Amount0Out, sw.Amount1Out)
	}

	return actualAmountOut
}

type RouterLifeCycleSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	RouterHex           string
	MulticallHex        string
	NicksFactoryHex     string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	DeadlineSeconds     int
	LimitBuffer         uint64
	PriceBuffer         uint64
	ByteCode            string
	Constructor         *abi.Function
	MintValue           string
	LiquidityAmount     string
	SwapAmount          string
	NativeValue         string
	Salt                *types.Hash

	ctx    context.Context
	cancel context.CancelFunc

	client   rpc.Client
	signer   core.Signer
	deployer *deploy.NicksDeployer

	from      *types.Address
	router    *types.Address
	factory   *types.Address
	multicall *types.Address
	nicks     *types.Address
	wethAddr  *types.Address
	chainID   *big.Int
	token0    *types.Address
	token1    *types.Address
	token2    *types.Address
	pair      *types.Address
	pair12    *types.Address
	pairETH   *types.Address

	mintValue       *big.Int
	liquidityAmount *big.Int
	swapAmount      *big.Int
	nativeValue     *big.Int

	v2Router  *Router
	v2Factory *Factory
	v2Pair    *Pair
	w         *weth.WETH
	erc20     *erc20.ERC20

	totalFee *big.Int
}

func TestRouterLifeCycleSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Uniswap.V2.Router == "" {
		t.Skip("testenv: no Uniswap V2 router configured for this network")
	}

	suite.Run(t, &RouterLifeCycleSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		RouterHex:           c.Addresses.Protocol.Uniswap.V2.Router,
		MulticallHex:        c.Addresses.Standard.Multicall,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		DeadlineSeconds:     600,
		LimitBuffer:         300,
		PriceBuffer:         150,
		ByteCode:            testenv.ERC20ByteCodeHex,
		Constructor:         abi.NewFunction("constructor", abi.NewTypes(abi.String, abi.String, abi.Uint8), nil),
		MintValue:           "1000000000000000000000000",
		LiquidityAmount:     "1000000000000000000000",
		SwapAmount:          "1000000000000000000",
		NativeValue:         "1000000000000000",
		Salt:                core.Keccak256([]byte("go-evmkit")),
	})
}

func (s *RouterLifeCycleSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.deployer = deploy.NewNicksDeployer(s.client)
	s.v2Router = NewRouter(s.client)
	s.v2Factory = NewFactory(s.client)
	s.v2Pair = NewPair(s.client)
	s.w = weth.New(s.client)
	s.erc20 = erc20.New(s.client)

	s.totalFee = big.NewInt(0)

	privKey, err := types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.signer = privKey
	s.from = core.PubkeyToAddress(privKey.PublicKey())

	s.router, err = types.NewAddressFromHex(s.RouterHex)
	s.Require().NoError(err)

	s.multicall, err = types.NewAddressFromHex(s.MulticallHex)
	s.Require().NoError(err)

	s.nicks, err = types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)

	mintValue, ok := new(big.Int).SetString(s.MintValue, 10)
	s.Require().True(ok)
	s.mintValue = mintValue

	liquidityAmount, ok := new(big.Int).SetString(s.LiquidityAmount, 10)
	s.Require().True(ok)
	s.liquidityAmount = liquidityAmount

	swapAmount, ok := new(big.Int).SetString(s.SwapAmount, 10)
	s.Require().True(ok)
	s.swapAmount = swapAmount

	nativeValue, ok := new(big.Int).SetString(s.NativeValue, 10)
	s.Require().True(ok)
	s.nativeValue = nativeValue

	var chainIDHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHChainID("chainId", &chainIDHex)))
	chainID, err := encoding.Hex.DecodeBig(chainIDHex)
	s.Require().NoError(err)
	s.chainID = chainID

	s.wethAddr, err = s.v2Router.WETH(s.ctx, nil, NewWETHRequest(s.router))
	s.Require().NoError(err)

	s.factory, err = s.v2Router.Factory(s.ctx, nil, NewFactoryRequest(s.router))
	s.Require().NoError(err)

	s.T().Logf("SetupSuite: router %s -> factory=%s WETH=%s", s.router, s.factory, s.wethAddr)

	bytecode, err := encoding.Hex.Decode(s.ByteCode)
	s.Require().NoError(err)

	runtime := fmt.Appendf(nil, "%s-%d", s.Salt, time.Now().UnixNano())
	names := [3]string{"evmkit test router token A", "evmkit test router token B", "evmkit test router token C"}
	symbols := [3]string{"EVKRA", "EVKRB", "EVKRC"}
	tokens := [3]*types.Address{}

	tokenMintFn := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil)

	for i := range 3 {
		var salt [32]byte
		copy(salt[:], core.Keccak256(fmt.Appendf(nil, "%s-%d", runtime, i)).Bytes())

		deployment := deploy.NewDeterministicContractDeployment(
			deploy.NewContractDeployment(bytecode, s.Constructor.Inputs(), []any{names[i], symbols[i], uint8(18)}),
			salt,
		)

		tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
			WithBaseFeeMultiplier(s.PriceBuffer).
			WithGasLimitBuffer(s.LimitBuffer)

		deployTx, err := s.deployer.Deploy(s.ctx, bind.NewTransactOptions(s.signer, tmpl), deploy.NewCreate2Request(s.nicks, deployment))
		s.Require().NoError(err)
		hash, err := deployTx.Hash()
		s.Require().NoError(err)
		s.totalFee.Add(s.totalFee, deployTx.MaxFee())

		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "deploy transaction reverted")

		token, err := s.deployer.DeployAddress(deploy.NewCreate2Request(s.nicks, deployment))
		s.Require().NoError(err)
		tokens[i] = token

		s.Require().Eventually(func() bool {
			var codeHex string
			if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", token.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
				return false
			}
			code, err := encoding.Hex.Decode(codeHex)
			return err == nil && len(code) > 0
		}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed token %s", token)

		s.T().Logf("SetupSuite: deployed token %s %s (nonce %d, tx %s)", symbols[i], token, deployTx.AddressNonce(), hash)

		calldata, err := tokenMintFn.EncodeCall(s.from, s.mintValue)
		s.Require().NoError(err)

		var unsignedMint core.Transaction
		s.Require().Eventually(func() bool {
			cfg := tx.NewDynamicFeeTxConfigurator(s.from, token, big.NewInt(0), calldata).
				WithBaseFeeMultiplier(s.PriceBuffer).
				WithGasLimitBuffer(s.LimitBuffer)
			u, err := tx.NewDynamicFeeTxBuilder().Build(s.ctx, cfg, s.client)
			if err != nil || u.Gas() < 40000 {
				return false
			}
			unsignedMint = u
			return true
		}, 20*time.Second, s.ReceiptPollInterval, "mint gas estimate looked like a no-code call")
		s.Require().NoError(unsignedMint.Sign(s.signer))
		s.totalFee.Add(s.totalFee, unsignedMint.MaxFee())

		raw, err := unsignedMint.EncodeRLP()
		s.Require().NoError(err)
		mintHash, err := tx.Broadcast(s.ctx, s.client, raw)
		s.Require().NoError(err)

		mintReceipt, err := tx.WaitForReceipt(s.ctx, s.client, mintHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(mintReceipt.Status, "mint transaction reverted")

		s.T().Logf("SetupSuite: minted %s of %s to owner %s (tx %s)", s.mintValue, token, s.from, mintHash)
	}

	s.token0, s.token1 = tokens[0], tokens[1]
	if s.token0.Big().Cmp(s.token1.Big()) > 0 {
		s.token0, s.token1 = s.token1, s.token0
	}
	s.token2 = tokens[2]
}

func (s *RouterLifeCycleSuite) TearDownSuite() {
	if s.token0 != nil && s.token1 != nil && s.token2 != nil {
		tokenBurnFn := abi.NewFunction("burn", abi.NewTypes(abi.Address, abi.Uint256), nil)

		for _, token := range []*types.Address{s.token0, s.token1, s.token2} {
			balance, err := s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(token, s.from))
			s.Require().NoError(err)
			if balance.Sign() == 0 {
				continue
			}

			calldata, err := tokenBurnFn.EncodeCall(s.from, balance)
			s.Require().NoError(err)

			cfg := tx.NewDynamicFeeTxConfigurator(s.from, token, big.NewInt(0), calldata).
				WithBaseFeeMultiplier(s.PriceBuffer).
				WithGasLimitBuffer(s.LimitBuffer)
			unsignedBurn, err := tx.NewDynamicFeeTxBuilder().Build(s.ctx, cfg, s.client)
			s.Require().NoError(err)
			s.Require().NoError(unsignedBurn.Sign(s.signer))
			s.totalFee.Add(s.totalFee, unsignedBurn.MaxFee())

			raw, err := unsignedBurn.EncodeRLP()
			s.Require().NoError(err)
			burnHash, err := tx.Broadcast(s.ctx, s.client, raw)
			s.Require().NoError(err)

			burnReceipt, err := tx.WaitForReceipt(s.ctx, s.client, burnHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(burnReceipt.Status, "burn transaction reverted")

			s.T().Logf("TearDownSuite: burned %s of %s from %s (tx %s)", balance, token, s.from, burnHash)
		}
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

		s.T().Logf("RouterLifeCycleSuite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *RouterLifeCycleSuite) Test01ReadMethods() {
	factory, err := s.v2Router.Factory(s.ctx, nil, NewFactoryRequest(s.router))
	s.Require().NoError(err)
	s.Require().False(factory.IsZero())
	s.Require().True(factory.Equal(s.factory))
	s.T().Logf("Test01ReadMethods: factory() = %s", factory)

	w, err := s.v2Router.WETH(s.ctx, nil, NewWETHRequest(s.router))
	s.Require().NoError(err)
	s.Require().False(w.IsZero())
	s.Require().True(w.Equal(s.wethAddr))
	s.T().Logf("Test01ReadMethods: WETH() = %s", w)
}

func (s *RouterLifeCycleSuite) Test02AddLiquidity() {
	s.T().Logf("Test02AddLiquidity: token0=%s token1=%s liquidityAmount=%s", s.token0, s.token1, s.liquidityAmount)

	for _, token := range []*types.Address{s.token0, s.token1} {
		tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
			WithBaseFeeMultiplier(s.PriceBuffer).
			WithGasLimitBuffer(s.LimitBuffer)
		approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(token, s.router, s.liquidityAmount))
		s.Require().NoError(err)
		approveHash, err := approveTx.Hash()
		s.Require().NoError(err)
		s.totalFee.Add(s.totalFee, approveTx.MaxFee())

		s.T().Logf("Test02AddLiquidity: approve %s to spend %s of %s, broadcast tx %s", s.router, s.liquidityAmount, token, approveHash)

		approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(approveReceipt.Status, "approve transaction reverted")
		var allowance *big.Int
		s.Require().Eventually(func() bool {
			allowance, err = s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(token, s.from, s.router))
			return err == nil && s.liquidityAmount.Cmp(allowance) == 0
		}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")
		s.T().Logf("Test02AddLiquidity: approve of %s confirmed in block %d", token, approveReceipt.BlockNumber)
	}

	deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())
	s.T().Logf("Test02AddLiquidity: deadline=%s", deadline)

	predicted, err := s.v2Router.CallAddLiquidity(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewAddLiquidityRequest(s.router, s.token0, s.token1, s.liquidityAmount, s.liquidityAmount, big.NewInt(0), big.NewInt(0), s.from, deadline))
	s.Require().NoError(err)
	s.Require().Zero(s.liquidityAmount.Cmp(predicted.AmountA))
	s.Require().Zero(s.liquidityAmount.Cmp(predicted.AmountB))
	s.Require().True(predicted.Liquidity.Sign() > 0)
	s.T().Logf("Test02AddLiquidity: CallAddLiquidity predicted amountA=%s amountB=%s liquidity=%s", predicted.AmountA, predicted.AmountB, predicted.Liquidity)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)
	tmpl.WithBaseFeeMultiplier(s.PriceBuffer)
	tmpl.WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.v2Router.AddLiquidity(s.ctx, bind.NewTransactOptions(s.signer, tmpl), NewAddLiquidityRequest(s.router, s.token0, s.token1, s.liquidityAmount, s.liquidityAmount, big.NewInt(0), big.NewInt(0), s.from, deadline))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.T().Logf("Test02AddLiquidity: broadcast addLiquidity tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "addLiquidity transaction reverted")
	s.T().Logf("Test02AddLiquidity: addLiquidity confirmed in block %d", receipt.BlockNumber)

	created, err := ExtractPairCreated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(created, 1, "addLiquidity should have created the pair itself, via the factory")
	s.pair = created[0].Pair
	s.T().Logf("Test02AddLiquidity: factory created pair %s for (%s, %s), allPairsLength=%s", s.pair, s.token0, s.token1, created[0].AllPairsLength)

	mints, err := ExtractMint(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(mints, 1)
	s.T().Logf("Test02AddLiquidity: Mint sender=%s amount0=%s amount1=%s", mints[0].Sender, mints[0].Amount0, mints[0].Amount1)

	var reserves *Reserves
	s.Require().Eventually(func() bool {
		reserves, err = s.v2Pair.GetReserves(s.ctx, nil, NewGetReservesRequest(s.pair))
		return err == nil && reserves.Reserve0.Sign() > 0 && reserves.Reserve1.Sign() > 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "reserves not visible after addLiquidity")
	s.Require().Zero(s.liquidityAmount.Cmp(reserves.Reserve0))
	s.Require().Zero(s.liquidityAmount.Cmp(reserves.Reserve1))
	s.T().Logf("Test02AddLiquidity: pair %s reserves reserve0=%s reserve1=%s", s.pair, reserves.Reserve0, reserves.Reserve1)

	liquidityBalance, err := s.v2Pair.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.pair, s.from))
	s.Require().NoError(err)
	s.T().Logf("Test02AddLiquidity: %s's LP balance of pair %s: %s", s.from, s.pair, liquidityBalance)
}

func (s *RouterLifeCycleSuite) Test03GetAmounts() {
	path := []types.Address{*s.token0, *s.token1}
	s.T().Logf("Test03GetAmounts: path=[%s, %s] swapAmount=%s", s.token0, s.token1, s.swapAmount)

	reserves, err := s.v2Pair.GetReserves(s.ctx, nil, NewGetReservesRequest(s.pair))
	s.Require().NoError(err)
	s.T().Logf("Test03GetAmounts: pair %s reserves reserve0=%s reserve1=%s", s.pair, reserves.Reserve0, reserves.Reserve1)

	amountsOut, err := s.v2Router.GetAmountsOut(s.ctx, nil, NewGetAmountsOutRequest(s.router, s.swapAmount, path))
	s.Require().NoError(err)
	s.Require().Len(amountsOut, 2)
	s.Require().Zero(s.swapAmount.Cmp(amountsOut[0]))
	s.Require().True(amountsOut[1].Sign() > 0)
	s.T().Logf("Test03GetAmounts: getAmountsOut(%s, [%s, %s]) = %v", s.swapAmount, s.token0, s.token1, amountsOut)

	amountsIn, err := s.v2Router.GetAmountsIn(s.ctx, nil, NewGetAmountsInRequest(s.router, amountsOut[1], path))
	s.Require().NoError(err)
	s.Require().Len(amountsIn, 2)
	s.Require().Zero(amountsOut[1].Cmp(amountsIn[1]))
	s.Require().True(amountsIn[0].Sign() > 0)
	s.T().Logf("Test03GetAmounts: getAmountsIn(%s, [%s, %s]) = %v", amountsOut[1], s.token0, s.token1, amountsIn)

	quote, err := s.v2Router.Quote(s.ctx, nil, NewQuoteRequest(s.router, s.swapAmount, reserves.Reserve0, reserves.Reserve1))
	s.Require().NoError(err)
	s.T().Logf("Test03GetAmounts: quote(%s, reserve0=%s, reserve1=%s) = %s (no fee, vs. amountsOut's fee-adjusted %s)", s.swapAmount, reserves.Reserve0, reserves.Reserve1, quote, amountsOut[1])
}

func (s *RouterLifeCycleSuite) Test04SwapExactTokensForTokens() {
	path := []types.Address{*s.token0, *s.token1}
	deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())
	s.T().Logf("Test04SwapExactTokensForTokens: path=[%s, %s] swapAmount=%s deadline=%s", s.token0, s.token1, s.swapAmount, deadline)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(s.token0, s.router, s.swapAmount))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, approveTx.MaxFee())

	s.T().Logf("Test04SwapExactTokensForTokens: approve %s to spend %s of %s, broadcast tx %s", s.router, s.swapAmount, s.token0, approveHash)

	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")
	var allowance *big.Int
	s.Require().Eventually(func() bool {
		allowance, err = s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.token0, s.from, s.router))
		return err == nil && s.swapAmount.Cmp(allowance) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")
	s.T().Logf("Test04SwapExactTokensForTokens: approve confirmed in block %d", approveReceipt.BlockNumber)

	predicted, err := s.v2Router.CallSwapExactTokensForTokens(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewSwapExactTokensForTokensRequest(s.router, s.swapAmount, big.NewInt(0), path, s.from, deadline))
	s.Require().NoError(err)
	s.Require().Len(predicted, 2)
	s.T().Logf("Test04SwapExactTokensForTokens: CallSwapExactTokensForTokens predicted amounts=%v", predicted)

	beforeIn, err := s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token0, s.from))
	s.Require().NoError(err)
	beforeOut, err := s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token1, s.from))
	s.Require().NoError(err)
	s.T().Logf("Test04SwapExactTokensForTokens: balances before: token0=%s token1=%s", beforeIn, beforeOut)

	tmpl = tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)
	tmpl.WithBaseFeeMultiplier(s.PriceBuffer)
	tmpl.WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.v2Router.SwapExactTokensForTokens(s.ctx, bind.NewTransactOptions(s.signer, tmpl), NewSwapExactTokensForTokensRequest(s.router, s.swapAmount, predicted[1], path, s.from, deadline))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.T().Logf("Test04SwapExactTokensForTokens: broadcast swapExactTokensForTokens tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "swapExactTokensForTokens transaction reverted")
	s.T().Logf("Test04SwapExactTokensForTokens: swapExactTokensForTokens confirmed in block %d", receipt.BlockNumber)

	swaps, err := ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().Zero(predicted[1].Cmp(swaps[0].Amount1Out))
	s.T().Logf("Test04SwapExactTokensForTokens: Swap sender=%s to=%s amount0In=%s amount1In=%s amount0Out=%s amount1Out=%s",
		swaps[0].Sender, swaps[0].To, swaps[0].Amount0In, swaps[0].Amount1In, swaps[0].Amount0Out, swaps[0].Amount1Out)

	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	for _, transfer := range transfers {
		s.T().Logf("Test04SwapExactTokensForTokens: Transfer contract=%s from=%s to=%s value=%s", transfer.Contract, transfer.From, transfer.To, transfer.Value)
	}

	var afterIn, afterOut *big.Int
	s.Require().Eventually(func() bool {
		afterIn, err = s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token0, s.from))
		if err != nil {
			return false
		}
		afterOut, err = s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token1, s.from))
		if err != nil {
			return false
		}
		return new(big.Int).Sub(beforeIn, afterIn).Cmp(s.swapAmount) == 0 &&
			new(big.Int).Sub(afterOut, beforeOut).Cmp(predicted[1]) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "token1 balance not visible after swap")
	s.T().Logf("Test04SwapExactTokensForTokens: balances after: token0=%s (%s -> %s) token1=%s (%s -> %s)",
		afterIn, beforeIn, afterIn, afterOut, beforeOut, afterOut)
}

func (s *RouterLifeCycleSuite) Test05RemoveLiquidity() {
	liquidity, err := s.v2Pair.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.pair, s.from))
	s.Require().NoError(err)
	s.Require().True(liquidity.Sign() > 0, "no LP balance left to remove")
	s.T().Logf("Test05RemoveLiquidity: pair=%s LP balance=%s", s.pair, liquidity)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(s.pair, s.router, liquidity))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, approveTx.MaxFee())

	s.T().Logf("Test05RemoveLiquidity: approve %s to spend %s of LP token %s, broadcast tx %s", s.router, liquidity, s.pair, approveHash)

	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")
	var allowance *big.Int
	s.Require().Eventually(func() bool {
		allowance, err = s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.pair, s.from, s.router))
		return err == nil && liquidity.Cmp(allowance) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")
	s.T().Logf("Test05RemoveLiquidity: approve confirmed in block %d", approveReceipt.BlockNumber)

	deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())

	predicted, err := s.v2Router.CallRemoveLiquidity(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRemoveLiquidityRequest(s.router, s.token0, s.token1, liquidity, big.NewInt(0), big.NewInt(0), s.from, deadline))
	s.Require().NoError(err)
	s.Require().True(predicted.AmountA.Sign() > 0)
	s.Require().True(predicted.AmountB.Sign() > 0)
	s.T().Logf("Test05RemoveLiquidity: CallRemoveLiquidity predicted amountA=%s amountB=%s", predicted.AmountA, predicted.AmountB)

	beforeA, err := s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token0, s.from))
	s.Require().NoError(err)
	beforeB, err := s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token1, s.from))
	s.Require().NoError(err)
	s.T().Logf("Test05RemoveLiquidity: balances before: token0=%s token1=%s", beforeA, beforeB)

	tmpl = tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)
	tmpl.WithBaseFeeMultiplier(s.PriceBuffer)
	tmpl.WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.v2Router.RemoveLiquidity(s.ctx, bind.NewTransactOptions(s.signer, tmpl), NewRemoveLiquidityRequest(s.router, s.token0, s.token1, liquidity, predicted.AmountA, predicted.AmountB, s.from, deadline))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.T().Logf("Test05RemoveLiquidity: broadcast removeLiquidity tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "removeLiquidity transaction reverted")
	s.T().Logf("Test05RemoveLiquidity: removeLiquidity confirmed in block %d", receipt.BlockNumber)

	burns, err := ExtractBurn(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(burns, 1)
	s.Require().Zero(predicted.AmountA.Cmp(burns[0].Amount0))
	s.Require().Zero(predicted.AmountB.Cmp(burns[0].Amount1))
	s.T().Logf("Test05RemoveLiquidity: Burn sender=%s amount0=%s amount1=%s to=%s", burns[0].Sender, burns[0].Amount0, burns[0].Amount1, burns[0].To)

	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	for _, transfer := range transfers {
		s.T().Logf("Test05RemoveLiquidity: Transfer contract=%s from=%s to=%s value=%s", transfer.Contract, transfer.From, transfer.To, transfer.Value)
	}

	var afterA, afterB, remainingLiquidity *big.Int
	s.Require().Eventually(func() bool {
		afterA, err = s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token0, s.from))
		if err != nil {
			return false
		}
		afterB, err = s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token1, s.from))
		if err != nil {
			return false
		}
		remainingLiquidity, err = s.v2Pair.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.pair, s.from))
		if err != nil {
			return false
		}
		return new(big.Int).Sub(afterA, beforeA).Cmp(predicted.AmountA) == 0 &&
			new(big.Int).Sub(afterB, beforeB).Cmp(predicted.AmountB) == 0 &&
			remainingLiquidity.Sign() == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "balances not visible after removeLiquidity")
	s.T().Logf("Test05RemoveLiquidity: balances after: token0=%s (%s -> %s) token1=%s (%s -> %s), remaining LP balance=%s",
		afterA, beforeA, afterA, afterB, beforeB, afterB, remainingLiquidity)

	reserves, err := s.v2Pair.GetReserves(s.ctx, nil, NewGetReservesRequest(s.pair))
	s.Require().NoError(err)
	s.T().Logf("Test05RemoveLiquidity: pair %s reserves after full exit: reserve0=%s reserve1=%s", s.pair, reserves.Reserve0, reserves.Reserve1)
}

func (s *RouterLifeCycleSuite) Test06AddLiquidityETH() {
	s.T().Logf("Test06AddLiquidityETH: token=%s liquidityAmount=%s nativeValue=%s", s.token0, s.liquidityAmount, s.nativeValue)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(s.token0, s.router, s.liquidityAmount))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, approveTx.MaxFee())

	s.T().Logf("Test06AddLiquidityETH: approve %s to spend %s of %s, broadcast tx %s", s.router, s.liquidityAmount, s.token0, approveHash)

	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")
	var allowance *big.Int
	s.Require().Eventually(func() bool {
		allowance, err = s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.token0, s.from, s.router))
		return err == nil && s.liquidityAmount.Cmp(allowance) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")
	s.T().Logf("Test06AddLiquidityETH: approve confirmed in block %d", approveReceipt.BlockNumber)

	deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())

	predicted, err := s.v2Router.CallAddLiquidityETH(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewAddLiquidityETHRequest(s.router, s.token0, s.liquidityAmount, big.NewInt(0), big.NewInt(0), s.from, deadline, s.nativeValue))
	s.Require().NoError(err)
	s.Require().Zero(s.liquidityAmount.Cmp(predicted.AmountToken))
	s.Require().Zero(s.nativeValue.Cmp(predicted.AmountETH))
	s.Require().True(predicted.Liquidity.Sign() > 0)
	s.T().Logf("Test06AddLiquidityETH: CallAddLiquidityETH predicted amountToken=%s amountETH=%s liquidity=%s", predicted.AmountToken, predicted.AmountETH, predicted.Liquidity)

	tmpl = tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)
	tmpl.WithBaseFeeMultiplier(s.PriceBuffer)
	tmpl.WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.v2Router.AddLiquidityETH(s.ctx, bind.NewTransactOptions(s.signer, tmpl), NewAddLiquidityETHRequest(s.router, s.token0, s.liquidityAmount, big.NewInt(0), big.NewInt(0), s.from, deadline, s.nativeValue))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.T().Logf("Test06AddLiquidityETH: broadcast addLiquidityETH tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "addLiquidityETH transaction reverted")
	s.T().Logf("Test06AddLiquidityETH: addLiquidityETH confirmed in block %d", receipt.BlockNumber)

	created, err := ExtractPairCreated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(created, 1, "addLiquidityETH should have created the (token0, WETH) pair itself, via the factory")
	s.pairETH = created[0].Pair
	s.T().Logf("Test06AddLiquidityETH: factory created pair %s for (%s, WETH=%s)", s.pairETH, s.token0, s.wethAddr)

	deposits, err := weth.ExtractDeposits(receipt.Logs)
	s.Require().NoError(err)
	wethTransfers, err := weth.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	var wrapped []*big.Int
	for _, d := range deposits {
		wrapped = append(wrapped, d.Wad)
	}
	for _, tr := range wethTransfers {
		if tr.Contract.Equal(s.wethAddr) && tr.From.IsZero() {
			wrapped = append(wrapped, tr.Value)
		}
	}
	s.Require().Len(wrapped, 1, "addLiquidityETH should have wrapped the attached native value into WETH")
	s.Require().Zero(s.nativeValue.Cmp(wrapped[0]))
	s.T().Logf("Test06AddLiquidityETH: wrapped %s", wrapped[0])

	var reserves *Reserves
	s.Require().Eventually(func() bool {
		reserves, err = s.v2Pair.GetReserves(s.ctx, nil, NewGetReservesRequest(s.pairETH))
		return err == nil && reserves.Reserve0.Sign() > 0 && reserves.Reserve1.Sign() > 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "reserves not visible after addLiquidityETH")
	s.T().Logf("Test06AddLiquidityETH: pair %s reserves reserve0=%s reserve1=%s", s.pairETH, reserves.Reserve0, reserves.Reserve1)

	liquidityBalance, err := s.v2Pair.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.pairETH, s.from))
	s.Require().NoError(err)
	s.T().Logf("Test06AddLiquidityETH: %s's LP balance of pair %s: %s", s.from, s.pairETH, liquidityBalance)
}

func (s *RouterLifeCycleSuite) Test07SwapExactETHForTokens() {
	path := []types.Address{*s.wethAddr, *s.token0}
	deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())

	pairToken0, err := s.v2Pair.Token0(s.ctx, nil, NewToken0Request(s.pairETH))
	s.Require().NoError(err)
	reserves, err := s.v2Pair.GetReserves(s.ctx, nil, NewGetReservesRequest(s.pairETH))
	s.Require().NoError(err)

	wethReserve := reserves.Reserve1
	if pairToken0.Equal(s.wethAddr) {
		wethReserve = reserves.Reserve0
	}
	amountIn := new(big.Int).Div(wethReserve, big.NewInt(20))
	s.T().Logf("Test07SwapExactETHForTokens: path=[WETH=%s, %s] pairETH reserves reserve0=%s reserve1=%s, amountIn=%s deadline=%s", s.wethAddr, s.token0, reserves.Reserve0, reserves.Reserve1, amountIn, deadline)

	predicted, err := s.v2Router.CallSwapExactETHForTokens(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewSwapExactETHForTokensRequest(s.router, big.NewInt(0), path, s.from, deadline, amountIn))
	s.Require().NoError(err)
	s.Require().Len(predicted, 2)
	s.Require().Zero(amountIn.Cmp(predicted[0]))
	s.T().Logf("Test07SwapExactETHForTokens: CallSwapExactETHForTokens predicted amounts=%v", predicted)

	before, err := s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token0, s.from))
	s.Require().NoError(err)
	s.T().Logf("Test07SwapExactETHForTokens: token0 balance before: %s", before)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.v2Router.SwapExactETHForTokens(s.ctx, bind.NewTransactOptions(s.signer, tmpl), NewSwapExactETHForTokensRequest(s.router, predicted[1], path, s.from, deadline, amountIn))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.T().Logf("Test07SwapExactETHForTokens: broadcast swapExactETHForTokens tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "swapExactETHForTokens transaction reverted")
	s.T().Logf("Test07SwapExactETHForTokens: swapExactETHForTokens confirmed in block %d", receipt.BlockNumber)

	deposits, err := weth.ExtractDeposits(receipt.Logs)
	s.Require().NoError(err)
	wethTransfers, err := weth.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	var wrapped []*big.Int
	for _, d := range deposits {
		wrapped = append(wrapped, d.Wad)
	}
	for _, tr := range wethTransfers {
		if tr.Contract.Equal(s.wethAddr) && tr.From.IsZero() {
			wrapped = append(wrapped, tr.Value)
		}
	}
	s.Require().Len(wrapped, 1, "swapExactETHForTokens should have wrapped the attached native value into WETH before swapping")
	s.Require().Zero(amountIn.Cmp(wrapped[0]))
	s.T().Logf("Test07SwapExactETHForTokens: wrapped %s", wrapped[0])

	swaps, err := ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().True(swaps[0].Contract.Equal(s.pairETH))
	s.T().Logf("Test07SwapExactETHForTokens: Swap sender=%s to=%s amount0In=%s amount1In=%s amount0Out=%s amount1Out=%s",
		swaps[0].Sender, swaps[0].To, swaps[0].Amount0In, swaps[0].Amount1In, swaps[0].Amount0Out, swaps[0].Amount1Out)

	var after *big.Int
	s.Require().Eventually(func() bool {
		after, err = s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token0, s.from))
		return err == nil && new(big.Int).Sub(after, before).Cmp(predicted[1]) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "token0 balance not visible after swap")
	s.T().Logf("Test07SwapExactETHForTokens: token0 balance after: %s (%s -> %s)", after, before, after)
}

func (s *RouterLifeCycleSuite) Test08SwapExactTokensForETH() {
	path := []types.Address{*s.token0, *s.wethAddr}
	deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())
	s.T().Logf("Test08SwapExactTokensForETH: path=[%s, WETH=%s] swapAmount=%s deadline=%s", s.token0, s.wethAddr, s.swapAmount, deadline)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(s.token0, s.router, s.swapAmount))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, approveTx.MaxFee())

	s.T().Logf("Test08SwapExactTokensForETH: approve %s to spend %s of %s, broadcast tx %s", s.router, s.swapAmount, s.token0, approveHash)

	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")
	var allowance *big.Int
	s.Require().Eventually(func() bool {
		allowance, err = s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.token0, s.from, s.router))
		return err == nil && s.swapAmount.Cmp(allowance) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")
	s.T().Logf("Test08SwapExactTokensForETH: approve confirmed in block %d", approveReceipt.BlockNumber)

	predicted, err := s.v2Router.CallSwapExactTokensForETH(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewSwapExactTokensForETHRequest(s.router, s.swapAmount, big.NewInt(0), path, s.from, deadline))
	s.Require().NoError(err)
	s.Require().Len(predicted, 2)
	s.Require().Zero(s.swapAmount.Cmp(predicted[0]))
	s.T().Logf("Test08SwapExactTokensForETH: CallSwapExactTokensForETH predicted amounts=%v", predicted)

	var nativeBeforeHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.from.String(), rpc.BlockTagLatest, &nativeBeforeHex)))
	nativeBefore, err := encoding.Hex.DecodeBig(nativeBeforeHex)
	s.Require().NoError(err)
	s.T().Logf("Test08SwapExactTokensForETH: native balance before: %s", nativeBefore)

	tmpl = tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)
	tmpl.WithBaseFeeMultiplier(s.PriceBuffer)
	tmpl.WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.v2Router.SwapExactTokensForETH(s.ctx, bind.NewTransactOptions(s.signer, tmpl), NewSwapExactTokensForETHRequest(s.router, s.swapAmount, predicted[1], path, s.from, deadline))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.T().Logf("Test08SwapExactTokensForETH: broadcast swapExactTokensForETH tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "swapExactTokensForETH transaction reverted")
	s.T().Logf("Test08SwapExactTokensForETH: swapExactTokensForETH confirmed in block %d", receipt.BlockNumber)

	swaps, err := ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().True(swaps[0].Contract.Equal(s.pairETH))
	s.T().Logf("Test08SwapExactTokensForETH: Swap sender=%s to=%s amount0In=%s amount1In=%s amount0Out=%s amount1Out=%s",
		swaps[0].Sender, swaps[0].To, swaps[0].Amount0In, swaps[0].Amount1In, swaps[0].Amount0Out, swaps[0].Amount1Out)

	withdrawals, err := weth.ExtractWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	wethTransfers, err := weth.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	var unwrapped []*big.Int
	for _, w := range withdrawals {
		unwrapped = append(unwrapped, w.Wad)
	}
	for _, tr := range wethTransfers {
		if tr.Contract.Equal(s.wethAddr) && tr.To.IsZero() {
			unwrapped = append(unwrapped, tr.Value)
		}
	}
	s.Require().Len(unwrapped, 1, "swapExactTokensForETH should have unwrapped WETH back to native before sending it out")
	s.Require().Zero(predicted[1].Cmp(unwrapped[0]))
	s.T().Logf("Test08SwapExactTokensForETH: unwrapped %s", unwrapped[0])

	var nativeAfterHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.from.String(), rpc.BlockTagLatest, &nativeAfterHex)))
	nativeAfter, err := encoding.Hex.DecodeBig(nativeAfterHex)
	s.Require().NoError(err)
	s.T().Logf("Test08SwapExactTokensForETH: native balance after: %s (%s -> %s, gas spent reduces the raw delta)", nativeAfter, nativeBefore, nativeAfter)
}

func (s *RouterLifeCycleSuite) Test09SwapETHForExactTokens() {
	path := []types.Address{*s.wethAddr, *s.token0}
	amountOut := s.swapAmount
	deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())

	amountsIn, err := s.v2Router.GetAmountsIn(s.ctx, nil, NewGetAmountsInRequest(s.router, amountOut, path))
	s.Require().NoError(err)
	s.Require().Len(amountsIn, 2)
	needed := amountsIn[0]

	value := new(big.Int).Mul(needed, big.NewInt(2))
	s.T().Logf("Test09SwapETHForExactTokens: path=[WETH=%s, %s] amountOut=%s needed=%s value(overpaid)=%s deadline=%s", s.wethAddr, s.token0, amountOut, needed, value, deadline)

	predicted, err := s.v2Router.CallSwapETHForExactTokens(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewSwapETHForExactTokensRequest(s.router, amountOut, path, s.from, deadline, value))
	s.Require().NoError(err)
	s.Require().Len(predicted, 2)
	s.Require().True(predicted[0].Cmp(value) <= 0, "predicted amountIn %s exceeds the value sent %s", predicted[0], value)
	s.Require().Zero(amountOut.Cmp(predicted[1]))
	s.T().Logf("Test09SwapETHForExactTokens: CallSwapETHForExactTokens predicted amounts=%v", predicted)

	var nativeBeforeHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.from.String(), rpc.BlockTagLatest, &nativeBeforeHex)))
	nativeBefore, err := encoding.Hex.DecodeBig(nativeBeforeHex)
	s.Require().NoError(err)
	tokenBefore, err := s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token0, s.from))
	s.Require().NoError(err)
	s.T().Logf("Test09SwapETHForExactTokens: before: native=%s token0=%s", nativeBefore, tokenBefore)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.v2Router.SwapETHForExactTokens(s.ctx, bind.NewTransactOptions(s.signer, tmpl), NewSwapETHForExactTokensRequest(s.router, amountOut, path, s.from, deadline, value))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.T().Logf("Test09SwapETHForExactTokens: broadcast swapETHForExactTokens tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "swapETHForExactTokens transaction reverted")
	s.T().Logf("Test09SwapETHForExactTokens: swapETHForExactTokens confirmed in block %d", receipt.BlockNumber)

	swaps, err := ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().True(swaps[0].Contract.Equal(s.pairETH))
	actualOut := swaps[0].Amount0Out
	actualIn := swaps[0].Amount1In
	if actualOut.Sign() == 0 {
		actualOut, actualIn = swaps[0].Amount1Out, swaps[0].Amount0In
	}
	s.Require().Zero(amountOut.Cmp(actualOut))
	s.Require().True(actualIn.Cmp(value) <= 0, "actual amountIn %s exceeds the value sent %s", actualIn, value)
	s.T().Logf("Test09SwapETHForExactTokens: Swap sender=%s to=%s amount0In=%s amount1In=%s amount0Out=%s amount1Out=%s",
		swaps[0].Sender, swaps[0].To, swaps[0].Amount0In, swaps[0].Amount1In, swaps[0].Amount0Out, swaps[0].Amount1Out)

	deposits, err := weth.ExtractDeposits(receipt.Logs)
	s.Require().NoError(err)
	wethTransfers, err := weth.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	var wrapped []*big.Int
	for _, d := range deposits {
		wrapped = append(wrapped, d.Wad)
	}
	for _, tr := range wethTransfers {
		if tr.Contract.Equal(s.wethAddr) && tr.From.IsZero() {
			wrapped = append(wrapped, tr.Value)
		}
	}
	s.Require().Len(wrapped, 1, "swapETHForExactTokens should only wrap the needed amount, not the full overpaid value")
	s.Require().Zero(actualIn.Cmp(wrapped[0]))
	s.T().Logf("Test09SwapETHForExactTokens: wrapped %s (value sent was %s, confirming the excess %s was never wrapped)", wrapped[0], value, new(big.Int).Sub(value, wrapped[0]))

	var nativeAfterHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.from.String(), rpc.BlockTagLatest, &nativeAfterHex)))
	nativeAfter, err := encoding.Hex.DecodeBig(nativeAfterHex)
	s.Require().NoError(err)

	var tokenAfter *big.Int
	s.Require().Eventually(func() bool {
		tokenAfter, err = s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token0, s.from))
		return err == nil && new(big.Int).Sub(tokenAfter, tokenBefore).Cmp(amountOut) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "token0 balance not visible after swap")

	spent := new(big.Int).Sub(nativeBefore, nativeAfter)
	gasCost := new(big.Int).Sub(spent, actualIn)
	s.Require().True(gasCost.Sign() >= 0, "spent %s should at least cover the wrapped amount %s", spent, actualIn)
	s.Require().True(gasCost.Cmp(sentTx.MaxFee()) <= 0, "gas cost %s exceeds the tx's max fee %s -- the overpaid excess may not have been refunded", gasCost, sentTx.MaxFee())
	s.T().Logf("Test09SwapETHForExactTokens: after: native=%s (spent %s = wrapped %s + gas %s, vs. value sent %s) token0=%s", nativeAfter, spent, actualIn, gasCost, value, tokenAfter)
}

func (s *RouterLifeCycleSuite) Test10SwapExpired() {
	path := []types.Address{*s.token0, *s.token1}
	expired := big.NewInt(time.Now().Add(-1 * time.Minute).Unix())

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	revertTx, err := s.v2Router.SwapExactTokensForTokens(s.ctx, bind.NewTransactOptions(s.signer, tmpl), NewSwapExactTokensForTokensRequest(s.router, s.swapAmount, big.NewInt(0), path, s.from, expired))
	s.Require().ErrorIs(err, ErrExpired)
	s.Require().Nil(revertTx)
	s.T().Logf("Test10SwapExpired: deadline=%s rejected as expected: %v", expired, err)
}

func (s *RouterLifeCycleSuite) Test11SwapInvalidPath() {
	path := []types.Address{*s.token1, *s.token0}
	deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	revertTx, err := s.v2Router.SwapExactETHForTokens(s.ctx, bind.NewTransactOptions(s.signer, tmpl), NewSwapExactETHForTokensRequest(s.router, big.NewInt(0), path, s.from, deadline, s.nativeValue))
	s.Require().ErrorIs(err, ErrInvalidPath)
	s.Require().Nil(revertTx)
	s.T().Logf("Test11SwapInvalidPath: path=[%s, %s] rejected as expected: %v", path[0], path[1], err)
}

func (s *RouterLifeCycleSuite) Test12SwapTokensForExactTokens() {
	path := []types.Address{*s.token0, *s.token1}
	deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())

	pairToken0, err := s.v2Pair.Token0(s.ctx, nil, NewToken0Request(s.pair))
	s.Require().NoError(err)
	currentReserves, err := s.v2Pair.GetReserves(s.ctx, nil, NewGetReservesRequest(s.pair))
	s.Require().NoError(err)
	reserve0, reserve1 := currentReserves.Reserve0, currentReserves.Reserve1
	if !pairToken0.Equal(s.token0) {
		reserve0, reserve1 = currentReserves.Reserve1, currentReserves.Reserve0
	}

	amount0Desired, amount1Desired := s.liquidityAmount, s.liquidityAmount
	if reserve0.Sign() > 0 && reserve1.Sign() > 0 {
		amount1Desired = new(big.Int).Div(new(big.Int).Mul(amount0Desired, reserve1), reserve0)
	}
	s.T().Logf("Test12SwapTokensForExactTokens: re-adding liquidity matching reserve0=%s reserve1=%s -> amount0Desired=%s amount1Desired=%s", reserve0, reserve1, amount0Desired, amount1Desired)

	for i, token := range []*types.Address{s.token0, s.token1} {
		amountDesired := amount0Desired
		if i == 1 {
			amountDesired = amount1Desired
		}

		tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
			WithBaseFeeMultiplier(s.PriceBuffer).
			WithGasLimitBuffer(s.LimitBuffer)
		approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(token, s.router, amountDesired))
		s.Require().NoError(err)
		approveHash, err := approveTx.Hash()
		s.Require().NoError(err)
		s.totalFee.Add(s.totalFee, approveTx.MaxFee())

		approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(approveReceipt.Status, "approve transaction reverted")
		var allowance *big.Int
		s.Require().Eventually(func() bool {
			allowance, err = s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(token, s.from, s.router))
			return err == nil && amountDesired.Cmp(allowance) == 0
		}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")
	}

	addTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	addTx, err := s.v2Router.AddLiquidity(s.ctx, bind.NewTransactOptions(s.signer, addTmpl), NewAddLiquidityRequest(s.router, s.token0, s.token1, amount0Desired, amount1Desired, big.NewInt(0), big.NewInt(0), s.from, deadline))
	s.Require().NoError(err)
	addHash, err := addTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, addTx.MaxFee())
	s.T().Logf("Test12SwapTokensForExactTokens: re-added liquidity, broadcast tx %s", addHash)

	addReceipt, err := tx.WaitForReceipt(s.ctx, s.client, addHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(addReceipt.Status, "addLiquidity transaction reverted")
	s.T().Logf("Test12SwapTokensForExactTokens: re-add liquidity confirmed in block %d", addReceipt.BlockNumber)

	reserves, err := s.v2Pair.GetReserves(s.ctx, nil, NewGetReservesRequest(s.pair))
	s.Require().NoError(err)
	s.T().Logf("Test12SwapTokensForExactTokens: pair %s reserves reserve0=%s reserve1=%s", s.pair, reserves.Reserve0, reserves.Reserve1)

	amountOut := s.swapAmount
	amountsIn, err := s.v2Router.GetAmountsIn(s.ctx, nil, NewGetAmountsInRequest(s.router, amountOut, path))
	s.Require().NoError(err)
	s.Require().Len(amountsIn, 2)
	amountInMax := new(big.Int).Mul(amountsIn[0], big.NewInt(2))
	s.T().Logf("Test12SwapTokensForExactTokens: amountOut=%s needed=%s amountInMax(overpaid)=%s", amountOut, amountsIn[0], amountInMax)

	swapApproveTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, swapApproveTmpl), erc20.NewApproveRequest(s.token0, s.router, amountInMax))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, approveTx.MaxFee())

	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")
	var allowance *big.Int
	s.Require().Eventually(func() bool {
		allowance, err = s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.token0, s.from, s.router))
		return err == nil && amountInMax.Cmp(allowance) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")

	predicted, err := s.v2Router.CallSwapTokensForExactTokens(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewSwapTokensForExactTokensRequest(s.router, amountOut, amountInMax, path, s.from, deadline))
	s.Require().NoError(err)
	s.Require().Len(predicted, 2)
	s.Require().Zero(amountOut.Cmp(predicted[1]))
	s.T().Logf("Test12SwapTokensForExactTokens: CallSwapTokensForExactTokens predicted amounts=%v", predicted)

	beforeIn, err := s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token0, s.from))
	s.Require().NoError(err)
	beforeOut, err := s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token1, s.from))
	s.Require().NoError(err)

	swapTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.v2Router.SwapTokensForExactTokens(s.ctx, bind.NewTransactOptions(s.signer, swapTmpl), NewSwapTokensForExactTokensRequest(s.router, amountOut, amountInMax, path, s.from, deadline))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.T().Logf("Test12SwapTokensForExactTokens: broadcast swapTokensForExactTokens tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "swapTokensForExactTokens transaction reverted")
	s.T().Logf("Test12SwapTokensForExactTokens: swapTokensForExactTokens confirmed in block %d", receipt.BlockNumber)

	swaps, err := ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().Zero(amountOut.Cmp(swaps[0].Amount1Out))
	actualIn := swaps[0].Amount0In
	s.Require().True(actualIn.Cmp(amountInMax) <= 0, "actual amountIn %s exceeds amountInMax %s", actualIn, amountInMax)
	s.T().Logf("Test12SwapTokensForExactTokens: Swap sender=%s to=%s amount0In=%s amount1In=%s amount0Out=%s amount1Out=%s",
		swaps[0].Sender, swaps[0].To, swaps[0].Amount0In, swaps[0].Amount1In, swaps[0].Amount0Out, swaps[0].Amount1Out)

	var afterIn, afterOut *big.Int
	s.Require().Eventually(func() bool {
		afterIn, err = s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token0, s.from))
		if err != nil {
			return false
		}
		afterOut, err = s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token1, s.from))
		if err != nil {
			return false
		}
		return new(big.Int).Sub(beforeIn, afterIn).Cmp(actualIn) == 0 &&
			new(big.Int).Sub(afterOut, beforeOut).Cmp(amountOut) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "balances not visible after swap")

	spentIn := new(big.Int).Sub(beforeIn, afterIn)
	s.Require().Zero(actualIn.Cmp(spentIn))
	s.T().Logf("Test12SwapTokensForExactTokens: balances after: token0=%s (spent %s, vs. approved max %s) token1=%s (%s -> %s)",
		afterIn, spentIn, amountInMax, afterOut, beforeOut, afterOut)
}

func (s *RouterLifeCycleSuite) Test13SwapTokensForExactETH() {
	path := []types.Address{*s.token0, *s.wethAddr}
	deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())

	pairToken0, err := s.v2Pair.Token0(s.ctx, nil, NewToken0Request(s.pairETH))
	s.Require().NoError(err)
	reserves, err := s.v2Pair.GetReserves(s.ctx, nil, NewGetReservesRequest(s.pairETH))
	s.Require().NoError(err)

	wethReserve := reserves.Reserve1
	if pairToken0.Equal(s.wethAddr) {
		wethReserve = reserves.Reserve0
	}
	amountOut := new(big.Int).Div(wethReserve, big.NewInt(20))
	s.T().Logf("Test13SwapTokensForExactETH: path=[%s, WETH=%s] pairETH reserves reserve0=%s reserve1=%s, amountOut=%s", s.token0, s.wethAddr, reserves.Reserve0, reserves.Reserve1, amountOut)

	amountsIn, err := s.v2Router.GetAmountsIn(s.ctx, nil, NewGetAmountsInRequest(s.router, amountOut, path))
	s.Require().NoError(err)
	s.Require().Len(amountsIn, 2)
	amountInMax := new(big.Int).Mul(amountsIn[0], big.NewInt(2))
	s.T().Logf("Test13SwapTokensForExactETH: needed=%s amountInMax(overpaid)=%s", amountsIn[0], amountInMax)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(s.token0, s.router, amountInMax))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, approveTx.MaxFee())

	s.T().Logf("Test13SwapTokensForExactETH: approve %s to spend %s of %s, broadcast tx %s", s.router, amountInMax, s.token0, approveHash)

	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")
	var allowance *big.Int
	s.Require().Eventually(func() bool {
		allowance, err = s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.token0, s.from, s.router))
		return err == nil && amountInMax.Cmp(allowance) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")
	s.T().Logf("Test13SwapTokensForExactETH: approve confirmed in block %d", approveReceipt.BlockNumber)

	predicted, err := s.v2Router.CallSwapTokensForExactETH(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewSwapTokensForExactETHRequest(s.router, amountOut, amountInMax, path, s.from, deadline))
	s.Require().NoError(err)
	s.Require().Len(predicted, 2)
	s.Require().Zero(amountOut.Cmp(predicted[1]))
	s.T().Logf("Test13SwapTokensForExactETH: CallSwapTokensForExactETH predicted amounts=%v", predicted)

	tokenBefore, err := s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token0, s.from))
	s.Require().NoError(err)

	swapTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.v2Router.SwapTokensForExactETH(s.ctx, bind.NewTransactOptions(s.signer, swapTmpl), NewSwapTokensForExactETHRequest(s.router, amountOut, amountInMax, path, s.from, deadline))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.T().Logf("Test13SwapTokensForExactETH: broadcast swapTokensForExactETH tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "swapTokensForExactETH transaction reverted")
	s.T().Logf("Test13SwapTokensForExactETH: swapTokensForExactETH confirmed in block %d", receipt.BlockNumber)

	swaps, err := ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().True(swaps[0].Contract.Equal(s.pairETH))
	actualOut, actualIn := swaps[0].Amount0Out, swaps[0].Amount1In
	if actualOut.Sign() == 0 {
		actualOut, actualIn = swaps[0].Amount1Out, swaps[0].Amount0In
	}
	s.Require().Zero(amountOut.Cmp(actualOut))
	s.Require().True(actualIn.Cmp(amountInMax) <= 0, "actual amountIn %s exceeds amountInMax %s", actualIn, amountInMax)
	s.T().Logf("Test13SwapTokensForExactETH: Swap sender=%s to=%s amount0In=%s amount1In=%s amount0Out=%s amount1Out=%s",
		swaps[0].Sender, swaps[0].To, swaps[0].Amount0In, swaps[0].Amount1In, swaps[0].Amount0Out, swaps[0].Amount1Out)

	withdrawals, err := weth.ExtractWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	wethTransfers, err := weth.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	var unwrapped []*big.Int
	for _, w := range withdrawals {
		unwrapped = append(unwrapped, w.Wad)
	}
	for _, tr := range wethTransfers {
		if tr.Contract.Equal(s.wethAddr) && tr.To.IsZero() {
			unwrapped = append(unwrapped, tr.Value)
		}
	}
	s.Require().Len(unwrapped, 1, "swapTokensForExactETH should have unwrapped WETH back to native before sending it out")
	s.Require().Zero(amountOut.Cmp(unwrapped[0]))
	s.T().Logf("Test13SwapTokensForExactETH: unwrapped %s", unwrapped[0])

	var tokenAfter *big.Int
	s.Require().Eventually(func() bool {
		tokenAfter, err = s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token0, s.from))
		return err == nil && new(big.Int).Sub(tokenBefore, tokenAfter).Cmp(actualIn) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "token0 balance not visible after swap")

	spentIn := new(big.Int).Sub(tokenBefore, tokenAfter)
	s.Require().Zero(actualIn.Cmp(spentIn))
	s.T().Logf("Test13SwapTokensForExactETH: token0 spent %s (vs. approved max %s)", spentIn, amountInMax)
}

func (s *RouterLifeCycleSuite) Test14RemoveLiquidityETH() {
	liquidity, err := s.v2Pair.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.pairETH, s.from))
	s.Require().NoError(err)
	s.Require().True(liquidity.Sign() > 0, "no LP balance left to remove")
	s.T().Logf("Test14RemoveLiquidityETH: pairETH=%s LP balance=%s", s.pairETH, liquidity)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(s.pairETH, s.router, liquidity))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, approveTx.MaxFee())

	s.T().Logf("Test14RemoveLiquidityETH: approve %s to spend %s of LP token %s, broadcast tx %s", s.router, liquidity, s.pairETH, approveHash)

	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")
	var allowance *big.Int
	s.Require().Eventually(func() bool {
		allowance, err = s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.pairETH, s.from, s.router))
		return err == nil && liquidity.Cmp(allowance) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")
	s.T().Logf("Test14RemoveLiquidityETH: approve confirmed in block %d", approveReceipt.BlockNumber)

	deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())

	predicted, err := s.v2Router.CallRemoveLiquidityETH(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRemoveLiquidityETHRequest(s.router, s.token0, liquidity, big.NewInt(0), big.NewInt(0), s.from, deadline))
	s.Require().NoError(err)
	s.Require().True(predicted.AmountToken.Sign() > 0)
	s.Require().True(predicted.AmountETH.Sign() > 0)
	s.T().Logf("Test14RemoveLiquidityETH: CallRemoveLiquidityETH predicted amountToken=%s amountETH=%s", predicted.AmountToken, predicted.AmountETH)

	tokenBefore, err := s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token0, s.from))
	s.Require().NoError(err)

	removeTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.v2Router.RemoveLiquidityETH(s.ctx, bind.NewTransactOptions(s.signer, removeTmpl), NewRemoveLiquidityETHRequest(s.router, s.token0, liquidity, predicted.AmountToken, predicted.AmountETH, s.from, deadline))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.T().Logf("Test14RemoveLiquidityETH: broadcast removeLiquidityETH tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "removeLiquidityETH transaction reverted")
	s.T().Logf("Test14RemoveLiquidityETH: removeLiquidityETH confirmed in block %d", receipt.BlockNumber)

	burns, err := ExtractBurn(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(burns, 1)
	s.T().Logf("Test14RemoveLiquidityETH: Burn sender=%s amount0=%s amount1=%s to=%s", burns[0].Sender, burns[0].Amount0, burns[0].Amount1, burns[0].To)

	withdrawals, err := weth.ExtractWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	wethTransfers, err := weth.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	var unwrapped []*big.Int
	for _, w := range withdrawals {
		unwrapped = append(unwrapped, w.Wad)
	}
	for _, tr := range wethTransfers {
		if tr.Contract.Equal(s.wethAddr) && tr.To.IsZero() {
			unwrapped = append(unwrapped, tr.Value)
		}
	}
	s.Require().Len(unwrapped, 1, "removeLiquidityETH should have unwrapped WETH back to native before sending it out")
	s.Require().Zero(predicted.AmountETH.Cmp(unwrapped[0]))
	s.T().Logf("Test14RemoveLiquidityETH: unwrapped %s", unwrapped[0])

	var tokenAfter, remainingLiquidity *big.Int
	s.Require().Eventually(func() bool {
		tokenAfter, err = s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token0, s.from))
		if err != nil {
			return false
		}
		remainingLiquidity, err = s.v2Pair.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.pairETH, s.from))
		if err != nil {
			return false
		}
		return new(big.Int).Sub(tokenAfter, tokenBefore).Cmp(predicted.AmountToken) == 0 && remainingLiquidity.Sign() == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "balances not visible after removeLiquidityETH")
	s.T().Logf("Test14RemoveLiquidityETH: token0 %s -> %s, remaining LP balance=%s", tokenBefore, tokenAfter, remainingLiquidity)
}

func (s *RouterLifeCycleSuite) Test15RemoveLiquidityWithPermit() {
	liquidity, err := s.v2Pair.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.pair, s.from))
	s.Require().NoError(err)
	s.Require().True(liquidity.Sign() > 0, "no LP balance left to remove")
	s.T().Logf("Test15RemoveLiquidityWithPermit: pair=%s LP balance=%s", s.pair, liquidity)

	nonce, err := s.v2Pair.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.pair, s.from))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())

	domain := eip712.NewDomain("Uniswap V2", erc2612.DefaultVersion, s.chainID, s.pair, nil)
	permit := erc2612.NewPermit(s.from, s.router, liquidity, nonce, deadline)
	sig, err := permit.Sign(domain, s.signer)
	s.Require().NoError(err)
	s.T().Logf("Test15RemoveLiquidityWithPermit: signed permit nonce=%s deadline=%s (no Approve transaction needed)", nonce, deadline)

	predicted, err := s.v2Router.CallRemoveLiquidityWithPermit(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRemoveLiquidityWithPermitRequest(s.router, s.token0, s.token1, liquidity, big.NewInt(0), big.NewInt(0), s.from, deadline, false, sig))
	s.Require().NoError(err)
	s.Require().True(predicted.AmountA.Sign() > 0)
	s.Require().True(predicted.AmountB.Sign() > 0)
	s.T().Logf("Test15RemoveLiquidityWithPermit: CallRemoveLiquidityWithPermit predicted amountA=%s amountB=%s", predicted.AmountA, predicted.AmountB)

	beforeA, err := s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token0, s.from))
	s.Require().NoError(err)
	beforeB, err := s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token1, s.from))
	s.Require().NoError(err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.v2Router.RemoveLiquidityWithPermit(s.ctx, bind.NewTransactOptions(s.signer, tmpl), NewRemoveLiquidityWithPermitRequest(s.router, s.token0, s.token1, liquidity, predicted.AmountA, predicted.AmountB, s.from, deadline, false, sig))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.T().Logf("Test15RemoveLiquidityWithPermit: broadcast removeLiquidityWithPermit tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "removeLiquidityWithPermit transaction reverted")
	s.T().Logf("Test15RemoveLiquidityWithPermit: removeLiquidityWithPermit confirmed in block %d", receipt.BlockNumber)

	burns, err := ExtractBurn(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(burns, 1)
	s.Require().Zero(predicted.AmountA.Cmp(burns[0].Amount0))
	s.Require().Zero(predicted.AmountB.Cmp(burns[0].Amount1))
	s.T().Logf("Test15RemoveLiquidityWithPermit: Burn sender=%s amount0=%s amount1=%s to=%s", burns[0].Sender, burns[0].Amount0, burns[0].Amount1, burns[0].To)

	var afterA, afterB, nonceAfter, remainingLiquidity *big.Int
	s.Require().Eventually(func() bool {
		afterA, err = s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token0, s.from))
		if err != nil {
			return false
		}
		afterB, err = s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token1, s.from))
		if err != nil {
			return false
		}
		remainingLiquidity, err = s.v2Pair.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.pair, s.from))
		if err != nil {
			return false
		}
		nonceAfter, err = s.v2Pair.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.pair, s.from))
		if err != nil {
			return false
		}
		return new(big.Int).Sub(afterA, beforeA).Cmp(predicted.AmountA) == 0 &&
			new(big.Int).Sub(afterB, beforeB).Cmp(predicted.AmountB) == 0 &&
			remainingLiquidity.Sign() == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "balances not visible after removeLiquidityWithPermit")
	s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(1)).Cmp(nonceAfter), "permit nonce should have advanced by exactly 1")
	s.T().Logf("Test15RemoveLiquidityWithPermit: balances after: token0=%s (%s -> %s) token1=%s (%s -> %s), nonce %s -> %s, remaining LP balance=%s",
		afterA, beforeA, afterA, afterB, beforeB, afterB, nonce, nonceAfter, remainingLiquidity)
}

func (s *RouterLifeCycleSuite) Test16RemoveLiquidityETHWithPermit() {
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(s.token0, s.router, s.liquidityAmount))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, approveTx.MaxFee())

	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")
	var allowance *big.Int
	s.Require().Eventually(func() bool {
		allowance, err = s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.token0, s.from, s.router))
		return err == nil && s.liquidityAmount.Cmp(allowance) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")

	addDeadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())
	addTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	addTx, err := s.v2Router.AddLiquidityETH(s.ctx, bind.NewTransactOptions(s.signer, addTmpl), NewAddLiquidityETHRequest(s.router, s.token0, s.liquidityAmount, big.NewInt(0), big.NewInt(0), s.from, addDeadline, s.nativeValue))
	s.Require().NoError(err)
	addHash, err := addTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, addTx.MaxFee())
	s.T().Logf("Test16RemoveLiquidityETHWithPermit: re-added liquidity to pairETH=%s, broadcast tx %s", s.pairETH, addHash)

	addReceipt, err := tx.WaitForReceipt(s.ctx, s.client, addHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(addReceipt.Status, "addLiquidityETH transaction reverted")
	s.T().Logf("Test16RemoveLiquidityETHWithPermit: re-add liquidity confirmed in block %d", addReceipt.BlockNumber)

	var liquidity *big.Int
	s.Require().Eventually(func() bool {
		liquidity, err = s.v2Pair.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.pairETH, s.from))
		return err == nil && liquidity.Sign() > 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "LP balance not visible after re-adding liquidity")
	s.T().Logf("Test16RemoveLiquidityETHWithPermit: pairETH=%s LP balance=%s", s.pairETH, liquidity)

	nonce, err := s.v2Pair.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.pairETH, s.from))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())

	domain := eip712.NewDomain("Uniswap V2", erc2612.DefaultVersion, s.chainID, s.pairETH, nil)
	permit := erc2612.NewPermit(s.from, s.router, liquidity, nonce, deadline)
	sig, err := permit.Sign(domain, s.signer)
	s.Require().NoError(err)
	s.T().Logf("Test16RemoveLiquidityETHWithPermit: signed permit nonce=%s deadline=%s (no Approve transaction needed)", nonce, deadline)

	predicted, err := s.v2Router.CallRemoveLiquidityETHWithPermit(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRemoveLiquidityETHWithPermitRequest(s.router, s.token0, liquidity, big.NewInt(0), big.NewInt(0), s.from, deadline, false, sig))
	s.Require().NoError(err)
	s.Require().True(predicted.AmountToken.Sign() > 0)
	s.Require().True(predicted.AmountETH.Sign() > 0)
	s.T().Logf("Test16RemoveLiquidityETHWithPermit: CallRemoveLiquidityETHWithPermit predicted amountToken=%s amountETH=%s", predicted.AmountToken, predicted.AmountETH)

	tokenBefore, err := s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token0, s.from))
	s.Require().NoError(err)

	removeTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.v2Router.RemoveLiquidityETHWithPermit(s.ctx, bind.NewTransactOptions(s.signer, removeTmpl), NewRemoveLiquidityETHWithPermitRequest(s.router, s.token0, liquidity, predicted.AmountToken, predicted.AmountETH, s.from, deadline, false, sig))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.T().Logf("Test16RemoveLiquidityETHWithPermit: broadcast removeLiquidityETHWithPermit tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "removeLiquidityETHWithPermit transaction reverted")
	s.T().Logf("Test16RemoveLiquidityETHWithPermit: removeLiquidityETHWithPermit confirmed in block %d", receipt.BlockNumber)

	burns, err := ExtractBurn(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(burns, 1)
	s.T().Logf("Test16RemoveLiquidityETHWithPermit: Burn sender=%s amount0=%s amount1=%s to=%s", burns[0].Sender, burns[0].Amount0, burns[0].Amount1, burns[0].To)

	withdrawals, err := weth.ExtractWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	wethTransfers, err := weth.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	var unwrapped []*big.Int
	for _, w := range withdrawals {
		unwrapped = append(unwrapped, w.Wad)
	}
	for _, tr := range wethTransfers {
		if tr.Contract.Equal(s.wethAddr) && tr.To.IsZero() {
			unwrapped = append(unwrapped, tr.Value)
		}
	}
	s.Require().Len(unwrapped, 1, "removeLiquidityETHWithPermit should have unwrapped WETH back to native before sending it out")
	s.Require().Zero(predicted.AmountETH.Cmp(unwrapped[0]))
	s.T().Logf("Test16RemoveLiquidityETHWithPermit: unwrapped %s", unwrapped[0])

	var tokenAfter, nonceAfter, remainingLiquidity *big.Int
	s.Require().Eventually(func() bool {
		tokenAfter, err = s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token0, s.from))
		if err != nil {
			return false
		}
		remainingLiquidity, err = s.v2Pair.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.pairETH, s.from))
		if err != nil {
			return false
		}
		nonceAfter, err = s.v2Pair.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.pairETH, s.from))
		if err != nil {
			return false
		}
		return new(big.Int).Sub(tokenAfter, tokenBefore).Cmp(predicted.AmountToken) == 0 && remainingLiquidity.Sign() == 0 &&
			new(big.Int).Add(nonce, big.NewInt(1)).Cmp(nonceAfter) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "balances not visible after removeLiquidityETHWithPermit")
	s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(1)).Cmp(nonceAfter), "permit nonce should have advanced by exactly 1")
	s.T().Logf("Test16RemoveLiquidityETHWithPermit: token0 %s -> %s, nonce %s -> %s, remaining LP balance=%s", tokenBefore, tokenAfter, nonce, nonceAfter, remainingLiquidity)
}

func (s *RouterLifeCycleSuite) Test17SwapExactTokensForTokensSupportingFeeOnTransferTokens() {
	path := []types.Address{*s.token0, *s.token1}
	deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())

	pairToken0, err := s.v2Pair.Token0(s.ctx, nil, NewToken0Request(s.pair))
	s.Require().NoError(err)
	currentReserves, err := s.v2Pair.GetReserves(s.ctx, nil, NewGetReservesRequest(s.pair))
	s.Require().NoError(err)
	reserve0, reserve1 := currentReserves.Reserve0, currentReserves.Reserve1
	if !pairToken0.Equal(s.token0) {
		reserve0, reserve1 = currentReserves.Reserve1, currentReserves.Reserve0
	}

	amount0Desired, amount1Desired := s.liquidityAmount, s.liquidityAmount
	if reserve0.Sign() > 0 && reserve1.Sign() > 0 {
		amount1Desired = new(big.Int).Div(new(big.Int).Mul(amount0Desired, reserve1), reserve0)
	}
	s.T().Logf("Test17SwapExactTokensForTokensSupportingFeeOnTransferTokens: re-adding liquidity matching reserve0=%s reserve1=%s -> amount0Desired=%s amount1Desired=%s", reserve0, reserve1, amount0Desired, amount1Desired)

	for i, token := range []*types.Address{s.token0, s.token1} {
		amountDesired := amount0Desired
		if i == 1 {
			amountDesired = amount1Desired
		}

		tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
			WithBaseFeeMultiplier(s.PriceBuffer).
			WithGasLimitBuffer(s.LimitBuffer)
		approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(token, s.router, amountDesired))
		s.Require().NoError(err)
		approveHash, err := approveTx.Hash()
		s.Require().NoError(err)
		s.totalFee.Add(s.totalFee, approveTx.MaxFee())

		approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(approveReceipt.Status, "approve transaction reverted")
		var allowance *big.Int
		s.Require().Eventually(func() bool {
			allowance, err = s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(token, s.from, s.router))
			return err == nil && amountDesired.Cmp(allowance) == 0
		}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")
	}

	addTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	addTx, err := s.v2Router.AddLiquidity(s.ctx, bind.NewTransactOptions(s.signer, addTmpl), NewAddLiquidityRequest(s.router, s.token0, s.token1, amount0Desired, amount1Desired, big.NewInt(0), big.NewInt(0), s.from, deadline))
	s.Require().NoError(err)
	addHash, err := addTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, addTx.MaxFee())
	s.T().Logf("Test17SwapExactTokensForTokensSupportingFeeOnTransferTokens: re-added liquidity, broadcast tx %s", addHash)

	addReceipt, err := tx.WaitForReceipt(s.ctx, s.client, addHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(addReceipt.Status, "addLiquidity transaction reverted")
	s.T().Logf("Test17SwapExactTokensForTokensSupportingFeeOnTransferTokens: re-add liquidity confirmed in block %d", addReceipt.BlockNumber)

	wantToken0Reserve := new(big.Int).Add(reserve0, amount0Desired)
	s.Require().Eventually(func() bool {
		newReserves, err := s.v2Pair.GetReserves(s.ctx, nil, NewGetReservesRequest(s.pair))
		if err != nil {
			return false
		}
		newToken0Reserve := newReserves.Reserve0
		if !pairToken0.Equal(s.token0) {
			newToken0Reserve = newReserves.Reserve1
		}
		return newToken0Reserve.Cmp(wantToken0Reserve) >= 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "reserves not visible after re-adding liquidity")

	amountsOut, err := s.v2Router.GetAmountsOut(s.ctx, nil, NewGetAmountsOutRequest(s.router, s.swapAmount, path))
	s.Require().NoError(err)
	s.Require().Len(amountsOut, 2)
	s.T().Logf("Test17SwapExactTokensForTokensSupportingFeeOnTransferTokens: GetAmountsOut predicted amounts=%v", amountsOut)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)
	tmpl.WithBaseFeeMultiplier(s.PriceBuffer)
	tmpl.WithGasLimitBuffer(s.LimitBuffer)
	approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(s.token0, s.router, s.swapAmount))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, approveTx.MaxFee())

	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")
	var allowance *big.Int
	s.Require().Eventually(func() bool {
		allowance, err = s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.token0, s.from, s.router))
		return err == nil && s.swapAmount.Cmp(allowance) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")

	beforeOut, err := s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token1, s.from))
	s.Require().NoError(err)

	swapTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.v2Router.SwapExactTokensForTokensSupportingFeeOnTransferTokens(s.ctx, bind.NewTransactOptions(s.signer, swapTmpl), NewSwapExactTokensForTokensSupportingFeeOnTransferTokensRequest(s.router, s.swapAmount, amountsOut[1], path, s.from, deadline))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.T().Logf("Test17SwapExactTokensForTokensSupportingFeeOnTransferTokens: broadcast tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "swapExactTokensForTokensSupportingFeeOnTransferTokens transaction reverted")
	s.T().Logf("Test17SwapExactTokensForTokensSupportingFeeOnTransferTokens: confirmed in block %d", receipt.BlockNumber)

	swaps, err := ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().Zero(amountsOut[1].Cmp(swaps[0].Amount1Out))
	s.T().Logf("Test17SwapExactTokensForTokensSupportingFeeOnTransferTokens: Swap sender=%s to=%s amount0In=%s amount1In=%s amount0Out=%s amount1Out=%s",
		swaps[0].Sender, swaps[0].To, swaps[0].Amount0In, swaps[0].Amount1In, swaps[0].Amount0Out, swaps[0].Amount1Out)

	var afterOut *big.Int
	s.Require().Eventually(func() bool {
		afterOut, err = s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token1, s.from))
		return err == nil && new(big.Int).Sub(afterOut, beforeOut).Cmp(amountsOut[1]) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "token1 balance not visible after swap")
	s.T().Logf("Test17SwapExactTokensForTokensSupportingFeeOnTransferTokens: token1 balance %s -> %s", beforeOut, afterOut)
}

func (s *RouterLifeCycleSuite) Test18SwapExactETHForTokensSupportingFeeOnTransferTokens() {
	path := []types.Address{*s.wethAddr, *s.token0}
	deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())

	pairToken0, err := s.v2Pair.Token0(s.ctx, nil, NewToken0Request(s.pairETH))
	s.Require().NoError(err)
	currentReserves, err := s.v2Pair.GetReserves(s.ctx, nil, NewGetReservesRequest(s.pairETH))
	s.Require().NoError(err)
	tokenReserve, wethReserve := currentReserves.Reserve0, currentReserves.Reserve1
	if !pairToken0.Equal(s.token0) {
		tokenReserve, wethReserve = currentReserves.Reserve1, currentReserves.Reserve0
	}

	tokenDesired := s.liquidityAmount
	if tokenReserve.Sign() > 0 && wethReserve.Sign() > 0 {
		tokenDesired = new(big.Int).Div(new(big.Int).Mul(s.nativeValue, tokenReserve), wethReserve)
	}
	s.T().Logf("Test18SwapExactETHForTokensSupportingFeeOnTransferTokens: re-adding liquidity matching tokenReserve=%s wethReserve=%s -> tokenDesired=%s nativeValue=%s", tokenReserve, wethReserve, tokenDesired, s.nativeValue)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(s.token0, s.router, tokenDesired))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, approveTx.MaxFee())

	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")
	var allowance *big.Int
	s.Require().Eventually(func() bool {
		allowance, err = s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.token0, s.from, s.router))
		return err == nil && tokenDesired.Cmp(allowance) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")

	addDeadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())
	addTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	addTx, err := s.v2Router.AddLiquidityETH(s.ctx, bind.NewTransactOptions(s.signer, addTmpl), NewAddLiquidityETHRequest(s.router, s.token0, tokenDesired, big.NewInt(0), big.NewInt(0), s.from, addDeadline, s.nativeValue))
	s.Require().NoError(err)
	addHash, err := addTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, addTx.MaxFee())
	s.T().Logf("Test18SwapExactETHForTokensSupportingFeeOnTransferTokens: re-added liquidity to pairETH, broadcast tx %s", addHash)

	addReceipt, err := tx.WaitForReceipt(s.ctx, s.client, addHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(addReceipt.Status, "addLiquidityETH transaction reverted")
	s.T().Logf("Test18SwapExactETHForTokensSupportingFeeOnTransferTokens: re-add liquidity confirmed in block %d", addReceipt.BlockNumber)

	addMints, err := ExtractMint(addReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(addMints, 1)
	addedWeth := addMints[0].Amount1
	if pairToken0.Equal(s.wethAddr) {
		addedWeth = addMints[0].Amount0
	}
	s.Require().LessOrEqual(addedWeth.Cmp(s.nativeValue), 0, "addLiquidityETH added %s WETH, more than the %s sent", addedWeth, s.nativeValue)
	wantWethReserve := new(big.Int).Add(wethReserve, addedWeth)
	var reserves *Reserves
	s.Require().Eventually(func() bool {
		reserves, err = s.v2Pair.GetReserves(s.ctx, nil, NewGetReservesRequest(s.pairETH))
		if err != nil {
			return false
		}
		newWethReserve := reserves.Reserve1
		if pairToken0.Equal(s.wethAddr) {
			newWethReserve = reserves.Reserve0
		}
		return newWethReserve.Cmp(wantWethReserve) >= 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "reserves not visible after addLiquidityETH")

	newWethReserve := reserves.Reserve1
	if pairToken0.Equal(s.wethAddr) {
		newWethReserve = reserves.Reserve0
	}
	amountIn := new(big.Int).Div(newWethReserve, big.NewInt(20))
	s.T().Logf("Test18SwapExactETHForTokensSupportingFeeOnTransferTokens: pairETH reserves reserve0=%s reserve1=%s, amountIn=%s", reserves.Reserve0, reserves.Reserve1, amountIn)

	amountsOut, err := s.v2Router.GetAmountsOut(s.ctx, nil, NewGetAmountsOutRequest(s.router, amountIn, path))
	s.Require().NoError(err)
	s.Require().Len(amountsOut, 2)
	s.T().Logf("Test18SwapExactETHForTokensSupportingFeeOnTransferTokens: GetAmountsOut predicted amounts=%v", amountsOut)

	before, err := s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token0, s.from))
	s.Require().NoError(err)

	swapTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.v2Router.SwapExactETHForTokensSupportingFeeOnTransferTokens(s.ctx, bind.NewTransactOptions(s.signer, swapTmpl), NewSwapExactETHForTokensSupportingFeeOnTransferTokensRequest(s.router, amountsOut[1], path, s.from, deadline, amountIn))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.T().Logf("Test18SwapExactETHForTokensSupportingFeeOnTransferTokens: broadcast tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "swapExactETHForTokensSupportingFeeOnTransferTokens transaction reverted")
	s.T().Logf("Test18SwapExactETHForTokensSupportingFeeOnTransferTokens: confirmed in block %d", receipt.BlockNumber)

	deposits, err := weth.ExtractDeposits(receipt.Logs)
	s.Require().NoError(err)
	wethTransfers, err := weth.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	var wrapped []*big.Int
	for _, d := range deposits {
		wrapped = append(wrapped, d.Wad)
	}
	for _, tr := range wethTransfers {
		if tr.Contract.Equal(s.wethAddr) && tr.From.IsZero() {
			wrapped = append(wrapped, tr.Value)
		}
	}
	s.Require().Len(wrapped, 1, "swapExactETHForTokensSupportingFeeOnTransferTokens should have wrapped the attached native value into WETH before swapping")
	s.Require().Zero(amountIn.Cmp(wrapped[0]))

	swaps, err := ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().True(swaps[0].Contract.Equal(s.pairETH))
	s.T().Logf("Test18SwapExactETHForTokensSupportingFeeOnTransferTokens: Swap sender=%s to=%s amount0In=%s amount1In=%s amount0Out=%s amount1Out=%s",
		swaps[0].Sender, swaps[0].To, swaps[0].Amount0In, swaps[0].Amount1In, swaps[0].Amount0Out, swaps[0].Amount1Out)

	var after *big.Int
	s.Require().Eventually(func() bool {
		after, err = s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token0, s.from))
		return err == nil && new(big.Int).Sub(after, before).Cmp(amountsOut[1]) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "token0 balance not visible after swap")
	s.T().Logf("Test18SwapExactETHForTokensSupportingFeeOnTransferTokens: token0 balance %s -> %s", before, after)
}

func (s *RouterLifeCycleSuite) Test19SwapExactTokensForETHSupportingFeeOnTransferTokens() {
	path := []types.Address{*s.token0, *s.wethAddr}
	deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())

	pairToken0, err := s.v2Pair.Token0(s.ctx, nil, NewToken0Request(s.pairETH))
	s.Require().NoError(err)
	reserves, err := s.v2Pair.GetReserves(s.ctx, nil, NewGetReservesRequest(s.pairETH))
	s.Require().NoError(err)
	tokenReserve := reserves.Reserve1
	if pairToken0.Equal(s.token0) {
		tokenReserve = reserves.Reserve0
	}

	amountIn := new(big.Int).Div(tokenReserve, big.NewInt(20))
	s.T().Logf("Test19SwapExactTokensForETHSupportingFeeOnTransferTokens: pairETH reserves reserve0=%s reserve1=%s, amountIn=%s", reserves.Reserve0, reserves.Reserve1, amountIn)

	amountsOut, err := s.v2Router.GetAmountsOut(s.ctx, nil, NewGetAmountsOutRequest(s.router, amountIn, path))
	s.Require().NoError(err)
	s.Require().Len(amountsOut, 2)
	s.T().Logf("Test19SwapExactTokensForETHSupportingFeeOnTransferTokens: GetAmountsOut predicted amounts=%v", amountsOut)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(s.token0, s.router, amountIn))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, approveTx.MaxFee())

	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")
	var allowance *big.Int
	s.Require().Eventually(func() bool {
		allowance, err = s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.token0, s.from, s.router))
		return err == nil && amountIn.Cmp(allowance) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")

	var nativeBeforeHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.from.String(), rpc.BlockTagLatest, &nativeBeforeHex)))
	nativeBefore, err := encoding.Hex.DecodeBig(nativeBeforeHex)
	s.Require().NoError(err)

	swapTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.v2Router.SwapExactTokensForETHSupportingFeeOnTransferTokens(s.ctx, bind.NewTransactOptions(s.signer, swapTmpl), NewSwapExactTokensForETHSupportingFeeOnTransferTokensRequest(s.router, amountIn, amountsOut[1], path, s.from, deadline))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.T().Logf("Test19SwapExactTokensForETHSupportingFeeOnTransferTokens: broadcast tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "swapExactTokensForETHSupportingFeeOnTransferTokens transaction reverted")
	s.T().Logf("Test19SwapExactTokensForETHSupportingFeeOnTransferTokens: confirmed in block %d", receipt.BlockNumber)

	swaps, err := ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().True(swaps[0].Contract.Equal(s.pairETH))
	s.T().Logf("Test19SwapExactTokensForETHSupportingFeeOnTransferTokens: Swap sender=%s to=%s amount0In=%s amount1In=%s amount0Out=%s amount1Out=%s",
		swaps[0].Sender, swaps[0].To, swaps[0].Amount0In, swaps[0].Amount1In, swaps[0].Amount0Out, swaps[0].Amount1Out)

	withdrawals, err := weth.ExtractWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	wethTransfers, err := weth.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	var unwrapped []*big.Int
	for _, w := range withdrawals {
		unwrapped = append(unwrapped, w.Wad)
	}
	for _, tr := range wethTransfers {
		if tr.Contract.Equal(s.wethAddr) && tr.To.IsZero() {
			unwrapped = append(unwrapped, tr.Value)
		}
	}
	s.Require().Len(unwrapped, 1, "swapExactTokensForETHSupportingFeeOnTransferTokens should have unwrapped WETH back to native before sending it out")
	s.Require().Zero(amountsOut[1].Cmp(unwrapped[0]))
	s.T().Logf("Test19SwapExactTokensForETHSupportingFeeOnTransferTokens: unwrapped %s", unwrapped[0])

	var nativeAfterHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.from.String(), rpc.BlockTagLatest, &nativeAfterHex)))
	nativeAfter, err := encoding.Hex.DecodeBig(nativeAfterHex)
	s.Require().NoError(err)
	s.T().Logf("Test19SwapExactTokensForETHSupportingFeeOnTransferTokens: native balance %s -> %s (gas spent reduces the raw delta)", nativeBefore, nativeAfter)
}

func (s *RouterLifeCycleSuite) Test20RemoveLiquidityETHSupportingFeeOnTransferTokens() {
	liquidity, err := s.v2Pair.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.pairETH, s.from))
	s.Require().NoError(err)
	s.Require().True(liquidity.Sign() > 0, "no LP balance left to remove")
	s.T().Logf("Test20RemoveLiquidityETHSupportingFeeOnTransferTokens: pairETH=%s LP balance=%s", s.pairETH, liquidity)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(s.pairETH, s.router, liquidity))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, approveTx.MaxFee())

	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")
	var allowance *big.Int
	s.Require().Eventually(func() bool {
		allowance, err = s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.pairETH, s.from, s.router))
		return err == nil && liquidity.Cmp(allowance) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")

	deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())

	predictedAmountETH, err := s.v2Router.CallRemoveLiquidityETHSupportingFeeOnTransferTokens(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRemoveLiquidityETHSupportingFeeOnTransferTokensRequest(s.router, s.token0, liquidity, big.NewInt(0), big.NewInt(0), s.from, deadline))
	s.Require().NoError(err)
	s.Require().True(predictedAmountETH.Sign() > 0)
	s.T().Logf("Test20RemoveLiquidityETHSupportingFeeOnTransferTokens: CallRemoveLiquidityETHSupportingFeeOnTransferTokens predicted amountETH=%s", predictedAmountETH)

	tokenBefore, err := s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token0, s.from))
	s.Require().NoError(err)

	removeTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.v2Router.RemoveLiquidityETHSupportingFeeOnTransferTokens(s.ctx, bind.NewTransactOptions(s.signer, removeTmpl), NewRemoveLiquidityETHSupportingFeeOnTransferTokensRequest(s.router, s.token0, liquidity, big.NewInt(0), predictedAmountETH, s.from, deadline))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.T().Logf("Test20RemoveLiquidityETHSupportingFeeOnTransferTokens: broadcast tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "removeLiquidityETHSupportingFeeOnTransferTokens transaction reverted")
	s.T().Logf("Test20RemoveLiquidityETHSupportingFeeOnTransferTokens: confirmed in block %d", receipt.BlockNumber)

	burns, err := ExtractBurn(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(burns, 1)
	s.T().Logf("Test20RemoveLiquidityETHSupportingFeeOnTransferTokens: Burn sender=%s amount0=%s amount1=%s to=%s", burns[0].Sender, burns[0].Amount0, burns[0].Amount1, burns[0].To)

	withdrawals, err := weth.ExtractWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	wethTransfers, err := weth.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	var unwrapped []*big.Int
	for _, w := range withdrawals {
		unwrapped = append(unwrapped, w.Wad)
	}
	for _, tr := range wethTransfers {
		if tr.Contract.Equal(s.wethAddr) && tr.To.IsZero() {
			unwrapped = append(unwrapped, tr.Value)
		}
	}
	s.Require().Len(unwrapped, 1, "removeLiquidityETHSupportingFeeOnTransferTokens should have unwrapped WETH back to native before sending it out")
	s.Require().Zero(predictedAmountETH.Cmp(unwrapped[0]))
	s.T().Logf("Test20RemoveLiquidityETHSupportingFeeOnTransferTokens: unwrapped %s", unwrapped[0])

	var tokenAfter, remainingLiquidity *big.Int
	s.Require().Eventually(func() bool {
		tokenAfter, err = s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token0, s.from))
		if err != nil {
			return false
		}
		remainingLiquidity, err = s.v2Pair.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.pairETH, s.from))
		if err != nil {
			return false
		}
		return tokenAfter.Cmp(tokenBefore) > 0 && remainingLiquidity.Sign() == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "balances not visible after removeLiquidityETHSupportingFeeOnTransferTokens")
	s.T().Logf("Test20RemoveLiquidityETHSupportingFeeOnTransferTokens: token0 %s -> %s, remaining LP balance=%s", tokenBefore, tokenAfter, remainingLiquidity)
}

func (s *RouterLifeCycleSuite) Test21RemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens() {
	pairToken0, err := s.v2Pair.Token0(s.ctx, nil, NewToken0Request(s.pairETH))
	s.Require().NoError(err)
	currentReserves, err := s.v2Pair.GetReserves(s.ctx, nil, NewGetReservesRequest(s.pairETH))
	s.Require().NoError(err)
	tokenReserve, wethReserve := currentReserves.Reserve0, currentReserves.Reserve1
	if !pairToken0.Equal(s.token0) {
		tokenReserve, wethReserve = currentReserves.Reserve1, currentReserves.Reserve0
	}

	tokenDesired := s.liquidityAmount
	if tokenReserve.Sign() > 0 && wethReserve.Sign() > 0 {
		tokenDesired = new(big.Int).Div(new(big.Int).Mul(s.nativeValue, tokenReserve), wethReserve)
	}
	s.T().Logf("Test21RemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens: re-adding liquidity matching tokenReserve=%s wethReserve=%s -> tokenDesired=%s nativeValue=%s", tokenReserve, wethReserve, tokenDesired, s.nativeValue)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(s.token0, s.router, tokenDesired))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, approveTx.MaxFee())

	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")
	var tokenAllowance *big.Int
	s.Require().Eventually(func() bool {
		tokenAllowance, err = s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.token0, s.from, s.router))
		return err == nil && tokenDesired.Cmp(tokenAllowance) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")

	addDeadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())
	addTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	addTx, err := s.v2Router.AddLiquidityETH(s.ctx, bind.NewTransactOptions(s.signer, addTmpl), NewAddLiquidityETHRequest(s.router, s.token0, tokenDesired, big.NewInt(0), big.NewInt(0), s.from, addDeadline, s.nativeValue))
	s.Require().NoError(err)
	addHash, err := addTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, addTx.MaxFee())
	s.T().Logf("Test21RemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens: re-added liquidity to pairETH, broadcast tx %s", addHash)

	addReceipt, err := tx.WaitForReceipt(s.ctx, s.client, addHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(addReceipt.Status, "addLiquidityETH transaction reverted")
	s.T().Logf("Test21RemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens: re-add liquidity confirmed in block %d", addReceipt.BlockNumber)

	var liquidity *big.Int
	s.Require().Eventually(func() bool {
		liquidity, err = s.v2Pair.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.pairETH, s.from))
		return err == nil && liquidity.Sign() > 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "LP balance not visible after re-adding liquidity")
	s.T().Logf("Test21RemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens: pairETH=%s LP balance=%s", s.pairETH, liquidity)

	nonce, err := s.v2Pair.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.pairETH, s.from))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())

	domain := eip712.NewDomain("Uniswap V2", erc2612.DefaultVersion, s.chainID, s.pairETH, nil)
	permit := erc2612.NewPermit(s.from, s.router, liquidity, nonce, deadline)
	sig, err := permit.Sign(domain, s.signer)
	s.Require().NoError(err)
	s.T().Logf("Test21RemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens: signed permit nonce=%s deadline=%s (no Approve transaction needed)", nonce, deadline)

	predictedAmountETH, err := s.v2Router.CallRemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRemoveLiquidityETHWithPermitSupportingFeeOnTransferTokensRequest(s.router, s.token0, liquidity, big.NewInt(0), big.NewInt(0), s.from, deadline, false, sig))
	s.Require().NoError(err)
	s.Require().True(predictedAmountETH.Sign() > 0)
	s.T().Logf("Test21RemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens: CallRemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens predicted amountETH=%s", predictedAmountETH)

	tokenBefore, err := s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token0, s.from))
	s.Require().NoError(err)

	removeTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.v2Router.RemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens(s.ctx, bind.NewTransactOptions(s.signer, removeTmpl), NewRemoveLiquidityETHWithPermitSupportingFeeOnTransferTokensRequest(s.router, s.token0, liquidity, big.NewInt(0), predictedAmountETH, s.from, deadline, false, sig))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.T().Logf("Test21RemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens: broadcast tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "removeLiquidityETHWithPermitSupportingFeeOnTransferTokens transaction reverted")
	s.T().Logf("Test21RemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens: confirmed in block %d", receipt.BlockNumber)

	burns, err := ExtractBurn(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(burns, 1)
	s.T().Logf("Test21RemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens: Burn sender=%s amount0=%s amount1=%s to=%s", burns[0].Sender, burns[0].Amount0, burns[0].Amount1, burns[0].To)

	withdrawals, err := weth.ExtractWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	wethTransfers, err := weth.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	var unwrapped []*big.Int
	for _, w := range withdrawals {
		unwrapped = append(unwrapped, w.Wad)
	}
	for _, tr := range wethTransfers {
		if tr.Contract.Equal(s.wethAddr) && tr.To.IsZero() {
			unwrapped = append(unwrapped, tr.Value)
		}
	}
	s.Require().Len(unwrapped, 1, "removeLiquidityETHWithPermitSupportingFeeOnTransferTokens should have unwrapped WETH back to native before sending it out")
	s.Require().Zero(predictedAmountETH.Cmp(unwrapped[0]))
	s.T().Logf("Test21RemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens: unwrapped %s", unwrapped[0])

	var tokenAfter, nonceAfter, remainingLiquidity *big.Int
	s.Require().Eventually(func() bool {
		tokenAfter, err = s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token0, s.from))
		if err != nil {
			return false
		}
		remainingLiquidity, err = s.v2Pair.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.pairETH, s.from))
		if err != nil {
			return false
		}
		nonceAfter, err = s.v2Pair.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.pairETH, s.from))
		if err != nil {
			return false
		}
		return tokenAfter.Cmp(tokenBefore) > 0 && remainingLiquidity.Sign() == 0 &&
			new(big.Int).Add(nonce, big.NewInt(1)).Cmp(nonceAfter) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "balances not visible after removeLiquidityETHWithPermitSupportingFeeOnTransferTokens")
	s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(1)).Cmp(nonceAfter), "permit nonce should have advanced by exactly 1")
	s.T().Logf("Test21RemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens: token0 %s -> %s, nonce %s -> %s, remaining LP balance=%s", tokenBefore, tokenAfter, nonce, nonceAfter, remainingLiquidity)
}

func (s *RouterLifeCycleSuite) Test22QuoteInsufficientAmount() {
	_, err := s.v2Router.Quote(s.ctx, nil, NewQuoteRequest(s.router, big.NewInt(0), big.NewInt(1000), big.NewInt(1000)))
	s.Require().Error(err)
	s.Require().ErrorIs(err, ErrInsufficientAmount)
	s.T().Logf("Test22QuoteInsufficientAmount: amountA=0 rejected as expected: %v", err)
}

func (s *RouterLifeCycleSuite) Test23QuoteInsufficientLiquidity() {
	_, err := s.v2Router.Quote(s.ctx, nil, NewQuoteRequest(s.router, big.NewInt(1000), big.NewInt(0), big.NewInt(1000)))
	s.Require().Error(err)
	s.Require().ErrorIs(err, ErrInsufficientLiquidity)
	s.T().Logf("Test23QuoteInsufficientLiquidity: reserveA=0 rejected as expected: %v", err)
}

func (s *RouterLifeCycleSuite) Test24AddLiquidityIdenticalAddresses() {
	deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	revertTx, err := s.v2Router.AddLiquidity(s.ctx, bind.NewTransactOptions(s.signer, tmpl), NewAddLiquidityRequest(s.router, s.token0, s.token0, big.NewInt(1000), big.NewInt(1000), big.NewInt(0), big.NewInt(0), s.from, deadline))
	s.Require().ErrorIs(err, ErrIdenticalAddresses)
	s.Require().Nil(revertTx)
	s.T().Logf("Test24AddLiquidityIdenticalAddresses: tokenA==tokenB==%s rejected as expected: %v", s.token0, err)
}

func (s *RouterLifeCycleSuite) Test25SwapInsufficientOutputAmount() {
	path := []types.Address{*s.token0, *s.token1}
	deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(s.token0, s.router, s.swapAmount))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, approveTx.MaxFee())

	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")
	var allowance *big.Int
	s.Require().Eventually(func() bool {
		allowance, err = s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.token0, s.from, s.router))
		return err == nil && s.swapAmount.Cmp(allowance) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")

	absurdMin := new(big.Int).Exp(big.NewInt(10), big.NewInt(30), nil)

	swapTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	revertTx, err := s.v2Router.SwapExactTokensForTokens(s.ctx, bind.NewTransactOptions(s.signer, swapTmpl), NewSwapExactTokensForTokensRequest(s.router, s.swapAmount, absurdMin, path, s.from, deadline))
	s.Require().ErrorIs(err, ErrInsufficientOutputAmount)
	s.Require().Nil(revertTx)
	s.T().Logf("Test25SwapInsufficientOutputAmount: amountOutMin=%s rejected as expected: %v", absurdMin, err)
}

func (s *RouterLifeCycleSuite) Test26SwapExcessiveInputAmount() {
	path := []types.Address{*s.token0, *s.token1}
	deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())

	amountsIn, err := s.v2Router.GetAmountsIn(s.ctx, nil, NewGetAmountsInRequest(s.router, s.swapAmount, path))
	s.Require().NoError(err)
	s.Require().Len(amountsIn, 2)
	tooLowMax := new(big.Int).Div(amountsIn[0], big.NewInt(2))
	s.T().Logf("Test26SwapExcessiveInputAmount: needed=%s amountInMax(too low)=%s", amountsIn[0], tooLowMax)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	revertTx, err := s.v2Router.SwapTokensForExactTokens(s.ctx, bind.NewTransactOptions(s.signer, tmpl), NewSwapTokensForExactTokensRequest(s.router, s.swapAmount, tooLowMax, path, s.from, deadline))
	s.Require().ErrorIs(err, ErrExcessiveInputAmount)
	s.Require().Nil(revertTx)
	s.T().Logf("Test26SwapExcessiveInputAmount: rejected as expected: %v", err)
}

func (s *RouterLifeCycleSuite) Test27AddLiquidityInsufficientBAmount() {
	deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())

	amountADesired := big.NewInt(1000)
	amountBDesired := new(big.Int).Exp(big.NewInt(10), big.NewInt(30), nil)
	absurdBMin := new(big.Int).Exp(big.NewInt(10), big.NewInt(29), nil)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	revertTx, err := s.v2Router.AddLiquidity(s.ctx, bind.NewTransactOptions(s.signer, tmpl), NewAddLiquidityRequest(s.router, s.token0, s.token1, amountADesired, amountBDesired, big.NewInt(0), absurdBMin, s.from, deadline))
	s.Require().ErrorIs(err, ErrInsufficientBAmount)
	s.Require().Nil(revertTx)
	s.T().Logf("Test27AddLiquidityInsufficientBAmount: amountBMin=%s rejected as expected: %v", absurdBMin, err)
}

func (s *RouterLifeCycleSuite) Test28AddLiquidityInsufficientAAmount() {
	deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())
	amountADesired := new(big.Int).Exp(big.NewInt(10), big.NewInt(30), nil)
	amountBDesired := big.NewInt(1000)
	absurdAMin := new(big.Int).Exp(big.NewInt(10), big.NewInt(29), nil)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	revertTx, err := s.v2Router.AddLiquidity(s.ctx, bind.NewTransactOptions(s.signer, tmpl), NewAddLiquidityRequest(s.router, s.token0, s.token1, amountADesired, amountBDesired, absurdAMin, big.NewInt(0), s.from, deadline))
	s.Require().ErrorIs(err, ErrInsufficientAAmount)
	s.Require().Nil(revertTx)
	s.T().Logf("Test28AddLiquidityInsufficientAAmount: amountAMin=%s rejected as expected: %v", absurdAMin, err)
}

func (s *RouterLifeCycleSuite) Test29MultihopSwap() {
	deadline := big.NewInt(time.Now().Add(time.Duration(s.DeadlineSeconds) * time.Second).Unix())
	for _, token := range []*types.Address{s.token1, s.token2} {
		tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
			WithBaseFeeMultiplier(s.PriceBuffer).
			WithGasLimitBuffer(s.LimitBuffer)
		approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(token, s.router, s.liquidityAmount))
		s.Require().NoError(err)
		approveHash, err := approveTx.Hash()
		s.Require().NoError(err)
		s.totalFee.Add(s.totalFee, approveTx.MaxFee())

		approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(approveReceipt.Status, "approve transaction reverted")
		var allowance *big.Int
		s.Require().Eventually(func() bool {
			allowance, err = s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(token, s.from, s.router))
			return err == nil && s.liquidityAmount.Cmp(allowance) == 0
		}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")
	}

	addTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	addTx, err := s.v2Router.AddLiquidity(s.ctx, bind.NewTransactOptions(s.signer, addTmpl), NewAddLiquidityRequest(s.router, s.token1, s.token2, s.liquidityAmount, s.liquidityAmount, big.NewInt(0), big.NewInt(0), s.from, deadline))
	s.Require().NoError(err)
	addHash, err := addTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, addTx.MaxFee())
	s.T().Logf("Test29MultihopSwap: created (token1, token2) pair, broadcast tx %s", addHash)

	addReceipt, err := tx.WaitForReceipt(s.ctx, s.client, addHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(addReceipt.Status, "addLiquidity transaction reverted")
	s.T().Logf("Test29MultihopSwap: (token1, token2) addLiquidity confirmed in block %d", addReceipt.BlockNumber)

	created, err := ExtractPairCreated(addReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(created, 1, "addLiquidity should have created the (token1, token2) pair itself, via the factory")
	s.pair12 = created[0].Pair
	s.T().Logf("Test29MultihopSwap: factory created pair %s for (%s, %s)", s.pair12, s.token1, s.token2)

	var pair12Reserves *Reserves
	s.Require().Eventually(func() bool {
		pair12Reserves, err = s.v2Pair.GetReserves(s.ctx, nil, NewGetReservesRequest(s.pair12))
		return err == nil && pair12Reserves.Reserve0.Sign() > 0 && pair12Reserves.Reserve1.Sign() > 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "reserves not visible after addLiquidity")
	s.T().Logf("Test29MultihopSwap: pair12 %s reserves reserve0=%s reserve1=%s", s.pair12, pair12Reserves.Reserve0, pair12Reserves.Reserve1)

	path := []types.Address{*s.token0, *s.token1, *s.token2}

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)
	tmpl.WithBaseFeeMultiplier(s.PriceBuffer)
	tmpl.WithGasLimitBuffer(s.LimitBuffer)
	approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(s.token0, s.router, s.swapAmount))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, approveTx.MaxFee())

	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")
	var swapAllowance *big.Int
	s.Require().Eventually(func() bool {
		swapAllowance, err = s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.token0, s.from, s.router))
		return err == nil && s.swapAmount.Cmp(swapAllowance) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")

	predicted, err := s.v2Router.CallSwapExactTokensForTokens(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewSwapExactTokensForTokensRequest(s.router, s.swapAmount, big.NewInt(0), path, s.from, deadline))
	s.Require().NoError(err)
	s.Require().Len(predicted, 3, "a 2-hop path should produce 3 amounts: in, intermediate, out")
	s.T().Logf("Test29MultihopSwap: CallSwapExactTokensForTokens predicted amounts=%v (path=[%s, %s, %s])", predicted, path[0], path[1], path[2])

	before, err := s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token2, s.from))
	s.Require().NoError(err)

	swapTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(s.PriceBuffer).
		WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.v2Router.SwapExactTokensForTokens(s.ctx, bind.NewTransactOptions(s.signer, swapTmpl), NewSwapExactTokensForTokensRequest(s.router, s.swapAmount, predicted[2], path, s.from, deadline))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.T().Logf("Test29MultihopSwap: broadcast swapExactTokensForTokens tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "swapExactTokensForTokens transaction reverted")
	s.T().Logf("Test29MultihopSwap: swapExactTokensForTokens confirmed in block %d", receipt.BlockNumber)

	swaps, err := ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 2, "a 2-hop path should emit one Swap per pair it crosses")

	var hopOnPair, hopOnPair12 *SwapEvent
	for i := range swaps {
		switch {
		case swaps[i].Contract.Equal(s.pair):
			hopOnPair = &swaps[i]
		case swaps[i].Contract.Equal(s.pair12):
			hopOnPair12 = &swaps[i]
		}
	}
	s.Require().NotNil(hopOnPair, "expected a Swap on (token0, token1) pair %s", s.pair)
	s.Require().NotNil(hopOnPair12, "expected a Swap on (token1, token2) pair %s", s.pair12)
	s.T().Logf("Test29MultihopSwap: hop1 (pair %s) sender=%s to=%s amount0In=%s amount1In=%s amount0Out=%s amount1Out=%s",
		hopOnPair.Contract, hopOnPair.Sender, hopOnPair.To, hopOnPair.Amount0In, hopOnPair.Amount1In, hopOnPair.Amount0Out, hopOnPair.Amount1Out)
	s.T().Logf("Test29MultihopSwap: hop2 (pair12 %s) sender=%s to=%s amount0In=%s amount1In=%s amount0Out=%s amount1Out=%s",
		hopOnPair12.Contract, hopOnPair12.Sender, hopOnPair12.To, hopOnPair12.Amount0In, hopOnPair12.Amount1In, hopOnPair12.Amount0Out, hopOnPair12.Amount1Out)

	hop1Out := hopOnPair.Amount0Out
	if hop1Out.Sign() == 0 {
		hop1Out = hopOnPair.Amount1Out
	}
	s.Require().Zero(predicted[1].Cmp(hop1Out))
	s.Require().True(hopOnPair.To.Equal(s.pair12))

	hop2Out := hopOnPair12.Amount0Out
	if hop2Out.Sign() == 0 {
		hop2Out = hopOnPair12.Amount1Out
	}
	s.Require().Zero(predicted[2].Cmp(hop2Out))
	s.Require().True(hopOnPair12.To.Equal(s.from))

	var after *big.Int
	s.Require().Eventually(func() bool {
		after, err = s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token2, s.from))
		return err == nil && new(big.Int).Sub(after, before).Cmp(predicted[2]) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "token2 balance not visible after swap")
	s.T().Logf("Test29MultihopSwap: token2 balance %s -> %s", before, after)
}
