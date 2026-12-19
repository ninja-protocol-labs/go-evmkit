package erc7769

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"math/big"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4337"
)

func TestSendUserOperationWireFormat(t *testing.T) {
	entryPoint := types.MustNewAddressFromHex("0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108")
	sender := types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8")
	factory := types.MustNewAddressFromHex("0x13E9ed32155810FDbd067D4522C492D6f68E5944")
	paymaster := types.MustNewAddressFromHex("0x888888888888Ec68A58AB8094Cc1AD20Ba3D2402")
	delegate := types.MustNewAddressFromHex("0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9")
	senderKey, err := types.NewPrivateKeyFromHex("0x59c6995e998f97a5a0044966f0945389dc9e86dae88c7a8412f4603b6b78690d")
	require.NoError(t, err)
	auth := core.NewAuthorization(big.NewInt(11155111), delegate, 7)
	require.NoError(t, auth.Sign(senderKey))

	plain := erc4337.UserOperation{
		Sender:               sender,
		Nonce:                big.NewInt(1),
		CallData:             []byte{0xb6, 0x1d, 0x27, 0xf6},
		CallGasLimit:         big.NewInt(100_000),
		VerificationGasLimit: big.NewInt(150_000),
		PreVerificationGas:   big.NewInt(60_000),
		MaxFeePerGas:         big.NewInt(2_000_000_000),
		MaxPriorityFeePerGas: big.NewInt(1_000_000_000),
		Signature:            []byte{0xde, 0xad},
	}
	withFactoryAndPaymaster := plain
	withFactoryAndPaymaster.Factory = factory
	withFactoryAndPaymaster.Paymaster = paymaster
	withFactoryAndPaymaster.PaymasterVerificationGasLimit = big.NewInt(0)
	withFactoryAndPaymaster.PaymasterPostOpGasLimit = big.NewInt(16)
	delegation := plain
	delegation.Factory = erc4337.EIP7702Marker.Copy()
	delegation.FactoryData = []byte{0xc4, 0xd6, 0x6d, 0xe8}
	paymasterSigned := withFactoryAndPaymaster
	paymasterSigned.Factory = nil
	paymasterSigned.PaymasterData = []byte{0x11, 0x22}
	paymasterSigned.PaymasterSignature = bytes.Repeat([]byte{0x55}, 65)

	gasFields := `"callData":"0xb61d27f6","callGasLimit":"0x186a0","verificationGasLimit":"0x249f0","preVerificationGas":"0xea60","maxFeePerGas":"0x77359400","maxPriorityFeePerGas":"0x3b9aca00"`
	for _, tc := range []struct {
		name  string
		op    erc4337.UserOperation
		auth  *core.Authorization
		want  string
		short bool
	}{
		{
			"plain",
			plain,
			nil,
			`[{"sender":"0x70997970C51812dc3A010C7d01b50e0d17dc79C8","nonce":"0x1",` + gasFields + `,"signature":"0xdead"},"0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108"]`,
			false,
		},
		{
			"factory and paymaster with empty data",
			withFactoryAndPaymaster,
			nil,
			`[{"sender":"0x70997970C51812dc3A010C7d01b50e0d17dc79C8","nonce":"0x1","factory":"0x13E9ed32155810FDbd067D4522C492D6f68E5944","factoryData":"0x",` + gasFields + `,"paymaster":"0x888888888888Ec68A58AB8094Cc1AD20Ba3D2402","paymasterVerificationGasLimit":"0x0","paymasterPostOpGasLimit":"0x10","paymasterData":"0x","signature":"0xdead"},"0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108"]`,
			false,
		},
		{
			"v0.9 paymaster signature",
			paymasterSigned,
			nil,
			`[{"sender":"0x70997970C51812dc3A010C7d01b50e0d17dc79C8","nonce":"0x1",` + gasFields + `,"paymaster":"0x888888888888Ec68A58AB8094Cc1AD20Ba3D2402","paymasterVerificationGasLimit":"0x0","paymasterPostOpGasLimit":"0x10","paymasterData":"0x11225555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555004122e325a297439656","signature":"0xdead"},"0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108"]`,
			false,
		},
		{
			"first delegation",
			delegation,
			auth,
			`[{"sender":"0x70997970C51812dc3A010C7d01b50e0d17dc79C8","nonce":"0x1","factory":"0x7702000000000000000000000000000000000000","factoryData":"0xc4d66de8",` + gasFields + `,"signature":"0xdead","eip7702Auth":{"chainId":"0xaa36a7","address":"0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9","nonce":"0x7","yParity":"0x0","r":"0x5a5810aefa224992265cf69a284012db26ed26a003ba43b1c39e9f4dff5c8854","s":"0xf91e85c9d89b3143d8cbfd0db1af4b461a82898537f6d949b5c8f7d47c6fdd4"}},"0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108"]`,
			false,
		},
		{
			"first delegation, short marker",
			delegation,
			auth,
			`[{"sender":"0x70997970C51812dc3A010C7d01b50e0d17dc79C8","nonce":"0x1","factory":"0x7702","factoryData":"0xc4d66de8",` + gasFields + `,"signature":"0xdead","eip7702Auth":{"chainId":"0xaa36a7","address":"0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9","nonce":"0x7","yParity":"0x0","r":"0x5a5810aefa224992265cf69a284012db26ed26a003ba43b1c39e9f4dff5c8854","s":"0xf91e85c9d89b3143d8cbfd0db1af4b461a82898537f6d949b5c8f7d47c6fdd4"}},"0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108"]`,
			true,
		},
		{
			"factory, short marker leaves it alone",
			withFactoryAndPaymaster,
			nil,
			`[{"sender":"0x70997970C51812dc3A010C7d01b50e0d17dc79C8","nonce":"0x1","factory":"0x13E9ed32155810FDbd067D4522C492D6f68E5944","factoryData":"0x",` + gasFields + `,"paymaster":"0x888888888888Ec68A58AB8094Cc1AD20Ba3D2402","paymasterVerificationGasLimit":"0x0","paymasterPostOpGasLimit":"0x10","paymasterData":"0x","signature":"0xdead"},"0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108"]`,
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, MethodSendUserOperation, e.Method)
				got, err := json.Marshal(e.Params)
				require.NoError(t, err)
				require.Equal(t, tc.want, string(got))
				return json.Unmarshal([]byte(`"0x52ea405e2c022cf590b47bf11ddd3b25c330f452142e17e9a5d3505f76fb9de9"`), e.Result)
			}).Once()

			b := New(c)
			if tc.short {
				b = b.WithShortEIP7702Marker()
			}
			hash, err := b.SendUserOperation(t.Context(), NewSendUserOperationRequest(entryPoint, &tc.op, tc.auth))
			require.NoError(t, err)
			require.Equal(t, "0x52ea405e2c022cf590b47bf11ddd3b25c330f452142e17e9a5d3505f76fb9de9", hash.String())
		})
	}
}

