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
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/weth"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ATokenSuite struct {
	suite.Suite

	RPCURL              string
	ProviderHex         string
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
	wrapped    *types.Address
	aWrapped   *types.Address
	revision   uint64
	amount     *big.Int
	w          *weth.WETH
	erc        *erc20.ERC20
	mu         *sync.Mutex
	totalFee   *big.Int

	client   rpc.Client
	ap       *PoolAddressesProvider
	p        *Pool
	dp       *ProtocolDataProvider
	a        *AToken
	provider *types.Address
	pool     *types.Address
	data     *types.Address
	chainID  *big.Int
	head     uint64
	opts     *bind.CallOptions
	assets   []types.Address
	reserves map[string]*ReserveDataLegacy
	incomes  map[string]*big.Int
}

func TestATokenSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Aave.V3.PoolAddressesProvider == "" || c.Addresses.Protocol.Aave.V3.WrappedNative == "" {
		t.Skip("testenv: no Aave V3 test market configured for this network")
	}
	suite.Run(t, &ATokenSuite{
		RPCURL:              c.RPCURL,
		ProviderHex:         c.Addresses.Protocol.Aave.V3.PoolAddressesProvider,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		WrappedNativeHex:    c.Addresses.Protocol.Aave.V3.WrappedNative,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             20 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
	})
}

func (s *ATokenSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	ctx := s.ctx
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.ap = NewPoolAddressesProvider(s.client)
	s.p = NewPool(s.client)
	s.dp = NewProtocolDataProvider(s.client)
	s.a = NewAToken(s.client)
	s.w = weth.New(s.client)
	s.erc = erc20.New(s.client)
	s.provider = types.MustNewAddressFromHex(s.ProviderHex)
	s.mu = &sync.Mutex{}
	s.totalFee = big.NewInt(0)

	var chainID string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHChainID("1", &chainID)))
	id, ok := new(big.Int).SetString(chainID, 0)
	s.Require().True(ok, chainID)
	s.chainID = id

	var head string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHBlockNumber("1", &head)))
	n, err := strconv.ParseUint(head, 0, 64)
	s.Require().NoError(err)
	s.head = n
	s.opts = bind.NewCallOptions().WithBlock(head)

	req := NewAddressesProviderRequest(s.provider)
	s.pool, err = s.ap.GetPool(ctx, s.opts, req)
	s.Require().NoError(err)
	s.data, err = s.ap.GetPoolDataProvider(ctx, s.opts, req)
	s.Require().NoError(err)
	s.assets, err = s.p.GetReservesList(ctx, s.opts, NewGetReservesListRequest(s.pool))
	s.Require().NoError(err)
	s.Require().NotEmpty(s.assets)

	income := abi.NewFunction("getReserveNormalizedIncome", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	s.reserves = make(map[string]*ReserveDataLegacy, len(s.assets))
	s.incomes = make(map[string]*big.Int, len(s.assets))
	for _, asset := range s.assets {
		reserve, err := s.p.GetReserveData(ctx, s.opts, NewGetReserveDataRequest(s.pool, asset.Copy()))
		s.Require().NoError(err, asset.String())
		s.reserves[asset.String()] = reserve
		calldata, err := income.EncodeCall(asset)
		s.Require().NoError(err)
		raw, err := bind.Call(ctx, s.client, s.opts, s.pool, calldata)
		s.Require().NoError(err, asset.String())
		normalized, err := income.DecodeSingleReturn[*big.Int](raw)
		s.Require().NoError(err, asset.String())
		s.incomes[asset.String()] = normalized
	}
	s.T().Logf("pool %s, %d reserves, chain %s at block %d", s.pool, len(s.assets), s.chainID, s.head)

	s.wrapped, err = types.NewAddressFromHex(s.WrappedNativeHex)
	s.Require().NoError(err)
	s.Require().Contains(s.reserves, s.wrapped.String(), "wrapped native %s is not a reserve", s.wrapped)
	s.aWrapped = s.reserves[s.wrapped.String()].ATokenAddress
	s.revision, err = s.p.GetRevision(ctx, nil, NewGetRevisionRequest(s.pool))
	s.Require().NoError(err)
	decimals, err := s.erc.Decimals(ctx, nil, erc20.NewDecimalsRequest(s.wrapped))
	s.Require().NoError(err)
	s.amount = new(big.Int).Div(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil), big.NewInt(100))

	actorKey, err := types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.actorKey = actorKey
	s.actor = core.PubkeyToAddress(actorKey.PublicKey())
	ownerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.ownerKey = ownerKey
	s.owner = core.PubkeyToAddress(ownerKey.PublicKey())
	spenderKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.spenderKey = spenderKey
	s.spender = core.PubkeyToAddress(spenderKey.PublicKey())

	unit := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
	for _, fund := range []struct {
		to    *types.Address
		value *big.Int
	}{
		{s.owner, new(big.Int).Div(unit, big.NewInt(20))},
		{s.spender, new(big.Int).Div(unit, big.NewInt(100))},
	} {
		hash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), tx.NewDynamicFeeTxConfigurator(s.actor, fund.to, fund.value, nil), s.actorKey)
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "funding %s reverted", fund.to)
		if receipt.EffectiveGasPrice != nil {
			s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
		}
		s.T().Logf("\tfunded %s with %s by actor %s (tx %s)", fund.to, fund.value, s.actor, hash)
	}
	s.T().Logf("\tPool revision %d, wrapped %s, aToken %s, owner %s, spender %s, amount %s", s.revision, s.wrapped, s.aWrapped, s.owner, s.spender, s.amount)
}

