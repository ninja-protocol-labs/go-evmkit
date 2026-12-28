package ccip

import (
	"fmt"
	"math/big"
	"slices"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Tags from Client, ExtraArgsCodec and MessageV1Codec; read them through the exported functions, which return copies.
var (
	evmExtraArgsV1Tag       = [4]byte{0x97, 0xa6, 0x57, 0xc9}
	genericExtraArgsV2Tag   = [4]byte{0x18, 0x1d, 0xcf, 0x10}
	genericExtraArgsV3Tag   = [4]byte{0xa6, 0x9d, 0xd4, 0xaa}
	noExecutionTag          = [4]byte{0xeb, 0xa5, 0x17, 0xd2}
	noExecutionAddress      = types.NewAddressFromBytes([]byte{0xeb, 0xa5, 0x17, 0xd2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0})
	genericExtraArgsV2Types = abi.NewTypes(abi.Uint256, abi.Bool)
	evmAddressTypes         = abi.NewTypes(abi.Address)
)

// EVMExtraArgsV1Tag returns Client.EVM_EXTRA_ARGS_V1_TAG.
func EVMExtraArgsV1Tag() [4]byte {
	return evmExtraArgsV1Tag
}

// GenericExtraArgsV2Tag returns Client.GENERIC_EXTRA_ARGS_V2_TAG.
func GenericExtraArgsV2Tag() [4]byte {
	return genericExtraArgsV2Tag
}

// GenericExtraArgsV3Tag returns ExtraArgsCodec.GENERIC_EXTRA_ARGS_V3_TAG.
func GenericExtraArgsV3Tag() [4]byte {
	return genericExtraArgsV3Tag
}

// NoExecutionTag returns MessageV1Codec's NO_EXECUTION tag, the first bytes of NoExecutionAddress.
func NoExecutionTag() [4]byte {
	return noExecutionTag
}

// NoExecutionAddress returns a fresh copy of the executor address that asks for no execution on the destination.
func NoExecutionAddress() *types.Address {
	return noExecutionAddress.Copy()
}

const (
	// MaxNumberOfTokens is MessageV1Codec.MAX_NUMBER_OF_TOKENS, the token limit of one message.
	MaxNumberOfTokens = 1
	// GenericExtraArgsV3BaseSize is the length of extraArgs V3 with no verifiers and every optional field empty.
	GenericExtraArgsV3BaseSize = 4 + 4 + 4 + 1 + 1 + 2 + 1 + 2
	// MessageV1BaseSize is MessageV1Codec.MESSAGE_V1_BASE_SIZE, a message with every variable field empty.
	MessageV1BaseSize = 1 + 8 + 8 + 8 + 4 + 4 + 4 + 32 + 1 + 1 + 1 + 1 + 2 + 2 + 2
)

// EncodeEVMAddress returns abi.encode(addr), the 32-byte form of EVM2AnyMessage.Receiver and of MessageV1 source-side fields; MessageV1 destination fields hold 20 raw bytes for an EVM destination instead.
func EncodeEVMAddress(addr *types.Address) ([]byte, error) {
	data, err := abi.Pack(evmAddressTypes, addr)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeEVMAddress: %w", err)
	}
	return data, nil
}

// DecodeEVMAddress reads abi.encode(address) only, rejecting other lengths and dirty high bytes but not the precompile range Internal._validateEVMAddress also refuses; use types.NewAddressFromBytes after a length check for 20-byte MessageV1 destination fields.
func DecodeEVMAddress(data []byte) (*types.Address, error) {
	if len(data) != 32 {
		return nil, fmt.Errorf("ccip: decodeEVMAddress: %d bytes, not 32", len(data))
	}
	vals, err := abi.Unpack(evmAddressTypes, data)
	if err != nil {
		return nil, fmt.Errorf("ccip: decodeEVMAddress: %w", err)
	}
	addr, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeEVMAddress: unexpected decoded type for address: %T", vals[0])
	}
	return addr, nil
}

