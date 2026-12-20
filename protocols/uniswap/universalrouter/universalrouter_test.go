package universalrouter

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math/big"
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
	"github.com/ninja-protocol-labs/go-evmkit/protocols/arbitrum/nodeinterface"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/permit2"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/uniswap/calibur"
	v2 "github.com/ninja-protocol-labs/go-evmkit/protocols/uniswap/v2"
	v3 "github.com/ninja-protocol-labs/go-evmkit/protocols/uniswap/v3"
	v4 "github.com/ninja-protocol-labs/go-evmkit/protocols/uniswap/v4"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/weth"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip7702"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc7821"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type UniversalRouterSuite struct {
	suite.Suite

	RPCURL                     string
	FeePayerPrivateKeyHex      string
	AccountPrivateKeyHex       string
	ChainID                    *big.Int
	UniversalRouterHex         string
	Permit2Hex                 string
	PoolManagerHex             string
	PoolModifyLiquidityTestHex string
	PositionManagerHex         string
	V2FactoryHex               string
	V3FactoryHex               string
	NFPMHex                    string
	WETHHex                    string
	MulticallHex               string
	NicksFactoryHex            string
	CaliburHex                 string
	NativeSymbol               string
	NativeDecimals             int
	Timeout                    time.Duration
	ReceiptPollInterval        time.Duration
	ReceiptTimeout             time.Duration
	LimitBuffer                uint64
	NodeInterfaceHex           string

	nodeInterface        *types.Address
	ByteCode             string
	Constructor          *abi.Function
	Salt                 *types.Hash
	MintValue            *big.Int
	LiquidityDelta       *big.Int
	PermitAmount         *big.Int
	SwapAmountIn         *big.Int
	SwapAmountOut        *big.Int
	WrapAmount           *big.Int
	PortionBips          *big.Int
	PortionFullPrecision *big.Int
	NativeLiquidityDelta *big.Int
	NativeLiquidityValue *big.Int
	NativeSwapAmount     *big.Int
	V2LiquidityAmount    *big.Int
	V3LiquidityAmount    *big.Int

	client                  rpc.Client
	deployer                *deploy.NicksDeployer
	signer                  core.Signer
	from                    *types.Address
	accountKey              *types.PrivateKey
	account                 *types.Address
	router                  *types.Address
	permit2Contract         *types.Address
	poolManagerContract     *types.Address
	poolModifyLiquidityTest *types.Address
	positionManager         *types.Address
	wethContract            *types.Address
	multicall               *types.Address
	nicks                   *types.Address
	feeRecipient            *types.Address
	v3Pool                  *types.Address
	v2Pair                  *types.Address
	caliburContract         *types.Address
	accountDomain           *eip712.Domain

	universalRouter *UniversalRouter
	permit2         *permit2.Permit2
	erc20           *erc20.ERC20
	eip7702         *eip7702.EIP7702
	calibur         *calibur.Calibur

	currency0 *types.Address
	currency1 *types.Address
	currency2 *types.Address
	key       *v4.PoolKey
	key2      *v4.PoolKey
	nativeKey *v4.PoolKey
	v3Pool2   *types.Address
	v2Pair2   *types.Address

	mu          *sync.Mutex
	totalFee    *big.Int
	authorities []*types.PrivateKey
}

func TestUniversalRouterSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	standards := c.Addresses.Standard
	constants := c.Constant
	uniswap := c.Addresses.Protocol.Uniswap
	if uniswap.UniversalRouter == "" || uniswap.V4.PoolManager == "" || uniswap.V4.PoolModifyLiquidityTest == "" || uniswap.Calibur == "" {
		t.Skip("testenv: no Uniswap UniversalRouter/V4 PoolManager/PoolModifyLiquidityTest/Calibur configured for this network")
	}

	suite.Run(t, &UniversalRouterSuite{
		RPCURL:                     c.RPCURL,
		FeePayerPrivateKeyHex:      c.ActorPrivateKeyHex,
		AccountPrivateKeyHex:       "",
		LimitBuffer:                130,
		NodeInterfaceHex:           c.Addresses.Protocol.Arbitrum.NodeInterface,
		Timeout:                    10 * time.Minute,
		UniversalRouterHex:         uniswap.UniversalRouter,
		PoolManagerHex:             uniswap.V4.PoolManager,
		PoolModifyLiquidityTestHex: uniswap.V4.PoolModifyLiquidityTest,
		PositionManagerHex:         uniswap.V4.PositionManager,
		V2FactoryHex:               uniswap.V2.Factory,
		V3FactoryHex:               uniswap.V3.Factory,
		NFPMHex:                    uniswap.V3.NFPM,
		CaliburHex:                 uniswap.Calibur,
		WETHHex:                    standards.WETH,
		Permit2Hex:                 standards.Permit2,
		MulticallHex:               standards.Multicall,
		NicksFactoryHex:            standards.NicksFactory,
		NativeSymbol:               constants.NativeSymbol,
		NativeDecimals:             constants.NativeDecimals,
		ReceiptPollInterval:        constants.ReceiptPollInterval,
		ReceiptTimeout:             constants.ReceiptTimeout,
		ChainID:                    big.NewInt(int64(constants.ChainID)),
		ByteCode:                   testenv.ERC20ByteCodeHex,
		Constructor:                abi.NewFunction("constructor", abi.NewTypes(abi.String, abi.String, abi.Uint8), nil),
		Salt:                       core.Keccak256([]byte("go-evmkit-universal-router")),
		MintValue:                  new(big.Int).Exp(big.NewInt(10), big.NewInt(24), nil),
		LiquidityDelta:             new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil),
		PermitAmount:               new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil),
		SwapAmountIn:               new(big.Int).Exp(big.NewInt(10), big.NewInt(15), nil),
		SwapAmountOut:              new(big.Int).Exp(big.NewInt(10), big.NewInt(14), nil),
		WrapAmount:                 big.NewInt(1_000_000_000),
		PortionBips:                big.NewInt(25),
		PortionFullPrecision:       new(big.Int).Exp(big.NewInt(10), big.NewInt(17), nil),
		NativeLiquidityDelta:       new(big.Int).Exp(big.NewInt(10), big.NewInt(15), nil),
		NativeLiquidityValue:       new(big.Int).Exp(big.NewInt(10), big.NewInt(14), nil),
		NativeSwapAmount:           new(big.Int).Exp(big.NewInt(10), big.NewInt(12), nil),
		V2LiquidityAmount:          new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil),
		V3LiquidityAmount:          new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil),
	})
}

func (s *UniversalRouterSuite) SetupSuite() {
	if s.NodeInterfaceHex != "" {
		nodeInterface, err := types.NewAddressFromHex(s.NodeInterfaceHex)
		s.Require().NoError(err)
		s.nodeInterface = nodeInterface
	}

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.deployer = deploy.NewNicksDeployer(s.client)
	s.universalRouter = New(s.client)
	s.permit2 = permit2.New(s.client)
	s.erc20 = erc20.New(s.client)
	s.eip7702 = eip7702.NewEIP7702(s.client)
	s.calibur = calibur.New(s.client)

	s.mu = &sync.Mutex{}
	s.totalFee = big.NewInt(0)

	privKey, err := types.NewPrivateKeyFromHex(s.FeePayerPrivateKeyHex)
	s.Require().NoError(err)
	s.signer = privKey
	s.from = core.PubkeyToAddress(privKey.PublicKey())
	s.accountKey, err = types.NewPrivateKeyFromHex(s.AccountPrivateKeyHex)
	s.Require().NoError(err)
	s.account = core.PubkeyToAddress(s.accountKey.PublicKey())
	s.T().Logf("SetupSuite: fee payer %s, account %s", s.from, s.account)

	s.router, err = types.NewAddressFromHex(s.UniversalRouterHex)
	s.Require().NoError(err)
	s.permit2Contract, err = types.NewAddressFromHex(s.Permit2Hex)
	s.Require().NoError(err)
	s.poolManagerContract, err = types.NewAddressFromHex(s.PoolManagerHex)
	s.Require().NoError(err)
	s.poolModifyLiquidityTest, err = types.NewAddressFromHex(s.PoolModifyLiquidityTestHex)
	s.Require().NoError(err)
	if s.PositionManagerHex != "" {
		s.positionManager, err = types.NewAddressFromHex(s.PositionManagerHex)
		s.Require().NoError(err)
	}
	s.wethContract, err = types.NewAddressFromHex(s.WETHHex)
	s.Require().NoError(err)
	s.multicall, err = types.NewAddressFromHex(s.MulticallHex)
	s.Require().NoError(err)
	s.nicks, err = types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)
	s.T().Logf("SetupSuite: UniversalRouter %s, Permit2 %s, PoolManager %s, PoolModifyLiquidityTest %s, WETH %s", s.router, s.permit2Contract, s.poolManagerContract, s.poolModifyLiquidityTest, s.wethContract)

	bytecode, err := encoding.Hex.Decode(s.ByteCode)
	s.Require().NoError(err)

	runtime := fmt.Appendf(nil, "%s-%d", s.Salt, time.Now().UnixNano())

	s.feeRecipient = types.NewAddressFromBytes(core.Keccak256(fmt.Appendf(nil, "%s-fee-recipient", runtime)).Bytes()[12:])
	s.T().Logf("SetupSuite: fee recipient %s", s.feeRecipient)
	s.caliburContract, err = types.NewAddressFromHex(s.CaliburHex)
	s.Require().NoError(err)

	before, err := s.eip7702.GetDelegation(s.T().Context(), nil, eip7702.NewGetDelegationRequest(s.account))
	s.Require().NoError(err)
	s.Require().NotEqual(eip7702.ContractCode, before.Kind, "account %s holds contract code", s.account)
	s.T().Logf("SetupSuite: account %s before delegation: %s (delegate %v)", s.account, before.Kind, before.Delegate)

	var accountNonceHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetTransactionCount("nonce", s.account.String(), rpc.BlockTagLatest, &accountNonceHex)))
	accountNonce, err := encoding.Hex.DecodeUint64(accountNonceHex)
	s.Require().NoError(err)
	delegation, err := eip7702.NewAuthorization(s.ChainID, s.caliburContract, accountNonce)
	s.Require().NoError(err)
	s.Require().NoError(delegation.Sign(s.accountKey))

	delegateCfg := tx.NewSetCodeTxConfigurator(nil, nil, nil, nil, []core.Authorization{*delegation}).
		WithGasLimitBuffer(s.LimitBuffer)
	var delegateTmpl tx.Template = delegateCfg
	if s.nodeInterface != nil {
		delegateTmpl = nodeinterface.NewSetCodeTemplate(s.nodeInterface, delegateCfg)
	}
	delegateTx, err := bind.Transact(s.T().Context(), s.client, bind.NewTransactOptions(s.signer, delegateTmpl), s.feeRecipient, nil)
	s.Require().NoError(err)
	delegateHash, err := delegateTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, delegateTx.MaxFee())
	s.mu.Unlock()
	delegateReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, delegateHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(delegateReceipt.Status, "account delegation reverted")

	var after *eip7702.AccountCode
	s.Require().Eventually(func() bool {
		after, err = s.eip7702.GetDelegation(s.T().Context(), bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(delegateReceipt.BlockNumber)), eip7702.NewGetDelegationRequest(s.account))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "account code not readable at the delegation block")
	s.Require().Equal(eip7702.DelegatedCode, after.Kind)
	s.Require().True(s.caliburContract.Equal(after.Delegate), "account %s delegates to %s, want Calibur %s", s.account, after.Delegate, s.caliburContract)
	s.authorities = append(s.authorities, s.accountKey)
	s.T().Logf("SetupSuite: delegated account %s to Calibur %s (authorization nonce %d, tx %s, block %d)", s.account, s.caliburContract, accountNonce, delegateHash, delegateReceipt.BlockNumber)

	var reportedDomain *erc5267.EIP712Domain
	domainDeadline := time.Now().Add(20 * time.Second)
	for {
		reportedDomain, err = s.calibur.EIP712Domain(s.T().Context(), bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(delegateReceipt.BlockNumber)), erc5267.NewEIP712DomainRequest(s.account))
		if err == nil || time.Now().After(domainDeadline) {
			break
		}
		time.Sleep(s.ReceiptPollInterval)
	}
	s.Require().NoError(err)
	s.accountDomain, err = reportedDomain.Domain()
	s.Require().NoError(err)
	s.T().Logf("SetupSuite: account %s Calibur domain %q %q chainId %s salt %s (read from storage, which survives re-delegation)", s.account, s.accountDomain.Name, s.accountDomain.Version, s.accountDomain.ChainID, s.accountDomain.Salt)

	names := [3]string{"evmkit universal router test token A", "evmkit universal router test token B", "evmkit universal router test token C"}
	symbols := [3]string{"EVURA", "EVURB", "EVURC"}
	tokens := [3]*types.Address{}
	tokenMintFn := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil)

	for i := range 3 {
		var salt [32]byte
		copy(salt[:], core.Keccak256(fmt.Appendf(nil, "%s-%d", runtime, i)).Bytes())

		deployment := deploy.NewDeterministicContractDeployment(
			deploy.NewContractDeployment(bytecode, s.Constructor.Inputs, []any{names[i], symbols[i], uint8(18)}),
			salt,
		)

		tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
			WithBaseFeeMultiplier(150).
			WithGasLimitBuffer(s.LimitBuffer)

		deployTx, err := s.deployer.Deploy(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), deploy.NewCreate2Request(s.nicks, deployment))
		s.Require().NoError(err)
		hash, err := deployTx.Hash()
		s.Require().NoError(err)
		s.mu.Lock()
		s.totalFee.Add(s.totalFee, deployTx.MaxFee())
		s.mu.Unlock()

		receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "deploy transaction reverted")

		token, err := s.deployer.DeployAddress(deploy.NewCreate2Request(s.nicks, deployment))
		s.Require().NoError(err)
		tokens[i] = token

		s.Require().Eventually(func() bool {
			var codeHex string
			if err := s.client.Call(s.T().Context(), rpc.ETHGetCode("code", token.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
				return false
			}
			code, err := encoding.Hex.Decode(codeHex)
			return err == nil && len(code) > 0
		}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed token %s", token)
		s.T().Logf("SetupSuite: deployed token %s %s (nonce %d, tx %s, block %d)", symbols[i], token, deployTx.AddressNonce(), hash, receipt.BlockNumber)

		calldata, err := tokenMintFn.EncodeCall(s.from, s.MintValue)
		s.Require().NoError(err)

		mintTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
			WithBaseFeeMultiplier(150).
			WithGasLimitBuffer(s.LimitBuffer)
		mintTx, err := bind.Transact(s.T().Context(), s.client, bind.NewTransactOptions(s.signer, mintTmpl), token, calldata)
		s.Require().NoError(err)
		mintHash, err := mintTx.Hash()
		s.Require().NoError(err)
		s.mu.Lock()
		s.totalFee.Add(s.totalFee, mintTx.MaxFee())
		s.mu.Unlock()

		mintReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, mintHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(mintReceipt.Status, "mint transaction reverted")
		s.T().Logf("SetupSuite: minted %s %s to %s (tx %s)", s.MintValue, symbols[i], s.from, mintHash)

		accountMintData, err := tokenMintFn.EncodeCall(s.account, s.MintValue)
		s.Require().NoError(err)
		accountMintTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
		accountMintTx, err := bind.Transact(s.T().Context(), s.client, bind.NewTransactOptions(s.signer, accountMintTmpl), token, accountMintData)
		s.Require().NoError(err)
		accountMintHash, err := accountMintTx.Hash()
		s.Require().NoError(err)
		s.mu.Lock()
		s.totalFee.Add(s.totalFee, accountMintTx.MaxFee())
		s.mu.Unlock()
		accountMintReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, accountMintHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(accountMintReceipt.Status, "account mint transaction reverted")
		s.T().Logf("SetupSuite: fee payer minted %s %s to account %s (tx %s)", s.MintValue, symbols[i], s.account, accountMintHash)

		for _, spender := range []*types.Address{s.poolModifyLiquidityTest, s.permit2Contract} {
			approveTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
			approveTx, err := s.erc20.Approve(s.T().Context(), bind.NewTransactOptions(s.signer, approveTmpl), erc20.NewApproveRequest(token, spender, s.MintValue))
			s.Require().NoError(err)
			approveHash, err := approveTx.Hash()
			s.Require().NoError(err)
			s.mu.Lock()
			s.totalFee.Add(s.totalFee, approveTx.MaxFee())
			s.mu.Unlock()

			approveReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(approveReceipt.Status, "approve transaction reverted")
			s.T().Logf("SetupSuite: approved %s for %s (tx %s)", spender, symbols[i], approveHash)
		}
	}

	s.currency0, s.currency1 = tokens[0], tokens[1]
	if s.currency0.Big().Cmp(s.currency1.Big()) > 0 {
		s.currency0, s.currency1 = s.currency1, s.currency0
	}
	s.currency2 = tokens[2]
	s.T().Logf("SetupSuite: sorted currency0=%s currency1=%s, multi-hop currency2=%s", s.currency0, s.currency1, s.currency2)

	s.key = v4.NewPoolKey(s.currency0, s.currency1, big.NewInt(3000), big.NewInt(60), types.ZeroAddress())
	key2Currency0, key2Currency1 := s.currency0, s.currency2
	if key2Currency0.Big().Cmp(key2Currency1.Big()) > 0 {
		key2Currency0, key2Currency1 = key2Currency1, key2Currency0
	}
	s.key2 = v4.NewPoolKey(key2Currency0, key2Currency1, big.NewInt(3000), big.NewInt(60), types.ZeroAddress())
	sqrtPriceX96 := new(big.Int).Lsh(big.NewInt(1), 96)
	modifyLiquidityTestFn := abi.NewFunction("modifyLiquidity", abi.NewTypes(poolKeyTuple, abi.Tuple(abi.Int24, abi.Int24, abi.Int256, abi.Bytes32), abi.Bytes, abi.Bool, abi.Bool), abi.NewTypes(abi.Bytes32))
	var liquiditySalt [32]byte

	for _, key := range []*v4.PoolKey{s.key, s.key2} {
		initTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
		initTx, err := s.universalRouter.Execute(s.T().Context(), bind.NewTransactOptions(s.signer, initTmpl), NewExecuteRequest(s.router, NewPlanner().Append(NewV4InitializePoolInput(key, sqrtPriceX96)), big.NewInt(time.Now().Add(10*time.Minute).Unix()), nil))
		s.Require().NoError(err)
		initHash, err := initTx.Hash()
		s.Require().NoError(err)
		s.mu.Lock()
		s.totalFee.Add(s.totalFee, initTx.MaxFee())
		s.mu.Unlock()

		initReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, initHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(initReceipt.Status, "V4_INITIALIZE_POOL transaction reverted")

		inits, err := v4.ExtractInitialize(initReceipt.Logs)
		s.Require().NoError(err)
		s.Require().Len(inits, 1)
		s.Require().True(inits[0].Contract.Equal(s.poolManagerContract))
		s.Require().True(inits[0].Currency0.Equal(key.Currency0))
		s.Require().True(inits[0].Currency1.Equal(key.Currency1))
		s.Require().Zero(sqrtPriceX96.Cmp(inits[0].SqrtPriceX96))
		s.T().Logf("SetupSuite: initialized pool %s/%s via UniversalRouter V4_INITIALIZE_POOL (tx %s, block %d)", key.Currency0, key.Currency1, initHash, initReceipt.BlockNumber)

		calldata, err := modifyLiquidityTestFn.EncodeCall(
			[]any{key.Currency0, key.Currency1, key.Fee, key.TickSpacing, key.Hooks},
			[]any{big.NewInt(-600), big.NewInt(600), s.LiquidityDelta, liquiditySalt[:]},
			[]byte{}, false, false,
		)
		s.Require().NoError(err)

		var liquidityTx core.Transaction
		var liquidityHash *types.Hash
		s.Require().Eventually(func() bool {
			liquidityTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
			liquidityTx, err = bind.Transact(s.T().Context(), s.client, bind.NewTransactOptions(s.signer, liquidityTmpl), s.poolModifyLiquidityTest, calldata)
			if err == nil {
				liquidityHash, err = liquidityTx.Hash()
			}
			return err == nil || liquidityTx != nil
		}, 20*time.Second, s.ReceiptPollInterval, "pool still not initialized on the estimating node")
		s.Require().NoError(err)
		s.mu.Lock()
		s.totalFee.Add(s.totalFee, liquidityTx.MaxFee())
		s.mu.Unlock()

		liquidityReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, liquidityHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(liquidityReceipt.Status, "modifyLiquidity transaction reverted")
		s.T().Logf("SetupSuite: added liquidity %s in [-600, 600] to %s/%s (tx %s, block %d)", s.LiquidityDelta, key.Currency0, key.Currency1, liquidityHash, liquidityReceipt.BlockNumber)
	}

	s.nativeKey = v4.NewPoolKey(types.ZeroAddress(), s.currency0, big.NewInt(3000), big.NewInt(60), types.ZeroAddress())

	nativeInitTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	nativeInitTx, err := s.universalRouter.Execute(s.T().Context(), bind.NewTransactOptions(s.signer, nativeInitTmpl), NewExecuteRequest(s.router, NewPlanner().Append(NewV4InitializePoolInput(s.nativeKey, sqrtPriceX96)), big.NewInt(time.Now().Add(10*time.Minute).Unix()), nil))
	s.Require().NoError(err)
	nativeInitHash, err := nativeInitTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, nativeInitTx.MaxFee())
	s.mu.Unlock()

	nativeInitReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, nativeInitHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(nativeInitReceipt.Status, "native V4_INITIALIZE_POOL transaction reverted")
	s.T().Logf("SetupSuite: initialized native pool ETH/%s via UniversalRouter (tx %s, block %d)", s.currency0, nativeInitHash, nativeInitReceipt.BlockNumber)

	nativeCalldata, err := modifyLiquidityTestFn.EncodeCall(
		[]any{s.nativeKey.Currency0, s.nativeKey.Currency1, s.nativeKey.Fee, s.nativeKey.TickSpacing, s.nativeKey.Hooks},
		[]any{big.NewInt(-600), big.NewInt(600), s.NativeLiquidityDelta, liquiditySalt[:]},
		[]byte{}, false, false,
	)
	s.Require().NoError(err)

	var nativeLiquidityTx core.Transaction
	var nativeLiquidityHash *types.Hash
	s.Require().Eventually(func() bool {
		nativeLiquidityTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
		nativeLiquidityTx, err = bind.Transact(s.T().Context(), s.client, bind.NewTransactOptions(s.signer, nativeLiquidityTmpl).WithValue(s.NativeLiquidityValue), s.poolModifyLiquidityTest, nativeCalldata)
		if err == nil {
			nativeLiquidityHash, err = nativeLiquidityTx.Hash()
		}
		return err == nil || nativeLiquidityTx != nil
	}, 20*time.Second, s.ReceiptPollInterval, "native pool still not initialized on the estimating node")
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, nativeLiquidityTx.MaxFee())
	s.mu.Unlock()

	nativeLiquidityReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, nativeLiquidityHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(nativeLiquidityReceipt.Status, "native modifyLiquidity transaction reverted")
	s.T().Logf("SetupSuite: added native liquidity %s with %s wei (tx %s, block %d)", s.NativeLiquidityDelta, s.NativeLiquidityValue, nativeLiquidityHash, nativeLiquidityReceipt.BlockNumber)

	if s.V3FactoryHex != "" && s.NFPMHex != "" {
		v3FactoryContract, err := types.NewAddressFromHex(s.V3FactoryHex)
		s.Require().NoError(err)
		nfpmContract, err := types.NewAddressFromHex(s.NFPMHex)
		s.Require().NoError(err)

		for _, token := range []*types.Address{s.currency0, s.currency1, s.currency2} {
			approveTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)
			approveTmpl.WithGasLimitBuffer(s.LimitBuffer)
			approveTx, err := s.erc20.Approve(s.T().Context(), bind.NewTransactOptions(s.signer, approveTmpl), erc20.NewApproveRequest(token, nfpmContract, s.MintValue))
			s.Require().NoError(err)
			approveHash, err := approveTx.Hash()
			s.Require().NoError(err)
			s.mu.Lock()
			s.totalFee.Add(s.totalFee, approveTx.MaxFee())
			s.mu.Unlock()

			approveReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(approveReceipt.Status, "NFPM approve transaction reverted")
		}

		nfpm := v3.NewNFPM(s.client)
		for i, pair := range [][2]*types.Address{{s.currency0, s.currency1}, {key2Currency0, key2Currency1}} {
			var pool *types.Address
			createTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
			createTx, err := nfpm.CreateAndInitializePoolIfNecessary(s.T().Context(), bind.NewTransactOptions(s.signer, createTmpl), v3.NewCreateAndInitializePoolIfNecessaryRequest(nfpmContract, pair[0], pair[1], big.NewInt(3000), sqrtPriceX96))
			s.Require().NoError(err)
			createHash, err := createTx.Hash()
			s.Require().NoError(err)
			s.mu.Lock()
			s.totalFee.Add(s.totalFee, createTx.MaxFee())
			s.mu.Unlock()

			createReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, createHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(createReceipt.Status, "createAndInitializePoolIfNecessary transaction reverted")

			mintParams := v3.NewMintParams(pair[0], pair[1], big.NewInt(3000), big.NewInt(-887220), big.NewInt(887220), s.V3LiquidityAmount, s.V3LiquidityAmount, big.NewInt(0), big.NewInt(0), s.from, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
			var mintTx core.Transaction
			var mintHash *types.Hash
			s.Require().Eventually(func() bool {
				mintTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)
				mintTmpl.WithGasLimitBuffer(s.LimitBuffer)
				mintTx, err = nfpm.Mint(s.T().Context(), bind.NewTransactOptions(s.signer, mintTmpl), v3.NewNFPMMintRequest(nfpmContract, mintParams, nil))
				if err == nil {
					mintHash, err = mintTx.Hash()
				}
				return err == nil || mintTx != nil
			}, 20*time.Second, s.ReceiptPollInterval, "V3 pool still not initialized on the estimating node")
			s.Require().NoError(err)
			s.mu.Lock()
			s.totalFee.Add(s.totalFee, mintTx.MaxFee())
			s.mu.Unlock()

			mintReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, mintHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(mintReceipt.Status, "NFPM mint transaction reverted")

			s.Require().Eventually(func() bool {
				pool, err = v3.NewFactory(s.client).GetPool(s.T().Context(), nil, v3.NewGetPoolRequest(v3FactoryContract, pair[0], pair[1], big.NewInt(3000)))
				return err == nil && !pool.Equal(types.ZeroAddress())
			}, 20*time.Second, s.ReceiptPollInterval, "V3 pool not visible on the factory")
			s.T().Logf("SetupSuite: V3 pool %s for %s/%s full-range liquidity %s/%s (tx %s, block %d)", pool, pair[0], pair[1], s.V3LiquidityAmount, s.V3LiquidityAmount, mintHash, mintReceipt.BlockNumber)
			if i == 0 {
				s.v3Pool = pool
			} else {
				s.v3Pool2 = pool
			}
		}
	}

	if s.V2FactoryHex != "" {
		v2FactoryContract, err := types.NewAddressFromHex(s.V2FactoryHex)
		s.Require().NoError(err)

		var routerCodeHex string
		s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetCode("code", s.router.String(), rpc.BlockTagLatest, &routerCodeHex)))
		if !strings.Contains(strings.ToLower(routerCodeHex), strings.ToLower(strings.TrimPrefix(v2FactoryContract.String(), "0x"))) {
			s.T().Logf("SetupSuite: V2 factory %s is not the one UniversalRouter %s is bound to; V2 tests will skip", v2FactoryContract, s.router)
		} else {
			for i, pair := range [][2]*types.Address{{s.currency0, s.currency1}, {s.currency0, s.currency2}} {
				createTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)
				createTmpl.WithGasLimitBuffer(s.LimitBuffer)
				createTx, err := v2.NewFactory(s.client).CreatePair(s.T().Context(), bind.NewTransactOptions(s.signer, createTmpl), v2.NewCreatePairRequest(v2FactoryContract, pair[0], pair[1]))
				s.Require().NoError(err)
				createHash, err := createTx.Hash()
				s.Require().NoError(err)
				s.mu.Lock()
				s.totalFee.Add(s.totalFee, createTx.MaxFee())
				s.mu.Unlock()

				createReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, createHash, s.ReceiptPollInterval, s.ReceiptTimeout)
				s.Require().NoError(err)
				s.Require().True(createReceipt.Status, "createPair transaction reverted")

				created, err := v2.ExtractPairCreated(createReceipt.Logs)
				s.Require().NoError(err)
				s.Require().Len(created, 1)
				pairAddress := created[0].Pair

				for _, token := range pair {
					transferTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
					transferTx, err := s.erc20.Transfer(s.T().Context(), bind.NewTransactOptions(s.signer, transferTmpl), erc20.NewTransferRequest(token, pairAddress, s.V2LiquidityAmount))
					s.Require().NoError(err)
					transferHash, err := transferTx.Hash()
					s.Require().NoError(err)
					s.mu.Lock()
					s.totalFee.Add(s.totalFee, transferTx.MaxFee())
					s.mu.Unlock()

					transferReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, transferHash, s.ReceiptPollInterval, s.ReceiptTimeout)
					s.Require().NoError(err)
					s.Require().True(transferReceipt.Status, "transfer to pair reverted")
				}

				var mintTx core.Transaction
				var mintHash *types.Hash
				s.Require().Eventually(func() bool {
					mintTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)
					mintTmpl.WithGasLimitBuffer(s.LimitBuffer)
					mintTx, err = v2.NewPair(s.client).Mint(s.T().Context(), bind.NewTransactOptions(s.signer, mintTmpl), v2.NewMintRequest(pairAddress, s.from))
					if err == nil {
						mintHash, err = mintTx.Hash()
					}
					return err == nil || mintTx != nil
				}, 20*time.Second, s.ReceiptPollInterval, "pair transfers still not visible on the estimating node")
				s.Require().NoError(err)
				s.mu.Lock()
				s.totalFee.Add(s.totalFee, mintTx.MaxFee())
				s.mu.Unlock()

				mintReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, mintHash, s.ReceiptPollInterval, s.ReceiptTimeout)
				s.Require().NoError(err)
				s.Require().True(mintReceipt.Status, "pair mint transaction reverted")
				s.T().Logf("SetupSuite: V2 pair %s for %s/%s reserves %s/%s (tx %s, block %d)", pairAddress, pair[0], pair[1], s.V2LiquidityAmount, s.V2LiquidityAmount, mintHash, mintReceipt.BlockNumber)
				if i == 0 {
					s.v2Pair = pairAddress
				} else {
					s.v2Pair2 = pairAddress
				}
			}
		}
	}
}

