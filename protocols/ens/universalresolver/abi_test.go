package universalresolver

import (
	"encoding/binary"
	"errors"
	"math/big"
	"strings"
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip137"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestInterfaceIDs(t *testing.T) {
	tests := []struct {
		name string
		id   erc165.InterfaceID
		fns  [][]byte
		want string
	}{
		{"IUniversalResolver", IUniversalResolverID, [][]byte{findResolverFn.SelectorBytes(), resolveFn.SelectorBytes(), reverseFn.SelectorBytes()}, "0x6cd2d09b"},
		{"IUniversalResolverExtended", IUniversalResolverExtendedID, [][]byte{requireResolverFn.SelectorBytes(), resolveWithResolverFn.SelectorBytes(), resolveWithGatewaysFn.SelectorBytes(), reverseWithGatewaysFn.SelectorBytes()}, "0x9e2af83e"},
		{"INormalizedUniversalResolver", INormalizedUniversalResolverID, [][]byte{resolveWithNormalizationFn.SelectorBytes(), reverseWithNormalizationFn.SelectorBytes(), normalizeFn.SelectorBytes(), isENSv2Fn.SelectorBytes()}, "0xfe0badd6"},
		{"INormalizedUniversalResolverExtended", INormalizedUniversalResolverExtendedID, [][]byte{resolveWithGatewaysAndNormalizationFn.SelectorBytes(), reverseWithGatewaysAndNormalizationFn.SelectorBytes()}, "0x17cd12d9"},
		{"IContractNamer", IContractNamerID, [][]byte{isContractNamerFn.SelectorBytes()}, "0x6f3ff726"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var xor uint32
			for _, fn := range tc.fns {
				xor ^= binary.BigEndian.Uint32(fn)
			}
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.id[:]))
			require.Equal(t, binary.BigEndian.Uint32(tc.id[:]), xor)
		})
	}
	require.NotEqual(t, "0xcd191b34", IUniversalResolverID.String())
}

func TestSelectors(t *testing.T) {
	tests := []struct {
		name string
		got  []byte
		want string
	}{
		{"isENSv2", EncodeIsENSv2(), "0x1a6cc9f0"},
		{"batchGatewayProvider", EncodeBatchGatewayProvider(), "0x02cf2578"},
		{"ROOT_REGISTRY", EncodeRootRegistry(), "0xc92cc49a"},
		{"CONTRACT_NAMER", EncodeContractNamer(), "0x48ee1bcc"},
		{"implementation", EncodeImplementation(), "0x5c60da1b"},
		{"admin", EncodeAdmin(), "0xf851a440"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.got))
		})
	}
}

func TestErrorSelectors(t *testing.T) {
	tests := []struct {
		name string
		got  [4]byte
		want string
	}{
		{"ResolverNotFound", errResolverNotFound.Selector(), "0x77209fe8"},
		{"ResolverNotContract", errResolverNotContract.Selector(), "0x1e9535f2"},
		{"UnsupportedResolverProfile", errUnsupportedResolverProfile.Selector(), "0x7b1c461b"},
		{"ResolverError", errResolverError.Selector(), "0x95c0c752"},
		{"ReverseAddressMismatch", errReverseAddressMismatch.Selector(), "0xef9c03ce"},
		{"HttpError", errHTTPError.Selector(), "0x01800152"},
		{"PrimaryNameNotNormalized", errPrimaryNameNotNormalized.Selector(), "0x28c6aa0c"},
		{"NormalizationChangedName", errNormalizationChangedName.Selector(), "0x2dba1353"},
		{"CannotNormalize", errCannotNormalize.Selector(), "0xb9954af7"},
		{"DNSDecodingFailed", errDNSDecodingFailed.Selector(), "0xba4adc23"},
		{"DNSEncodingFailed", errDNSEncodingFailed.Selector(), "0x9a4c3e3b"},
		{"LabelIsEmpty", errLabelIsEmpty.Selector(), "0xbf9a2740"},
		{"LabelIsTooLong", errLabelIsTooLong.Selector(), "0xdab6c73c"},
		{"EmptyAddress", errEmptyAddress.Selector(), "0x7138356f"},
		{"ResolutionError", errResolutionError.Selector(), "0x4e8547e9"},
		{"InvalidOffchainLookup", errInvalidOffchainLookup.Selector(), "0x8f2df4ed"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.got[:]))
		})
	}
}

