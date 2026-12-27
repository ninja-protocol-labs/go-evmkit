package enhancedaccesscontrol

import (
	"encoding/binary"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestInterfaceID(t *testing.T) {
	var xor uint32
	for _, selector := range [][]byte{
		grantRolesFn.SelectorBytes(),
		grantRootRolesFn.SelectorBytes(),
		revokeRolesFn.SelectorBytes(),
		revokeRootRolesFn.SelectorBytes(),
		rootResourceFn.SelectorBytes(),
		rolesFn.SelectorBytes(),
		roleCountFn.SelectorBytes(),
		hasRootRolesFn.SelectorBytes(),
		hasRolesFn.SelectorBytes(),
		getAssigneeCountFn.SelectorBytes(),
		hasAssigneesFn.SelectorBytes(),
		isOnlyAssigneeFn.SelectorBytes(),
	} {
		xor ^= binary.BigEndian.Uint32(selector)
	}
	require.Equal(t, "0x0132e43d", IEnhancedAccessControlID.String())
	require.Equal(t, binary.BigEndian.Uint32(IEnhancedAccessControlID[:]), xor)
}

func TestErrorSelectors(t *testing.T) {
	tests := []struct {
		name string
		got  [4]byte
		want string
	}{
		{"EACUnauthorizedAccountRoles", errUnauthorizedAccountRoles.Selector(), "0x4b27a133"},
		{"EACCannotGrantRoles", errCannotGrantRoles.Selector(), "0xd1a3b355"},
		{"EACCannotRevokeRoles", errCannotRevokeRoles.Selector(), "0xa604e318"},
		{"EACRootResourceNotAllowed", errRootResourceNotAllowed.Selector(), "0xc2842458"},
		{"EACMaxAssignees", errMaxAssignees.Selector(), "0xf9165348"},
		{"EACMinAssignees", errMinAssignees.Selector(), "0x1f80c19b"},
		{"EACInvalidRoleBitmap", errInvalidRoleBitmap.Selector(), "0x2a7b2d20"},
		{"EACInvalidAccount", errInvalidAccount.Selector(), "0xec3fc592"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.got[:]))
		})
	}
}

func TestEventTopic(t *testing.T) {
	topic0, ok := rolesChangedEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0x0d35bf721a39b614de00ca5038e1deb0cb0c69a278645e83405a7226cf80ba3c", encoding.Hex.EncodePrefixed(topic0[:]))
	require.Equal(t, 3, rolesChangedEvent.TopicCount())
}

func TestEncodeCalls(t *testing.T) {
	resource, ok := new(big.Int).SetString("3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000", 16)
	require.True(t, ok)
	role := big.NewInt(0x1000000)
	adminRole := new(big.Int).Lsh(role, 128)
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	tests := []struct {
		name string
		got  func() ([]byte, error)
		want string
	}{
		{"grantRoles", func() ([]byte, error) { return EncodeGrantRoles(resource, role, account) }, "0x7c3005863ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d0000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000001111111111111111111111111111111111111111"},
		{"grantRootRoles", func() ([]byte, error) { return EncodeGrantRootRoles(adminRole, account) }, "0x072d5d7700000000000000000000000001000000000000000000000000000000000000000000000000000000000000001111111111111111111111111111111111111111"},
		{"revokeRoles", func() ([]byte, error) { return EncodeRevokeRoles(resource, role, account) }, "0xdfa70d8b3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d0000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000001111111111111111111111111111111111111111"},
		{"revokeRootRoles", func() ([]byte, error) { return EncodeRevokeRootRoles(adminRole, account) }, "0xce156e8200000000000000000000000001000000000000000000000000000000000000000000000000000000000000001111111111111111111111111111111111111111"},
		{"ROOT_RESOURCE", func() ([]byte, error) { return EncodeRootResource(), nil }, "0x1c3fc3eb"},
		{"roles", func() ([]byte, error) { return EncodeRoles(resource, account) }, "0x5adf47243ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d000000000000000000000000000000001111111111111111111111111111111111111111"},
		{"roleCount", func() ([]byte, error) { return EncodeRoleCount(resource) }, "0x2f27fa243ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000"},
		{"hasRootRoles", func() ([]byte, error) { return EncodeHasRootRoles(adminRole, account) }, "0x781ef8db00000000000000000000000001000000000000000000000000000000000000000000000000000000000000001111111111111111111111111111111111111111"},
		{"hasRoles", func() ([]byte, error) { return EncodeHasRoles(resource, role, account) }, "0xd3bf89b13ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d0000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000001111111111111111111111111111111111111111"},
		{"getAssigneeCount", func() ([]byte, error) { return EncodeGetAssigneeCount(resource, role) }, "0x3634f9113ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d000000000000000000000000000000000000000000000000000000000000000001000000"},
		{"hasAssignees", func() ([]byte, error) { return EncodeHasAssignees(resource, role) }, "0x11b8e00a3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d000000000000000000000000000000000000000000000000000000000000000001000000"},
		{"isOnlyAssignee", func() ([]byte, error) { return EncodeIsOnlyAssignee(resource, role, account) }, "0x8e77c95f3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d0000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000001111111111111111111111111111111111111111"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.got()
			require.NoError(t, err)
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(got))
		})
	}
}

