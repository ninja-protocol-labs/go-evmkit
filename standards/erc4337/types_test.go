package erc4337

import (
	"bytes"
	"math"
	"math/big"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestConstants(t *testing.T) {
	require.Equal(t, "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108", DefaultEntryPointV08().String())
	require.Equal(t, "0x7702000000000000000000000000000000000000", EIP7702Marker().String())
	require.Equal(t, "0x29a0bca4af4be3421398da00295e58e6d7de38cb492214754cb6a47507dd6f8e", PackedUserOperationTypehash().String())
	require.Equal(t, PackedUserOperationTypehash(), packedUserOperationTypes.TypeHash(primaryType))
}

func TestValidate(t *testing.T) {
	tooWide := new(big.Int).Lsh(big.NewInt(1), MaxGasValueBits)
	tests := []struct {
		name   string
		mutate func(u *UserOperation)
		msg    string
	}{
		{"sender nil", func(u *UserOperation) { u.Sender = nil }, "invalid request: sender is nil or zero"},
		{"sender zero", func(u *UserOperation) { u.Sender = types.ZeroAddress() }, "invalid request: sender is nil or zero"},
		{"nonce nil", func(u *UserOperation) { u.Nonce = nil }, "invalid request: nonce is nil or out of uint256 range"},
		{"nonce negative", func(u *UserOperation) { u.Nonce = big.NewInt(-1) }, "invalid request: nonce is nil or out of uint256 range"},
		{"nonce wide", func(u *UserOperation) { u.Nonce = new(big.Int).Lsh(big.NewInt(1), 256) }, "invalid request: nonce is nil or out of uint256 range"},
		{"factory zero", func(u *UserOperation) { u.Factory = types.ZeroAddress() }, "invalid request: factory is zero"},
		{"factory data without factory", func(u *UserOperation) { u.Factory, u.FactoryData = nil, []byte{1} }, "invalid request: factory data is set without a factory"},
		{"call gas nil", func(u *UserOperation) { u.CallGasLimit = nil }, "invalid request: call gas limit is nil or out of uint120 range"},
		{"call gas negative", func(u *UserOperation) { u.CallGasLimit = big.NewInt(-1) }, "invalid request: call gas limit is nil or out of uint120 range"},
		{"call gas wide", func(u *UserOperation) { u.CallGasLimit = tooWide }, "invalid request: call gas limit is nil or out of uint120 range"},
		{"verification gas nil", func(u *UserOperation) { u.VerificationGasLimit = nil }, "invalid request: verification gas limit is nil or out of uint120 range"},
		{"verification gas wide", func(u *UserOperation) { u.VerificationGasLimit = tooWide }, "invalid request: verification gas limit is nil or out of uint120 range"},
		{"pre-verification gas nil", func(u *UserOperation) { u.PreVerificationGas = nil }, "invalid request: pre-verification gas is nil or out of uint120 range"},
		{"pre-verification gas wide", func(u *UserOperation) { u.PreVerificationGas = tooWide }, "invalid request: pre-verification gas is nil or out of uint120 range"},
		{"max fee nil", func(u *UserOperation) { u.MaxFeePerGas = nil }, "invalid request: max fee per gas is nil or out of uint120 range"},
		{"max fee wide", func(u *UserOperation) { u.MaxFeePerGas = tooWide }, "invalid request: max fee per gas is nil or out of uint120 range"},
		{"priority fee nil", func(u *UserOperation) { u.MaxPriorityFeePerGas = nil }, "invalid request: max priority fee per gas is nil or out of uint120 range"},
		{"priority fee wide", func(u *UserOperation) { u.MaxPriorityFeePerGas = tooWide }, "invalid request: max priority fee per gas is nil or out of uint120 range"},
		{"paymaster verification gas without paymaster", func(u *UserOperation) { u.Paymaster = nil; u.PaymasterPostOpGasLimit, u.PaymasterData = nil, nil }, "invalid request: paymaster fields are set without a paymaster"},
		{"paymaster post-op gas without paymaster", func(u *UserOperation) { u.Paymaster = nil; u.PaymasterVerificationGasLimit, u.PaymasterData = nil, nil }, "invalid request: paymaster fields are set without a paymaster"},
		{"paymaster data without paymaster", func(u *UserOperation) {
			u.Paymaster, u.PaymasterVerificationGasLimit, u.PaymasterPostOpGasLimit = nil, nil, nil
		}, "invalid request: paymaster fields are set without a paymaster"},
		{"paymaster zero", func(u *UserOperation) { u.Paymaster = types.ZeroAddress() }, "invalid request: paymaster is zero"},
		{"paymaster verification gas nil", func(u *UserOperation) { u.PaymasterVerificationGasLimit = nil }, "invalid request: paymaster verification gas limit is nil or out of uint120 range"},
		{"paymaster verification gas wide", func(u *UserOperation) { u.PaymasterVerificationGasLimit = tooWide }, "invalid request: paymaster verification gas limit is nil or out of uint120 range"},
		{"paymaster post-op gas nil", func(u *UserOperation) { u.PaymasterPostOpGasLimit = nil }, "invalid request: paymaster post-op gas limit is nil or out of uint120 range"},
		{"paymaster post-op gas negative", func(u *UserOperation) { u.PaymasterPostOpGasLimit = big.NewInt(-1) }, "invalid request: paymaster post-op gas limit is nil or out of uint120 range"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u := &UserOperation{
				Sender:                        types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8"),
				Nonce:                         big.NewInt(0),
				Factory:                       types.MustNewAddressFromHex("0x13E9ed32155810FDbd067D4522C492D6f68E5944"),
				FactoryData:                   []byte{1},
				CallGasLimit:                  big.NewInt(0),
				VerificationGasLimit:          big.NewInt(0),
				PreVerificationGas:            big.NewInt(0),
				MaxFeePerGas:                  big.NewInt(0),
				MaxPriorityFeePerGas:          big.NewInt(0),
				Paymaster:                     types.MustNewAddressFromHex("0x90F79bf6EB2c4f870365E785982E1f101E93b906"),
				PaymasterVerificationGasLimit: big.NewInt(0),
				PaymasterPostOpGasLimit:       big.NewInt(0),
				PaymasterData:                 []byte{2},
			}
			require.NoError(t, u.Validate())
			tc.mutate(u)
			err := u.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.msg)
		})
	}

	err := (*UserOperation)(nil).Validate()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "invalid request: user operation is nil")

	maxGas := new(big.Int).Sub(tooWide, big.NewInt(1))
	require.NoError(t, (&UserOperation{
		Sender:               types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8"),
		Nonce:                new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1)),
		CallGasLimit:         maxGas,
		VerificationGasLimit: maxGas,
		PreVerificationGas:   maxGas,
		MaxFeePerGas:         maxGas,
		MaxPriorityFeePerGas: maxGas,
	}).Validate())
}

func TestIsEIP7702(t *testing.T) {
	require.False(t, (*UserOperation)(nil).IsEIP7702())
	require.False(t, (&UserOperation{}).IsEIP7702())
	require.False(t, (&UserOperation{Factory: types.MustNewAddressFromHex("0x13E9ed32155810FDbd067D4522C492D6f68E5944")}).IsEIP7702())
	require.True(t, (&UserOperation{Factory: types.MustNewAddressFromHex("0x7702000000000000000000000000000000000000")}).IsEIP7702())
}

