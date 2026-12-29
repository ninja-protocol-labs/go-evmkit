package morpho

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzMidnightDecodersNeverPanic$' -fuzztime=10s ./protocols/morpho
func FuzzMidnightDecodersNeverPanic(f *testing.F) {
	f.Add([]byte{}, uint64(0))
	f.Add(make([]byte, 416), uint64(1_800_000_000))
	f.Add([]byte{0xa0, 0x89, 0x6c, 0x2f}, uint64(1))

	f.Fuzz(func(t *testing.T, data []byte, timestamp uint64) {
		_, _ = DecodeMidnightToMarket(data)
		_, _ = DecodeMidnightMarketState(data)
		_, _ = DecodeMidnightUpdatedPosition(data)
		_, _ = DecodeMidnightRole(data)
		_, _ = DecodeMidnightBool(data)
		_, _ = DecodeMidnightUint128(data)
		_, _ = DecodeMidnightSettlementFee(data)
		_, _ = DecodeMidnightDefaultSettlementFeeCbp(data)
		_, _ = DecodeMidnightDefaultContinuousFee(data)
		_, _ = DecodeMidnightTouchMarket(data)
		require.Error(t, DecodeError(data))

		created, ok := midnightMarketCreatedEvent.Topic0()
		require.True(t, ok)
		take, ok := midnightTakeEvent.Topic0()
		require.True(t, ok)
		logs := []core.Log{
			{Topics: []types.Hash{*types.NewHashFromBytes(created[:]), *types.NewHashFromBytes(data[:min(len(data), 32)])}, Data: data},
			{Topics: []types.Hash{*types.NewHashFromBytes(take[:]), {}, {}, {}}, Data: data},
			{Data: data},
		}
		_, _ = ExtractMidnightMarketsCreated(logs)
		_, _ = ExtractMidnightTakes(logs)
		_, _ = ExtractMidnightRepays(logs)
		_, _ = ExtractMidnightLiquidations(logs)

		if s, err := DecodeMidnightMarketState(data); err == nil {
			_, _ = s.SettlementFee(new(big.Int).SetUint64(timestamp))
		}
		if p, err := DecodeMidnightPosition(data); err == nil {
			_, _ = p.UpdateView(new(big.Int).SetBytes(data[:min(len(data), 16)]), new(big.Int).SetUint64(timestamp), timestamp)
		}
		if m, err := DecodeMidnightToMarket(data); err == nil {
			_, _ = m.ID()
		}
	})
}

// go test -run '^$' -fuzz '^FuzzMidnightMarketRoundTrip$' -fuzztime=10s ./protocols/morpho
func FuzzMidnightMarketRoundTrip(f *testing.F) {
	f.Add(uint64(8453), []byte{0x83, 0x35}, uint8(2), uint64(860_000_000_000_000_000), uint64(1_801_234_800))
	f.Add(uint64(1), []byte{}, uint8(1), uint64(0), uint64(0))
	f.Add(uint64(0), make([]byte, 20), uint8(128), uint64(1_000_000_000_000_000_000), uint64(1)<<63)

	f.Fuzz(func(t *testing.T, chainID uint64, seed []byte, count uint8, lltv, maturity uint64) {
		n := int(count)%midnightMaxCollaterals + 1
		params := make([]MidnightCollateralParams, 0, n)
		for i := range n {
			token := make([]byte, 20)
			copy(token, seed[:min(len(seed), 18)])
			token[18] = byte((i + 1) >> 8)
			token[19] = byte(i + 1)
			params = append(params, *NewMidnightCollateralParams(types.NewAddressFromBytes(token), new(big.Int).SetUint64(lltv), new(big.Int).SetUint64(lltv/2), types.NewAddressFromBytes(seed[:min(len(seed), 20)])))
		}
		market := NewMidnightMarket(new(big.Int).SetUint64(chainID), types.MustNewAddressFromHex("0xAdedD8ab6dE832766Fedf0FaC4992E5C4D3EA18A"), types.MustNewAddressFromHex("0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913"), params, new(big.Int).SetUint64(maturity), new(big.Int).SetUint64(lltv), types.ZeroAddress(), types.NewAddressFromBytes(seed[:min(len(seed), 20)]))

		id, err := market.ID()
		require.NoError(t, err)
		value, err := market.Value()
		require.NoError(t, err)
		encoded, err := abi.Pack(abi.NewTypes(midnightMarketTuple), value)
		require.NoError(t, err)
		back, err := DecodeMidnightToMarket(encoded)
		require.NoError(t, err)
		require.Len(t, back.CollateralParams, n)
		again, err := back.ID()
		require.NoError(t, err)
		require.True(t, again.Equal(id))

		calldata, err := EncodeMidnightWithdraw(market, big.NewInt(1), market.LoanToken, market.Midnight)
		require.NoError(t, err)
		require.Equal(t, midnightWithdrawFn.SelectorBytes(), calldata[:4])
	})
}

