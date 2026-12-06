package permissionedregistry

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
)

// go test -run '^$' -fuzz '^FuzzCalldataRoundTrips$' -fuzztime=10s ./protocols/ens/permissionedregistry
func FuzzCalldataRoundTrips(f *testing.F) {
	f.Add("evmkit", []byte{0x3a, 0xb9}, []byte{0x11, 0x10}, uint64(1798973208), []byte{0x01})
	f.Add("", []byte{}, []byte{}, uint64(0), []byte{})
	f.Add("\x00\xff", make([]byte, 32), make([]byte, 32), ^uint64(0), []byte{0xff})
	f.Fuzz(func(t *testing.T, label string, idBytes, bitmapBytes []byte, expiry uint64, seed []byte) {
		if len(idBytes) > 32 || len(bitmapBytes) > 32 {
			return
		}
		id := new(big.Int).SetBytes(idBytes)
		roleBitmap := new(big.Int).SetBytes(bitmapBytes)
		account := types.NewAddressFromBytes(core.Keccak256(seed).Bytes()[12:])

		calldata, err := EncodeRegister(label, account, account, account, roleBitmap, expiry)
		require.NoError(t, err)
		vals, err := registerFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.Equal(t, label, vals[0].(string))
		require.True(t, account.Equal(vals[1].(*types.Address)))
		require.Zero(t, roleBitmap.Cmp(vals[4].(*big.Int)))
		require.Equal(t, expiry, vals[5].(uint64))

		calldata, err = EncodeRenew(id, expiry)
		require.NoError(t, err)
		vals, err = renewFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.Zero(t, id.Cmp(vals[0].(*big.Int)))
		require.Equal(t, expiry, vals[1].(uint64))

		calldata, err = EncodeSetParent(account, label)
		require.NoError(t, err)
		vals, err = setParentFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.True(t, account.Equal(vals[0].(*types.Address)))
		require.Equal(t, label, vals[1].(string))

		calldata, err = EncodeUnsafeTransfer(account, id, seed)
		require.NoError(t, err)
		vals, err = unsafeTransferFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.Zero(t, id.Cmp(vals[1].(*big.Int)))
		require.Equal(t, len(seed), len(vals[2].([]byte)))

		for _, tc := range []struct {
			fn     *abi.Function
			encode func() ([]byte, error)
		}{
			{getExpiryFn, func() ([]byte, error) { return EncodeGetExpiry(id) }},
			{getResourceFn, func() ([]byte, error) { return EncodeGetResource(id) }},
			{getTokenIDFn, func() ([]byte, error) { return EncodeGetTokenID(id) }},
			{getStateFn, func() ([]byte, error) { return EncodeGetState(id) }},
			{unregisterFn, func() ([]byte, error) { return EncodeUnregister(id) }},
		} {
			calldata, err := tc.encode()
			require.NoError(t, err)
			require.Len(t, calldata, 4+32)
			vals, err := tc.fn.DecodeCall(calldata)
			require.NoError(t, err)
			require.Zero(t, id.Cmp(vals[0].(*big.Int)))
		}

		for _, tc := range []struct {
			fn     *abi.Function
			encode func() ([]byte, error)
		}{
			{getSubregistryFn, func() ([]byte, error) { return EncodeGetSubregistry(label) }},
			{findOwnerFn, func() ([]byte, error) { return EncodeFindOwner(label) }},
			{findTokenIDFn, func() ([]byte, error) { return EncodeFindTokenID(label) }},
		} {
			calldata, err := tc.encode()
			require.NoError(t, err)
			vals, err := tc.fn.DecodeCall(calldata)
			require.NoError(t, err)
			require.Equal(t, label, vals[0].(string))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./protocols/ens/permissionedregistry
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	f.Add([]byte{0xc4, 0x4e, 0x23, 0x74})
	f.Add([]byte{0x68, 0xc1, 0x42, 0x5a, 0x00})
	f.Add([]byte{0xf1, 0xd4, 0x46, 0xc3})
	f.Add([]byte{0xe5, 0x8f, 0x6d, 0x5a})
	f.Add([]byte{0x67, 0x7f, 0x1c, 0x18})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		err := DecodeError(data)
		require.Error(t, err)
		if typed, ok := errors.AsType[*LabelExpiredError](err); ok {
			args, packErr := abi.Pack(errLabelExpired.Inputs, typed.TokenID)
			require.NoError(t, packErr)
			require.Equal(t, data[4:4+len(args)], args)
		}
		if typed, ok := errors.AsType[*CannotReduceExpiryError](err); ok {
			args, packErr := abi.Pack(errCannotReduceExpiry.Inputs, typed.OldExpiry, typed.NewExpiry)
			require.NoError(t, packErr)
			require.Equal(t, data[4:4+len(args)], args)
		}
		if typed, ok := errors.AsType[*CannotSetPastExpiryError](err); ok {
			args, packErr := abi.Pack(errCannotSetPastExpiry.Inputs, typed.Expiry)
			require.NoError(t, packErr)
			require.Equal(t, data[4:4+len(args)], args)
		}
		if typed, ok := errors.AsType[*TransferError](err); ok {
			args, packErr := abi.Pack(errTransferDisallowed.Inputs, typed.TokenID, typed.From)
			require.NoError(t, packErr)
			require.Equal(t, data[4:4+len(args)], args)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeReturnsNeverPanic$' -fuzztime=10s ./protocols/ens/permissionedregistry
func FuzzDecodeReturnsNeverPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add(make([]byte, 160))
	f.Fuzz(func(t *testing.T, data []byte) {
		if s, err := DecodeGetState(data); err == nil {
			require.LessOrEqual(t, s.Status, StatusRegistered)
			require.Equal(t, uint64(data[31]), uint64(s.Status))
			require.Zero(t, new(big.Int).SetBytes(data[96:128]).Cmp(s.TokenID))
			require.Zero(t, new(big.Int).SetBytes(data[128:160]).Cmp(s.Resource))
		}
		if s, err := DecodeGetStatus(data); err == nil {
			require.LessOrEqual(t, s, StatusRegistered)
		}
		if p, err := DecodeGetParent(data); err == nil {
			require.Equal(t, data[12:32], p.Registry.Bytes())
		}
		if u, err := DecodeGetURI(data); err == nil {
			require.Equal(t, data[44:64], u.Renderer.Bytes())
		}
		_, _ = DecodeUint256(data)
		_, _ = DecodeUint64(data)
		_, _ = DecodeAddress(data)
		_, _ = DecodeBool(data)
	})
}

// go test -run '^$' -fuzz '^FuzzExtractLabelsRegisteredNeverPanics$' -fuzztime=10s ./protocols/ens/permissionedregistry
func FuzzExtractLabelsRegisteredNeverPanics(f *testing.F) {
	f.Add(uint8(3), make([]byte, 160), []byte{0x01})
	f.Add(uint8(1), []byte{0x01}, []byte{})
	f.Add(uint8(4), make([]byte, 224), []byte{0x02})
	f.Fuzz(func(t *testing.T, topicCount uint8, data, seed []byte) {
		topics := []*types.Hash{types.MustNewHashFromHex("0x2fe093918572373e9f1f0368f414dffd0043a74ae8c9fd7b0e390b26a0d20b6e")}
		for i := range int(topicCount % 5) {
			hash := core.Keccak256(append([]byte{byte(i)}, seed...))
			if i == 2 {
				hash = types.NewHashFromBytes(append(make([]byte, 12), hash.Bytes()[12:]...))
			}
			topics = append(topics, hash)
		}
		logs := []tx.Log{{Address: types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4"), Topics: topics, Data: data}}

		events, err := ExtractLabelsRegistered(logs)
		if err == nil && len(events) == 1 {
			require.Len(t, topics, 4)
			require.Zero(t, new(big.Int).SetBytes(topics[1].Bytes()).Cmp(events[0].TokenID))
			require.True(t, topics[2].Equal(events[0].LabelHash))
			require.Equal(t, topics[3].Bytes()[12:], events[0].Sender.Bytes())
			require.Equal(t, data[44:64], events[0].Owner.Bytes())
		}
	})
}