func TestEstimateUserOperationGasWireFormat(t *testing.T) {
	entryPoint := types.MustNewAddressFromHex("0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108")
	sender := types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8")
	paymaster := types.MustNewAddressFromHex("0x888888888888Ec68A58AB8094Cc1AD20Ba3D2402")
	delegate := types.MustNewAddressFromHex("0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9")
	unsigned := core.NewAuthorization(big.NewInt(11155111), delegate, 0)
	emptySig := core.NewAuthorization(big.NewInt(11155111), delegate, 0)
	emptySig.Signature = new(types.Signature)
	override := rpc.NewStateOverride().WithBalance(types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"), big.NewInt(1))

	bare := erc4337.UserOperation{
		Sender:   sender,
		Nonce:    big.NewInt(0),
		Factory:  erc4337.EIP7702Marker.Copy(),
		CallData: []byte{0x01},
	}
	sponsored := erc4337.UserOperation{
		Sender:       sender,
		Nonce:        big.NewInt(2),
		CallData:     []byte{},
		MaxFeePerGas: big.NewInt(3),
		Paymaster:    paymaster,
	}
	sponsoredSigned := sponsored
	sponsoredSigned.PaymasterData = []byte{0x11, 0x22}
	sponsoredSigned.PaymasterSignature = []byte{0x55}
	for _, tc := range []struct {
		name     string
		op       erc4337.UserOperation
		auth     *core.Authorization
		override *rpc.StateOverride
		want     string
		result   string
		estimate *GasEstimate
		short    bool
	}{
		{
			"nil gas fields, unsigned authorization and override",
			bare,
			unsigned,
			override,
			`[{"sender":"0x70997970C51812dc3A010C7d01b50e0d17dc79C8","nonce":"0x0","factory":"0x7702000000000000000000000000000000000000","factoryData":"0x","callData":"0x01","signature":"0x","eip7702Auth":{"chainId":"0xaa36a7","address":"0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9","nonce":"0x0","yParity":"0x0","r":"0x0","s":"0x0"}},"0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",{"0x2222222222222222222222222222222222222222":{"balance":"0x1"}}]`,
			`{"preVerificationGas":"0x1070e","verificationGasLimit":"0x24793","callGasLimit":"0xfa5","paymasterVerificationGasLimit":null}`,
			NewGasEstimate(big.NewInt(67342), big.NewInt(149395), big.NewInt(4005), nil, nil),
			false,
		},
		{
			"empty signature object sent as unsigned",
			bare,
			emptySig,
			override,
			`[{"sender":"0x70997970C51812dc3A010C7d01b50e0d17dc79C8","nonce":"0x0","factory":"0x7702000000000000000000000000000000000000","factoryData":"0x","callData":"0x01","signature":"0x","eip7702Auth":{"chainId":"0xaa36a7","address":"0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9","nonce":"0x0","yParity":"0x0","r":"0x0","s":"0x0"}},"0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",{"0x2222222222222222222222222222222222222222":{"balance":"0x1"}}]`,
			`{"preVerificationGas":"0x1070e","verificationGasLimit":"0x24793","callGasLimit":"0xfa5","paymasterVerificationGasLimit":null}`,
			NewGasEstimate(big.NewInt(67342), big.NewInt(149395), big.NewInt(4005), nil, nil),
			false,
		},
		{
			"paymaster without its gas fields",
			sponsored,
			nil,
			nil,
			`[{"sender":"0x70997970C51812dc3A010C7d01b50e0d17dc79C8","nonce":"0x2","callData":"0x","maxFeePerGas":"0x3","paymaster":"0x888888888888Ec68A58AB8094Cc1AD20Ba3D2402","paymasterData":"0x","signature":"0x"},"0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108"]`,
			`{"preVerificationGas":"0xa","verificationGasLimit":"0xb","callGasLimit":"0xc","paymasterVerificationGasLimit":"0xd","paymasterPostOpGasLimit":"0xe","extra":"0x1"}`,
			NewGasEstimate(big.NewInt(10), big.NewInt(11), big.NewInt(12), big.NewInt(13), big.NewInt(14)),
			false,
		},
		{
			"paymaster signature placeholder without paymaster gas fields",
			sponsoredSigned,
			nil,
			nil,
			`[{"sender":"0x70997970C51812dc3A010C7d01b50e0d17dc79C8","nonce":"0x2","callData":"0x","maxFeePerGas":"0x3","paymaster":"0x888888888888Ec68A58AB8094Cc1AD20Ba3D2402","paymasterData":"0x112255000122e325a297439656","signature":"0x"},"0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108"]`,
			`{"preVerificationGas":"0xa","verificationGasLimit":"0xb","callGasLimit":"0xc","paymasterVerificationGasLimit":"0xd","paymasterPostOpGasLimit":"0xe"}`,
			NewGasEstimate(big.NewInt(10), big.NewInt(11), big.NewInt(12), big.NewInt(13), big.NewInt(14)),
			false,
		},
		{
			"short marker",
			bare,
			unsigned,
			override,
			`[{"sender":"0x70997970C51812dc3A010C7d01b50e0d17dc79C8","nonce":"0x0","factory":"0x7702","factoryData":"0x","callData":"0x01","signature":"0x","eip7702Auth":{"chainId":"0xaa36a7","address":"0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9","nonce":"0x0","yParity":"0x0","r":"0x0","s":"0x0"}},"0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",{"0x2222222222222222222222222222222222222222":{"balance":"0x1"}}]`,
			`{"preVerificationGas":"0x1070e","verificationGasLimit":"0x24793","callGasLimit":"0xfa5","paymasterVerificationGasLimit":null}`,
			NewGasEstimate(big.NewInt(67342), big.NewInt(149395), big.NewInt(4005), nil, nil),
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, MethodEstimateUserOperationGas, e.Method)
				got, err := json.Marshal(e.Params)
				require.NoError(t, err)
				require.Equal(t, tc.want, string(got))
				return json.Unmarshal([]byte(tc.result), e.Result)
			}).Once()

			b := New(c)
			if tc.short {
				b = b.WithShortEIP7702Marker()
			}
			estimate, err := b.EstimateUserOperationGas(t.Context(), NewEstimateUserOperationGasRequest(entryPoint, &tc.op, tc.auth, tc.override))
			require.NoError(t, err)
			require.Equal(t, tc.estimate, estimate)
		})
	}
}

