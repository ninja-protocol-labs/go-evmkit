package stakehub

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzRedelegateRoundTrip$' -fuzztime=10s ./protocols/bsc/stakehub
func FuzzRedelegateRoundTrip(f *testing.F) {
	f.Add([]byte{0x0d, 0xe0, 0xb6, 0xb3, 0xa7, 0x64, 0x00, 0x00}, false, true)
	f.Add(make([]byte, 32), false, false)
	f.Add(append([]byte{0x01}, make([]byte, 32)...), false, true)
	f.Add([]byte{0x01}, true, false)
	f.Add([]byte{}, false, false)

	f.Fuzz(func(t *testing.T, sharesRaw []byte, negative bool, votePower bool) {
		if len(sharesRaw) > 40 {
			sharesRaw = sharesRaw[:40]
		}
		hub := types.MustNewAddressFromHex("0x0000000000000000000000000000000000002002")
		src := types.MustNewAddressFromHex("0x773760b0708a5Cc369c346993a0c225D8e4043B1")
		dst := types.MustNewAddressFromHex("0x696606f04f7597F444265657C8c13039Fd759b14")
		shares := new(big.Int).SetBytes(sharesRaw)
		if negative {
			shares.Neg(shares)
		}

		err := NewRedelegateRequest(hub, src, dst, shares, votePower).Validate()
		if shares.Sign() < 0 || shares.BitLen() > 256 {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)

		data, err := EncodeRedelegate(src, dst, shares, votePower)
		require.NoError(t, err)
		vals, err := redelegateFn.DecodeCall(data)
		require.NoError(t, err)
		require.True(t, vals[0].(*types.Address).Equal(src))
		require.True(t, vals[1].(*types.Address).Equal(dst))
		require.Zero(t, shares.Cmp(vals[2].(*big.Int)))
		require.Equal(t, votePower, vals[3].(bool))
	})
}

// go test -run '^$' -fuzz '^FuzzClaimBatchValidate$' -fuzztime=10s ./protocols/bsc/stakehub
func FuzzClaimBatchValidate(f *testing.F) {
	f.Add(uint8(2), uint8(2), uint64(0))
	f.Add(uint8(1), uint8(2), uint64(3))
	f.Add(uint8(0), uint8(0), uint64(0))
	f.Add(uint8(9), uint8(9), uint64(1<<40))

	f.Fuzz(func(t *testing.T, operatorCount, numberCount uint8, number uint64) {
		operatorCount %= 12
		numberCount %= 12
		hub := types.MustNewAddressFromHex("0x0000000000000000000000000000000000002002")
		operators := make([]*types.Address, operatorCount)
		for i := range operators {
			operators[i] = types.MustNewAddressFromHex("0x773760b0708a5Cc369c346993a0c225D8e4043B1")
		}
		numbers := make([]*big.Int, numberCount)
		for i := range numbers {
			numbers[i] = new(big.Int).SetUint64(number)
		}

		err := NewClaimBatchRequest(hub, operators, numbers).Validate()
		if operatorCount == 0 || operatorCount != numberCount {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)

		data, err := EncodeClaimBatch(operators, numbers)
		require.NoError(t, err)
		vals, err := claimBatchFn.DecodeCall(data)
		require.NoError(t, err)
		require.Len(t, vals[0].([]any), int(operatorCount))
		require.Len(t, vals[1].([]any), int(numberCount))
	})
}