func TestPack(t *testing.T) {
	u := &UserOperation{
		Sender:                        types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8"),
		Nonce:                         big.NewInt(7),
		Factory:                       types.MustNewAddressFromHex("0x13E9ed32155810FDbd067D4522C492D6f68E5944"),
		FactoryData:                   []byte{0x5f, 0xbf, 0xb9, 0xcf},
		CallData:                      []byte{0xb6, 0x1d, 0x27, 0xf6},
		CallGasLimit:                  big.NewInt(80000),
		VerificationGasLimit:          big.NewInt(150000),
		PreVerificationGas:            big.NewInt(55000),
		MaxFeePerGas:                  big.NewInt(30000000000),
		MaxPriorityFeePerGas:          big.NewInt(1000000000),
		Paymaster:                     types.MustNewAddressFromHex("0x90F79bf6EB2c4f870365E785982E1f101E93b906"),
		PaymasterVerificationGasLimit: big.NewInt(100000),
		PaymasterPostOpGasLimit:       big.NewInt(50000),
		PaymasterData:                 []byte{0xde, 0xad, 0xbe, 0xef},
		Signature:                     []byte{0x12, 0x34},
	}

	p, err := u.Pack()
	require.NoError(t, err)
	require.Equal(t, u.Sender.String(), p.Sender.String())
	require.Equal(t, u.Nonce, p.Nonce)
	require.Equal(t, "0x13e9ed32155810fdbd067d4522c492d6f68e59445fbfb9cf", encoding.Hex.EncodePrefixed(p.InitCode))
	require.Equal(t, "0xb61d27f6", encoding.Hex.EncodePrefixed(p.CallData))
	require.Equal(t, "0x000000000000000000000000000249f000000000000000000000000000013880", encoding.Hex.EncodePrefixed(p.AccountGasLimits[:]))
	require.Equal(t, big.NewInt(55000), p.PreVerificationGas)
	require.Equal(t, "0x0000000000000000000000003b9aca00000000000000000000000006fc23ac00", encoding.Hex.EncodePrefixed(p.GasFees[:]))
	require.Equal(t, "0x90f79bf6eb2c4f870365e785982e1f101e93b906000000000000000000000000000186a00000000000000000000000000000c350deadbeef", encoding.Hex.EncodePrefixed(p.PaymasterAndData))
	require.Equal(t, []byte{0x12, 0x34}, p.Signature)

	u.FactoryData[0], u.CallData[0], u.PaymasterData[0], u.Signature[0] = 0, 0, 0, 0
	u.Nonce.SetInt64(9)
	u.PreVerificationGas.SetInt64(9)
	require.Equal(t, byte(0x5f), p.InitCode[20])
	require.Equal(t, byte(0xb6), p.CallData[0])
	require.Equal(t, byte(0xde), p.PaymasterAndData[PaymasterDataOffset])
	require.Equal(t, byte(0x12), p.Signature[0])
	require.NotEqual(t, u.Nonce, p.Nonce)
	require.Equal(t, big.NewInt(55000), p.PreVerificationGas)

	p, err = (&UserOperation{
		Sender:               types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8"),
		Nonce:                big.NewInt(0),
		CallGasLimit:         big.NewInt(0),
		VerificationGasLimit: big.NewInt(0),
		PreVerificationGas:   big.NewInt(0),
		MaxFeePerGas:         big.NewInt(0),
		MaxPriorityFeePerGas: big.NewInt(0),
	}).Pack()
	require.NoError(t, err)
	require.Equal(t, []byte{}, p.InitCode)
	require.Equal(t, []byte{}, p.CallData)
	require.Equal(t, [32]byte{}, p.AccountGasLimits)
	require.Equal(t, [32]byte{}, p.GasFees)
	require.Equal(t, []byte{}, p.PaymasterAndData)
	require.Equal(t, []byte{}, p.Signature)

	p, err = (&UserOperation{
		Sender:                        types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8"),
		Nonce:                         big.NewInt(0),
		Factory:                       types.MustNewAddressFromHex("0x7702000000000000000000000000000000000000"),
		CallGasLimit:                  big.NewInt(0),
		VerificationGasLimit:          big.NewInt(0),
		PreVerificationGas:            big.NewInt(0),
		MaxFeePerGas:                  big.NewInt(0),
		MaxPriorityFeePerGas:          big.NewInt(0),
		Paymaster:                     types.MustNewAddressFromHex("0x90F79bf6EB2c4f870365E785982E1f101E93b906"),
		PaymasterVerificationGasLimit: new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), MaxGasValueBits), big.NewInt(1)),
		PaymasterPostOpGasLimit:       big.NewInt(1),
	}).Pack()
	require.NoError(t, err)
	require.Equal(t, "0x7702000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(p.InitCode))
	require.Equal(t, "0x90f79bf6eb2c4f870365e785982e1f101e93b90600ffffffffffffffffffffffffffffff00000000000000000000000000000001", encoding.Hex.EncodePrefixed(p.PaymasterAndData))

	p, err = (&UserOperation{}).Pack()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc4337: pack: invalid request: sender is nil or zero")
	require.Nil(t, p)
}

func TestUnpack(t *testing.T) {
	u := &UserOperation{
		Sender:                        types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8"),
		Nonce:                         big.NewInt(7),
		Factory:                       types.MustNewAddressFromHex("0x13E9ed32155810FDbd067D4522C492D6f68E5944"),
		FactoryData:                   []byte{0x5f, 0xbf, 0xb9, 0xcf},
		CallData:                      []byte{0xb6, 0x1d, 0x27, 0xf6},
		CallGasLimit:                  big.NewInt(80000),
		VerificationGasLimit:          big.NewInt(150000),
		PreVerificationGas:            big.NewInt(55000),
		MaxFeePerGas:                  big.NewInt(30000000000),
		MaxPriorityFeePerGas:          big.NewInt(1000000000),
		Paymaster:                     types.MustNewAddressFromHex("0x90F79bf6EB2c4f870365E785982E1f101E93b906"),
		PaymasterVerificationGasLimit: big.NewInt(100000),
		PaymasterPostOpGasLimit:       big.NewInt(50000),
		PaymasterData:                 []byte{0xde, 0xad, 0xbe, 0xef},
		Signature:                     []byte{0x12, 0x34},
	}
	p, err := u.Pack()
	require.NoError(t, err)

	got, err := p.Unpack()
	require.NoError(t, err)
	require.Equal(t, u.Sender.String(), got.Sender.String())
	require.Equal(t, u.Nonce, got.Nonce)
	require.Equal(t, u.Factory.String(), got.Factory.String())
	require.Equal(t, u.FactoryData, got.FactoryData)
	require.Equal(t, u.CallData, got.CallData)
	require.Equal(t, u.CallGasLimit, got.CallGasLimit)
	require.Equal(t, u.VerificationGasLimit, got.VerificationGasLimit)
	require.Equal(t, u.PreVerificationGas, got.PreVerificationGas)
	require.Equal(t, u.MaxFeePerGas, got.MaxFeePerGas)
	require.Equal(t, u.MaxPriorityFeePerGas, got.MaxPriorityFeePerGas)
	require.Equal(t, u.Paymaster.String(), got.Paymaster.String())
	require.Equal(t, u.PaymasterVerificationGasLimit, got.PaymasterVerificationGasLimit)
	require.Equal(t, u.PaymasterPostOpGasLimit, got.PaymasterPostOpGasLimit)
	require.Equal(t, u.PaymasterData, got.PaymasterData)
	require.Equal(t, u.Signature, got.Signature)

	p.InitCode[20], p.CallData[0], p.PaymasterAndData[PaymasterDataOffset], p.Signature[0] = 0, 0, 0, 0
	require.Equal(t, byte(0x5f), got.FactoryData[0])
	require.Equal(t, byte(0xb6), got.CallData[0])
	require.Equal(t, byte(0xde), got.PaymasterData[0])
	require.Equal(t, byte(0x12), got.Signature[0])

	for _, initCode := range [][]byte{{0x77, 0x02}, {0x77, 0x02, 0x00}, append([]byte{0x77, 0x02}, make([]byte, 17)...)} {
		got, err = (&PackedUserOperation{Sender: u.Sender, Nonce: big.NewInt(0), InitCode: initCode, PreVerificationGas: big.NewInt(0)}).Unpack()
		require.NoError(t, err)
		require.True(t, got.IsEIP7702())
		require.Nil(t, got.FactoryData)
		require.Nil(t, got.Paymaster)
	}

	got, err = (&PackedUserOperation{Sender: u.Sender, Nonce: big.NewInt(0), InitCode: []byte{}, PaymasterAndData: []byte{}, PreVerificationGas: big.NewInt(0)}).Unpack()
	require.NoError(t, err)
	require.Nil(t, got.Factory)
	require.Nil(t, got.Paymaster)
	require.Nil(t, got.PaymasterVerificationGasLimit)

	wide := [32]byte{}
	wide[16] = 0x01
	tests := []struct {
		name string
		p    *PackedUserOperation
		msg  string
	}{
		{"nil", nil, "erc4337: unpack: invalid request: packed user operation is nil"},
		{"sender nil", &PackedUserOperation{Nonce: big.NewInt(0), PreVerificationGas: big.NewInt(0)}, "erc4337: unpack: invalid request: sender, nonce or pre-verification gas is nil"},
		{"nonce nil", &PackedUserOperation{Sender: u.Sender, PreVerificationGas: big.NewInt(0)}, "erc4337: unpack: invalid request: sender, nonce or pre-verification gas is nil"},
		{"pre-verification gas nil", &PackedUserOperation{Sender: u.Sender, Nonce: big.NewInt(0)}, "erc4337: unpack: invalid request: sender, nonce or pre-verification gas is nil"},
		{"sender zero", &PackedUserOperation{Sender: types.ZeroAddress(), Nonce: big.NewInt(0), PreVerificationGas: big.NewInt(0)}, "erc4337: unpack: invalid request: sender is nil or zero"},
		{"init code one byte", &PackedUserOperation{Sender: u.Sender, Nonce: big.NewInt(0), InitCode: []byte{0x77}, PreVerificationGas: big.NewInt(0)}, "erc4337: unpack: invalid request: init code is 1 bytes, neither empty, an EIP-7702 marker nor a factory"},
		{"init code short non-marker", &PackedUserOperation{Sender: u.Sender, Nonce: big.NewInt(0), InitCode: []byte{0x77, 0x02, 0x01}, PreVerificationGas: big.NewInt(0)}, "erc4337: unpack: invalid request: init code is 3 bytes, neither empty, an EIP-7702 marker nor a factory"},
		{"init code zero factory", &PackedUserOperation{Sender: u.Sender, Nonce: big.NewInt(0), InitCode: make([]byte, 24), PreVerificationGas: big.NewInt(0)}, "erc4337: unpack: invalid request: factory is zero"},
		{"paymaster and data short", &PackedUserOperation{Sender: u.Sender, Nonce: big.NewInt(0), PaymasterAndData: make([]byte, 51), PreVerificationGas: big.NewInt(0)}, "erc4337: unpack: invalid request: paymaster and data is 51 bytes, shorter than 52 (AA93)"},
		{"paymaster zero", &PackedUserOperation{Sender: u.Sender, Nonce: big.NewInt(0), PaymasterAndData: make([]byte, 52), PreVerificationGas: big.NewInt(0)}, "erc4337: unpack: invalid request: paymaster is zero"},
		{"call gas wide", &PackedUserOperation{Sender: u.Sender, Nonce: big.NewInt(0), AccountGasLimits: wide, PreVerificationGas: big.NewInt(0)}, "erc4337: unpack: invalid request: call gas limit is nil or out of uint120 range"},
		{"max fee wide", &PackedUserOperation{Sender: u.Sender, Nonce: big.NewInt(0), GasFees: wide, PreVerificationGas: big.NewInt(0)}, "erc4337: unpack: invalid request: max fee per gas is nil or out of uint120 range"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.p.Unpack()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.msg)
			require.Nil(t, got)
		})
	}
}

