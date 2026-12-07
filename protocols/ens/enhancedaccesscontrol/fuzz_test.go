package enhancedaccesscontrol

import (
	"errors"
	"math/big"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
)

// go test -run '^$' -fuzz '^FuzzRoleCalldataRoundTrips$' -fuzztime=10s ./protocols/ens/enhancedaccesscontrol
func FuzzRoleCalldataRoundTrips(f *testing.F) {
	f.Add([]byte{0x3a, 0xb9}, []byte{0x01, 0x00, 0x00, 0x00}, []byte{0x11})
	f.Add([]byte{}, []byte{}, []byte{})
	f.Add(make([]byte, 32), make([]byte, 32), []byte{0xff})
	f.Fuzz(func(t *testing.T, resourceBytes, bitmapBytes, seed []byte) {
		if len(resourceBytes) > 32 || len(bitmapBytes) > 32 {
			return
		}
		resource := new(big.Int).SetBytes(resourceBytes)
		roleBitmap := new(big.Int).SetBytes(bitmapBytes)
		account := types.NewAddressFromBytes(core.Keccak256(seed).Bytes()[12:])

		for _, tc := range []struct {
			fn     *abi.Function
			encode func() ([]byte, error)
		}{
			{grantRolesFn, func() ([]byte, error) { return EncodeGrantRoles(resource, roleBitmap, account) }},
			{revokeRolesFn, func() ([]byte, error) { return EncodeRevokeRoles(resource, roleBitmap, account) }},
			{hasRolesFn, func() ([]byte, error) { return EncodeHasRoles(resource, roleBitmap, account) }},
			{isOnlyAssigneeFn, func() ([]byte, error) { return EncodeIsOnlyAssignee(resource, roleBitmap, account) }},
		} {
			calldata, err := tc.encode()
			require.NoError(t, err)
			require.Len(t, calldata, 4+3*32)
			vals, err := tc.fn.DecodeCall(calldata)
			require.NoError(t, err)
			require.Zero(t, resource.Cmp(vals[0].(*big.Int)))
			require.Zero(t, roleBitmap.Cmp(vals[1].(*big.Int)))
			require.True(t, account.Equal(vals[2].(*types.Address)))
		}

		for _, tc := range []struct {
			fn     *abi.Function
			encode func() ([]byte, error)
		}{
			{grantRootRolesFn, func() ([]byte, error) { return EncodeGrantRootRoles(roleBitmap, account) }},
			{revokeRootRolesFn, func() ([]byte, error) { return EncodeRevokeRootRoles(roleBitmap, account) }},
			{hasRootRolesFn, func() ([]byte, error) { return EncodeHasRootRoles(roleBitmap, account) }},
		} {
			calldata, err := tc.encode()
			require.NoError(t, err)
			vals, err := tc.fn.DecodeCall(calldata)
			require.NoError(t, err)
			require.Zero(t, roleBitmap.Cmp(vals[0].(*big.Int)))
			require.True(t, account.Equal(vals[1].(*types.Address)))
		}

		for _, tc := range []struct {
			fn     *abi.Function
			encode func() ([]byte, error)
		}{
			{getAssigneeCountFn, func() ([]byte, error) { return EncodeGetAssigneeCount(resource, roleBitmap) }},
			{hasAssigneesFn, func() ([]byte, error) { return EncodeHasAssignees(resource, roleBitmap) }},
		} {
			calldata, err := tc.encode()
			require.NoError(t, err)
			vals, err := tc.fn.DecodeCall(calldata)
			require.NoError(t, err)
			require.Zero(t, resource.Cmp(vals[0].(*big.Int)))
			require.Zero(t, roleBitmap.Cmp(vals[1].(*big.Int)))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./protocols/ens/enhancedaccesscontrol
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	f.Add([]byte{0x4b, 0x27, 0xa1, 0x33})
	f.Add([]byte{0xd1, 0xa3, 0xb3, 0x55, 0x00})
	f.Add([]byte{0xf9, 0x16, 0x53, 0x48})
	f.Add([]byte{0x2a, 0x7b, 0x2d, 0x20})
	f.Add([]byte{0xc2, 0x84, 0x24, 0x58})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		err := DecodeError(data)
		require.Error(t, err)
		if typed, ok := errors.AsType[*AccountRolesError](err); ok {
			args, packErr := abi.Pack(errCannotGrantRoles.Inputs, typed.Resource, typed.RoleBitmap, typed.Account)
			require.NoError(t, packErr)
			require.Equal(t, data[4:4+len(args)], args)
		}
		if typed, ok := errors.AsType[*AssigneesError](err); ok {
			args, packErr := abi.Pack(errMaxAssignees.Inputs, typed.Resource, typed.Role)
			require.NoError(t, packErr)
			require.Equal(t, data[4:4+len(args)], args)
		}
		if typed, ok := errors.AsType[*InvalidRoleBitmapError](err); ok {
			args, packErr := abi.Pack(errInvalidRoleBitmap.Inputs, typed.RoleBitmap)
			require.NoError(t, packErr)
			require.Equal(t, data[4:4+len(args)], args)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeReturnsNeverPanic$' -fuzztime=10s ./protocols/ens/enhancedaccesscontrol
func FuzzDecodeReturnsNeverPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add(make([]byte, 64))
	f.Fuzz(func(t *testing.T, data []byte) {
		if v, err := DecodeUint256(data); err == nil {
			require.Zero(t, new(big.Int).SetBytes(data[:32]).Cmp(v))
		}
		if c, err := DecodeGetAssigneeCount(data); err == nil {
			require.Zero(t, new(big.Int).SetBytes(data[:32]).Cmp(c.Counts))
			require.Zero(t, new(big.Int).SetBytes(data[32:64]).Cmp(c.Mask))
			for nybble := range uint(64) {
				byteIndex := 31 - nybble/2
				want := data[byteIndex] & 0xf
				if nybble%2 == 1 {
					want = data[byteIndex] >> 4
				}
				require.Equal(t, want, c.Of(nybble))
			}
		}
		_, _ = DecodeBool(data)
	})
}

// go test -run '^$' -fuzz '^FuzzExtractRolesChangedNeverPanics$' -fuzztime=10s ./protocols/ens/enhancedaccesscontrol
func FuzzExtractRolesChangedNeverPanics(f *testing.F) {
	f.Add(uint8(2), make([]byte, 64), []byte{0x01})
	f.Add(uint8(1), []byte{0x01}, []byte{})
	f.Add(uint8(3), make([]byte, 128), []byte{0x02})
	f.Fuzz(func(t *testing.T, topicCount uint8, data, seed []byte) {
		topics := []*types.Hash{types.MustNewHashFromHex("0x0d35bf721a39b614de00ca5038e1deb0cb0c69a278645e83405a7226cf80ba3c")}
		for i := range int(topicCount % 5) {
			topics = append(topics, core.Keccak256(append([]byte{byte(i)}, seed...)))
		}
		logs := []tx.Log{{Address: types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4"), Topics: topics, Data: data}}

		events, err := ExtractRolesChanged(logs)
		if err == nil && len(events) == 1 {
			require.Len(t, topics, 3)
			require.Zero(t, new(big.Int).SetBytes(topics[1].Bytes()).Cmp(events[0].Resource))
			require.Equal(t, topics[2].Bytes()[12:], events[0].Account.Bytes())
			require.Zero(t, new(big.Int).SetBytes(data[:32]).Cmp(events[0].OldRoleBitmap))
			require.Zero(t, new(big.Int).SetBytes(data[32:64]).Cmp(events[0].NewRoleBitmap))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzRoleBitmap$' -fuzztime=10s ./protocols/ens/enhancedaccesscontrol
func FuzzRoleBitmap(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 31, 32, 63})
	f.Add([]byte{6, 38, 6})
	f.Add([]byte{0, 64})
	f.Add([]byte{255})
	f.Fuzz(func(t *testing.T, raw []byte) {
		nybbles := make([]uint, len(raw))
		valid := true
		for i, b := range raw {
			nybbles[i] = uint(b)
			valid = valid && b <= MaxNybble
		}

		bitmap, err := RoleBitmap(nybbles...)
		if !valid {
			require.Error(t, err)
			require.Nil(t, bitmap)
			return
		}
		require.NoError(t, err)
		require.LessOrEqual(t, bitmap.BitLen(), 4*MaxNybble+1)
		for bit := 0; bit < bitmap.BitLen(); bit++ {
			require.Equal(t, bitmap.Bit(bit) == 1, bit%4 == 0 && slices.Contains(nybbles, uint(bit/4)), "bit %d", bit)
		}
	})
}