func TestGetUserOperationByHash(t *testing.T) {
	hash := types.MustNewHashFromHex("0x52ea405e2c022cf590b47bf11ddd3b25c330f452142e17e9a5d3505f76fb9de9")
	opJSON := `{"sender":"0x70997970c51812dc3a010c7d01b50e0d17dc79c8","nonce":"0x1","factory":null,"factoryData":null,"callData":"0xb61d27f6","callGasLimit":"0x186a0","verificationGasLimit":"0x249f0","preVerificationGas":"0xea60","maxFeePerGas":"0x77359400","maxPriorityFeePerGas":"0x3b9aca00","paymaster":"0x888888888888ec68a58ab8094cc1ad20ba3d2402","paymasterVerificationGasLimit":"0x0","paymasterPostOpGasLimit":"0x10","paymasterData":"0x01","signature":"0xdead","eip7702Auth":{"chainId":"0xaa36a7","address":"0x4cd241e8d1510e30b2076397afc7508ae59c66c9","nonce":"0x7","yParity":"0x1","r":"0x1","s":"0x2"}}`
	sigBytes := make([]byte, types.SignatureLength)
	sigBytes[31], sigBytes[63], sigBytes[64] = 1, 2, 1
	authSig, err := types.NewSignatureFromBytes(sigBytes)
	require.NoError(t, err)
	auth := core.NewAuthorization(big.NewInt(11155111), types.MustNewAddressFromHex("0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9"), 7)
	auth.Signature = authSig
	op := &erc4337.UserOperation{
		Sender:                        types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8"),
		Nonce:                         big.NewInt(1),
		CallData:                      []byte{0xb6, 0x1d, 0x27, 0xf6},
		CallGasLimit:                  big.NewInt(100_000),
		VerificationGasLimit:          big.NewInt(150_000),
		PreVerificationGas:            big.NewInt(60_000),
		MaxFeePerGas:                  big.NewInt(2_000_000_000),
		MaxPriorityFeePerGas:          big.NewInt(1_000_000_000),
		Paymaster:                     types.MustNewAddressFromHex("0x888888888888Ec68A58AB8094Cc1AD20Ba3D2402"),
		PaymasterVerificationGasLimit: big.NewInt(0),
		PaymasterPostOpGasLimit:       big.NewInt(16),
		PaymasterData:                 []byte{0x01},
		Signature:                     []byte{0xde, 0xad},
	}
	marked := *op
	marked.Factory = erc4337.EIP7702Marker.Copy()
	marked.FactoryData = []byte{0xc4, 0xd6, 0x6d, 0xe8}
	factored := *op
	factored.Factory = types.MustNewAddressFromHex("0x13E9ed32155810FDbd067D4522C492D6f68E5944")
	factored.FactoryData = []byte{0x5f, 0xbf, 0xb9, 0xcf}
	entryPoint := types.MustNewAddressFromHex("0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108")
	blockHash := types.MustNewHashFromHex("0x4d7b6e388fd8f308af00129bbf24b290504b1497ea8ea3983bd9c64b20d18f70")
	txHash := types.MustNewHashFromHex("0xff36dc7282af0aa1e52acac363f989fb1492726cf678f717d5cc191d095fbf11")
	included := `,"entryPoint":"0x4337084d9e255ff0702461cf8895ce9e3b5ff108","blockNumber":"0xbbb9ae","blockHash":"0x4d7b6e388fd8f308af00129bbf24b290504b1497ea8ea3983bd9c64b20d18f70","transactionHash":"0xff36dc7282af0aa1e52acac363f989fb1492726cf678f717d5cc191d095fbf11"}`

	for _, tc := range []struct {
		name   string
		result string
		want   *UserOperationByHash
	}{
		{
			"nested and included",
			`{"userOperation":` + opJSON + `,"entryPoint":"0x4337084d9e255ff0702461cf8895ce9e3b5ff108","blockNumber":"0xbbb9ae","blockHash":"0x4d7b6e388fd8f308af00129bbf24b290504b1497ea8ea3983bd9c64b20d18f70","transactionHash":"0xff36dc7282af0aa1e52acac363f989fb1492726cf678f717d5cc191d095fbf11"}`,
			NewUserOperationByHash(op, auth, entryPoint, 12302766, blockHash, txHash),
		},
		{
			"inlined and pending",
			opJSON[:len(opJSON)-1] + `,"entryPoint":"0x4337084d9e255ff0702461cf8895ce9e3b5ff108","blockNumber":null,"blockHash":null,"transactionHash":null}`,
			NewUserOperationByHash(op, auth, entryPoint, 0, nil, nil),
		},
		{
			"short 7702 marker",
			`{"userOperation":` + strings.Replace(opJSON, `"factory":null,"factoryData":null`, `"factory":"0x7702","factoryData":"0xc4d66de8"`, 1) + included,
			NewUserOperationByHash(&marked, auth, entryPoint, 12302766, blockHash, txHash),
		},
		{
			"long 7702 marker",
			`{"userOperation":` + strings.Replace(opJSON, `"factory":null,"factoryData":null`, `"factory":"0x7702000000000000000000000000000000000000","factoryData":"0xc4d66de8"`, 1) + included,
			NewUserOperationByHash(&marked, auth, entryPoint, 12302766, blockHash, txHash),
		},
		{
			"factory",
			`{"userOperation":` + strings.Replace(opJSON, `"factory":null,"factoryData":null`, `"factory":"0x13e9ed32155810fdbd067d4522c492d6f68e5944","factoryData":"0x5fbfb9cf"`, 1) + included,
			NewUserOperationByHash(&factored, auth, entryPoint, 12302766, blockHash, txHash),
		},
		{
			"unknown",
			`null`,
			nil,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, MethodGetUserOperationByHash, e.Method)
				require.Equal(t, []any{"0x52ea405e2c022cf590b47bf11ddd3b25c330f452142e17e9a5d3505f76fb9de9"}, e.Params)
				return json.Unmarshal([]byte(tc.result), e.Result)
			}).Once()

			got, err := New(c).GetUserOperationByHash(t.Context(), NewUserOperationHashRequest(hash))
			require.NoError(t, err)
			if tc.want == nil {
				require.Nil(t, got)
				return
			}
			wantJSON, err := newUserOperationJSON(tc.want.Op, tc.want.Authorization, false)
			require.NoError(t, err)
			gotJSON, err := newUserOperationJSON(got.Op, got.Authorization, false)
			require.NoError(t, err)
			require.Equal(t, wantJSON, gotJSON)
			require.Equal(t, sigBytes, got.Authorization.Signature.Bytes())
			require.True(t, tc.want.EntryPoint.Equal(got.EntryPoint))
			require.Equal(t, tc.want.BlockNumber, got.BlockNumber)
			require.Equal(t, tc.want.BlockHash, got.BlockHash)
			require.Equal(t, tc.want.TransactionHash, got.TransactionHash)
			require.Equal(t, tc.want.TransactionHash == nil, got.Pending())
		})
	}
}

func TestPaymasterSignatureSurvivesLookupAndResend(t *testing.T) {
	entryPoint := types.MustNewAddressFromHex("0x433709009B8330FDa32311DF1C2AFA402eD8D009")
	paymasterData := "0x11225555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555555004122e325a297439656"
	byHash := `{"sender":"0x70997970c51812dc3a010c7d01b50e0d17dc79c8","nonce":"0x1","callData":"0xb61d27f6","callGasLimit":"0x186a0","verificationGasLimit":"0x249f0","preVerificationGas":"0xea60","maxFeePerGas":"0x77359400","maxPriorityFeePerGas":"0x3b9aca00","paymaster":"0x888888888888ec68a58ab8094cc1ad20ba3d2402","paymasterVerificationGasLimit":"0x0","paymasterPostOpGasLimit":"0x10","paymasterData":"` + paymasterData + `","signature":"0xdead","entryPoint":"0x433709009b8330fda32311df1c2afa402ed8d009","blockNumber":"0x1","blockHash":"0x4d7b6e388fd8f308af00129bbf24b290504b1497ea8ea3983bd9c64b20d18f70","transactionHash":"0xff36dc7282af0aa1e52acac363f989fb1492726cf678f717d5cc191d095fbf11"}`
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, MethodGetUserOperationByHash, e.Method)
		return json.Unmarshal([]byte(byHash), e.Result)
	}).Once()
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, MethodSendUserOperation, e.Method)
		got, err := json.Marshal(e.Params)
		require.NoError(t, err)
		require.Contains(t, string(got), `"paymasterData":"`+paymasterData+`"`)
		require.Equal(t, 1, strings.Count(string(got), "22e325a297439656"))
		return json.Unmarshal([]byte(`"0x52ea405e2c022cf590b47bf11ddd3b25c330f452142e17e9a5d3505f76fb9de9"`), e.Result)
	}).Once()
	b := New(c)

	found, err := b.GetUserOperationByHash(t.Context(), NewUserOperationHashRequest(types.MustNewHashFromHex("0x52ea405e2c022cf590b47bf11ddd3b25c330f452142e17e9a5d3505f76fb9de9")))
	require.NoError(t, err)
	require.Equal(t, []byte{0x11, 0x22}, found.Op.PaymasterData)
	require.Equal(t, bytes.Repeat([]byte{0x55}, 65), found.Op.PaymasterSignature)
	hash, err := found.Op.HashV09(entryPoint, big.NewInt(84532), nil)
	require.NoError(t, err)
	resigned := *found.Op
	resigned.PaymasterSignature = bytes.Repeat([]byte{0x66}, 65)
	again, err := resigned.HashV09(entryPoint, big.NewInt(84532), nil)
	require.NoError(t, err)
	require.True(t, hash.Equal(again))

	_, err = b.SendUserOperation(t.Context(), NewSendUserOperationRequest(entryPoint, found.Op, nil))
	require.NoError(t, err)
}

