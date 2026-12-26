package v4

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzDecodeConfigPermissionsNeverPanic$' -fuzztime=10s ./protocols/aave/v4
func FuzzDecodeConfigPermissionsNeverPanic(f *testing.F) {
	f.Add(make([]byte, 96))
	f.Add(append(make([]byte, 31), 0x01))
	f.Add([]byte{0x01})

	f.Fuzz(func(t *testing.T, data []byte) {
		out, err := DecodeConfigPermissions(data)
		if err == nil {
			require.GreaterOrEqual(t, len(data), 96)
			require.Equal(t, data[31] == 1, out.CanSetUsingAsCollateral)
			require.Equal(t, data[63] == 1, out.CanUpdateUserRiskPremium)
			require.Equal(t, data[95] == 1, out.CanUpdateUserDynamicConfig)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzEncodeConfigPermissionRoundTrip$' -fuzztime=10s ./protocols/aave/v4
func FuzzEncodeConfigPermissionRoundTrip(f *testing.F) {
	f.Add(make([]byte, 20), []byte{0x83}, true)
	f.Add([]byte{0x94, 0xe7}, make([]byte, 20), false)
	f.Add([]byte{}, []byte{0x01}, true)

	f.Fuzz(func(t *testing.T, who, delegatee []byte, status bool) {
		spoke := types.NewAddressFromBytes(who)
		d := types.NewAddressFromBytes(delegatee)

		data, err := EncodeSetCanUpdateUserRiskPremiumPermission(spoke, d, status)
		require.NoError(t, err)
		require.Len(t, data, 100)
		sel := setCanUpdateUserRiskPremiumPermissionFn.Selector()
		require.Equal(t, sel[:], data[:4])

		vals, err := setCanUpdateUserRiskPremiumPermissionFn.DecodeCall(data)
		require.NoError(t, err)
		require.True(t, spoke.Equal(vals[0].(*types.Address)))
		require.True(t, d.Equal(vals[1].(*types.Address)))
		require.Equal(t, status, vals[2].(bool))
	})
}