// go test -run '^$' -fuzz '^FuzzDecodePagesNeverPanic$' -fuzztime=10s ./protocols/bsc/stakehub
func FuzzDecodePagesNeverPanic(f *testing.F) {
	page, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Address), abi.Slice(abi.Address), abi.Uint256), []types.Address{*types.MustNewAddressFromHex("0x773760b0708a5Cc369c346993a0c225D8e4043B1")}, []types.Address{*types.MustNewAddressFromHex("0x4AFc633E7B6bEB8e552ccddbE06Cca3754991E9A")}, big.NewInt(1))
	require.NoError(f, err)
	f.Add(page)
	f.Add(page[:96])
	f.Add([]byte{})
	f.Add(make([]byte, 160))

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1024 {
			data = data[:1024]
		}
		validators, err := DecodeValidators(data)
		if err == nil {
			require.Len(t, validators.Credits, len(validators.Operators))
			require.NotNil(t, validators.Total)
		}
		election, err := DecodeValidatorElectionInfo(data)
		if err == nil {
			require.Len(t, election.VotingPowers, len(election.ConsensusAddresses))
			require.Len(t, election.VoteAddresses, len(election.ConsensusAddresses))
		}
		nodes, err := DecodeNodeIDs(data)
		if err == nil {
			require.Len(t, nodes.NodeIDs, len(nodes.ConsensusAddresses))
		}
		_, _ = DecodeValidatorDescription(data)
		_, _ = DecodeValidatorCommission(data)
		request, err := DecodeUnbondRequest(data)
		if err == nil {
			again, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256), request.Shares, request.BNBAmount, request.UnlockTime)
			require.NoError(t, err)
			require.Equal(t, data[:96], again)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./protocols/bsc/stakehub
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	f.Add([]byte{0xdc, 0x6f, 0x0b, 0xdd})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0, 0x01})
	f.Add([]byte{0xb4, 0x12, 0x0f, 0x14, 0xff})
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1024 {
			data = data[:1024]
		}
		err := DecodeError(data)
		require.Error(t, err)
		known := errors.Is(err, ErrUnknown)
		if len(data) >= 4 {
			if sentinel, ok := customErrors[abi.Selector(data[:4])]; ok {
				require.ErrorIs(t, err, sentinel)
				known = true
			}
		}
		require.True(t, known, err)
	})
}

// go test -run '^$' -fuzz '^FuzzExtractDelegationEvents$' -fuzztime=10s ./protocols/bsc/stakehub
func FuzzExtractDelegationEvents(f *testing.F) {
	data, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(1), big.NewInt(2))
	require.NoError(f, err)
	f.Add(data, uint8(2), true)
	f.Add(data[:32], uint8(2), false)
	f.Add([]byte{}, uint8(1), true)
	f.Add(data, uint8(3), false)

	f.Fuzz(func(t *testing.T, data []byte, topicCount uint8, delegate bool) {
		if len(data) > 256 {
			data = data[:256]
		}
		topicCount %= 5
		hub := types.MustNewAddressFromHex("0x0000000000000000000000000000000000002002")
		topics := []types.Hash{*types.MustNewHashFromHex("0x3aace7340547de7b9156593a7652dc07ee900cea3fd8f82cb6c9d38b40829802")}
		if delegate {
			topics[0] = *types.MustNewHashFromHex("0x24d7bda8602b916d64417f0dbfe2e2e88ec9b1157bd9f596dfdb91ba26624e04")
		}
		for range topicCount {
			topics = append(topics, *types.MustNewHashFromHex("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"))
		}
		logs := []core.Log{{Address: hub, Topics: topics, Data: data}}

		delegated, delegatedErr := ExtractDelegated(logs)
		undelegated, undelegatedErr := ExtractUndelegated(logs)
		require.False(t, len(delegated) > 0 && len(undelegated) > 0)
		if topicCount != 2 {
			require.NoError(t, delegatedErr)
			require.NoError(t, undelegatedErr)
			require.Empty(t, delegated)
			require.Empty(t, undelegated)
			return
		}
		if delegate && delegatedErr == nil {
			require.Len(t, delegated, 1)
			require.True(t, (&delegated[0]).Contract.Equal(hub))
		}
		if !delegate && undelegatedErr == nil {
			require.Len(t, undelegated, 1)
			require.True(t, (&undelegated[0]).Delegator.Equal(types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")))
		}
	})
}
