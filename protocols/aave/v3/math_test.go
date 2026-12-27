package v3

import (
	"context"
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
	"github.com/ninja-protocol-labs/go-evmkit/protocols/weth"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type MathSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	PoolHex             string
	FaucetHex           string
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
	fundHash *types.Hash

	pool    *types.Address
	oracle  *types.Address
	faucet  *types.Address
	wrapped *types.Address
	debt    *types.Address

	revision uint64

	collateralAmount *big.Int
	debtAmount       *big.Int
	debtUnit         *big.Int

	p   *Pool
	o   *Oracle
	a   *AToken
	w   *weth.WETH
	erc *erc20.ERC20

	mu       *sync.Mutex
	totalFee *big.Int
}

func TestMathSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Aave.V3.Pool == "" || c.Addresses.Protocol.Aave.V3.WrappedNative == "" || c.Addresses.Protocol.Aave.V3.DebtAsset == "" {
		t.Skip("testenv: no Aave V3 test market configured for this network")
	}

	suite.Run(t, &MathSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		PoolHex:             c.Addresses.Protocol.Aave.V3.Pool,
		FaucetHex:           c.Addresses.Protocol.Aave.V3.Faucet,
		WrappedNativeHex:    c.Addresses.Protocol.Aave.V3.WrappedNative,
		DebtAssetHex:        c.Addresses.Protocol.Aave.V3.DebtAsset,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             20 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
	})
}

func (s *MathSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.p = NewPool(s.client)
	s.o = NewOracle(s.client)
	s.a = NewAToken(s.client)
	s.w = weth.New(s.client)
	s.erc = erc20.New(s.client)

	s.mu = &sync.Mutex{}
	s.totalFee = big.NewInt(0)

	actorKey, err := types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.actorKey = actorKey
	s.actor = core.PubkeyToAddress(actorKey.PublicKey())

	ownerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.ownerKey = ownerKey
	s.owner = core.PubkeyToAddress(ownerKey.PublicKey())

	s.pool, err = types.NewAddressFromHex(s.PoolHex)
	s.Require().NoError(err)
	s.wrapped, err = types.NewAddressFromHex(s.WrappedNativeHex)
	s.Require().NoError(err)
	s.debt, err = types.NewAddressFromHex(s.DebtAssetHex)
	s.Require().NoError(err)
	if s.FaucetHex != "" {
		s.faucet, err = types.NewAddressFromHex(s.FaucetHex)
		s.Require().NoError(err)
	}

	s.revision, err = s.p.GetRevision(s.ctx, nil, NewGetRevisionRequest(s.pool))
	s.Require().NoError(err)
	provider, err := s.p.GetAddressesProvider(s.ctx, nil, NewGetAddressesProviderRequest(s.pool))
	s.Require().NoError(err)
	s.oracle, err = NewPoolAddressesProvider(s.client).GetPriceOracle(s.ctx, nil, NewAddressesProviderRequest(provider))
	s.Require().NoError(err)

	wrappedDecimals, err := s.erc.Decimals(s.ctx, nil, erc20.NewDecimalsRequest(s.wrapped))
	s.Require().NoError(err)
	s.collateralAmount = new(big.Int).Div(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(wrappedDecimals)), nil), big.NewInt(100))
	debtDecimals, err := s.erc.Decimals(s.ctx, nil, erc20.NewDecimalsRequest(s.debt))
	s.Require().NoError(err)
	s.debtUnit = new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(debtDecimals)), nil)
	s.debtAmount = new(big.Int).Div(s.debtUnit, big.NewInt(1000))

	fund := new(big.Int).Div(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil), big.NewInt(10))
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), tx.NewDynamicFeeTxConfigurator(s.actor, s.owner, fund, nil), s.actorKey)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "funding transfer reverted")
	s.fundHash = hash
	if receipt.EffectiveGasPrice != nil {
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	}

	s.T().Logf("MathSuite owner %s funded with %s by actor %s (tx %s)", s.owner, fund, s.actor, hash)
	s.T().Logf("\tPool %s revision %d, oracle %s, collateral %s, debt %s", s.pool, s.revision, s.oracle, s.wrapped, s.debt)
}