func (s *UniversalRouterSuite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(context.Background(), s.Timeout)
	defer cancel()

	if s.account != nil && s.caliburContract != nil {
		var nativeHex string
		s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("native", s.account.String(), rpc.BlockTagLatest, &nativeHex)))
		native, err := encoding.Hex.DecodeBig(nativeHex)
		s.Require().NoError(err)
		code, err := s.eip7702.GetDelegation(ctx, nil, eip7702.NewGetDelegationRequest(s.account))
		s.Require().NoError(err)
		s.T().Logf("TearDownSuite: account %s holds %s wei, code %s (delegate %v)", s.account, native, code.Kind, code.Delegate)

		if native.Sign() > 0 && code.Kind == eip7702.DelegatedCode && s.caliburContract.Equal(code.Delegate) && s.accountDomain != nil {
			seq, err := s.calibur.GetSeq(ctx, nil, calibur.NewGetSeqRequest(s.account, big.NewInt(0)))
			s.Require().NoError(err)
			nonce, err := calibur.PackNonce(big.NewInt(0), seq.Uint64())
			s.Require().NoError(err)
			sweepCall := calibur.NewSignedBatchedCall(*calibur.NewBatchedCall([]erc7821.Call{*erc7821.NewCall(s.from, native, nil)}, true), nonce, calibur.RootKeyHash, s.from, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
			sig, err := sweepCall.Sign(s.accountDomain, s.accountKey)
			s.Require().NoError(err)
			wrapped, err := calibur.WrapSignature(sig.LegacyBytes(), nil)
			s.Require().NoError(err)

			sweepTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
			sweepTx, err := s.calibur.ExecuteSigned(ctx, bind.NewTransactOptions(s.signer, sweepTmpl), calibur.NewExecuteSignedRequest(s.account, sweepCall, wrapped))
			s.Require().NoError(err)
			sweepHash, err := sweepTx.Hash()
			s.Require().NoError(err)
			s.mu.Lock()
			s.totalFee.Add(s.totalFee, sweepTx.MaxFee())
			s.mu.Unlock()
			sweepReceipt, err := tx.WaitForReceipt(ctx, s.client, sweepHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(sweepReceipt.Status, "native sweep to the fee payer reverted")

			var leftHex string
			s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("native", s.account.String(), encoding.Hex.EncodeUint64(sweepReceipt.BlockNumber), &leftHex)))
			s.Require().Equal("0x0", leftHex, "account still holds native ETH after the sweep")
			s.T().Logf("TearDownSuite: account %s returned %s wei to fee payer %s via Calibur seq %s (tx %s, block %d, gas %d)", s.account, native, s.from, seq, sweepHash, sweepReceipt.BlockNumber, sweepReceipt.GasUsed)
		}
	}

	if len(s.authorities) > 0 {
		revocations := make([]core.Authorization, len(s.authorities))
		for i, authorityKey := range s.authorities {
			authority := core.PubkeyToAddress(authorityKey.PublicKey())
			var nonceHex string
			s.Require().NoError(s.client.Call(ctx, rpc.ETHGetTransactionCount("nonce", authority.String(), rpc.BlockTagLatest, &nonceHex)))
			nonce, err := encoding.Hex.DecodeUint64(nonceHex)
			s.Require().NoError(err)
			revocation, err := eip7702.NewRevocation(s.ChainID, nonce)
			s.Require().NoError(err)
			s.Require().NoError(revocation.Sign(authorityKey))
			revocations[i] = *revocation
		}

		revokeCfg := tx.NewSetCodeTxConfigurator(nil, nil, nil, nil, revocations).
			WithGasLimitBuffer(s.LimitBuffer)
		var revokeTmpl tx.Template = revokeCfg
		if s.nodeInterface != nil {
			revokeTmpl = nodeinterface.NewSetCodeTemplate(s.nodeInterface, revokeCfg)
		}
		revokeTx, err := bind.Transact(ctx, s.client, bind.NewTransactOptions(s.signer, revokeTmpl), s.feeRecipient, nil)
		s.Require().NoError(err)
		revokeHash, err := revokeTx.Hash()
		s.Require().NoError(err)
		s.mu.Lock()
		s.totalFee.Add(s.totalFee, revokeTx.MaxFee())
		s.mu.Unlock()
		revokeReceipt, err := tx.WaitForReceipt(ctx, s.client, revokeHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(revokeReceipt.Status, "revocation transaction reverted")
		s.T().Logf("TearDownSuite: revoked %d delegations (tx %s)", len(revocations), revokeHash)
	}

	if s.currency0 != nil && s.currency1 != nil {
		tokenBurnFn := abi.NewFunction("burn", abi.NewTypes(abi.Address, abi.Uint256), nil)

		holders := []*types.Address{s.from, s.feeRecipient}
		for _, authorityKey := range s.authorities {
			holders = append(holders, core.PubkeyToAddress(authorityKey.PublicKey()))
		}
		for _, holder := range holders {
			balances, err := s.erc20.AddressBalances(ctx, nil, erc20.NewAddressBalancesRequest(s.multicall, holder, []types.Address{*s.currency0, *s.currency1}, false))
			s.Require().NoError(err)

			var lastBlock uint64
			for _, tb := range balances.Tokens {
				if tb.Amount == nil || tb.Amount.Sign() == 0 {
					continue
				}

				calldata, err := tokenBurnFn.EncodeCall(holder, tb.Amount)
				s.Require().NoError(err)

				burnTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
				burnTx, err := bind.Transact(ctx, s.client, bind.NewTransactOptions(s.signer, burnTmpl), tb.Token, calldata)
				s.Require().NoError(err)
				burnHash, err := burnTx.Hash()
				s.Require().NoError(err)
				s.mu.Lock()
				s.totalFee.Add(s.totalFee, burnTx.MaxFee())
				s.mu.Unlock()

				burnReceipt, err := tx.WaitForReceipt(ctx, s.client, burnHash, s.ReceiptPollInterval, s.ReceiptTimeout)
				s.Require().NoError(err)
				s.Require().True(burnReceipt.Status, "burn transaction reverted")
				lastBlock = max(lastBlock, burnReceipt.BlockNumber)

				s.T().Logf("TearDownSuite: burned %s of %s from %s (tx %s, block %d, gas %d)", tb.Amount, tb.Token, holder, burnHash, burnReceipt.BlockNumber, burnReceipt.GasUsed)
			}

			if lastBlock == 0 {
				continue
			}

			var remaining *erc20.AddressBalances
			s.Require().Eventually(func() bool {
				remaining, err = s.erc20.AddressBalances(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(lastBlock)), erc20.NewAddressBalancesRequest(s.multicall, holder, []types.Address{*s.currency0, *s.currency1}, false))
				return err == nil
			}, 20*time.Second, s.ReceiptPollInterval, "balances not readable after burning")
			for _, tb := range remaining.Tokens {
				s.Require().Zero(tb.Amount.Sign(), "%s still holds %s of %s after burning", holder, tb.Amount, tb.Token)
			}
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

		s.T().Logf("UniversalRouterSuite total fee spent: %s %s", decimal, s.NativeSymbol)
	}
}

func (s *UniversalRouterSuite) Test01InitializePoolAgainMapsExecutionFailed() {
	sqrtPriceX96 := new(big.Int).Lsh(big.NewInt(1), 96)

	err := s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.router, NewPlanner().Append(NewV4InitializePoolInput(s.key, sqrtPriceX96)), nil, nil))
	s.Require().Error(err)
	s.Require().ErrorIs(err, ErrExecutionFailed)
	s.Require().ErrorIs(err, v4.ErrPoolAlreadyInitialized)
	s.Require().NotErrorIs(err, ErrUnknown)

	failed, ok := errors.AsType[*ExecutionFailedError](err)
	s.Require().True(ok)
	s.Require().Zero(failed.CommandIndex.Sign())

	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(ok)
	s.Require().NotEmpty(rpcErr.Data)

	allowRevertErr := s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.router, NewPlanner().AppendAllowRevert(NewV4InitializePoolInput(s.key, sqrtPriceX96)), nil, nil))
	s.Require().NoError(allowRevertErr)

	s.T().Logf("UniversalRouter Test01InitializePoolAgainMapsExecutionFailed Result")
	s.T().Logf("\tError: %s", err)
	s.T().Logf("\tCommandIndex: %s, Message: 0x%x", failed.CommandIndex, failed.Message)
}

func (s *UniversalRouterSuite) Test02WrapUnwrapRoundTrip() {
	plan := NewPlanner().Append(NewWrapETHInput(AddressThis(), s.WrapAmount)).Append(NewUnwrapWETHInput(MsgSender(), s.WrapAmount))

	s.Require().NoError(s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.router, plan, nil, s.WrapAmount)))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.universalRouter.Execute(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), NewExecuteRequest(s.router, plan, big.NewInt(time.Now().Add(10*time.Minute).Unix()), s.WrapAmount))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test02WrapUnwrapRoundTrip: sent execute (nonce %d, maxFee %s), tx %s", sentTx.AddressNonce(), sentTx.MaxFee(), hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "execute transaction reverted")

	deposits, err := weth.ExtractDeposits(receipt.Logs)
	s.Require().NoError(err)
	withdrawals, err := weth.ExtractWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	wethTransfers, err := weth.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	var wrapped, unwrapped []*big.Int
	for _, d := range deposits {
		if d.Contract.Equal(s.wethContract) && d.Dst.Equal(s.router) {
			wrapped = append(wrapped, d.Wad)
		}
	}
	for _, w := range withdrawals {
		if w.Contract.Equal(s.wethContract) && w.Src.Equal(s.router) {
			unwrapped = append(unwrapped, w.Wad)
		}
	}
	for _, tr := range wethTransfers {
		if tr.Contract.Equal(s.wethContract) && tr.From.IsZero() && tr.To.Equal(s.router) {
			wrapped = append(wrapped, tr.Value)
		}
		if tr.Contract.Equal(s.wethContract) && tr.From.Equal(s.router) && tr.To.IsZero() {
			unwrapped = append(unwrapped, tr.Value)
		}
	}
	s.Require().Len(wrapped, 1)
	s.Require().Zero(s.WrapAmount.Cmp(wrapped[0]))
	s.Require().Len(unwrapped, 1)
	s.Require().GreaterOrEqual(unwrapped[0].Cmp(s.WrapAmount), 0)

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	var routerWETH *big.Int
	s.Require().Eventually(func() bool {
		routerWETH, err = s.erc20.BalanceOf(s.T().Context(), atBlock, erc20.NewBalanceOfRequest(s.wethContract, s.router))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "WETH balance not readable at the receipt block")
	s.Require().Zero(routerWETH.Sign(), "router kept WETH after the round trip")

	s.T().Logf("UniversalRouter Test02WrapUnwrapRoundTrip Result")
	s.T().Logf("\tWrapped/Unwrapped: %s / %s", wrapped[0], unwrapped[0])
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *UniversalRouterSuite) Test03Permit2PermitAndV4SwapExactInSingle() {
	allowance, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency0, s.router))
	s.Require().NoError(err)

	expiration := big.NewInt(time.Now().Add(time.Hour).Unix())
	permitSingle := permit2.NewPermitSingle(permit2.NewPermitDetails(s.currency0, s.PermitAmount, expiration, allowance.Nonce), s.router, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	sig, err := permitSingle.Sign(permit2.NewDomain(s.ChainID, s.permit2Contract), s.signer)
	s.Require().NoError(err)

	actions := v4.NewPlanner()
	s.Require().NoError(actions.AppendSwapExactInSingle(v4.NewExactInputSingleParams(s.key, true, s.SwapAmountIn, big.NewInt(1), big.NewInt(0), []byte{})))
	s.Require().NoError(actions.AppendSettleAll(s.currency0, s.SwapAmountIn))
	s.Require().NoError(actions.AppendTakeAll(s.currency1, big.NewInt(1)))

	plan := NewPlanner().
		Append(NewPermit2PermitInput(permitSingle, sig.LegacyBytes())).
		Append(NewV4SwapInputFromPlanner(actions))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.universalRouter.Execute(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), NewExecuteRequest(s.router, plan, big.NewInt(time.Now().Add(10*time.Minute).Unix()), nil))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test03Permit2PermitAndV4SwapExactInSingle: sent execute (nonce %d, maxFee %s), tx %s", sentTx.AddressNonce(), sentTx.MaxFee(), hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "execute transaction reverted")

	swaps, err := v4.ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().True(swaps[0].Contract.Equal(s.poolManagerContract))
	s.Require().True(swaps[0].Sender.Equal(s.router))
	s.Require().Zero(new(big.Int).Neg(s.SwapAmountIn).Cmp(swaps[0].Amount0), "amount0 should equal the exact input specified")
	s.Require().Positive(swaps[0].Amount1.Sign())

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	beforeAt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))

	var after *erc20.AddressBalances
	s.Require().Eventually(func() bool {
		after, err = s.erc20.AddressBalances(s.T().Context(), atBlock, erc20.NewAddressBalancesRequest(s.multicall, s.from, []types.Address{*s.currency0, *s.currency1}, false))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "balances not readable at the receipt block")
	before, err := s.erc20.AddressBalances(s.T().Context(), beforeAt, erc20.NewAddressBalancesRequest(s.multicall, s.from, []types.Address{*s.currency0, *s.currency1}, false))
	s.Require().NoError(err)

	s.Require().Zero(new(big.Int).Add(before.Tokens[0].Amount, swaps[0].Amount0).Cmp(after.Tokens[0].Amount), "currency0 balance didn't move by exactly amount0")
	s.Require().Zero(new(big.Int).Add(before.Tokens[1].Amount, swaps[0].Amount1).Cmp(after.Tokens[1].Amount), "currency1 balance didn't move by exactly amount1")

	allowanceAfter, err := s.permit2.Allowance(s.T().Context(), atBlock, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency0, s.router))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(s.PermitAmount, s.SwapAmountIn).Cmp(allowanceAfter.Amount))
	s.Require().Zero(expiration.Cmp(allowanceAfter.Expiration))
	s.Require().Zero(new(big.Int).Add(allowance.Nonce, big.NewInt(1)).Cmp(allowanceAfter.Nonce))

	var minedTx core.TransactionInfo
	s.Require().Eventually(func() bool {
		return s.client.Call(s.T().Context(), rpc.ETHGetTransactionByHash("tx", hash.String(), &minedTx)) == nil && minedTx.Mined()
	}, 20*time.Second, s.ReceiptPollInterval, "mined transaction not readable")
	decoded, err := DecodeExecuteCall(minedTx.Input)
	s.Require().NoError(err)
	s.Require().Nil(decoded.Signed)
	s.Require().NotNil(decoded.Deadline)
	wantCommands, wantInputs, err := plan.Encode()
	s.Require().NoError(err)
	gotCommands, gotInputs, err := decoded.Plan.Encode()
	s.Require().NoError(err)
	s.Require().Equal(wantCommands, gotCommands)
	s.Require().Equal(wantInputs, gotInputs)
	s.Require().Len(decoded.Plan.Steps, 2)
	s.Require().Equal(CommandPermit2Permit, decoded.Plan.Steps[0].Input.Command())
	s.Require().Equal(CommandV4Swap, decoded.Plan.Steps[1].Input.Command())
	decodedPermit, ok := decoded.Plan.Steps[0].Input.(*Permit2PermitInput)
	s.Require().True(ok)
	s.Require().Equal(sig.LegacyBytes(), decodedPermit.Signature)

	s.T().Logf("UniversalRouter Test03Permit2PermitAndV4SwapExactInSingle Result")
	s.T().Logf("\tAmount0/Amount1: %s / %s", swaps[0].Amount0, swaps[0].Amount1)
	s.T().Logf("\tPermit2 allowance: amount %s, nonce %s -> %s", allowanceAfter.Amount, allowance.Nonce, allowanceAfter.Nonce)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *UniversalRouterSuite) Test04Permit2PermitBatchAndV4SwapExactOutSingle() {
	allowance0, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency0, s.router))
	s.Require().NoError(err)
	allowance1, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency1, s.router))
	s.Require().NoError(err)

	expiration := big.NewInt(time.Now().Add(time.Hour).Unix())
	permitBatch := permit2.NewPermitBatch([]permit2.PermitDetails{
		*permit2.NewPermitDetails(s.currency0, s.PermitAmount, expiration, allowance0.Nonce),
		*permit2.NewPermitDetails(s.currency1, s.PermitAmount, expiration, allowance1.Nonce),
	}, s.router, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	sig, err := permitBatch.Sign(permit2.NewDomain(s.ChainID, s.permit2Contract), s.signer)
	s.Require().NoError(err)

	actions := v4.NewPlanner()
	s.Require().NoError(actions.AppendSwapExactOutSingle(v4.NewExactOutputSingleParams(s.key, false, s.SwapAmountOut, s.SwapAmountIn, big.NewInt(0), []byte{})))
	s.Require().NoError(actions.AppendSettleAll(s.currency1, s.SwapAmountIn))
	s.Require().NoError(actions.AppendTakeAll(s.currency0, s.SwapAmountOut))

	plan := NewPlanner().
		Append(NewPermit2PermitBatchInput(permitBatch, sig.LegacyBytes())).
		Append(NewV4SwapInputFromPlanner(actions))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.universalRouter.Execute(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), NewExecuteRequest(s.router, plan, big.NewInt(time.Now().Add(10*time.Minute).Unix()), nil))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test04Permit2PermitBatchAndV4SwapExactOutSingle: sent execute (nonce %d, maxFee %s), tx %s", sentTx.AddressNonce(), sentTx.MaxFee(), hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "execute transaction reverted")

	swaps, err := v4.ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().True(swaps[0].Sender.Equal(s.router))
	s.Require().Zero(s.SwapAmountOut.Cmp(swaps[0].Amount0), "amount0 should equal the exact output requested")
	s.Require().Negative(swaps[0].Amount1.Sign())
	s.Require().LessOrEqual(new(big.Int).Neg(swaps[0].Amount1).Cmp(s.SwapAmountIn), 0, "paid more than amountInMaximum")

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	var allowanceAfter1 *permit2.PackedAllowance
	s.Require().Eventually(func() bool {
		allowanceAfter1, err = s.permit2.Allowance(s.T().Context(), atBlock, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency1, s.router))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "allowance not readable at the receipt block")
	s.Require().Zero(new(big.Int).Add(s.PermitAmount, swaps[0].Amount1).Cmp(allowanceAfter1.Amount))
	s.Require().Zero(new(big.Int).Add(allowance1.Nonce, big.NewInt(1)).Cmp(allowanceAfter1.Nonce))

	allowanceAfter0, err := s.permit2.Allowance(s.T().Context(), atBlock, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency0, s.router))
	s.Require().NoError(err)
	s.Require().Zero(s.PermitAmount.Cmp(allowanceAfter0.Amount))
	s.Require().Zero(new(big.Int).Add(allowance0.Nonce, big.NewInt(1)).Cmp(allowanceAfter0.Nonce))

	s.T().Logf("UniversalRouter Test04Permit2PermitBatchAndV4SwapExactOutSingle Result")
	s.T().Logf("\tAmount0/Amount1: %s / %s", swaps[0].Amount0, swaps[0].Amount1)
	s.T().Logf("\tPermit2 allowance currency1: %s (nonce %s)", allowanceAfter1.Amount, allowanceAfter1.Nonce)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *UniversalRouterSuite) Test05SwapToRouterPayPortionAndSweep() {
	actions := v4.NewPlanner()
	s.Require().NoError(actions.AppendSwapExactInSingle(v4.NewExactInputSingleParams(s.key, true, s.SwapAmountIn, big.NewInt(1), big.NewInt(0), []byte{})))
	s.Require().NoError(actions.AppendSettleAll(s.currency0, s.SwapAmountIn))
	s.Require().NoError(actions.AppendTake(s.currency1, v4.AddressThis(), v4.OpenDelta()))

	plan := NewPlanner().
		Append(NewV4SwapInputFromPlanner(actions)).
		Append(NewPayPortionInput(s.currency1, s.feeRecipient, s.PortionBips)).
		Append(NewSweepInput(s.currency1, MsgSender(), big.NewInt(0)))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.universalRouter.Execute(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), NewExecuteRequest(s.router, plan, big.NewInt(time.Now().Add(10*time.Minute).Unix()), nil))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test05SwapToRouterPayPortionAndSweep: sent execute (nonce %d, maxFee %s), tx %s", sentTx.AddressNonce(), sentTx.MaxFee(), hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "execute transaction reverted")

	swaps, err := v4.ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	out := swaps[0].Amount1
	s.Require().Positive(out.Sign())
	fee := new(big.Int).Div(new(big.Int).Mul(out, s.PortionBips), big.NewInt(10_000))

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	beforeAt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))

	var recipientAfter *big.Int
	s.Require().Eventually(func() bool {
		recipientAfter, err = s.erc20.BalanceOf(s.T().Context(), atBlock, erc20.NewBalanceOfRequest(s.currency1, s.feeRecipient))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "balances not readable at the receipt block")
	recipientBefore, err := s.erc20.BalanceOf(s.T().Context(), beforeAt, erc20.NewBalanceOfRequest(s.currency1, s.feeRecipient))
	s.Require().NoError(err)
	userAfter, err := s.erc20.BalanceOf(s.T().Context(), atBlock, erc20.NewBalanceOfRequest(s.currency1, s.from))
	s.Require().NoError(err)
	userBefore, err := s.erc20.BalanceOf(s.T().Context(), beforeAt, erc20.NewBalanceOfRequest(s.currency1, s.from))
	s.Require().NoError(err)
	routerAfter, err := s.erc20.BalanceOf(s.T().Context(), atBlock, erc20.NewBalanceOfRequest(s.currency1, s.router))
	s.Require().NoError(err)

	s.Require().Zero(recipientBefore.Sign(), "fresh fee recipient held currency1 before the swap")
	s.Require().Zero(fee.Cmp(recipientAfter), "fee recipient didn't receive exactly the portion")
	s.Require().Zero(new(big.Int).Sub(out, fee).Cmp(new(big.Int).Sub(userAfter, userBefore)), "user didn't receive the swept remainder")
	s.Require().Zero(routerAfter.Sign(), "router kept currency1 after the sweep")

	s.T().Logf("UniversalRouter Test05SwapToRouterPayPortionAndSweep Result")
	s.T().Logf("\tOut: %s, portion (%s bips): %s, swept: %s", out, s.PortionBips, fee, new(big.Int).Sub(userAfter, userBefore))
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *UniversalRouterSuite) Test06SubPlanFailureNestsExecutionFailed() {
	huge := new(big.Int).Lsh(big.NewInt(1), 255)
	subPlan := NewPlanner().
		Append(NewBalanceCheckERC20Input(s.from, s.currency0, big.NewInt(0))).
		Append(NewBalanceCheckERC20Input(s.from, s.currency1, huge))
	plan := NewPlanner().
		Append(NewBalanceCheckERC20Input(s.from, s.currency0, big.NewInt(0))).
		Append(NewExecuteSubPlanInput(subPlan))

	err := s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.router, plan, nil, nil))
	s.Require().Error(err)
	s.Require().ErrorIs(err, ErrExecutionFailed)
	s.Require().ErrorIs(err, ErrBalanceTooLow)
	s.Require().NotErrorIs(err, ErrUnknown)
	s.Require().Contains(err.Error(), "execution failed: command 1: execution failed: command 1: balance too low")

	outer, ok := errors.AsType[*ExecutionFailedError](err)
	s.Require().True(ok)
	s.Require().Zero(big.NewInt(1).Cmp(outer.CommandIndex))

	allowRevertPlan := NewPlanner().
		Append(NewBalanceCheckERC20Input(s.from, s.currency0, big.NewInt(0))).
		AppendAllowRevert(NewExecuteSubPlanInput(subPlan))
	s.Require().NoError(s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.router, allowRevertPlan, nil, nil)))

	s.T().Logf("UniversalRouter Test06SubPlanFailureNestsExecutionFailed Result")
	s.T().Logf("\tError: %s", err)
}

