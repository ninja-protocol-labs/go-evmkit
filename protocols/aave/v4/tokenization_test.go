package v4

import (
	"context"
	"errors"
	"math/big"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type TokenizationSpokeSuite struct {
	suite.Suite

	RPCURL     string
	Label      string
	ChainID    int
	HubNames   []string
	HubHexes   []string
	SpokeNames []string
	SpokeHexes []string

	Write               bool
	WriteName           string
	Amount              string
	PrivateKeyHex       string
	NativeSymbol        string
	NativeDecimals      int
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration

	client      rpc.Client
	ts          *TokenizationSpoke
	h           *Hub
	erc         *erc20.ERC20
	permit      *erc2612.ERC2612
	opts        *bind.CallOptions
	stranger    *types.Address
	strangerKey *types.PrivateKey
	rich        *rpc.StateOverride

	spokes []*types.Address
	hubs   []*types.Address
	assets []*types.Address
	ids    []*big.Int
	syms   []string
	decs   []uint8

	key         core.Signer
	actor       *types.Address
	relayerKey  *types.PrivateKey
	relayer     *types.Address
	vault       *types.Address
	asset       *types.Address
	domain      *eip712.Domain
	assetDomain *eip712.Domain
	symbol      string
	shareSymbol string
	decimals    uint8
	amount      *big.Int
	nd          uint8

	startNative *big.Int
	startAsset  *big.Int
	leftover    *big.Int
	funded      *big.Int
	swept       *big.Int

	txs       []spokeTx
	deposited *big.Int
	withdrawn *big.Int
	minted    *big.Int
	burned    *big.Int
}

func TestTokenizationSpokeSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	plans := map[string]struct {
		name, amount string
	}{
		"AaveV4Avalanche": {name: "CORE_USDC_TOKENIZATION_SPOKE", amount: "500000"},
	}
	ran := false
	for _, d := range c.Addresses.Protocol.Aave.V4 {
		if len(d.TokenizationSpokes) == 0 {
			continue
		}
		ran = true
		var hubNames, hubHexes, names, hexes []string
		for _, h := range d.Hubs {
			hubNames = append(hubNames, h.Name)
			hubHexes = append(hubHexes, h.Hub)
		}
		for _, sp := range d.TokenizationSpokes {
			names = append(names, sp.Name)
			hexes = append(hexes, sp.TokenizationSpoke)
		}
		p, planned := plans[d.Deployment]
		t.Run(d.Deployment, func(t *testing.T) {
			suite.Run(t, &TokenizationSpokeSuite{
				RPCURL:              c.RPCURL,
				Label:               d.Deployment,
				ChainID:             c.Constant.ChainID,
				HubNames:            hubNames,
				HubHexes:            hubHexes,
				SpokeNames:          names,
				SpokeHexes:          hexes,
				Write:               planned && c.ActorPrivateKeyHex != "",
				WriteName:           p.name,
				Amount:              p.amount,
				PrivateKeyHex:       c.ActorPrivateKeyHex,
				NativeSymbol:        c.Constant.NativeSymbol,
				NativeDecimals:      c.Constant.NativeDecimals,
				ReceiptPollInterval: c.Constant.ReceiptPollInterval,
				ReceiptTimeout:      max(c.Constant.ReceiptTimeout, 3*time.Minute),
			})
		})
	}
	if !ran {
		t.Skip("testenv: no Aave V4 TokenizationSpoke configured for this network")
	}
}

func (s *TokenizationSpokeSuite) SetupSuite() {
	ctx := s.T().Context()
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.ts = NewTokenizationSpoke(s.client)
	s.h = NewHub(s.client)
	s.erc = erc20.New(s.client)
	s.permit = erc2612.New(s.client)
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

	s.T().Logf("==================== Aave V4 TokenizationSpoke: %s ====================", s.Label)
	s.T().Logf("Chain %d, %d tokenization spokes over %d hubs at block %d", s.ChainID, len(s.SpokeHexes), len(s.HubHexes), n)
	for _, h := range s.HubHexes {
		s.hubs = append(s.hubs, types.MustNewAddressFromHex(h))
	}
	for i, h := range s.SpokeHexes {
		spoke := types.MustNewAddressFromHex(h)
		asset, err := s.ts.Asset(ctx, s.opts, erc4626.NewAssetRequest(spoke))
		s.Require().NoError(err, s.SpokeNames[i])
		id, err := s.ts.GetAssetID(ctx, s.opts, NewTokenizationSpokeRequest(spoke))
		s.Require().NoError(err, s.SpokeNames[i])
		sym, err := s.ts.Symbol(ctx, s.opts, erc20.NewSymbolRequest(spoke))
		s.Require().NoError(err, s.SpokeNames[i])
		dec, err := s.ts.Decimals(ctx, s.opts, erc20.NewDecimalsRequest(spoke))
		s.Require().NoError(err, s.SpokeNames[i])
		s.spokes = append(s.spokes, spoke)
		s.assets = append(s.assets, asset)
		s.ids = append(s.ids, id)
		s.syms = append(s.syms, sym)
		s.decs = append(s.decs, dec)
		s.T().Logf("\t%-50s %s %-32s asset %s id %s", s.SpokeNames[i], spoke, sym, asset, id)
		if s.SpokeNames[i] == s.WriteName {
			s.vault = spoke
			s.asset = asset
			s.shareSymbol = sym
			s.decimals = dec
		}
	}

	if !s.Write {
		return
	}
	s.Require().NotNil(s.vault, "write spoke %s is not in testenv", s.WriteName)
	s.deposited, s.withdrawn = big.NewInt(0), big.NewInt(0)
	s.minted, s.burned = big.NewInt(0), big.NewInt(0)
	s.funded, s.swept = big.NewInt(0), big.NewInt(0)
	s.domain = NewTokenizationSpokeDomain(big.NewInt(int64(s.ChainID)), s.vault)

	key, err := types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.key = key
	s.actor = core.PubkeyToAddress(key.PublicKey())
	s.relayerKey, err = types.NewPrivateKeyFromBytes(core.Keccak256(append(key.Bytes(), []byte("aavev4 tokenization spoke relayer")...)).Bytes())
	s.Require().NoError(err)
	s.relayer = core.PubkeyToAddress(s.relayerKey.PublicKey())

	var ok bool
	s.amount, ok = new(big.Int).SetString(s.Amount, 10)
	s.Require().True(ok)
	s.symbol, err = s.erc.Symbol(ctx, nil, erc20.NewSymbolRequest(s.asset))
	s.Require().NoError(err)
	assetName, err := s.erc.Name(ctx, nil, erc20.NewNameRequest(s.asset))
	s.Require().NoError(err)
	s.assetDomain = eip712.NewDomain(assetName, "2", big.NewInt(int64(s.ChainID)), s.asset, nil)
	assetSep, err := s.permit.DomainSeparator(ctx, nil, erc2612.NewDomainSeparatorRequest(s.asset))
	s.Require().NoError(err)
	localAssetSep, err := eip712.DomainSeparator(s.assetDomain)
	s.Require().NoError(err)
	s.Require().True(localAssetSep.Equal(assetSep), "%s permit domain is not (%q, \"2\"): on chain %s, Go %s", s.symbol, assetName, assetSep, localAssetSep)

	shares, err := s.ts.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.vault, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(shares.Sign(), "actor already holds %s %s", shares, s.shareSymbol)
	var nativeHex string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("native", s.actor.String(), rpc.BlockTagLatest, &nativeHex)))
	s.startNative, err = encoding.Hex.DecodeBig(nativeHex)
	s.Require().NoError(err)
	s.startAsset, err = s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.asset, s.actor))
	s.Require().NoError(err)
	need := new(big.Int).Mul(s.amount, big.NewInt(4))
	s.Require().GreaterOrEqual(s.startAsset.Cmp(need), 0, "actor holds %s %s, needs %s", s.startAsset, s.symbol, need)

	var priceHex, relayerHex string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGasPrice("price", &priceHex)))
	price, err := encoding.Hex.DecodeBig(priceHex)
	s.Require().NoError(err)
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("relayer", s.relayer.String(), rpc.BlockTagLatest, &relayerHex)))
	s.leftover, err = encoding.Hex.DecodeBig(relayerHex)
	s.Require().NoError(err)
	budget := new(big.Int).Mul(price, big.NewInt(4_000_000))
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

	amountText, _ := ops.FormatUnits(s.amount, s.decimals)
	nativeText, _ := ops.FormatUnits(s.startNative, s.nd)
	assetText, _ := ops.FormatUnits(s.startAsset, s.decimals)
	leftoverText, _ := ops.FormatUnits(s.leftover, s.nd)
	fundedText, _ := ops.FormatUnits(s.funded, s.nd)
	s.T().Logf("Write on %s %s (%s over %s), actor %s, helper relayer %s", s.WriteName, s.vault, s.shareSymbol, s.symbol, s.actor, s.relayer)
	s.T().Logf("Relayer: derived from the actor key, held %s %s from an earlier run, funded %s %s for gas, swept back at the end", leftoverText, s.NativeSymbol, fundedText, s.NativeSymbol)
	s.T().Logf("Plan: deposit %s %s, mint the same shares, relay a signed deposit, burn a nonce, deposit with a %s permit, permit shares to the relayer and let it withdraw, burn a permit nonce, relay a signed redeem of everything", amountText, s.symbol, s.symbol)
	s.T().Logf("Start balances")
	s.T().Logf("\t%-8s %s (native)", s.NativeSymbol, nativeText)
	s.T().Logf("\t%-8s %s (%s)", s.symbol, assetText, s.asset)
	s.T().Logf("\t%-8s 0 (%s)", s.shareSymbol, s.vault)
}

