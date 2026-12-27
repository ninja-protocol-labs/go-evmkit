package v4

import (
	"context"
	"math/big"
	"strconv"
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
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type NativeTokenGatewaySuite struct {
	suite.Suite

	RPCURL     string
	GatewayHex string
	SpokeNames []string
	SpokeHexes []string

	Write               bool
	Label               string
	ChainID             int
	PrivateKeyHex       string
	NativeSymbol        string
	NativeDecimals      int
	WriteSpoke          string
	ReserveID           int64
	CollateralAmount    string
	BorrowAmount        string
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration

	client   rpc.Client
	g        *NativeTokenGateway
	sp       *Spoke
	erc      *erc20.ERC20
	gateway  *types.Address
	opts     *bind.CallOptions
	stranger *types.Address
	rich     *rpc.StateOverride
	wrapper  *types.Address
	wSymbol  string
	nd       uint8

	spokes     []*types.Address
	registered []bool
	wrapIDs    []int64
	otherIDs   []int64

	key      core.Signer
	actor    *types.Address
	writeIdx int
	spoke    *types.Address
	id       *big.Int
	cAmount  *big.Int
	bAmount  *big.Int

	startNative *big.Int
	startW      *big.Int

	txs       []spokeTx
	supplied  *big.Int
	withdrawn *big.Int
	borrowed  *big.Int
	repaid    *big.Int
	sent      *big.Int
	refunded  *big.Int
}

func TestNativeTokenGatewaySuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	plans := map[string]struct {
		spoke            string
		reserve          int64
		cAmount, bAmount string
	}{
		"AaveV4Ethereum":  {spoke: "MAIN_SPOKE", reserve: 0, cAmount: "2000000000000000", bAmount: "200000000000000"},
		"AaveV4Avalanche": {spoke: "MAIN_SPOKE", reserve: 0, cAmount: "1000000000000000000", bAmount: "100000000000000000"},
	}
	ran := false
	for _, d := range c.Addresses.Protocol.Aave.V4 {
		if d.NativeTokenGateway == "" {
			continue
		}
		ran = true
		var names, hexes []string
		for _, sp := range d.Spokes {
			names = append(names, sp.Name)
			hexes = append(hexes, sp.Spoke)
		}
		p, planned := plans[d.Deployment]
		t.Run(d.Deployment, func(t *testing.T) {
			suite.Run(t, &NativeTokenGatewaySuite{
				RPCURL:              c.RPCURL,
				GatewayHex:          d.NativeTokenGateway,
				SpokeNames:          names,
				SpokeHexes:          hexes,
				Write:               planned && c.ActorPrivateKeyHex != "",
				Label:               d.Deployment,
				ChainID:             c.Constant.ChainID,
				PrivateKeyHex:       c.ActorPrivateKeyHex,
				NativeSymbol:        c.Constant.NativeSymbol,
				NativeDecimals:      c.Constant.NativeDecimals,
				WriteSpoke:          p.spoke,
				ReserveID:           p.reserve,
				CollateralAmount:    p.cAmount,
				BorrowAmount:        p.bAmount,
				ReceiptPollInterval: c.Constant.ReceiptPollInterval,
				ReceiptTimeout:      max(c.Constant.ReceiptTimeout, 3*time.Minute),
			})
		})
	}
	if !ran {
		t.Skip("testenv: no Aave V4 NativeTokenGateway configured for this network")
	}
}