func (s *UniversalRouterSuite) Test07V4SlippageMapsThroughRouter() {
	actions := v4.NewPlanner()
	s.Require().NoError(actions.AppendSwapExactInSingle(v4.NewExactInputSingleParams(s.key, true, s.SwapAmountIn, s.SwapAmountIn, big.NewInt(0), []byte{})))
	s.Require().NoError(actions.AppendSettleAll(s.currency0, s.SwapAmountIn))
	s.Require().NoError(actions.AppendTakeAll(s.currency1, big.NewInt(0)))
	plan := NewPlanner().Append(NewV4SwapInputFromPlanner(actions))

	err := s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.router, plan, nil, nil))
	s.Require().Error(err)
	s.Require().ErrorIs(err, v4.ErrV4TooLittleReceived)
	s.Require().NotErrorIs(err, ErrExecutionFailed)
	s.Require().NotErrorIs(err, ErrUnknown)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.universalRouter.Execute(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), NewExecuteRequest(s.router, plan, big.NewInt(time.Now().Add(10*time.Minute).Unix()), nil))
	s.Require().ErrorIs(err, v4.ErrV4TooLittleReceived)
	s.Require().Nil(sentTx)

	s.T().Logf("UniversalRouter Test07V4SlippageMapsThroughRouter Result")
	s.T().Logf("\tError: %s", err)
}

func (s *UniversalRouterSuite) Test08DeadlinePassedMaps() {
	plan := NewPlanner().Append(NewBalanceCheckERC20Input(s.from, s.currency0, big.NewInt(0)))

	err := s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.router, plan, big.NewInt(1), nil))
	s.Require().ErrorIs(err, ErrTransactionDeadlinePassed)
	s.Require().NotErrorIs(err, ErrUnknown)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.universalRouter.Execute(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), NewExecuteRequest(s.router, plan, big.NewInt(1), nil))
	s.Require().ErrorIs(err, ErrTransactionDeadlinePassed)
	s.Require().Nil(sentTx)

	s.Require().NoError(s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.router, plan, big.NewInt(time.Now().Add(10*time.Minute).Unix()), nil)))

	s.T().Logf("UniversalRouter Test08DeadlinePassedMaps Result")
	s.T().Logf("\tError: %s", err)
}

func (s *UniversalRouterSuite) Test09ExecuteSignedConsumesNonce() {
	var nonce, intent, data [32]byte
	copy(nonce[:], core.Keccak256(fmt.Appendf(nil, "%s-nonce-%d", s.Salt, time.Now().UnixNano())).Bytes())
	copy(intent[:], core.Keccak256([]byte("go-evmkit-universal-router-intent")).Bytes())
	copy(data[:], core.Keccak256([]byte("go-evmkit-universal-router-data")).Bytes())
	deadline := big.NewInt(time.Now().Add(10 * time.Minute).Unix())
	plan := NewPlanner().Append(NewWrapETHInput(AddressThis(), s.WrapAmount)).Append(NewUnwrapWETHInput(MsgSender(), s.WrapAmount))

	sig, err := NewExecuteSignedMessage(plan, intent, data, s.from, nonce, deadline).Sign(NewUniversalRouterDomain(s.ChainID, s.router), s.signer)
	s.Require().NoError(err)
	req := NewExecuteSignedRequest(s.router, plan, intent, data, true, nonce, sig.LegacyBytes(), deadline, s.WrapAmount)

	used, err := s.universalRouter.NoncesUsed(s.T().Context(), nil, NewNoncesUsedRequest(s.router, s.from, nonce))
	s.Require().NoError(err)
	s.Require().False(used)

	s.Require().NoError(s.universalRouter.CallExecuteSigned(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), req))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.universalRouter.ExecuteSigned(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), req)
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test09ExecuteSignedConsumesNonce: sent executeSigned (nonce %d, maxFee %s), tx %s", sentTx.AddressNonce(), sentTx.MaxFee(), hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "executeSigned transaction reverted")

	deposits, err := weth.ExtractDeposits(receipt.Logs)
	s.Require().NoError(err)
	wethTransfers, err := weth.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	var wrapped []*big.Int
	for _, d := range deposits {
		if d.Contract.Equal(s.wethContract) {
			wrapped = append(wrapped, d.Wad)
		}
	}
	for _, tr := range wethTransfers {
		if tr.Contract.Equal(s.wethContract) && tr.From.IsZero() {
			wrapped = append(wrapped, tr.Value)
		}
	}
	s.Require().Len(wrapped, 1)
	s.Require().Zero(s.WrapAmount.Cmp(wrapped[0]))

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	beforeAt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	s.Require().Eventually(func() bool {
		used, err = s.universalRouter.NoncesUsed(s.T().Context(), atBlock, NewNoncesUsedRequest(s.router, s.from, nonce))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "noncesUsed not readable at the receipt block")
	s.Require().True(used)
	usedBefore, err := s.universalRouter.NoncesUsed(s.T().Context(), beforeAt, NewNoncesUsedRequest(s.router, s.from, nonce))
	s.Require().NoError(err)
	s.Require().False(usedBefore)

	replayErr := s.universalRouter.CallExecuteSigned(s.T().Context(), bind.NewCallOptions().WithFrom(s.from).WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), req)
	s.Require().ErrorIs(replayErr, ErrNonceAlreadyUsed)
	s.Require().NotErrorIs(replayErr, ErrUnknown)

	routeCtx, err := s.universalRouter.SignedRouteContext(s.T().Context(), atBlock, NewSignedRouteContextRequest(s.router))
	s.Require().NoError(err)
	s.Require().True(routeCtx.Signer.Equal(types.ZeroAddress()))
	s.Require().Equal([32]byte{}, routeCtx.Intent)
	s.Require().Equal([32]byte{}, routeCtx.Data)

	var minedTx core.TransactionInfo
	s.Require().Eventually(func() bool {
		return s.client.Call(s.T().Context(), rpc.ETHGetTransactionByHash("tx", hash.String(), &minedTx)) == nil && minedTx.Mined()
	}, 20*time.Second, s.ReceiptPollInterval, "mined transaction not readable")
	s.Require().Zero(s.WrapAmount.Cmp(minedTx.Value))
	decoded, err := DecodeExecuteCall(minedTx.Input)
	s.Require().NoError(err)
	s.Require().NotNil(decoded.Signed)
	s.Require().Zero(deadline.Cmp(decoded.Deadline))
	s.Require().Equal(intent, decoded.Signed.Intent)
	s.Require().Equal(data, decoded.Signed.Data)
	s.Require().True(decoded.Signed.VerifySender)
	s.Require().Equal(nonce, decoded.Signed.Nonce)
	s.Require().Equal(sig.LegacyBytes(), decoded.Signed.Signature)
	recomputed, err := NewExecuteSignedMessage(decoded.Plan, decoded.Signed.Intent, decoded.Signed.Data, s.from, decoded.Signed.Nonce, decoded.Deadline).Hash(NewUniversalRouterDomain(s.ChainID, s.router))
	s.Require().NoError(err)
	original, err := NewExecuteSignedMessage(plan, intent, data, s.from, nonce, deadline).Hash(NewUniversalRouterDomain(s.ChainID, s.router))
	s.Require().NoError(err)
	s.Require().Equal(original.String(), recomputed.String())

	s.T().Logf("UniversalRouter Test09ExecuteSignedConsumesNonce Result")
	s.T().Logf("\tNonce 0x%x used: %t -> %t", nonce, usedBefore, used)
	s.T().Logf("\tReplay error: %s", replayErr)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *UniversalRouterSuite) Test10ExecuteSignedUncheckedNonceReplays() {
	deadline := big.NewInt(time.Now().Add(10 * time.Minute).Unix())
	plan := NewPlanner().Append(NewBalanceCheckERC20Input(s.from, s.currency0, big.NewInt(0)))

	sig, err := NewExecuteSignedMessage(plan, [32]byte{}, [32]byte{}, types.ZeroAddress(), UncheckedNonce(), deadline).Sign(NewUniversalRouterDomain(s.ChainID, s.router), s.signer)
	s.Require().NoError(err)
	req := NewExecuteSignedRequest(s.router, plan, [32]byte{}, [32]byte{}, false, UncheckedNonce(), sig.LegacyBytes(), deadline, nil)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.universalRouter.ExecuteSigned(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), req)
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test10ExecuteSignedUncheckedNonceReplays: sent executeSigned (nonce %d, maxFee %s), tx %s", sentTx.AddressNonce(), sentTx.MaxFee(), hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "executeSigned transaction reverted")

	atBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber)
	s.Require().Eventually(func() bool {
		return s.universalRouter.CallExecuteSigned(s.T().Context(), bind.NewCallOptions().WithFrom(s.from).WithBlock(atBlock), req) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "unchecked-nonce route not replayable at the receipt block")

	used, err := s.universalRouter.NoncesUsed(s.T().Context(), bind.NewCallOptions().WithBlock(atBlock), NewNoncesUsedRequest(s.router, s.from, UncheckedNonce()))
	s.Require().NoError(err)
	s.Require().False(used)

	relayer, err := types.NewPrivateKeyFromBig(big.NewInt(0x5ee))
	s.Require().NoError(err)
	s.Require().NoError(s.universalRouter.CallExecuteSigned(s.T().Context(), bind.NewCallOptions().WithFrom(core.PubkeyToAddress(relayer.PublicKey())).WithBlock(atBlock), req))

	s.T().Logf("UniversalRouter Test10ExecuteSignedUncheckedNonceReplays Result")
	s.T().Logf("\tNoncesUsed(unchecked): %t", used)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *UniversalRouterSuite) Test11ExecuteSignedRejectsShortSignature() {
	deadline := big.NewInt(time.Now().Add(10 * time.Minute).Unix())
	plan := NewPlanner().Append(NewBalanceCheckERC20Input(s.from, s.currency0, big.NewInt(0)))

	err := s.universalRouter.CallExecuteSigned(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteSignedRequest(s.router, plan, [32]byte{}, [32]byte{}, false, UncheckedNonce(), make([]byte, 64), deadline, nil))
	s.Require().ErrorIs(err, ErrECDSAInvalidSignatureLength)
	s.Require().NotErrorIs(err, ErrUnknown)

	s.T().Logf("UniversalRouter Test11ExecuteSignedRejectsShortSignature Result")
	s.T().Logf("\tError: %s", err)
}

func (s *UniversalRouterSuite) Test12ExecuteSignedRejectsZeroSignature() {
	deadline := big.NewInt(time.Now().Add(10 * time.Minute).Unix())
	plan := NewPlanner().Append(NewBalanceCheckERC20Input(s.from, s.currency0, big.NewInt(0)))

	err := s.universalRouter.CallExecuteSigned(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteSignedRequest(s.router, plan, [32]byte{}, [32]byte{}, false, UncheckedNonce(), make([]byte, 65), deadline, nil))
	s.Require().ErrorIs(err, ErrECDSAInvalidSignature)
	s.Require().NotErrorIs(err, ErrUnknown)

	s.T().Logf("UniversalRouter Test12ExecuteSignedRejectsZeroSignature Result")
	s.T().Logf("\tError: %s", err)
}

func (s *UniversalRouterSuite) Test13ExecuteSignedRejectsExpiredDeadline() {
	deadline := big.NewInt(time.Now().Add(10 * time.Minute).Unix())
	plan := NewPlanner().Append(NewBalanceCheckERC20Input(s.from, s.currency0, big.NewInt(0)))

	sig, err := NewExecuteSignedMessage(plan, [32]byte{}, [32]byte{}, types.ZeroAddress(), UncheckedNonce(), deadline).Sign(NewUniversalRouterDomain(s.ChainID, s.router), s.signer)
	s.Require().NoError(err)

	err = s.universalRouter.CallExecuteSigned(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteSignedRequest(s.router, plan, [32]byte{}, [32]byte{}, false, UncheckedNonce(), sig.LegacyBytes(), big.NewInt(1), nil))
	s.Require().ErrorIs(err, ErrTransactionDeadlinePassed)
	s.Require().NotErrorIs(err, ErrUnknown)

	s.T().Logf("UniversalRouter Test13ExecuteSignedRejectsExpiredDeadline Result")
	s.T().Logf("\tError: %s", err)
}

func (s *UniversalRouterSuite) Test14Permit2PermitReplayMapsInvalidNonce() {
	allowance, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency1, s.router))
	s.Require().NoError(err)

	permitSingle := permit2.NewPermitSingle(permit2.NewPermitDetails(s.currency1, s.PermitAmount, big.NewInt(time.Now().Add(time.Hour).Unix()), allowance.Nonce), s.router, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	sig, err := permitSingle.Sign(permit2.NewDomain(s.ChainID, s.permit2Contract), s.signer)
	s.Require().NoError(err)
	plan := NewPlanner().Append(NewPermit2PermitInput(permitSingle, sig.LegacyBytes()))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.universalRouter.Execute(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), NewExecuteRequest(s.router, plan, big.NewInt(time.Now().Add(10*time.Minute).Unix()), nil))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test14Permit2PermitReplayMapsInvalidNonce: sent execute (nonce %d, maxFee %s), tx %s", sentTx.AddressNonce(), sentTx.MaxFee(), hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "execute transaction reverted")

	atBlock := bind.NewCallOptions().WithFrom(s.from).WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	var replayErr error
	s.Require().Eventually(func() bool {
		replayErr = s.universalRouter.CallExecute(s.T().Context(), atBlock, NewExecuteRequest(s.router, plan, nil, nil))
		return replayErr != nil && !errors.Is(replayErr, ErrUnknown) && errors.Is(replayErr, ErrExecutionFailed)
	}, 20*time.Second, s.ReceiptPollInterval, "replay not evaluated at the receipt block: %v", replayErr)
	s.Require().ErrorIs(replayErr, permit2.ErrInvalidNonce)

	failed, ok := errors.AsType[*ExecutionFailedError](replayErr)
	s.Require().True(ok)
	s.Require().Zero(failed.CommandIndex.Sign())

	s.Require().NoError(s.universalRouter.CallExecute(s.T().Context(), atBlock, NewExecuteRequest(s.router, NewPlanner().AppendAllowRevert(NewPermit2PermitInput(permitSingle, sig.LegacyBytes())), nil, nil)))

	s.T().Logf("UniversalRouter Test14Permit2PermitReplayMapsInvalidNonce Result")
	s.T().Logf("\tReplay error: %s", replayErr)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *UniversalRouterSuite) Test15SweepTokenMinimumMapsInsufficientToken() {
	huge := new(big.Int).Lsh(big.NewInt(1), 159)

	err := s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.router, NewPlanner().Append(NewSweepInput(s.currency1, MsgSender(), huge)), nil, nil))
	s.Require().ErrorIs(err, ErrInsufficientToken)
	s.Require().NotErrorIs(err, ErrExecutionFailed)
	s.Require().NotErrorIs(err, ErrUnknown)

	allowRevertErr := s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.router, NewPlanner().AppendAllowRevert(NewSweepInput(s.currency1, MsgSender(), huge)), nil, nil))
	s.Require().ErrorIs(allowRevertErr, ErrInsufficientToken, "SWEEP reverts inside dispatch, so the allow-revert flag cannot absorb it")
	s.Require().NotErrorIs(allowRevertErr, ErrExecutionFailed)

	overflowErr := s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.router, NewPlanner().Append(NewSweepInput(s.currency1, MsgSender(), new(big.Int).Lsh(big.NewInt(1), 200))), nil, nil))
	s.Require().ErrorIs(overflowErr, bind.ErrInvalidRequest)
	s.Require().ErrorContains(overflowErr, "is not a uint160")

	s.T().Logf("UniversalRouter Test15SweepTokenMinimumMapsInsufficientToken Result")
	s.T().Logf("\tError: %s", err)
	s.T().Logf("\tAllow-revert error: %s", allowRevertErr)
	s.T().Logf("\tOverflow error: %s", overflowErr)
}

func (s *UniversalRouterSuite) Test16SweepNativeMinimumMapsInsufficientETH() {
	huge := new(big.Int).Lsh(big.NewInt(1), 159)

	err := s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.router, NewPlanner().Append(NewSweepInput(types.ZeroAddress(), MsgSender(), huge)), nil, nil))
	s.Require().ErrorIs(err, ErrInsufficientETH)
	s.Require().NotErrorIs(err, ErrExecutionFailed)
	s.Require().NotErrorIs(err, ErrUnknown)

	s.T().Logf("UniversalRouter Test16SweepNativeMinimumMapsInsufficientETH Result")
	s.T().Logf("\tError: %s", err)
}

func (s *UniversalRouterSuite) Test17ExpiredPermit2AllowanceMapsThroughV4() {
	allowance, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency1, s.router))
	s.Require().NoError(err)

	permitSingle := permit2.NewPermitSingle(permit2.NewPermitDetails(s.currency1, s.PermitAmount, big.NewInt(1), allowance.Nonce), s.router, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	sig, err := permitSingle.Sign(permit2.NewDomain(s.ChainID, s.permit2Contract), s.signer)
	s.Require().NoError(err)

	actions := v4.NewPlanner()
	s.Require().NoError(actions.AppendSwapExactInSingle(v4.NewExactInputSingleParams(s.key, false, s.SwapAmountIn, big.NewInt(1), big.NewInt(0), []byte{})))
	s.Require().NoError(actions.AppendSettleAll(s.currency1, s.SwapAmountIn))
	s.Require().NoError(actions.AppendTakeAll(s.currency0, big.NewInt(1)))

	plan := NewPlanner().
		Append(NewPermit2PermitInput(permitSingle, sig.LegacyBytes())).
		Append(NewV4SwapInputFromPlanner(actions))

	err = s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.router, plan, nil, nil))
	s.Require().ErrorIs(err, permit2.ErrAllowanceExpired)
	s.Require().NotErrorIs(err, ErrExecutionFailed)
	s.Require().NotErrorIs(err, ErrUnknown)

	allowanceAfter, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency1, s.router))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Nonce.Cmp(allowanceAfter.Nonce), "eth_call must not consume the permit nonce")

	s.T().Logf("UniversalRouter Test17ExpiredPermit2AllowanceMapsThroughV4 Result")
	s.T().Logf("\tError: %s", err)
}

