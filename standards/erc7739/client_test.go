package erc7739

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSupportsERC7739(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	for _, tc := range []struct {
		name   string
		result string
		want   bool
	}{
		{"current magic", "0x7739000100000000000000000000000000000000000000000000000000000000", true},
		{"rejects as plain 1271", "0xffffffff00000000000000000000000000000000000000000000000000000000", false},
		{"later revision", "0x7739000200000000000000000000000000000000000000000000000000000000", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params := e.Params.([]any)
				call := params[0].(*rpc.CallArgs)
				require.Equal(t, account.String(), call.To)
				require.Equal(t, "0x1626ba7e"+
					"7739773977397739773977397739773977397739773977397739773977397739"+
					"0000000000000000000000000000000000000000000000000000000000000040"+
					"0000000000000000000000000000000000000000000000000000000000000000", call.Data)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = tc.result
				return nil
			}).Once()

			supported, err := NewERC7739Reader(c).SupportsERC7739(t.Context(), bind.NewCallOptions().WithBlock("0x1b4"), NewSupportsERC7739Request(account))
			require.NoError(t, err)
			require.Equal(t, tc.want, supported)
		})
	}
}

func TestSupportsERC7739NotAnAccount(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x"
		return nil
	}).Once()
	supported, err := NewERC7739Reader(c).SupportsERC7739(t.Context(), nil, NewSupportsERC7739Request(account))
	require.ErrorIs(t, err, erc1271.ErrNotImplementedERC1271, "an EOA returns no data")
	require.ErrorContains(t, err, "erc7739: supportsERC7739: ")
	require.False(t, supported)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xfce698f70000000000000000000000000000000000000000000000000000000000000000"`)}).Once()
	supported, err = NewERC7739Reader(c).SupportsERC7739(t.Context(), nil, NewSupportsERC7739Request(account))
	require.NoError(t, err, "a plain ERC-1271 wallet reverting on the empty signature answers no")
	require.False(t, supported)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "execution reverted"}).Once()
	supported, err = NewERC7739Reader(c).SupportsERC7739(t.Context(), nil, NewSupportsERC7739Request(account))
	require.NoError(t, err)
	require.False(t, supported)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32005, Message: "limit exceeded"}).Once()
	supported, err = NewERC7739Reader(c).SupportsERC7739(t.Context(), nil, NewSupportsERC7739Request(account))
	require.NotErrorIs(t, err, erc1271.ErrNotImplementedERC1271)
	limited, ok := errors.AsType[*rpc.ResponseError](err)
	require.True(t, ok)
	require.Equal(t, -32005, limited.Code)
	require.False(t, supported)

	supported, err = NewERC7739Reader(mocks.NewClient(t)).SupportsERC7739(t.Context(), nil, NewSupportsERC7739Request(nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.False(t, supported)
}

func TestIsValidTypedDataSignatureSendsAppHashAndEncoding(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	sig := NewTypedDataSignature([]byte{0xaa}, [32]byte{0x01}, [32]byte{0x02}, "Mail(address to)")
	encoded, err := sig.Encode()
	require.NoError(t, err)
	want, err := erc1271.EncodeIsValidSignature([32]byte(sig.AppHash().Bytes()), encoded)
	require.NoError(t, err)

	for _, tc := range []struct {
		result string
		valid  bool
	}{
		{"0x1626ba7e00000000000000000000000000000000000000000000000000000000", true},
		{"0xffffffff00000000000000000000000000000000000000000000000000000000", false},
	} {
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			call := e.Params.([]any)[0].(*rpc.CallArgs)
			require.Equal(t, account.String(), call.To)
			require.Equal(t, encoding.Hex.EncodePrefixed(want), call.Data)
			*e.Result.(*string) = tc.result
			return nil
		}).Once()

		valid, err := NewERC7739Reader(c).IsValidTypedDataSignature(t.Context(), nil, NewIsValidTypedDataSignatureRequest(account, sig))
		require.NoError(t, err)
		require.Equal(t, tc.valid, valid)
	}
}

func TestIsValidTypedDataSignatureRejectsBeforeCalling(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	e := NewERC7739Reader(mocks.NewClient(t))

	valid, err := e.IsValidTypedDataSignature(t.Context(), nil, NewIsValidTypedDataSignatureRequest(account, NewTypedDataSignature([]byte{0x01}, [32]byte{}, [32]byte{}, "mail(address to)")))
	require.ErrorIs(t, err, ErrInvalidContentsDescription)
	require.ErrorContains(t, err, "erc7739: isValidTypedDataSignature: ")
	require.False(t, valid)

	valid, err = e.IsValidTypedDataSignature(t.Context(), nil, NewIsValidTypedDataSignatureRequest(account, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.False(t, valid)
}

func TestEmbeddedERC5267IsPromoted(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, "0x84b0196e", call.Data)
		*e.Result.(*string) = "0x" +
			"0f00000000000000000000000000000000000000000000000000000000000000" +
			"00000000000000000000000000000000000000000000000000000000000000e0" +
			"0000000000000000000000000000000000000000000000000000000000000120" +
			"0000000000000000000000000000000000000000000000000000000000007a69" +
			"0000000000000000000000001111111111111111111111111111111111111111" +
			"0000000000000000000000000000000000000000000000000000000000000000" +
			"0000000000000000000000000000000000000000000000000000000000000160" +
			"0000000000000000000000000000000000000000000000000000000000000004" +
			"6163637400000000000000000000000000000000000000000000000000000000" +
			"0000000000000000000000000000000000000000000000000000000000000001" +
			"3100000000000000000000000000000000000000000000000000000000000000" +
			"0000000000000000000000000000000000000000000000000000000000000000"
		return nil
	}).Once()

	var client IERC7739 = New(c)
	domain, err := client.EIP712Domain(t.Context(), nil, erc5267.NewEIP712DomainRequest(account))
	require.NoError(t, err)
	require.Equal(t, "acct", domain.Name)
	require.Equal(t, "1", domain.Version)
	require.Equal(t, int64(31337), domain.ChainID.Int64())
	require.True(t, domain.VerifyingContract.Equal(account))
}
