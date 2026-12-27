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
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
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

type poolTx struct {
	Step     string
	Hash     *types.Hash
	Receipts []*core.Receipt
}

type PoolSuite struct {
	suite.Suite

	RPCURL              string
	Write               bool
	Label               string
	PlanChainID         string
	CollateralAmount    string
	DebtAmount          string
	FundAmount          string
	PrivateKeyHex       string
	PoolHex             string
	FaucetHex           string
	GasPriceOracleHex   string
	WrappedNativeHex    string
	DebtAssetHex        string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64

	ctx    context.Context
	cancel context.CancelFunc

	client   rpc.Client
	actorKey core.Signer
	ownerKey core.Signer
	actor    *types.Address
	owner    *types.Address
	stranger *types.Address

	pool          *types.Address
	faucet        *types.Address
	wrapped       *types.Address
	debt          *types.Address
	wrappedAToken *types.Address
	debtVariable  *types.Address

	wrappedReserve *ReserveDataLegacy
	debtReserve    *ReserveDataLegacy

	collateralAmount *big.Int
	debtAmount       *big.Int
	debtUnit         *big.Int

	p      *Pool
	gpo    *gaspriceoracle.GasPriceOracleReader
	oracle *types.Address
	w      *weth.WETH
	erc    *erc20.ERC20
	scaled *abi.Function

	borrowBlock  uint64
	wrappedReady bool
	approved     bool
	supplied     bool
	reborrowed   bool

	permitDomain   *eip712.Domain
	permitSig      *types.Signature
	permitDeadline *big.Int
	debtSupplied   *big.Int
	debtCapped     bool
	revision       uint64

	mu *sync.Mutex

	txs           []poolTx
	fund          *big.Int
	startBlock    uint64
	startNative   *big.Int
	startWrapped  *big.Int
	startDebt     *big.Int
	wrappedSymbol string
	debtSymbol    string
	wrappedDec    uint8
	debtDec       uint8
}

func TestPoolSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	m := c.Addresses.Protocol.Aave.V3
	if m.Pool == "" || m.WrappedNative == "" || m.DebtAsset == "" {
		t.Skip("testenv: no Aave V3 market with a wrapped native and a debt asset configured for this network")
	}
	plans := map[string][4]string{
		"AaveV3Base": {"8453", "2000000000000000", "1000000", "4300000000000000"},
	}
	p, planned := plans[m.Market]

	suite.Run(t, &PoolSuite{
		RPCURL:              c.RPCURL,
		Write:               planned && c.ActorPrivateKeyHex != "",
		Label:               m.Market,
		PlanChainID:         p[0],
		CollateralAmount:    p[1],
		DebtAmount:          p[2],
		FundAmount:          p[3],
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		PoolHex:             m.Pool,
		FaucetHex:           m.Faucet,
		GasPriceOracleHex:   c.Addresses.Protocol.Optimism.GasPriceOracle,
		WrappedNativeHex:    m.WrappedNative,
		DebtAssetHex:        m.DebtAsset,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             30 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      max(c.Constant.ReceiptTimeout, 3*time.Minute),
		LimitBuffer:         130,
	})
}

func (s *PoolSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.p = NewPool(s.client)
	s.gpo = gaspriceoracle.NewGasPriceOracleReader(s.client)
	s.w = weth.New(s.client)
	s.erc = erc20.New(s.client)
	s.scaled = abi.NewFunction("scaledBalanceOf", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))

	s.mu = &sync.Mutex{}

	ownerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.ownerKey = ownerKey
	s.owner = core.PubkeyToAddress(ownerKey.PublicKey())

	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.stranger = core.PubkeyToAddress(strangerKey.PublicKey())

	s.pool, err = types.NewAddressFromHex(s.PoolHex)
	s.Require().NoError(err)
	s.wrapped, err = types.NewAddressFromHex(s.WrappedNativeHex)
	s.Require().NoError(err)
	s.debt, err = types.NewAddressFromHex(s.DebtAssetHex)
	s.Require().NoError(err)
	if s.GasPriceOracleHex != "" {
		s.oracle, err = types.NewAddressFromHex(s.GasPriceOracleHex)
		s.Require().NoError(err)
	}
	if s.FaucetHex != "" {
		s.faucet, err = types.NewAddressFromHex(s.FaucetHex)
		s.Require().NoError(err)
	}

	s.wrappedReserve, err = s.p.GetReserveData(s.ctx, nil, NewGetReserveDataRequest(s.pool, s.wrapped))
	s.Require().NoError(err)
	s.wrappedAToken = s.wrappedReserve.ATokenAddress
	s.debtReserve, err = s.p.GetReserveData(s.ctx, nil, NewGetReserveDataRequest(s.pool, s.debt))
	s.Require().NoError(err)
	s.debtVariable = s.debtReserve.VariableDebtTokenAddress

	wrappedDecimals, err := s.erc.Decimals(s.ctx, nil, erc20.NewDecimalsRequest(s.wrapped))
	s.Require().NoError(err)
	s.wrappedDec = wrappedDecimals
	s.collateralAmount = new(big.Int).Div(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(wrappedDecimals)), nil), big.NewInt(100))
	s.wrappedSymbol, err = s.erc.Symbol(s.ctx, nil, erc20.NewSymbolRequest(s.wrapped))
	s.Require().NoError(err)

	debtDecimals, err := s.erc.Decimals(s.ctx, nil, erc20.NewDecimalsRequest(s.debt))
	s.Require().NoError(err)
	s.debtDec = debtDecimals
	s.debtUnit = new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(debtDecimals)), nil)
	s.debtAmount = new(big.Int).Div(s.debtUnit, big.NewInt(1000))
	s.debtSymbol, err = s.erc.Symbol(s.ctx, nil, erc20.NewSymbolRequest(s.debt))
	s.Require().NoError(err)

	var head core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
	s.startBlock = head.Number
	rev, err := s.p.GetRevision(s.ctx, nil, NewGetRevisionRequest(s.pool))
	s.Require().NoError(err)

	s.T().Logf("==================== PoolSuite: %s ====================", s.Label)
	s.T().Logf("\tpool %s (revision %d), block %d", s.pool, rev, s.startBlock)
	s.T().Logf("\tcollateral %s %s (aToken %s), debt %s %s (variable debt %s)", s.wrappedSymbol, s.wrapped, s.wrappedAToken, s.debtSymbol, s.debt, s.debtVariable)
	if !s.Write {
		s.T().Logf("\tread-only: no write plan or no actor key for this market")
		return
	}
	planChain, err := strconv.ParseUint(s.PlanChainID, 10, 64)
	s.Require().NoError(err, "plan chain id %q", s.PlanChainID)
	if err := bind.CheckChainID(s.ctx, s.client, planChain); err != nil {
		s.T().Errorf("write plan for %s targets chain %d: %v; writes are skipped before any transfer", s.Label, planChain, err)
		s.Write = false
		return
	}

	actorKey, err := types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.actorKey = actorKey
	s.actor = core.PubkeyToAddress(actorKey.PublicKey())
	ownerKey, err = types.NewPrivateKeyFromBytes(core.Keccak256(fmt.Appendf(actorKey.Bytes(), "aavev3 pool owner %s %d", s.Label, s.startBlock)).Bytes())
	s.Require().NoError(err)
	s.ownerKey = ownerKey
	s.owner = core.PubkeyToAddress(ownerKey.PublicKey())

	collateral, ok := new(big.Int).SetString(s.CollateralAmount, 10)
	s.Require().True(ok, "collateral amount %q", s.CollateralAmount)
	s.collateralAmount = collateral
	debtAmount, ok := new(big.Int).SetString(s.DebtAmount, 10)
	s.Require().True(ok, "debt amount %q", s.DebtAmount)
	s.debtAmount = debtAmount
	fund, ok := new(big.Int).SetString(s.FundAmount, 10)
	s.Require().True(ok, "fund amount %q", s.FundAmount)
	s.fund = fund

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(s.startBlock))
	var nativeHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("native", s.actor.String(), encoding.Hex.EncodeUint64(s.startBlock), &nativeHex)))
	s.startNative, err = encoding.Hex.DecodeBig(nativeHex)
	s.Require().NoError(err)
	s.startWrapped, err = s.erc.BalanceOf(s.ctx, at, erc20.NewBalanceOfRequest(s.wrapped, s.actor))
	s.Require().NoError(err)
	s.startDebt, err = s.erc.BalanceOf(s.ctx, at, erc20.NewBalanceOfRequest(s.debt, s.actor))
	s.Require().NoError(err)
	nd := uint8(s.NativeDecimals)
	startNativeText, _ := ops.FormatUnits(s.startNative, nd)
	startWrappedText, _ := ops.FormatUnits(s.startWrapped, s.wrappedDec)
	startDebtText, _ := ops.FormatUnits(s.startDebt, s.debtDec)
	collateralText, _ := ops.FormatUnits(s.collateralAmount, s.wrappedDec)
	debtText, _ := ops.FormatUnits(s.debtAmount, s.debtDec)
	fundText, _ := ops.FormatUnits(s.fund, nd)
	s.T().Logf("\tactor %s: %s %s, %s %s, %s %s", s.actor, startNativeText, s.NativeSymbol, startWrappedText, s.wrappedSymbol, startDebtText, s.debtSymbol)
	s.T().Logf("\towner key is keccak256(actor key || \"aavev3 pool owner %s %d\"), recoverable if cleanup fails", s.Label, s.startBlock)
	s.T().Logf("\tplan: owner %s funded with %s %s, wraps 2 x %s %s, supplies %s %s as collateral, borrows %s %s variable", s.owner, fundText, s.NativeSymbol, collateralText, s.wrappedSymbol, collateralText, s.wrappedSymbol, debtText, s.debtSymbol)
	s.Require().True(s.startDebt.Cmp(new(big.Int).Div(s.debtUnit, big.NewInt(100))) > 0, "actor needs some %s to cover interest", s.debtSymbol)

	cfg := tx.NewDynamicFeeTxConfigurator(s.actor, s.owner, fund, nil)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.actorKey)
	if err != nil {
		s.T().Errorf("funding owner %s: %v; writes are skipped and teardown reconciles the owner", s.owner, err)
		s.Write = false
		return
	}
	s.T().Logf("\tfunding owner %s: tx %s sent", s.owner, hash)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	if err != nil || !receipt.Status {
		s.T().Errorf("funding owner %s with tx %s did not succeed (%v); writes are skipped and teardown reconciles the owner", s.owner, hash, err)
		s.Write = false
		return
	}
	s.txs = append(s.txs, poolTx{Step: "fund owner", Hash: hash, Receipts: []*core.Receipt{receipt}})

	s.T().Logf("PoolSuite owner %s funded with %s by actor %s (tx %s)", s.owner, fund, s.actor, hash)
	s.T().Logf("\tCollateral %s (aToken %s), debt %s (variable debt %s)", s.wrapped, s.wrappedAToken, s.debt, s.debtVariable)
}

func (s *PoolSuite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(context.Background(), s.Timeout)
	defer cancel()
	if s.cancel != nil {
		defer s.cancel()
	}
	if s.actor == nil {
		return
	}

	s.T().Logf("==================== Cleanup: %s ====================", s.Label)
	owed, supplied := new(big.Int), new(big.Int)
	read := s.Run("cleanup read owner position", func() {
		var nativeHex string
		s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("native", s.owner.String(), rpc.BlockTagLatest, &nativeHex)))
		var err error
		owed, err = s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.debtVariable, s.owner))
		s.Require().NoError(err)
		supplied, err = s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.wrappedAToken, s.owner))
		s.Require().NoError(err)
	})
	repaid := read && (owed.Sign() == 0 || s.Run("cleanup repay owner debt", func() {
		cash, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.debt, s.owner))
		s.Require().NoError(err)
		if cash.Cmp(owed) <= 0 {
			topUp := new(big.Int).Sub(new(big.Int).Add(owed, new(big.Int).Div(s.debtUnit, big.NewInt(100))), cash)
			transferTx, err := s.erc.Transfer(ctx, bind.NewTransactOptions(s.actorKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewTransferRequest(s.debt, s.owner, topUp))
			s.Require().NoError(err)
			hash, err := transferTx.Hash()
			s.Require().NoError(err)
			receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.txs = append(s.txs, poolTx{Step: "cleanup top up debt asset", Hash: hash, Receipts: []*core.Receipt{receipt}})
			s.T().Logf("\ttop up owner with %s of %s for open debt %s: %s (status %t)", topUp, s.debt, owed, hash, receipt.Status)
		}
		approveTx, err := s.erc.Approve(ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(s.debt, s.pool, MaxAmount()))
		s.Require().NoError(err)
		approveHash, err := approveTx.Hash()
		s.Require().NoError(err)
		approveReceipt, err := tx.WaitForReceipt(ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.txs = append(s.txs, poolTx{Step: "cleanup approve repay", Hash: approveHash, Receipts: []*core.Receipt{approveReceipt}})
		repayTx, err := s.p.Repay(ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewRepayRequest(s.pool, s.debt, MaxAmount(), InterestRateModeVariable, s.owner))
		s.Require().NoError(err)
		repayHash, err := repayTx.Hash()
		s.Require().NoError(err)
		repayReceipt, err := tx.WaitForReceipt(ctx, s.client, repayHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(repayReceipt.Status, "teardown repay reverted")
		s.txs = append(s.txs, poolTx{Step: "cleanup repay max", Hash: repayHash, Receipts: []*core.Receipt{repayReceipt}})
		s.T().Logf("\trepay max of open debt %s: %s", owed, repayHash)
	}))
	withdrawn := repaid && (supplied.Sign() == 0 || s.Run("cleanup withdraw owner collateral", func() {
		withdrawTx, err := s.p.Withdraw(ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewWithdrawRequest(s.pool, s.wrapped, MaxAmount(), s.owner))
		s.Require().NoError(err)
		withdrawHash, err := withdrawTx.Hash()
		s.Require().NoError(err)
		withdrawReceipt, err := tx.WaitForReceipt(ctx, s.client, withdrawHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(withdrawReceipt.Status, "teardown withdraw reverted")
		s.txs = append(s.txs, poolTx{Step: "cleanup withdraw max", Hash: withdrawHash, Receipts: []*core.Receipt{withdrawReceipt}})
		s.T().Logf("\twithdrew %s aToken: %s", supplied, withdrawHash)
	}))
	if !withdrawn {
		s.T().Errorf("owner %s may still hold debt %s or collateral %s; its key is keccak256(actor key || \"aavev3 pool owner %s %d\")", s.owner, owed, supplied, s.Label, s.startBlock)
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
	swept := repaid && s.Run("cleanup sweep owner debt asset", func() {
		cash, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.debt, s.owner))
		s.Require().NoError(err)
		if cash.Sign() > 0 {
			sweepTx, err := s.erc.Transfer(ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewTransferRequest(s.debt, s.actor, cash))
			s.Require().NoError(err)
			sweepHash, err := sweepTx.Hash()
			s.Require().NoError(err)
			sweepReceipt, err := tx.WaitForReceipt(ctx, s.client, sweepHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(sweepReceipt.Status, "teardown debt asset sweep reverted")
			s.txs = append(s.txs, poolTx{Step: "cleanup sweep debt asset", Hash: sweepHash, Receipts: []*core.Receipt{sweepReceipt}})
			s.T().Logf("\towner returned %s of %s to actor: %s", cash, s.debt, sweepHash)
		}
	})
	revoked := s.Run("cleanup revoke owner allowances", func() {
		for _, token := range []*types.Address{s.wrapped, s.debt} {
			allowance, err := s.erc.Allowance(ctx, nil, erc20.NewAllowanceRequest(token, s.owner, s.pool))
			s.Require().NoError(err)
			if allowance.Sign() == 0 {
				continue
			}
			revokeTx, err := s.erc.Approve(ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(token, s.pool, big.NewInt(0)))
			s.Require().NoError(err)
			revokeHash, err := revokeTx.Hash()
			s.Require().NoError(err)
			revokeReceipt, err := tx.WaitForReceipt(ctx, s.client, revokeHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(revokeReceipt.Status, "teardown owner revoke reverted")
			s.txs = append(s.txs, poolTx{Step: "cleanup revoke owner allowance", Hash: revokeHash, Receipts: []*core.Receipt{revokeReceipt}})
			s.T().Logf("	owner revoked %s allowance %s to the pool: %s", token, allowance, revokeHash)
		}
	})
	if withdrawn && unwrapped && swept && revoked {
		s.Run("cleanup return owner native", func() {
			var balanceHex string
			s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("balance", s.owner.String(), rpc.BlockTagLatest, &balanceHex)))
			balance, err := encoding.Hex.DecodeBig(balanceHex)
			s.Require().NoError(err)
			probe, err := tx.NewDynamicFeeTxBuilder().Build(ctx, tx.NewDynamicFeeTxConfigurator(s.owner, s.actor, big.NewInt(1), nil), s.client)
			s.Require().NoError(err)
			probeFees, ok := probe.(*core.DynamicFeeTx)
			s.Require().True(ok)
			reserve := new(big.Int).Mul(probe.MaxFee(), big.NewInt(2))
			back := new(big.Int).Sub(balance, reserve)
			if back.Sign() > 0 {
				hash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), tx.NewDynamicFeeTxConfigurator(s.owner, s.actor, back, nil).WithGasLimit(probe.Gas()).WithGasFeeCap(probeFees.GasFeeCap).WithGasTipCap(probeFees.GasTipCap), s.ownerKey)
				s.Require().NoError(err)
				receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
				s.Require().NoError(err)
				s.Require().True(receipt.Status, "teardown return transfer reverted")
				s.txs = append(s.txs, poolTx{Step: "cleanup return native", Hash: hash, Receipts: []*core.Receipt{receipt}})
				s.T().Logf("\towner returned %s of %s %s to actor (kept %s for the return fee): %s", back, balance, s.NativeSymbol, reserve, hash)
			}
		})
	} else {
		s.T().Logf("\towner %s keeps its native balance as gas for a retry", s.owner)
	}
	s.Run("cleanup actor unwrap", func() {
		extra, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.wrapped, s.actor))
		s.Require().NoError(err)
		extra.Sub(extra, s.startWrapped)
		if extra.Sign() > 0 {
			unwrapTx, err := s.w.Withdraw(ctx, bind.NewTransactOptions(s.actorKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), weth.NewWithdrawRequest(s.wrapped, extra))
			s.Require().NoError(err)
			unwrapHash, err := unwrapTx.Hash()
			s.Require().NoError(err)
			unwrapReceipt, err := tx.WaitForReceipt(ctx, s.client, unwrapHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(unwrapReceipt.Status, "teardown actor unwrap reverted")
			s.txs = append(s.txs, poolTx{Step: "cleanup actor unwrap", Hash: unwrapHash, Receipts: []*core.Receipt{unwrapReceipt}})
			s.T().Logf("\tactor unwrapped %s %s received from the owner's withdrawal: %s", extra, s.wrappedSymbol, unwrapHash)
		}
	})
	s.Run("cleanup actor allowance reset", func() {
		allowance, err := s.erc.Allowance(ctx, nil, erc20.NewAllowanceRequest(s.wrapped, s.actor, s.pool))
		s.Require().NoError(err)
		if allowance.Sign() > 0 {
			resetTx, err := s.erc.Approve(ctx, bind.NewTransactOptions(s.actorKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(s.wrapped, s.pool, big.NewInt(0)))
			s.Require().NoError(err)
			resetHash, err := resetTx.Hash()
			s.Require().NoError(err)
			resetReceipt, err := tx.WaitForReceipt(ctx, s.client, resetHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(resetReceipt.Status, "teardown allowance reset reverted")
			s.txs = append(s.txs, poolTx{Step: "cleanup reset actor allowance", Hash: resetHash, Receipts: []*core.Receipt{resetReceipt}})
			s.T().Logf("	actor reset %s allowance %s to the pool: %s", s.wrappedSymbol, allowance, resetHash)
		}
	})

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
	s.T().Logf("\ttotal gas %d (owner and actor): execution %s, L1 data %s (%d of %d rows reported), operator %s (%d of %d rows reported), known total %s %s", gasTotal, execTotalText, l1TotalText, l1Rows, len(s.txs), opTotalText, opRows, len(s.txs), feeTotalText, s.NativeSymbol)

	var endHex string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("end", s.actor.String(), rpc.BlockTagLatest, &endHex)))
	endNative, err := encoding.Hex.DecodeBig(endHex)
	s.Require().NoError(err)
	endWrapped, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.wrapped, s.actor))
	s.Require().NoError(err)
	endDebt, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.debt, s.actor))
	s.Require().NoError(err)
	nativeDelta := new(big.Int).Sub(endNative, s.startNative)
	startNativeText, _ := ops.FormatUnits(s.startNative, nd)
	endNativeText, _ := ops.FormatUnits(endNative, nd)
	nativeDeltaText, _ := ops.FormatUnits(nativeDelta, nd)
	startWrappedText, _ := ops.FormatUnits(s.startWrapped, s.wrappedDec)
	endWrappedText, _ := ops.FormatUnits(endWrapped, s.wrappedDec)
	wrappedDeltaText, _ := ops.FormatUnits(new(big.Int).Sub(endWrapped, s.startWrapped), s.wrappedDec)
	startDebtText, _ := ops.FormatUnits(s.startDebt, s.debtDec)
	endDebtText, _ := ops.FormatUnits(endDebt, s.debtDec)
	debtDeltaText, _ := ops.FormatUnits(new(big.Int).Sub(endDebt, s.startDebt), s.debtDec)
	s.T().Logf("Actor balances  %-10s %-26s %-26s %s", "", "start", "end", "change")
	s.T().Logf("\t%-10s %-26s %-26s %s", s.NativeSymbol, startNativeText, endNativeText, nativeDeltaText)
	s.T().Logf("\t%-10s %-26s %-26s %s", s.wrappedSymbol, startWrappedText, endWrappedText, wrappedDeltaText)
	s.T().Logf("\t%-10s %-26s %-26s %s", s.debtSymbol, startDebtText, endDebtText, debtDeltaText)

	owedEnd, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.debtVariable, s.owner))
	s.Require().NoError(err)
	suppliedEnd, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.wrappedAToken, s.owner))
	s.Require().NoError(err)
	actorSupplied, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.wrappedAToken, s.actor))
	s.Require().NoError(err)
	actorAllowance, err := s.erc.Allowance(ctx, nil, erc20.NewAllowanceRequest(s.wrapped, s.actor, s.pool))
	s.Require().NoError(err)
	ownerWrappedAllowance, err := s.erc.Allowance(ctx, nil, erc20.NewAllowanceRequest(s.wrapped, s.owner, s.pool))
	s.Require().NoError(err)
	ownerDebtAllowance, err := s.erc.Allowance(ctx, nil, erc20.NewAllowanceRequest(s.debt, s.owner, s.pool))
	s.Require().NoError(err)
	other := new(big.Int).Add(nativeDelta, feeTotal)
	otherText, _ := ops.FormatUnits(other, nd)
	s.T().Logf("Flow")
	s.T().Logf("\towner position after cleanup: debt %s, aToken %s, %s and %s allowance to the pool %s and %s; actor aToken %s, actor %s allowance to the pool %s", owedEnd, suppliedEnd, s.wrappedSymbol, s.debtSymbol, ownerWrappedAllowance, ownerDebtAllowance, actorSupplied, s.wrappedSymbol, actorAllowance)
	s.T().Logf("\tnative change %s = -known fees %s (execution + reported L1 + reported operator) + other %s (%s kept on the owner for the return transfer, and fees the receipts do not report)", nativeDeltaText, feeTotalText, otherText, s.NativeSymbol)
	s.Require().Zero(owedEnd.Sign(), "owner still owes %s", owedEnd)
	s.Require().Zero(suppliedEnd.Sign(), "owner still supplies %s", suppliedEnd)
	s.Require().Zero(actorSupplied.Sign(), "actor supplies %s", actorSupplied)
	s.Require().Zero(actorAllowance.Sign(), "actor allowance %s", actorAllowance)
	s.Require().Zero(ownerWrappedAllowance.Sign(), "owner %s allowance %s", s.wrappedSymbol, ownerWrappedAllowance)
	s.Require().Zero(ownerDebtAllowance.Sign(), "owner %s allowance %s", s.debtSymbol, ownerDebtAllowance)
	s.Require().Zero(endWrapped.Cmp(s.startWrapped), "actor wrapped %s, started with %s", endWrapped, s.startWrapped)
}

