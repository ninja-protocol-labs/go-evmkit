package erc3009

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestNewNonce(t *testing.T) {
	seen := map[string]bool{}
	for range 64 {
		nonce, err := NewNonce()
		require.NoError(t, err)
		require.Len(t, nonce.Bytes(), 32)
		require.False(t, nonce.IsZero())
		require.False(t, seen[nonce.String()])
		seen[nonce.String()] = true
	}
}

func TestConstructors(t *testing.T) {
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	to := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	contract := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	value := big.NewInt(7)
	validAfter := big.NewInt(1)
	validBefore := big.NewInt(2)
	nonce := types.MustNewHashFromHex("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sig, err := key.Sign(types.NewHashFromBytes([]byte("go-evmkit")))
	require.NoError(t, err)

	transfer := NewTransferWithAuthorization(from, to, value, validAfter, validBefore, nonce)
	require.Same(t, from, transfer.From)
	require.Same(t, to, transfer.To)
	require.Same(t, value, transfer.Value)
	require.Same(t, validAfter, transfer.ValidAfter)
	require.Same(t, validBefore, transfer.ValidBefore)
	require.Same(t, nonce, transfer.Nonce)

	receive := NewReceiveWithAuthorization(from, to, value, validAfter, validBefore, nonce)
	require.Same(t, from, receive.From)
	require.Same(t, to, receive.To)
	require.Same(t, value, receive.Value)
	require.Same(t, validAfter, receive.ValidAfter)
	require.Same(t, validBefore, receive.ValidBefore)
	require.Same(t, nonce, receive.Nonce)

	cancel := NewCancelAuthorization(from, nonce)
	require.Same(t, from, cancel.Authorizer)
	require.Same(t, nonce, cancel.Nonce)

	state := NewAuthorizationStateRequest(contract, from, nonce)
	require.Same(t, contract, state.Contract)
	require.Same(t, from, state.Authorizer)
	require.Same(t, nonce, state.Nonce)

	transferReq := NewTransferWithAuthorizationRequest(contract, transfer, sig)
	require.Same(t, contract, transferReq.Contract)
	require.Same(t, transfer, transferReq.Authorization)
	require.Same(t, sig, transferReq.Signature)

	receiveReq := NewReceiveWithAuthorizationRequest(contract, receive, sig)
	require.Same(t, contract, receiveReq.Contract)
	require.Same(t, receive, receiveReq.Authorization)
	require.Same(t, sig, receiveReq.Signature)

	cancelReq := NewCancelAuthorizationRequest(contract, cancel, sig)
	require.Same(t, contract, cancelReq.Contract)
	require.Same(t, cancel, cancelReq.Authorization)
	require.Same(t, sig, cancelReq.Signature)

	used := NewAuthorizationUsedEvent(contract, from, nonce)
	require.Same(t, contract, used.Contract)
	require.Same(t, from, used.Authorizer)
	require.Same(t, nonce, used.Nonce)

	canceled := NewAuthorizationCanceledEvent(contract, from, nonce)
	require.Same(t, contract, canceled.Contract)
	require.Same(t, from, canceled.Authorizer)
	require.Same(t, nonce, canceled.Nonce)
}

func TestTransferAndReceiveWithAuthorizationValidate(t *testing.T) {
	a := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	nonce := types.MustNewHashFromHex("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	one := big.NewInt(1)
	two := big.NewInt(2)

	for _, tc := range []struct {
		name                           string
		from, to                       *types.Address
		value, validAfter, validBefore *big.Int
		nonce                          *types.Hash
		want                           string
	}{
		{"valid", a, a, one, one, two, nonce, ""},
		{"zero value and window from zero", a, a, big.NewInt(0), big.NewInt(0), one, nonce, ""},
		{"nil from", nil, a, one, one, two, nonce, "invalid request: from is nil"},
		{"nil to", a, nil, one, one, two, nonce, "invalid request: to is nil"},
		{"nil value", a, a, nil, one, two, nonce, "invalid request: value is nil"},
		{"nil validAfter", a, a, one, nil, two, nonce, "invalid request: validAfter is nil"},
		{"nil validBefore", a, a, one, one, nil, nonce, "invalid request: validBefore is nil"},
		{"equal window", a, a, one, two, two, nonce, "invalid request: validAfter 2 is not before validBefore 2"},
		{"inverted window", a, a, one, two, one, nonce, "invalid request: validAfter 2 is not before validBefore 1"},
		{"nil nonce", a, a, one, one, two, nil, "invalid request: nonce is nil"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			transferErr := NewTransferWithAuthorization(tc.from, tc.to, tc.value, tc.validAfter, tc.validBefore, tc.nonce).Validate()
			receiveErr := NewReceiveWithAuthorization(tc.from, tc.to, tc.value, tc.validAfter, tc.validBefore, tc.nonce).Validate()
			if tc.want == "" {
				require.NoError(t, transferErr)
				require.NoError(t, receiveErr)
				return
			}
			require.ErrorIs(t, transferErr, bind.ErrInvalidRequest)
			require.EqualError(t, transferErr, tc.want)
			require.ErrorIs(t, receiveErr, bind.ErrInvalidRequest)
			require.EqualError(t, receiveErr, tc.want)
		})
	}

	var transfer *TransferWithAuthorization
	require.EqualError(t, transfer.Validate(), "invalid request: authorization is nil")
	var receive *ReceiveWithAuthorization
	require.EqualError(t, receive.Validate(), "invalid request: authorization is nil")
}

func TestCancelAuthorizationValidate(t *testing.T) {
	a := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	nonce := types.MustNewHashFromHex("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")

	var cancel *CancelAuthorization
	require.EqualError(t, cancel.Validate(), "invalid request: authorization is nil")
	require.EqualError(t, NewCancelAuthorization(nil, nonce).Validate(), "invalid request: authorizer is nil")
	require.EqualError(t, NewCancelAuthorization(a, nil).Validate(), "invalid request: nonce is nil")
	require.ErrorIs(t, NewCancelAuthorization(a, nil).Validate(), bind.ErrInvalidRequest)
	require.NoError(t, NewCancelAuthorization(a, nonce).Validate())
}

func TestRequestsValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	a := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	nonce := types.MustNewHashFromHex("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sig, err := key.Sign(types.NewHashFromBytes([]byte("go-evmkit")))
	require.NoError(t, err)
	transfer := NewTransferWithAuthorization(a, a, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce)
	receive := NewReceiveWithAuthorization(a, a, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce)
	cancel := NewCancelAuthorization(a, nonce)

	for _, tc := range []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"state nil", (*AuthorizationStateRequest)(nil), "invalid request: request is nil"},
		{"state nil contract", NewAuthorizationStateRequest(nil, a, nonce), "invalid request: contract is nil"},
		{"state nil authorizer", NewAuthorizationStateRequest(contract, nil, nonce), "invalid request: authorizer is nil"},
		{"state nil nonce", NewAuthorizationStateRequest(contract, a, nil), "invalid request: nonce is nil"},
		{"state valid", NewAuthorizationStateRequest(contract, a, nonce), ""},
		{"transfer nil", (*TransferWithAuthorizationRequest)(nil), "invalid request: request is nil"},
		{"transfer nil contract", NewTransferWithAuthorizationRequest(nil, transfer, sig), "invalid request: contract is nil"},
		{"transfer nil authorization", NewTransferWithAuthorizationRequest(contract, nil, sig), "invalid request: authorization is nil"},
		{"transfer invalid authorization", NewTransferWithAuthorizationRequest(contract, NewTransferWithAuthorization(a, nil, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce), sig), "invalid request: to is nil"},
		{"transfer nil signature", NewTransferWithAuthorizationRequest(contract, transfer, nil), "invalid request: signature is nil or empty"},
		{"transfer empty signature", NewTransferWithAuthorizationRequest(contract, transfer, &types.Signature{}), "invalid request: signature is nil or empty"},
		{"transfer valid", NewTransferWithAuthorizationRequest(contract, transfer, sig), ""},
		{"receive nil", (*ReceiveWithAuthorizationRequest)(nil), "invalid request: request is nil"},
		{"receive nil contract", NewReceiveWithAuthorizationRequest(nil, receive, sig), "invalid request: contract is nil"},
		{"receive nil authorization", NewReceiveWithAuthorizationRequest(contract, nil, sig), "invalid request: authorization is nil"},
		{"receive invalid authorization", NewReceiveWithAuthorizationRequest(contract, NewReceiveWithAuthorization(a, a, big.NewInt(1), big.NewInt(3), big.NewInt(1), nonce), sig), "invalid request: validAfter 3 is not before validBefore 1"},
		{"receive nil signature", NewReceiveWithAuthorizationRequest(contract, receive, nil), "invalid request: signature is nil or empty"},
		{"receive empty signature", NewReceiveWithAuthorizationRequest(contract, receive, &types.Signature{}), "invalid request: signature is nil or empty"},
		{"receive valid", NewReceiveWithAuthorizationRequest(contract, receive, sig), ""},
		{"cancel nil", (*CancelAuthorizationRequest)(nil), "invalid request: request is nil"},
		{"cancel nil contract", NewCancelAuthorizationRequest(nil, cancel, sig), "invalid request: contract is nil"},
		{"cancel nil authorization", NewCancelAuthorizationRequest(contract, nil, sig), "invalid request: authorization is nil"},
		{"cancel invalid authorization", NewCancelAuthorizationRequest(contract, NewCancelAuthorization(nil, nonce), sig), "invalid request: authorizer is nil"},
		{"cancel nil signature", NewCancelAuthorizationRequest(contract, cancel, nil), "invalid request: signature is nil or empty"},
		{"cancel empty signature", NewCancelAuthorizationRequest(contract, cancel, &types.Signature{}), "invalid request: signature is nil or empty"},
		{"cancel valid", NewCancelAuthorizationRequest(contract, cancel, sig), ""},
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

func TestHashesMatchSpecConstruction(t *testing.T) {
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	to := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	usdc := types.MustNewAddressFromHex("0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48")
	value := big.NewInt(1_000_000)
	validAfter := big.NewInt(0)
	validBefore := big.NewInt(1_900_000_000)
	nonce := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")
	domain := eip712.NewDomain("USD Coin", "2", big.NewInt(1), usdc, nil)

	domainTypehash := core.Keccak256([]byte("EIP712Domain(string name,string version,uint256 chainId,address verifyingContract)"))
	domainWord, err := abi.Pack(abi.NewTypes(abi.Bytes32, abi.Bytes32, abi.Bytes32, abi.Uint256, abi.Address), domainTypehash.Bytes(), core.Keccak256([]byte("USD Coin")).Bytes(), core.Keccak256([]byte("2")).Bytes(), big.NewInt(1), usdc)
	require.NoError(t, err)
	separator := core.Keccak256(domainWord)
	gotSeparator, err := eip712.DomainSeparator(domain)
	require.NoError(t, err)
	require.True(t, separator.Equal(gotSeparator))

	transferStruct, err := abi.Pack(abi.NewTypes(abi.Bytes32, abi.Address, abi.Address, abi.Uint256, abi.Uint256, abi.Uint256, abi.Bytes32), TransferWithAuthorizationTypehash().Bytes(), from, to, value, validAfter, validBefore, nonce.Bytes())
	require.NoError(t, err)
	receiveStruct, err := abi.Pack(abi.NewTypes(abi.Bytes32, abi.Address, abi.Address, abi.Uint256, abi.Uint256, abi.Uint256, abi.Bytes32), ReceiveWithAuthorizationTypehash().Bytes(), from, to, value, validAfter, validBefore, nonce.Bytes())
	require.NoError(t, err)
	cancelStruct, err := abi.Pack(abi.NewTypes(abi.Bytes32, abi.Address, abi.Bytes32), CancelAuthorizationTypehash().Bytes(), from, nonce.Bytes())
	require.NoError(t, err)

	wantTransfer := core.Keccak256(append(append([]byte{0x19, 0x01}, separator.Bytes()...), core.Keccak256(transferStruct).Bytes()...))
	wantReceive := core.Keccak256(append(append([]byte{0x19, 0x01}, separator.Bytes()...), core.Keccak256(receiveStruct).Bytes()...))
	wantCancel := core.Keccak256(append(append([]byte{0x19, 0x01}, separator.Bytes()...), core.Keccak256(cancelStruct).Bytes()...))

	gotTransfer, err := NewTransferWithAuthorization(from, to, value, validAfter, validBefore, nonce).Hash(domain)
	require.NoError(t, err)
	require.True(t, wantTransfer.Equal(gotTransfer))
	gotReceive, err := NewReceiveWithAuthorization(from, to, value, validAfter, validBefore, nonce).Hash(domain)
	require.NoError(t, err)
	require.True(t, wantReceive.Equal(gotReceive))
	gotCancel, err := NewCancelAuthorization(from, nonce).Hash(domain)
	require.NoError(t, err)
	require.True(t, wantCancel.Equal(gotCancel))

	require.False(t, gotTransfer.Equal(gotReceive))
	require.False(t, gotTransfer.Equal(gotCancel))
}

func TestHashChangesWithEveryField(t *testing.T) {
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	to := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	other := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	token := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	nonce := types.MustNewHashFromHex("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	otherNonce := types.MustNewHashFromHex("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaab")
	domain := eip712.NewDomain("Token", "1", big.NewInt(1), token, nil)

	base, err := NewTransferWithAuthorization(from, to, big.NewInt(5), big.NewInt(1), big.NewInt(9), nonce).Hash(domain)
	require.NoError(t, err)

	for name, variant := range map[string]*TransferWithAuthorization{
		"from":        NewTransferWithAuthorization(other, to, big.NewInt(5), big.NewInt(1), big.NewInt(9), nonce),
		"to":          NewTransferWithAuthorization(from, other, big.NewInt(5), big.NewInt(1), big.NewInt(9), nonce),
		"value":       NewTransferWithAuthorization(from, to, big.NewInt(6), big.NewInt(1), big.NewInt(9), nonce),
		"validAfter":  NewTransferWithAuthorization(from, to, big.NewInt(5), big.NewInt(2), big.NewInt(9), nonce),
		"validBefore": NewTransferWithAuthorization(from, to, big.NewInt(5), big.NewInt(1), big.NewInt(10), nonce),
		"nonce":       NewTransferWithAuthorization(from, to, big.NewInt(5), big.NewInt(1), big.NewInt(9), otherNonce),
	} {
		got, err := variant.Hash(domain)
		require.NoError(t, err, name)
		require.False(t, base.Equal(got), name)
	}

	for name, otherDomain := range map[string]*eip712.Domain{
		"name":              eip712.NewDomain("Token2", "1", big.NewInt(1), token, nil),
		"version":           eip712.NewDomain("Token", "2", big.NewInt(1), token, nil),
		"chainId":           eip712.NewDomain("Token", "1", big.NewInt(10), token, nil),
		"verifyingContract": eip712.NewDomain("Token", "1", big.NewInt(1), other, nil),
	} {
		got, err := NewTransferWithAuthorization(from, to, big.NewInt(5), big.NewInt(1), big.NewInt(9), nonce).Hash(otherDomain)
		require.NoError(t, err, name)
		require.False(t, base.Equal(got), name)
	}

	cancelBase, err := NewCancelAuthorization(from, nonce).Hash(domain)
	require.NoError(t, err)
	cancelOther, err := NewCancelAuthorization(other, nonce).Hash(domain)
	require.NoError(t, err)
	cancelNonce, err := NewCancelAuthorization(from, otherNonce).Hash(domain)
	require.NoError(t, err)
	require.False(t, cancelBase.Equal(cancelOther))
	require.False(t, cancelBase.Equal(cancelNonce))
}

func TestSignRecoversAuthorizer(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	authorizer := core.PubkeyToAddress(key.PublicKey())
	to := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	nonce := types.MustNewHashFromHex("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	domain := eip712.NewDomain("Token", "1", big.NewInt(1), types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006"), nil)

	transfer := NewTransferWithAuthorization(authorizer, to, big.NewInt(5), big.NewInt(0), big.NewInt(9), nonce)
	receive := NewReceiveWithAuthorization(authorizer, to, big.NewInt(5), big.NewInt(0), big.NewInt(9), nonce)
	cancel := NewCancelAuthorization(authorizer, nonce)

	transferDigest, err := transfer.Hash(domain)
	require.NoError(t, err)
	nilSig, err := transfer.Sign(domain, nil)
	require.ErrorIs(t, err, core.ErrSignerUnset)
	require.Nil(t, nilSig)
	transferSig, err := transfer.Sign(domain, key)
	require.NoError(t, err)
	receiveDigest, err := receive.Hash(domain)
	require.NoError(t, err)
	nilSig, err = receive.Sign(domain, nil)
	require.ErrorIs(t, err, core.ErrSignerUnset)
	require.Nil(t, nilSig)
	receiveSig, err := receive.Sign(domain, key)
	require.NoError(t, err)
	cancelDigest, err := cancel.Hash(domain)
	require.NoError(t, err)
	nilSig, err = cancel.Sign(domain, nil)
	require.ErrorIs(t, err, core.ErrSignerUnset)
	require.Nil(t, nilSig)
	cancelSig, err := cancel.Sign(domain, key)
	require.NoError(t, err)

	for _, tc := range []struct {
		digest *types.Hash
		sig    *types.Signature
	}{
		{transferDigest, transferSig},
		{receiveDigest, receiveSig},
		{cancelDigest, cancelSig},
	} {
		require.True(t, tc.sig.IsLowS())
		pub, err := tc.sig.ECRecover(tc.digest)
		require.NoError(t, err)
		require.True(t, core.PubkeyToAddress(pub).Equal(authorizer))
	}

	wrongPub, err := transferSig.ECRecover(receiveDigest)
	require.NoError(t, err)
	require.False(t, core.PubkeyToAddress(wrongPub).Equal(authorizer))
}

func TestHashAndSignRejectInvalidAuthorization(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	a := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	domain := eip712.NewDomain("Token", "1", big.NewInt(1), a, nil)

	_, err = NewTransferWithAuthorization(a, a, big.NewInt(1), big.NewInt(0), big.NewInt(1), nil).Hash(domain)
	require.EqualError(t, err, "erc3009: hash: invalid request: nonce is nil")
	_, err = NewTransferWithAuthorization(a, a, big.NewInt(1), big.NewInt(0), big.NewInt(1), nil).Sign(domain, key)
	require.EqualError(t, err, "erc3009: hash: invalid request: nonce is nil")
	_, err = NewReceiveWithAuthorization(nil, a, big.NewInt(1), big.NewInt(0), big.NewInt(1), types.NewHashFromBytes([]byte{1})).Sign(domain, key)
	require.EqualError(t, err, "erc3009: hash: invalid request: from is nil")
	_, err = NewCancelAuthorization(nil, types.NewHashFromBytes([]byte{1})).Sign(domain, key)
	require.EqualError(t, err, "erc3009: hash: invalid request: authorizer is nil")
	_, err = NewTransferWithAuthorization(a, a, big.NewInt(-1), big.NewInt(0), big.NewInt(1), types.NewHashFromBytes([]byte{1})).Hash(domain)
	require.ErrorContains(t, err, "erc3009: hash: ")
	_, err = NewTransferWithAuthorization(a, a, big.NewInt(1), big.NewInt(0), big.NewInt(1), types.NewHashFromBytes([]byte{1})).Hash(nil)
	require.ErrorContains(t, err, "erc3009: hash: ")
}

func TestHashRecoversRealBaseUSDCAuthorization(t *testing.T) {
	usdc := types.MustNewAddressFromHex("0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913")
	from := types.MustNewAddressFromHex("0x52af3E6D13f7C13EC887A2E69058A1432aa5B768")
	to := types.MustNewAddressFromHex("0x44adC7d3199486730d6346F2dC2424De97124700")
	nonce := types.MustNewHashFromHex("0x83808926f1f1aa03ac1cc9df37fb07cbbf5fdfa1fdc91b94d918281c8c9039e1")
	sigBytes, err := encoding.Hex.Decode("0xf26022bd3fc3fa1a36971b3c281f65f36f60e2ddc9644e4afe895f1eb6e02591" + "01b2158e135c4df586521938de5dd2e04c38a9ea5c24c9de3bc4ab5ffe49b857" + "01")
	require.NoError(t, err)
	sig, err := types.NewSignatureFromBytes(sigBytes)
	require.NoError(t, err)
	domain := eip712.NewDomain("USD Coin", "2", big.NewInt(8453), usdc, nil)

	separator, err := eip712.DomainSeparator(domain)
	require.NoError(t, err)
	require.Equal(t, "0x02fa7265e7c5d81118673727957699e4d68f74cd74b7db77da710fe8a2c7834f", separator.String())

	authorization := NewTransferWithAuthorization(from, to, big.NewInt(1000), big.NewInt(1796132424), big.NewInt(1796132594), nonce)
	digest, err := authorization.Hash(domain)
	require.NoError(t, err)
	pub, err := sig.ECRecover(digest)
	require.NoError(t, err)
	require.True(t, core.PubkeyToAddress(pub).Equal(from))
	require.Equal(t, uint64(28), sig.LegacyV().Uint64())

	receiveDigest, err := NewReceiveWithAuthorization(from, to, big.NewInt(1000), big.NewInt(1796132424), big.NewInt(1796132594), nonce).Hash(domain)
	require.NoError(t, err)
	wrongPub, err := sig.ECRecover(receiveDigest)
	require.NoError(t, err)
	require.False(t, core.PubkeyToAddress(wrongPub).Equal(from))

	v1Digest, err := authorization.Hash(eip712.NewDomain("USD Coin", "1", big.NewInt(8453), usdc, nil))
	require.NoError(t, err)
	v1Pub, err := sig.ECRecover(v1Digest)
	require.NoError(t, err)
	require.False(t, core.PubkeyToAddress(v1Pub).Equal(from))
}