func (s *NativeTokenGatewaySuite) SetupSuite() {
	ctx := s.T().Context()
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.g = NewNativeTokenGateway(s.client)
	s.sp = NewSpoke(s.client)
	s.erc = erc20.New(s.client)
	s.gateway = types.MustNewAddressFromHex(s.GatewayHex)
	s.nd = uint8(s.NativeDecimals)

	var head string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHBlockNumber("1", &head)))
	s.opts = bind.NewCallOptions().WithBlock(head)
	n, err := strconv.ParseUint(head, 0, 64)
	s.Require().NoError(err)

	key, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.stranger = core.PubkeyToAddress(key.PublicKey())
	s.rich = rpc.NewStateOverride().WithBalance(s.stranger, new(big.Int).Exp(big.NewInt(10), big.NewInt(24), nil))

	s.wrapper, err = s.g.GetNativeTokenWrapper(ctx, s.opts, NewGatewayRequest(s.gateway))
	s.Require().NoError(err)
	s.wSymbol, err = s.erc.Symbol(ctx, s.opts, erc20.NewSymbolRequest(s.wrapper))
	s.Require().NoError(err)

	s.T().Logf("==================== Aave V4 NativeTokenGateway: %s ====================", s.Label)
	s.T().Logf("Chain %d, gateway %s, wrapper %s (%s), %d spokes at block %d", s.ChainID, s.gateway, s.wSymbol, s.wrapper, len(s.SpokeHexes), n)
	for i, h := range s.SpokeHexes {
		spoke := types.MustNewAddressFromHex(h)
		registered, err := s.g.IsSpokeRegistered(ctx, s.opts, NewIsSpokeRegisteredRequest(s.gateway, spoke))
		s.Require().NoError(err)
		wrapID, otherID := int64(-1), int64(-1)
		if registered {
			count, err := s.sp.GetReserveCount(ctx, s.opts, NewSpokeRequest(spoke))
			s.Require().NoError(err)
			for j := range count.Int64() {
				r, err := s.sp.GetReserve(ctx, s.opts, NewSpokeReserveRequest(spoke, big.NewInt(j)))
				s.Require().NoError(err)
				if r.Underlying.Equal(s.wrapper) && wrapID < 0 {
					wrapID = j
				}
				if !r.Underlying.Equal(s.wrapper) && otherID < 0 {
					otherID = j
				}
			}
		}
		s.spokes = append(s.spokes, spoke)
		s.registered = append(s.registered, registered)
		s.wrapIDs = append(s.wrapIDs, wrapID)
		s.otherIDs = append(s.otherIDs, otherID)
		s.T().Logf("\t%-22s %s registered %-5t %s reserve %d, first other reserve %d", s.SpokeNames[i], spoke, registered, s.wSymbol, wrapID, otherID)
		if s.SpokeNames[i] == s.WriteSpoke {
			s.spoke = spoke
			s.writeIdx = i
		}
	}

	if !s.Write {
		return
	}
	s.Require().NotNil(s.spoke, "write spoke %s is not in testenv", s.WriteSpoke)
	if err := bind.CheckChainID(ctx, s.client, uint64(s.ChainID)); err != nil {
		s.T().Errorf("write plan for %s targets chain %d: %v; writes are skipped before any transaction", s.Label, s.ChainID, err)
		s.Write = false
		return
	}
	s.supplied, s.withdrawn = big.NewInt(0), big.NewInt(0)
	s.borrowed, s.repaid = big.NewInt(0), big.NewInt(0)
	s.sent, s.refunded = big.NewInt(0), big.NewInt(0)
	s.id = big.NewInt(s.ReserveID)

	key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.key = key
	s.actor = core.PubkeyToAddress(key.PublicKey())

	var ok bool
	s.cAmount, ok = new(big.Int).SetString(s.CollateralAmount, 10)
	s.Require().True(ok)
	s.bAmount, ok = new(big.Int).SetString(s.BorrowAmount, 10)
	s.Require().True(ok)

	r, err := s.sp.GetReserve(ctx, nil, NewSpokeReserveRequest(s.spoke, s.id))
	s.Require().NoError(err)
	s.Require().True(r.Underlying.Equal(s.wrapper), "reserve %d underlying %s is not the wrapper", s.ReserveID, r.Underlying)
	cfg, err := s.sp.GetReserveConfig(ctx, nil, NewSpokeReserveRequest(s.spoke, s.id))
	s.Require().NoError(err)
	dyn, err := s.sp.GetDynamicReserveConfig(ctx, nil, NewGetDynamicReserveConfigRequest(s.spoke, s.id, r.DynamicConfigKey))
	s.Require().NoError(err)
	total, err := s.sp.GetReserveSuppliedAssets(ctx, nil, NewSpokeReserveRequest(s.spoke, s.id))
	s.Require().NoError(err)
	debt, err := s.sp.GetReserveTotalDebt(ctx, nil, NewSpokeReserveRequest(s.spoke, s.id))
	s.Require().NoError(err)
	active, err := s.sp.IsPositionManagerActive(ctx, nil, NewIsPositionManagerActiveRequest(s.spoke, s.gateway))
	s.Require().NoError(err)
	s.Require().True(active, "gateway is not an active position manager on %s", s.spoke)

	supplied, err := s.sp.GetUserSuppliedAssets(ctx, nil, NewSpokeUserReserveRequest(s.spoke, s.id, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(supplied.Sign(), "actor already supplies reserve %d", s.ReserveID)
	userDebt, err := s.sp.GetUserTotalDebt(ctx, nil, NewSpokeUserReserveRequest(s.spoke, s.id, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(userDebt.Sign(), "actor already borrows reserve %d", s.ReserveID)
	approved, err := s.sp.IsPositionManager(ctx, nil, NewIsPositionManagerRequest(s.spoke, s.actor, s.gateway))
	s.Require().NoError(err)
	s.Require().False(approved, "gateway is still approved as the actor's position manager")

	var nativeHex string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("native", s.actor.String(), rpc.BlockTagLatest, &nativeHex)))
	s.startNative, err = encoding.Hex.DecodeBig(nativeHex)
	s.Require().NoError(err)
	s.Require().Positive(s.startNative.Cmp(s.cAmount), "actor holds %s native, needs more than %s", s.startNative, s.cAmount)
	s.startW, err = s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.wrapper, s.actor))
	s.Require().NoError(err)

	cText, _ := ops.FormatUnits(s.cAmount, s.nd)
	bText, _ := ops.FormatUnits(s.bAmount, s.nd)
	payText, _ := ops.FormatUnits(new(big.Int).Div(new(big.Int).Mul(s.bAmount, big.NewInt(3)), big.NewInt(2)), s.nd)
	totalText, _ := ops.FormatUnits(total, s.nd)
	debtText, _ := ops.FormatUnits(debt, s.nd)
	nativeText, _ := ops.FormatUnits(s.startNative, s.nd)
	wText, _ := ops.FormatUnits(s.startW, s.nd)
	s.T().Logf("Write on %s %s, actor %s", s.WriteSpoke, s.spoke, s.actor)
	s.T().Logf("Plan: approve the gateway, supply %s %s as collateral, borrow %s %s, repay with %s %s (overpay refunded), withdraw all, collateral off, revoke", cText, s.NativeSymbol, bText, s.NativeSymbol, payText, s.NativeSymbol)
	s.T().Logf("Reserve %d: underlying %s decimals %d hub %s asset %d", s.ReserveID, r.Underlying, r.Decimals, r.Hub, r.AssetID)
	s.T().Logf("\tcollateral factor %.2f%%, borrowable %t, paused %t, frozen %t, collateral risk %s", float64(dyn.CollateralFactor)/100, cfg.Borrowable, cfg.Paused, cfg.Frozen, cfg.CollateralRisk)
	s.T().Logf("\tspoke totals: supplied %s, debt %s", totalText, debtText)
	s.T().Logf("Start balances")
	s.T().Logf("\t%-8s %s (native)", s.NativeSymbol, nativeText)
	s.T().Logf("\t%-8s %s (%s, the gateway never touches it)", s.wSymbol, wText, s.wrapper)
}

