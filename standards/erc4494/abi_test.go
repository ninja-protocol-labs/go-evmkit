package erc4494

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip2098"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectorsAndInterfaceID(t *testing.T) {
	permitSel := permitFn.Selector()
	noncesSel := noncesFn.Selector()
	domainSel := domainSeparatorFn.Selector()
	reasonSel := errReason.Selector()
	require.Equal(t, "0x745a41bc", encoding.Hex.EncodePrefixed(permitSel[:]))
	require.Equal(t, "0x141a468c", encoding.Hex.EncodePrefixed(noncesSel[:]))
	require.Equal(t, "0x3644e515", encoding.Hex.EncodePrefixed(domainSel[:]))
	require.Equal(t, "0x08c379a0", encoding.Hex.EncodePrefixed(reasonSel[:]))

	xor := erc165.NewInterfaceID(permitSel, noncesSel, domainSel)
	require.Equal(t, InterfaceID, xor)
	require.Equal(t, "0x5604e225", InterfaceID.String())
	require.Equal(t, "0x49ecf333e5b8c95c40fdafc95c1ad136e8914a8fb55e9dc8bb01eaa83a2df9ad", PermitTypehash().String())
}

func TestPermitGoldens(t *testing.T) {
	keyHash := core.Keccak256([]byte("go-evmkit erc4494 golden signer"))
	key, err := types.NewPrivateKeyFromHex(keyHash.String())
	require.NoError(t, err)
	require.Equal(t, "0xF29B855431c01A0ffc4A79d51206934ffB97813a", core.PubkeyToAddress(key.PublicKey()).String())
	spender := types.MustNewAddressFromHex("0x7777777777777777777777777777777777777777")
	domain := eip712.NewDomain("evmkit test ERC4494", DefaultVersion, big.NewInt(11155111), types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555"), nil)
	permit := NewPermit(spender, big.NewInt(42), big.NewInt(3), big.NewInt(1767225600))

	separator, err := eip712.DomainSeparator(domain)
	require.NoError(t, err)
	require.Equal(t, "0xbac18d7bd9d4ca7792453f50d2f61665d1679e3a0ca311eb17ed233cf50f83e9", separator.String())
	digest, err := permit.Hash(domain)
	require.NoError(t, err)
	require.Equal(t, "0x35e5d6c1273443601cac4cc9bb34aeb98a8c912234d7456a24648d7a490d0e4b", digest.String())
	nilSig, err := permit.Sign(domain, nil)
	require.ErrorIs(t, err, core.ErrSignerUnset)
	require.Nil(t, nilSig)
	sig, err := permit.Sign(domain, key)
	require.NoError(t, err)
	require.Equal(t, "0xaed44e07f5b455cd530f1df4a49d10f1fc21a8ed87b0909af4476d22d5ad06053e48db6ac519a2cb7595d509d8b8d46f72a9e20c4db37fa910ce157cd0015d761c", encoding.Hex.EncodePrefixed(sig.LegacyBytes()))

	calldata, err := EncodePermit(spender, big.NewInt(42), big.NewInt(1767225600), sig.LegacyBytes())
	require.NoError(t, err)
	require.Equal(t, "0x745a41bc0000000000000000000000007777777777777777777777777777777777777777000000000000000000000000000000000000000000000000000000000000002a000000000000000000000000000000000000000000000000000000006955b90000000000000000000000000000000000000000000000000000000000000000800000000000000000000000000000000000000000000000000000000000000041aed44e07f5b455cd530f1df4a49d10f1fc21a8ed87b0909af4476d22d5ad06053e48db6ac519a2cb7595d509d8b8d46f72a9e20c4db37fa910ce157cd0015d761c00000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(calldata))

	compact := sig.CompactBytes()
	want, err := eip2098.Compact(sig)
	require.NoError(t, err)
	require.Equal(t, want, compact)
	calldata, err = EncodePermit(spender, big.NewInt(42), big.NewInt(1767225600), compact)
	require.NoError(t, err)
	vals, err := permitFn.DecodeCall(calldata)
	require.NoError(t, err)
	require.Len(t, vals[3], 64)
	require.Equal(t, compact, vals[3])

	calldata, err = EncodeNonces(big.NewInt(42))
	require.NoError(t, err)
	require.Equal(t, "0x141a468c000000000000000000000000000000000000000000000000000000000000002a", encoding.Hex.EncodePrefixed(calldata))
	require.Equal(t, "0x3644e515", encoding.Hex.EncodePrefixed(EncodeDomainSeparator()))
}

func TestEncodeRejectsInvalidInput(t *testing.T) {
	spender := types.MustNewAddressFromHex("0x7777777777777777777777777777777777777777")

	_, err := EncodePermit(spender, big.NewInt(1), big.NewInt(1), nil)
	require.EqualError(t, err, "erc4494: encodePermit: signature is empty")
	_, err = EncodePermit(nil, big.NewInt(1), big.NewInt(1), []byte{1})
	require.ErrorContains(t, err, "erc4494: encodePermit: ")
	_, err = EncodePermit(spender, big.NewInt(-1), big.NewInt(1), []byte{1})
	require.ErrorContains(t, err, "erc4494: encodePermit: ")
	_, err = EncodeNonces(nil)
	require.ErrorContains(t, err, "erc4494: encodeNonces: ")
}

func TestDecodeReturns(t *testing.T) {
	nonceWord, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000007")
	require.NoError(t, err)
	separatorWord, err := encoding.Hex.Decode("0xbac18d7bd9d4ca7792453f50d2f61665d1679e3a0ca311eb17ed233cf50f83e9")
	require.NoError(t, err)

	nonce, err := DecodeNonces(nonceWord)
	require.NoError(t, err)
	require.Equal(t, int64(7), nonce.Int64())
	_, err = DecodeNonces(nonceWord[:31])
	require.ErrorContains(t, err, "erc4494: decodeNonces: ")

	separator, err := DecodeDomainSeparator(separatorWord)
	require.NoError(t, err)
	require.Equal(t, "0xbac18d7bd9d4ca7792453f50d2f61665d1679e3a0ca311eb17ed233cf50f83e9", separator.String())
	_, err = DecodeDomainSeparator(nil)
	require.ErrorContains(t, err, "erc4494: decodeDomainSeparator: ")
}

func TestDecodeError(t *testing.T) {
	tests := []struct {
		name string
		data string
		want error
		msg  string
	}{
		{"expired", "0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000019215045524d49545f444541444c494e455f455850495245442100000000000000", ErrExpiredPermit, `expired permit: "!PERMIT_DEADLINE_EXPIRED!"`},
		{"invalid signature", "0x08c379a00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000001a21494e56414c49445f5045524d49545f5349474e415455524521000000000000", ErrInvalidPermitSignature, `invalid permit signature: "!INVALID_PERMIT_SIGNATURE!"`},
		{"unknown token", "0x08c379a00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000f21554e4b4e4f574e5f544f4b454e210000000000000000000000000000000000", erc721.ErrNonexistentToken, `nonexistent token: "!UNKNOWN_TOKEN!"`},
		{"operator query", "0x08c379a00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000002c4552433732313a206f70657261746f7220717565727920666f72206e6f6e6578697374656e7420746f6b656e0000000000000000000000000000000000000000", erc721.ErrNonexistentToken, `nonexistent token: "ERC721: operator query for nonexistent token"`},
		{"other reason", "0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000314552433732313a207472616e736665722063616c6c6572206973206e6f74206f776e6572206e6f7220617070726f766564000000000000000000000000000000", ErrUnknown, `unknown revert: "ERC721: transfer caller is not owner nor approved"`},
		{"truncated reason", "0x08c379a00000", ErrUnknown, "unknown revert: 0x08c379a00000"},
		{"custom error", "0x7e273289000000000000000000000000000000000000000000000000000000000000002a", ErrUnknown, "unknown revert: 0x7e273289000000000000000000000000000000000000000000000000000000000000002a"},
		{"short", "0x08c3", ErrUnknown, "unknown revert: 0x08c3"},
		{"empty", "0x", ErrUnknown, "unknown revert: 0x"},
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
}

func TestMapRevertError(t *testing.T) {
	require.NoError(t, MapRevertError(nil))
	var nilRPC *rpc.ResponseError
	require.NoError(t, MapRevertError(nilRPC))

	plain := errors.New("dial tcp: connection refused")
	require.Equal(t, plain, MapRevertError(plain))
	for _, data := range []string{``, `"0x"`, `"0xzz"`, `"0x08c3"`, `{"x":1}`} {
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(data)}
		require.Equal(t, rpcErr, MapRevertError(rpcErr), data)
	}

	var rpcErr *rpc.ResponseError
	for _, tc := range []struct {
		data string
		want error
	}{
		{`"0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000019215045524d49545f444541444c494e455f455850495245442100000000000000"`, ErrExpiredPermit},
		{`"0x08c379a00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000001a21494e56414c49445f5045524d49545f5349474e415455524521000000000000"`, ErrInvalidPermitSignature},
		{`"0x7e273289000000000000000000000000000000000000000000000000000000000000002a"`, erc721.ErrNonexistentToken},
		{`"0x12345678"`, erc721.ErrUnknown},
	} {
		mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(tc.data)}))
		require.ErrorIs(t, mapped, tc.want, tc.data)
		require.ErrorAs(t, mapped, &rpcErr, tc.data)
		require.ErrorContains(t, mapped, "rpc: eth_call: ", tc.data)
	}
}

func TestConstantsReturnCopies(t *testing.T) {
	permitTypehashCopy := PermitTypehash()
	*permitTypehashCopy = types.Hash{}
	require.NotEqual(t, permitTypehashCopy.String(), PermitTypehash().String())
}