func TestEncodeName(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr string
	}{
		{"root", "", "0x00", ""},
		{"tld", "eth", "0x0365746800", ""},
		{"spec example", "aaa.bb.c", "0x036161610262620163" + "00", ""},
		{"vitalik", "vitalik.eth", "0x07766974616c696b0365746800", ""},
		{"255-byte label", strings.Repeat("a", 255) + ".eth", "0xff" + strings.Repeat("61", 255) + "0365746800", ""},
		{"256-byte label", strings.Repeat("a", 256) + ".eth", "", "universalresolver: encodeName: dns encoding failed: \"" + strings.Repeat("a", 256) + ".eth\""},
		{"empty label", "a..eth", "", "universalresolver: encodeName: dns encoding failed: \"a..eth\""},
		{"leading dot", ".eth", "", "universalresolver: encodeName: dns encoding failed: \".eth\""},
		{"trailing dot", "eth.", "", "universalresolver: encodeName: dns encoding failed: \"eth.\""},
		{"lone dot", ".", "", "universalresolver: encodeName: dns encoding failed: \".\""},
		{"unicode", "🦊.eth", "0x04f09fa68a0365746800", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := EncodeName(tc.in)
			if tc.wantErr != "" {
				require.EqualError(t, err, tc.wantErr)
				require.ErrorIs(t, err, ErrDNSEncodingFailed)
				require.Nil(t, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(got))
		})
	}
}