func (s *ATokenSuite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(context.Background(), s.Timeout)
	defer cancel()

	if s.spender != nil {
		left, err := s.a.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.aWrapped, s.spender))
		s.Require().NoError(err)
		if left.Sign() > 0 {
			backTx, err := s.a.Transfer(ctx, bind.NewTransactOptions(s.spenderKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewTransferRequest(s.aWrapped, s.owner, left))
			s.Require().NoError(err)
			backHash, err := backTx.Hash()
			s.Require().NoError(err)
			backReceipt, err := tx.WaitForReceipt(ctx, s.client, backHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(backReceipt.Status, "teardown aToken return reverted")
			if backReceipt.EffectiveGasPrice != nil {
				s.totalFee.Add(s.totalFee, new(big.Int).Mul(backReceipt.EffectiveGasPrice, new(big.Int).SetUint64(backReceipt.GasUsed)))
			}
			s.T().Logf("TearDownSuite: spender returned %s aToken to owner: %s", left, backHash)
		}
	}

	if s.owner != nil {
		supplied, err := s.a.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.aWrapped, s.owner))
		s.Require().NoError(err)
		if supplied.Sign() > 0 {
			withdrawTx, err := s.p.Withdraw(ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewWithdrawRequest(s.pool, s.wrapped, MaxAmount(), s.owner))
			s.Require().NoError(err)
			withdrawHash, err := withdrawTx.Hash()
			s.Require().NoError(err)
			withdrawReceipt, err := tx.WaitForReceipt(ctx, s.client, withdrawHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(withdrawReceipt.Status, "teardown withdraw reverted")
			if withdrawReceipt.EffectiveGasPrice != nil {
				s.totalFee.Add(s.totalFee, new(big.Int).Mul(withdrawReceipt.EffectiveGasPrice, new(big.Int).SetUint64(withdrawReceipt.GasUsed)))
			}
			s.T().Logf("TearDownSuite: owner withdrew %s aToken: %s", supplied, withdrawHash)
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
				s.totalFee.Add(s.totalFee, new(big.Int).Mul(unwrapReceipt.EffectiveGasPrice, new(big.Int).SetUint64(unwrapReceipt.GasUsed)))
			}
			s.T().Logf("TearDownSuite: owner unwrapped %s: %s", wrapped, unwrapHash)
		}
	}

	for _, holder := range []struct {
		addr *types.Address
		key  core.Signer
	}{
		{s.owner, s.ownerKey},
		{s.spender, s.spenderKey},
	} {
		if holder.addr == nil {
			continue
		}
		var balanceHex string
		s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("balance", holder.addr.String(), rpc.BlockTagLatest, &balanceHex)))
		balance, err := encoding.Hex.DecodeBig(balanceHex)
		s.Require().NoError(err)
		if balance.Sign() == 0 {
			continue
		}
		probe, err := tx.NewDynamicFeeTxBuilder().Build(ctx, tx.NewDynamicFeeTxConfigurator(holder.addr, s.actor, big.NewInt(1), nil), s.client)
		s.Require().NoError(err)
		probeFees, ok := probe.(*core.DynamicFeeTx)
		s.Require().True(ok)
		reserve := new(big.Int).Add(probe.MaxFee(), new(big.Int).Div(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil), big.NewInt(100_000)))
		back := new(big.Int).Sub(balance, reserve)
		if back.Sign() <= 0 {
			s.T().Logf("TearDownSuite: %s keeps %s, below the %s a return costs", holder.addr, balance, reserve)
			continue
		}
		hash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), tx.NewDynamicFeeTxConfigurator(holder.addr, s.actor, back, nil).WithGasLimit(probe.Gas()).WithGasFeeCap(probeFees.GasFeeCap).WithGasTipCap(probeFees.GasTipCap), holder.key)
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "teardown return transfer reverted")
		if receipt.EffectiveGasPrice != nil {
			s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
		}
		s.T().Logf("TearDownSuite: %s returned %s of %s to actor %s: %s", holder.addr, back, balance, s.actor, hash)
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
		s.T().Logf("ATokenSuite total fee spent: %s %s", decimal, s.NativeSymbol)
	}
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ATokenSuite) Test01LinksAndMetadataMatchTheReserve() {
	ctx := s.T().Context()
	for _, asset := range s.assets {
		aToken := s.reserves[asset.String()].ATokenAddress
		req := NewATokenRequest(aToken)

		underlying, err := s.a.UnderlyingAssetAddress(ctx, s.opts, req)
		s.Require().NoError(err, aToken.String())
		s.Require().True(underlying.Equal(&asset), "%s underlying %s, reserve %s", aToken, underlying, asset)
		pool, err := s.a.Pool(ctx, s.opts, req)
		s.Require().NoError(err, aToken.String())
		s.Require().True(pool.Equal(s.pool), "%s pool %s", aToken, pool)
		treasury, err := s.a.ReserveTreasuryAddress(ctx, s.opts, req)
		s.Require().NoError(err, aToken.String())
		s.Require().False(treasury.IsZero(), "%s has no treasury", aToken)
		incentives, err := s.a.GetIncentivesController(ctx, s.opts, req)
		s.Require().NoError(err, aToken.String())

		tokens, err := s.dp.GetReserveTokensAddresses(ctx, s.opts, NewDataProviderAssetRequest(s.data, asset.Copy()))
		s.Require().NoError(err, asset.String())
		s.Require().True(tokens.ATokenAddress.Equal(aToken), "%s data provider aToken %s", asset, tokens.ATokenAddress)

		decimals, err := s.a.Decimals(ctx, s.opts, erc20.NewDecimalsRequest(aToken))
		s.Require().NoError(err, aToken.String())
		underlyingDecimals, err := s.a.Decimals(ctx, s.opts, erc20.NewDecimalsRequest(asset.Copy()))
		s.Require().NoError(err, asset.String())
		s.Require().Equal(underlyingDecimals, decimals, "%s decimals", aToken)
		name, err := s.a.Name(ctx, s.opts, erc20.NewNameRequest(aToken))
		s.Require().NoError(err, aToken.String())
		s.Require().NotEmpty(name)
		symbol, err := s.a.Symbol(ctx, s.opts, erc20.NewSymbolRequest(aToken))
		s.Require().NoError(err, aToken.String())
		s.Require().NotEmpty(symbol)
		s.T().Logf("%s %q (%s) underlying %s treasury %s incentives %s", aToken, name, symbol, asset, treasury, incentives)
	}
}

