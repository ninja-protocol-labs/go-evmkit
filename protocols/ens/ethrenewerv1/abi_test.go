package ethrenewerv1

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/ethregistrar"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectors(t *testing.T) {
	require.Equal(t, "0x192cf07d", encoding.Hex.EncodePrefixed(nameWrapperFn.SelectorBytes()))
	require.Equal(t, "0xcd93adf5", encoding.Hex.EncodePrefixed(baseRegistrarFn.SelectorBytes()))
	require.Equal(t, "0xdba10021", encoding.Hex.EncodePrefixed(wrappedControllerFn.SelectorBytes()))
	require.Equal(t, "0xa2596702", encoding.Hex.EncodePrefixed(syncWrapperFn.SelectorBytes()))
	require.Equal(t, "0xa2a11fbe", encoding.Hex.EncodePrefixed(setRentPriceOracleFn.SelectorBytes()))
	require.Equal(t, "0x198e4236", encoding.Hex.EncodePrefixed(setRegistrarResolverFn.SelectorBytes()))
	require.Equal(t, "0x154fbf15", encoding.Hex.EncodePrefixed(transferRegistrarOwnershipFn.SelectorBytes()))
	require.Equal(t, "0x715018a6", encoding.Hex.EncodePrefixed(renounceOwnershipFn.SelectorBytes()))

	sel := errOwnableUnauthorizedAccount.Selector()
	require.Equal(t, "0x118cdaa7", encoding.Hex.EncodePrefixed(sel[:]))
	sel = errOwnableInvalidOwner.Selector()
	require.Equal(t, "0x1e4fbdf7", encoding.Hex.EncodePrefixed(sel[:]))
}

func TestEncodeCalls(t *testing.T) {
	addr := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	require.Equal(t, "0x192cf07d", encoding.Hex.EncodePrefixed(EncodeNameWrapper()))
	require.Equal(t, "0xcd93adf5", encoding.Hex.EncodePrefixed(EncodeBaseRegistrar()))
	require.Equal(t, "0xdba10021", encoding.Hex.EncodePrefixed(EncodeWrappedController()))
	require.Equal(t, "0x715018a6", encoding.Hex.EncodePrefixed(EncodeRenounceOwnership()))

	sync, err := EncodeSyncWrapper([]string{"test", "alice"})
	require.NoError(t, err)
	require.Equal(t, "0xa25967020000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000000474657374000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000005616c696365000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(sync))
	empty, err := EncodeSyncWrapper(nil)
	require.NoError(t, err)
	require.Equal(t, "0xa259670200000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(empty))

	oracle, err := EncodeSetRentPriceOracle(addr)
	require.NoError(t, err)
	require.Equal(t, "0xa2a11fbe0000000000000000000000002222222222222222222222222222222222222222", encoding.Hex.EncodePrefixed(oracle))
	resolver, err := EncodeSetRegistrarResolver(addr)
	require.NoError(t, err)
	require.Equal(t, "0x198e42360000000000000000000000002222222222222222222222222222222222222222", encoding.Hex.EncodePrefixed(resolver))
	owner, err := EncodeTransferRegistrarOwnership(addr)
	require.NoError(t, err)
	require.Equal(t, "0x154fbf150000000000000000000000002222222222222222222222222222222222222222", encoding.Hex.EncodePrefixed(owner))

	_, err = EncodeSetRentPriceOracle(nil)
	require.ErrorContains(t, err, "ethrenewerv1: encodeSetRentPriceOracle: ")
	_, err = EncodeSetRegistrarResolver(nil)
	require.ErrorContains(t, err, "ethrenewerv1: encodeSetRegistrarResolver: ")
	_, err = EncodeTransferRegistrarOwnership(nil)
	require.ErrorContains(t, err, "ethrenewerv1: encodeTransferRegistrarOwnership: ")
}

func TestDecodeError(t *testing.T) {
	tests := []struct {
		name string
		data string
		want error
		msg  string
	}{
		{"OwnableUnauthorizedAccount", "0x118cdaa70000000000000000000000002222222222222222222222222222222222222222", erc173.ErrUnauthorizedAccount, "caller is not the owner"},
		{"OwnableInvalidOwner", "0x1e4fbdf70000000000000000000000000000000000000000000000000000000000000000", erc173.ErrInvalidOwner, "invalid owner"},
		{"BaseRegistrar zero owner", "0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000264f776e61626c653a206e6577206f776e657220697320746865207a65726f20616464726573730000000000000000000000000000000000000000000000000000", erc173.ErrInvalidOwner, "invalid owner"},
		{"NameNotRenewable", "0x1caefaa00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000", ethregistrar.ErrNameNotRenewable, "name not renewable"},
		{"DurationTooShort", "0xa096b84400000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001", ethregistrar.ErrDurationTooShort, "duration too short: 0 < 1"},
		{"PaymentTokenNotSupported", "0x02e2ae9e0000000000000000000000000000000000000000000000000000000000000001", ethregistrar.ErrPaymentTokenNotSupported, "payment token not supported"},
		{"other reason", "0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000036e6f700000000000000000000000000000000000000000000000000000000000", ethregistrar.ErrUnknown, "unknown revert: nop"},
		{"unknown selector", "0xdeadbeef", ethregistrar.ErrUnknown, "unknown revert: 0xdeadbeef"},
		{"short", "0x0102", ethregistrar.ErrUnknown, "unknown revert: 0x0102"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := encoding.Hex.Decode(tc.data)
			require.NoError(t, err)
			err = DecodeError(raw)
			require.ErrorIs(t, err, tc.want)
			require.EqualError(t, err, tc.msg)
		})
	}

	raw, err := encoding.Hex.Decode("0xa096b84400000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	tooShort, ok := errors.AsType[*ethregistrar.DurationTooShortError](DecodeError(raw))
	require.True(t, ok)
	require.Equal(t, uint64(0), tooShort.Duration)
	require.Equal(t, uint64(1), tooShort.MinDuration)
}

func TestMapRevertError(t *testing.T) {
	require.NoError(t, MapRevertError(nil))
	var success *rpc.ResponseError
	require.NoError(t, MapRevertError(success))

	plain := errors.New("dial tcp: connection refused")
	require.Equal(t, plain, MapRevertError(plain))

	for _, data := range []string{``, `"0x"`, `"0xzz"`, `"0x118c"`, `{"x":1}`} {
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(data)}
		require.Equal(t, rpcErr, MapRevertError(rpcErr), data)
	}

	var rpcErr *rpc.ResponseError
	owner := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x118cdaa70000000000000000000000002222222222222222222222222222222222222222"`)}
	mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", owner))
	require.ErrorIs(t, mapped, erc173.ErrUnauthorizedAccount)
	require.ErrorAs(t, mapped, &rpcErr)
	require.ErrorContains(t, mapped, "caller is not the owner: rpc: eth_call: ")

	allowance := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xfb8f41b2000000000000000000000000f2ece44980778966b8a0fccb3a9e339440f6e04500000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000006"`)}
	mapped = MapRevertError(allowance)
	require.ErrorIs(t, mapped, erc20.ErrInsufficientAllowance)
	require.NotErrorIs(t, mapped, ethregistrar.ErrUnknown)

	unknown := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}
	mapped = MapRevertError(unknown)
	require.ErrorIs(t, mapped, ethregistrar.ErrUnknown)
	require.EqualError(t, mapped, "unknown revert: 0xdeadbeef: "+unknown.Error())
}
