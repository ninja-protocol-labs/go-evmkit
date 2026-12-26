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

type SignatureGatewaySuite struct {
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
	CollateralID        int64
	CollateralAmount    string
	BorrowID            int64
	BorrowAmount        string
	Wrap                bool
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration

	client      rpc.Client
	g           *SignatureGateway
	sp          *Spoke
	erc         *erc20.ERC20
	w           *weth.WETH
	gateway     *types.Address
	domain      *eip712.Domain
	opts        *bind.CallOptions
	stranger    *types.Address
	strangerKey *types.PrivateKey
	rich        *rpc.StateOverride

	spokes     []*types.Address
	registered []bool

	key         core.Signer
	actor       *types.Address
	relayerKey  *types.PrivateKey
	relayer     *types.Address
	spokeDomain *eip712.Domain
	spoke       *types.Address
	cID         *big.Int
	bID         *big.Int
	collateral  *Reserve
	borrow      *Reserve
	cAmount     *big.Int
	bAmount     *big.Int
	cSymbol     string
	bSymbol     string
	cDecimals   uint8
	bDecimals   uint8
	nd          uint8

	startNative *big.Int
	startC      *big.Int
	startB      *big.Int
	leftover    *big.Int
	funded      *big.Int
	swept       *big.Int

	txs       []spokeTx
	wrapped   *big.Int
	unwrapped *big.Int
	supplied  *big.Int
	withdrawn *big.Int
	borrowed  *big.Int
	repaid    *big.Int
}

func TestSignatureGatewaySuite(t *testing.T) {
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
		if d.SignatureGateway == "" {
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
			suite.Run(t, &SignatureGatewaySuite{
				RPCURL:              c.RPCURL,
				GatewayHex:          d.SignatureGateway,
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
		t.Skip("testenv: no Aave V4 SignatureGateway configured for this network")
	}
}

func (s *SignatureGatewaySuite) SetupSuite() {
	ctx := s.T().Context()
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.g = NewSignatureGateway(s.client)
	s.sp = NewSpoke(s.client)
	s.erc = erc20.New(s.client)
	s.w = weth.New(s.client)
	s.gateway = types.MustNewAddressFromHex(s.GatewayHex)
	s.domain = NewSignatureGatewayDomain(big.NewInt(int64(s.ChainID)), s.gateway)
	s.nd = uint8(s.NativeDecimals)

	var head string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHBlockNumber("1", &head)))
	s.opts = bind.NewCallOptions().WithBlock(head)
	n, err := strconv.ParseUint(head, 0, 64)
	s.Require().NoError(err)

	s.strangerKey, err = types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.stranger = core.PubkeyToAddress(s.strangerKey.PublicKey())
	s.rich = rpc.NewStateOverride().WithBalance(s.stranger, new(big.Int).Exp(big.NewInt(10), big.NewInt(24), nil))

	s.T().Logf("==================== Aave V4 SignatureGateway: %s ====================", s.Label)
	s.T().Logf("Chain %d, SignatureGateway %s, %d spokes at block %d", s.ChainID, s.gateway, len(s.SpokeHexes), n)
	for i, h := range s.SpokeHexes {
		spoke := types.MustNewAddressFromHex(h)
		registered, err := s.g.IsSpokeRegistered(ctx, s.opts, NewIsSpokeRegisteredRequest(s.gateway, spoke))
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
	s.spokeDomain = NewSpokeDomain(big.NewInt(int64(s.ChainID)), s.spoke)
	s.wrapped, s.unwrapped = big.NewInt(0), big.NewInt(0)
	s.supplied, s.withdrawn = big.NewInt(0), big.NewInt(0)
	s.borrowed, s.repaid = big.NewInt(0), big.NewInt(0)
	s.funded, s.swept = big.NewInt(0), big.NewInt(0)
	s.cID, s.bID = big.NewInt(s.CollateralID), big.NewInt(s.BorrowID)

	key, err := types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.key = key
	s.actor = core.PubkeyToAddress(key.PublicKey())
	s.relayerKey, err = types.NewPrivateKeyFromBytes(core.Keccak256(append(key.Bytes(), []byte("aavev4 signature gateway relayer")...)).Bytes())
	s.Require().NoError(err)
	s.relayer = core.PubkeyToAddress(s.relayerKey.PublicKey())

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

	active, err := s.sp.IsPositionManagerActive(ctx, nil, NewIsPositionManagerActiveRequest(s.spoke, s.gateway))
	s.Require().NoError(err)
	s.Require().True(active, "SignatureGateway is not an active position manager on %s", s.spoke)
	approved, err := s.sp.IsPositionManager(ctx, nil, NewIsPositionManagerRequest(s.spoke, s.actor, s.gateway))
	s.Require().NoError(err)
	s.Require().False(approved, "SignatureGateway is still approved as the actor's position manager")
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

	var priceHex, relayerHex string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGasPrice("price", &priceHex)))
	price, err := encoding.Hex.DecodeBig(priceHex)
	s.Require().NoError(err)
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("relayer", s.relayer.String(), rpc.BlockTagLatest, &relayerHex)))
	s.leftover, err = encoding.Hex.DecodeBig(relayerHex)
	s.Require().NoError(err)
	budget := new(big.Int).Mul(price, big.NewInt(8_000_000))
	if s.leftover.Cmp(budget) < 0 {
		fund := new(big.Int).Sub(budget, s.leftover)
		hash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), tx.NewDynamicFeeTxConfigurator(s.actor, s.relayer, fund, nil), s.key)
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "relayer funding reverted")
		fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
		s.txs = append(s.txs, spokeTx{Step: "fund relayer", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})
		s.funded.Add(s.funded, fund)
	}

	cText, _ := ops.FormatUnits(s.cAmount, s.cDecimals)
	bText, _ := ops.FormatUnits(s.bAmount, s.bDecimals)
	nativeText, _ := ops.FormatUnits(s.startNative, s.nd)
	startCText, _ := ops.FormatUnits(s.startC, s.cDecimals)
	startBText, _ := ops.FormatUnits(s.startB, s.bDecimals)
	leftoverText, _ := ops.FormatUnits(s.leftover, s.nd)
	fundedText, _ := ops.FormatUnits(s.funded, s.nd)
	s.T().Logf("Write on %s %s, actor %s signs every intent, helper relayer %s sends them", s.WriteSpoke, s.spoke, s.actor, s.relayer)
	s.T().Logf("Relayer: derived from the actor key, held %s %s from an earlier run, funded %s %s for gas, swept back at the end", leftoverText, s.NativeSymbol, fundedText, s.NativeSymbol)
	s.T().Logf("Plan: approve the gateway by signature, supply %s %s (reserve %d), collateral on, borrow %s %s (reserve %d), refresh premium and config, repay, collateral off, withdraw, burn a nonce, revoke, all through signed intents", cText, s.cSymbol, s.CollateralID, bText, s.bSymbol, s.BorrowID)
	if s.Wrap {
		s.T().Logf("Plan: wrap %s %s into %s first and unwrap everything at the end", cText, s.NativeSymbol, s.cSymbol)
	}
	s.T().Logf("Start balances")
	s.T().Logf("\t%-8s %s (native)", s.NativeSymbol, nativeText)
	s.T().Logf("\t%-8s %s (%s)", s.cSymbol, startCText, s.collateral.Underlying)
	s.T().Logf("\t%-8s %s (%s)", s.bSymbol, startBText, s.borrow.Underlying)
}