func (s *PoolSuite) Test01ReservesListHoldsTestAssets() {
	list, err := s.p.GetReservesList(s.ctx, nil, NewGetReservesListRequest(s.pool))
	s.Require().NoError(err)
	s.Require().NotEmpty(list)

	seen := map[string]int{}
	var wrappedFound, debtFound bool
	for i := range list {
		s.Require().NotNil(list[i])
		s.Require().False(list[i].Equal(types.ZeroAddress()), "reserves[%d] is the zero address", i)
		seen[list[i].String()]++
		s.Require().Equal(1, seen[list[i].String()], "reserves[%d] %s listed twice", i, list[i])
		wrappedFound = wrappedFound || list[i].Equal(s.wrapped)
		debtFound = debtFound || list[i].Equal(s.debt)
	}
	s.Require().True(wrappedFound, "wrapped native %s not listed", s.wrapped)
	s.Require().True(debtFound, "debt asset %s not listed", s.debt)

	s.T().Logf("Pool %s Test01ReservesListHoldsTestAssets Result", s.pool)
	s.T().Logf("\t%d reserves, wrapped native %s and debt asset %s both listed", len(list), s.wrapped, s.debt)
	for i := range list {
		d, err := s.p.GetReserveData(s.ctx, nil, NewGetReserveDataRequest(s.pool, list[i].Copy()))
		s.Require().NoError(err)
		s.T().Logf("\treserves[%d]: %s id %d aToken %s variableDebt %s", i, list[i], d.ID, d.ATokenAddress, d.VariableDebtTokenAddress)
	}
}

func (s *PoolSuite) Test02ReserveIDsRoundTrip() {
	list, err := s.p.GetReservesList(s.ctx, nil, NewGetReservesListRequest(s.pool))
	s.Require().NoError(err)

	s.T().Logf("Pool %s Test02ReserveIDsRoundTrip Result", s.pool)
	for i := range list {
		d, err := s.p.GetReserveData(s.ctx, nil, NewGetReserveDataRequest(s.pool, list[i].Copy()))
		s.Require().NoError(err)
		back, err := s.p.GetReserveAddressByID(s.ctx, nil, NewGetReserveAddressByIDRequest(s.pool, d.ID))
		s.Require().NoError(err)
		s.Require().True(back.Equal(&list[i]), "id %d maps to %s, want %s", d.ID, back, list[i])
		s.T().Logf("\t%s -> id %d -> %s", list[i], d.ID, back)
	}
}

func (s *PoolSuite) Test03ReserveDataIsLive() {
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	var head core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))

	s.T().Logf("Pool %s Test03ReserveDataIsLive Result", s.pool)
	for _, asset := range []*types.Address{s.wrapped, s.debt} {
		d, err := s.p.GetReserveData(s.ctx, nil, NewGetReserveDataRequest(s.pool, asset))
		s.Require().NoError(err)
		cfg := d.Configuration
		ltv := new(big.Int).And(cfg, big.NewInt(0xffff))
		threshold := new(big.Int).And(new(big.Int).Rsh(cfg, 16), big.NewInt(0xffff))
		bonus := new(big.Int).And(new(big.Int).Rsh(cfg, 32), big.NewInt(0xffff))
		decimals := new(big.Int).And(new(big.Int).Rsh(cfg, 48), big.NewInt(0xff))

		s.Require().Equal(uint(1), cfg.Bit(56), "%s inactive", asset)
		s.Require().Equal(uint(0), cfg.Bit(57), "%s frozen", asset)
		s.Require().Equal(uint(0), cfg.Bit(60), "%s paused", asset)
		s.Require().GreaterOrEqual(d.LiquidityIndex.Cmp(ray), 0)
		s.Require().GreaterOrEqual(d.VariableBorrowIndex.Cmp(ray), 0)
		s.Require().NotZero(d.LastUpdateTimestamp)
		s.Require().LessOrEqual(d.LastUpdateTimestamp, head.Timestamp)
		s.Require().False(d.ATokenAddress.Equal(types.ZeroAddress()))
		s.Require().False(d.VariableDebtTokenAddress.Equal(types.ZeroAddress()))
		s.Require().False(d.InterestRateStrategyAddress.Equal(types.ZeroAddress()))

		uDecimals, err := s.erc.Decimals(s.ctx, nil, erc20.NewDecimalsRequest(asset))
		s.Require().NoError(err)
		aDecimals, err := s.erc.Decimals(s.ctx, nil, erc20.NewDecimalsRequest(d.ATokenAddress))
		s.Require().NoError(err)
		vDecimals, err := s.erc.Decimals(s.ctx, nil, erc20.NewDecimalsRequest(d.VariableDebtTokenAddress))
		s.Require().NoError(err)
		s.Require().Equal(uint64(uDecimals), decimals.Uint64())
		s.Require().Equal(uDecimals, aDecimals)
		s.Require().Equal(uDecimals, vDecimals)

		s.T().Logf("\t%s id %d: ltv %s threshold %s bonus %s decimals %s borrowing %d", asset, d.ID, ltv, threshold, bonus, decimals, cfg.Bit(58))
		s.T().Logf("\t\tliquidityIndex %s liquidityRate %s", d.LiquidityIndex, d.CurrentLiquidityRate)
		s.T().Logf("\t\tvariableBorrowIndex %s variableBorrowRate %s stableBorrowRate %s", d.VariableBorrowIndex, d.CurrentVariableBorrowRate, d.CurrentStableBorrowRate)
		s.T().Logf("\t\tupdated %d (head %d), treasury %s unbacked %s isolationDebt %s", d.LastUpdateTimestamp, head.Timestamp, d.AccruedToTreasury, d.Unbacked, d.IsolationModeTotalDebt)
		s.T().Logf("\t\taToken %s stableDebt %s variableDebt %s strategy %s", d.ATokenAddress, d.StableDebtTokenAddress, d.VariableDebtTokenAddress, d.InterestRateStrategyAddress)
	}
	s.Require().Positive(new(big.Int).And(s.wrappedReserve.Configuration, big.NewInt(0xffff)).Sign(), "collateral reserve has LTV 0")
	s.Require().Equal(uint(1), s.debtReserve.Configuration.Bit(58), "debt reserve has borrowing disabled")
}

func (s *PoolSuite) Test04UnknownReserveReadsAreEmpty() {
	missing, err := s.p.GetReserveAddressByID(s.ctx, nil, NewGetReserveAddressByIDRequest(s.pool, 65535))
	s.Require().NoError(err)
	s.Require().True(missing.Equal(types.ZeroAddress()))

	d, err := s.p.GetReserveData(s.ctx, nil, NewGetReserveDataRequest(s.pool, s.stranger))
	s.Require().NoError(err)
	s.Require().Zero(d.Configuration.Sign())
	s.Require().Zero(d.LiquidityIndex.Sign())
	s.Require().Zero(d.VariableBorrowIndex.Sign())
	s.Require().Zero(d.LastUpdateTimestamp)
	s.Require().Zero(d.ID)
	s.Require().True(d.ATokenAddress.Equal(types.ZeroAddress()))
	s.Require().True(d.VariableDebtTokenAddress.Equal(types.ZeroAddress()))
	s.Require().True(d.InterestRateStrategyAddress.Equal(types.ZeroAddress()) || d.InterestRateStrategyAddress.Equal(s.wrappedReserve.InterestRateStrategyAddress), "strategy %s", d.InterestRateStrategyAddress)

	s.T().Logf("Pool %s Test04UnknownReserveReadsAreEmpty Result", s.pool)
	s.T().Logf("\tgetReserveAddressById(65535) -> %s", missing)
	s.T().Logf("\tgetReserveData(%s) -> id %d, aToken %s, configuration %s, strategy %s", s.stranger, d.ID, d.ATokenAddress, d.Configuration, d.InterestRateStrategyAddress)
}

func (s *PoolSuite) Test05FreshAccountDataIsEmpty() {
	d, err := s.p.GetUserAccountData(s.ctx, nil, NewGetUserAccountDataRequest(s.pool, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(d.TotalCollateralBase.Sign())
	s.Require().Zero(d.TotalDebtBase.Sign())
	s.Require().Zero(d.AvailableBorrowsBase.Sign())
	s.Require().Zero(d.CurrentLiquidationThreshold.Sign())
	s.Require().Zero(d.LTV.Sign())
	s.Require().Zero(d.HealthFactor.Cmp(MaxAmount()))

	s.T().Logf("Pool %s Test05FreshAccountDataIsEmpty Result", s.pool)
	s.T().Logf("\t%s: collateral %s debt %s available %s threshold %s ltv %s hf %s", s.owner, d.TotalCollateralBase, d.TotalDebtBase, d.AvailableBorrowsBase, d.CurrentLiquidationThreshold, d.LTV, d.HealthFactor)
}

func (s *PoolSuite) Test06SupplyZeroRejectedLocallyAndOnChain() {
	signed, err := s.p.Supply(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSupplyRequest(s.pool, s.wrapped, big.NewInt(0), s.owner, 0))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, ErrInvalidAmount)
	s.Require().ErrorIs(err, bind.ErrInvalidRequest)
	s.Require().EqualError(err, "aavev3: supply: invalid request: invalid amount: amount is zero")
	localErr := err

	calldata, err := EncodeSupply(s.wrapped, big.NewInt(0), s.owner, 0)
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.owner), s.pool, calldata)
	var rpcErr *rpc.ResponseError
	s.Require().ErrorAs(err, &rpcErr)
	s.Require().True(rpcErr.Reverted(), err.Error())
	chainErr := MapRevertError(err)
	s.Require().ErrorIs(chainErr, ErrInvalidAmount)

	s.T().Logf("Pool %s Test06SupplyZeroRejectedLocallyAndOnChain Result", s.pool)
	s.T().Logf("\tsupply 0 through the SDK: %v", localErr)
	s.T().Logf("\traw eth_call supply 0 from %s: %v", s.owner, chainErr)
	s.T().Logf("\trevert data %s", rpcErr.Data)
}

func (s *PoolSuite) Test07SupplyUnlistedAssetReverts() {
	signed, err := s.p.Supply(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSupplyRequest(s.pool, s.stranger, big.NewInt(1_000_000), s.owner, 0))
	s.Require().Nil(signed)
	s.Require().ErrorContains(err, "aavev3: supply: ")
	var rpcErr *rpc.ResponseError
	s.Require().ErrorAs(err, &rpcErr)
	s.Require().True(rpcErr.Reverted(), err.Error())

	s.T().Logf("Pool %s Test07SupplyUnlistedAssetReverts Result", s.pool)
	s.T().Logf("\tsupply(%s): %v", s.stranger, err)
}

func (s *PoolSuite) Test08WithdrawWithoutBalanceMapsNotEnoughBalance() {
	opts := bind.NewCallOptions().WithFrom(s.owner)
	one, err := s.p.CallWithdraw(s.ctx, opts, NewWithdrawRequest(s.pool, s.wrapped, big.NewInt(1), s.owner))
	s.Require().Nil(one)
	s.Require().ErrorIs(err, ErrNotEnoughAvailableUserBalance)
	oneErr := err

	all, err := s.p.CallWithdraw(s.ctx, opts, NewWithdrawRequest(s.pool, s.wrapped, MaxAmount(), s.owner))
	s.Require().Nil(all)
	s.Require().ErrorIs(err, ErrInvalidAmount)
	maxErr := err

	zero, err := s.p.CallWithdraw(s.ctx, opts, NewWithdrawRequest(s.pool, s.wrapped, big.NewInt(0), s.owner))
	s.Require().Nil(zero)
	s.Require().ErrorIs(err, ErrInvalidAmount)
	s.Require().ErrorIs(err, bind.ErrInvalidRequest)
	zeroErr := err

	signed, err := s.p.Withdraw(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewWithdrawRequest(s.pool, s.wrapped, big.NewInt(1), s.owner))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, ErrNotEnoughAvailableUserBalance)

	s.T().Logf("Pool %s Test08WithdrawWithoutBalanceMapsNotEnoughBalance Result", s.pool)
	s.T().Logf("\tcallWithdraw 1: %v", oneErr)
	s.T().Logf("\tcallWithdraw max: %v", maxErr)
	s.T().Logf("\tcallWithdraw 0: %v", zeroErr)
	s.T().Logf("\twithdraw 1: %v", err)
}