func (s *TokenizationSpokeSuite) Test01Immutables() {
	ctx := s.T().Context()
	s.T().Logf("TokenizationSpoke %s Test01Immutables Result", s.Label)
	for i := range s.spokes {
		hub, err := s.ts.GetHub(ctx, s.opts, NewTokenizationSpokeRequest(s.spokes[i]))
		s.Require().NoError(err)
		known := ""
		for j := range s.hubs {
			if s.hubs[j].Equal(hub) {
				known = s.HubNames[j]
			}
		}
		s.Require().NotEmpty(known, "%s hub %s is not a testenv hub", s.SpokeNames[i], hub)
		underlying, err := s.h.GetAssetUnderlyingAndDecimals(ctx, s.opts, NewHubAssetRequest(hub, s.ids[i]))
		s.Require().NoError(err)
		s.Require().True(underlying.Underlying.Equal(s.assets[i]), "%s asset %s, hub asset %s is %s", s.SpokeNames[i], s.assets[i], s.ids[i], underlying.Underlying)
		s.Require().Equal(underlying.Decimals, s.decs[i])
		assetDec, err := s.erc.Decimals(ctx, s.opts, erc20.NewDecimalsRequest(s.assets[i]))
		s.Require().NoError(err)
		s.Require().Equal(assetDec, s.decs[i])
		listed, err := s.h.GetAssetID(ctx, s.opts, NewHubUnderlyingRequest(hub, s.assets[i]))
		s.Require().NoError(err)
		s.Require().Zero(listed.Cmp(s.ids[i]))
		vaultCap, err := s.ts.GetMaxAllowedSpokeCap(ctx, s.opts, NewTokenizationSpokeRequest(s.spokes[i]))
		s.Require().NoError(err)
		hubCap, err := s.h.GetMaxAllowedSpokeCap(ctx, s.opts, NewHubRequest(hub))
		s.Require().NoError(err)
		s.Require().Zero(vaultCap.Cmp(hubCap))
		s.T().Logf("\t%-50s hub %-18s asset id %-3s decimals %-2d asset %s, cap sentinel %s", s.SpokeNames[i], known, s.ids[i], s.decs[i], s.assets[i], vaultCap)
	}
	s.T().Logf("summary: %d tokenization spokes, each asset is its hub's asset id underlying with matching decimals and cap sentinel", len(s.spokes))
}