func (s *ATokenSuite) Test02SupplyIsScaledSupplyTimesIncome() {
	ctx := s.T().Context()
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	halfRay := new(big.Int).Rsh(ray, 1)
	for _, asset := range s.assets {
		aToken := s.reserves[asset.String()].ATokenAddress
		income := s.incomes[asset.String()]
		s.Require().GreaterOrEqual(income.Cmp(ray), 0, "%s income %s below one RAY", asset, income)
		s.Require().GreaterOrEqual(income.Cmp(s.reserves[asset.String()].LiquidityIndex), 0, "%s income below the stored index", asset)

		scaled, err := s.a.ScaledTotalSupply(ctx, s.opts, NewATokenRequest(aToken))
		s.Require().NoError(err, aToken.String())
		supply, err := s.a.TotalSupply(ctx, s.opts, erc20.NewTotalSupplyRequest(aToken))
		s.Require().NoError(err, aToken.String())
		product := new(big.Int).Mul(scaled, income)
		floor := new(big.Int).Quo(product, ray)
		halfUp := new(big.Int).Quo(new(big.Int).Add(product, halfRay), ray)
		s.Require().True(supply.Cmp(floor) == 0 || supply.Cmp(halfUp) == 0, "%s total supply %s, scaled %s × income %s = %s or %s", aToken, supply, scaled, income, floor, halfUp)

		dpSupply, err := s.dp.GetATokenTotalSupply(ctx, s.opts, NewDataProviderAssetRequest(s.data, asset.Copy()))
		s.Require().NoError(err, asset.String())
		s.Require().Zero(dpSupply.Cmp(supply), "%s data provider supply %s, token %s", asset, dpSupply, supply)
	}
}

func (s *ATokenSuite) Test03PermitDomainAndNonces() {
	ctx := s.T().Context()
	stranger := types.MustNewAddressFromHex("0x00000000000000000000000000000000000Dead1")
	for _, asset := range s.assets {
		aToken := s.reserves[asset.String()].ATokenAddress
		name, err := s.a.Name(ctx, s.opts, erc20.NewNameRequest(aToken))
		s.Require().NoError(err, aToken.String())
		separator, err := s.a.DomainSeparator(ctx, s.opts, erc2612.NewDomainSeparatorRequest(aToken))
		s.Require().NoError(err, aToken.String())
		want, err := eip712.DomainSeparator(eip712.NewDomain(name, erc2612.DefaultVersion, s.chainID, aToken, nil))
		s.Require().NoError(err)
		s.Require().True(separator.Equal(want), "%s %q domain separator %s, computed %s", aToken, name, separator, want)

		nonce, err := s.a.Nonces(ctx, s.opts, erc2612.NewNoncesRequest(aToken, stranger))
		s.Require().NoError(err, aToken.String())
		s.Require().Zero(nonce.Sign(), "%s stranger nonce %s", aToken, nonce)
	}
}

func (s *ATokenSuite) Test04UserBalancesAreScaledBalancesTimesIncome() {
	ctx := s.T().Context()
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	halfRay := new(big.Int).Rsh(ray, 1)

	candidates := map[string]*types.Address{}
	windows := 0
	for offset := uint64(0); windows < 200 && offset+10 <= s.head && len(candidates) < 40; offset = offset*9/8 + 10 {
		windows++
		to := s.head - offset
		var logs []core.Log
		filter := rpc.NewLogFilter().WithFromBlock(encoding.Hex.EncodeUint64(to - 9)).WithToBlock(encoding.Hex.EncodeUint64(to)).WithAddresses(s.pool)
		if err := s.client.Call(ctx, rpc.ETHGetLogs("1", filter, &logs)); err != nil {
			s.T().Logf("no older logs below block %d: %v", to, err)
			break
		}
		supplies, err := ExtractSupplies(logs)
		s.Require().NoError(err)
		for _, e := range supplies {
			candidates[e.OnBehalfOf.String()] = e.OnBehalfOf
		}
		withdraws, err := ExtractWithdraws(logs)
		s.Require().NoError(err)
		for _, e := range withdraws {
			candidates[e.User.String()] = e.User
		}
		borrows, err := ExtractBorrows(logs)
		s.Require().NoError(err)
		for _, e := range borrows {
			candidates[e.OnBehalfOf.String()] = e.OnBehalfOf
		}
	}

	checked, positions := 0, 0
	for _, user := range candidates {
		if checked >= 6 {
			break
		}
		uc, err := s.p.GetUserConfiguration(ctx, s.opts, NewGetUserConfigurationRequest(s.pool, user))
		s.Require().NoError(err, user.String())
		if uc.IsEmpty() {
			continue
		}
		checked++
		for _, asset := range s.assets {
			aToken := s.reserves[asset.String()].ATokenAddress
			req := NewATokenUserRequest(aToken, user)
			scaled, err := s.a.ScaledBalanceOf(ctx, s.opts, req)
			s.Require().NoError(err, "%s %s", user, aToken)
			balance, err := s.a.BalanceOf(ctx, s.opts, erc20.NewBalanceOfRequest(aToken, user))
			s.Require().NoError(err, "%s %s", user, aToken)
			pair, err := s.a.GetScaledUserBalanceAndSupply(ctx, s.opts, req)
			s.Require().NoError(err, "%s %s", user, aToken)
			total, err := s.a.ScaledTotalSupply(ctx, s.opts, NewATokenRequest(aToken))
			s.Require().NoError(err, aToken.String())
			previous, err := s.a.GetPreviousIndex(ctx, s.opts, req)
			s.Require().NoError(err, "%s %s", user, aToken)

			s.Require().Zero(pair.ScaledBalance.Cmp(scaled), "%s %s pair balance", user, aToken)
			s.Require().Zero(pair.ScaledTotalSupply.Cmp(total), "%s %s pair supply", user, aToken)
			product := new(big.Int).Mul(scaled, s.incomes[asset.String()])
			floor := new(big.Int).Quo(product, ray)
			halfUp := new(big.Int).Quo(new(big.Int).Add(product, halfRay), ray)
			s.Require().True(balance.Cmp(floor) == 0 || balance.Cmp(halfUp) == 0, "%s %s balance %s, scaled %s → %s or %s", user, aToken, balance, scaled, floor, halfUp)
			if scaled.Sign() == 0 {
				continue
			}
			positions++
			s.Require().GreaterOrEqual(previous.Cmp(ray), 0, "%s %s previous index %s below one RAY", user, aToken, previous)
			s.Require().LessOrEqual(previous.Cmp(s.incomes[asset.String()]), 0, "%s %s previous index %s above income", user, aToken, previous)
			got, err := s.dp.GetUserReserveData(ctx, s.opts, NewGetUserReserveDataRequest(s.data, asset.Copy(), user))
			s.Require().NoError(err)
			s.Require().Zero(got.CurrentATokenBalance.Cmp(balance), "%s %s data provider balance", user, aToken)
			s.T().Logf("%s %s scaled %s balance %s previous index %s", user, aToken, scaled, balance, previous)
		}
	}
	s.T().Logf("%d log windows, %d candidates, %d users, %d aToken positions", windows, len(candidates), checked, positions)
	if positions == 0 {
		s.T().Skipf("no aToken position in %d log windows (%d candidates)", windows, len(candidates))
	}
}