func TestEncodeCallsRejectInvalidInputs(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	negative := big.NewInt(-1)
	tooWide := new(big.Int).Lsh(big.NewInt(1), 256)

	_, err := EncodeGrantRoles(negative, big.NewInt(1), account)
	require.ErrorContains(t, err, "enhancedaccesscontrol: encodeGrantRoles: ")
	_, err = EncodeGrantRootRoles(tooWide, account)
	require.ErrorContains(t, err, "enhancedaccesscontrol: encodeGrantRootRoles: ")
	_, err = EncodeRevokeRoles(big.NewInt(1), big.NewInt(1), nil)
	require.ErrorContains(t, err, "enhancedaccesscontrol: encodeRevokeRoles: ")
	_, err = EncodeRevokeRootRoles(negative, account)
	require.ErrorContains(t, err, "enhancedaccesscontrol: encodeRevokeRootRoles: ")
	_, err = EncodeRoles(tooWide, account)
	require.ErrorContains(t, err, "enhancedaccesscontrol: encodeRoles: ")
	_, err = EncodeRoleCount(negative)
	require.ErrorContains(t, err, "enhancedaccesscontrol: encodeRoleCount: ")
	_, err = EncodeHasRootRoles(big.NewInt(1), nil)
	require.ErrorContains(t, err, "enhancedaccesscontrol: encodeHasRootRoles: ")
	_, err = EncodeHasRoles(big.NewInt(1), tooWide, account)
	require.ErrorContains(t, err, "enhancedaccesscontrol: encodeHasRoles: ")
	_, err = EncodeGetAssigneeCount(big.NewInt(1), negative)
	require.ErrorContains(t, err, "enhancedaccesscontrol: encodeGetAssigneeCount: ")
	_, err = EncodeHasAssignees(tooWide, big.NewInt(1))
	require.ErrorContains(t, err, "enhancedaccesscontrol: encodeHasAssignees: ")
	_, err = EncodeIsOnlyAssignee(big.NewInt(1), big.NewInt(1), nil)
	require.ErrorContains(t, err, "enhancedaccesscontrol: encodeIsOnlyAssignee: ")
}