func TestGetUserOperationReceipt(t *testing.T) {
	hash := types.MustNewHashFromHex("0x52ea405e2c022cf590b47bf11ddd3b25c330f452142e17e9a5d3505f76fb9de9")
	logJSON := `{"address":"0x4337084d9e255ff0702461cf8895ce9e3b5ff108","topics":["0xbb47ee3e183a558b1a2ff0874b079f3fc5478b7454eacf2bfc5af2ff5878f972"],"data":"0x","blockNumber":"0xbbb9ae","transactionHash":"0xff36dc7282af0aa1e52acac363f989fb1492726cf678f717d5cc191d095fbf11","logIndex":"0x2","removed":false}`
	receiptJSON := `{"transactionHash":"0xff36dc7282af0aa1e52acac363f989fb1492726cf678f717d5cc191d095fbf11","blockHash":"0x4d7b6e388fd8f308af00129bbf24b290504b1497ea8ea3983bd9c64b20d18f70","blockNumber":"0xbbb9ae","status":"0x1","gasUsed":"0x82d4d","effectiveGasPrice":"0x39285","logs":[` + logJSON + `]}`
	for _, tc := range []struct {
		name      string
		result    string
		success   bool
		paymaster *types.Address
		reason    []byte
	}{
		{
			"success without paymaster",
			`{"userOpHash":"0x52ea405e2c022cf590b47bf11ddd3b25c330f452142e17e9a5d3505f76fb9de9","entryPoint":"0x4337084d9e255ff0702461cf8895ce9e3b5ff108","sender":"0x70997970c51812dc3a010c7d01b50e0d17dc79c8","nonce":"0x1","paymaster":"0x0000000000000000000000000000000000000000","actualGasCost":"0x349a9e8f98","actualGasUsed":"0x650a8","success":true,"reason":"0x","logs":[` + logJSON + `],"receipt":` + receiptJSON + `}`,
			true,
			nil,
			[]byte{},
		},
		{
			"reverted with paymaster and reason",
			`{"userOpHash":"0x52ea405e2c022cf590b47bf11ddd3b25c330f452142e17e9a5d3505f76fb9de9","entryPoint":"0x4337084d9e255ff0702461cf8895ce9e3b5ff108","sender":"0x70997970c51812dc3a010c7d01b50e0d17dc79c8","nonce":"0x1","paymaster":"0x888888888888ec68a58ab8094cc1ad20ba3d2402","actualGasCost":"0x349a9e8f98","actualGasUsed":"0x650a8","success":false,"reason":"0xdeadbeef","logs":[` + logJSON + `],"receipt":` + receiptJSON + `}`,
			false,
			types.MustNewAddressFromHex("0x888888888888Ec68A58AB8094Cc1AD20Ba3D2402"),
			[]byte{0xde, 0xad, 0xbe, 0xef},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, MethodGetUserOperationReceipt, e.Method)
				require.Equal(t, []any{"0x52ea405e2c022cf590b47bf11ddd3b25c330f452142e17e9a5d3505f76fb9de9"}, e.Params)
				return json.Unmarshal([]byte(tc.result), e.Result)
			}).Once()

			got, err := New(c).GetUserOperationReceipt(t.Context(), NewUserOperationHashRequest(hash))
			require.NoError(t, err)
			require.True(t, hash.Equal(got.UserOpHash))
			require.Equal(t, "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108", got.EntryPoint.String())
			require.Equal(t, "0x70997970C51812dc3A010C7d01b50e0d17dc79C8", got.Sender.String())
			require.Equal(t, "1", got.Nonce.String())
			require.Equal(t, tc.paymaster, got.Paymaster)
			require.Equal(t, "225932382104", got.ActualGasCost.String())
			require.Equal(t, "413864", got.ActualGasUsed.String())
			require.Equal(t, tc.success, got.Success)
			require.Equal(t, tc.reason, got.Reason)
			require.Len(t, got.Logs, 1)
			require.Equal(t, uint64(2), got.Logs[0].LogIndex)
			require.Equal(t, "0xff36dc7282af0aa1e52acac363f989fb1492726cf678f717d5cc191d095fbf11", got.Receipt.TxHash.String())
			require.Equal(t, uint64(12302766), got.Receipt.BlockNumber)
			require.True(t, got.Receipt.Status)
			require.Equal(t, uint64(535885), got.Receipt.GasUsed)
		})
	}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		return json.Unmarshal([]byte(`null`), e.Result)
	}).Once()
	pending, err := New(c).GetUserOperationReceipt(t.Context(), NewUserOperationHashRequest(hash))
	require.NoError(t, err)
	require.Nil(t, pending)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		return json.Unmarshal([]byte(`{"userOpHash":"0x1111111111111111111111111111111111111111111111111111111111111111","entryPoint":"0x4337084d9e255ff0702461cf8895ce9e3b5ff108","sender":"0x70997970c51812dc3a010c7d01b50e0d17dc79c8","nonce":"0x1","paymaster":"0x0000000000000000000000000000000000000000","actualGasCost":"0x349a9e8f98","actualGasUsed":"0x650a8","success":true,"reason":"0x","logs":[],"receipt":`+receiptJSON+`}`), e.Result)
	}).Once()
	other, err := New(c).GetUserOperationReceipt(t.Context(), NewUserOperationHashRequest(hash))
	require.ErrorIs(t, err, ErrReceiptHashMismatch)
	require.EqualError(t, err, "erc7769: getUserOperationReceipt: receipt is for a different user operation: got 0x1111111111111111111111111111111111111111111111111111111111111111, want 0x52ea405e2c022cf590b47bf11ddd3b25c330f452142e17e9a5d3505f76fb9de9")
	require.Nil(t, other)
}

func TestUserOperationReceiptMatchesBundleEvent(t *testing.T) {
	hash := types.MustNewHashFromHex("0x52ea405e2c022cf590b47bf11ddd3b25c330f452142e17e9a5d3505f76fb9de9")
	data := "0x00000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000349a9e8f9800000000000000000000000000000000000000000000000000000000000650a8"
	event := `{"address":"0x4337084d9e255ff0702461cf8895ce9e3b5ff108","topics":["0x49628fd1471006c1482da88028e9ce4dbb080b815c9b0344d39e5a8e6ec1419f","0x52ea405e2c022cf590b47bf11ddd3b25c330f452142e17e9a5d3505f76fb9de9","0x00000000000000000000000070997970c51812dc3a010c7d01b50e0d17dc79c8","0x0000000000000000000000000000000000000000000000000000000000000000"],"data":"` + data + `","blockNumber":"0xbbb9ae","transactionHash":"0xff36dc7282af0aa1e52acac363f989fb1492726cf678f717d5cc191d095fbf11","logIndex":"0x3","removed":false}`
	otherOp := strings.Replace(strings.Replace(event, "0x52ea405e2c022cf590b47bf11ddd3b25c330f452142e17e9a5d3505f76fb9de9", "0x1111111111111111111111111111111111111111111111111111111111111111", 1), "0000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000349a9e8f98", "0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000349a9e8f98", 1)
	otherContract := strings.Replace(strings.Replace(event, `"address":"0x4337084d9e255ff0702461cf8895ce9e3b5ff108"`, `"address":"0x2222222222222222222222222222222222222222"`, 1), `"data":"`+data+`"`, `"data":"0xdead"`, 1)

	for _, tc := range []struct {
		name string
		logs string
		want string
	}{
		{"agreeing event", event, ""},
		{"no event", ``, ""},
		{"event of another op", otherOp, ""},
		{"same topic from another contract", otherContract, ""},
		{"op failed inside a successful bundle", strings.Replace(event, data[:130], data[:129]+"0", 1), "erc7769: getUserOperationReceipt: success is true but UserOperationEvent says false"},
		{"sender differs", strings.Replace(event, "70997970c51812dc3a010c7d01b50e0d17dc79c8", "3c44cdddb6a900fa2b585dd299e03d12fa4293bc", 1), "erc7769: getUserOperationReceipt: sender is 0x70997970C51812dc3A010C7d01b50e0d17dc79C8 but UserOperationEvent says 0x3C44CdDdB6a900fa2b585dd299e03d12FA4293BC"},
		{"nonce differs", strings.Replace(event, data[:66], data[:65]+"2", 1), "erc7769: getUserOperationReceipt: nonce is 1 but UserOperationEvent says 2"},
		{"actualGasCost differs", strings.Replace(event, "349a9e8f98", "349a9e8f99", 1), "erc7769: getUserOperationReceipt: actualGasCost is 225932382104 but UserOperationEvent says 225932382105"},
		{"actualGasUsed differs", strings.Replace(event, "650a8", "650a9", 1), "erc7769: getUserOperationReceipt: actualGasUsed is 413864 but UserOperationEvent says 413865"},
		{"paymaster differs", strings.Replace(event, "0x0000000000000000000000000000000000000000000000000000000000000000", "0x000000000000000000000000888888888888ec68a58ab8094cc1ad20ba3d2402", 1), "erc7769: getUserOperationReceipt: paymaster is <nil> but UserOperationEvent says 0x888888888888Ec68A58AB8094Cc1AD20Ba3D2402"},
		{"removed event", strings.Replace(event, `"removed":false`, `"removed":true`, 1), "erc7769: getUserOperationReceipt: receipt.logs[0]: UserOperationEvent is removed"},
		{"duplicate event", event + "," + strings.Replace(event, `"logIndex":"0x3"`, `"logIndex":"0x4"`, 1), "erc7769: getUserOperationReceipt: receipt.logs[1]: duplicate UserOperationEvent"},
		{"broken event from the entry point", strings.Replace(event, `"data":"`+data+`"`, `"data":"0xdead"`, 1), "erc7769: getUserOperationReceipt: receipt.logs[0]: erc4337: extractUserOperationEvents: logs[0]: "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := `{"userOpHash":"0x52ea405e2c022cf590b47bf11ddd3b25c330f452142e17e9a5d3505f76fb9de9","entryPoint":"0x4337084d9e255ff0702461cf8895ce9e3b5ff108","sender":"0x70997970c51812dc3a010c7d01b50e0d17dc79c8","nonce":"0x1","paymaster":"0x0000000000000000000000000000000000000000","actualGasCost":"0x349a9e8f98","actualGasUsed":"0x650a8","success":true,"reason":"0x","logs":[],"receipt":{"transactionHash":"0xff36dc7282af0aa1e52acac363f989fb1492726cf678f717d5cc191d095fbf11","blockHash":"0x4d7b6e388fd8f308af00129bbf24b290504b1497ea8ea3983bd9c64b20d18f70","blockNumber":"0xbbb9ae","status":"0x1","gasUsed":"0x82d4d","effectiveGasPrice":"0x39285","logs":[` + tc.logs + `]}}`
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				return json.Unmarshal([]byte(result), e.Result)
			}).Once()

			got, err := New(c).GetUserOperationReceipt(t.Context(), NewUserOperationHashRequest(hash))
			if tc.want == "" {
				require.NoError(t, err)
				require.True(t, got.Success)
				return
			}
			require.Nil(t, got)
			require.ErrorContains(t, err, tc.want)
		})
	}
}