func (s *PoolSuite) Test09RepayWithoutDebtMapsNoDebt() {
	opts := bind.NewCallOptions().WithFrom(s.owner)
	variable, err := s.p.CallRepay(s.ctx, opts, NewRepayRequest(s.pool, s.debt, big.NewInt(1), InterestRateModeVariable, s.owner))
	s.Require().Nil(variable)
	s.Require().ErrorIs(err, ErrNoDebtOfSelectedType)
	variableErr := err

	all, err := s.p.CallRepay(s.ctx, opts, NewRepayRequest(s.pool, s.debt, MaxAmount(), InterestRateModeVariable, s.owner))
	s.Require().Nil(all)
	s.Require().ErrorIs(err, ErrNoDebtOfSelectedType)

	zero, err := s.p.CallRepay(s.ctx, opts, NewRepayRequest(s.pool, s.debt, big.NewInt(0), InterestRateModeVariable, s.owner))
	s.Require().Nil(zero)
	s.Require().ErrorIs(err, ErrInvalidAmount)
	s.Require().ErrorIs(err, bind.ErrInvalidRequest)
	zeroErr := err

	none, err := s.p.CallRepay(s.ctx, opts, NewRepayRequest(s.pool, s.debt, big.NewInt(1), InterestRateModeNone, s.owner))
	s.Require().Nil(none)
	s.Require().ErrorIs(err, ErrInvalidInterestRateModeSelected)
	s.Require().ErrorIs(err, bind.ErrInvalidRequest)

	s.T().Logf("Pool %s Test09RepayWithoutDebtMapsNoDebt Result", s.pool)
	s.T().Logf("\tvariable 1: %v", variableErr)
	s.T().Logf("\tvariable 0: %v", zeroErr)
	s.T().Logf("\tmode none: %v", err)
}

func (s *PoolSuite) Test10BorrowWithoutCollateralReverts() {
	variable, err := s.p.Borrow(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewBorrowRequest(s.pool, s.debt, s.debtAmount, InterestRateModeVariable, 0, s.owner))
	s.Require().Nil(variable)
	s.Require().ErrorContains(err, "aavev3: borrow: ")
	s.Require().True(errors.Is(err, ErrCollateralBalanceIsZero) || errors.Is(err, ErrLtvValidationFailed), err.Error())
	variableErr := err

	zero, err := s.p.Borrow(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewBorrowRequest(s.pool, s.debt, big.NewInt(0), InterestRateModeVariable, 0, s.owner))
	s.Require().Nil(zero)
	s.Require().ErrorIs(err, ErrInvalidAmount)
	s.Require().ErrorIs(err, bind.ErrInvalidRequest)
	zeroErr := err

	none, err := s.p.Borrow(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewBorrowRequest(s.pool, s.debt, s.debtAmount, InterestRateModeNone, 0, s.owner))
	s.Require().Nil(none)
	s.Require().ErrorIs(err, ErrInvalidInterestRateModeSelected)
	s.Require().ErrorIs(err, bind.ErrInvalidRequest)

	s.T().Logf("Pool %s Test10BorrowWithoutCollateralReverts Result", s.pool)
	s.T().Logf("\tvariable %s: %v", s.debtAmount, variableErr)
	s.T().Logf("\tvariable 0: %v", zeroErr)
	s.T().Logf("\tmode none: %v", err)
}

func (s *PoolSuite) Test11StableModeAndPreviewGuardsRejectedLocally() {
	var nonce string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetTransactionCount("nonce", s.owner.String(), rpc.BlockTagPending, &nonce)))

	signed, err := s.p.Borrow(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewBorrowRequest(s.pool, s.debt, s.debtAmount, InterestRateModeStable, 0, s.owner))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, bind.ErrInvalidRequest)
	s.Require().ErrorIs(err, ErrInvalidInterestRateModeSelected)
	borrowErr := err

	calldata, err := EncodeBorrow(s.debt, s.debtAmount, InterestRateModeStable, 0, s.owner)
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.owner), s.pool, calldata)
	s.Require().Error(err)
	var rpcErr *rpc.ResponseError
	s.Require().ErrorAs(err, &rpcErr)
	s.Require().True(rpcErr.Reverted(), err.Error())
	chainErr := MapRevertError(err)
	s.Require().NotErrorIs(chainErr, ErrUnknown)

	repaid, err := s.p.CallRepay(s.ctx, bind.NewCallOptions().WithFrom(s.owner), NewRepayRequest(s.pool, s.debt, big.NewInt(1), InterestRateModeStable, s.owner))
	s.Require().Nil(repaid)
	s.Require().ErrorIs(err, ErrInvalidInterestRateModeSelected)
	repayErr := err

	withdrawn, err := s.p.CallWithdraw(s.ctx, nil, NewWithdrawRequest(s.pool, s.wrapped, MaxAmount(), s.owner))
	s.Require().Nil(withdrawn)
	s.Require().ErrorIs(err, bind.ErrInvalidRequest)
	noFromErr := err

	withdrawn, err = s.p.CallWithdraw(s.ctx, bind.NewCallOptions().WithFrom(s.owner).WithValue(big.NewInt(1)), NewWithdrawRequest(s.pool, s.wrapped, MaxAmount(), s.owner))
	s.Require().Nil(withdrawn)
	s.Require().ErrorIs(err, bind.ErrInvalidRequest)
	valueErr := err

	repaid, err = s.p.CallRepay(s.ctx, bind.NewCallOptions().WithFrom(s.stranger), NewRepayRequest(s.pool, s.debt, MaxAmount(), InterestRateModeVariable, s.owner))
	s.Require().Nil(repaid)
	s.Require().ErrorIs(err, ErrNoExplicitAmountToRepayOnBehalf)
	onBehalfErr := err

	signed, err = s.p.Supply(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(1)), NewSupplyRequest(s.pool, s.wrapped, big.NewInt(1), s.owner, 0))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, bind.ErrInvalidRequest)
	supplyErr := err

	var after string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetTransactionCount("nonce", s.owner.String(), rpc.BlockTagPending, &after)))
	s.Require().Equal(nonce, after)

	s.T().Logf("Pool %s Test11StableModeAndPreviewGuardsRejectedLocally Result", s.pool)
	s.T().Logf("\tborrow stable: %v", borrowErr)
	s.T().Logf("\traw eth_call borrow stable from %s: %v", s.owner, chainErr)
	s.T().Logf("\tcallRepay stable: %v", repayErr)
	s.T().Logf("\tcallWithdraw without From: %v", noFromErr)
	s.T().Logf("\tcallWithdraw with value 1: %v", valueErr)
	s.T().Logf("\tcallRepay max by %s for %s: %v", s.stranger, s.owner, onBehalfErr)
	s.T().Logf("\tsupply with value 1: %v", supplyErr)
	s.T().Logf("\tpending nonce %s before and after", nonce)
}

func (s *PoolSuite) Test12WrapCollateral() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	amount := new(big.Int).Mul(s.collateralAmount, big.NewInt(2))
	depositTx, err := s.w.Deposit(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), weth.NewDepositRequest(s.wrapped, amount))
	s.Require().NoError(err)
	hash, err := depositTx.Hash()
	s.Require().NoError(err)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "deposit reverted")
	s.wrappedReady = true
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{receipt}})
	s.mu.Unlock()

	deposits, err := weth.ExtractDeposits(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().True(deposits[0].Contract.Equal(s.wrapped))
	s.Require().True(deposits[0].Dst.Equal(s.owner))
	s.Require().Zero(amount.Cmp(deposits[0].Wad))

	balance, err := s.erc.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewBalanceOfRequest(s.wrapped, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(amount.Cmp(balance))

	s.T().Logf("Pool %s Test12WrapCollateral Result", s.pool)
	s.T().Logf("\tTx: %s (block %d, gas %d/%d, price %s, fee %s)", hash, receipt.BlockNumber, receipt.GasUsed, depositTx.Gas(), receipt.EffectiveGasPrice, fee)
	s.T().Logf("\tDeposit(dst %s, wad %s) on %s, balance now %s", deposits[0].Dst, deposits[0].Wad, deposits[0].Contract, balance)
}

func (s *PoolSuite) Test13SupplyWithoutAllowanceReverts() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if !s.wrappedReady {
		s.T().Skip("Test12 did not wrap collateral, so the allowance check has no balance to move")
	}
	signed, err := s.p.Supply(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSupplyRequest(s.pool, s.wrapped, s.collateralAmount, s.owner, 0))
	s.Require().Nil(signed)
	s.Require().ErrorContains(err, "aavev3: supply: ")
	var rpcErr *rpc.ResponseError
	s.Require().ErrorAs(err, &rpcErr)
	s.Require().True(rpcErr.Reverted(), err.Error())

	allowance, err := s.erc.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.wrapped, s.owner, s.pool))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Sign())

	s.T().Logf("Pool %s Test13SupplyWithoutAllowanceReverts Result", s.pool)
	s.T().Logf("\tallowance %s, supply %s: %v", allowance, s.collateralAmount, rpcErr)
}

func (s *PoolSuite) Test14ApproveCollateral() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	approveTx, err := s.erc.Approve(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(s.wrapped, s.pool, MaxAmount()))
	s.Require().NoError(err)
	hash, err := approveTx.Hash()
	s.Require().NoError(err)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approve reverted")
	s.approved = true
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{receipt}})
	s.mu.Unlock()

	approvals, err := erc20.ExtractApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(approvals, 1)
	s.Require().True(approvals[0].Owner.Equal(s.owner))
	s.Require().True(approvals[0].Spender.Equal(s.pool))
	s.Require().Zero(MaxAmount().Cmp(approvals[0].Value))

	allowance, err := s.erc.Allowance(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewAllowanceRequest(s.wrapped, s.owner, s.pool))
	s.Require().NoError(err)
	s.Require().Zero(MaxAmount().Cmp(allowance))

	s.T().Logf("Pool %s Test14ApproveCollateral Result", s.pool)
	s.T().Logf("\tTx: %s (block %d, gas %d/%d, fee %s)", hash, receipt.BlockNumber, receipt.GasUsed, approveTx.Gas(), fee)
	s.T().Logf("\tApproval(owner %s, spender %s, value %s)", approvals[0].Owner, approvals[0].Spender, approvals[0].Value)
}

func (s *PoolSuite) Test15SupplyEnablesCollateral() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if !s.wrappedReady || !s.approved {
		s.T().Skip("Test12 or Test14 did not run, so there is no wrapped collateral approved to the pool")
	}
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	supplyTx, err := s.p.Supply(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewSupplyRequest(s.pool, s.wrapped, s.collateralAmount, s.owner, 0))
	s.Require().NoError(err)
	hash, err := supplyTx.Hash()
	s.Require().NoError(err)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "supply reverted")
	s.supplied = true
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{receipt}})
	s.mu.Unlock()

	supplies, err := ExtractSupplies(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(supplies, 1)
	s.Require().True(supplies[0].Contract.Equal(s.pool))
	s.Require().True(supplies[0].Reserve.Equal(s.wrapped))
	s.Require().True(supplies[0].User.Equal(s.owner))
	s.Require().True(supplies[0].OnBehalfOf.Equal(s.owner))
	s.Require().Zero(s.collateralAmount.Cmp(supplies[0].Amount))
	s.Require().Zero(supplies[0].ReferralCode)

	enabled, err := ExtractReserveUsedAsCollateralEnabled(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(enabled, 1)
	s.Require().True(enabled[0].Contract.Equal(s.pool))
	s.Require().True(enabled[0].Reserve.Equal(s.wrapped))
	s.Require().True(enabled[0].User.Equal(s.owner))
	others, err := ExtractBorrows(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(others)

	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	var pulled, minted *erc20.TransferEvent
	for i := range transfers {
		if transfers[i].Contract.Equal(s.wrapped) {
			pulled = &transfers[i]
		}
		if transfers[i].Contract.Equal(s.wrappedAToken) {
			minted = &transfers[i]
		}
	}
	s.Require().NotNil(pulled, "no underlying Transfer")
	s.Require().True(pulled.From.Equal(s.owner))
	s.Require().True(pulled.To.Equal(s.wrappedAToken))
	s.Require().Zero(s.collateralAmount.Cmp(pulled.Value))
	s.Require().NotNil(minted, "no aToken mint Transfer")
	s.Require().True(minted.From.Equal(types.ZeroAddress()))
	s.Require().True(minted.To.Equal(s.owner))
	s.Require().LessOrEqual(minted.Value.Cmp(s.collateralAmount), 0, "aToken minted %s for %s", minted.Value, s.collateralAmount)

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	reserve, err := s.p.GetReserveData(s.ctx, at, NewGetReserveDataRequest(s.pool, s.wrapped))
	s.Require().NoError(err)
	var block core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", encoding.Hex.EncodeUint64(receipt.BlockNumber), false, &block)))
	s.Require().Equal(block.Timestamp, reserve.LastUpdateTimestamp)

	scaledData, err := s.scaled.EncodeCall(s.owner)
	s.Require().NoError(err)
	scaledOut, err := bind.Call(s.ctx, s.client, at, s.wrappedAToken, scaledData)
	s.Require().NoError(err)
	scaled, err := s.scaled.DecodeSingleReturn[*big.Int](scaledOut)
	s.Require().NoError(err)
	floor, rem := new(big.Int).DivMod(new(big.Int).Mul(s.collateralAmount, ray), reserve.LiquidityIndex, new(big.Int))
	ceil := new(big.Int).Set(floor)
	if rem.Sign() > 0 {
		ceil.Add(ceil, big.NewInt(1))
	}
	s.Require().True(scaled.Cmp(floor) == 0 || scaled.Cmp(ceil) == 0, "scaled %s, want %s or %s", scaled, floor, ceil)

	low, lowRem := new(big.Int).DivMod(new(big.Int).Mul(scaled, reserve.LiquidityIndex), ray, new(big.Int))
	high := new(big.Int).Set(low)
	if lowRem.Sign() > 0 {
		high.Add(high, big.NewInt(1))
	}
	s.Require().True(minted.Value.Cmp(s.collateralAmount) == 0 || (minted.Value.Cmp(low) >= 0 && minted.Value.Cmp(high) <= 0), "aToken minted %s, want %s or scaled %s x index %s..%s", minted.Value, s.collateralAmount, scaled, low, high)
	aBalance, err := s.erc.BalanceOf(s.ctx, at, erc20.NewBalanceOfRequest(s.wrappedAToken, s.owner))
	s.Require().NoError(err)
	s.Require().True(aBalance.Cmp(low) >= 0 && aBalance.Cmp(high) <= 0, "aToken %s, scaled %s x index gives %s..%s", aBalance, scaled, low, high)
	uBalance, err := s.erc.BalanceOf(s.ctx, at, erc20.NewBalanceOfRequest(s.wrapped, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(s.collateralAmount.Cmp(uBalance))

	s.T().Logf("Pool %s Test15SupplyEnablesCollateral Result", s.pool)
	s.T().Logf("\tTx: %s (block %d, ts %d, gas %d/%d, price %s, fee %s)", hash, receipt.BlockNumber, block.Timestamp, receipt.GasUsed, supplyTx.Gas(), receipt.EffectiveGasPrice, fee)
	s.T().Logf("\tSupply(reserve %s, user %s, onBehalfOf %s, amount %s, referral %d)", supplies[0].Reserve, supplies[0].User, supplies[0].OnBehalfOf, supplies[0].Amount, supplies[0].ReferralCode)
	s.T().Logf("\tReserveUsedAsCollateralEnabled(reserve %s, user %s)", enabled[0].Reserve, enabled[0].User)
	s.T().Logf("\tunderlying Transfer %s -> %s %s, aToken Transfer %s -> %s %s", pulled.From, pulled.To, pulled.Value, minted.From, minted.To, minted.Value)
	s.T().Logf("\tliquidityIndex %s, scaled %s (floor %s ceil %s), aToken %s, underlying left %s", reserve.LiquidityIndex, scaled, floor, ceil, aBalance, uBalance)
	s.T().Logf("\t%d logs in receipt", len(receipt.Logs))
}

func (s *PoolSuite) Test16SupplyOnBehalfWithReferral() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if !s.wrappedReady {
		s.T().Skip("Test12 did not wrap collateral to supply on behalf")
	}
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	amount := new(big.Int).Div(s.collateralAmount, big.NewInt(10))

	depositTx, err := s.w.Deposit(s.ctx, bind.NewTransactOptions(s.actorKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), weth.NewDepositRequest(s.wrapped, amount))
	s.Require().NoError(err)
	depositHash, err := depositTx.Hash()
	s.Require().NoError(err)
	depositReceipt, err := tx.WaitForReceipt(s.ctx, s.client, depositHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(depositReceipt.Status, "actor deposit reverted")

	approveTx, err := s.erc.Approve(s.ctx, bind.NewTransactOptions(s.actorKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(s.wrapped, s.pool, amount))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "actor approve reverted")

	supplyTx, err := s.p.Supply(s.ctx, bind.NewTransactOptions(s.actorKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewSupplyRequest(s.pool, s.wrapped, amount, s.owner, 7))
	s.Require().NoError(err)
	hash, err := supplyTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "supply on behalf reverted")
	fee := new(big.Int)
	for _, r := range []*core.Receipt{depositReceipt, approveReceipt, receipt} {
		fee.Add(fee, new(big.Int).Mul(r.EffectiveGasPrice, new(big.Int).SetUint64(r.GasUsed)))
	}
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{depositReceipt, approveReceipt, receipt}})
	s.mu.Unlock()

	supplies, err := ExtractSupplies(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(supplies, 1)
	s.Require().True(supplies[0].Reserve.Equal(s.wrapped))
	s.Require().True(supplies[0].User.Equal(s.actor))
	s.Require().True(supplies[0].OnBehalfOf.Equal(s.owner))
	s.Require().Zero(amount.Cmp(supplies[0].Amount))
	s.Require().Equal(uint16(7), supplies[0].ReferralCode)

	enabled, err := ExtractReserveUsedAsCollateralEnabled(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(enabled)

	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	reserve, err := s.p.GetReserveData(s.ctx, after, NewGetReserveDataRequest(s.pool, s.wrapped))
	s.Require().NoError(err)

	ownerData, err := s.scaled.EncodeCall(s.owner)
	s.Require().NoError(err)
	actorData, err := s.scaled.EncodeCall(s.actor)
	s.Require().NoError(err)
	ownerBeforeOut, err := bind.Call(s.ctx, s.client, before, s.wrappedAToken, ownerData)
	s.Require().NoError(err)
	ownerAfterOut, err := bind.Call(s.ctx, s.client, after, s.wrappedAToken, ownerData)
	s.Require().NoError(err)
	actorBeforeOut, err := bind.Call(s.ctx, s.client, before, s.wrappedAToken, actorData)
	s.Require().NoError(err)
	actorAfterOut, err := bind.Call(s.ctx, s.client, after, s.wrappedAToken, actorData)
	s.Require().NoError(err)
	ownerBefore, err := s.scaled.DecodeSingleReturn[*big.Int](ownerBeforeOut)
	s.Require().NoError(err)
	ownerAfter, err := s.scaled.DecodeSingleReturn[*big.Int](ownerAfterOut)
	s.Require().NoError(err)
	actorBefore, err := s.scaled.DecodeSingleReturn[*big.Int](actorBeforeOut)
	s.Require().NoError(err)
	actorAfter, err := s.scaled.DecodeSingleReturn[*big.Int](actorAfterOut)
	s.Require().NoError(err)

	floor, rem := new(big.Int).DivMod(new(big.Int).Mul(amount, ray), reserve.LiquidityIndex, new(big.Int))
	ceil := new(big.Int).Set(floor)
	if rem.Sign() > 0 {
		ceil.Add(ceil, big.NewInt(1))
	}
	delta := new(big.Int).Sub(ownerAfter, ownerBefore)
	s.Require().True(delta.Cmp(floor) == 0 || delta.Cmp(ceil) == 0, "owner scaled +%s, want %s or %s", delta, floor, ceil)
	s.Require().Zero(actorBefore.Cmp(actorAfter))

	s.T().Logf("Pool %s Test16SupplyOnBehalfWithReferral Result", s.pool)
	s.T().Logf("\twrap %s, approve %s", depositHash, approveHash)
	s.T().Logf("\tTx: %s (block %d, gas %d/%d, fees %s)", hash, receipt.BlockNumber, receipt.GasUsed, supplyTx.Gas(), fee)
	s.T().Logf("\tSupply(reserve %s, user %s, onBehalfOf %s, amount %s, referral %d)", supplies[0].Reserve, supplies[0].User, supplies[0].OnBehalfOf, supplies[0].Amount, supplies[0].ReferralCode)
	s.T().Logf("\towner scaled %s -> %s (+%s, floor %s ceil %s), actor scaled %s -> %s", ownerBefore, ownerAfter, delta, floor, ceil, actorBefore, actorAfter)
}

func (s *PoolSuite) Test17WithdrawAboveBalanceMapsNotEnoughBalance() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	balance, err := s.erc.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.wrappedAToken, s.owner))
	s.Require().NoError(err)
	above := new(big.Int).Add(balance, s.collateralAmount)

	out, err := s.p.CallWithdraw(s.ctx, bind.NewCallOptions().WithFrom(s.owner), NewWithdrawRequest(s.pool, s.wrapped, above, s.owner))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, ErrNotEnoughAvailableUserBalance)

	s.T().Logf("Pool %s Test17WithdrawAboveBalanceMapsNotEnoughBalance Result", s.pool)
	s.T().Logf("\tbalance %s, withdraw %s: %v", balance, above, err)
}

