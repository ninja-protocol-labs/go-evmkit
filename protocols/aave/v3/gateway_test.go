package v3

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/optimism/gaspriceoracle"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/weth"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type GatewaySuite struct {
	suite.Suite

	RPCURL              string
	Write               bool
	Label               string
	PlanChainID         string
	DepositAmount       string
	BorrowAmount        string
	OwnerFund           string
	SpenderFund         string
	ProviderHex         string
	GatewayHex          string
	GasPriceOracleHex   string
	PrivateKeyHex       string
	WrappedNativeHex    string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64

	ctx    context.Context
	cancel context.CancelFunc

	actorKey   core.Signer
	ownerKey   core.Signer
	spenderKey core.Signer
	actor      *types.Address
	owner      *types.Address
	spender    *types.Address
	mu         *sync.Mutex

	client   rpc.Client
	g        *WrappedTokenGateway
	gpo      *gaspriceoracle.GasPriceOracleReader
	oracle   *types.Address
	vd       *VariableDebtToken
	a        *AToken
	p        *Pool
	dp       *ProtocolDataProvider
	w        *weth.WETH
	erc      *erc20.ERC20
	gateway  *types.Address
	pool     *types.Address
	data     *types.Address
	wrapped  *types.Address
	aWrapped *types.Address
	debt     *types.Address
	chainID  *big.Int
	amount   *big.Int
	borrow   *big.Int

	getters    bool
	current    bool
	renounce   bool
	borrowable bool
	blocker    error
	borrowed   bool
	deposited  bool
	delegated  bool
	relayed    bool

	txs         []poolTx
	startBlock  uint64
	startNative *big.Int
}

func TestGatewaySuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	m := c.Addresses.Protocol.Aave.V3
	if m.PoolAddressesProvider == "" || m.WrappedTokenGateway == "" || m.WrappedNative == "" {
		t.Skip("testenv: no Aave V3 WrappedTokenGatewayV3 and wrapped native configured for this network")
	}
	plans := map[string][5]string{
		"AaveV3Base": {"8453", "2000000000000000", "200000000000000", "2500000000000000", "50000000000000"},
	}
	p, planned := plans[m.Market]
	suite.Run(t, &GatewaySuite{
		RPCURL:              c.RPCURL,
		Write:               planned && c.ActorPrivateKeyHex != "",
		Label:               m.Market,
		PlanChainID:         p[0],
		DepositAmount:       p[1],
		BorrowAmount:        p[2],
		OwnerFund:           p[3],
		SpenderFund:         p[4],
		ProviderHex:         m.PoolAddressesProvider,
		GatewayHex:          m.WrappedTokenGateway,
		GasPriceOracleHex:   c.Addresses.Protocol.Optimism.GasPriceOracle,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		WrappedNativeHex:    m.WrappedNative,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             30 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      max(c.Constant.ReceiptTimeout, 3*time.Minute),
		LimitBuffer:         130,
	})
}