func (s *UniversalRouterSuite) Test18Permit2TransfersAndPayments() {
	allowance0, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency0, s.router))
	s.Require().NoError(err)
	allowance1, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency1, s.router))
	s.Require().NoError(err)

	expiration := big.NewInt(time.Now().Add(time.Hour).Unix())
	permitBatch := permit2.NewPermitBatch([]permit2.PermitDetails{
		*permit2.NewPermitDetails(s.currency0, s.PermitAmount, expiration, allowance0.Nonce),
		*permit2.NewPermitDetails(s.currency1, s.PermitAmount, expiration, allowance1.Nonce),
	}, s.router, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	sig, err := permitBatch.Sign(permit2.NewDomain(s.ChainID, s.permit2Contract), s.signer)
	s.Require().NoError(err)

	pulled0 := big.NewInt(1_000_000)
	transferred0 := big.NewInt(100_000)
	pulled1ToRouter := big.NewInt(300_000)
	pulled1ToRecipient := big.NewInt(70_000)
	portion0 := new(big.Int).Div(new(big.Int).Mul(new(big.Int).Sub(pulled0, transferred0), s.PortionFullPrecision), new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))

	plan := NewPlanner().
		Append(NewPermit2PermitBatchInput(permitBatch, sig.LegacyBytes())).
		Append(NewPermit2TransferFromInput(s.currency0, AddressThis(), pulled0)).
		Append(NewPermit2TransferFromBatchInput([]permit2.AllowanceTransferDetails{
			*permit2.NewAllowanceTransferDetails(s.from, s.router, pulled1ToRouter, s.currency1),
			*permit2.NewAllowanceTransferDetails(s.from, s.feeRecipient, pulled1ToRecipient, s.currency1),
		})).
		Append(NewTransferInput(s.currency0, s.feeRecipient, transferred0)).
		Append(NewPayPortionFullPrecisionInput(s.currency0, s.feeRecipient, s.PortionFullPrecision)).
		Append(NewSweepInput(s.currency0, MsgSender(), big.NewInt(0))).
		Append(NewSweepInput(s.currency1, MsgSender(), pulled1ToRouter))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.universalRouter.Execute(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), NewExecuteRequest(s.router, plan, big.NewInt(time.Now().Add(10*time.Minute).Unix()), nil))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test18Permit2TransfersAndPayments: sent execute (nonce %d, maxFee %s), tx %s", sentTx.AddressNonce(), sentTx.MaxFee(), hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "execute transaction reverted")

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	beforeAt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	tokens := []types.Address{*s.currency0, *s.currency1}

	var userAfter *erc20.AddressBalances
	s.Require().Eventually(func() bool {
		userAfter, err = s.erc20.AddressBalances(s.T().Context(), atBlock, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "balances not readable at the receipt block")
	userBefore, err := s.erc20.AddressBalances(s.T().Context(), beforeAt, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
	s.Require().NoError(err)
	recipientAfter, err := s.erc20.AddressBalances(s.T().Context(), atBlock, erc20.NewAddressBalancesRequest(s.multicall, s.feeRecipient, tokens, false))
	s.Require().NoError(err)
	recipientBefore, err := s.erc20.AddressBalances(s.T().Context(), beforeAt, erc20.NewAddressBalancesRequest(s.multicall, s.feeRecipient, tokens, false))
	s.Require().NoError(err)
	routerAfter, err := s.erc20.AddressBalances(s.T().Context(), atBlock, erc20.NewAddressBalancesRequest(s.multicall, s.router, tokens, false))
	s.Require().NoError(err)

	paid0 := new(big.Int).Add(transferred0, portion0)
	s.Require().Zero(paid0.Cmp(new(big.Int).Sub(recipientAfter.Tokens[0].Amount, recipientBefore.Tokens[0].Amount)), "recipient currency0 != transfer + full-precision portion")
	s.Require().Zero(pulled1ToRecipient.Cmp(new(big.Int).Sub(recipientAfter.Tokens[1].Amount, recipientBefore.Tokens[1].Amount)), "recipient currency1 != batch transfer amount")
	s.Require().Zero(paid0.Cmp(new(big.Int).Sub(userBefore.Tokens[0].Amount, userAfter.Tokens[0].Amount)), "user currency0 didn't drop by exactly what was paid out")
	s.Require().Zero(pulled1ToRecipient.Cmp(new(big.Int).Sub(userBefore.Tokens[1].Amount, userAfter.Tokens[1].Amount)), "user currency1 didn't drop by exactly the recipient's share")
	s.Require().Zero(routerAfter.Tokens[0].Amount.Sign(), "router kept currency0")
	s.Require().Zero(routerAfter.Tokens[1].Amount.Sign(), "router kept currency1")

	allowanceAfter0, err := s.permit2.Allowance(s.T().Context(), atBlock, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency0, s.router))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(s.PermitAmount, pulled0).Cmp(allowanceAfter0.Amount))
	allowanceAfter1, err := s.permit2.Allowance(s.T().Context(), atBlock, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency1, s.router))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(new(big.Int).Sub(s.PermitAmount, pulled1ToRouter), pulled1ToRecipient).Cmp(allowanceAfter1.Amount))

	s.T().Logf("UniversalRouter Test18Permit2TransfersAndPayments Result")
	s.T().Logf("\tRecipient currency0 +%s (transfer %s + portion %s), currency1 +%s", paid0, transferred0, portion0, pulled1ToRecipient)
	s.T().Logf("\tPermit2 allowance currency0 %s, currency1 %s", allowanceAfter0.Amount, allowanceAfter1.Amount)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *UniversalRouterSuite) Test19NativeETHForTokenSwap() {
	sent := new(big.Int).Mul(s.NativeSwapAmount, big.NewInt(3))

	actions := v4.NewPlanner()
	s.Require().NoError(actions.AppendSwapExactInSingle(v4.NewExactInputSingleParams(s.nativeKey, true, s.NativeSwapAmount, big.NewInt(1), big.NewInt(0), []byte{})))
	s.Require().NoError(actions.AppendSettleAll(types.ZeroAddress(), s.NativeSwapAmount))
	s.Require().NoError(actions.AppendTakeAll(s.currency0, big.NewInt(1)))

	plan := NewPlanner().
		Append(NewV4SwapInputFromPlanner(actions)).
		Append(NewSweepInput(types.ZeroAddress(), MsgSender(), big.NewInt(0)))

	s.Require().NoError(s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.router, plan, nil, sent)))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.universalRouter.Execute(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), NewExecuteRequest(s.router, plan, big.NewInt(time.Now().Add(10*time.Minute).Unix()), sent))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test19NativeETHForTokenSwap: sent execute with %s wei (nonce %d, maxFee %s), tx %s", sent, sentTx.AddressNonce(), sentTx.MaxFee(), hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "execute transaction reverted")

	swaps, err := v4.ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().True(swaps[0].Sender.Equal(s.router))
	s.Require().Zero(new(big.Int).Neg(s.NativeSwapAmount).Cmp(swaps[0].Amount0), "amount0 should equal the native input")
	s.Require().Positive(swaps[0].Amount1.Sign())

	blockHex := encoding.Hex.EncodeUint64(receipt.BlockNumber)
	var userAfter *big.Int
	s.Require().Eventually(func() bool {
		userAfter, err = s.erc20.BalanceOf(s.T().Context(), bind.NewCallOptions().WithBlock(blockHex), erc20.NewBalanceOfRequest(s.currency0, s.from))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "balances not readable at the receipt block")
	userBefore, err := s.erc20.BalanceOf(s.T().Context(), bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), erc20.NewBalanceOfRequest(s.currency0, s.from))
	s.Require().NoError(err)
	s.Require().Zero(swaps[0].Amount1.Cmp(new(big.Int).Sub(userAfter, userBefore)), "user token balance didn't move by exactly amount1")

	var routerETHHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("balance", s.router.String(), blockHex, &routerETHHex)))
	routerETH, err := encoding.Hex.DecodeBig(routerETHHex)
	s.Require().NoError(err)
	s.Require().Zero(routerETH.Sign(), "router kept native ETH after the sweep")

	s.T().Logf("UniversalRouter Test19NativeETHForTokenSwap Result")
	s.T().Logf("\tSent %s wei, swapped %s wei, received %s tokens", sent, s.NativeSwapAmount, swaps[0].Amount1)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *UniversalRouterSuite) Test20TokenForNativeETHSwap() {
	allowance, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency0, s.router))
	s.Require().NoError(err)

	permitSingle := permit2.NewPermitSingle(permit2.NewPermitDetails(s.currency0, s.PermitAmount, big.NewInt(time.Now().Add(time.Hour).Unix()), allowance.Nonce), s.router, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	sig, err := permitSingle.Sign(permit2.NewDomain(s.ChainID, s.permit2Contract), s.signer)
	s.Require().NoError(err)

	actions := v4.NewPlanner()
	s.Require().NoError(actions.AppendSwapExactInSingle(v4.NewExactInputSingleParams(s.nativeKey, false, s.NativeSwapAmount, big.NewInt(1), big.NewInt(0), []byte{})))
	s.Require().NoError(actions.AppendSettleAll(s.currency0, s.NativeSwapAmount))
	s.Require().NoError(actions.AppendTakeAll(types.ZeroAddress(), big.NewInt(1)))

	plan := NewPlanner().
		Append(NewPermit2PermitInput(permitSingle, sig.LegacyBytes())).
		Append(NewV4SwapInputFromPlanner(actions))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.universalRouter.Execute(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), NewExecuteRequest(s.router, plan, big.NewInt(time.Now().Add(10*time.Minute).Unix()), nil))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test20TokenForNativeETHSwap: sent execute (nonce %d, maxFee %s), tx %s", sentTx.AddressNonce(), sentTx.MaxFee(), hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "execute transaction reverted")

	swaps, err := v4.ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().True(swaps[0].Sender.Equal(s.router))
	s.Require().Zero(new(big.Int).Neg(s.NativeSwapAmount).Cmp(swaps[0].Amount1), "amount1 should equal the token input")
	s.Require().Positive(swaps[0].Amount0.Sign())

	blockHex := encoding.Hex.EncodeUint64(receipt.BlockNumber)
	var userAfter *big.Int
	s.Require().Eventually(func() bool {
		userAfter, err = s.erc20.BalanceOf(s.T().Context(), bind.NewCallOptions().WithBlock(blockHex), erc20.NewBalanceOfRequest(s.currency0, s.from))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "balances not readable at the receipt block")
	userBefore, err := s.erc20.BalanceOf(s.T().Context(), bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), erc20.NewBalanceOfRequest(s.currency0, s.from))
	s.Require().NoError(err)
	s.Require().Zero(s.NativeSwapAmount.Cmp(new(big.Int).Sub(userBefore, userAfter)), "user token balance didn't drop by exactly the input")

	var routerETHHex, routerETHBeforeHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("balance", s.router.String(), blockHex, &routerETHHex)))
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("balance", s.router.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber-1), &routerETHBeforeHex)))
	routerETH, err := encoding.Hex.DecodeBig(routerETHHex)
	s.Require().NoError(err)
	routerETHBefore, err := encoding.Hex.DecodeBig(routerETHBeforeHex)
	s.Require().NoError(err)
	s.Require().Zero(routerETHBefore.Cmp(routerETH), "TAKE_ALL to the user moved native ETH through the router")

	s.T().Logf("UniversalRouter Test20TokenForNativeETHSwap Result")
	s.T().Logf("\tSwapped %s tokens for %s wei", s.NativeSwapAmount, swaps[0].Amount0)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *UniversalRouterSuite) Test21V3SwapExactIn() {
	if s.v3Pool == nil {
		s.T().Skip("no Uniswap V3 factory/NFPM configured for this network")
	}

	allowance, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency0, s.router))
	s.Require().NoError(err)
	permitSingle := permit2.NewPermitSingle(permit2.NewPermitDetails(s.currency0, s.PermitAmount, big.NewInt(time.Now().Add(time.Hour).Unix()), allowance.Nonce), s.router, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	sig, err := permitSingle.Sign(permit2.NewDomain(s.ChainID, s.permit2Contract), s.signer)
	s.Require().NoError(err)

	path, err := v3.EncodePath([]types.Address{*s.currency0, *s.currency1}, []*big.Int{big.NewInt(3000)})
	s.Require().NoError(err)
	plan := NewPlanner().
		Append(NewPermit2PermitInput(permitSingle, sig.LegacyBytes())).
		Append(NewV3SwapExactInInput(MsgSender(), s.SwapAmountIn, big.NewInt(1), path, true, nil))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.universalRouter.Execute(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), NewExecuteRequest(s.router, plan, big.NewInt(time.Now().Add(10*time.Minute).Unix()), nil))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test21V3SwapExactIn: sent execute (nonce %d, maxFee %s), tx %s", sentTx.AddressNonce(), sentTx.MaxFee(), hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "execute transaction reverted")

	swaps, err := v3.ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().True(swaps[0].Contract.Equal(s.v3Pool))
	s.Require().True(swaps[0].Sender.Equal(s.router))
	s.Require().True(swaps[0].Recipient.Equal(s.from))
	s.Require().Zero(s.SwapAmountIn.Cmp(swaps[0].Amount0), "pool should receive exactly amountIn of currency0")
	s.Require().Negative(swaps[0].Amount1.Sign())

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	beforeAt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	tokens := []types.Address{*s.currency0, *s.currency1}
	var after *erc20.AddressBalances
	s.Require().Eventually(func() bool {
		after, err = s.erc20.AddressBalances(s.T().Context(), atBlock, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "balances not readable at the receipt block")
	before, err := s.erc20.AddressBalances(s.T().Context(), beforeAt, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(before.Tokens[0].Amount, swaps[0].Amount0).Cmp(after.Tokens[0].Amount), "currency0 didn't drop by exactly amount0")
	s.Require().Zero(new(big.Int).Sub(before.Tokens[1].Amount, swaps[0].Amount1).Cmp(after.Tokens[1].Amount), "currency1 didn't rise by exactly -amount1")

	s.T().Logf("UniversalRouter Test21V3SwapExactIn Result")
	s.T().Logf("\tAmount0/Amount1: %s / %s", swaps[0].Amount0, swaps[0].Amount1)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *UniversalRouterSuite) Test22V3SwapExactInMultiHop() {
	if s.v3Pool == nil {
		s.T().Skip("no Uniswap V3 factory/NFPM configured for this network")
	}

	allowance, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency0, s.router))
	s.Require().NoError(err)
	permitSingle := permit2.NewPermitSingle(permit2.NewPermitDetails(s.currency0, s.PermitAmount, big.NewInt(time.Now().Add(time.Hour).Unix()), allowance.Nonce), s.router, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	sig, err := permitSingle.Sign(permit2.NewDomain(s.ChainID, s.permit2Contract), s.signer)
	s.Require().NoError(err)

	path, err := v3.EncodePath([]types.Address{*s.currency0, *s.currency1, *s.currency0}, []*big.Int{big.NewInt(3000), big.NewInt(3000)})
	s.Require().NoError(err)
	s.Require().Len(path, 20+23*2)
	plan := NewPlanner().
		Append(NewPermit2PermitInput(permitSingle, sig.LegacyBytes())).
		Append(NewV3SwapExactInInput(MsgSender(), s.SwapAmountIn, big.NewInt(1), path, true, []*big.Int{big.NewInt(0), big.NewInt(0)}))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.universalRouter.Execute(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), NewExecuteRequest(s.router, plan, big.NewInt(time.Now().Add(10*time.Minute).Unix()), nil))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test22V3SwapExactInMultiHop: sent execute (nonce %d, maxFee %s), tx %s", sentTx.AddressNonce(), sentTx.MaxFee(), hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "execute transaction reverted")

	swaps, err := v3.ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 2)
	s.Require().Zero(s.SwapAmountIn.Cmp(swaps[0].Amount0), "first hop should take exactly amountIn of currency0")
	s.Require().True(swaps[0].Recipient.Equal(s.router), "first hop output should stay in the router")
	s.Require().Zero(new(big.Int).Neg(swaps[0].Amount1).Cmp(swaps[1].Amount1), "second hop should spend exactly the first hop's output")
	s.Require().True(swaps[1].Recipient.Equal(s.from))
	s.Require().Negative(swaps[1].Amount0.Sign())

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	beforeAt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	tokens := []types.Address{*s.currency0, *s.currency1}
	var after *erc20.AddressBalances
	s.Require().Eventually(func() bool {
		after, err = s.erc20.AddressBalances(s.T().Context(), atBlock, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "balances not readable at the receipt block")
	before, err := s.erc20.AddressBalances(s.T().Context(), beforeAt, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
	s.Require().NoError(err)
	net0 := new(big.Int).Add(swaps[0].Amount0, swaps[1].Amount0)
	s.Require().Zero(new(big.Int).Sub(before.Tokens[0].Amount, net0).Cmp(after.Tokens[0].Amount), "currency0 didn't move by exactly the round-trip net")
	s.Require().Zero(before.Tokens[1].Amount.Cmp(after.Tokens[1].Amount), "intermediate currency1 leaked to the user")
	routerAfter, err := s.erc20.BalanceOf(s.T().Context(), atBlock, erc20.NewBalanceOfRequest(s.currency1, s.router))
	s.Require().NoError(err)
	s.Require().Zero(routerAfter.Sign(), "router kept intermediate currency1")

	s.T().Logf("UniversalRouter Test22V3SwapExactInMultiHop Result")
	s.T().Logf("\tHop0 %s/%s, Hop1 %s/%s, net currency0 %s", swaps[0].Amount0, swaps[0].Amount1, swaps[1].Amount0, swaps[1].Amount1, net0)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *UniversalRouterSuite) Test23V3SwapExactOut() {
	if s.v3Pool == nil {
		s.T().Skip("no Uniswap V3 factory/NFPM configured for this network")
	}

	allowance, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency0, s.router))
	s.Require().NoError(err)
	permitSingle := permit2.NewPermitSingle(permit2.NewPermitDetails(s.currency0, s.PermitAmount, big.NewInt(time.Now().Add(time.Hour).Unix()), allowance.Nonce), s.router, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	sig, err := permitSingle.Sign(permit2.NewDomain(s.ChainID, s.permit2Contract), s.signer)
	s.Require().NoError(err)

	path, err := v3.EncodePath([]types.Address{*s.currency1, *s.currency0}, []*big.Int{big.NewInt(3000)})
	s.Require().NoError(err)
	plan := NewPlanner().
		Append(NewPermit2PermitInput(permitSingle, sig.LegacyBytes())).
		Append(NewV3SwapExactOutInput(MsgSender(), s.SwapAmountOut, s.SwapAmountIn, path, true, nil))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.universalRouter.Execute(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), NewExecuteRequest(s.router, plan, big.NewInt(time.Now().Add(10*time.Minute).Unix()), nil))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test23V3SwapExactOut: sent execute (nonce %d, maxFee %s), tx %s", sentTx.AddressNonce(), sentTx.MaxFee(), hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "execute transaction reverted")

	swaps, err := v3.ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().True(swaps[0].Contract.Equal(s.v3Pool))
	s.Require().Zero(new(big.Int).Neg(s.SwapAmountOut).Cmp(swaps[0].Amount1), "pool should pay exactly amountOut of currency1")
	s.Require().Positive(swaps[0].Amount0.Sign())
	s.Require().LessOrEqual(swaps[0].Amount0.Cmp(s.SwapAmountIn), 0, "paid more than amountInMaximum")

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	beforeAt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	tokens := []types.Address{*s.currency0, *s.currency1}
	var after *erc20.AddressBalances
	s.Require().Eventually(func() bool {
		after, err = s.erc20.AddressBalances(s.T().Context(), atBlock, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "balances not readable at the receipt block")
	before, err := s.erc20.AddressBalances(s.T().Context(), beforeAt, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(before.Tokens[0].Amount, swaps[0].Amount0).Cmp(after.Tokens[0].Amount), "currency0 didn't drop by exactly amount0")
	s.Require().Zero(new(big.Int).Add(before.Tokens[1].Amount, s.SwapAmountOut).Cmp(after.Tokens[1].Amount), "currency1 didn't rise by exactly amountOut")

	s.T().Logf("UniversalRouter Test23V3SwapExactOut Result")
	s.T().Logf("\tAmount0/Amount1: %s / %s", swaps[0].Amount0, swaps[0].Amount1)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *UniversalRouterSuite) Test24V3ExactInSlippageMapsDirectly() {
	if s.v3Pool == nil {
		s.T().Skip("no Uniswap V3 factory/NFPM configured for this network")
	}

	allowance, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency0, s.router))
	s.Require().NoError(err)
	permitSingle := permit2.NewPermitSingle(permit2.NewPermitDetails(s.currency0, s.PermitAmount, big.NewInt(time.Now().Add(time.Hour).Unix()), allowance.Nonce), s.router, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	sig, err := permitSingle.Sign(permit2.NewDomain(s.ChainID, s.permit2Contract), s.signer)
	s.Require().NoError(err)

	path, err := v3.EncodePath([]types.Address{*s.currency0, *s.currency1}, []*big.Int{big.NewInt(3000)})
	s.Require().NoError(err)
	plan := NewPlanner().
		Append(NewPermit2PermitInput(permitSingle, sig.LegacyBytes())).
		Append(NewV3SwapExactInInput(MsgSender(), s.SwapAmountIn, s.SwapAmountIn, path, true, nil))

	err = s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.router, plan, nil, nil))
	s.Require().ErrorIs(err, ErrV3TooLittleReceived)
	s.Require().NotErrorIs(err, ErrExecutionFailed)
	s.Require().NotErrorIs(err, ErrUnknown)

	s.T().Logf("UniversalRouter Test24V3ExactInSlippageMapsDirectly Result")
	s.T().Logf("\tError: %s", err)
}

func (s *UniversalRouterSuite) Test25V3ExactOutSlippageMapsDirectly() {
	if s.v3Pool == nil {
		s.T().Skip("no Uniswap V3 factory/NFPM configured for this network")
	}

	allowance, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency0, s.router))
	s.Require().NoError(err)
	permitSingle := permit2.NewPermitSingle(permit2.NewPermitDetails(s.currency0, s.PermitAmount, big.NewInt(time.Now().Add(time.Hour).Unix()), allowance.Nonce), s.router, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	sig, err := permitSingle.Sign(permit2.NewDomain(s.ChainID, s.permit2Contract), s.signer)
	s.Require().NoError(err)

	path, err := v3.EncodePath([]types.Address{*s.currency1, *s.currency0}, []*big.Int{big.NewInt(3000)})
	s.Require().NoError(err)
	plan := NewPlanner().
		Append(NewPermit2PermitInput(permitSingle, sig.LegacyBytes())).
		Append(NewV3SwapExactOutInput(MsgSender(), s.SwapAmountOut, big.NewInt(1), path, true, nil))

	err = s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.router, plan, nil, nil))
	s.Require().ErrorIs(err, ErrV3TooMuchRequested)
	s.Require().NotErrorIs(err, ErrExecutionFailed)
	s.Require().NotErrorIs(err, ErrUnknown)

	s.T().Logf("UniversalRouter Test25V3ExactOutSlippageMapsDirectly Result")
	s.T().Logf("\tError: %s", err)
}

func (s *UniversalRouterSuite) Test26V2SwapExactIn() {
	if s.v2Pair == nil {
		s.T().Skip("no Uniswap V2 factory bound to this UniversalRouter")
	}

	allowance, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency0, s.router))
	s.Require().NoError(err)
	permitSingle := permit2.NewPermitSingle(permit2.NewPermitDetails(s.currency0, s.PermitAmount, big.NewInt(time.Now().Add(time.Hour).Unix()), allowance.Nonce), s.router, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	sig, err := permitSingle.Sign(permit2.NewDomain(s.ChainID, s.permit2Contract), s.signer)
	s.Require().NoError(err)

	plan := NewPlanner().
		Append(NewPermit2PermitInput(permitSingle, sig.LegacyBytes())).
		Append(NewV2SwapExactInInput(MsgSender(), s.SwapAmountIn, big.NewInt(1), []types.Address{*s.currency0, *s.currency1}, true, nil))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.universalRouter.Execute(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), NewExecuteRequest(s.router, plan, big.NewInt(time.Now().Add(10*time.Minute).Unix()), nil))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test26V2SwapExactIn: sent execute (nonce %d, maxFee %s), tx %s", sentTx.AddressNonce(), sentTx.MaxFee(), hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "execute transaction reverted")

	beforeAt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	var reserves *v2.Reserves
	s.Require().Eventually(func() bool {
		reserves, err = v2.NewPair(s.client).GetReserves(s.T().Context(), beforeAt, v2.NewGetReservesRequest(s.v2Pair))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "reserves not readable before the receipt block")
	amountInWithFee := new(big.Int).Mul(s.SwapAmountIn, big.NewInt(997))
	wantOut := new(big.Int).Div(new(big.Int).Mul(amountInWithFee, reserves.Reserve1), new(big.Int).Add(new(big.Int).Mul(reserves.Reserve0, big.NewInt(1000)), amountInWithFee))

	swaps, err := v2.ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().True(swaps[0].Contract.Equal(s.v2Pair))
	s.Require().True(swaps[0].To.Equal(s.from))
	s.Require().Zero(s.SwapAmountIn.Cmp(swaps[0].Amount0In))
	s.Require().Zero(wantOut.Cmp(swaps[0].Amount1Out), "amount1Out != getAmountOut from the pre-swap reserves")

	tokens := []types.Address{*s.currency0, *s.currency1}
	var after *erc20.AddressBalances
	s.Require().Eventually(func() bool {
		after, err = s.erc20.AddressBalances(s.T().Context(), atBlock, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "balances not readable at the receipt block")
	before, err := s.erc20.AddressBalances(s.T().Context(), beforeAt, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(before.Tokens[0].Amount, s.SwapAmountIn).Cmp(after.Tokens[0].Amount))
	s.Require().Zero(new(big.Int).Add(before.Tokens[1].Amount, wantOut).Cmp(after.Tokens[1].Amount))

	s.T().Logf("UniversalRouter Test26V2SwapExactIn Result")
	s.T().Logf("\tReserves before %s/%s, in %s, out %s", reserves.Reserve0, reserves.Reserve1, s.SwapAmountIn, wantOut)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *UniversalRouterSuite) Test27V2SwapExactOut() {
	if s.v2Pair == nil {
		s.T().Skip("no Uniswap V2 factory bound to this UniversalRouter")
	}

	allowance, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency0, s.router))
	s.Require().NoError(err)
	permitSingle := permit2.NewPermitSingle(permit2.NewPermitDetails(s.currency0, s.PermitAmount, big.NewInt(time.Now().Add(time.Hour).Unix()), allowance.Nonce), s.router, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	sig, err := permitSingle.Sign(permit2.NewDomain(s.ChainID, s.permit2Contract), s.signer)
	s.Require().NoError(err)

	plan := NewPlanner().
		Append(NewPermit2PermitInput(permitSingle, sig.LegacyBytes())).
		Append(NewV2SwapExactOutInput(MsgSender(), s.SwapAmountOut, s.SwapAmountIn, []types.Address{*s.currency0, *s.currency1}, true, nil))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.universalRouter.Execute(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), NewExecuteRequest(s.router, plan, big.NewInt(time.Now().Add(10*time.Minute).Unix()), nil))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test27V2SwapExactOut: sent execute (nonce %d, maxFee %s), tx %s", sentTx.AddressNonce(), sentTx.MaxFee(), hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "execute transaction reverted")

	beforeAt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	var reserves *v2.Reserves
	s.Require().Eventually(func() bool {
		reserves, err = v2.NewPair(s.client).GetReserves(s.T().Context(), beforeAt, v2.NewGetReservesRequest(s.v2Pair))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "reserves not readable before the receipt block")
	wantIn := new(big.Int).Add(new(big.Int).Div(new(big.Int).Mul(new(big.Int).Mul(reserves.Reserve0, s.SwapAmountOut), big.NewInt(1000)), new(big.Int).Mul(new(big.Int).Sub(reserves.Reserve1, s.SwapAmountOut), big.NewInt(997))), big.NewInt(1))

	swaps, err := v2.ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().Zero(wantIn.Cmp(swaps[0].Amount0In), "amount0In != getAmountIn from the pre-swap reserves")
	s.Require().Zero(s.SwapAmountOut.Cmp(swaps[0].Amount1Out))

	tokens := []types.Address{*s.currency0, *s.currency1}
	var after *erc20.AddressBalances
	s.Require().Eventually(func() bool {
		after, err = s.erc20.AddressBalances(s.T().Context(), atBlock, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "balances not readable at the receipt block")
	before, err := s.erc20.AddressBalances(s.T().Context(), beforeAt, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(before.Tokens[0].Amount, wantIn).Cmp(after.Tokens[0].Amount))
	s.Require().Zero(new(big.Int).Add(before.Tokens[1].Amount, s.SwapAmountOut).Cmp(after.Tokens[1].Amount))

	s.T().Logf("UniversalRouter Test27V2SwapExactOut Result")
	s.T().Logf("\tReserves before %s/%s, in %s, out %s", reserves.Reserve0, reserves.Reserve1, wantIn, s.SwapAmountOut)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *UniversalRouterSuite) Test28V2ExactInSlippageMapsDirectly() {
	if s.v2Pair == nil {
		s.T().Skip("no Uniswap V2 factory bound to this UniversalRouter")
	}

	allowance, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency0, s.router))
	s.Require().NoError(err)
	permitSingle := permit2.NewPermitSingle(permit2.NewPermitDetails(s.currency0, s.PermitAmount, big.NewInt(time.Now().Add(time.Hour).Unix()), allowance.Nonce), s.router, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	sig, err := permitSingle.Sign(permit2.NewDomain(s.ChainID, s.permit2Contract), s.signer)
	s.Require().NoError(err)

	plan := NewPlanner().
		Append(NewPermit2PermitInput(permitSingle, sig.LegacyBytes())).
		Append(NewV2SwapExactInInput(MsgSender(), s.SwapAmountIn, s.SwapAmountIn, []types.Address{*s.currency0, *s.currency1}, true, nil))

	err = s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.router, plan, nil, nil))
	s.Require().ErrorIs(err, ErrV2TooLittleReceived)
	s.Require().NotErrorIs(err, ErrExecutionFailed)
	s.Require().NotErrorIs(err, ErrUnknown)

	s.T().Logf("UniversalRouter Test28V2ExactInSlippageMapsDirectly Result")
	s.T().Logf("\tError: %s", err)
}

func (s *UniversalRouterSuite) Test29V2ExactOutSlippageMapsDirectly() {
	if s.v2Pair == nil {
		s.T().Skip("no Uniswap V2 factory bound to this UniversalRouter")
	}

	allowance, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency0, s.router))
	s.Require().NoError(err)
	permitSingle := permit2.NewPermitSingle(permit2.NewPermitDetails(s.currency0, s.PermitAmount, big.NewInt(time.Now().Add(time.Hour).Unix()), allowance.Nonce), s.router, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	sig, err := permitSingle.Sign(permit2.NewDomain(s.ChainID, s.permit2Contract), s.signer)
	s.Require().NoError(err)

	plan := NewPlanner().
		Append(NewPermit2PermitInput(permitSingle, sig.LegacyBytes())).
		Append(NewV2SwapExactOutInput(MsgSender(), s.SwapAmountOut, big.NewInt(1), []types.Address{*s.currency0, *s.currency1}, true, nil))

	err = s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.router, plan, nil, nil))
	s.Require().ErrorIs(err, ErrV2TooMuchRequested)
	s.Require().NotErrorIs(err, ErrExecutionFailed)
	s.Require().NotErrorIs(err, ErrUnknown)

	s.T().Logf("UniversalRouter Test29V2ExactOutSlippageMapsDirectly Result")
	s.T().Logf("\tError: %s", err)
}

func (s *UniversalRouterSuite) Test30V3ExactOutMultiHopSamePoolRevertsLOK() {
	if s.v3Pool == nil {
		s.T().Skip("no Uniswap V3 factory/NFPM configured for this network")
	}

	allowance, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency0, s.router))
	s.Require().NoError(err)
	permitSingle := permit2.NewPermitSingle(permit2.NewPermitDetails(s.currency0, s.PermitAmount, big.NewInt(time.Now().Add(time.Hour).Unix()), allowance.Nonce), s.router, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	sig, err := permitSingle.Sign(permit2.NewDomain(s.ChainID, s.permit2Contract), s.signer)
	s.Require().NoError(err)

	path, err := v3.EncodePath([]types.Address{*s.currency0, *s.currency1, *s.currency0}, []*big.Int{big.NewInt(3000), big.NewInt(3000)})
	s.Require().NoError(err)
	plan := NewPlanner().
		Append(NewPermit2PermitInput(permitSingle, sig.LegacyBytes())).
		Append(NewV3SwapExactOutInput(MsgSender(), s.SwapAmountOut, s.SwapAmountIn, path, true, nil))

	err = s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.router, plan, nil, nil))
	s.Require().Error(err)
	s.Require().ErrorIs(err, v3.ErrLocked)
	s.Require().NotErrorIs(err, ErrUnknown)
	s.Require().NotErrorIs(err, ErrExecutionFailed)

	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(ok)
	var revertHex string
	s.Require().NoError(json.Unmarshal(rpcErr.Data, &revertHex))
	reason, err := abi.Pack(abi.NewTypes(abi.String), "LOK")
	s.Require().NoError(err)
	s.Require().Equal("0x08c379a0"+encoding.Hex.Encode(reason), strings.ToLower(revertHex), "expected the V3 pool's reentrancy guard Error(\"LOK\")")

	singleHopPath, err := v3.EncodePath([]types.Address{*s.currency1, *s.currency0}, []*big.Int{big.NewInt(3000)})
	s.Require().NoError(err)
	s.Require().NoError(s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.router, NewPlanner().Append(NewPermit2PermitInput(permitSingle, sig.LegacyBytes())).Append(NewV3SwapExactOutInput(MsgSender(), s.SwapAmountOut, s.SwapAmountIn, singleHopPath, true, nil)), nil, nil)))

	s.T().Logf("UniversalRouter Test30V3ExactOutMultiHopSamePoolRevertsLOK Result")
	s.T().Logf("\tError: %s", err)
}

