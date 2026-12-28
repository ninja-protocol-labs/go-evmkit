package ccip

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestEncodeBasicGenericExtraArgsV3MatchesSolidity(t *testing.T) {
	basic, err := EncodeGenericExtraArgsV3(NewBasicGenericExtraArgsV3(200000, FinalityWaitForFinality()))
	require.NoError(t, err)
	require.Equal(t, "0xa69dd4aa00030d400000000000000000000000", encoding.Hex.EncodePrefixed(basic))
	require.Len(t, basic, GenericExtraArgsV3BaseSize)

	depth, err := EncodeGenericExtraArgsV3(NewBasicGenericExtraArgsV3(500000, NewBlockDepthFinality(12)))
	require.NoError(t, err)
	require.Equal(t, "0xa69dd4aa0007a1200000000c00000000000000", encoding.Hex.EncodePrefixed(depth))

	safe, err := EncodeGenericExtraArgsV3(NewBasicGenericExtraArgsV3(1, FinalityWaitForSafe()))
	require.NoError(t, err)
	require.Equal(t, "0xa69dd4aa000000010001000000000000000000", encoding.Hex.EncodePrefixed(safe))
}

func TestEncodeFullGenericExtraArgsV3MatchesSolidity(t *testing.T) {
	args := &GenericExtraArgsV3{
		GasLimit:                123456,
		RequestedFinalityConfig: NewBlockDepthFinality(7),
		CCVs:                    []types.Address{*types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), {}},
		CCVArgs:                 [][]byte{{0xaa, 0xbb, 0xcc}, {}},
		Executor:                *types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"),
		ExecutorArgs:            []byte{0xbe, 0xef},
		TokenReceiver:           types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333").Bytes(),
		TokenArgs:               []byte{0x01},
	}
	encoded, err := EncodeGenericExtraArgsV3(args)
	require.NoError(t, err)
	require.Equal(t, "0xa69dd4aa0001e24000000007021411111111111111111111111111111111111111110003aabbcc0000001422222222222222222222222222222222222222220002beef143333333333333333333333333333333333333333000101", encoding.Hex.EncodePrefixed(encoded))

	decoded, err := DecodeGenericExtraArgsV3(encoded)
	require.NoError(t, err)
	require.Equal(t, args.GasLimit, decoded.GasLimit)
	require.Equal(t, args.RequestedFinalityConfig, decoded.RequestedFinalityConfig)
	require.Len(t, decoded.CCVs, 2)
	require.True(t, (&decoded.CCVs[0]).Equal(&args.CCVs[0]))
	require.True(t, (&decoded.CCVs[1]).IsZero())
	require.Equal(t, args.CCVArgs, decoded.CCVArgs)
	require.True(t, decoded.Executor.Equal(&args.Executor))
	require.Equal(t, args.ExecutorArgs, decoded.ExecutorArgs)
	require.Equal(t, args.TokenReceiver, decoded.TokenReceiver)
	require.Equal(t, args.TokenArgs, decoded.TokenArgs)
}

