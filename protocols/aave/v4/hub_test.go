package v4

import (
	"errors"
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
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

type HubSuite struct {
	suite.Suite

	RPCURL string
	Label  string
	HubHex string
	Spokes []string

	client   rpc.Client
	h        *Hub
	s        *Spoke
	erc      *erc20.ERC20
	hub      *types.Address
	opts     *bind.CallOptions
	block    uint64
	stranger *types.Address
	assets   []*HubAsset
	symbols  []string
}

func TestHubSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	if len(c.Addresses.Protocol.Aave.V4) == 0 {
		t.Skip("testenv: no Aave V4 deployment configured for this network")
	}
	for _, d := range c.Addresses.Protocol.Aave.V4 {
		var spokes []string
		for _, sp := range d.Spokes {
			spokes = append(spokes, sp.Spoke)
		}
		for _, h := range d.Hubs {
			t.Run(d.Deployment+"/"+h.Name, func(t *testing.T) {
				suite.Run(t, &HubSuite{
					RPCURL: c.RPCURL,
					Label:  d.Deployment + "/" + h.Name,
					HubHex: h.Hub,
					Spokes: spokes,
				})
			})
		}
	}
}

func (s *HubSuite) SetupSuite() {
	ctx := s.T().Context()
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.h = NewHub(s.client)
	s.s = NewSpoke(s.client)
	s.erc = erc20.New(s.client)
	s.hub = types.MustNewAddressFromHex(s.HubHex)

	var head string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHBlockNumber("1", &head)))
	s.opts = bind.NewCallOptions().WithBlock(head)
	n, err := strconv.ParseUint(head, 0, 64)
	s.Require().NoError(err)
	s.block = n

	key, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.stranger = core.PubkeyToAddress(key.PublicKey())

	count, err := s.h.GetAssetCount(ctx, s.opts, NewHubRequest(s.hub))
	s.Require().NoError(err)
	s.Require().Positive(count.Sign())
	for i := range count.Int64() {
		a, err := s.h.GetAsset(ctx, s.opts, NewHubAssetRequest(s.hub, big.NewInt(i)))
		s.Require().NoError(err, "asset %d", i)
		symbol, err := s.erc.Symbol(ctx, s.opts, erc20.NewSymbolRequest(a.Underlying))
		if err != nil {
			s.T().Logf("asset %d symbol unreadable: %v", i, err)
			symbol = a.Underlying.String()
		}
		s.assets = append(s.assets, a)
		s.symbols = append(s.symbols, symbol)
	}
	s.T().Logf("%s hub %s, %d assets at block %d", s.Label, s.hub, len(s.assets), s.block)
}

