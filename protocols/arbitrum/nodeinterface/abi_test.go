package nodeinterface

import (
	"math"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectorsMatchNodeInterface(t *testing.T) {
	for _, tc := range []struct {
		fn        *abi.Function
		signature string
		selector  string
	}{
		{gasEstimateComponentsFn, "gasEstimateComponents(address,bool,bytes)", "0xc94e6eeb"},
		{gasEstimateL1ComponentFn, "gasEstimateL1Component(address,bool,bytes)", "0x77d488a2"},
	} {
		require.Equal(t, tc.signature, tc.fn.Signature())
		require.Equal(t, tc.selector, encoding.Hex.EncodePrefixed(tc.fn.SelectorBytes()))
		require.Equal(t, core.Keccak256([]byte(tc.signature)).Bytes()[:4], tc.fn.SelectorBytes())
	}
	require.Equal(t, "0x00000000000000000000000000000000000000c8", encoding.Hex.EncodePrefixed(DefaultNodeInterfaceAddress().Bytes()))
}

func TestEncodeGasEstimateCalls(t *testing.T) {
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")

	components, err := EncodeGasEstimateComponents(to, false, []byte{0xde, 0xad})
	require.NoError(t, err)
	require.Equal(t, "0xc94e6eeb"+
		"000000000000000000000000000000000000000000000000000000000000dead"+
		"0000000000000000000000000000000000000000000000000000000000000000"+
		"0000000000000000000000000000000000000000000000000000000000000060"+
		"0000000000000000000000000000000000000000000000000000000000000002"+
		"dead000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(components))

	l1, err := EncodeGasEstimateL1Component(to, true, nil)
	require.NoError(t, err)
	require.Equal(t, "0x77d488a2"+
		"000000000000000000000000000000000000000000000000000000000000dead"+
		"0000000000000000000000000000000000000000000000000000000000000001"+
		"0000000000000000000000000000000000000000000000000000000000000060"+
		"0000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(l1))

	_, err = EncodeGasEstimateComponents(nil, false, nil)
	require.ErrorContains(t, err, "nodeinterface: encodeGasEstimateComponents: ")
	_, err = EncodeGasEstimateL1Component(nil, false, nil)
	require.ErrorContains(t, err, "nodeinterface: encodeGasEstimateL1Component: ")
}

func TestDecodeGasEstimateComponentsArbitrumOneVector(t *testing.T) {
	data, err := abi.Pack(gasEstimateComponentsFn.Outputs(), uint64(21_889), uint64(723), big.NewInt(20_048_000), big.NewInt(5_732_726))
	require.NoError(t, err)

	got, err := DecodeGasEstimateComponents(data)
	require.NoError(t, err)
	require.Equal(t, uint64(21_889), got.GasEstimate)
	require.Equal(t, uint64(723), got.GasEstimateForL1)
	require.Equal(t, "20048000", got.BaseFee.String())
	require.Equal(t, "5732726", got.L1BaseFeeEstimate.String())

	for _, bad := range [][]byte{nil, data[:96], append([]byte{0x01}, data[1:]...)} {
		_, err := DecodeGasEstimateComponents(bad)
		require.ErrorContains(t, err, "nodeinterface: decodeGasEstimateComponents: ")
	}
}

func TestDecodeGasEstimateL1ComponentRobinhoodVector(t *testing.T) {
	data, err := abi.Pack(gasEstimateL1ComponentFn.Outputs(), uint64(62_587), big.NewInt(10_000_000), big.NewInt(248_027_525))
	require.NoError(t, err)

	got, err := DecodeGasEstimateL1Component(data)
	require.NoError(t, err)
	require.Equal(t, uint64(62_587), got.GasEstimateForL1)
	require.Equal(t, "10000000", got.BaseFee.String())
	require.Equal(t, "248027525", got.L1BaseFeeEstimate.String())

	for _, bad := range [][]byte{nil, data[:64], append([]byte{0xff}, data[1:]...)} {
		_, err := DecodeGasEstimateL1Component(bad)
		require.ErrorContains(t, err, "nodeinterface: decodeGasEstimateL1Component: ")
	}
}

func TestPosterGasDifference(t *testing.T) {
	for _, tc := range []struct {
		base, withAuth, want uint64
	}{
		{0, 0, 0},
		{10, 3, 0},
		{5, 5, 0},
		{0, 1, 2},
		{0, 7, 8},
		{100, 107, 8},
		{1_000, 8_000, 8_000},
		{63_440, 99_440, 41_143},
		{0, math.MaxUint64, 0},
	} {
		got, err := PosterGasDifference(tc.base, tc.withAuth)
		if tc.withAuth == math.MaxUint64 {
			require.EqualError(t, err, "nodeinterface: posterGasDifference: 21081993227096630418 overflows uint64")
			continue
		}
		require.NoError(t, err)
		require.Equal(t, tc.want, got, "%d %d", tc.base, tc.withAuth)
	}

	got, err := PosterGasDifference(0, math.MaxUint64/8*7)
	require.NoError(t, err)
	require.Equal(t, uint64(math.MaxUint64/8*8), got)
}

func TestSelectorsOfTheRestOfNodeInterface(t *testing.T) {
	for _, tc := range []struct {
		fn        *abi.Function
		signature string
		selector  string
	}{
		{estimateRetryableTicketFn, "estimateRetryableTicket(address,uint256,address,uint256,address,address,bytes)", "0xc3dc5879"},
		{constructOutboxProofFn, "constructOutboxProof(uint64,uint64)", "0x42696350"},
		{findBatchContainingBlockFn, "findBatchContainingBlock(uint64)", "0x81f1adaf"},
		{getL1ConfirmationsFn, "getL1Confirmations(bytes32)", "0xe5ca238c"},
		{legacyLookupMessageBatchProofFn, "legacyLookupMessageBatchProof(uint256,uint64)", "0x89496270"},
		{nitroGenesisBlockFn, "nitroGenesisBlock()", "0x93a2fe21"},
		{blockL1NumFn, "blockL1Num(uint64)", "0x6f275ef2"},
		{l2BlockRangeForL1Fn, "l2BlockRangeForL1(uint64)", "0x48e7f811"},
	} {
		require.Equal(t, tc.signature, tc.fn.Signature())
		require.Equal(t, tc.selector, encoding.Hex.EncodePrefixed(tc.fn.SelectorBytes()))
	}
}

func TestEncodeSimpleCalls(t *testing.T) {
	outbox, err := EncodeConstructOutboxProof(5, 3)
	require.NoError(t, err)
	require.Equal(t, "0x42696350"+
		"0000000000000000000000000000000000000000000000000000000000000005"+
		"0000000000000000000000000000000000000000000000000000000000000003", encoding.Hex.EncodePrefixed(outbox))

	batch, err := EncodeFindBatchContainingBlock(1_000)
	require.NoError(t, err)
	require.Equal(t, "0x81f1adaf00000000000000000000000000000000000000000000000000000000000003e8", encoding.Hex.EncodePrefixed(batch))

	confirmations, err := EncodeGetL1Confirmations(types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132"))
	require.NoError(t, err)
	require.Equal(t, "0xe5ca238c0102030405060708091011121314151617181920212223242526272829303132", encoding.Hex.EncodePrefixed(confirmations))
	_, err = EncodeGetL1Confirmations(nil)
	require.EqualError(t, err, "nodeinterface: encodeGetL1Confirmations: blockHash is nil")

	legacy, err := EncodeLegacyLookupMessageBatchProof(big.NewInt(7), 2)
	require.NoError(t, err)
	require.Equal(t, "0x89496270"+
		"0000000000000000000000000000000000000000000000000000000000000007"+
		"0000000000000000000000000000000000000000000000000000000000000002", encoding.Hex.EncodePrefixed(legacy))
	_, err = EncodeLegacyLookupMessageBatchProof(big.NewInt(-1), 0)
	require.ErrorContains(t, err, "nodeinterface: encodeLegacyLookupMessageBatchProof: ")

	require.Equal(t, "0x93a2fe21", encoding.Hex.EncodePrefixed(EncodeNitroGenesisBlock()))

	l1Num, err := EncodeBlockL1Num(42)
	require.NoError(t, err)
	require.Equal(t, "0x6f275ef2000000000000000000000000000000000000000000000000000000000000002a", encoding.Hex.EncodePrefixed(l1Num))

	rangeData, err := EncodeL2BlockRangeForL1(9_000_000)
	require.NoError(t, err)
	require.Equal(t, "0x48e7f8110000000000000000000000000000000000000000000000000000000000895440", encoding.Hex.EncodePrefixed(rangeData))
}

func TestEncodeEstimateRetryableTicket(t *testing.T) {
	sender := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	excess := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	callValueRefund := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")

	data, err := EncodeEstimateRetryableTicket(sender, big.NewInt(1_000_000_000_000_000_000), to, big.NewInt(5), excess, callValueRefund, []byte{0xab})
	require.NoError(t, err)
	require.Equal(t, "0xc3dc5879", encoding.Hex.EncodePrefixed(data[:4]))
	vals, err := estimateRetryableTicketFn.DecodeCall(data)
	require.NoError(t, err)
	require.True(t, vals[0].(*types.Address).Equal(sender))
	require.Equal(t, "1000000000000000000", vals[1].(*big.Int).String())
	require.True(t, vals[2].(*types.Address).Equal(to))
	require.Equal(t, "5", vals[3].(*big.Int).String())
	require.True(t, vals[4].(*types.Address).Equal(excess))
	require.True(t, vals[5].(*types.Address).Equal(callValueRefund))
	require.Equal(t, []byte{0xab}, vals[6])

	_, err = EncodeEstimateRetryableTicket(sender, big.NewInt(-1), to, big.NewInt(0), excess, callValueRefund, nil)
	require.ErrorContains(t, err, "nodeinterface: encodeEstimateRetryableTicket: ")
}

func TestDecodeSimpleReturns(t *testing.T) {
	word, err := abi.Pack(abi.NewTypes(abi.Uint64), uint64(123_456))
	require.NoError(t, err)
	batch, err := DecodeFindBatchContainingBlock(word)
	require.NoError(t, err)
	require.Equal(t, uint64(123_456), batch)
	confirmations, err := DecodeGetL1Confirmations(word)
	require.NoError(t, err)
	require.Equal(t, uint64(123_456), confirmations)
	l1Num, err := DecodeBlockL1Num(word)
	require.NoError(t, err)
	require.Equal(t, uint64(123_456), l1Num)

	genesisWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(22_207_817))
	require.NoError(t, err)
	genesis, err := DecodeNitroGenesisBlock(genesisWord)
	require.NoError(t, err)
	require.Equal(t, "22207817", genesis.String())

	rangeWord, err := abi.Pack(l2BlockRangeForL1Fn.Outputs(), uint64(100), uint64(104))
	require.NoError(t, err)
	got, err := DecodeL2BlockRangeForL1(rangeWord)
	require.NoError(t, err)
	require.Equal(t, uint64(100), got.FirstBlock)
	require.Equal(t, uint64(104), got.LastBlock)

	dirty := append([]byte{0x01}, word[1:]...)
	for name, decode := range map[string]func([]byte) error{
		"findBatchContainingBlock": func(b []byte) error { _, err := DecodeFindBatchContainingBlock(b); return err },
		"getL1Confirmations":       func(b []byte) error { _, err := DecodeGetL1Confirmations(b); return err },
		"blockL1Num":               func(b []byte) error { _, err := DecodeBlockL1Num(b); return err },
		"nitroGenesisBlock":        func(b []byte) error { _, err := DecodeNitroGenesisBlock(b[:31]); return err },
		"l2BlockRangeForL1":        func(b []byte) error { _, err := DecodeL2BlockRangeForL1(b); return err },
	} {
		require.ErrorContains(t, decode(dirty), "nodeinterface: decode", name)
	}
}

func TestDecodeConstructOutboxProof(t *testing.T) {
	send := types.MustNewHashFromHex("0x1111111111111111111111111111111111111111111111111111111111111111")
	root := types.MustNewHashFromHex("0x2222222222222222222222222222222222222222222222222222222222222222")
	branchA := types.MustNewHashFromHex("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	branchB := types.MustNewHashFromHex("0xbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")
	data, err := abi.Pack(constructOutboxProofFn.Outputs(), send.Bytes(), root.Bytes(), []any{branchA.Bytes(), branchB.Bytes()})
	require.NoError(t, err)

	got, err := DecodeConstructOutboxProof(data)
	require.NoError(t, err)
	require.True(t, got.Send.Equal(send))
	require.True(t, got.Root.Equal(root))
	require.Len(t, got.Proof, 2)
	require.True(t, got.Proof[0].Equal(branchA))
	require.True(t, got.Proof[1].Equal(branchB))

	empty, err := abi.Pack(constructOutboxProofFn.Outputs(), send.Bytes(), root.Bytes(), []any{})
	require.NoError(t, err)
	gotEmpty, err := DecodeConstructOutboxProof(empty)
	require.NoError(t, err)
	require.Empty(t, gotEmpty.Proof)

	_, err = DecodeConstructOutboxProof(data[:64])
	require.ErrorContains(t, err, "nodeinterface: decodeConstructOutboxProof: ")
}

func TestDecodeLegacyLookupMessageBatchProof(t *testing.T) {
	branch := types.MustNewHashFromHex("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	l2Sender := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	l1Dest := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	data, err := abi.Pack(legacyLookupMessageBatchProofFn.Outputs(), []any{branch.Bytes()}, big.NewInt(3), l2Sender, l1Dest, big.NewInt(100), big.NewInt(200), big.NewInt(1_700_000_000), big.NewInt(5), []byte{0xca, 0xfe})
	require.NoError(t, err)

	got, err := DecodeLegacyLookupMessageBatchProof(data)
	require.NoError(t, err)
	require.Len(t, got.Proof, 1)
	require.True(t, got.Proof[0].Equal(branch))
	require.Equal(t, "3", got.Path.String())
	require.True(t, got.L2Sender.Equal(l2Sender))
	require.True(t, got.L1Dest.Equal(l1Dest))
	require.Equal(t, "100", got.L2Block.String())
	require.Equal(t, "200", got.L1Block.String())
	require.Equal(t, "1700000000", got.Timestamp.String())
	require.Equal(t, "5", got.Amount.String())
	require.Equal(t, []byte{0xca, 0xfe}, got.CalldataForL1)

	_, err = DecodeLegacyLookupMessageBatchProof(data[:100])
	require.ErrorContains(t, err, "nodeinterface: decodeLegacyLookupMessageBatchProof: ")
}

func TestConstantsReturnCopies(t *testing.T) {
	defaultNodeInterfaceAddressCopy := DefaultNodeInterfaceAddress()
	*defaultNodeInterfaceAddressCopy = types.Address{}
	require.NotEqual(t, defaultNodeInterfaceAddressCopy.String(), DefaultNodeInterfaceAddress().String())
}