func TestEncodeGenericExtraArgsV3Limits(t *testing.T) {
	_, err := EncodeGenericExtraArgsV3(nil)
	require.Error(t, err)

	_, err = EncodeGenericExtraArgsV3(&GenericExtraArgsV3{CCVs: make([]types.Address, 1)})
	require.ErrorIs(t, err, ErrCCVArrayLengthMismatch)

	_, err = EncodeGenericExtraArgsV3(&GenericExtraArgsV3{CCVs: make([]types.Address, 256), CCVArgs: make([][]byte, 256)})
	require.ErrorIs(t, err, ErrInvalidDataLength)

	_, err = EncodeGenericExtraArgsV3(&GenericExtraArgsV3{CCVs: make([]types.Address, 1), CCVArgs: [][]byte{make([]byte, 65536)}})
	require.ErrorIs(t, err, ErrInvalidDataLength)

	_, err = EncodeGenericExtraArgsV3(&GenericExtraArgsV3{ExecutorArgs: make([]byte, 65536)})
	require.ErrorIs(t, err, ErrInvalidDataLength)

	_, err = EncodeGenericExtraArgsV3(&GenericExtraArgsV3{TokenReceiver: make([]byte, 256)})
	require.ErrorIs(t, err, ErrInvalidDataLength)

	_, err = EncodeGenericExtraArgsV3(&GenericExtraArgsV3{TokenArgs: make([]byte, 65536)})
	require.ErrorIs(t, err, ErrInvalidDataLength)

	max, err := EncodeGenericExtraArgsV3(&GenericExtraArgsV3{CCVs: make([]types.Address, 255), CCVArgs: make([][]byte, 255), ExecutorArgs: make([]byte, 65535), TokenReceiver: make([]byte, 255), TokenArgs: make([]byte, 65535)})
	require.NoError(t, err)
	decoded, err := DecodeGenericExtraArgsV3(max)
	require.NoError(t, err)
	require.Len(t, decoded.CCVs, 255)
	require.Len(t, decoded.TokenArgs, 65535)
}