func TestDecodeName(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{"root", "0x00", "", false},
		{"tld", "0x0365746800", "eth", false},
		{"spec example", "0x03616161026262016300", "aaa.bb.c", false},
		{"base subname", "0x056a6573736504626173650365746800", "jesse.base.eth", false},
		{"empty input", "0x", "", true},
		{"missing terminator", "0x03657468", "", true},
		{"label overruns", "0x0465746800", "", true},
		{"junk after root", "0x0000", "", true},
		{"junk after terminator", "0x036574680001", "", true},
		{"dot inside label", "0x03612e620365746800", "", true},
		{"length past end", "0xff00", "", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in, err := encoding.Hex.Decode(tc.in)
			require.NoError(t, err)
			got, err := DecodeName(in)
			if tc.wantErr {
				require.ErrorIs(t, err, ErrDNSDecodingFailed)
				require.EqualError(t, err, "universalresolver: decodeName: dns decoding failed: "+tc.in)
				require.Empty(t, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestEVMCoinType(t *testing.T) {
	tests := []struct {
		name    string
		chainID uint64
		want    string
		wantErr string
	}{
		{"mainnet is 60", 1, "60", ""},
		{"base", 8453, "2147492101", ""},
		{"optimism", 10, "2147483658", ""},
		{"chain zero is the default", 0, "2147483648", ""},
		{"largest chain", 1<<31 - 1, "4294967295", ""},
		{"too large", 1 << 31, "", "universalresolver: evmCoinType: chain id 2147483648 does not fit in 31 bits"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := EVMCoinType(tc.chainID)
			if tc.wantErr != "" {
				require.EqualError(t, err, tc.wantErr)
				require.Nil(t, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got.String())
		})
	}
	require.Equal(t, uint64(60), CoinTypeETH)
	require.Equal(t, uint64(0x80000000), CoinTypeDefault)
}

func TestEncodeCalls(t *testing.T) {
	name, err := encoding.Hex.Decode("0x07766974616c696b0365746800")
	require.NoError(t, err)
	data, err := encoding.Hex.Decode("0x3b3b57deee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835")
	require.NoError(t, err)
	resolver := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	ensip15 := types.MustNewAddressFromHex("0x00000000000000000000000000000000000E1515")
	vitalik := types.MustNewAddressFromHex("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045")
	both := []string{"https://ccip-v3.ens.xyz", LocalBatchGatewayURL}
	local := []string{LocalBatchGatewayURL}

	got, err := EncodeFindResolver(name)
	require.NoError(t, err)
	require.Equal(t, "0xa1cbcbaf0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000d07766974616c696b036574680000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(got))

	got, err = EncodeRequireResolver(name)
	require.NoError(t, err)
	require.Equal(t, "0xc285238a0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000d07766974616c696b036574680000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(got))

	got, err = EncodeResolve(name, data)
	require.NoError(t, err)
	require.Equal(t, "0x9061b92300000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000000d07766974616c696b03657468000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000243b3b57deee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a5347583500000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(got))

	got, err = EncodeResolveWithGateways(name, data, both)
	require.NoError(t, err)
	require.Equal(t, "0xa1472844000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000a00000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000000d07766974616c696b03657468000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000243b3b57deee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a5347583500000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000001768747470733a2f2f636369702d76332e656e732e78797a0000000000000000000000000000000000000000000000000000000000000000000000000000000014782d62617463682d676174657761793a74727565000000000000000000000000", encoding.Hex.EncodePrefixed(got))

	got, err = EncodeResolveWithResolver(resolver, name, data, local)
	require.NoError(t, err)
	require.Equal(t, "0x4a3e3994000000000000000000000000231b0ee14048e9dccd1d247744d114a4eb5e8e63000000000000000000000000000000000000000000000000000000000000008000000000000000000000000000000000000000000000000000000000000000c00000000000000000000000000000000000000000000000000000000000000120000000000000000000000000000000000000000000000000000000000000000d07766974616c696b03657468000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000243b3b57deee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a5347583500000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000014782d62617463682d676174657761793a74727565000000000000000000000000", encoding.Hex.EncodePrefixed(got))

	got, err = EncodeResolveWithNormalization(name, data, ensip15)
	require.NoError(t, err)
	require.Equal(t, "0xc5d8f5dd000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000e1515000000000000000000000000000000000000000000000000000000000000000d07766974616c696b03657468000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000243b3b57deee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a5347583500000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(got))

	got, err = EncodeResolveWithGatewaysAndNormalization(name, data, local, ensip15)
	require.NoError(t, err)
	require.Equal(t, "0x6166ddf2000000000000000000000000000000000000000000000000000000000000008000000000000000000000000000000000000000000000000000000000000000c0000000000000000000000000000000000000000000000000000000000000012000000000000000000000000000000000000000000000000000000000000e1515000000000000000000000000000000000000000000000000000000000000000d07766974616c696b03657468000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000243b3b57deee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a5347583500000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000014782d62617463682d676174657761793a74727565000000000000000000000000", encoding.Hex.EncodePrefixed(got))

	got, err = EncodeReverse(vitalik.Bytes(), big.NewInt(60))
	require.NoError(t, err)
	require.Equal(t, "0x5d78a2170000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000003c0000000000000000000000000000000000000000000000000000000000000014d8da6bf26964af9d7eed9e03e53415d37aa96045000000000000000000000000", encoding.Hex.EncodePrefixed(got))

	got, err = EncodeReverseWithGateways(vitalik.Bytes(), big.NewInt(2147492101), local)
	require.NoError(t, err)
	require.Equal(t, "0xb7d6ca640000000000000000000000000000000000000000000000000000000000000060000000000000000000000000000000000000000000000000000000008000210500000000000000000000000000000000000000000000000000000000000000a00000000000000000000000000000000000000000000000000000000000000014d8da6bf26964af9d7eed9e03e53415d37aa96045000000000000000000000000000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000014782d62617463682d676174657761793a74727565000000000000000000000000", encoding.Hex.EncodePrefixed(got))

	got, err = EncodeReverseWithNormalization(vitalik.Bytes(), big.NewInt(60), ensip15)
	require.NoError(t, err)
	require.Equal(t, "0x4525ef230000000000000000000000000000000000000000000000000000000000000060000000000000000000000000000000000000000000000000000000000000003c00000000000000000000000000000000000000000000000000000000000e15150000000000000000000000000000000000000000000000000000000000000014d8da6bf26964af9d7eed9e03e53415d37aa96045000000000000000000000000", encoding.Hex.EncodePrefixed(got))

	got, err = EncodeReverseWithGatewaysAndNormalization(vitalik.Bytes(), big.NewInt(60), local, ensip15)
	require.NoError(t, err)
	require.Equal(t, "0x76abcf2b0000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000003c00000000000000000000000000000000000000000000000000000000000000c000000000000000000000000000000000000000000000000000000000000e15150000000000000000000000000000000000000000000000000000000000000014d8da6bf26964af9d7eed9e03e53415d37aa96045000000000000000000000000000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000014782d62617463682d676174657761793a74727565000000000000000000000000", encoding.Hex.EncodePrefixed(got))

	got, err = EncodeNormalize(name, ensip15)
	require.NoError(t, err)
	require.Equal(t, "0x649a7ed8000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000e1515000000000000000000000000000000000000000000000000000000000000000d07766974616c696b036574680000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(got))

	got, err = EncodeIsContractNamer(vitalik)
	require.NoError(t, err)
	require.Equal(t, "0x6f3ff726000000000000000000000000d8da6bf26964af9d7eed9e03e53415d37aa96045", encoding.Hex.EncodePrefixed(got))
}

func TestEncodeCallsRejectNilAddresses(t *testing.T) {
	name := []byte{0}
	_, err := EncodeResolveWithResolver(nil, name, name, nil)
	require.ErrorContains(t, err, "universalresolver: encodeResolveWithResolver: ")
	_, err = EncodeResolveWithNormalization(name, name, nil)
	require.ErrorContains(t, err, "universalresolver: encodeResolveWithNormalization: ")
	_, err = EncodeResolveWithGatewaysAndNormalization(name, name, nil, nil)
	require.ErrorContains(t, err, "universalresolver: encodeResolveWithGatewaysAndNormalization: ")
	_, err = EncodeReverse(name, nil)
	require.ErrorContains(t, err, "universalresolver: encodeReverse: ")
	_, err = EncodeReverseWithGateways(name, big.NewInt(-1), nil)
	require.ErrorContains(t, err, "universalresolver: encodeReverseWithGateways: ")
	_, err = EncodeReverseWithNormalization(name, big.NewInt(60), nil)
	require.ErrorContains(t, err, "universalresolver: encodeReverseWithNormalization: ")
	_, err = EncodeReverseWithGatewaysAndNormalization(name, big.NewInt(60), nil, nil)
	require.ErrorContains(t, err, "universalresolver: encodeReverseWithGatewaysAndNormalization: ")
	_, err = EncodeNormalize(name, nil)
	require.ErrorContains(t, err, "universalresolver: encodeNormalize: ")
	_, err = EncodeIsContractNamer(nil)
	require.ErrorContains(t, err, "universalresolver: encodeIsContractNamer: ")
}

func TestDecodeReturns(t *testing.T) {
	raw, err := encoding.Hex.Decode("0x000000000000000000000000f4f1007ea430848f2fad60e405a54fc100fec341e3d81fd7b7e26b124642b4f160ea05f65a28ecfac48ab767c02530f7865e1c4c0000000000000000000000000000000000000000000000000000000000000004")
	require.NoError(t, err)
	found, err := DecodeFindResolver(raw)
	require.NoError(t, err)
	require.Equal(t, "0xF4f1007EA430848F2fAd60e405A54Fc100fEc341", found.Resolver.String())
	require.Equal(t, eip137.Namehash("sub.nick.eth").String(), found.Node.String())
	require.Equal(t, "4", found.ResolverOffset.String())

	raw, err = encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000a00000000000000000000000000000000000000000000000000000000000000006286c3ecf9d29c1d2cc5b4606d9f2164c4a6f069f8edcc0bb406b838b69856509000000000000000000000000394d8eb4a4fdf599384deab25f31d111d755c39800000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000010056a657373650462617365036574680000000000000000000000000000000000")
	require.NoError(t, err)
	info, err := DecodeRequireResolver(raw)
	require.NoError(t, err)
	require.Equal(t, "0x056a6573736504626173650365746800", encoding.Hex.EncodePrefixed(info.Name))
	require.Equal(t, "6", info.Offset.String())
	require.Equal(t, eip137.Namehash("jesse.base.eth").String(), info.Node.String())
	require.Equal(t, "0x394D8EB4a4fDF599384DeAb25F31d111d755c398", info.Resolver.String())
	require.True(t, info.Extended)

	raw, err = encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000040000000000000000000000000394d8eb4a4fdf599384deab25f31d111d755c3980000000000000000000000000000000000000000000000000000000000000020000000000000000000000000d8da6bf26964af9d7eed9e03e53415d37aa96045")
	require.NoError(t, err)
	result, resolver, err := DecodeResolve(raw)
	require.NoError(t, err)
	require.Equal(t, "0x000000000000000000000000d8da6bf26964af9d7eed9e03e53415d37aa96045", encoding.Hex.EncodePrefixed(result))
	require.Equal(t, "0x394D8EB4a4fDF599384DeAb25F31d111d755c398", resolver.String())

	raw, err = encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000060000000000000000000000000394d8eb4a4fdf599384deab25f31d111d755c398000000000000000000000000394d8eb4a4fdf599384deab25f31d111d755c398000000000000000000000000000000000000000000000000000000000000000b766974616c696b2e657468000000000000000000000000000000000000000000")
	require.NoError(t, err)
	primary, resolver, reverseResolver, err := DecodeReverse(raw)
	require.NoError(t, err)
	require.Equal(t, "vitalik.eth", primary)
	require.Equal(t, "0x394D8EB4a4fDF599384DeAb25F31d111d755c398", resolver.String())
	require.Equal(t, "0x394D8EB4a4fDF599384DeAb25F31d111d755c398", reverseResolver.String())

	raw, err = encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000000d07766974616c696b036574680000000000000000000000000000000000000000")
	require.NoError(t, err)
	normalized, err := DecodeNormalize(raw)
	require.NoError(t, err)
	require.False(t, normalized.WasNormalized)
	require.Equal(t, "0x07766974616c696b0365746800", encoding.Hex.EncodePrefixed(normalized.NormalizedName))

	raw, err = encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000020102000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	onlyResult, err := DecodeResolveWithResolver(raw)
	require.NoError(t, err)
	require.Equal(t, []byte{0x01, 0x02}, onlyResult)

	raw, err = encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	isV2, err := DecodeIsENSv2(raw)
	require.NoError(t, err)
	require.True(t, isV2)

	raw, err = encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	isNamer, err := DecodeIsContractNamer(raw)
	require.NoError(t, err)
	require.False(t, isNamer)

	raw, err = encoding.Hex.Decode("0x000000000000000000000000d1e3fac3837b85437530b8b5244e4def43219c04")
	require.NoError(t, err)
	address, err := DecodeAddress(raw)
	require.NoError(t, err)
	require.Equal(t, "0xd1E3FAc3837b85437530B8B5244E4deF43219C04", address.String())
}

func TestDecodeReturnsRejectMalformedData(t *testing.T) {
	short := []byte{0x01}
	dirtyBool, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000002")
	require.NoError(t, err)
	dirtyAddress, err := encoding.Hex.Decode("0x010000000000000000000000d1e3fac3837b85437530b8b5244e4def43219c04")
	require.NoError(t, err)

	_, err = DecodeFindResolver(short)
	require.ErrorContains(t, err, "universalresolver: decodeFindResolver: ")
	_, err = DecodeRequireResolver(short)
	require.ErrorContains(t, err, "universalresolver: decodeRequireResolver: ")
	_, _, err = DecodeResolve(short)
	require.ErrorContains(t, err, "universalresolver: decodeResolve: ")
	_, err = DecodeResolveWithResolver(short)
	require.ErrorContains(t, err, "universalresolver: decodeResolveWithResolver: ")
	_, _, _, err = DecodeReverse(short)
	require.ErrorContains(t, err, "universalresolver: decodeReverse: ")
	_, err = DecodeNormalize(short)
	require.ErrorContains(t, err, "universalresolver: decodeNormalize: ")
	_, err = DecodeIsENSv2(dirtyBool)
	require.ErrorContains(t, err, "universalresolver: decodeIsENSv2: ")
	_, err = DecodeIsContractNamer(dirtyBool)
	require.ErrorContains(t, err, "universalresolver: decodeIsContractNamer: ")
	_, err = DecodeAddress(dirtyAddress)
	require.ErrorContains(t, err, "universalresolver: decodeAddress: ")
	_, err = DecodeMulticall(short)
	require.ErrorContains(t, err, "universalresolver: decodeMulticall: ")
}

func TestMulticall(t *testing.T) {
	node := eip137.Namehash("vitalik.eth")
	addr, err := eip137.EncodeAddr(node)
	require.NoError(t, err)
	name := append([]byte{0x69, 0x1f, 0x34, 0x31}, node.Bytes()...)

	calldata, err := EncodeMulticall([][]byte{addr, name})
	require.NoError(t, err)
	require.Equal(t, "0xac9650d800000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000000243b3b57deee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000024691f3431ee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a5347583500000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(calldata))

	raw, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000800000000000000000000000000000000000000000000000000000000000000020000000000000000000000000d8da6bf26964af9d7eed9e03e53415d37aa960450000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	items, err := DecodeMulticall(raw)
	require.NoError(t, err)
	require.Len(t, items, 2)
	require.Equal(t, "0x000000000000000000000000d8da6bf26964af9d7eed9e03e53415d37aa96045", encoding.Hex.EncodePrefixed(items[0]))
	require.Empty(t, items[1])
	require.NoError(t, MulticallItemError(items[0]))
	require.ErrorIs(t, MulticallItemError(items[1]), ErrUnsupportedResolverProfile)

	empty, err := EncodeMulticall(nil)
	require.NoError(t, err)
	require.Equal(t, "0xac9650d800000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(empty))
}

func TestMulticallItemError(t *testing.T) {
	require.ErrorIs(t, MulticallItemError(nil), ErrUnsupportedResolverProfile)
	require.NoError(t, MulticallItemError(make([]byte, 32)))
	require.NoError(t, MulticallItemError(make([]byte, 96)))

	httpData, err := encoding.Hex.Decode("0x0180015200000000000000000000000000000000000000000000000000000000000001940000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000000e6e6f2073756368207265636f7264000000000000000000000000000000000000")
	require.NoError(t, err)
	httpErr, ok := errors.AsType[*HTTPError](MulticallItemError(httpData))
	require.True(t, ok)
	require.Equal(t, NewHTTPError(404, "no such record"), httpErr)

	unknown, err := encoding.Hex.Decode("0x134de5f5422af2ee5136e726966770b7959ab93bde10f5ac26002f28ba920df5c831659f")
	require.NoError(t, err)
	err = MulticallItemError(unknown)
	require.ErrorIs(t, err, ErrUnknown)
	require.EqualError(t, err, "unknown revert: 0x134de5f5422af2ee5136e726966770b7959ab93bde10f5ac26002f28ba920df5c831659f")
}

func TestEncodeHTTPError(t *testing.T) {
	got, err := EncodeHTTPError(404, "no such record")
	require.NoError(t, err)
	require.Equal(t, "0x0180015200000000000000000000000000000000000000000000000000000000000001940000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000000e6e6f2073756368207265636f7264000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(got))
}

func TestDecodeError(t *testing.T) {
	tests := []struct {
		name string
		data string
		want error
		text string
	}{
		{"ResolverNotFound from mainnet", "0x77209fe80000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000001a14646f65736e6f7465786973742d7a7a7a7a2d71710365746800000000000000", ErrResolverNotFound, "resolver not found"},
		{"ResolverNotContract from mainnet", "0x1e9535f20000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000dead000000000000000000000000000000000000000000000000000000000000000a046d6f636b036574680000000000000000000000000000000000000000000000", ErrResolverNotContract, "resolver is not a contract"},
		{"UnsupportedResolverProfile from mainnet", "0x7b1c461b9061b92300000000000000000000000000000000000000000000000000000000", ErrUnsupportedResolverProfile, "unsupported resolver profile: 0x9061b923"},
		{"ResolverError from mainnet", "0x95c0c75200000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000004eb57ceb900000000000000000000000000000000000000000000000000000000", ErrResolverError, "resolver reverted: 0xeb57ceb9"},
		{"ReverseAddressMismatch", "0xef9c03ce00000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000000b766974616c696b2e6574680000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000014d8da6bf26964af9d7eed9e03e53415d37aa96045000000000000000000000000", ErrReverseAddressMismatch, "reverse address mismatch: \"vitalik.eth\" resolves to 0xd8da6bf26964af9d7eed9e03e53415d37aa96045"},
		{"HttpError", "0x0180015200000000000000000000000000000000000000000000000000000000000001940000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000000e6e6f2073756368207265636f7264000000000000000000000000000000000000", ErrHTTPError, "gateway http error: 404 no such record"},
		{"PrimaryNameNotNormalized", "0x28c6aa0c0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000b566974616c696b2e657468000000000000000000000000000000000000000000", ErrPrimaryNameNotNormalized, "primary name not normalized"},
		{"NormalizationChangedName from mainnet", "0x2dba1353000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000a0000000000000000000000000394d8eb4a4fdf599384deab25f31d111d755c398000000000000000000000000000000000000000000000000000000000000000d07766974616c696b0365746800000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000020000000000000000000000000d8da6bf26964af9d7eed9e03e53415d37aa96045", ErrNormalizationChangedName, "normalization changed name: resolved 0x07766974616c696b0365746800 via 0x394D8EB4a4fDF599384DeAb25F31d111d755c398"},
		{"CannotNormalize from mainnet", "0xb9954af7000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000046261642100000000000000000000000000000000000000000000000000000000", ErrCannotNormalize, "cannot normalize"},
		{"DNSDecodingFailed", "0xba4adc23", ErrDNSDecodingFailed, "dns decoding failed"},
		{"DNSEncodingFailed", "0x9a4c3e3b", ErrDNSEncodingFailed, "dns encoding failed"},
		{"LabelIsEmpty", "0xbf9a2740", ErrLabelIsEmpty, "label is empty"},
		{"LabelIsTooLong", "0xdab6c73c", ErrLabelIsTooLong, "label is too long"},
		{"EmptyAddress", "0x7138356f", ErrEmptyAddress, "empty address"},
		{"ResolutionError", "0x4e8547e90000000000000000000000008883ad83d864b980e4e59616064435a3e4e13da0000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000041a53b64c00000000000000000000000000000000000000000000000000000000", ErrResolutionError, "registry reverted: 0x8883AD83d864B980E4E59616064435a3E4e13Da0: 0x1a53b64c"},
		{"InvalidOffchainLookup", "0x8f2df4ed", ErrInvalidOffchainLookup, "invalid offchain lookup"},
		{"Error(string)", "0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000004626f6f6d00000000000000000000000000000000000000000000000000000000", ErrUnknown, "unknown revert: boom"},
		{"unknown selector", "0xdeadbeef", ErrUnknown, "unknown revert: 0xdeadbeef"},
		{"short", "0x0102", ErrUnknown, "unknown revert: 0x0102"},
		{"truncated HttpError", "0x01800152", ErrHTTPError, "gateway http error"},
		{"truncated ResolverError", "0x95c0c752", ErrResolverError, "resolver reverted"},
		{"truncated UnsupportedResolverProfile", "0x7b1c461b", ErrUnsupportedResolverProfile, "unsupported resolver profile"},
		{"truncated ReverseAddressMismatch", "0xef9c03ce", ErrReverseAddressMismatch, "reverse address mismatch"},
		{"truncated NormalizationChangedName", "0x2dba1353", ErrNormalizationChangedName, "normalization changed name"},
		{"truncated ResolutionError", "0x4e8547e9", ErrResolutionError, "registry reverted"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := encoding.Hex.Decode(tc.data)
			require.NoError(t, err)
			got := DecodeError(data)
			require.EqualError(t, got, tc.text)
			require.ErrorIs(t, got, tc.want)
		})
	}
}

func TestMapRevertError(t *testing.T) {
	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"0x77209fe80000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000001a14646f65736e6f7465786973742d7a7a7a7a2d71710365746800000000000000"`)}
	err := MapRevertError(revert)
	require.ErrorIs(t, err, ErrResolverNotFound)
	require.ErrorIs(t, err, revert)

	changed := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"0x2dba1353000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000a0000000000000000000000000394d8eb4a4fdf599384deab25f31d111d755c398000000000000000000000000000000000000000000000000000000000000000d07766974616c696b0365746800000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000020000000000000000000000000d8da6bf26964af9d7eed9e03e53415d37aa96045"`)}
	typed, ok := errors.AsType[*NormalizationChangedNameError](MapRevertError(changed))
	require.True(t, ok)
	require.Equal(t, "0x000000000000000000000000d8da6bf26964af9d7eed9e03e53415d37aa96045", encoding.Hex.EncodePrefixed(typed.Result))

	plain := errors.New("dial tcp: connection refused")
	require.Equal(t, plain, MapRevertError(plain))
	noData := &rpc.ResponseError{Code: -32000, Message: "header not found"}
	require.Equal(t, error(noData), MapRevertError(noData))
	notJSON := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`0x77209fe8`)}
	require.Equal(t, error(notJSON), MapRevertError(notJSON))
	notHex := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"zz"`)}
	require.Equal(t, error(notHex), MapRevertError(notHex))
	tooShort := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"0x0102"`)}
	require.Equal(t, error(tooShort), MapRevertError(tooShort))
	var nilErr *rpc.ResponseError
	require.NoError(t, MapRevertError(nilErr))
	require.NoError(t, MapRevertError(nil))
}

func TestDecodeErrorTypedFields(t *testing.T) {
	unsupportedData, err := encoding.Hex.Decode("0x7b1c461b9061b92300000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	unsupported, ok := errors.AsType[*UnsupportedResolverProfileError](DecodeError(unsupportedData))
	require.True(t, ok)
	require.Equal(t, [4]byte{0x90, 0x61, 0xb9, 0x23}, unsupported.Selector)

	resolverData, err := encoding.Hex.Decode("0x95c0c75200000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000004eb57ceb900000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	reverted, ok := errors.AsType[*ResolverRevertError](DecodeError(resolverData))
	require.True(t, ok)
	require.Equal(t, []byte{0xeb, 0x57, 0xce, 0xb9}, reverted.ErrorData)

	mismatchData, err := encoding.Hex.Decode("0xef9c03ce00000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000000b766974616c696b2e6574680000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000014d8da6bf26964af9d7eed9e03e53415d37aa96045000000000000000000000000")
	require.NoError(t, err)
	mismatch, ok := errors.AsType[*ReverseAddressMismatchError](DecodeError(mismatchData))
	require.True(t, ok)
	require.Equal(t, "vitalik.eth", mismatch.Primary)
	require.Equal(t, "0xd8da6bf26964af9d7eed9e03e53415d37aa96045", encoding.Hex.EncodePrefixed(mismatch.PrimaryAddress))

	changedData, err := encoding.Hex.Decode("0x2dba1353000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000a0000000000000000000000000394d8eb4a4fdf599384deab25f31d111d755c398000000000000000000000000000000000000000000000000000000000000000d07766974616c696b0365746800000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000020000000000000000000000000d8da6bf26964af9d7eed9e03e53415d37aa96045")
	require.NoError(t, err)
	changed, ok := errors.AsType[*NormalizationChangedNameError](DecodeError(changedData))
	require.True(t, ok)
	require.Equal(t, "0x07766974616c696b0365746800", encoding.Hex.EncodePrefixed(changed.NormalizedName))
	require.Equal(t, "0x000000000000000000000000d8da6bf26964af9d7eed9e03e53415d37aa96045", encoding.Hex.EncodePrefixed(changed.Result))
	require.Equal(t, "0x394D8EB4a4fDF599384DeAb25F31d111d755c398", changed.Resolver.String())

	httpData, err := encoding.Hex.Decode("0x0180015200000000000000000000000000000000000000000000000000000000000001940000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000000e6e6f2073756368207265636f7264000000000000000000000000000000000000")
	require.NoError(t, err)
	resolutionData, err := encoding.Hex.Decode("0x4e8547e90000000000000000000000008883ad83d864b980e4e59616064435a3e4e13da0000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000041a53b64c00000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	resolution, ok := errors.AsType[*ResolutionError](DecodeError(resolutionData))
	require.True(t, ok)
	require.Equal(t, "0x8883AD83d864B980E4E59616064435a3E4e13Da0", resolution.Registry.String())
	require.Equal(t, []byte{0x1a, 0x53, 0xb6, 0x4c}, resolution.ErrorData)

	httpErr, ok := errors.AsType[*HTTPError](DecodeError(httpData))
	require.True(t, ok)
	require.Equal(t, uint16(404), httpErr.Status)
	require.Equal(t, "no such record", httpErr.Message)
}