func (s *SignatureGatewaySuite) Test01SpokesRegistered() {
	ctx := s.T().Context()
	count := 0
	s.T().Logf("SignatureGateway %s Test01SpokesRegistered Result", s.gateway)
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

func (s *SignatureGatewaySuite) Test02RescueGuardian() {
	guardian, err := s.g.GetRescueGuardian(s.T().Context(), s.opts, NewPositionManagerRequest(s.gateway))
	s.Require().NoError(err)
	s.Require().False(guardian.IsZero())

	s.T().Logf("SignatureGateway %s Test02RescueGuardian Result", s.gateway)
	s.T().Logf("\trescue guardian %s", guardian)
}

func (s *SignatureGatewaySuite) Test03DomainTypehashesAndNonces() {
	ctx := s.T().Context()
	req := NewPositionManagerRequest(s.gateway)

	sep, err := s.g.GetDomainSeparator(ctx, s.opts, req)
	s.Require().NoError(err)
	local, err := eip712.DomainSeparator(s.domain)
	s.Require().NoError(err)
	s.Require().True(local.Equal(sep), "domain separator %s, Go computes %s", sep, local)
	onchain, err := s.g.EIP712Domain(ctx, s.opts, erc5267.NewEIP712DomainRequest(s.gateway))
	s.Require().NoError(err)
	s.Require().Equal(byte(0x0f), onchain.Fields)
	s.Require().Equal("SignatureGateway", onchain.Name)
	s.Require().Equal("1", onchain.Version)
	s.Require().Zero(big.NewInt(int64(s.ChainID)).Cmp(onchain.ChainID))
	s.Require().True(onchain.VerifyingContract.Equal(s.gateway))
	reported, err := onchain.Domain()
	s.Require().NoError(err)
	reportedSep, err := eip712.DomainSeparator(reported)
	s.Require().NoError(err)
	s.Require().True(reportedSep.Equal(sep))

	s.T().Logf("SignatureGateway %s Test03DomainTypehashesAndNonces Result", s.gateway)
	s.T().Logf("\tDOMAIN_SEPARATOR %s = Go (\"%s\", \"%s\", chain %d, %s), eip712Domain fields 0x%02x", sep, onchain.Name, onchain.Version, s.ChainID, onchain.VerifyingContract, onchain.Fields)
	for _, tc := range []struct {
		name  string
		read  func() (*types.Hash, error)
		local *types.Hash
	}{
		{"SUPPLY_TYPEHASH", func() (*types.Hash, error) { return s.g.GetSupplyTypehash(ctx, s.opts, req) }, supplyIntentTypes.TypeHash("Supply")},
		{"WITHDRAW_TYPEHASH", func() (*types.Hash, error) { return s.g.GetWithdrawTypehash(ctx, s.opts, req) }, withdrawIntentTypes.TypeHash("Withdraw")},
		{"BORROW_TYPEHASH", func() (*types.Hash, error) { return s.g.GetBorrowTypehash(ctx, s.opts, req) }, borrowIntentTypes.TypeHash("Borrow")},
		{"REPAY_TYPEHASH", func() (*types.Hash, error) { return s.g.GetRepayTypehash(ctx, s.opts, req) }, repayIntentTypes.TypeHash("Repay")},
		{"SET_USING_AS_COLLATERAL_TYPEHASH", func() (*types.Hash, error) { return s.g.GetSetUsingAsCollateralTypehash(ctx, s.opts, req) }, setUsingAsCollateralIntentTypes.TypeHash("SetUsingAsCollateral")},
		{"UPDATE_USER_RISK_PREMIUM_TYPEHASH", func() (*types.Hash, error) { return s.g.GetUpdateUserRiskPremiumTypehash(ctx, s.opts, req) }, updateUserRiskPremiumIntentTypes.TypeHash("UpdateUserRiskPremium")},
		{"UPDATE_USER_DYNAMIC_CONFIG_TYPEHASH", func() (*types.Hash, error) { return s.g.GetUpdateUserDynamicConfigTypehash(ctx, s.opts, req) }, updateUserDynamicConfigIntentTypes.TypeHash("UpdateUserDynamicConfig")},
	} {
		h, err := tc.read()
		s.Require().NoError(err, tc.name)
		s.Require().True(tc.local.Equal(h), "%s on chain %s, Go %s", tc.name, h, tc.local)
		s.T().Logf("\t%-36s %s = Go", tc.name, h)
	}

	for _, k := range []int64{0, 5} {
		n, err := s.g.GetNonces(ctx, s.opts, NewKeyedNonceRequest(s.gateway, s.stranger, big.NewInt(k)))
		s.Require().NoError(err)
		want, err := PackKeyNonce(big.NewInt(k), 0)
		s.Require().NoError(err)
		s.Require().Zero(want.Cmp(n))
		key, seq, err := UnpackKeyNonce(n)
		s.Require().NoError(err)
		s.T().Logf("\tnonces(random %s, key %d) = %s (key %s seq %d)", s.stranger, k, n, key, seq)
	}
}

func (s *SignatureGatewaySuite) Test04RevertsMapToSentinels() {
	ctx := s.T().Context()
	opts := bind.NewCallOptions().WithFrom(s.stranger).WithBlock(s.opts.Block).WithStateOverride(s.rich)
	spoke := s.stranger
	for i := range s.spokes {
		if s.registered[i] {
			spoke = s.spokes[i]
			break
		}
	}
	s.Require().False(spoke.Equal(s.stranger), "no registered spoke")
	zero := big.NewInt(0)
	one := big.NewInt(1)
	nonce, err := PackKeyNonce(zero, 0)
	s.Require().NoError(err)
	later := big.NewInt(time.Now().Add(time.Hour).Unix())
	past := big.NewInt(time.Now().Add(-time.Hour).Unix())

	s.T().Logf("SignatureGateway %s Test04RevertsMapToSentinels Result", s.gateway)
	unregistered := NewWithdrawIntent(s.stranger, zero, one, s.stranger, nonce, later)
	sig, err := unregistered.Sign(s.domain, s.strangerKey)
	s.Require().NoError(err)
	out, err := s.g.CallWithdrawWithSig(ctx, opts, NewWithdrawWithSigRequest(s.gateway, unregistered, sig.LegacyBytes()))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, ErrSpokeNotRegistered)
	s.T().Logf("\twithdraw intent on unregistered spoke %s -> %v", s.stranger, err)

	intent := NewWithdrawIntent(spoke, zero, one, s.stranger, nonce, later)
	garbage := make([]byte, 65)
	for i := range garbage {
		garbage[i] = 0x11
	}
	out, err = s.g.CallWithdrawWithSig(ctx, opts, NewWithdrawWithSigRequest(s.gateway, intent, garbage))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, ErrInvalidSignature)
	s.T().Logf("\twithdraw intent with a garbage signature -> %v", err)

	wrongKey, err := intent.Sign(NewSignatureGatewayDomain(big.NewInt(int64(s.ChainID)+1), s.gateway), s.strangerKey)
	s.Require().NoError(err)
	out, err = s.g.CallWithdrawWithSig(ctx, opts, NewWithdrawWithSigRequest(s.gateway, intent, wrongKey.LegacyBytes()))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, ErrInvalidSignature)
	s.T().Logf("\twithdraw intent signed for chain %d -> %v", s.ChainID+1, err)

	expired := NewBorrowIntent(spoke, zero, one, s.stranger, nonce, past)
	sig, err = expired.Sign(s.domain, s.strangerKey)
	s.Require().NoError(err)
	out, err = s.g.CallBorrowWithSig(ctx, opts, NewBorrowWithSigRequest(s.gateway, expired, sig.LegacyBytes()))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, ErrInvalidSignature)
	s.T().Logf("\tvalid borrow signature, deadline %s an hour ago -> %v", past, err)

	ahead, err := PackKeyNonce(zero, 1)
	s.Require().NoError(err)
	skipped := NewRepayIntent(spoke, zero, one, s.stranger, ahead, later)
	sig, err = skipped.Sign(s.domain, s.strangerKey)
	s.Require().NoError(err)
	out, err = s.g.CallRepayWithSig(ctx, opts, NewRepayWithSigRequest(s.gateway, skipped, sig.LegacyBytes()))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, ErrInvalidAccountNonce)
	s.T().Logf("\tvalid repay signature with nonce seq 1 while seq 0 is due -> %v", err)

	sig, err = intent.Sign(s.domain, s.strangerKey)
	s.Require().NoError(err)
	out, err = s.g.CallWithdrawWithSig(ctx, opts, NewWithdrawWithSigRequest(s.gateway, intent, sig.LegacyBytes()))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, ErrUnauthorized)
	s.T().Logf("\tfully valid withdraw intent while the gateway is not the signer's position manager -> %v", err)
}