func TestDecodeGenericExtraArgsV3Rejects(t *testing.T) {
	_, err := DecodeGenericExtraArgsV3(make([]byte, GenericExtraArgsV3BaseSize-1))
	require.ErrorIs(t, err, ErrInvalidDataLength)

	wrongTag, err := encoding.Hex.Decode("0x97a657c900030d400000000000000000000000")
	require.NoError(t, err)
	_, err = DecodeGenericExtraArgsV3(wrongTag)
	require.ErrorIs(t, err, ErrInvalidExtraArgsTag)

	badCCV, err := encoding.Hex.Decode("0xa69dd4aa00030d4000000000011311111111111111111111111111111111111111000000000000000000")
	require.NoError(t, err)
	_, err = DecodeGenericExtraArgsV3(badCCV)
	require.ErrorIs(t, err, ErrInvalidAddressLength)

	badExecutor, err := encoding.Hex.Decode("0xa69dd4aa00030d40000000000001aa00000000000000")
	require.NoError(t, err)
	_, err = DecodeGenericExtraArgsV3(badExecutor)
	require.ErrorIs(t, err, ErrInvalidAddressLength)

	trailing, err := encoding.Hex.Decode("0xa69dd4aa00030d40000000000000000000000000")
	require.NoError(t, err)
	_, err = DecodeGenericExtraArgsV3(trailing)
	require.ErrorIs(t, err, ErrInvalidDataLength)

	truncated, err := encoding.Hex.Decode("0xa69dd4aa00030d4000000000010000ff0000000000")
	require.NoError(t, err)
	_, err = DecodeGenericExtraArgsV3(truncated)
	require.ErrorIs(t, err, ErrInvalidDataLength)

	nonCanonical, err := encoding.Hex.Decode("0xa69dd4aa00030d4000000000001400000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	decoded, err := DecodeGenericExtraArgsV3(nonCanonical)
	require.NoError(t, err)
	require.True(t, decoded.Executor.IsZero())
}

func TestEncodeLegacyExtraArgsMatchSolidity(t *testing.T) {
	v1, err := EncodeEVMExtraArgsV1(big.NewInt(300000))
	require.NoError(t, err)
	require.Equal(t, "0x97a657c900000000000000000000000000000000000000000000000000000000000493e0", encoding.Hex.EncodePrefixed(v1))

	v2, err := EncodeGenericExtraArgsV2(big.NewInt(300000), true)
	require.NoError(t, err)
	require.Equal(t, "0x181dcf1000000000000000000000000000000000000000000000000000000000000493e00000000000000000000000000000000000000000000000000000000000000001", encoding.Hex.EncodePrefixed(v2))

	_, err = EncodeEVMExtraArgsV1(nil)
	require.Error(t, err)
	_, err = EncodeGenericExtraArgsV2(new(big.Int).Lsh(big.NewInt(1), 256), false)
	require.Error(t, err)
}

func TestMessageV1MatchesSolidity(t *testing.T) {
	m := &MessageV1{
		SourceChainSelector: 16015286601757825753,
		DestChainSelector:   10344971235874465080,
		MessageNumber:       42,
		ExecutionGasLimit:   250000,
		CCIPReceiveGasLimit: 200000,
		CCVAndExecutorHash:  *types.MustNewHashFromHex("0x7521d1cadbcfa91eec65aa16715b94ffc1c9654ba57ea2ef1a2127bca1127a83"),
		OnRampAddress:       types.MustNewHashFromHex("0x0000000000000000000000008dcf17f298c881a547d91ca4aa3c2ad7568c6777").Bytes(),
		OffRampAddress:      types.MustNewAddressFromHex("0xa137536A3BFd81aD6f090981268b8C2818451d41").Bytes(),
		Sender:              types.MustNewHashFromHex("0x0000000000000000000000009999999999999999999999999999999999999999").Bytes(),
		Receiver:            types.MustNewAddressFromHex("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa").Bytes(),
		DestBlob:            []byte{},
		TokenTransfer: []TokenTransferV1{{
			Amount:             big.NewInt(1_000_000_000_000_000_000),
			SourcePoolAddress:  types.MustNewHashFromHex("0x0000000000000000000000004444444444444444444444444444444444444444").Bytes(),
			SourceTokenAddress: types.MustNewHashFromHex("0x0000000000000000000000005555555555555555555555555555555555555555").Bytes(),
			DestTokenAddress:   types.MustNewAddressFromHex("0x6666666666666666666666666666666666666666").Bytes(),
			TokenReceiver:      types.MustNewAddressFromHex("0x7777777777777777777777777777777777777777").Bytes(),
			ExtraData:          types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000012").Bytes(),
		}},
		Data: []byte("hello ccip"),
	}
	encoded, err := EncodeMessageV1(m)
	require.NoError(t, err)
	require.Equal(t, "0x01de41ba4fc9d91ad98f90b8876dee6538000000000000002a0003d09000030d40000000007521d1cadbcfa91eec65aa16715b94ffc1c9654ba57ea2ef1a2127bca1127a83200000000000000000000000008dcf17f298c881a547d91ca4aa3c2ad7568c677714a137536a3bfd81ad6f090981268b8c2818451d4120000000000000000000000000999999999999999999999999999999999999999914aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa000000af010000000000000000000000000000000000000000000000000de0b6b3a764000020000000000000000000000000444444444444444444444444444444444444444420000000000000000000000000555555555555555555555555555555555555555514666666666666666666666666666666666666666614777777777777777777777777777777777777777700200000000000000000000000000000000000000000000000000000000000000012000a68656c6c6f2063636970", encoding.Hex.EncodePrefixed(encoded))
	require.Equal(t, "0x6bcaeeed69846ce4df17f60a10f72e950696d630902d5499fabc8e58caaa808e", MessageID(encoded).String())

	decoded, err := DecodeMessageV1(encoded)
	require.NoError(t, err)
	again, err := EncodeMessageV1(decoded)
	require.NoError(t, err)
	require.Equal(t, encoded, again)
	require.Equal(t, m.MessageNumber, decoded.MessageNumber)
	require.Len(t, decoded.TokenTransfer, 1)
	require.Zero(t, decoded.TokenTransfer[0].Amount.Cmp(m.TokenTransfer[0].Amount))
	require.Equal(t, m.Data, decoded.Data)

	m.TokenTransfer = nil
	m.Data = nil
	empty, err := EncodeMessageV1(m)
	require.NoError(t, err)
	require.Equal(t, "0x01de41ba4fc9d91ad98f90b8876dee6538000000000000002a0003d09000030d40000000007521d1cadbcfa91eec65aa16715b94ffc1c9654ba57ea2ef1a2127bca1127a83200000000000000000000000008dcf17f298c881a547d91ca4aa3c2ad7568c677714a137536a3bfd81ad6f090981268b8c2818451d4120000000000000000000000000999999999999999999999999999999999999999914aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa000000000000", encoding.Hex.EncodePrefixed(empty))
	decodedEmpty, err := DecodeMessageV1(empty)
	require.NoError(t, err)
	require.Empty(t, decodedEmpty.TokenTransfer)
	require.Empty(t, decodedEmpty.Data)
}

func TestDecodeMessageV1Rejects(t *testing.T) {
	_, err := DecodeMessageV1(make([]byte, MessageV1BaseSize-1))
	require.ErrorIs(t, err, ErrInvalidDataLength)

	wrongVersion := make([]byte, MessageV1BaseSize)
	wrongVersion[0] = 2
	_, err = DecodeMessageV1(wrongVersion)
	require.ErrorIs(t, err, ErrInvalidEncodingVersion)

	minimal := make([]byte, MessageV1BaseSize)
	minimal[0] = 1
	decoded, err := DecodeMessageV1(minimal)
	require.NoError(t, err)
	require.Empty(t, decoded.OnRampAddress)

	_, err = DecodeMessageV1(append(minimal, 0))
	require.ErrorIs(t, err, ErrInvalidDataLength)
	require.ErrorContains(t, err, "MESSAGE_FINAL_OFFSET")

	longSender := make([]byte, MessageV1BaseSize)
	longSender[0] = 1
	longSender[71] = 200
	_, err = DecodeMessageV1(longSender)
	require.ErrorIs(t, err, ErrInvalidDataLength)
	require.ErrorContains(t, err, "MESSAGE_SENDER_CONTENT")

	badTransfer := make([]byte, MessageV1BaseSize)
	badTransfer[0] = 1
	badTransfer[76] = 1
	badTransfer = append(badTransfer[:77], append([]byte{2}, badTransfer[77:]...)...)
	_, err = DecodeMessageV1(badTransfer)
	require.ErrorIs(t, err, ErrInvalidEncodingVersion)

	shortTransfer := make([]byte, MessageV1BaseSize)
	shortTransfer[0] = 1
	shortTransfer[76] = 9
	_, err = DecodeMessageV1(shortTransfer)
	require.ErrorIs(t, err, ErrInvalidDataLength)
	require.ErrorContains(t, err, "MESSAGE_TOKEN_TRANSFER_CONTENT")
}

func TestEncodeMessageV1Limits(t *testing.T) {
	_, err := EncodeMessageV1(nil)
	require.Error(t, err)
	_, err = EncodeMessageV1(&MessageV1{Sender: make([]byte, 256)})
	require.ErrorIs(t, err, ErrInvalidDataLength)
	_, err = EncodeMessageV1(&MessageV1{Data: make([]byte, 65536)})
	require.ErrorIs(t, err, ErrInvalidDataLength)
	_, err = EncodeMessageV1(&MessageV1{TokenTransfer: make([]TokenTransferV1, 2)})
	require.ErrorIs(t, err, ErrInvalidDataLength)
	_, err = EncodeMessageV1(&MessageV1{TokenTransfer: []TokenTransferV1{{}}})
	require.Error(t, err)
	_, err = EncodeTokenTransferV1(&TokenTransferV1{Amount: big.NewInt(-1)})
	require.Error(t, err)
	_, err = EncodeTokenTransferV1(&TokenTransferV1{Amount: big.NewInt(1), ExtraData: make([]byte, 65536)})
	require.ErrorIs(t, err, ErrInvalidDataLength)
}

func TestComputeCCVAndExecutorHashMatchesSolidity(t *testing.T) {
	h, err := ComputeCCVAndExecutorHash([]types.Address{*types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), {}}, types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"))
	require.NoError(t, err)
	require.Equal(t, "0xb957b231baa951edbb99ff63f8b124b2746be28909331292048ee5fcf580d0f0", h.String())
	_, err = ComputeCCVAndExecutorHash(nil, nil)
	require.Error(t, err)
}

func TestFinalityConfig(t *testing.T) {
	require.NoError(t, FinalityWaitForFinality().Validate())
	require.NoError(t, FinalityWaitForSafe().Validate())
	require.NoError(t, NewBlockDepthFinality(65535).Validate())
	require.Equal(t, uint16(65535), NewBlockDepthFinality(65535).BlockDepth())
	require.Equal(t, uint16(1), FinalityWaitForSafe().Flags())
	require.ErrorIs(t, FinalityConfig{0x00, 0x01, 0x00, 0x07}.Validate(), ErrRequestedFinalityCanOnlyHaveOneMode)
	require.ErrorIs(t, FinalityConfig{0x00, 0x03, 0x00, 0x00}.Validate(), ErrRequestedFinalityCanOnlyHaveOneMode)
	require.NoError(t, FinalityConfig{0x80, 0x00, 0x00, 0x00}.Validate())
}

func TestEVMAddressRoundTrip(t *testing.T) {
	addr := types.MustNewAddressFromHex("0x88A2d74F47a237a62e7A51cdDa67270CE381555e")
	encoded, err := EncodeEVMAddress(addr)
	require.NoError(t, err)
	require.Len(t, encoded, 32)
	decoded, err := DecodeEVMAddress(encoded)
	require.NoError(t, err)
	require.True(t, decoded.Equal(addr))

	_, err = DecodeEVMAddress(addr.Bytes())
	require.Error(t, err)
	dirty := append([]byte{}, encoded...)
	dirty[0] = 1
	_, err = DecodeEVMAddress(dirty)
	require.Error(t, err)
	_, err = EncodeEVMAddress(nil)
	require.Error(t, err)
}

func TestConvertAmount(t *testing.T) {
	same, err := ConvertAmount(big.NewInt(5), 6, 6)
	require.NoError(t, err)
	require.Equal(t, "5", same.String())
	down, err := ConvertAmount(big.NewInt(1_999_999_999_999), 18, 6)
	require.NoError(t, err)
	require.Equal(t, "1", down.String())
	up, err := ConvertAmount(big.NewInt(1), 6, 18)
	require.NoError(t, err)
	require.Equal(t, "1000000000000", up.String())
	_, err = ConvertAmount(big.NewInt(1), 0, 78)
	require.ErrorIs(t, err, ErrOverflowDetected)
	_, err = ConvertAmount(big.NewInt(1), 78, 0)
	require.ErrorIs(t, err, ErrOverflowDetected)
	_, err = ConvertAmount(new(big.Int).Lsh(big.NewInt(1), 255), 0, 1)
	require.ErrorIs(t, err, ErrOverflowDetected)
	_, err = ConvertAmount(nil, 0, 0)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)

	wide := new(big.Int).Lsh(big.NewInt(1), 256)
	maxU256 := new(big.Int).Sub(wide, big.NewInt(1))
	for _, d := range [][2]uint8{{18, 18}, {18, 6}, {6, 18}} {
		_, err = ConvertAmount(wide, d[0], d[1])
		require.ErrorIs(t, err, bind.ErrInvalidRequest, d)
		require.NotErrorIs(t, err, ErrOverflowDetected, d)
		_, err = ConvertAmount(big.NewInt(-1), d[0], d[1])
		require.ErrorIs(t, err, bind.ErrInvalidRequest, d)
	}
	for _, amount := range []*big.Int{big.NewInt(0), big.NewInt(1), maxU256} {
		out, err := ConvertAmount(amount, 18, 18)
		require.NoError(t, err)
		require.Zero(t, out.Cmp(amount))
	}
	down, err = ConvertAmount(maxU256, 77, 0)
	require.NoError(t, err)
	require.Equal(t, new(big.Int).Quo(maxU256, new(big.Int).Exp(big.NewInt(10), big.NewInt(77), nil)).String(), down.String())
	_, err = ConvertAmount(maxU256, 0, 1)
	require.ErrorIs(t, err, ErrOverflowDetected)
	up, err = ConvertAmount(big.NewInt(1), 0, 77)
	require.NoError(t, err)
	require.Equal(t, new(big.Int).Exp(big.NewInt(10), big.NewInt(77), nil).String(), up.String())
	down, err = ConvertAmount(big.NewInt(999_999), 6, 0)
	require.NoError(t, err)
	require.Zero(t, down.Sign())
}