func (s *NativeTokenGatewaySuite) Test01WrapperMatchesWrappedReserve() {
	s.Require().False(s.wrapper.IsZero())
	s.Require().Equal("W"+s.NativeSymbol, s.wSymbol)
	decimals, err := s.erc.Decimals(s.T().Context(), s.opts, erc20.NewDecimalsRequest(s.wrapper))
	s.Require().NoError(err)
	s.Require().Equal(s.nd, decimals)

	s.T().Logf("Gateway %s Test01WrapperMatchesWrappedReserve Result", s.gateway)
	s.T().Logf("\twrapper %s symbol %s decimals %d", s.wrapper, s.wSymbol, decimals)
	for i := range s.spokes {
		if s.wrapIDs[i] < 0 {
			continue
		}
		r, err := s.sp.GetReserve(s.T().Context(), s.opts, NewSpokeReserveRequest(s.spokes[i], big.NewInt(s.wrapIDs[i])))
		s.Require().NoError(err)
		s.Require().True(r.Underlying.Equal(s.wrapper))
		s.T().Logf("\t%s reserve %d underlying %s = wrapper", s.SpokeNames[i], s.wrapIDs[i], r.Underlying)
	}
	if s.Write {
		s.Require().Equal(s.ReserveID, s.wrapIDs[s.writeIdx])
	}
}

func (s *NativeTokenGatewaySuite) Test02SpokesRegistered() {
	ctx := s.T().Context()
	count := 0
	s.T().Logf("Gateway %s Test02SpokesRegistered Result", s.gateway)
	for i := range s.spokes {
		registered, err := s.g.IsSpokeRegistered(ctx, s.opts, NewIsSpokeRegisteredRequest(s.gateway, s.spokes[i]))
		s.Require().NoError(err)
		s.Require().Equal(s.registered[i], registered)
		active, err := s.sp.IsPositionManagerActive(ctx, s.opts, NewIsPositionManagerActiveRequest(s.spokes[i], s.gateway))
		s.Require().NoError(err)
		if registered {
			count++
		}
		s.T().Logf("\t%-22s %s registered %-5t position manager active %t", s.SpokeNames[i], s.spokes[i], registered, active)
	}
	s.Require().Positive(count)
	stranger, err := s.g.IsSpokeRegistered(ctx, s.opts, NewIsSpokeRegisteredRequest(s.gateway, s.stranger))
	s.Require().NoError(err)
	s.Require().False(stranger)
	s.T().Logf("\t%d of %d testenv spokes registered, random address %s registered %t", count, len(s.spokes), s.stranger, stranger)
}

func (s *NativeTokenGatewaySuite) Test03RescueGuardian() {
	guardian, err := s.g.GetRescueGuardian(s.T().Context(), s.opts, NewGatewayRequest(s.gateway))
	s.Require().NoError(err)
	s.Require().False(guardian.IsZero())

	s.T().Logf("Gateway %s Test03RescueGuardian Result", s.gateway)
	s.T().Logf("\trescue guardian %s", guardian)
}

func (s *NativeTokenGatewaySuite) Test04RevertsMapToSentinels() {
	ctx := s.T().Context()
	opts := bind.NewCallOptions().WithFrom(s.stranger).WithBlock(s.opts.Block).WithStateOverride(s.rich)
	one := big.NewInt(1)

	s.T().Logf("Gateway %s Test04RevertsMapToSentinels Result", s.gateway)
	out, err := s.g.CallSupplyNative(ctx, opts, NewSupplyNativeRequest(s.gateway, s.stranger, big.NewInt(0), one))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, ErrSpokeNotRegistered)
	s.T().Logf("\tunregistered spoke %s -> %v", s.stranger, err)

	out, err = s.g.CallSupplyNative(ctx, opts, NewSupplyNativeRequest(s.gateway, s.stranger, big.NewInt(0), big.NewInt(0)))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, ErrInvalidAmount)
	s.Require().ErrorIs(err, bind.ErrInvalidRequest)
	s.T().Logf("\tzero amount rejected before the RPC -> %v", err)

	other, wrapped := -1, -1
	for i := range s.spokes {
		if s.registered[i] && s.otherIDs[i] >= 0 && other < 0 {
			other = i
		}
		if s.registered[i] && s.wrapIDs[i] >= 0 && wrapped < 0 {
			wrapped = i
		}
	}
	s.Require().GreaterOrEqual(other, 0, "no registered spoke lists a non-wrapped reserve")

	spoke := s.spokes[other]
	otherID := big.NewInt(s.otherIDs[other])
	out, err = s.g.CallSupplyNative(ctx, opts, NewSupplyNativeRequest(s.gateway, spoke, otherID, one))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, ErrNotNativeWrappedAsset)
	s.T().Logf("	supply into %s non-wrapped reserve %s -> %v", s.SpokeNames[other], otherID, err)
	out, err = s.g.CallBorrowNative(ctx, opts, NewBorrowNativeRequest(s.gateway, spoke, otherID, one))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, ErrNotNativeWrappedAsset)
	s.T().Logf("	borrow from %s non-wrapped reserve %s -> %v", s.SpokeNames[other], otherID, err)

	calldata, err := EncodeSupplyNative(spoke, otherID, one)
	s.Require().NoError(err)
	_, err = bind.Call(ctx, s.client, bind.NewCallOptions().WithFrom(s.stranger).WithBlock(s.opts.Block).WithStateOverride(s.rich).WithValue(big.NewInt(2)), s.gateway, calldata)
	s.Require().ErrorIs(MapRevertError(err), ErrNativeAmountMismatch)
	s.T().Logf("	supplyNative amount 1 with value 2 (raw call, checked before the reserve) -> %v", MapRevertError(err))

	if wrapped < 0 {
		s.T().Logf("	no registered spoke lists %s, the zero-amount and position-manager reverts are not checked", s.wSymbol)
		return
	}
	spoke = s.spokes[wrapped]
	wrapID := big.NewInt(s.wrapIDs[wrapped])
	calldata, err = EncodeSupplyNative(spoke, wrapID, big.NewInt(0))
	s.Require().NoError(err)
	_, err = bind.Call(ctx, s.client, opts, s.gateway, calldata)
	s.Require().ErrorIs(MapRevertError(err), ErrInvalidAmount)
	s.T().Logf("	supplyNative into %s %s reserve %s, amount 0 value 0 (raw call) -> %v", s.SpokeNames[wrapped], s.wSymbol, wrapID, MapRevertError(err))

	out, err = s.g.CallSupplyNative(ctx, opts, NewSupplyNativeRequest(s.gateway, spoke, wrapID, one))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, ErrUnauthorized)
	s.T().Logf("	supply without approving the gateway on the spoke -> %v", err)
	out, err = s.g.CallWithdrawNative(ctx, opts, NewWithdrawNativeRequest(s.gateway, spoke, wrapID, MaxAmount()))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, ErrUnauthorized)
	s.T().Logf("	withdraw without approving the gateway on the spoke -> %v", err)
}