func TestDecodeReturns(t *testing.T) {
	rolesReturn, err := encoding.Hex.Decode("0x0000000000000000000000001110000000000000000000000000000001100000")
	require.NoError(t, err)
	roles, err := DecodeUint256(rolesReturn)
	require.NoError(t, err)
	require.Equal(t, "1110000000000000000000000000000001100000", roles.Text(16))

	countReturn, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000003000000000000000000000000000000000000000000000000000000000000000f000000")
	require.NoError(t, err)
	count, err := DecodeGetAssigneeCount(countReturn)
	require.NoError(t, err)
	require.Equal(t, int64(0x3000000), count.Counts.Int64())
	require.Equal(t, int64(0xf000000), count.Mask.Int64())
	require.Equal(t, uint8(3), count.Of(6))
	require.Zero(t, count.Of(5))

	boolReturn, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	ok, err := DecodeBool(boolReturn)
	require.NoError(t, err)
	require.True(t, ok)
}

func TestDecodeReturnsRejectMalformedData(t *testing.T) {
	word, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	dirtyBool, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000002")
	require.NoError(t, err)

	_, err = DecodeUint256(word[:31])
	require.ErrorContains(t, err, "enhancedaccesscontrol: decodeUint256: ")
	_, err = DecodeGetAssigneeCount(word)
	require.ErrorContains(t, err, "enhancedaccesscontrol: decodeGetAssigneeCount: ")
	_, err = DecodeBool(dirtyBool)
	require.ErrorContains(t, err, "enhancedaccesscontrol: decodeBool: ")
}

func TestAssigneeCountOf(t *testing.T) {
	counts, ok := new(big.Int).SetString("f0000000000000000000000000000000000000000000000000000000000000a1", 16)
	require.True(t, ok)
	c := NewAssigneeCount(counts, nil)

	require.Equal(t, uint8(1), c.Of(0))
	require.Equal(t, uint8(10), c.Of(1))
	require.Zero(t, c.Of(2))
	require.Equal(t, uint8(15), c.Of(63))
	require.Zero(t, c.Of(64))
	require.Zero(t, NewAssigneeCount(nil, nil).Of(0))
	var none *AssigneeCount
	require.Zero(t, none.Of(0))
}

func TestRoleBitmap(t *testing.T) {
	for _, tc := range []struct {
		name    string
		nybbles []uint
		want    string
	}{
		{"none", nil, "0"},
		{"0", []uint{0}, "1"},
		{"6", []uint{6}, "1000000"},
		{"31", []uint{31}, "10000000000000000000000000000000"},
		{"32", []uint{32}, "100000000000000000000000000000000"},
		{"63", []uint{63}, "1000000000000000000000000000000000000000000000000000000000000000"},
		{"role and admin", []uint{6, 38}, "100000000000000000000000000000001000000"},
		{"duplicate", []uint{6, 6}, "1000000"},
		{"all", []uint{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63}, "1111111111111111111111111111111111111111111111111111111111111111"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bitmap, err := RoleBitmap(tc.nybbles...)
			require.NoError(t, err)
			require.Equal(t, tc.want, bitmap.Text(16))
			require.Equal(t, bitmap, MustRoleBitmap(tc.nybbles...))
		})
	}

	for _, nybbles := range [][]uint{{64}, {0, 64}, {^uint(0)}} {
		bitmap, err := RoleBitmap(nybbles...)
		require.EqualError(t, err, fmt.Sprintf("enhancedaccesscontrol: roleBitmap: nybble %d is past 63", nybbles[len(nybbles)-1]))
		require.Nil(t, bitmap)
		require.Panics(t, func() { MustRoleBitmap(nybbles...) })
	}
}

