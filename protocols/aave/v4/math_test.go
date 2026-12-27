package v4

import (
	"math/big"
	"slices"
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
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type MathSuite struct {
	suite.Suite

	RPCURL      string
	Label       string
	HubNames    []string
	HubHexes    []string
	SpokeNames  []string
	SpokeHexes  []string
	OracleHexes []string

	client    rpc.Client
	h         *Hub
	s         *Spoke
	o         *AaveOracle
	erc       *erc20.ERC20
	opts      *bind.CallOptions
	block     uint64
	timestamp uint64
	hubs      []*types.Address
	assets    [][]*HubAsset
	symbols   [][]string
	spokes    []*types.Address
	oracles   []*types.Address
	reserves  [][]*Reserve
	users     [][]*types.Address
}

func TestMathSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	if len(c.Addresses.Protocol.Aave.V4) == 0 {
		t.Skip("testenv: no Aave V4 deployment configured for this network")
	}
	for _, d := range c.Addresses.Protocol.Aave.V4 {
		m := &MathSuite{RPCURL: c.RPCURL, Label: d.Deployment}
		for _, h := range d.Hubs {
			m.HubNames = append(m.HubNames, h.Name)
			m.HubHexes = append(m.HubHexes, h.Hub)
		}
		for _, sp := range d.Spokes {
			m.SpokeNames = append(m.SpokeNames, sp.Name)
			m.SpokeHexes = append(m.SpokeHexes, sp.Spoke)
			m.OracleHexes = append(m.OracleHexes, sp.Oracle)
		}
		t.Run(d.Deployment, func(t *testing.T) {
			suite.Run(t, m)
		})
	}
}

func (s *MathSuite) SetupSuite() {
	ctx := s.T().Context()
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.h = NewHub(s.client)
	s.s = NewSpoke(s.client)
	s.o = NewAaveOracle(s.client)
	s.erc = erc20.New(s.client)

	var head string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHBlockNumber("1", &head)))
	s.opts = bind.NewCallOptions().WithBlock(head)
	var block core.Block
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBlockByNumber("block", head, false, &block)))
	s.Require().True(block.Found())
	s.block, s.timestamp = block.Number, block.Timestamp

	for k, hex := range s.HubHexes {
		hub := types.MustNewAddressFromHex(hex)
		count, err := s.h.GetAssetCount(ctx, s.opts, NewHubRequest(hub))
		s.Require().NoError(err)
		var assets []*HubAsset
		var symbols []string
		for i := range count.Int64() {
			a, err := s.h.GetAsset(ctx, s.opts, NewHubAssetRequest(hub, big.NewInt(i)))
			s.Require().NoError(err, "hub %s asset %d", s.HubNames[k], i)
			symbol, err := s.erc.Symbol(ctx, s.opts, erc20.NewSymbolRequest(a.Underlying))
			if err != nil {
				s.T().Logf("hub %s asset %d symbol unreadable: %v", s.HubNames[k], i, err)
				symbol = a.Underlying.String()
			}
			assets = append(assets, a)
			symbols = append(symbols, symbol)
		}
		s.hubs = append(s.hubs, hub)
		s.assets = append(s.assets, assets)
		s.symbols = append(s.symbols, symbols)
	}

	for k, hex := range s.SpokeHexes {
		spoke := types.MustNewAddressFromHex(hex)
		count, err := s.s.GetReserveCount(ctx, s.opts, NewSpokeRequest(spoke))
		s.Require().NoError(err)
		var reserves []*Reserve
		for i := range count.Int64() {
			r, err := s.s.GetReserve(ctx, s.opts, NewSpokeReserveRequest(spoke, big.NewInt(i)))
			s.Require().NoError(err, "spoke %s reserve %d", s.SpokeNames[k], i)
			reserves = append(reserves, r)
		}

		candidates := map[string]*types.Address{}
		windows := 0
		for offset := uint64(0); windows < 200 && offset+10 <= s.block && len(candidates) < 40; offset = offset*9/8 + 10 {
			windows++
			to := s.block - offset
			var logs []core.Log
			filter := rpc.NewLogFilter().WithFromBlock(encoding.Hex.EncodeUint64(to - 9)).WithToBlock(encoding.Hex.EncodeUint64(to)).WithAddresses(spoke)
			if err := s.client.Call(ctx, rpc.ETHGetLogs("1", filter, &logs)); err != nil {
				s.T().Logf("spoke %s: no older logs below block %d: %v", s.SpokeNames[k], to, err)
				break
			}
			supplies, err := ExtractSupplies(logs)
			s.Require().NoError(err)
			for _, e := range supplies {
				candidates[e.User.String()] = e.User
			}
			borrows, err := ExtractBorrows(logs)
			s.Require().NoError(err)
			for _, e := range borrows {
				candidates[e.User.String()] = e.User
			}
			repays, err := ExtractRepays(logs)
			s.Require().NoError(err)
			for _, e := range repays {
				candidates[e.User.String()] = e.User
			}
			withdraws, err := ExtractWithdraws(logs)
			s.Require().NoError(err)
			for _, e := range withdraws {
				candidates[e.User.String()] = e.User
			}
		}
		keys := make([]string, 0, len(candidates))
		for key := range candidates {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		var users []*types.Address
		for _, key := range keys {
			users = append(users, candidates[key])
		}

		s.spokes = append(s.spokes, spoke)
		s.oracles = append(s.oracles, types.MustNewAddressFromHex(s.OracleHexes[k]))
		s.reserves = append(s.reserves, reserves)
		s.users = append(s.users, users)
		s.T().Logf("spoke %s %s: %d reserves, %d candidate users from %d log windows", s.SpokeNames[k], spoke, len(reserves), len(users), windows)
	}
	s.T().Logf("%s: %d hubs, %d spokes at block %d (timestamp %d)", s.Label, len(s.hubs), len(s.spokes), s.block, s.timestamp)
}