func (s *ATokenSuite) Test05RealEventsDecode() {
	ctx := s.T().Context()
	aTokens := make([]*types.Address, 0, len(s.assets))
	byToken := map[string]*types.Address{}
	for _, asset := range s.assets {
		aToken := s.reserves[asset.String()].ATokenAddress
		aTokens = append(aTokens, aToken)
		byToken[aToken.String()] = asset.Copy()
	}

	transfers, mints, burns, windows := 0, 0, 0, 0
	for offset := uint64(0); windows < 200 && offset+10 <= s.head && mints+burns+transfers < 30; offset = offset*9/8 + 10 {
		windows++
		to := s.head - offset
		var logs []core.Log
		filter := rpc.NewLogFilter().WithFromBlock(encoding.Hex.EncodeUint64(to - 9)).WithToBlock(encoding.Hex.EncodeUint64(to)).WithAddresses(aTokens...)
		if err := s.client.Call(ctx, rpc.ETHGetLogs("1", filter, &logs)); err != nil {
			s.T().Logf("no older logs below block %d: %v", to, err)
			break
		}
		gotTransfers, err := ExtractBalanceTransfers(logs)
		s.Require().NoError(err)
		for _, e := range gotTransfers {
			s.Require().Contains(byToken, e.Contract.String())
			s.Require().GreaterOrEqual(e.Index.Cmp(new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)), 0, "transfer index %s", e.Index)
			s.Require().LessOrEqual(e.Index.Cmp(s.incomes[byToken[e.Contract.String()].String()]), 0, "transfer index %s above income", e.Index)
		}
		gotMints, err := ExtractScaledMints(logs)
		s.Require().NoError(err)
		for _, e := range gotMints {
			s.Require().Contains(byToken, e.Contract.String())
			s.Require().GreaterOrEqual(e.Index.Cmp(new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)), 0, "mint index %s", e.Index)
			if e.Value.Cmp(e.BalanceIncrease) < 0 {
				s.Require().True(e.Caller.Equal(e.OnBehalfOf), "net mint from a burn by %s for %s", e.Caller, e.OnBehalfOf)
			}
			s.Require().LessOrEqual(e.Index.Cmp(s.incomes[byToken[e.Contract.String()].String()]), 0, "mint index %s above income", e.Index)
		}
		gotBurns, err := ExtractScaledBurns(logs)
		s.Require().NoError(err)
		for _, e := range gotBurns {
			s.Require().Contains(byToken, e.Contract.String())
			s.Require().GreaterOrEqual(e.Index.Cmp(new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)), 0, "burn index %s", e.Index)
			s.Require().LessOrEqual(e.Index.Cmp(s.incomes[byToken[e.Contract.String()].String()]), 0, "burn index %s above income", e.Index)
		}
		transfers += len(gotTransfers)
		mints += len(gotMints)
		burns += len(gotBurns)
	}
	s.T().Logf("%d log windows: %d BalanceTransfer, %d Mint, %d Burn", windows, transfers, mints, burns)
	if transfers+mints+burns == 0 {
		s.T().Skipf("no aToken event in %d log windows", windows)
	}
}

func (s *ATokenSuite) Test06WrongContractsFail() {
	ctx := s.T().Context()
	codeless := types.MustNewAddressFromHex("0x00000000000000000000000000000000000Dead1")
	for name, target := range map[string]*types.Address{"pool": s.pool, "underlying": s.assets[0].Copy(), "codeless": codeless} {
		underlying, err := s.a.UnderlyingAssetAddress(ctx, s.opts, NewATokenRequest(target))
		s.Require().Error(err, "%s answered UNDERLYING_ASSET_ADDRESS with %v", name, underlying)
		scaled, err := s.a.ScaledBalanceOf(ctx, s.opts, NewATokenUserRequest(target, codeless))
		s.Require().Error(err, "%s answered scaledBalanceOf with %v", name, scaled)
		var rpcErr *rpc.ResponseError
		s.T().Logf("%s scaledBalanceOf reverted: %t (%v)", name, errors.As(err, &rpcErr) && rpcErr.Reverted(), err)
	}
}