func (s *SignatureGatewaySuite) Test05ApproveGatewayWithSig() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	nonce, err := s.sp.GetNonces(ctx, nil, NewKeyedNonceRequest(s.spoke, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	intent := NewSetUserPositionManagersIntent(s.actor, []*PositionManagerUpdate{NewPositionManagerUpdate(s.gateway, true)}, nonce, deadline)
	sig, err := intent.Sign(s.spokeDomain, s.key)
	s.Require().NoError(err)

	signed, err := s.g.SetSelfAsUserPositionManagerWithSig(ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetSelfAsUserPositionManagerWithSigRequest(s.gateway, s.spoke, s.actor, true, nonce, deadline, sig.LegacyBytes()))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setSelfAsUserPositionManagerWithSig reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "relay setSelf approve", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	events, err := ExtractSetUserPositionManagers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].User.Equal(s.actor))
	s.Require().True(events[0].PositionManager.Equal(s.gateway))
	s.Require().Equal(true, events[0].Approve)
	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	is, err := s.sp.IsPositionManager(ctx, opts, NewIsPositionManagerRequest(s.spoke, s.actor, s.gateway))
	s.Require().NoError(err)
	s.Require().Equal(true, is)
	next, err := s.sp.GetNonces(ctx, opts, NewKeyedNonceRequest(s.spoke, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(1)).Cmp(next))

	digest, err := intent.Hash(s.spokeDomain)
	s.Require().NoError(err)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 1] The actor signs a Spoke SetUserPositionManagers intent, the relayer submits it through the gateway")
	s.T().Logf("\tisPositionManager(actor, gateway) = %t, spoke nonce %s -> %s", is, nonce, next)
	s.T().Logf("\t\tdigest %s, deadline %s", digest, deadline)
	s.T().Logf("\t\tSetUserPositionManager(user %s, manager %s, approve %t)", events[0].User, events[0].PositionManager, events[0].Approve)
	s.T().Logf("\t\ttx %s from relayer, block %d gas %d x %s gwei = %s %s, %d logs", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol, len(receipt.Logs))
}