func TestEVM2AnyMessageValidate(t *testing.T) {
	token := types.MustNewAddressFromHex("0xFd57b4ddBf88a4e07fF4e34C487b99af2Fe82a05")
	receiver := make([]byte, 32)
	require.NoError(t, NewEVM2AnyMessage(receiver, nil, nil, nil, nil).Validate())
	require.NoError(t, NewEVM2AnyMessage(receiver, make([]byte, 65535), []EVMTokenAmount{*NewEVMTokenAmount(token, big.NewInt(1))}, token, nil).Validate())
	require.True(t, NewEVM2AnyMessage(receiver, nil, nil, nil, nil).PaysNative())
	require.True(t, NewEVM2AnyMessage(receiver, nil, nil, new(types.Address), nil).PaysNative())
	require.False(t, NewEVM2AnyMessage(receiver, nil, nil, token, nil).PaysNative())

	var nilMessage *EVM2AnyMessage
	require.ErrorIs(t, nilMessage.Validate(), bind.ErrInvalidRequest)
	require.ErrorIs(t, NewEVM2AnyMessage(nil, nil, nil, nil, nil).Validate(), bind.ErrInvalidRequest)
	require.ErrorIs(t, NewEVM2AnyMessage(make([]byte, 256), nil, nil, nil, nil).Validate(), bind.ErrInvalidRequest)
	require.ErrorIs(t, NewEVM2AnyMessage(receiver, make([]byte, 65536), nil, nil, nil).Validate(), bind.ErrInvalidRequest)
	require.ErrorIs(t, NewEVM2AnyMessage(receiver, nil, []EVMTokenAmount{*NewEVMTokenAmount(token, big.NewInt(1)), *NewEVMTokenAmount(token, big.NewInt(1))}, nil, nil).Validate(), bind.ErrInvalidRequest)
	require.ErrorIs(t, NewEVM2AnyMessage(receiver, nil, []EVMTokenAmount{*NewEVMTokenAmount(nil, big.NewInt(1))}, nil, nil).Validate(), bind.ErrInvalidRequest)
	require.ErrorIs(t, NewEVM2AnyMessage(receiver, nil, []EVMTokenAmount{*NewEVMTokenAmount(new(types.Address), big.NewInt(1))}, nil, nil).Validate(), bind.ErrInvalidRequest)
	require.ErrorIs(t, NewEVM2AnyMessage(receiver, nil, []EVMTokenAmount{*NewEVMTokenAmount(token, nil)}, nil, nil).Validate(), bind.ErrInvalidRequest)
	require.ErrorIs(t, NewEVM2AnyMessage(receiver, nil, []EVMTokenAmount{*NewEVMTokenAmount(token, big.NewInt(0))}, nil, nil).Validate(), bind.ErrInvalidRequest)
	require.ErrorIs(t, NewEVM2AnyMessage(receiver, nil, []EVMTokenAmount{*NewEVMTokenAmount(token, new(big.Int).Lsh(big.NewInt(1), 256))}, nil, nil).Validate(), bind.ErrInvalidRequest)
}