func (s *GatewaySuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	ctx := s.ctx
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.g = NewWrappedTokenGateway(s.client)
	s.vd = NewVariableDebtToken(s.client)
	s.a = NewAToken(s.client)
	s.p = NewPool(s.client)
	s.dp = NewProtocolDataProvider(s.client)
	s.w = weth.New(s.client)
	s.erc = erc20.New(s.client)
	s.mu = &sync.Mutex{}

	var chainID string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHChainID("1", &chainID)))
	id, err := encoding.Hex.DecodeBig(chainID)
	s.Require().NoError(err)
	s.chainID = id

	provider := types.MustNewAddressFromHex(s.ProviderHex)
	ap := NewPoolAddressesProvider(s.client)
	s.pool, err = ap.GetPool(ctx, nil, NewAddressesProviderRequest(provider))
	s.Require().NoError(err)
	s.data, err = ap.GetPoolDataProvider(ctx, nil, NewAddressesProviderRequest(provider))
	s.Require().NoError(err)
	s.gateway = types.MustNewAddressFromHex(s.GatewayHex)
	if s.GasPriceOracleHex != "" {
		s.oracle = types.MustNewAddressFromHex(s.GasPriceOracleHex)
	}
	s.gpo = gaspriceoracle.NewGasPriceOracleReader(s.client)
	s.wrapped = types.MustNewAddressFromHex(s.WrappedNativeHex)
	reserve, err := s.p.GetReserveData(ctx, nil, NewGetReserveDataRequest(s.pool, s.wrapped))
	s.Require().NoError(err)
	s.aWrapped = reserve.ATokenAddress
	s.debt = reserve.VariableDebtTokenAddress

	var gatewayCode string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetCode("code", s.gateway.String(), rpc.BlockTagLatest, &gatewayCode)))
	s.Require().NotEqual("0x", gatewayCode, "gateway %s has no code", s.gateway)
	out, err := bind.Call(ctx, s.client, nil, s.gateway, gatewayWETHFn.SelectorBytes())
	if rpcErr, ok := errors.AsType[*rpc.ResponseError](err); !ok || !rpcErr.Reverted() {
		s.Require().NoError(err, "WETH() probe on %s", s.gateway)
		_, err = gatewayWETHFn.DecodeSingleReturn[*types.Address](out)
		s.getters = err == nil
	}
	borrowProbe, err := EncodeBorrowETH(s.pool, big.NewInt(1), 0)
	s.Require().NoError(err)
	_, err = bind.Call(ctx, s.client, nil, s.gateway, borrowProbe)
	if rpcErr, ok := errors.AsType[*rpc.ResponseError](err); ok && rpcErr.Reverted() {
		s.current = !errors.Is(MapRevertError(err), ErrUnknown)
	} else {
		s.Require().NoError(err, "borrowETH probe on %s", s.gateway)
		s.current = true
	}
	renounceProbe, err := renounceDelegationFn.EncodeCall(s.gateway)
	s.Require().NoError(err)
	_, err = bind.Call(ctx, s.client, nil, s.debt, renounceProbe)
	if rpcErr, ok := errors.AsType[*rpc.ResponseError](err); !ok || !rpcErr.Reverted() {
		s.Require().NoError(err, "renounceDelegation probe on %s", s.debt)
		s.renounce = true
	}

	unit := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
	s.amount = new(big.Int).Div(unit, big.NewInt(1_000))
	s.borrow = new(big.Int).Div(s.amount, big.NewInt(5))
	if s.Write {
		amount, ok := new(big.Int).SetString(s.DepositAmount, 10)
		s.Require().True(ok, "deposit amount %q", s.DepositAmount)
		s.amount = amount
		borrow, ok := new(big.Int).SetString(s.BorrowAmount, 10)
		s.Require().True(ok, "borrow amount %q", s.BorrowAmount)
		s.borrow = borrow
	}

	cfg := NewReserveConfiguration(reserve.Configuration)
	caps, err := s.dp.GetReserveCaps(ctx, nil, NewDataProviderAssetRequest(s.data, s.wrapped))
	s.Require().NoError(err)
	totalDebt, err := s.dp.GetTotalDebt(ctx, nil, NewDataProviderAssetRequest(s.data, s.wrapped))
	s.Require().NoError(err)
	capWei := new(big.Int).Mul(caps.BorrowCap, new(big.Int).Exp(big.NewInt(10), cfg.Decimals(), nil))
	switch {
	case !s.current:
		s.blocker = errors.New("gateway predates the 3-argument borrowETH/repayETH")
	case !cfg.IsBorrowingEnabled():
		s.blocker = ErrBorrowingNotEnabled
	case caps.BorrowCap.Sign() > 0 && new(big.Int).Add(totalDebt, s.borrow).Cmp(capWei) > 0:
		s.blocker = ErrBorrowCapExceeded
	case cfg.LTV().Sign() == 0:
		s.blocker = errors.New("wrapped native has zero LTV")
	}
	s.borrowable = s.blocker == nil

	var head core.Block
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
	s.startBlock = head.Number
	s.T().Logf("==================== GatewaySuite: %s ====================", s.Label)
	s.T().Logf("\tpool %s, gateway %s, chain %s, block %d", s.pool, s.gateway, s.chainID, s.startBlock)
	s.T().Logf("\twrapped %s, aToken %s, variable debt %s", s.wrapped, s.aWrapped, s.debt)
	s.T().Logf("\teth_call probes: gateway WETH() %t, 3-arg borrowETH reaches the pool %t, debt token renounceDelegation %t", s.getters, s.current, s.renounce)
	s.T().Logf("\tborrowing enabled %t, LTV %s, borrow cap %s, total debt %s, borrowable: %t (%v)", cfg.IsBorrowingEnabled(), cfg.LTV(), caps.BorrowCap, totalDebt, s.borrowable, s.blocker)
	ownerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.ownerKey = ownerKey
	s.owner = core.PubkeyToAddress(ownerKey.PublicKey())
	spenderKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.spenderKey = spenderKey
	s.spender = core.PubkeyToAddress(spenderKey.PublicKey())

	if !s.Write {
		s.T().Logf("\tread-only: no write plan or no actor key for this market")
		return
	}
	planChain, err := strconv.ParseUint(s.PlanChainID, 10, 64)
	s.Require().NoError(err, "plan chain id %q", s.PlanChainID)
	if err := bind.CheckChainID(ctx, s.client, planChain); err != nil {
		s.T().Errorf("write plan for %s targets chain %d: %v; writes are skipped before any transfer", s.Label, planChain, err)
		s.Write = false
		return
	}

	actorKey, err := types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.actorKey = actorKey
	s.actor = core.PubkeyToAddress(actorKey.PublicKey())
	ownerKey, err = types.NewPrivateKeyFromBytes(core.Keccak256(fmt.Appendf(actorKey.Bytes(), "aavev3 gateway owner %s %d", s.Label, s.startBlock)).Bytes())
	s.Require().NoError(err)
	s.ownerKey = ownerKey
	s.owner = core.PubkeyToAddress(ownerKey.PublicKey())
	spenderKey, err = types.NewPrivateKeyFromBytes(core.Keccak256(fmt.Appendf(actorKey.Bytes(), "aavev3 gateway spender %s %d", s.Label, s.startBlock)).Bytes())
	s.Require().NoError(err)
	s.spenderKey = spenderKey
	s.spender = core.PubkeyToAddress(spenderKey.PublicKey())
	var nativeHex string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("native", s.actor.String(), encoding.Hex.EncodeUint64(s.startBlock), &nativeHex)))
	s.startNative, err = encoding.Hex.DecodeBig(nativeHex)
	s.Require().NoError(err)
	nd := uint8(s.NativeDecimals)
	startText, _ := ops.FormatUnits(s.startNative, nd)
	amountText, _ := ops.FormatUnits(s.amount, nd)
	borrowText, _ := ops.FormatUnits(s.borrow, nd)
	s.T().Logf("\tactor %s: %s %s", s.actor, startText, s.NativeSymbol)
	s.T().Logf("\towner and spender keys are keccak256(actor key || \"aavev3 gateway owner|spender %s %d\"), recoverable if cleanup fails", s.Label, s.startBlock)
	s.T().Logf("\tplan: owner %s deposits %s %s, delegates and borrows %s %s, repays max with half a borrow extra; spender %s relays the signed delegation", s.owner, amountText, s.NativeSymbol, borrowText, s.NativeSymbol, s.spender)

	ownerFund, ok := new(big.Int).SetString(s.OwnerFund, 10)
	s.Require().True(ok, "owner fund %q", s.OwnerFund)
	spenderFund, ok := new(big.Int).SetString(s.SpenderFund, 10)
	s.Require().True(ok, "spender fund %q", s.SpenderFund)
	ownerHash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), tx.NewDynamicFeeTxConfigurator(s.actor, s.owner, ownerFund, nil), s.actorKey)
	if err != nil {
		s.T().Errorf("funding owner %s: %v; writes are skipped and teardown reconciles the owner", s.owner, err)
		s.Write = false
		return
	}
	s.T().Logf("\tfunding owner %s: tx %s sent", s.owner, ownerHash)
	ownerReceipt, err := tx.WaitForReceipt(ctx, s.client, ownerHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	if err != nil || !ownerReceipt.Status {
		s.T().Errorf("funding owner %s with tx %s did not succeed (%v); writes are skipped and teardown reconciles the owner", s.owner, ownerHash, err)
		s.Write = false
		return
	}
	s.txs = append(s.txs, poolTx{Step: "fund owner", Hash: ownerHash, Receipts: []*core.Receipt{ownerReceipt}})
	spenderHash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), tx.NewDynamicFeeTxConfigurator(s.actor, s.spender, spenderFund, nil), s.actorKey)
	if err != nil {
		s.T().Errorf("funding spender %s: %v; writes are skipped and teardown reconciles the owner and spender", s.spender, err)
		s.Write = false
		return
	}
	s.T().Logf("\tfunding spender %s: tx %s sent", s.spender, spenderHash)
	spenderReceipt, err := tx.WaitForReceipt(ctx, s.client, spenderHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	if err != nil || !spenderReceipt.Status {
		s.T().Errorf("funding spender %s with tx %s did not succeed (%v); writes are skipped and teardown reconciles the owner and spender", s.spender, spenderHash, err)
		s.Write = false
		return
	}
	s.txs = append(s.txs, poolTx{Step: "fund spender", Hash: spenderHash, Receipts: []*core.Receipt{spenderReceipt}})
	s.T().Logf("\tfunded owner with %s (tx %s) and spender with %s (tx %s)", ownerFund, ownerHash, spenderFund, spenderHash)
}