func (s *PoolSuite) Test18AccountDataReflectsCollateral() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if !s.supplied {
		s.T().Skip("Test15 did not supply collateral")
	}
	d, err := s.p.GetUserAccountData(s.ctx, nil, NewGetUserAccountDataRequest(s.pool, s.owner))
	s.Require().NoError(err)
	ltv := new(big.Int).And(s.wrappedReserve.Configuration, big.NewInt(0xffff))
	threshold := new(big.Int).And(new(big.Int).Rsh(s.wrappedReserve.Configuration, 16), big.NewInt(0xffff))
	ceiling := new(big.Int).Add(new(big.Int).Div(new(big.Int).Mul(d.TotalCollateralBase, d.LTV), big.NewInt(10_000)), big.NewInt(1))

	s.Require().Positive(d.TotalCollateralBase.Sign())
	s.Require().Zero(d.TotalDebtBase.Sign())
	s.Require().Positive(d.AvailableBorrowsBase.Sign())
	s.Require().Zero(ltv.Cmp(d.LTV))
	s.Require().Zero(threshold.Cmp(d.CurrentLiquidationThreshold))
	s.Require().Zero(d.HealthFactor.Cmp(MaxAmount()))
	s.Require().LessOrEqual(d.AvailableBorrowsBase.Cmp(ceiling), 0)

	s.T().Logf("Pool %s Test18AccountDataReflectsCollateral Result", s.pool)
	s.T().Logf("\tcollateral %s debt %s available %s (cap %s)", d.TotalCollateralBase, d.TotalDebtBase, d.AvailableBorrowsBase, ceiling)
	s.T().Logf("\tthreshold %s ltv %s (reserve %s/%s) hf %s", d.CurrentLiquidationThreshold, d.LTV, threshold, ltv, d.HealthFactor)
}

func (s *PoolSuite) Test19EnablingEnabledCollateralIsQuiet() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if !s.supplied {
		s.T().Skip("Test15 did not supply collateral")
	}
	collateralTx, err := s.p.SetUserUseReserveAsCollateral(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewSetUserUseReserveAsCollateralRequest(s.pool, s.wrapped, true))
	s.Require().NoError(err)
	hash, err := collateralTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "re-enable reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{receipt}})
	s.mu.Unlock()

	enabled, err := ExtractReserveUsedAsCollateralEnabled(receipt.Logs)
	s.Require().NoError(err)
	disabled, err := ExtractReserveUsedAsCollateralDisabled(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(disabled)
	s.Require().LessOrEqual(len(enabled), 1)

	d, err := s.p.GetUserAccountData(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewGetUserAccountDataRequest(s.pool, s.owner))
	s.Require().NoError(err)
	s.Require().Positive(d.TotalCollateralBase.Sign())

	s.T().Logf("Pool %s Test19EnablingEnabledCollateralIsQuiet Result", s.pool)
	s.T().Logf("\tTx: %s (block %d, gas %d/%d, fee %s), %d logs, Enabled events %d", hash, receipt.BlockNumber, receipt.GasUsed, collateralTx.Gas(), fee, len(receipt.Logs), len(enabled))
}

func (s *PoolSuite) Test20BorrowBeyondCollateralReverts() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if !s.supplied {
		s.T().Skip("Test15 did not supply collateral")
	}
	amount := new(big.Int).Mul(s.debtUnit, big.NewInt(100))
	signed, err := s.p.Borrow(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewBorrowRequest(s.pool, s.debt, amount, InterestRateModeVariable, 0, s.owner))
	s.Require().Nil(signed)
	s.Require().ErrorContains(err, "aavev3: borrow: ")
	s.Require().True(errors.Is(err, ErrCollateralCannotCoverNewBorrow) || errors.Is(err, ErrHealthFactorLowerThanLiquidationThreshold), err.Error())

	s.T().Logf("Pool %s Test20BorrowBeyondCollateralReverts Result", s.pool)
	s.T().Logf("\tborrow %s: %v", amount, err)
}

func (s *PoolSuite) Test21BorrowOnBehalfWithoutDelegationReverts() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	signed, err := s.p.Borrow(s.ctx, bind.NewTransactOptions(s.actorKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewBorrowRequest(s.pool, s.debt, s.debtAmount, InterestRateModeVariable, 0, s.owner))
	s.Require().Nil(signed)
	s.Require().ErrorContains(err, "aavev3: borrow: ")
	var rpcErr *rpc.ResponseError
	s.Require().ErrorAs(err, &rpcErr)
	s.Require().True(rpcErr.Reverted(), err.Error())
	s.Require().True(errors.Is(err, ErrInsufficientBorrowAllowance) || strings.Contains(err.Error(), "panic code 0x11"), err.Error())

	s.T().Logf("Pool %s Test21BorrowOnBehalfWithoutDelegationReverts Result", s.pool)
	s.T().Logf("\tactor %s borrowing for %s: %v", s.actor, s.owner, err)
}

func (s *PoolSuite) Test22BorrowVariable() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if !s.supplied {
		s.T().Skip("Test15 did not supply collateral")
	}
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	borrowTx, err := s.p.Borrow(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewBorrowRequest(s.pool, s.debt, s.debtAmount, InterestRateModeVariable, 0, s.owner))
	s.Require().NoError(err)
	hash, err := borrowTx.Hash()
	s.Require().NoError(err)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "borrow reverted")
	s.borrowBlock = receipt.BlockNumber
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{receipt}})
	s.mu.Unlock()

	borrows, err := ExtractBorrows(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(borrows, 1)
	s.Require().True(borrows[0].Contract.Equal(s.pool))
	s.Require().True(borrows[0].Reserve.Equal(s.debt))
	s.Require().True(borrows[0].User.Equal(s.owner))
	s.Require().True(borrows[0].OnBehalfOf.Equal(s.owner))
	s.Require().Zero(s.debtAmount.Cmp(borrows[0].Amount))
	s.Require().Equal(InterestRateModeVariable, borrows[0].InterestRateMode)
	s.Require().Positive(borrows[0].BorrowRate.Sign())
	s.Require().Zero(borrows[0].ReferralCode)

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	reserve, err := s.p.GetReserveData(s.ctx, at, NewGetReserveDataRequest(s.pool, s.debt))
	s.Require().NoError(err)
	s.Require().Zero(reserve.CurrentVariableBorrowRate.Cmp(borrows[0].BorrowRate))

	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	var paid, minted *erc20.TransferEvent
	for i := range transfers {
		if transfers[i].Contract.Equal(s.debt) && transfers[i].To.Equal(s.owner) {
			paid = &transfers[i]
		}
		if transfers[i].Contract.Equal(s.debtVariable) {
			minted = &transfers[i]
		}
	}
	s.Require().NotNil(paid, "no underlying Transfer to owner")
	s.Require().True(paid.From.Equal(s.debtReserve.ATokenAddress))
	s.Require().Zero(s.debtAmount.Cmp(paid.Value))
	s.Require().NotNil(minted, "no variable debt mint Transfer")
	s.Require().True(minted.From.Equal(types.ZeroAddress()))
	s.Require().True(minted.To.Equal(s.owner))
	s.Require().GreaterOrEqual(minted.Value.Cmp(s.debtAmount), 0, "debt minted %s for %s", minted.Value, s.debtAmount)

	scaledData, err := s.scaled.EncodeCall(s.owner)
	s.Require().NoError(err)
	scaledOut, err := bind.Call(s.ctx, s.client, at, s.debtVariable, scaledData)
	s.Require().NoError(err)
	scaled, err := s.scaled.DecodeSingleReturn[*big.Int](scaledOut)
	s.Require().NoError(err)
	floor, rem := new(big.Int).DivMod(new(big.Int).Mul(s.debtAmount, ray), reserve.VariableBorrowIndex, new(big.Int))
	ceil := new(big.Int).Set(floor)
	if rem.Sign() > 0 {
		ceil.Add(ceil, big.NewInt(1))
	}
	s.Require().True(scaled.Cmp(floor) == 0 || scaled.Cmp(ceil) == 0, "scaled debt %s, want %s or %s", scaled, floor, ceil)

	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	cashBefore, err := s.erc.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.debt, s.owner))
	s.Require().NoError(err)
	cashAfter, err := s.erc.BalanceOf(s.ctx, at, erc20.NewBalanceOfRequest(s.debt, s.owner))
	s.Require().NoError(err)
	debtAfter, err := s.erc.BalanceOf(s.ctx, at, erc20.NewBalanceOfRequest(s.debtVariable, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(s.debtAmount.Cmp(new(big.Int).Sub(cashAfter, cashBefore)))
	low, lowRem := new(big.Int).DivMod(new(big.Int).Mul(scaled, reserve.VariableBorrowIndex), ray, new(big.Int))
	high := new(big.Int).Set(low)
	if lowRem.Sign() > 0 {
		high.Add(high, big.NewInt(1))
	}
	s.Require().True(debtAfter.Cmp(low) >= 0 && debtAfter.Cmp(high) <= 0, "debt %s, scaled %s x index gives %s..%s", debtAfter, scaled, low, high)
	s.Require().True(minted.Value.Cmp(s.debtAmount) == 0 || (minted.Value.Cmp(low) >= 0 && minted.Value.Cmp(high) <= 0), "debt minted %s, want %s or scaled %s x index %s..%s", minted.Value, s.debtAmount, scaled, low, high)

	s.T().Logf("Pool %s Test22BorrowVariable Result", s.pool)
	s.T().Logf("\tTx: %s (block %d, gas %d/%d, price %s, fee %s)", hash, receipt.BlockNumber, receipt.GasUsed, borrowTx.Gas(), receipt.EffectiveGasPrice, fee)
	s.T().Logf("\tBorrow(reserve %s, user %s, onBehalfOf %s, amount %s, mode %d, rate %s, referral %d)", borrows[0].Reserve, borrows[0].User, borrows[0].OnBehalfOf, borrows[0].Amount, borrows[0].InterestRateMode, borrows[0].BorrowRate, borrows[0].ReferralCode)
	s.T().Logf("\tunderlying Transfer %s -> %s %s, debt Transfer %s -> %s %s", paid.From, paid.To, paid.Value, minted.From, minted.To, minted.Value)
	s.T().Logf("\tvariableBorrowIndex %s, scaled debt %s (floor %s ceil %s), debt %s, cash %s -> %s", reserve.VariableBorrowIndex, scaled, floor, ceil, debtAfter, cashBefore, cashAfter)
}

func (s *PoolSuite) Test23AccountDataReflectsDebt() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if s.borrowBlock == 0 {
		s.T().Skip("Test22 did not borrow, so there is no debt")
	}
	d, err := s.p.GetUserAccountData(s.ctx, nil, NewGetUserAccountDataRequest(s.pool, s.owner))
	s.Require().NoError(err)
	wad := new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
	hf := new(big.Int).Div(new(big.Int).Mul(new(big.Int).Mul(d.TotalCollateralBase, d.CurrentLiquidationThreshold), wad), new(big.Int).Mul(d.TotalDebtBase, big.NewInt(10_000)))

	s.Require().Positive(d.TotalDebtBase.Sign())
	s.Require().Positive(d.TotalCollateralBase.Sign())
	s.Require().Positive(d.HealthFactor.Cmp(wad))
	s.Require().Negative(d.HealthFactor.Cmp(MaxAmount()))
	s.Require().LessOrEqual(new(big.Int).Sub(hf, d.HealthFactor).CmpAbs(new(big.Int).Div(hf, big.NewInt(1_000_000))), 0, "hf %s, recomputed %s", d.HealthFactor, hf)

	s.T().Logf("Pool %s Test23AccountDataReflectsDebt Result", s.pool)
	s.T().Logf("\tcollateral %s debt %s available %s threshold %s ltv %s", d.TotalCollateralBase, d.TotalDebtBase, d.AvailableBorrowsBase, d.CurrentLiquidationThreshold, d.LTV)
	s.T().Logf("\thf %s, recomputed %s", d.HealthFactor, hf)
}

func (s *PoolSuite) Test24DebtNeverShrinksOverBlocks() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if s.borrowBlock == 0 {
		s.T().Skip("Test22 did not borrow, so there is no debt")
	}
	atBorrow, err := s.erc.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(s.borrowBlock)), erc20.NewBalanceOfRequest(s.debtVariable, s.owner))
	s.Require().NoError(err)
	var head core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
	now, err := s.erc.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(head.Number)), erc20.NewBalanceOfRequest(s.debtVariable, s.owner))
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(now.Cmp(atBorrow), 0)

	s.T().Logf("Pool %s Test24DebtNeverShrinksOverBlocks Result", s.pool)
	s.T().Logf("\tdebt at block %d: %s, at block %d: %s (+%s)", s.borrowBlock, atBorrow, head.Number, now, new(big.Int).Sub(now, atBorrow))
}