func (s *MathSuite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(context.Background(), s.Timeout)
	defer cancel()

	var nativeHex, chainHex string
	owed, supplied := new(big.Int), new(big.Int)
	aToken, variableDebt := types.ZeroAddress(), types.ZeroAddress()
	if s.owner != nil {
		s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("native", s.owner.String(), rpc.BlockTagLatest, &nativeHex)))
		s.Require().NoError(s.client.Call(ctx, rpc.ETHChainID("chain", &chainHex)))
		wrappedReserve, err := s.p.GetReserveData(ctx, nil, NewGetReserveDataRequest(s.pool, s.wrapped))
		s.Require().NoError(err)
		aToken = wrappedReserve.ATokenAddress
		debtReserve, err := s.p.GetReserveData(ctx, nil, NewGetReserveDataRequest(s.pool, s.debt))
		s.Require().NoError(err)
		variableDebt = debtReserve.VariableDebtTokenAddress
		owed, err = s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(variableDebt, s.owner))
		s.Require().NoError(err)
		supplied, err = s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(aToken, s.owner))
		s.Require().NoError(err)
	}
	switch {
	case nativeHex == "" || nativeHex == "0x0":
	case owed.Sign() > 0:
		s.T().Logf("TearDownSuite: STOPPED, nothing returned: chain %s owner %s owes %s of %s (variable debt %s) against %s aToken %s of %s; native %s left on the owner (funded by %s)", chainHex, s.owner, owed, s.debt, variableDebt, supplied, aToken, s.wrapped, nativeHex, s.fundHash)
	default:
		fee := new(big.Int)
		if supplied.Sign() > 0 {
			withdrawTx, err := s.p.Withdraw(ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewWithdrawRequest(s.pool, s.wrapped, MaxAmount(), s.owner))
			s.Require().NoError(err)
			withdrawHash, err := withdrawTx.Hash()
			s.Require().NoError(err)
			withdrawReceipt, err := tx.WaitForReceipt(ctx, s.client, withdrawHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(withdrawReceipt.Status, "teardown withdraw reverted")
			if withdrawReceipt.EffectiveGasPrice != nil {
				fee.Add(fee, new(big.Int).Mul(withdrawReceipt.EffectiveGasPrice, new(big.Int).SetUint64(withdrawReceipt.GasUsed)))
			}
			s.T().Logf("TearDownSuite: withdrew %s aToken: %s", supplied, withdrawHash)
		}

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
			if unwrapReceipt.EffectiveGasPrice != nil {
				fee.Add(fee, new(big.Int).Mul(unwrapReceipt.EffectiveGasPrice, new(big.Int).SetUint64(unwrapReceipt.GasUsed)))
			}
			s.T().Logf("TearDownSuite: unwrapped %s: %s", wrapped, unwrapHash)
		}

		var balanceHex string
		s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("balance", s.owner.String(), rpc.BlockTagLatest, &balanceHex)))
		balance, err := encoding.Hex.DecodeBig(balanceHex)
		s.Require().NoError(err)
		probe, err := tx.NewDynamicFeeTxBuilder().Build(ctx, tx.NewDynamicFeeTxConfigurator(s.owner, s.actor, big.NewInt(1), nil), s.client)
		s.Require().NoError(err)
		probeFees, ok := probe.(*core.DynamicFeeTx)
		s.Require().True(ok)
		reserve := new(big.Int).Add(probe.MaxFee(), new(big.Int).Div(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil), big.NewInt(100_000)))
		back := new(big.Int).Sub(balance, reserve)
		if back.Sign() > 0 {
			hash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), tx.NewDynamicFeeTxConfigurator(s.owner, s.actor, back, nil).WithGasLimit(probe.Gas()).WithGasFeeCap(probeFees.GasFeeCap).WithGasTipCap(probeFees.GasTipCap), s.ownerKey)
			s.Require().NoError(err)
			receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(receipt.Status, "teardown return transfer reverted")
			if receipt.EffectiveGasPrice != nil {
				fee.Add(fee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
			}
			s.T().Logf("TearDownSuite: returned %s to actor %s: %s", back, s.actor, hash)
		}
		s.mu.Lock()
		s.totalFee.Add(s.totalFee, fee)
		s.mu.Unlock()
		s.T().Logf("TearDownSuite: owner balance %s, kept %s for fees, fees %s", balance, reserve, fee)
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
		s.T().Logf("MathSuite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *MathSuite) Test01RevisionIsPinnedAndKnown() {
	var head core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(head.Number))
	rev, err := s.p.GetRevision(s.ctx, at, NewGetRevisionRequest(s.pool))
	s.Require().NoError(err)
	s.Require().Equal(s.revision, rev)
	s.Require().GreaterOrEqual(rev, uint64(1))
	s.Require().LessOrEqual(rev, uint64(12), "revision %d is newer than the math this package mirrors", rev)

	s.T().Logf("Pool %s Test01RevisionIsPinnedAndKnown Result", s.pool)
	s.T().Logf("\tPOOL_REVISION %d at block %d (ts %d)", rev, head.Number, head.Timestamp)
	s.T().Logf("\tstable debt counted %t, Taylor compounding %t, directional rounding %t, zero-threshold collateral counted %t, isolated eMode %t",
		rev < revisionWithoutStableDebt, rev >= revisionTaylorCompounding, rev >= revisionDirectionalRounding, rev >= revisionZeroThresholdCounted, rev >= revisionIsolatedEMode)
}

func (s *MathSuite) Test02NormalizedIncomeMatchesEveryReserve() {
	var head core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(head.Number))
	list, err := s.p.GetReservesList(s.ctx, at, NewGetReservesListRequest(s.pool))
	s.Require().NoError(err)
	s.Require().NotEmpty(list)

	s.T().Logf("Pool %s Test02NormalizedIncomeMatchesEveryReserve Result", s.pool)
	s.T().Logf("\tblock %d ts %d, %d reserves", head.Number, head.Timestamp, len(list))
	accrued := 0
	for i := range list {
		d, err := s.p.GetReserveData(s.ctx, at, NewGetReserveDataRequest(s.pool, list[i].Copy()))
		s.Require().NoError(err)
		chain, err := s.p.GetReserveNormalizedIncome(s.ctx, at, NewGetReserveNormalizedIncomeRequest(s.pool, list[i].Copy()))
		s.Require().NoError(err)
		got, err := NormalizedIncome(d, head.Timestamp)
		s.Require().NoError(err)
		s.Require().Zero(chain.Cmp(got), "%s: predicted %s, chain %s", list[i], got, chain)
		if head.Timestamp > d.LastUpdateTimestamp && d.CurrentLiquidityRate.Sign() > 0 {
			accrued++
		}
		s.T().Logf("\t%s: stored %s, rate %s, %ds since update -> %s (chain %s)", list[i], d.LiquidityIndex, d.CurrentLiquidityRate, head.Timestamp-d.LastUpdateTimestamp, got, chain)
	}
	s.Require().Positive(accrued, "no reserve accrued liquidity interest since its last update")
	s.T().Logf("\t%d reserves exercised the linear interest path", accrued)
}