func (s *GatewaySuite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(context.Background(), s.Timeout)
	defer cancel()
	if s.cancel != nil {
		defer s.cancel()
	}
	if s.actor == nil {
		return
	}

	s.T().Logf("==================== Cleanup: %s ====================", s.Label)
	var user *UserReserveData
	read := s.Run("cleanup read owner position", func() {
		var err error
		user, err = s.dp.GetUserReserveData(ctx, nil, NewGetUserReserveDataRequest(s.data, s.wrapped, s.owner))
		s.Require().NoError(err)
	})
	repaid := read && s.Run("cleanup repay owner debt", func() {
		if user.CurrentVariableDebt.Sign() > 0 && s.current {
			value := new(big.Int).Add(user.CurrentVariableDebt, new(big.Int).Div(user.CurrentVariableDebt, big.NewInt(10)))
			repayTx, err := s.g.RepayETH(ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)).WithValue(value), NewRepayETHRequest(s.gateway, s.pool, MaxAmount(), s.owner))
			s.Require().NoError(err)
			repayHash, err := repayTx.Hash()
			s.Require().NoError(err)
			repayReceipt, err := tx.WaitForReceipt(ctx, s.client, repayHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(repayReceipt.Status, "teardown repayETH reverted")
			s.txs = append(s.txs, poolTx{Step: "cleanup repayETH max", Hash: repayHash, Receipts: []*core.Receipt{repayReceipt}})
			s.T().Logf("\towner repaid debt %s with %s: %s", user.CurrentVariableDebt, value, repayHash)
			user, err = s.dp.GetUserReserveData(ctx, nil, NewGetUserReserveDataRequest(s.data, s.wrapped, s.owner))
			s.Require().NoError(err)
		}
		s.Require().Zero(user.CurrentVariableDebt.Sign(), "owner %s still owes %s on chain %s", s.owner, user.CurrentVariableDebt, s.chainID)
	})
	withdrawn := repaid && (user.CurrentATokenBalance.Sign() == 0 || s.Run("cleanup withdraw owner collateral", func() {
		withdrawTx, err := s.p.Withdraw(ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewWithdrawRequest(s.pool, s.wrapped, MaxAmount(), s.owner))
		s.Require().NoError(err)
		withdrawHash, err := withdrawTx.Hash()
		s.Require().NoError(err)
		withdrawReceipt, err := tx.WaitForReceipt(ctx, s.client, withdrawHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(withdrawReceipt.Status, "teardown withdraw reverted")
		s.txs = append(s.txs, poolTx{Step: "cleanup withdraw max", Hash: withdrawHash, Receipts: []*core.Receipt{withdrawReceipt}})
		s.T().Logf("\towner withdrew %s aToken: %s", user.CurrentATokenBalance, withdrawHash)
	}))
	if !withdrawn {
		s.T().Errorf("owner %s may still hold debt or collateral; its key is keccak256(actor key || \"aavev3 gateway owner %s %d\")", s.owner, s.Label, s.startBlock)
	}
	unwrapped := s.Run("cleanup owner unwrap", func() {
		wrapped, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.wrapped, s.owner))
		s.Require().NoError(err)
		if wrapped.Sign() > 0 {
			unwrapTx, err := s.w.Withdraw(ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), weth.NewWithdrawRequest(s.wrapped, wrapped))
			s.Require().NoError(err)
			unwrapHash, err := unwrapTx.Hash()
			s.Require().NoError(err)
			unwrapReceipt, err := tx.WaitForReceipt(ctx, s.client, unwrapHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(unwrapReceipt.Status, "teardown unwrap reverted")
			s.txs = append(s.txs, poolTx{Step: "cleanup owner unwrap", Hash: unwrapHash, Receipts: []*core.Receipt{unwrapReceipt}})
			s.T().Logf("\towner unwrapped %s: %s", wrapped, unwrapHash)
		}
	})
	revoked := s.Run("cleanup revoke owner allowances", func() {
		aAllowance, err := s.a.Allowance(ctx, nil, erc20.NewAllowanceRequest(s.aWrapped, s.owner, s.gateway))
		s.Require().NoError(err)
		if aAllowance.Sign() > 0 {
			revokeTx, err := s.a.Approve(ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(s.aWrapped, s.gateway, big.NewInt(0)))
			s.Require().NoError(err)
			revokeHash, err := revokeTx.Hash()
			s.Require().NoError(err)
			revokeReceipt, err := tx.WaitForReceipt(ctx, s.client, revokeHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(revokeReceipt.Status, "teardown aToken revoke reverted")
			s.txs = append(s.txs, poolTx{Step: "cleanup revoke aToken allowance", Hash: revokeHash, Receipts: []*core.Receipt{revokeReceipt}})
			s.T().Logf("\towner revoked aToken allowance %s to the gateway: %s", aAllowance, revokeHash)
		}
		for _, delegatee := range []*types.Address{s.gateway, s.spender} {
			allowance, err := s.vd.BorrowAllowance(ctx, nil, NewBorrowAllowanceRequest(s.debt, s.owner, delegatee))
			s.Require().NoError(err)
			if allowance.Sign() == 0 {
				continue
			}
			revokeTx, err := s.vd.ApproveDelegation(ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewApproveDelegationRequest(s.debt, delegatee, big.NewInt(0)))
			s.Require().NoError(err)
			revokeHash, err := revokeTx.Hash()
			s.Require().NoError(err)
			revokeReceipt, err := tx.WaitForReceipt(ctx, s.client, revokeHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(revokeReceipt.Status, "teardown delegation revoke reverted")
			s.txs = append(s.txs, poolTx{Step: "cleanup revoke delegation", Hash: revokeHash, Receipts: []*core.Receipt{revokeReceipt}})
			s.T().Logf("\towner revoked borrow allowance %s to %s: %s", allowance, delegatee, revokeHash)
		}
	})

	holders := []*types.Address{s.owner, s.spender}
	keys := []core.Signer{s.ownerKey, s.spenderKey}
	names := []string{"owner", "spender"}
	for i := range holders {
		if holders[i] == nil {
			continue
		}
		if holders[i] == s.owner && !(withdrawn && unwrapped && revoked) {
			s.T().Logf("\towner %s keeps its native balance as gas for a retry", s.owner)
			continue
		}
		s.Run("cleanup return "+names[i]+" native", func() {
			var balanceHex string
			s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("balance", holders[i].String(), rpc.BlockTagLatest, &balanceHex)))
			balance, err := encoding.Hex.DecodeBig(balanceHex)
			s.Require().NoError(err)
			probe, err := tx.NewDynamicFeeTxBuilder().Build(ctx, tx.NewDynamicFeeTxConfigurator(holders[i], s.actor, big.NewInt(1), nil), s.client)
			s.Require().NoError(err)
			probeFees, ok := probe.(*core.DynamicFeeTx)
			s.Require().True(ok)
			reserve := new(big.Int).Add(probe.MaxFee(), new(big.Int).Div(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil), big.NewInt(1_000_000)))
			back := new(big.Int).Sub(balance, reserve)
			if back.Sign() <= 0 {
				s.T().Logf("\t%s keeps %s, below the %s a return costs", holders[i], balance, reserve)
				return
			}
			hash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), tx.NewDynamicFeeTxConfigurator(holders[i], s.actor, back, nil).WithGasLimit(probe.Gas()).WithGasFeeCap(probeFees.GasFeeCap).WithGasTipCap(probeFees.GasTipCap), keys[i])
			s.Require().NoError(err)
			receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(receipt.Status, "teardown return transfer reverted")
			s.txs = append(s.txs, poolTx{Step: "cleanup return native", Hash: hash, Receipts: []*core.Receipt{receipt}})
			s.T().Logf("\t%s returned %s of %s to actor (kept %s for the return fee): %s", holders[i], back, balance, reserve, hash)
		})
	}

	nd := uint8(s.NativeDecimals)
	s.T().Logf("==================== Summary: %s ====================", s.Label)
	s.T().Logf("Transactions (%d), n/a where the receipt reports no such fee", len(s.txs))
	s.T().Logf("\t%-3s %-46s %-10s %-14s %-24s %-24s %-24s %s", "#", "step", "gas", "gas price", "execution ("+s.NativeSymbol+")", "L1 data", "operator", "tx")
	gasTotal := uint64(0)
	execTotal, l1Total, opTotal := new(big.Int), new(big.Int), new(big.Int)
	l1Rows, opRows := 0, 0
	for i := range s.txs {
		gas := uint64(0)
		exec, l1, op := new(big.Int), new(big.Int), new(big.Int)
		l1Known, opKnown := true, true
		for _, r := range s.txs[i].Receipts {
			gas += r.GasUsed
			exec.Add(exec, new(big.Int).Mul(r.EffectiveGasPrice, new(big.Int).SetUint64(r.GasUsed)))
			fields, err := gaspriceoracle.DecodeReceiptFields(r)
			s.Require().NoError(err)
			if fields.L1Fee == nil {
				l1Known = false
			} else {
				l1.Add(l1, fields.L1Fee)
			}
			if s.oracle == nil || (fields.OperatorFeeScalar == nil && fields.OperatorFeeConstant == nil) {
				opKnown = false
				continue
			}
			fee, err := s.gpo.ReceiptFee(ctx, gaspriceoracle.NewReceiptFeeRequest(s.oracle, r))
			s.Require().NoError(err)
			op.Add(op, fee.Operator)
		}
		gasTotal += gas
		execTotal.Add(execTotal, exec)
		execText, _ := ops.FormatUnits(exec, nd)
		l1Text, opText := "n/a", "n/a"
		if l1Known {
			l1Rows++
			l1Total.Add(l1Total, l1)
			l1Text, _ = ops.FormatUnits(l1, nd)
		}
		if opKnown {
			opRows++
			opTotal.Add(opTotal, op)
			opText, _ = ops.FormatUnits(op, nd)
		}
		last := s.txs[i].Receipts[len(s.txs[i].Receipts)-1]
		priceText, _ := ops.FormatGwei(last.EffectiveGasPrice)
		s.T().Logf("\t%-3d %-46s %-10d %-14s %-24s %-24s %-24s %s (block %d, %d receipts)", i+1, s.txs[i].Step, gas, priceText+" gwei", execText, l1Text, opText, s.txs[i].Hash, last.BlockNumber, len(s.txs[i].Receipts))
	}
	feeTotal := new(big.Int).Add(new(big.Int).Add(execTotal, l1Total), opTotal)
	execTotalText, _ := ops.FormatUnits(execTotal, nd)
	l1TotalText, _ := ops.FormatUnits(l1Total, nd)
	opTotalText, _ := ops.FormatUnits(opTotal, nd)
	feeTotalText, _ := ops.FormatUnits(feeTotal, nd)
	s.T().Logf("\ttotal gas %d (owner, spender and actor): execution %s, L1 data %s (%d of %d rows reported), operator %s (%d of %d rows reported), known total %s %s", gasTotal, execTotalText, l1TotalText, l1Rows, len(s.txs), opTotalText, opRows, len(s.txs), feeTotalText, s.NativeSymbol)

	var endHex string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("end", s.actor.String(), rpc.BlockTagLatest, &endHex)))
	endNative, err := encoding.Hex.DecodeBig(endHex)
	s.Require().NoError(err)
	nativeDelta := new(big.Int).Sub(endNative, s.startNative)
	startText, _ := ops.FormatUnits(s.startNative, nd)
	endText, _ := ops.FormatUnits(endNative, nd)
	deltaText, _ := ops.FormatUnits(nativeDelta, nd)
	otherText, _ := ops.FormatUnits(new(big.Int).Add(nativeDelta, feeTotal), nd)
	s.T().Logf("Actor balances  %-10s %-26s %-26s %s", "", "start", "end", "change")
	s.T().Logf("\t%-10s %-26s %-26s %s", s.NativeSymbol, startText, endText, deltaText)

	end, err := s.dp.GetUserReserveData(ctx, nil, NewGetUserReserveDataRequest(s.data, s.wrapped, s.owner))
	s.Require().NoError(err)
	gatewayAllowance, err := s.vd.BorrowAllowance(ctx, nil, NewBorrowAllowanceRequest(s.debt, s.owner, s.gateway))
	s.Require().NoError(err)
	spenderAllowance, err := s.vd.BorrowAllowance(ctx, nil, NewBorrowAllowanceRequest(s.debt, s.owner, s.spender))
	s.Require().NoError(err)
	aAllowance, err := s.a.Allowance(ctx, nil, erc20.NewAllowanceRequest(s.aWrapped, s.owner, s.gateway))
	s.Require().NoError(err)
	s.T().Logf("Flow")
	s.T().Logf("\towner after cleanup: debt %s, aToken %s, borrow allowance to gateway %s and spender %s, aToken allowance to gateway %s", end.CurrentVariableDebt, end.CurrentATokenBalance, gatewayAllowance, spenderAllowance, aAllowance)
	s.T().Logf("\tnative change %s = -known fees %s (execution + reported L1 + reported operator) + other %s (dust kept on the ephemeral keys, interest paid, and fees the receipts do not report)", deltaText, feeTotalText, otherText)
	s.Require().Zero(end.CurrentVariableDebt.Sign())
	s.Require().Zero(end.CurrentATokenBalance.Sign())
	s.Require().Zero(gatewayAllowance.Sign())
	s.Require().Zero(spenderAllowance.Sign())
	s.Require().Zero(aAllowance.Sign())
}