func TestHashV08(t *testing.T) {
	sender := types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8")
	callData, err := encoding.Hex.Decode("0xb61d27f60000000000000000000000003c44cdddb6a900fa2b585dd299e03d12fa4293bc000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	factoryData, err := encoding.Hex.Decode("0x5fbfb9cf0000000000000000000000003c44cdddb6a900fa2b585dd299e03d12fa4293bc000000000000000000000000000000000000000000000000000000000000002a")
	require.NoError(t, err)
	nonce, ok := new(big.Int).SetString("50000000000000007", 16)
	require.True(t, ok)

	tests := []struct {
		name    string
		op      *UserOperation
		sepolia string
		mainnet string
	}{
		{
			"plain",
			&UserOperation{
				Sender: sender, Nonce: nonce, CallData: callData,
				CallGasLimit: big.NewInt(80000), VerificationGasLimit: big.NewInt(150000), PreVerificationGas: big.NewInt(55000),
				MaxFeePerGas: big.NewInt(30000000000), MaxPriorityFeePerGas: big.NewInt(1000000000),
				Signature: []byte{0x12, 0x34},
			},
			"0xb3da7018cd8f49e3a7a6aad31952d63b15acb38d63ef3410113df9577228f4d0",
			"0x33fe1538eee66d2709179ecbce4a5481096399fdb4efe0b7ca15abd766d01a17",
		},
		{
			"factory and paymaster",
			&UserOperation{
				Sender: sender, Nonce: nonce,
				Factory: types.MustNewAddressFromHex("0x13E9ed32155810FDbd067D4522C492D6f68E5944"), FactoryData: factoryData,
				CallData:     callData,
				CallGasLimit: big.NewInt(80000), VerificationGasLimit: big.NewInt(150000), PreVerificationGas: big.NewInt(55000),
				MaxFeePerGas: big.NewInt(30000000000), MaxPriorityFeePerGas: big.NewInt(1000000000),
				Paymaster:                     types.MustNewAddressFromHex("0x90F79bf6EB2c4f870365E785982E1f101E93b906"),
				PaymasterVerificationGasLimit: big.NewInt(100000), PaymasterPostOpGasLimit: big.NewInt(50000), PaymasterData: []byte{0xde, 0xad, 0xbe, 0xef},
				Signature: []byte{0x12, 0x34},
			},
			"0x66cdba2ad4baad71ab45e41acbbfbbe2badfae0c599e44688a4c5885fcab5710",
			"0xa67315ea1ce2722b0d0eec1d7b54e44df2ce27863e225814f095b735a86ead9d",
		},
		{
			"eip7702",
			&UserOperation{
				Sender: sender, Nonce: big.NewInt(0),
				Factory:      types.MustNewAddressFromHex("0x7702000000000000000000000000000000000000"),
				CallData:     callData,
				CallGasLimit: big.NewInt(80000), VerificationGasLimit: big.NewInt(150000), PreVerificationGas: big.NewInt(80000),
				MaxFeePerGas: big.NewInt(30000000000), MaxPriorityFeePerGas: big.NewInt(1000000000),
			},
			"0xb28de1455ec51e5aaff7d93c2bc7813430065fa0f7f793dbd6b5647add9d7f4c",
			"0xeaff012b687da086883bc393ff2ed233255fd738baf64eca4e55dfc6eac4e9a6",
		},
		{
			"eip7702 with init data and paymaster",
			&UserOperation{
				Sender: sender, Nonce: big.NewInt(0),
				Factory: types.MustNewAddressFromHex("0x7702000000000000000000000000000000000000"), FactoryData: []byte{0xc0, 0xff, 0xee},
				CallData:     callData,
				CallGasLimit: big.NewInt(80000), VerificationGasLimit: big.NewInt(150000), PreVerificationGas: big.NewInt(80000),
				MaxFeePerGas: big.NewInt(30000000000), MaxPriorityFeePerGas: big.NewInt(1000000000),
				Paymaster:                     types.MustNewAddressFromHex("0x90F79bf6EB2c4f870365E785982E1f101E93b906"),
				PaymasterVerificationGasLimit: big.NewInt(100000), PaymasterPostOpGasLimit: big.NewInt(50000), PaymasterData: []byte{0xde, 0xad, 0xbe, 0xef},
			},
			"0xb11e825c77722bfa3a8eca5330a237bd8cf2c48129b16b3e258217d3201d3479",
			"0xfad16cfa9a54a7f8e33518d473ff9cbe064a02edcfbb86a86a91ab3f57908261",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			delegate := types.MustNewAddressFromHex("0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9")
			got, err := tc.op.HashV08(DefaultEntryPointV08(), big.NewInt(11155111), delegate)
			require.NoError(t, err)
			require.Equal(t, tc.sepolia, got.String())
			got, err = tc.op.HashV08(DefaultEntryPointV08(), big.NewInt(1), delegate)
			require.NoError(t, err)
			require.Equal(t, tc.mainnet, got.String())

			tc.op.Signature = []byte{0xff}
			got, err = tc.op.HashV08(DefaultEntryPointV08(), big.NewInt(1), delegate)
			require.NoError(t, err)
			require.Equal(t, tc.mainnet, got.String())

			other, err := tc.op.HashV08(types.MustNewAddressFromHex("0x433709009B8330FDa32311DF1C2AFA402eD8D009"), big.NewInt(1), delegate)
			require.NoError(t, err)
			require.NotEqual(t, tc.mainnet, other.String())

			other, err = tc.op.HashV08(DefaultEntryPointV08(), big.NewInt(1), types.MustNewAddressFromHex("0x3C44CdDdB6a900fa2b585dd299e03d12FA4293BC"))
			require.NoError(t, err)
			require.Equal(t, tc.op.IsEIP7702(), other.String() != tc.mainnet)
		})
	}

	op := &UserOperation{
		Sender: sender, Nonce: big.NewInt(0), Factory: types.MustNewAddressFromHex("0x7702000000000000000000000000000000000000"),
		CallGasLimit: big.NewInt(0), VerificationGasLimit: big.NewInt(0), PreVerificationGas: big.NewInt(0),
		MaxFeePerGas: big.NewInt(0), MaxPriorityFeePerGas: big.NewInt(0),
	}
	errTests := []struct {
		name       string
		op         *UserOperation
		entryPoint *types.Address
		chainID    *big.Int
		delegate   *types.Address
		msg        string
	}{
		{"entry point nil", op, nil, big.NewInt(1), sender, "erc4337: hashV08: invalid request: entry point is nil or zero"},
		{"entry point zero", op, types.ZeroAddress(), big.NewInt(1), sender, "erc4337: hashV08: invalid request: entry point is nil or zero"},
		{"chain id nil", op, DefaultEntryPointV08(), nil, sender, "erc4337: hashV08: invalid request: chain id is nil or out of range"},
		{"chain id zero", op, DefaultEntryPointV08(), big.NewInt(0), sender, "erc4337: hashV08: invalid request: chain id is nil or out of range"},
		{"chain id wide", op, DefaultEntryPointV08(), new(big.Int).Lsh(big.NewInt(1), 256), sender, "erc4337: hashV08: invalid request: chain id is nil or out of range"},
		{"delegate nil", op, DefaultEntryPointV08(), big.NewInt(1), nil, "erc4337: hashV08: invalid request: delegate is nil or zero for an EIP-7702 account"},
		{"delegate zero", op, DefaultEntryPointV08(), big.NewInt(1), types.ZeroAddress(), "erc4337: hashV08: invalid request: delegate is nil or zero for an EIP-7702 account"},
		{"invalid op", &UserOperation{Sender: sender}, DefaultEntryPointV08(), big.NewInt(1), nil, "erc4337: hashV08: erc4337: pack: invalid request: nonce is nil or out of uint256 range"},
	}
	for _, tc := range errTests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.op.HashV08(tc.entryPoint, tc.chainID, tc.delegate)
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.msg)
			require.Nil(t, got)
		})
	}

	op.Factory = nil
	_, err = op.HashV08(DefaultEntryPointV08(), big.NewInt(1), nil)
	require.NoError(t, err)
}