func (s *PoolSuite) Test25RepayPartially() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if s.borrowBlock == 0 {
		s.T().Skip("Test22 did not borrow, so there is no debt")
	}
	approveTx, err := s.erc.Approve(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(s.debt, s.pool, MaxAmount()))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve debt reverted")

	half := new(big.Int).Div(s.debtAmount, big.NewInt(2))
	quote, err := s.p.CallRepay(s.ctx, bind.NewCallOptions().WithFrom(s.owner).WithBlock(encoding.Hex.EncodeUint64(approveReceipt.BlockNumber)), NewRepayRequest(s.pool, s.debt, half, InterestRateModeVariable, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(half.Cmp(quote))

	repayTx, err := s.p.Repay(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewRepayRequest(s.pool, s.debt, half, InterestRateModeVariable, s.owner))
	s.Require().NoError(err)
	hash, err := repayTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "repay reverted")
	fee := new(big.Int)
	for _, r := range []*core.Receipt{approveReceipt, receipt} {
		fee.Add(fee, new(big.Int).Mul(r.EffectiveGasPrice, new(big.Int).SetUint64(r.GasUsed)))
	}
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{approveReceipt, receipt}})
	s.mu.Unlock()

	repays, err := ExtractRepays(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(repays, 1)
	s.Require().True(repays[0].Contract.Equal(s.pool))
	s.Require().True(repays[0].Reserve.Equal(s.debt))
	s.Require().True(repays[0].User.Equal(s.owner))
	s.Require().True(repays[0].Repayer.Equal(s.owner))
	s.Require().Zero(half.Cmp(repays[0].Amount))
	s.Require().False(repays[0].UseATokens)

	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	var paid *erc20.TransferEvent
	for i := range transfers {
		if transfers[i].Contract.Equal(s.debt) {
			paid = &transfers[i]
		}
	}
	s.Require().NotNil(paid, "no underlying Transfer")
	s.Require().True(paid.From.Equal(s.owner))
	s.Require().True(paid.To.Equal(s.debtReserve.ATokenAddress))
	s.Require().Zero(half.Cmp(paid.Value))

	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	cashBefore, err := s.erc.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.debt, s.owner))
	s.Require().NoError(err)
	cashAfter, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.debt, s.owner))
	s.Require().NoError(err)
	debtBefore, err := s.erc.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.debtVariable, s.owner))
	s.Require().NoError(err)
	debtAfter, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.debtVariable, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(half.Cmp(new(big.Int).Sub(cashBefore, cashAfter)))
	s.Require().Positive(debtAfter.Sign())

	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	reserve, err := s.p.GetReserveData(s.ctx, after, NewGetReserveDataRequest(s.pool, s.debt))
	s.Require().NoError(err)
	scaledData, err := s.scaled.EncodeCall(s.owner)
	s.Require().NoError(err)
	scaledBeforeOut, err := bind.Call(s.ctx, s.client, before, s.debtVariable, scaledData)
	s.Require().NoError(err)
	scaledAfterOut, err := bind.Call(s.ctx, s.client, after, s.debtVariable, scaledData)
	s.Require().NoError(err)
	scaledBefore, err := s.scaled.DecodeSingleReturn[*big.Int](scaledBeforeOut)
	s.Require().NoError(err)
	scaledAfter, err := s.scaled.DecodeSingleReturn[*big.Int](scaledAfterOut)
	s.Require().NoError(err)
	floor, rem := new(big.Int).DivMod(new(big.Int).Mul(half, ray), reserve.VariableBorrowIndex, new(big.Int))
	ceil := new(big.Int).Set(floor)
	if rem.Sign() > 0 {
		ceil.Add(ceil, big.NewInt(1))
	}
	burned := new(big.Int).Sub(scaledBefore, scaledAfter)
	s.Require().True(burned.Cmp(floor) == 0 || burned.Cmp(ceil) == 0, "scaled debt -%s, want %s or %s", burned, floor, ceil)

	s.T().Logf("Pool %s Test25RepayPartially Result", s.pool)
	s.T().Logf("\tapprove %s, callRepay quote %s", approveHash, quote)
	s.T().Logf("\tTx: %s (block %d, gas %d/%d, fees %s)", hash, receipt.BlockNumber, receipt.GasUsed, repayTx.Gas(), fee)
	s.T().Logf("\tRepay(reserve %s, user %s, repayer %s, amount %s, useATokens %t)", repays[0].Reserve, repays[0].User, repays[0].Repayer, repays[0].Amount, repays[0].UseATokens)
	s.T().Logf("\tdebt %s -> %s (interest-inclusive), cash %s -> %s", debtBefore, debtAfter, cashBefore, cashAfter)
	s.T().Logf("\tvariableBorrowIndex %s, scaled debt %s -> %s (-%s, floor %s ceil %s)", reserve.VariableBorrowIndex, scaledBefore, scaledAfter, burned, floor, ceil)
}

func (s *PoolSuite) Test26FundInterestDust() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if s.borrowBlock == 0 {
		s.T().Skip("Test22 did not borrow, so there is no debt")
	}
	dust := new(big.Int).Div(s.debtUnit, big.NewInt(100))
	var hash *types.Hash
	var how string
	switch {
	case s.debt.Equal(s.wrapped):
		depositTx, err := s.w.Deposit(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), weth.NewDepositRequest(s.wrapped, dust))
		s.Require().NoError(err)
		hash, err = depositTx.Hash()
		s.Require().NoError(err)
		how = "owner wrap"
	case s.faucet != nil:
		mint := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Address, abi.Uint256), abi.NewTypes(abi.Uint256))
		data, err := mint.EncodeCall(s.debt, s.owner, dust)
		s.Require().NoError(err)
		hash, err = tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), tx.NewDynamicFeeTxConfigurator(s.owner, s.faucet, nil, data).WithGasLimitBuffer(s.LimitBuffer), s.ownerKey)
		s.Require().NoError(err)
		how = "faucet mint"
	default:
		transferTx, err := s.erc.Transfer(s.ctx, bind.NewTransactOptions(s.actorKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewTransferRequest(s.debt, s.owner, dust))
		s.Require().NoError(err)
		hash, err = transferTx.Hash()
		s.Require().NoError(err)
		how = "actor transfer"
	}
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "%s reverted", how)
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{receipt}})
	s.mu.Unlock()

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	cash, err := s.erc.BalanceOf(s.ctx, at, erc20.NewBalanceOfRequest(s.debt, s.owner))
	s.Require().NoError(err)
	debt, err := s.erc.BalanceOf(s.ctx, at, erc20.NewBalanceOfRequest(s.debtVariable, s.owner))
	s.Require().NoError(err)
	s.Require().Positive(cash.Cmp(debt), "cash %s does not cover debt %s", cash, debt)

	s.T().Logf("Pool %s Test26FundInterestDust Result", s.pool)
	s.T().Logf("\tTx: %s (%s %s, block %d, fee %s), cash %s covers debt %s", hash, how, dust, receipt.BlockNumber, fee, cash, debt)
}

func (s *PoolSuite) Test27RepayMaxClearsDebt() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if s.borrowBlock == 0 {
		s.T().Skip("Test22 did not borrow, so there is no debt")
	}
	var head core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
	pinned := bind.NewCallOptions().WithFrom(s.owner).WithBlock(encoding.Hex.EncodeUint64(head.Number))
	quote, err := s.p.CallRepay(s.ctx, pinned, NewRepayRequest(s.pool, s.debt, MaxAmount(), InterestRateModeVariable, s.owner))
	s.Require().NoError(err)
	debtAtQuote, err := s.erc.BalanceOf(s.ctx, pinned, erc20.NewBalanceOfRequest(s.debtVariable, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(debtAtQuote.Cmp(quote), "callRepay(max) %s, debt %s", quote, debtAtQuote)

	repayTx, err := s.p.Repay(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewRepayRequest(s.pool, s.debt, MaxAmount(), InterestRateModeVariable, s.owner))
	s.Require().NoError(err)
	hash, err := repayTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "repay max reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{receipt}})
	s.mu.Unlock()

	repays, err := ExtractRepays(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(repays, 1)
	s.Require().GreaterOrEqual(repays[0].Amount.Cmp(quote), 0)

	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	cashBefore, err := s.erc.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.debt, s.owner))
	s.Require().NoError(err)
	cashAfter, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.debt, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(repays[0].Amount.Cmp(new(big.Int).Sub(cashBefore, cashAfter)))

	debtAfter, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.debtVariable, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(debtAfter.Sign())
	scaledData, err := s.scaled.EncodeCall(s.owner)
	s.Require().NoError(err)
	scaledOut, err := bind.Call(s.ctx, s.client, after, s.debtVariable, scaledData)
	s.Require().NoError(err)
	scaled, err := s.scaled.DecodeSingleReturn[*big.Int](scaledOut)
	s.Require().NoError(err)
	s.Require().Zero(scaled.Sign())

	d, err := s.p.GetUserAccountData(s.ctx, after, NewGetUserAccountDataRequest(s.pool, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(d.TotalDebtBase.Sign())
	s.Require().Zero(d.HealthFactor.Cmp(MaxAmount()))
	s.Require().Positive(d.TotalCollateralBase.Sign())

	s.T().Logf("Pool %s Test27RepayMaxClearsDebt Result", s.pool)
	s.T().Logf("\tcallRepay(max) at block %d: %s (debt %s)", head.Number, quote, debtAtQuote)
	s.T().Logf("\tTx: %s (block %d, gas %d/%d, fee %s)", hash, receipt.BlockNumber, receipt.GasUsed, repayTx.Gas(), fee)
	s.T().Logf("\tRepay(amount %s), cash %s -> %s, debt %s scaled %s, hf %s collateral %s", repays[0].Amount, cashBefore, cashAfter, debtAfter, scaled, d.HealthFactor, d.TotalCollateralBase)
}

func (s *PoolSuite) Test28RepayAfterClearingMapsNoDebt() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	signed, err := s.p.Repay(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRepayRequest(s.pool, s.debt, MaxAmount(), InterestRateModeVariable, s.owner))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, ErrNoDebtOfSelectedType)
	s.Require().ErrorContains(err, "aavev3: repay: no debt of selected type")

	s.T().Logf("Pool %s Test28RepayAfterClearingMapsNoDebt Result", s.pool)
	s.T().Logf("\t%v", err)
}

func (s *PoolSuite) Test29DebtPermitDomainMatchesSeparator() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	revision, err := s.p.GetRevision(s.ctx, nil, NewGetRevisionRequest(s.pool))
	s.Require().NoError(err)
	s.Require().Positive(revision)
	s.revision = revision
	e := erc2612.New(s.client)
	separator, err := e.DomainSeparator(s.ctx, nil, erc2612.NewDomainSeparatorRequest(s.debt))
	if err != nil {
		data, callErr := bind.Call(s.ctx, s.client, nil, s.debt, erc2612.EncodeDomainSeparator())
		rpcErr, isRPC := errors.AsType[*rpc.ResponseError](callErr)
		s.Require().True((callErr == nil && len(data) == 0) || (isRPC && rpcErr.Reverted()), "DOMAIN_SEPARATOR failed for a reason other than a missing function: %v (probe: %d bytes, %v)", err, len(data), callErr)
		s.T().Logf("Pool %s Test29DebtPermitDomainMatchesSeparator Result", s.pool)
		s.T().Logf("\tPool revision %d (permit wrapped in try/catch from 4: %t)", revision, revision >= 4)
		s.T().Logf("\tdebt asset %s has no ERC-2612 DOMAIN_SEPARATOR, permit cases fall back to allowances: %v", s.debt, err)
		return
	}
	name, err := s.erc.Name(s.ctx, nil, erc20.NewNameRequest(s.debt))
	s.Require().NoError(err)
	var chainHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHChainID("chain", &chainHex)))
	chain, err := encoding.Hex.DecodeBig(chainHex)
	s.Require().NoError(err)
	var tried []string
	for _, version := range []string{"1", "2"} {
		d := eip712.NewDomain(name, version, chain, s.debt, nil)
		h, err := eip712.DomainSeparator(d)
		s.Require().NoError(err)
		tried = append(tried, version+"="+h.String())
		if h.Equal(separator) {
			s.permitDomain = d
		}
	}
	s.Require().NotNil(s.permitDomain, "DOMAIN_SEPARATOR %s matches no (name %q, version 1|2, chain %s, %s): %v", separator, name, chain, s.debt, tried)
	nonce, err := e.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.debt, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(nonce.Sign())

	s.T().Logf("Pool %s Test29DebtPermitDomainMatchesSeparator Result", s.pool)
	s.T().Logf("\tPool revision %d (permit wrapped in try/catch from 4: %t)", revision, revision >= 4)
	s.T().Logf("\tDOMAIN_SEPARATOR %s = EIP712Domain(name %q, version %q, chainId %s, verifyingContract %s)", separator, name, s.permitDomain.Version, chain, s.debt)
	s.T().Logf("\tcandidates %v, owner %s nonce %s", tried, s.owner, nonce)
}

func (s *PoolSuite) Test30RevokeDebtAllowance() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	approveTx, err := s.erc.Approve(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(s.debt, s.pool, big.NewInt(0)))
	s.Require().NoError(err)
	hash, err := approveTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "revoke reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{receipt}})
	s.mu.Unlock()

	approvals, err := erc20.ExtractApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(approvals, 1)
	s.Require().True(approvals[0].Owner.Equal(s.owner))
	s.Require().True(approvals[0].Spender.Equal(s.pool))
	s.Require().Zero(approvals[0].Value.Sign())
	before, err := s.erc.Allowance(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), erc20.NewAllowanceRequest(s.debt, s.owner, s.pool))
	s.Require().NoError(err)
	after, err := s.erc.Allowance(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewAllowanceRequest(s.debt, s.owner, s.pool))
	s.Require().NoError(err)
	s.Require().Zero(after.Sign())

	s.T().Logf("Pool %s Test30RevokeDebtAllowance Result", s.pool)
	s.T().Logf("\tTx: %s (block %d, gas %d/%d, fee %s)", hash, receipt.BlockNumber, receipt.GasUsed, approveTx.Gas(), fee)
	s.T().Logf("\tApproval(owner %s, spender %s, value %s), allowance %s -> %s", approvals[0].Owner, approvals[0].Spender, approvals[0].Value, before, after)
}

func (s *PoolSuite) Test31BorrowAgainForRepayPaths() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if !s.supplied {
		s.T().Skip("Test15 did not supply collateral")
	}
	borrowTx, err := s.p.Borrow(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewBorrowRequest(s.pool, s.debt, s.debtAmount, InterestRateModeVariable, 0, s.owner))
	s.Require().NoError(err)
	hash, err := borrowTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "borrow reverted")
	s.reborrowed = true
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{receipt}})
	s.mu.Unlock()

	borrows, err := ExtractBorrows(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(borrows, 1)
	s.Require().True(borrows[0].OnBehalfOf.Equal(s.owner))
	s.Require().Zero(s.debtAmount.Cmp(borrows[0].Amount))
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	debt, err := s.erc.BalanceOf(s.ctx, at, erc20.NewBalanceOfRequest(s.debtVariable, s.owner))
	s.Require().NoError(err)
	reserve, err := s.p.GetReserveData(s.ctx, at, NewGetReserveDataRequest(s.pool, s.debt))
	s.Require().NoError(err)
	slack := new(big.Int).Add(new(big.Int).Div(reserve.VariableBorrowIndex, new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)), big.NewInt(1))
	s.Require().GreaterOrEqual(debt.Cmp(new(big.Int).Sub(s.debtAmount, slack)), 0, "debt %s for %s borrowed, borrowIndex %s allows %s of rounding", debt, s.debtAmount, reserve.VariableBorrowIndex, slack)
	cash, err := s.erc.BalanceOf(s.ctx, at, erc20.NewBalanceOfRequest(s.debt, s.owner))
	s.Require().NoError(err)
	s.Require().Positive(cash.Cmp(debt), "cash %s does not cover debt %s", cash, debt)
	d, err := s.p.GetUserAccountData(s.ctx, at, NewGetUserAccountDataRequest(s.pool, s.owner))
	s.Require().NoError(err)
	s.Require().Positive(d.HealthFactor.Cmp(new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)))

	s.T().Logf("Pool %s Test31BorrowAgainForRepayPaths Result", s.pool)
	s.T().Logf("\tTx: %s (block %d, gas %d/%d, fee %s)", hash, receipt.BlockNumber, receipt.GasUsed, borrowTx.Gas(), fee)
	s.T().Logf("\tBorrow(amount %s, rate %s), debt %s (borrowIndex %s, rounding slack %s), cash %s, hf %s", borrows[0].Amount, borrows[0].BorrowRate, debt, reserve.VariableBorrowIndex, slack, cash, d.HealthFactor)
}

func (s *PoolSuite) Test32RepayWithPermitExpiredReverts() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if s.permitDomain == nil {
		s.T().Skipf("debt asset %s has no ERC-2612 permit", s.debt)
	}
	e := erc2612.New(s.client)
	var head core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
	half := new(big.Int).Div(s.debtAmount, big.NewInt(2))
	nonce, err := e.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.debt, s.owner))
	s.Require().NoError(err)
	deadline := new(big.Int).SetUint64(head.Timestamp - 1)
	sig, err := erc2612.NewPermit(s.owner, s.pool, half, nonce, deadline).Sign(s.permitDomain, s.ownerKey)
	s.Require().NoError(err)

	signed, repayErr := s.p.RepayWithPermit(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRepayWithPermitRequest(s.pool, s.debt, half, InterestRateModeVariable, s.owner, deadline, sig))
	s.Require().Nil(signed)
	s.Require().ErrorContains(repayErr, "aavev3: repayWithPermit: ")
	var rpcErr *rpc.ResponseError
	s.Require().ErrorAs(repayErr, &rpcErr)
	s.Require().True(rpcErr.Reverted(), repayErr.Error())
	quote, quoteErr := s.p.CallRepayWithPermit(s.ctx, bind.NewCallOptions().WithFrom(s.owner), NewRepayWithPermitRequest(s.pool, s.debt, half, InterestRateModeVariable, s.owner, deadline, sig))
	s.Require().Nil(quote)
	s.Require().ErrorContains(quoteErr, "aavev3: callRepayWithPermit: ")

	after, err := e.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.debt, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(nonce.Cmp(after))
	allowance, err := s.erc.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.debt, s.owner, s.pool))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Sign())

	s.T().Logf("Pool %s Test32RepayWithPermitExpiredReverts Result", s.pool)
	s.T().Logf("\tpermit(value %s, nonce %s, deadline %s, head %d at %d), v %s", half, nonce, deadline, head.Number, head.Timestamp, sig.LegacyV())
	s.T().Logf("\trepayWithPermit: %v", repayErr)
	s.T().Logf("\tcallRepayWithPermit: %v", quoteErr)
	s.T().Logf("\tnonce %s -> %s, allowance %s", nonce, after, allowance)
}

