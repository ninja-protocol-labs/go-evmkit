package erc4361

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestVerifyAcceptsEOASignatureWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	issuedAt := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	m := NewMessage("app.example", core.PubkeyToAddress(key.PublicKey()), "https://app.example", 8453, "abcdEFGH1234", issuedAt)
	nilSig, err := m.Sign(nil)
	require.ErrorIs(t, err, core.ErrSignerUnset)
	require.Nil(t, nilSig)
	sig, err := m.Sign(key)
	require.NoError(t, err)

	var client IERC4361 = New(mocks.NewClient(t))
	verified, err := client.Verify(t.Context(), nil, NewVerifyRequest(m.String(), sig.LegacyBytes(), NewCheckOptions().WithTime(issuedAt)))
	require.NoError(t, err)
	require.Equal(t, m, verified)
}

func TestERC4361EmbedsERC1271(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	wantCall, err := erc1271.EncodeIsValidSignature([32]byte{0x01}, []byte{0x02})
	require.NoError(t, err)
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, account.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(wantCall), call.Data)
		*e.Result.(*string) = "0x1626ba7e00000000000000000000000000000000000000000000000000000000"
		return nil
	}).Once()

	var client IERC4361 = New(c)
	var embedded erc1271.IERC1271 = client
	valid, err := embedded.IsValidSignature(t.Context(), nil, erc1271.NewIsValidSignatureRequest(account, [32]byte{0x01}, []byte{0x02}))
	require.NoError(t, err)
	require.True(t, valid)
}

func TestVerifyAsksTheAccountThroughERC1271(t *testing.T) {
	wallet := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	owner, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	issuedAt := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	m := NewMessage("app.example", wallet, "https://app.example", 8453, "abcdEFGH1234", issuedAt)
	sig, err := m.Sign(owner)
	require.NoError(t, err)
	digest, err := m.Hash()
	require.NoError(t, err)
	wantCall, err := erc1271.EncodeIsValidSignature([32]byte(digest.Bytes()), sig.LegacyBytes())
	require.NoError(t, err)

	for _, tc := range []struct {
		name   string
		result string
		want   error
	}{
		{"valid", "0x1626ba7e00000000000000000000000000000000000000000000000000000000", nil},
		{"rejected", "0x0000000000000000000000000000000000000000000000000000000000000000", ErrInvalidSignature},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHChainID, e.Method)
				*e.Result.(*string) = "0x2105"
				return nil
			}).Once()
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params := e.Params.([]any)
				call := params[0].(*rpc.CallArgs)
				require.Equal(t, wallet.String(), call.To)
				require.Equal(t, encoding.Hex.EncodePrefixed(wantCall), call.Data)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = tc.result
				return nil
			}).Once()

			verified, err := NewERC4361Reader(c).Verify(t.Context(), bind.NewCallOptions().WithBlock("0x1b4"), NewVerifyRequest(m.String(), sig.LegacyBytes(), NewCheckOptions().WithTime(issuedAt)))
			if tc.want == nil {
				require.NoError(t, err)
				require.True(t, verified.Address.Equal(wallet))
				return
			}
			require.ErrorIs(t, err, tc.want)
			require.Nil(t, verified)
		})
	}
}

func TestVerifyRejectsAContractAccountOnAnotherChain(t *testing.T) {
	owner, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	issuedAt := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	m := NewMessage("app.example", types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), "https://app.example", 1, "abcdEFGH1234", issuedAt)
	sig, err := m.Sign(owner)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x2105"
		return nil
	}).Once()

	verified, err := NewERC4361Reader(c).Verify(t.Context(), nil, NewVerifyRequest(m.String(), sig.LegacyBytes(), NewCheckOptions().WithTime(issuedAt)))
	require.ErrorIs(t, err, ErrChainIDMismatch)
	require.ErrorContains(t, err, "message chain 1, client chain 8453")
	require.Nil(t, verified)
}

