package universalresolver

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestContractRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe")

	require.Equal(t, &ContractRequest{Contract: contract}, NewContractRequest(contract))

	tests := []struct {
		name    string
		req     *ContractRequest
		wantErr string
	}{
		{"valid", &ContractRequest{Contract: contract}, ""},
		{"nil request", nil, "invalid request: request is nil"},
		{"contract missing", &ContractRequest{}, "invalid request: contract is nil"},
		{"everything missing", &ContractRequest{}, "invalid request: contract is nil"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.wantErr)
		})
	}
}

func TestNameRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe")
	name := []byte{0x03, 0x65, 0x74, 0x68, 0x00}

	require.Equal(t, &NameRequest{Contract: contract, Name: name}, NewNameRequest(contract, name))

	tests := []struct {
		name    string
		req     *NameRequest
		wantErr string
	}{
		{"valid", &NameRequest{Contract: contract, Name: name}, ""},
		{"nil request", nil, "invalid request: request is nil"},
		{"contract missing", &NameRequest{Name: name}, "invalid request: contract is nil"},
		{"name missing", &NameRequest{Contract: contract}, "invalid request: name is empty"},
		{"name empty", &NameRequest{Contract: contract, Name: []byte{}}, "invalid request: name is empty"},
		{"everything missing", &NameRequest{}, "invalid request: contract is nil"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.wantErr)
		})
	}
}

func TestResolveRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe")
	name := []byte{0x03, 0x65, 0x74, 0x68, 0x00}
	data := []byte{0x3b, 0x3b, 0x57, 0xde}

	require.Equal(t, &ResolveRequest{Contract: contract, Name: name, Data: data}, NewResolveRequest(contract, name, data))

	tests := []struct {
		name    string
		req     *ResolveRequest
		wantErr string
	}{
		{"valid", &ResolveRequest{Contract: contract, Name: name, Data: data}, ""},
		{"nil request", nil, "invalid request: request is nil"},
		{"contract missing", &ResolveRequest{Name: name, Data: data}, "invalid request: contract is nil"},
		{"name missing", &ResolveRequest{Contract: contract, Data: data}, "invalid request: name is empty"},
		{"name empty", &ResolveRequest{Contract: contract, Name: []byte{}, Data: data}, "invalid request: name is empty"},
		{"data missing", &ResolveRequest{Contract: contract, Name: name}, "invalid request: data is empty"},
		{"data empty", &ResolveRequest{Contract: contract, Name: name, Data: []byte{}}, "invalid request: data is empty"},
		{"everything missing", &ResolveRequest{}, "invalid request: contract is nil"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.wantErr)
		})
	}
}

func TestResolveWithGatewaysRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe")
	name := []byte{0x03, 0x65, 0x74, 0x68, 0x00}
	data := []byte{0x3b, 0x3b, 0x57, 0xde}
	gateways := []string{LocalBatchGatewayURL}

	require.Equal(t, &ResolveWithGatewaysRequest{Contract: contract, Name: name, Data: data, Gateways: gateways}, NewResolveWithGatewaysRequest(contract, name, data, gateways))

	tests := []struct {
		name    string
		req     *ResolveWithGatewaysRequest
		wantErr string
	}{
		{"valid", &ResolveWithGatewaysRequest{Contract: contract, Name: name, Data: data, Gateways: gateways}, ""},
		{"nil request", nil, "invalid request: request is nil"},
		{"contract missing", &ResolveWithGatewaysRequest{Name: name, Data: data, Gateways: gateways}, "invalid request: contract is nil"},
		{"name missing", &ResolveWithGatewaysRequest{Contract: contract, Data: data, Gateways: gateways}, "invalid request: name is empty"},
		{"name empty", &ResolveWithGatewaysRequest{Contract: contract, Name: []byte{}, Data: data, Gateways: gateways}, "invalid request: name is empty"},
		{"data missing", &ResolveWithGatewaysRequest{Contract: contract, Name: name, Gateways: gateways}, "invalid request: data is empty"},
		{"data empty", &ResolveWithGatewaysRequest{Contract: contract, Name: name, Data: []byte{}, Gateways: gateways}, "invalid request: data is empty"},
		{"gateways missing", &ResolveWithGatewaysRequest{Contract: contract, Name: name, Data: data}, ""},
		{"gateways empty", &ResolveWithGatewaysRequest{Contract: contract, Name: name, Data: data, Gateways: []string{}}, ""},
		{"everything missing", &ResolveWithGatewaysRequest{}, "invalid request: contract is nil"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.wantErr)
		})
	}
}

func TestResolveWithResolverRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe")
	resolver := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	name := []byte{0x03, 0x65, 0x74, 0x68, 0x00}
	data := []byte{0x3b, 0x3b, 0x57, 0xde}
	gateways := []string{LocalBatchGatewayURL}

	require.Equal(t, &ResolveWithResolverRequest{Contract: contract, Resolver: resolver, Name: name, Data: data, Gateways: gateways}, NewResolveWithResolverRequest(contract, resolver, name, data, gateways))

	tests := []struct {
		name    string
		req     *ResolveWithResolverRequest
		wantErr string
	}{
		{"valid", &ResolveWithResolverRequest{Contract: contract, Resolver: resolver, Name: name, Data: data, Gateways: gateways}, ""},
		{"nil request", nil, "invalid request: request is nil"},
		{"contract missing", &ResolveWithResolverRequest{Resolver: resolver, Name: name, Data: data, Gateways: gateways}, "invalid request: contract is nil"},
		{"resolver missing", &ResolveWithResolverRequest{Contract: contract, Name: name, Data: data, Gateways: gateways}, "invalid request: resolver is nil"},
		{"name missing", &ResolveWithResolverRequest{Contract: contract, Resolver: resolver, Data: data, Gateways: gateways}, "invalid request: name is empty"},
		{"name empty", &ResolveWithResolverRequest{Contract: contract, Resolver: resolver, Name: []byte{}, Data: data, Gateways: gateways}, "invalid request: name is empty"},
		{"data missing", &ResolveWithResolverRequest{Contract: contract, Resolver: resolver, Name: name, Gateways: gateways}, "invalid request: data is empty"},
		{"data empty", &ResolveWithResolverRequest{Contract: contract, Resolver: resolver, Name: name, Data: []byte{}, Gateways: gateways}, "invalid request: data is empty"},
		{"gateways missing", &ResolveWithResolverRequest{Contract: contract, Resolver: resolver, Name: name, Data: data}, ""},
		{"gateways empty", &ResolveWithResolverRequest{Contract: contract, Resolver: resolver, Name: name, Data: data, Gateways: []string{}}, ""},
		{"everything missing", &ResolveWithResolverRequest{}, "invalid request: contract is nil"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.wantErr)
		})
	}
}

func TestResolveWithNormalizationRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe")
	ensip15 := types.MustNewAddressFromHex("0x00000000000000000000000000000000000E1515")
	name := []byte{0x03, 0x65, 0x74, 0x68, 0x00}
	data := []byte{0x3b, 0x3b, 0x57, 0xde}

	require.Equal(t, &ResolveWithNormalizationRequest{Contract: contract, Name: name, Data: data, ENSIP15: ensip15}, NewResolveWithNormalizationRequest(contract, name, data, ensip15))

	tests := []struct {
		name    string
		req     *ResolveWithNormalizationRequest
		wantErr string
	}{
		{"valid", &ResolveWithNormalizationRequest{Contract: contract, Name: name, Data: data, ENSIP15: ensip15}, ""},
		{"nil request", nil, "invalid request: request is nil"},
		{"contract missing", &ResolveWithNormalizationRequest{Name: name, Data: data, ENSIP15: ensip15}, "invalid request: contract is nil"},
		{"name missing", &ResolveWithNormalizationRequest{Contract: contract, Data: data, ENSIP15: ensip15}, "invalid request: name is empty"},
		{"name empty", &ResolveWithNormalizationRequest{Contract: contract, Name: []byte{}, Data: data, ENSIP15: ensip15}, "invalid request: name is empty"},
		{"data missing", &ResolveWithNormalizationRequest{Contract: contract, Name: name, ENSIP15: ensip15}, "invalid request: data is empty"},
		{"data empty", &ResolveWithNormalizationRequest{Contract: contract, Name: name, Data: []byte{}, ENSIP15: ensip15}, "invalid request: data is empty"},
		{"ensip15 missing", &ResolveWithNormalizationRequest{Contract: contract, Name: name, Data: data}, "invalid request: ensip15 is nil"},
		{"everything missing", &ResolveWithNormalizationRequest{}, "invalid request: contract is nil"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.wantErr)
		})
	}
}

func TestResolveWithGatewaysAndNormalizationRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe")
	ensip15 := types.MustNewAddressFromHex("0x00000000000000000000000000000000000E1515")
	name := []byte{0x03, 0x65, 0x74, 0x68, 0x00}
	data := []byte{0x3b, 0x3b, 0x57, 0xde}
	gateways := []string{LocalBatchGatewayURL}

	require.Equal(t, &ResolveWithGatewaysAndNormalizationRequest{Contract: contract, Name: name, Data: data, Gateways: gateways, ENSIP15: ensip15}, NewResolveWithGatewaysAndNormalizationRequest(contract, name, data, gateways, ensip15))

	tests := []struct {
		name    string
		req     *ResolveWithGatewaysAndNormalizationRequest
		wantErr string
	}{
		{"valid", &ResolveWithGatewaysAndNormalizationRequest{Contract: contract, Name: name, Data: data, Gateways: gateways, ENSIP15: ensip15}, ""},
		{"nil request", nil, "invalid request: request is nil"},
		{"contract missing", &ResolveWithGatewaysAndNormalizationRequest{Name: name, Data: data, Gateways: gateways, ENSIP15: ensip15}, "invalid request: contract is nil"},
		{"name missing", &ResolveWithGatewaysAndNormalizationRequest{Contract: contract, Data: data, Gateways: gateways, ENSIP15: ensip15}, "invalid request: name is empty"},
		{"name empty", &ResolveWithGatewaysAndNormalizationRequest{Contract: contract, Name: []byte{}, Data: data, Gateways: gateways, ENSIP15: ensip15}, "invalid request: name is empty"},
		{"data missing", &ResolveWithGatewaysAndNormalizationRequest{Contract: contract, Name: name, Gateways: gateways, ENSIP15: ensip15}, "invalid request: data is empty"},
		{"data empty", &ResolveWithGatewaysAndNormalizationRequest{Contract: contract, Name: name, Data: []byte{}, Gateways: gateways, ENSIP15: ensip15}, "invalid request: data is empty"},
		{"gateways missing", &ResolveWithGatewaysAndNormalizationRequest{Contract: contract, Name: name, Data: data, ENSIP15: ensip15}, ""},
		{"gateways empty", &ResolveWithGatewaysAndNormalizationRequest{Contract: contract, Name: name, Data: data, Gateways: []string{}, ENSIP15: ensip15}, ""},
		{"ensip15 missing", &ResolveWithGatewaysAndNormalizationRequest{Contract: contract, Name: name, Data: data, Gateways: gateways}, "invalid request: ensip15 is nil"},
		{"everything missing", &ResolveWithGatewaysAndNormalizationRequest{}, "invalid request: contract is nil"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.wantErr)
		})
	}
}

func TestReverseRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe")
	lookup := contract.Bytes()
	coinType := big.NewInt(60)

	require.Equal(t, &ReverseRequest{Contract: contract, LookupAddress: lookup, CoinType: coinType}, NewReverseRequest(contract, lookup, coinType))

	tests := []struct {
		name    string
		req     *ReverseRequest
		wantErr string
	}{
		{"valid", &ReverseRequest{Contract: contract, LookupAddress: lookup, CoinType: coinType}, ""},
		{"nil request", nil, "invalid request: request is nil"},
		{"contract missing", &ReverseRequest{LookupAddress: lookup, CoinType: coinType}, "invalid request: contract is nil"},
		{"lookupAddress missing", &ReverseRequest{Contract: contract, CoinType: coinType}, "invalid request: lookupAddress is empty"},
		{"lookupAddress empty", &ReverseRequest{Contract: contract, LookupAddress: []byte{}, CoinType: coinType}, "invalid request: lookupAddress is empty"},
		{"coinType missing", &ReverseRequest{Contract: contract, LookupAddress: lookup}, "invalid request: coinType is nil"},
		{"everything missing", &ReverseRequest{}, "invalid request: contract is nil"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.wantErr)
		})
	}
}

func TestReverseWithGatewaysRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe")
	gateways := []string{LocalBatchGatewayURL}
	lookup := contract.Bytes()
	coinType := big.NewInt(60)

	require.Equal(t, &ReverseWithGatewaysRequest{Contract: contract, LookupAddress: lookup, CoinType: coinType, Gateways: gateways}, NewReverseWithGatewaysRequest(contract, lookup, coinType, gateways))

	tests := []struct {
		name    string
		req     *ReverseWithGatewaysRequest
		wantErr string
	}{
		{"valid", &ReverseWithGatewaysRequest{Contract: contract, LookupAddress: lookup, CoinType: coinType, Gateways: gateways}, ""},
		{"nil request", nil, "invalid request: request is nil"},
		{"contract missing", &ReverseWithGatewaysRequest{LookupAddress: lookup, CoinType: coinType, Gateways: gateways}, "invalid request: contract is nil"},
		{"lookupAddress missing", &ReverseWithGatewaysRequest{Contract: contract, CoinType: coinType, Gateways: gateways}, "invalid request: lookupAddress is empty"},
		{"lookupAddress empty", &ReverseWithGatewaysRequest{Contract: contract, LookupAddress: []byte{}, CoinType: coinType, Gateways: gateways}, "invalid request: lookupAddress is empty"},
		{"coinType missing", &ReverseWithGatewaysRequest{Contract: contract, LookupAddress: lookup, Gateways: gateways}, "invalid request: coinType is nil"},
		{"gateways missing", &ReverseWithGatewaysRequest{Contract: contract, LookupAddress: lookup, CoinType: coinType}, ""},
		{"gateways empty", &ReverseWithGatewaysRequest{Contract: contract, LookupAddress: lookup, CoinType: coinType, Gateways: []string{}}, ""},
		{"everything missing", &ReverseWithGatewaysRequest{}, "invalid request: contract is nil"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.wantErr)
		})
	}
}

func TestReverseWithNormalizationRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe")
	ensip15 := types.MustNewAddressFromHex("0x00000000000000000000000000000000000E1515")
	lookup := contract.Bytes()
	coinType := big.NewInt(60)

	require.Equal(t, &ReverseWithNormalizationRequest{Contract: contract, LookupAddress: lookup, CoinType: coinType, ENSIP15: ensip15}, NewReverseWithNormalizationRequest(contract, lookup, coinType, ensip15))

	tests := []struct {
		name    string
		req     *ReverseWithNormalizationRequest
		wantErr string
	}{
		{"valid", &ReverseWithNormalizationRequest{Contract: contract, LookupAddress: lookup, CoinType: coinType, ENSIP15: ensip15}, ""},
		{"nil request", nil, "invalid request: request is nil"},
		{"contract missing", &ReverseWithNormalizationRequest{LookupAddress: lookup, CoinType: coinType, ENSIP15: ensip15}, "invalid request: contract is nil"},
		{"lookupAddress missing", &ReverseWithNormalizationRequest{Contract: contract, CoinType: coinType, ENSIP15: ensip15}, "invalid request: lookupAddress is empty"},
		{"lookupAddress empty", &ReverseWithNormalizationRequest{Contract: contract, LookupAddress: []byte{}, CoinType: coinType, ENSIP15: ensip15}, "invalid request: lookupAddress is empty"},
		{"coinType missing", &ReverseWithNormalizationRequest{Contract: contract, LookupAddress: lookup, ENSIP15: ensip15}, "invalid request: coinType is nil"},
		{"ensip15 missing", &ReverseWithNormalizationRequest{Contract: contract, LookupAddress: lookup, CoinType: coinType}, "invalid request: ensip15 is nil"},
		{"everything missing", &ReverseWithNormalizationRequest{}, "invalid request: contract is nil"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.wantErr)
		})
	}
}

func TestReverseWithGatewaysAndNormalizationRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe")
	ensip15 := types.MustNewAddressFromHex("0x00000000000000000000000000000000000E1515")
	gateways := []string{LocalBatchGatewayURL}
	lookup := contract.Bytes()
	coinType := big.NewInt(60)

	require.Equal(t, &ReverseWithGatewaysAndNormalizationRequest{Contract: contract, LookupAddress: lookup, CoinType: coinType, Gateways: gateways, ENSIP15: ensip15}, NewReverseWithGatewaysAndNormalizationRequest(contract, lookup, coinType, gateways, ensip15))

	tests := []struct {
		name    string
		req     *ReverseWithGatewaysAndNormalizationRequest
		wantErr string
	}{
		{"valid", &ReverseWithGatewaysAndNormalizationRequest{Contract: contract, LookupAddress: lookup, CoinType: coinType, Gateways: gateways, ENSIP15: ensip15}, ""},
		{"nil request", nil, "invalid request: request is nil"},
		{"contract missing", &ReverseWithGatewaysAndNormalizationRequest{LookupAddress: lookup, CoinType: coinType, Gateways: gateways, ENSIP15: ensip15}, "invalid request: contract is nil"},
		{"lookupAddress missing", &ReverseWithGatewaysAndNormalizationRequest{Contract: contract, CoinType: coinType, Gateways: gateways, ENSIP15: ensip15}, "invalid request: lookupAddress is empty"},
		{"lookupAddress empty", &ReverseWithGatewaysAndNormalizationRequest{Contract: contract, LookupAddress: []byte{}, CoinType: coinType, Gateways: gateways, ENSIP15: ensip15}, "invalid request: lookupAddress is empty"},
		{"coinType missing", &ReverseWithGatewaysAndNormalizationRequest{Contract: contract, LookupAddress: lookup, Gateways: gateways, ENSIP15: ensip15}, "invalid request: coinType is nil"},
		{"gateways missing", &ReverseWithGatewaysAndNormalizationRequest{Contract: contract, LookupAddress: lookup, CoinType: coinType, ENSIP15: ensip15}, ""},
		{"gateways empty", &ReverseWithGatewaysAndNormalizationRequest{Contract: contract, LookupAddress: lookup, CoinType: coinType, Gateways: []string{}, ENSIP15: ensip15}, ""},
		{"ensip15 missing", &ReverseWithGatewaysAndNormalizationRequest{Contract: contract, LookupAddress: lookup, CoinType: coinType, Gateways: gateways}, "invalid request: ensip15 is nil"},
		{"everything missing", &ReverseWithGatewaysAndNormalizationRequest{}, "invalid request: contract is nil"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.wantErr)
		})
	}
}

func TestNormalizeRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe")
	ensip15 := types.MustNewAddressFromHex("0x00000000000000000000000000000000000E1515")
	name := []byte{0x03, 0x65, 0x74, 0x68, 0x00}

	require.Equal(t, &NormalizeRequest{Contract: contract, Name: name, ENSIP15: ensip15}, NewNormalizeRequest(contract, name, ensip15))

	tests := []struct {
		name    string
		req     *NormalizeRequest
		wantErr string
	}{
		{"valid", &NormalizeRequest{Contract: contract, Name: name, ENSIP15: ensip15}, ""},
		{"nil request", nil, "invalid request: request is nil"},
		{"contract missing", &NormalizeRequest{Name: name, ENSIP15: ensip15}, "invalid request: contract is nil"},
		{"name missing", &NormalizeRequest{Contract: contract, ENSIP15: ensip15}, "invalid request: name is empty"},
		{"name empty", &NormalizeRequest{Contract: contract, Name: []byte{}, ENSIP15: ensip15}, "invalid request: name is empty"},
		{"ensip15 missing", &NormalizeRequest{Contract: contract, Name: name}, "invalid request: ensip15 is nil"},
		{"everything missing", &NormalizeRequest{}, "invalid request: contract is nil"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.wantErr)
		})
	}
}

func TestIsContractNamerRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe")
	namer := types.MustNewAddressFromHex("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045")

	require.Equal(t, &IsContractNamerRequest{Contract: contract, Namer: namer}, NewIsContractNamerRequest(contract, namer))

	tests := []struct {
		name    string
		req     *IsContractNamerRequest
		wantErr string
	}{
		{"valid", &IsContractNamerRequest{Contract: contract, Namer: namer}, ""},
		{"nil request", nil, "invalid request: request is nil"},
		{"contract missing", &IsContractNamerRequest{Namer: namer}, "invalid request: contract is nil"},
		{"namer missing", &IsContractNamerRequest{Contract: contract}, "invalid request: namer is nil"},
		{"everything missing", &IsContractNamerRequest{}, "invalid request: contract is nil"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.wantErr)
		})
	}
}

