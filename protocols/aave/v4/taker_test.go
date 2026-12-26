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

type TakerPositionManagerSuite struct {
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
	pm       *TakerPositionManager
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

func TestTakerPositionManagerSuite(t *testing.T) {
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
		if d.TakerPositionManager == "" {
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
			suite.Run(t, &TakerPositionManagerSuite{
				RPCURL:              c.RPCURL,
				ManagerHex:          d.TakerPositionManager,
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
		t.Skip("testenv: no Aave V4 TakerPositionManager configured for this network")
	}
}

func (s *TakerPositionManagerSuite) SetupSuite() {
	ctx := s.T().Context()
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.pm = NewTakerPositionManager(s.client)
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

	s.T().Logf("==================== Aave V4 TakerPositionManager: %s ====================", s.Label)
	s.T().Logf("Chain %d, TakerPositionManager %s, %d spokes at block %d", s.ChainID, s.manager, len(s.SpokeHexes), n)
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
	s.Require().True(active, "TakerPositionManager is not an active position manager on %s", s.spoke)
	approved, err := s.sp.IsPositionManager(ctx, nil, NewIsPositionManagerRequest(s.spoke, s.actor, s.manager))
	s.Require().NoError(err)
	s.Require().False(approved, "TakerPositionManager is still approved as the actor's position manager")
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
	s.T().Logf("Plan: approve the Taker, supply %s %s (reserve %d) as collateral on the spoke, let the actor borrow %s %s (reserve %d) and withdraw half through the Taker under its own allowances, renounce, close, revoke", cText, s.cSymbol, s.CollateralID, bText, s.bSymbol, s.BorrowID)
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

func (s *TakerPositionManagerSuite) Test01SpokesRegistered() {
	ctx := s.T().Context()
	count := 0
	s.T().Logf("Taker %s Test01SpokesRegistered Result", s.manager)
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

func (s *TakerPositionManagerSuite) Test02RescueGuardian() {
	guardian, err := s.pm.GetRescueGuardian(s.T().Context(), s.opts, NewPositionManagerRequest(s.manager))
	s.Require().NoError(err)
	s.Require().False(guardian.IsZero())

	s.T().Logf("Taker %s Test02RescueGuardian Result", s.manager)
	s.T().Logf("\trescue guardian %s", guardian)
}

func (s *TakerPositionManagerSuite) Test03DomainTypehashesAndNonces() {
	ctx := s.T().Context()
	req := NewPositionManagerRequest(s.manager)
	sep, err := s.pm.GetDomainSeparator(ctx, s.opts, req)
	s.Require().NoError(err)
	local, err := eip712.DomainSeparator(NewTakerPositionManagerDomain(big.NewInt(int64(s.ChainID)), s.manager))
	s.Require().NoError(err)
	s.Require().True(local.Equal(sep), "domain separator %s, Go computes %s", sep, local)
	onchain, err := s.pm.EIP712Domain(ctx, s.opts, erc5267.NewEIP712DomainRequest(s.manager))
	s.Require().NoError(err)
	s.Require().Equal("TakerPositionManager", onchain.Name)
	s.Require().Equal("1", onchain.Version)
	s.Require().True(onchain.VerifyingContract.Equal(s.manager))
	withdraw, err := s.pm.GetWithdrawPermitTypehash(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().True(withdrawPermitTypes.TypeHash("WithdrawPermit").Equal(withdraw))
	borrow, err := s.pm.GetBorrowPermitTypehash(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().True(borrowPermitTypes.TypeHash("BorrowPermit").Equal(borrow))
	n, err := s.pm.GetNonces(ctx, s.opts, NewKeyedNonceRequest(s.manager, s.stranger, big.NewInt(9)))
	s.Require().NoError(err)
	want, err := PackKeyNonce(big.NewInt(9), 0)
	s.Require().NoError(err)
	s.Require().Zero(want.Cmp(n))

	s.T().Logf("Taker %s Test03DomainTypehashesAndNonces Result", s.manager)
	s.T().Logf("\tDOMAIN_SEPARATOR %s = Go (\"%s\", \"%s\", chain %s, %s), eip712Domain fields 0x%02x", sep, onchain.Name, onchain.Version, onchain.ChainID, onchain.VerifyingContract, onchain.Fields)
	s.T().Logf("\tWITHDRAW_PERMIT_TYPEHASH %s = Go", withdraw)
	s.T().Logf("\tBORROW_PERMIT_TYPEHASH   %s = Go", borrow)
	s.T().Logf("\tnonces(random %s, key 9) = %s", s.stranger, n)
}

func (s *TakerPositionManagerSuite) Test04AllowancesStartAtZero() {
	ctx := s.T().Context()
	spoke := s.stranger
	for i := range s.spokes {
		if s.registered[i] {
			spoke = s.spokes[i]
			break
		}
	}
	s.Require().False(spoke.Equal(s.stranger), "no registered spoke")

	s.T().Logf("Taker %s Test04AllowancesStartAtZero Result", s.manager)
	withdraw, err := s.pm.GetWithdrawAllowance(ctx, s.opts, NewTakerAllowanceRequest(s.manager, spoke, big.NewInt(0), s.stranger, s.stranger))
	s.Require().NoError(err)
	s.Require().Zero(withdraw.Sign())
	borrow, err := s.pm.GetBorrowAllowance(ctx, s.opts, NewTakerAllowanceRequest(s.manager, spoke, big.NewInt(0), s.stranger, s.stranger))
	s.Require().NoError(err)
	s.Require().Zero(borrow.Sign())
	s.T().Logf("\trandom owner %s on %s reserve 0: withdraw allowance %s, borrow allowance %s", s.stranger, spoke, withdraw, borrow)
}

func (s *TakerPositionManagerSuite) Test05RevertsMapToSentinels() {
	ctx := s.T().Context()
	opts := bind.NewCallOptions().WithFrom(s.stranger).WithBlock(s.opts.Block).WithStateOverride(s.rich)
	one := big.NewInt(1)
	owner := s.manager
	spoke := s.stranger
	for i := range s.spokes {
		if s.registered[i] {
			spoke = s.spokes[i]
			break
		}
	}
	s.Require().False(spoke.Equal(s.stranger), "no registered spoke")

	s.T().Logf("Taker %s Test05RevertsMapToSentinels Result", s.manager)
	out, err := s.pm.CallBorrowOnBehalfOf(ctx, opts, NewBorrowOnBehalfOfRequest(s.manager, s.stranger, big.NewInt(0), one, owner))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, ErrSpokeNotRegistered)
	s.T().Logf("\tborrow on unregistered spoke %s -> %v", s.stranger, err)

	out, err = s.pm.CallBorrowOnBehalfOf(ctx, opts, NewBorrowOnBehalfOfRequest(s.manager, spoke, big.NewInt(0), one, owner))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, ErrInsufficientBorrowAllowance)
	s.T().Logf("\tborrow 1 for %s without allowance -> %v", owner, err)

	out, err = s.pm.CallWithdrawOnBehalfOf(ctx, opts, NewWithdrawOnBehalfOfRequest(s.manager, spoke, big.NewInt(0), one, owner))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, ErrInsufficientWithdrawAllowance)
	s.T().Logf("\twithdraw 1 for %s without allowance -> %v", owner, err)

	calldata, err := EncodeRenounceBorrowAllowance(s.stranger, big.NewInt(0), owner)
	s.Require().NoError(err)
	_, err = bind.Call(ctx, s.client, opts, s.manager, calldata)
	s.Require().ErrorIs(MapRevertError(err), ErrSpokeNotRegistered)
	s.T().Logf("\trenounceBorrowAllowance on unregistered spoke (raw call) -> %v", MapRevertError(err))

	calldata, err = EncodeRenounceWithdrawAllowance(spoke, big.NewInt(0), owner)
	s.Require().NoError(err)
	data, err := bind.Call(ctx, s.client, opts, s.manager, calldata)
	s.Require().NoError(err)
	s.T().Logf("\trenounceWithdrawAllowance with nothing to renounce returns early, %d bytes back", len(data))
}

func (s *TakerPositionManagerSuite) Test06ApproveTakerWithSig() {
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
	s.txs = append(s.txs, spokeTx{Step: "approve Taker by signature", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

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
	s.T().Logf("[Step 1] Approve the Taker as the actor's position manager on %s by a signed Spoke intent (setSelfAsUserPositionManagerWithSig)", s.WriteSpoke)
	s.T().Logf("\tisPositionManager(actor, Taker) = %t, spoke nonce %s -> %s, deadline %s", is, nonce, next, deadline)
	s.T().Logf("\t\tSetUserPositionManager(user %s, manager %s, approve %t)", events[0].User, events[0].PositionManager, events[0].Approve)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s, %d logs", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol, len(receipt.Logs))
}

func (s *TakerPositionManagerSuite) Test07SupplyCollateral() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	s.T().Logf("[Step 2] Wrap, approve and supply the collateral directly on the spoke")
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

	signed, err = s.sp.SetUsingAsCollateral(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetUsingAsCollateralRequest(s.spoke, s.cID, true, s.actor))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setUsingAsCollateral reverted")
	fee = new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "collateral on", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	collaterals, err := ExtractSetUsingAsCollaterals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(collaterals, 1)
	s.Require().True(collaterals[0].Caller.Equal(s.actor))
	s.Require().Equal(true, collaterals[0].UsingAsCollateral)
	status, err := s.sp.GetUserReserveStatus(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewSpokeUserReserveRequest(s.spoke, s.cID, s.actor))
	s.Require().NoError(err)
	s.Require().Equal(true, status.UsingAsCollateral)
	priceText, _ = ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ = ops.FormatUnits(fee, s.nd)
	s.T().Logf("\tcollateral flag on %s now %t (set directly on the spoke)", s.cSymbol, status.UsingAsCollateral)
	s.T().Logf("\t\tSetUsingAsCollateral(caller %s, user %s, using %t)", collaterals[0].Caller, collaterals[0].User, collaterals[0].UsingAsCollateral)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *TakerPositionManagerSuite) Test08ApproveBorrowWithSig() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	s.T().Logf("[Step 3] Grant the actor a borrow allowance on its own position through the Taker by a signed BorrowPermit")
	nonce, err := s.pm.GetNonces(ctx, nil, NewKeyedNonceRequest(s.manager, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	permit := NewBorrowPermit(s.spoke, s.bID, s.actor, s.actor, s.bAmount, nonce, big.NewInt(time.Now().Add(time.Hour).Unix()))
	sig, err := permit.Sign(NewTakerPositionManagerDomain(big.NewInt(int64(s.ChainID)), s.manager), s.key)
	s.Require().NoError(err)
	signed, err := s.pm.ApproveBorrowWithSig(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewApproveBorrowWithSigRequest(s.manager, permit, sig.LegacyBytes()))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approveBorrowWithSig reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "taker approveBorrowWithSig", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	borrowApprovals, err := ExtractBorrowApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(borrowApprovals, 1)
	s.Require().True(borrowApprovals[0].Owner.Equal(s.actor))
	s.Require().True(borrowApprovals[0].Spender.Equal(s.actor))
	s.Require().Zero(s.bAmount.Cmp(borrowApprovals[0].Amount))
	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	allowance, err := s.pm.GetBorrowAllowance(ctx, opts, NewTakerAllowanceRequest(s.manager, s.spoke, s.bID, s.actor, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(s.bAmount.Cmp(allowance))
	next, err := s.pm.GetNonces(ctx, opts, NewKeyedNonceRequest(s.manager, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(1)).Cmp(next))
	calldata, err := EncodeApproveBorrowWithSig(permit, sig.LegacyBytes())
	s.Require().NoError(err)
	_, replayErr := bind.Call(ctx, s.client, opts.WithFrom(s.stranger), s.manager, calldata)
	s.Require().ErrorIs(MapRevertError(replayErr), ErrInvalidAccountNonce)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("\tborrow allowance from the actor to itself on reserve %s now %s, Taker nonce %s -> %s", s.bID, allowance, nonce, next)
	s.T().Logf("\t\treplaying the mined permit from a random sender -> %v", MapRevertError(replayErr))
	s.T().Logf("\t\tBorrowApproval(spoke %s, owner %s, spender %s, reserve %s, amount %s)", borrowApprovals[0].Spoke, borrowApprovals[0].Owner, borrowApprovals[0].Spender, borrowApprovals[0].ReserveID, borrowApprovals[0].Amount)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *TakerPositionManagerSuite) Test09BorrowOnBehalfOf() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	sim, err := s.pm.CallBorrowOnBehalfOf(ctx, bind.NewCallOptions().WithFrom(s.actor), NewBorrowOnBehalfOfRequest(s.manager, s.spoke, s.bID, s.bAmount, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(s.bAmount.Cmp(sim.Amount))
	_, err = s.pm.CallBorrowOnBehalfOf(ctx, bind.NewCallOptions().WithFrom(s.actor), NewBorrowOnBehalfOfRequest(s.manager, s.spoke, s.bID, new(big.Int).Add(s.bAmount, big.NewInt(1)), s.actor))
	s.Require().ErrorIs(err, ErrInsufficientBorrowAllowance)

	signed, err := s.pm.BorrowOnBehalfOf(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewBorrowOnBehalfOfRequest(s.manager, s.spoke, s.bID, s.bAmount, s.actor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "borrowOnBehalfOf reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "taker borrowOnBehalfOf", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	events, err := ExtractBorrowsOnBehalfOf(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Caller.Equal(s.actor))
	s.Require().True(events[0].OnBehalfOf.Equal(s.actor))
	s.Require().Zero(s.bAmount.Cmp(events[0].DrawnAmount))
	borrows, err := ExtractBorrows(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(borrows, 1)
	s.Require().True(borrows[0].Caller.Equal(s.manager))
	s.Require().True(borrows[0].User.Equal(s.actor))
	s.borrowed.Add(s.borrowed, events[0].DrawnAmount)
	approvals, err := ExtractBorrowApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(approvals, 1)
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	received := big.NewInt(0)
	for i := range transfers {
		if transfers[i].Contract.Equal(s.borrow.Underlying) && transfers[i].From.Equal(s.manager) && transfers[i].To.Equal(s.actor) {
			received.Add(received, transfers[i].Value)
		}
	}
	s.Require().Zero(s.bAmount.Cmp(received))

	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	allowance, err := s.pm.GetBorrowAllowance(ctx, opts, NewTakerAllowanceRequest(s.manager, s.spoke, s.bID, s.actor, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Sign())
	debt, err := s.sp.GetUserTotalDebt(ctx, opts, NewSpokeUserReserveRequest(s.spoke, s.bID, s.actor))
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(debt.Cmp(s.bAmount), 0)
	data, err := s.sp.GetUserAccountData(ctx, opts, NewSpokeUserRequest(s.spoke, s.actor))
	s.Require().NoError(err)

	bText, _ := ops.FormatUnits(s.bAmount, s.bDecimals)
	debtText, _ := ops.FormatUnits(debt, s.bDecimals)
	hfText, _ := ops.FormatUnits(data.HealthFactor, 18)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 4] Borrow %s %s through the Taker on the actor's own position", bText, s.bSymbol)
	s.T().Logf("\taccount: debt %s %s, health factor %s, borrow allowance now %s (the Taker spent it), one more wei was refused before the send", debtText, s.bSymbol, hfText, allowance)
	s.T().Logf("\t\tsimulated shares %s amount %s", sim.Shares, sim.Amount)
	s.T().Logf("\t\tBorrowOnBehalfOf(spoke %s, caller %s, onBehalfOf %s, reserve %s, drawn shares %s, drawn amount %s)", events[0].Spoke, events[0].Caller, events[0].OnBehalfOf, events[0].ReserveID, events[0].DrawnShares, events[0].DrawnAmount)
	s.T().Logf("\t\tBorrow(caller %s, user %s), BorrowApproval(amount %s), %s %s moved Taker -> actor", borrows[0].Caller, borrows[0].User, approvals[0].Amount, received, s.bSymbol)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s, %d logs", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol, len(receipt.Logs))
}

func (s *TakerPositionManagerSuite) Test10RepayMax() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	debt, err := s.sp.GetUserTotalDebt(ctx, nil, NewSpokeUserReserveRequest(s.spoke, s.bID, s.actor))
	s.Require().NoError(err)
	pay := new(big.Int).Mul(debt, big.NewInt(2))
	s.T().Logf("[Step 5] Repay the whole debt directly on the spoke")
	signed, err := s.erc.Approve(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), erc20.NewApproveRequest(s.borrow.Underlying, s.spoke, pay))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approve reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "approve " + s.bSymbol + " to spoke", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	allowance, err := s.erc.Allowance(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewAllowanceRequest(s.borrow.Underlying, s.actor, s.spoke))
	s.Require().NoError(err)
	s.Require().Zero(pay.Cmp(allowance))
	amountText, _ := ops.FormatUnits(pay, s.bDecimals)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("\tapproved spoke %s for %s %s, allowance read back %s", s.spoke, amountText, s.bSymbol, allowance)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)

	signed, err = s.sp.Repay(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewRepayRequest(s.spoke, s.bID, MaxAmount(), s.actor))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "repay reverted")
	fee = new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "repay max " + s.bSymbol, Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	repays, err := ExtractRepays(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(repays, 1)
	s.repaid.Add(s.repaid, repays[0].TotalAmountRepaid)
	left, err := s.sp.GetUserTotalDebt(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewSpokeUserReserveRequest(s.spoke, s.bID, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(left.Sign())
	repaidText, _ := ops.FormatUnits(repays[0].TotalAmountRepaid, s.bDecimals)
	priceText, _ = ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ = ops.FormatUnits(fee, s.nd)
	s.T().Logf("\trepaid %s %s, debt now 0", repaidText, s.bSymbol)
	s.T().Logf("\t\tRepay(caller %s, user %s, drawn shares %s, total repaid %s)", repays[0].Caller, repays[0].User, repays[0].DrawnShares, repays[0].TotalAmountRepaid)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *TakerPositionManagerSuite) Test11WithdrawOnBehalfOf() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	half := new(big.Int).Div(s.cAmount, big.NewInt(2))
	s.T().Logf("[Step 6] Grant a withdraw allowance for half the supply by a signed WithdrawPermit and withdraw it through the Taker")
	domain := NewTakerPositionManagerDomain(big.NewInt(int64(s.ChainID)), s.manager)
	nonce, err := s.pm.GetNonces(ctx, nil, NewKeyedNonceRequest(s.manager, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	expired := NewWithdrawPermit(s.spoke, s.cID, s.actor, s.actor, half, nonce, big.NewInt(time.Now().Add(-time.Minute).Unix()))
	stale, err := expired.Sign(domain, s.key)
	s.Require().NoError(err)
	calldata, err := EncodeApproveWithdrawWithSig(expired, stale.LegacyBytes())
	s.Require().NoError(err)
	_, expiredErr := bind.Call(ctx, s.client, bind.NewCallOptions().WithFrom(s.actor), s.manager, calldata)
	s.Require().ErrorIs(MapRevertError(expiredErr), ErrInvalidSignature)
	s.T().Logf("\tpermit with a deadline a minute ago -> %v", MapRevertError(expiredErr))
	permit := NewWithdrawPermit(s.spoke, s.cID, s.actor, s.actor, half, nonce, big.NewInt(time.Now().Add(time.Hour).Unix()))
	sig, err := permit.Sign(domain, s.key)
	s.Require().NoError(err)
	signed, err := s.pm.ApproveWithdrawWithSig(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewApproveWithdrawWithSigRequest(s.manager, permit, sig.LegacyBytes()))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approveWithdrawWithSig reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "taker approveWithdrawWithSig", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	withdrawApprovals, err := ExtractWithdrawApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawApprovals, 1)
	s.Require().True(withdrawApprovals[0].Owner.Equal(s.actor))
	s.Require().True(withdrawApprovals[0].Spender.Equal(s.actor))
	s.Require().Zero(half.Cmp(withdrawApprovals[0].Amount))
	allowance, err := s.pm.GetWithdrawAllowance(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewTakerAllowanceRequest(s.manager, s.spoke, s.cID, s.actor, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(half.Cmp(allowance))
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("\twithdraw allowance from the actor to itself on reserve %s now %s", s.cID, allowance)
	s.T().Logf("\t\tWithdrawApproval(spoke %s, owner %s, spender %s, reserve %s, amount %s)", withdrawApprovals[0].Spoke, withdrawApprovals[0].Owner, withdrawApprovals[0].Spender, withdrawApprovals[0].ReserveID, withdrawApprovals[0].Amount)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)

	sim, err := s.pm.CallWithdrawOnBehalfOf(ctx, bind.NewCallOptions().WithFrom(s.actor), NewWithdrawOnBehalfOfRequest(s.manager, s.spoke, s.cID, half, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(half.Cmp(sim.Amount))

	signed, err = s.pm.WithdrawOnBehalfOf(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewWithdrawOnBehalfOfRequest(s.manager, s.spoke, s.cID, half, s.actor))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "withdrawOnBehalfOf reverted")
	fee = new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "taker withdrawOnBehalfOf", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	events, err := ExtractWithdrawsOnBehalfOf(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Caller.Equal(s.actor))
	s.Require().True(events[0].OnBehalfOf.Equal(s.actor))
	s.Require().Zero(half.Cmp(events[0].WithdrawnAmount))
	withdraws, err := ExtractWithdraws(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdraws, 1)
	s.Require().True(withdraws[0].Caller.Equal(s.manager))
	s.withdrawn.Add(s.withdrawn, events[0].WithdrawnAmount)

	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	allowance, err = s.pm.GetWithdrawAllowance(ctx, opts, NewTakerAllowanceRequest(s.manager, s.spoke, s.cID, s.actor, s.actor))
	s.Require().NoError(err)
	s.Require().LessOrEqual(allowance.Cmp(big.NewInt(1)), 0)
	supplied, err := s.sp.GetUserSuppliedAssets(ctx, opts, NewSpokeUserReserveRequest(s.spoke, s.cID, s.actor))
	s.Require().NoError(err)

	halfText, _ := ops.FormatUnits(half, s.cDecimals)
	suppliedText, _ := ops.FormatUnits(supplied, s.cDecimals)
	priceText, _ = ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ = ops.FormatUnits(fee, s.nd)
	s.T().Logf("\twithdrew %s %s through the Taker, supply now %s %s, withdraw allowance left %s (share rounding can leave 1 wei)", halfText, s.cSymbol, suppliedText, s.cSymbol, allowance)
	s.T().Logf("\t\tsimulated shares %s amount %s", sim.Shares, sim.Amount)
	s.T().Logf("\t\tWithdrawOnBehalfOf(spoke %s, caller %s, onBehalfOf %s, reserve %s, shares %s, amount %s)", events[0].Spoke, events[0].Caller, events[0].OnBehalfOf, events[0].ReserveID, events[0].WithdrawnShares, events[0].WithdrawnAmount)
	s.T().Logf("\t\tWithdraw(caller %s, user %s, shares %s, amount %s)", withdraws[0].Caller, withdraws[0].User, withdraws[0].WithdrawnShares, withdraws[0].WithdrawnAmount)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s, %d logs", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol, len(receipt.Logs))
}

func (s *TakerPositionManagerSuite) Test12RenounceAllowances() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	s.T().Logf("[Step 7] Raise both allowances by signed permits and renounce them as the spender")
	domain := NewTakerPositionManagerDomain(big.NewInt(int64(s.ChainID)), s.manager)
	nonce, err := s.pm.GetNonces(ctx, nil, NewKeyedNonceRequest(s.manager, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	withdrawPermit := NewWithdrawPermit(s.spoke, s.cID, s.actor, s.actor, MaxAmount(), nonce, big.NewInt(time.Now().Add(time.Hour).Unix()))
	sig, err := withdrawPermit.Sign(domain, s.key)
	s.Require().NoError(err)
	signed, err := s.pm.ApproveWithdrawWithSig(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewApproveWithdrawWithSigRequest(s.manager, withdrawPermit, sig.LegacyBytes()))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approveWithdrawWithSig reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "taker approveWithdrawWithSig", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	withdrawApprovals, err := ExtractWithdrawApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawApprovals, 1)
	s.Require().True(withdrawApprovals[0].Owner.Equal(s.actor))
	s.Require().True(withdrawApprovals[0].Spender.Equal(s.actor))
	s.Require().Zero(MaxAmount().Cmp(withdrawApprovals[0].Amount))
	allowance, err := s.pm.GetWithdrawAllowance(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewTakerAllowanceRequest(s.manager, s.spoke, s.cID, s.actor, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(MaxAmount().Cmp(allowance))
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("\twithdraw allowance from the actor to itself on reserve %s now %s", s.cID, allowance)
	s.T().Logf("\t\tWithdrawApproval(spoke %s, owner %s, spender %s, reserve %s, amount %s)", withdrawApprovals[0].Spoke, withdrawApprovals[0].Owner, withdrawApprovals[0].Spender, withdrawApprovals[0].ReserveID, withdrawApprovals[0].Amount)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
	signed, err = s.pm.RenounceWithdrawAllowance(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewRenounceWithdrawAllowanceRequest(s.manager, s.spoke, s.cID, s.actor))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "renounceWithdrawAllowance reverted")
	fee = new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "taker renounceWithdrawAllowance", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	withdrawApprovals, err = ExtractWithdrawApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawApprovals, 1)
	s.Require().Zero(withdrawApprovals[0].Amount.Sign())
	allowance, err = s.pm.GetWithdrawAllowance(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewTakerAllowanceRequest(s.manager, s.spoke, s.cID, s.actor, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Sign())
	priceText, _ = ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ = ops.FormatUnits(fee, s.nd)
	s.T().Logf("\trenounced: withdraw allowance now %s", allowance)
	s.T().Logf("\t\tWithdrawApproval(spoke %s, owner %s, spender %s, reserve %s, amount %s)", withdrawApprovals[0].Spoke, withdrawApprovals[0].Owner, withdrawApprovals[0].Spender, withdrawApprovals[0].ReserveID, withdrawApprovals[0].Amount)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
	nonce, err = s.pm.GetNonces(ctx, nil, NewKeyedNonceRequest(s.manager, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	borrowPermit := NewBorrowPermit(s.spoke, s.bID, s.actor, s.actor, big.NewInt(1), nonce, big.NewInt(time.Now().Add(time.Hour).Unix()))
	sig, err = borrowPermit.Sign(domain, s.key)
	s.Require().NoError(err)
	signed, err = s.pm.ApproveBorrowWithSig(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewApproveBorrowWithSigRequest(s.manager, borrowPermit, sig.LegacyBytes()))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approveBorrowWithSig reverted")
	fee = new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "taker approveBorrowWithSig", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	borrowApprovals, err := ExtractBorrowApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(borrowApprovals, 1)
	s.Require().True(borrowApprovals[0].Owner.Equal(s.actor))
	s.Require().True(borrowApprovals[0].Spender.Equal(s.actor))
	s.Require().Zero(big.NewInt(1).Cmp(borrowApprovals[0].Amount))
	allowance, err = s.pm.GetBorrowAllowance(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewTakerAllowanceRequest(s.manager, s.spoke, s.bID, s.actor, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(big.NewInt(1).Cmp(allowance))
	priceText, _ = ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ = ops.FormatUnits(fee, s.nd)
	s.T().Logf("\tborrow allowance from the actor to itself on reserve %s now %s", s.bID, allowance)
	s.T().Logf("\t\tBorrowApproval(spoke %s, owner %s, spender %s, reserve %s, amount %s)", borrowApprovals[0].Spoke, borrowApprovals[0].Owner, borrowApprovals[0].Spender, borrowApprovals[0].ReserveID, borrowApprovals[0].Amount)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
	signed, err = s.pm.RenounceBorrowAllowance(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewRenounceBorrowAllowanceRequest(s.manager, s.spoke, s.bID, s.actor))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "renounceBorrowAllowance reverted")
	fee = new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "taker renounceBorrowAllowance", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	borrowApprovals, err = ExtractBorrowApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(borrowApprovals, 1)
	s.Require().Zero(borrowApprovals[0].Amount.Sign())
	allowance, err = s.pm.GetBorrowAllowance(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewTakerAllowanceRequest(s.manager, s.spoke, s.bID, s.actor, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Sign())
	priceText, _ = ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ = ops.FormatUnits(fee, s.nd)
	s.T().Logf("\trenounced: borrow allowance now %s", allowance)
	s.T().Logf("\t\tBorrowApproval(spoke %s, owner %s, spender %s, reserve %s, amount %s)", borrowApprovals[0].Spoke, borrowApprovals[0].Owner, borrowApprovals[0].Spender, borrowApprovals[0].ReserveID, borrowApprovals[0].Amount)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *TakerPositionManagerSuite) Test13CloseAndRevoke() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	s.T().Logf("[Step 8] Collateral off, withdraw the rest and revoke the Taker")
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
	s.txs = append(s.txs, spokeTx{Step: "revoke Taker", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	is, err := s.sp.IsPositionManager(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewIsPositionManagerRequest(s.spoke, s.actor, s.manager))
	s.Require().NoError(err)
	s.Require().False(is)
	priceText, _ = ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ = ops.FormatUnits(fee, s.nd)
	s.T().Logf("\tisPositionManager(actor, Taker) = %t", is)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *TakerPositionManagerSuite) TearDownSuite() {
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
	for _, id := range []*big.Int{s.cID, s.bID} {
		withdraw, err := s.pm.GetWithdrawAllowance(ctx, nil, NewTakerAllowanceRequest(s.manager, s.spoke, id, s.actor, s.actor))
		if err == nil && withdraw.Sign() > 0 {
			signed, err := s.pm.ApproveWithdraw(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewApproveWithdrawRequest(s.manager, s.spoke, id, s.actor, big.NewInt(0)))
			if err == nil {
				hash, _ := signed.Hash()
				receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
				err = waitErr
				if waitErr == nil {
					s.txs = append(s.txs, spokeTx{Step: "cleanup withdraw allowance", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
				}
			}
			s.T().Logf("\treset withdraw allowance on reserve %s (was %s): err %v", id, withdraw, err)
		}
		borrow, err := s.pm.GetBorrowAllowance(ctx, nil, NewTakerAllowanceRequest(s.manager, s.spoke, id, s.actor, s.actor))
		if err == nil && borrow.Sign() > 0 {
			signed, err := s.pm.ApproveBorrow(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewApproveBorrowRequest(s.manager, s.spoke, id, s.actor, big.NewInt(0)))
			if err == nil {
				hash, _ := signed.Hash()
				receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
				err = waitErr
				if waitErr == nil {
					s.txs = append(s.txs, spokeTx{Step: "cleanup borrow allowance", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
				}
			}
			s.T().Logf("\treset borrow allowance on reserve %s (was %s): err %v", id, borrow, err)
		}
	}
	approved, err := s.sp.IsPositionManager(ctx, nil, NewIsPositionManagerRequest(s.spoke, s.actor, s.manager))
	if err == nil && approved {
		signed, err := s.sp.SetUserPositionManager(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetUserPositionManagerRequest(s.spoke, s.manager, false))
		if err == nil {
			hash, _ := signed.Hash()
			receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
			err = waitErr
			if waitErr == nil {
				s.txs = append(s.txs, spokeTx{Step: "cleanup revoke Taker", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
			}
		}
		s.T().Logf("\trevoke Taker: err %v", err)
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