func (s *MathSuite) Test03NormalizedVariableDebtMatchesEveryReserve() {
	var head core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(head.Number))
	list, err := s.p.GetReservesList(s.ctx, at, NewGetReservesListRequest(s.pool))
	s.Require().NoError(err)

	s.T().Logf("Pool %s Test03NormalizedVariableDebtMatchesEveryReserve Result", s.pool)
	s.T().Logf("\tblock %d ts %d, revision %d", head.Number, head.Timestamp, s.revision)
	accrued := 0
	for i := range list {
		d, err := s.p.GetReserveData(s.ctx, at, NewGetReserveDataRequest(s.pool, list[i].Copy()))
		s.Require().NoError(err)
		chain, err := s.p.GetReserveNormalizedVariableDebt(s.ctx, at, NewGetReserveNormalizedVariableDebtRequest(s.pool, list[i].Copy()))
		s.Require().NoError(err)
		got, err := NormalizedVariableDebt(s.revision, d, head.Timestamp)
		s.Require().NoError(err)
		s.Require().Zero(chain.Cmp(got), "%s: predicted %s, chain %s", list[i], got, chain)
		if head.Timestamp > d.LastUpdateTimestamp && d.CurrentVariableBorrowRate.Sign() > 0 {
			accrued++
		}
		s.T().Logf("\t%s: stored %s, rate %s, %ds since update -> %s (chain %s)", list[i], d.VariableBorrowIndex, d.CurrentVariableBorrowRate, head.Timestamp-d.LastUpdateTimestamp, got, chain)
	}
	s.Require().Positive(accrued, "no reserve accrued borrow interest since its last update")
	s.T().Logf("\t%d reserves exercised the compounding path", accrued)
}

func (s *MathSuite) Test04PredictionHoldsAcrossBlocks() {
	var first core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("first", rpc.BlockTagLatest, false, &first)))
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(first.Number))
	list, err := s.p.GetReservesList(s.ctx, at, NewGetReservesListRequest(s.pool))
	s.Require().NoError(err)
	stored := make([]*ReserveDataLegacy, len(list))
	for i := range list {
		stored[i], err = s.p.GetReserveData(s.ctx, at, NewGetReserveDataRequest(s.pool, list[i].Copy()))
		s.Require().NoError(err)
	}

	var later core.Block
	for {
		s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("later", rpc.BlockTagLatest, false, &later)))
		if later.Timestamp >= first.Timestamp+30 {
			break
		}
		select {
		case <-s.ctx.Done():
			s.FailNow("context done while waiting for a later block")
		case <-time.After(3 * time.Second):
		}
	}
	then := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(later.Number))

	s.T().Logf("Pool %s Test04PredictionHoldsAcrossBlocks Result", s.pool)
	s.T().Logf("\tstate read at block %d (ts %d), predicted for block %d (ts %d)", first.Number, first.Timestamp, later.Number, later.Timestamp)
	compared := 0
	for i := range list {
		now, err := s.p.GetReserveData(s.ctx, then, NewGetReserveDataRequest(s.pool, list[i].Copy()))
		s.Require().NoError(err)
		if now.LastUpdateTimestamp != stored[i].LastUpdateTimestamp {
			s.T().Logf("\t%s: updated in between (%d -> %d), skipped", list[i], stored[i].LastUpdateTimestamp, now.LastUpdateTimestamp)
			continue
		}
		income, err := NormalizedIncome(stored[i], later.Timestamp)
		s.Require().NoError(err)
		debt, err := NormalizedVariableDebt(s.revision, stored[i], later.Timestamp)
		s.Require().NoError(err)
		chainIncome, err := s.p.GetReserveNormalizedIncome(s.ctx, then, NewGetReserveNormalizedIncomeRequest(s.pool, list[i].Copy()))
		s.Require().NoError(err)
		chainDebt, err := s.p.GetReserveNormalizedVariableDebt(s.ctx, then, NewGetReserveNormalizedVariableDebtRequest(s.pool, list[i].Copy()))
		s.Require().NoError(err)
		s.Require().Zero(chainIncome.Cmp(income), "%s income: predicted %s, chain %s", list[i], income, chainIncome)
		s.Require().Zero(chainDebt.Cmp(debt), "%s debt: predicted %s, chain %s", list[i], debt, chainDebt)
		compared++
		s.T().Logf("\t%s: income %s, debt %s predicted %ds ahead", list[i], income, debt, later.Timestamp-first.Timestamp)
	}
	s.Require().Positive(compared, "every reserve updated between the two blocks")
}

func (s *MathSuite) Test05APYOfEveryReserve() {
	list, err := s.p.GetReservesList(s.ctx, nil, NewGetReservesListRequest(s.pool))
	s.Require().NoError(err)
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)

	zero, err := APY(s.revision, new(big.Int))
	s.Require().NoError(err)
	s.Require().Zero(zero.Sign())

	s.T().Logf("Pool %s Test05APYOfEveryReserve Result", s.pool)
	for i := range list {
		d, err := s.p.GetReserveData(s.ctx, nil, NewGetReserveDataRequest(s.pool, list[i].Copy()))
		s.Require().NoError(err)
		supply, err := APY(s.revision, d.CurrentLiquidityRate)
		s.Require().NoError(err)
		borrow, err := APY(s.revision, d.CurrentVariableBorrowRate)
		s.Require().NoError(err)
		s.Require().GreaterOrEqual(supply.Cmp(d.CurrentLiquidityRate), 0)
		s.Require().GreaterOrEqual(borrow.Cmp(d.CurrentVariableBorrowRate), 0)
		s.Require().LessOrEqual(d.CurrentLiquidityRate.Cmp(d.CurrentVariableBorrowRate), 0, "%s supply rate above borrow rate", list[i])
		hundred := new(big.Float).Quo(big.NewFloat(100), new(big.Float).SetInt(ray))
		s.T().Logf("\t%s: supply APR %s%% APY %s%%, borrow APR %s%% APY %s%%", list[i],
			new(big.Float).Mul(new(big.Float).SetInt(d.CurrentLiquidityRate), hundred).Text('f', 6),
			new(big.Float).Mul(new(big.Float).SetInt(supply), hundred).Text('f', 6),
			new(big.Float).Mul(new(big.Float).SetInt(d.CurrentVariableBorrowRate), hundred).Text('f', 6),
			new(big.Float).Mul(new(big.Float).SetInt(borrow), hundred).Text('f', 6))
	}
}