func TestVerifyChecksTheMessageBeforeAnyRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	issuedAt := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	m := NewMessage("app.example", types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), "https://app.example", 1, "abcdEFGH1234", issuedAt).WithExpirationTime(issuedAt.Add(time.Minute))
	sig, err := m.Sign(key)
	require.NoError(t, err)
	client := NewERC4361Reader(mocks.NewClient(t))

	_, err = client.Verify(t.Context(), nil, NewVerifyRequest(m.String(), sig.LegacyBytes(), NewCheckOptions().WithTime(issuedAt.Add(time.Hour))))
	require.ErrorIs(t, err, ErrExpired)
	_, err = client.Verify(t.Context(), nil, NewVerifyRequest(m.String(), sig.LegacyBytes(), NewCheckOptions().WithDomain("evil.example").WithTime(issuedAt)))
	require.ErrorIs(t, err, ErrDomainMismatch)
	_, err = client.Verify(t.Context(), nil, NewVerifyRequest("not a siwe message", sig.LegacyBytes(), nil))
	require.ErrorIs(t, err, ErrInvalidMessage)

	for _, req := range []*VerifyRequest{nil, NewVerifyRequest("", sig.LegacyBytes(), nil), NewVerifyRequest(m.String(), nil, nil)} {
		verified, err := client.Verify(t.Context(), nil, req)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.Nil(t, verified)
	}
}

func TestVerifyAsksTheAccountForSignaturesOfAnyLength(t *testing.T) {
	wallet := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	issuedAt := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	m := NewMessage("app.example", wallet, "https://app.example", 8453, "abcdEFGH1234", issuedAt)
	digest, err := m.Hash()
	require.NoError(t, err)
	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000036e6f700000000000000000000000000000000000000000000000000000000000"`)}
	boom := errors.New("dial tcp: connection refused")

	for _, tc := range []struct {
		name      string
		signature []byte
		answer    string
		answerErr error
		want      []error
	}{
		{"magic value", []byte{0x01, 0x02}, "0x1626ba7e00000000000000000000000000000000000000000000000000000000", nil, nil},
		{"31 bytes", make([]byte, 31), "0x1626ba7e00000000000000000000000000000000000000000000000000000000", nil, nil},
		{"32 bytes", make([]byte, 32), "0x1626ba7e00000000000000000000000000000000000000000000000000000000", nil, nil},
		{"66 bytes", make([]byte, 66), "0x1626ba7e00000000000000000000000000000000000000000000000000000000", nil, nil},
		{"other value", []byte{0x01}, "0xffffffff00000000000000000000000000000000000000000000000000000000", nil, []error{ErrInvalidSignature}},
		{"account reverts", []byte{0x01}, "", revert, []error{ErrInvalidSignature, erc1271.ErrNotImplementedERC1271, revert}},
		{"no code", []byte{0x01}, "0x", nil, []error{ErrInvalidSignature, erc1271.ErrNotImplementedERC1271}},
		{"transport failure", []byte{0x01}, "", boom, []error{boom}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantCall, err := erc1271.EncodeIsValidSignature([32]byte(digest.Bytes()), tc.signature)
			require.NoError(t, err)
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHChainID, e.Method)
				*e.Result.(*string) = "0x2105"
				return nil
			}).Once()
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params := e.Params.([]any)
				call := params[0].(*rpc.CallArgs)
				require.Equal(t, wallet.String(), call.To)
				require.Equal(t, encoding.Hex.EncodePrefixed(wantCall), call.Data)
				require.Equal(t, "0x1b4", params[1])
				if tc.answerErr != nil {
					return tc.answerErr
				}
				*e.Result.(*string) = tc.answer
				return nil
			}).Once()

			verified, err := NewERC4361Reader(c).Verify(t.Context(), bind.NewCallOptions().WithBlock("0x1b4"), NewVerifyRequest(m.String(), tc.signature, NewCheckOptions().WithTime(issuedAt)))
			if tc.want == nil {
				require.NoError(t, err)
				require.True(t, verified.Address.Equal(wallet))
				return
			}
			for _, want := range tc.want {
				require.ErrorIs(t, err, want)
			}
			if !errors.Is(err, ErrInvalidSignature) {
				require.EqualError(t, err, "erc4361: verify: erc1271: isValidSignature: dial tcp: connection refused")
			}
			require.Nil(t, verified)
		})
	}
}