func TestNoExecutionAddress(t *testing.T) {
	require.Equal(t, "0xEBa517d200000000000000000000000000000000", NoExecutionAddress().String())
}

func TestCodecConstantsReturnCopies(t *testing.T) {
	before, err := EncodeGenericExtraArgsV3(NewBasicGenericExtraArgsV3(200000, FinalityWaitForFinality()))
	require.NoError(t, err)
	v2, err := EncodeGenericExtraArgsV2(big.NewInt(200000), true)
	require.NoError(t, err)
	v1, err := EncodeEVMExtraArgsV1(big.NewInt(200000))
	require.NoError(t, err)

	v3tag := GenericExtraArgsV3Tag()
	v3tag[0] = 0xff
	v2tag := GenericExtraArgsV2Tag()
	v2tag[0] = 0xff
	v1tag := EVMExtraArgsV1Tag()
	v1tag[0] = 0xff
	noExec := NoExecutionTag()
	noExec[0] = 0xff
	safe := FinalityWaitForSafe()
	safe[1] = 0x02
	addr := NoExecutionAddress()
	*addr = *types.NewAddressFromBytes(make([]byte, 20))

	require.Equal(t, [4]byte{0xa6, 0x9d, 0xd4, 0xaa}, GenericExtraArgsV3Tag())
	require.Equal(t, [4]byte{0x18, 0x1d, 0xcf, 0x10}, GenericExtraArgsV2Tag())
	require.Equal(t, [4]byte{0x97, 0xa6, 0x57, 0xc9}, EVMExtraArgsV1Tag())
	require.Equal(t, [4]byte{0xeb, 0xa5, 0x17, 0xd2}, NoExecutionTag())
	require.Equal(t, FinalityConfig{0x00, 0x01, 0x00, 0x00}, FinalityWaitForSafe())
	require.Equal(t, FinalityConfig{}, FinalityWaitForFinality())
	require.Equal(t, "0xEBa517d200000000000000000000000000000000", NoExecutionAddress().String())

	after, err := EncodeGenericExtraArgsV3(NewBasicGenericExtraArgsV3(200000, FinalityWaitForFinality()))
	require.NoError(t, err)
	require.Equal(t, before, after)
	v2After, err := EncodeGenericExtraArgsV2(big.NewInt(200000), true)
	require.NoError(t, err)
	require.Equal(t, v2, v2After)
	v1After, err := EncodeEVMExtraArgsV1(big.NewInt(200000))
	require.NoError(t, err)
	require.Equal(t, v1, v1After)
	decoded, err := DecodeGenericExtraArgsV3(after)
	require.NoError(t, err)
	require.Equal(t, uint32(200000), decoded.GasLimit)
}