func (s *NativeTokenGatewaySuite) Test05ApproveGatewayWithSig() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	nonce, err := s.sp.GetNonces(ctx, nil, NewKeyedNonceRequest(s.spoke, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	intent := NewSetUserPositionManagersIntent(s.actor, []*PositionManagerUpdate{NewPositionManagerUpdate(s.gateway, true)}, nonce, deadline)
	sig, err := intent.Sign(NewSpokeDomain(big.NewInt(int64(s.ChainID)), s.spoke), s.key)
	s.Require().NoError(err)
	signed, err := s.g.SetSelfAsUserPositionManagerWithSig(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetSelfAsUserPositionManagerWithSigRequest(s.gateway, s.spoke, s.actor, true, nonce, deadline, sig.LegacyBytes()))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setSelfAsUserPositionManagerWithSig reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "approve gateway by signature", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	events, err := ExtractSetUserPositionManagers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].User.Equal(s.actor))
	s.Require().True(events[0].PositionManager.Equal(s.gateway))
	s.Require().True(events[0].Approve)
	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	is, err := s.sp.IsPositionManager(ctx, opts, NewIsPositionManagerRequest(s.spoke, s.actor, s.gateway))
	s.Require().NoError(err)
	s.Require().True(is)
	next, err := s.sp.GetNonces(ctx, opts, NewKeyedNonceRequest(s.spoke, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(1)).Cmp(next))

	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 1] Approve the gateway as the actor's position manager on %s by a signed Spoke intent (setSelfAsUserPositionManagerWithSig)", s.WriteSpoke)
	s.T().Logf("\tisPositionManager(actor, gateway) = %t, spoke nonce %s -> %s, deadline %s", is, nonce, next, deadline)
	s.T().Logf("\t\tSetUserPositionManager(user %s, manager %s, approve %t)", events[0].User, events[0].PositionManager, events[0].Approve)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *NativeTokenGatewaySuite) Test06SupplyAsCollateralNative() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	sim, err := s.g.CallSupplyAsCollateralNative(ctx, bind.NewCallOptions().WithFrom(s.actor), NewSupplyAsCollateralNativeRequest(s.gateway, s.spoke, s.id, s.cAmount))
	s.Require().NoError(err)
	s.Require().Zero(s.cAmount.Cmp(sim.Amount))

	signed, err := s.g.SupplyAsCollateralNative(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSupplyAsCollateralNativeRequest(s.gateway, s.spoke, s.id, s.cAmount))
	s.Require().NoError(err)
	s.Require().Zero(s.cAmount.Cmp(signed.Amount()))
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "supplyAsCollateralNative reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "supplyAsCollateralNative", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	supplies, err := ExtractSupplies(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(supplies, 1)
	s.Require().True(supplies[0].Contract.Equal(s.spoke))
	s.Require().Zero(s.id.Cmp(supplies[0].ReserveID))
	s.Require().True(supplies[0].Caller.Equal(s.gateway))
	s.Require().True(supplies[0].User.Equal(s.actor))
	s.Require().Zero(s.cAmount.Cmp(supplies[0].SuppliedAmount))
	s.supplied.Add(s.supplied, supplies[0].SuppliedAmount)
	collaterals, err := ExtractSetUsingAsCollaterals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(collaterals, 1)
	s.Require().True(collaterals[0].Caller.Equal(s.gateway))
	s.Require().True(collaterals[0].User.Equal(s.actor))
	s.Require().True(collaterals[0].UsingAsCollateral)
	deposits, err := weth.ExtractDeposits(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().True(deposits[0].Dst.Equal(s.gateway))
	s.Require().Zero(s.cAmount.Cmp(deposits[0].Wad))

	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	supplied, err := s.sp.GetUserSuppliedAssets(ctx, opts, NewSpokeUserReserveRequest(s.spoke, s.id, s.actor))
	s.Require().NoError(err)
	s.Require().LessOrEqual(new(big.Int).Sub(s.cAmount, supplied).CmpAbs(big.NewInt(1)), 0, "supplied %s, want %s", supplied, s.cAmount)
	status, err := s.sp.GetUserReserveStatus(ctx, opts, NewSpokeUserReserveRequest(s.spoke, s.id, s.actor))
	s.Require().NoError(err)
	s.Require().True(status.UsingAsCollateral)
	data, err := s.sp.GetUserAccountData(ctx, opts, NewSpokeUserRequest(s.spoke, s.actor))
	s.Require().NoError(err)
	var beforeHex, afterHex string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("before", s.actor.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber-1), &beforeHex)))
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("after", s.actor.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &afterHex)))
	before, err := encoding.Hex.DecodeBig(beforeHex)
	s.Require().NoError(err)
	after, err := encoding.Hex.DecodeBig(afterHex)
	s.Require().NoError(err)
	delta := new(big.Int).Sub(after, before)
	s.Require().Zero(new(big.Int).Neg(new(big.Int).Add(s.cAmount, fee)).Cmp(delta), "native change %s, want -(amount %s + fee %s)", delta, s.cAmount, fee)

	amountText, _ := ops.FormatUnits(s.cAmount, s.nd)
	suppliedText, _ := ops.FormatUnits(supplied, s.nd)
	valueText, _ := ops.FormatUnits(data.TotalCollateralValue, 26)
	beforeText, _ := ops.FormatUnits(before, s.nd)
	afterText, _ := ops.FormatUnits(after, s.nd)
	deltaText, _ := ops.FormatUnits(delta, s.nd)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 2] Supply %s %s as collateral through the gateway", amountText, s.NativeSymbol)
	s.T().Logf("\tposition: supplied %s %s, collateral on, worth %s USD", suppliedText, s.wSymbol, valueText)
	s.T().Logf("\twallet %s: %s -> %s (%s = -%s sent - %s fee)", s.NativeSymbol, beforeText, afterText, deltaText, amountText, feeText)
	s.T().Logf("\t\tsimulated shares %s amount %s, actual shares %s", sim.Shares, sim.Amount, supplies[0].SuppliedShares)
	s.T().Logf("\t\tDeposit(dst %s, wad %s) on %s", deposits[0].Dst, deposits[0].Wad, deposits[0].Contract)
	s.T().Logf("\t\tSupply(caller %s, user %s, shares %s, amount %s)", supplies[0].Caller, supplies[0].User, supplies[0].SuppliedShares, supplies[0].SuppliedAmount)
	s.T().Logf("\t\tSetUsingAsCollateral(caller %s, user %s, using %t)", collaterals[0].Caller, collaterals[0].User, collaterals[0].UsingAsCollateral)
	s.T().Logf("\t\ttx %s block %d value %s gas %d x %s gwei = %s %s, %d logs", hash, receipt.BlockNumber, signed.Amount(), receipt.GasUsed, priceText, feeText, s.NativeSymbol, len(receipt.Logs))
}

