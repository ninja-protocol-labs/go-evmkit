package erc6492

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestNewWrappedSignature(t *testing.T) {
	factory := types.MustNewAddressFromHex("0x4e59b44847b379578588920cA78FbF26c0B4956C")
	w := NewWrappedSignature(factory, []byte{0x01}, []byte{0x02})
	require.Equal(t, &WrappedSignature{Factory: factory, FactoryCalldata: []byte{0x01}, Signature: []byte{0x02}}, w)
	require.NoError(t, w.Validate())
}

func TestWrappedSignatureValidate(t *testing.T) {
	var nilWrapped *WrappedSignature
	require.ErrorIs(t, nilWrapped.Validate(), bind.ErrInvalidRequest)
	require.EqualError(t, NewWrappedSignature(nil, nil, nil).Validate(), "invalid request: factory is nil")
}

func TestNewValidateSigOffchainRequest(t *testing.T) {
	signer := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	signature := append(make([]byte, 64), 0x1b)
	req := NewValidateSigOffchainRequest(signer, [32]byte{0xaa}, signature)
	require.Equal(t, &ValidateSigOffchainRequest{Signer: signer, Hash: [32]byte{0xaa}, Signature: signature}, req)
	require.NoError(t, req.Validate())
}

func TestValidateSigOffchainRequestValidate(t *testing.T) {
	signer := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	var nilReq *ValidateSigOffchainRequest
	require.ErrorIs(t, nilReq.Validate(), bind.ErrInvalidRequest)
	require.EqualError(t, NewValidateSigOffchainRequest(nil, [32]byte{}, make([]byte, 65)).Validate(), "invalid request: signer is nil or the zero address")
	require.EqualError(t, NewValidateSigOffchainRequest(types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000"), [32]byte{}, make([]byte, 65)).Validate(), "invalid request: signer is nil or the zero address")
	require.EqualError(t, NewValidateSigOffchainRequest(signer, [32]byte{}, make([]byte, 31)).Validate(), "invalid request: signature is 31 bytes; the reference validator reads its last 32")
	require.EqualError(t, NewValidateSigOffchainRequest(signer, [32]byte{}, nil).Validate(), "invalid request: signature is 0 bytes; the reference validator reads its last 32")
	require.NoError(t, NewValidateSigOffchainRequest(signer, [32]byte{}, make([]byte, 32)).Validate())
}

func TestSingletonRequestsValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	signer := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	signature := make([]byte, 65)

	require.Equal(t, &IsValidSigRequest{Contract: contract, Signer: signer, Hash: [32]byte{0xaa}, Signature: signature}, NewIsValidSigRequest(contract, signer, [32]byte{0xaa}, signature))
	require.Equal(t, &IsValidSigWithSideEffectsRequest{Contract: contract, Signer: signer, Hash: [32]byte{0xaa}, Signature: signature}, NewIsValidSigWithSideEffectsRequest(contract, signer, [32]byte{0xaa}, signature))
	require.Equal(t, &IsValidSigImplRequest{Contract: contract, Signer: signer, Hash: [32]byte{0xaa}, Signature: signature, AllowSideEffects: true, TryPrepare: true}, NewIsValidSigImplRequest(contract, signer, [32]byte{0xaa}, signature, true, true))

	for _, tc := range []struct {
		name     string
		validate func(contract, signer *types.Address, signature []byte) error
	}{
		{"isValidSig", func(contract, signer *types.Address, signature []byte) error {
			return NewIsValidSigRequest(contract, signer, [32]byte{}, signature).Validate()
		}},
		{"isValidSigWithSideEffects", func(contract, signer *types.Address, signature []byte) error {
			return NewIsValidSigWithSideEffectsRequest(contract, signer, [32]byte{}, signature).Validate()
		}},
		{"isValidSigImpl", func(contract, signer *types.Address, signature []byte) error {
			return NewIsValidSigImplRequest(contract, signer, [32]byte{}, signature, false, false).Validate()
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, tc.validate(contract, signer, signature))
			require.EqualError(t, tc.validate(nil, signer, signature), "invalid request: contract is nil")
			require.EqualError(t, tc.validate(contract, nil, signature), "invalid request: signer is nil or the zero address")
			require.EqualError(t, tc.validate(contract, types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000"), signature), "invalid request: signer is nil or the zero address")
			require.EqualError(t, tc.validate(contract, signer, make([]byte, 31)), "invalid request: signature is 31 bytes; the reference validator reads its last 32")
		})
	}

	var nilIsValidSig *IsValidSigRequest
	require.ErrorIs(t, nilIsValidSig.Validate(), bind.ErrInvalidRequest)
	var nilWithSideEffects *IsValidSigWithSideEffectsRequest
	require.ErrorIs(t, nilWithSideEffects.Validate(), bind.ErrInvalidRequest)
	var nilImpl *IsValidSigImplRequest
	require.ErrorIs(t, nilImpl.Validate(), bind.ErrInvalidRequest)
}