func TestSupportedEntryPointsAndChainID(t *testing.T) {
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, MethodSupportedEntryPoints, e.Method)
		require.Equal(t, []any{}, e.Params)
		return json.Unmarshal([]byte(`["0x4337084d9e255ff0702461cf8895ce9e3b5ff108","0x0000000071727De22E5E9d8BAf0edAc6f37da032"]`), e.Result)
	}).Once()
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHChainID, e.Method)
		return json.Unmarshal([]byte(`"0xaa36a7"`), e.Result)
	}).Once()

	b := New(c)
	entryPoints, err := b.SupportedEntryPoints(t.Context())
	require.NoError(t, err)
	require.Len(t, entryPoints, 2)
	require.Equal(t, "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108", entryPoints[0].String())
	require.Equal(t, "0x0000000071727De22E5E9d8BAf0edAc6f37da032", entryPoints[1].String())
	chainID, err := b.ChainID(t.Context())
	require.NoError(t, err)
	require.Equal(t, int64(11155111), chainID.Int64())
}

func TestBundlerErrorsAreMapped(t *testing.T) {
	entryPoint := types.MustNewAddressFromHex("0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108")
	op := erc4337.UserOperation{
		Sender:               types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8"),
		Nonce:                big.NewInt(0),
		CallGasLimit:         big.NewInt(1),
		VerificationGasLimit: big.NewInt(1),
		PreVerificationGas:   big.NewInt(1),
		MaxFeePerGas:         big.NewInt(1),
		MaxPriorityFeePerGas: big.NewInt(1),
		Signature:            []byte{0x01},
	}
	for _, tc := range []struct {
		name      string
		err       error
		sentinels []error
		message   string
	}{
		{
			"AA21 from simulateValidation",
			&rpc.ResponseError{Code: -32500, Message: "AA21 didn't pay prefund"},
			[]error{ErrRejectedByEntryPoint, erc4337.ErrFailedOp, erc4337.ErrPrefundNotPaid},
			`erc7769: sendUserOperation: rejected by entry point validation: failed op: AA21 didn't pay prefund: "AA21 didn't pay prefund": rpc error -32500: AA21 didn't pay prefund`,
		},
		{
			"unknown AA reason",
			&rpc.ResponseError{Code: -32500, Message: "validation failed"},
			[]error{ErrRejectedByEntryPoint, erc4337.ErrFailedOp},
			`erc7769: sendUserOperation: rejected by entry point validation: failed op: "validation failed": rpc error -32500: validation failed`,
		},
		{
			"paymaster with data",
			&rpc.ResponseError{Code: -32501, Message: "paymaster rejected", Data: []byte(`{"paymaster":"0x888888888888ec68a58ab8094cc1ad20ba3d2402"}`)},
			[]error{ErrRejectedByPaymaster},
			`erc7769: sendUserOperation: rejected by paymaster validation: rpc error -32501: paymaster rejected: {"paymaster":"0x888888888888ec68a58ab8094cc1ad20ba3d2402"}`,
		},
		{"invalid fields", &rpc.ResponseError{Code: -32602, Message: "bad"}, []error{ErrInvalidFields}, "erc7769: sendUserOperation: invalid user operation fields: rpc error -32602: bad"},
		{"opcode", &rpc.ResponseError{Code: -32502, Message: "bad"}, []error{ErrOpcodeViolation}, "erc7769: sendUserOperation: ERC-7562 opcode rule violation: rpc error -32502: bad"},
		{"time range", &rpc.ResponseError{Code: -32503, Message: "bad"}, []error{ErrOutOfTimeRange}, "erc7769: sendUserOperation: user operation out of time range: rpc error -32503: bad"},
		{"throttled", &rpc.ResponseError{Code: -32504, Message: "bad"}, []error{ErrThrottled}, "erc7769: sendUserOperation: entity throttled or banned: rpc error -32504: bad"},
		{"stake", &rpc.ResponseError{Code: -32505, Message: "bad"}, []error{ErrStakeTooLow}, "erc7769: sendUserOperation: stake or unstake delay too low: rpc error -32505: bad"},
		{"signature", &rpc.ResponseError{Code: -32507, Message: "bad"}, []error{ErrSignatureCheckFailed}, "erc7769: sendUserOperation: signature check failed: rpc error -32507: bad"},
		{"paymaster balance", &rpc.ResponseError{Code: -32508, Message: "bad"}, []error{ErrPaymasterBalanceExhausted}, "erc7769: sendUserOperation: paymaster balance cannot cover pending user operations: rpc error -32508: bad"},
		{"execution reverted", &rpc.ResponseError{Code: -32521, Message: "bad"}, []error{ErrExecutionReverted}, "erc7769: sendUserOperation: user operation execution reverted: rpc error -32521: bad"},
		{"unmapped code", &rpc.ResponseError{Code: -32000, Message: "bad"}, nil, "erc7769: sendUserOperation: rpc error -32000: bad"},
		{"transport", errors.New("dial tcp: refused"), nil, "erc7769: sendUserOperation: dial tcp: refused"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(tc.err).Once()

			hash, err := New(c).SendUserOperation(t.Context(), NewSendUserOperationRequest(entryPoint, &op, nil))
			require.Nil(t, hash)
			require.ErrorIs(t, err, tc.err)
			for _, sentinel := range tc.sentinels {
				require.ErrorIs(t, err, sentinel)
			}
			require.EqualError(t, err, tc.message)
		})
	}

	var typedNil *rpc.ResponseError
	require.NoError(t, MapError(typedNil))
	require.NoError(t, MapError(nil))
}