// go test -run '^$' -fuzz '^FuzzMidnightUpdateViewNeverGrowsCredit$' -fuzztime=10s ./protocols/morpho
func FuzzMidnightUpdateViewNeverGrowsCredit(f *testing.F) {
	f.Add([]byte{0x0f, 0x42, 0x40}, []byte{0x27, 0x10}, []byte{}, []byte{0x19}, uint64(1000), uint64(2000), uint64(1500))
	f.Add([]byte{}, []byte{}, []byte{}, []byte{}, uint64(0), uint64(0), uint64(0))
	f.Add(make([]byte, 16), make([]byte, 16), make([]byte, 16), make([]byte, 16), uint64(1), uint64(1<<40), uint64(1<<41))

	f.Fuzz(func(t *testing.T, creditRaw, pendingRaw, lastLossRaw, lossRaw []byte, lastAccrual, maturity, timestamp uint64) {
		if len(creditRaw) > 16 {
			creditRaw = creditRaw[:16]
		}
		if len(pendingRaw) > 16 {
			pendingRaw = pendingRaw[:16]
		}
		if len(lastLossRaw) > 16 {
			lastLossRaw = lastLossRaw[:16]
		}
		if len(lossRaw) > 16 {
			lossRaw = lossRaw[:16]
		}
		credit := new(big.Int).SetBytes(creditRaw)
		pending := ops.BigMin(new(big.Int).SetBytes(pendingRaw), credit)
		lastLoss := new(big.Int).SetBytes(lastLossRaw)
		loss := new(big.Int).SetBytes(lossRaw)
		if loss.Cmp(lastLoss) < 0 {
			loss, lastLoss = lastLoss, loss
		}
		if timestamp < lastAccrual {
			timestamp, lastAccrual = lastAccrual, timestamp
		}
		p := NewMidnightPosition(credit, pending, lastLoss, new(big.Int).SetUint64(lastAccrual), big.NewInt(0), big.NewInt(0))

		u, err := p.UpdateView(loss, new(big.Int).SetUint64(maturity), timestamp)
		require.NoError(t, err)
		require.LessOrEqual(t, u.Credit.Cmp(credit), 0)
		require.LessOrEqual(t, u.PendingFee.Cmp(pending), 0)
		require.LessOrEqual(t, u.PendingFee.Cmp(u.Credit), 0)
		require.GreaterOrEqual(t, u.AccruedFee.Sign(), 0)
		face, err := u.FaceValue()
		require.NoError(t, err)
		require.LessOrEqual(t, face.Cmp(new(big.Int).Sub(credit, pending)), 0)

		later, err := p.UpdateView(loss, new(big.Int).SetUint64(maturity), timestamp+1)
		require.NoError(t, err)
		require.GreaterOrEqual(t, later.AccruedFee.Cmp(u.AccruedFee), 0)
		if lastAccrual < maturity && timestamp >= maturity {
			require.Zero(t, u.PendingFee.Sign())
		}

		decrease, err := u.PendingFeeDecrease(u.Credit)
		require.NoError(t, err)
		require.Zero(t, decrease.Cmp(u.PendingFee))
	})
}

// go test -run '^$' -fuzz '^FuzzMidnightSettlementFeeStaysBetweenBreakpoints$' -fuzztime=10s ./protocols/morpho
func FuzzMidnightSettlementFeeStaysBetweenBreakpoints(f *testing.F) {
	f.Add(uint16(10), uint16(20), uint16(30), uint16(40), uint16(50), uint16(60), uint16(70), uint64(1_296_000))
	f.Add(uint16(0), uint16(0), uint16(0), uint16(0), uint16(0), uint16(0), uint16(0), uint64(0))
	f.Add(uint16(65535), uint16(0), uint16(65535), uint16(0), uint16(65535), uint16(0), uint16(65535), uint64(1)<<63)

	f.Fuzz(func(t *testing.T, c0, c1, c2, c3, c4, c5, c6 uint16, ttm uint64) {
		cbps := [7]uint16{c0, c1, c2, c3, c4, c5, c6}
		s := NewMidnightMarketState(big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(0), cbps, 0, 4)

		fee, err := s.SettlementFee(new(big.Int).SetUint64(ttm))
		require.NoError(t, err)
		lo := uint64(65535)
		hi := uint64(0)
		for _, c := range cbps {
			lo = min(lo, uint64(c))
			hi = max(hi, uint64(c))
		}
		require.GreaterOrEqual(t, fee.Cmp(new(big.Int).Mul(new(big.Int).SetUint64(lo), midnightCbp)), 0)
		require.LessOrEqual(t, fee.Cmp(new(big.Int).Mul(new(big.Int).SetUint64(hi), midnightCbp)), 0)
		if ttm >= 360*86_400 {
			require.Zero(t, fee.Cmp(new(big.Int).Mul(big.NewInt(int64(c6)), midnightCbp)))
		}
	})
}