func (s *MathSuite) Test06WrapAndApprove() {
	amount := new(big.Int).Mul(s.collateralAmount, big.NewInt(2))
	depositTx, err := s.w.Deposit(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), weth.NewDepositRequest(s.wrapped, amount))
	s.Require().NoError(err)
	depositHash, err := depositTx.Hash()
	s.Require().NoError(err)
	depositReceipt, err := tx.WaitForReceipt(s.ctx, s.client, depositHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(depositReceipt.Status, "deposit reverted")
	fee := new(big.Int).Mul(depositReceipt.EffectiveGasPrice, new(big.Int).SetUint64(depositReceipt.GasUsed))

	s.T().Logf("Pool %s Test06WrapAndApprove Result", s.pool)
	s.T().Logf("\tWrap %s: %s (block %d, gas %d/%d)", amount, depositHash, depositReceipt.BlockNumber, depositReceipt.GasUsed, depositTx.Gas())
	for _, asset := range []*types.Address{s.wrapped, s.debt} {
		approveTx, err := s.erc.Approve(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(asset, s.pool, MaxAmount()))
		s.Require().NoError(err)
		hash, err := approveTx.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "approve %s reverted", asset)
		fee.Add(fee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
		allowance, err := s.erc.Allowance(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewAllowanceRequest(asset, s.owner, s.pool))
		s.Require().NoError(err)
		s.Require().Zero(MaxAmount().Cmp(allowance))
		s.T().Logf("\tApprove %s for the Pool: %s (block %d)", asset, hash, receipt.BlockNumber)
	}
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, fee)
	s.mu.Unlock()
	s.T().Logf("\tfees %s", fee)
}