func (s *ATokenSuite) Test07WrapAndSupplyMintsATokens() {
	opts := bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer))
	depositTx, err := s.w.Deposit(s.ctx, opts, weth.NewDepositRequest(s.wrapped, s.amount))
	s.Require().NoError(err)
	depositHash, err := depositTx.Hash()
	s.Require().NoError(err)
	depositReceipt, err := tx.WaitForReceipt(s.ctx, s.client, depositHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(depositReceipt.Status, "wrap reverted")
	fee := new(big.Int).Mul(depositReceipt.EffectiveGasPrice, new(big.Int).SetUint64(depositReceipt.GasUsed))

	approveTx, err := s.erc.Approve(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(s.wrapped, s.pool, s.amount))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve reverted")
	fee.Add(fee, new(big.Int).Mul(approveReceipt.EffectiveGasPrice, new(big.Int).SetUint64(approveReceipt.GasUsed)))

	supplyTx, err := s.p.Supply(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewSupplyRequest(s.pool, s.wrapped, s.amount, s.owner, 0))
	s.Require().NoError(err)
	supplyHash, err := supplyTx.Hash()
	s.Require().NoError(err)
	supplyReceipt, err := tx.WaitForReceipt(s.ctx, s.client, supplyHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(supplyReceipt.Status, "supply reverted")
	fee.Add(fee, new(big.Int).Mul(supplyReceipt.EffectiveGasPrice, new(big.Int).SetUint64(supplyReceipt.GasUsed)))
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, fee)
	s.mu.Unlock()

	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(supplyReceipt.BlockNumber))
	scaled, err := s.a.ScaledBalanceOf(s.ctx, after, NewATokenUserRequest(s.aWrapped, s.owner))
	s.Require().NoError(err)
	index, err := s.p.GetReserveNormalizedIncome(s.ctx, after, NewGetReserveNormalizedIncomeRequest(s.pool, s.wrapped))
	s.Require().NoError(err)
	want, err := ATokenBalance(s.revision, scaled, index)
	s.Require().NoError(err)
	balance, err := s.a.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.aWrapped, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(want.Cmp(balance), "aToken balance %s, scaled %s × index %s = %s", balance, scaled, index, want)
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	lost := new(big.Int).Sub(s.amount, balance)
	bound := new(big.Int).Quo(new(big.Int).Add(index, new(big.Int).Sub(ray, big.NewInt(1))), ray)
	s.Require().GreaterOrEqual(lost.Sign(), 0, "supplied %s, aToken balance %s", s.amount, balance)
	s.Require().LessOrEqual(lost.Cmp(bound), 0, "supplied %s, aToken balance %s loses %s, more than ceil(index) %s", s.amount, balance, lost, bound)

	s.T().Logf("AToken %s Test07WrapAndSupplyMintsATokens Result", s.aWrapped)
	s.T().Logf("\tWrap %s: %s (block %d, gas %d/%d)", s.amount, depositHash, depositReceipt.BlockNumber, depositReceipt.GasUsed, depositTx.Gas())
	s.T().Logf("\tApprove Pool: %s (block %d, gas %d/%d)", approveHash, approveReceipt.BlockNumber, approveReceipt.GasUsed, approveTx.Gas())
	s.T().Logf("\tSupply: %s (block %d, gas %d/%d)", supplyHash, supplyReceipt.BlockNumber, supplyReceipt.GasUsed, supplyTx.Gas())
	s.T().Logf("\towner %s scaled %s, index %s, balance %s (rounding lost %s of %s, bound %s), fees %s", s.owner, scaled, index, balance, lost, s.amount, bound, fee)
}

func (s *ATokenSuite) Test08PreviewsReturnOneBoolWord() {
	ownerCall := bind.NewCallOptions().WithFrom(s.owner)
	quarter := new(big.Int).Div(s.amount, big.NewInt(4))

	ok, err := s.a.CallTransfer(s.ctx, ownerCall, erc20.NewTransferRequest(s.aWrapped, s.spender, quarter))
	s.Require().NoError(err)
	s.Require().True(ok)
	ok, err = s.a.CallApprove(s.ctx, ownerCall, erc20.NewApproveRequest(s.aWrapped, s.spender, quarter))
	s.Require().NoError(err)
	s.Require().True(ok)
	calldata, err := erc20.EncodeTransfer(s.spender, quarter)
	s.Require().NoError(err)
	raw, err := bind.Call(s.ctx, s.client, ownerCall, s.aWrapped, calldata)
	s.Require().NoError(err)
	s.Require().Len(raw, 32, "aToken transfer reply %x", raw)

	codeless := types.MustNewAddressFromHex("0x00000000000000000000000000000000000Dead1")
	raw, err = bind.Call(s.ctx, s.client, ownerCall, codeless, calldata)
	s.Require().NoError(err)
	s.Require().Empty(raw)
	erc20OK, err := s.erc.CallTransfer(s.ctx, ownerCall, erc20.NewTransferRequest(codeless, s.spender, quarter))
	s.Require().NoError(err)
	s.Require().True(erc20OK, "erc20 still treats an empty reply as success")
	ok, err = s.a.CallTransfer(s.ctx, ownerCall, erc20.NewTransferRequest(codeless, s.spender, quarter))
	s.Require().False(ok)
	s.Require().EqualError(err, "aavev3: callTransfer: reply is 0 bytes, want one 32-byte bool")
	ok, err = s.a.CallApprove(s.ctx, ownerCall, erc20.NewApproveRequest(codeless, s.spender, quarter))
	s.Require().False(ok)
	s.Require().EqualError(err, "aavev3: callApprove: reply is 0 bytes, want one 32-byte bool")

	ok, err = s.a.CallTransfer(s.ctx, ownerCall, erc20.NewTransferRequest(s.aWrapped, s.spender, new(big.Int).Mul(s.amount, big.NewInt(2))))
	s.Require().False(ok)
	s.Require().Error(err)
	s.Require().NotErrorIs(err, bind.ErrInvalidRequest)
	s.Require().ErrorContains(err, "aavev3: callTransfer: ")
	overBalance := err

	var nonceHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetTransactionCount("nonce", s.owner.String(), rpc.BlockTagLatest, &nonceHex)))
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	signed, err := s.a.Transfer(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewTransferRequest(s.aWrapped, zero, quarter))
	s.Require().Nil(signed)
	s.Require().EqualError(err, "aavev3: transfer: invalid request: to is the zero address")
	signed, err = s.a.Transfer(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)).WithValue(big.NewInt(1)), erc20.NewTransferRequest(s.aWrapped, s.spender, quarter))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, bind.ErrInvalidRequest)
	var nonceAfterHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetTransactionCount("nonce", s.owner.String(), rpc.BlockTagLatest, &nonceAfterHex)))
	s.Require().Equal(nonceHex, nonceAfterHex, "a rejected transfer must not send")

	s.T().Logf("AToken %s Test08PreviewsReturnOneBoolWord Result", s.aWrapped)
	s.T().Logf("\tcallTransfer/callApprove %s to %s: true, raw reply %d bytes", quarter, s.spender, 32)
	s.T().Logf("\tcodeless %s: raw reply 0 bytes, erc20 says %t, aToken preview rejects it", codeless, erc20OK)
	s.T().Logf("\tover-balance preview: %v", overBalance)
	s.T().Logf("\tzero recipient and nonzero value rejected before signing, owner nonce stays %s", nonceHex)
}