func TestDecodeError(t *testing.T) {
	tests := []struct {
		name string
		data string
		want error
		msg  string
	}{
		{"EACUnauthorizedAccountRoles", "0x4b27a1333ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d0000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000001111111111111111111111111111111111111111", ErrUnauthorizedAccountRoles, "unauthorized account roles: resource 26561074693982588790181303877980380616157242561779433561062362624844986580992, roles 0x1000000, account 0x1111111111111111111111111111111111111111"},
		{"EACCannotGrantRoles", "0xd1a3b3553ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d0000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000001111111111111111111111111111111111111111", ErrCannotGrantRoles, "cannot grant roles: resource 26561074693982588790181303877980380616157242561779433561062362624844986580992, roles 0x100000000000000000000000000000000000000, account 0x1111111111111111111111111111111111111111"},
		{"EACCannotRevokeRoles", "0xa604e318000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000001111111111111111111111111111111111111111", ErrCannotRevokeRoles, "cannot revoke roles: resource 0, roles 0x100000000000000000000000000000000000000, account 0x1111111111111111111111111111111111111111"},
		{"EACRootResourceNotAllowed", "0xc2842458", ErrRootResourceNotAllowed, "root resource not allowed"},
		{"EACMaxAssignees", "0xf91653483ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d000000000000000000000000000000000000000000000000000000000000000001000000", ErrMaxAssignees, "max assignees: resource 26561074693982588790181303877980380616157242561779433561062362624844986580992, roles 0x1000000"},
		{"EACMinAssignees", "0x1f80c19b3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d000000000000000000000000000000000000000000000000000000000000000001000000", ErrMinAssignees, "min assignees: resource 26561074693982588790181303877980380616157242561779433561062362624844986580992, roles 0x1000000"},
		{"EACInvalidRoleBitmap", "0x2a7b2d200000000000000000000000000000000000000000000000000000000000000002", ErrInvalidRoleBitmap, "invalid role bitmap: 0x2"},
		{"EACInvalidAccount", "0xec3fc592", ErrInvalidAccount, "invalid account"},
		{"Error(string)", "0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000046e6f706500000000000000000000000000000000000000000000000000000000", ErrUnknown, "unknown revert: nope"},
		{"unknown selector", "0xdeadbeef", ErrUnknown, "unknown revert: 0xdeadbeef"},
		{"too short", "0x4b27", ErrUnknown, "unknown revert: 0x4b27"},
		{"truncated EACUnauthorizedAccountRoles", "0x4b27a1333ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000", ErrUnauthorizedAccountRoles, "unauthorized account roles"},
		{"truncated EACCannotGrantRoles", "0xd1a3b355", ErrCannotGrantRoles, "cannot grant roles"},
		{"truncated EACCannotRevokeRoles", "0xa604e318", ErrCannotRevokeRoles, "cannot revoke roles"},
		{"dirty account EACCannotGrantRoles", "0xd1a3b3553ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d0000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000011111111111111111111111111111111111111111", ErrCannotGrantRoles, "cannot grant roles"},
		{"truncated EACMaxAssignees", "0xf9165348", ErrMaxAssignees, "max assignees"},
		{"truncated EACMinAssignees", "0x1f80c19b3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000", ErrMinAssignees, "min assignees"},
		{"truncated EACInvalidRoleBitmap", "0x2a7b2d20", ErrInvalidRoleBitmap, "invalid role bitmap"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := encoding.Hex.Decode(tc.data)
			require.NoError(t, err)
			err = DecodeError(data)
			require.ErrorIs(t, err, tc.want)
			require.EqualError(t, err, tc.msg)
		})
	}
}