func TestSignV08(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	owner := core.PubkeyToAddress(key.PublicKey())
	delegate := types.MustNewAddressFromHex("0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9")
	op := &UserOperation{
		Sender: owner, Nonce: big.NewInt(3), Factory: types.MustNewAddressFromHex("0x7702000000000000000000000000000000000000"),
		CallData:     []byte{0xb6, 0x1d, 0x27, 0xf6},
		CallGasLimit: big.NewInt(80000), VerificationGasLimit: big.NewInt(150000), PreVerificationGas: big.NewInt(80000),
		MaxFeePerGas: big.NewInt(30000000000), MaxPriorityFeePerGas: big.NewInt(1000000000),
	}

	digest, err := op.HashV08(DefaultEntryPointV08(), big.NewInt(11155111), delegate)
	require.NoError(t, err)
	nilSig, err := op.SignV08(DefaultEntryPointV08(), big.NewInt(11155111), delegate, nil)
	require.ErrorIs(t, err, core.ErrSignerUnset)
	require.Nil(t, nilSig)
	sig, err := op.SignV08(DefaultEntryPointV08(), big.NewInt(11155111), delegate, key)
	require.NoError(t, err)
	pub, err := sig.ECRecover(digest)
	require.NoError(t, err)
	require.True(t, core.PubkeyToAddress(pub).Equal(owner))
	require.True(t, sig.IsLowS())
	require.Len(t, sig.LegacyBytes(), 65)

	op.Signature = sig.LegacyBytes()
	again, err := op.HashV08(DefaultEntryPointV08(), big.NewInt(11155111), delegate)
	require.NoError(t, err)
	require.True(t, again.Equal(digest))

	sig, err = op.SignV08(DefaultEntryPointV08(), big.NewInt(11155111), nil, key)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc4337: hashV08: invalid request: delegate is nil or zero for an EIP-7702 account")
	require.Nil(t, sig)
}

func TestRequestConstructors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108")
	account := types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8")
	op := UserOperation{Sender: account, Nonce: big.NewInt(1)}

	require.Equal(t, &GetNonceRequest{Contract: contract, Sender: account, Key: big.NewInt(5)}, NewGetNonceRequest(contract, account, big.NewInt(5)))
	require.Equal(t, &NonceSequenceNumberRequest{Contract: contract, Sender: account, Key: big.NewInt(5)}, NewNonceSequenceNumberRequest(contract, account, big.NewInt(5)))
	require.Equal(t, &GetUserOpHashRequest{Contract: contract, Op: &op}, NewGetUserOpHashRequest(contract, &op))
	require.Equal(t, &GetSenderAddressRequest{Contract: contract, InitCode: []byte{1}}, NewGetSenderAddressRequest(contract, []byte{1}))
	require.Equal(t, &DelegateAndRevertRequest{Contract: contract, Target: account, Data: []byte{2}}, NewDelegateAndRevertRequest(contract, account, []byte{2}))
	require.Equal(t, &EntryPointRequest{Contract: contract}, NewEntryPointRequest(contract))
	require.Equal(t, &AccountRequest{Contract: contract, Account: account}, NewAccountRequest(contract, account))
	require.Equal(t, &HandleOpsRequest{Contract: contract, Ops: []UserOperation{op}, Beneficiary: account}, NewHandleOpsRequest(contract, []UserOperation{op}, account))
	require.Equal(t, &HandleAggregatedOpsRequest{Contract: contract, OpsPerAggregator: []UserOpsPerAggregator{{UserOps: []UserOperation{op}, Aggregator: account, Signature: []byte{3}}}, Beneficiary: account}, NewHandleAggregatedOpsRequest(contract, []UserOpsPerAggregator{*NewUserOpsPerAggregator([]UserOperation{op}, account, []byte{3})}, account))
	require.Equal(t, &DepositToRequest{Contract: contract, Account: account}, NewDepositToRequest(contract, account))
	require.Equal(t, &AddStakeRequest{Contract: contract, UnstakeDelaySec: 60}, NewAddStakeRequest(contract, 60))
	require.Equal(t, &WithdrawStakeRequest{Contract: contract, WithdrawAddress: account}, NewWithdrawStakeRequest(contract, account))
	require.Equal(t, &WithdrawToRequest{Contract: contract, WithdrawAddress: account, WithdrawAmount: big.NewInt(9)}, NewWithdrawToRequest(contract, account, big.NewInt(9)))
	require.Equal(t, &IncrementNonceRequest{Contract: contract, Key: big.NewInt(5)}, NewIncrementNonceRequest(contract, big.NewInt(5)))
	require.Equal(t, &DepositInfo{Deposit: big.NewInt(1), Staked: true, Stake: big.NewInt(2), UnstakeDelaySec: 3, WithdrawTime: 4}, NewDepositInfo(big.NewInt(1), true, big.NewInt(2), 3, 4))
	require.Equal(t, &DelegateAndRevertResult{Success: true, Ret: []byte{5}}, NewDelegateAndRevertResult(true, []byte{5}))
	require.Equal(t, &FailedOp{OpIndex: big.NewInt(1), Reason: "AA24 signature error", Inner: []byte{6}}, NewFailedOp(big.NewInt(1), "AA24 signature error", []byte{6}))
}

func TestRequestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108")
	account := types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8")
	op := UserOperation{
		Sender:               account,
		Nonce:                big.NewInt(0),
		CallGasLimit:         big.NewInt(0),
		VerificationGasLimit: big.NewInt(0),
		PreVerificationGas:   big.NewInt(0),
		MaxFeePerGas:         big.NewInt(0),
		MaxPriorityFeePerGas: big.NewInt(0),
	}
	wideKey := new(big.Int).Lsh(big.NewInt(1), MaxNonceKeyBits)

	tests := []struct {
		name string
		req  interface{ Validate() error }
		msg  string
	}{
		{"GetNonceRequest nil", (*GetNonceRequest)(nil), "invalid request: request is nil"},
		{"GetNonceRequest contract", NewGetNonceRequest(nil, account, big.NewInt(0)), "invalid request: contract is nil"},
		{"GetNonceRequest sender", NewGetNonceRequest(contract, nil, big.NewInt(0)), "invalid request: sender is nil"},
		{"GetNonceRequest key nil", NewGetNonceRequest(contract, account, nil), "invalid request: key is nil or out of uint192 range"},
		{"GetNonceRequest key negative", NewGetNonceRequest(contract, account, big.NewInt(-1)), "invalid request: key is nil or out of uint192 range"},
		{"GetNonceRequest key wide", NewGetNonceRequest(contract, account, wideKey), "invalid request: key is nil or out of uint192 range"},
		{"NonceSequenceNumberRequest nil", (*NonceSequenceNumberRequest)(nil), "invalid request: request is nil"},
		{"NonceSequenceNumberRequest contract", NewNonceSequenceNumberRequest(nil, account, big.NewInt(0)), "invalid request: contract is nil"},
		{"NonceSequenceNumberRequest sender", NewNonceSequenceNumberRequest(contract, nil, big.NewInt(0)), "invalid request: sender is nil"},
		{"NonceSequenceNumberRequest key wide", NewNonceSequenceNumberRequest(contract, account, wideKey), "invalid request: key is nil or out of uint192 range"},
		{"GetUserOpHashRequest nil", (*GetUserOpHashRequest)(nil), "invalid request: request is nil"},
		{"GetUserOpHashRequest contract", NewGetUserOpHashRequest(nil, &op), "invalid request: contract is nil"},
		{"GetUserOpHashRequest op nil", NewGetUserOpHashRequest(contract, nil), "op: invalid request: user operation is nil"},
		{"GetUserOpHashRequest op invalid", NewGetUserOpHashRequest(contract, &UserOperation{Sender: account}), "op: invalid request: nonce is nil or out of uint256 range"},
		{"GetSenderAddressRequest nil", (*GetSenderAddressRequest)(nil), "invalid request: request is nil"},
		{"GetSenderAddressRequest contract", NewGetSenderAddressRequest(nil, make([]byte, 20)), "invalid request: contract is nil"},
		{"GetSenderAddressRequest init code short", NewGetSenderAddressRequest(contract, make([]byte, 19)), "invalid request: init code is shorter than a factory address"},
		{"DelegateAndRevertRequest nil", (*DelegateAndRevertRequest)(nil), "invalid request: request is nil"},
		{"DelegateAndRevertRequest contract", NewDelegateAndRevertRequest(nil, account, nil), "invalid request: contract is nil"},
		{"DelegateAndRevertRequest target", NewDelegateAndRevertRequest(contract, nil, nil), "invalid request: target is nil"},
		{"EntryPointRequest nil", (*EntryPointRequest)(nil), "invalid request: request is nil"},
		{"EntryPointRequest contract", NewEntryPointRequest(nil), "invalid request: contract is nil or zero"},
		{"EntryPointRequest contract zero", NewEntryPointRequest(types.ZeroAddress()), "invalid request: contract is nil or zero"},
		{"AccountRequest nil", (*AccountRequest)(nil), "invalid request: request is nil"},
		{"AccountRequest contract", NewAccountRequest(nil, account), "invalid request: contract is nil"},
		{"AccountRequest account", NewAccountRequest(contract, nil), "invalid request: account is nil"},
		{"HandleOpsRequest nil", (*HandleOpsRequest)(nil), "invalid request: request is nil"},
		{"HandleOpsRequest contract", NewHandleOpsRequest(nil, []UserOperation{op}, account), "invalid request: contract is nil or zero"},
		{"HandleOpsRequest ops nil", NewHandleOpsRequest(contract, nil, account), "invalid request: ops is empty"},
		{"HandleOpsRequest ops empty", NewHandleOpsRequest(contract, []UserOperation{}, account), "invalid request: ops is empty"},
		{"HandleOpsRequest op invalid", NewHandleOpsRequest(contract, []UserOperation{op, {Sender: account}}, account), "ops[1]: invalid request: nonce is nil or out of uint256 range"},
		{"HandleOpsRequest beneficiary", NewHandleOpsRequest(contract, []UserOperation{op}, nil), "invalid request: beneficiary is nil or zero"},
		{"HandleOpsRequest zero beneficiary", NewHandleOpsRequest(contract, []UserOperation{op}, new(types.Address)), "invalid request: beneficiary is nil or zero"},
		{"HandleOpsRequest contract zero", NewHandleOpsRequest(types.ZeroAddress(), []UserOperation{op}, account), "invalid request: contract is nil or zero"},
		{"HandleAggregatedOpsRequest nil", (*HandleAggregatedOpsRequest)(nil), "invalid request: request is nil"},
		{"HandleAggregatedOpsRequest contract", NewHandleAggregatedOpsRequest(nil, []UserOpsPerAggregator{{UserOps: []UserOperation{op}, Aggregator: account}}, account), "invalid request: contract is nil or zero"},
		{"HandleAggregatedOpsRequest empty", NewHandleAggregatedOpsRequest(contract, nil, account), "invalid request: ops per aggregator is empty"},
		{"HandleAggregatedOpsRequest aggregator", NewHandleAggregatedOpsRequest(contract, []UserOpsPerAggregator{{UserOps: []UserOperation{op}}}, account), "invalid request: ops per aggregator[0].aggregator is nil"},
		{"HandleAggregatedOpsRequest op invalid", NewHandleAggregatedOpsRequest(contract, []UserOpsPerAggregator{{UserOps: []UserOperation{op}, Aggregator: account}, {UserOps: []UserOperation{{}}, Aggregator: account}}, account), "ops per aggregator[1].userOps[0]: invalid request: sender is nil or zero"},
		{"HandleAggregatedOpsRequest beneficiary", NewHandleAggregatedOpsRequest(contract, []UserOpsPerAggregator{{UserOps: []UserOperation{op}, Aggregator: account}}, nil), "invalid request: beneficiary is nil or zero"},
		{"HandleAggregatedOpsRequest zero beneficiary", NewHandleAggregatedOpsRequest(contract, []UserOpsPerAggregator{{UserOps: []UserOperation{op}, Aggregator: account}}, new(types.Address)), "invalid request: beneficiary is nil or zero"},
		{"HandleAggregatedOpsRequest contract zero", NewHandleAggregatedOpsRequest(types.ZeroAddress(), []UserOpsPerAggregator{{UserOps: []UserOperation{op}, Aggregator: account}}, account), "invalid request: contract is nil or zero"},
		{"DepositToRequest nil", (*DepositToRequest)(nil), "invalid request: request is nil"},
		{"DepositToRequest contract", NewDepositToRequest(nil, account), "invalid request: contract is nil or zero"},
		{"DepositToRequest account", NewDepositToRequest(contract, nil), "invalid request: account is nil or zero"},
		{"DepositToRequest contract zero", NewDepositToRequest(types.ZeroAddress(), account), "invalid request: contract is nil or zero"},
		{"DepositToRequest account zero", NewDepositToRequest(contract, types.ZeroAddress()), "invalid request: account is nil or zero"},
		{"AddStakeRequest nil", (*AddStakeRequest)(nil), "invalid request: request is nil"},
		{"AddStakeRequest contract", NewAddStakeRequest(nil, 1), "invalid request: contract is nil or zero"},
		{"AddStakeRequest contract zero", NewAddStakeRequest(types.ZeroAddress(), 1), "invalid request: contract is nil or zero"},
		{"WithdrawStakeRequest nil", (*WithdrawStakeRequest)(nil), "invalid request: request is nil"},
		{"WithdrawStakeRequest contract", NewWithdrawStakeRequest(nil, account), "invalid request: contract is nil or zero"},
		{"WithdrawStakeRequest withdraw address", NewWithdrawStakeRequest(contract, nil), "invalid request: withdraw address is nil or zero"},
		{"WithdrawStakeRequest contract zero", NewWithdrawStakeRequest(types.ZeroAddress(), account), "invalid request: contract is nil or zero"},
		{"WithdrawStakeRequest withdraw address zero", NewWithdrawStakeRequest(contract, types.ZeroAddress()), "invalid request: withdraw address is nil or zero"},
		{"WithdrawToRequest nil", (*WithdrawToRequest)(nil), "invalid request: request is nil"},
		{"WithdrawToRequest contract", NewWithdrawToRequest(nil, account, big.NewInt(0)), "invalid request: contract is nil or zero"},
		{"WithdrawToRequest withdraw address", NewWithdrawToRequest(contract, nil, big.NewInt(0)), "invalid request: withdraw address is nil or zero"},
		{"WithdrawToRequest amount nil", NewWithdrawToRequest(contract, account, nil), "invalid request: withdraw amount is nil or out of uint256 range"},
		{"WithdrawToRequest amount negative", NewWithdrawToRequest(contract, account, big.NewInt(-1)), "invalid request: withdraw amount is nil or out of uint256 range"},
		{"WithdrawToRequest contract zero", NewWithdrawToRequest(types.ZeroAddress(), account, big.NewInt(1)), "invalid request: contract is nil or zero"},
		{"WithdrawToRequest withdraw address zero", NewWithdrawToRequest(contract, types.ZeroAddress(), big.NewInt(1)), "invalid request: withdraw address is nil or zero"},
		{"IncrementNonceRequest nil", (*IncrementNonceRequest)(nil), "invalid request: request is nil"},
		{"IncrementNonceRequest contract", NewIncrementNonceRequest(nil, big.NewInt(0)), "invalid request: contract is nil or zero"},
		{"IncrementNonceRequest key wide", NewIncrementNonceRequest(contract, wideKey), "invalid request: key is nil or out of uint192 range"},
		{"IncrementNonceRequest contract zero", NewIncrementNonceRequest(types.ZeroAddress(), big.NewInt(0)), "invalid request: contract is nil or zero"},
		{"SimulateValidationRequest nil", (*SimulateValidationRequest)(nil), "invalid request: request is nil"},
		{"SimulateValidationRequest contract", NewSimulateValidationRequest(nil, &op), "invalid request: contract is nil"},
		{"SimulateValidationRequest op nil", NewSimulateValidationRequest(contract, nil), "op: invalid request: user operation is nil"},
		{"SimulateValidationRequest op invalid", NewSimulateValidationRequest(contract, &UserOperation{Sender: account}), "op: invalid request: nonce is nil or out of uint256 range"},
		{"SimulateHandleOpRequest nil", (*SimulateHandleOpRequest)(nil), "invalid request: request is nil"},
		{"SimulateHandleOpRequest contract", NewSimulateHandleOpRequest(nil, &op, nil, nil), "invalid request: contract is nil"},
		{"SimulateHandleOpRequest op nil", NewSimulateHandleOpRequest(contract, nil, nil, nil), "op: invalid request: user operation is nil"},
		{"SimulateHandleOpRequest target data", NewSimulateHandleOpRequest(contract, &op, nil, []byte{0x01}), "invalid request: target call data is set without a target"},
		{"EstimateUserOperationGasRequest nil", (*EstimateUserOperationGasRequest)(nil), "invalid request: request is nil"},
		{"EstimateUserOperationGasRequest contract", NewEstimateUserOperationGasRequest(nil, &op, nil, false), "invalid request: contract is nil"},
		{"EstimateUserOperationGasRequest op nil", NewEstimateUserOperationGasRequest(contract, nil, nil, false), "op: invalid request: user operation is nil"},
		{"EstimateUserOperationGasRequest fees", NewEstimateUserOperationGasRequest(contract, &UserOperation{Sender: account, Nonce: big.NewInt(0)}, nil, false), "op: invalid request: max fee per gas is nil or out of uint120 range"},
		{"EstimateUserOperationGasRequest gas wide", NewEstimateUserOperationGasRequest(contract, &UserOperation{Sender: account, Nonce: big.NewInt(0), CallGasLimit: new(big.Int).Lsh(big.NewInt(1), MaxGasValueBits), MaxFeePerGas: big.NewInt(0), MaxPriorityFeePerGas: big.NewInt(0)}, nil, false), "op: invalid request: call gas limit is nil or out of uint120 range"},
		{"EstimateUserOperationGasRequest config", NewEstimateUserOperationGasRequest(contract, &op, &PreVerificationGasConfig{}, false), "config: invalid request: ExpectedBundleSize is zero"},
		{"PreVerificationGasConfig nil", (*PreVerificationGasConfig)(nil), "invalid request: config is nil"},
		{"PreVerificationGasConfig bundle size", &PreVerificationGasConfig{}, "invalid request: ExpectedBundleSize is zero"},
		{"PreVerificationGasConfig word overhead negative", &PreVerificationGasConfig{ExpectedBundleSize: 1, PerUserOpWordGasOverhead: -1}, "invalid request: per user op word gas overhead -1 is not a finite non-negative number"},
		{"PreVerificationGasConfig word overhead NaN", &PreVerificationGasConfig{ExpectedBundleSize: 1, PerUserOpWordGasOverhead: math.NaN()}, "invalid request: per user op word gas overhead NaN is not a finite non-negative number"},
		{"PreVerificationGasConfig word overhead +Inf", &PreVerificationGasConfig{ExpectedBundleSize: 1, PerUserOpWordGasOverhead: math.Inf(1)}, "invalid request: per user op word gas overhead +Inf is not a finite non-negative number"},
		{"PreVerificationGasConfig execute overhead negative", &PreVerificationGasConfig{ExpectedBundleSize: 1, ExecuteUserOpPerWordGasOverhead: -0.5}, "invalid request: execute user op per word gas overhead -0.5 is not a finite non-negative number"},
		{"PreVerificationGasConfig execute overhead NaN", &PreVerificationGasConfig{ExpectedBundleSize: 1, ExecuteUserOpPerWordGasOverhead: math.NaN()}, "invalid request: execute user op per word gas overhead NaN is not a finite non-negative number"},
		{"PreVerificationGasConfig execute overhead -Inf", &PreVerificationGasConfig{ExpectedBundleSize: 1, ExecuteUserOpPerWordGasOverhead: math.Inf(-1)}, "invalid request: execute user op per word gas overhead -Inf is not a finite non-negative number"},
		{"EstimateUserOperationGasRequest config NaN", NewEstimateUserOperationGasRequest(contract, &op, &PreVerificationGasConfig{ExpectedBundleSize: 1, PerUserOpWordGasOverhead: math.NaN()}, false), "config: invalid request: per user op word gas overhead NaN is not a finite non-negative number"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.msg)
		})
	}

	maxKey := new(big.Int).Sub(wideKey, big.NewInt(1))
	for _, ok := range []interface{ Validate() error }{
		NewGetNonceRequest(contract, account, maxKey),
		NewNonceSequenceNumberRequest(contract, account, big.NewInt(0)),
		NewGetUserOpHashRequest(contract, &op),
		NewGetSenderAddressRequest(contract, make([]byte, 20)),
		NewDelegateAndRevertRequest(contract, types.ZeroAddress(), nil),
		NewEntryPointRequest(contract),
		NewAccountRequest(contract, types.ZeroAddress()),
		NewHandleOpsRequest(contract, []UserOperation{op}, account),
		NewHandleAggregatedOpsRequest(contract, []UserOpsPerAggregator{{Aggregator: types.ZeroAddress()}}, account),
		NewDepositToRequest(contract, account),
		NewAddStakeRequest(contract, 0),
		NewWithdrawStakeRequest(contract, account),
		NewWithdrawToRequest(contract, account, big.NewInt(0)),
		NewIncrementNonceRequest(contract, maxKey),
		NewSimulateValidationRequest(contract, &op),
		NewSimulateHandleOpRequest(contract, &op, nil, nil),
		NewSimulateHandleOpRequest(contract, &op, types.ZeroAddress(), []byte{0x01}),
		NewEstimateUserOperationGasRequest(contract, &op, nil, false),
		NewEstimateUserOperationGasRequest(contract, &UserOperation{Sender: account, Nonce: big.NewInt(0), MaxFeePerGas: big.NewInt(0), MaxPriorityFeePerGas: big.NewInt(0)}, DefaultPreVerificationGasConfig(), true),
		DefaultPreVerificationGasConfig(),
	} {
		require.NoError(t, ok.Validate())
	}
}