func (s *MathSuite) Test07SupplyMintsPredictedScaled() {
	supplyTx, err := s.p.Supply(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewSupplyRequest(s.pool, s.wrapped, s.collateralAmount, s.owner, 0))
	s.Require().NoError(err)
	hash, err := supplyTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "supply reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, fee)
	s.mu.Unlock()

	var block core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", encoding.Hex.EncodeUint64(receipt.BlockNumber), false, &block)))
	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	pre, err := s.p.GetReserveData(s.ctx, before, NewGetReserveDataRequest(s.pool, s.wrapped))
	s.Require().NoError(err)
	index, err := NormalizedIncome(pre, block.Timestamp)
	s.Require().NoError(err)
	want, err := ScaledSupply(s.revision, s.collateralAmount, index)
	s.Require().NoError(err)
	scaledBefore, err := s.a.ScaledBalanceOf(s.ctx, before, NewATokenUserRequest(pre.ATokenAddress, s.owner))
	s.Require().NoError(err)
	scaledAfter, err := s.a.ScaledBalanceOf(s.ctx, after, NewATokenUserRequest(pre.ATokenAddress, s.owner))
	s.Require().NoError(err)
	minted := new(big.Int).Sub(scaledAfter, scaledBefore)
	s.Require().Zero(want.Cmp(minted), "predicted scaled mint %s, minted %s", want, minted)

	chainIndex, err := s.p.GetReserveNormalizedIncome(s.ctx, after, NewGetReserveNormalizedIncomeRequest(s.pool, s.wrapped))
	s.Require().NoError(err)
	s.Require().Zero(chainIndex.Cmp(index), "index used %s, chain %s", index, chainIndex)
	balance, err := ATokenBalance(s.revision, scaledAfter, chainIndex)
	s.Require().NoError(err)
	chainBalance, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(pre.ATokenAddress, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(chainBalance.Cmp(balance), "predicted aToken balance %s, chain %s", balance, chainBalance)

	s.T().Logf("Pool %s Test07SupplyMintsPredictedScaled Result", s.pool)
	s.T().Logf("\tTx: %s (block %d, ts %d, gas %d/%d, fee %s)", hash, receipt.BlockNumber, block.Timestamp, receipt.GasUsed, supplyTx.Gas(), fee)
	s.T().Logf("\tpre-state index %s rate %s updated %d -> index at tx %s", pre.LiquidityIndex, pre.CurrentLiquidityRate, pre.LastUpdateTimestamp, index)
	s.T().Logf("\tScaledSupply(%d, %s, %s) = %s, scaled %s -> %s", s.revision, s.collateralAmount, index, want, scaledBefore, scaledAfter)
	s.T().Logf("\tATokenBalance = %s, aToken balanceOf %s", balance, chainBalance)
}

func (s *MathSuite) Test08AccountDataAfterSupply() {
	var head core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(head.Number))
	category, err := s.p.GetUserEMode(s.ctx, at, NewGetUserEModeRequest(s.pool, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(category.Sign())
	uc, err := s.p.GetUserConfiguration(s.ctx, at, NewGetUserConfigurationRequest(s.pool, s.owner))
	s.Require().NoError(err)
	list, err := s.p.GetReservesList(s.ctx, at, NewGetReservesListRequest(s.pool))
	s.Require().NoError(err)

	s.T().Logf("Pool %s Test08AccountDataAfterSupply Result", s.pool)
	s.T().Logf("\tblock %d ts %d, user configuration %s", head.Number, head.Timestamp, uc.Data.Text(2))
	var positions []AccountPosition
	for i := range list {
		d, err := s.p.GetReserveData(s.ctx, at, NewGetReserveDataRequest(s.pool, list[i].Copy()))
		s.Require().NoError(err)
		borrowing, err := uc.IsBorrowing(d.ID)
		s.Require().NoError(err)
		collateral, err := uc.IsUsingAsCollateral(d.ID)
		s.Require().NoError(err)
		if !borrowing && !collateral {
			continue
		}
		price, err := s.o.GetAssetPrice(s.ctx, at, NewOracleAssetRequest(s.oracle, list[i].Copy()))
		s.Require().NoError(err)
		sa, err := s.a.ScaledBalanceOf(s.ctx, at, NewATokenUserRequest(d.ATokenAddress, s.owner))
		s.Require().NoError(err)
		sv, err := s.a.ScaledBalanceOf(s.ctx, at, NewATokenUserRequest(d.VariableDebtTokenAddress, s.owner))
		s.Require().NoError(err)
		income, err := NormalizedIncome(d, head.Timestamp)
		s.Require().NoError(err)
		debt, err := NormalizedVariableDebt(s.revision, d, head.Timestamp)
		s.Require().NoError(err)
		positions = append(positions, AccountPosition{
			Asset:                  list[i].Copy(),
			Configuration:          NewReserveConfiguration(d.Configuration),
			Price:                  price,
			Collateral:             collateral,
			Borrowing:              borrowing,
			ScaledBalance:          sa,
			NormalizedIncome:       income,
			ScaledVariableDebt:     sv,
			NormalizedVariableDebt: debt,
		})
		s.T().Logf("\t%s id %d: collateral %t borrowing %t price %s scaled %s/%s index %s/%s", list[i], d.ID, collateral, borrowing, price, sa, sv, income, debt)
	}
	s.Require().Len(positions, 1)
	got, err := CalculateUserAccountData(s.revision, positions)
	s.Require().NoError(err)
	chain, err := s.p.GetUserAccountData(s.ctx, at, NewGetUserAccountDataRequest(s.pool, s.owner))
	s.Require().NoError(err)
	s.Require().Equal(fmt.Sprintf("%+v", *chain), fmt.Sprintf("%+v", *got))
	s.Require().Positive(got.TotalCollateralBase.Sign())
	s.Require().Zero(got.TotalDebtBase.Sign())

	s.T().Logf("\tcalculated collateral %s debt %s available %s threshold %s ltv %s hf %s", got.TotalCollateralBase, got.TotalDebtBase, got.AvailableBorrowsBase, got.CurrentLiquidationThreshold, got.LTV, got.HealthFactor)
	s.T().Logf("\tchain      collateral %s debt %s available %s threshold %s ltv %s hf %s", chain.TotalCollateralBase, chain.TotalDebtBase, chain.AvailableBorrowsBase, chain.CurrentLiquidationThreshold, chain.LTV, chain.HealthFactor)
}

func (s *MathSuite) Test09BorrowMatchesPrediction() {
	borrowTx, err := s.p.Borrow(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewBorrowRequest(s.pool, s.debt, s.debtAmount, InterestRateModeVariable, 0, s.owner))
	s.Require().NoError(err)
	hash, err := borrowTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "borrow reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, fee)
	s.mu.Unlock()

	var block core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", encoding.Hex.EncodeUint64(receipt.BlockNumber), false, &block)))
	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	s.T().Logf("Pool %s Test09BorrowMatchesPrediction Result", s.pool)
	s.T().Logf("\tTx: %s (block %d, ts %d, gas %d/%d, fee %s), borrowed %s of %s", hash, receipt.BlockNumber, block.Timestamp, receipt.GasUsed, borrowTx.Gas(), fee, s.debtAmount, s.debt)
	assets := []*types.Address{s.wrapped, s.debt}
	if s.wrapped.Equal(s.debt) {
		assets = assets[:1]
	}
	var positions []AccountPosition
	for _, asset := range assets {
		pre, err := s.p.GetReserveData(s.ctx, before, NewGetReserveDataRequest(s.pool, asset))
		s.Require().NoError(err)
		income, err := NormalizedIncome(pre, block.Timestamp)
		s.Require().NoError(err)
		debt, err := NormalizedVariableDebt(s.revision, pre, block.Timestamp)
		s.Require().NoError(err)
		sa, err := s.a.ScaledBalanceOf(s.ctx, before, NewATokenUserRequest(pre.ATokenAddress, s.owner))
		s.Require().NoError(err)
		sv, err := s.a.ScaledBalanceOf(s.ctx, before, NewATokenUserRequest(pre.VariableDebtTokenAddress, s.owner))
		s.Require().NoError(err)
		price, err := s.o.GetAssetPrice(s.ctx, after, NewOracleAssetRequest(s.oracle, asset))
		s.Require().NoError(err)
		if asset.Equal(s.debt) {
			totalScaled, err := s.a.ScaledTotalSupply(s.ctx, before, NewATokenRequest(pre.VariableDebtTokenAddress))
			s.Require().NoError(err)
			source := "NormalizedVariableDebt"
			if totalScaled.Sign() == 0 {
				debt = new(big.Int).Set(pre.VariableBorrowIndex)
				source = "stored VariableBorrowIndex, the reserve had no variable debt"
			}
			s.T().Logf("\treserve scaled variable debt %s before the tx, mint index %s from %s", totalScaled, debt, source)
			minted, err := ScaledBorrow(s.revision, s.debtAmount, debt)
			s.Require().NoError(err)
			svAfter, err := s.a.ScaledBalanceOf(s.ctx, after, NewATokenUserRequest(pre.VariableDebtTokenAddress, s.owner))
			s.Require().NoError(err)
			s.Require().Zero(new(big.Int).Add(sv, minted).Cmp(svAfter), "predicted scaled debt %s + %s, chain %s", sv, minted, svAfter)
			chainIndex, err := s.p.GetReserveNormalizedVariableDebt(s.ctx, after, NewGetReserveNormalizedVariableDebtRequest(s.pool, asset))
			s.Require().NoError(err)
			s.Require().Zero(chainIndex.Cmp(debt), "borrow index used %s, chain %s", debt, chainIndex)
			owed, err := VariableDebtBalance(s.revision, svAfter, chainIndex)
			s.Require().NoError(err)
			chainOwed, err := s.erc.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(pre.VariableDebtTokenAddress, s.owner))
			s.Require().NoError(err)
			s.Require().Zero(chainOwed.Cmp(owed), "predicted debt %s, chain %s", owed, chainOwed)
			s.T().Logf("\tScaledBorrow(%d, %s, %s) = %s, scaled debt %s -> %s, debt %s (chain %s)", s.revision, s.debtAmount, debt, minted, sv, svAfter, owed, chainOwed)
			sv = new(big.Int).Add(sv, minted)
		}
		positions = append(positions, AccountPosition{
			Asset:                  asset.Copy(),
			Configuration:          NewReserveConfiguration(pre.Configuration),
			Price:                  price,
			Collateral:             asset.Equal(s.wrapped),
			Borrowing:              asset.Equal(s.debt),
			ScaledBalance:          sa,
			NormalizedIncome:       income,
			ScaledVariableDebt:     sv,
			NormalizedVariableDebt: debt,
		})
		s.T().Logf("\t%s from block %d: price %s scaled %s/%s index at tx %s/%s", asset, receipt.BlockNumber-1, price, sa, sv, income, debt)
	}
	got, err := CalculateUserAccountData(s.revision, positions)
	s.Require().NoError(err)
	chain, err := s.p.GetUserAccountData(s.ctx, after, NewGetUserAccountDataRequest(s.pool, s.owner))
	s.Require().NoError(err)
	s.Require().Equal(fmt.Sprintf("%+v", *chain), fmt.Sprintf("%+v", *got))
	s.Require().Positive(got.TotalDebtBase.Sign())

	s.T().Logf("\tpredicted collateral %s debt %s available %s threshold %s ltv %s hf %s", got.TotalCollateralBase, got.TotalDebtBase, got.AvailableBorrowsBase, got.CurrentLiquidationThreshold, got.LTV, got.HealthFactor)
	s.T().Logf("\tchain     collateral %s debt %s available %s threshold %s ltv %s hf %s", chain.TotalCollateralBase, chain.TotalDebtBase, chain.AvailableBorrowsBase, chain.CurrentLiquidationThreshold, chain.LTV, chain.HealthFactor)
}

func (s *MathSuite) Test10AccountDataAfterInterest() {
	var start core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("start", rpc.BlockTagLatest, false, &start)))
	var head core.Block
	for {
		s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
		if head.Timestamp >= start.Timestamp+30 {
			break
		}
		select {
		case <-s.ctx.Done():
			s.FailNow("context done while waiting for interest to accrue")
		case <-time.After(3 * time.Second):
		}
	}
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(head.Number))
	uc, err := s.p.GetUserConfiguration(s.ctx, at, NewGetUserConfigurationRequest(s.pool, s.owner))
	s.Require().NoError(err)
	list, err := s.p.GetReservesList(s.ctx, at, NewGetReservesListRequest(s.pool))
	s.Require().NoError(err)

	s.T().Logf("Pool %s Test10AccountDataAfterInterest Result", s.pool)
	s.T().Logf("\tblock %d ts %d, user configuration %s", head.Number, head.Timestamp, uc.Data.Text(2))
	var positions []AccountPosition
	for i := range list {
		d, err := s.p.GetReserveData(s.ctx, at, NewGetReserveDataRequest(s.pool, list[i].Copy()))
		s.Require().NoError(err)
		borrowing, err := uc.IsBorrowing(d.ID)
		s.Require().NoError(err)
		collateral, err := uc.IsUsingAsCollateral(d.ID)
		s.Require().NoError(err)
		if !borrowing && !collateral {
			continue
		}
		price, err := s.o.GetAssetPrice(s.ctx, at, NewOracleAssetRequest(s.oracle, list[i].Copy()))
		s.Require().NoError(err)
		sa, err := s.a.ScaledBalanceOf(s.ctx, at, NewATokenUserRequest(d.ATokenAddress, s.owner))
		s.Require().NoError(err)
		sv, err := s.a.ScaledBalanceOf(s.ctx, at, NewATokenUserRequest(d.VariableDebtTokenAddress, s.owner))
		s.Require().NoError(err)
		income, err := NormalizedIncome(d, head.Timestamp)
		s.Require().NoError(err)
		debt, err := NormalizedVariableDebt(s.revision, d, head.Timestamp)
		s.Require().NoError(err)
		supplied, err := ATokenBalance(s.revision, sa, income)
		s.Require().NoError(err)
		owed, err := VariableDebtBalance(s.revision, sv, debt)
		s.Require().NoError(err)
		chainSupplied, err := s.erc.BalanceOf(s.ctx, at, erc20.NewBalanceOfRequest(d.ATokenAddress, s.owner))
		s.Require().NoError(err)
		chainOwed, err := s.erc.BalanceOf(s.ctx, at, erc20.NewBalanceOfRequest(d.VariableDebtTokenAddress, s.owner))
		s.Require().NoError(err)
		s.Require().Zero(chainSupplied.Cmp(supplied), "%s supplied: predicted %s, chain %s", list[i], supplied, chainSupplied)
		s.Require().Zero(chainOwed.Cmp(owed), "%s owed: predicted %s, chain %s", list[i], owed, chainOwed)
		positions = append(positions, AccountPosition{
			Asset:                  list[i].Copy(),
			Configuration:          NewReserveConfiguration(d.Configuration),
			Price:                  price,
			Collateral:             collateral,
			Borrowing:              borrowing,
			ScaledBalance:          sa,
			NormalizedIncome:       income,
			ScaledVariableDebt:     sv,
			NormalizedVariableDebt: debt,
		})
		s.T().Logf("\t%s id %d: %ds since update, supplied %s owed %s (index %s/%s, price %s)", list[i], d.ID, head.Timestamp-d.LastUpdateTimestamp, supplied, owed, income, debt, price)
	}
	got, err := CalculateUserAccountData(s.revision, positions)
	s.Require().NoError(err)
	chain, err := s.p.GetUserAccountData(s.ctx, at, NewGetUserAccountDataRequest(s.pool, s.owner))
	s.Require().NoError(err)
	s.Require().Equal(fmt.Sprintf("%+v", *chain), fmt.Sprintf("%+v", *got))

	s.T().Logf("\tcalculated collateral %s debt %s available %s threshold %s ltv %s hf %s", got.TotalCollateralBase, got.TotalDebtBase, got.AvailableBorrowsBase, got.CurrentLiquidationThreshold, got.LTV, got.HealthFactor)
	s.T().Logf("\tchain      collateral %s debt %s available %s threshold %s ltv %s hf %s", chain.TotalCollateralBase, chain.TotalDebtBase, chain.AvailableBorrowsBase, chain.CurrentLiquidationThreshold, chain.LTV, chain.HealthFactor)
}