func TestEVM2AnyMessageValidatesV3Finality(t *testing.T) {
	receiver, err := EncodeEVMAddress(types.MustNewAddressFromHex("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"))
	require.NoError(t, err)
	for _, tc := range []struct {
		finality FinalityConfig
		ok       bool
	}{
		{FinalityWaitForFinality(), true},
		{FinalityWaitForSafe(), true},
		{NewBlockDepthFinality(5), true},
		{FinalityConfig{0x00, 0x03, 0x00, 0x00}, false},
		{FinalityConfig{0x00, 0x01, 0x00, 0x01}, false},
	} {
		args := NewBasicGenericExtraArgsV3(200_000, tc.finality)
		extra, err := EncodeGenericExtraArgsV3(args)
		require.NoError(t, err)
		err = NewEVM2AnyMessage(receiver, nil, nil, nil, extra).Validate()
		if tc.ok {
			require.NoError(t, err, tc.finality)
			require.NoError(t, args.Validate(), tc.finality)
			continue
		}
		require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.finality)
		require.ErrorIs(t, err, ErrRequestedFinalityCanOnlyHaveOneMode, tc.finality)
		require.ErrorIs(t, args.Validate(), ErrRequestedFinalityCanOnlyHaveOneMode, tc.finality)
	}

	tag := GenericExtraArgsV3Tag()
	truncated := append(tag[:], 0x00)
	require.ErrorIs(t, NewEVM2AnyMessage(receiver, nil, nil, nil, truncated).Validate(), bind.ErrInvalidRequest)
	require.NoError(t, NewEVM2AnyMessage(receiver, nil, nil, nil, []byte{0xde, 0xad, 0xbe, 0xef, 0x00}).Validate())
	require.ErrorIs(t, (*GenericExtraArgsV3)(nil).Validate(), bind.ErrInvalidRequest)
}