func (s *UniversalRouterSuite) Test31CallExecuteWithoutApprovalsNeedsOverrides() {
	ghost := types.NewAddressFromBytes(core.Keccak256([]byte("go-evmkit-universal-router-ghost")).Bytes())
	expiration := big.NewInt(time.Now().Add(time.Hour).Unix())

	balanceKey, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256), ghost, big.NewInt(0))
	s.Require().NoError(err)
	var balanceSlot [32]byte
	copy(balanceSlot[:], core.Keccak256(balanceKey).Bytes())

	tokenOwnerKey, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256), ghost, big.NewInt(1))
	s.Require().NoError(err)
	tokenAllowanceKey, err := abi.Pack(
		abi.NewTypes(abi.Address, abi.Uint256),
		s.permit2Contract,
		new(big.Int).SetBytes(core.Keccak256(tokenOwnerKey).Bytes()),
	)
	s.Require().NoError(err)
	var tokenAllowanceSlot [32]byte
	copy(tokenAllowanceSlot[:], core.Keccak256(tokenAllowanceKey).Bytes())

	permitOwnerKey, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256), ghost, big.NewInt(1))
	s.Require().NoError(err)
	permitTokenKey, err := abi.Pack(
		abi.NewTypes(abi.Address, abi.Uint256),
		s.currency0,
		new(big.Int).SetBytes(core.Keccak256(permitOwnerKey).Bytes()),
	)
	s.Require().NoError(err)
	permitSpenderKey, err := abi.Pack(
		abi.NewTypes(abi.Address, abi.Uint256),
		s.router,
		new(big.Int).SetBytes(core.Keccak256(permitTokenKey).Bytes()),
	)
	s.Require().NoError(err)
	var permitAllowanceSlot [32]byte
	copy(permitAllowanceSlot[:], core.Keccak256(permitSpenderKey).Bytes())

	var amountWord, permitWord [32]byte
	s.SwapAmountIn.FillBytes(amountWord[:])
	new(big.Int).Or(new(big.Int).Lsh(expiration, 160), s.SwapAmountIn).FillBytes(permitWord[:])

	swapInput := v4.NewExactInputSingleParams(s.key, true, s.SwapAmountIn, big.NewInt(1), big.NewInt(0), []byte{})
	actions := v4.NewPlanner()
	s.Require().NoError(actions.AppendSwapExactInSingle(swapInput))
	s.Require().NoError(actions.AppendSettleAll(s.currency0, s.SwapAmountIn))
	s.Require().NoError(actions.AppendTakeAll(s.currency1, big.NewInt(1)))
	plan := NewPlanner().Append(NewV4SwapInputFromPlanner(actions))
	req := NewExecuteRequest(s.router, plan, big.NewInt(time.Now().Add(10*time.Minute).Unix()), nil)

	plainErr := s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(ghost), req)
	s.Require().ErrorIs(plainErr, permit2.ErrAllowanceExpired)

	permitOnly := rpc.NewStateOverride().WithStateDiff(s.permit2Contract, permitAllowanceSlot, permitWord)
	opts := bind.NewCallOptions().WithFrom(ghost).WithStateOverride(permitOnly)
	permitOnlyErr := s.universalRouter.CallExecute(s.T().Context(), opts, req)
	s.Require().Error(permitOnlyErr)
	s.Require().NotErrorIs(permitOnlyErr, permit2.ErrAllowanceExpired)

	noBalance := rpc.NewStateOverride().
		WithStateDiff(s.permit2Contract, permitAllowanceSlot, permitWord).
		WithStateDiff(s.currency0, tokenAllowanceSlot, amountWord)
	opts = bind.NewCallOptions().WithFrom(ghost).WithStateOverride(noBalance)
	noBalanceErr := s.universalRouter.CallExecute(s.T().Context(), opts, req)
	s.Require().Error(noBalanceErr)

	full := rpc.NewStateOverride().
		WithStateDiff(s.permit2Contract, permitAllowanceSlot, permitWord).
		WithStateDiff(s.currency0, tokenAllowanceSlot, amountWord).
		WithStateDiff(s.currency0, balanceSlot, amountWord)
	opts = bind.NewCallOptions().WithFrom(ghost).WithStateOverride(full)
	s.Require().NoError(s.universalRouter.CallExecute(s.T().Context(), opts, req))

	permitAllowance, err := s.permit2.Allowance(
		s.T().Context(),
		bind.NewCallOptions().WithStateOverride(full),
		permit2.NewAllowanceRequest(s.permit2Contract, ghost, s.currency0, s.router),
	)
	s.Require().NoError(err)
	s.Require().Zero(s.SwapAmountIn.Cmp(permitAllowance.Amount))
	s.Require().Zero(expiration.Cmp(permitAllowance.Expiration))
	s.Require().Zero(permitAllowance.Nonce.Sign())

	commands, inputs, err := plan.Encode()
	s.Require().NoError(err)
	calldata, err := EncodeExecuteWithDeadline(commands, inputs, req.Deadline)
	s.Require().NoError(err)
	_, packErr := tx.NewDynamicFeeTxBuilder().Build(s.T().Context(), tx.NewDynamicFeeTxConfigurator(ghost, s.router, big.NewInt(0), calldata), s.client)
	s.Require().Error(packErr)
	cfg := tx.NewDynamicFeeTxConfigurator(ghost, s.router, big.NewInt(0), calldata).WithStateOverride(full)
	packed, err := tx.NewDynamicFeeTxBuilder().Build(s.T().Context(), cfg, s.client)
	s.Require().NoError(err)
	s.Require().Greater(packed.Gas(), uint64(21_000))

	s.T().Logf("UniversalRouter Test31CallExecuteWithoutApprovalsNeedsOverrides Result")
	s.T().Logf("\tghost %s swaps %s of %s with no balance, approval or permit", ghost, s.SwapAmountIn, s.currency0)
	s.T().Logf("\ttoken balance slot %x", balanceSlot)
	s.T().Logf("\ttoken allowance(ghost, Permit2) slot %x", tokenAllowanceSlot)
	s.T().Logf("\tPermit2 allowance(ghost, token, router) slot %x", permitAllowanceSlot)
	s.T().Logf("\tPermit2 packed word %x", permitWord)
	s.T().Logf("\tno override: %v", plainErr)
	s.T().Logf("\tPermit2 allowance only: %v", permitOnlyErr)
	s.T().Logf("\tPermit2 + token allowance, no balance: %v", noBalanceErr)
	s.T().Logf("\tall three overrides: success")
	s.T().Logf("\tPermit2.allowance under override: amount %s", permitAllowance.Amount)
	s.T().Logf("\t\texpiration %s, nonce %s", permitAllowance.Expiration, permitAllowance.Nonce)
	s.T().Logf("\tPack without override: %v", packErr)
	s.T().Logf("\tPack with override: %d gas", packed.Gas())
}

func (s *UniversalRouterSuite) Test32Permit2ApproveThenSwapBackToBack() {
	expiration := big.NewInt(time.Now().Add(time.Hour).Unix())
	resetTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	resetTx, err := s.permit2.Approve(
		s.T().Context(),
		bind.NewTransactOptions(s.signer, resetTmpl),
		permit2.NewApproveRequest(s.permit2Contract, s.currency0, s.router, big.NewInt(0), expiration),
	)
	s.Require().NoError(err)
	resetHash, err := resetTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, resetTx.MaxFee())
	s.mu.Unlock()
	resetReceipt, err := tx.WaitForReceipt(
		s.T().Context(),
		s.client,
		resetHash,
		s.ReceiptPollInterval,
		s.ReceiptTimeout,
	)
	s.Require().NoError(err)
	s.Require().True(resetReceipt.Status, "Permit2 reset approve reverted")

	allowance, err := s.permit2.Allowance(
		s.T().Context(),
		bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(resetReceipt.BlockNumber)),
		permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency0, s.router),
	)
	s.Require().NoError(err)
	s.Require().Zero(allowance.Amount.Sign())
	s.Require().Zero(expiration.Cmp(allowance.Expiration))

	ownerKey, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256), s.from, big.NewInt(1))
	s.Require().NoError(err)
	tokenKey, err := abi.Pack(
		abi.NewTypes(abi.Address, abi.Uint256),
		s.currency0,
		new(big.Int).SetBytes(core.Keccak256(ownerKey).Bytes()),
	)
	s.Require().NoError(err)
	spenderKey, err := abi.Pack(
		abi.NewTypes(abi.Address, abi.Uint256),
		s.router,
		new(big.Int).SetBytes(core.Keccak256(tokenKey).Bytes()),
	)
	s.Require().NoError(err)
	var permitAllowanceSlot, permitWord [32]byte
	copy(permitAllowanceSlot[:], core.Keccak256(spenderKey).Bytes())
	packedWord := new(big.Int).Lsh(allowance.Nonce, 208)
	packedWord.Or(packedWord, new(big.Int).Lsh(expiration, 160))
	packedWord.Or(packedWord, s.SwapAmountIn)
	packedWord.FillBytes(permitWord[:])
	override := rpc.NewStateOverride().WithStateDiff(s.permit2Contract, permitAllowanceSlot, permitWord)

	swapInput := v4.NewExactInputSingleParams(s.key, true, s.SwapAmountIn, big.NewInt(1), big.NewInt(0), []byte{})
	actions := v4.NewPlanner()
	s.Require().NoError(actions.AppendSwapExactInSingle(swapInput))
	s.Require().NoError(actions.AppendSettleAll(s.currency0, s.SwapAmountIn))
	s.Require().NoError(actions.AppendTakeAll(s.currency1, big.NewInt(1)))
	plan := NewPlanner().Append(NewV4SwapInputFromPlanner(actions))
	req := NewExecuteRequest(s.router, plan, big.NewInt(time.Now().Add(10*time.Minute).Unix()), nil)

	unapprovedErr := s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), req)
	s.Require().ErrorIs(unapprovedErr, permit2.ErrInsufficientAllowance)

	var nonceHex string
	e := rpc.ETHGetTransactionCount("nonce", s.from.String(), rpc.BlockTagPending, &nonceHex)
	s.Require().NoError(s.client.Call(s.T().Context(), e))
	nonce, err := encoding.Hex.DecodeUint64(nonceHex)
	s.Require().NoError(err)

	approveTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithNonce(nonce)
	approveTx, err := s.permit2.Approve(
		s.T().Context(),
		bind.NewTransactOptions(s.signer, approveTmpl),
		permit2.NewApproveRequest(s.permit2Contract, s.currency0, s.router, s.SwapAmountIn, expiration),
	)
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)

	swapTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithNonce(nonce + 1).
		WithStateOverride(override)
	swapOpts := bind.NewTransactOptions(s.signer, swapTmpl)
	swapTx, err := s.universalRouter.Execute(s.T().Context(), swapOpts, req)
	s.Require().NoError(err)
	swapHash, err := swapTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, approveTx.MaxFee())
	s.totalFee.Add(s.totalFee, swapTx.MaxFee())
	s.mu.Unlock()

	approveReceipt, err := tx.WaitForReceipt(
		s.T().Context(),
		s.client,
		approveHash,
		s.ReceiptPollInterval,
		s.ReceiptTimeout,
	)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "Permit2 approve reverted")
	swapReceipt, err := tx.WaitForReceipt(
		s.T().Context(),
		s.client,
		swapHash,
		s.ReceiptPollInterval,
		s.ReceiptTimeout,
	)
	s.Require().NoError(err)
	s.Require().True(swapReceipt.Status, "execute reverted with its override-based gas limit")
	s.Require().LessOrEqual(approveReceipt.GasUsed, approveTx.Gas())
	s.Require().LessOrEqual(swapReceipt.GasUsed, swapTx.Gas())

	swaps, err := v4.ExtractSwap(swapReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().Zero(new(big.Int).Neg(s.SwapAmountIn).Cmp(swaps[0].Amount0))

	allowanceAfter, err := s.permit2.Allowance(
		s.T().Context(),
		bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(swapReceipt.BlockNumber)),
		permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency0, s.router),
	)
	s.Require().NoError(err)
	s.Require().Zero(allowanceAfter.Amount.Sign())
	s.Require().Zero(expiration.Cmp(allowanceAfter.Expiration))
	s.Require().Zero(allowance.Nonce.Cmp(allowanceAfter.Nonce))

	approvePrice := approveReceipt.EffectiveGasPrice
	s.Require().NotNil(approvePrice)
	swapPrice := swapReceipt.EffectiveGasPrice
	s.Require().NotNil(swapPrice)
	approveFee := new(big.Int).Mul(new(big.Int).SetUint64(approveReceipt.GasUsed), approvePrice)
	swapFee := new(big.Int).Mul(new(big.Int).SetUint64(swapReceipt.GasUsed), swapPrice)

	overrideJSON, err := override.MarshalJSON()
	s.Require().NoError(err)
	s.T().Logf("UniversalRouter Test32Permit2ApproveThenSwapBackToBack Result")
	s.T().Logf("\treset Permit2 allowance to 0 until %s", expiration)
	s.T().Logf("\t\ttx %s, block %d", resetHash, resetReceipt.BlockNumber)
	s.T().Logf("\twithout approval: %v", unapprovedErr)
	s.T().Logf("\toverride for swap estimate: %s", overrideJSON)
	s.T().Logf("\tstep 1 Permit2.approve(%s, %s, %s, %s)", s.currency0, s.router, s.SwapAmountIn, expiration)
	s.T().Logf("\t\ttx %s, nonce %d, block %d", approveHash, approveTx.AddressNonce(), approveReceipt.BlockNumber)
	s.T().Logf("\t\testimated limit %d, gasUsed %d", approveTx.Gas(), approveReceipt.GasUsed)
	s.T().Logf("\t\tused %d%% of the estimate", approveReceipt.GasUsed*100/approveTx.Gas())
	s.T().Logf("\t\teffectiveGasPrice %s wei, fee %s wei", approvePrice, approveFee)
	s.T().Logf("\tstep 2 execute(V4_SWAP %s %s -> %s)", s.SwapAmountIn, s.currency0, s.currency1)
	s.T().Logf("\t\ttx %s, nonce %d, block %d", swapHash, swapTx.AddressNonce(), swapReceipt.BlockNumber)
	s.T().Logf("\t\testimated limit %d, gasUsed %d", swapTx.Gas(), swapReceipt.GasUsed)
	s.T().Logf("\t\tused %d%% of the estimate", swapReceipt.GasUsed*100/swapTx.Gas())
	s.T().Logf("\t\teffectiveGasPrice %s wei, fee %s wei", swapPrice, swapFee)
	s.T().Logf("\t\tAmount0/Amount1: %s / %s", swaps[0].Amount0, swaps[0].Amount1)
	s.T().Logf("\ttotal")
	s.T().Logf("\t\testimated %d gas", approveTx.Gas()+swapTx.Gas())
	s.T().Logf("\t\tused %d gas", approveReceipt.GasUsed+swapReceipt.GasUsed)
	s.T().Logf("\t\tfee %s wei %s", new(big.Int).Add(approveFee, swapFee), s.NativeSymbol)
	s.T().Logf("\tPermit2 allowance after: amount %s", allowanceAfter.Amount)
	s.T().Logf("\t\texpiration %s, nonce %s", allowanceAfter.Expiration, allowanceAfter.Nonce)
}

func (s *UniversalRouterSuite) Test33SimulateApproveAndPermitSwapThenSend() {
	allowance, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency0, s.router))
	s.Require().NoError(err)

	expiration := big.NewInt(time.Now().Add(time.Hour).Unix())
	deadline := big.NewInt(time.Now().Add(10 * time.Minute).Unix())
	permitSingle := permit2.NewPermitSingle(permit2.NewPermitDetails(s.currency0, s.SwapAmountIn, expiration, allowance.Nonce), s.router, deadline)
	sig, err := permitSingle.Sign(permit2.NewDomain(s.ChainID, s.permit2Contract), s.signer)
	s.Require().NoError(err)

	actions := v4.NewPlanner()
	s.Require().NoError(actions.AppendSwapExactInSingle(v4.NewExactInputSingleParams(s.key, true, s.SwapAmountIn, big.NewInt(1), big.NewInt(0), []byte{})))
	s.Require().NoError(actions.AppendSettleAll(s.currency0, s.SwapAmountIn))
	s.Require().NoError(actions.AppendTakeAll(s.currency1, big.NewInt(1)))
	plan := NewPlanner().
		Append(NewPermit2PermitInput(permitSingle, sig.LegacyBytes())).
		Append(NewV4SwapInputFromPlanner(actions))
	executeData, err := plan.Calldata(deadline)
	s.Require().NoError(err)
	approveData, err := erc20.EncodeApprove(s.permit2Contract, s.MintValue)
	s.Require().NoError(err)

	results, err := bind.Simulate(s.T().Context(), s.client, bind.NewSimulateOptions(), []bind.SimulateCall{
		bind.NewSimulateCall(s.from, s.currency0, nil, approveData),
		bind.NewSimulateCall(s.from, s.router, nil, executeData),
	})
	s.Require().NoError(err)
	s.Require().Len(results, 2)
	s.Require().True(results[0].Success, "%v", results[0].Error)
	s.Require().True(results[1].Success, "%v", results[1].Error)

	approvals, err := erc20.ExtractApprovals(results[0].Logs)
	s.Require().NoError(err)
	s.Require().Len(approvals, 1)
	s.Require().True(approvals[0].Spender.Equal(s.permit2Contract))
	s.Require().Zero(s.MintValue.Cmp(approvals[0].Value))
	simulatedSwaps, err := v4.ExtractSwap(results[1].Logs)
	s.Require().NoError(err)
	s.Require().Len(simulatedSwaps, 1)
	s.Require().Zero(new(big.Int).Neg(s.SwapAmountIn).Cmp(simulatedSwaps[0].Amount0))
	s.Require().Positive(simulatedSwaps[0].Amount1.Sign())

	var nonceHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetTransactionCount("nonce", s.from.String(), rpc.BlockTagPending, &nonceHex)))
	nonce, err := encoding.Hex.DecodeUint64(nonceHex)
	s.Require().NoError(err)

	approveTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithNonce(nonce).
		WithGasLimit(results[0].GasUsed * s.LimitBuffer / 100)
	approveTx, err := s.erc20.Approve(
		s.T().Context(),
		bind.NewTransactOptions(s.signer, approveTmpl),
		erc20.NewApproveRequest(s.currency0, s.permit2Contract, s.MintValue),
	)
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)

	executeTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithNonce(nonce + 1).
		WithGasLimit(results[1].GasUsed * s.LimitBuffer / 100)
	executeTx, err := s.universalRouter.Execute(
		s.T().Context(),
		bind.NewTransactOptions(s.signer, executeTmpl),
		plan.ExecuteRequest(s.router, deadline, nil),
	)
	s.Require().NoError(err)
	executeHash, err := executeTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, approveTx.MaxFee())
	s.totalFee.Add(s.totalFee, executeTx.MaxFee())
	s.mu.Unlock()

	approveReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve reverted with its simulated gas limit")
	executeReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, executeHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(executeReceipt.Status, "execute reverted with its simulated gas limit")
	s.Require().LessOrEqual(approveReceipt.GasUsed, approveTx.Gas())
	s.Require().LessOrEqual(executeReceipt.GasUsed, executeTx.Gas())

	swaps, err := v4.ExtractSwap(executeReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().Zero(new(big.Int).Neg(s.SwapAmountIn).Cmp(swaps[0].Amount0))

	allowanceAfter, err := s.permit2.Allowance(
		s.T().Context(),
		bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(executeReceipt.BlockNumber)),
		permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency0, s.router),
	)
	s.Require().NoError(err)
	s.Require().Zero(allowanceAfter.Amount.Sign())
	s.Require().Zero(new(big.Int).Add(allowance.Nonce, big.NewInt(1)).Cmp(allowanceAfter.Nonce))

	s.T().Logf("UniversalRouter Test33SimulateApproveAndPermitSwapThenSend Result")
	s.T().Logf("\tsimulate step 1 approve(Permit2, %s): gasUsed %d", s.MintValue, results[0].GasUsed)
	s.T().Logf("\tsimulate step 2 execute(PERMIT2_PERMIT %s, V4_SWAP): gasUsed %d", s.SwapAmountIn, results[1].GasUsed)
	s.T().Logf("\t\tsimulated Amount0/Amount1: %s / %s", simulatedSwaps[0].Amount0, simulatedSwaps[0].Amount1)
	s.T().Logf("\tsent approve: nonce %d, limit %d, gasUsed %d, tx %s", approveTx.AddressNonce(), approveTx.Gas(), approveReceipt.GasUsed, approveHash)
	s.T().Logf("\tsent execute: nonce %d, limit %d, gasUsed %d, tx %s", executeTx.AddressNonce(), executeTx.Gas(), executeReceipt.GasUsed, executeHash)
	s.T().Logf("\t\tmined Amount0/Amount1: %s / %s", swaps[0].Amount0, swaps[0].Amount1)
	s.T().Logf("\tsimulated vs mined gasUsed: approve %d / %d, execute %d / %d", results[0].GasUsed, approveReceipt.GasUsed, results[1].GasUsed, executeReceipt.GasUsed)
	s.T().Logf("\tPermit2 allowance after: amount %s, nonce %s -> %s", allowanceAfter.Amount, allowance.Nonce, allowanceAfter.Nonce)
}

func (s *UniversalRouterSuite) Test34SimulateKeylessSwapNeedsOverrides() {
	ghost := types.NewAddressFromBytes(core.Keccak256([]byte("go-evmkit-universal-router-simulate-ghost")).Bytes())
	expiration := big.NewInt(time.Now().Add(time.Hour).Unix())

	balanceKey, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256), ghost, big.NewInt(0))
	s.Require().NoError(err)
	var balanceSlot [32]byte
	copy(balanceSlot[:], core.Keccak256(balanceKey).Bytes())

	tokenOwnerKey, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256), ghost, big.NewInt(1))
	s.Require().NoError(err)
	tokenAllowanceKey, err := abi.Pack(
		abi.NewTypes(abi.Address, abi.Uint256),
		s.permit2Contract,
		new(big.Int).SetBytes(core.Keccak256(tokenOwnerKey).Bytes()),
	)
	s.Require().NoError(err)
	var tokenAllowanceSlot [32]byte
	copy(tokenAllowanceSlot[:], core.Keccak256(tokenAllowanceKey).Bytes())

	permitOwnerKey, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256), ghost, big.NewInt(1))
	s.Require().NoError(err)
	permitTokenKey, err := abi.Pack(
		abi.NewTypes(abi.Address, abi.Uint256),
		s.currency0,
		new(big.Int).SetBytes(core.Keccak256(permitOwnerKey).Bytes()),
	)
	s.Require().NoError(err)
	permitSpenderKey, err := abi.Pack(
		abi.NewTypes(abi.Address, abi.Uint256),
		s.router,
		new(big.Int).SetBytes(core.Keccak256(permitTokenKey).Bytes()),
	)
	s.Require().NoError(err)
	var permitAllowanceSlot [32]byte
	copy(permitAllowanceSlot[:], core.Keccak256(permitSpenderKey).Bytes())

	var amountWord, permitWord [32]byte
	s.SwapAmountIn.FillBytes(amountWord[:])
	new(big.Int).Or(new(big.Int).Lsh(expiration, 160), s.SwapAmountIn).FillBytes(permitWord[:])

	actions := v4.NewPlanner()
	s.Require().NoError(actions.AppendSwapExactInSingle(v4.NewExactInputSingleParams(s.key, true, s.SwapAmountIn, big.NewInt(1), big.NewInt(0), []byte{})))
	s.Require().NoError(actions.AppendSettleAll(s.currency0, s.SwapAmountIn))
	s.Require().NoError(actions.AppendTakeAll(s.currency1, big.NewInt(1)))
	executeData, err := NewPlanner().Append(NewV4SwapInputFromPlanner(actions)).Calldata(big.NewInt(time.Now().Add(10 * time.Minute).Unix()))
	s.Require().NoError(err)
	balanceOfData, err := erc20.EncodeBalanceOf(ghost)
	s.Require().NoError(err)
	calls := []bind.SimulateCall{
		bind.NewSimulateCall(ghost, s.router, nil, executeData),
		bind.NewSimulateCall(ghost, s.currency1, nil, balanceOfData),
	}

	plain, err := bind.Simulate(s.T().Context(), s.client, nil, calls)
	s.Require().NoError(err)
	s.Require().Len(plain, 2)
	s.Require().False(plain[0].Success)
	s.Require().NotNil(plain[0].Error)
	plainErr := MapRevertError(plain[0].Error)
	s.Require().ErrorIs(plainErr, permit2.ErrAllowanceExpired)
	s.Require().True(plain[1].Success)
	s.Require().Equal(make([]byte, 32), plain[1].ReturnData)

	override := rpc.NewStateOverride().
		WithStateDiff(s.permit2Contract, permitAllowanceSlot, permitWord).
		WithStateDiff(s.currency0, tokenAllowanceSlot, amountWord).
		WithStateDiff(s.currency0, balanceSlot, amountWord)
	results, err := bind.Simulate(s.T().Context(), s.client, bind.NewSimulateOptions().WithStateOverride(override), calls)
	s.Require().NoError(err)
	s.Require().Len(results, 2)
	s.Require().True(results[0].Success, "%v", results[0].Error)
	s.Require().Positive(results[0].GasUsed)

	swaps, err := v4.ExtractSwap(results[0].Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().Zero(new(big.Int).Neg(s.SwapAmountIn).Cmp(swaps[0].Amount0))
	s.Require().True(results[1].Success)
	s.Require().Zero(swaps[0].Amount1.Cmp(new(big.Int).SetBytes(results[1].ReturnData)))

	overrideJSON, err := override.MarshalJSON()
	s.Require().NoError(err)
	s.T().Logf("UniversalRouter Test34SimulateKeylessSwapNeedsOverrides Result")
	s.T().Logf("\tghost %s swaps %s of %s with no balance, approval or permit", ghost, s.SwapAmountIn, s.currency0)
	s.T().Logf("\twithout override: success %t, gasUsed %d, mapped %v", plain[0].Success, plain[0].GasUsed, plainErr)
	s.T().Logf("\toverride: %s", overrideJSON)
	s.T().Logf("\twith override: success %t, gasUsed %d", results[0].Success, results[0].GasUsed)
	s.T().Logf("\t\tAmount0/Amount1: %s / %s", swaps[0].Amount0, swaps[0].Amount1)
	s.T().Logf("\t\tbalanceOf(ghost) of %s right after: %s", s.currency1, new(big.Int).SetBytes(results[1].ReturnData))
}