func (s *NativeTokenGatewaySuite) Test07BorrowNative() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	sim, err := s.g.CallBorrowNative(ctx, bind.NewCallOptions().WithFrom(s.actor), NewBorrowNativeRequest(s.gateway, s.spoke, s.id, s.bAmount))
	s.Require().NoError(err)
	s.Require().Zero(s.bAmount.Cmp(sim.Amount))

	signed, err := s.g.BorrowNative(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewBorrowNativeRequest(s.gateway, s.spoke, s.id, s.bAmount))
	s.Require().NoError(err)
	s.Require().Zero(signed.Amount().Sign())
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "borrowNative reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "borrowNative", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	events, err := ExtractBorrows(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Caller.Equal(s.gateway))
	s.Require().True(events[0].User.Equal(s.actor))
	s.Require().Zero(s.bAmount.Cmp(events[0].DrawnAmount))
	s.borrowed.Add(s.borrowed, events[0].DrawnAmount)
	withdrawals, err := weth.ExtractWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawals, 1)
	s.Require().True(withdrawals[0].Src.Equal(s.gateway))
	s.Require().Zero(s.bAmount.Cmp(withdrawals[0].Wad))

	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	debt, err := s.sp.GetUserTotalDebt(ctx, opts, NewSpokeUserReserveRequest(s.spoke, s.id, s.actor))
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(debt.Cmp(s.bAmount), 0)
	status, err := s.sp.GetUserReserveStatus(ctx, opts, NewSpokeUserReserveRequest(s.spoke, s.id, s.actor))
	s.Require().NoError(err)
	s.Require().True(status.Borrowing)
	data, err := s.sp.GetUserAccountData(ctx, opts, NewSpokeUserRequest(s.spoke, s.actor))
	s.Require().NoError(err)
	s.Require().Positive(data.HealthFactor.Cmp(big.NewInt(1_000_000_000_000_000_000)))
	var beforeHex, afterHex string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("before", s.actor.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber-1), &beforeHex)))
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("after", s.actor.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &afterHex)))
	before, err := encoding.Hex.DecodeBig(beforeHex)
	s.Require().NoError(err)
	after, err := encoding.Hex.DecodeBig(afterHex)
	s.Require().NoError(err)
	delta := new(big.Int).Sub(after, before)
	s.Require().Zero(new(big.Int).Sub(s.bAmount, fee).Cmp(delta), "native change %s, want amount %s - fee %s", delta, s.bAmount, fee)

	amountText, _ := ops.FormatUnits(s.bAmount, s.nd)
	debtText, _ := ops.FormatUnits(debt, s.nd)
	hfText, _ := ops.FormatUnits(data.HealthFactor, 18)
	beforeText, _ := ops.FormatUnits(before, s.nd)
	afterText, _ := ops.FormatUnits(after, s.nd)
	deltaText, _ := ops.FormatUnits(delta, s.nd)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 3] Borrow %s %s through the gateway", amountText, s.NativeSymbol)
	s.T().Logf("\taccount: debt %s %s, health factor %s", debtText, s.wSymbol, hfText)
	s.T().Logf("\twallet %s: %s -> %s (%s = +%s received - %s fee)", s.NativeSymbol, beforeText, afterText, deltaText, amountText, feeText)
	s.T().Logf("\t\tsimulated shares %s amount %s, actual drawn shares %s", sim.Shares, sim.Amount, events[0].DrawnShares)
	s.T().Logf("\t\tBorrow(caller %s, user %s, drawn shares %s, drawn amount %s), risk premium %s", events[0].Caller, events[0].User, events[0].DrawnShares, events[0].DrawnAmount, data.RiskPremium)
	s.T().Logf("\t\tWithdrawal(src %s, wad %s) on %s", withdrawals[0].Src, withdrawals[0].Wad, withdrawals[0].Contract)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s, %d logs", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol, len(receipt.Logs))
}