func (s *ATokenSuite) Test09TransferMovesPredictedScaled() {
	amount := new(big.Int).Div(s.amount, big.NewInt(4))
	transferTx, err := s.a.Transfer(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewTransferRequest(s.aWrapped, s.spender, amount))
	s.Require().NoError(err)
	hash, err := transferTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "transfer reverted")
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

	ownerBefore, err := s.a.ScaledBalanceOf(s.ctx, before, NewATokenUserRequest(s.aWrapped, s.owner))
	s.Require().NoError(err)
	ownerAfter, err := s.a.ScaledBalanceOf(s.ctx, after, NewATokenUserRequest(s.aWrapped, s.owner))
	s.Require().NoError(err)
	spenderBefore, err := s.a.ScaledBalanceOf(s.ctx, before, NewATokenUserRequest(s.aWrapped, s.spender))
	s.Require().NoError(err)
	spenderAfter, err := s.a.ScaledBalanceOf(s.ctx, after, NewATokenUserRequest(s.aWrapped, s.spender))
	s.Require().NoError(err)
	totalBefore, err := s.a.ScaledTotalSupply(s.ctx, before, NewATokenRequest(s.aWrapped))
	s.Require().NoError(err)
	totalAfter, err := s.a.ScaledTotalSupply(s.ctx, after, NewATokenRequest(s.aWrapped))
	s.Require().NoError(err)
	sent := new(big.Int).Sub(ownerBefore, ownerAfter)
	received := new(big.Int).Sub(spenderAfter, spenderBefore)
	s.Require().Zero(want.Cmp(sent), "predicted scaled %s, owner sent %s", want, sent)
	s.Require().Zero(want.Cmp(received), "predicted scaled %s, spender received %s", want, received)
	s.Require().Zero(totalBefore.Cmp(totalAfter), "scaled total supply moved %s -> %s", totalBefore, totalAfter)

	moves, err := ExtractBalanceTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(moves, 1)
	s.Require().True(moves[0].Contract.Equal(s.aWrapped))
	s.Require().True(moves[0].From.Equal(s.owner))
	s.Require().True(moves[0].To.Equal(s.spender))
	s.Require().Zero(want.Cmp(moves[0].Value), "BalanceTransfer value %s, predicted scaled %s", moves[0].Value, want)
	s.Require().Zero(index.Cmp(moves[0].Index), "BalanceTransfer index %s, predicted %s", moves[0].Index, index)
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	var direct *erc20.TransferEvent
	for i := range transfers {
		if transfers[i].Contract.Equal(s.aWrapped) && transfers[i].From.Equal(s.owner) && transfers[i].To.Equal(s.spender) {
			s.Require().Nil(direct, "two owner -> spender Transfer events")
			direct = &transfers[i]
		}
	}
	s.Require().NotNil(direct, "no owner -> spender Transfer event")
	shown, err := ATokenBalance(s.revision, want, index)
	s.Require().NoError(err)
	s.Require().True(direct.Value.Cmp(amount) == 0 || direct.Value.Cmp(shown) == 0, "Transfer value %s, requested %s, scaled back %s", direct.Value, amount, shown)
	spenderBalance, err := s.a.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.aWrapped, s.spender))
	s.Require().NoError(err)
	predictedBalance, err := ATokenBalance(s.revision, spenderAfter, index)
	s.Require().NoError(err)
	s.Require().Zero(predictedBalance.Cmp(spenderBalance), "spender balance %s, predicted %s", spenderBalance, predictedBalance)

	s.T().Logf("AToken %s Test09TransferMovesPredictedScaled Result", s.aWrapped)
	s.T().Logf("\tTx: %s (block %d, ts %d, gas %d/%d, fee %s, %d logs)", hash, receipt.BlockNumber, block.Timestamp, receipt.GasUsed, transferTx.Gas(), fee, len(receipt.Logs))
	s.T().Logf("\tindex at tx %s (stored %s, rate %s, updated %d)", index, pre.LiquidityIndex, pre.CurrentLiquidityRate, pre.LastUpdateTimestamp)
	s.T().Logf("\tScaledWithdraw(%d, %s, index) = %s; owner scaled %s -> %s, spender %s -> %s, total %s", s.revision, amount, want, ownerBefore, ownerAfter, spenderBefore, spenderAfter, totalAfter)
	s.T().Logf("\tBalanceTransfer %s -> %s value %s index %s; Transfer value %s", moves[0].From, moves[0].To, moves[0].Value, moves[0].Index, direct.Value)
	s.T().Logf("\tspender balance %s", spenderBalance)
}