func (s *MathSuite) Test01HubMathMatchesViews() {
	ctx := s.T().Context()
	checked, spokes := 0, 0

	s.T().Logf("Math %s Test01HubMathMatchesViews Result", s.Label)
	s.T().Logf("\tblock %d timestamp %d", s.block, s.timestamp)
	for k, hub := range s.hubs {
		s.T().Logf("\thub %s %s, %d assets", s.HubNames[k], hub, len(s.assets[k]))
		for i, a := range s.assets[k] {
			id := big.NewInt(int64(i))
			req := NewHubAssetRequest(hub, id)

			st, err := NewHubAssetState(a, s.timestamp)
			s.Require().NoError(err, "asset %d", i)
			index, err := s.h.GetAssetDrawnIndex(ctx, s.opts, req)
			s.Require().NoError(err)
			s.Require().Zero(st.DrawnIndex.Cmp(index), "asset %d drawn index %s vs hub %s", i, st.DrawnIndex, index)
			added, err := s.h.GetAddedAssets(ctx, s.opts, req)
			s.Require().NoError(err)
			s.Require().Zero(st.AddedAssets.Cmp(added), "asset %d added assets %s vs hub %s", i, st.AddedAssets, added)

			fees, err := UnrealizedFees(a, st.DrawnIndex)
			s.Require().NoError(err)
			accrued, err := s.h.GetAssetAccruedFees(ctx, s.opts, req)
			s.Require().NoError(err)
			s.Require().Zero(new(big.Int).Add(a.RealizedFees, fees).Cmp(accrued), "asset %d accrued fees %s + %s vs hub %s", i, a.RealizedFees, fees, accrued)

			owed, err := AssetOwed(a, s.timestamp)
			s.Require().NoError(err)
			hubOwed, err := s.h.GetAssetOwed(ctx, s.opts, req)
			s.Require().NoError(err)
			s.Require().Zero(owed.Drawn.Cmp(hubOwed.Drawn), "asset %d owed drawn %s vs hub %s", i, owed.Drawn, hubOwed.Drawn)
			s.Require().Zero(owed.Premium.Cmp(hubOwed.Premium), "asset %d owed premium %s vs hub %s", i, owed.Premium, hubOwed.Premium)
			premiumRay, err := PremiumRay(a.PremiumShares, a.PremiumOffsetRay, st.DrawnIndex)
			s.Require().NoError(err)
			hubPremiumRay, err := s.h.GetAssetPremiumRay(ctx, s.opts, req)
			s.Require().NoError(err)
			s.Require().Zero(premiumRay.Cmp(hubPremiumRay), "asset %d premium ray %s vs hub %s", i, premiumRay, hubPremiumRay)

			unit := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(a.Decimals)), nil)
			for _, x := range []*big.Int{big.NewInt(1), unit, new(big.Int).Add(new(big.Int).Mul(unit, big.NewInt(12345)), big.NewInt(7))} {
				preq := NewHubPreviewRequest(hub, id, x)
				v, err := st.PreviewAddByAssets(x)
				s.Require().NoError(err)
				h, err := s.h.PreviewAddByAssets(ctx, s.opts, preq)
				s.Require().NoError(err)
				s.Require().Zero(v.Cmp(h), "asset %d previewAddByAssets(%s) %s vs hub %s", i, x, v, h)
				v, err = st.PreviewAddByShares(x)
				s.Require().NoError(err)
				h, err = s.h.PreviewAddByShares(ctx, s.opts, preq)
				s.Require().NoError(err)
				s.Require().Zero(v.Cmp(h), "asset %d previewAddByShares(%s) %s vs hub %s", i, x, v, h)
				v, err = st.PreviewRemoveByAssets(x)
				s.Require().NoError(err)
				h, err = s.h.PreviewRemoveByAssets(ctx, s.opts, preq)
				s.Require().NoError(err)
				s.Require().Zero(v.Cmp(h), "asset %d previewRemoveByAssets(%s) %s vs hub %s", i, x, v, h)
				v, err = st.PreviewRemoveByShares(x)
				s.Require().NoError(err)
				h, err = s.h.PreviewRemoveByShares(ctx, s.opts, preq)
				s.Require().NoError(err)
				s.Require().Zero(v.Cmp(h), "asset %d previewRemoveByShares(%s) %s vs hub %s", i, x, v, h)
				v, err = st.PreviewDrawByAssets(x)
				s.Require().NoError(err)
				h, err = s.h.PreviewDrawByAssets(ctx, s.opts, preq)
				s.Require().NoError(err)
				s.Require().Zero(v.Cmp(h), "asset %d previewDrawByAssets(%s) %s vs hub %s", i, x, v, h)
				v, err = st.PreviewDrawByShares(x)
				s.Require().NoError(err)
				h, err = s.h.PreviewDrawByShares(ctx, s.opts, preq)
				s.Require().NoError(err)
				s.Require().Zero(v.Cmp(h), "asset %d previewDrawByShares(%s) %s vs hub %s", i, x, v, h)
				v, err = st.PreviewRestoreByAssets(x)
				s.Require().NoError(err)
				h, err = s.h.PreviewRestoreByAssets(ctx, s.opts, preq)
				s.Require().NoError(err)
				s.Require().Zero(v.Cmp(h), "asset %d previewRestoreByAssets(%s) %s vs hub %s", i, x, v, h)
				v, err = st.PreviewRestoreByShares(x)
				s.Require().NoError(err)
				h, err = s.h.PreviewRestoreByShares(ctx, s.opts, preq)
				s.Require().NoError(err)
				s.Require().Zero(v.Cmp(h), "asset %d previewRestoreByShares(%s) %s vs hub %s", i, x, v, h)
			}

			count, err := s.h.GetSpokeCount(ctx, s.opts, req)
			s.Require().NoError(err)
			for j := range count.Int64() {
				sp, err := s.h.GetSpokeAddress(ctx, s.opts, NewGetSpokeAddressRequest(hub, id, big.NewInt(j)))
				s.Require().NoError(err)
				sreq := NewHubAssetSpokeRequest(hub, id, sp)
				data, err := s.h.GetSpoke(ctx, s.opts, sreq)
				s.Require().NoError(err)
				assets, err := st.PreviewRemoveByShares(data.AddedShares)
				s.Require().NoError(err)
				hubAssets, err := s.h.GetSpokeAddedAssets(ctx, s.opts, sreq)
				s.Require().NoError(err)
				s.Require().Zero(assets.Cmp(hubAssets), "asset %d spoke %s added assets %s vs hub %s", i, sp, assets, hubAssets)
				pos := NewUserPosition(data.DrawnShares, data.PremiumShares, data.PremiumOffsetRay, data.AddedShares, 0)
				debt, err := UserDebt(pos, st.DrawnIndex)
				s.Require().NoError(err)
				spokeOwed, err := s.h.GetSpokeOwed(ctx, s.opts, sreq)
				s.Require().NoError(err)
				s.Require().Zero(debt.Drawn.Cmp(spokeOwed.Drawn), "asset %d spoke %s drawn %s vs hub %s", i, sp, debt.Drawn, spokeOwed.Drawn)
				s.Require().Zero(debt.Premium.Cmp(spokeOwed.Premium), "asset %d spoke %s premium %s vs hub %s", i, sp, debt.Premium, spokeOwed.Premium)
				pr, err := UserPremiumDebtRay(pos, st.DrawnIndex)
				s.Require().NoError(err)
				spokePremiumRay, err := s.h.GetSpokePremiumRay(ctx, s.opts, sreq)
				s.Require().NoError(err)
				s.Require().Zero(pr.Cmp(spokePremiumRay), "asset %d spoke %s premium ray %s vs hub %s", i, sp, pr, spokePremiumRay)
				spokes++
			}

			addedText, _ := ops.FormatUnits(st.AddedAssets, a.Decimals)
			owedText, _ := ops.FormatUnits(new(big.Int).Add(owed.Drawn, owed.Premium), a.Decimals)
			s.T().Logf("\t[%d] %s drawnIndex %s (stored %s, %ds stale) addedAssets %s accruedFees %s owed drawn %s premium %s premiumRay %s", i, s.symbols[k][i], st.DrawnIndex, a.DrawnIndex, s.timestamp-a.LastUpdateTimestamp.Uint64(), st.AddedAssets, accrued, owed.Drawn, owed.Premium, premiumRay)
			s.T().Logf("\t    summary: %s supplied %s owed %s, 24 previews and %d spokes match the hub", s.symbols[k][i], addedText, owedText, count.Int64())
			checked++
		}
	}
	if checked == 0 {
		s.T().Skipf("%s: no hub assets at block %d, nothing compared", s.Label, s.block)
	}
	s.T().Logf("\tsummary: %d assets and %d spoke listings across %d hubs recomputed from getAsset/getSpoke match every hub view wei for wei at block %d, 0 mismatches", checked, spokes, len(s.hubs), s.block)
}