func (s *UniversalRouterSuite) Test35FeePayerSwapViaCalibur() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())

	fundTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	fundTx, err := s.erc20.Transfer(s.T().Context(), bind.NewTransactOptions(s.signer, fundTmpl), erc20.NewTransferRequest(s.currency0, authority, s.SwapAmountIn))
	s.Require().NoError(err)
	fundHash, err := fundTx.Hash()
	s.Require().NoError(err)
	fundReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, fundHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(fundReceipt.Status, "funding transfer reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, fundTx.MaxFee())
	s.authorities = append(s.authorities, authorityKey)
	s.mu.Unlock()

	auth, err := eip7702.NewAuthorization(s.ChainID, s.caliburContract, 0)
	s.Require().NoError(err)
	s.Require().NoError(auth.Sign(authorityKey))
	s.Require().NoError(eip7702.CheckAuthorization(auth, authority, s.ChainID, s.caliburContract))

	expiration := big.NewInt(time.Now().Add(time.Hour).Unix())
	deadline := big.NewInt(time.Now().Add(10 * time.Minute).Unix())
	actions := v4.NewPlanner()
	s.Require().NoError(actions.AppendSwapExactInSingle(v4.NewExactInputSingleParams(s.key, true, s.SwapAmountIn, big.NewInt(1), big.NewInt(0), []byte{})))
	s.Require().NoError(actions.AppendSettleAll(s.currency0, s.SwapAmountIn))
	s.Require().NoError(actions.AppendTakeAll(s.currency1, big.NewInt(1)))
	executeData, err := NewPlanner().Append(NewV4SwapInputFromPlanner(actions)).Calldata(deadline)
	s.Require().NoError(err)
	approveData, err := erc20.EncodeApprove(s.permit2Contract, s.SwapAmountIn)
	s.Require().NoError(err)
	permitApproveData, err := permit2.EncodeApprove(s.currency0, s.router, s.SwapAmountIn, expiration)
	s.Require().NoError(err)

	nonce, err := calibur.PackNonce(big.NewInt(0), 0)
	s.Require().NoError(err)
	signedCall := calibur.NewSignedBatchedCall(*calibur.NewBatchedCall([]erc7821.Call{
		*erc7821.NewCall(s.currency0, nil, approveData),
		*erc7821.NewCall(s.permit2Contract, nil, permitApproveData),
		*erc7821.NewCall(s.router, nil, executeData),
	}, true), nonce, calibur.RootKeyHash, s.from, deadline)
	sig, err := signedCall.Sign(calibur.NewCaliburDomain(s.ChainID, authority, s.caliburContract, 0), authorityKey)
	s.Require().NoError(err)
	wrapped, err := calibur.WrapSignature(sig.LegacyBytes(), nil)
	s.Require().NoError(err)
	req := calibur.NewExecuteSignedRequest(authority, signedCall, wrapped)

	designator, err := eip7702.EncodeDelegation(s.caliburContract)
	s.Require().NoError(err)
	signedCalldata, err := calibur.EncodeExecuteSigned(signedCall, wrapped)
	s.Require().NoError(err)
	preview, err := bind.Simulate(s.T().Context(), s.client, bind.NewSimulateOptions().WithStateOverride(rpc.NewStateOverride().WithCode(authority, designator)), []bind.SimulateCall{
		bind.NewSimulateCall(s.from, authority, nil, signedCalldata),
	})
	s.Require().NoError(err)
	s.Require().Len(preview, 1)
	s.Require().True(preview[0].Success, "%v", calibur.MapRevertError(preview[0].Error))
	previewSwaps, err := v4.ExtractSwap(preview[0].Logs)
	s.Require().NoError(err)
	s.Require().Len(previewSwaps, 1)

	cfg := tx.NewSetCodeTxConfigurator(nil, nil, nil, nil, []core.Authorization{*auth}).
		WithGasLimitBuffer(s.LimitBuffer)
	var tmpl tx.Template = cfg
	if s.nodeInterface != nil {
		tmpl = nodeinterface.NewSetCodeTemplate(s.nodeInterface, cfg)
	}
	sentTx, err := s.calibur.ExecuteSigned(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), req)
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test35FeePayerSwapViaCalibur: fee payer sent delegate + approve/permit/swap batch for %s, tx %s", authority, hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "fee-paid swap reverted")

	swaps, err := v4.ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().Zero(new(big.Int).Neg(s.SwapAmountIn).Cmp(swaps[0].Amount0))
	s.Require().Positive(swaps[0].Amount1.Sign())

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	inBalance, err := s.erc20.BalanceOf(s.T().Context(), atBlock, erc20.NewBalanceOfRequest(s.currency0, authority))
	s.Require().NoError(err)
	s.Require().Zero(inBalance.Sign())
	outBalance, err := s.erc20.BalanceOf(s.T().Context(), atBlock, erc20.NewBalanceOfRequest(s.currency1, authority))
	s.Require().NoError(err)
	s.Require().Zero(outBalance.Cmp(swaps[0].Amount1))
	allowance, err := s.permit2.Allowance(s.T().Context(), atBlock, permit2.NewAllowanceRequest(s.permit2Contract, authority, s.currency0, s.router))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Amount.Sign())

	var nativeHex, nonceHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("native", authority.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &nativeHex)))
	s.Require().Equal("0x0", nativeHex, "the account must not pay anything")
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetTransactionCount("nonce", authority.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &nonceHex)))
	s.Require().Equal("0x1", nonceHex)
	seq, err := s.calibur.GetSeq(s.T().Context(), atBlock, calibur.NewGetSeqRequest(authority, big.NewInt(0)))
	s.Require().NoError(err)
	s.Require().Equal(int64(1), seq.Int64())

	s.T().Logf("UniversalRouter Test35FeePayerSwapViaCalibur Result")
	s.T().Logf("\taccount %s (0 native) swapped %s of %s for %s of %s", authority, s.SwapAmountIn, s.currency0, swaps[0].Amount1, s.currency1)
	s.T().Logf("\tpreview gasUsed %d (override), mined gasUsed %d / limit %d", preview[0].GasUsed, receipt.GasUsed, sentTx.Gas())
	s.T().Logf("\tfee payer %s paid for tx %s (block %d)", s.from, hash, receipt.BlockNumber)
}

func (s *UniversalRouterSuite) Test36FeePayerV4ExactInWithApprovals() {
	seq, err := s.calibur.GetSeq(s.T().Context(), nil, calibur.NewGetSeqRequest(s.account, big.NewInt(0)))
	s.Require().NoError(err)
	nonce, err := calibur.PackNonce(big.NewInt(0), seq.Uint64())
	s.Require().NoError(err)
	expiration := big.NewInt(time.Now().Add(time.Hour).Unix())
	deadline := big.NewInt(time.Now().Add(10 * time.Minute).Unix())

	actions := v4.NewPlanner()
	s.Require().NoError(actions.AppendSwapExactInSingle(v4.NewExactInputSingleParams(s.key, true, s.SwapAmountIn, big.NewInt(1), big.NewInt(0), []byte{})))
	s.Require().NoError(actions.AppendSettleAll(s.currency0, s.SwapAmountIn))
	s.Require().NoError(actions.AppendTakeAll(s.currency1, big.NewInt(1)))
	executeData, err := NewPlanner().Append(NewV4SwapInputFromPlanner(actions)).Calldata(deadline)
	s.Require().NoError(err)
	approveData, err := erc20.EncodeApprove(s.permit2Contract, s.SwapAmountIn)
	s.Require().NoError(err)
	permitApproveData, err := permit2.EncodeApprove(s.currency0, s.router, s.SwapAmountIn, expiration)
	s.Require().NoError(err)
	calls := []erc7821.Call{
		*erc7821.NewCall(s.currency0, nil, approveData),
		*erc7821.NewCall(s.permit2Contract, nil, permitApproveData),
		*erc7821.NewCall(s.router, nil, executeData),
	}

	signedCall := calibur.NewSignedBatchedCall(*calibur.NewBatchedCall(calls, true), nonce, calibur.RootKeyHash, s.from, deadline)
	domain := s.accountDomain
	digest, err := signedCall.Hash(domain)
	s.Require().NoError(err)
	sig, err := signedCall.Sign(domain, s.accountKey)
	s.Require().NoError(err)
	wrapped, err := calibur.WrapSignature(sig.LegacyBytes(), nil)
	s.Require().NoError(err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.calibur.ExecuteSigned(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), calibur.NewExecuteSignedRequest(s.account, signedCall, wrapped))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test36FeePayerV4ExactInWithApprovals: fee payer %s sent Calibur execute for account %s (nonce %d, limit %d), tx %s", s.from, s.account, sentTx.AddressNonce(), sentTx.Gas(), hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "fee-paid V4 swap reverted")

	swaps, err := v4.ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().True(swaps[0].Sender.Equal(s.router))
	s.Require().Zero(new(big.Int).Neg(s.SwapAmountIn).Cmp(swaps[0].Amount0))
	s.Require().Positive(swaps[0].Amount1.Sign())
	approvals, err := erc20.ExtractApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().NotEmpty(approvals)
	s.Require().True(approvals[0].Owner.Equal(s.account))
	s.Require().True(approvals[0].Spender.Equal(s.permit2Contract))

	beforeAt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	tokens := []types.Address{*s.currency0, *s.currency1}
	var after *erc20.AddressBalances
	s.Require().Eventually(func() bool {
		after, err = s.erc20.AddressBalances(s.T().Context(), atBlock, erc20.NewAddressBalancesRequest(s.multicall, s.account, tokens, false))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "account balances not readable at the receipt block")
	before, err := s.erc20.AddressBalances(s.T().Context(), beforeAt, erc20.NewAddressBalancesRequest(s.multicall, s.account, tokens, false))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(before.Tokens[0].Amount, s.SwapAmountIn).Cmp(after.Tokens[0].Amount))
	s.Require().Zero(new(big.Int).Add(before.Tokens[1].Amount, swaps[0].Amount1).Cmp(after.Tokens[1].Amount))

	var nativeBeforeHex, nativeAfterHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("native", s.account.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber-1), &nativeBeforeHex)))
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("native", s.account.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &nativeAfterHex)))
	s.Require().Equal(nativeBeforeHex, nativeAfterHex, "the account must not pay for gas")
	seqAfter, err := s.calibur.GetSeq(s.T().Context(), atBlock, calibur.NewGetSeqRequest(s.account, big.NewInt(0)))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(seq, big.NewInt(1)).Cmp(seqAfter))
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)

	s.T().Logf("UniversalRouter Test36FeePayerV4ExactInWithApprovals Result")
	s.T().Logf("\tfee payer %s, account %s (delegated to Calibur %s)", s.from, s.account, s.caliburContract)
	s.T().Logf("\tsigned batch: seq %s, nonce %s, executor %s, deadline %s, digest %s", seq, nonce, s.from, deadline, digest)
	s.T().Logf("\t\tcall 0: %s.approve(Permit2 %s, %s)", s.currency0, s.permit2Contract, s.SwapAmountIn)
	s.T().Logf("\t\tcall 1: Permit2.approve(%s, router %s, %s, expiration %s)", s.currency0, s.router, s.SwapAmountIn, expiration)
	s.T().Logf("\t\tcall 2: router.execute(V4_SWAP exact-in %s %s -> %s)", s.SwapAmountIn, s.currency0, s.currency1)
	s.T().Logf("\tswap Amount0/Amount1: %s / %s", swaps[0].Amount0, swaps[0].Amount1)
	s.T().Logf("\taccount %s: %s -> %s, %s: %s -> %s", s.currency0, before.Tokens[0].Amount, after.Tokens[0].Amount, s.currency1, before.Tokens[1].Amount, after.Tokens[1].Amount)
	s.T().Logf("\taccount native: %s -> %s, Calibur seq %s -> %s", nativeBeforeHex, nativeAfterHex, seq, seqAfter)
	s.T().Logf("\ttx %s (block %d, gas %d / limit %d, price %s, fee %s paid by %s)", hash, receipt.BlockNumber, receipt.GasUsed, sentTx.Gas(), price, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)), s.from)
}

func (s *UniversalRouterSuite) Test37FeePayerV4ExactOutWithPermit2Signature() {
	allowance, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.account, s.currency1, s.router))
	s.Require().NoError(err)
	expiration := big.NewInt(time.Now().Add(time.Hour).Unix())
	deadline := big.NewInt(time.Now().Add(10 * time.Minute).Unix())
	permitSingle := permit2.NewPermitSingle(permit2.NewPermitDetails(s.currency1, s.PermitAmount, expiration, allowance.Nonce), s.router, deadline)
	permitDomain := permit2.NewDomain(s.ChainID, s.permit2Contract)
	permitDigest, err := permitSingle.Hash(permitDomain)
	s.Require().NoError(err)
	permitSig, err := permitSingle.Sign(permitDomain, s.accountKey)
	s.Require().NoError(err)

	var permitHash [32]byte
	copy(permitHash[:], permitDigest.Bytes())
	valid, err := s.calibur.IsValidSignature(s.T().Context(), nil, erc1271.NewIsValidSignatureRequest(s.account, permitHash, permitSig.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().True(valid, "Calibur must accept the account's raw ECDSA signature through ERC-1271")

	actions := v4.NewPlanner()
	s.Require().NoError(actions.AppendSwapExactOutSingle(v4.NewExactOutputSingleParams(s.key, false, s.SwapAmountOut, s.SwapAmountIn, big.NewInt(0), []byte{})))
	s.Require().NoError(actions.AppendSettleAll(s.currency1, s.SwapAmountIn))
	s.Require().NoError(actions.AppendTakeAll(s.currency0, s.SwapAmountOut))
	executeData, err := NewPlanner().
		Append(NewPermit2PermitInput(permitSingle, permitSig.LegacyBytes())).
		Append(NewV4SwapInputFromPlanner(actions)).
		Calldata(deadline)
	s.Require().NoError(err)
	approveData, err := erc20.EncodeApprove(s.permit2Contract, s.PermitAmount)
	s.Require().NoError(err)

	seq, err := s.calibur.GetSeq(s.T().Context(), nil, calibur.NewGetSeqRequest(s.account, big.NewInt(0)))
	s.Require().NoError(err)
	nonce, err := calibur.PackNonce(big.NewInt(0), seq.Uint64())
	s.Require().NoError(err)
	signedCall := calibur.NewSignedBatchedCall(*calibur.NewBatchedCall([]erc7821.Call{
		*erc7821.NewCall(s.currency1, nil, approveData),
		*erc7821.NewCall(s.router, nil, executeData),
	}, true), nonce, calibur.RootKeyHash, s.from, deadline)
	domain := s.accountDomain
	digest, err := signedCall.Hash(domain)
	s.Require().NoError(err)
	sig, err := signedCall.Sign(domain, s.accountKey)
	s.Require().NoError(err)
	wrapped, err := calibur.WrapSignature(sig.LegacyBytes(), nil)
	s.Require().NoError(err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.calibur.ExecuteSigned(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), calibur.NewExecuteSignedRequest(s.account, signedCall, wrapped))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test37FeePayerV4ExactOutWithPermit2Signature: fee payer sent Calibur execute with PERMIT2_PERMIT signed by %s, tx %s", s.account, hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "fee-paid permit swap reverted")

	swaps, err := v4.ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().Zero(s.SwapAmountOut.Cmp(swaps[0].Amount0))
	s.Require().Negative(swaps[0].Amount1.Sign())
	s.Require().LessOrEqual(new(big.Int).Neg(swaps[0].Amount1).Cmp(s.SwapAmountIn), 0)

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	var allowanceAfter *permit2.PackedAllowance
	s.Require().Eventually(func() bool {
		allowanceAfter, err = s.permit2.Allowance(s.T().Context(), atBlock, permit2.NewAllowanceRequest(s.permit2Contract, s.account, s.currency1, s.router))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "allowance not readable at the receipt block")
	s.Require().Zero(new(big.Int).Add(s.PermitAmount, swaps[0].Amount1).Cmp(allowanceAfter.Amount))
	s.Require().Zero(new(big.Int).Add(allowance.Nonce, big.NewInt(1)).Cmp(allowanceAfter.Nonce))

	var nativeBeforeHex, nativeAfterHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("native", s.account.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber-1), &nativeBeforeHex)))
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("native", s.account.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &nativeAfterHex)))
	s.Require().Equal(nativeBeforeHex, nativeAfterHex, "the account must not pay for gas")

	s.T().Logf("UniversalRouter Test37FeePayerV4ExactOutWithPermit2Signature Result")
	s.T().Logf("\tPermit2 permit for %s signed by account %s (EOA key), digest %s", s.currency1, s.account, permitDigest)
	s.T().Logf("\tCalibur isValidSignature(permit digest, 65-byte sig) valid: %t", valid)
	s.T().Logf("\tsigned batch: seq %s, nonce %s, executor %s, digest %s", seq, nonce, s.from, digest)
	s.T().Logf("\t\tcall 0: %s.approve(Permit2, %s)", s.currency1, s.PermitAmount)
	s.T().Logf("\t\tcall 1: router.execute(PERMIT2_PERMIT, V4_SWAP exact-out %s %s, max in %s)", s.SwapAmountOut, s.currency0, s.SwapAmountIn)
	s.T().Logf("\tswap Amount0/Amount1: %s / %s", swaps[0].Amount0, swaps[0].Amount1)
	s.T().Logf("\tPermit2 allowance %s: %s (nonce %s -> %s)", s.currency1, allowanceAfter.Amount, allowance.Nonce, allowanceAfter.Nonce)
	s.T().Logf("\taccount native: %s -> %s", nativeBeforeHex, nativeAfterHex)
	s.T().Logf("\ttx %s (block %d, gas %d / limit %d)", hash, receipt.BlockNumber, receipt.GasUsed, sentTx.Gas())
}

func (s *UniversalRouterSuite) Test38FeePayerNativeETHForToken() {
	sent := new(big.Int).Mul(s.NativeSwapAmount, big.NewInt(3))
	deadline := big.NewInt(time.Now().Add(10 * time.Minute).Unix())

	actions := v4.NewPlanner()
	s.Require().NoError(actions.AppendSwapExactInSingle(v4.NewExactInputSingleParams(s.nativeKey, true, s.NativeSwapAmount, big.NewInt(1), big.NewInt(0), []byte{})))
	s.Require().NoError(actions.AppendSettleAll(types.ZeroAddress(), s.NativeSwapAmount))
	s.Require().NoError(actions.AppendTakeAll(s.currency0, big.NewInt(1)))
	executeData, err := NewPlanner().
		Append(NewV4SwapInputFromPlanner(actions)).
		Append(NewSweepInput(types.ZeroAddress(), MsgSender(), big.NewInt(0))).
		Calldata(deadline)
	s.Require().NoError(err)

	seq, err := s.calibur.GetSeq(s.T().Context(), nil, calibur.NewGetSeqRequest(s.account, big.NewInt(0)))
	s.Require().NoError(err)
	nonce, err := calibur.PackNonce(big.NewInt(0), seq.Uint64())
	s.Require().NoError(err)
	signedCall := calibur.NewSignedBatchedCall(*calibur.NewBatchedCall([]erc7821.Call{
		*erc7821.NewCall(s.router, sent, executeData),
	}, true), nonce, calibur.RootKeyHash, s.from, deadline)
	domain := s.accountDomain
	digest, err := signedCall.Hash(domain)
	s.Require().NoError(err)
	sig, err := signedCall.Sign(domain, s.accountKey)
	s.Require().NoError(err)
	wrapped, err := calibur.WrapSignature(sig.LegacyBytes(), nil)
	s.Require().NoError(err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.calibur.ExecuteSigned(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl).WithValue(sent), calibur.NewExecuteSignedRequest(s.account, signedCall, wrapped))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test38FeePayerNativeETHForToken: fee payer sent Calibur execute carrying %s wei for account %s, tx %s", sent, s.account, hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "fee-paid native swap reverted")

	swaps, err := v4.ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().Zero(new(big.Int).Neg(s.NativeSwapAmount).Cmp(swaps[0].Amount0))
	s.Require().Positive(swaps[0].Amount1.Sign())

	beforeAt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	var tokenAfter *big.Int
	s.Require().Eventually(func() bool {
		tokenAfter, err = s.erc20.BalanceOf(s.T().Context(), atBlock, erc20.NewBalanceOfRequest(s.currency0, s.account))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "account balance not readable at the receipt block")
	tokenBefore, err := s.erc20.BalanceOf(s.T().Context(), beforeAt, erc20.NewBalanceOfRequest(s.currency0, s.account))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(tokenBefore, swaps[0].Amount1).Cmp(tokenAfter))

	var nativeBeforeHex, nativeAfterHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("native", s.account.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber-1), &nativeBeforeHex)))
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("native", s.account.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &nativeAfterHex)))
	nativeBefore, err := encoding.Hex.DecodeBig(nativeBeforeHex)
	s.Require().NoError(err)
	nativeAfter, err := encoding.Hex.DecodeBig(nativeAfterHex)
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(nativeBefore, new(big.Int).Sub(sent, s.NativeSwapAmount)).Cmp(nativeAfter), "the swept refund must land on the account")

	s.T().Logf("UniversalRouter Test38FeePayerNativeETHForToken Result")
	s.T().Logf("\tfee payer %s attached %s wei as msg.value; Calibur forwarded it to router.execute", s.from, sent)
	s.T().Logf("\tsigned batch: seq %s, nonce %s, digest %s", seq, nonce, digest)
	s.T().Logf("\t\tcall 0: router.execute{value: %s}(V4_SWAP exact-in %s wei -> %s, SWEEP ETH -> account)", sent, s.NativeSwapAmount, s.currency0)
	s.T().Logf("\tswap Amount0/Amount1: %s / %s", swaps[0].Amount0, swaps[0].Amount1)
	s.T().Logf("\taccount %s: %s -> %s, native: %s -> %s (refund %s)", s.currency0, tokenBefore, tokenAfter, nativeBefore, nativeAfter, new(big.Int).Sub(sent, s.NativeSwapAmount))
	s.T().Logf("\ttx %s (block %d, gas %d / limit %d)", hash, receipt.BlockNumber, receipt.GasUsed, sentTx.Gas())
}

func (s *UniversalRouterSuite) Test39FeePayerTokenForNativeETH() {
	expiration := big.NewInt(time.Now().Add(time.Hour).Unix())
	deadline := big.NewInt(time.Now().Add(10 * time.Minute).Unix())

	actions := v4.NewPlanner()
	s.Require().NoError(actions.AppendSwapExactInSingle(v4.NewExactInputSingleParams(s.nativeKey, false, s.NativeSwapAmount, big.NewInt(1), big.NewInt(0), []byte{})))
	s.Require().NoError(actions.AppendSettleAll(s.currency0, s.NativeSwapAmount))
	s.Require().NoError(actions.AppendTakeAll(types.ZeroAddress(), big.NewInt(1)))
	executeData, err := NewPlanner().Append(NewV4SwapInputFromPlanner(actions)).Calldata(deadline)
	s.Require().NoError(err)
	approveData, err := erc20.EncodeApprove(s.permit2Contract, s.NativeSwapAmount)
	s.Require().NoError(err)
	permitApproveData, err := permit2.EncodeApprove(s.currency0, s.router, s.NativeSwapAmount, expiration)
	s.Require().NoError(err)

	seq, err := s.calibur.GetSeq(s.T().Context(), nil, calibur.NewGetSeqRequest(s.account, big.NewInt(0)))
	s.Require().NoError(err)
	nonce, err := calibur.PackNonce(big.NewInt(0), seq.Uint64())
	s.Require().NoError(err)
	signedCall := calibur.NewSignedBatchedCall(*calibur.NewBatchedCall([]erc7821.Call{
		*erc7821.NewCall(s.currency0, nil, approveData),
		*erc7821.NewCall(s.permit2Contract, nil, permitApproveData),
		*erc7821.NewCall(s.router, nil, executeData),
	}, true), nonce, calibur.RootKeyHash, s.from, deadline)
	domain := s.accountDomain
	digest, err := signedCall.Hash(domain)
	s.Require().NoError(err)
	sig, err := signedCall.Sign(domain, s.accountKey)
	s.Require().NoError(err)
	wrapped, err := calibur.WrapSignature(sig.LegacyBytes(), nil)
	s.Require().NoError(err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.calibur.ExecuteSigned(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), calibur.NewExecuteSignedRequest(s.account, signedCall, wrapped))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test39FeePayerTokenForNativeETH: fee payer sent Calibur execute for account %s, tx %s", s.account, hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "fee-paid token-for-ETH swap reverted")

	swaps, err := v4.ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().Zero(new(big.Int).Neg(s.NativeSwapAmount).Cmp(swaps[0].Amount1))
	s.Require().Positive(swaps[0].Amount0.Sign())

	var nativeBeforeHex, nativeAfterHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.T().Context(), rpc.ETHGetBalance("native", s.account.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &nativeAfterHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "account balance not readable at the receipt block")
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("native", s.account.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber-1), &nativeBeforeHex)))
	nativeBefore, err := encoding.Hex.DecodeBig(nativeBeforeHex)
	s.Require().NoError(err)
	nativeAfter, err := encoding.Hex.DecodeBig(nativeAfterHex)
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(nativeBefore, swaps[0].Amount0).Cmp(nativeAfter), "TAKE_ALL must pay the ETH output to the account")

	tokenAfter, err := s.erc20.BalanceOf(s.T().Context(), bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewBalanceOfRequest(s.currency0, s.account))
	s.Require().NoError(err)
	tokenBefore, err := s.erc20.BalanceOf(s.T().Context(), bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), erc20.NewBalanceOfRequest(s.currency0, s.account))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(tokenBefore, s.NativeSwapAmount).Cmp(tokenAfter))

	s.T().Logf("UniversalRouter Test39FeePayerTokenForNativeETH Result")
	s.T().Logf("\tsigned batch: seq %s, nonce %s, digest %s", seq, nonce, digest)
	s.T().Logf("\t\tcall 0: %s.approve(Permit2, %s)", s.currency0, s.NativeSwapAmount)
	s.T().Logf("\t\tcall 1: Permit2.approve(%s, router, %s, expiration %s)", s.currency0, s.NativeSwapAmount, expiration)
	s.T().Logf("\t\tcall 2: router.execute(V4_SWAP exact-in %s %s -> ETH)", s.NativeSwapAmount, s.currency0)
	s.T().Logf("\tswap Amount0/Amount1: %s / %s", swaps[0].Amount0, swaps[0].Amount1)
	s.T().Logf("\taccount %s: %s -> %s, native: %s -> %s (gas paid by %s)", s.currency0, tokenBefore, tokenAfter, nativeBefore, nativeAfter, s.from)
	s.T().Logf("\ttx %s (block %d, gas %d / limit %d)", hash, receipt.BlockNumber, receipt.GasUsed, sentTx.Gas())
}

func (s *UniversalRouterSuite) Test40FeePayerSweepsNativeBackToFeePayer() {
	var nativeHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("native", s.account.String(), rpc.BlockTagLatest, &nativeHex)))
	native, err := encoding.Hex.DecodeBig(nativeHex)
	s.Require().NoError(err)
	if native.Sign() == 0 {
		s.T().Skip("account holds no native ETH to return")
	}

	seq, err := s.calibur.GetSeq(s.T().Context(), nil, calibur.NewGetSeqRequest(s.account, big.NewInt(0)))
	s.Require().NoError(err)
	nonce, err := calibur.PackNonce(big.NewInt(0), seq.Uint64())
	s.Require().NoError(err)
	signedCall := calibur.NewSignedBatchedCall(*calibur.NewBatchedCall([]erc7821.Call{*erc7821.NewCall(s.from, native, nil)}, true), nonce, calibur.RootKeyHash, s.from, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	domain := s.accountDomain
	digest, err := signedCall.Hash(domain)
	s.Require().NoError(err)
	sig, err := signedCall.Sign(domain, s.accountKey)
	s.Require().NoError(err)
	wrapped, err := calibur.WrapSignature(sig.LegacyBytes(), nil)
	s.Require().NoError(err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.calibur.ExecuteSigned(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), calibur.NewExecuteSignedRequest(s.account, signedCall, wrapped))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "native sweep reverted")

	var leftHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.T().Context(), rpc.ETHGetBalance("native", s.account.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &leftHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "account balance not readable at the receipt block")
	s.Require().Equal("0x0", leftHex)

	var payerBeforeHex, payerAfterHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("payer", s.from.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber-1), &payerBeforeHex)))
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("payer", s.from.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &payerAfterHex)))
	payerBefore, err := encoding.Hex.DecodeBig(payerBeforeHex)
	s.Require().NoError(err)
	payerAfter, err := encoding.Hex.DecodeBig(payerAfterHex)
	s.Require().NoError(err)
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	gasFee := new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed))

	s.T().Logf("UniversalRouter Test40FeePayerSweepsNativeBackToFeePayer Result")
	s.T().Logf("\tsigned batch: seq %s, nonce %s, digest %s", seq, nonce, digest)
	s.T().Logf("\t\tcall 0: transfer %s wei from account %s to fee payer %s", native, s.account, s.from)
	s.T().Logf("\taccount native: %s -> %s", native, leftHex)
	s.T().Logf("\tfee payer native: %s -> %s (received %s, gas %s, delta %s)", payerBefore, payerAfter, native, gasFee, new(big.Int).Sub(payerAfter, payerBefore))
	s.T().Logf("\ttx %s (block %d, gas %d / limit %d)", hash, receipt.BlockNumber, receipt.GasUsed, sentTx.Gas())
}