func (s *GatewaySuite) Test01GatewayAndDebtTokenLinksMatchTheMarket() {
	ctx := s.ctx
	req := NewGatewayRequest(s.gateway)
	wethAddr, err := s.g.GetWETHAddress(ctx, nil, req)
	s.Require().NoError(err)
	s.Require().True(wethAddr.Equal(s.wrapped), "getWETHAddress %s, wrapped native %s", wethAddr, s.wrapped)
	var getterWETH, getterPool *types.Address
	if s.getters {
		getterWETH, err = s.g.WETH(ctx, nil, req)
		s.Require().NoError(err)
		s.Require().True(getterWETH.Equal(s.wrapped), "WETH() %s", getterWETH)
		getterPool, err = s.g.Pool(ctx, nil, req)
		s.Require().NoError(err)
		s.Require().True(getterPool.Equal(s.pool), "POOL() %s, pool %s", getterPool, s.pool)
	} else {
		_, err = s.g.WETH(ctx, nil, req)
		s.Require().ErrorContains(err, "aavev3: weth: ")
	}

	debtReq := NewDebtTokenRequest(s.debt)
	underlying, err := s.vd.UnderlyingAssetAddress(ctx, nil, debtReq)
	s.Require().NoError(err)
	s.Require().True(underlying.Equal(s.wrapped), "debt underlying %s", underlying)
	pool, err := s.vd.Pool(ctx, nil, debtReq)
	s.Require().NoError(err)
	s.Require().True(pool.Equal(s.pool), "debt pool %s", pool)
	tokens, err := s.dp.GetReserveTokensAddresses(ctx, nil, NewDataProviderAssetRequest(s.data, s.wrapped))
	s.Require().NoError(err)
	s.Require().True(tokens.VariableDebtTokenAddress.Equal(s.debt), "data provider debt token %s", tokens.VariableDebtTokenAddress)

	name, err := s.erc.Name(ctx, nil, erc20.NewNameRequest(s.debt))
	s.Require().NoError(err)
	separator, err := s.vd.DomainSeparator(ctx, nil, debtReq)
	s.Require().NoError(err)
	want, err := eip712.DomainSeparator(eip712.NewDomain(name, DelegationDomainVersion, s.chainID, s.debt, nil))
	s.Require().NoError(err)
	s.Require().True(separator.Equal(want), "DOMAIN_SEPARATOR %s, computed %s for %q", separator, want, name)
	nonce, err := s.vd.Nonces(ctx, nil, NewDebtTokenUserRequest(s.debt, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(nonce.Sign())
	allowance, err := s.vd.BorrowAllowance(ctx, nil, NewBorrowAllowanceRequest(s.debt, s.owner, s.gateway))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Sign())
	scaled, err := s.vd.ScaledBalanceOf(ctx, nil, NewDebtTokenUserRequest(s.debt, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(scaled.Sign())
	supply, err := s.vd.GetScaledUserBalanceAndSupply(ctx, nil, NewDebtTokenUserRequest(s.debt, s.owner))
	s.Require().NoError(err)
	total, err := s.vd.ScaledTotalSupply(ctx, nil, debtReq)
	s.Require().NoError(err)
	s.Require().Zero(supply.ScaledTotalSupply.Cmp(total), "pair supply %s, scaledTotalSupply %s", supply.ScaledTotalSupply, total)
	incentives, err := s.vd.GetIncentivesController(ctx, nil, debtReq)
	s.Require().NoError(err)

	s.T().Logf("Gateway %s Test01GatewayAndDebtTokenLinksMatchTheMarket Result", s.gateway)
	s.T().Logf("\tgetWETHAddress %s, WETH() %v, POOL() %v", wethAddr, getterWETH, getterPool)
	s.T().Logf("\tdebt token %s %q underlying %s pool %s incentives %s", s.debt, name, underlying, pool, incentives)
	s.T().Logf("\tDOMAIN_SEPARATOR %s (version %s, chain %s), scaled total supply %s", separator, DelegationDomainVersion, s.chainID, total)
}

func (s *GatewaySuite) Test02DepositETHSuppliesForOwner() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	before, err := s.dp.GetUserReserveData(s.ctx, nil, NewGetUserReserveDataRequest(s.data, s.wrapped, s.owner))
	s.Require().NoError(err)
	opts := bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer))
	depositTx, err := s.g.DepositETH(s.ctx, opts, NewDepositETHRequest(s.gateway, s.pool, s.owner, s.amount, 0))
	s.Require().NoError(err)
	s.Require().Nil(opts.Value)
	s.Require().Zero(depositTx.Amount().Cmp(s.amount), "tx value %s, amount %s", depositTx.Amount(), s.amount)
	hash, err := depositTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "depositETH reverted")
	s.deposited = true
	fields, err := gaspriceoracle.DecodeReceiptFields(receipt)
	s.Require().NoError(err)
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	if fields.L1Fee != nil {
		rf, err := s.gpo.ReceiptFee(s.ctx, gaspriceoracle.NewReceiptFeeRequest(s.oracle, receipt))
		s.Require().NoError(err)
		fee = rf.Total
	}
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{receipt}})
	s.mu.Unlock()

	var beforeHex, afterHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("before", s.owner.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber-1), &beforeHex)))
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("after", s.owner.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &afterHex)))
	nativeBefore, err := encoding.Hex.DecodeBig(beforeHex)
	s.Require().NoError(err)
	nativeAfter, err := encoding.Hex.DecodeBig(afterHex)
	s.Require().NoError(err)
	spent := new(big.Int).Sub(nativeBefore, nativeAfter)
	s.Require().Zero(spent.Cmp(new(big.Int).Add(s.amount, fee)), "native spent %s, amount %s + fee %s", spent, s.amount, fee)

	supplies, err := ExtractSupplies(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(supplies, 1)
	s.Require().True(supplies[0].Contract.Equal(s.pool))
	s.Require().True(supplies[0].Reserve.Equal(s.wrapped))
	s.Require().True(supplies[0].User.Equal(s.gateway), "supply user %s", supplies[0].User)
	s.Require().True(supplies[0].OnBehalfOf.Equal(s.owner), "supply onBehalfOf %s", supplies[0].OnBehalfOf)
	s.Require().Zero(supplies[0].Amount.Cmp(s.amount))
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	after, err := s.dp.GetUserReserveData(s.ctx, at, NewGetUserReserveDataRequest(s.data, s.wrapped, s.owner))
	s.Require().NoError(err)
	reserve, err := s.p.GetReserveData(s.ctx, at, NewGetReserveDataRequest(s.pool, s.wrapped))
	s.Require().NoError(err)
	tolerance := new(big.Int).Add(new(big.Int).Quo(reserve.LiquidityIndex, new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)), big.NewInt(1))
	gained := new(big.Int).Sub(after.CurrentATokenBalance, before.CurrentATokenBalance)
	s.Require().LessOrEqual(new(big.Int).Abs(new(big.Int).Sub(gained, s.amount)).Cmp(tolerance), 0, "aToken gained %s for %s, rounding allows %s at index %s", gained, s.amount, tolerance, reserve.LiquidityIndex)
	s.Require().True(after.UsageAsCollateralEnabled, "first supply must enable collateral")

	s.T().Logf("Gateway %s Test02DepositETHSuppliesForOwner Result", s.gateway)
	s.T().Logf("\tTx: %s (block %d, value %s, gas %d/%d, fee %s = execution + L1 %v + operator, L1 <nil> when not reported)", hash, receipt.BlockNumber, depositTx.Amount(), receipt.GasUsed, depositTx.Gas(), fee, fields.L1Fee)
	s.T().Logf("\tnative %s -> %s (spent %s), aToken %s -> %s, collateral %t", nativeBefore, nativeAfter, spent, before.CurrentATokenBalance, after.CurrentATokenBalance, after.UsageAsCollateralEnabled)
	s.T().Logf("\tSupply event: reserve %s user %s onBehalfOf %s amount %s", supplies[0].Reserve, supplies[0].User, supplies[0].OnBehalfOf, supplies[0].Amount)
}