func (s *MathSuite) Test02UserMathMatchesViews() {
	ctx := s.T().Context()
	assets := map[string]*HubAssetState{}
	prices := map[string]*big.Int{}
	users, empty, borrowers, reserves, views, bonuses, unpriced := 0, 0, 0, 0, 0, 0, 0

	s.T().Logf("Math %s Test02UserMathMatchesViews Result", s.Label)
	s.T().Logf("\tblock %d timestamp %d", s.block, s.timestamp)
	for k, spoke := range s.spokes {
		liq, err := s.s.GetLiquidationConfig(ctx, s.opts, NewSpokeRequest(spoke))
		s.Require().NoError(err)
		before, beforeEmpty, beforeBorrowers := users, empty, borrowers
		s.T().Logf("\tspoke %s %s, %d reserves, %d candidate users", s.SpokeNames[k], spoke, len(s.reserves[k]), len(s.users[k]))
		for _, user := range s.users[k] {
			if users-before >= 8 {
				break
			}
			var list []AccountReserve
			var ids []int
			for i, r := range s.reserves[k] {
				id := big.NewInt(int64(i))
				ureq := NewSpokeUserReserveRequest(spoke, id, user)
				status, err := s.s.GetUserReserveStatus(ctx, s.opts, ureq)
				s.Require().NoError(err)
				pos, err := s.s.GetUserPosition(ctx, s.opts, ureq)
				s.Require().NoError(err)
				if !status.UsingAsCollateral && !status.Borrowing && pos.SuppliedShares.Sign() == 0 && pos.DrawnShares.Sign() == 0 && pos.PremiumShares.Sign() == 0 {
					continue
				}

				key := r.Hub.String() + "/" + strconv.Itoa(int(r.AssetID))
				st, ok := assets[key]
				if !ok {
					a, err := s.h.GetAsset(ctx, s.opts, NewHubAssetRequest(r.Hub, big.NewInt(int64(r.AssetID))))
					s.Require().NoError(err)
					st, err = NewHubAssetState(a, s.timestamp)
					s.Require().NoError(err, "reserve %d asset", i)
					assets[key] = st
				}
				price, ok := prices[spoke.String()+"/"+strconv.Itoa(i)]
				if !ok {
					price, err = s.o.GetReservePrice(ctx, s.opts, NewOracleReserveRequest(s.oracles[k], id))
					s.Require().NoError(err, "reserve %d price", i)
					prices[spoke.String()+"/"+strconv.Itoa(i)] = price
				}
				dyn, err := s.s.GetDynamicReserveConfig(ctx, s.opts, NewGetDynamicReserveConfigRequest(spoke, id, pos.DynamicConfigKey))
				s.Require().NoError(err)

				debt, err := UserDebt(pos, st.DrawnIndex)
				s.Require().NoError(err)
				spokeDebt, err := s.s.GetUserDebt(ctx, s.opts, ureq)
				s.Require().NoError(err)
				s.Require().Zero(debt.Drawn.Cmp(spokeDebt.Drawn), "user %s reserve %d drawn %s vs spoke %s", user, i, debt.Drawn, spokeDebt.Drawn)
				s.Require().Zero(debt.Premium.Cmp(spokeDebt.Premium), "user %s reserve %d premium %s vs spoke %s", user, i, debt.Premium, spokeDebt.Premium)
				total, err := UserTotalDebt(pos, st.DrawnIndex)
				s.Require().NoError(err)
				spokeTotal, err := s.s.GetUserTotalDebt(ctx, s.opts, ureq)
				s.Require().NoError(err)
				s.Require().Zero(total.Cmp(spokeTotal), "user %s reserve %d total debt %s vs spoke %s", user, i, total, spokeTotal)
				premiumRay, err := UserPremiumDebtRay(pos, st.DrawnIndex)
				s.Require().NoError(err)
				spokePremiumRay, err := s.s.GetUserPremiumDebtRay(ctx, s.opts, ureq)
				s.Require().NoError(err)
				s.Require().Zero(premiumRay.Cmp(spokePremiumRay), "user %s reserve %d premium ray %s vs spoke %s", user, i, premiumRay, spokePremiumRay)
				supplied, err := st.PreviewRemoveByShares(pos.SuppliedShares)
				s.Require().NoError(err)
				spokeSupplied, err := s.s.GetUserSuppliedAssets(ctx, s.opts, ureq)
				s.Require().NoError(err)
				s.Require().Zero(supplied.Cmp(spokeSupplied), "user %s reserve %d supplied %s vs spoke %s", user, i, supplied, spokeSupplied)
				views += 4

				suppliedText, _ := ops.FormatUnits(supplied, r.Decimals)
				totalText, _ := ops.FormatUnits(total, r.Decimals)
				s.T().Logf("\t    user %s reserve %d collateral %t borrowing %t key %d cf %d supplied %s (%s shares) drawn %s premium %s premiumRay %s", user, i, status.UsingAsCollateral, status.Borrowing, pos.DynamicConfigKey, dyn.CollateralFactor, suppliedText, pos.SuppliedShares, debt.Drawn, debt.Premium, premiumRay)
				s.T().Logf("\t    summary: reserve %d supplies %s and owes %s, matching the spoke", i, suppliedText, totalText)
				list = append(list, AccountReserve{ReserveID: id, Status: status, Reserve: r, Position: pos, Config: dyn, Price: price, Asset: st})
				ids = append(ids, i)
				reserves++
			}

			acc, err := CalculateUserAccountData(list)
			s.Require().NoError(err, "user %s", user)
			spokeAcc, err := s.s.GetUserAccountData(ctx, s.opts, NewSpokeUserRequest(spoke, user))
			s.Require().NoError(err)
			s.Require().Zero(acc.RiskPremium.Cmp(spokeAcc.RiskPremium), "user %s risk premium %s vs spoke %s", user, acc.RiskPremium, spokeAcc.RiskPremium)
			s.Require().Zero(acc.AvgCollateralFactor.Cmp(spokeAcc.AvgCollateralFactor), "user %s avg collateral factor %s vs spoke %s", user, acc.AvgCollateralFactor, spokeAcc.AvgCollateralFactor)
			s.Require().Zero(acc.HealthFactor.Cmp(spokeAcc.HealthFactor), "user %s health factor %s vs spoke %s", user, acc.HealthFactor, spokeAcc.HealthFactor)
			s.Require().Zero(acc.TotalCollateralValue.Cmp(spokeAcc.TotalCollateralValue), "user %s collateral %s vs spoke %s", user, acc.TotalCollateralValue, spokeAcc.TotalCollateralValue)
			s.Require().Zero(acc.TotalDebtValueRay.Cmp(spokeAcc.TotalDebtValueRay), "user %s debt %s vs spoke %s", user, acc.TotalDebtValueRay, spokeAcc.TotalDebtValueRay)
			s.Require().Zero(acc.ActiveCollateralCount.Cmp(spokeAcc.ActiveCollateralCount), "user %s collateral count", user)
			s.Require().Zero(acc.BorrowCount.Cmp(spokeAcc.BorrowCount), "user %s borrow count", user)
			for j := range list {
				if !list[j].Status.Borrowing {
					continue
				}
				zeroed := slices.Clone(list)
				zeroed[j].Price = big.NewInt(0)
				_, err := CalculateUserAccountData(zeroed)
				s.Require().ErrorIs(err, ErrInvalidPrice, "user %s reserve %d priced at zero", user, ids[j])
				unpriced++
				break
			}

			for j, i := range ids {
				if (&list[j]).Config.CollateralFactor == 0 {
					continue
				}
				for _, hf := range []*big.Int{new(big.Int).SetUint64(liq.HealthFactorForMaxBonus), new(big.Int).SetUint64((liq.HealthFactorForMaxBonus + 1e18) / 2), big.NewInt(1e18 - 1)} {
					bonus, err := LiquidationBonus(liq, (&list[j]).Config.MaxLiquidationBonus, hf)
					s.Require().NoError(err)
					spokeBonus, err := s.s.GetLiquidationBonus(ctx, s.opts, NewGetLiquidationBonusRequest(spoke, big.NewInt(int64(i)), user, hf))
					s.Require().NoError(err)
					s.Require().Zero(bonus.Cmp(spokeBonus), "user %s reserve %d bonus at hf %s: %s vs spoke %s", user, i, hf, bonus, spokeBonus)
					bonuses++
				}
			}

			if len(list) == 0 {
				empty++
			}
			collateralText, _ := ops.FormatUnits(acc.TotalCollateralValue, 26)
			debtText, _ := ops.FormatUnits(new(big.Int).Quo(acc.TotalDebtValueRay, new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)), 26)
			hfText := "max"
			if acc.BorrowCount.Sign() > 0 {
				hfText, _ = ops.FormatUnits(acc.HealthFactor, 18)
			}
			s.T().Logf("\tuser %s: %d reserves, collateral %s debt %s riskPremium %s avgCF %s hf %s collaterals %s borrows %s", user, len(list), acc.TotalCollateralValue, acc.TotalDebtValueRay, acc.RiskPremium, acc.AvgCollateralFactor, acc.HealthFactor, acc.ActiveCollateralCount, acc.BorrowCount)
			s.T().Logf("\t    summary: $%s collateral, $%s debt, health factor %s, all 7 account fields match", collateralText, debtText, hfText)
			if acc.BorrowCount.Sign() > 0 {
				borrowers++
			}
			users++
		}
		s.T().Logf("\tspoke %s: %d of %d candidates checked, %d with positions, %d borrowers", s.SpokeNames[k], users-before, len(s.users[k]), users-before-(empty-beforeEmpty), borrowers-beforeBorrowers)
	}
	if users == empty {
		s.T().Skipf("%s: %d users checked but none holds a position at block %d, nothing compared", s.Label, users, s.block)
	}
	if borrowers == 0 {
		s.T().Skipf("%s: %d users with positions but no borrower at block %d, debt and health factor not compared", s.Label, users-empty, s.block)
	}
	s.T().Logf("\tsummary: %d users (%d without positions, %d borrowers) over %d user reserves on %d spokes, %d per-reserve views, %d account data and %d liquidation bonuses match wei for wei at block %d, 0 mismatches; %d borrowers with a debt price zeroed fail with ErrInvalidPrice", users, empty, borrowers, reserves, len(s.spokes), views, users, bonuses, s.block, unpriced)
}