func TestBundlerRejectsInvalidRequestsAndResponses(t *testing.T) {
	b := New(mocks.NewClient(t))
	hash, err := b.SendUserOperation(t.Context(), NewSendUserOperationRequest(nil, nil, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc7769: sendUserOperation: invalid request: entry point is nil or zero")
	require.Nil(t, hash)
	estimate, err := b.EstimateUserOperationGas(t.Context(), NewEstimateUserOperationGasRequest(nil, nil, nil, nil))
	require.EqualError(t, err, "erc7769: estimateUserOperationGas: invalid request: entry point is nil or zero")
	require.Nil(t, estimate)
	byHash, err := b.GetUserOperationByHash(t.Context(), NewUserOperationHashRequest(nil))
	require.EqualError(t, err, "erc7769: getUserOperationByHash: invalid request: hash is nil")
	require.Nil(t, byHash)
	receipt, err := b.GetUserOperationReceipt(t.Context(), NewUserOperationHashRequest(nil))
	require.EqualError(t, err, "erc7769: getUserOperationReceipt: invalid request: hash is nil")
	require.Nil(t, receipt)

	hashReq := NewUserOperationHashRequest(types.MustNewHashFromHex("0x52ea405e2c022cf590b47bf11ddd3b25c330f452142e17e9a5d3505f76fb9de9"))
	for _, tc := range []struct {
		name   string
		result string
		call   func(b *Bundler) error
		want   string
	}{
		{
			"short userOpHash",
			`"0x1234"`,
			func(b *Bundler) error {
				op := erc4337.UserOperation{
					Sender:               types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8"),
					Nonce:                big.NewInt(0),
					CallGasLimit:         big.NewInt(1),
					VerificationGasLimit: big.NewInt(1),
					PreVerificationGas:   big.NewInt(1),
					MaxFeePerGas:         big.NewInt(1),
					MaxPriorityFeePerGas: big.NewInt(1),
					Signature:            []byte{0x01},
				}
				_, err := b.SendUserOperation(t.Context(), NewSendUserOperationRequest(erc4337.DefaultEntryPointV08, &op, nil))
				return err
			},
			"erc7769: sendUserOperation: userOpHash:",
		},
		{
			"estimate missing callGasLimit",
			`{"preVerificationGas":"0x1","verificationGasLimit":"0x2"}`,
			func(b *Bundler) error {
				op := erc4337.UserOperation{Sender: types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8"), Nonce: big.NewInt(0)}
				_, err := b.EstimateUserOperationGas(t.Context(), NewEstimateUserOperationGasRequest(erc4337.DefaultEntryPointV08, &op, nil, nil))
				return err
			},
			"erc7769: estimateUserOperationGas: callGasLimit:",
		},
		{
			"byHash bad sender",
			`{"sender":"0x01","nonce":"0x0","callData":"0x","signature":"0x","entryPoint":"0x4337084d9e255ff0702461cf8895ce9e3b5ff108"}`,
			func(b *Bundler) error {
				_, err := b.GetUserOperationByHash(t.Context(), hashReq)
				return err
			},
			"erc7769: getUserOperationByHash: sender:",
		},
		{
			"byHash yParity out of range",
			`{"sender":"0x70997970c51812dc3a010c7d01b50e0d17dc79c8","nonce":"0x0","callData":"0x","signature":"0x","eip7702Auth":{"chainId":"0x1","address":"0x4cd241e8d1510e30b2076397afc7508ae59c66c9","nonce":"0x0","yParity":"0x2","r":"0x1","s":"0x1"},"entryPoint":"0x4337084d9e255ff0702461cf8895ce9e3b5ff108"}`,
			func(b *Bundler) error {
				_, err := b.GetUserOperationByHash(t.Context(), hashReq)
				return err
			},
			"erc7769: getUserOperationByHash: eip7702Auth: signature out of range",
		},
		{
			"receipt without bundle receipt",
			`{"userOpHash":"0x52ea405e2c022cf590b47bf11ddd3b25c330f452142e17e9a5d3505f76fb9de9","entryPoint":"0x4337084d9e255ff0702461cf8895ce9e3b5ff108","sender":"0x70997970c51812dc3a010c7d01b50e0d17dc79c8","nonce":"0x1","actualGasCost":"0x1","actualGasUsed":"0x1","success":true,"logs":[]}`,
			func(b *Bundler) error {
				_, err := b.GetUserOperationReceipt(t.Context(), hashReq)
				return err
			},
			"erc7769: getUserOperationReceipt: receipt is missing",
		},
		{
			"bad entry point list",
			`["0x01"]`,
			func(b *Bundler) error {
				_, err := b.SupportedEntryPoints(t.Context())
				return err
			},
			"erc7769: supportedEntryPoints: [0]:",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				return json.Unmarshal([]byte(tc.result), e.Result)
			}).Once()

			err := tc.call(New(c))
			require.Error(t, err)
			require.ErrorContains(t, err, tc.want)
		})
	}
}