func TestEstimateUserOperationGasRequestSimulationOp(t *testing.T) {
	account := types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8")
	op := &UserOperation{Sender: account, Nonce: big.NewInt(3), MaxFeePerGas: big.NewInt(2), MaxPriorityFeePerGas: big.NewInt(1)}
	req := NewEstimateUserOperationGasRequest(DefaultEntryPointV08(), op, nil, false)

	sim := req.simulationOp()
	require.Equal(t, "10000000 10000000 0", sim.VerificationGasLimit.String()+" "+sim.CallGasLimit.String()+" "+sim.PreVerificationGas.String())
	require.Nil(t, op.VerificationGasLimit)
	require.Nil(t, op.CallGasLimit)
	require.Nil(t, op.PreVerificationGas)

	op.VerificationGasLimit, op.CallGasLimit, op.PreVerificationGas = big.NewInt(5), big.NewInt(6), big.NewInt(7)
	sim = req.simulationOp()
	require.Equal(t, "5 6 7", sim.VerificationGasLimit.String()+" "+sim.CallGasLimit.String()+" "+sim.PreVerificationGas.String())
	require.NotSame(t, op, sim)
}

func TestEstimatePreVerificationGas(t *testing.T) {
	sender := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	signature := make([]byte, 65)
	signature[31], signature[63], signature[64] = 1, 1, 27
	execute, err := encoding.Hex.Decode("0xb61d27f60000000000000000000000002222222222222222222222222222222222222222000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	executeUserOp := append([]byte{0x8d, 0xd7, 0x71, 0x2f}, bytes.Repeat([]byte{0x11}, 64)...)

	eip7702 := &UserOperation{
		Sender:               sender,
		Nonce:                big.NewInt(0),
		Factory:              EIP7702Marker(),
		CallData:             execute,
		VerificationGasLimit: big.NewInt(149395),
		CallGasLimit:         big.NewInt(4005),
		PreVerificationGas:   big.NewInt(21000),
		MaxFeePerGas:         big.NewInt(2000000000),
		MaxPriorityFeePerGas: big.NewInt(1000000000),
		Signature:            signature,
	}
	paymaster := &UserOperation{
		Sender:                        sender,
		Nonce:                         big.NewInt(7),
		CallData:                      executeUserOp,
		VerificationGasLimit:          big.NewInt(149395),
		CallGasLimit:                  big.NewInt(4005),
		PreVerificationGas:            big.NewInt(21000),
		MaxFeePerGas:                  big.NewInt(2000000000),
		MaxPriorityFeePerGas:          big.NewInt(1000000000),
		Paymaster:                     types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444"),
		PaymasterVerificationGasLimit: big.NewInt(50000),
		PaymasterPostOpGasLimit:       big.NewInt(30000),
		PaymasterData:                 []byte{0xab, 0xcd},
		Signature:                     signature,
	}
	legacy := *DefaultPreVerificationGasConfig()
	legacy.UseEIP7623 = false
	legacy.ExpectedBundleSize = 3

	for _, tc := range []struct {
		name          string
		op            *UserOperation
		cfg           *PreVerificationGasConfig
		used          uint64
		authorization bool
		want          string
	}{
		{"eip7702 with authorization", eip7702, DefaultPreVerificationGasConfig(), 0, true, "67342"},
		{"executeUserOp with paymaster", paymaster, DefaultPreVerificationGasConfig(), 100000, false, "44780"},
		{"no eip7623 bundle of three", eip7702, &legacy, 0, true, "46789"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := EstimatePreVerificationGas(tc.op, tc.cfg, tc.used, tc.authorization)
			require.NoError(t, err)
			require.Equal(t, tc.want, got.String())
		})
	}

	withAuth, err := EstimatePreVerificationGas(eip7702, DefaultPreVerificationGasConfig(), 0, true)
	require.NoError(t, err)
	withoutAuth, err := EstimatePreVerificationGas(eip7702, DefaultPreVerificationGasConfig(), 0, false)
	require.NoError(t, err)
	require.Equal(t, "25000", new(big.Int).Sub(withAuth, withoutAuth).String())

	got, err := EstimatePreVerificationGas(eip7702, &PreVerificationGasConfig{}, 0, false)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc4337: estimatePreVerificationGas: config: invalid request: ExpectedBundleSize is zero")
	require.Nil(t, got)

	nanCfg := *DefaultPreVerificationGasConfig()
	nanCfg.PerUserOpWordGasOverhead = math.NaN()
	got, err = EstimatePreVerificationGas(eip7702, &nanCfg, 0, false)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc4337: estimatePreVerificationGas: config: invalid request: per user op word gas overhead NaN is not a finite non-negative number")
	require.Nil(t, got)

	tokenCfg := *DefaultPreVerificationGasConfig()
	tokenCfg.TokensPerNonzeroByte = math.MaxUint64
	got, err = EstimatePreVerificationGas(eip7702, &tokenCfg, 0, false)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc4337: estimatePreVerificationGas: invalid request: calldata tokens overflow uint64")
	require.Nil(t, got)

	costCfg := *DefaultPreVerificationGasConfig()
	costCfg.FloorPerTokenGasCost = math.MaxUint64
	got, err = EstimatePreVerificationGas(eip7702, &costCfg, 0, false)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc4337: estimatePreVerificationGas: invalid request: token gas overflows uint64")
	require.Nil(t, got)

	got, err = EstimatePreVerificationGas(eip7702, DefaultPreVerificationGasConfig(), math.MaxUint64, false)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc4337: estimatePreVerificationGas: invalid request: used gas overflows uint64")
	require.Nil(t, got)

	wideGas := *eip7702
	wideGas.CallGasLimit = new(big.Int).Lsh(big.NewInt(1), 70)
	got, err = EstimatePreVerificationGas(&wideGas, DefaultPreVerificationGasConfig(), 0, false)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc4337: estimatePreVerificationGas: invalid request: (callGasLimit + paymasterPostOpGasLimit) / 10 overflows uint64")
	require.Nil(t, got)

	hugeCfg := legacy
	hugeCfg.PerUserOpWordGasOverhead = math.MaxFloat64
	hugeOp := *eip7702
	hugeOp.Factory = nil
	hugeOp.CallData = []byte{0x01}
	got, err = EstimatePreVerificationGas(&hugeOp, &hugeCfg, 0, false)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "erc4337: estimatePreVerificationGas: invalid request: estimate ")
	require.ErrorContains(t, err, " overflows uint64")
	require.Nil(t, got)

	got, err = EstimatePreVerificationGas(&UserOperation{}, DefaultPreVerificationGasConfig(), 0, false)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc4337: estimatePreVerificationGas: erc4337: pack: invalid request: sender is nil or zero")
	require.Nil(t, got)
}