// EncodeEVMExtraArgsV1 returns Client._argsToBytes(EVMExtraArgsV1(gasLimit)).
func EncodeEVMExtraArgsV1(gasLimit *big.Int) ([]byte, error) {
	data, err := abi.Pack(abi.NewTypes(abi.Uint256), gasLimit)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeEVMExtraArgsV1: %w", err)
	}
	return slices.Concat(evmExtraArgsV1Tag[:], data), nil
}

// EncodeGenericExtraArgsV2 returns Client._argsToBytes(GenericExtraArgsV2), which 2.0 lanes accept but whose out-of-order flag they ignore.
func EncodeGenericExtraArgsV2(gasLimit *big.Int, allowOutOfOrderExecution bool) ([]byte, error) {
	data, err := abi.Pack(genericExtraArgsV2Types, gasLimit, allowOutOfOrderExecution)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeGenericExtraArgsV2: %w", err)
	}
	return slices.Concat(genericExtraArgsV2Tag[:], data), nil
}

// EncodeGenericExtraArgsV3 mirrors ExtraArgsCodec._encodeGenericExtraArgsV3, writing zero addresses with length 0.
func EncodeGenericExtraArgsV3(args *GenericExtraArgsV3) ([]byte, error) {
	if args == nil {
		return nil, fmt.Errorf("ccip: encodeGenericExtraArgsV3: extra args are nil")
	}
	if len(args.CCVs) != len(args.CCVArgs) {
		return nil, fmt.Errorf("ccip: encodeGenericExtraArgsV3: %w: %d ccvs, %d ccvArgs", ErrCCVArrayLengthMismatch, len(args.CCVs), len(args.CCVArgs))
	}
	if len(args.CCVs) > 255 {
		return nil, fmt.Errorf("ccip: encodeGenericExtraArgsV3: %w: %d ccvs, not at most 255", ErrInvalidDataLength, len(args.CCVs))
	}
	if len(args.ExecutorArgs) > 65535 {
		return nil, fmt.Errorf("ccip: encodeGenericExtraArgsV3: %w: executorArgs is %d bytes, not at most 65535", ErrInvalidDataLength, len(args.ExecutorArgs))
	}
	if len(args.TokenReceiver) > 255 {
		return nil, fmt.Errorf("ccip: encodeGenericExtraArgsV3: %w: tokenReceiver is %d bytes, not at most 255", ErrInvalidDataLength, len(args.TokenReceiver))
	}
	if len(args.TokenArgs) > 65535 {
		return nil, fmt.Errorf("ccip: encodeGenericExtraArgsV3: %w: tokenArgs is %d bytes, not at most 65535", ErrInvalidDataLength, len(args.TokenArgs))
	}

	parts := make([][]byte, 0, 4+4*len(args.CCVs)+8)
	parts = append(parts, genericExtraArgsV3Tag[:], ops.Append(nil, args.GasLimit), args.RequestedFinalityConfig[:], []byte{byte(len(args.CCVs))})
	for i := range args.CCVs {
		if len(args.CCVArgs[i]) > 65535 {
			return nil, fmt.Errorf("ccip: encodeGenericExtraArgsV3: %w: ccvArgs[%d] is %d bytes, not at most 65535", ErrInvalidDataLength, i, len(args.CCVArgs[i]))
		}
		if (&args.CCVs[i]).IsZero() {
			parts = append(parts, []byte{0})
		} else {
			parts = append(parts, []byte{types.AddressLength}, (&args.CCVs[i]).Bytes())
		}
		parts = append(parts, ops.Append(nil, uint16(len(args.CCVArgs[i]))), args.CCVArgs[i])
	}
	if args.Executor.IsZero() {
		parts = append(parts, []byte{0})
	} else {
		parts = append(parts, []byte{types.AddressLength}, args.Executor.Bytes())
	}
	parts = append(parts,
		ops.Append(nil, uint16(len(args.ExecutorArgs))), args.ExecutorArgs,
		[]byte{byte(len(args.TokenReceiver))}, args.TokenReceiver,
		ops.Append(nil, uint16(len(args.TokenArgs))), args.TokenArgs,
	)
	return slices.Concat(parts...), nil
}