func (s *GatewaySuite) Test03WithdrawETHWithoutAllowanceReverts() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if !s.deposited {
		s.T().Skip("Test02 did not deposit, so there is no aToken balance to withdraw")
	}
	allowance, err := s.a.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.aWrapped, s.owner, s.gateway))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Sign())
	withdrawTx, err := s.g.WithdrawETH(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewWithdrawETHRequest(s.gateway, s.pool, new(big.Int).Div(s.amount, big.NewInt(4)), s.owner))
	s.Require().Nil(withdrawTx, "withdrawETH without an aToken allowance must fail at estimation")
	s.Require().ErrorContains(err, "aavev3: withdrawETH: ")
	_, isRPC := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(isRPC, "%v", err)

	s.T().Logf("Gateway %s Test03WithdrawETHWithoutAllowanceReverts Result", s.gateway)
	s.T().Logf("\taToken allowance owner %s -> gateway: %s", s.owner, allowance)
	s.T().Logf("\twithdrawETH: %v", err)
}

func (s *GatewaySuite) Test04ApproveDelegationSetsAllowance() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	approveTx, err := s.vd.ApproveDelegation(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewApproveDelegationRequest(s.debt, s.gateway, s.borrow))
	s.Require().NoError(err)
	hash, err := approveTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approveDelegation reverted")
	s.delegated = true
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{receipt}})
	s.mu.Unlock()

	allowance, err := s.vd.BorrowAllowance(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewBorrowAllowanceRequest(s.debt, s.owner, s.gateway))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Cmp(s.borrow), "borrow allowance %s, approved %s", allowance, s.borrow)
	events, err := ExtractBorrowAllowanceDelegations(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Contract.Equal(s.debt))
	s.Require().True(events[0].FromUser.Equal(s.owner))
	s.Require().True(events[0].ToUser.Equal(s.gateway))
	s.Require().True(events[0].Asset.Equal(s.wrapped))
	s.Require().Zero(events[0].Amount.Cmp(s.borrow))

	s.T().Logf("Gateway %s Test04ApproveDelegationSetsAllowance Result", s.gateway)
	s.T().Logf("\tTx: %s (block %d, gas %d/%d, fee %s)", hash, receipt.BlockNumber, receipt.GasUsed, approveTx.Gas(), fee)
	s.T().Logf("\tborrowAllowance(%s -> %s) = %s; event from %s to %s asset %s amount %s", s.owner, s.gateway, allowance, events[0].FromUser, events[0].ToUser, events[0].Asset, events[0].Amount)
}