func TestHashV09(t *testing.T) {
	chainID := big.NewInt(84532)
	op := UserOperation{
		Sender:                        types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8"),
		Nonce:                         big.NewInt(7),
		CallData:                      []byte{0xb6, 0x1d, 0x27, 0xf6},
		CallGasLimit:                  big.NewInt(80000),
		VerificationGasLimit:          big.NewInt(150000),
		PreVerificationGas:            big.NewInt(55000),
		MaxFeePerGas:                  big.NewInt(30000000000),
		MaxPriorityFeePerGas:          big.NewInt(1000000000),
		Paymaster:                     types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444"),
		PaymasterVerificationGasLimit: big.NewInt(50000),
		PaymasterPostOpGasLimit:       big.NewInt(30000),
		PaymasterData:                 []byte{0xab, 0xcd},
		Signature:                     []byte{0x12, 0x34},
	}
	signed := op
	signed.PaymasterSignature = []byte{0x11, 0x22, 0x33, 0x44, 0x55}
	resigned := op
	resigned.PaymasterSignature = []byte{0xff, 0xee, 0xdd, 0xcc, 0xbb, 0xaa}

	tests := []struct {
		name string
		op   *UserOperation
		v09  string
		v08  string
	}{
		{"no paymaster signature", &op, "0x716c68623ee59a22d8daf4dd93450b4fb807d8a39c344516e6332a55603b40f0", "0xe4db5b723e7c8a42beac56c94343872dfe66f6d373c29f87276a58371230a4c4"},
		{"paymaster signature", &signed, "0x57faa2ddca2e32f5bccf5e00a97fb9a3e6613796016438dd87aebe5321ab3ed2", "0x2587e453bb6f50b547f9d19bc760a2ca41c16733f2cf9af348ae30916daa62be"},
		{"other paymaster signature", &resigned, "0x57faa2ddca2e32f5bccf5e00a97fb9a3e6613796016438dd87aebe5321ab3ed2", "0x3dbe073d49e4f902affe0f039ac5ef4c42708d34af7352d97598a31a69ab2aa0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			v09, err := tc.op.HashV09(DefaultEntryPointV09(), chainID, nil)
			require.NoError(t, err)
			require.Equal(t, tc.v09, v09.String())
			v08, err := tc.op.HashV08(DefaultEntryPointV08(), chainID, nil)
			require.NoError(t, err)
			require.Equal(t, tc.v08, v08.String())
		})
	}

	zeroLength := op
	zeroLength.PaymasterData = []byte{0xab, 0xcd, 0x00, 0x00, 0x22, 0xe3, 0x25, 0xa2, 0x97, 0x43, 0x96, 0x56}
	hash, err := zeroLength.HashV09(DefaultEntryPointV09(), chainID, nil)
	require.NoError(t, err)
	require.Equal(t, "0x08e7d76db4672d73bbf71491098a348a9cd74c972916f32b66bf654ea60056b2", hash.String())

	overrun := op
	overrun.PaymasterData = []byte{0xab, 0xcd, 0x00, 0x05, 0x22, 0xe3, 0x25, 0xa2, 0x97, 0x43, 0x96, 0x56}
	hash, err = overrun.HashV09(DefaultEntryPointV09(), chainID, nil)
	require.ErrorIs(t, err, ErrInvalidPaymasterSignatureLength)
	require.ErrorContains(t, err, "erc4337: hashV09: invalid paymaster signature length: paymaster signature length 5 overruns 64-byte paymasterAndData")
	require.Nil(t, hash)
	_, err = overrun.HashV08(DefaultEntryPointV08(), chainID, nil)
	require.NoError(t, err)

	_, err = op.HashV09(nil, chainID, nil)
	require.EqualError(t, err, "erc4337: hashV09: invalid request: entry point is nil or zero")
	_, err = op.HashV09(DefaultEntryPointV09(), big.NewInt(0), nil)
	require.EqualError(t, err, "erc4337: hashV09: invalid request: chain id is nil or out of range")
	marker := op
	marker.Factory = EIP7702Marker()
	_, err = marker.HashV09(DefaultEntryPointV09(), chainID, nil)
	require.EqualError(t, err, "erc4337: hashV09: invalid request: delegate is nil or zero for an EIP-7702 account")
}

func TestSignV09(t *testing.T) {
	key, err := types.NewPrivateKeyFromHex("0x59c6995e998f97a5a0044966f0945389dc9e86dae88c7a8412f4603b6b78690d")
	require.NoError(t, err)
	op := UserOperation{
		Sender:                        core.PubkeyToAddress(key.PublicKey()),
		Nonce:                         big.NewInt(0),
		CallGasLimit:                  big.NewInt(1),
		VerificationGasLimit:          big.NewInt(1),
		PreVerificationGas:            big.NewInt(1),
		MaxFeePerGas:                  big.NewInt(1),
		MaxPriorityFeePerGas:          big.NewInt(1),
		Paymaster:                     types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444"),
		PaymasterVerificationGasLimit: big.NewInt(1),
		PaymasterPostOpGasLimit:       big.NewInt(0),
		PaymasterSignature:            make([]byte, 65),
	}
	nilSig, err := op.SignV09(DefaultEntryPointV09(), big.NewInt(84532), nil, nil)
	require.ErrorIs(t, err, core.ErrSignerUnset)
	require.Nil(t, nilSig)
	sig, err := op.SignV09(DefaultEntryPointV09(), big.NewInt(84532), nil, key)
	require.NoError(t, err)
	digest, err := op.HashV09(DefaultEntryPointV09(), big.NewInt(84532), nil)
	require.NoError(t, err)
	paymasterSig, err := key.Sign(digest)
	require.NoError(t, err)
	op.PaymasterSignature = paymasterSig.LegacyBytes()
	again, err := op.SignV09(DefaultEntryPointV09(), big.NewInt(84532), nil, key)
	require.NoError(t, err)
	require.Equal(t, sig.LegacyBytes(), again.LegacyBytes())

	op.PaymasterSignature = nil
	unsuffixed, err := op.SignV09(DefaultEntryPointV09(), big.NewInt(84532), nil, key)
	require.NoError(t, err)
	require.NotEqual(t, sig.LegacyBytes(), unsuffixed.LegacyBytes())

	_, err = op.SignV09(nil, big.NewInt(84532), nil, key)
	require.EqualError(t, err, "erc4337: hashV09: invalid request: entry point is nil or zero")
}

func TestPaymasterSignaturePackAndUnpack(t *testing.T) {
	op := UserOperation{
		Sender:                        types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8"),
		Nonce:                         big.NewInt(7),
		CallGasLimit:                  big.NewInt(80000),
		VerificationGasLimit:          big.NewInt(150000),
		PreVerificationGas:            big.NewInt(55000),
		MaxFeePerGas:                  big.NewInt(30000000000),
		MaxPriorityFeePerGas:          big.NewInt(1000000000),
		Paymaster:                     types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444"),
		PaymasterVerificationGasLimit: big.NewInt(50000),
		PaymasterPostOpGasLimit:       big.NewInt(30000),
		PaymasterData:                 []byte{0xab, 0xcd},
		PaymasterSignature:            []byte{0x11, 0x22, 0x33, 0x44, 0x55},
	}
	p, err := op.Pack()
	require.NoError(t, err)
	require.Equal(t, "0x44444444444444444444444444444444444444440000000000000000000000000000c35000000000000000000000000000007530abcd1122334455000522e325a297439656", encoding.Hex.EncodePrefixed(p.PaymasterAndData))
	u, err := p.Unpack()
	require.NoError(t, err)
	require.Equal(t, []byte{0xab, 0xcd}, u.PaymasterData)
	require.Equal(t, []byte{0x11, 0x22, 0x33, 0x44, 0x55}, u.PaymasterSignature)
	again, err := u.Pack()
	require.NoError(t, err)
	require.Equal(t, p.PaymasterAndData, again.PaymasterAndData)

	for _, data := range [][]byte{
		{0xab, 0xcd, 0x00, 0x00, 0x22, 0xe3, 0x25, 0xa2, 0x97, 0x43, 0x96, 0x56},
		{0xab, 0xcd, 0x00, 0x05, 0x22, 0xe3, 0x25, 0xa2, 0x97, 0x43, 0x96, 0x56},
		{0x00, 0x01, 0x22, 0xe3, 0x25, 0xa2, 0x97, 0x43, 0x96, 0x56},
		{0xab, 0x00, 0x01, 0x22, 0xe3, 0x25, 0xa2, 0x97, 0x43, 0x96, 0x57},
	} {
		raw := op
		raw.PaymasterData = data
		raw.PaymasterSignature = nil
		p, err := raw.Pack()
		require.NoError(t, err)
		u, err := p.Unpack()
		require.NoError(t, err)
		require.Equal(t, data, u.PaymasterData)
		require.Nil(t, u.PaymasterSignature)
	}

	empty := op
	empty.PaymasterSignature = []byte{}
	p, err = empty.Pack()
	require.NoError(t, err)
	require.Equal(t, PaymasterDataOffset+2, len(p.PaymasterAndData))

	orphan := op
	orphan.Paymaster, orphan.PaymasterVerificationGasLimit, orphan.PaymasterPostOpGasLimit, orphan.PaymasterData = nil, nil, nil, nil
	require.EqualError(t, orphan.Validate(), "invalid request: paymaster fields are set without a paymaster")
	long := op
	long.PaymasterSignature = make([]byte, 1<<16)
	require.EqualError(t, long.Validate(), "invalid request: paymaster signature is longer than 65535 bytes")
	long.PaymasterSignature = make([]byte, 1<<16-1)
	require.NoError(t, long.Validate())
}