// DecodeGenericExtraArgsV3 mirrors ExtraArgsCodec._decodeGenericExtraArgsV3, which takes address lengths 0 or 20 and no trailing bytes.
func DecodeGenericExtraArgsV3(data []byte) (*GenericExtraArgsV3, error) {
	if len(data) < GenericExtraArgsV3BaseSize {
		return nil, fmt.Errorf("ccip: decodeGenericExtraArgsV3: %w: %d bytes, not at least %d", ErrInvalidDataLength, len(data), GenericExtraArgsV3BaseSize)
	}
	if [4]byte(data[:4]) != genericExtraArgsV3Tag {
		return nil, fmt.Errorf("ccip: decodeGenericExtraArgsV3: %w: %#x, not %#x", ErrInvalidExtraArgsTag, data[:4], genericExtraArgsV3Tag[:])
	}

	args := &GenericExtraArgsV3{
		GasLimit:                ops.Tail[uint32](data[4:8]),
		RequestedFinalityConfig: FinalityConfig(data[8:12]),
	}
	n := int(data[12])
	off := 13
	args.CCVs = make([]types.Address, n)
	args.CCVArgs = make([][]byte, n)
	for i := range n {
		if off >= len(data) {
			return nil, fmt.Errorf("ccip: decodeGenericExtraArgsV3: %w: ccvs[%d] address length at %d", ErrInvalidDataLength, i, off)
		}
		size := int(data[off])
		off++
		if size != 0 && size != types.AddressLength {
			return nil, fmt.Errorf("ccip: decodeGenericExtraArgsV3: %w: ccvs[%d] is %d bytes, not 0 or 20", ErrInvalidAddressLength, i, size)
		}
		if off+size > len(data) {
			return nil, fmt.Errorf("ccip: decodeGenericExtraArgsV3: %w: ccvs[%d] address at %d", ErrInvalidDataLength, i, off)
		}
		args.CCVs[i] = *types.NewAddressFromBytes(data[off : off+size])
		off += size
		if off+2 > len(data) {
			return nil, fmt.Errorf("ccip: decodeGenericExtraArgsV3: %w: ccvArgs[%d] length at %d", ErrInvalidDataLength, i, off)
		}
		size = int(ops.Tail[uint16](data[off : off+2]))
		off += 2
		if off+size > len(data) {
			return nil, fmt.Errorf("ccip: decodeGenericExtraArgsV3: %w: ccvArgs[%d] content at %d", ErrInvalidDataLength, i, off)
		}
		args.CCVArgs[i] = slices.Clone(data[off : off+size])
		off += size
	}

	if off >= len(data) {
		return nil, fmt.Errorf("ccip: decodeGenericExtraArgsV3: %w: executor length at %d", ErrInvalidDataLength, off)
	}
	size := int(data[off])
	off++
	if size != 0 && size != types.AddressLength {
		return nil, fmt.Errorf("ccip: decodeGenericExtraArgsV3: %w: executor is %d bytes, not 0 or 20", ErrInvalidAddressLength, size)
	}
	if off+size > len(data) {
		return nil, fmt.Errorf("ccip: decodeGenericExtraArgsV3: %w: executor at %d", ErrInvalidDataLength, off)
	}
	args.Executor = *types.NewAddressFromBytes(data[off : off+size])
	off += size

	if off+2 > len(data) {
		return nil, fmt.Errorf("ccip: decodeGenericExtraArgsV3: %w: executorArgs length at %d", ErrInvalidDataLength, off)
	}
	size = int(ops.Tail[uint16](data[off : off+2]))
	off += 2
	if off+size > len(data) {
		return nil, fmt.Errorf("ccip: decodeGenericExtraArgsV3: %w: executorArgs content at %d", ErrInvalidDataLength, off)
	}
	args.ExecutorArgs = slices.Clone(data[off : off+size])
	off += size

	if off >= len(data) {
		return nil, fmt.Errorf("ccip: decodeGenericExtraArgsV3: %w: tokenReceiver length at %d", ErrInvalidDataLength, off)
	}
	size = int(data[off])
	off++
	if off+size > len(data) {
		return nil, fmt.Errorf("ccip: decodeGenericExtraArgsV3: %w: tokenReceiver content at %d", ErrInvalidDataLength, off)
	}
	args.TokenReceiver = slices.Clone(data[off : off+size])
	off += size

	if off+2 > len(data) {
		return nil, fmt.Errorf("ccip: decodeGenericExtraArgsV3: %w: tokenArgs length at %d", ErrInvalidDataLength, off)
	}
	size = int(ops.Tail[uint16](data[off : off+2]))
	off += 2
	if off+size > len(data) {
		return nil, fmt.Errorf("ccip: decodeGenericExtraArgsV3: %w: tokenArgs content at %d", ErrInvalidDataLength, off)
	}
	args.TokenArgs = slices.Clone(data[off : off+size])
	off += size

	if off != len(data) {
		return nil, fmt.Errorf("ccip: decodeGenericExtraArgsV3: %w: %d trailing bytes", ErrInvalidDataLength, len(data)-off)
	}
	return args, nil
}