func (s *GatewaySuite) Test05BorrowETHSpendsDelegation() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if !s.deposited || !s.delegated {
		s.T().Skip("Test02 or Test04 did not run, so there is no collateral or delegation to borrow against")
	}
	if !s.borrowable {
		s.T().Skipf("borrowETH on %s is blocked: %v", s.gateway, s.blocker)
	}
	borrowTx, err := s.g.BorrowETH(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewBorrowETHRequest(s.gateway, s.pool, s.borrow, 0))
	s.Require().NoError(err)
	s.Require().Zero(borrowTx.Amount().Sign())
	hash, err := borrowTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "borrowETH reverted")
	s.borrowed = true
	fields, err := gaspriceoracle.DecodeReceiptFields(receipt)
	s.Require().NoError(err)
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	if fields.L1Fee != nil {
		rf, err := s.gpo.ReceiptFee(s.ctx, gaspriceoracle.NewReceiptFeeRequest(s.oracle, receipt))
		s.Require().NoError(err)
		fee = rf.Total
	}
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{receipt}})
	s.mu.Unlock()

	var beforeHex, afterHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("before", s.owner.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber-1), &beforeHex)))
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("after", s.owner.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &afterHex)))
	nativeBefore, err := encoding.Hex.DecodeBig(beforeHex)
	s.Require().NoError(err)
	nativeAfter, err := encoding.Hex.DecodeBig(afterHex)
	s.Require().NoError(err)
	gained := new(big.Int).Sub(nativeAfter, nativeBefore)
	s.Require().Zero(gained.Cmp(new(big.Int).Sub(s.borrow, fee)), "native gained %s, borrow %s - fee %s", gained, s.borrow, fee)

	borrows, err := ExtractBorrows(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(borrows, 1)
	s.Require().True(borrows[0].Reserve.Equal(s.wrapped))
	s.Require().True(borrows[0].User.Equal(s.gateway), "borrow user %s", borrows[0].User)
	s.Require().True(borrows[0].OnBehalfOf.Equal(s.owner), "borrow onBehalfOf %s", borrows[0].OnBehalfOf)
	s.Require().Zero(borrows[0].Amount.Cmp(s.borrow))
	s.Require().Equal(InterestRateModeVariable, borrows[0].InterestRateMode)
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	allowance, err := s.vd.BorrowAllowance(s.ctx, at, NewBorrowAllowanceRequest(s.debt, s.owner, s.gateway))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Sign(), "allowance left %s", allowance)
	user, err := s.dp.GetUserReserveData(s.ctx, at, NewGetUserReserveDataRequest(s.data, s.wrapped, s.owner))
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(user.CurrentVariableDebt.Cmp(s.borrow), 0, "debt %s below borrow %s", user.CurrentVariableDebt, s.borrow)
	debtBalance, err := s.erc.BalanceOf(s.ctx, at, erc20.NewBalanceOfRequest(s.debt, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(debtBalance.Cmp(user.CurrentVariableDebt), "debt token balance %s, data provider %s", debtBalance, user.CurrentVariableDebt)
	scaled, err := s.vd.ScaledBalanceOf(s.ctx, at, NewDebtTokenUserRequest(s.debt, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(scaled.Cmp(user.ScaledVariableDebt), "scaled %s, data provider %s", scaled, user.ScaledVariableDebt)
	index, err := s.vd.GetPreviousIndex(s.ctx, at, NewDebtTokenUserRequest(s.debt, s.owner))
	s.Require().NoError(err)
	s.Require().Positive(index.Sign())

	s.T().Logf("Gateway %s Test05BorrowETHSpendsDelegation Result", s.gateway)
	s.T().Logf("\tTx: %s (block %d, gas %d/%d, fee %s = execution + L1 %v + operator, L1 <nil> when not reported)", hash, receipt.BlockNumber, receipt.GasUsed, borrowTx.Gas(), fee, fields.L1Fee)
	s.T().Logf("\tnative %s -> %s (net %s), allowance left %s, debt %s (scaled %s, index %s)", nativeBefore, nativeAfter, gained, allowance, user.CurrentVariableDebt, scaled, index)
	s.T().Logf("\tBorrow event: user %s onBehalfOf %s amount %s rate %s", borrows[0].User, borrows[0].OnBehalfOf, borrows[0].Amount, borrows[0].BorrowRate)
}

func (s *GatewaySuite) Test06BorrowETHBeyondDelegationReverts() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if s.borrowable && !s.borrowed {
		s.T().Skip("Test05 did not spend the delegation, so a borrow could still succeed and send a transaction")
	}
	if !s.current {
		s.T().Skipf("gateway %s has the rate-mode borrowETH, %v", s.gateway, s.blocker)
	}
	borrowTx, err := s.g.BorrowETH(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewBorrowETHRequest(s.gateway, s.pool, s.borrow, 0))
	s.Require().Nil(borrowTx)
	s.Require().ErrorContains(err, "aavev3: borrowETH: ")
	want := s.blocker
	if s.borrowable {
		want = ErrInsufficientBorrowAllowance
	}
	s.Require().ErrorIs(err, want)

	s.T().Logf("Gateway %s Test06BorrowETHBeyondDelegationReverts Result", s.gateway)
	s.T().Logf("\tborrowETH %s with spent delegation (borrowable %t): %v", s.borrow, s.borrowable, err)
}

func (s *GatewaySuite) Test07RepayETHBelowDebtReverts() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if !s.current {
		s.T().Skipf("gateway %s has the rate-mode repayETH", s.gateway)
	}
	user, err := s.dp.GetUserReserveData(s.ctx, nil, NewGetUserReserveDataRequest(s.data, s.wrapped, s.owner))
	s.Require().NoError(err)
	repayTx, err := s.g.RepayETH(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)).WithValue(big.NewInt(1)), NewRepayETHRequest(s.gateway, s.pool, MaxAmount(), s.owner))
	s.Require().Nil(repayTx)
	s.Require().ErrorContains(err, "aavev3: repayETH: ")
	want := ErrRepayValueTooLow
	if user.CurrentVariableDebt.Sign() == 0 {
		want = ErrInvalidAmount
	}
	s.Require().ErrorIs(err, want)

	s.T().Logf("Gateway %s Test07RepayETHBelowDebtReverts Result", s.gateway)
	s.T().Logf("\tdebt %s, repayETH(max) with 1 wei: %v", user.CurrentVariableDebt, err)
}

