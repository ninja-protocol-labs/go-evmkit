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
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ConfigPositionManagerSuite struct {
	suite.Suite

	RPCURL     string
	ManagerHex string
	SpokeNames []string
	SpokeHexes []string

	Write               bool
	Label               string
	ChainID             int
	PrivateKeyHex       string
	NativeSymbol        string
	NativeDecimals      int
	WriteSpoke          string
	CollateralID        int64
	CollateralAmount    string
	BorrowID            int64
	BorrowAmount        string
	Wrap                bool
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration

	client   rpc.Client
	pm       *ConfigPositionManager
	sp       *Spoke
	erc      *erc20.ERC20
	w        *weth.WETH
	manager  *types.Address
	opts     *bind.CallOptions
	stranger *types.Address
	rich     *rpc.StateOverride

	spokes     []*types.Address
	registered []bool

	key        core.Signer
	actor      *types.Address
	spoke      *types.Address
	cID        *big.Int
	bID        *big.Int
	collateral *Reserve
	borrow     *Reserve
	cAmount    *big.Int
	bAmount    *big.Int
	cSymbol    string
	bSymbol    string
	cDecimals  uint8
	bDecimals  uint8
	nd         uint8

	startNative *big.Int
	startC      *big.Int
	startB      *big.Int

	txs       []spokeTx
	wrapped   *big.Int
	unwrapped *big.Int
	supplied  *big.Int
	withdrawn *big.Int
	borrowed  *big.Int
	repaid    *big.Int
}

func TestConfigPositionManagerSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	plans := map[string]struct {
		spoke              string
		collateral, borrow int64
		cAmount, bAmount   string
		wrap               bool
	}{
		"AaveV4Avalanche": {spoke: "MAIN_SPOKE", collateral: 0, cAmount: "500000000000000000", borrow: 2, bAmount: "1000000", wrap: true},
		"AaveV4Arc":       {spoke: "FOREX_SPOKE", collateral: 1, cAmount: "2000000", borrow: 0, bAmount: "1000000"},
	}
	ran := false
	for _, d := range c.Addresses.Protocol.Aave.V4 {
		if d.ConfigPositionManager == "" {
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
			suite.Run(t, &ConfigPositionManagerSuite{
				RPCURL:              c.RPCURL,
				ManagerHex:          d.ConfigPositionManager,
				SpokeNames:          names,
				SpokeHexes:          hexes,
				Write:               planned && c.ActorPrivateKeyHex != "",
				Label:               d.Deployment,
				ChainID:             c.Constant.ChainID,
				PrivateKeyHex:       c.ActorPrivateKeyHex,
				NativeSymbol:        c.Constant.NativeSymbol,
				NativeDecimals:      c.Constant.NativeDecimals,
				WriteSpoke:          p.spoke,
				CollateralID:        p.collateral,
				CollateralAmount:    p.cAmount,
				BorrowID:            p.borrow,
				BorrowAmount:        p.bAmount,
				Wrap:                p.wrap,
				ReceiptPollInterval: c.Constant.ReceiptPollInterval,
				ReceiptTimeout:      max(c.Constant.ReceiptTimeout, 3*time.Minute),
			})
		})
	}
	if !ran {
		t.Skip("testenv: no Aave V4 ConfigPositionManager configured for this network")
	}
}

func (s *ConfigPositionManagerSuite) SetupSuite() {
	ctx := s.T().Context()
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.pm = NewConfigPositionManager(s.client)
	s.sp = NewSpoke(s.client)
	s.erc = erc20.New(s.client)
	s.w = weth.New(s.client)
	s.manager = types.MustNewAddressFromHex(s.ManagerHex)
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

	s.T().Logf("==================== Aave V4 ConfigPositionManager: %s ====================", s.Label)
	s.T().Logf("Chain %d, ConfigPositionManager %s, %d spokes at block %d", s.ChainID, s.manager, len(s.SpokeHexes), n)
	for i, h := range s.SpokeHexes {
		spoke := types.MustNewAddressFromHex(h)
		registered, err := s.pm.IsSpokeRegistered(ctx, s.opts, NewIsSpokeRegisteredRequest(s.manager, spoke))
		s.Require().NoError(err)
		s.spokes = append(s.spokes, spoke)
		s.registered = append(s.registered, registered)
		s.T().Logf("\t%-22s %s registered %t", s.SpokeNames[i], spoke, registered)
		if s.SpokeNames[i] == s.WriteSpoke {
			s.spoke = spoke
		}
	}

	if !s.Write {
		return
	}
	s.Require().NotNil(s.spoke, "write spoke %s is not in testenv", s.WriteSpoke)
	s.wrapped, s.unwrapped = big.NewInt(0), big.NewInt(0)
	s.supplied, s.withdrawn = big.NewInt(0), big.NewInt(0)
	s.borrowed, s.repaid = big.NewInt(0), big.NewInt(0)
	s.cID, s.bID = big.NewInt(s.CollateralID), big.NewInt(s.BorrowID)

	key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.key = key
	s.actor = core.PubkeyToAddress(key.PublicKey())

	var ok bool
	s.cAmount, ok = new(big.Int).SetString(s.CollateralAmount, 10)
	s.Require().True(ok)
	s.bAmount, ok = new(big.Int).SetString(s.BorrowAmount, 10)
	s.Require().True(ok)
	s.collateral, err = s.sp.GetReserve(ctx, nil, NewSpokeReserveRequest(s.spoke, s.cID))
	s.Require().NoError(err)
	s.borrow, err = s.sp.GetReserve(ctx, nil, NewSpokeReserveRequest(s.spoke, s.bID))
	s.Require().NoError(err)
	s.cSymbol, err = s.erc.Symbol(ctx, nil, erc20.NewSymbolRequest(s.collateral.Underlying))
	s.Require().NoError(err)
	s.bSymbol, err = s.erc.Symbol(ctx, nil, erc20.NewSymbolRequest(s.borrow.Underlying))
	s.Require().NoError(err)
	s.cDecimals, s.bDecimals = s.collateral.Decimals, s.borrow.Decimals

	active, err := s.sp.IsPositionManagerActive(ctx, nil, NewIsPositionManagerActiveRequest(s.spoke, s.manager))
	s.Require().NoError(err)
	s.Require().True(active, "ConfigPositionManager is not an active position manager on %s", s.spoke)
	approved, err := s.sp.IsPositionManager(ctx, nil, NewIsPositionManagerRequest(s.spoke, s.actor, s.manager))
	s.Require().NoError(err)
	s.Require().False(approved, "ConfigPositionManager is still approved as the actor's position manager")
	for _, id := range []*big.Int{s.cID, s.bID} {
		supplied, err := s.sp.GetUserSuppliedAssets(ctx, nil, NewSpokeUserReserveRequest(s.spoke, id, s.actor))
		s.Require().NoError(err)
		s.Require().Zero(supplied.Sign(), "actor already supplies reserve %s", id)
		debt, err := s.sp.GetUserTotalDebt(ctx, nil, NewSpokeUserReserveRequest(s.spoke, id, s.actor))
		s.Require().NoError(err)
		s.Require().Zero(debt.Sign(), "actor already borrows reserve %s", id)
	}

	var nativeHex string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("native", s.actor.String(), rpc.BlockTagLatest, &nativeHex)))
	s.startNative, err = encoding.Hex.DecodeBig(nativeHex)
	s.Require().NoError(err)
	s.startC, err = s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.collateral.Underlying, s.actor))
	s.Require().NoError(err)
	s.startB, err = s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.borrow.Underlying, s.actor))
	s.Require().NoError(err)
	if s.Wrap {
		s.Require().Positive(s.startNative.Cmp(s.cAmount), "actor holds %s native, needs more than %s to wrap", s.startNative, s.cAmount)
	} else {
		s.Require().GreaterOrEqual(s.startC.Cmp(s.cAmount), 0, "actor holds %s %s, needs %s", s.startC, s.cSymbol, s.cAmount)
	}
	s.Require().Positive(s.startB.Sign(), "actor holds no %s to pay the interest on repay", s.bSymbol)

	cText, _ := ops.FormatUnits(s.cAmount, s.cDecimals)
	bText, _ := ops.FormatUnits(s.bAmount, s.bDecimals)
	nativeText, _ := ops.FormatUnits(s.startNative, s.nd)
	startCText, _ := ops.FormatUnits(s.startC, s.cDecimals)
	startBText, _ := ops.FormatUnits(s.startB, s.bDecimals)
	s.T().Logf("Write on %s %s, actor %s acting for itself", s.WriteSpoke, s.spoke, s.actor)
	s.T().Logf("Plan: approve the Config, supply %s %s (reserve %d) on the spoke, delegate config rights to the actor itself, toggle collateral and refresh risk premium and dynamic config through the Config, renounce everything, close, revoke. Borrow reserve %s %s (%d) only reads", cText, s.cSymbol, s.CollateralID, bText, s.bSymbol, s.BorrowID)
	if s.Wrap {
		s.T().Logf("Plan: wrap %s %s into %s first and unwrap everything at the end", cText, s.NativeSymbol, s.cSymbol)
	}
	for _, id := range []*big.Int{s.cID, s.bID} {
		r, err := s.sp.GetReserve(ctx, nil, NewSpokeReserveRequest(s.spoke, id))
		s.Require().NoError(err)
		cfg, err := s.sp.GetReserveConfig(ctx, nil, NewSpokeReserveRequest(s.spoke, id))
		s.Require().NoError(err)
		dyn, err := s.sp.GetDynamicReserveConfig(ctx, nil, NewGetDynamicReserveConfigRequest(s.spoke, id, r.DynamicConfigKey))
		s.Require().NoError(err)
		s.T().Logf("Reserve %s: underlying %s decimals %d hub %s asset %d", id, r.Underlying, r.Decimals, r.Hub, r.AssetID)
		s.T().Logf("\tcollateral factor %.2f%%, borrowable %t, paused %t, frozen %t", float64(dyn.CollateralFactor)/100, cfg.Borrowable, cfg.Paused, cfg.Frozen)
	}
	s.T().Logf("Start balances")
	s.T().Logf("\t%-8s %s (native)", s.NativeSymbol, nativeText)
	s.T().Logf("\t%-8s %s (%s)", s.cSymbol, startCText, s.collateral.Underlying)
	s.T().Logf("\t%-8s %s (%s)", s.bSymbol, startBText, s.borrow.Underlying)
}