// EncodeTokenTransferV1 mirrors MessageV1Codec._encodeTokenTransferV1.
func EncodeTokenTransferV1(t *TokenTransferV1) ([]byte, error) {
	if t == nil {
		return nil, fmt.Errorf("ccip: encodeTokenTransferV1: token transfer is nil")
	}
	if t.Amount == nil || t.Amount.Sign() < 0 || t.Amount.BitLen() > 256 {
		return nil, fmt.Errorf("ccip: encodeTokenTransferV1: amount %v is not a uint256", t.Amount)
	}
	if len(t.SourcePoolAddress) > 255 {
		return nil, fmt.Errorf("ccip: encodeTokenTransferV1: %w: sourcePoolAddress is %d bytes, not at most 255", ErrInvalidDataLength, len(t.SourcePoolAddress))
	}
	if len(t.SourceTokenAddress) > 255 {
		return nil, fmt.Errorf("ccip: encodeTokenTransferV1: %w: sourceTokenAddress is %d bytes, not at most 255", ErrInvalidDataLength, len(t.SourceTokenAddress))
	}
	if len(t.DestTokenAddress) > 255 {
		return nil, fmt.Errorf("ccip: encodeTokenTransferV1: %w: destTokenAddress is %d bytes, not at most 255", ErrInvalidDataLength, len(t.DestTokenAddress))
	}
	if len(t.TokenReceiver) > 255 {
		return nil, fmt.Errorf("ccip: encodeTokenTransferV1: %w: tokenReceiver is %d bytes, not at most 255", ErrInvalidDataLength, len(t.TokenReceiver))
	}
	if len(t.ExtraData) > 65535 {
		return nil, fmt.Errorf("ccip: encodeTokenTransferV1: %w: extraData is %d bytes, not at most 65535", ErrInvalidDataLength, len(t.ExtraData))
	}

	return slices.Concat(
		[]byte{1},
		t.Amount.FillBytes(make([]byte, 32)),
		[]byte{byte(len(t.SourcePoolAddress))}, t.SourcePoolAddress,
		[]byte{byte(len(t.SourceTokenAddress))}, t.SourceTokenAddress,
		[]byte{byte(len(t.DestTokenAddress))}, t.DestTokenAddress,
		[]byte{byte(len(t.TokenReceiver))}, t.TokenReceiver,
		ops.Append(nil, uint16(len(t.ExtraData))), t.ExtraData,
	), nil
}

