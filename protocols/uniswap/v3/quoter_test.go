package v3

import (
	"context"
	"fmt"
	"math/big"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type QuoterLifeCycleSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	QuoterHex           string
	RouterHex           string
	NfpmHex             string
	MulticallHex        string
	NicksFactoryHex     string
	NativeSymbol        string
	NativeDecimals      int
	Fee                 *big.Int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	ByteCode            string
	Constructor         *abi.Function
	Salt                *types.Hash
	MintValue           string

	ctx    context.Context
	cancel context.CancelFunc

	client    rpc.Client
	signer    core.Signer
	deployer  *deploy.NicksDeployer
	from      *types.Address
	quoter    *types.Address
	router    *types.Address
	nfpm      *types.Address
	factory   *types.Address
	multicall *types.Address
	nicks     *types.Address
	tokenA    *types.Address
	tokenB    *types.Address
	pool      *types.Address
	chainID   *big.Int
	tokenId   *big.Int
	poolBC    *types.Address
	tokenC    *types.Address

	v3Quoter  *Quoter
	v3Router  *Router
	v3Nfpm    *NFPM
	v3Factory *Factory
	v3Pool    *Pool
	erc20     *erc20.ERC20

	mu        *sync.Mutex
	totalFee  *big.Int
	mintValue *big.Int
}

func TestQuoterLifeCycleSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Uniswap.V3.Quoter == "" || c.Addresses.Protocol.Uniswap.V3.Router == "" || c.Addresses.Protocol.Uniswap.V3.NFPM == "" {
		t.Skip("testenv: no Uniswap V3 quoter/router/NFPM configured for this network")
	}

	suite.Run(t, &QuoterLifeCycleSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		QuoterHex:           c.Addresses.Protocol.Uniswap.V3.Quoter,
		RouterHex:           c.Addresses.Protocol.Uniswap.V3.Router,
		NfpmHex:             c.Addresses.Protocol.Uniswap.V3.NFPM,
		MulticallHex:        c.Addresses.Standard.Multicall,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Fee:                 big.NewInt(FeeMedium),
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		ByteCode:            testenv.ERC20PermitFullByteCodeHex,
		Constructor:         abi.NewFunction("constructor", abi.NewTypes(abi.String, abi.String), nil),
		Salt:                core.Keccak256([]byte("go-evmkit")),
		MintValue:           "1000000000000000000000000",
	})
}

func (s *QuoterLifeCycleSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.deployer = deploy.NewNicksDeployer(s.client)
	s.v3Quoter = NewQuoter(s.client)
	s.v3Router = NewRouter(s.client)
	s.v3Nfpm = NewNFPM(s.client)
	s.v3Factory = NewFactory(s.client)
	s.v3Pool = NewPool(s.client)
	s.erc20 = erc20.New(s.client)

	s.mu = &sync.Mutex{}
	s.totalFee = big.NewInt(0)

	privKey, err := types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.signer = privKey
	s.from = core.PubkeyToAddress(privKey.PublicKey())
	s.T().Logf("SetupSuite: signing as %s", s.from)

	s.quoter, err = types.NewAddressFromHex(s.QuoterHex)
	s.Require().NoError(err)
	s.T().Logf("SetupSuite: target QuoterV2 %s", s.quoter)

	s.router, err = types.NewAddressFromHex(s.RouterHex)
	s.Require().NoError(err)
	s.T().Logf("SetupSuite: target SwapRouter %s (fee tier %s)", s.router, s.Fee)

	s.nfpm, err = types.NewAddressFromHex(s.NfpmHex)
	s.Require().NoError(err)
	s.T().Logf("SetupSuite: target NonfungiblePositionManager %s", s.nfpm)

	s.multicall, err = types.NewAddressFromHex(s.MulticallHex)
	s.Require().NoError(err)

	s.nicks, err = types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)

	mintValue, ok := new(big.Int).SetString(s.MintValue, 10)
	s.Require().True(ok)
	s.mintValue = mintValue

	var chainIDHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHChainID("chainId", &chainIDHex)))
	chainID, err := encoding.Hex.DecodeBig(chainIDHex)
	s.Require().NoError(err)
	s.chainID = chainID
	s.T().Logf("SetupSuite: chainID = %s", s.chainID)

	bytecode, err := encoding.Hex.Decode(s.ByteCode)
	s.Require().NoError(err)

	runtime := fmt.Appendf(nil, "%s-%d", s.Salt, time.Now().UnixNano())

	names := [3]string{"evkit test quoter token A", "evkit test quoter token B", "evkit test quoter token C"}
	symbols := [3]string{"EVKQA", "EVKQB", "EVKQC"}
	tokens := [3]*types.Address{}

	for i := range 3 {
		var salt [32]byte
		copy(salt[:], core.Keccak256(fmt.Appendf(nil, "%s-%d", runtime, i)).Bytes())

		deployment := deploy.NewDeterministicContractDeployment(
			deploy.NewContractDeployment(bytecode, s.Constructor.Inputs(), []any{names[i], symbols[i]}),
			salt,
		)

		predicted, err := s.deployer.DeployAddress(deploy.NewCreate2Request(s.nicks, deployment))
		s.Require().NoError(err)
		s.T().Logf("SetupSuite: deploying token %s %s, predicted address %s", names[i], symbols[i], predicted)

		tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
			WithBaseFeeMultiplier(150).
			WithGasLimitBuffer(300)

		deployTx, err := s.deployer.Deploy(s.ctx, bind.NewTransactOptions(s.signer, tmpl), deploy.NewCreate2Request(s.nicks, deployment))
		s.Require().NoError(err)
		hash, err := deployTx.Hash()
		s.Require().NoError(err)

		s.mu.Lock()
		s.totalFee.Add(s.totalFee, deployTx.MaxFee())
		s.mu.Unlock()
		s.T().Logf("SetupSuite: signed deployment of %s (nonce %d, maxFee %s)", symbols[i], deployTx.AddressNonce(), deployTx.MaxFee())

		s.T().Logf("SetupSuite: broadcast deployment of %s, tx %s", symbols[i], hash)

		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "deploy transaction reverted")
		s.T().Logf("SetupSuite: %s mined in block %d", symbols[i], receipt.BlockNumber)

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

		tokenMintFn := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil)
		calldata, err := tokenMintFn.EncodeCall(s.from, s.mintValue)
		s.Require().NoError(err)

		mintCfg := tx.NewDynamicFeeTxConfigurator(s.from, token, big.NewInt(0), calldata).
			WithBaseFeeMultiplier(150).
			WithGasLimitBuffer(300)
		unsignedMint, err := tx.NewDynamicFeeTxBuilder().Build(s.ctx, mintCfg, s.client)
		s.Require().NoError(err)
		s.Require().NoError(unsignedMint.Sign(s.signer))
		s.mu.Lock()
		s.totalFee.Add(s.totalFee, unsignedMint.MaxFee())
		s.mu.Unlock()
		s.T().Logf("SetupSuite: signed mint of %s to %s (nonce %d, gasLimit %d, maxFee %s)", symbols[i], s.from, unsignedMint.AddressNonce(), unsignedMint.Gas(), unsignedMint.MaxFee())

		mintRaw, err := unsignedMint.EncodeRLP()
		s.Require().NoError(err)
		mintHash, err := tx.Broadcast(s.ctx, s.client, mintRaw)
		s.Require().NoError(err)
		s.T().Logf("SetupSuite: broadcast mint of %s, tx %s", symbols[i], mintHash)

		mintReceipt, err := tx.WaitForReceipt(s.ctx, s.client, mintHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(mintReceipt.Status, "mint transaction reverted")
		s.T().Logf("SetupSuite: minted %s of %s to %s, confirmed in block %d (tx %s)", s.mintValue, token, s.from, mintReceipt.BlockNumber, mintHash)
	}

	sorted := tokens[:]
	slices.SortFunc(sorted, func(a, b *types.Address) int { return a.Big().Cmp(b.Big()) })
	s.tokenA, s.tokenB, s.tokenC = sorted[0], sorted[1], sorted[2]
	s.T().Logf("SetupSuite: sorted token0=%s token1=%s token2=%s", s.tokenA, s.tokenB, s.tokenC)
}