func (s *ConfigPositionManagerSuite) Test01SpokesRegistered() {
	ctx := s.T().Context()
	count := 0
	s.T().Logf("Config %s Test01SpokesRegistered Result", s.manager)
	for i := range s.spokes {
		registered, err := s.pm.IsSpokeRegistered(ctx, s.opts, NewIsSpokeRegisteredRequest(s.manager, s.spokes[i]))
		s.Require().NoError(err)
		s.Require().Equal(s.registered[i], registered)
		active, err := s.sp.IsPositionManagerActive(ctx, s.opts, NewIsPositionManagerActiveRequest(s.spokes[i], s.manager))
		s.Require().NoError(err)
		if registered {
			count++
		}
		s.T().Logf("\t%-22s %s registered %-5t position manager active %t", s.SpokeNames[i], s.spokes[i], registered, active)
	}
	s.Require().Positive(count)
	stranger, err := s.pm.IsSpokeRegistered(ctx, s.opts, NewIsSpokeRegisteredRequest(s.manager, s.stranger))
	s.Require().NoError(err)
	s.Require().False(stranger)
	s.T().Logf("\t%d of %d testenv spokes registered, random address %s registered %t", count, len(s.spokes), s.stranger, stranger)
}

func (s *ConfigPositionManagerSuite) Test02RescueGuardian() {
	guardian, err := s.pm.GetRescueGuardian(s.T().Context(), s.opts, NewPositionManagerRequest(s.manager))
	s.Require().NoError(err)
	s.Require().False(guardian.IsZero())

	s.T().Logf("Config %s Test02RescueGuardian Result", s.manager)
	s.T().Logf("\trescue guardian %s", guardian)
}

func (s *ConfigPositionManagerSuite) Test03DomainTypehashesAndNonces() {
	ctx := s.T().Context()
	req := NewPositionManagerRequest(s.manager)
	sep, err := s.pm.GetDomainSeparator(ctx, s.opts, req)
	s.Require().NoError(err)
	local, err := eip712.DomainSeparator(NewConfigPositionManagerDomain(big.NewInt(int64(s.ChainID)), s.manager))
	s.Require().NoError(err)
	s.Require().True(local.Equal(sep), "domain separator %s, Go computes %s", sep, local)
	onchain, err := s.pm.EIP712Domain(ctx, s.opts, erc5267.NewEIP712DomainRequest(s.manager))
	s.Require().NoError(err)
	s.Require().Equal("ConfigPositionManager", onchain.Name)
	s.Require().Equal("1", onchain.Version)
	s.Require().True(onchain.VerifyingContract.Equal(s.manager))

	s.T().Logf("Config %s Test03DomainTypehashesAndNonces Result", s.manager)
	s.T().Logf("\tDOMAIN_SEPARATOR %s = Go (\"%s\", \"%s\", chain %s, %s), eip712Domain fields 0x%02x", sep, onchain.Name, onchain.Version, onchain.ChainID, onchain.VerifyingContract, onchain.Fields)
	for _, tc := range []struct {
		name  string
		read  func() (*types.Hash, error)
		local *types.Hash
	}{
		{"SET_GLOBAL_PERMISSION_PERMIT_TYPEHASH", func() (*types.Hash, error) { return s.pm.GetSetGlobalPermissionPermitTypehash(ctx, s.opts, req) }, setGlobalPermissionPermitTypes.TypeHash("SetGlobalPermissionPermit")},
		{"SET_CAN_SET_USING_AS_COLLATERAL_PERMISSION_PERMIT_TYPEHASH", func() (*types.Hash, error) {
			return s.pm.GetSetCanSetUsingAsCollateralPermissionPermitTypehash(ctx, s.opts, req)
		}, setCanSetUsingAsCollateralPermissionPermitTypes.TypeHash("SetCanSetUsingAsCollateralPermissionPermit")},
		{"SET_CAN_UPDATE_USER_RISK_PREMIUM_PERMISSION_PERMIT_TYPEHASH", func() (*types.Hash, error) {
			return s.pm.GetSetCanUpdateUserRiskPremiumPermissionPermitTypehash(ctx, s.opts, req)
		}, setCanUpdateUserRiskPremiumPermissionPermitTypes.TypeHash("SetCanUpdateUserRiskPremiumPermissionPermit")},
		{"SET_CAN_UPDATE_USER_DYNAMIC_CONFIG_PERMISSION_PERMIT_TYPEHASH", func() (*types.Hash, error) {
			return s.pm.GetSetCanUpdateUserDynamicConfigPermissionPermitTypehash(ctx, s.opts, req)
		}, setCanUpdateUserDynamicConfigPermissionPermitTypes.TypeHash("SetCanUpdateUserDynamicConfigPermissionPermit")},
	} {
		h, err := tc.read()
		s.Require().NoError(err, tc.name)
		s.Require().True(tc.local.Equal(h), "%s on chain %s, Go %s", tc.name, h, tc.local)
		s.T().Logf("\t%-60s %s = Go", tc.name, h)
	}
	n, err := s.pm.GetNonces(ctx, s.opts, NewKeyedNonceRequest(s.manager, s.stranger, big.NewInt(9)))
	s.Require().NoError(err)
	want, err := PackKeyNonce(big.NewInt(9), 0)
	s.Require().NoError(err)
	s.Require().Zero(want.Cmp(n))
	s.T().Logf("\tnonces(random %s, key 9) = %s", s.stranger, n)
}