func (s *PoolSuite) Test33RepayWithPermitWrongSignerReverts() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if s.permitDomain == nil {
		s.T().Skipf("debt asset %s has no ERC-2612 permit", s.debt)
	}
	e := erc2612.New(s.client)
	var head core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
	half := new(big.Int).Div(s.debtAmount, big.NewInt(2))
	nonce, err := e.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.debt, s.owner))
	s.Require().NoError(err)
	deadline := new(big.Int).SetUint64(head.Timestamp + 3600)
	sig, err := erc2612.NewPermit(s.owner, s.pool, half, nonce, deadline).Sign(s.permitDomain, s.actorKey)
	s.Require().NoError(err)

	signed, signerErr := s.p.RepayWithPermit(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRepayWithPermitRequest(s.pool, s.debt, half, InterestRateModeVariable, s.owner, deadline, sig))
	s.Require().Nil(signed)
	s.Require().ErrorContains(signerErr, "aavev3: repayWithPermit: ")
	var rpcErr *rpc.ResponseError
	s.Require().ErrorAs(signerErr, &rpcErr)
	s.Require().True(rpcErr.Reverted(), signerErr.Error())

	otherSpender, err := erc2612.NewPermit(s.owner, s.stranger, half, nonce, deadline).Sign(s.permitDomain, s.ownerKey)
	s.Require().NoError(err)
	signed, spenderErr := s.p.RepayWithPermit(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRepayWithPermitRequest(s.pool, s.debt, half, InterestRateModeVariable, s.owner, deadline, otherSpender))
	s.Require().Nil(signed)
	s.Require().ErrorAs(spenderErr, &rpcErr)
	s.Require().True(rpcErr.Reverted(), spenderErr.Error())

	smaller, err := erc2612.NewPermit(s.owner, s.pool, new(big.Int).Sub(half, big.NewInt(1)), nonce, deadline).Sign(s.permitDomain, s.ownerKey)
	s.Require().NoError(err)
	signed, valueErr := s.p.RepayWithPermit(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRepayWithPermitRequest(s.pool, s.debt, half, InterestRateModeVariable, s.owner, deadline, smaller))
	s.Require().Nil(signed)
	s.Require().ErrorAs(valueErr, &rpcErr)
	s.Require().True(rpcErr.Reverted(), valueErr.Error())

	after, err := e.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.debt, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(nonce.Cmp(after))

	s.T().Logf("Pool %s Test33RepayWithPermitWrongSignerReverts Result", s.pool)
	s.T().Logf("\tsigned by actor %s for owner %s: %v", s.actor, s.owner, signerErr)
	s.T().Logf("\tsigned for spender %s instead of the Pool: %v", s.stranger, spenderErr)
	s.T().Logf("\tsigned for value %s, repaying %s: %v", new(big.Int).Sub(half, big.NewInt(1)), half, valueErr)
	s.T().Logf("\tnonce %s -> %s", nonce, after)
}

func (s *PoolSuite) Test34CallRepayWithPermitQuotesWithoutSpendingNonce() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if s.permitDomain == nil {
		s.T().Skipf("debt asset %s has no ERC-2612 permit", s.debt)
	}
	e := erc2612.New(s.client)
	var head core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
	pinned := bind.NewCallOptions().WithFrom(s.owner).WithBlock(encoding.Hex.EncodeUint64(head.Number))
	half := new(big.Int).Div(s.debtAmount, big.NewInt(2))
	nonce, err := e.Nonces(s.ctx, pinned, erc2612.NewNoncesRequest(s.debt, s.owner))
	s.Require().NoError(err)
	deadline := new(big.Int).SetUint64(head.Timestamp + 3600)
	sig, err := erc2612.NewPermit(s.owner, s.pool, half, nonce, deadline).Sign(s.permitDomain, s.ownerKey)
	s.Require().NoError(err)

	quote, err := s.p.CallRepayWithPermit(s.ctx, pinned, NewRepayWithPermitRequest(s.pool, s.debt, half, InterestRateModeVariable, s.owner, deadline, sig))
	s.Require().NoError(err)
	s.Require().Zero(half.Cmp(quote))

	maxSig, err := erc2612.NewPermit(s.owner, s.pool, MaxAmount(), nonce, deadline).Sign(s.permitDomain, s.ownerKey)
	s.Require().NoError(err)
	maxQuote, err := s.p.CallRepayWithPermit(s.ctx, pinned, NewRepayWithPermitRequest(s.pool, s.debt, MaxAmount(), InterestRateModeVariable, s.owner, deadline, maxSig))
	s.Require().NoError(err)
	debt, err := s.erc.BalanceOf(s.ctx, pinned, erc20.NewBalanceOfRequest(s.debtVariable, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(debt.Cmp(maxQuote), "callRepayWithPermit(max) %s, debt %s", maxQuote, debt)

	after, err := e.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.debt, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(nonce.Cmp(after))
	allowance, err := s.erc.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.debt, s.owner, s.pool))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Sign())

	s.T().Logf("Pool %s Test34CallRepayWithPermitQuotesWithoutSpendingNonce Result", s.pool)
	s.T().Logf("\tblock %d: quote(%s) %s, quote(max) %s, debt %s", head.Number, half, quote, maxQuote, debt)
	s.T().Logf("\tnonce %s -> %s, allowance %s (simulation left no state)", nonce, after, allowance)
}

func (s *PoolSuite) Test35RepayWithPermitPartially() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if !s.reborrowed {
		s.T().Skip("Test31 did not borrow again, so there is no debt for the repay paths")
	}
	if s.permitDomain == nil {
		s.T().Skipf("debt asset %s has no ERC-2612 permit", s.debt)
	}
	e := erc2612.New(s.client)
	var head core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
	half := new(big.Int).Div(s.debtAmount, big.NewInt(2))
	nonce, err := e.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.debt, s.owner))
	s.Require().NoError(err)
	deadline := new(big.Int).SetUint64(head.Timestamp + 3600)
	sig, err := erc2612.NewPermit(s.owner, s.pool, half, nonce, deadline).Sign(s.permitDomain, s.ownerKey)
	s.Require().NoError(err)
	s.permitSig, s.permitDeadline = sig, deadline

	repayTx, err := s.p.RepayWithPermit(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewRepayWithPermitRequest(s.pool, s.debt, half, InterestRateModeVariable, s.owner, deadline, sig))
	s.Require().NoError(err)
	hash, err := repayTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "repayWithPermit reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{receipt}})
	s.mu.Unlock()

	repays, err := ExtractRepays(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(repays, 1)
	s.Require().True(repays[0].Contract.Equal(s.pool))
	s.Require().True(repays[0].Reserve.Equal(s.debt))
	s.Require().True(repays[0].User.Equal(s.owner))
	s.Require().True(repays[0].Repayer.Equal(s.owner))
	s.Require().Zero(half.Cmp(repays[0].Amount))
	s.Require().False(repays[0].UseATokens)

	approvals, err := erc20.ExtractApprovals(receipt.Logs)
	s.Require().NoError(err)
	var granted *erc20.ApprovalEvent
	for i := range approvals {
		if approvals[i].Contract.Equal(s.debt) && approvals[i].Owner.Equal(s.owner) && approvals[i].Spender.Equal(s.pool) && approvals[i].Value.Cmp(half) == 0 {
			granted = &approvals[i]
		}
	}
	s.Require().NotNil(granted, "no permit Approval(owner, pool, %s) in %d approvals", half, len(approvals))
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	var paid *erc20.TransferEvent
	for i := range transfers {
		if transfers[i].Contract.Equal(s.debt) {
			paid = &transfers[i]
		}
	}
	s.Require().NotNil(paid, "no underlying Transfer")
	s.Require().True(paid.From.Equal(s.owner))
	s.Require().True(paid.To.Equal(s.debtReserve.ATokenAddress))
	s.Require().Zero(half.Cmp(paid.Value))

	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	nonceAfter, err := e.Nonces(s.ctx, after, erc2612.NewNoncesRequest(s.debt, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(1)).Cmp(nonceAfter))
	allowance, err := s.erc.Allowance(s.ctx, after, erc20.NewAllowanceRequest(s.debt, s.owner, s.pool))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Sign())
	cashBefore, err := s.erc.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.debt, s.owner))
	s.Require().NoError(err)
	cashAfter, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.debt, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(half.Cmp(new(big.Int).Sub(cashBefore, cashAfter)))

	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	reserve, err := s.p.GetReserveData(s.ctx, after, NewGetReserveDataRequest(s.pool, s.debt))
	s.Require().NoError(err)
	scaledData, err := s.scaled.EncodeCall(s.owner)
	s.Require().NoError(err)
	scaledBeforeOut, err := bind.Call(s.ctx, s.client, before, s.debtVariable, scaledData)
	s.Require().NoError(err)
	scaledAfterOut, err := bind.Call(s.ctx, s.client, after, s.debtVariable, scaledData)
	s.Require().NoError(err)
	scaledBefore, err := s.scaled.DecodeSingleReturn[*big.Int](scaledBeforeOut)
	s.Require().NoError(err)
	scaledAfter, err := s.scaled.DecodeSingleReturn[*big.Int](scaledAfterOut)
	s.Require().NoError(err)
	floor, rem := new(big.Int).DivMod(new(big.Int).Mul(half, ray), reserve.VariableBorrowIndex, new(big.Int))
	ceil := new(big.Int).Set(floor)
	if rem.Sign() > 0 {
		ceil.Add(ceil, big.NewInt(1))
	}
	burned := new(big.Int).Sub(scaledBefore, scaledAfter)
	s.Require().True(burned.Cmp(floor) == 0 || burned.Cmp(ceil) == 0, "scaled debt -%s, want %s or %s", burned, floor, ceil)

	s.T().Logf("Pool %s Test35RepayWithPermitPartially Result", s.pool)
	s.T().Logf("\tpermit(value %s, nonce %s, deadline %s), v %s r %s s %s", half, nonce, deadline, sig.LegacyV(), sig.R(), sig.S())
	s.T().Logf("\tTx: %s (block %d, gas %d/%d, fee %s), one tx, no approve", hash, receipt.BlockNumber, receipt.GasUsed, repayTx.Gas(), fee)
	s.T().Logf("\tApproval(owner %s, spender %s, value %s), Transfer %s -> %s %s", granted.Owner, granted.Spender, granted.Value, paid.From, paid.To, paid.Value)
	s.T().Logf("\tRepay(user %s, repayer %s, amount %s, useATokens %t)", repays[0].User, repays[0].Repayer, repays[0].Amount, repays[0].UseATokens)
	s.T().Logf("\tnonce %s -> %s, allowance %s, cash %s -> %s, scaled debt %s -> %s (-%s, floor %s ceil %s)", nonce, nonceAfter, allowance, cashBefore, cashAfter, scaledBefore, scaledAfter, burned, floor, ceil)
}

func (s *PoolSuite) Test36RepayWithPermitReplayReverts() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if s.permitDomain == nil {
		s.T().Skipf("debt asset %s has no ERC-2612 permit", s.debt)
	}
	s.Require().NotNil(s.permitSig, "Test35 did not record its permit")
	e := erc2612.New(s.client)
	half := new(big.Int).Div(s.debtAmount, big.NewInt(2))
	nonce, err := e.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.debt, s.owner))
	s.Require().NoError(err)

	signed, replayErr := s.p.RepayWithPermit(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRepayWithPermitRequest(s.pool, s.debt, half, InterestRateModeVariable, s.owner, s.permitDeadline, s.permitSig))
	s.Require().Nil(signed)
	s.Require().ErrorContains(replayErr, "aavev3: repayWithPermit: ")
	var rpcErr *rpc.ResponseError
	s.Require().ErrorAs(replayErr, &rpcErr)
	s.Require().True(rpcErr.Reverted(), replayErr.Error())
	after, err := e.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.debt, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(nonce.Cmp(after))

	s.T().Logf("Pool %s Test36RepayWithPermitReplayReverts Result", s.pool)
	s.T().Logf("\treplayed permit (deadline %s, v %s) at nonce %s: %v", s.permitDeadline, s.permitSig.LegacyV(), nonce, replayErr)
}

func (s *PoolSuite) Test37RepayWithPermitFallsBackToAllowance() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if !s.reborrowed {
		s.T().Skip("Test31 did not borrow again, so there is no debt for the repay paths")
	}
	s.Require().Positive(s.revision, "Test29 did not read the Pool revision")
	quarter := new(big.Int).Div(s.debtAmount, big.NewInt(4))
	approveTx, err := s.erc.Approve(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(s.debt, s.pool, quarter))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve reverted")

	var head core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
	deadline := new(big.Int).SetUint64(head.Timestamp + 3600)
	domain := eip712.NewDomain("not the token", "1", nil, s.debt, nil)
	if s.permitDomain != nil {
		domain = s.permitDomain
	}
	sig, err := erc2612.NewPermit(s.owner, s.pool, quarter, big.NewInt(1_000_000), deadline).Sign(domain, s.actorKey)
	s.Require().NoError(err)
	e := erc2612.New(s.client)
	nonce, nonceErr := e.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.debt, s.owner))
	permitData, err := erc2612.EncodePermit(s.owner, s.pool, quarter, deadline, sig)
	s.Require().NoError(err)
	_, probeErr := bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.pool), s.debt, permitData)
	swallowed := s.revision >= 4 || probeErr == nil

	opts := bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer))
	repayTx, permitErr := s.p.RepayWithPermit(s.ctx, opts, NewRepayWithPermitRequest(s.pool, s.debt, quarter, InterestRateModeVariable, s.owner, deadline, sig))
	how := "repayWithPermit"
	if swallowed {
		s.Require().NoError(permitErr)
	} else {
		s.Require().Nil(repayTx)
		s.Require().ErrorContains(permitErr, "aavev3: repayWithPermit: ")
		var rpcErr *rpc.ResponseError
		s.Require().ErrorAs(permitErr, &rpcErr)
		s.Require().True(rpcErr.Reverted(), permitErr.Error())
		repayTx, err = s.p.Repay(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewRepayRequest(s.pool, s.debt, quarter, InterestRateModeVariable, s.owner))
		s.Require().NoError(err)
		how = "repay (permit not swallowed)"
	}
	hash, err := repayTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "%s on allowance reverted", how)
	fee := new(big.Int)
	for _, r := range []*core.Receipt{approveReceipt, receipt} {
		fee.Add(fee, new(big.Int).Mul(r.EffectiveGasPrice, new(big.Int).SetUint64(r.GasUsed)))
	}
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{approveReceipt, receipt}})
	s.mu.Unlock()

	repays, err := ExtractRepays(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(repays, 1)
	s.Require().Zero(quarter.Cmp(repays[0].Amount))
	s.Require().True(repays[0].Repayer.Equal(s.owner))
	s.Require().False(repays[0].UseATokens)
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	allowance, err := s.erc.Allowance(s.ctx, after, erc20.NewAllowanceRequest(s.debt, s.owner, s.pool))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Sign())
	if nonceErr == nil {
		nonceAfter, err := e.Nonces(s.ctx, after, erc2612.NewNoncesRequest(s.debt, s.owner))
		s.Require().NoError(err)
		s.Require().Zero(nonce.Cmp(nonceAfter))
	}

	s.T().Logf("Pool %s Test37RepayWithPermitFallsBackToAllowance Result", s.pool)
	s.T().Logf("\tPool revision %d, token permit called by the Pool: %v, permit failure swallowed: %t", s.revision, probeErr, swallowed)
	s.T().Logf("\tapprove %s (%s), then permit signed by actor %s over domain %q v%s", approveHash, quarter, s.actor, domain.Name, domain.Version)
	if !swallowed {
		s.T().Logf("\trepayWithPermit reverted with the permit: %v", permitErr)
	}
	s.T().Logf("\tTx: %s via %s (block %d, gas %d/%d, fees %s)", hash, how, receipt.BlockNumber, receipt.GasUsed, repayTx.Gas(), fee)
	s.T().Logf("\tRepay(amount %s, useATokens %t), allowance %s, permit nonce %v (err %v)", repays[0].Amount, repays[0].UseATokens, allowance, nonce, nonceErr)
}
func (s *PoolSuite) Test38SupplyWithPermitExpiredReverts() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if s.permitDomain == nil {
		s.T().Skipf("debt asset %s has no ERC-2612 permit", s.debt)
	}
	e := erc2612.New(s.client)
	var head core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
	quarter := new(big.Int).Div(s.debtAmount, big.NewInt(4))
	nonce, err := e.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.debt, s.owner))
	s.Require().NoError(err)
	deadline := new(big.Int).SetUint64(head.Timestamp - 1)
	sig, err := erc2612.NewPermit(s.owner, s.pool, quarter, nonce, deadline).Sign(s.permitDomain, s.ownerKey)
	s.Require().NoError(err)

	signed, expiredErr := s.p.SupplyWithPermit(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSupplyWithPermitRequest(s.pool, s.debt, quarter, s.owner, 0, deadline, sig))
	s.Require().Nil(signed)
	s.Require().ErrorContains(expiredErr, "aavev3: supplyWithPermit: ")
	var rpcErr *rpc.ResponseError
	s.Require().ErrorAs(expiredErr, &rpcErr)
	s.Require().True(rpcErr.Reverted(), expiredErr.Error())

	onBehalf, err := erc2612.NewPermit(s.stranger, s.pool, quarter, nonce, new(big.Int).SetUint64(head.Timestamp+3600)).Sign(s.permitDomain, s.ownerKey)
	s.Require().NoError(err)
	signed, strangerErr := s.p.SupplyWithPermit(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSupplyWithPermitRequest(s.pool, s.debt, quarter, s.stranger, 0, new(big.Int).SetUint64(head.Timestamp+3600), onBehalf))
	s.Require().Nil(signed)
	s.Require().ErrorAs(strangerErr, &rpcErr)
	s.Require().True(rpcErr.Reverted(), strangerErr.Error())

	after, err := e.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.debt, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(nonce.Cmp(after))

	s.T().Logf("Pool %s Test38SupplyWithPermitExpiredReverts Result", s.pool)
	s.T().Logf("\texpired (deadline %s, head %d at %d): %v", deadline, head.Number, head.Timestamp, expiredErr)
	s.T().Logf("\tpermit names onBehalfOf %s as owner, but the Pool permits msg.sender: %v", s.stranger, strangerErr)
	s.T().Logf("\tnonce %s -> %s", nonce, after)
}