func (s *HubSuite) Test01ConstantsAndAuthority() {
	ctx := s.T().Context()
	req := NewHubRequest(s.hub)

	spokeCap, err := s.h.GetMaxAllowedSpokeCap(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().Positive(spokeCap.Sign())
	s.Require().LessOrEqual(spokeCap.BitLen(), 40)
	maxDecimals, err := s.h.GetMaxAllowedUnderlyingDecimals(ctx, s.opts, req)
	s.Require().NoError(err)
	minDecimals, err := s.h.GetMinAllowedUnderlyingDecimals(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().LessOrEqual(minDecimals, maxDecimals)
	threshold, err := s.h.GetMaxRiskPremiumThreshold(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().Positive(threshold.Sign())
	authority, err := s.h.GetAuthority(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().False(authority.IsZero())
	for i, a := range s.assets {
		s.Require().GreaterOrEqual(a.Decimals, minDecimals, "asset %d decimals", i)
		s.Require().LessOrEqual(a.Decimals, maxDecimals, "asset %d decimals", i)
	}

	s.T().Logf("Hub %s Test01ConstantsAndAuthority Result", s.hub)
	s.T().Logf("\tMAX_ALLOWED_SPOKE_CAP %s MAX_RISK_PREMIUM_THRESHOLD %s decimals [%d, %d] authority %s", spokeCap, threshold, minDecimals, maxDecimals, authority)
	s.T().Logf("\tsummary: %s has %d assets, all within decimals [%d, %d], guarded by %s", s.Label, len(s.assets), minDecimals, maxDecimals, authority)
}

func (s *HubSuite) Test02AssetsMatchGetters() {
	ctx := s.T().Context()

	s.T().Logf("Hub %s Test02AssetsMatchGetters Result", s.hub)
	for i, a := range s.assets {
		req := NewHubAssetRequest(s.hub, big.NewInt(int64(i)))
		s.Require().False(a.Underlying.IsZero(), "asset %d underlying", i)
		s.Require().False(a.IRStrategy.IsZero(), "asset %d irStrategy", i)
		s.Require().False(a.FeeReceiver.IsZero(), "asset %d feeReceiver", i)
		s.Require().LessOrEqual(a.LiquidityFee, uint16(10_000), "asset %d liquidity fee", i)

		uad, err := s.h.GetAssetUnderlyingAndDecimals(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().True(uad.Underlying.Equal(a.Underlying), "asset %d underlying", i)
		s.Require().Equal(a.Decimals, uad.Decimals, "asset %d decimals", i)
		decimals, err := s.erc.Decimals(ctx, s.opts, erc20.NewDecimalsRequest(a.Underlying))
		s.Require().NoError(err)
		s.Require().Equal(a.Decimals, decimals, "asset %d token decimals", i)

		config, err := s.h.GetAssetConfig(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().True(config.FeeReceiver.Equal(a.FeeReceiver), "asset %d feeReceiver", i)
		s.Require().Equal(a.LiquidityFee, config.LiquidityFee, "asset %d liquidity fee", i)
		s.Require().True(config.IRStrategy.Equal(a.IRStrategy), "asset %d irStrategy", i)
		s.Require().True(config.ReinvestmentController.Equal(a.ReinvestmentController), "asset %d reinvestment controller", i)

		liquidity, err := s.h.GetAssetLiquidity(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().Zero(liquidity.Cmp(a.Liquidity), "asset %d liquidity", i)
		addedShares, err := s.h.GetAddedShares(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().Zero(addedShares.Cmp(a.AddedShares), "asset %d added shares", i)
		swept, err := s.h.GetAssetSwept(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().Zero(swept.Cmp(a.Swept), "asset %d swept", i)
		drawnShares, err := s.h.GetAssetDrawnShares(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().Zero(drawnShares.Cmp(a.DrawnShares), "asset %d drawn shares", i)
		deficit, err := s.h.GetAssetDeficitRay(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().Zero(deficit.Cmp(a.DeficitRay), "asset %d deficit", i)
		premium, err := s.h.GetAssetPremiumData(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().Zero(premium.Shares.Cmp(a.PremiumShares), "asset %d premium shares", i)
		s.Require().Zero(premium.OffsetRay.Cmp(a.PremiumOffsetRay), "asset %d premium offset", i)

		index, err := s.h.GetAssetDrawnIndex(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().GreaterOrEqual(index.Cmp(a.DrawnIndex), 0, "asset %d drawn index %s below stored %s", i, index, a.DrawnIndex)
		rate, err := s.h.GetAssetDrawnRate(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().GreaterOrEqual(rate.Sign(), 0)
		fees, err := s.h.GetAssetAccruedFees(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().GreaterOrEqual(fees.Cmp(a.RealizedFees), 0, "asset %d accrued fees %s below realized %s", i, fees, a.RealizedFees)

		owed, err := s.h.GetAssetOwed(ctx, s.opts, req)
		s.Require().NoError(err)
		total, err := s.h.GetAssetTotalOwed(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().Zero(total.Cmp(new(big.Int).Add(owed.Drawn, owed.Premium)), "asset %d total owed", i)
		premiumRay, err := s.h.GetAssetPremiumRay(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().GreaterOrEqual(premiumRay.Sign(), 0)
		added, err := s.h.GetAddedAssets(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().GreaterOrEqual(added.Cmp(a.Liquidity), 0, "asset %d added %s below liquidity %s", i, added, a.Liquidity)

		addedText, _ := ops.FormatUnits(added, a.Decimals)
		liquidityText, _ := ops.FormatUnits(a.Liquidity, a.Decimals)
		owedText, _ := ops.FormatUnits(total, a.Decimals)
		feesText, _ := ops.FormatUnits(fees, a.Decimals)
		s.T().Logf("\t[%d] %s %s decimals %d fee %d bps irStrategy %s feeReceiver %s reinvestment %s", i, s.symbols[i], a.Underlying, a.Decimals, a.LiquidityFee, a.IRStrategy, a.FeeReceiver, a.ReinvestmentController)
		s.T().Logf("\t    liquidity %s addedShares %s drawnShares %s premiumShares %s premiumOffsetRay %s swept %s deficitRay %s", a.Liquidity, a.AddedShares, a.DrawnShares, a.PremiumShares, a.PremiumOffsetRay, a.Swept, a.DeficitRay)
		s.T().Logf("\t    drawnIndex stored %s now %s drawnRate stored %s now %s updated %s owed drawn %s premium %s premiumRay %s", a.DrawnIndex, index, a.DrawnRate, rate, a.LastUpdateTimestamp, owed.Drawn, owed.Premium, premiumRay)
		s.T().Logf("\t    summary: %s supplied %s, idle %s, owed %s, fees %s", s.symbols[i], addedText, liquidityText, owedText, feesText)
	}
	s.T().Logf("\tsummary: %d assets on %s match their per-field getters at block %d", len(s.assets), s.Label, s.block)
}

func (s *HubSuite) Test03AssetIDRoundTrip() {
	ctx := s.T().Context()

	s.T().Logf("Hub %s Test03AssetIDRoundTrip Result", s.hub)
	for i, a := range s.assets {
		ur := NewHubUnderlyingRequest(s.hub, a.Underlying)
		listed, err := s.h.IsUnderlyingListed(ctx, s.opts, ur)
		s.Require().NoError(err)
		s.Require().True(listed, "asset %d listed", i)
		id, err := s.h.GetAssetID(ctx, s.opts, ur)
		s.Require().NoError(err)
		s.Require().Equal(int64(i), id.Int64(), "asset %d round trip through %s", i, a.Underlying)
		s.T().Logf("\t%s %s -> asset %s", s.symbols[i], a.Underlying, id)
	}

	ur := NewHubUnderlyingRequest(s.hub, s.stranger)
	listed, err := s.h.IsUnderlyingListed(ctx, s.opts, ur)
	s.Require().NoError(err)
	s.Require().False(listed)
	_, notListed := s.h.GetAssetID(ctx, s.opts, ur)
	s.Require().ErrorIs(notListed, ErrAssetNotListed)
	past, err := s.h.GetAsset(ctx, s.opts, NewHubAssetRequest(s.hub, big.NewInt(int64(len(s.assets)))))
	s.Require().NoError(err)
	s.Require().True(past.Underlying.IsZero())

	s.T().Logf("\tstranger %s unlisted: %v, asset %d underlying %s", s.stranger, notListed, len(s.assets), past.Underlying)
	s.T().Logf("\tsummary: %d underlyings round trip to their asset IDs, unknown tokens revert with ErrAssetNotListed", len(s.assets))
}

func (s *HubSuite) Test04SpokesListedAndSumToAsset() {
	ctx := s.T().Context()
	total := 0

	s.T().Logf("Hub %s Test04SpokesListedAndSumToAsset Result", s.hub)
	for i, a := range s.assets {
		id := big.NewInt(int64(i))
		count, err := s.h.GetSpokeCount(ctx, s.opts, NewHubAssetRequest(s.hub, id))
		s.Require().NoError(err)
		s.Require().Positive(count.Sign(), "asset %d spokes", i)

		added, drawn, premium, offset := new(big.Int), new(big.Int), new(big.Int), new(big.Int)
		feeReceiverListed := false
		s.T().Logf("\t[%d] %s %d spokes", i, s.symbols[i], count.Int64())
		for j := range count.Int64() {
			sp, err := s.h.GetSpokeAddress(ctx, s.opts, NewGetSpokeAddressRequest(s.hub, id, big.NewInt(j)))
			s.Require().NoError(err)
			req := NewHubAssetSpokeRequest(s.hub, id, sp)
			listed, err := s.h.IsSpokeListed(ctx, s.opts, req)
			s.Require().NoError(err)
			s.Require().True(listed, "asset %d spoke %s", i, sp)
			feeReceiverListed = feeReceiverListed || sp.Equal(a.FeeReceiver)

			data, err := s.h.GetSpoke(ctx, s.opts, req)
			s.Require().NoError(err)
			config, err := s.h.GetSpokeConfig(ctx, s.opts, req)
			s.Require().NoError(err)
			s.Require().Zero(config.AddCap.Cmp(data.AddCap), "asset %d spoke %s add cap", i, sp)
			s.Require().Zero(config.DrawCap.Cmp(data.DrawCap), "asset %d spoke %s draw cap", i, sp)
			s.Require().Zero(config.RiskPremiumThreshold.Cmp(data.RiskPremiumThreshold), "asset %d spoke %s threshold", i, sp)
			s.Require().Equal(data.Active, config.Active, "asset %d spoke %s active", i, sp)
			s.Require().Equal(data.Halted, config.Halted, "asset %d spoke %s halted", i, sp)

			addedShares, err := s.h.GetSpokeAddedShares(ctx, s.opts, req)
			s.Require().NoError(err)
			s.Require().Zero(addedShares.Cmp(data.AddedShares), "asset %d spoke %s added shares", i, sp)
			drawnShares, err := s.h.GetSpokeDrawnShares(ctx, s.opts, req)
			s.Require().NoError(err)
			s.Require().Zero(drawnShares.Cmp(data.DrawnShares), "asset %d spoke %s drawn shares", i, sp)
			deficit, err := s.h.GetSpokeDeficitRay(ctx, s.opts, req)
			s.Require().NoError(err)
			s.Require().Zero(deficit.Cmp(data.DeficitRay), "asset %d spoke %s deficit", i, sp)
			pd, err := s.h.GetSpokePremiumData(ctx, s.opts, req)
			s.Require().NoError(err)
			s.Require().Zero(pd.Shares.Cmp(data.PremiumShares), "asset %d spoke %s premium shares", i, sp)
			s.Require().Zero(pd.OffsetRay.Cmp(data.PremiumOffsetRay), "asset %d spoke %s premium offset", i, sp)
			owed, err := s.h.GetSpokeOwed(ctx, s.opts, req)
			s.Require().NoError(err)
			totalOwed, err := s.h.GetSpokeTotalOwed(ctx, s.opts, req)
			s.Require().NoError(err)
			s.Require().Zero(totalOwed.Cmp(new(big.Int).Add(owed.Drawn, owed.Premium)), "asset %d spoke %s total owed", i, sp)
			premiumRay, err := s.h.GetSpokePremiumRay(ctx, s.opts, req)
			s.Require().NoError(err)
			assets, err := s.h.GetSpokeAddedAssets(ctx, s.opts, req)
			s.Require().NoError(err)

			added.Add(added, data.AddedShares)
			drawn.Add(drawn, data.DrawnShares)
			premium.Add(premium, data.PremiumShares)
			offset.Add(offset, data.PremiumOffsetRay)
			assetsText, _ := ops.FormatUnits(assets, a.Decimals)
			owedText, _ := ops.FormatUnits(totalOwed, a.Decimals)
			s.T().Logf("\t    spoke %s active %v halted %v addCap %s drawCap %s threshold %s addedShares %s drawnShares %s premiumShares %s premiumOffsetRay %s premiumRay %s deficitRay %s", sp, data.Active, data.Halted, data.AddCap, data.DrawCap, data.RiskPremiumThreshold, data.AddedShares, data.DrawnShares, data.PremiumShares, data.PremiumOffsetRay, premiumRay, data.DeficitRay)
			s.T().Logf("\t    summary: spoke %s supplied %s %s, owes %s %s", sp, assetsText, s.symbols[i], owedText, s.symbols[i])
		}
		s.Require().True(feeReceiverListed, "asset %d fee receiver %s listed", i, a.FeeReceiver)
		s.Require().Zero(added.Cmp(a.AddedShares), "asset %d added shares sum %s vs %s", i, added, a.AddedShares)
		s.Require().Zero(drawn.Cmp(a.DrawnShares), "asset %d drawn shares sum %s vs %s", i, drawn, a.DrawnShares)
		s.Require().Zero(premium.Cmp(a.PremiumShares), "asset %d premium shares sum %s vs %s", i, premium, a.PremiumShares)
		s.Require().Zero(offset.Cmp(a.PremiumOffsetRay), "asset %d premium offset sum %s vs %s", i, offset, a.PremiumOffsetRay)
		total += int(count.Int64())
	}
	s.T().Logf("\tsummary: %d spoke listings across %d assets, every spoke listed and share sums equal the asset totals", total, len(s.assets))
}

func (s *HubSuite) Test05SpokeReservesMatchHub() {
	ctx := s.T().Context()
	matched := 0

	s.T().Logf("Hub %s Test05SpokeReservesMatchHub Result", s.hub)
	for _, hex := range s.Spokes {
		spoke := types.MustNewAddressFromHex(hex)
		count, err := s.s.GetReserveCount(ctx, s.opts, NewSpokeRequest(spoke))
		s.Require().NoError(err)
		for i := range count.Int64() {
			rr := NewSpokeReserveRequest(spoke, big.NewInt(i))
			r, err := s.s.GetReserve(ctx, s.opts, rr)
			s.Require().NoError(err)
			if !r.Hub.Equal(s.hub) {
				continue
			}
			s.Require().Less(int(r.AssetID), len(s.assets), "spoke %s reserve %d asset", spoke, i)
			a := s.assets[r.AssetID]
			s.Require().True(r.Underlying.Equal(a.Underlying), "spoke %s reserve %d underlying", spoke, i)
			s.Require().Equal(a.Decimals, r.Decimals, "spoke %s reserve %d decimals", spoke, i)

			req := NewHubAssetSpokeRequest(s.hub, big.NewInt(int64(r.AssetID)), spoke)
			listed, err := s.h.IsSpokeListed(ctx, s.opts, req)
			s.Require().NoError(err)
			s.Require().True(listed, "spoke %s reserve %d listed", spoke, i)
			hubAssets, err := s.h.GetSpokeAddedAssets(ctx, s.opts, req)
			s.Require().NoError(err)
			supplied, err := s.s.GetReserveSuppliedAssets(ctx, s.opts, rr)
			s.Require().NoError(err)
			s.Require().Zero(hubAssets.Cmp(supplied), "spoke %s reserve %d supplied %s vs hub %s", spoke, i, supplied, hubAssets)
			hubShares, err := s.h.GetSpokeAddedShares(ctx, s.opts, req)
			s.Require().NoError(err)
			shares, err := s.s.GetReserveSuppliedShares(ctx, s.opts, rr)
			s.Require().NoError(err)
			s.Require().Zero(hubShares.Cmp(shares), "spoke %s reserve %d shares %s vs hub %s", spoke, i, shares, hubShares)
			hubOwed, err := s.h.GetSpokeOwed(ctx, s.opts, req)
			s.Require().NoError(err)
			debt, err := s.s.GetReserveDebt(ctx, s.opts, rr)
			s.Require().NoError(err)
			s.Require().Zero(hubOwed.Drawn.Cmp(debt.Drawn), "spoke %s reserve %d drawn %s vs hub %s", spoke, i, debt.Drawn, hubOwed.Drawn)
			s.Require().Zero(hubOwed.Premium.Cmp(debt.Premium), "spoke %s reserve %d premium %s vs hub %s", spoke, i, debt.Premium, hubOwed.Premium)

			suppliedText, _ := ops.FormatUnits(supplied, a.Decimals)
			drawnText, _ := ops.FormatUnits(debt.Drawn, a.Decimals)
			premiumText, _ := ops.FormatUnits(debt.Premium, a.Decimals)
			s.T().Logf("\tspoke %s reserve %d -> asset %d %s supplied %s shares %s drawn %s premium %s", spoke, i, r.AssetID, s.symbols[r.AssetID], supplied, shares, debt.Drawn, debt.Premium)
			s.T().Logf("\t    summary: %s supplied %s, drawn %s, premium %s (hub and spoke agree)", s.symbols[r.AssetID], suppliedText, drawnText, premiumText)
			matched++
		}
	}
	s.T().Logf("\tsummary: %d spoke reserves of %d testenv spokes point at this hub and match its per-spoke totals", matched, len(s.Spokes))
}

func (s *HubSuite) Test06PreviewsAreConsistent() {
	ctx := s.T().Context()
	one := big.NewInt(1)

	s.T().Logf("Hub %s Test06PreviewsAreConsistent Result", s.hub)
	for i, a := range s.assets {
		id := big.NewInt(int64(i))
		unit := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(a.Decimals)), nil)

		addShares, err := s.h.PreviewAddByAssets(ctx, s.opts, NewHubPreviewRequest(s.hub, id, unit))
		s.Require().NoError(err)
		removeShares, err := s.h.PreviewRemoveByAssets(ctx, s.opts, NewHubPreviewRequest(s.hub, id, unit))
		s.Require().NoError(err)
		s.Require().GreaterOrEqual(removeShares.Cmp(addShares), 0, "asset %d remove shares %s below add shares %s", i, removeShares, addShares)
		s.Require().LessOrEqual(new(big.Int).Sub(removeShares, addShares).Cmp(one), 0, "asset %d add/remove shares gap", i)
		addAssets, err := s.h.PreviewAddByShares(ctx, s.opts, NewHubPreviewRequest(s.hub, id, addShares))
		s.Require().NoError(err)
		s.Require().LessOrEqual(addAssets.Cmp(unit), 0, "asset %d add round trip %s above %s", i, addAssets, unit)
		removeAssets, err := s.h.PreviewRemoveByShares(ctx, s.opts, NewHubPreviewRequest(s.hub, id, addShares))
		s.Require().NoError(err)
		s.Require().LessOrEqual(removeAssets.Cmp(addAssets), 0, "asset %d remove assets %s above add assets %s", i, removeAssets, addAssets)
		s.Require().LessOrEqual(new(big.Int).Sub(addAssets, removeAssets).Cmp(one), 0, "asset %d add/remove assets gap", i)

		drawShares, err := s.h.PreviewDrawByAssets(ctx, s.opts, NewHubPreviewRequest(s.hub, id, unit))
		s.Require().NoError(err)
		restoreShares, err := s.h.PreviewRestoreByAssets(ctx, s.opts, NewHubPreviewRequest(s.hub, id, unit))
		s.Require().NoError(err)
		s.Require().GreaterOrEqual(drawShares.Cmp(restoreShares), 0, "asset %d draw shares %s below restore shares %s", i, drawShares, restoreShares)
		s.Require().LessOrEqual(new(big.Int).Sub(drawShares, restoreShares).Cmp(one), 0, "asset %d draw/restore shares gap", i)
		drawAssets, err := s.h.PreviewDrawByShares(ctx, s.opts, NewHubPreviewRequest(s.hub, id, drawShares))
		s.Require().NoError(err)
		restoreAssets, err := s.h.PreviewRestoreByShares(ctx, s.opts, NewHubPreviewRequest(s.hub, id, drawShares))
		s.Require().NoError(err)
		s.Require().GreaterOrEqual(restoreAssets.Cmp(drawAssets), 0, "asset %d restore assets %s below draw assets %s", i, restoreAssets, drawAssets)
		s.Require().LessOrEqual(new(big.Int).Sub(restoreAssets, drawAssets).Cmp(one), 0, "asset %d draw/restore assets gap", i)
		s.Require().GreaterOrEqual(drawAssets.Cmp(unit), 0, "asset %d draw round trip %s below %s", i, drawAssets, unit)

		unitText, _ := ops.FormatUnits(unit, a.Decimals)
		s.T().Logf("\t[%d] %s %s: add %s / remove %s shares, add shares back %s / remove %s, draw %s / restore %s shares, draw shares back %s / restore %s", i, s.symbols[i], unit, addShares, removeShares, addAssets, removeAssets, drawShares, restoreShares, drawAssets, restoreAssets)
		s.T().Logf("\t    summary: %s %s mints %s supply shares and adds %s drawn shares", unitText, s.symbols[i], addShares, drawShares)
	}
	s.T().Logf("\tsummary: up and down rounding previews differ by at most 1 for all %d assets", len(s.assets))
}

func (s *HubSuite) Test07RevertsMapToSentinels() {
	ctx := s.T().Context()

	_, notListed := s.h.GetAssetID(ctx, s.opts, NewHubUnderlyingRequest(s.hub, s.stranger))
	s.Require().ErrorIs(notListed, ErrAssetNotListed)
	var rpcErr *rpc.ResponseError
	s.Require().True(errors.As(notListed, &rpcErr))
	listed, err := s.h.IsSpokeListed(ctx, s.opts, NewHubAssetSpokeRequest(s.hub, big.NewInt(0), s.stranger))
	s.Require().NoError(err)
	s.Require().False(listed)
	count, err := s.h.GetSpokeCount(ctx, s.opts, NewHubAssetRequest(s.hub, big.NewInt(int64(len(s.assets)))))
	s.Require().NoError(err)
	s.Require().Zero(count.Sign())

	s.T().Logf("Hub %s Test07RevertsMapToSentinels Result", s.hub)
	s.T().Logf("\tgetAssetId(stranger) -> %v (rpc code %d)", notListed, rpcErr.Code)
	s.T().Logf("\tsummary: unknown underlying maps to ErrAssetNotListed, stranger spoke unlisted, asset %d has no spokes", len(s.assets))
}