func (s *SignatureGatewaySuite) Test06WrapAndApprove() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	s.T().Logf("[Step 2] Wrap and approve the gateway to pull the collateral (ERC-20 approve needs the actor itself)")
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
	signed, err := s.erc.Approve(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), erc20.NewApproveRequest(s.collateral.Underlying, s.gateway, s.cAmount))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approve reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "approve " + s.cSymbol + " to gateway", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	allowance, err := s.erc.Allowance(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewAllowanceRequest(s.collateral.Underlying, s.actor, s.gateway))
	s.Require().NoError(err)
	s.Require().Zero(s.cAmount.Cmp(allowance))
	amountText, _ := ops.FormatUnits(s.cAmount, s.cDecimals)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("\tapproved gateway %s for %s %s, allowance read back %s", s.gateway, amountText, s.cSymbol, allowance)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *SignatureGatewaySuite) Test07SupplyWithSig() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	nonce, err := s.g.GetNonces(ctx, nil, NewKeyedNonceRequest(s.gateway, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	intent := NewSupplyIntent(s.spoke, s.cID, s.cAmount, s.actor, nonce, big.NewInt(time.Now().Add(time.Hour).Unix()))
	sig, err := intent.Sign(s.domain, s.key)
	s.Require().NoError(err)
	req := NewSupplyWithSigRequest(s.gateway, intent, sig.LegacyBytes())
	sim, err := s.g.CallSupplyWithSig(ctx, bind.NewCallOptions().WithFrom(s.relayer), req)
	s.Require().NoError(err)
	s.Require().Zero(s.cAmount.Cmp(sim.Amount))
	before, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.collateral.Underlying, s.actor))
	s.Require().NoError(err)

	signed, err := s.g.SupplyWithSig(ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "supplyWithSig reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "relay supplyWithSig", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	supplies, err := ExtractSupplies(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(supplies, 1)
	s.Require().True(supplies[0].Caller.Equal(s.gateway))
	s.Require().True(supplies[0].User.Equal(s.actor))
	s.Require().Zero(s.cAmount.Cmp(supplies[0].SuppliedAmount))
	s.supplied.Add(s.supplied, supplies[0].SuppliedAmount)
	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	after, err := s.erc.BalanceOf(ctx, opts, erc20.NewBalanceOfRequest(s.collateral.Underlying, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(before, after).Cmp(s.cAmount))
	allowance, err := s.erc.Allowance(ctx, opts, erc20.NewAllowanceRequest(s.collateral.Underlying, s.actor, s.gateway))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Sign())
	supplied, err := s.sp.GetUserSuppliedAssets(ctx, opts, NewSpokeUserReserveRequest(s.spoke, s.cID, s.actor))
	s.Require().NoError(err)
	next, err := s.g.GetNonces(ctx, opts, NewKeyedNonceRequest(s.gateway, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(1)).Cmp(next))

	cText, _ := ops.FormatUnits(s.cAmount, s.cDecimals)
	suppliedText, _ := ops.FormatUnits(supplied, s.cDecimals)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 3] Supply %s %s from the actor's wallet by a signed intent", cText, s.cSymbol)
	s.T().Logf("\tposition now %s %s, gateway allowance %s, gateway nonce %s -> %s", suppliedText, s.cSymbol, allowance, nonce, next)
	s.T().Logf("\t\tsimulated shares %s amount %s", sim.Shares, sim.Amount)
	s.T().Logf("\t\tSupply(caller %s, user %s, shares %s, amount %s)", supplies[0].Caller, supplies[0].User, supplies[0].SuppliedShares, supplies[0].SuppliedAmount)
	s.T().Logf("\t\ttx %s from relayer, block %d gas %d x %s gwei = %s %s, %d logs", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol, len(receipt.Logs))
}