// EncodeMessageV1 mirrors MessageV1Codec._encodeMessageV1, so MessageID of its result is the message id.
func EncodeMessageV1(m *MessageV1) ([]byte, error) {
	if m == nil {
		return nil, fmt.Errorf("ccip: encodeMessageV1: message is nil")
	}
	if len(m.OnRampAddress) > 255 {
		return nil, fmt.Errorf("ccip: encodeMessageV1: %w: onRampAddress is %d bytes, not at most 255", ErrInvalidDataLength, len(m.OnRampAddress))
	}
	if len(m.OffRampAddress) > 255 {
		return nil, fmt.Errorf("ccip: encodeMessageV1: %w: offRampAddress is %d bytes, not at most 255", ErrInvalidDataLength, len(m.OffRampAddress))
	}
	if len(m.Sender) > 255 {
		return nil, fmt.Errorf("ccip: encodeMessageV1: %w: sender is %d bytes, not at most 255", ErrInvalidDataLength, len(m.Sender))
	}
	if len(m.Receiver) > 255 {
		return nil, fmt.Errorf("ccip: encodeMessageV1: %w: receiver is %d bytes, not at most 255", ErrInvalidDataLength, len(m.Receiver))
	}
	if len(m.DestBlob) > 65535 {
		return nil, fmt.Errorf("ccip: encodeMessageV1: %w: destBlob is %d bytes, not at most 65535", ErrInvalidDataLength, len(m.DestBlob))
	}
	if len(m.TokenTransfer) > MaxNumberOfTokens {
		return nil, fmt.Errorf("ccip: encodeMessageV1: %w: %d token transfers, not at most %d", ErrInvalidDataLength, len(m.TokenTransfer), MaxNumberOfTokens)
	}
	if len(m.Data) > 65535 {
		return nil, fmt.Errorf("ccip: encodeMessageV1: %w: data is %d bytes, not at most 65535", ErrInvalidDataLength, len(m.Data))
	}
	var transfer []byte
	if len(m.TokenTransfer) > 0 {
		var err error
		transfer, err = EncodeTokenTransferV1(&m.TokenTransfer[0])
		if err != nil {
			return nil, fmt.Errorf("ccip: encodeMessageV1: %w", err)
		}
		if len(transfer) > 65535 {
			return nil, fmt.Errorf("ccip: encodeMessageV1: %w: token transfer is %d bytes, not at most 65535", ErrInvalidDataLength, len(transfer))
		}
	}

	return slices.Concat(
		[]byte{1},
		ops.Append(nil, m.SourceChainSelector),
		ops.Append(nil, m.DestChainSelector),
		ops.Append(nil, m.MessageNumber),
		ops.Append(nil, m.ExecutionGasLimit),
		ops.Append(nil, m.CCIPReceiveGasLimit),
		m.Finality[:],
		m.CCVAndExecutorHash.Bytes(),
		[]byte{byte(len(m.OnRampAddress))}, m.OnRampAddress,
		[]byte{byte(len(m.OffRampAddress))}, m.OffRampAddress,
		[]byte{byte(len(m.Sender))}, m.Sender,
		[]byte{byte(len(m.Receiver))}, m.Receiver,
		ops.Append(nil, uint16(len(m.DestBlob))), m.DestBlob,
		ops.Append(nil, uint16(len(transfer))), transfer,
		ops.Append(nil, uint16(len(m.Data))), m.Data,
	), nil
}