func (s *ATokenSuite) Test10ApproveSetsAllowance() {
	amount := new(big.Int).Div(s.amount, big.NewInt(4))
	ok, err := s.a.CallApprove(s.ctx, bind.NewCallOptions().WithFrom(s.owner), erc20.NewApproveRequest(s.aWrapped, s.spender, amount))
	s.Require().NoError(err)
	s.Require().True(ok)
	approveTx, err := s.a.Approve(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(s.aWrapped, s.spender, amount))
	s.Require().NoError(err)
	hash, err := approveTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approve reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, fee)
	s.mu.Unlock()

	allowance, err := s.a.Allowance(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewAllowanceRequest(s.aWrapped, s.owner, s.spender))
	s.Require().NoError(err)
	s.Require().Zero(amount.Cmp(allowance), "allowance %s, approved %s", allowance, amount)
	approvals, err := erc20.ExtractApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(approvals, 1)
	s.Require().True(approvals[0].Contract.Equal(s.aWrapped))
	s.Require().True(approvals[0].Owner.Equal(s.owner))
	s.Require().True(approvals[0].Spender.Equal(s.spender))
	s.Require().Zero(amount.Cmp(approvals[0].Value))

	s.T().Logf("AToken %s Test10ApproveSetsAllowance Result", s.aWrapped)
	s.T().Logf("\tTx: %s (block %d, gas %d/%d, fee %s)", hash, receipt.BlockNumber, receipt.GasUsed, approveTx.Gas(), fee)
	s.T().Logf("\tApproval %s -> %s value %s, allowance %s", approvals[0].Owner, approvals[0].Spender, approvals[0].Value, allowance)
}

func (s *ATokenSuite) Test11TransferFromSpendsAllowance() {
	amount := new(big.Int).Div(s.amount, big.NewInt(8))
	ok, err := s.a.CallTransferFrom(s.ctx, bind.NewCallOptions().WithFrom(s.spender), erc20.NewTransferFromRequest(s.aWrapped, s.owner, s.spender, amount))
	s.Require().NoError(err)
	s.Require().True(ok)
	fromTx, err := s.a.TransferFrom(s.ctx, bind.NewTransactOptions(s.spenderKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewTransferFromRequest(s.aWrapped, s.owner, s.spender, amount))
	s.Require().NoError(err)
	hash, err := fromTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "transferFrom reverted")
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
	ownerBefore, err := s.a.ScaledBalanceOf(s.ctx, before, NewATokenUserRequest(s.aWrapped, s.owner))
	s.Require().NoError(err)
	ownerAfter, err := s.a.ScaledBalanceOf(s.ctx, after, NewATokenUserRequest(s.aWrapped, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(want.Cmp(new(big.Int).Sub(ownerBefore, ownerAfter)), "predicted scaled %s, owner %s -> %s", want, ownerBefore, ownerAfter)

	allowanceBefore, err := s.a.Allowance(s.ctx, before, erc20.NewAllowanceRequest(s.aWrapped, s.owner, s.spender))
	s.Require().NoError(err)
	allowanceAfter, err := s.a.Allowance(s.ctx, after, erc20.NewAllowanceRequest(s.aWrapped, s.owner, s.spender))
	s.Require().NoError(err)
	spent := new(big.Int).Sub(allowanceBefore, allowanceAfter)
	wantSpent := amount
	if s.revision >= 9 {
		full, err := ATokenBalance(s.revision, ownerBefore, index)
		s.Require().NoError(err)
		rest, err := ATokenBalance(s.revision, new(big.Int).Sub(ownerBefore, want), index)
		s.Require().NoError(err)
		wantSpent = new(big.Int).Sub(full, rest)
		if wantSpent.Cmp(allowanceBefore) > 0 {
			wantSpent = allowanceBefore
		}
	}
	s.Require().Zero(wantSpent.Cmp(spent), "allowance spent %s, predicted %s (requested %s)", spent, wantSpent, amount)
	moves, err := ExtractBalanceTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(moves, 1)
	s.Require().True(moves[0].From.Equal(s.owner))
	s.Require().True(moves[0].To.Equal(s.spender))
	s.Require().Zero(want.Cmp(moves[0].Value))

	s.T().Logf("AToken %s Test11TransferFromSpendsAllowance Result", s.aWrapped)
	s.T().Logf("\tTx: %s by spender %s (block %d, gas %d/%d, fee %s)", hash, s.spender, receipt.BlockNumber, receipt.GasUsed, fromTx.Gas(), fee)
	s.T().Logf("\tScaledWithdraw(%d, %s, %s) = %s; owner scaled %s -> %s", s.revision, amount, index, want, ownerBefore, ownerAfter)
	s.T().Logf("\tallowance %s -> %s, spent %s = predicted %s (requested %s, revision %d)", allowanceBefore, allowanceAfter, spent, wantSpent, amount, s.revision)
}

func (s *ATokenSuite) Test12TransferFromBeyondAllowanceFails() {
	allowance, err := s.a.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.aWrapped, s.owner, s.spender))
	s.Require().NoError(err)
	over := new(big.Int).Add(allowance, big.NewInt(1))
	ok, err := s.a.CallTransferFrom(s.ctx, bind.NewCallOptions().WithFrom(s.spender), erc20.NewTransferFromRequest(s.aWrapped, s.owner, s.spender, over))
	s.Require().False(ok)
	s.Require().Error(err)
	s.Require().NotErrorIs(err, bind.ErrInvalidRequest)
	s.Require().ErrorContains(err, "aavev3: callTransferFrom: ")
	var rpcErr *rpc.ResponseError
	s.Require().ErrorAs(err, &rpcErr)
	s.Require().True(rpcErr.Reverted(), "%v", err)

	if s.revision >= 9 {
		s.Require().ErrorIs(err, erc20.ErrInsufficientAllowance)
	}
	preview := err

	signed, err := s.a.TransferFrom(s.ctx, bind.NewTransactOptions(s.spenderKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewTransferFromRequest(s.aWrapped, s.owner, s.spender, over))
	s.Require().Nil(signed, "an estimate revert must not sign")
	s.Require().ErrorContains(err, "aavev3: transferFrom: ")
	if s.revision >= 9 {
		s.Require().ErrorIs(err, erc20.ErrInsufficientAllowance)
	}

	s.T().Logf("AToken %s Test12TransferFromBeyondAllowanceFails Result", s.aWrapped)
	s.T().Logf("\tallowance %s, asked %s", allowance, over)
	s.T().Logf("\tpreview: %v", preview)
	s.T().Logf("\tsend: %v", err)
}

func (s *ATokenSuite) Test13PermitSetsAllowanceAndNonce() {
	amount := new(big.Int).Div(s.amount, big.NewInt(16))
	name, err := s.a.Name(s.ctx, nil, erc20.NewNameRequest(s.aWrapped))
	s.Require().NoError(err)
	nonce, err := s.a.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.aWrapped, s.owner))
	s.Require().NoError(err)
	var head core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
	deadline := new(big.Int).SetUint64(head.Timestamp + 3600)
	domain := eip712.NewDomain(name, erc2612.DefaultVersion, s.chainID, s.aWrapped, nil)
	sig, err := erc2612.NewPermit(s.owner, s.spender, amount, nonce, deadline).Sign(domain, s.ownerKey)
	s.Require().NoError(err)

	permitTx, err := s.a.Permit(s.ctx, bind.NewTransactOptions(s.spenderKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc2612.NewPermitRequest(s.aWrapped, s.owner, s.spender, amount, deadline, sig))
	s.Require().NoError(err)
	hash, err := permitTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "permit reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, fee)
	s.mu.Unlock()

	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	allowance, err := s.a.Allowance(s.ctx, after, erc20.NewAllowanceRequest(s.aWrapped, s.owner, s.spender))
	s.Require().NoError(err)
	s.Require().Zero(amount.Cmp(allowance), "allowance %s, permitted %s", allowance, amount)
	nonceAfter, err := s.a.Nonces(s.ctx, after, erc2612.NewNoncesRequest(s.aWrapped, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(1)).Cmp(nonceAfter), "nonce %s -> %s", nonce, nonceAfter)

	replay, err := s.a.Permit(s.ctx, bind.NewTransactOptions(s.spenderKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc2612.NewPermitRequest(s.aWrapped, s.owner, s.spender, amount, deadline, sig))
	s.Require().Nil(replay, "a replayed permit must fail at estimation")
	s.Require().ErrorContains(err, "aavev3: permit: ")

	s.T().Logf("AToken %s Test13PermitSetsAllowanceAndNonce Result", s.aWrapped)
	s.T().Logf("\tdomain %q version %s chain %s; owner %s signed %s for spender %s, nonce %s, deadline %s", name, erc2612.DefaultVersion, s.chainID, s.owner, amount, s.spender, nonce, deadline)
	s.T().Logf("\tTx: %s sent by spender (block %d, gas %d/%d, fee %s)", hash, receipt.BlockNumber, receipt.GasUsed, permitTx.Gas(), fee)
	s.T().Logf("\tallowance %s, nonce %s -> %s", allowance, nonce, nonceAfter)
	s.T().Logf("\treplay: %v", err)
}

func (s *ATokenSuite) Test14ExpiredPermitMapsToInvalidExpiration() {
	name, err := s.a.Name(s.ctx, nil, erc20.NewNameRequest(s.aWrapped))
	s.Require().NoError(err)
	nonce, err := s.a.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.aWrapped, s.owner))
	s.Require().NoError(err)
	var head core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &head)))
	deadline := new(big.Int).SetUint64(head.Timestamp - 600)
	sig, err := erc2612.NewPermit(s.owner, s.spender, big.NewInt(1), nonce, deadline).Sign(eip712.NewDomain(name, erc2612.DefaultVersion, s.chainID, s.aWrapped, nil), s.ownerKey)
	s.Require().NoError(err)

	signed, err := s.a.Permit(s.ctx, bind.NewTransactOptions(s.spenderKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc2612.NewPermitRequest(s.aWrapped, s.owner, s.spender, big.NewInt(1), deadline, sig))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, ErrInvalidExpiration)
	var rpcErr *rpc.ResponseError
	s.Require().ErrorAs(err, &rpcErr)
	s.Require().NotContains(err.Error(), "erc2612: ")

	s.T().Logf("AToken %s Test14ExpiredPermitMapsToInvalidExpiration Result", s.aWrapped)
	s.T().Logf("\thead ts %d, deadline %s", head.Timestamp, deadline)
	s.T().Logf("\terror: %v", err)
}