func TestResultConstructors(t *testing.T) {
	resolver := types.MustNewAddressFromHex("0x394D8EB4a4fDF599384DeAb25F31d111d755c398")
	node := types.MustNewHashFromHex("0xee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835")
	name := []byte{0x03, 0x65, 0x74, 0x68, 0x00}

	require.Equal(t, &FindResolverResult{Resolver: resolver, Node: node, ResolverOffset: big.NewInt(4)}, NewFindResolverResult(resolver, node, big.NewInt(4)))
	require.Equal(t, &ResolverInfo{Name: name, Offset: big.NewInt(0), Node: node, Resolver: resolver, Extended: true}, NewResolverInfo(name, big.NewInt(0), node, resolver, true))
	require.Equal(t, &ResolveResult{Result: []byte{0x01}, Resolver: resolver, Lookups: 2}, NewResolveResult([]byte{0x01}, resolver, 2))
	require.Equal(t, &ReverseResult{Primary: "vitalik.eth", Resolver: resolver, ReverseResolver: resolver, Lookups: 1}, NewReverseResult("vitalik.eth", resolver, resolver, 1))
	require.Equal(t, &NormalizeResult{WasNormalized: true, NormalizedName: name}, NewNormalizeResult(true, name))
	require.Equal(t, &BatchRequest{Sender: resolver, URLs: []string{LocalBatchGatewayURL}, Data: name}, NewBatchRequest(resolver, []string{LocalBatchGatewayURL}, name))
}

func TestTypedErrors(t *testing.T) {
	resolver := types.MustNewAddressFromHex("0x394D8EB4a4fDF599384DeAb25F31d111d755c398")
	tests := []struct {
		name     string
		err      error
		sentinel error
		text     string
	}{
		{"unsupported profile", NewUnsupportedResolverProfileError([4]byte{0x3b, 0x3b, 0x57, 0xde}), ErrUnsupportedResolverProfile, "unsupported resolver profile: 0x3b3b57de"},
		{"resolver revert", NewResolverRevertError([]byte{0xde, 0xad}), ErrResolverError, "resolver reverted: 0xdead"},
		{"resolver revert without data", NewResolverRevertError(nil), ErrResolverError, "resolver reverted: 0x"},
		{"reverse mismatch", NewReverseAddressMismatchError("vitalik.eth", []byte{0x01, 0x02}), ErrReverseAddressMismatch, `reverse address mismatch: "vitalik.eth" resolves to 0x0102`},
		{"http error", NewHTTPError(503, "busy"), ErrHTTPError, "gateway http error: 503 busy"},
		{"resolution error", NewResolutionError(resolver, []byte{0xde, 0xad}), ErrResolutionError, "registry reverted: 0x394D8EB4a4fDF599384DeAb25F31d111d755c398: 0xdead"},
		{"normalization changed", NewNormalizationChangedNameError([]byte{0x00}, []byte{0x01}, resolver), ErrNormalizationChangedName, "normalization changed name: resolved 0x00 via 0x394D8EB4a4fDF599384DeAb25F31d111d755c398"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.EqualError(t, tc.err, tc.text)
			require.ErrorIs(t, tc.err, tc.sentinel)
			require.NotErrorIs(t, tc.err, ErrUnknown)
		})
	}
}

func TestRequestsRejectOutOfRangeValues(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe")
	ensip15 := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	addr := ensip15.Bytes()
	gws := []string{"x-batch-gateway:true"}
	top := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	over := new(big.Int).Lsh(big.NewInt(1), 256)

	for _, v := range []*big.Int{big.NewInt(-1), over} {
		for _, r := range []interface{ Validate() error }{
			NewReverseRequest(contract, addr, v),
			NewReverseWithGatewaysRequest(contract, addr, v, gws),
			NewReverseWithNormalizationRequest(contract, addr, v, ensip15),
			NewReverseWithGatewaysAndNormalizationRequest(contract, addr, v, gws, ensip15),
		} {
			err := r.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest, "%T %s", r, v)
			require.EqualError(t, err, "invalid request: coinType is out of uint256 range", "%T %s", r, v)
		}
	}
	for _, r := range []interface{ Validate() error }{
		NewReverseRequest(contract, addr, top),
		NewReverseWithGatewaysRequest(contract, addr, top, gws),
		NewReverseWithNormalizationRequest(contract, addr, top, ensip15),
		NewReverseWithGatewaysAndNormalizationRequest(contract, addr, top, gws, ensip15),
	} {
		require.NoError(t, r.Validate(), "%T", r)
	}
}