func (s *ConfigPositionManagerSuite) Test04PermissionsStartEmpty() {
	ctx := s.T().Context()
	spoke := s.stranger
	for i := range s.spokes {
		if s.registered[i] {
			spoke = s.spokes[i]
			break
		}
	}
	s.Require().False(spoke.Equal(s.stranger), "no registered spoke")

	s.T().Logf("Config %s Test04PermissionsStartEmpty Result", s.manager)
	perms, err := s.pm.GetConfigPermissions(ctx, s.opts, NewGetConfigPermissionsRequest(s.manager, spoke, s.stranger, s.manager))
	s.Require().NoError(err)
	s.Require().True(NewConfigPermissions(false, false, false).Equal(perms))
	s.T().Logf("\tpermissions of %s from %s on %s: %+v", s.stranger, s.manager, spoke, *perms)
}

func (s *ConfigPositionManagerSuite) Test05RevertsMapToSentinels() {
	ctx := s.T().Context()
	opts := bind.NewCallOptions().WithFrom(s.stranger).WithBlock(s.opts.Block).WithStateOverride(s.rich)
	owner := s.manager
	spoke := s.stranger
	for i := range s.spokes {
		if s.registered[i] {
			spoke = s.spokes[i]
			break
		}
	}
	s.Require().False(spoke.Equal(s.stranger), "no registered spoke")

	s.T().Logf("Config %s Test05RevertsMapToSentinels Result", s.manager)
	calldata, err := EncodeSetGlobalPermission(s.stranger, owner, true)
	s.Require().NoError(err)
	_, err = bind.Call(ctx, s.client, opts, s.manager, calldata)
	s.Require().ErrorIs(MapRevertError(err), ErrSpokeNotRegistered)
	s.T().Logf("\tsetGlobalPermission on unregistered spoke (raw call) -> %v", MapRevertError(err))

	calldata, err = EncodeSetGlobalPermission(spoke, types.NewAddressFromBytes(nil), true)
	s.Require().NoError(err)
	_, err = bind.Call(ctx, s.client, opts, s.manager, calldata)
	s.Require().ErrorIs(MapRevertError(err), ErrInvalidAddress)
	s.T().Logf("\tsetGlobalPermission for the zero delegatee (raw call) -> %v", MapRevertError(err))

	calldata, err = EncodeSetUsingAsCollateralOnBehalfOf(spoke, big.NewInt(0), true, owner)
	s.Require().NoError(err)
	_, err = bind.Call(ctx, s.client, opts, s.manager, calldata)
	s.Require().ErrorIs(MapRevertError(err), ErrDelegateeNotAllowed)
	s.T().Logf("\tsetUsingAsCollateralOnBehalfOf for %s without permission (raw call) -> %v", owner, MapRevertError(err))

	calldata, err = EncodeUpdateUserRiskPremiumOnBehalfOf(spoke, owner)
	s.Require().NoError(err)
	_, err = bind.Call(ctx, s.client, opts, s.manager, calldata)
	s.Require().ErrorIs(MapRevertError(err), ErrDelegateeNotAllowed)
	s.T().Logf("\tupdateUserRiskPremiumOnBehalfOf without permission (raw call) -> %v", MapRevertError(err))

	calldata, err = EncodeUpdateUserDynamicConfigOnBehalfOf(spoke, owner)
	s.Require().NoError(err)
	_, err = bind.Call(ctx, s.client, opts, s.manager, calldata)
	s.Require().ErrorIs(MapRevertError(err), ErrDelegateeNotAllowed)
	s.T().Logf("\tupdateUserDynamicConfigOnBehalfOf without permission (raw call) -> %v", MapRevertError(err))
}

func (s *ConfigPositionManagerSuite) Test06ApproveConfigWithSig() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}

	ctx := s.T().Context()
	nonce, err := s.sp.GetNonces(ctx, nil, NewKeyedNonceRequest(s.spoke, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	intent := NewSetUserPositionManagersIntent(s.actor, []*PositionManagerUpdate{NewPositionManagerUpdate(s.manager, true)}, nonce, deadline)
	sig, err := intent.Sign(NewSpokeDomain(big.NewInt(int64(s.ChainID)), s.spoke), s.key)
	s.Require().NoError(err)
	signed, err := s.pm.SetSelfAsUserPositionManagerWithSig(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetSelfAsUserPositionManagerWithSigRequest(s.manager, s.spoke, s.actor, true, nonce, deadline, sig.LegacyBytes()))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setSelfAsUserPositionManagerWithSig reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "approve Config by signature", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	events, err := ExtractSetUserPositionManagers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].User.Equal(s.actor))
	s.Require().True(events[0].PositionManager.Equal(s.manager))
	s.Require().Equal(true, events[0].Approve)
	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	is, err := s.sp.IsPositionManager(ctx, opts, NewIsPositionManagerRequest(s.spoke, s.actor, s.manager))
	s.Require().NoError(err)
	s.Require().Equal(true, is)
	next, err := s.sp.GetNonces(ctx, opts, NewKeyedNonceRequest(s.spoke, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(1)).Cmp(next))

	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 1] Approve the Config as the actor's position manager on %s by a signed Spoke intent (setSelfAsUserPositionManagerWithSig)", s.WriteSpoke)
	s.T().Logf("\tisPositionManager(actor, Config) = %t, spoke nonce %s -> %s, deadline %s", is, nonce, next, deadline)
	s.T().Logf("\t\tSetUserPositionManager(user %s, manager %s, approve %t)", events[0].User, events[0].PositionManager, events[0].Approve)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s, %d logs", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol, len(receipt.Logs))
}