func (s *MathSuite) Test11RepayBurnsPredictedScaled() {
	amount := new(big.Int).Div(s.debtAmount, big.NewInt(2))
	repayTx, err := s.p.Repay(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewRepayRequest(s.pool, s.debt, amount, InterestRateModeVariable, s.owner))
	s.Require().NoError(err)
	hash, err := repayTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "repay reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, fee)
	s.mu.Unlock()

	var block core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", encoding.Hex.EncodeUint64(receipt.BlockNumber), false, &block)))
	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	pre, err := s.p.GetReserveData(s.ctx, before, NewGetReserveDataRequest(s.pool, s.debt))
	s.Require().NoError(err)
	index, err := NormalizedVariableDebt(s.revision, pre, block.Timestamp)
	s.Require().NoError(err)
	want, err := ScaledRepay(s.revision, amount, index)
	s.Require().NoError(err)
	svBefore, err := s.a.ScaledBalanceOf(s.ctx, before, NewATokenUserRequest(pre.VariableDebtTokenAddress, s.owner))
	s.Require().NoError(err)
	svAfter, err := s.a.ScaledBalanceOf(s.ctx, after, NewATokenUserRequest(pre.VariableDebtTokenAddress, s.owner))
	s.Require().NoError(err)
	burned := new(big.Int).Sub(svBefore, svAfter)
	s.Require().Zero(want.Cmp(burned), "predicted scaled burn %s, burned %s", want, burned)

	s.T().Logf("Pool %s Test11RepayBurnsPredictedScaled Result", s.pool)
	s.T().Logf("\tTx: %s (block %d, ts %d, gas %d/%d, fee %s)", hash, receipt.BlockNumber, block.Timestamp, receipt.GasUsed, repayTx.Gas(), fee)
	s.T().Logf("\tpre-state index %s rate %s updated %d -> index at tx %s", pre.VariableBorrowIndex, pre.CurrentVariableBorrowRate, pre.LastUpdateTimestamp, index)
	s.T().Logf("\tScaledRepay(%d, %s, %s) = %s, scaled debt %s -> %s", s.revision, amount, index, want, svBefore, svAfter)
}