func (s *PoolSuite) Test39SupplyWithPermitMintsATokens() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	quarter := new(big.Int).Div(s.debtAmount, big.NewInt(4))
	aToken := s.debtReserve.ATokenAddress
	var head core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
	deadline := new(big.Int).SetUint64(head.Timestamp + 3600)
	e := erc2612.New(s.client)
	fee := new(big.Int)
	var receipts []*core.Receipt
	nonce := big.NewInt(0)
	var sig *types.Signature
	how := "permit"
	if s.permitDomain != nil {
		var err error
		nonce, err = e.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.debt, s.owner))
		s.Require().NoError(err)
		sig, err = erc2612.NewPermit(s.owner, s.pool, quarter, nonce, deadline).Sign(s.permitDomain, s.ownerKey)
		s.Require().NoError(err)
	} else {
		approveTx, err := s.erc.Approve(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(s.debt, s.pool, quarter))
		s.Require().NoError(err)
		approveHash, err := approveTx.Hash()
		s.Require().NoError(err)
		approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(approveReceipt.Status, "approve reverted")
		fee.Add(fee, new(big.Int).Mul(approveReceipt.EffectiveGasPrice, new(big.Int).SetUint64(approveReceipt.GasUsed)))
		receipts = append(receipts, approveReceipt)
		sig, err = erc2612.NewPermit(s.owner, s.pool, quarter, nonce, deadline).Sign(eip712.NewDomain("not the token", "1", nil, s.debt, nil), s.ownerKey)
		s.Require().NoError(err)
		how = "allowance " + approveHash.String()
	}

	supplyTx, err := s.p.SupplyWithPermit(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewSupplyWithPermitRequest(s.pool, s.debt, quarter, s.owner, 7, deadline, sig))
	if errors.Is(err, ErrSupplyCapExceeded) {
		s.debtCapped = true
		s.T().Skipf("debt asset %s is at its supply cap on this market: %v", s.debt, err)
	}
	if s.permitDomain == nil && s.revision < 4 && err != nil {
		var rpcErr *rpc.ResponseError
		s.Require().ErrorAs(err, &rpcErr)
		s.Require().True(rpcErr.Reverted(), err.Error())
		how += ", supplyWithPermit reverted with the permit (revision " + fmt.Sprint(s.revision) + "): " + err.Error()
		supplyTx, err = s.p.Supply(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewSupplyRequest(s.pool, s.debt, quarter, s.owner, 7))
	}
	s.Require().NoError(err)
	hash, err := supplyTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "supplyWithPermit reverted")
	fee.Add(fee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: append(receipts, receipt)})
	s.mu.Unlock()

	supplies, err := ExtractSupplies(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(supplies, 1)
	s.Require().True(supplies[0].Contract.Equal(s.pool))
	s.Require().True(supplies[0].Reserve.Equal(s.debt))
	s.Require().True(supplies[0].User.Equal(s.owner))
	s.Require().True(supplies[0].OnBehalfOf.Equal(s.owner))
	s.Require().Zero(quarter.Cmp(supplies[0].Amount))
	s.Require().Equal(uint16(7), supplies[0].ReferralCode)
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	var paid *erc20.TransferEvent
	for i := range transfers {
		if transfers[i].Contract.Equal(s.debt) {
			paid = &transfers[i]
		}
	}
	s.Require().NotNil(paid, "no underlying Transfer")
	s.Require().True(paid.From.Equal(s.owner))
	s.Require().True(paid.To.Equal(aToken))
	s.Require().Zero(quarter.Cmp(paid.Value))

	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	aBefore, err := s.erc.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(aToken, s.owner))
	s.Require().NoError(err)
	aAfter, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(aToken, s.owner))
	s.Require().NoError(err)
	minted := new(big.Int).Sub(aAfter, aBefore)
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	reserve, err := s.p.GetReserveData(s.ctx, after, NewGetReserveDataRequest(s.pool, s.debt))
	s.Require().NoError(err)
	scaledData, err := s.scaled.EncodeCall(s.owner)
	s.Require().NoError(err)
	scaledBeforeOut, err := bind.Call(s.ctx, s.client, before, aToken, scaledData)
	s.Require().NoError(err)
	scaledAfterOut, err := bind.Call(s.ctx, s.client, after, aToken, scaledData)
	s.Require().NoError(err)
	scaledBefore, err := s.scaled.DecodeSingleReturn[*big.Int](scaledBeforeOut)
	s.Require().NoError(err)
	scaledAfter, err := s.scaled.DecodeSingleReturn[*big.Int](scaledAfterOut)
	s.Require().NoError(err)
	floor, rem := new(big.Int).DivMod(new(big.Int).Mul(quarter, ray), reserve.LiquidityIndex, new(big.Int))
	ceil := new(big.Int).Set(floor)
	if rem.Sign() > 0 {
		ceil.Add(ceil, big.NewInt(1))
	}
	scaledMinted := new(big.Int).Sub(scaledAfter, scaledBefore)
	s.Require().True(scaledMinted.Cmp(floor) == 0 || scaledMinted.Cmp(ceil) == 0, "scaled aToken +%s, want %s or %s", scaledMinted, floor, ceil)
	low := new(big.Int).Div(new(big.Int).Mul(scaledAfter, reserve.LiquidityIndex), ray)
	s.Require().True(aAfter.Cmp(low) >= 0 && aAfter.Cmp(new(big.Int).Add(low, big.NewInt(1))) <= 0, "aToken %s, scaled %s x index gives %s", aAfter, scaledAfter, low)
	allowance, err := s.erc.Allowance(s.ctx, after, erc20.NewAllowanceRequest(s.debt, s.owner, s.pool))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Sign())
	nonceAfter := nonce
	if s.permitDomain != nil {
		nonceAfter, err = e.Nonces(s.ctx, after, erc2612.NewNoncesRequest(s.debt, s.owner))
		s.Require().NoError(err)
		s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(1)).Cmp(nonceAfter))
	}
	s.debtSupplied = quarter

	s.T().Logf("Pool %s Test39SupplyWithPermitMintsATokens Result", s.pool)
	s.T().Logf("\tvia %s, deadline %s", how, deadline)
	s.T().Logf("\tTx: %s (block %d, gas %d/%d, fees %s)", hash, receipt.BlockNumber, receipt.GasUsed, supplyTx.Gas(), fee)
	s.T().Logf("\tSupply(reserve %s, user %s, onBehalfOf %s, amount %s, referral %d), Transfer %s -> %s %s", supplies[0].Reserve, supplies[0].User, supplies[0].OnBehalfOf, supplies[0].Amount, supplies[0].ReferralCode, paid.From, paid.To, paid.Value)
	s.T().Logf("\taToken %s %s -> %s (+%s), allowance %s, nonce %s -> %s", aToken, aBefore, aAfter, minted, allowance, nonce, nonceAfter)
	s.T().Logf("\tliquidityIndex %s, scaled aToken %s -> %s (+%s, floor %s ceil %s): %s supplied reads back as %s", reserve.LiquidityIndex, scaledBefore, scaledAfter, scaledMinted, floor, ceil, quarter, minted)
}

func (s *PoolSuite) Test40CallRepayWithATokensQuotes() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if s.debtCapped {
		s.T().Skipf("debt asset %s is at its supply cap, no aTokens to repay with", s.debt)
	}
	s.Require().NotNil(s.debtSupplied, "Test39 did not supply the debt asset")
	aToken := s.debtReserve.ATokenAddress
	var head core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
	pinned := bind.NewCallOptions().WithFrom(s.owner).WithBlock(encoding.Hex.EncodeUint64(head.Number))
	half := new(big.Int).Div(s.debtSupplied, big.NewInt(2))

	quote, err := s.p.CallRepayWithATokens(s.ctx, pinned, NewRepayWithATokensRequest(s.pool, s.debt, half, InterestRateModeVariable))
	s.Require().NoError(err)
	s.Require().Zero(half.Cmp(quote))
	maxQuote, err := s.p.CallRepayWithATokens(s.ctx, pinned, NewRepayWithATokensRequest(s.pool, s.debt, MaxAmount(), InterestRateModeVariable))
	s.Require().NoError(err)
	aBalance, err := s.erc.BalanceOf(s.ctx, pinned, erc20.NewBalanceOfRequest(aToken, s.owner))
	s.Require().NoError(err)
	debt, err := s.erc.BalanceOf(s.ctx, pinned, erc20.NewBalanceOfRequest(s.debtVariable, s.owner))
	s.Require().NoError(err)
	want := aBalance
	if debt.Cmp(want) < 0 {
		want = debt
	}
	s.Require().LessOrEqual(new(big.Int).Sub(maxQuote, want).CmpAbs(big.NewInt(1)), 0, "callRepayWithATokens(max) %s, min(aToken %s, debt %s)", maxQuote, aBalance, debt)

	stranger, err := s.p.CallRepayWithATokens(s.ctx, bind.NewCallOptions().WithFrom(s.stranger).WithBlock(encoding.Hex.EncodeUint64(head.Number)), NewRepayWithATokensRequest(s.pool, s.debt, half, InterestRateModeVariable))
	s.Require().Nil(stranger)
	s.Require().ErrorIs(err, ErrNoDebtOfSelectedType)

	s.T().Logf("Pool %s Test40CallRepayWithATokensQuotes Result", s.pool)
	s.T().Logf("\tblock %d: quote(%s) %s, quote(max) %s = min(aToken %s, debt %s)", head.Number, half, quote, maxQuote, aBalance, debt)
	s.T().Logf("\tstranger %s without debt: %v", s.stranger, err)
}

func (s *PoolSuite) Test41RepayWithATokensPartially() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if !s.reborrowed {
		s.T().Skip("Test31 did not borrow again, so there is no debt for the repay paths")
	}
	if s.debtCapped {
		s.T().Skipf("debt asset %s is at its supply cap, no aTokens to repay with", s.debt)
	}
	s.Require().NotNil(s.debtSupplied, "Test39 did not supply the debt asset")
	aToken := s.debtReserve.ATokenAddress
	half := new(big.Int).Div(s.debtSupplied, big.NewInt(2))

	repayTx, err := s.p.RepayWithATokens(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewRepayWithATokensRequest(s.pool, s.debt, half, InterestRateModeVariable))
	s.Require().NoError(err)
	hash, err := repayTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "repayWithATokens reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{receipt}})
	s.mu.Unlock()

	repays, err := ExtractRepays(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(repays, 1)
	s.Require().True(repays[0].Reserve.Equal(s.debt))
	s.Require().True(repays[0].User.Equal(s.owner))
	s.Require().True(repays[0].Repayer.Equal(s.owner))
	s.Require().Zero(half.Cmp(repays[0].Amount))
	s.Require().True(repays[0].UseATokens)
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	for i := range transfers {
		s.Require().False(transfers[i].Contract.Equal(s.debt) && transfers[i].From.Equal(s.owner), "underlying left the owner: %s -> %s %s", transfers[i].From, transfers[i].To, transfers[i].Value)
	}

	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	cashBefore, err := s.erc.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.debt, s.owner))
	s.Require().NoError(err)
	cashAfter, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.debt, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(cashBefore.Cmp(cashAfter))

	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	reserve, err := s.p.GetReserveData(s.ctx, after, NewGetReserveDataRequest(s.pool, s.debt))
	s.Require().NoError(err)
	scaledData, err := s.scaled.EncodeCall(s.owner)
	s.Require().NoError(err)
	var burned [2]*big.Int
	var bounds [2][2]*big.Int
	for i, c := range []struct {
		token *types.Address
		index *big.Int
	}{{s.debtVariable, reserve.VariableBorrowIndex}, {aToken, reserve.LiquidityIndex}} {
		beforeOut, err := bind.Call(s.ctx, s.client, before, c.token, scaledData)
		s.Require().NoError(err)
		afterOut, err := bind.Call(s.ctx, s.client, after, c.token, scaledData)
		s.Require().NoError(err)
		scaledBefore, err := s.scaled.DecodeSingleReturn[*big.Int](beforeOut)
		s.Require().NoError(err)
		scaledAfter, err := s.scaled.DecodeSingleReturn[*big.Int](afterOut)
		s.Require().NoError(err)
		floor, rem := new(big.Int).DivMod(new(big.Int).Mul(half, ray), c.index, new(big.Int))
		ceil := new(big.Int).Set(floor)
		if rem.Sign() > 0 {
			ceil.Add(ceil, big.NewInt(1))
		}
		burned[i] = new(big.Int).Sub(scaledBefore, scaledAfter)
		bounds[i] = [2]*big.Int{floor, ceil}
		s.Require().True(burned[i].Cmp(floor) == 0 || burned[i].Cmp(ceil) == 0, "%s scaled -%s, want %s or %s", c.token, burned[i], floor, ceil)
	}
	d, err := s.p.GetUserAccountData(s.ctx, after, NewGetUserAccountDataRequest(s.pool, s.owner))
	s.Require().NoError(err)
	s.Require().Positive(d.HealthFactor.Cmp(new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)))

	s.T().Logf("Pool %s Test41RepayWithATokensPartially Result", s.pool)
	s.T().Logf("\tTx: %s (block %d, gas %d/%d, fee %s)", hash, receipt.BlockNumber, receipt.GasUsed, repayTx.Gas(), fee)
	s.T().Logf("\tRepay(user %s, repayer %s, amount %s, useATokens %t), cash %s unchanged", repays[0].User, repays[0].Repayer, repays[0].Amount, repays[0].UseATokens, cashAfter)
	s.T().Logf("\tscaled debt -%s (floor %s ceil %s, borrowIndex %s)", burned[0], bounds[0][0], bounds[0][1], reserve.VariableBorrowIndex)
	s.T().Logf("\tscaled aToken -%s (floor %s ceil %s, liquidityIndex %s), hf %s", burned[1], bounds[1][0], bounds[1][1], reserve.LiquidityIndex, d.HealthFactor)
}

func (s *PoolSuite) Test42RepayWithATokensMaxUsesWholeBalance() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if !s.reborrowed {
		s.T().Skip("Test31 did not borrow again, so there is no debt for the repay paths")
	}
	if s.debtCapped {
		s.T().Skipf("debt asset %s is at its supply cap, no aTokens to repay with", s.debt)
	}
	aToken := s.debtReserve.ATokenAddress
	repayTx, err := s.p.RepayWithATokens(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewRepayWithATokensRequest(s.pool, s.debt, MaxAmount(), InterestRateModeVariable))
	s.Require().NoError(err)
	hash, err := repayTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "repayWithATokens(max) reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{receipt}})
	s.mu.Unlock()

	repays, err := ExtractRepays(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(repays, 1)
	s.Require().True(repays[0].UseATokens)
	s.Require().Positive(repays[0].Amount.Sign())

	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	aBefore, err := s.erc.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(aToken, s.owner))
	s.Require().NoError(err)
	aAfter, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(aToken, s.owner))
	s.Require().NoError(err)
	debtBefore, err := s.erc.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.debtVariable, s.owner))
	s.Require().NoError(err)
	debtAfter, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.debtVariable, s.owner))
	s.Require().NoError(err)
	s.Require().True(aAfter.Sign() == 0 || debtAfter.Sign() == 0, "aToken %s and debt %s both left", aAfter, debtAfter)
	if aAfter.Sign() == 0 {
		s.Require().GreaterOrEqual(repays[0].Amount.Cmp(aBefore), 0, "repaid %s, aToken before %s", repays[0].Amount, aBefore)
	} else {
		s.Require().GreaterOrEqual(repays[0].Amount.Cmp(debtBefore), 0, "repaid %s, debt before %s", repays[0].Amount, debtBefore)
	}

	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	reserve, err := s.p.GetReserveData(s.ctx, after, NewGetReserveDataRequest(s.pool, s.debt))
	s.Require().NoError(err)
	scaledData, err := s.scaled.EncodeCall(s.owner)
	s.Require().NoError(err)
	beforeOut, err := bind.Call(s.ctx, s.client, before, s.debtVariable, scaledData)
	s.Require().NoError(err)
	afterOut, err := bind.Call(s.ctx, s.client, after, s.debtVariable, scaledData)
	s.Require().NoError(err)
	scaledBefore, err := s.scaled.DecodeSingleReturn[*big.Int](beforeOut)
	s.Require().NoError(err)
	scaledAfter, err := s.scaled.DecodeSingleReturn[*big.Int](afterOut)
	s.Require().NoError(err)
	floor, rem := new(big.Int).DivMod(new(big.Int).Mul(repays[0].Amount, ray), reserve.VariableBorrowIndex, new(big.Int))
	ceil := new(big.Int).Set(floor)
	if rem.Sign() > 0 {
		ceil.Add(ceil, big.NewInt(1))
	}
	burned := new(big.Int).Sub(scaledBefore, scaledAfter)
	s.Require().True(burned.Cmp(floor) == 0 || burned.Cmp(ceil) == 0 || scaledAfter.Sign() == 0, "scaled debt -%s, want %s or %s", burned, floor, ceil)
	aScaledOut, err := bind.Call(s.ctx, s.client, after, aToken, scaledData)
	s.Require().NoError(err)
	aScaled, err := s.scaled.DecodeSingleReturn[*big.Int](aScaledOut)
	s.Require().NoError(err)
	if debtAfter.Sign() > 0 {
		s.Require().Zero(aScaled.Sign(), "scaled aToken %s left while debt %s remains", aScaled, debtAfter)
	}
	disabled, err := ExtractReserveUsedAsCollateralDisabled(receipt.Logs)
	s.Require().NoError(err)

	s.T().Logf("Pool %s Test42RepayWithATokensMaxUsesWholeBalance Result", s.pool)
	s.T().Logf("\tTx: %s (block %d, gas %d/%d, fee %s)", hash, receipt.BlockNumber, receipt.GasUsed, repayTx.Gas(), fee)
	s.T().Logf("\tRepay(amount %s, useATokens %t)", repays[0].Amount, repays[0].UseATokens)
	s.T().Logf("\taToken %s -> %s (scaled %s), debt %s -> %s, scaled debt %s -> %s (-%s, floor %s ceil %s)", aBefore, aAfter, aScaled, debtBefore, debtAfter, scaledBefore, scaledAfter, burned, floor, ceil)
	for i := range disabled {
		s.T().Logf("\tReserveUsedAsCollateralDisabled(reserve %s, user %s)", disabled[i].Reserve, disabled[i].User)
	}
}