func (s *ConfigPositionManagerSuite) Test07SupplyWithoutCollateral() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	s.T().Logf("[Step 2] Wrap, approve and supply directly on the spoke, leaving the collateral flag off")
	if s.Wrap {
		signed, err := s.w.Deposit(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), weth.NewDepositRequest(s.collateral.Underlying, s.cAmount))
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "deposit reverted")
		fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
		s.txs = append(s.txs, spokeTx{Step: "wrap " + s.NativeSymbol, Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

		s.wrapped.Add(s.wrapped, s.cAmount)
		deposits, err := weth.ExtractDeposits(receipt.Logs)
		s.Require().NoError(err)
		s.Require().Len(deposits, 1)
		s.Require().Zero(s.cAmount.Cmp(deposits[0].Wad))
		amountText, _ := ops.FormatUnits(s.cAmount, s.cDecimals)
		priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
		feeText, _ := ops.FormatUnits(fee, s.nd)
		s.T().Logf("\twrapped %s %s -> %s, Deposit(dst %s, wad %s)", amountText, s.NativeSymbol, s.cSymbol, deposits[0].Dst, deposits[0].Wad)
		s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
	}
	signed, err := s.erc.Approve(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), erc20.NewApproveRequest(s.collateral.Underlying, s.spoke, s.cAmount))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approve reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "approve " + s.cSymbol + " to spoke", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	allowance, err := s.erc.Allowance(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewAllowanceRequest(s.collateral.Underlying, s.actor, s.spoke))
	s.Require().NoError(err)
	s.Require().Zero(s.cAmount.Cmp(allowance))
	amountText, _ := ops.FormatUnits(s.cAmount, s.cDecimals)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("\tapproved spoke %s for %s %s, allowance read back %s", s.spoke, amountText, s.cSymbol, allowance)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)

	signed, err = s.sp.Supply(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSupplyRequest(s.spoke, s.cID, s.cAmount, s.actor))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "supply reverted")
	fee = new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "supply " + s.cSymbol, Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	supplies, err := ExtractSupplies(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(supplies, 1)
	s.Require().True(supplies[0].Caller.Equal(s.actor))
	s.Require().Zero(s.cAmount.Cmp(supplies[0].SuppliedAmount))
	s.supplied.Add(s.supplied, supplies[0].SuppliedAmount)
	supplied, err := s.sp.GetUserSuppliedAssets(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewSpokeUserReserveRequest(s.spoke, s.cID, s.actor))
	s.Require().NoError(err)
	cText, _ := ops.FormatUnits(s.cAmount, s.cDecimals)
	suppliedText, _ := ops.FormatUnits(supplied, s.cDecimals)
	priceText, _ = ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ = ops.FormatUnits(fee, s.nd)
	s.T().Logf("\tsupplied %s %s directly on the spoke, position now %s %s", cText, s.cSymbol, suppliedText, s.cSymbol)
	s.T().Logf("\t\tSupply(caller %s, user %s, shares %s, amount %s)", supplies[0].Caller, supplies[0].User, supplies[0].SuppliedShares, supplies[0].SuppliedAmount)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *ConfigPositionManagerSuite) Test08GrantCollateralPermissionWithSig() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	s.T().Logf("[Step 3] Let the actor toggle its own collateral through the Config, granted by a signed permit")
	nonce, err := s.pm.GetNonces(ctx, nil, NewKeyedNonceRequest(s.manager, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	permit := NewSetCanSetUsingAsCollateralPermissionPermit(s.spoke, s.actor, s.actor, true, nonce, big.NewInt(time.Now().Add(time.Hour).Unix()))
	sig, err := permit.Sign(NewConfigPositionManagerDomain(big.NewInt(int64(s.ChainID)), s.manager), s.key)
	s.Require().NoError(err)
	signed, err := s.pm.SetCanSetUsingAsCollateralPermissionWithSig(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetCanSetUsingAsCollateralPermissionWithSigRequest(s.manager, permit, sig.LegacyBytes()))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setCanSetUsingAsCollateralPermissionWithSig reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "config setCanSetUsingAsCollateralPermissionWithSig", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	updates, err := ExtractUpdateConfigPermissions(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(updates, 1)
	s.Require().True(updates[0].Delegator.Equal(s.actor))
	s.Require().True(updates[0].Delegatee.Equal(s.actor))
	s.Require().True(NewConfigPermissions(true, false, false).Equal(updates[0].NewPermissions))
	perms, err := s.pm.GetConfigPermissions(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewGetConfigPermissionsRequest(s.manager, s.spoke, s.actor, s.actor))
	s.Require().NoError(err)
	s.Require().True(NewConfigPermissions(true, false, false).Equal(perms))
	calldata, err := EncodeSetCanSetUsingAsCollateralPermissionWithSig(permit, sig.LegacyBytes())
	s.Require().NoError(err)
	_, replayErr := bind.Call(ctx, s.client, bind.NewCallOptions().WithFrom(s.stranger).WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), s.manager, calldata)
	s.Require().ErrorIs(MapRevertError(replayErr), ErrInvalidAccountNonce)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("\tsetCanSetUsingAsCollateralPermissionWithSig: permissions %+v -> %+v, Config nonce was %s", *updates[0].OldPermissions, *perms, nonce)
	s.T().Logf("\t\treplaying the mined permit from a random sender -> %v", MapRevertError(replayErr))
	s.T().Logf("\t\tUpdateConfigPermissions(spoke %s, delegator %s, delegatee %s, old %+v, new %+v)", updates[0].Spoke, updates[0].Delegator, updates[0].Delegatee, *updates[0].OldPermissions, *updates[0].NewPermissions)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *ConfigPositionManagerSuite) Test09SetUsingAsCollateralOnBehalfOf() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	calldata, err := EncodeUpdateUserRiskPremiumOnBehalfOf(s.spoke, s.actor)
	s.Require().NoError(err)
	_, err = bind.Call(ctx, s.client, bind.NewCallOptions().WithFrom(s.actor), s.manager, calldata)
	s.Require().ErrorIs(MapRevertError(err), ErrDelegateeNotAllowed)

	signed, err := s.pm.SetUsingAsCollateralOnBehalfOf(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetUsingAsCollateralOnBehalfOfRequest(s.manager, s.spoke, s.cID, true, s.actor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setUsingAsCollateralOnBehalfOf reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "config collateral on", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	events, err := ExtractSetUsingAsCollateralsOnBehalfOf(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Caller.Equal(s.actor))
	s.Require().True(events[0].OnBehalfOf.Equal(s.actor))
	s.Require().True(events[0].UsingAsCollateral)
	collaterals, err := ExtractSetUsingAsCollaterals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(collaterals, 1)
	s.Require().True(collaterals[0].Caller.Equal(s.manager))
	status, err := s.sp.GetUserReserveStatus(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewSpokeUserReserveRequest(s.spoke, s.cID, s.actor))
	s.Require().NoError(err)
	s.Require().True(status.UsingAsCollateral)
	data, err := s.sp.GetUserAccountData(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewSpokeUserRequest(s.spoke, s.actor))
	s.Require().NoError(err)

	valueText, _ := ops.FormatUnits(data.TotalCollateralValue, 26)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 4] Turn the collateral flag on through the Config")
	s.T().Logf("\tcollateral on %t, worth %s USD, risk premium refresh still refused without that permission", status.UsingAsCollateral, valueText)
	s.T().Logf("\t\tSetUsingAsCollateralOnBehalfOf(spoke %s, caller %s, onBehalfOf %s, reserve %s, using %t)", events[0].Spoke, events[0].Caller, events[0].OnBehalfOf, events[0].ReserveID, events[0].UsingAsCollateral)
	s.T().Logf("\t\tSetUsingAsCollateral(caller %s, user %s, using %t)", collaterals[0].Caller, collaterals[0].User, collaterals[0].UsingAsCollateral)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s, %d logs", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol, len(receipt.Logs))
}

func (s *ConfigPositionManagerSuite) Test10GrantGlobalPermissionWithSig() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	s.T().Logf("[Step 5] Grant all three permissions at once by a signed permit")
	domain := NewConfigPositionManagerDomain(big.NewInt(int64(s.ChainID)), s.manager)
	nonce, err := s.pm.GetNonces(ctx, nil, NewKeyedNonceRequest(s.manager, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	expired := NewSetGlobalPermissionPermit(s.spoke, s.actor, s.actor, true, nonce, big.NewInt(time.Now().Add(-time.Minute).Unix()))
	stale, err := expired.Sign(domain, s.key)
	s.Require().NoError(err)
	calldata, err := EncodeSetGlobalPermissionWithSig(expired, stale.LegacyBytes())
	s.Require().NoError(err)
	_, expiredErr := bind.Call(ctx, s.client, bind.NewCallOptions().WithFrom(s.actor), s.manager, calldata)
	s.Require().ErrorIs(MapRevertError(expiredErr), ErrInvalidSignature)
	s.T().Logf("\tpermit with a deadline a minute ago -> %v", MapRevertError(expiredErr))
	permit := NewSetGlobalPermissionPermit(s.spoke, s.actor, s.actor, true, nonce, big.NewInt(time.Now().Add(time.Hour).Unix()))
	sig, err := permit.Sign(domain, s.key)
	s.Require().NoError(err)
	signed, err := s.pm.SetGlobalPermissionWithSig(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetGlobalPermissionWithSigRequest(s.manager, permit, sig.LegacyBytes()))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setGlobalPermissionWithSig reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "config setGlobalPermissionWithSig", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	updates, err := ExtractUpdateConfigPermissions(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(updates, 1)
	s.Require().True(updates[0].Delegator.Equal(s.actor))
	s.Require().True(updates[0].Delegatee.Equal(s.actor))
	s.Require().True(NewConfigPermissions(true, true, true).Equal(updates[0].NewPermissions))
	perms, err := s.pm.GetConfigPermissions(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewGetConfigPermissionsRequest(s.manager, s.spoke, s.actor, s.actor))
	s.Require().NoError(err)
	s.Require().True(NewConfigPermissions(true, true, true).Equal(perms))
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("\tsetGlobalPermissionWithSig: permissions %+v -> %+v", *updates[0].OldPermissions, *perms)
	s.T().Logf("\t\tUpdateConfigPermissions(spoke %s, delegator %s, delegatee %s, old %+v, new %+v)", updates[0].Spoke, updates[0].Delegator, updates[0].Delegatee, *updates[0].OldPermissions, *updates[0].NewPermissions)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *ConfigPositionManagerSuite) Test11UpdateUserRiskPremiumOnBehalfOf() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	signed, err := s.pm.UpdateUserRiskPremiumOnBehalfOf(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewUpdateUserRiskPremiumOnBehalfOfRequest(s.manager, s.spoke, s.actor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "updateUserRiskPremiumOnBehalfOf reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "config update risk premium", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	events, err := ExtractUpdateUserRiskPremiumsOnBehalfOf(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Caller.Equal(s.actor))
	s.Require().True(events[0].OnBehalfOf.Equal(s.actor))
	premium, err := s.sp.GetUserLastRiskPremium(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewSpokeUserRequest(s.spoke, s.actor))
	s.Require().NoError(err)

	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 6] Refresh the actor's risk premium through the Config")
	s.T().Logf("\tlast risk premium %s", premium)
	s.T().Logf("\t\tUpdateUserRiskPremiumOnBehalfOf(spoke %s, caller %s, onBehalfOf %s)", events[0].Spoke, events[0].Caller, events[0].OnBehalfOf)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s, %d logs", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol, len(receipt.Logs))
}

func (s *ConfigPositionManagerSuite) Test12UpdateUserDynamicConfigOnBehalfOf() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	signed, err := s.pm.UpdateUserDynamicConfigOnBehalfOf(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewUpdateUserDynamicConfigOnBehalfOfRequest(s.manager, s.spoke, s.actor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "updateUserDynamicConfigOnBehalfOf reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "config update dynamic config", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	events, err := ExtractUpdateUserDynamicConfigsOnBehalfOf(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Caller.Equal(s.actor))
	s.Require().True(events[0].OnBehalfOf.Equal(s.actor))
	position, err := s.sp.GetUserPosition(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewSpokeUserReserveRequest(s.spoke, s.cID, s.actor))
	s.Require().NoError(err)
	s.Require().Equal(s.collateral.DynamicConfigKey, position.DynamicConfigKey)

	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 7] Move the actor's positions to the latest dynamic config through the Config")
	s.T().Logf("\tcollateral position dynamic config key %d (reserve key %d)", position.DynamicConfigKey, s.collateral.DynamicConfigKey)
	s.T().Logf("\t\tUpdateUserDynamicConfigOnBehalfOf(spoke %s, caller %s, onBehalfOf %s)", events[0].Spoke, events[0].Caller, events[0].OnBehalfOf)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s, %d logs", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol, len(receipt.Logs))
}

func (s *ConfigPositionManagerSuite) Test13RenounceSinglePermissions() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	s.T().Logf("[Step 8] Renounce the risk premium and dynamic config permissions as the delegatee")
	signed, err := s.pm.RenounceCanUpdateUserRiskPremiumPermission(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewRenounceCanUpdateUserRiskPremiumPermissionRequest(s.manager, s.spoke, s.actor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "renounceCanUpdateUserRiskPremiumPermission reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "config renounceCanUpdateUserRiskPremiumPermission", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	updates, err := ExtractUpdateConfigPermissions(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(updates, 1)
	s.Require().True(updates[0].Delegator.Equal(s.actor))
	s.Require().True(updates[0].Delegatee.Equal(s.actor))
	s.Require().True(NewConfigPermissions(true, false, true).Equal(updates[0].NewPermissions))
	perms, err := s.pm.GetConfigPermissions(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewGetConfigPermissionsRequest(s.manager, s.spoke, s.actor, s.actor))
	s.Require().NoError(err)
	s.Require().True(NewConfigPermissions(true, false, true).Equal(perms))
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("\trenounceCanUpdateUserRiskPremiumPermission: permissions %+v -> %+v", *updates[0].OldPermissions, *perms)
	s.T().Logf("\t\tUpdateConfigPermissions(spoke %s, delegator %s, delegatee %s, old %+v, new %+v)", updates[0].Spoke, updates[0].Delegator, updates[0].Delegatee, *updates[0].OldPermissions, *updates[0].NewPermissions)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
	signed, err = s.pm.RenounceCanUpdateUserDynamicConfigPermission(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewRenounceCanUpdateUserDynamicConfigPermissionRequest(s.manager, s.spoke, s.actor))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "renounceCanUpdateUserDynamicConfigPermission reverted")
	fee = new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "config renounceCanUpdateUserDynamicConfigPermission", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	updates, err = ExtractUpdateConfigPermissions(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(updates, 1)
	s.Require().True(updates[0].Delegator.Equal(s.actor))
	s.Require().True(updates[0].Delegatee.Equal(s.actor))
	s.Require().True(NewConfigPermissions(true, false, false).Equal(updates[0].NewPermissions))
	perms, err = s.pm.GetConfigPermissions(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewGetConfigPermissionsRequest(s.manager, s.spoke, s.actor, s.actor))
	s.Require().NoError(err)
	s.Require().True(NewConfigPermissions(true, false, false).Equal(perms))
	priceText, _ = ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ = ops.FormatUnits(fee, s.nd)
	s.T().Logf("\trenounceCanUpdateUserDynamicConfigPermission: permissions %+v -> %+v", *updates[0].OldPermissions, *perms)
	s.T().Logf("\t\tUpdateConfigPermissions(spoke %s, delegator %s, delegatee %s, old %+v, new %+v)", updates[0].Spoke, updates[0].Delegator, updates[0].Delegatee, *updates[0].OldPermissions, *updates[0].NewPermissions)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *ConfigPositionManagerSuite) Test14GrantSinglePermissionsWithSig() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	s.T().Logf("[Step 9] Grant the two refresh permissions back one by one by signed permits")
	domain := NewConfigPositionManagerDomain(big.NewInt(int64(s.ChainID)), s.manager)
	nonce, err := s.pm.GetNonces(ctx, nil, NewKeyedNonceRequest(s.manager, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	premium := NewSetCanUpdateUserRiskPremiumPermissionPermit(s.spoke, s.actor, s.actor, true, nonce, big.NewInt(time.Now().Add(time.Hour).Unix()))
	sig, err := premium.Sign(domain, s.key)
	s.Require().NoError(err)
	signed, err := s.pm.SetCanUpdateUserRiskPremiumPermissionWithSig(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetCanUpdateUserRiskPremiumPermissionWithSigRequest(s.manager, premium, sig.LegacyBytes()))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setCanUpdateUserRiskPremiumPermissionWithSig reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "config setCanUpdateUserRiskPremiumPermissionWithSig", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	updates, err := ExtractUpdateConfigPermissions(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(updates, 1)
	s.Require().True(updates[0].Delegator.Equal(s.actor))
	s.Require().True(updates[0].Delegatee.Equal(s.actor))
	s.Require().True(NewConfigPermissions(true, true, false).Equal(updates[0].NewPermissions))
	perms, err := s.pm.GetConfigPermissions(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewGetConfigPermissionsRequest(s.manager, s.spoke, s.actor, s.actor))
	s.Require().NoError(err)
	s.Require().True(NewConfigPermissions(true, true, false).Equal(perms))
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("\tsetCanUpdateUserRiskPremiumPermissionWithSig: permissions %+v -> %+v", *updates[0].OldPermissions, *perms)
	s.T().Logf("\t\tUpdateConfigPermissions(spoke %s, delegator %s, delegatee %s, old %+v, new %+v)", updates[0].Spoke, updates[0].Delegator, updates[0].Delegatee, *updates[0].OldPermissions, *updates[0].NewPermissions)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
	config := NewSetCanUpdateUserDynamicConfigPermissionPermit(s.spoke, s.actor, s.actor, true, new(big.Int).Add(nonce, big.NewInt(1)), big.NewInt(time.Now().Add(time.Hour).Unix()))
	sig, err = config.Sign(domain, s.key)
	s.Require().NoError(err)
	signed, err = s.pm.SetCanUpdateUserDynamicConfigPermissionWithSig(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetCanUpdateUserDynamicConfigPermissionWithSigRequest(s.manager, config, sig.LegacyBytes()))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setCanUpdateUserDynamicConfigPermissionWithSig reverted")
	fee = new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "config setCanUpdateUserDynamicConfigPermissionWithSig", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	updates, err = ExtractUpdateConfigPermissions(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(updates, 1)
	s.Require().True(updates[0].Delegator.Equal(s.actor))
	s.Require().True(updates[0].Delegatee.Equal(s.actor))
	s.Require().True(NewConfigPermissions(true, true, true).Equal(updates[0].NewPermissions))
	perms, err = s.pm.GetConfigPermissions(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewGetConfigPermissionsRequest(s.manager, s.spoke, s.actor, s.actor))
	s.Require().NoError(err)
	s.Require().True(NewConfigPermissions(true, true, true).Equal(perms))
	priceText, _ = ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ = ops.FormatUnits(fee, s.nd)
	s.T().Logf("\tsetCanUpdateUserDynamicConfigPermissionWithSig: permissions %+v -> %+v", *updates[0].OldPermissions, *perms)
	s.T().Logf("\t\tUpdateConfigPermissions(spoke %s, delegator %s, delegatee %s, old %+v, new %+v)", updates[0].Spoke, updates[0].Delegator, updates[0].Delegatee, *updates[0].OldPermissions, *updates[0].NewPermissions)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *ConfigPositionManagerSuite) Test15RenounceCollateralAndGlobal() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	s.T().Logf("[Step 10] Renounce the collateral permission, then everything")
	signed, err := s.pm.RenounceCanUpdateUsingAsCollateralPermission(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewRenounceCanUpdateUsingAsCollateralPermissionRequest(s.manager, s.spoke, s.actor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "renounceCanUpdateUsingAsCollateralPermission reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "config renounceCanUpdateUsingAsCollateralPermission", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	updates, err := ExtractUpdateConfigPermissions(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(updates, 1)
	s.Require().True(updates[0].Delegator.Equal(s.actor))
	s.Require().True(updates[0].Delegatee.Equal(s.actor))
	s.Require().True(NewConfigPermissions(false, true, true).Equal(updates[0].NewPermissions))
	perms, err := s.pm.GetConfigPermissions(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewGetConfigPermissionsRequest(s.manager, s.spoke, s.actor, s.actor))
	s.Require().NoError(err)
	s.Require().True(NewConfigPermissions(false, true, true).Equal(perms))
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("\trenounceCanUpdateUsingAsCollateralPermission: permissions %+v -> %+v", *updates[0].OldPermissions, *perms)
	s.T().Logf("\t\tUpdateConfigPermissions(spoke %s, delegator %s, delegatee %s, old %+v, new %+v)", updates[0].Spoke, updates[0].Delegator, updates[0].Delegatee, *updates[0].OldPermissions, *updates[0].NewPermissions)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
	signed, err = s.pm.RenounceGlobalPermission(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewRenounceGlobalPermissionRequest(s.manager, s.spoke, s.actor))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "renounceGlobalPermission reverted")
	fee = new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "config renounceGlobalPermission", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	updates, err = ExtractUpdateConfigPermissions(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(updates, 1)
	s.Require().True(updates[0].Delegator.Equal(s.actor))
	s.Require().True(updates[0].Delegatee.Equal(s.actor))
	s.Require().True(NewConfigPermissions(false, false, false).Equal(updates[0].NewPermissions))
	perms, err = s.pm.GetConfigPermissions(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewGetConfigPermissionsRequest(s.manager, s.spoke, s.actor, s.actor))
	s.Require().NoError(err)
	s.Require().True(NewConfigPermissions(false, false, false).Equal(perms))
	priceText, _ = ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ = ops.FormatUnits(fee, s.nd)
	s.T().Logf("\trenounceGlobalPermission: permissions %+v -> %+v", *updates[0].OldPermissions, *perms)
	s.T().Logf("\t\tUpdateConfigPermissions(spoke %s, delegator %s, delegatee %s, old %+v, new %+v)", updates[0].Spoke, updates[0].Delegator, updates[0].Delegatee, *updates[0].OldPermissions, *updates[0].NewPermissions)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)

	calldata, err := EncodeSetUsingAsCollateralOnBehalfOf(s.spoke, s.cID, false, s.actor)
	s.Require().NoError(err)
	_, err = bind.Call(ctx, s.client, bind.NewCallOptions().WithFrom(s.actor), s.manager, calldata)
	s.Require().ErrorIs(MapRevertError(err), ErrDelegateeNotAllowed)
	s.T().Logf("\tcollateral off through the Config is refused again -> %v", MapRevertError(err))
}

func (s *ConfigPositionManagerSuite) Test16CloseAndRevoke() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	s.T().Logf("[Step 11] Collateral off and withdraw all on the spoke, revoke the Config")
	signed, err := s.sp.SetUsingAsCollateral(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetUsingAsCollateralRequest(s.spoke, s.cID, false, s.actor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setUsingAsCollateral reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "collateral off", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	collaterals, err := ExtractSetUsingAsCollaterals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(collaterals, 1)
	s.Require().True(collaterals[0].Caller.Equal(s.actor))
	s.Require().Equal(false, collaterals[0].UsingAsCollateral)
	status, err := s.sp.GetUserReserveStatus(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewSpokeUserReserveRequest(s.spoke, s.cID, s.actor))
	s.Require().NoError(err)
	s.Require().Equal(false, status.UsingAsCollateral)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("\tcollateral flag on %s now %t (set directly on the spoke)", s.cSymbol, status.UsingAsCollateral)
	s.T().Logf("\t\tSetUsingAsCollateral(caller %s, user %s, using %t)", collaterals[0].Caller, collaterals[0].User, collaterals[0].UsingAsCollateral)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)

	signed, err = s.sp.Withdraw(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewWithdrawRequest(s.spoke, s.cID, MaxAmount(), s.actor))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "withdraw reverted")
	fee = new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "withdraw max " + s.cSymbol, Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	withdraws, err := ExtractWithdraws(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdraws, 1)
	s.withdrawn.Add(s.withdrawn, withdraws[0].WithdrawnAmount)
	left, err := s.sp.GetUserSuppliedAssets(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewSpokeUserReserveRequest(s.spoke, s.cID, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(left.Sign())
	withdrawnText, _ := ops.FormatUnits(withdraws[0].WithdrawnAmount, s.cDecimals)
	priceText, _ = ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ = ops.FormatUnits(fee, s.nd)
	s.T().Logf("\twithdrew the rest, %s %s, directly on the spoke, supply now 0", withdrawnText, s.cSymbol)
	s.T().Logf("\t\tWithdraw(caller %s, user %s, shares %s, amount %s)", withdraws[0].Caller, withdraws[0].User, withdraws[0].WithdrawnShares, withdraws[0].WithdrawnAmount)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)

	signed, err = s.sp.SetUserPositionManager(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetUserPositionManagerRequest(s.spoke, s.manager, false))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setUserPositionManager reverted")
	fee = new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "revoke Config", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	is, err := s.sp.IsPositionManager(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewIsPositionManagerRequest(s.spoke, s.actor, s.manager))
	s.Require().NoError(err)
	s.Require().False(is)
	priceText, _ = ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ = ops.FormatUnits(fee, s.nd)
	s.T().Logf("\tisPositionManager(actor, Config) = %t", is)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *ConfigPositionManagerSuite) TearDownSuite() {
	if !s.Write {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	s.T().Logf("==================== Cleanup: %s ====================", s.Label)
	debt, err := s.sp.GetUserTotalDebt(ctx, nil, NewSpokeUserReserveRequest(s.spoke, s.bID, s.actor))
	if err == nil && debt.Sign() > 0 {
		allowance, _ := s.erc.Allowance(ctx, nil, erc20.NewAllowanceRequest(s.borrow.Underlying, s.actor, s.spoke))
		if allowance == nil || allowance.Cmp(new(big.Int).Mul(debt, big.NewInt(2))) < 0 {
			signed, err := s.erc.Approve(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), erc20.NewApproveRequest(s.borrow.Underlying, s.spoke, new(big.Int).Mul(debt, big.NewInt(2))))
			if err == nil {
				hash, _ := signed.Hash()
				receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
				err = waitErr
				if waitErr == nil {
					s.txs = append(s.txs, spokeTx{Step: "cleanup approve " + s.bSymbol, Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
				}
			}
			s.T().Logf("\tapprove spoke for the repay: err %v", err)
		}
		signed, err := s.sp.Repay(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewRepayRequest(s.spoke, s.bID, MaxAmount(), s.actor))
		if err == nil {
			hash, _ := signed.Hash()
			receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
			err = waitErr
			if waitErr == nil {
				events, _ := ExtractRepays(receipt.Logs)
				if len(events) == 1 {
					s.repaid.Add(s.repaid, events[0].TotalAmountRepaid)
				}
				s.txs = append(s.txs, spokeTx{Step: "cleanup repay", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
			}
		}
		s.T().Logf("\trepay max: open debt %s, err %v", debt, err)
	}
	status, err := s.sp.GetUserReserveStatus(ctx, nil, NewSpokeUserReserveRequest(s.spoke, s.cID, s.actor))
	if err == nil && status.UsingAsCollateral {
		signed, err := s.sp.SetUsingAsCollateral(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetUsingAsCollateralRequest(s.spoke, s.cID, false, s.actor))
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
	supplied, err := s.sp.GetUserSuppliedAssets(ctx, nil, NewSpokeUserReserveRequest(s.spoke, s.cID, s.actor))
	if err == nil && supplied.Sign() > 0 {
		signed, err := s.sp.Withdraw(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewWithdrawRequest(s.spoke, s.cID, MaxAmount(), s.actor))
		if err == nil {
			hash, _ := signed.Hash()
			receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
			err = waitErr
			if waitErr == nil {
				events, _ := ExtractWithdraws(receipt.Logs)
				if len(events) == 1 {
					s.withdrawn.Add(s.withdrawn, events[0].WithdrawnAmount)
				}
				s.txs = append(s.txs, spokeTx{Step: "cleanup withdraw", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
			}
		}
		s.T().Logf("\twithdraw max: open supply %s, err %v", supplied, err)
	}
	perms, err := s.pm.GetConfigPermissions(ctx, nil, NewGetConfigPermissionsRequest(s.manager, s.spoke, s.actor, s.actor))
	if err == nil && !perms.Equal(nil) {
		signed, err := s.pm.SetGlobalPermission(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetGlobalPermissionRequest(s.manager, s.spoke, s.actor, false))
		if err == nil {
			hash, _ := signed.Hash()
			receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
			err = waitErr
			if waitErr == nil {
				s.txs = append(s.txs, spokeTx{Step: "cleanup config permissions", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
			}
		}
		s.T().Logf("\tclear config permissions (were %+v): err %v", *perms, err)
	}
	approved, err := s.sp.IsPositionManager(ctx, nil, NewIsPositionManagerRequest(s.spoke, s.actor, s.manager))
	if err == nil && approved {
		signed, err := s.sp.SetUserPositionManager(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetUserPositionManagerRequest(s.spoke, s.manager, false))
		if err == nil {
			hash, _ := signed.Hash()
			receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
			err = waitErr
			if waitErr == nil {
				s.txs = append(s.txs, spokeTx{Step: "cleanup revoke Config", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
			}
		}
		s.T().Logf("\trevoke Config: err %v", err)
	}
	for _, t := range []*types.Address{s.collateral.Underlying, s.borrow.Underlying} {
		for _, spender := range []*types.Address{s.spoke, s.manager} {
			allowance, err := s.erc.Allowance(ctx, nil, erc20.NewAllowanceRequest(t, s.actor, spender))
			if err != nil || allowance.Sign() == 0 {
				continue
			}
			signed, err := s.erc.Approve(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), erc20.NewApproveRequest(t, spender, big.NewInt(0)))
			if err == nil {
				hash, _ := signed.Hash()
				receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
				err = waitErr
				if waitErr == nil {
					s.txs = append(s.txs, spokeTx{Step: "cleanup reset allowance", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
				}
			}
			s.T().Logf("\treset allowance of %s to %s (was %s): err %v", t, spender, allowance, err)
		}
	}
	if s.Wrap {
		balance, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.collateral.Underlying, s.actor))
		if err == nil && balance.Cmp(s.startC) > 0 {
			extra := new(big.Int).Sub(balance, s.startC)
			signed, err := s.w.Withdraw(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), weth.NewWithdrawRequest(s.collateral.Underlying, extra))
			if err == nil {
				hash, _ := signed.Hash()
				receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
				err = waitErr
				if waitErr == nil {
					s.unwrapped.Add(s.unwrapped, extra)
					s.txs = append(s.txs, spokeTx{Step: "unwrap " + s.cSymbol, Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
				}
			}
			extraText, _ := ops.FormatUnits(extra, s.cDecimals)
			s.T().Logf("\tunwrap %s %s back to %s: err %v", extraText, s.cSymbol, s.NativeSymbol, err)
		}
	}

	var nativeHex string
	endNative := big.NewInt(0)
	if err := s.client.Call(ctx, rpc.ETHGetBalance("native", s.actor.String(), rpc.BlockTagLatest, &nativeHex)); err == nil {
		endNative, _ = encoding.Hex.DecodeBig(nativeHex)
	}
	endC, _ := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.collateral.Underlying, s.actor))
	endB, _ := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.borrow.Underlying, s.actor))
	feeTotal := big.NewInt(0)
	var gasTotal uint64

	s.T().Logf("==================== Summary: %s ====================", s.Label)
	s.T().Logf("Transactions (%d)", len(s.txs))
	s.T().Logf("\t%-3s %-34s %-10s %-12s %-24s %s", "#", "step", "gas", "gas price", "fee ("+s.NativeSymbol+")", "tx")
	for i := range s.txs {
		feeTotal.Add(feeTotal, s.txs[i].Fee)
		gasTotal += s.txs[i].Gas
		priceText, _ := ops.FormatGwei(s.txs[i].Price)
		feeText, _ := ops.FormatUnits(s.txs[i].Fee, s.nd)
		s.T().Logf("\t%-3d %-34s %-10d %-12s %-24s %s (block %d)", i+1, s.txs[i].Step, s.txs[i].Gas, priceText+" gwei", feeText, s.txs[i].Hash, s.txs[i].Block)
	}
	feeTotalText, _ := ops.FormatUnits(feeTotal, s.nd)
	s.T().Logf("\ttotal gas %d, execution fees %s %s", gasTotal, feeTotalText, s.NativeSymbol)

	startNativeText, _ := ops.FormatUnits(s.startNative, s.nd)
	endNativeText, _ := ops.FormatUnits(endNative, s.nd)
	nativeDelta := new(big.Int).Sub(endNative, s.startNative)
	nativeDeltaText, _ := ops.FormatUnits(nativeDelta, s.nd)
	startCText, _ := ops.FormatUnits(s.startC, s.cDecimals)
	endCText, _ := ops.FormatUnits(endC, s.cDecimals)
	cDeltaText, _ := ops.FormatUnits(new(big.Int).Sub(endC, s.startC), s.cDecimals)
	startBText, _ := ops.FormatUnits(s.startB, s.bDecimals)
	endBText, _ := ops.FormatUnits(endB, s.bDecimals)
	bDeltaText, _ := ops.FormatUnits(new(big.Int).Sub(endB, s.startB), s.bDecimals)
	s.T().Logf("Balances  %-10s %-26s %-26s %s", "", "start", "end", "change")
	s.T().Logf("\t%-10s %-26s %-26s %s", s.NativeSymbol, startNativeText, endNativeText, nativeDeltaText)
	s.T().Logf("\t%-10s %-26s %-26s %s", s.cSymbol, startCText, endCText, cDeltaText)
	s.T().Logf("\t%-10s %-26s %-26s %s", s.bSymbol, startBText, endBText, bDeltaText)

	suppliedText, _ := ops.FormatUnits(s.supplied, s.cDecimals)
	withdrawnText, _ := ops.FormatUnits(s.withdrawn, s.cDecimals)
	yieldText, _ := ops.FormatUnits(new(big.Int).Sub(s.withdrawn, s.supplied), s.cDecimals)
	s.T().Logf("Flow")
	s.T().Logf("\tsupplied %s %s, withdrew %s %s, difference %s %s (supply interest minus share rounding)", suppliedText, s.cSymbol, withdrawnText, s.cSymbol, yieldText, s.cSymbol)
	if s.borrowed.Sign() > 0 || s.repaid.Sign() > 0 {
		borrowedText, _ := ops.FormatUnits(s.borrowed, s.bDecimals)
		repaidText, _ := ops.FormatUnits(s.repaid, s.bDecimals)
		interestText, _ := ops.FormatUnits(new(big.Int).Sub(s.repaid, s.borrowed), s.bDecimals)
		s.T().Logf("\tborrowed %s %s, repaid %s %s, interest paid %s %s", borrowedText, s.bSymbol, repaidText, s.bSymbol, interestText, s.bSymbol)
	}
	if s.Wrap {
		wrappedText, _ := ops.FormatUnits(s.wrapped, s.nd)
		unwrappedText, _ := ops.FormatUnits(s.unwrapped, s.nd)
		other := new(big.Int).Add(nativeDelta, feeTotal)
		other.Add(other, s.wrapped).Sub(other, s.unwrapped)
		otherText, _ := ops.FormatUnits(new(big.Int).Neg(other), s.nd)
		s.T().Logf("\twrapped %s %s, unwrapped %s %s", wrappedText, s.NativeSymbol, unwrappedText, s.NativeSymbol)
		s.T().Logf("\tnative change %s = -fees %s + unwrapped %s - wrapped %s - other %s (0 expected)", nativeDeltaText, feeTotalText, unwrappedText, wrappedText, otherText)
	} else {
		s.T().Logf("\tnative change %s, fees %s: on chains paying gas in %s the native balance also carries its token moves", nativeDeltaText, feeTotalText, s.NativeSymbol)
	}
}