func (s *MathSuite) Test12WithdrawBurnsPredictedScaled() {
	amount := new(big.Int).Div(s.collateralAmount, big.NewInt(10))
	withdrawTx, err := s.p.Withdraw(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewWithdrawRequest(s.pool, s.wrapped, amount, s.owner))
	s.Require().NoError(err)
	hash, err := withdrawTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "withdraw reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, fee)
	s.mu.Unlock()

	var block core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", encoding.Hex.EncodeUint64(receipt.BlockNumber), false, &block)))
	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	pre, err := s.p.GetReserveData(s.ctx, before, NewGetReserveDataRequest(s.pool, s.wrapped))
	s.Require().NoError(err)
	index, err := NormalizedIncome(pre, block.Timestamp)
	s.Require().NoError(err)
	want, err := ScaledWithdraw(s.revision, amount, index)
	s.Require().NoError(err)
	saBefore, err := s.a.ScaledBalanceOf(s.ctx, before, NewATokenUserRequest(pre.ATokenAddress, s.owner))
	s.Require().NoError(err)
	saAfter, err := s.a.ScaledBalanceOf(s.ctx, after, NewATokenUserRequest(pre.ATokenAddress, s.owner))
	s.Require().NoError(err)
	burned := new(big.Int).Sub(saBefore, saAfter)
	s.Require().Zero(want.Cmp(burned), "predicted scaled burn %s, burned %s", want, burned)

	s.T().Logf("Pool %s Test12WithdrawBurnsPredictedScaled Result", s.pool)
	s.T().Logf("\tTx: %s (block %d, ts %d, gas %d/%d, fee %s)", hash, receipt.BlockNumber, block.Timestamp, receipt.GasUsed, withdrawTx.Gas(), fee)
	s.T().Logf("\tpre-state index %s rate %s updated %d -> index at tx %s", pre.LiquidityIndex, pre.CurrentLiquidityRate, pre.LastUpdateTimestamp, index)
	s.T().Logf("\tScaledWithdraw(%d, %s, %s) = %s, scaled %s -> %s", s.revision, amount, index, want, saBefore, saAfter)
}

