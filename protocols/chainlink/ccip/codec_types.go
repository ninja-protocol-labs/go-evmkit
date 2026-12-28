package ccip

import (
	"fmt"
	"math/big"
	"math/bits"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// FinalityConfig is FinalityCodec's bytes4: a block depth in the low 16 bits or one flag above them, zero waiting for finality.
type FinalityConfig [4]byte

// FinalityWaitForFinality returns FinalityCodec's zero config, which waits for source finality.
func FinalityWaitForFinality() FinalityConfig {
	return FinalityConfig{0x00, 0x00, 0x00, 0x00}
}

// FinalityWaitForSafe returns FinalityCodec's WAIT_FOR_SAFE flag config.
func FinalityWaitForSafe() FinalityConfig {
	return FinalityConfig{0x00, 0x01, 0x00, 0x00}
}

// NewBlockDepthFinality returns FinalityCodec._encodeBlockDepth(depth), asking for depth source blocks.
func NewBlockDepthFinality(depth uint16) FinalityConfig {
	var f FinalityConfig
	ops.PutTail(f[:], depth)
	return f
}

// BlockDepth returns the requested block depth, zero when none is set.
func (f FinalityConfig) BlockDepth() uint16 {
	return ops.Tail[uint16](f[:])
}

// Flags returns the 16 flag bits above the block depth.
func (f FinalityConfig) Flags() uint16 {
	return ops.Tail[uint16](f[:2])
}

// Validate mirrors FinalityCodec._validateRequestedFinality, which allows zero or exactly one mode.
func (f FinalityConfig) Validate() error {
	if f == FinalityWaitForFinality() {
		return nil
	}
	modes := bits.OnesCount16(f.Flags())
	if f.BlockDepth() != 0 {
		modes++
	}
	if modes != 1 {
		return fmt.Errorf("%w: %#x has %d modes, not 1", ErrRequestedFinalityCanOnlyHaveOneMode, f[:], modes)
	}
	return nil
}

// EVMTokenAmount is Client.EVMTokenAmount, one token and amount of a message.
type EVMTokenAmount struct {
	Token  *types.Address
	Amount *big.Int
}

func NewEVMTokenAmount(token *types.Address, amount *big.Int) *EVMTokenAmount {
	return &EVMTokenAmount{
		Token:  token,
		Amount: amount,
	}
}

// EVM2AnyMessage is Client.EVM2AnyMessage, where a nil or zero FeeToken pays the fee in native.
type EVM2AnyMessage struct {
	// Receiver is abi.encode(address) for an EVM destination, as EncodeEVMAddress builds it.
	Receiver     []byte
	Data         []byte
	TokenAmounts []EVMTokenAmount
	FeeToken     *types.Address
	ExtraArgs    []byte
}

func NewEVM2AnyMessage(receiver, data []byte, tokenAmounts []EVMTokenAmount, feeToken *types.Address, extraArgs []byte) *EVM2AnyMessage {
	return &EVM2AnyMessage{
		Receiver:     receiver,
		Data:         data,
		TokenAmounts: tokenAmounts,
		FeeToken:     feeToken,
		ExtraArgs:    extraArgs,
	}
}

// PaysNative reports whether the fee is paid in native, as msg.value.
func (m *EVM2AnyMessage) PaysNative() bool {
	return m.FeeToken == nil || m.FeeToken.IsZero()
}

// Validate checks what MessageV1Codec and the OnRamp reject for every lane: an empty receiver, more than one token, zero tokens or amounts, and data over 65535 bytes.
func (m *EVM2AnyMessage) Validate() error {
	if m == nil {
		return fmt.Errorf("%w: message is nil", bind.ErrInvalidRequest)
	}

	if len(m.Receiver) == 0 {
		return fmt.Errorf("%w: receiver is empty", bind.ErrInvalidRequest)
	}

	if len(m.Receiver) > 255 {
		return fmt.Errorf("%w: receiver is %d bytes, not at most 255", bind.ErrInvalidRequest, len(m.Receiver))
	}

	if len(m.Data) > 65535 {
		return fmt.Errorf("%w: data is %d bytes, not at most 65535", bind.ErrInvalidRequest, len(m.Data))
	}

	if len(m.TokenAmounts) > MaxNumberOfTokens {
		return fmt.Errorf("%w: %d token amounts, not at most %d", bind.ErrInvalidRequest, len(m.TokenAmounts), MaxNumberOfTokens)
	}

	for i := range m.TokenAmounts {
		if (&m.TokenAmounts[i]).Token == nil {
			return fmt.Errorf("%w: tokenAmounts[%d] token is nil", bind.ErrInvalidRequest, i)
		}
		if (&m.TokenAmounts[i]).Token.IsZero() {
			return fmt.Errorf("%w: tokenAmounts[%d] token is the zero address", bind.ErrInvalidRequest, i)
		}
		if (&m.TokenAmounts[i]).Amount == nil {
			return fmt.Errorf("%w: tokenAmounts[%d] amount is nil", bind.ErrInvalidRequest, i)
		}
		if (&m.TokenAmounts[i]).Amount.Sign() <= 0 {
			return fmt.Errorf("%w: tokenAmounts[%d] amount %s is not positive", bind.ErrInvalidRequest, i, (&m.TokenAmounts[i]).Amount)
		}
		if (&m.TokenAmounts[i]).Amount.BitLen() > 256 {
			return fmt.Errorf("%w: tokenAmounts[%d] amount exceeds uint256", bind.ErrInvalidRequest, i)
		}
	}

	if len(m.ExtraArgs) >= 4 && [4]byte(m.ExtraArgs[:4]) == genericExtraArgsV3Tag {
		args, err := DecodeGenericExtraArgsV3(m.ExtraArgs)
		if err != nil {
			return fmt.Errorf("%w: extraArgs: %w", bind.ErrInvalidRequest, err)
		}
		if err := args.Validate(); err != nil {
			return fmt.Errorf("%w: extraArgs: %w", bind.ErrInvalidRequest, err)
		}
	}

	return nil
}

// Any2EVMMessage is Client.Any2EVMMessage, what the Router hands a receiver's ccipReceive.
type Any2EVMMessage struct {
	MessageID           types.Hash
	SourceChainSelector uint64
	Sender              []byte
	Data                []byte
	DestTokenAmounts    []EVMTokenAmount
}

// GenericExtraArgsV3 is ExtraArgsCodec.GenericExtraArgsV3, the 2.0 extraArgs choosing verifiers, executor and finality.
type GenericExtraArgsV3 struct {
	GasLimit                uint32
	RequestedFinalityConfig FinalityConfig
	CCVs                    []types.Address
	CCVArgs                 [][]byte
	Executor                types.Address
	ExecutorArgs            []byte
	TokenReceiver           []byte
	TokenArgs               []byte
}

// Validate checks the requested finality like the OnRamp does at send time; EncodeGenericExtraArgsV3 encodes without it.
func (a *GenericExtraArgsV3) Validate() error {
	if a == nil {
		return fmt.Errorf("%w: extra args are nil", bind.ErrInvalidRequest)
	}
	return a.RequestedFinalityConfig.Validate()
}

// NewBasicGenericExtraArgsV3 returns extraArgs with only gasLimit and finality, using the lane's default verifiers and executor.
func NewBasicGenericExtraArgsV3(gasLimit uint32, finality FinalityConfig) *GenericExtraArgsV3 {
	return &GenericExtraArgsV3{
		GasLimit:                gasLimit,
		RequestedFinalityConfig: finality,
	}
}

// TokenTransferV1 is MessageV1Codec.TokenTransferV1, the token leg of an encoded message.
type TokenTransferV1 struct {
	Amount *big.Int
	// SourcePoolAddress and SourceTokenAddress are abi.encode(address), 32 bytes, from an EVM source.
	SourcePoolAddress  []byte
	SourceTokenAddress []byte
	// DestTokenAddress and TokenReceiver are 20 raw bytes for an EVM destination; other destinations use their own width.
	DestTokenAddress []byte
	TokenReceiver    []byte
	ExtraData        []byte
}

// MessageV1 is MessageV1Codec.MessageV1, the message the OnRamp emits and the OffRamp executes.
type MessageV1 struct {
	SourceChainSelector uint64
	DestChainSelector   uint64
	MessageNumber       uint64
	ExecutionGasLimit   uint32
	CCIPReceiveGasLimit uint32
	Finality            FinalityConfig
	CCVAndExecutorHash  types.Hash
	// OnRampAddress and Sender are abi.encode(address), 32 bytes, from an EVM source.
	OnRampAddress []byte
	// OffRampAddress is 20 raw bytes for an EVM destination.
	OffRampAddress []byte
	Sender         []byte
	// Receiver is 20 raw bytes for an EVM destination, unlike the 32-byte EVM2AnyMessage.Receiver it came from.
	Receiver      []byte
	DestBlob      []byte
	TokenTransfer []TokenTransferV1
	Data          []byte
}