func TestVerifyPassesTransportAndValidatorErrorsThrough(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	issuedAt := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	m := NewMessage("app.example", types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), "https://app.example", 8453, "abcdEFGH1234", issuedAt)
	sig, err := m.Sign(key)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(errors.New("rpc: send http request: connection refused")).Once()
	_, err = NewERC4361Reader(c).Verify(t.Context(), nil, NewVerifyRequest(m.String(), sig.LegacyBytes(), NewCheckOptions().WithTime(issuedAt)))
	require.ErrorContains(t, err, "connection refused")
	require.NotErrorIs(t, err, ErrInvalidSignature)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x2105"
		return nil
	}).Once()
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}).Once()
	_, err = NewERC4361Reader(c).Verify(t.Context(), nil, NewVerifyRequest(m.String(), sig.LegacyBytes(), NewCheckOptions().WithTime(issuedAt)))
	require.ErrorIs(t, err, ErrInvalidSignature)
	require.ErrorIs(t, err, erc1271.ErrNotImplementedERC1271)
	require.ErrorContains(t, err, "erc4361: verify: invalid signature: erc1271: isValidSignature: account does not implement ERC-1271: ")
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)

	for _, node := range []*rpc.ResponseError{
		{Code: -32603, Message: "internal error"},
		{Code: -32005, Message: "limit exceeded"},
	} {
		c = mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			*e.Result.(*string) = "0x2105"
			return nil
		}).Once()
		c.EXPECT().Call(mock.Anything, mock.Anything).Return(node).Once()
		_, err = NewERC4361Reader(c).Verify(t.Context(), nil, NewVerifyRequest(m.String(), sig.LegacyBytes(), NewCheckOptions().WithTime(issuedAt)))
		require.NotErrorIs(t, err, ErrInvalidSignature, node.Message)
		require.NotErrorIs(t, err, erc1271.ErrNotImplementedERC1271, node.Message)
		require.ErrorAs(t, err, &rpcErr, node.Message)
		require.Equal(t, node.Code, rpcErr.Code)
		require.EqualError(t, err, "erc4361: verify: erc1271: isValidSignature: "+node.Error())
	}
}

func TestVerifyRequestConstructorAndValidate(t *testing.T) {
	check := NewCheckOptions().WithNonce("abcdEFGH1234")
	require.Equal(t, &VerifyRequest{Message: "m", Signature: []byte{0x01}, Check: check}, NewVerifyRequest("m", []byte{0x01}, check))
	require.NoError(t, NewVerifyRequest("m", []byte{0x01}, nil).Validate())
	require.EqualError(t, (*VerifyRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, NewVerifyRequest("", []byte{0x01}, nil).Validate(), "invalid request: message is empty")
	require.EqualError(t, NewVerifyRequest("m", []byte{}, nil).Validate(), "invalid request: signature is empty")
}

func TestVerifyRejectsAHighSSignatureByTheMessageKeyWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	issuedAt := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	m := NewMessage("app.example", core.PubkeyToAddress(key.PublicKey()), "https://app.example", 1, "abcdEFGH1234", issuedAt)
	sig, err := m.Sign(key)
	require.NoError(t, err)
	n, ok := new(big.Int).SetString("fffffffffffffffffffffffffffffffebaaedce6af48a03bbfd25e8cd0364141", 16)
	require.True(t, ok)
	highS := sig.LegacyBytes()
	new(big.Int).Sub(n, sig.S()).FillBytes(highS[32:64])
	highS[64] = 55 - highS[64]

	verified, err := NewERC4361Reader(mocks.NewClient(t)).Verify(t.Context(), nil, NewVerifyRequest(m.String(), highS, NewCheckOptions().WithTime(issuedAt)))
	require.ErrorIs(t, err, ErrInvalidSignature)
	require.ErrorContains(t, err, "high-s")
	require.Nil(t, verified)
}

func TestVerifySendsAHighSSignatureByAnotherKeyToTheAccount(t *testing.T) {
	owner, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	issuedAt := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	m := NewMessage("app.example", types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), "https://app.example", 8453, "abcdEFGH1234", issuedAt)
	sig, err := m.Sign(owner)
	require.NoError(t, err)
	n, ok := new(big.Int).SetString("fffffffffffffffffffffffffffffffebaaedce6af48a03bbfd25e8cd0364141", 16)
	require.True(t, ok)
	highS := sig.LegacyBytes()
	new(big.Int).Sub(n, sig.S()).FillBytes(highS[32:64])
	highS[64] = 55 - highS[64]

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x2105"
		return nil
	}).Once()
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x1626ba7e00000000000000000000000000000000000000000000000000000000"
		return nil
	}).Once()

	verified, err := NewERC4361Reader(c).Verify(t.Context(), nil, NewVerifyRequest(m.String(), highS, NewCheckOptions().WithTime(issuedAt)))
	require.NoError(t, err, "the account decides its own signature policy")
	require.Equal(t, m, verified)
}