func (s *MathSuite) Test13FundInterestDust() {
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
	s.totalFee.Add(s.totalFee, fee)
	s.mu.Unlock()

	s.T().Logf("Pool %s Test13FundInterestDust Result", s.pool)
	s.T().Logf("\tTx: %s (%s %s, block %d, fee %s)", hash, how, dust, receipt.BlockNumber, fee)
}

func (s *MathSuite) Test14RepayMaxMatchesPredictedDebt() {
	repayTx, err := s.p.Repay(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewRepayRequest(s.pool, s.debt, MaxAmount(), InterestRateModeVariable, s.owner))
	s.Require().NoError(err)
	hash, err := repayTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "repay max reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, fee)
	s.mu.Unlock()

	var block core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", encoding.Hex.EncodeUint64(receipt.BlockNumber), false, &block)))
	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	pre, err := s.p.GetReserveData(s.ctx, before, NewGetReserveDataRequest(s.pool, s.debt))
	s.Require().NoError(err)
	index, err := NormalizedVariableDebt(s.revision, pre, block.Timestamp)
	s.Require().NoError(err)
	sv, err := s.a.ScaledBalanceOf(s.ctx, before, NewATokenUserRequest(pre.VariableDebtTokenAddress, s.owner))
	s.Require().NoError(err)
	want, err := VariableDebtBalance(s.revision, sv, index)
	s.Require().NoError(err)

	repays, err := ExtractRepays(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(repays, 1)
	s.Require().Zero(want.Cmp(repays[0].Amount), "predicted payoff %s, repaid %s", want, repays[0].Amount)
	left, err := s.a.ScaledBalanceOf(s.ctx, after, NewATokenUserRequest(pre.VariableDebtTokenAddress, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(left.Sign())

	s.T().Logf("Pool %s Test14RepayMaxMatchesPredictedDebt Result", s.pool)
	s.T().Logf("\tTx: %s (block %d, ts %d, gas %d/%d, fee %s)", hash, receipt.BlockNumber, block.Timestamp, receipt.GasUsed, repayTx.Gas(), fee)
	s.T().Logf("\tVariableDebtBalance(%d, %s, %s) = %s, Repay event amount %s, scaled debt left %s", s.revision, sv, index, want, repays[0].Amount, left)
}

func (s *MathSuite) Test15WithdrawMaxMatchesPredictedBalance() {
	withdrawTx, err := s.p.Withdraw(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewWithdrawRequest(s.pool, s.wrapped, MaxAmount(), s.owner))
	s.Require().NoError(err)
	hash, err := withdrawTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "withdraw max reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, fee)
	s.mu.Unlock()

	var block core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", encoding.Hex.EncodeUint64(receipt.BlockNumber), false, &block)))
	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	pre, err := s.p.GetReserveData(s.ctx, before, NewGetReserveDataRequest(s.pool, s.wrapped))
	s.Require().NoError(err)
	index, err := NormalizedIncome(pre, block.Timestamp)
	s.Require().NoError(err)
	sa, err := s.a.ScaledBalanceOf(s.ctx, before, NewATokenUserRequest(pre.ATokenAddress, s.owner))
	s.Require().NoError(err)
	want, err := ATokenBalance(s.revision, sa, index)
	s.Require().NoError(err)

	withdraws, err := ExtractWithdraws(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdraws, 1)
	s.Require().Zero(want.Cmp(withdraws[0].Amount), "predicted balance %s, withdrew %s", want, withdraws[0].Amount)
	left, err := s.a.ScaledBalanceOf(s.ctx, after, NewATokenUserRequest(pre.ATokenAddress, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(left.Sign())
	data, err := s.p.GetUserAccountData(s.ctx, after, NewGetUserAccountDataRequest(s.pool, s.owner))
	s.Require().NoError(err)
	empty, err := CalculateUserAccountData(s.revision, nil)
	s.Require().NoError(err)
	s.Require().Equal(fmt.Sprintf("%+v", *data), fmt.Sprintf("%+v", *empty))

	s.T().Logf("Pool %s Test15WithdrawMaxMatchesPredictedBalance Result", s.pool)
	s.T().Logf("\tTx: %s (block %d, ts %d, gas %d/%d, fee %s)", hash, receipt.BlockNumber, block.Timestamp, receipt.GasUsed, withdrawTx.Gas(), fee)
	s.T().Logf("\tATokenBalance(%d, %s, %s) = %s, Withdraw event amount %s, scaled left %s", s.revision, sa, index, want, withdraws[0].Amount, left)
	s.T().Logf("\tempty account: chain %+v, calculated %+v", *data, *empty)
}