func (s *SignatureGatewaySuite) Test08SetUsingAsCollateralWithSig() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	nonce, err := s.g.GetNonces(ctx, nil, NewKeyedNonceRequest(s.gateway, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	intent := NewSetUsingAsCollateralIntent(s.spoke, s.cID, true, s.actor, nonce, big.NewInt(time.Now().Add(time.Hour).Unix()))
	sig, err := intent.Sign(s.domain, s.key)
	s.Require().NoError(err)

	signed, err := s.g.SetUsingAsCollateralWithSig(ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetUsingAsCollateralWithSigRequest(s.gateway, intent, sig.LegacyBytes()))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setUsingAsCollateralWithSig reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "relay collateral on", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	collaterals, err := ExtractSetUsingAsCollaterals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(collaterals, 1)
	s.Require().True(collaterals[0].Caller.Equal(s.gateway))
	s.Require().True(collaterals[0].User.Equal(s.actor))
	s.Require().Equal(true, collaterals[0].UsingAsCollateral)
	status, err := s.sp.GetUserReserveStatus(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewSpokeUserReserveRequest(s.spoke, s.cID, s.actor))
	s.Require().NoError(err)
	s.Require().Equal(true, status.UsingAsCollateral)

	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 4] Turn the collateral flag on by a signed intent")
	s.T().Logf("\tcollateral flag on %s now %t", s.cSymbol, status.UsingAsCollateral)
	s.T().Logf("\t\tSetUsingAsCollateral(caller %s, user %s, using %t)", collaterals[0].Caller, collaterals[0].User, collaterals[0].UsingAsCollateral)
	s.T().Logf("\t\ttx %s from relayer, block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *SignatureGatewaySuite) Test09BorrowWithSigReplayAndExpiry() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	nonce, err := s.g.GetNonces(ctx, nil, NewKeyedNonceRequest(s.gateway, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	expired := NewBorrowIntent(s.spoke, s.bID, s.bAmount, s.actor, nonce, big.NewInt(time.Now().Add(-time.Minute).Unix()))
	stale, err := expired.Sign(s.domain, s.key)
	s.Require().NoError(err)
	_, expiredErr := s.g.CallBorrowWithSig(ctx, bind.NewCallOptions().WithFrom(s.relayer), NewBorrowWithSigRequest(s.gateway, expired, stale.LegacyBytes()))
	s.Require().ErrorIs(expiredErr, ErrInvalidSignature)

	intent := NewBorrowIntent(s.spoke, s.bID, s.bAmount, s.actor, nonce, big.NewInt(time.Now().Add(time.Hour).Unix()))
	sig, err := intent.Sign(s.domain, s.key)
	s.Require().NoError(err)
	req := NewBorrowWithSigRequest(s.gateway, intent, sig.LegacyBytes())
	sim, err := s.g.CallBorrowWithSig(ctx, bind.NewCallOptions().WithFrom(s.relayer), req)
	s.Require().NoError(err)
	s.Require().Zero(s.bAmount.Cmp(sim.Amount))
	before, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.borrow.Underlying, s.actor))
	s.Require().NoError(err)

	signed, err := s.g.BorrowWithSig(ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "borrowWithSig reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "relay borrowWithSig", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	borrows, err := ExtractBorrows(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(borrows, 1)
	s.Require().True(borrows[0].Caller.Equal(s.gateway))
	s.Require().True(borrows[0].User.Equal(s.actor))
	s.borrowed.Add(s.borrowed, borrows[0].DrawnAmount)
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	received := big.NewInt(0)
	for i := range transfers {
		if transfers[i].Contract.Equal(s.borrow.Underlying) && transfers[i].From.Equal(s.gateway) && transfers[i].To.Equal(s.actor) {
			received.Add(received, transfers[i].Value)
		}
	}
	s.Require().Zero(s.bAmount.Cmp(received))
	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	after, err := s.erc.BalanceOf(ctx, opts, erc20.NewBalanceOfRequest(s.borrow.Underlying, s.actor))
	s.Require().NoError(err)
	debt, err := s.sp.GetUserTotalDebt(ctx, opts, NewSpokeUserReserveRequest(s.spoke, s.bID, s.actor))
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(debt.Cmp(s.bAmount), 0)
	data, err := s.sp.GetUserAccountData(ctx, opts, NewSpokeUserRequest(s.spoke, s.actor))
	s.Require().NoError(err)

	_, replayErr := s.g.CallBorrowWithSig(ctx, bind.NewCallOptions().WithFrom(s.relayer), req)
	s.Require().ErrorIs(replayErr, ErrInvalidAccountNonce)

	bText, _ := ops.FormatUnits(s.bAmount, s.bDecimals)
	debtText, _ := ops.FormatUnits(debt, s.bDecimals)
	hfText, _ := ops.FormatUnits(data.HealthFactor, 18)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 5] Borrow %s %s by a signed intent, then replay it and try an expired one", bText, s.bSymbol)
	s.T().Logf("\taccount: debt %s %s, health factor %s, actor %s balance %s -> %s", debtText, s.bSymbol, hfText, s.bSymbol, before, after)
	s.T().Logf("\t\texpired intent (deadline a minute ago) before the send -> %v", expiredErr)
	s.T().Logf("\t\treplay of the mined intent -> %v", replayErr)
	s.T().Logf("\t\tsimulated shares %s amount %s", sim.Shares, sim.Amount)
	s.T().Logf("\t\tBorrow(caller %s, user %s, drawn shares %s, drawn amount %s), %s %s moved gateway -> actor", borrows[0].Caller, borrows[0].User, borrows[0].DrawnShares, borrows[0].DrawnAmount, received, s.bSymbol)
	s.T().Logf("\t\ttx %s from relayer, block %d gas %d x %s gwei = %s %s, %d logs", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol, len(receipt.Logs))
}