// DecodeMessageV1 mirrors MessageV1Codec._decodeMessageV1, naming the failing field like its EncodingErrorLocation.
func DecodeMessageV1(data []byte) (*MessageV1, error) {
	if len(data) < MessageV1BaseSize {
		return nil, fmt.Errorf("ccip: decodeMessageV1: %w: MESSAGE_MIN_SIZE, %d bytes, not at least %d", ErrInvalidDataLength, len(data), MessageV1BaseSize)
	}
	if data[0] != 1 {
		return nil, fmt.Errorf("ccip: decodeMessageV1: %w: %d, not 1", ErrInvalidEncodingVersion, data[0])
	}
	m := &MessageV1{
		SourceChainSelector: ops.Tail[uint64](data[1:9]),
		DestChainSelector:   ops.Tail[uint64](data[9:17]),
		MessageNumber:       ops.Tail[uint64](data[17:25]),
		ExecutionGasLimit:   ops.Tail[uint32](data[25:29]),
		CCIPReceiveGasLimit: ops.Tail[uint32](data[29:33]),
		Finality:            FinalityConfig(data[33:37]),
		CCVAndExecutorHash:  *types.NewHashFromBytes(data[37:69]),
	}
	off := 69

	if off >= len(data) {
		return nil, fmt.Errorf("ccip: decodeMessageV1: %w: MESSAGE_ONRAMP_ADDRESS_LENGTH", ErrInvalidDataLength)
	}
	size := int(data[off])
	off++
	if off+size > len(data) {
		return nil, fmt.Errorf("ccip: decodeMessageV1: %w: MESSAGE_ONRAMP_ADDRESS_CONTENT", ErrInvalidDataLength)
	}
	m.OnRampAddress = slices.Clone(data[off : off+size])
	off += size

	if off >= len(data) {
		return nil, fmt.Errorf("ccip: decodeMessageV1: %w: MESSAGE_OFFRAMP_ADDRESS_LENGTH", ErrInvalidDataLength)
	}
	size = int(data[off])
	off++
	if off+size > len(data) {
		return nil, fmt.Errorf("ccip: decodeMessageV1: %w: MESSAGE_OFFRAMP_ADDRESS_CONTENT", ErrInvalidDataLength)
	}
	m.OffRampAddress = slices.Clone(data[off : off+size])
	off += size

	if off >= len(data) {
		return nil, fmt.Errorf("ccip: decodeMessageV1: %w: MESSAGE_SENDER_LENGTH", ErrInvalidDataLength)
	}
	size = int(data[off])
	off++
	if off+size > len(data) {
		return nil, fmt.Errorf("ccip: decodeMessageV1: %w: MESSAGE_SENDER_CONTENT", ErrInvalidDataLength)
	}
	m.Sender = slices.Clone(data[off : off+size])
	off += size

	if off >= len(data) {
		return nil, fmt.Errorf("ccip: decodeMessageV1: %w: MESSAGE_RECEIVER_LENGTH", ErrInvalidDataLength)
	}
	size = int(data[off])
	off++
	if off+size > len(data) {
		return nil, fmt.Errorf("ccip: decodeMessageV1: %w: MESSAGE_RECEIVER_CONTENT", ErrInvalidDataLength)
	}
	m.Receiver = slices.Clone(data[off : off+size])
	off += size

	if off+2 > len(data) {
		return nil, fmt.Errorf("ccip: decodeMessageV1: %w: MESSAGE_DEST_BLOB_LENGTH", ErrInvalidDataLength)
	}
	size = int(ops.Tail[uint16](data[off : off+2]))
	off += 2
	if off+size > len(data) {
		return nil, fmt.Errorf("ccip: decodeMessageV1: %w: MESSAGE_DEST_BLOB_CONTENT", ErrInvalidDataLength)
	}
	m.DestBlob = slices.Clone(data[off : off+size])
	off += size

	if off+2 > len(data) {
		return nil, fmt.Errorf("ccip: decodeMessageV1: %w: MESSAGE_TOKEN_TRANSFER_LENGTH", ErrInvalidDataLength)
	}
	size = int(ops.Tail[uint16](data[off : off+2]))
	off += 2
	m.TokenTransfer = []TokenTransferV1{}
	if size > 0 {
		if off+size > len(data) {
			return nil, fmt.Errorf("ccip: decodeMessageV1: %w: MESSAGE_TOKEN_TRANSFER_CONTENT", ErrInvalidDataLength)
		}
		t, err := DecodeTokenTransferV1(data[off : off+size])
		if err != nil {
			return nil, fmt.Errorf("ccip: decodeMessageV1: %w", err)
		}
		m.TokenTransfer = append(m.TokenTransfer, *t)
		off += size
	}

	if off+2 > len(data) {
		return nil, fmt.Errorf("ccip: decodeMessageV1: %w: MESSAGE_DATA_LENGTH", ErrInvalidDataLength)
	}
	size = int(ops.Tail[uint16](data[off : off+2]))
	off += 2
	if off+size > len(data) {
		return nil, fmt.Errorf("ccip: decodeMessageV1: %w: MESSAGE_DATA_CONTENT", ErrInvalidDataLength)
	}
	m.Data = slices.Clone(data[off : off+size])
	off += size

	if off != len(data) {
		return nil, fmt.Errorf("ccip: decodeMessageV1: %w: MESSAGE_FINAL_OFFSET, %d trailing bytes", ErrInvalidDataLength, len(data)-off)
	}
	return m, nil
}