func (s *GatewaySuite) Test08RepayETHMaxRefundsExcess() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if !s.borrowed {
		s.T().Skipf("nothing borrowed on %s: %v", s.gateway, s.blocker)
	}
	user, err := s.dp.GetUserReserveData(s.ctx, nil, NewGetUserReserveDataRequest(s.data, s.wrapped, s.owner))
	s.Require().NoError(err)
	value := new(big.Int).Add(user.CurrentVariableDebt, new(big.Int).Div(s.borrow, big.NewInt(2)))
	opts := bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)).WithValue(value)
	repayTx, err := s.g.RepayETH(s.ctx, opts, NewRepayETHRequest(s.gateway, s.pool, MaxAmount(), s.owner))
	s.Require().NoError(err)
	s.Require().Zero(repayTx.Amount().Cmp(value))
	hash, err := repayTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "repayETH reverted")
	fields, err := gaspriceoracle.DecodeReceiptFields(receipt)
	s.Require().NoError(err)
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	if fields.L1Fee != nil {
		rf, err := s.gpo.ReceiptFee(s.ctx, gaspriceoracle.NewReceiptFeeRequest(s.oracle, receipt))
		s.Require().NoError(err)
		fee = rf.Total
	}
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{receipt}})
	s.mu.Unlock()

	repays, err := ExtractRepays(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(repays, 1)
	s.Require().True(repays[0].Reserve.Equal(s.wrapped))
	s.Require().True(repays[0].User.Equal(s.owner), "repay user %s", repays[0].User)
	s.Require().True(repays[0].Repayer.Equal(s.gateway), "repayer %s", repays[0].Repayer)
	s.Require().False(repays[0].UseATokens)
	s.Require().GreaterOrEqual(repays[0].Amount.Cmp(user.CurrentVariableDebt), 0, "repaid %s below debt read %s", repays[0].Amount, user.CurrentVariableDebt)

	var beforeHex, afterHex, gatewayBeforeHex, gatewayAfterHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("before", s.owner.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber-1), &beforeHex)))
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("after", s.owner.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &afterHex)))
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("gateway before", s.gateway.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber-1), &gatewayBeforeHex)))
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("gateway after", s.gateway.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &gatewayAfterHex)))
	nativeBefore, err := encoding.Hex.DecodeBig(beforeHex)
	s.Require().NoError(err)
	nativeAfter, err := encoding.Hex.DecodeBig(afterHex)
	s.Require().NoError(err)
	spent := new(big.Int).Sub(nativeBefore, nativeAfter)
	s.Require().Zero(spent.Cmp(new(big.Int).Add(repays[0].Amount, fee)), "native spent %s, repaid %s + fee %s (sent %s)", spent, repays[0].Amount, fee, value)
	s.Require().Equal(gatewayBeforeHex, gatewayAfterHex, "gateway kept native")
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	after, err := s.dp.GetUserReserveData(s.ctx, at, NewGetUserReserveDataRequest(s.data, s.wrapped, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(after.CurrentVariableDebt.Sign(), "debt left %s", after.CurrentVariableDebt)
	scaled, err := s.vd.ScaledBalanceOf(s.ctx, at, NewDebtTokenUserRequest(s.debt, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(scaled.Sign())

	s.T().Logf("Gateway %s Test08RepayETHMaxRefundsExcess Result", s.gateway)
	s.T().Logf("\tTx: %s (block %d, value %s, gas %d/%d, fee %s = execution + L1 %v + operator, L1 <nil> when not reported)", hash, receipt.BlockNumber, value, receipt.GasUsed, repayTx.Gas(), fee, fields.L1Fee)
	s.T().Logf("\tdebt read %s, repaid %s, refunded %s; native %s -> %s (spent %s), gateway native %s", user.CurrentVariableDebt, repays[0].Amount, new(big.Int).Sub(value, repays[0].Amount), nativeBefore, nativeAfter, spent, gatewayAfterHex)
}

func (s *GatewaySuite) Test09DelegationWithSigSetsAllowanceAndNonce() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	name, err := s.erc.Name(s.ctx, nil, erc20.NewNameRequest(s.debt))
	s.Require().NoError(err)
	nonce, err := s.vd.Nonces(s.ctx, nil, NewDebtTokenUserRequest(s.debt, s.owner))
	s.Require().NoError(err)
	var head core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
	deadline := new(big.Int).SetUint64(head.Timestamp + 3600)
	domain := eip712.NewDomain(name, DelegationDomainVersion, s.chainID, s.debt, nil)
	sig, err := NewDelegationWithSig(s.spender, s.borrow, nonce, deadline).Sign(domain, s.ownerKey)
	s.Require().NoError(err)

	relayTx, err := s.vd.DelegationWithSig(s.ctx, bind.NewTransactOptions(s.spenderKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewDelegationWithSigRequest(s.debt, s.owner, s.spender, s.borrow, deadline, sig))
	s.Require().NoError(err)
	hash, err := relayTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "delegationWithSig reverted")
	s.relayed = true
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{receipt}})
	s.mu.Unlock()

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	allowance, err := s.vd.BorrowAllowance(s.ctx, at, NewBorrowAllowanceRequest(s.debt, s.owner, s.spender))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Cmp(s.borrow), "allowance %s, signed %s", allowance, s.borrow)
	nonceAfter, err := s.vd.Nonces(s.ctx, at, NewDebtTokenUserRequest(s.debt, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(1)).Cmp(nonceAfter), "nonce %s -> %s", nonce, nonceAfter)
	events, err := ExtractBorrowAllowanceDelegations(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].FromUser.Equal(s.owner))
	s.Require().True(events[0].ToUser.Equal(s.spender))
	s.Require().Zero(events[0].Amount.Cmp(s.borrow))

	replay, err := s.vd.DelegationWithSig(s.ctx, bind.NewTransactOptions(s.spenderKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewDelegationWithSigRequest(s.debt, s.owner, s.spender, s.borrow, deadline, sig))
	s.Require().Nil(replay, "a replayed delegation must fail at estimation")
	s.Require().ErrorIs(err, ErrInvalidSignature)

	s.T().Logf("Gateway %s Test09DelegationWithSigSetsAllowanceAndNonce Result", s.gateway)
	s.T().Logf("\tdomain %q version %s chain %s; owner %s signed %s for spender %s, nonce %s, deadline %s", name, DelegationDomainVersion, s.chainID, s.owner, s.borrow, s.spender, nonce, deadline)
	s.T().Logf("\tTx: %s relayed by spender (block %d, gas %d/%d, fee %s)", hash, receipt.BlockNumber, receipt.GasUsed, relayTx.Gas(), fee)
	s.T().Logf("\tallowance %s, nonce %s -> %s, replay: %v", allowance, nonce, nonceAfter, err)
}

func (s *GatewaySuite) Test10ExpiredDelegationWithSigMapsToInvalidExpiration() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	name, err := s.erc.Name(s.ctx, nil, erc20.NewNameRequest(s.debt))
	s.Require().NoError(err)
	nonce, err := s.vd.Nonces(s.ctx, nil, NewDebtTokenUserRequest(s.debt, s.owner))
	s.Require().NoError(err)
	var head core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
	deadline := new(big.Int).SetUint64(head.Timestamp - 60)
	sig, err := NewDelegationWithSig(s.spender, big.NewInt(1), nonce, deadline).Sign(eip712.NewDomain(name, DelegationDomainVersion, s.chainID, s.debt, nil), s.ownerKey)
	s.Require().NoError(err)

	relayTx, err := s.vd.DelegationWithSig(s.ctx, bind.NewTransactOptions(s.spenderKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewDelegationWithSigRequest(s.debt, s.owner, s.spender, big.NewInt(1), deadline, sig))
	s.Require().Nil(relayTx)
	s.Require().ErrorIs(err, ErrInvalidExpiration)
	s.Require().ErrorContains(err, "aavev3: delegationWithSig: ")

	s.T().Logf("Gateway %s Test10ExpiredDelegationWithSigMapsToInvalidExpiration Result", s.gateway)
	s.T().Logf("\thead %d, deadline %s, nonce %s: %v", head.Timestamp, deadline, nonce, err)
}

func (s *GatewaySuite) Test11RevokeDelegation() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if !s.relayed {
		s.T().Skip("Test09 did not set a spender allowance to revoke")
	}
	opts := bind.NewTransactOptions(s.spenderKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer))
	var revokeTx core.Transaction
	var err error
	if s.renounce {
		revokeTx, err = s.vd.RenounceDelegation(s.ctx, opts, NewRenounceDelegationRequest(s.debt, s.owner))
	} else {
		revokeTx, err = s.vd.ApproveDelegation(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewApproveDelegationRequest(s.debt, s.spender, big.NewInt(0)))
	}
	s.Require().NoError(err)
	hash, err := revokeTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "revoke reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{receipt}})
	s.mu.Unlock()

	allowance, err := s.vd.BorrowAllowance(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewBorrowAllowanceRequest(s.debt, s.owner, s.spender))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Sign(), "allowance left %s", allowance)
	events, err := ExtractBorrowAllowanceDelegations(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].FromUser.Equal(s.owner))
	s.Require().True(events[0].ToUser.Equal(s.spender))
	s.Require().Zero(events[0].Amount.Sign())

	s.T().Logf("Gateway %s Test11RevokeDelegation Result", s.gateway)
	s.T().Logf("\trenounceDelegation available %t; Tx: %s (block %d, gas %d/%d, fee %s)", s.renounce, hash, receipt.BlockNumber, receipt.GasUsed, revokeTx.Gas(), fee)
	s.T().Logf("\tallowance %s -> %s now %s", s.owner, s.spender, allowance)
}