func (s *UniversalRouterSuite) Test41FeePayerV3ExactIn() {
	if s.v3Pool == nil {
		s.T().Skip("no Uniswap V3 factory/NFPM configured for this network")
	}

	expiration := big.NewInt(time.Now().Add(time.Hour).Unix())
	deadline := big.NewInt(time.Now().Add(10 * time.Minute).Unix())
	path, err := v3.EncodePath([]types.Address{*s.currency0, *s.currency1}, []*big.Int{big.NewInt(3000)})
	s.Require().NoError(err)
	executeData, err := NewPlanner().Append(NewV3SwapExactInInput(MsgSender(), s.SwapAmountIn, big.NewInt(1), path, true, nil)).Calldata(deadline)
	s.Require().NoError(err)
	approveData, err := erc20.EncodeApprove(s.permit2Contract, s.SwapAmountIn)
	s.Require().NoError(err)
	permitApproveData, err := permit2.EncodeApprove(s.currency0, s.router, s.SwapAmountIn, expiration)
	s.Require().NoError(err)

	seq, err := s.calibur.GetSeq(s.T().Context(), nil, calibur.NewGetSeqRequest(s.account, big.NewInt(0)))
	s.Require().NoError(err)
	nonce, err := calibur.PackNonce(big.NewInt(0), seq.Uint64())
	s.Require().NoError(err)
	signedCall := calibur.NewSignedBatchedCall(*calibur.NewBatchedCall([]erc7821.Call{
		*erc7821.NewCall(s.currency0, nil, approveData),
		*erc7821.NewCall(s.permit2Contract, nil, permitApproveData),
		*erc7821.NewCall(s.router, nil, executeData),
	}, true), nonce, calibur.RootKeyHash, s.from, deadline)
	domain := s.accountDomain
	digest, err := signedCall.Hash(domain)
	s.Require().NoError(err)
	sig, err := signedCall.Sign(domain, s.accountKey)
	s.Require().NoError(err)
	wrapped, err := calibur.WrapSignature(sig.LegacyBytes(), nil)
	s.Require().NoError(err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.calibur.ExecuteSigned(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), calibur.NewExecuteSignedRequest(s.account, signedCall, wrapped))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test41FeePayerV3ExactIn: fee payer sent Calibur execute for account %s, tx %s", s.account, hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "fee-paid V3 swap reverted")

	swaps, err := v3.ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().True(swaps[0].Contract.Equal(s.v3Pool))
	s.Require().True(swaps[0].Recipient.Equal(s.account))
	s.Require().Zero(s.SwapAmountIn.Cmp(swaps[0].Amount0))
	s.Require().Negative(swaps[0].Amount1.Sign())

	tokens := []types.Address{*s.currency0, *s.currency1}
	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	var after *erc20.AddressBalances
	s.Require().Eventually(func() bool {
		after, err = s.erc20.AddressBalances(s.T().Context(), atBlock, erc20.NewAddressBalancesRequest(s.multicall, s.account, tokens, false))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "account balances not readable at the receipt block")
	before, err := s.erc20.AddressBalances(s.T().Context(), bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), erc20.NewAddressBalancesRequest(s.multicall, s.account, tokens, false))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(before.Tokens[0].Amount, swaps[0].Amount0).Cmp(after.Tokens[0].Amount))
	s.Require().Zero(new(big.Int).Sub(before.Tokens[1].Amount, swaps[0].Amount1).Cmp(after.Tokens[1].Amount))

	s.T().Logf("UniversalRouter Test41FeePayerV3ExactIn Result")
	s.T().Logf("\tsigned batch: seq %s, nonce %s, digest %s", seq, nonce, digest)
	s.T().Logf("\t\tcalls: %s.approve(Permit2), Permit2.approve(router), router.execute(V3_SWAP_EXACT_IN %s via pool %s)", s.currency0, s.SwapAmountIn, s.v3Pool)
	s.T().Logf("\tswap Amount0/Amount1: %s / %s, recipient %s", swaps[0].Amount0, swaps[0].Amount1, swaps[0].Recipient)
	s.T().Logf("\taccount %s: %s -> %s, %s: %s -> %s", s.currency0, before.Tokens[0].Amount, after.Tokens[0].Amount, s.currency1, before.Tokens[1].Amount, after.Tokens[1].Amount)
	s.T().Logf("\ttx %s (block %d, gas %d / limit %d)", hash, receipt.BlockNumber, receipt.GasUsed, sentTx.Gas())
}

func (s *UniversalRouterSuite) Test42FeePayerV2ExactIn() {
	if s.v2Pair == nil {
		s.T().Skip("no Uniswap V2 factory bound to this UniversalRouter")
	}

	expiration := big.NewInt(time.Now().Add(time.Hour).Unix())
	deadline := big.NewInt(time.Now().Add(10 * time.Minute).Unix())
	executeData, err := NewPlanner().Append(NewV2SwapExactInInput(MsgSender(), s.SwapAmountIn, big.NewInt(1), []types.Address{*s.currency0, *s.currency1}, true, nil)).Calldata(deadline)
	s.Require().NoError(err)
	approveData, err := erc20.EncodeApprove(s.permit2Contract, s.SwapAmountIn)
	s.Require().NoError(err)
	permitApproveData, err := permit2.EncodeApprove(s.currency0, s.router, s.SwapAmountIn, expiration)
	s.Require().NoError(err)

	seq, err := s.calibur.GetSeq(s.T().Context(), nil, calibur.NewGetSeqRequest(s.account, big.NewInt(0)))
	s.Require().NoError(err)
	nonce, err := calibur.PackNonce(big.NewInt(0), seq.Uint64())
	s.Require().NoError(err)
	signedCall := calibur.NewSignedBatchedCall(*calibur.NewBatchedCall([]erc7821.Call{
		*erc7821.NewCall(s.currency0, nil, approveData),
		*erc7821.NewCall(s.permit2Contract, nil, permitApproveData),
		*erc7821.NewCall(s.router, nil, executeData),
	}, true), nonce, calibur.RootKeyHash, s.from, deadline)
	domain := s.accountDomain
	digest, err := signedCall.Hash(domain)
	s.Require().NoError(err)
	sig, err := signedCall.Sign(domain, s.accountKey)
	s.Require().NoError(err)
	wrapped, err := calibur.WrapSignature(sig.LegacyBytes(), nil)
	s.Require().NoError(err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.calibur.ExecuteSigned(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), calibur.NewExecuteSignedRequest(s.account, signedCall, wrapped))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test42FeePayerV2ExactIn: fee payer sent Calibur execute for account %s, tx %s", s.account, hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "fee-paid V2 swap reverted")

	swaps, err := v2.ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 1)
	s.Require().True(swaps[0].Contract.Equal(s.v2Pair))
	s.Require().True(swaps[0].To.Equal(s.account))
	s.Require().Zero(s.SwapAmountIn.Cmp(swaps[0].Amount0In))
	s.Require().Positive(swaps[0].Amount1Out.Sign())

	tokens := []types.Address{*s.currency0, *s.currency1}
	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	var after *erc20.AddressBalances
	s.Require().Eventually(func() bool {
		after, err = s.erc20.AddressBalances(s.T().Context(), atBlock, erc20.NewAddressBalancesRequest(s.multicall, s.account, tokens, false))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "account balances not readable at the receipt block")
	before, err := s.erc20.AddressBalances(s.T().Context(), bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), erc20.NewAddressBalancesRequest(s.multicall, s.account, tokens, false))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(before.Tokens[0].Amount, s.SwapAmountIn).Cmp(after.Tokens[0].Amount))
	s.Require().Zero(new(big.Int).Add(before.Tokens[1].Amount, swaps[0].Amount1Out).Cmp(after.Tokens[1].Amount))

	s.T().Logf("UniversalRouter Test42FeePayerV2ExactIn Result")
	s.T().Logf("\tsigned batch: seq %s, nonce %s, digest %s", seq, nonce, digest)
	s.T().Logf("\t\tcalls: %s.approve(Permit2), Permit2.approve(router), router.execute(V2_SWAP_EXACT_IN %s via pair %s)", s.currency0, s.SwapAmountIn, s.v2Pair)
	s.T().Logf("\tswap in %s, out %s, to %s", swaps[0].Amount0In, swaps[0].Amount1Out, swaps[0].To)
	s.T().Logf("\taccount %s: %s -> %s, %s: %s -> %s", s.currency0, before.Tokens[0].Amount, after.Tokens[0].Amount, s.currency1, before.Tokens[1].Amount, after.Tokens[1].Amount)
	s.T().Logf("\ttx %s (block %d, gas %d / limit %d)", hash, receipt.BlockNumber, receipt.GasUsed, sentTx.Gas())
}

func (s *UniversalRouterSuite) Test43FeePayerSlippageUnwrapsThroughCalibur() {
	expiration := big.NewInt(time.Now().Add(time.Hour).Unix())
	deadline := big.NewInt(time.Now().Add(10 * time.Minute).Unix())
	actions := v4.NewPlanner()
	s.Require().NoError(actions.AppendSwapExactInSingle(v4.NewExactInputSingleParams(s.key, true, s.SwapAmountIn, s.SwapAmountIn, big.NewInt(0), []byte{})))
	s.Require().NoError(actions.AppendSettleAll(s.currency0, s.SwapAmountIn))
	s.Require().NoError(actions.AppendTakeAll(s.currency1, big.NewInt(0)))
	executeData, err := NewPlanner().Append(NewV4SwapInputFromPlanner(actions)).Calldata(deadline)
	s.Require().NoError(err)
	approveData, err := erc20.EncodeApprove(s.permit2Contract, s.SwapAmountIn)
	s.Require().NoError(err)
	permitApproveData, err := permit2.EncodeApprove(s.currency0, s.router, s.SwapAmountIn, expiration)
	s.Require().NoError(err)

	seq, err := s.calibur.GetSeq(s.T().Context(), nil, calibur.NewGetSeqRequest(s.account, big.NewInt(0)))
	s.Require().NoError(err)
	nonce, err := calibur.PackNonce(big.NewInt(0), seq.Uint64())
	s.Require().NoError(err)
	signedCall := calibur.NewSignedBatchedCall(*calibur.NewBatchedCall([]erc7821.Call{
		*erc7821.NewCall(s.currency0, nil, approveData),
		*erc7821.NewCall(s.permit2Contract, nil, permitApproveData),
		*erc7821.NewCall(s.router, nil, executeData),
	}, true), nonce, calibur.RootKeyHash, s.from, deadline)
	sig, err := signedCall.Sign(s.accountDomain, s.accountKey)
	s.Require().NoError(err)
	wrapped, err := calibur.WrapSignature(sig.LegacyBytes(), nil)
	s.Require().NoError(err)
	req := calibur.NewExecuteSignedRequest(s.account, signedCall, wrapped)

	callErr := s.calibur.CallExecuteSigned(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), req)
	s.Require().ErrorIs(callErr, calibur.ErrCallFailed)
	reason, ok := calibur.CallFailedReason(callErr)
	s.Require().True(ok)
	raw, err := json.Marshal(encoding.Hex.EncodePrefixed(reason))
	s.Require().NoError(err)
	mapped := MapRevertError(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: raw})
	s.Require().ErrorIs(mapped, v4.ErrV4TooLittleReceived)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, sendErr := s.calibur.ExecuteSigned(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), req)
	s.Require().ErrorIs(sendErr, calibur.ErrCallFailed)
	s.Require().Nil(sentTx)

	seqAfter, err := s.calibur.GetSeq(s.T().Context(), nil, calibur.NewGetSeqRequest(s.account, big.NewInt(0)))
	s.Require().NoError(err)
	s.Require().Zero(seq.Cmp(seqAfter), "a reverted batch must not consume the Calibur nonce")

	s.T().Logf("UniversalRouter Test43FeePayerSlippageUnwrapsThroughCalibur Result")
	s.T().Logf("\tsigned batch with minAmountOut %s: Calibur %v", s.SwapAmountIn, callErr)
	s.T().Logf("\tCallFailed reason 0x%x -> UniversalRouter MapRevertError: %v", reason, mapped)
	s.T().Logf("\tExecuteSigned refused before sending: %v; Calibur seq stays %s", sendErr, seqAfter)
}

func (s *UniversalRouterSuite) Test44FeePayerMinedRevertLeavesAccountUntouched() {
	expiration := big.NewInt(time.Now().Add(time.Hour).Unix())
	deadline := big.NewInt(time.Now().Add(10 * time.Minute).Unix())
	approveValue := new(big.Int).Add(s.SwapAmountIn, big.NewInt(7))
	actions := v4.NewPlanner()
	s.Require().NoError(actions.AppendSwapExactInSingle(v4.NewExactInputSingleParams(s.key, true, s.SwapAmountIn, s.SwapAmountIn, big.NewInt(0), []byte{})))
	s.Require().NoError(actions.AppendSettleAll(s.currency0, s.SwapAmountIn))
	s.Require().NoError(actions.AppendTakeAll(s.currency1, big.NewInt(0)))
	executeData, err := NewPlanner().Append(NewV4SwapInputFromPlanner(actions)).Calldata(deadline)
	s.Require().NoError(err)
	approveData, err := erc20.EncodeApprove(s.permit2Contract, approveValue)
	s.Require().NoError(err)
	permitApproveData, err := permit2.EncodeApprove(s.currency0, s.router, approveValue, expiration)
	s.Require().NoError(err)

	seq, err := s.calibur.GetSeq(s.T().Context(), nil, calibur.NewGetSeqRequest(s.account, big.NewInt(0)))
	s.Require().NoError(err)
	nonce, err := calibur.PackNonce(big.NewInt(0), seq.Uint64())
	s.Require().NoError(err)
	signedCall := calibur.NewSignedBatchedCall(*calibur.NewBatchedCall([]erc7821.Call{
		*erc7821.NewCall(s.currency0, nil, approveData),
		*erc7821.NewCall(s.permit2Contract, nil, permitApproveData),
		*erc7821.NewCall(s.router, nil, executeData),
	}, true), nonce, calibur.RootKeyHash, s.from, deadline)
	sig, err := signedCall.Sign(s.accountDomain, s.accountKey)
	s.Require().NoError(err)
	wrapped, err := calibur.WrapSignature(sig.LegacyBytes(), nil)
	s.Require().NoError(err)
	req := calibur.NewExecuteSignedRequest(s.account, signedCall, wrapped)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimit(1_000_000)
	sentTx, err := s.calibur.ExecuteSigned(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), req)
	s.Require().NoError(err, "an explicit gas limit skips estimation, so the doomed batch is sent")
	hash, err := sentTx.Hash()
	s.Require().NoError(err, "an explicit gas limit skips estimation, so the doomed batch is sent")
	s.T().Logf("Test44FeePayerMinedRevertLeavesAccountUntouched: sent batch with minAmountOut %s and gas limit %d, tx %s", s.SwapAmountIn, sentTx.Gas(), hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().False(receipt.Status, "the batch must revert on chain")
	s.Require().Positive(receipt.GasUsed)
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	executionFee := new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	beforeBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))

	var payerBeforeHex, payerAfterHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("before", s.from.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber-1), &payerBeforeHex)))
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("after", s.from.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &payerAfterHex)))
	payerBefore, err := encoding.Hex.DecodeBig(payerBeforeHex)
	s.Require().NoError(err)
	payerAfter, err := encoding.Hex.DecodeBig(payerAfterHex)
	s.Require().NoError(err)
	payerSpent := new(big.Int).Sub(payerBefore, payerAfter)
	s.Require().GreaterOrEqual(payerSpent.Cmp(executionFee), 0, "the fee payer pays at least gasUsed x price (plus any L1 data fee)")

	seqAfter, err := s.calibur.GetSeq(s.T().Context(), atBlock, calibur.NewGetSeqRequest(s.account, big.NewInt(0)))
	s.Require().NoError(err)
	s.Require().Zero(seq.Cmp(seqAfter), "a reverted batch must not consume the Calibur nonce")

	allowanceBefore, err := s.erc20.Allowance(s.T().Context(), beforeBlock, erc20.NewAllowanceRequest(s.currency0, s.account, s.permit2Contract))
	s.Require().NoError(err)
	allowanceAfter, err := s.erc20.Allowance(s.T().Context(), atBlock, erc20.NewAllowanceRequest(s.currency0, s.account, s.permit2Contract))
	s.Require().NoError(err)
	s.Require().Zero(allowanceBefore.Cmp(allowanceAfter), "the approve inside the reverted batch must roll back")
	s.Require().NotZero(allowanceAfter.Cmp(approveValue))

	permitBefore, err := s.permit2.Allowance(s.T().Context(), beforeBlock, permit2.NewAllowanceRequest(s.permit2Contract, s.account, s.currency0, s.router))
	s.Require().NoError(err)
	permitAfter, err := s.permit2.Allowance(s.T().Context(), atBlock, permit2.NewAllowanceRequest(s.permit2Contract, s.account, s.currency0, s.router))
	s.Require().NoError(err)
	s.Require().Zero(permitBefore.Amount.Cmp(permitAfter.Amount))
	s.Require().Zero(permitBefore.Expiration.Cmp(permitAfter.Expiration))

	in0Before, err := s.erc20.BalanceOf(s.T().Context(), beforeBlock, erc20.NewBalanceOfRequest(s.currency0, s.account))
	s.Require().NoError(err)
	in0After, err := s.erc20.BalanceOf(s.T().Context(), atBlock, erc20.NewBalanceOfRequest(s.currency0, s.account))
	s.Require().NoError(err)
	s.Require().Zero(in0Before.Cmp(in0After))
	out1Before, err := s.erc20.BalanceOf(s.T().Context(), beforeBlock, erc20.NewBalanceOfRequest(s.currency1, s.account))
	s.Require().NoError(err)
	out1After, err := s.erc20.BalanceOf(s.T().Context(), atBlock, erc20.NewBalanceOfRequest(s.currency1, s.account))
	s.Require().NoError(err)
	s.Require().Zero(out1Before.Cmp(out1After))

	var accountNativeBeforeHex, accountNativeAfterHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("before", s.account.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber-1), &accountNativeBeforeHex)))
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("after", s.account.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &accountNativeAfterHex)))
	s.Require().Equal(accountNativeBeforeHex, accountNativeAfterHex, "the account pays nothing for a reverted sponsored batch")

	callErr := s.calibur.CallExecuteSigned(s.T().Context(), bind.NewCallOptions().WithFrom(s.from).WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), req)
	s.Require().ErrorIs(callErr, calibur.ErrCallFailed)
	reason, ok := calibur.CallFailedReason(callErr)
	s.Require().True(ok)
	raw, err := json.Marshal(encoding.Hex.EncodePrefixed(reason))
	s.Require().NoError(err)
	mapped := MapRevertError(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: raw})
	s.Require().ErrorIs(mapped, v4.ErrV4TooLittleReceived)

	s.T().Logf("UniversalRouter Test44FeePayerMinedRevertLeavesAccountUntouched Result")
	s.T().Logf("\ttx %s reverted in block %d: gas %d of %d, fee payer spent %s wei (gasUsed x price %s)", hash, receipt.BlockNumber, receipt.GasUsed, sentTx.Gas(), payerSpent, executionFee)
	s.T().Logf("\taccount %s unchanged: Calibur seq %s, allowance(Permit2) %s, Permit2 allowance %s, currency0 %s, currency1 %s, native %s", s.account, seqAfter, allowanceAfter, permitAfter.Amount, in0After, out1After, accountNativeAfterHex)
	s.T().Logf("\treplayed at block %d: %v -> %v", receipt.BlockNumber-1, callErr, mapped)
}

func (s *UniversalRouterSuite) Test45V4ExactInMultiHopWithSettleAndTakePortion() {
	allowance, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency1, s.router))
	s.Require().NoError(err)
	permitSingle := permit2.NewPermitSingle(permit2.NewPermitDetails(s.currency1, s.PermitAmount, big.NewInt(time.Now().Add(time.Hour).Unix()), allowance.Nonce), s.router, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	sig, err := permitSingle.Sign(permit2.NewDomain(s.ChainID, s.permit2Contract), s.signer)
	s.Require().NoError(err)

	path := []v4.PathKey{
		*v4.NewPathKey(s.currency0, big.NewInt(3000), big.NewInt(60), types.ZeroAddress(), nil),
		*v4.NewPathKey(s.currency2, big.NewInt(3000), big.NewInt(60), types.ZeroAddress(), nil),
	}
	actions := v4.NewPlanner()
	s.Require().NoError(actions.AppendSwapExactIn(v4.NewExactInputParams(s.currency1, path, []*big.Int{big.NewInt(0), big.NewInt(0)}, s.SwapAmountIn, big.NewInt(1))))
	s.Require().NoError(actions.AppendSettle(s.currency1, s.SwapAmountIn, true))
	s.Require().NoError(actions.AppendTakePortion(s.currency2, s.feeRecipient, s.PortionBips))
	s.Require().NoError(actions.AppendTakeAll(s.currency2, big.NewInt(1)))
	plan := NewPlanner().
		Append(NewPermit2PermitInput(permitSingle, sig.LegacyBytes())).
		Append(NewV4SwapInputFromPlanner(actions))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.universalRouter.Execute(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), NewExecuteRequest(s.router, plan, big.NewInt(time.Now().Add(10*time.Minute).Unix()), nil))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test45V4ExactInMultiHopWithSettleAndTakePortion: sent execute (nonce %d, maxFee %s), tx %s", sentTx.AddressNonce(), sentTx.MaxFee(), hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "execute transaction reverted")

	swaps, err := v4.ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 2)
	keyID, err := s.key.PoolID()
	s.Require().NoError(err)
	key2ID, err := s.key2.PoolID()
	s.Require().NoError(err)
	s.Require().Equal(keyID, swaps[0].Id, "the first hop runs on currency1/currency0")
	s.Require().Equal(key2ID, swaps[1].Id, "the second hop runs on currency0/currency2")
	s.Require().Zero(new(big.Int).Neg(s.SwapAmountIn).Cmp(swaps[0].Amount1), "the first hop pays exactly amountIn of currency1")
	hop0Out := swaps[0].Amount0
	s.Require().Positive(hop0Out.Sign())
	hop1In, totalOut := swaps[1].Amount0, swaps[1].Amount1
	if !s.key2.Currency0.Equal(s.currency0) {
		hop1In, totalOut = swaps[1].Amount1, swaps[1].Amount0
	}
	s.Require().Zero(new(big.Int).Neg(hop0Out).Cmp(hop1In), "the second hop spends exactly the first hop's output")
	s.Require().Positive(totalOut.Sign())

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	beforeAt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	tokens := []types.Address{*s.currency0, *s.currency1, *s.currency2}
	var after *erc20.AddressBalances
	s.Require().Eventually(func() bool {
		after, err = s.erc20.AddressBalances(s.T().Context(), atBlock, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "balances not readable at the receipt block")
	before, err := s.erc20.AddressBalances(s.T().Context(), beforeAt, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
	s.Require().NoError(err)
	portion := new(big.Int).Div(new(big.Int).Mul(totalOut, s.PortionBips), big.NewInt(10_000))
	s.Require().Zero(before.Tokens[0].Amount.Cmp(after.Tokens[0].Amount), "intermediate currency0 leaked to the user")
	s.Require().Zero(new(big.Int).Sub(before.Tokens[1].Amount, s.SwapAmountIn).Cmp(after.Tokens[1].Amount), "SETTLE pulled other than amountIn")
	s.Require().Zero(new(big.Int).Add(before.Tokens[2].Amount, new(big.Int).Sub(totalOut, portion)).Cmp(after.Tokens[2].Amount), "the user got other than the output minus the portion")

	feeBefore, err := s.erc20.BalanceOf(s.T().Context(), beforeAt, erc20.NewBalanceOfRequest(s.currency2, s.feeRecipient))
	s.Require().NoError(err)
	feeAfter, err := s.erc20.BalanceOf(s.T().Context(), atBlock, erc20.NewBalanceOfRequest(s.currency2, s.feeRecipient))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(feeBefore, portion).Cmp(feeAfter), "TAKE_PORTION paid other than bips of the output")
	for _, token := range []*types.Address{s.currency0, s.currency1, s.currency2} {
		routerBalance, err := s.erc20.BalanceOf(s.T().Context(), atBlock, erc20.NewBalanceOfRequest(token, s.router))
		s.Require().NoError(err)
		s.Require().Zero(routerBalance.Sign(), "router kept %s", token)
	}

	s.T().Logf("UniversalRouter Test45V4ExactInMultiHopWithSettleAndTakePortion Result")
	s.T().Logf("\tcurrency1 %s -> currency0 %s -> currency2 %s; portion %s (%s bips) to %s, user %s", s.SwapAmountIn, hop0Out, totalOut, portion, s.PortionBips, s.feeRecipient, new(big.Int).Sub(totalOut, portion))
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *UniversalRouterSuite) Test46V4ExactOutMultiHopWithSettleAllAndTake() {
	allowance, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency1, s.router))
	s.Require().NoError(err)
	permitSingle := permit2.NewPermitSingle(permit2.NewPermitDetails(s.currency1, s.PermitAmount, big.NewInt(time.Now().Add(time.Hour).Unix()), allowance.Nonce), s.router, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	sig, err := permitSingle.Sign(permit2.NewDomain(s.ChainID, s.permit2Contract), s.signer)
	s.Require().NoError(err)

	path := []v4.PathKey{
		*v4.NewPathKey(s.currency1, big.NewInt(3000), big.NewInt(60), types.ZeroAddress(), nil),
		*v4.NewPathKey(s.currency0, big.NewInt(3000), big.NewInt(60), types.ZeroAddress(), nil),
	}
	closing := v4.NewPlanner()
	s.Require().NoError(closing.AppendSwapExactOut(v4.NewExactOutputParams(s.currency2, path, nil, s.SwapAmountOut, s.PermitAmount)))
	s.Require().NoError(closing.AppendCloseCurrency(s.currency1))
	s.Require().NoError(closing.AppendCloseCurrency(s.currency2))
	closeErr := s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.router, NewPlanner().Append(NewPermit2PermitInput(permitSingle, sig.LegacyBytes())).Append(NewV4SwapInputFromPlanner(closing)), nil, nil))
	s.Require().ErrorIs(closeErr, v4.ErrUnsupportedAction, "CLOSE_CURRENCY is a PositionManager action; the router's V4_SWAP refuses it")

	actions := v4.NewPlanner()
	s.Require().NoError(actions.AppendSwapExactOut(v4.NewExactOutputParams(s.currency2, path, nil, s.SwapAmountOut, s.PermitAmount)))
	s.Require().NoError(actions.AppendSettleAll(s.currency1, s.PermitAmount))
	s.Require().NoError(actions.AppendTake(s.currency2, s.from, s.SwapAmountOut))
	plan := NewPlanner().
		Append(NewPermit2PermitInput(permitSingle, sig.LegacyBytes())).
		Append(NewV4SwapInputFromPlanner(actions))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.universalRouter.Execute(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), NewExecuteRequest(s.router, plan, big.NewInt(time.Now().Add(10*time.Minute).Unix()), nil))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test46V4ExactOutMultiHopWithSettleAllAndTake: sent execute (nonce %d, maxFee %s), tx %s", sentTx.AddressNonce(), sentTx.MaxFee(), hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "execute transaction reverted")

	swaps, err := v4.ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 2)
	keyID, err := s.key.PoolID()
	s.Require().NoError(err)
	key2ID, err := s.key2.PoolID()
	s.Require().NoError(err)
	s.Require().Equal(key2ID, swaps[0].Id, "exact output runs the last hop (currency0/currency2) first")
	s.Require().Equal(keyID, swaps[1].Id)
	out := swaps[0].Amount1
	if !s.key2.Currency1.Equal(s.currency2) {
		out = swaps[0].Amount0
	}
	s.Require().Zero(s.SwapAmountOut.Cmp(out), "the last hop delivers exactly amountOut of currency2")
	paid := new(big.Int).Neg(swaps[1].Amount1)
	s.Require().Positive(paid.Sign())

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	beforeAt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	tokens := []types.Address{*s.currency0, *s.currency1, *s.currency2}
	var after *erc20.AddressBalances
	s.Require().Eventually(func() bool {
		after, err = s.erc20.AddressBalances(s.T().Context(), atBlock, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "balances not readable at the receipt block")
	before, err := s.erc20.AddressBalances(s.T().Context(), beforeAt, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
	s.Require().NoError(err)
	s.Require().Zero(before.Tokens[0].Amount.Cmp(after.Tokens[0].Amount), "intermediate currency0 leaked to the user")
	s.Require().Zero(new(big.Int).Sub(before.Tokens[1].Amount, paid).Cmp(after.Tokens[1].Amount), "SETTLE_ALL paid other than the first hop's input")
	s.Require().Zero(new(big.Int).Add(before.Tokens[2].Amount, s.SwapAmountOut).Cmp(after.Tokens[2].Amount), "TAKE sent other than amountOut")
	s.Require().LessOrEqual(paid.Cmp(s.PermitAmount), 0)

	s.T().Logf("UniversalRouter Test46V4ExactOutMultiHopWithSettleAllAndTake Result")
	s.T().Logf("\tCLOSE_CURRENCY in V4_SWAP: %v", closeErr)
	s.T().Logf("\tcurrency1 %s -> currency0 -> currency2 %s, SETTLE_ALL then TAKE to %s", paid, s.SwapAmountOut, s.from)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *UniversalRouterSuite) Test47V4MultiHopPerHopPriceMaps() {
	tooHigh := new(big.Int).Mul(big.NewInt(2), new(big.Int).Exp(big.NewInt(10), big.NewInt(36), nil))

	exactInPath := []v4.PathKey{
		*v4.NewPathKey(s.currency0, big.NewInt(3000), big.NewInt(60), types.ZeroAddress(), nil),
		*v4.NewPathKey(s.currency2, big.NewInt(3000), big.NewInt(60), types.ZeroAddress(), nil),
	}
	exactIn := v4.NewPlanner()
	s.Require().NoError(exactIn.AppendSwapExactIn(v4.NewExactInputParams(s.currency1, exactInPath, []*big.Int{big.NewInt(0), tooHigh}, s.SwapAmountIn, big.NewInt(1))))
	s.Require().NoError(exactIn.AppendSettleAll(s.currency1, s.SwapAmountIn))
	s.Require().NoError(exactIn.AppendTakeAll(s.currency2, big.NewInt(1)))
	exactInErr := s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.router, NewPlanner().Append(NewV4SwapInputFromPlanner(exactIn)), nil, nil))
	s.Require().ErrorIs(exactInErr, v4.ErrV4TooLittleReceivedPerHop)
	s.Require().NotErrorIs(exactInErr, ErrUnknown)

	exactOutPath := []v4.PathKey{
		*v4.NewPathKey(s.currency1, big.NewInt(3000), big.NewInt(60), types.ZeroAddress(), nil),
		*v4.NewPathKey(s.currency0, big.NewInt(3000), big.NewInt(60), types.ZeroAddress(), nil),
	}
	exactOut := v4.NewPlanner()
	s.Require().NoError(exactOut.AppendSwapExactOut(v4.NewExactOutputParams(s.currency2, exactOutPath, []*big.Int{tooHigh, big.NewInt(0)}, s.SwapAmountOut, s.PermitAmount)))
	s.Require().NoError(exactOut.AppendSettleAll(s.currency1, s.PermitAmount))
	s.Require().NoError(exactOut.AppendTakeAll(s.currency2, big.NewInt(1)))
	exactOutErr := s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.router, NewPlanner().Append(NewV4SwapInputFromPlanner(exactOut)), nil, nil))
	s.Require().ErrorIs(exactOutErr, v4.ErrV4TooMuchRequestedPerHop)
	s.Require().NotErrorIs(exactOutErr, ErrUnknown)

	s.T().Logf("UniversalRouter Test47V4MultiHopPerHopPriceMaps Result")
	s.T().Logf("\texact in, hop 1 minimum %s: %v", tooHigh, exactInErr)
	s.T().Logf("\texact out, hop 0 minimum %s: %v", tooHigh, exactOutErr)
}

