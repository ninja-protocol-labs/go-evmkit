package erc5267

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

func TestNewEIP712DomainRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	require.Equal(t, &EIP712DomainRequest{Contract: contract}, NewEIP712DomainRequest(contract))
}

func TestEIP712DomainRequestValidate(t *testing.T) {
	for _, tc := range []struct {
		name string
		req  *EIP712DomainRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"nil contract", NewEIP712DomainRequest(nil), "invalid request: contract is nil"},
		{"zero address", NewEIP712DomainRequest(types.ZeroAddress()), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestNewEIP712Domain(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	salt := types.NewHashFromBytes(make([]byte, 32))
	extensions := []*big.Int{big.NewInt(1)}

	require.Equal(t, &EIP712Domain{
		Fields:            0x1f,
		Name:              "n",
		Version:           "1",
		ChainID:           big.NewInt(5),
		VerifyingContract: contract,
		Salt:              salt,
		Extensions:        extensions,
	}, NewEIP712Domain(0x1f, "n", "1", big.NewInt(5), contract, salt, extensions))
}

func TestDomainKeepsOnlyMarkedFields(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	salt := types.NewHashFromBytes(append(make([]byte, 31), 0x07))
	chainID := big.NewInt(84532)

	for _, tc := range []struct {
		name   string
		fields byte
		want   *eip712.Domain
	}{
		{"OpenZeppelin 0x0f", 0x0f, eip712.NewDomain("Token", "1", chainID, contract, nil)},
		{"all five 0x1f", 0x1f, eip712.NewDomain("Token", "1", chainID, contract, salt)},
		{"chainId only", FieldChainID, eip712.NewDomain("", "", chainID, nil, nil)},
		{"name and salt", FieldName | FieldSalt, eip712.NewDomain("Token", "", nil, nil, salt)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NewEIP712Domain(tc.fields, "Token", "1", chainID, contract, salt, nil).Domain()
			require.NoError(t, err)
			require.Equal(t, tc.want.Name, got.Name)
			require.Equal(t, tc.want.Version, got.Version)
			require.Equal(t, tc.want.ChainID.String(), got.ChainID.String())
			require.True(t, tc.want.VerifyingContract.Equal(got.VerifyingContract))
			require.True(t, tc.want.Salt.Equal(got.Salt))

			gotSeparator, err := eip712.DomainSeparator(got)
			require.NoError(t, err)
			wantSeparator, err := eip712.DomainSeparator(tc.want)
			require.NoError(t, err)
			require.True(t, gotSeparator.Equal(wantSeparator))
		})
	}
}

func TestDomainRejectsUnsupported(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	salt := types.NewHashFromBytes(make([]byte, 32))

	for _, tc := range []struct {
		name   string
		domain *EIP712Domain
		want   string
	}{
		{"extensions", NewEIP712Domain(0x0f, "Token", "1", big.NewInt(1), contract, salt, []*big.Int{big.NewInt(1)}), "erc5267: domain: unsupported EIP-712 domain: extensions [1]"},
		{"unknown bit", NewEIP712Domain(0x2f, "Token", "1", big.NewInt(1), contract, salt, nil), "erc5267: domain: unsupported EIP-712 domain: fields 0x2f has unknown bits"},
		{"no fields", NewEIP712Domain(0x00, "Token", "1", big.NewInt(1), contract, salt, nil), "erc5267: domain: unsupported EIP-712 domain: no fields"},
		{"empty name", NewEIP712Domain(0x0f, "", "1", big.NewInt(1), contract, salt, nil), "erc5267: domain: unsupported EIP-712 domain: name is empty"},
		{"empty version", NewEIP712Domain(0x0f, "Token", "", big.NewInt(1), contract, salt, nil), "erc5267: domain: unsupported EIP-712 domain: version is empty"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.domain.Domain()
			require.ErrorIs(t, err, ErrUnsupportedDomain)
			require.EqualError(t, err, tc.want)
			require.Nil(t, got)
		})
	}
}

func TestDomainIgnoresEmptyValuesOfClearedFields(t *testing.T) {
	got, err := NewEIP712Domain(FieldChainID|FieldVerifyingContract, "", "", big.NewInt(1), types.ZeroAddress(), nil, nil).Domain()
	require.NoError(t, err)
	require.Empty(t, got.Name)
	require.Empty(t, got.Version)
	require.Zero(t, got.ChainID.Cmp(big.NewInt(1)))
	require.True(t, got.VerifyingContract.Equal(types.ZeroAddress()))
	require.Nil(t, got.Salt)
}

func TestDomainRejectsNil(t *testing.T) {
	var d *EIP712Domain
	got, err := d.Domain()
	require.EqualError(t, err, "erc5267: domain: eip712Domain is nil")
	require.Nil(t, got)
}