func (s *TokenizationSpokeSuite) Test02DomainTypehashesAndNonces() {
	ctx := s.T().Context()
	permitTypehash := core.Keccak256([]byte("Permit(address owner,address spender,uint256 value,uint256 nonce,uint256 deadline)"))
	s.T().Logf("TokenizationSpoke %s Test02DomainTypehashesAndNonces Result", s.Label)
	for i := range s.spokes {
		req := NewTokenizationSpokeRequest(s.spokes[i])
		sep, err := s.ts.DomainSeparator(ctx, s.opts, erc2612.NewDomainSeparatorRequest(s.spokes[i]))
		s.Require().NoError(err)
		local, err := eip712.DomainSeparator(NewTokenizationSpokeDomain(big.NewInt(int64(s.ChainID)), s.spokes[i]))
		s.Require().NoError(err)
		s.Require().True(local.Equal(sep), "%s domain separator %s, Go %s", s.SpokeNames[i], sep, local)
		onchain, err := s.ts.EIP712Domain(ctx, s.opts, erc5267.NewEIP712DomainRequest(s.spokes[i]))
		s.Require().NoError(err)
		s.Require().Equal(byte(0x0f), onchain.Fields)
		s.Require().Equal("Tokenization Spoke", onchain.Name)
		s.Require().Equal("1", onchain.Version)
		s.Require().True(onchain.VerifyingContract.Equal(s.spokes[i]))

		h, err := s.ts.GetPermitTypehash(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().True(permitTypehash.Equal(h))
		h, err = s.ts.GetDepositTypehash(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().True(tokenizedDepositIntentTypes.TypeHash("TokenizedDeposit").Equal(h))
		h, err = s.ts.GetMintTypehash(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().True(tokenizedMintIntentTypes.TypeHash("TokenizedMint").Equal(h))
		h, err = s.ts.GetWithdrawTypehash(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().True(tokenizedWithdrawIntentTypes.TypeHash("TokenizedWithdraw").Equal(h))
		h, err = s.ts.GetRedeemTypehash(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().True(tokenizedRedeemIntentTypes.TypeHash("TokenizedRedeem").Equal(h))

		ns, err := s.ts.GetPermitNonceNamespace(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().Zero(ns.Sign())
		shareNonce, err := s.ts.Nonces(ctx, s.opts, erc2612.NewNoncesRequest(s.spokes[i], s.stranger))
		s.Require().NoError(err)
		s.Require().Zero(shareNonce.Sign())
		keyed, err := s.ts.GetNonces(ctx, s.opts, NewKeyedNonceRequest(s.spokes[i], s.stranger, big.NewInt(7)))
		s.Require().NoError(err)
		want, err := PackKeyNonce(big.NewInt(7), 0)
		s.Require().NoError(err)
		s.Require().Zero(want.Cmp(keyed))
		s.T().Logf("\t%-50s DOMAIN_SEPARATOR %s = Go, 5 typehashes = Go, permit namespace %s, nonces(random, key 7) %s", s.SpokeNames[i], sep, ns, keyed)
	}
	s.T().Logf("summary: every domain is (\"Tokenization Spoke\", \"1\", chain %d, spoke) with fields 0x0f and every typehash matches the Go schema", s.ChainID)
}

func (s *TokenizationSpokeSuite) Test03AccountingInvariants() {
	ctx := s.T().Context()
	maxUint := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	s.T().Logf("TokenizationSpoke %s Test03AccountingInvariants Result", s.Label)
	for i := range s.spokes {
		hub, err := s.ts.GetHub(ctx, s.opts, NewTokenizationSpokeRequest(s.spokes[i]))
		s.Require().NoError(err)
		supply, err := s.ts.TotalSupply(ctx, s.opts, erc20.NewTotalSupplyRequest(s.spokes[i]))
		s.Require().NoError(err)
		addedShares, err := s.h.GetSpokeAddedShares(ctx, s.opts, NewHubAssetSpokeRequest(hub, s.ids[i], s.spokes[i]))
		s.Require().NoError(err)
		s.Require().Zero(supply.Cmp(addedShares), "%s totalSupply %s, hub added shares %s", s.SpokeNames[i], supply, addedShares)
		total, err := s.ts.TotalAssets(ctx, s.opts, erc4626.NewTotalAssetsRequest(s.spokes[i]))
		s.Require().NoError(err)
		redeemable, err := s.ts.PreviewRedeem(ctx, s.opts, erc4626.NewPreviewRedeemRequest(s.spokes[i], supply))
		s.Require().NoError(err)
		s.Require().Zero(total.Cmp(redeemable))
		addedAssets, err := s.h.GetSpokeAddedAssets(ctx, s.opts, NewHubAssetSpokeRequest(hub, s.ids[i], s.spokes[i]))
		s.Require().NoError(err)
		gap := new(big.Int).Sub(total, addedAssets)
		s.Require().LessOrEqual(new(big.Int).Abs(gap).Cmp(big.NewInt(1)), 0, "%s totalAssets %s, hub added assets %s", s.SpokeNames[i], total, addedAssets)

		unit := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.decs[i])), nil)
		shares, err := s.ts.ConvertToShares(ctx, s.opts, erc4626.NewConvertToSharesRequest(s.spokes[i], unit))
		s.Require().NoError(err)
		previewShares, err := s.ts.PreviewDeposit(ctx, s.opts, erc4626.NewPreviewDepositRequest(s.spokes[i], unit))
		s.Require().NoError(err)
		s.Require().Zero(shares.Cmp(previewShares))
		back, err := s.ts.ConvertToAssets(ctx, s.opts, erc4626.NewConvertToAssetsRequest(s.spokes[i], shares))
		s.Require().NoError(err)
		s.Require().LessOrEqual(back.Cmp(unit), 0)
		s.Require().LessOrEqual(new(big.Int).Sub(unit, back).Cmp(big.NewInt(1)), 0, "%s 1 unit -> %s shares -> %s", s.SpokeNames[i], shares, back)
		cost, err := s.ts.PreviewMint(ctx, s.opts, erc4626.NewPreviewMintRequest(s.spokes[i], shares))
		s.Require().NoError(err)
		s.Require().LessOrEqual(cost.Cmp(unit), 0)
		burn, err := s.ts.PreviewWithdraw(ctx, s.opts, erc4626.NewPreviewWithdrawRequest(s.spokes[i], back))
		s.Require().NoError(err)
		s.Require().LessOrEqual(burn.Cmp(shares), 0)

		config, err := s.h.GetSpokeConfig(ctx, s.opts, NewHubAssetSpokeRequest(hub, s.ids[i], s.spokes[i]))
		s.Require().NoError(err)
		capSentinel, err := s.ts.GetMaxAllowedSpokeCap(ctx, s.opts, NewTokenizationSpokeRequest(s.spokes[i]))
		s.Require().NoError(err)
		maxDeposit, err := s.ts.MaxDeposit(ctx, s.opts, erc4626.NewMaxDepositRequest(s.spokes[i], s.stranger))
		s.Require().NoError(err)
		switch {
		case !config.Active || config.Halted:
			s.Require().Zero(maxDeposit.Sign())
		case config.AddCap.Cmp(capSentinel) == 0:
			s.Require().Zero(maxDeposit.Cmp(maxUint))
		default:
			limit := new(big.Int).Mul(config.AddCap, unit)
			s.Require().LessOrEqual(maxDeposit.Cmp(limit), 0)
		}
		maxRedeem, err := s.ts.MaxRedeem(ctx, s.opts, erc4626.NewMaxRedeemRequest(s.spokes[i], s.stranger))
		s.Require().NoError(err)
		s.Require().Zero(maxRedeem.Sign())
		maxWithdraw, err := s.ts.MaxWithdraw(ctx, s.opts, erc4626.NewMaxWithdrawRequest(s.spokes[i], s.stranger))
		s.Require().NoError(err)
		s.Require().Zero(maxWithdraw.Sign())

		totalText, _ := ops.FormatUnits(total, s.decs[i])
		maxText := maxDeposit.String()
		if maxDeposit.Cmp(maxUint) == 0 {
			maxText = "unlimited"
		} else {
			maxText, _ = ops.FormatUnits(maxDeposit, s.decs[i])
		}
		s.T().Logf("\t%-50s totalAssets %-24s shares %-24s gap %s, 1 unit -> %s shares -> %s, active %t halted %t addCap %s maxDeposit %s", s.SpokeNames[i], totalText, supply, gap, shares, back, config.Active, config.Halted, config.AddCap, maxText)
	}
	s.T().Logf("summary: totalSupply equals hub added shares, totalAssets is within 1 of hub added assets, convert/preview round trips lose at most 1 and maxDeposit follows the hub spoke config")
}

func (s *TokenizationSpokeSuite) Test04RevertsMapToSentinels() {
	ctx := s.T().Context()
	vault := s.spokes[0]
	if s.Write {
		vault = s.vault
	}
	opts := bind.NewCallOptions().WithFrom(s.stranger).WithBlock(s.opts.Block).WithStateOverride(s.rich)
	domain := NewTokenizationSpokeDomain(big.NewInt(int64(s.ChainID)), vault)
	one := big.NewInt(1)
	nonce, err := PackKeyNonce(big.NewInt(0), 0)
	s.Require().NoError(err)
	later := big.NewInt(time.Now().Add(time.Hour).Unix())
	past := big.NewInt(time.Now().Add(-time.Hour).Unix())
	s.T().Logf("TokenizationSpoke %s Test04RevertsMapToSentinels Result (on %s)", s.Label, vault)

	deposit := NewTokenizedDepositIntent(s.stranger, one, s.stranger, nonce, later)
	garbage := make([]byte, 65)
	for i := range garbage {
		garbage[i] = 0x11
	}
	out, err := s.ts.CallDepositWithSig(ctx, opts, NewTokenizedDepositWithSigRequest(vault, deposit, garbage))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, ErrInvalidSignature)
	s.T().Logf("\tdeposit intent with a garbage signature -> %v", err)

	wrong, err := deposit.Sign(NewTokenizationSpokeDomain(big.NewInt(int64(s.ChainID)+1), vault), s.strangerKey)
	s.Require().NoError(err)
	out, err = s.ts.CallDepositWithSig(ctx, opts, NewTokenizedDepositWithSigRequest(vault, deposit, wrong.LegacyBytes()))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, ErrInvalidSignature)
	s.T().Logf("\tdeposit intent signed for chain %d -> %v", s.ChainID+1, err)

	expired := NewTokenizedMintIntent(s.stranger, one, s.stranger, nonce, past)
	sig, err := expired.Sign(domain, s.strangerKey)
	s.Require().NoError(err)
	out, err = s.ts.CallMintWithSig(ctx, opts, NewTokenizedMintWithSigRequest(vault, expired, sig.LegacyBytes()))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, ErrInvalidSignature)
	s.T().Logf("\tvalid mint signature, deadline %s an hour ago -> %v", past, err)

	ahead, err := PackKeyNonce(big.NewInt(0), 1)
	s.Require().NoError(err)
	skipped := NewTokenizedWithdrawIntent(s.stranger, one, s.stranger, ahead, later)
	sig, err = skipped.Sign(domain, s.strangerKey)
	s.Require().NoError(err)
	out, err = s.ts.CallWithdrawWithSig(ctx, opts, NewTokenizedWithdrawWithSigRequest(vault, skipped, sig.LegacyBytes()))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, ErrInvalidAccountNonce)
	s.T().Logf("\tvalid withdraw signature with nonce seq 1 while seq 0 is due -> %v", err)

	redeem := NewTokenizedRedeemIntent(s.stranger, one, s.stranger, nonce, later)
	sig, err = redeem.Sign(domain, s.strangerKey)
	s.Require().NoError(err)
	out, err = s.ts.CallRedeemWithSig(ctx, opts, NewTokenizedRedeemWithSigRequest(vault, redeem, sig.LegacyBytes()))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, erc20.ErrInsufficientBalance)
	s.T().Logf("\tfully valid redeem of 1 share the signer does not hold -> %v", err)

	withdraw := NewTokenizedWithdrawIntent(s.stranger, one, s.stranger, nonce, later)
	sig, err = withdraw.Sign(domain, s.strangerKey)
	s.Require().NoError(err)
	out, err = s.ts.CallWithdrawWithSig(ctx, opts, NewTokenizedWithdrawWithSigRequest(vault, withdraw, sig.LegacyBytes()))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, erc20.ErrInsufficientBalance)
	s.T().Logf("\tfully valid withdraw of 1 asset unit without shares -> %v", err)

	sig, err = deposit.Sign(domain, s.strangerKey)
	s.Require().NoError(err)
	out, err = s.ts.CallDepositWithSig(ctx, opts, NewTokenizedDepositWithSigRequest(vault, deposit, sig.LegacyBytes()))
	s.Require().Nil(out)
	rpcErr, isRPC := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(isRPC && rpcErr.Reverted(), "deposit without asset or allowance: %v", err)
	s.T().Logf("\tfully valid deposit intent without asset or allowance -> asset transfer revert %v", err)

	out, err = s.ts.CallRedeem(ctx, opts, erc4626.NewRedeemRequest(vault, one, s.stranger, s.stranger))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, erc20.ErrInsufficientBalance)
	s.Require().ErrorContains(err, "aavev4: callRedeem: ")
	s.T().Logf("\tredeem of 1 share the caller does not hold -> %v", err)

	out, err = s.ts.CallWithdraw(ctx, opts, erc4626.NewWithdrawRequest(vault, one, s.stranger, s.stranger))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, erc20.ErrInsufficientBalance)
	s.Require().ErrorContains(err, "aavev4: callWithdraw: ")
	s.T().Logf("\twithdraw of 1 asset unit without shares -> %v", err)

	out, err = s.ts.CallDeposit(ctx, opts, erc4626.NewDepositRequest(vault, one, s.stranger))
	s.Require().Nil(out)
	plain := strings.TrimPrefix(err.Error(), "aavev4: callDeposit: ")
	s.Require().NotEqual(err.Error(), plain)
	out, err = s.ts.CallDepositWithPermit(ctx, opts, NewDepositWithPermitRequest(vault, one, s.stranger, later, sig))
	s.Require().Nil(out)
	withPermit := strings.TrimPrefix(err.Error(), "aavev4: callDepositWithPermit: ")
	s.Require().NotEqual(err.Error(), withPermit)
	s.Require().Equal(plain, withPermit)
	s.T().Logf("\tdeposit and depositWithPermit (permit ignored) without asset or allowance -> both %s", plain)

	out, err = s.ts.CallDeposit(ctx, bind.NewCallOptions().WithBlock(s.opts.Block), erc4626.NewDepositRequest(vault, one, s.stranger))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, bind.ErrInvalidRequest)
	s.T().Logf("\tdeposit simulation without From -> %v", err)

	permit := erc2612.NewPermit(s.stranger, s.stranger, one, big.NewInt(0), past)
	psig, err := permit.Sign(domain, s.strangerKey)
	s.Require().NoError(err)
	calldata, err := erc2612.EncodePermit(s.stranger, s.stranger, one, past, psig)
	s.Require().NoError(err)
	_, err = bind.Call(ctx, s.client, opts, vault, calldata)
	s.Require().ErrorIs(MapRevertError(err), ErrInvalidSignature)
	s.T().Logf("\tshare permit with an expired deadline -> %v", MapRevertError(err))
}