func TestBundlerRejectsMalformedFields(t *testing.T) {
	hashReq := NewUserOperationHashRequest(types.MustNewHashFromHex("0x52ea405e2c022cf590b47bf11ddd3b25c330f452142e17e9a5d3505f76fb9de9"))
	estimateOp := erc4337.UserOperation{Sender: types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8"), Nonce: big.NewInt(0)}
	estimate := `{"preVerificationGas":"0x1","verificationGasLimit":"0x2","callGasLimit":"0x3","paymasterVerificationGasLimit":"0x4","paymasterPostOpGasLimit":"0x5"}`
	byHash := `{"sender":"0x70997970c51812dc3a010c7d01b50e0d17dc79c8","nonce":"0x0","factory":"0x7702000000000000000000000000000000000000","factoryData":"0x","callData":"0x","callGasLimit":"0x1","paymaster":"0x888888888888ec68a58ab8094cc1ad20ba3d2402","paymasterData":"0x","signature":"0x","eip7702Auth":{"chainId":"0x1","address":"0x4cd241e8d1510e30b2076397afc7508ae59c66c9","nonce":"0x0","yParity":"0x1","r":"0x1","s":"0x2"},"entryPoint":"0x4337084d9e255ff0702461cf8895ce9e3b5ff108","blockNumber":"0x1","blockHash":"0x4d7b6e388fd8f308af00129bbf24b290504b1497ea8ea3983bd9c64b20d18f70","transactionHash":"0xff36dc7282af0aa1e52acac363f989fb1492726cf678f717d5cc191d095fbf11"}`
	receipt := `{"userOpHash":"0x52ea405e2c022cf590b47bf11ddd3b25c330f452142e17e9a5d3505f76fb9de9","entryPoint":"0x4337084d9e255ff0702461cf8895ce9e3b5ff108","sender":"0x70997970c51812dc3a010c7d01b50e0d17dc79c8","nonce":"0x1","paymaster":"0x888888888888ec68a58ab8094cc1ad20ba3d2402","actualGasCost":"0x1","actualGasUsed":"0x1","success":true,"reason":"0x","logs":[{"address":"0x4337084d9e255ff0702461cf8895ce9e3b5ff108","topics":[],"data":"0x","blockNumber":"0x1","transactionHash":"0xff36dc7282af0aa1e52acac363f989fb1492726cf678f717d5cc191d095fbf11","logIndex":"0x0"}],"receipt":{"transactionHash":"0xff36dc7282af0aa1e52acac363f989fb1492726cf678f717d5cc191d095fbf11","blockHash":"0x4d7b6e388fd8f308af00129bbf24b290504b1497ea8ea3983bd9c64b20d18f70","blockNumber":"0x1","status":"0x1","gasUsed":"0x1"}}`

	for _, tc := range []struct {
		method string
		result string
		want   string
	}{
		{MethodEstimateUserOperationGas, strings.Replace(estimate, `"preVerificationGas":"0x1"`, `"preVerificationGas":"0xzz"`, 1), "erc7769: estimateUserOperationGas: preVerificationGas:"},
		{MethodEstimateUserOperationGas, strings.Replace(estimate, `"verificationGasLimit":"0x2"`, `"verificationGasLimit":"0xzz"`, 1), "erc7769: estimateUserOperationGas: verificationGasLimit:"},
		{MethodEstimateUserOperationGas, strings.Replace(estimate, `"paymasterVerificationGasLimit":"0x4"`, `"paymasterVerificationGasLimit":"0xzz"`, 1), "erc7769: estimateUserOperationGas: paymasterVerificationGasLimit:"},
		{MethodEstimateUserOperationGas, strings.Replace(estimate, `"paymasterPostOpGasLimit":"0x5"`, `"paymasterPostOpGasLimit":"0xzz"`, 1), "erc7769: estimateUserOperationGas: paymasterPostOpGasLimit:"},
		{MethodEstimateUserOperationGas, `{"preVerificationGas":1}`, "erc7769: estimateUserOperationGas:"},
		{MethodEstimateUserOperationGas, strings.Replace(estimate, `"preVerificationGas":"0x1"`, `"preVerificationGas":"0x1000000000000000000000000000000"`, 1), "erc7769: estimateUserOperationGas: preVerificationGas 1329227995784915872903807060280344576 exceeds uint120, which EntryPoint rejects (AA94)"},
		{MethodEstimateUserOperationGas, strings.Replace(estimate, `"verificationGasLimit":"0x2"`, `"verificationGasLimit":"0x1000000000000000000000000000000"`, 1), "erc7769: estimateUserOperationGas: verificationGasLimit 1329227995784915872903807060280344576 exceeds uint120, which EntryPoint rejects (AA94)"},
		{MethodEstimateUserOperationGas, strings.Replace(estimate, `"callGasLimit":"0x3"`, `"callGasLimit":"0x1000000000000000000000000000000"`, 1), "erc7769: estimateUserOperationGas: callGasLimit 1329227995784915872903807060280344576 exceeds uint120, which EntryPoint rejects (AA94)"},
		{MethodEstimateUserOperationGas, strings.Replace(estimate, `"paymasterVerificationGasLimit":"0x4"`, `"paymasterVerificationGasLimit":"0x1000000000000000000000000000000"`, 1), "erc7769: estimateUserOperationGas: paymasterVerificationGasLimit 1329227995784915872903807060280344576 exceeds uint120, which EntryPoint rejects (AA94)"},
		{MethodEstimateUserOperationGas, strings.Replace(estimate, `"paymasterPostOpGasLimit":"0x5"`, `"paymasterPostOpGasLimit":"0x1000000000000000000000000000000"`, 1), "erc7769: estimateUserOperationGas: paymasterPostOpGasLimit 1329227995784915872903807060280344576 exceeds uint120, which EntryPoint rejects (AA94)"},
		{MethodEstimateUserOperationGas, `{"preVerificationGas":"0xffffffffffffffffffffffffffffff","verificationGasLimit":"0xffffffffffffffffffffffffffffff","callGasLimit":"0xffffffffffffffffffffffffffffff","paymasterVerificationGasLimit":"0xffffffffffffffffffffffffffffff","paymasterPostOpGasLimit":"0xffffffffffffffffffffffffffffff"}`, ""},
		{MethodGetUserOperationByHash, byHash, ""},
		{MethodGetUserOperationByHash, strings.Replace(byHash, `"nonce":"0x0","factory"`, `"nonce":"0xzz","factory"`, 1), "erc7769: getUserOperationByHash: nonce:"},
		{MethodGetUserOperationByHash, strings.Replace(byHash, `"callData":"0x"`, `"callData":"0xz"`, 1), "erc7769: getUserOperationByHash: callData:"},
		{MethodGetUserOperationByHash, strings.Replace(byHash, `"signature":"0x"`, `"signature":"0xz"`, 1), "erc7769: getUserOperationByHash: signature:"},
		{MethodGetUserOperationByHash, strings.Replace(byHash, `"factory":"0x7702000000000000000000000000000000000000"`, `"factory":"0x77"`, 1), "erc7769: getUserOperationByHash: factory:"},
		{MethodGetUserOperationByHash, strings.Replace(byHash, `"factoryData":"0x"`, `"factoryData":"0xz"`, 1), "erc7769: getUserOperationByHash: factoryData:"},
		{MethodGetUserOperationByHash, strings.Replace(byHash, `"paymaster":"0x888888888888ec68a58ab8094cc1ad20ba3d2402"`, `"paymaster":"0x88"`, 1), "erc7769: getUserOperationByHash: paymaster:"},
		{MethodGetUserOperationByHash, strings.Replace(byHash, `"paymasterData":"0x"`, `"paymasterData":"0xz"`, 1), "erc7769: getUserOperationByHash: paymasterData:"},
		{MethodGetUserOperationByHash, strings.Replace(byHash, `"callGasLimit":"0x1"`, `"callGasLimit":"0xzz"`, 1), "erc7769: getUserOperationByHash: callGasLimit:"},
		{MethodGetUserOperationByHash, strings.Replace(byHash, `"chainId":"0x1"`, `"chainId":"0xzz"`, 1), "erc7769: getUserOperationByHash: eip7702Auth: chainId:"},
		{MethodGetUserOperationByHash, strings.Replace(byHash, `"address":"0x4cd241e8d1510e30b2076397afc7508ae59c66c9"`, `"address":"0x4c"`, 1), "erc7769: getUserOperationByHash: eip7702Auth: address:"},
		{MethodGetUserOperationByHash, strings.Replace(byHash, `"nonce":"0x0","yParity"`, `"nonce":"0xzz","yParity"`, 1), "erc7769: getUserOperationByHash: eip7702Auth: nonce:"},
		{MethodGetUserOperationByHash, strings.Replace(byHash, `"yParity":"0x1"`, `"yParity":"0xzz"`, 1), "erc7769: getUserOperationByHash: eip7702Auth: yParity:"},
		{MethodGetUserOperationByHash, strings.Replace(byHash, `"r":"0x1"`, `"r":"0xzz"`, 1), "erc7769: getUserOperationByHash: eip7702Auth: r:"},
		{MethodGetUserOperationByHash, strings.Replace(byHash, `"s":"0x2"`, `"s":"0xzz"`, 1), "erc7769: getUserOperationByHash: eip7702Auth: s:"},
		{MethodGetUserOperationByHash, strings.Replace(byHash, `"r":"0x1"`, `"r":"0x0"`, 1), "erc7769: getUserOperationByHash: eip7702Auth: types:"},
		{MethodGetUserOperationByHash, strings.Replace(byHash, `"entryPoint":"0x4337084d9e255ff0702461cf8895ce9e3b5ff108"`, `"entryPoint":"0x43"`, 1), "erc7769: getUserOperationByHash: entryPoint:"},
		{MethodGetUserOperationByHash, strings.Replace(byHash, `"transactionHash":"0xff36dc7282af0aa1e52acac363f989fb1492726cf678f717d5cc191d095fbf11"`, `"transactionHash":"0xff"`, 1), "erc7769: getUserOperationByHash: transactionHash:"},
		{MethodGetUserOperationByHash, strings.Replace(byHash, `"blockHash":"0x4d7b6e388fd8f308af00129bbf24b290504b1497ea8ea3983bd9c64b20d18f70"`, `"blockHash":"0x4d"`, 1), "erc7769: getUserOperationByHash: blockHash:"},
		{MethodGetUserOperationByHash, strings.Replace(byHash, `"blockHash":"0x4d7b6e388fd8f308af00129bbf24b290504b1497ea8ea3983bd9c64b20d18f70"`, `"blockHash":null`, 1), `erc7769: getUserOperationByHash: transactionHash "0xff36dc7282af0aa1e52acac363f989fb1492726cf678f717d5cc191d095fbf11", blockHash "" and blockNumber "0x1" must be all set or all null`},
		{MethodGetUserOperationByHash, strings.Replace(strings.Replace(byHash, `"transactionHash":"0xff36dc7282af0aa1e52acac363f989fb1492726cf678f717d5cc191d095fbf11"`, `"transactionHash":null`, 1), `"blockNumber":"0x1"`, `"blockNumber":null`, 1), `erc7769: getUserOperationByHash: transactionHash "", blockHash "0x4d7b6e388fd8f308af00129bbf24b290504b1497ea8ea3983bd9c64b20d18f70" and blockNumber "" must be all set or all null`},
		{MethodGetUserOperationByHash, strings.Replace(strings.Replace(byHash, `"transactionHash":"0xff36dc7282af0aa1e52acac363f989fb1492726cf678f717d5cc191d095fbf11"`, `"transactionHash":null`, 1), `"blockHash":"0x4d7b6e388fd8f308af00129bbf24b290504b1497ea8ea3983bd9c64b20d18f70"`, `"blockHash":null`, 1), `erc7769: getUserOperationByHash: transactionHash "", blockHash "" and blockNumber "0x1" must be all set or all null`},
		{MethodGetUserOperationByHash, strings.Replace(strings.Replace(strings.Replace(byHash, `"transactionHash":"0xff36dc7282af0aa1e52acac363f989fb1492726cf678f717d5cc191d095fbf11"`, `"transactionHash":null`, 1), `"blockHash":"0x4d7b6e388fd8f308af00129bbf24b290504b1497ea8ea3983bd9c64b20d18f70"`, `"blockHash":null`, 1), `"blockNumber":"0x1"`, `"blockNumber":null`, 1), ""},
		{MethodGetUserOperationByHash, strings.Replace(byHash, `"blockNumber":"0x1"`, `"blockNumber":"0xzz"`, 1), "erc7769: getUserOperationByHash: blockNumber:"},
		{MethodGetUserOperationReceipt, receipt, ""},
		{MethodGetUserOperationReceipt, strings.Replace(receipt, `"userOpHash":"0x52ea405e2c022cf590b47bf11ddd3b25c330f452142e17e9a5d3505f76fb9de9"`, `"userOpHash":"0x52"`, 1), "erc7769: getUserOperationReceipt: userOpHash:"},
		{MethodGetUserOperationReceipt, strings.Replace(receipt, `"entryPoint":"0x4337084d9e255ff0702461cf8895ce9e3b5ff108"`, `"entryPoint":"0x43"`, 1), "erc7769: getUserOperationReceipt: entryPoint:"},
		{MethodGetUserOperationReceipt, strings.Replace(receipt, `"sender":"0x70997970c51812dc3a010c7d01b50e0d17dc79c8"`, `"sender":"0x70"`, 1), "erc7769: getUserOperationReceipt: sender:"},
		{MethodGetUserOperationReceipt, strings.Replace(receipt, `"nonce":"0x1"`, `"nonce":"0xzz"`, 1), "erc7769: getUserOperationReceipt: nonce:"},
		{MethodGetUserOperationReceipt, strings.Replace(receipt, `"paymaster":"0x888888888888ec68a58ab8094cc1ad20ba3d2402"`, `"paymaster":"0x88"`, 1), "erc7769: getUserOperationReceipt: paymaster:"},
		{MethodGetUserOperationReceipt, strings.Replace(receipt, `"actualGasCost":"0x1"`, `"actualGasCost":"0xzz"`, 1), "erc7769: getUserOperationReceipt: actualGasCost:"},
		{MethodGetUserOperationReceipt, strings.Replace(receipt, `"actualGasUsed":"0x1"`, `"actualGasUsed":"0xzz"`, 1), "erc7769: getUserOperationReceipt: actualGasUsed:"},
		{MethodGetUserOperationReceipt, strings.Replace(receipt, `"success":true,`, ``, 1), "erc7769: getUserOperationReceipt: success is missing"},
		{MethodGetUserOperationReceipt, strings.Replace(receipt, `"success":true,`, `"success":null,`, 1), "erc7769: getUserOperationReceipt: success is missing"},
		{MethodGetUserOperationReceipt, strings.Replace(receipt, `"reason":"0x"`, `"reason":"0xz"`, 1), "erc7769: getUserOperationReceipt: reason:"},
		{MethodGetUserOperationReceipt, strings.Replace(receipt, `"logs":[{"address":"0x4337084d9e255ff0702461cf8895ce9e3b5ff108"`, `"logs":[{"address":"0x43"`, 1), "core: log: address: "},
		{MethodGetUserOperationReceipt, strings.Replace(receipt, `"status":"0x1"`, `"status":"0x2"`, 1), "core: receipt: status 0x2 is neither 0x0 nor 0x1"},
		{MethodGetUserOperationReceipt, strings.Replace(receipt, `"status":"0x1"`, `"status":"0x0"`, 1), "erc7769: getUserOperationReceipt: success is true but the bundle transaction failed"},
		{MethodGetUserOperationReceipt, strings.Replace(strings.Replace(receipt, `"status":"0x1"`, `"status":"0x0"`, 1), `"success":true,`, `"success":false,`, 1), ""},
		{MethodGetUserOperationReceipt, strings.Replace(receipt, `"success":true,`, `"success":false,`, 1), ""},
		{MethodGetUserOperationReceipt, strings.Replace(receipt, `"transactionHash":"0xff36dc7282af0aa1e52acac363f989fb1492726cf678f717d5cc191d095fbf11","logIndex"`, `"transactionHash":"0x1111111111111111111111111111111111111111111111111111111111111111","logIndex"`, 1), "erc7769: getUserOperationReceipt: logs[0]: transactionHash 0x1111111111111111111111111111111111111111111111111111111111111111, want 0xff36dc7282af0aa1e52acac363f989fb1492726cf678f717d5cc191d095fbf11"},
		{MethodGetUserOperationReceipt, strings.Replace(receipt, `"blockNumber":"0x1","transactionHash"`, `"blockNumber":"0x2","transactionHash"`, 1), "erc7769: getUserOperationReceipt: logs[0]: blockNumber 2, want 1"},
		{MethodGetUserOperationReceipt, strings.Replace(receipt, `"logIndex":"0x0"}`, `"logIndex":"0x0","blockHash":"0x1111111111111111111111111111111111111111111111111111111111111111"}`, 1), "erc7769: getUserOperationReceipt: logs[0]: blockHash 0x1111111111111111111111111111111111111111111111111111111111111111, want 0x4d7b6e388fd8f308af00129bbf24b290504b1497ea8ea3983bd9c64b20d18f70"},
		{rpc.MethodETHChainID, `"0xzz"`, "erc7769: chainId:"},
	} {
		t.Run(tc.method+" "+tc.want, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, tc.method, e.Method)
				return json.Unmarshal([]byte(tc.result), e.Result)
			}).Once()

			var err error
			b := New(c)
			switch tc.method {
			case MethodEstimateUserOperationGas:
				_, err = b.EstimateUserOperationGas(t.Context(), NewEstimateUserOperationGasRequest(erc4337.DefaultEntryPointV08, &estimateOp, nil, nil))
			case MethodGetUserOperationByHash:
				_, err = b.GetUserOperationByHash(t.Context(), hashReq)
			case MethodGetUserOperationReceipt:
				_, err = b.GetUserOperationReceipt(t.Context(), hashReq)
			case rpc.MethodETHChainID:
				_, err = b.ChainID(t.Context())
			}
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tc.want)
		})
	}
}