func (s *ATokenSuite) Test15SpenderReturnsBalance() {
	balance, err := s.a.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.aWrapped, s.spender))
	s.Require().NoError(err)
	s.Require().Positive(balance.Sign())
	backTx, err := s.a.Transfer(s.ctx, bind.NewTransactOptions(s.spenderKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewTransferRequest(s.aWrapped, s.owner, balance))
	s.Require().NoError(err)
	hash, err := backTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "return transfer reverted")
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
	moved, err := ScaledWithdraw(s.revision, balance, index)
	s.Require().NoError(err)
	held, err := s.a.ScaledBalanceOf(s.ctx, before, NewATokenUserRequest(s.aWrapped, s.spender))
	s.Require().NoError(err)
	left, err := s.a.ScaledBalanceOf(s.ctx, after, NewATokenUserRequest(s.aWrapped, s.spender))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(held, moved).Cmp(left), "spender scaled %s - moved %s, chain left %s", held, moved, left)
	shown, err := s.a.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.aWrapped, s.spender))
	s.Require().NoError(err)
	wantShown, err := ATokenBalance(s.revision, left, index)
	s.Require().NoError(err)
	s.Require().Zero(wantShown.Cmp(shown), "spender shows %s, predicted %s", shown, wantShown)

	s.T().Logf("AToken %s Test15SpenderReturnsBalance Result", s.aWrapped)
	s.T().Logf("\tTx: %s (block %d, ts %d, gas %d/%d, fee %s)", hash, receipt.BlockNumber, block.Timestamp, receipt.GasUsed, backTx.Gas(), fee)
	s.T().Logf("\tsent the %s read before the tx; index at tx %s, scaled moved %s of %s", balance, index, moved, held)
	s.T().Logf("\tinterest accrued between the read and the tx stays with the spender: scaled %s, balance %s (teardown returns it)", left, shown)
}