func (s *TokenizationSpokeSuite) Test05ApproveAsset() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	allowance := new(big.Int).Add(new(big.Int).Mul(s.amount, big.NewInt(3)), big.NewInt(10))
	signed, err := s.erc.Approve(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), erc20.NewApproveRequest(s.asset, s.vault, allowance))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approve reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "approve " + s.symbol + " to vault", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	read, err := s.erc.Allowance(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewAllowanceRequest(s.asset, s.actor, s.vault))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Cmp(read))
	allowanceText, _ := ops.FormatUnits(allowance, s.decimals)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 1] Approve the vault to pull %s %s for deposit, mint and the signed deposit", allowanceText, s.symbol)
	s.T().Logf("\tallowance read back %s", read)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *TokenizationSpokeSuite) Test06Deposit() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	sim, err := s.ts.CallDeposit(ctx, bind.NewCallOptions().WithFrom(s.actor), erc4626.NewDepositRequest(s.vault, s.amount, s.actor))
	s.Require().NoError(err)
	signed, err := s.ts.Deposit(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), erc4626.NewDepositRequest(s.vault, s.amount, s.actor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "deposit reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "deposit", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	preview, err := s.ts.PreviewDeposit(ctx, before, erc4626.NewPreviewDepositRequest(s.vault, s.amount))
	s.Require().NoError(err)
	deposits, err := erc4626.ExtractDeposits(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().True(deposits[0].Contract.Equal(s.vault))
	s.Require().True(deposits[0].Sender.Equal(s.actor))
	s.Require().True(deposits[0].Owner.Equal(s.actor))
	s.Require().Zero(s.amount.Cmp(deposits[0].Assets))
	s.Require().Zero(preview.Cmp(deposits[0].Shares), "previewDeposit at block-1 %s, minted %s", preview, deposits[0].Shares)
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	shares, err := s.ts.BalanceOf(ctx, at, erc20.NewBalanceOfRequest(s.vault, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(shares.Cmp(deposits[0].Shares))
	s.deposited.Add(s.deposited, deposits[0].Assets)
	s.minted.Add(s.minted, deposits[0].Shares)

	amountText, _ := ops.FormatUnits(s.amount, s.decimals)
	sharesText, _ := ops.FormatUnits(shares, s.decimals)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 2] Deposit %s %s through the embedded ERC-4626 client", amountText, s.symbol)
	s.T().Logf("\tshares now %s %s, simulated %s, previewDeposit at block-1 %s", sharesText, s.shareSymbol, sim, preview)
	s.T().Logf("\t\tDeposit(sender %s, owner %s, assets %s, shares %s), %d Transfer logs", deposits[0].Sender, deposits[0].Owner, deposits[0].Assets, deposits[0].Shares, len(transfers))
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *TokenizationSpokeSuite) Test07Mint() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	shares, err := s.ts.PreviewDeposit(ctx, nil, erc4626.NewPreviewDepositRequest(s.vault, s.amount))
	s.Require().NoError(err)
	start, err := s.ts.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.vault, s.actor))
	s.Require().NoError(err)
	signed, err := s.ts.Mint(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), erc4626.NewMintRequest(s.vault, shares, s.actor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "mint reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "mint", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	cost, err := s.ts.PreviewMint(ctx, before, erc4626.NewPreviewMintRequest(s.vault, shares))
	s.Require().NoError(err)
	deposits, err := erc4626.ExtractDeposits(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().True(deposits[0].Sender.Equal(s.actor))
	s.Require().Zero(shares.Cmp(deposits[0].Shares))
	s.Require().Zero(cost.Cmp(deposits[0].Assets))
	s.Require().LessOrEqual(new(big.Int).Sub(deposits[0].Assets, s.amount).CmpAbs(big.NewInt(1)), 0)
	end, err := s.ts.BalanceOf(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewBalanceOfRequest(s.vault, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(end, start).Cmp(shares))
	s.deposited.Add(s.deposited, deposits[0].Assets)
	s.minted.Add(s.minted, shares)

	costText, _ := ops.FormatUnits(cost, s.decimals)
	endText, _ := ops.FormatUnits(end, s.decimals)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 3] Mint %s shares, the amount the deposit would give, paying %s %s", shares, costText, s.symbol)
	s.T().Logf("\tshares now %s %s, previewMint at block-1 %s", endText, s.shareSymbol, cost)
	s.T().Logf("\t\tDeposit(sender %s, owner %s, assets %s, shares %s)", deposits[0].Sender, deposits[0].Owner, deposits[0].Assets, deposits[0].Shares)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *TokenizationSpokeSuite) Test08DepositWithSigAndReplay() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	key := big.NewInt(3)
	nonce, err := s.ts.GetNonces(ctx, nil, NewKeyedNonceRequest(s.vault, s.actor, key))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	intent := NewTokenizedDepositIntent(s.actor, s.amount, s.actor, nonce, deadline)
	sig, err := intent.Sign(s.domain, s.key)
	s.Require().NoError(err)
	req := NewTokenizedDepositWithSigRequest(s.vault, intent, sig.LegacyBytes())
	sim, err := s.ts.CallDepositWithSig(ctx, bind.NewCallOptions().WithFrom(s.relayer), req)
	s.Require().NoError(err)
	start, err := s.ts.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.vault, s.actor))
	s.Require().NoError(err)

	signed, err := s.ts.DepositWithSig(ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "depositWithSig reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "relay depositWithSig", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	deposits, err := erc4626.ExtractDeposits(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().True(deposits[0].Sender.Equal(s.actor), "Deposit sender is the signer, not the relayer")
	s.Require().True(deposits[0].Owner.Equal(s.actor))
	s.Require().Zero(s.amount.Cmp(deposits[0].Assets))
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	end, err := s.ts.BalanceOf(ctx, at, erc20.NewBalanceOfRequest(s.vault, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(end, start).Cmp(deposits[0].Shares))
	next, err := s.ts.GetNonces(ctx, at, NewKeyedNonceRequest(s.vault, s.actor, key))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(1)).Cmp(next))
	shareNonce, err := s.ts.Nonces(ctx, at, erc2612.NewNoncesRequest(s.vault, s.actor))
	s.Require().NoError(err)
	s.deposited.Add(s.deposited, deposits[0].Assets)
	s.minted.Add(s.minted, deposits[0].Shares)

	replay, replayErr := s.ts.CallDepositWithSig(ctx, bind.NewCallOptions().WithFrom(s.relayer).WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), req)
	s.Require().Nil(replay)
	s.Require().ErrorIs(replayErr, ErrInvalidAccountNonce)

	digest, err := intent.Hash(s.domain)
	s.Require().NoError(err)
	_, seq, err := UnpackKeyNonce(nonce)
	s.Require().NoError(err)
	_, nextSeq, err := UnpackKeyNonce(next)
	s.Require().NoError(err)
	amountText, _ := ops.FormatUnits(s.amount, s.decimals)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 4] The actor signs a TokenizedDeposit of %s %s, the relayer submits it", amountText, s.symbol)
	s.T().Logf("\tshares %s -> %s, simulated %s, nonce key %s seq %d -> %d, share permit nonce untouched at %s", start, end, sim, key, seq, nextSeq, shareNonce)
	s.T().Logf("\treplaying the same signature -> %v", replayErr)
	s.T().Logf("\t\tdigest %s, deadline %s", digest, deadline)
	s.T().Logf("\t\tDeposit(sender %s, owner %s, assets %s, shares %s)", deposits[0].Sender, deposits[0].Owner, deposits[0].Assets, deposits[0].Shares)
	s.T().Logf("\t\ttx %s from relayer, block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *TokenizationSpokeSuite) Test09UseNonceCancelsIntent() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	key := big.NewInt(9)
	nonce, err := s.ts.GetNonces(ctx, nil, NewKeyedNonceRequest(s.vault, s.actor, key))
	s.Require().NoError(err)
	intent := NewTokenizedRedeemIntent(s.actor, big.NewInt(1), s.actor, nonce, big.NewInt(time.Now().Add(time.Hour).Unix()))
	sig, err := intent.Sign(s.domain, s.key)
	s.Require().NoError(err)
	req := NewTokenizedRedeemWithSigRequest(s.vault, intent, sig.LegacyBytes())
	sim, err := s.ts.CallRedeemWithSig(ctx, bind.NewCallOptions().WithFrom(s.relayer), req)
	s.Require().NoError(err)

	signed, err := s.ts.UseNonce(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewUseNonceRequest(s.vault, key))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "useNonce reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "useNonce", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	next, err := s.ts.GetNonces(ctx, at, NewKeyedNonceRequest(s.vault, s.actor, key))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(1)).Cmp(next))
	out, err := s.ts.CallRedeemWithSig(ctx, bind.NewCallOptions().WithFrom(s.relayer).WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), req)
	s.Require().Nil(out)
	s.Require().ErrorIs(err, ErrInvalidAccountNonce)

	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 5] Sign a redeem of 1 share, then burn its nonce with useNonce(key %s)", key)
	s.T().Logf("\tbefore the burn the intent simulates to %s assets, nonce %s -> %s, after it -> %v", sim, nonce, next, err)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *TokenizationSpokeSuite) Test10DepositWithPermit() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	left, err := s.erc.Allowance(ctx, nil, erc20.NewAllowanceRequest(s.asset, s.actor, s.vault))
	s.Require().NoError(err)
	s.Require().Negative(left.Cmp(s.amount), "leftover allowance %s would cover the deposit without the permit", left)
	assetNonce, err := s.permit.Nonces(ctx, nil, erc2612.NewNoncesRequest(s.asset, s.actor))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	sig, err := erc2612.NewPermit(s.actor, s.vault, s.amount, assetNonce, deadline).Sign(s.assetDomain, s.key)
	s.Require().NoError(err)
	req := NewDepositWithPermitRequest(s.vault, s.amount, s.actor, deadline, sig)
	sim, err := s.ts.CallDepositWithPermit(ctx, bind.NewCallOptions().WithFrom(s.actor), req)
	s.Require().NoError(err)
	start, err := s.ts.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.vault, s.actor))
	s.Require().NoError(err)

	signed, err := s.ts.DepositWithPermit(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "depositWithPermit reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "depositWithPermit", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	deposits, err := erc4626.ExtractDeposits(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().Zero(s.amount.Cmp(deposits[0].Assets))
	approvals, err := erc20.ExtractApprovals(receipt.Logs)
	s.Require().NoError(err)
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	after, err := s.erc.Allowance(ctx, at, erc20.NewAllowanceRequest(s.asset, s.actor, s.vault))
	s.Require().NoError(err)
	s.Require().Zero(after.Sign(), "permit set the allowance to the deposit, which the deposit spent")
	nextNonce, err := s.permit.Nonces(ctx, at, erc2612.NewNoncesRequest(s.asset, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(assetNonce, big.NewInt(1)).Cmp(nextNonce))
	end, err := s.ts.BalanceOf(ctx, at, erc20.NewBalanceOfRequest(s.vault, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(end, start).Cmp(deposits[0].Shares))
	s.deposited.Add(s.deposited, deposits[0].Assets)
	s.minted.Add(s.minted, deposits[0].Shares)

	amountText, _ := ops.FormatUnits(s.amount, s.decimals)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 6] Deposit %s %s with a %s ERC-2612 permit while only %s of the old allowance is left", amountText, s.symbol, s.symbol, left)
	s.T().Logf("\tshares %s -> %s, simulated %s, %s permit nonce %s -> %s, allowance after %s", start, end, sim, s.symbol, assetNonce, nextNonce, after)
	s.T().Logf("\t\t%d Approval logs, Deposit(sender %s, owner %s, assets %s, shares %s)", len(approvals), deposits[0].Sender, deposits[0].Owner, deposits[0].Assets, deposits[0].Shares)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *TokenizationSpokeSuite) Test11SharePermitWithdrawAndRenounce() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	shares, err := s.ts.PreviewWithdraw(ctx, nil, erc4626.NewPreviewWithdrawRequest(s.vault, s.amount))
	s.Require().NoError(err)
	value := new(big.Int).Add(shares, big.NewInt(1_000))
	nonce, err := s.ts.Nonces(ctx, nil, erc2612.NewNoncesRequest(s.vault, s.actor))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	sig, err := erc2612.NewPermit(s.actor, s.relayer, value, nonce, deadline).Sign(s.domain, s.key)
	s.Require().NoError(err)
	relay := bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130))

	signed, err := s.ts.Permit(ctx, relay, erc2612.NewPermitRequest(s.vault, s.actor, s.relayer, value, deadline, sig))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "share permit reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "relay share permit", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	granted, err := s.ts.Allowance(ctx, at, erc20.NewAllowanceRequest(s.vault, s.actor, s.relayer))
	s.Require().NoError(err)
	s.Require().Zero(value.Cmp(granted))
	next, err := s.ts.Nonces(ctx, at, erc2612.NewNoncesRequest(s.vault, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(1)).Cmp(next))
	keyed, err := s.ts.GetNonces(ctx, at, NewKeyedNonceRequest(s.vault, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	s.Require().Zero(next.Cmp(keyed))
	permitPrice, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	permitFee, _ := ops.FormatUnits(fee, s.nd)
	permitHash, permitBlock, permitGas := hash, receipt.BlockNumber, receipt.GasUsed

	startAsset, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.asset, s.actor))
	s.Require().NoError(err)
	signed, err = s.ts.Withdraw(ctx, relay, erc4626.NewWithdrawRequest(s.vault, s.amount, s.actor, s.actor))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "withdraw on behalf reverted")
	fee = new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "relayer withdraw for actor", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})
	withdrawals, err := erc4626.ExtractWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawals, 1)
	s.Require().True(withdrawals[0].Sender.Equal(s.relayer))
	s.Require().True(withdrawals[0].Receiver.Equal(s.actor))
	s.Require().True(withdrawals[0].Owner.Equal(s.actor))
	s.Require().Zero(s.amount.Cmp(withdrawals[0].Assets))
	at = bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	remaining, err := s.ts.Allowance(ctx, at, erc20.NewAllowanceRequest(s.vault, s.actor, s.relayer))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(value, withdrawals[0].Shares).Cmp(remaining))
	endAsset, err := s.erc.BalanceOf(ctx, at, erc20.NewBalanceOfRequest(s.asset, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(endAsset, startAsset).Cmp(s.amount))
	s.withdrawn.Add(s.withdrawn, withdrawals[0].Assets)
	s.burned.Add(s.burned, withdrawals[0].Shares)
	withdrawPrice, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	withdrawFee, _ := ops.FormatUnits(fee, s.nd)
	withdrawHash, withdrawBlock, withdrawGas := hash, receipt.BlockNumber, receipt.GasUsed

	signed, err = s.ts.RenounceAllowance(ctx, relay, NewRenounceAllowanceRequest(s.vault, s.actor))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "renounceAllowance reverted")
	fee = new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "relayer renounceAllowance", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})
	approvals, err := erc20.ExtractApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(approvals, 1)
	s.Require().Zero(approvals[0].Value.Sign())
	cleared, err := s.ts.Allowance(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewAllowanceRequest(s.vault, s.actor, s.relayer))
	s.Require().NoError(err)
	s.Require().Zero(cleared.Sign())

	amountText, _ := ops.FormatUnits(s.amount, s.decimals)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 7] The actor permits %s shares to the relayer by signature, the relayer withdraws %s %s to the actor and renounces the rest", value, amountText, s.symbol)
	s.T().Logf("\tshare allowance %s -> %s after the withdraw -> %s after renounce, share nonce %s -> %s (= nonces(actor, key 0))", granted, remaining, cleared, nonce, next)
	s.T().Logf("\t\tpermit tx %s from relayer, block %d gas %d x %s gwei = %s %s", permitHash, permitBlock, permitGas, permitPrice, permitFee, s.NativeSymbol)
	s.T().Logf("\t\tWithdraw(sender %s, receiver %s, owner %s, assets %s, shares %s)", withdrawals[0].Sender, withdrawals[0].Receiver, withdrawals[0].Owner, withdrawals[0].Assets, withdrawals[0].Shares)
	s.T().Logf("\t\twithdraw tx %s from relayer, block %d gas %d x %s gwei = %s %s", withdrawHash, withdrawBlock, withdrawGas, withdrawPrice, withdrawFee, s.NativeSymbol)
	s.T().Logf("\t\trenounce tx %s from relayer, block %d gas %d x %s gwei = %s %s, Approval(owner %s, spender %s, value %s)", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol, approvals[0].Owner, approvals[0].Spender, approvals[0].Value)
}

