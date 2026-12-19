package erc7769

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4337"
)

func TestRequestValidate(t *testing.T) {
	entryPoint := types.MustNewAddressFromHex("0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108")
	senderKey, err := types.NewPrivateKeyFromHex("0x59c6995e998f97a5a0044966f0945389dc9e86dae88c7a8412f4603b6b78690d")
	require.NoError(t, err)
	otherKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(senderKey.PublicKey())
	delegate := types.MustNewAddressFromHex("0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9")
	paymaster := types.MustNewAddressFromHex("0x888888888888Ec68A58AB8094Cc1AD20Ba3D2402")
	signed := erc4337.UserOperation{
		Sender:               sender,
		Nonce:                big.NewInt(0),
		CallGasLimit:         big.NewInt(1),
		VerificationGasLimit: big.NewInt(1),
		PreVerificationGas:   big.NewInt(1),
		MaxFeePerGas:         big.NewInt(1),
		MaxPriorityFeePerGas: big.NewInt(1),
		Signature:            []byte{0x01},
	}
	unsignedOp := signed
	unsignedOp.Signature = nil
	noGas := erc4337.UserOperation{Sender: sender, Nonce: big.NewInt(0)}
	sponsored := noGas
	sponsored.Paymaster = paymaster
	overflowing := noGas
	overflowing.CallGasLimit = new(big.Int).Lsh(big.NewInt(1), 120)
	orphanData := noGas
	orphanData.FactoryData = []byte{0x01}
	signedAuth := core.NewAuthorization(big.NewInt(1), delegate, 0)
	require.NoError(t, signedAuth.Sign(senderKey))
	foreignAuth := core.NewAuthorization(big.NewInt(1), delegate, 0)
	require.NoError(t, foreignAuth.Sign(otherKey))
	unsignedAuth := core.NewAuthorization(big.NewInt(1), delegate, 0)
	emptySigAuth := core.NewAuthorization(big.NewInt(1), delegate, 0)
	emptySigAuth.Signature = new(types.Signature)
	noChainAuth := core.NewAuthorization(nil, delegate, 0)
	noAddressAuth := core.NewAuthorization(big.NewInt(1), nil, 0)
	negativeChainAuth := core.NewAuthorization(big.NewInt(-1), delegate, 0)
	maxNonceAuth := core.NewAuthorization(big.NewInt(1), delegate, ^uint64(0))
	require.NoError(t, maxNonceAuth.Sign(senderKey))
	lastNonceAuth := core.NewAuthorization(big.NewInt(1), delegate, ^uint64(0)-1)
	require.NoError(t, lastNonceAuth.Sign(senderKey))
	unsignedMaxNonceAuth := core.NewAuthorization(big.NewInt(1), delegate, ^uint64(0))

	for _, tc := range []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"send ok", NewSendUserOperationRequest(entryPoint, &signed, nil), ""},
		{"send ok with authorization", NewSendUserOperationRequest(entryPoint, &signed, signedAuth), ""},
		{"send nil", (*SendUserOperationRequest)(nil), "invalid request: request is nil"},
		{"send nil entry point", NewSendUserOperationRequest(nil, &signed, nil), "invalid request: entry point is nil or zero"},
		{"send zero entry point", NewSendUserOperationRequest(new(types.Address), &signed, nil), "invalid request: entry point is nil or zero"},
		{"send nil op", NewSendUserOperationRequest(entryPoint, nil, nil), "op: invalid request: user operation is nil"},
		{"send missing gas", NewSendUserOperationRequest(entryPoint, &noGas, nil), "op: invalid request: call gas limit is nil or out of uint120 range"},
		{"send empty signature", NewSendUserOperationRequest(entryPoint, &unsignedOp, nil), "op: invalid request: signature is empty"},
		{"send unsigned authorization", NewSendUserOperationRequest(entryPoint, &signed, unsignedAuth), "authorization: invalid request: authorization is unsigned"},
		{"send empty authorization signature", NewSendUserOperationRequest(entryPoint, &signed, emptySigAuth), "authorization: invalid request: authorization is unsigned"},
		{"send authorization signed by another account", NewSendUserOperationRequest(entryPoint, &signed, foreignAuth), "authorization: invalid request: signed by " + core.PubkeyToAddress(otherKey.PublicKey()).String() + ", not the sender " + sender.String()},
		{"send authorization without chain", NewSendUserOperationRequest(entryPoint, &signed, noChainAuth), "authorization: invalid request: chain id is nil or out of uint256 range"},
		{"send authorization with negative chain", NewSendUserOperationRequest(entryPoint, &signed, negativeChainAuth), "authorization: invalid request: chain id is nil or out of uint256 range"},
		{"send authorization without address", NewSendUserOperationRequest(entryPoint, &signed, noAddressAuth), "authorization: invalid request: address is nil"},
		{"send authorization nonce 2^64-1", NewSendUserOperationRequest(entryPoint, &signed, maxNonceAuth), "authorization: invalid request: nonce 2^64-1 is never applied (EIP-7702)"},
		{"send authorization nonce 2^64-2", NewSendUserOperationRequest(entryPoint, &signed, lastNonceAuth), ""},
		{"estimate ok without gas", NewEstimateUserOperationGasRequest(entryPoint, &noGas, nil, nil), ""},
		{"estimate ok with paymaster and unsigned authorization", NewEstimateUserOperationGasRequest(entryPoint, &sponsored, unsignedAuth, rpc.NewStateOverride()), ""},
		{"estimate ok with empty authorization signature", NewEstimateUserOperationGasRequest(entryPoint, &noGas, emptySigAuth, nil), ""},
		{"estimate nil", (*EstimateUserOperationGasRequest)(nil), "invalid request: request is nil"},
		{"estimate nil entry point", NewEstimateUserOperationGasRequest(nil, &noGas, nil, nil), "invalid request: entry point is nil or zero"},
		{"estimate nil op", NewEstimateUserOperationGasRequest(entryPoint, nil, nil, nil), "op: invalid request: user operation is nil"},
		{"estimate overflowing gas", NewEstimateUserOperationGasRequest(entryPoint, &overflowing, nil, nil), "op: invalid request: call gas limit is nil or out of uint120 range"},
		{"estimate factory data without factory", NewEstimateUserOperationGasRequest(entryPoint, &orphanData, nil, nil), "op: invalid request: factory data is set without a factory"},
		{"estimate authorization without chain", NewEstimateUserOperationGasRequest(entryPoint, &noGas, noChainAuth, nil), "authorization: invalid request: chain id is nil or out of uint256 range"},
		{"estimate authorization without address", NewEstimateUserOperationGasRequest(entryPoint, &noGas, noAddressAuth, nil), "authorization: invalid request: address is nil"},
		{"estimate authorization nonce 2^64-1", NewEstimateUserOperationGasRequest(entryPoint, &noGas, unsignedMaxNonceAuth, nil), "authorization: invalid request: nonce 2^64-1 is never applied (EIP-7702)"},
		{"estimate authorization nonce 2^64-2", NewEstimateUserOperationGasRequest(entryPoint, &noGas, lastNonceAuth, nil), ""},
		{"hash ok", NewUserOperationHashRequest(types.MustNewHashFromHex("0x52ea405e2c022cf590b47bf11ddd3b25c330f452142e17e9a5d3505f76fb9de9")), ""},
		{"hash nil", (*UserOperationHashRequest)(nil), "invalid request: request is nil"},
		{"hash nil hash", NewUserOperationHashRequest(nil), "invalid request: hash is nil"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.ErrorContains(t, err, tc.want)
		})
	}

	err = NewEstimateUserOperationGasRequest(entryPoint, &noGas, nil, rpc.NewStateOverride().WithBalance(nil, big.NewInt(1))).Validate()
	require.ErrorIs(t, err, rpc.ErrInvalidStateOverride)
	require.EqualError(t, err, "state override: invalid state override: account is nil")

	require.Nil(t, noGas.CallGasLimit)
	require.Nil(t, sponsored.PaymasterVerificationGasLimit)
}

func TestUserOperationByHashPending(t *testing.T) {
	require.True(t, NewUserOperationByHash(nil, nil, nil, 0, nil, nil).Pending())
	require.False(t, NewUserOperationByHash(nil, nil, nil, 1, nil, types.MustNewHashFromHex("0xff36dc7282af0aa1e52acac363f989fb1492726cf678f717d5cc191d095fbf11")).Pending())
}