// DecodeTokenTransferV1 mirrors MessageV1Codec._decodeTokenTransferV1 over exactly one encoded transfer.
func DecodeTokenTransferV1(data []byte) (*TokenTransferV1, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("ccip: decodeTokenTransferV1: %w: TOKEN_TRANSFER_VERSION", ErrInvalidDataLength)
	}
	if data[0] != 1 {
		return nil, fmt.Errorf("ccip: decodeTokenTransferV1: %w: %d, not 1", ErrInvalidEncodingVersion, data[0])
	}
	if len(data) < 33 {
		return nil, fmt.Errorf("ccip: decodeTokenTransferV1: %w: TOKEN_TRANSFER_AMOUNT", ErrInvalidDataLength)
	}
	t := &TokenTransferV1{Amount: new(big.Int).SetBytes(data[1:33])}
	off := 33

	if off >= len(data) {
		return nil, fmt.Errorf("ccip: decodeTokenTransferV1: %w: TOKEN_TRANSFER_SOURCE_POOL_LENGTH", ErrInvalidDataLength)
	}
	size := int(data[off])
	off++
	if off+size > len(data) {
		return nil, fmt.Errorf("ccip: decodeTokenTransferV1: %w: TOKEN_TRANSFER_SOURCE_POOL_CONTENT", ErrInvalidDataLength)
	}
	t.SourcePoolAddress = slices.Clone(data[off : off+size])
	off += size

	if off >= len(data) {
		return nil, fmt.Errorf("ccip: decodeTokenTransferV1: %w: TOKEN_TRANSFER_SOURCE_TOKEN_LENGTH", ErrInvalidDataLength)
	}
	size = int(data[off])
	off++
	if off+size > len(data) {
		return nil, fmt.Errorf("ccip: decodeTokenTransferV1: %w: TOKEN_TRANSFER_SOURCE_TOKEN_CONTENT", ErrInvalidDataLength)
	}
	t.SourceTokenAddress = slices.Clone(data[off : off+size])
	off += size

	if off >= len(data) {
		return nil, fmt.Errorf("ccip: decodeTokenTransferV1: %w: TOKEN_TRANSFER_DEST_TOKEN_LENGTH", ErrInvalidDataLength)
	}
	size = int(data[off])
	off++
	if off+size > len(data) {
		return nil, fmt.Errorf("ccip: decodeTokenTransferV1: %w: TOKEN_TRANSFER_DEST_TOKEN_CONTENT", ErrInvalidDataLength)
	}
	t.DestTokenAddress = slices.Clone(data[off : off+size])
	off += size

	if off >= len(data) {
		return nil, fmt.Errorf("ccip: decodeTokenTransferV1: %w: TOKEN_TRANSFER_TOKEN_RECEIVER_LENGTH", ErrInvalidDataLength)
	}
	size = int(data[off])
	off++
	if off+size > len(data) {
		return nil, fmt.Errorf("ccip: decodeTokenTransferV1: %w: TOKEN_TRANSFER_TOKEN_RECEIVER_CONTENT", ErrInvalidDataLength)
	}
	t.TokenReceiver = slices.Clone(data[off : off+size])
	off += size

	if off+2 > len(data) {
		return nil, fmt.Errorf("ccip: decodeTokenTransferV1: %w: TOKEN_TRANSFER_EXTRA_DATA_LENGTH", ErrInvalidDataLength)
	}
	size = int(ops.Tail[uint16](data[off : off+2]))
	off += 2
	if off+size > len(data) {
		return nil, fmt.Errorf("ccip: decodeTokenTransferV1: %w: TOKEN_TRANSFER_EXTRA_DATA_CONTENT", ErrInvalidDataLength)
	}
	t.ExtraData = slices.Clone(data[off : off+size])
	off += size

	if off != len(data) {
		return nil, fmt.Errorf("ccip: decodeTokenTransferV1: %w: MESSAGE_TOKEN_TRANSFER_CONTENT, %d trailing bytes", ErrInvalidDataLength, len(data)-off)
	}
	return t, nil
}