func (s *PoolSuite) Test43RepayWithATokensWithoutBalanceReverts() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	aToken := s.debtReserve.ATokenAddress
	var head core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
	pinned := bind.NewCallOptions().WithFrom(s.owner).WithBlock(encoding.Hex.EncodeUint64(head.Number))
	aBalance, err := s.erc.BalanceOf(s.ctx, pinned, erc20.NewBalanceOfRequest(aToken, s.owner))
	s.Require().NoError(err)
	debt, err := s.erc.BalanceOf(s.ctx, pinned, erc20.NewBalanceOfRequest(s.debtVariable, s.owner))
	s.Require().NoError(err)

	quote, err := s.p.CallRepayWithATokens(s.ctx, pinned, NewRepayWithATokensRequest(s.pool, s.debt, MaxAmount(), InterestRateModeVariable))
	s.Require().Nil(quote)
	s.Require().ErrorContains(err, "aavev3: callRepayWithATokens: ")
	if debt.Sign() == 0 {
		s.Require().ErrorIs(err, ErrNoDebtOfSelectedType)
	} else {
		s.Require().Zero(aBalance.Sign())
		s.Require().ErrorIs(err, ErrInvalidBurnAmount)
	}
	signed, sendErr := s.p.RepayWithATokens(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRepayWithATokensRequest(s.pool, s.debt, MaxAmount(), InterestRateModeVariable))
	s.Require().Nil(signed)
	s.Require().ErrorContains(sendErr, "aavev3: repayWithATokens: ")

	s.T().Logf("Pool %s Test43RepayWithATokensWithoutBalanceReverts Result", s.pool)
	s.T().Logf("\tblock %d: aToken %s, debt %s", head.Number, aBalance, debt)
	s.T().Logf("\tcallRepayWithATokens(max): %v", err)
	s.T().Logf("\trepayWithATokens(max): %v", sendErr)
}

func (s *PoolSuite) Test44RepayRemainingDebt() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if !s.reborrowed {
		s.T().Skip("Test31 did not borrow again, so there is no debt for the repay paths")
	}
	debt, err := s.erc.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.debtVariable, s.owner))
	s.Require().NoError(err)
	if debt.Sign() == 0 {
		s.T().Logf("Pool %s Test44RepayRemainingDebt Result", s.pool)
		s.T().Logf("\tno debt left after the aToken repay")
		return
	}
	approveTx, err := s.erc.Approve(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(s.debt, s.pool, MaxAmount()))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve reverted")
	repayTx, err := s.p.Repay(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewRepayRequest(s.pool, s.debt, MaxAmount(), InterestRateModeVariable, s.owner))
	s.Require().NoError(err)
	hash, err := repayTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "repay max reverted")
	fee := new(big.Int)
	for _, r := range []*core.Receipt{approveReceipt, receipt} {
		fee.Add(fee, new(big.Int).Mul(r.EffectiveGasPrice, new(big.Int).SetUint64(r.GasUsed)))
	}
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{approveReceipt, receipt}})
	s.mu.Unlock()

	repays, err := ExtractRepays(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(repays, 1)
	s.Require().False(repays[0].UseATokens)
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	debtAfter, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.debtVariable, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(debtAfter.Sign())
	d, err := s.p.GetUserAccountData(s.ctx, after, NewGetUserAccountDataRequest(s.pool, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(d.TotalDebtBase.Sign())

	s.T().Logf("Pool %s Test44RepayRemainingDebt Result", s.pool)
	s.T().Logf("\tapprove %s, Tx: %s (block %d, fees %s)", approveHash, hash, receipt.BlockNumber, fee)
	s.T().Logf("\tRepay(amount %s) cleared debt %s, hf %s", repays[0].Amount, debt, d.HealthFactor)
}

func (s *PoolSuite) Test45DisableCollateral() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if !s.supplied {
		s.T().Skip("Test15 did not supply collateral")
	}
	collateralTx, err := s.p.SetUserUseReserveAsCollateral(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewSetUserUseReserveAsCollateralRequest(s.pool, s.wrapped, false))
	s.Require().NoError(err)
	hash, err := collateralTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "disable reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{receipt}})
	s.mu.Unlock()

	disabled, err := ExtractReserveUsedAsCollateralDisabled(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(disabled, 1)
	s.Require().True(disabled[0].Contract.Equal(s.pool))
	s.Require().True(disabled[0].Reserve.Equal(s.wrapped))
	s.Require().True(disabled[0].User.Equal(s.owner))
	enabled, err := ExtractReserveUsedAsCollateralEnabled(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(enabled)

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	d, err := s.p.GetUserAccountData(s.ctx, at, NewGetUserAccountDataRequest(s.pool, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(d.TotalCollateralBase.Sign())
	s.Require().Zero(d.AvailableBorrowsBase.Sign())
	s.Require().Zero(d.HealthFactor.Cmp(MaxAmount()))
	aBalance, err := s.erc.BalanceOf(s.ctx, at, erc20.NewBalanceOfRequest(s.wrappedAToken, s.owner))
	s.Require().NoError(err)
	s.Require().Positive(aBalance.Sign())

	borrow, err := s.p.Borrow(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewBorrowRequest(s.pool, s.debt, s.debtAmount, InterestRateModeVariable, 0, s.owner))
	s.Require().Nil(borrow)
	s.Require().True(errors.Is(err, ErrCollateralBalanceIsZero) || errors.Is(err, ErrLtvValidationFailed), err.Error())

	s.T().Logf("Pool %s Test45DisableCollateral Result", s.pool)
	s.T().Logf("\tTx: %s (block %d, gas %d/%d, fee %s)", hash, receipt.BlockNumber, receipt.GasUsed, collateralTx.Gas(), fee)
	s.T().Logf("\tReserveUsedAsCollateralDisabled(reserve %s, user %s), aToken kept %s, collateral %s", disabled[0].Reserve, disabled[0].User, aBalance, d.TotalCollateralBase)
	s.T().Logf("\tborrow without collateral: %v", err)
}

func (s *PoolSuite) Test46EnableCollateral() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if !s.supplied {
		s.T().Skip("Test15 did not supply collateral")
	}
	collateralTx, err := s.p.SetUserUseReserveAsCollateral(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewSetUserUseReserveAsCollateralRequest(s.pool, s.wrapped, true))
	s.Require().NoError(err)
	hash, err := collateralTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "enable reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{receipt}})
	s.mu.Unlock()

	enabled, err := ExtractReserveUsedAsCollateralEnabled(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(enabled, 1)
	s.Require().True(enabled[0].Reserve.Equal(s.wrapped))
	s.Require().True(enabled[0].User.Equal(s.owner))

	d, err := s.p.GetUserAccountData(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewGetUserAccountDataRequest(s.pool, s.owner))
	s.Require().NoError(err)
	s.Require().Positive(d.TotalCollateralBase.Sign())
	s.Require().Positive(d.AvailableBorrowsBase.Sign())

	s.T().Logf("Pool %s Test46EnableCollateral Result", s.pool)
	s.T().Logf("\tTx: %s (block %d, gas %d/%d, fee %s), collateral %s available %s", hash, receipt.BlockNumber, receipt.GasUsed, collateralTx.Gas(), fee, d.TotalCollateralBase, d.AvailableBorrowsBase)
}

func (s *PoolSuite) Test47CollateralToggleOnUnheldReserveReverts() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	unlisted, err := s.p.SetUserUseReserveAsCollateral(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetUserUseReserveAsCollateralRequest(s.pool, s.stranger, true))
	s.Require().Nil(unlisted)
	s.Require().ErrorContains(err, "aavev3: setUserUseReserveAsCollateral: ")
	var rpcErr *rpc.ResponseError
	s.Require().ErrorAs(err, &rpcErr)
	s.Require().True(rpcErr.Reverted(), err.Error())
	unlistedErr := err

	s.T().Logf("Pool %s Test47CollateralToggleOnUnheldReserveReverts Result", s.pool)
	s.T().Logf("\tunlisted %s: %v", s.stranger, unlistedErr)
	if s.debt.Equal(s.wrapped) {
		s.T().Logf("\tdebt asset is the collateral asset, no unheld listed reserve to toggle")
		return
	}
	unheld, err := s.p.SetUserUseReserveAsCollateral(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetUserUseReserveAsCollateralRequest(s.pool, s.debt, true))
	s.Require().Nil(unheld)
	s.Require().True(errors.Is(err, ErrUnderlyingBalanceZero) || errors.Is(err, ErrUserInIsolationModeOrLtvZero), err.Error())
	s.T().Logf("\tunheld %s: %v", s.debt, err)
}

func (s *PoolSuite) Test48WithdrawPartiallyToActor() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if !s.supplied {
		s.T().Skip("Test15 did not supply collateral")
	}
	half := new(big.Int).Div(s.collateralAmount, big.NewInt(2))
	var head core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
	quote, err := s.p.CallWithdraw(s.ctx, bind.NewCallOptions().WithFrom(s.owner).WithBlock(encoding.Hex.EncodeUint64(head.Number)), NewWithdrawRequest(s.pool, s.wrapped, half, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(half.Cmp(quote))

	withdrawTx, err := s.p.Withdraw(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewWithdrawRequest(s.pool, s.wrapped, half, s.actor))
	s.Require().NoError(err)
	hash, err := withdrawTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "withdraw reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{receipt}})
	s.mu.Unlock()

	withdraws, err := ExtractWithdraws(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdraws, 1)
	s.Require().True(withdraws[0].Contract.Equal(s.pool))
	s.Require().True(withdraws[0].Reserve.Equal(s.wrapped))
	s.Require().True(withdraws[0].User.Equal(s.owner))
	s.Require().True(withdraws[0].To.Equal(s.actor))
	s.Require().Zero(half.Cmp(withdraws[0].Amount))
	disabled, err := ExtractReserveUsedAsCollateralDisabled(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(disabled)

	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	var sent *erc20.TransferEvent
	for i := range transfers {
		if transfers[i].Contract.Equal(s.wrapped) {
			sent = &transfers[i]
		}
	}
	s.Require().NotNil(sent, "no underlying Transfer")
	s.Require().True(sent.From.Equal(s.wrappedAToken))
	s.Require().True(sent.To.Equal(s.actor))
	s.Require().Zero(half.Cmp(sent.Value))

	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	actorBefore, err := s.erc.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.wrapped, s.actor))
	s.Require().NoError(err)
	actorAfter, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.wrapped, s.actor))
	s.Require().NoError(err)
	ownerBefore, err := s.erc.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.wrapped, s.owner))
	s.Require().NoError(err)
	ownerAfter, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.wrapped, s.owner))
	s.Require().NoError(err)
	aBefore, err := s.erc.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.wrappedAToken, s.owner))
	s.Require().NoError(err)
	aAfter, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.wrappedAToken, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(half.Cmp(new(big.Int).Sub(actorAfter, actorBefore)))
	s.Require().Zero(ownerBefore.Cmp(ownerAfter))

	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	reserve, err := s.p.GetReserveData(s.ctx, after, NewGetReserveDataRequest(s.pool, s.wrapped))
	s.Require().NoError(err)
	scaledData, err := s.scaled.EncodeCall(s.owner)
	s.Require().NoError(err)
	scaledBeforeOut, err := bind.Call(s.ctx, s.client, before, s.wrappedAToken, scaledData)
	s.Require().NoError(err)
	scaledAfterOut, err := bind.Call(s.ctx, s.client, after, s.wrappedAToken, scaledData)
	s.Require().NoError(err)
	scaledBefore, err := s.scaled.DecodeSingleReturn[*big.Int](scaledBeforeOut)
	s.Require().NoError(err)
	scaledAfter, err := s.scaled.DecodeSingleReturn[*big.Int](scaledAfterOut)
	s.Require().NoError(err)
	floor, rem := new(big.Int).DivMod(new(big.Int).Mul(half, ray), reserve.LiquidityIndex, new(big.Int))
	ceil := new(big.Int).Set(floor)
	if rem.Sign() > 0 {
		ceil.Add(ceil, big.NewInt(1))
	}
	burned := new(big.Int).Sub(scaledBefore, scaledAfter)
	s.Require().True(burned.Cmp(floor) == 0 || burned.Cmp(ceil) == 0, "scaled aToken -%s, want %s or %s", burned, floor, ceil)

	s.T().Logf("Pool %s Test48WithdrawPartiallyToActor Result", s.pool)
	s.T().Logf("\tcallWithdraw quote %s at block %d", quote, head.Number)
	s.T().Logf("\tTx: %s (block %d, gas %d/%d, fee %s)", hash, receipt.BlockNumber, receipt.GasUsed, withdrawTx.Gas(), fee)
	s.T().Logf("\tWithdraw(reserve %s, user %s, to %s, amount %s)", withdraws[0].Reserve, withdraws[0].User, withdraws[0].To, withdraws[0].Amount)
	s.T().Logf("\tactor underlying %s -> %s, owner underlying %s -> %s, owner aToken %s -> %s (interest-inclusive)", actorBefore, actorAfter, ownerBefore, ownerAfter, aBefore, aAfter)
	s.T().Logf("\tliquidityIndex %s, scaled aToken %s -> %s (-%s, floor %s ceil %s)", reserve.LiquidityIndex, scaledBefore, scaledAfter, burned, floor, ceil)
}

func (s *PoolSuite) Test49CallWithdrawMaxQuotesBalance() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	var head core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
	pinned := bind.NewCallOptions().WithFrom(s.owner).WithBlock(encoding.Hex.EncodeUint64(head.Number))
	quote, err := s.p.CallWithdraw(s.ctx, pinned, NewWithdrawRequest(s.pool, s.wrapped, MaxAmount(), s.owner))
	s.Require().NoError(err)
	balance, err := s.erc.BalanceOf(s.ctx, pinned, erc20.NewBalanceOfRequest(s.wrappedAToken, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(balance.Cmp(quote), "callWithdraw(max) %s, aToken %s", quote, balance)

	above, err := s.p.CallWithdraw(s.ctx, pinned, NewWithdrawRequest(s.pool, s.wrapped, new(big.Int).Add(balance, big.NewInt(1)), s.owner))
	s.Require().Nil(above)
	s.Require().ErrorIs(err, ErrNotEnoughAvailableUserBalance)

	s.T().Logf("Pool %s Test49CallWithdrawMaxQuotesBalance Result", s.pool)
	s.T().Logf("\tblock %d: callWithdraw(max) %s == aToken %s; balance+1: %v", head.Number, quote, balance, err)
}

func (s *PoolSuite) Test50WithdrawMaxDisablesCollateral() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	if !s.supplied {
		s.T().Skip("Test15 did not supply collateral")
	}
	withdrawTx, err := s.p.Withdraw(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewWithdrawRequest(s.pool, s.wrapped, MaxAmount(), s.owner))
	s.Require().NoError(err)
	hash, err := withdrawTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "withdraw max reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.txs = append(s.txs, poolTx{Step: s.T().Name()[strings.LastIndex(s.T().Name(), "/")+1:], Hash: hash, Receipts: []*core.Receipt{receipt}})
	s.mu.Unlock()

	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	aBefore, err := s.erc.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.wrappedAToken, s.owner))
	s.Require().NoError(err)

	withdraws, err := ExtractWithdraws(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdraws, 1)
	s.Require().True(withdraws[0].To.Equal(s.owner))
	s.Require().GreaterOrEqual(withdraws[0].Amount.Cmp(aBefore), 0)
	disabled, err := ExtractReserveUsedAsCollateralDisabled(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(disabled, 1)
	s.Require().True(disabled[0].Reserve.Equal(s.wrapped))
	s.Require().True(disabled[0].User.Equal(s.owner))

	ownerBefore, err := s.erc.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.wrapped, s.owner))
	s.Require().NoError(err)
	ownerAfter, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.wrapped, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(withdraws[0].Amount.Cmp(new(big.Int).Sub(ownerAfter, ownerBefore)))

	aAfter, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.wrappedAToken, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(aAfter.Sign())
	scaledData, err := s.scaled.EncodeCall(s.owner)
	s.Require().NoError(err)
	scaledOut, err := bind.Call(s.ctx, s.client, after, s.wrappedAToken, scaledData)
	s.Require().NoError(err)
	scaled, err := s.scaled.DecodeSingleReturn[*big.Int](scaledOut)
	s.Require().NoError(err)
	s.Require().Zero(scaled.Sign())

	d, err := s.p.GetUserAccountData(s.ctx, after, NewGetUserAccountDataRequest(s.pool, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(d.TotalCollateralBase.Sign())
	s.Require().Zero(d.TotalDebtBase.Sign())
	s.Require().Zero(d.AvailableBorrowsBase.Sign())
	s.Require().Zero(d.CurrentLiquidationThreshold.Sign())
	s.Require().Zero(d.LTV.Sign())
	s.Require().Zero(d.HealthFactor.Cmp(MaxAmount()))

	s.T().Logf("Pool %s Test50WithdrawMaxDisablesCollateral Result", s.pool)
	s.T().Logf("\tTx: %s (block %d, gas %d/%d, fee %s)", hash, receipt.BlockNumber, receipt.GasUsed, withdrawTx.Gas(), fee)
	s.T().Logf("\tWithdraw(to %s, amount %s), aToken %s -> %s (scaled %s), underlying %s -> %s", withdraws[0].To, withdraws[0].Amount, aBefore, aAfter, scaled, ownerBefore, ownerAfter)
	s.T().Logf("\tReserveUsedAsCollateralDisabled(reserve %s, user %s), account collateral %s debt %s hf %s", disabled[0].Reserve, disabled[0].User, d.TotalCollateralBase, d.TotalDebtBase, d.HealthFactor)
}

func (s *PoolSuite) Test51WithdrawAfterEmptyMapsNotEnoughBalance() {
	if !s.Write {
		s.T().Skip("no write plan for this market")
	}
	signed, err := s.p.Withdraw(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewWithdrawRequest(s.pool, s.wrapped, big.NewInt(1), s.owner))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, ErrNotEnoughAvailableUserBalance)
	oneErr := err

	all, err := s.p.CallWithdraw(s.ctx, bind.NewCallOptions().WithFrom(s.owner), NewWithdrawRequest(s.pool, s.wrapped, MaxAmount(), s.owner))
	s.Require().Nil(all)
	s.Require().ErrorIs(err, ErrInvalidAmount)

	s.T().Logf("Pool %s Test51WithdrawAfterEmptyMapsNotEnoughBalance Result", s.pool)
	s.T().Logf("\twithdraw 1: %v", oneErr)
	s.T().Logf("\tcallWithdraw max: %v", err)
}