func (s *NativeTokenGatewaySuite) Test08RepayNativeOverpay() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	pay := new(big.Int).Div(new(big.Int).Mul(s.bAmount, big.NewInt(3)), big.NewInt(2))
	open, err := s.sp.GetUserTotalDebt(ctx, nil, NewSpokeUserReserveRequest(s.spoke, s.id, s.actor))
	s.Require().NoError(err)
	sim, err := s.g.CallRepayNative(ctx, bind.NewCallOptions().WithFrom(s.actor), NewRepayNativeRequest(s.gateway, s.spoke, s.id, pay))
	s.Require().NoError(err)

	signed, err := s.g.RepayNative(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewRepayNativeRequest(s.gateway, s.spoke, s.id, pay))
	s.Require().NoError(err)
	s.Require().Zero(pay.Cmp(signed.Amount()))
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "repayNative reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "repayNative overpay", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	events, err := ExtractRepays(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Caller.Equal(s.gateway))
	s.Require().True(events[0].User.Equal(s.actor))
	s.Require().GreaterOrEqual(events[0].TotalAmountRepaid.Cmp(s.bAmount), 0)
	deposits, err := weth.ExtractDeposits(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().True(deposits[0].Dst.Equal(s.gateway))
	s.Require().Zero(deposits[0].Wad.Cmp(events[0].TotalAmountRepaid), "wrapped %s, repaid %s", deposits[0].Wad, events[0].TotalAmountRepaid)
	leftover := new(big.Int).Sub(pay, deposits[0].Wad)
	s.Require().Positive(leftover.Sign())
	s.repaid.Add(s.repaid, events[0].TotalAmountRepaid)
	s.sent.Add(s.sent, pay)
	s.refunded.Add(s.refunded, leftover)

	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	debt, err := s.sp.GetUserTotalDebt(ctx, opts, NewSpokeUserReserveRequest(s.spoke, s.id, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(debt.Sign())
	status, err := s.sp.GetUserReserveStatus(ctx, opts, NewSpokeUserReserveRequest(s.spoke, s.id, s.actor))
	s.Require().NoError(err)
	s.Require().False(status.Borrowing)
	stuck, err := s.erc.BalanceOf(ctx, opts, erc20.NewBalanceOfRequest(s.wrapper, s.gateway))
	s.Require().NoError(err)
	var beforeHex, afterHex, gatewayHex string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("before", s.actor.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber-1), &beforeHex)))
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("after", s.actor.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &afterHex)))
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("gateway", s.gateway.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &gatewayHex)))
	before, err := encoding.Hex.DecodeBig(beforeHex)
	s.Require().NoError(err)
	after, err := encoding.Hex.DecodeBig(afterHex)
	s.Require().NoError(err)
	gatewayNative, err := encoding.Hex.DecodeBig(gatewayHex)
	s.Require().NoError(err)
	delta := new(big.Int).Sub(after, before)
	s.Require().Zero(new(big.Int).Neg(new(big.Int).Add(events[0].TotalAmountRepaid, fee)).Cmp(delta), "native change %s, want -(repaid %s + fee %s)", delta, events[0].TotalAmountRepaid, fee)

	payText, _ := ops.FormatUnits(pay, s.nd)
	openText, _ := ops.FormatUnits(open, s.nd)
	repaidText, _ := ops.FormatUnits(events[0].TotalAmountRepaid, s.nd)
	leftoverText, _ := ops.FormatUnits(leftover, s.nd)
	interestText, _ := ops.FormatUnits(new(big.Int).Sub(events[0].TotalAmountRepaid, s.bAmount), s.nd)
	beforeText, _ := ops.FormatUnits(before, s.nd)
	afterText, _ := ops.FormatUnits(after, s.nd)
	deltaText, _ := ops.FormatUnits(delta, s.nd)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 4] Repay with %s %s, more than the debt", payText, s.NativeSymbol)
	s.T().Logf("\trepaid %s %s (debt read just before %s, interest %s), refunded %s %s, debt now 0", repaidText, s.NativeSymbol, openText, interestText, leftoverText, s.NativeSymbol)
	s.T().Logf("\twallet %s: %s -> %s (%s = -%s sent + %s refunded - %s fee)", s.NativeSymbol, beforeText, afterText, deltaText, payText, leftoverText, feeText)
	s.T().Logf("\tgateway left holding %s %s and %s native wei", stuck, s.wSymbol, gatewayNative)
	s.T().Logf("\t\tsimulated shares %s amount %s", sim.Shares, sim.Amount)
	s.T().Logf("\t\tDeposit(dst %s, wad %s) on %s", deposits[0].Dst, deposits[0].Wad, deposits[0].Contract)
	s.T().Logf("\t\tRepay(caller %s, user %s, drawn shares %s, total repaid %s, premium delta %+v)", events[0].Caller, events[0].User, events[0].DrawnShares, events[0].TotalAmountRepaid, events[0].PremiumDelta)
	s.T().Logf("\t\ttx %s block %d value %s gas %d x %s gwei = %s %s, %d logs", hash, receipt.BlockNumber, signed.Amount(), receipt.GasUsed, priceText, feeText, s.NativeSymbol, len(receipt.Logs))
}

func (s *NativeTokenGatewaySuite) Test09WithdrawNativeMax() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	open, err := s.sp.GetUserSuppliedAssets(ctx, nil, NewSpokeUserReserveRequest(s.spoke, s.id, s.actor))
	s.Require().NoError(err)
	sim, err := s.g.CallWithdrawNative(ctx, bind.NewCallOptions().WithFrom(s.actor), NewWithdrawNativeRequest(s.gateway, s.spoke, s.id, MaxAmount()))
	s.Require().NoError(err)

	signed, err := s.g.WithdrawNative(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewWithdrawNativeRequest(s.gateway, s.spoke, s.id, MaxAmount()))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "withdrawNative reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "withdrawNative max", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	events, err := ExtractWithdraws(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Caller.Equal(s.gateway))
	s.Require().True(events[0].User.Equal(s.actor))
	s.Require().GreaterOrEqual(new(big.Int).Add(events[0].WithdrawnAmount, big.NewInt(1)).Cmp(s.cAmount), 0)
	s.withdrawn.Add(s.withdrawn, events[0].WithdrawnAmount)
	withdrawals, err := weth.ExtractWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawals, 1)
	s.Require().True(withdrawals[0].Src.Equal(s.gateway))
	s.Require().Zero(events[0].WithdrawnAmount.Cmp(withdrawals[0].Wad))

	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	supplied, err := s.sp.GetUserSuppliedAssets(ctx, opts, NewSpokeUserReserveRequest(s.spoke, s.id, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(supplied.Sign())
	var beforeHex, afterHex string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("before", s.actor.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber-1), &beforeHex)))
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("after", s.actor.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &afterHex)))
	before, err := encoding.Hex.DecodeBig(beforeHex)
	s.Require().NoError(err)
	after, err := encoding.Hex.DecodeBig(afterHex)
	s.Require().NoError(err)
	delta := new(big.Int).Sub(after, before)
	s.Require().Zero(new(big.Int).Sub(events[0].WithdrawnAmount, fee).Cmp(delta), "native change %s, want withdrawn %s - fee %s", delta, events[0].WithdrawnAmount, fee)

	withdrawnText, _ := ops.FormatUnits(events[0].WithdrawnAmount, s.nd)
	openText, _ := ops.FormatUnits(open, s.nd)
	beforeText, _ := ops.FormatUnits(before, s.nd)
	afterText, _ := ops.FormatUnits(after, s.nd)
	deltaText, _ := ops.FormatUnits(delta, s.nd)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 5] Withdraw all %s as %s through the gateway", s.wSymbol, s.NativeSymbol)
	s.T().Logf("\twithdrew %s %s (position just before %s), position now 0", withdrawnText, s.NativeSymbol, openText)
	s.T().Logf("\twallet %s: %s -> %s (%s = +%s received - %s fee)", s.NativeSymbol, beforeText, afterText, deltaText, withdrawnText, feeText)
	s.T().Logf("\t\tsimulated shares %s amount %s", sim.Shares, sim.Amount)
	s.T().Logf("\t\tWithdraw(caller %s, user %s, shares %s, amount %s)", events[0].Caller, events[0].User, events[0].WithdrawnShares, events[0].WithdrawnAmount)
	s.T().Logf("\t\tWithdrawal(src %s, wad %s) on %s", withdrawals[0].Src, withdrawals[0].Wad, withdrawals[0].Contract)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s, %d logs", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol, len(receipt.Logs))
}