func TestDecodeErrorTypedFields(t *testing.T) {
	resource, ok := new(big.Int).SetString("3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000", 16)
	require.True(t, ok)
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	unauthorizedData, err := encoding.Hex.Decode("0x4b27a1333ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d0000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000001111111111111111111111111111111111111111")
	require.NoError(t, err)
	unauthorized, ok := errors.AsType[*AccountRolesError](DecodeError(unauthorizedData))
	require.True(t, ok)
	require.Equal(t, ErrUnauthorizedAccountRoles, unauthorized.Err)
	require.Zero(t, resource.Cmp(unauthorized.Resource))
	require.Zero(t, big.NewInt(0x1000000).Cmp(unauthorized.RoleBitmap))
	require.True(t, account.Equal(unauthorized.Account))
	require.NotErrorIs(t, unauthorized, ErrCannotGrantRoles)
	require.NotErrorIs(t, unauthorized, ErrCannotRevokeRoles)

	revokeData, err := encoding.Hex.Decode("0xa604e318000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000001111111111111111111111111111111111111111")
	require.NoError(t, err)
	revoke, ok := errors.AsType[*AccountRolesError](DecodeError(revokeData))
	require.True(t, ok)
	require.Equal(t, ErrCannotRevokeRoles, revoke.Err)
	require.Zero(t, revoke.Resource.Sign())
	require.Zero(t, new(big.Int).Lsh(big.NewInt(0x1000000), 128).Cmp(revoke.RoleBitmap))
	require.True(t, account.Equal(revoke.Account))

	minData, err := encoding.Hex.Decode("0x1f80c19b3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d000000000000000000000000000000000000000000000000000000000000000001000000")
	require.NoError(t, err)
	minAssignees, ok := errors.AsType[*AssigneesError](DecodeError(minData))
	require.True(t, ok)
	require.Equal(t, ErrMinAssignees, minAssignees.Err)
	require.Zero(t, resource.Cmp(minAssignees.Resource))
	require.Zero(t, big.NewInt(0x1000000).Cmp(minAssignees.Role))
	require.NotErrorIs(t, minAssignees, ErrMaxAssignees)

	bitmapData, err := encoding.Hex.Decode("0x2a7b2d200000000000000000000000000000000000000000000000000000000000000002")
	require.NoError(t, err)
	bitmap, ok := errors.AsType[*InvalidRoleBitmapError](DecodeError(bitmapData))
	require.True(t, ok)
	require.Zero(t, big.NewInt(2).Cmp(bitmap.RoleBitmap))

	selectorOnly, err := encoding.Hex.Decode("0xd1a3b355")
	require.NoError(t, err)
	_, ok = errors.AsType[*AccountRolesError](DecodeError(selectorOnly))
	require.False(t, ok)
}

func TestMapRevertError(t *testing.T) {
	require.NoError(t, MapRevertError(nil))
	var success *rpc.ResponseError
	require.NoError(t, MapRevertError(success))

	plain := errors.New("dial tcp: connection refused")
	require.Equal(t, plain, MapRevertError(plain))

	for _, data := range []string{``, `"0x"`, `"0xzz"`, `"0x4b27"`, `{"x":1}`} {
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(data)}
		require.Equal(t, rpcErr, MapRevertError(rpcErr), data)
	}

	rootNotAllowed := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xc2842458"`)}
	mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", rootNotAllowed))
	require.ErrorIs(t, mapped, ErrRootResourceNotAllowed)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, mapped, &rpcErr)
	require.ErrorContains(t, mapped, "root resource not allowed: rpc: eth_call: ")

	cannotGrant := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xd1a3b3553ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d0000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000001111111111111111111111111111111111111111"`)}
	mapped = MapRevertError(cannotGrant)
	require.ErrorIs(t, mapped, ErrCannotGrantRoles)
	typed, ok := errors.AsType[*AccountRolesError](mapped)
	require.True(t, ok)
	require.True(t, typed.Account.Equal(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")))
	require.ErrorAs(t, mapped, &rpcErr)

	unknown := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}
	mapped = MapRevertError(unknown)
	require.ErrorIs(t, mapped, ErrUnknown)
	require.EqualError(t, mapped, "unknown revert: 0xdeadbeef: "+unknown.Error())
}

func TestAllAndAdminRolesMatchEACBaseRolesLib(t *testing.T) {
	all, ok := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
	require.True(t, ok)
	admin, ok := new(big.Int).SetString("1111111111111111111111111111111100000000000000000000000000000000", 16)
	require.True(t, ok)

	require.Zero(t, all.Cmp(AllRoles()))
	require.Zero(t, admin.Cmp(AdminRoles()))
	require.Zero(t, all.Cmp(MustRoleBitmap(0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31,
		32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63)))
	require.Zero(t, admin.Cmp(MustRoleBitmap(32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63)))

	mutated := AllRoles()
	mutated.SetUint64(0)
	require.Zero(t, all.Cmp(AllRoles()))
}