func (s *UniversalRouterSuite) Test48V3ExactInMultiHopAcrossPools() {
	if s.v3Pool2 == nil {
		s.T().Skip("no Uniswap V3 factory/NFPM configured for this network")
	}

	allowance, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency1, s.router))
	s.Require().NoError(err)
	permitSingle := permit2.NewPermitSingle(permit2.NewPermitDetails(s.currency1, s.PermitAmount, big.NewInt(time.Now().Add(time.Hour).Unix()), allowance.Nonce), s.router, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	sig, err := permitSingle.Sign(permit2.NewDomain(s.ChainID, s.permit2Contract), s.signer)
	s.Require().NoError(err)

	path, err := v3.EncodePath([]types.Address{*s.currency1, *s.currency0, *s.currency2}, []*big.Int{big.NewInt(3000), big.NewInt(3000)})
	s.Require().NoError(err)
	plan := NewPlanner().
		Append(NewPermit2PermitInput(permitSingle, sig.LegacyBytes())).
		Append(NewV3SwapExactInInput(MsgSender(), s.SwapAmountIn, big.NewInt(1), path, true, nil))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.universalRouter.Execute(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), NewExecuteRequest(s.router, plan, big.NewInt(time.Now().Add(10*time.Minute).Unix()), nil))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test48V3ExactInMultiHopAcrossPools: sent execute (nonce %d, maxFee %s), tx %s", sentTx.AddressNonce(), sentTx.MaxFee(), hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "execute transaction reverted")

	swaps, err := v3.ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 2)
	s.Require().True(swaps[0].Contract.Equal(s.v3Pool))
	s.Require().True(swaps[0].Recipient.Equal(s.router), "the first hop's output stays in the router")
	s.Require().True(swaps[1].Contract.Equal(s.v3Pool2))
	s.Require().True(swaps[1].Recipient.Equal(s.from))

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	beforeAt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	tokens := []types.Address{*s.currency0, *s.currency1, *s.currency2}
	var after *erc20.AddressBalances
	s.Require().Eventually(func() bool {
		after, err = s.erc20.AddressBalances(s.T().Context(), atBlock, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "balances not readable at the receipt block")
	before, err := s.erc20.AddressBalances(s.T().Context(), beforeAt, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
	s.Require().NoError(err)
	s.Require().Zero(before.Tokens[0].Amount.Cmp(after.Tokens[0].Amount), "intermediate currency0 leaked to the user")
	s.Require().Zero(new(big.Int).Sub(before.Tokens[1].Amount, s.SwapAmountIn).Cmp(after.Tokens[1].Amount))
	gained := new(big.Int).Sub(after.Tokens[2].Amount, before.Tokens[2].Amount)
	s.Require().Positive(gained.Sign())
	routerBalance, err := s.erc20.BalanceOf(s.T().Context(), atBlock, erc20.NewBalanceOfRequest(s.currency0, s.router))
	s.Require().NoError(err)
	s.Require().Zero(routerBalance.Sign(), "router kept intermediate currency0")

	s.T().Logf("UniversalRouter Test48V3ExactInMultiHopAcrossPools Result")
	s.T().Logf("\tcurrency1 %s -> pool %s -> pool %s -> currency2 %s", s.SwapAmountIn, s.v3Pool, s.v3Pool2, gained)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *UniversalRouterSuite) Test49V3ExactOutMultiHop() {
	if s.v3Pool2 == nil {
		s.T().Skip("no Uniswap V3 factory/NFPM configured for this network")
	}

	allowance, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency1, s.router))
	s.Require().NoError(err)
	permitSingle := permit2.NewPermitSingle(permit2.NewPermitDetails(s.currency1, s.PermitAmount, big.NewInt(time.Now().Add(time.Hour).Unix()), allowance.Nonce), s.router, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	sig, err := permitSingle.Sign(permit2.NewDomain(s.ChainID, s.permit2Contract), s.signer)
	s.Require().NoError(err)

	path, err := v3.EncodePath([]types.Address{*s.currency2, *s.currency0, *s.currency1}, []*big.Int{big.NewInt(3000), big.NewInt(3000)})
	s.Require().NoError(err)
	plan := NewPlanner().
		Append(NewPermit2PermitInput(permitSingle, sig.LegacyBytes())).
		Append(NewV3SwapExactOutInput(MsgSender(), s.SwapAmountOut, s.PermitAmount, path, true, nil))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.universalRouter.Execute(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), NewExecuteRequest(s.router, plan, big.NewInt(time.Now().Add(10*time.Minute).Unix()), nil))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test49V3ExactOutMultiHop: sent execute (nonce %d, maxFee %s), tx %s", sentTx.AddressNonce(), sentTx.MaxFee(), hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "execute transaction reverted")

	swaps, err := v3.ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 2)
	s.Require().True(swaps[0].Contract.Equal(s.v3Pool), "the inner first-hop swap runs inside the last pool's callback, so it logs first")
	s.Require().True(swaps[0].Recipient.Equal(s.v3Pool2), "the first hop pays the last pool directly")
	s.Require().True(swaps[1].Contract.Equal(s.v3Pool2))
	s.Require().True(swaps[1].Recipient.Equal(s.from), "the last hop pays the user")

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	beforeAt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	tokens := []types.Address{*s.currency0, *s.currency1, *s.currency2}
	var after *erc20.AddressBalances
	s.Require().Eventually(func() bool {
		after, err = s.erc20.AddressBalances(s.T().Context(), atBlock, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "balances not readable at the receipt block")
	before, err := s.erc20.AddressBalances(s.T().Context(), beforeAt, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
	s.Require().NoError(err)
	s.Require().Zero(before.Tokens[0].Amount.Cmp(after.Tokens[0].Amount), "intermediate currency0 leaked to the user")
	paid := new(big.Int).Sub(before.Tokens[1].Amount, after.Tokens[1].Amount)
	s.Require().Positive(paid.Sign())
	s.Require().LessOrEqual(paid.Cmp(s.PermitAmount), 0)
	s.Require().Zero(new(big.Int).Add(before.Tokens[2].Amount, s.SwapAmountOut).Cmp(after.Tokens[2].Amount), "the user got other than exactly amountOut")

	s.T().Logf("UniversalRouter Test49V3ExactOutMultiHop Result")
	s.T().Logf("\tpaid currency1 %s for exactly %s currency2 via pools %s then %s", paid, s.SwapAmountOut, s.v3Pool2, s.v3Pool)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *UniversalRouterSuite) Test50V2ExactInMultiHop() {
	if s.v2Pair2 == nil {
		s.T().Skip("no Uniswap V2 factory bound to this UniversalRouter")
	}

	allowance, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency1, s.router))
	s.Require().NoError(err)
	permitSingle := permit2.NewPermitSingle(permit2.NewPermitDetails(s.currency1, s.PermitAmount, big.NewInt(time.Now().Add(time.Hour).Unix()), allowance.Nonce), s.router, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	sig, err := permitSingle.Sign(permit2.NewDomain(s.ChainID, s.permit2Contract), s.signer)
	s.Require().NoError(err)

	plan := NewPlanner().
		Append(NewPermit2PermitInput(permitSingle, sig.LegacyBytes())).
		Append(NewV2SwapExactInInput(MsgSender(), s.SwapAmountIn, big.NewInt(1), []types.Address{*s.currency1, *s.currency0, *s.currency2}, true, nil))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.universalRouter.Execute(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), NewExecuteRequest(s.router, plan, big.NewInt(time.Now().Add(10*time.Minute).Unix()), nil))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test50V2ExactInMultiHop: sent execute (nonce %d, maxFee %s), tx %s", sentTx.AddressNonce(), sentTx.MaxFee(), hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "execute transaction reverted")

	swaps, err := v2.ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 2)
	s.Require().True(swaps[0].Contract.Equal(s.v2Pair))
	s.Require().True(swaps[0].To.Equal(s.v2Pair2), "the first pair pays the second pair directly")
	s.Require().True(swaps[1].Contract.Equal(s.v2Pair2))
	s.Require().True(swaps[1].To.Equal(s.from))

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	beforeAt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	tokens := []types.Address{*s.currency0, *s.currency1, *s.currency2}
	var after *erc20.AddressBalances
	s.Require().Eventually(func() bool {
		after, err = s.erc20.AddressBalances(s.T().Context(), atBlock, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "balances not readable at the receipt block")
	before, err := s.erc20.AddressBalances(s.T().Context(), beforeAt, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
	s.Require().NoError(err)
	s.Require().Zero(before.Tokens[0].Amount.Cmp(after.Tokens[0].Amount), "intermediate currency0 leaked to the user")
	s.Require().Zero(new(big.Int).Sub(before.Tokens[1].Amount, s.SwapAmountIn).Cmp(after.Tokens[1].Amount))
	gained := new(big.Int).Sub(after.Tokens[2].Amount, before.Tokens[2].Amount)
	s.Require().Positive(gained.Sign())

	s.T().Logf("UniversalRouter Test50V2ExactInMultiHop Result")
	s.T().Logf("\tcurrency1 %s -> pair %s -> pair %s -> currency2 %s", s.SwapAmountIn, s.v2Pair, s.v2Pair2, gained)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *UniversalRouterSuite) Test51V2ExactOutMultiHop() {
	if s.v2Pair2 == nil {
		s.T().Skip("no Uniswap V2 factory bound to this UniversalRouter")
	}

	allowance, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency1, s.router))
	s.Require().NoError(err)
	permitSingle := permit2.NewPermitSingle(permit2.NewPermitDetails(s.currency1, s.PermitAmount, big.NewInt(time.Now().Add(time.Hour).Unix()), allowance.Nonce), s.router, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	sig, err := permitSingle.Sign(permit2.NewDomain(s.ChainID, s.permit2Contract), s.signer)
	s.Require().NoError(err)

	plan := NewPlanner().
		Append(NewPermit2PermitInput(permitSingle, sig.LegacyBytes())).
		Append(NewV2SwapExactOutInput(MsgSender(), s.SwapAmountOut, s.PermitAmount, []types.Address{*s.currency1, *s.currency0, *s.currency2}, true, nil))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.universalRouter.Execute(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), NewExecuteRequest(s.router, plan, big.NewInt(time.Now().Add(10*time.Minute).Unix()), nil))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test51V2ExactOutMultiHop: sent execute (nonce %d, maxFee %s), tx %s", sentTx.AddressNonce(), sentTx.MaxFee(), hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "execute transaction reverted")

	swaps, err := v2.ExtractSwap(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(swaps, 2)
	s.Require().True(swaps[0].Contract.Equal(s.v2Pair))
	s.Require().True(swaps[1].Contract.Equal(s.v2Pair2))
	s.Require().True(swaps[1].To.Equal(s.from))

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	beforeAt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	tokens := []types.Address{*s.currency0, *s.currency1, *s.currency2}
	var after *erc20.AddressBalances
	s.Require().Eventually(func() bool {
		after, err = s.erc20.AddressBalances(s.T().Context(), atBlock, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "balances not readable at the receipt block")
	before, err := s.erc20.AddressBalances(s.T().Context(), beforeAt, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
	s.Require().NoError(err)
	s.Require().Zero(before.Tokens[0].Amount.Cmp(after.Tokens[0].Amount), "intermediate currency0 leaked to the user")
	paid := new(big.Int).Sub(before.Tokens[1].Amount, after.Tokens[1].Amount)
	s.Require().Positive(paid.Sign())
	s.Require().LessOrEqual(paid.Cmp(s.PermitAmount), 0)
	s.Require().Zero(new(big.Int).Add(before.Tokens[2].Amount, s.SwapAmountOut).Cmp(after.Tokens[2].Amount), "the user got other than exactly amountOut")

	s.T().Logf("UniversalRouter Test51V2ExactOutMultiHop Result")
	s.T().Logf("\tpaid currency1 %s for exactly %s currency2 via pairs %s and %s", paid, s.SwapAmountOut, s.v2Pair, s.v2Pair2)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *UniversalRouterSuite) Test52V4PositionManagerCallMintsPosition() {
	if s.positionManager == nil {
		s.T().Skip("no Uniswap V4 PositionManager configured for this network")
	}
	routerPositionManagerFn := abi.NewFunction("V4_POSITION_MANAGER", nil, abi.NewTypes(abi.Address))
	routerPMData, err := bind.Call(s.T().Context(), s.client, nil, s.router, routerPositionManagerFn.SelectorBytes())
	s.Require().NoError(err)
	routerPM, err := routerPositionManagerFn.DecodeSingleReturn[*types.Address](routerPMData)
	s.Require().NoError(err)
	s.Require().True(routerPM.Equal(s.positionManager), "the router calls PositionManager %s, testenv has %s", routerPM, s.positionManager)

	deposit := new(big.Int).Div(s.PermitAmount, big.NewInt(10))
	liquidity := s.NativeLiquidityDelta
	nonce0, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency0, s.router))
	s.Require().NoError(err)
	nonce1, err := s.permit2.Allowance(s.T().Context(), nil, permit2.NewAllowanceRequest(s.permit2Contract, s.from, s.currency1, s.router))
	s.Require().NoError(err)
	expiration := big.NewInt(time.Now().Add(time.Hour).Unix())
	permitBatch := permit2.NewPermitBatch([]permit2.PermitDetails{
		*permit2.NewPermitDetails(s.currency0, deposit, expiration, nonce0.Nonce),
		*permit2.NewPermitDetails(s.currency1, deposit, expiration, nonce1.Nonce),
	}, s.router, big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	sig, err := permitBatch.Sign(permit2.NewDomain(s.ChainID, s.permit2Contract), s.signer)
	s.Require().NoError(err)

	deadline := big.NewInt(time.Now().Add(10 * time.Minute).Unix())
	actions := v4.NewPlanner()
	s.Require().NoError(actions.AppendMintPosition(v4.NewMintPositionParams(s.key, big.NewInt(-600), big.NewInt(600), liquidity, deposit, deposit, s.from, nil)))
	s.Require().NoError(actions.AppendSettle(s.currency0, v4.OpenDelta(), false))
	s.Require().NoError(actions.AppendSettle(s.currency1, v4.OpenDelta(), false))
	s.Require().NoError(actions.AppendSweep(s.currency0, s.from))
	s.Require().NoError(actions.AppendSweep(s.currency1, s.from))
	modifyCalldata, err := v4.EncodeModifyLiquidities(actions.Actions(), actions.Params(), deadline)
	s.Require().NoError(err)

	plan := NewPlanner().
		Append(NewPermit2PermitBatchInput(permitBatch, sig.LegacyBytes())).
		Append(NewPermit2TransferFromInput(s.currency0, s.positionManager, deposit)).
		Append(NewPermit2TransferFromInput(s.currency1, s.positionManager, deposit)).
		Append(NewV4PositionManagerCallInput(modifyCalldata))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.universalRouter.Execute(s.T().Context(), bind.NewTransactOptions(s.signer, tmpl), NewExecuteRequest(s.router, plan, deadline, nil))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	s.T().Logf("Test52V4PositionManagerCallMintsPosition: sent execute (nonce %d, maxFee %s), tx %s", sentTx.AddressNonce(), sentTx.MaxFee(), hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "execute transaction reverted")

	modified, err := v4.ExtractModifyLiquidity(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(modified, 1)
	s.Require().True(modified[0].Sender.Equal(s.positionManager))
	s.Require().Zero(liquidity.Cmp(modified[0].LiquidityDelta))
	keyID, err := s.key.PoolID()
	s.Require().NoError(err)
	s.Require().Equal(keyID, modified[0].Id)

	nftTransfers, err := erc721.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	var tokenID *big.Int
	for _, transfer := range nftTransfers {
		if transfer.Contract.Equal(s.positionManager) && transfer.From.IsZero() {
			s.Require().Nil(tokenID, "only one position is minted")
			s.Require().True(transfer.To.Equal(s.from))
			tokenID = transfer.TokenId
		}
	}
	s.Require().NotNil(tokenID, "no position NFT minted")

	pm := v4.NewPositionManager(s.client)
	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	beforeAt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	var positionLiquidity *big.Int
	s.Require().Eventually(func() bool {
		positionLiquidity, err = pm.GetPositionLiquidity(s.T().Context(), atBlock, v4.NewGetPositionLiquidityRequest(s.positionManager, tokenID))
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "position not readable at the receipt block")
	s.Require().Zero(liquidity.Cmp(positionLiquidity))
	owner, err := erc721.New(s.client).OwnerOf(s.T().Context(), atBlock, erc721.NewOwnerOfRequest(s.positionManager, tokenID))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.from), "MINT_POSITION's owner, not the router, holds the NFT")

	tokens := []types.Address{*s.currency0, *s.currency1}
	userBefore, err := s.erc20.AddressBalances(s.T().Context(), beforeAt, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
	s.Require().NoError(err)
	userAfter, err := s.erc20.AddressBalances(s.T().Context(), atBlock, erc20.NewAddressBalancesRequest(s.multicall, s.from, tokens, false))
	s.Require().NoError(err)
	poolBefore, err := s.erc20.AddressBalances(s.T().Context(), beforeAt, erc20.NewAddressBalancesRequest(s.multicall, s.poolManagerContract, tokens, false))
	s.Require().NoError(err)
	poolAfter, err := s.erc20.AddressBalances(s.T().Context(), atBlock, erc20.NewAddressBalancesRequest(s.multicall, s.poolManagerContract, tokens, false))
	s.Require().NoError(err)
	pmAfter, err := s.erc20.AddressBalances(s.T().Context(), atBlock, erc20.NewAddressBalancesRequest(s.multicall, s.positionManager, tokens, false))
	s.Require().NoError(err)
	for i := range tokens {
		spent := new(big.Int).Sub(userBefore.Tokens[i].Amount, userAfter.Tokens[i].Amount)
		added := new(big.Int).Sub(poolAfter.Tokens[i].Amount, poolBefore.Tokens[i].Amount)
		s.Require().Positive(spent.Sign())
		s.Require().Less(spent.Cmp(deposit), 0, "SWEEP returned the unused part of the deposit")
		s.Require().Zero(spent.Cmp(added), "the user paid exactly what the pool received for %s", tokens[i])
		s.Require().Zero(pmAfter.Tokens[i].Amount.Sign(), "PositionManager kept %s", tokens[i])
	}

	s.T().Logf("UniversalRouter Test52V4PositionManagerCallMintsPosition Result")
	s.T().Logf("\tposition %d on %s: liquidity %s owned by %s", tokenID, s.positionManager, positionLiquidity, owner)
	s.T().Logf("\tdeposited %s each, kept %s/%s in the pool, swept the rest back", deposit, new(big.Int).Sub(poolAfter.Tokens[0].Amount, poolBefore.Tokens[0].Amount), new(big.Int).Sub(poolAfter.Tokens[1].Amount, poolBefore.Tokens[1].Amount))
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *UniversalRouterSuite) Test53V4PositionManagerCallRejectsNonMintOnChain() {
	if s.positionManager == nil {
		s.T().Skip("no Uniswap V4 PositionManager configured for this network")
	}

	decrease := v4.NewPlanner()
	s.Require().NoError(decrease.AppendDecreaseLiquidity(big.NewInt(1), big.NewInt(1), big.NewInt(0), big.NewInt(0), nil))
	decreaseCalldata, err := v4.EncodeModifyLiquidities(decrease.Actions(), decrease.Params(), big.NewInt(time.Now().Add(10*time.Minute).Unix()))
	s.Require().NoError(err)
	validateErr := NewV4PositionManagerCallInput(decreaseCalldata).Validate()
	s.Require().ErrorIs(validateErr, bind.ErrInvalidRequest, "the SDK refuses it before any RPC")

	onlyMint, err := EncodeExecute([]byte{byte(CommandV4PositionManagerCall)}, [][]byte{decreaseCalldata})
	s.Require().NoError(err)
	_, onlyMintErr := bind.Call(s.T().Context(), s.client, bind.NewCallOptions().WithFrom(s.from), s.router, onlyMint)
	s.Require().ErrorIs(MapRevertError(onlyMintErr), ErrOnlyMintAllowed, "the router refuses it on chain too")

	wrongSelector, err := EncodeExecute([]byte{byte(CommandV4PositionManagerCall)}, [][]byte{append([]byte{0x0c, 0x49, 0xcc, 0xbe}, make([]byte, 32)...)})
	s.Require().NoError(err)
	_, selectorErr := bind.Call(s.T().Context(), s.client, bind.NewCallOptions().WithFrom(s.from), s.router, wrongSelector)
	s.Require().ErrorIs(MapRevertError(selectorErr), ErrInvalidAction)

	s.T().Logf("UniversalRouter Test53V4PositionManagerCallRejectsNonMintOnChain Result")
	s.T().Logf("\tSDK Validate: %v", validateErr)
	s.T().Logf("\trouter, DECREASE_LIQUIDITY: %v", MapRevertError(onlyMintErr))
	s.T().Logf("\trouter, non-modifyLiquidities selector: %v", MapRevertError(selectorErr))
}

func (s *UniversalRouterSuite) Test54V4PositionManagerCallerIsTheRouter() {
	if s.positionManager == nil {
		s.T().Skip("no Uniswap V4 PositionManager configured for this network")
	}

	deadline := big.NewInt(time.Now().Add(10 * time.Minute).Unix())
	actions := v4.NewPlanner()
	s.Require().NoError(actions.AppendMintPosition(v4.NewMintPositionParams(s.key, big.NewInt(-600), big.NewInt(600), s.NativeLiquidityDelta, s.PermitAmount, s.PermitAmount, s.from, nil)))
	s.Require().NoError(actions.AppendSettlePair(s.currency0, s.currency1))
	modifyCalldata, err := v4.EncodeModifyLiquidities(actions.Actions(), actions.Params(), deadline)
	s.Require().NoError(err)
	plan := NewPlanner().Append(NewV4PositionManagerCallInput(modifyCalldata))

	err = s.universalRouter.CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.router, plan, deadline, nil))
	s.Require().ErrorIs(err, ErrExecutionFailed, "SETTLE_PAIR pays from PositionManager's MSG_SENDER, which is the router, and the router has no Permit2 allowance")
	s.Require().ErrorIs(err, permit2.ErrAllowanceExpired)

	s.T().Logf("UniversalRouter Test54V4PositionManagerCallerIsTheRouter Result")
	s.T().Logf("\tMINT_POSITION + SETTLE_PAIR through the router: %v", err)
}