func (s *GatewaySuite) Test12WithdrawETHAfterApprove() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if !s.deposited {
		s.T().Skip("Test02 did not deposit, so there is no aToken balance to withdraw")
	}
	if !s.current {
		s.T().Skipf("old gateway %s withdraws exactly the requested amount after a half-up aToken transferFrom, so a partial withdraw can revert with NotEnoughAvailableUserBalance; Test13 covers its max path", s.gateway)
	}
	amount := new(big.Int).Div(s.amount, big.NewInt(4))
	approveTx, err := s.a.Approve(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(s.aWrapped, s.gateway, amount))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "aToken approve reverted")
	s.mu.Lock()
	s.mu.Unlock()

	withdrawTx, err := s.g.WithdrawETH(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewWithdrawETHRequest(s.gateway, s.pool, amount, s.owner))
	s.Require().NoError(err)
	hash, err := withdrawTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "withdrawETH reverted")
	fields, err := gaspriceoracle.DecodeReceiptFields(receipt)
	s.Require().NoError(err)
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	if fields.L1Fee != nil {
		rf, err := s.gpo.ReceiptFee(s.ctx, gaspriceoracle.NewReceiptFeeRequest(s.oracle, receipt))
		s.Require().NoError(err)
		fee = rf.Total
	}
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{approveReceipt, receipt}})
	s.mu.Unlock()

	var beforeHex, afterHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("before", s.owner.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber-1), &beforeHex)))
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("after", s.owner.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &afterHex)))
	nativeBefore, err := encoding.Hex.DecodeBig(beforeHex)
	s.Require().NoError(err)
	nativeAfter, err := encoding.Hex.DecodeBig(afterHex)
	s.Require().NoError(err)
	gained := new(big.Int).Sub(nativeAfter, nativeBefore)
	s.Require().Zero(gained.Cmp(new(big.Int).Sub(amount, fee)), "native gained %s, withdrawn %s - fee %s", gained, amount, fee)
	withdraws, err := ExtractWithdraws(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdraws, 1)
	s.Require().True(withdraws[0].Reserve.Equal(s.wrapped))
	s.Require().True(withdraws[0].User.Equal(s.gateway), "withdraw user %s", withdraws[0].User)
	s.Require().True(withdraws[0].To.Equal(s.gateway), "withdraw to %s", withdraws[0].To)
	s.Require().Zero(withdraws[0].Amount.Cmp(amount))
	allowance, err := s.a.Allowance(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewAllowanceRequest(s.aWrapped, s.owner, s.gateway))
	s.Require().NoError(err)
	s.Require().LessOrEqual(allowance.Cmp(big.NewInt(1)), 0, "allowance left %s", allowance)

	s.T().Logf("Gateway %s Test12WithdrawETHAfterApprove Result", s.gateway)
	s.T().Logf("\tapprove %s: %s; withdraw Tx: %s (block %d, gas %d/%d, fee %s = execution + L1 %v + operator, L1 <nil> when not reported)", amount, approveHash, hash, receipt.BlockNumber, receipt.GasUsed, withdrawTx.Gas(), fee, fields.L1Fee)
	s.T().Logf("\tnative %s -> %s (+%s), aToken allowance left %s", nativeBefore, nativeAfter, gained, allowance)
}

func (s *GatewaySuite) Test13WithdrawETHWithPermitMax() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if !s.deposited {
		s.T().Skip("Test02 did not deposit, so there is no aToken balance to withdraw")
	}
	user, err := s.dp.GetUserReserveData(s.ctx, nil, NewGetUserReserveDataRequest(s.data, s.wrapped, s.owner))
	s.Require().NoError(err)
	if user.CurrentVariableDebt.Sign() > 0 {
		s.T().Skipf("owner still owes %s, a full withdrawal would break the health factor", user.CurrentVariableDebt)
	}
	name, err := s.a.Name(s.ctx, nil, erc20.NewNameRequest(s.aWrapped))
	s.Require().NoError(err)
	nonce, err := s.a.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.aWrapped, s.owner))
	s.Require().NoError(err)
	var head core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
	deadline := new(big.Int).SetUint64(head.Timestamp + 3600)
	sig, err := erc2612.NewPermit(s.owner, s.gateway, MaxAmount(), nonce, deadline).Sign(eip712.NewDomain(name, erc2612.DefaultVersion, s.chainID, s.aWrapped, nil), s.ownerKey)
	s.Require().NoError(err)

	withdrawTx, err := s.g.WithdrawETHWithPermit(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewWithdrawETHWithPermitRequest(s.gateway, s.pool, MaxAmount(), s.owner, deadline, sig))
	s.Require().NoError(err)
	hash, err := withdrawTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "withdrawETHWithPermit reverted")
	fields, err := gaspriceoracle.DecodeReceiptFields(receipt)
	s.Require().NoError(err)
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	if fields.L1Fee != nil {
		rf, err := s.gpo.ReceiptFee(s.ctx, gaspriceoracle.NewReceiptFeeRequest(s.oracle, receipt))
		s.Require().NoError(err)
		fee = rf.Total
	}
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{receipt}})
	s.mu.Unlock()

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	nonceAfter, err := s.a.Nonces(s.ctx, at, erc2612.NewNoncesRequest(s.aWrapped, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(1)).Cmp(nonceAfter), "permit not consumed: nonce %s -> %s", nonce, nonceAfter)
	left, err := s.a.BalanceOf(s.ctx, at, erc20.NewBalanceOfRequest(s.aWrapped, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(left.Sign(), "aToken left %s", left)
	withdraws, err := ExtractWithdraws(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdraws, 1)
	var beforeHex, afterHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("before", s.owner.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber-1), &beforeHex)))
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("after", s.owner.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &afterHex)))
	nativeBefore, err := encoding.Hex.DecodeBig(beforeHex)
	s.Require().NoError(err)
	nativeAfter, err := encoding.Hex.DecodeBig(afterHex)
	s.Require().NoError(err)
	gained := new(big.Int).Sub(nativeAfter, nativeBefore)
	s.Require().Zero(gained.Cmp(new(big.Int).Sub(withdraws[0].Amount, fee)), "native gained %s, withdrawn %s - fee %s", gained, withdraws[0].Amount, fee)
	s.Require().LessOrEqual(new(big.Int).Abs(new(big.Int).Sub(withdraws[0].Amount, user.CurrentATokenBalance)).Cmp(new(big.Int).Div(s.amount, big.NewInt(1_000))), 0, "withdrew %s of balance %s", withdraws[0].Amount, user.CurrentATokenBalance)

	s.T().Logf("Gateway %s Test13WithdrawETHWithPermitMax Result", s.gateway)
	s.T().Logf("\tpermit domain %q, nonce %s -> %s, deadline %s", name, nonce, nonceAfter, deadline)
	s.T().Logf("\tTx: %s (block %d, gas %d/%d, fee %s = execution + L1 %v + operator, L1 <nil> when not reported)", hash, receipt.BlockNumber, receipt.GasUsed, withdrawTx.Gas(), fee, fields.L1Fee)
	s.T().Logf("\twithdrew %s (balance read %s), aToken left %s, native %s -> %s", withdraws[0].Amount, user.CurrentATokenBalance, left, nativeBefore, nativeAfter)
}