func (s *SignatureGatewaySuite) Test10RefreshWithSig() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	s.T().Logf("[Step 6] Refresh the actor's risk premium and dynamic config by signed intents")
	nonce, err := s.g.GetNonces(ctx, nil, NewKeyedNonceRequest(s.gateway, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	premium := NewUpdateUserRiskPremiumIntent(s.spoke, s.actor, nonce, big.NewInt(time.Now().Add(time.Hour).Unix()))
	sig, err := premium.Sign(s.domain, s.key)
	s.Require().NoError(err)
	signed, err := s.g.UpdateUserRiskPremiumWithSig(ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewUpdateUserRiskPremiumWithSigRequest(s.gateway, premium, sig.LegacyBytes()))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "updateUserRiskPremiumWithSig reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "relay updateUserRiskPremium", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})
	next, err := s.g.GetNonces(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewKeyedNonceRequest(s.gateway, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(1)).Cmp(next))
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("\tupdateUserRiskPremiumWithSig mined with %d logs, gateway nonce %s -> %s", len(receipt.Logs), nonce, next)
	s.T().Logf("\t\ttx %s from relayer, block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)

	config := NewUpdateUserDynamicConfigIntent(s.spoke, s.actor, next, big.NewInt(time.Now().Add(time.Hour).Unix()))
	sig, err = config.Sign(s.domain, s.key)
	s.Require().NoError(err)
	signed, err = s.g.UpdateUserDynamicConfigWithSig(ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewUpdateUserDynamicConfigWithSigRequest(s.gateway, config, sig.LegacyBytes()))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "updateUserDynamicConfigWithSig reverted")
	fee = new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "relay updateUserDynamicConfig", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})
	last, err := s.g.GetNonces(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewKeyedNonceRequest(s.gateway, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(next, big.NewInt(1)).Cmp(last))
	priceText, _ = ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ = ops.FormatUnits(fee, s.nd)
	s.T().Logf("\tupdateUserDynamicConfigWithSig mined with %d logs, gateway nonce %s -> %s", len(receipt.Logs), next, last)
	s.T().Logf("\t\ttx %s from relayer, block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *SignatureGatewaySuite) Test11RepayWithSig() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	debt, err := s.sp.GetUserTotalDebt(ctx, nil, NewSpokeUserReserveRequest(s.spoke, s.bID, s.actor))
	s.Require().NoError(err)
	pay := new(big.Int).Mul(debt, big.NewInt(2))
	s.T().Logf("[Step 7] Approve the gateway for twice the debt and repay it all by a signed max intent")
	signed, err := s.erc.Approve(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), erc20.NewApproveRequest(s.borrow.Underlying, s.gateway, pay))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approve reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "approve " + s.bSymbol + " to gateway", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})
	payText, _ := ops.FormatUnits(pay, s.bDecimals)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("\tapproved gateway for %s %s", payText, s.bSymbol)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)

	nonce, err := s.g.GetNonces(ctx, nil, NewKeyedNonceRequest(s.gateway, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	intent := NewRepayIntent(s.spoke, s.bID, MaxAmount(), s.actor, nonce, big.NewInt(time.Now().Add(time.Hour).Unix()))
	sig, err := intent.Sign(s.domain, s.key)
	s.Require().NoError(err)
	req := NewRepayWithSigRequest(s.gateway, intent, sig.LegacyBytes())
	sim, err := s.g.CallRepayWithSig(ctx, bind.NewCallOptions().WithFrom(s.relayer), req)
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(sim.Amount.Cmp(debt), 0)

	signed, err = s.g.RepayWithSig(ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), req)
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "repayWithSig reverted")
	fee = new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "relay repayWithSig max", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	repays, err := ExtractRepays(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(repays, 1)
	s.Require().True(repays[0].Caller.Equal(s.gateway))
	s.Require().True(repays[0].User.Equal(s.actor))
	s.repaid.Add(s.repaid, repays[0].TotalAmountRepaid)
	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	left, err := s.sp.GetUserTotalDebt(ctx, opts, NewSpokeUserReserveRequest(s.spoke, s.bID, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(left.Sign())
	allowance, err := s.erc.Allowance(ctx, opts, erc20.NewAllowanceRequest(s.borrow.Underlying, s.actor, s.gateway))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(pay, repays[0].TotalAmountRepaid).Cmp(allowance))

	repaidText, _ := ops.FormatUnits(repays[0].TotalAmountRepaid, s.bDecimals)
	priceText, _ = ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ = ops.FormatUnits(fee, s.nd)
	s.T().Logf("\trepaid %s %s (the gateway pulls min(max, debt)), debt now 0, gateway allowance left %s", repaidText, s.bSymbol, allowance)
	s.T().Logf("\t\tsimulated shares %s amount %s", sim.Shares, sim.Amount)
	s.T().Logf("\t\tRepay(caller %s, user %s, drawn shares %s, total repaid %s)", repays[0].Caller, repays[0].User, repays[0].DrawnShares, repays[0].TotalAmountRepaid)
	s.T().Logf("\t\ttx %s from relayer, block %d gas %d x %s gwei = %s %s, %d logs", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol, len(receipt.Logs))
}

func (s *SignatureGatewaySuite) Test12CollateralOffAndWithdrawWithSig() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	s.T().Logf("[Step 8] Collateral off and withdraw everything by signed intents")
	nonce, err := s.g.GetNonces(ctx, nil, NewKeyedNonceRequest(s.gateway, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	off := NewSetUsingAsCollateralIntent(s.spoke, s.cID, false, s.actor, nonce, big.NewInt(time.Now().Add(time.Hour).Unix()))
	sig, err := off.Sign(s.domain, s.key)
	s.Require().NoError(err)
	signed, err := s.g.SetUsingAsCollateralWithSig(ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetUsingAsCollateralWithSigRequest(s.gateway, off, sig.LegacyBytes()))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setUsingAsCollateralWithSig reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "relay collateral off", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})
	collaterals, err := ExtractSetUsingAsCollaterals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(collaterals, 1)
	s.Require().Equal(false, collaterals[0].UsingAsCollateral)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("\tcollateral flag on %s now %t", s.cSymbol, collaterals[0].UsingAsCollateral)
	s.T().Logf("\t\tSetUsingAsCollateral(caller %s, user %s, using %t)", collaterals[0].Caller, collaterals[0].User, collaterals[0].UsingAsCollateral)
	s.T().Logf("\t\ttx %s from relayer, block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)

	intent := NewWithdrawIntent(s.spoke, s.cID, MaxAmount(), s.actor, new(big.Int).Add(nonce, big.NewInt(1)), big.NewInt(time.Now().Add(time.Hour).Unix()))
	sig, err = intent.Sign(s.domain, s.key)
	s.Require().NoError(err)
	req := NewWithdrawWithSigRequest(s.gateway, intent, sig.LegacyBytes())
	open, err := s.sp.GetUserSuppliedAssets(ctx, nil, NewSpokeUserReserveRequest(s.spoke, s.cID, s.actor))
	s.Require().NoError(err)
	sim, err := s.g.CallWithdrawWithSig(ctx, bind.NewCallOptions().WithFrom(s.relayer), req)
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(sim.Amount.Cmp(open), 0)
	before, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.collateral.Underlying, s.actor))
	s.Require().NoError(err)

	signed, err = s.g.WithdrawWithSig(ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), req)
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "withdrawWithSig reverted")
	fee = new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "relay withdrawWithSig max", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	withdraws, err := ExtractWithdraws(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdraws, 1)
	s.Require().True(withdraws[0].Caller.Equal(s.gateway))
	s.Require().True(withdraws[0].User.Equal(s.actor))
	s.withdrawn.Add(s.withdrawn, withdraws[0].WithdrawnAmount)
	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	left, err := s.sp.GetUserSuppliedAssets(ctx, opts, NewSpokeUserReserveRequest(s.spoke, s.cID, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(left.Sign())
	after, err := s.erc.BalanceOf(ctx, opts, erc20.NewBalanceOfRequest(s.collateral.Underlying, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(after, before).Cmp(withdraws[0].WithdrawnAmount))

	withdrawnText, _ := ops.FormatUnits(withdraws[0].WithdrawnAmount, s.cDecimals)
	priceText, _ = ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ = ops.FormatUnits(fee, s.nd)
	s.T().Logf("\twithdrew %s %s to the actor's wallet, supply now 0", withdrawnText, s.cSymbol)
	s.T().Logf("\t\tsimulated shares %s amount %s", sim.Shares, sim.Amount)
	s.T().Logf("\t\tWithdraw(caller %s, user %s, shares %s, amount %s)", withdraws[0].Caller, withdraws[0].User, withdraws[0].WithdrawnShares, withdraws[0].WithdrawnAmount)
	s.T().Logf("\t\ttx %s from relayer, block %d gas %d x %s gwei = %s %s, %d logs", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol, len(receipt.Logs))
}

func (s *SignatureGatewaySuite) Test13UseNonceCancelsIntent() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	key := new(big.Int).SetUint64(uint64(time.Now().Unix()))
	nonce, err := s.g.GetNonces(ctx, nil, NewKeyedNonceRequest(s.gateway, s.actor, key))
	s.Require().NoError(err)
	intent := NewUpdateUserRiskPremiumIntent(s.spoke, s.actor, nonce, big.NewInt(time.Now().Add(time.Hour).Unix()))
	sig, err := intent.Sign(s.domain, s.key)
	s.Require().NoError(err)
	calldata, err := EncodeUpdateUserRiskPremiumWithSig(intent, sig.LegacyBytes())
	s.Require().NoError(err)
	_, err = bind.Call(ctx, s.client, bind.NewCallOptions().WithFrom(s.relayer), s.gateway, calldata)
	s.Require().NoError(err)

	signed, err := s.g.UseNonce(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewUseNonceRequest(s.gateway, key))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "useNonce reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "useNonce", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	next, err := s.g.GetNonces(ctx, opts, NewKeyedNonceRequest(s.gateway, s.actor, key))
	s.Require().NoError(err)
	gotKey, seq, err := UnpackKeyNonce(next)
	s.Require().NoError(err)
	s.Require().Zero(key.Cmp(gotKey))
	s.Require().Equal(uint64(1), seq)
	_, err = bind.Call(ctx, s.client, bind.NewCallOptions().WithFrom(s.relayer).WithBlock(opts.Block), s.gateway, calldata)
	s.Require().ErrorIs(MapRevertError(err), ErrInvalidAccountNonce)

	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 9] Sign a risk premium intent under nonce key %s, then burn that nonce with useNonce", key)
	s.T().Logf("\tnonces(actor, key) %s -> %s (seq %d), the signed intent simulated fine before and now -> %v", nonce, next, seq, MapRevertError(err))
	s.T().Logf("\t\ttx %s from actor, block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *SignatureGatewaySuite) Test14RevokeGatewayWithSig() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	s.T().Logf("[Step 10] Revoke the gateway by a signed Spoke intent and reset the leftover %s allowance", s.bSymbol)
	nonce, err := s.sp.GetNonces(ctx, nil, NewKeyedNonceRequest(s.spoke, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	intent := NewSetUserPositionManagersIntent(s.actor, []*PositionManagerUpdate{NewPositionManagerUpdate(s.gateway, false)}, nonce, deadline)
	sig, err := intent.Sign(s.spokeDomain, s.key)
	s.Require().NoError(err)
	signed, err := s.g.SetSelfAsUserPositionManagerWithSig(ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetSelfAsUserPositionManagerWithSigRequest(s.gateway, s.spoke, s.actor, false, nonce, deadline, sig.LegacyBytes()))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setSelfAsUserPositionManagerWithSig reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "relay setSelf revoke", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})
	events, err := ExtractSetUserPositionManagers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().Equal(false, events[0].Approve)
	is, err := s.sp.IsPositionManager(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewIsPositionManagerRequest(s.spoke, s.actor, s.gateway))
	s.Require().NoError(err)
	s.Require().False(is)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("\tisPositionManager(actor, gateway) = %t", is)
	s.T().Logf("\t\tSetUserPositionManager(user %s, manager %s, approve %t)", events[0].User, events[0].PositionManager, events[0].Approve)
	s.T().Logf("\t\ttx %s from relayer, block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)

	signed, err = s.erc.Approve(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), erc20.NewApproveRequest(s.borrow.Underlying, s.gateway, big.NewInt(0)))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approve reverted")
	fee = new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "reset " + s.bSymbol + " allowance", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})
	allowance, err := s.erc.Allowance(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewAllowanceRequest(s.borrow.Underlying, s.actor, s.gateway))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Sign())
	priceText, _ = ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ = ops.FormatUnits(fee, s.nd)
	s.T().Logf("\t%s allowance to the gateway now %s", s.bSymbol, allowance)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *SignatureGatewaySuite) TearDownSuite() {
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
	approved, err := s.sp.IsPositionManager(ctx, nil, NewIsPositionManagerRequest(s.spoke, s.actor, s.gateway))
	if err == nil && approved {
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
	for _, t := range []*types.Address{s.collateral.Underlying, s.borrow.Underlying} {
		for _, spender := range []*types.Address{s.spoke, s.gateway} {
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

	var relayerHex, priceHex string
	relayerLeft := big.NewInt(0)
	if err := s.client.Call(ctx, rpc.ETHGetBalance("relayer", s.relayer.String(), rpc.BlockTagLatest, &relayerHex)); err == nil {
		relayerLeft, _ = encoding.Hex.DecodeBig(relayerHex)
	}
	if err := s.client.Call(ctx, rpc.ETHGasPrice("price", &priceHex)); err == nil && relayerLeft.Sign() > 0 {
		price, _ := encoding.Hex.DecodeBig(priceHex)
		price = new(big.Int).Div(new(big.Int).Mul(price, big.NewInt(3)), big.NewInt(2))
		cost := new(big.Int).Mul(price, big.NewInt(21_000))
		if relayerLeft.Cmp(cost) > 0 {
			value := new(big.Int).Sub(relayerLeft, cost)
			hash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), tx.NewDynamicFeeTxConfigurator(s.relayer, s.actor, value, nil).WithGasLimit(21_000).WithGasFeeCap(price).WithGasTipCap(price), s.relayerKey)
			if err == nil {
				receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
				err = waitErr
				if waitErr == nil {
					s.swept.Add(s.swept, value)
					s.txs = append(s.txs, spokeTx{Step: "sweep relayer", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
				}
			}
			valueText, _ := ops.FormatUnits(value, s.nd)
			s.T().Logf("\tsweep %s %s from the relayer back to the actor: err %v", valueText, s.NativeSymbol, err)
		}
	}
	if err := s.client.Call(ctx, rpc.ETHGetBalance("relayer", s.relayer.String(), rpc.BlockTagLatest, &relayerHex)); err == nil {
		relayerLeft, _ = encoding.Hex.DecodeBig(relayerHex)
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
	s.T().Logf("\ttotal gas %d, execution fees %s %s (actor and relayer)", gasTotal, feeTotalText, s.NativeSymbol)

	fundedText, _ := ops.FormatUnits(s.funded, s.nd)
	sweptText, _ := ops.FormatUnits(s.swept, s.nd)
	leftText, _ := ops.FormatUnits(relayerLeft, s.nd)
	s.T().Logf("Relayer %s: funded %s %s, swept back %s %s, left %s %s", s.relayer, fundedText, s.NativeSymbol, sweptText, s.NativeSymbol, leftText, s.NativeSymbol)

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
		other.Add(other, s.wrapped).Sub(other, s.unwrapped).Add(other, relayerLeft).Sub(other, s.leftover)
		otherText, _ := ops.FormatUnits(new(big.Int).Neg(other), s.nd)
		startLeftText, _ := ops.FormatUnits(s.leftover, s.nd)
		s.T().Logf("\twrapped %s %s, unwrapped %s %s", wrappedText, s.NativeSymbol, unwrappedText, s.NativeSymbol)
		s.T().Logf("\tnative change %s = -fees %s + unwrapped %s - wrapped %s + relayer start %s - relayer left %s - other %s (0 expected)", nativeDeltaText, feeTotalText, unwrappedText, wrappedText, startLeftText, leftText, otherText)
	} else {
		s.T().Logf("\tnative change %s, fees %s: on chains paying gas in %s the native balance also carries its token moves", nativeDeltaText, feeTotalText, s.NativeSymbol)
	}
}