func (s *TokenizationSpokeSuite) Test12UsePermitNonceCancelsSharePermit() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	nonce, err := s.ts.Nonces(ctx, nil, erc2612.NewNoncesRequest(s.vault, s.actor))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	sig, err := erc2612.NewPermit(s.actor, s.relayer, big.NewInt(1), nonce, deadline).Sign(s.domain, s.key)
	s.Require().NoError(err)
	calldata, err := erc2612.EncodePermit(s.actor, s.relayer, big.NewInt(1), deadline, sig)
	s.Require().NoError(err)
	_, err = bind.Call(ctx, s.client, bind.NewCallOptions().WithFrom(s.relayer), s.vault, calldata)
	s.Require().NoError(err)

	signed, err := s.ts.UsePermitNonce(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewTokenizationSpokeRequest(s.vault))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "usePermitNonce reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "usePermitNonce", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	next, err := s.ts.Nonces(ctx, at, erc2612.NewNoncesRequest(s.vault, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(1)).Cmp(next))
	_, err = bind.Call(ctx, s.client, bind.NewCallOptions().WithFrom(s.relayer).WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), s.vault, calldata)
	mapped := MapRevertError(err)
	s.Require().ErrorIs(mapped, ErrInvalidSignature)

	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 8] Sign a share permit, then burn the permit nonce with usePermitNonce")
	s.T().Logf("\tthe permit simulated fine before, share nonce %s -> %s, after the burn -> %v", nonce, next, mapped)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *TokenizationSpokeSuite) Test13RedeemAllWithSig() {
	if !s.Write {
		s.T().Skip("no write plan for this deployment")
	}
	ctx := s.T().Context()
	shares, err := s.ts.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.vault, s.actor))
	s.Require().NoError(err)
	s.Require().Positive(shares.Sign())
	maxRedeem, err := s.ts.MaxRedeem(ctx, nil, erc4626.NewMaxRedeemRequest(s.vault, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(shares.Cmp(maxRedeem), "liquidity caps the redeem at %s of %s shares", maxRedeem, shares)
	key := big.NewInt(3)
	nonce, err := s.ts.GetNonces(ctx, nil, NewKeyedNonceRequest(s.vault, s.actor, key))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	intent := NewTokenizedRedeemIntent(s.actor, shares, s.actor, nonce, deadline)
	sig, err := intent.Sign(s.domain, s.key)
	s.Require().NoError(err)
	req := NewTokenizedRedeemWithSigRequest(s.vault, intent, sig.LegacyBytes())
	sim, err := s.ts.CallRedeemWithSig(ctx, bind.NewCallOptions().WithFrom(s.relayer), req)
	s.Require().NoError(err)
	startAsset, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.asset, s.actor))
	s.Require().NoError(err)

	signed, err := s.ts.RedeemWithSig(ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "redeemWithSig reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "relay redeemWithSig", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	preview, err := s.ts.PreviewRedeem(ctx, before, erc4626.NewPreviewRedeemRequest(s.vault, shares))
	s.Require().NoError(err)
	withdrawals, err := erc4626.ExtractWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawals, 1)
	s.Require().True(withdrawals[0].Sender.Equal(s.actor), "Withdraw sender is the signer, not the relayer")
	s.Require().True(withdrawals[0].Receiver.Equal(s.actor))
	s.Require().True(withdrawals[0].Owner.Equal(s.actor))
	s.Require().Zero(shares.Cmp(withdrawals[0].Shares))
	s.Require().Zero(preview.Cmp(withdrawals[0].Assets))
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	left, err := s.ts.BalanceOf(ctx, at, erc20.NewBalanceOfRequest(s.vault, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(left.Sign())
	endAsset, err := s.erc.BalanceOf(ctx, at, erc20.NewBalanceOfRequest(s.asset, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(endAsset, startAsset).Cmp(withdrawals[0].Assets))
	s.withdrawn.Add(s.withdrawn, withdrawals[0].Assets)
	s.burned.Add(s.burned, withdrawals[0].Shares)

	assetsText, _ := ops.FormatUnits(withdrawals[0].Assets, s.decimals)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 9] The actor signs a TokenizedRedeem of all %s shares, the relayer submits it", shares)
	s.T().Logf("\treceived %s %s, simulated %s, previewRedeem at block-1 %s, shares left %s", assetsText, s.symbol, sim, preview, left)
	s.T().Logf("\t\tWithdraw(sender %s, receiver %s, owner %s, assets %s, shares %s)", withdrawals[0].Sender, withdrawals[0].Receiver, withdrawals[0].Owner, withdrawals[0].Assets, withdrawals[0].Shares)
	s.T().Logf("\t\ttx %s from relayer, block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *TokenizationSpokeSuite) TearDownSuite() {
	if !s.Write {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	s.T().Logf("==================== Cleanup: %s ====================", s.Label)
	shares, err := s.ts.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.vault, s.actor))
	if err == nil && shares.Sign() > 0 {
		signed, err := s.ts.Redeem(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), erc4626.NewRedeemRequest(s.vault, shares, s.actor, s.actor))
		if err == nil {
			hash, _ := signed.Hash()
			receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
			err = waitErr
			if waitErr == nil {
				events, _ := erc4626.ExtractWithdrawals(receipt.Logs)
				if len(events) == 1 {
					s.withdrawn.Add(s.withdrawn, events[0].Assets)
					s.burned.Add(s.burned, events[0].Shares)
				}
				s.txs = append(s.txs, spokeTx{Step: "cleanup redeem", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
			}
		}
		s.T().Logf("\tredeem %s leftover shares: err %v", shares, err)
	}
	allowance, err := s.erc.Allowance(ctx, nil, erc20.NewAllowanceRequest(s.asset, s.actor, s.vault))
	if err == nil && allowance.Sign() > 0 {
		signed, err := s.erc.Approve(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), erc20.NewApproveRequest(s.asset, s.vault, big.NewInt(0)))
		if err == nil {
			hash, _ := signed.Hash()
			receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
			err = waitErr
			if waitErr == nil {
				s.txs = append(s.txs, spokeTx{Step: "cleanup reset " + s.symbol + " allowance", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
			}
		}
		s.T().Logf("\treset %s allowance to the vault (was %s): err %v", s.symbol, allowance, err)
	}
	shareAllowance, err := s.ts.Allowance(ctx, nil, erc20.NewAllowanceRequest(s.vault, s.actor, s.relayer))
	if err == nil && shareAllowance.Sign() > 0 {
		signed, err := s.ts.Approve(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), erc20.NewApproveRequest(s.vault, s.relayer, big.NewInt(0)))
		if err == nil {
			hash, _ := signed.Hash()
			receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
			err = waitErr
			if waitErr == nil {
				s.txs = append(s.txs, spokeTx{Step: "cleanup reset share allowance", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
			}
		}
		s.T().Logf("\treset share allowance to the relayer (was %s): err %v", shareAllowance, err)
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
	endAsset, _ := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.asset, s.actor))
	endShares, _ := s.ts.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.vault, s.actor))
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
	startAssetText, _ := ops.FormatUnits(s.startAsset, s.decimals)
	endAssetText, _ := ops.FormatUnits(endAsset, s.decimals)
	assetDeltaText, _ := ops.FormatUnits(new(big.Int).Sub(endAsset, s.startAsset), s.decimals)
	endSharesText, _ := ops.FormatUnits(endShares, s.decimals)
	s.T().Logf("Balances  %-10s %-26s %-26s %s", "", "start", "end", "change")
	s.T().Logf("\t%-10s %-26s %-26s %s", s.NativeSymbol, startNativeText, endNativeText, nativeDeltaText)
	s.T().Logf("\t%-10s %-26s %-26s %s", s.symbol, startAssetText, endAssetText, assetDeltaText)
	s.T().Logf("\t%-10s %-26s %-26s %s", s.shareSymbol, "0", endSharesText, endSharesText)

	depositedText, _ := ops.FormatUnits(s.deposited, s.decimals)
	withdrawnText, _ := ops.FormatUnits(s.withdrawn, s.decimals)
	yieldText, _ := ops.FormatUnits(new(big.Int).Sub(s.withdrawn, s.deposited), s.decimals)
	s.T().Logf("Flow")
	s.T().Logf("\tdeposited %s %s, withdrew %s %s, difference %s %s (supply interest minus share rounding)", depositedText, s.symbol, withdrawnText, s.symbol, yieldText, s.symbol)
	s.T().Logf("\tminted %s shares, burned %s shares", s.minted, s.burned)
	other := new(big.Int).Add(nativeDelta, feeTotal)
	other.Add(other, relayerLeft).Sub(other, s.leftover)
	otherText, _ := ops.FormatUnits(new(big.Int).Neg(other), s.nd)
	startLeftText, _ := ops.FormatUnits(s.leftover, s.nd)
	s.T().Logf("\tnative change %s = -fees %s + relayer start %s - relayer left %s - other %s (0 expected)", nativeDeltaText, feeTotalText, startLeftText, leftText, otherText)
}