func (s *NativeTokenGatewaySuite) Test10DisableCollateral() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	signed, err := s.sp.SetUsingAsCollateral(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetUsingAsCollateralRequest(s.spoke, s.id, false, s.actor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setUsingAsCollateral reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "collateral off", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	events, err := ExtractSetUsingAsCollaterals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Caller.Equal(s.actor))
	s.Require().False(events[0].UsingAsCollateral)
	status, err := s.sp.GetUserReserveStatus(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewSpokeUserReserveRequest(s.spoke, s.id, s.actor))
	s.Require().NoError(err)
	s.Require().False(status.UsingAsCollateral)

	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 6] Turn the collateral flag off on the spoke (a full withdraw leaves it on)")
	s.T().Logf("\t\tSetUsingAsCollateral(caller %s, user %s, using %t)", events[0].Caller, events[0].User, events[0].UsingAsCollateral)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *NativeTokenGatewaySuite) Test11RevokeGateway() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	signed, err := s.sp.SetUserPositionManager(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetUserPositionManagerRequest(s.spoke, s.gateway, false))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setUserPositionManager reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "revoke gateway", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	events, err := ExtractSetUserPositionManagers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].PositionManager.Equal(s.gateway))
	s.Require().False(events[0].Approve)
	is, err := s.sp.IsPositionManager(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewIsPositionManagerRequest(s.spoke, s.actor, s.gateway))
	s.Require().NoError(err)
	s.Require().False(is)
	_, err = s.g.CallWithdrawNative(ctx, bind.NewCallOptions().WithFrom(s.actor).WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewWithdrawNativeRequest(s.gateway, s.spoke, s.id, MaxAmount()))
	s.Require().ErrorIs(err, ErrUnauthorized)

	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 7] Revoke the gateway")
	s.T().Logf("\tisPositionManager(actor, gateway) = %t, gateway withdraw now -> %v", is, err)
	s.T().Logf("\t\tSetUserPositionManager(user %s, manager %s, approve %t)", events[0].User, events[0].PositionManager, events[0].Approve)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *NativeTokenGatewaySuite) TearDownSuite() {
	if !s.Write {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	s.T().Logf("==================== Cleanup: %s ====================", s.Label)
	debt, _ := s.sp.GetUserTotalDebt(ctx, nil, NewSpokeUserReserveRequest(s.spoke, s.id, s.actor))
	supplied, _ := s.sp.GetUserSuppliedAssets(ctx, nil, NewSpokeUserReserveRequest(s.spoke, s.id, s.actor))
	approved, _ := s.sp.IsPositionManager(ctx, nil, NewIsPositionManagerRequest(s.spoke, s.actor, s.gateway))
	if !approved && (debt != nil && debt.Sign() > 0 || supplied != nil && supplied.Sign() > 0) {
		signed, err := s.sp.SetUserPositionManager(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetUserPositionManagerRequest(s.spoke, s.gateway, true))
		if err == nil {
			hash, _ := signed.Hash()
			receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
			err = waitErr
			if waitErr == nil {
				approved = true
				s.txs = append(s.txs, spokeTx{Step: "cleanup approve gateway", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
			}
		}
		s.T().Logf("\tre-approve gateway for cleanup: err %v", err)
	}
	if debt != nil && debt.Sign() > 0 {
		pay := new(big.Int).Add(new(big.Int).Div(new(big.Int).Mul(debt, big.NewInt(101)), big.NewInt(100)), big.NewInt(1))
		signed, err := s.g.RepayNative(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewRepayNativeRequest(s.gateway, s.spoke, s.id, pay))
		if err == nil {
			hash, _ := signed.Hash()
			receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
			err = waitErr
			if waitErr == nil {
				events, _ := ExtractRepays(receipt.Logs)
				if len(events) == 1 {
					s.repaid.Add(s.repaid, events[0].TotalAmountRepaid)
					s.sent.Add(s.sent, pay)
					s.refunded.Add(s.refunded, new(big.Int).Sub(pay, events[0].TotalAmountRepaid))
				}
				s.txs = append(s.txs, spokeTx{Step: "cleanup repayNative", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
			}
		}
		s.T().Logf("\trepay with %s: open debt %s, err %v", pay, debt, err)
	}
	if supplied != nil && supplied.Sign() > 0 {
		signed, err := s.g.WithdrawNative(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewWithdrawNativeRequest(s.gateway, s.spoke, s.id, MaxAmount()))
		if err == nil {
			hash, _ := signed.Hash()
			receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
			err = waitErr
			if waitErr == nil {
				events, _ := ExtractWithdraws(receipt.Logs)
				if len(events) == 1 {
					s.withdrawn.Add(s.withdrawn, events[0].WithdrawnAmount)
				}
				s.txs = append(s.txs, spokeTx{Step: "cleanup withdrawNative", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
			}
		}
		s.T().Logf("\twithdraw max: open supply %s, err %v", supplied, err)
	}
	status, err := s.sp.GetUserReserveStatus(ctx, nil, NewSpokeUserReserveRequest(s.spoke, s.id, s.actor))
	if err == nil && status.UsingAsCollateral {
		signed, err := s.sp.SetUsingAsCollateral(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetUsingAsCollateralRequest(s.spoke, s.id, false, s.actor))
		if err == nil {
			hash, _ := signed.Hash()
			receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
			err = waitErr
			if waitErr == nil {
				s.txs = append(s.txs, spokeTx{Step: "cleanup collateral off", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
			}
		}
		s.T().Logf("\tcollateral off: err %v", err)
	}
	if approved {
		signed, err := s.sp.SetUserPositionManager(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetUserPositionManagerRequest(s.spoke, s.gateway, false))
		if err == nil {
			hash, _ := signed.Hash()
			receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
			err = waitErr
			if waitErr == nil {
				s.txs = append(s.txs, spokeTx{Step: "cleanup revoke gateway", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
			}
		}
		s.T().Logf("\trevoke gateway: err %v", err)
	}

	var nativeHex string
	endNative := big.NewInt(0)
	if err := s.client.Call(ctx, rpc.ETHGetBalance("native", s.actor.String(), rpc.BlockTagLatest, &nativeHex)); err == nil {
		endNative, _ = encoding.Hex.DecodeBig(nativeHex)
	}
	endW, _ := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.wrapper, s.actor))
	feeTotal := big.NewInt(0)
	var gasTotal uint64

	s.T().Logf("==================== Summary: %s ====================", s.Label)
	s.T().Logf("Transactions (%d)", len(s.txs))
	s.T().Logf("\t%-3s %-26s %-10s %-12s %-24s %s", "#", "step", "gas", "gas price", "fee ("+s.NativeSymbol+")", "tx")
	for i := range s.txs {
		feeTotal.Add(feeTotal, s.txs[i].Fee)
		gasTotal += s.txs[i].Gas
		priceText, _ := ops.FormatGwei(s.txs[i].Price)
		feeText, _ := ops.FormatUnits(s.txs[i].Fee, s.nd)
		s.T().Logf("\t%-3d %-26s %-10d %-12s %-24s %s (block %d)", i+1, s.txs[i].Step, s.txs[i].Gas, priceText+" gwei", feeText, s.txs[i].Hash, s.txs[i].Block)
	}
	feeTotalText, _ := ops.FormatUnits(feeTotal, s.nd)
	s.T().Logf("\ttotal gas %d, execution fees %s %s", gasTotal, feeTotalText, s.NativeSymbol)

	startNativeText, _ := ops.FormatUnits(s.startNative, s.nd)
	endNativeText, _ := ops.FormatUnits(endNative, s.nd)
	nativeDelta := new(big.Int).Sub(endNative, s.startNative)
	nativeDeltaText, _ := ops.FormatUnits(nativeDelta, s.nd)
	startWText, _ := ops.FormatUnits(s.startW, s.nd)
	endWText, _ := ops.FormatUnits(endW, s.nd)
	wDeltaText, _ := ops.FormatUnits(new(big.Int).Sub(endW, s.startW), s.nd)
	s.T().Logf("Balances  %-10s %-26s %-26s %s", "", "start", "end", "change")
	s.T().Logf("\t%-10s %-26s %-26s %s", s.NativeSymbol, startNativeText, endNativeText, nativeDeltaText)
	s.T().Logf("\t%-10s %-26s %-26s %s", s.wSymbol, startWText, endWText, wDeltaText)

	suppliedText, _ := ops.FormatUnits(s.supplied, s.nd)
	withdrawnText, _ := ops.FormatUnits(s.withdrawn, s.nd)
	yieldText, _ := ops.FormatUnits(new(big.Int).Sub(s.withdrawn, s.supplied), s.nd)
	borrowedText, _ := ops.FormatUnits(s.borrowed, s.nd)
	repaidText, _ := ops.FormatUnits(s.repaid, s.nd)
	interestText, _ := ops.FormatUnits(new(big.Int).Sub(s.repaid, s.borrowed), s.nd)
	sentText, _ := ops.FormatUnits(s.sent, s.nd)
	refundedText, _ := ops.FormatUnits(s.refunded, s.nd)
	other := new(big.Int).Add(nativeDelta, feeTotal)
	other.Add(other, s.supplied).Sub(other, s.withdrawn).Sub(other, s.borrowed).Add(other, s.repaid)
	otherText, _ := ops.FormatUnits(new(big.Int).Neg(other), s.nd)
	s.T().Logf("Flow")
	s.T().Logf("\tsupplied %s %s, withdrew %s %s, difference %s %s (supply interest minus share rounding)", suppliedText, s.NativeSymbol, withdrawnText, s.NativeSymbol, yieldText, s.NativeSymbol)
	s.T().Logf("\tborrowed %s %s, repaid %s %s, interest paid %s %s", borrowedText, s.NativeSymbol, repaidText, s.NativeSymbol, interestText, s.NativeSymbol)
	s.T().Logf("\tsent %s %s to repayNative, gateway refunded %s %s", sentText, s.NativeSymbol, refundedText, s.NativeSymbol)
	s.T().Logf("\tnative change %s = -fees %s - supplied %s + withdrew %s + borrowed %s - repaid %s - other %s (0 expected)", nativeDeltaText, feeTotalText, suppliedText, withdrawnText, borrowedText, repaidText, otherText)
}