// MessageID returns keccak256(encodedMessage), the id the OnRamp emits and the OffRamp tracks.
func MessageID(encodedMessage []byte) *types.Hash {
	return core.Keccak256(encodedMessage)
}

// ComputeCCVAndExecutorHash mirrors MessageV1Codec._computeCCVAndExecutorHash, keccak256(uint8(20) ++ ccvs ++ executor).
func ComputeCCVAndExecutorHash(ccvs []types.Address, executor *types.Address) (*types.Hash, error) {
	if executor == nil {
		return nil, fmt.Errorf("ccip: computeCCVAndExecutorHash: executor is nil")
	}
	parts := make([][]byte, 0, len(ccvs)+2)
	parts = append(parts, []byte{types.AddressLength})
	for i := range ccvs {
		parts = append(parts, (&ccvs[i]).Bytes())
	}
	return core.Keccak256(slices.Concat(append(parts, executor.Bytes())...)), nil
}

// ConvertAmount mirrors TokenPool._calculateLocalAmount, scaling a remote amount between decimals; an amount outside uint256 is bind.ErrInvalidRequest and a result past uint256 is ErrOverflowDetected.
func ConvertAmount(remoteAmount *big.Int, remoteDecimals, localDecimals uint8) (*big.Int, error) {
	if remoteAmount == nil || !ops.IsUint(remoteAmount, 256) {
		return nil, fmt.Errorf("ccip: convertAmount: %w: amount %v is not a uint256", bind.ErrInvalidRequest, remoteAmount)
	}
	if remoteDecimals == localDecimals {
		return new(big.Int).Set(remoteAmount), nil
	}
	if remoteDecimals > localDecimals {
		diff := remoteDecimals - localDecimals
		if diff > 77 {
			return nil, fmt.Errorf("ccip: convertAmount: %w: remote %d, local %d decimals", ErrOverflowDetected, remoteDecimals, localDecimals)
		}
		return new(big.Int).Quo(remoteAmount, new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(diff)), nil)), nil
	}
	diff := localDecimals - remoteDecimals
	if diff > 77 {
		return nil, fmt.Errorf("ccip: convertAmount: %w: remote %d, local %d decimals", ErrOverflowDetected, remoteDecimals, localDecimals)
	}
	out := new(big.Int).Mul(remoteAmount, new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(diff)), nil))
	if !ops.IsUint(out, 256) {
		return nil, fmt.Errorf("ccip: convertAmount: %w: %s at remote %d, local %d decimals", ErrOverflowDetected, remoteAmount, remoteDecimals, localDecimals)
	}
	return out, nil
}