func TestValidationDataIsBlockRange(t *testing.T) {
	cases := []struct {
		name       string
		validAfter uint64
		validUntil uint64
		want       bool
	}{
		{"timestamps", 1767225600, 1767312000, false},
		{"blocks", ValidityBlockRangeFlag | 100, ValidityBlockRangeFlag | 200, true},
		{"only after flagged", ValidityBlockRangeFlag | 100, 200, false},
		{"only until flagged", 100, ValidityBlockRangeFlag | 200, false},
		{"zero until after flagged after", ValidityBlockRangeFlag, MaxValidUntil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, NewValidationData(types.ZeroAddress(), tc.validAfter, tc.validUntil).IsBlockRange())
		})
	}
	var nilData *ValidationData
	require.False(t, nilData.IsBlockRange())

	word := new(big.Int).Lsh(new(big.Int).SetUint64(ValidityBlockRangeFlag|100), 208)
	parsed, err := ParseValidationData(word)
	require.NoError(t, err)
	require.True(t, parsed.IsBlockRange())
	require.Equal(t, uint64(ValidityBlockRangeFlag|100), parsed.ValidAfter)
	require.Equal(t, uint64(MaxValidUntil), parsed.ValidUntil)
}

func TestEncodeDecodePaymasterData(t *testing.T) {
	for _, tc := range []struct {
		name      string
		data      []byte
		signature []byte
		want      string
	}{
		{"no signature", []byte{0x11, 0x22}, nil, "0x1122"},
		{"empty", nil, nil, "0x"},
		{"one byte", []byte{0x11, 0x22}, []byte{0x55}, "0x112255000122e325a297439656"},
		{"signature only", nil, []byte{0x55, 0x66}, "0x5566000222e325a297439656"},
		{"65 bytes", []byte{0x11, 0x22}, bytes.Repeat([]byte{0x55}, 65), "0x1122" + strings.Repeat("55", 65) + "004122e325a297439656"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := (&UserOperation{PaymasterData: tc.data, PaymasterSignature: tc.signature}).EncodePaymasterData()
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(got))
			data, signature := DecodePaymasterData(got)
			require.True(t, bytes.Equal(tc.data, data))
			require.Equal(t, tc.signature, signature)
		})
	}

	for _, raw := range [][]byte{
		{0x00, 0x00, 0x22, 0xe3, 0x25, 0xa2, 0x97, 0x43, 0x96, 0x56},
		{0x00, 0x01, 0x22, 0xe3, 0x25, 0xa2, 0x97, 0x43, 0x96, 0x56},
		{0x55, 0x00, 0x01, 0x22, 0xe3, 0x25, 0xa2, 0x97, 0x43, 0x96, 0x57},
		{0x22, 0xe3, 0x25, 0xa2, 0x97, 0x43, 0x96, 0x56},
	} {
		data, signature := DecodePaymasterData(raw)
		require.Equal(t, raw, data)
		require.Nil(t, signature)
	}

	data := make([]byte, 2, 64)
	data[0], data[1] = 0x11, 0x22
	_ = (&UserOperation{PaymasterData: data, PaymasterSignature: []byte{0x55}}).EncodePaymasterData()
	require.Equal(t, []byte{0x11, 0x22}, data)
	require.Zero(t, data[:3][2])
}

func TestValidateRejectsDoublePaymasterSuffix(t *testing.T) {
	op := UserOperation{
		Sender:                        types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8"),
		Nonce:                         big.NewInt(0),
		CallGasLimit:                  big.NewInt(1),
		VerificationGasLimit:          big.NewInt(1),
		PreVerificationGas:            big.NewInt(1),
		MaxFeePerGas:                  big.NewInt(1),
		MaxPriorityFeePerGas:          big.NewInt(1),
		Paymaster:                     types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444"),
		PaymasterVerificationGasLimit: big.NewInt(1),
		PaymasterPostOpGasLimit:       big.NewInt(1),
		PaymasterData:                 []byte{0x11, 0x55, 0x00, 0x01, 0x22, 0xe3, 0x25, 0xa2, 0x97, 0x43, 0x96, 0x56},
	}
	require.NoError(t, op.Validate())
	op.PaymasterSignature = []byte{0x66}
	require.EqualError(t, op.Validate(), "invalid request: paymaster data already ends with a paymaster signature suffix")
	op.PaymasterData = []byte{0x11, 0x00, 0x00, 0x22, 0xe3, 0x25, 0xa2, 0x97, 0x43, 0x96, 0x56}
	require.NoError(t, op.Validate())
}

func TestRequestsRejectOutOfRangeAmounts(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	top := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	over := new(big.Int).Lsh(big.NewInt(1), 256)

	for _, tc := range []struct {
		msg   string
		build func(x *big.Int) interface{ Validate() error }
	}{
		{"invalid request: withdraw amount is nil or out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewWithdrawToRequest(contract, to, x) }},
	} {
		for _, x := range []*big.Int{big.NewInt(-1), over} {
			r := tc.build(x)
			err := r.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest, "%T %s", r, x)
			require.EqualError(t, err, tc.msg, "%T %s", r, x)
		}
		require.NoError(t, tc.build(top).Validate(), tc.msg)
	}
}

func TestEstimatePreVerificationGasVerificationGasUsed(t *testing.T) {
	signature := make([]byte, 65)
	signature[31], signature[63], signature[64] = 1, 1, 27
	op := &UserOperation{
		Sender:               types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"),
		Nonce:                big.NewInt(0),
		CallData:             bytes.Repeat([]byte{0x11}, 4096),
		VerificationGasLimit: big.NewInt(149395),
		CallGasLimit:         big.NewInt(4005),
		PreVerificationGas:   big.NewInt(21000),
		MaxFeePerGas:         big.NewInt(2000000000),
		MaxPriorityFeePerGas: big.NewInt(1000000000),
		Signature:            signature,
	}

	v0, err := EstimatePreVerificationGas(op, DefaultPreVerificationGasConfig(), 0, false)
	require.NoError(t, err)
	v50k, err := EstimatePreVerificationGas(op, DefaultPreVerificationGasConfig(), 50000, false)
	require.NoError(t, err)
	v100k, err := EstimatePreVerificationGas(op, DefaultPreVerificationGasConfig(), 100000, false)
	require.NoError(t, err)
	require.Equal(t, "192190", v0.String())
	require.Equal(t, "142190", v50k.String())
	require.Equal(t, "107942", v100k.String())
}

func TestEstimatePreVerificationGasFloorThreshold(t *testing.T) {
	signature := make([]byte, 65)
	signature[31], signature[63], signature[64] = 1, 1, 27
	op := &UserOperation{
		Sender:               types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"),
		Nonce:                big.NewInt(0),
		CallData:             bytes.Repeat([]byte{0x11}, 4096),
		VerificationGasLimit: big.NewInt(149395),
		CallGasLimit:         big.NewInt(4005),
		PreVerificationGas:   big.NewInt(21000),
		MaxFeePerGas:         big.NewInt(2000000000),
		MaxPriorityFeePerGas: big.NewInt(1000000000),
		Signature:            signature,
	}
	noFloor := *DefaultPreVerificationGasConfig()
	noFloor.FloorPerTokenGasCost = 0

	var floorSum *big.Int
	var prev *big.Int
	floored, unfloored := 0, 0
	for used := uint64(0); used <= 400000; used += 10000 {
		v, err := EstimatePreVerificationGas(op, DefaultPreVerificationGasConfig(), used, false)
		require.NoError(t, err)
		base, err := EstimatePreVerificationGas(op, &noFloor, used, false)
		require.NoError(t, err)
		require.GreaterOrEqual(t, v.Cmp(base), 0, "used %d: %s is below the no-floor %s", used, v, base)
		if prev != nil {
			require.LessOrEqual(t, v.Cmp(prev), 0, "used %d: %s rises above %s", used, v, prev)
		}
		prev = v

		if v.Cmp(base) == 0 {
			unfloored++
			continue
		}
		floored++
		sum := new(big.Int).Add(v, new(big.Int).SetUint64(used))
		if floorSum == nil {
			floorSum = sum
		}
		require.Zero(t, floorSum.Cmp(sum), "used %d: floor-bound estimate plus used is %s, not %s", used, sum, floorSum)
	}
	require.Positive(t, floored)
	require.Positive(t, unfloored)

	legacy := *DefaultPreVerificationGasConfig()
	legacy.UseEIP7623 = false
	v, err := EstimatePreVerificationGas(op, &legacy, 0, false)
	require.NoError(t, err)
	high, err := EstimatePreVerificationGas(op, &legacy, 400000, false)
	require.NoError(t, err)
	require.Zero(t, v.Cmp(high), "without EIP-7623 used gas %s vs %s", v, high)
}