func (s *QuoterLifeCycleSuite) TearDownSuite() {
	if s.tokenA != nil && s.tokenB != nil && s.tokenC != nil {
		balances, err := s.erc20.AddressBalances(s.ctx, nil, erc20.NewAddressBalancesRequest(s.multicall, s.from, []types.Address{*s.tokenA, *s.tokenB, *s.tokenC}, false))
		s.Require().NoError(err)

		tokenBurnFn := abi.NewFunction("burn", abi.NewTypes(abi.Address, abi.Uint256), nil)

		for _, tb := range balances.Tokens {
			if tb.Amount == nil || tb.Amount.Sign() == 0 {
				continue
			}

			s.T().Logf("TearDownSuite: leftover balance of %s is %s, burning it", tb.Token, tb.Amount)

			calldata, err := tokenBurnFn.EncodeCall(s.from, tb.Amount)
			s.Require().NoError(err)

			unsignedBurnCfg := tx.NewDynamicFeeTxConfigurator(s.from, tb.Token, big.NewInt(0), calldata)
			unsignedBurn, err := tx.NewDynamicFeeTxBuilder().Build(s.ctx, unsignedBurnCfg, s.client)
			s.Require().NoError(err)
			s.Require().NoError(unsignedBurn.Sign(s.signer))
			s.mu.Lock()
			s.totalFee.Add(s.totalFee, unsignedBurn.MaxFee())
			s.mu.Unlock()
			s.T().Logf("TearDownSuite: signed burn of %s (nonce %d, maxFee %s)", tb.Token, unsignedBurn.AddressNonce(), unsignedBurn.MaxFee())

			raw, err := unsignedBurn.EncodeRLP()
			s.Require().NoError(err)
			burnHash, err := tx.Broadcast(s.ctx, s.client, raw)
			s.Require().NoError(err)
			s.T().Logf("TearDownSuite: broadcast burn of %s, tx %s", tb.Token, burnHash)

			burnReceipt, err := tx.WaitForReceipt(s.ctx, s.client, burnHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(burnReceipt.Status, "burn transaction reverted")

			s.T().Logf("TearDownSuite: burned %s of %s from %s, confirmed in block %d (tx %s)", tb.Amount, tb.Token, s.from, burnReceipt.BlockNumber, burnHash)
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

		s.T().Logf("QuoterLifeCycleSuite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *QuoterLifeCycleSuite) Test01ReadMethods() {
	factory, err := s.v3Quoter.Factory(s.ctx, nil, NewFactoryRequest(s.quoter))
	s.Require().NoError(err)
	s.Require().False(factory.IsZero())
	s.factory = factory
	s.T().Logf("Test01ReadMethods: Quoter's factory() = %s", factory)

	weth9, err := s.v3Quoter.WETH9(s.ctx, nil, NewWETH9Request(s.quoter))
	s.Require().NoError(err)
	s.Require().False(weth9.IsZero())
	s.T().Logf("Test01ReadMethods: Quoter's WETH9() = %s", weth9)

	routerFactory, err := s.v3Router.Factory(s.ctx, nil, NewFactoryRequest(s.router))
	s.Require().NoError(err)
	s.Require().True(routerFactory.Equal(factory), "Quoter and Router are different periphery contracts, but they must share the same core Factory")
	s.T().Logf("Test01ReadMethods: Router's factory() = %s matches Quoter's", routerFactory)

	routerWETH9, err := s.v3Router.WETH9(s.ctx, nil, NewWETH9Request(s.router))
	s.Require().NoError(err)
	s.Require().True(routerWETH9.Equal(weth9), "Quoter and Router are different periphery contracts, but they must share the same WETH9")
	s.T().Logf("Test01ReadMethods: Router's WETH9() = %s matches Quoter's", routerWETH9)

	nfpmFactory, err := s.v3Nfpm.Factory(s.ctx, nil, NewFactoryRequest(s.nfpm))
	s.Require().NoError(err)
	s.Require().True(nfpmFactory.Equal(factory), "Quoter and NFPM are different periphery contracts, but they must share the same core Factory")
	s.T().Logf("Test01ReadMethods: NFPM's factory() = %s matches Quoter's", nfpmFactory)

	nfpmWETH9, err := s.v3Nfpm.WETH9(s.ctx, nil, NewWETH9Request(s.nfpm))
	s.Require().NoError(err)
	s.Require().True(nfpmWETH9.Equal(weth9), "Quoter and NFPM are different periphery contracts, but they must share the same WETH9")
	s.T().Logf("Test01ReadMethods: NFPM's WETH9() = %s matches Quoter's", nfpmWETH9)
}

func (s *QuoterLifeCycleSuite) Test02CreateAndInitializePoolIfNecessary() {
	sqrtPriceX96 := new(big.Int).Lsh(big.NewInt(1), 96)
	s.T().Logf("Test02CreateAndInitializePoolIfNecessary: token0=%s token1=%s fee=%s sqrtPriceX96=%s", s.tokenA, s.tokenB, s.Fee, sqrtPriceX96)

	predicted, err := s.v3Nfpm.CallCreateAndInitializePoolIfNecessary(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewCreateAndInitializePoolIfNecessaryRequest(s.nfpm, s.tokenA, s.tokenB, s.Fee, sqrtPriceX96))
	s.Require().NoError(err)
	s.Require().False(predicted.IsZero())
	s.T().Logf("Test02CreateAndInitializePoolIfNecessary: CallCreateAndInitializePoolIfNecessary predicted pool=%s", predicted)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(150).
		WithGasLimitBuffer(300)
	sentTx, err := s.v3Nfpm.CreateAndInitializePoolIfNecessary(s.ctx, bind.NewTransactOptions(s.signer, tmpl), NewCreateAndInitializePoolIfNecessaryRequest(s.nfpm, s.tokenA, s.tokenB, s.Fee, sqrtPriceX96))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test02CreateAndInitializePoolIfNecessary: signed tx (nonce %d, gasLimit %d, maxFee %s)", sentTx.AddressNonce(), sentTx.Gas(), sentTx.MaxFee())

	s.T().Logf("Test02CreateAndInitializePoolIfNecessary: broadcast tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "createAndInitializePoolIfNecessary transaction reverted")
	s.T().Logf("Test02CreateAndInitializePoolIfNecessary: confirmed in block %d", receipt.BlockNumber)

	s.pool = predicted

	initialized, err := ExtractInitialize(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(initialized, 1)
	s.Require().True(initialized[0].Contract.Equal(s.pool))
	s.Require().Zero(sqrtPriceX96.Cmp(initialized[0].SqrtPriceX96))
	s.T().Logf("Test02CreateAndInitializePoolIfNecessary: Initialize event confirms pool=%s sqrtPriceX96=%s tick=%s", initialized[0].Contract, initialized[0].SqrtPriceX96, initialized[0].Tick)

	var registeredPool *types.Address
	s.Require().Eventually(func() bool {
		registeredPool, err = s.v3Factory.GetPool(s.ctx, nil, NewGetPoolRequest(s.factory, s.tokenA, s.tokenB, s.Fee))
		return err == nil && registeredPool.Equal(s.pool)
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "Factory.getPool not yet reflecting the new pool")
	s.T().Logf("Test02CreateAndInitializePoolIfNecessary: Factory.getPool(token0, token1, fee) = %s matches", registeredPool)

	poolToken0, err := s.v3Pool.Token0(s.ctx, nil, NewToken0Request(s.pool))
	s.Require().NoError(err)
	s.Require().True(poolToken0.Equal(s.tokenA))
	poolToken1, err := s.v3Pool.Token1(s.ctx, nil, NewToken1Request(s.pool))
	s.Require().NoError(err)
	s.Require().True(poolToken1.Equal(s.tokenB))
	poolFee, err := s.v3Pool.Fee(s.ctx, nil, NewFeeRequest(s.pool))
	s.Require().NoError(err)
	s.Require().Zero(s.Fee.Cmp(poolFee))
	s.T().Logf("Test02CreateAndInitializePoolIfNecessary: pool confirms token0=%s token1=%s fee=%s", poolToken0, poolToken1, poolFee)

	slot0, err := s.v3Pool.Slot0(s.ctx, nil, NewSlot0Request(s.pool))
	s.Require().NoError(err)
	s.Require().Zero(sqrtPriceX96.Cmp(slot0.SqrtPriceX96))
	s.Require().Zero(slot0.Tick.Sign())
	s.Require().True(slot0.Unlocked)
	s.T().Logf("Test02CreateAndInitializePoolIfNecessary: pool slot0 confirms sqrtPriceX96=%s tick=%s unlocked=%t", slot0.SqrtPriceX96, slot0.Tick, slot0.Unlocked)

	liquidity, err := s.v3Pool.Liquidity(s.ctx, nil, NewLiquidityRequest(s.pool))
	s.Require().NoError(err)
	s.Require().Zero(liquidity.Sign(), "freshly initialized pool must have 0 active liquidity")
	s.T().Logf("Test02CreateAndInitializePoolIfNecessary: pool liquidity() = %s", liquidity)
}

func (s *QuoterLifeCycleSuite) Test03Mint() {
	amount := new(big.Int).Div(s.mintValue, big.NewInt(2))
	tickLower := big.NewInt(-60000)
	tickUpper := big.NewInt(60000)
	deadline := big.NewInt(time.Now().Add(10 * time.Minute).Unix())
	s.T().Logf("Test03Mint: token0=%s token1=%s tickLower=%s tickUpper=%s amount0Desired=%s amount1Desired=%s deadline=%s", s.tokenA, s.tokenB, tickLower, tickUpper, amount, amount, deadline)

	for _, token := range []*types.Address{s.tokenA, s.tokenB} {
		tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
			WithBaseFeeMultiplier(150).
			WithGasLimitBuffer(300)
		approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(token, s.nfpm, amount))
		s.Require().NoError(err)
		approveHash, err := approveTx.Hash()
		s.Require().NoError(err)
		s.mu.Lock()
		s.totalFee.Add(s.totalFee, approveTx.MaxFee())
		s.mu.Unlock()
		s.T().Logf("Test03Mint: signed approve of %s (nonce %d, maxFee %s)", token, approveTx.AddressNonce(), approveTx.MaxFee())

		s.T().Logf("Test03Mint: approve %s to spend %s of %s, broadcast tx %s", s.nfpm, amount, token, approveHash)

		approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(approveReceipt.Status, "approve transaction reverted")
		var allowance *big.Int
		s.Require().Eventually(func() bool {
			allowance, err = s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(token, s.from, s.nfpm))
			return err == nil && amount.Cmp(allowance) == 0
		}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")
		s.T().Logf("Test03Mint: approve of %s confirmed in block %d, allowance now %s", token, approveReceipt.BlockNumber, allowance)
	}

	params := NewMintParams(s.tokenA, s.tokenB, s.Fee, tickLower, tickUpper, amount, amount, big.NewInt(0), big.NewInt(0), s.from, deadline)

	predictedTokenId, predictedLiquidity, predictedAmount0, predictedAmount1, err := s.v3Nfpm.CallMint(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewNFPMMintRequest(s.nfpm, params, nil))
	s.Require().NoError(err)
	s.Require().True(predictedLiquidity.Sign() > 0)
	s.T().Logf("Test03Mint: CallMint predicted tokenId=%s liquidity=%s amount0=%s amount1=%s", predictedTokenId, predictedLiquidity, predictedAmount0, predictedAmount1)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)
	tmpl.WithBaseFeeMultiplier(150)
	tmpl.WithGasLimitBuffer(300)
	sentTx, err := s.v3Nfpm.Mint(s.ctx, bind.NewTransactOptions(s.signer, tmpl), NewNFPMMintRequest(s.nfpm, params, nil))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test03Mint: signed mint tx (nonce %d, gasLimit %d, maxFee %s)", sentTx.AddressNonce(), sentTx.Gas(), sentTx.MaxFee())

	s.T().Logf("Test03Mint: broadcast mint tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "mint transaction reverted")
	s.T().Logf("Test03Mint: mint confirmed in block %d", receipt.BlockNumber)

	increased, err := ExtractIncreaseLiquidity(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(increased, 1)
	s.tokenId = increased[0].TokenId
	s.Require().Zero(predictedLiquidity.Cmp(increased[0].Liquidity))
	s.T().Logf("Test03Mint: IncreaseLiquidity tokenId=%s liquidity=%s amount0=%s amount1=%s", increased[0].TokenId, increased[0].Liquidity, increased[0].Amount0, increased[0].Amount1)

	var position *Position
	s.Require().Eventually(func() bool {
		position, err = s.v3Nfpm.Positions(s.ctx, nil, NewNFPMPositionsRequest(s.nfpm, s.tokenId))
		return err == nil && predictedLiquidity.Cmp(position.Liquidity) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "position not visible after mint")
	s.T().Logf("Test03Mint: positions(%s) confirms liquidity=%s", s.tokenId, position.Liquidity)

	var liquidity *big.Int
	s.Require().Eventually(func() bool {
		liquidity, err = s.v3Pool.Liquidity(s.ctx, nil, NewLiquidityRequest(s.pool))
		return err == nil && predictedLiquidity.Cmp(liquidity) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "pool's active liquidity not visible after mint")
	s.T().Logf("Test03Mint: pool liquidity() = %s", liquidity)
}

func (s *QuoterLifeCycleSuite) Test04QuoteExactInputSingleMatchesRouterPreview() {
	amountIn := new(big.Int).Div(s.mintValue, big.NewInt(1000))
	s.T().Logf("Test04QuoteExactInputSingleMatchesRouterPreview: tokenIn=%s tokenOut=%s amountIn=%s", s.tokenA, s.tokenB, amountIn)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(150).
		WithGasLimitBuffer(300)
	approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(s.tokenA, s.router, amountIn))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, approveTx.MaxFee())
	s.mu.Unlock()
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")
	s.Require().Eventually(func() bool {
		allowance, err := s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.tokenA, s.from, s.router))
		return err == nil && amountIn.Cmp(allowance) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")
	s.T().Logf("Test04QuoteExactInputSingleMatchesRouterPreview: approve confirmed in block %d", approveReceipt.BlockNumber)

	quoteParams := NewQuoteExactInputSingleParams(s.tokenA, s.tokenB, amountIn, s.Fee, big.NewInt(0))
	quote, err := s.v3Quoter.CallQuoteExactInputSingle(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewQuoteExactInputSingleRequest(s.quoter, quoteParams))
	s.Require().NoError(err)
	s.Require().True(quote.AmountOut.Sign() > 0)
	s.T().Logf("Test04QuoteExactInputSingleMatchesRouterPreview: Quoter amountOut=%s sqrtPriceX96After=%s initializedTicksCrossed=%s gasEstimate=%s", quote.AmountOut, quote.SqrtPriceX96After, quote.InitializedTicksCrossed, quote.GasEstimate)

	swapParams := NewExactInputSingleParams(s.tokenA, s.tokenB, s.Fee, s.from, amountIn, big.NewInt(0), big.NewInt(0))
	routerAmountOut, err := s.v3Router.CallExactInputSingle(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewExactInputSingleRequest(s.router, swapParams, nil))
	s.Require().NoError(err)
	s.T().Logf("Test04QuoteExactInputSingleMatchesRouterPreview: Router CallExactInputSingle amountOut=%s", routerAmountOut)

	s.Require().Zero(quote.AmountOut.Cmp(routerAmountOut), "Quoter's quote and Router's own preview must agree exactly -- both simulate the same swap against the same pool state")
}

func (s *QuoterLifeCycleSuite) Test05QuoteExactInputSingleMatchesActualSwap() {
	amountIn := new(big.Int).Div(s.mintValue, big.NewInt(1000))
	s.T().Logf("Test05QuoteExactInputSingleMatchesActualSwap: tokenIn=%s tokenOut=%s amountIn=%s", s.tokenA, s.tokenB, amountIn)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(150).
		WithGasLimitBuffer(300)
	approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(s.tokenA, s.router, amountIn))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, approveTx.MaxFee())
	s.mu.Unlock()
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")
	s.Require().Eventually(func() bool {
		allowance, err := s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.tokenA, s.from, s.router))
		return err == nil && amountIn.Cmp(allowance) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")
	s.T().Logf("Test05QuoteExactInputSingleMatchesActualSwap: approve confirmed in block %d", approveReceipt.BlockNumber)

	quoteParams := NewQuoteExactInputSingleParams(s.tokenA, s.tokenB, amountIn, s.Fee, big.NewInt(0))
	quote, err := s.v3Quoter.CallQuoteExactInputSingle(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewQuoteExactInputSingleRequest(s.quoter, quoteParams))
	s.Require().NoError(err)
	s.Require().True(quote.AmountOut.Sign() > 0)
	s.T().Logf("Test05QuoteExactInputSingleMatchesActualSwap: Quoter quoted amountOut=%s sqrtPriceX96After=%s before the real swap", quote.AmountOut, quote.SqrtPriceX96After)

	swapParams := NewExactInputSingleParams(s.tokenA, s.tokenB, s.Fee, s.from, amountIn, big.NewInt(0), big.NewInt(0))
	swapTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(150).
		WithGasLimitBuffer(300)
	swapTx, err := s.v3Router.ExactInputSingle(s.ctx, bind.NewTransactOptions(s.signer, swapTmpl), NewExactInputSingleRequest(s.router, swapParams, nil))
	s.Require().NoError(err)
	swapHash, err := swapTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, swapTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test05QuoteExactInputSingleMatchesActualSwap: broadcast swap tx %s", swapHash)

	swapReceipt, err := tx.WaitForReceipt(s.ctx, s.client, swapHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(swapReceipt.Status, "swap transaction reverted")
	s.T().Logf("Test05QuoteExactInputSingleMatchesActualSwap: swap confirmed in block %d", swapReceipt.BlockNumber)

	swaps, err := ExtractSwap(swapReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().True(swaps[0].Contract.Equal(s.pool))
	actualAmountOut := new(big.Int).Neg(swaps[0].Amount1)
	s.Require().Zero(quote.AmountOut.Cmp(actualAmountOut), "Quoter's pre-swap quote must match the real swap's actual output exactly -- nothing else touched this pool in between")
	s.T().Logf("Test05QuoteExactInputSingleMatchesActualSwap: actual amountOut=%s matches the quote", actualAmountOut)

	var slot0After *Slot0
	s.Require().Eventually(func() bool {
		slot0After, err = s.v3Pool.Slot0(s.ctx, nil, NewSlot0Request(s.pool))
		return err == nil && quote.SqrtPriceX96After.Cmp(slot0After.SqrtPriceX96) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "pool's sqrtPriceX96 not yet matching the quote's predicted sqrtPriceX96After")
	s.Require().Zero(quote.InitializedTicksCrossed.Sign(), "the swap stayed within our wide position's single range, so it shouldn't have crossed any initialized ticks")
	s.T().Logf("Test05QuoteExactInputSingleMatchesActualSwap: pool's actual post-swap sqrtPriceX96=%s matches the quote's predicted sqrtPriceX96After exactly", slot0After.SqrtPriceX96)
}

func (s *QuoterLifeCycleSuite) Test06QuoteExactOutputSingleMatchesRouterPreview() {
	amountOut := new(big.Int).Div(s.mintValue, big.NewInt(1000))
	approveCap := new(big.Int).Div(s.mintValue, big.NewInt(500))
	s.T().Logf("Test06QuoteExactOutputSingleMatchesRouterPreview: tokenIn=%s tokenOut=%s amountOut=%s approveCap=%s", s.tokenB, s.tokenA, amountOut, approveCap)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(150).
		WithGasLimitBuffer(300)
	approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(s.tokenB, s.router, approveCap))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, approveTx.MaxFee())
	s.mu.Unlock()
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")
	s.Require().Eventually(func() bool {
		allowance, err := s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.tokenB, s.from, s.router))
		return err == nil && approveCap.Cmp(allowance) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")
	s.T().Logf("Test06QuoteExactOutputSingleMatchesRouterPreview: approve confirmed in block %d", approveReceipt.BlockNumber)

	quoteParams := NewQuoteExactOutputSingleParams(s.tokenB, s.tokenA, amountOut, s.Fee, big.NewInt(0))
	quote, err := s.v3Quoter.CallQuoteExactOutputSingle(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewQuoteExactOutputSingleRequest(s.quoter, quoteParams))
	s.Require().NoError(err)
	s.Require().True(quote.AmountIn.Sign() > 0)
	s.T().Logf("Test06QuoteExactOutputSingleMatchesRouterPreview: Quoter amountIn=%s sqrtPriceX96After=%s", quote.AmountIn, quote.SqrtPriceX96After)

	swapParams := NewExactOutputSingleParams(s.tokenB, s.tokenA, s.Fee, s.from, amountOut, approveCap, big.NewInt(0))
	routerAmountIn, err := s.v3Router.CallExactOutputSingle(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewExactOutputSingleRequest(s.router, swapParams, nil))
	s.Require().NoError(err)
	s.T().Logf("Test06QuoteExactOutputSingleMatchesRouterPreview: Router CallExactOutputSingle amountIn=%s", routerAmountIn)

	s.Require().Zero(quote.AmountIn.Cmp(routerAmountIn), "Quoter's quote and Router's own preview must agree exactly -- both simulate the same swap against the same pool state")
}

func (s *QuoterLifeCycleSuite) Test07QuoteExactOutputSingleMatchesActualSwap() {
	amountOut := new(big.Int).Div(s.mintValue, big.NewInt(1000))
	approveCap := new(big.Int).Div(s.mintValue, big.NewInt(500))
	s.T().Logf("Test07QuoteExactOutputSingleMatchesActualSwap: tokenIn=%s tokenOut=%s amountOut=%s approveCap=%s", s.tokenB, s.tokenA, amountOut, approveCap)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(150).
		WithGasLimitBuffer(300)
	approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(s.tokenB, s.router, approveCap))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, approveTx.MaxFee())
	s.mu.Unlock()
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")
	s.Require().Eventually(func() bool {
		allowance, err := s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.tokenB, s.from, s.router))
		return err == nil && approveCap.Cmp(allowance) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")
	s.T().Logf("Test07QuoteExactOutputSingleMatchesActualSwap: approve confirmed in block %d", approveReceipt.BlockNumber)

	quoteParams := NewQuoteExactOutputSingleParams(s.tokenB, s.tokenA, amountOut, s.Fee, big.NewInt(0))
	quote, err := s.v3Quoter.CallQuoteExactOutputSingle(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewQuoteExactOutputSingleRequest(s.quoter, quoteParams))
	s.Require().NoError(err)
	s.Require().True(quote.AmountIn.Sign() > 0)
	s.Require().True(quote.AmountIn.Cmp(approveCap) <= 0, "quoted amountIn must fit within what we already approved")
	s.T().Logf("Test07QuoteExactOutputSingleMatchesActualSwap: Quoter quoted amountIn=%s before the real swap", quote.AmountIn)

	swapParams := NewExactOutputSingleParams(s.tokenB, s.tokenA, s.Fee, s.from, amountOut, quote.AmountIn, big.NewInt(0))
	swapTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(150).
		WithGasLimitBuffer(300)
	swapTx, err := s.v3Router.ExactOutputSingle(s.ctx, bind.NewTransactOptions(s.signer, swapTmpl), NewExactOutputSingleRequest(s.router, swapParams, nil))
	s.Require().NoError(err)
	swapHash, err := swapTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, swapTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test07QuoteExactOutputSingleMatchesActualSwap: broadcast swap tx %s", swapHash)

	swapReceipt, err := tx.WaitForReceipt(s.ctx, s.client, swapHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(swapReceipt.Status, "swap transaction reverted")
	s.T().Logf("Test07QuoteExactOutputSingleMatchesActualSwap: swap confirmed in block %d", swapReceipt.BlockNumber)

	swaps, err := ExtractSwap(swapReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().True(swaps[0].Contract.Equal(s.pool))
	actualAmountIn := swaps[0].Amount1
	s.Require().Zero(quote.AmountIn.Cmp(actualAmountIn), "Quoter's pre-swap quote must match the real swap's actual input exactly -- nothing else touched this pool in between")
	s.T().Logf("Test07QuoteExactOutputSingleMatchesActualSwap: actual amountIn=%s matches the quote", actualAmountIn)

	var slot0After *Slot0
	s.Require().Eventually(func() bool {
		slot0After, err = s.v3Pool.Slot0(s.ctx, nil, NewSlot0Request(s.pool))
		return err == nil && quote.SqrtPriceX96After.Cmp(slot0After.SqrtPriceX96) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "pool's sqrtPriceX96 not yet matching the quote's predicted sqrtPriceX96After")
	s.T().Logf("Test07QuoteExactOutputSingleMatchesActualSwap: pool's actual post-swap sqrtPriceX96=%s matches the quote's predicted sqrtPriceX96After exactly", slot0After.SqrtPriceX96)
}

func (s *QuoterLifeCycleSuite) Test08CreateAndInitializePoolBC() {
	sqrtPriceX96 := new(big.Int).Lsh(big.NewInt(1), 96)
	s.T().Logf("Test08CreateAndInitializePoolBC: token0=%s token1=%s fee=%s sqrtPriceX96=%s", s.tokenB, s.tokenC, s.Fee, sqrtPriceX96)

	predicted, err := s.v3Nfpm.CallCreateAndInitializePoolIfNecessary(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewCreateAndInitializePoolIfNecessaryRequest(s.nfpm, s.tokenB, s.tokenC, s.Fee, sqrtPriceX96))
	s.Require().NoError(err)
	s.Require().False(predicted.IsZero())
	s.T().Logf("Test08CreateAndInitializePoolBC: CallCreateAndInitializePoolIfNecessary predicted pool=%s", predicted)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(150).
		WithGasLimitBuffer(300)
	sentTx, err := s.v3Nfpm.CreateAndInitializePoolIfNecessary(s.ctx, bind.NewTransactOptions(s.signer, tmpl), NewCreateAndInitializePoolIfNecessaryRequest(s.nfpm, s.tokenB, s.tokenC, s.Fee, sqrtPriceX96))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test08CreateAndInitializePoolBC: signed tx (nonce %d, gasLimit %d, maxFee %s)", sentTx.AddressNonce(), sentTx.Gas(), sentTx.MaxFee())

	s.T().Logf("Test08CreateAndInitializePoolBC: broadcast tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "createAndInitializePoolIfNecessary transaction reverted")
	s.T().Logf("Test08CreateAndInitializePoolBC: confirmed in block %d", receipt.BlockNumber)

	s.poolBC = predicted

	initialized, err := ExtractInitialize(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(initialized, 1)
	s.Require().True(initialized[0].Contract.Equal(s.poolBC))
	s.Require().Zero(sqrtPriceX96.Cmp(initialized[0].SqrtPriceX96))
	s.T().Logf("Test08CreateAndInitializePoolBC: Initialize event confirms pool=%s sqrtPriceX96=%s tick=%s", initialized[0].Contract, initialized[0].SqrtPriceX96, initialized[0].Tick)

	var registeredPool *types.Address
	s.Require().Eventually(func() bool {
		registeredPool, err = s.v3Factory.GetPool(s.ctx, nil, NewGetPoolRequest(s.factory, s.tokenB, s.tokenC, s.Fee))
		return err == nil && registeredPool.Equal(s.poolBC)
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "Factory.getPool not yet reflecting the new pool")
	s.T().Logf("Test08CreateAndInitializePoolBC: Factory.getPool(token0, token1, fee) = %s matches", registeredPool)
}

func (s *QuoterLifeCycleSuite) Test09MintBC() {
	amount := new(big.Int).Div(s.mintValue, big.NewInt(4))
	tickLower := big.NewInt(-60000)
	tickUpper := big.NewInt(60000)
	deadline := big.NewInt(time.Now().Add(10 * time.Minute).Unix())
	s.T().Logf("Test09MintBC: token0=%s token1=%s tickLower=%s tickUpper=%s amount0Desired=%s amount1Desired=%s deadline=%s", s.tokenB, s.tokenC, tickLower, tickUpper, amount, amount, deadline)

	for _, token := range []*types.Address{s.tokenB, s.tokenC} {
		tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
			WithBaseFeeMultiplier(150).
			WithGasLimitBuffer(300)
		approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(token, s.nfpm, amount))
		s.Require().NoError(err)
		approveHash, err := approveTx.Hash()
		s.Require().NoError(err)
		s.mu.Lock()
		s.totalFee.Add(s.totalFee, approveTx.MaxFee())
		s.mu.Unlock()
		s.T().Logf("Test09MintBC: signed approve of %s (nonce %d, maxFee %s)", token, approveTx.AddressNonce(), approveTx.MaxFee())

		s.T().Logf("Test09MintBC: approve %s to spend %s of %s, broadcast tx %s", s.nfpm, amount, token, approveHash)

		approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(approveReceipt.Status, "approve transaction reverted")
		var allowance *big.Int
		s.Require().Eventually(func() bool {
			allowance, err = s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(token, s.from, s.nfpm))
			return err == nil && amount.Cmp(allowance) == 0
		}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")
		s.T().Logf("Test09MintBC: approve of %s confirmed in block %d, allowance now %s", token, approveReceipt.BlockNumber, allowance)
	}

	params := NewMintParams(s.tokenB, s.tokenC, s.Fee, tickLower, tickUpper, amount, amount, big.NewInt(0), big.NewInt(0), s.from, deadline)

	predictedTokenId, predictedLiquidity, predictedAmount0, predictedAmount1, err := s.v3Nfpm.CallMint(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewNFPMMintRequest(s.nfpm, params, nil))
	s.Require().NoError(err)
	s.Require().True(predictedLiquidity.Sign() > 0)
	s.T().Logf("Test09MintBC: CallMint predicted tokenId=%s liquidity=%s amount0=%s amount1=%s", predictedTokenId, predictedLiquidity, predictedAmount0, predictedAmount1)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)
	tmpl.WithBaseFeeMultiplier(150)
	tmpl.WithGasLimitBuffer(300)
	sentTx, err := s.v3Nfpm.Mint(s.ctx, bind.NewTransactOptions(s.signer, tmpl), NewNFPMMintRequest(s.nfpm, params, nil))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test09MintBC: signed mint tx (nonce %d, gasLimit %d, maxFee %s)", sentTx.AddressNonce(), sentTx.Gas(), sentTx.MaxFee())

	s.T().Logf("Test09MintBC: broadcast mint tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "mint transaction reverted")
	s.T().Logf("Test09MintBC: mint confirmed in block %d", receipt.BlockNumber)

	increased, err := ExtractIncreaseLiquidity(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(increased, 1)
	s.Require().Zero(predictedLiquidity.Cmp(increased[0].Liquidity))
	s.T().Logf("Test09MintBC: IncreaseLiquidity tokenId=%s liquidity=%s amount0=%s amount1=%s", increased[0].TokenId, increased[0].Liquidity, increased[0].Amount0, increased[0].Amount1)

	var liquidity *big.Int
	s.Require().Eventually(func() bool {
		liquidity, err = s.v3Pool.Liquidity(s.ctx, nil, NewLiquidityRequest(s.poolBC))
		return err == nil && predictedLiquidity.Cmp(liquidity) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "pool's active liquidity not visible after mint")
	s.T().Logf("Test09MintBC: pool liquidity() = %s", liquidity)
}

func (s *QuoterLifeCycleSuite) Test10QuoteExactInputMatchesActualMultihopSwap() {
	amountIn := new(big.Int).Div(s.mintValue, big.NewInt(1000))

	path, err := EncodePath([]types.Address{*s.tokenA, *s.tokenB, *s.tokenC}, []*big.Int{s.Fee, s.Fee})
	s.Require().NoError(err)
	s.T().Logf("Test10QuoteExactInputMatchesActualMultihopSwap: path=tokenA(%s) -> tokenB(%s) -> tokenC(%s) amountIn=%s", s.tokenA, s.tokenB, s.tokenC, amountIn)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(150).
		WithGasLimitBuffer(300)
	approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(s.tokenA, s.router, amountIn))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, approveTx.MaxFee())
	s.mu.Unlock()
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")
	s.Require().Eventually(func() bool {
		allowance, err := s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.tokenA, s.from, s.router))
		return err == nil && amountIn.Cmp(allowance) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")
	s.T().Logf("Test10QuoteExactInputMatchesActualMultihopSwap: approve confirmed in block %d", approveReceipt.BlockNumber)

	quote, err := s.v3Quoter.CallQuoteExactInput(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewQuoteExactInputRequest(s.quoter, path, amountIn))
	s.Require().NoError(err)
	s.Require().True(quote.AmountOut.Sign() > 0)
	s.Require().Len(quote.SqrtPriceX96AfterList, 2)
	s.Require().Len(quote.InitializedTicksCrossedList, 2)
	s.T().Logf("Test10QuoteExactInputMatchesActualMultihopSwap: Quoter quoted amountOut=%s sqrtPriceX96AfterList=%v before the real swap", quote.AmountOut, quote.SqrtPriceX96AfterList)

	params := NewExactInputParams(path, s.from, amountIn, big.NewInt(0))
	swapTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(150).
		WithGasLimitBuffer(300)
	sentTx, err := s.v3Router.ExactInput(s.ctx, bind.NewTransactOptions(s.signer, swapTmpl), NewExactInputRequest(s.router, params, nil))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test10QuoteExactInputMatchesActualMultihopSwap: broadcast swap tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "exactInput transaction reverted")
	s.T().Logf("Test10QuoteExactInputMatchesActualMultihopSwap: exactInput confirmed in block %d", receipt.BlockNumber)

	swaps, err := ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 2, "multihop exactInput over 2 pools must emit exactly 2 Swap events")

	var hopAB, hopBC *SwapEvent
	for i := range swaps {
		if swaps[i].Contract.Equal(s.pool) {
			hopAB = &swaps[i]
		} else if swaps[i].Contract.Equal(s.poolBC) {
			hopBC = &swaps[i]
		}
	}
	s.Require().NotNil(hopAB, "one Swap event must come from the A-B pool")
	s.Require().NotNil(hopBC, "one Swap event must come from the B-C pool")

	actualAmountOut := new(big.Int).Neg(hopBC.Amount1)
	s.Require().Zero(quote.AmountOut.Cmp(actualAmountOut), "Quoter's pre-swap multihop quote must match the real swap's actual final output exactly")
	s.T().Logf("Test10QuoteExactInputMatchesActualMultihopSwap: actual amountOut=%s matches the quote", actualAmountOut)

	var slot0ABAfter, slot0BCAfter *Slot0
	s.Require().Eventually(func() bool {
		slot0ABAfter, err = s.v3Pool.Slot0(s.ctx, nil, NewSlot0Request(s.pool))
		if err != nil {
			return false
		}
		slot0BCAfter, err = s.v3Pool.Slot0(s.ctx, nil, NewSlot0Request(s.poolBC))
		return err == nil && quote.SqrtPriceX96AfterList[0].Cmp(slot0ABAfter.SqrtPriceX96) == 0 && quote.SqrtPriceX96AfterList[1].Cmp(slot0BCAfter.SqrtPriceX96) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "pool states not yet matching the quote's predicted sqrtPriceX96AfterList")
	s.T().Logf("Test10QuoteExactInputMatchesActualMultihopSwap: both pools' actual post-swap sqrtPriceX96 match the quote's predicted list exactly: AB=%s BC=%s", slot0ABAfter.SqrtPriceX96, slot0BCAfter.SqrtPriceX96)
}

func (s *QuoterLifeCycleSuite) Test11QuoteExactOutputMatchesActualMultihopSwap() {
	amountOut := new(big.Int).Div(s.mintValue, big.NewInt(2000))
	approveCap := new(big.Int).Div(s.mintValue, big.NewInt(1000))

	path, err := EncodePath([]types.Address{*s.tokenA, *s.tokenB, *s.tokenC}, []*big.Int{s.Fee, s.Fee})
	s.Require().NoError(err)
	s.T().Logf("Test11QuoteExactOutputMatchesActualMultihopSwap: path=tokenC(%s) -> tokenB(%s) -> tokenA(%s) amountOut=%s approveCap=%s", s.tokenC, s.tokenB, s.tokenA, amountOut, approveCap)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(150).
		WithGasLimitBuffer(300)
	approveTx, err := s.erc20.Approve(s.ctx, bind.NewTransactOptions(s.signer, tmpl), erc20.NewApproveRequest(s.tokenC, s.router, approveCap))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, approveTx.MaxFee())
	s.mu.Unlock()
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve transaction reverted")
	s.Require().Eventually(func() bool {
		allowance, err := s.erc20.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.tokenC, s.from, s.router))
		return err == nil && approveCap.Cmp(allowance) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "allowance not visible after approve")
	s.T().Logf("Test11QuoteExactOutputMatchesActualMultihopSwap: approve confirmed in block %d", approveReceipt.BlockNumber)

	quote, err := s.v3Quoter.CallQuoteExactOutput(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewQuoteExactOutputRequest(s.quoter, path, amountOut))
	s.Require().NoError(err)
	s.Require().True(quote.AmountIn.Sign() > 0)
	s.Require().True(quote.AmountIn.Cmp(approveCap) <= 0, "quoted amountIn must fit within what we already approved")
	s.Require().Len(quote.SqrtPriceX96AfterList, 2)
	s.T().Logf("Test11QuoteExactOutputMatchesActualMultihopSwap: Quoter quoted amountIn=%s sqrtPriceX96AfterList=%v before the real swap", quote.AmountIn, quote.SqrtPriceX96AfterList)

	params := NewExactOutputParams(path, s.from, amountOut, quote.AmountIn)
	swapTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithBaseFeeMultiplier(150).
		WithGasLimitBuffer(300)
	sentTx, err := s.v3Router.ExactOutput(s.ctx, bind.NewTransactOptions(s.signer, swapTmpl), NewExactOutputRequest(s.router, params, nil))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test11QuoteExactOutputMatchesActualMultihopSwap: broadcast swap tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "exactOutput transaction reverted")
	s.T().Logf("Test11QuoteExactOutputMatchesActualMultihopSwap: exactOutput confirmed in block %d", receipt.BlockNumber)

	swaps, err := ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 2, "multihop exactOutput over 2 pools must emit exactly 2 Swap events")

	var hopAB, hopBC *SwapEvent
	for i := range swaps {
		if swaps[i].Contract.Equal(s.pool) {
			hopAB = &swaps[i]
		} else if swaps[i].Contract.Equal(s.poolBC) {
			hopBC = &swaps[i]
		}
	}
	s.Require().NotNil(hopAB, "one Swap event must come from the A-B pool")
	s.Require().NotNil(hopBC, "one Swap event must come from the B-C pool")

	actualAmountIn := hopBC.Amount1
	s.Require().Zero(quote.AmountIn.Cmp(actualAmountIn), "Quoter's pre-swap multihop quote must match the real swap's actual required input exactly")
	s.T().Logf("Test11QuoteExactOutputMatchesActualMultihopSwap: actual amountIn=%s matches the quote", actualAmountIn)

	var slot0ABAfter, slot0BCAfter *Slot0
	s.Require().Eventually(func() bool {
		slot0ABAfter, err = s.v3Pool.Slot0(s.ctx, nil, NewSlot0Request(s.pool))
		if err != nil {
			return false
		}
		slot0BCAfter, err = s.v3Pool.Slot0(s.ctx, nil, NewSlot0Request(s.poolBC))
		return err == nil && quote.SqrtPriceX96AfterList[0].Cmp(slot0ABAfter.SqrtPriceX96) == 0 && quote.SqrtPriceX96AfterList[1].Cmp(slot0BCAfter.SqrtPriceX96) == 0
	}, s.ReceiptTimeout, s.ReceiptPollInterval, "pool states not yet matching the quote's predicted sqrtPriceX96AfterList")
	s.T().Logf("Test11QuoteExactOutputMatchesActualMultihopSwap: both pools' actual post-swap sqrtPriceX96 match the quote's predicted list exactly: AB=%s BC=%s", slot0ABAfter.SqrtPriceX96, slot0BCAfter.SqrtPriceX96)
}

func (s *QuoterLifeCycleSuite) Test12QuoteExactInputSingleNonexistentPool() {
	nonexistentFee := big.NewInt(FeeHigh)
	s.T().Logf("Test12QuoteExactInputSingleNonexistentPool: tokenIn=%s tokenOut=%s fee=%s (no pool created at this fee tier)", s.tokenA, s.tokenB, nonexistentFee)

	params := NewQuoteExactInputSingleParams(s.tokenA, s.tokenB, big.NewInt(1000), nonexistentFee, big.NewInt(0))
	quote, err := s.v3Quoter.CallQuoteExactInputSingle(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewQuoteExactInputSingleRequest(s.quoter, params))
	s.Require().ErrorIs(err, ErrReverted)
	s.Require().Nil(quote)
	s.T().Logf("Test12QuoteExactInputSingleNonexistentPool: correctly rejected with %v", err)
}
