package erc7511

import (
	"encoding/json/v2"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestGetCloneRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	var nilRequest *GetCloneRequest

	require.Equal(t, &GetCloneRequest{Contract: contract}, NewGetCloneRequest(contract))
	require.NoError(t, NewGetCloneRequest(contract).Validate())

	err := nilRequest.Validate()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "invalid request: request is nil")
	err = NewGetCloneRequest(nil).Validate()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "invalid request: contract is nil")
}

func TestNewClone(t *testing.T) {
	implementation := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	require.Equal(t, &Clone{Implementation: implementation}, NewClone(implementation))
}

func TestCloneUnmarshalJSON(t *testing.T) {
	var clone Clone
	upper := "0x" + strings.ToUpper("365f5f375f5f365f73bebebebebebebebebebebebebebebebebebebebe5af43d5f5f3e5f3d91602a57fd5bf3")
	require.Len(t, upper, 2+2*RuntimeLength)
	require.NoError(t, json.Unmarshal([]byte(`"`+upper+`"`), &clone))
	require.True(t, clone.Implementation.Equal(types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe")))

	require.NoError(t, json.Unmarshal([]byte(`"0x363d3d373d3d3d363d73bebebebebebebebebebebebebebebebebebebebe5af43d82803e903d91602b57fd5bf3"`), &clone))
	require.Nil(t, clone.Implementation, "an EIP-1167 clone resets a previously decoded ERC-7511 clone")

	require.NoError(t, json.Unmarshal([]byte(`"0x"`), &clone))
	require.Nil(t, clone.Implementation)

	for _, data := range []string{`null`, `""`, `"0xzz"`, `5`} {
		require.Error(t, json.Unmarshal([]byte(data), &clone), data)
	}
}
