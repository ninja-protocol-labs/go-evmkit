// Package erc7769 is a client for ERC-7769 bundler JSON-RPC (eth namespace) carrying ERC-4337 v0.8 UserOperations.
package erc7769

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4337"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

const (
	MethodSendUserOperation        = "eth_sendUserOperation"
	MethodEstimateUserOperationGas = "eth_estimateUserOperationGas"
	MethodGetUserOperationByHash   = "eth_getUserOperationByHash"
	MethodGetUserOperationReceipt  = "eth_getUserOperationReceipt"
	MethodSupportedEntryPoints     = "eth_supportedEntryPoints"
)

// ERC-7769 error codes, plus CodeExecutionReverted, which is not in the ERC but is what eth-infinitism, Alto and Rundler return for a reverting call phase.
const (
	CodeInvalidFields             = rpc.CodeInvalidParams
	CodeRejectedByEntryPoint      = -32500
	CodeRejectedByPaymaster       = -32501
	CodeOpcodeViolation           = -32502
	CodeOutOfTimeRange            = -32503
	CodeThrottled                 = -32504
	CodeStakeTooLow               = -32505
	CodeSignatureCheckFailed      = -32507
	CodePaymasterBalanceExhausted = -32508
	CodeExecutionReverted         = -32521
)

var (
	ErrInvalidFields             = errors.New("invalid user operation fields")
	ErrRejectedByEntryPoint      = errors.New("rejected by entry point validation")
	ErrRejectedByPaymaster       = errors.New("rejected by paymaster validation")
	ErrOpcodeViolation           = errors.New("ERC-7562 opcode rule violation")
	ErrOutOfTimeRange            = errors.New("user operation out of time range")
	ErrThrottled                 = errors.New("entity throttled or banned")
	ErrStakeTooLow               = errors.New("stake or unstake delay too low")
	ErrSignatureCheckFailed      = errors.New("signature check failed")
	ErrPaymasterBalanceExhausted = errors.New("paymaster balance cannot cover pending user operations")
	ErrExecutionReverted         = errors.New("user operation execution reverted")

	errCodes = map[int]error{
		CodeInvalidFields:             ErrInvalidFields,
		CodeRejectedByEntryPoint:      ErrRejectedByEntryPoint,
		CodeRejectedByPaymaster:       ErrRejectedByPaymaster,
		CodeOpcodeViolation:           ErrOpcodeViolation,
		CodeOutOfTimeRange:            ErrOutOfTimeRange,
		CodeThrottled:                 ErrThrottled,
		CodeStakeTooLow:               ErrStakeTooLow,
		CodeSignatureCheckFailed:      ErrSignatureCheckFailed,
		CodePaymasterBalanceExhausted: ErrPaymasterBalanceExhausted,
		CodeExecutionReverted:         ErrExecutionReverted,
	}
)

// ErrReceiptHashMismatch is returned when a bundler answers eth_getUserOperationReceipt with another op's receipt.
var ErrReceiptHashMismatch = errors.New("receipt is for a different user operation")

// MapError wraps a bundler *rpc.ResponseError with its code's sentinel, plus erc4337's AA sentinel for -32500, and returns other errors unchanged.
func MapError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if !ok {
		return err
	}
	if rpcErr == nil {
		return nil
	}

	sentinel, ok := errCodes[rpcErr.Code]
	if !ok {
		return err
	}
	if rpcErr.Code == CodeRejectedByEntryPoint {
		return fmt.Errorf("%w: %w: %w", sentinel, erc4337.FailedOpReasonError(rpcErr.Message), err)
	}
	return fmt.Errorf("%w: %w", sentinel, err)
}

// IBundler mirrors ERC-7769's eth namespace, leaving out the debug_bundler_* methods.
type IBundler interface {
	SendUserOperation(ctx context.Context, req *SendUserOperationRequest) (*types.Hash, error)
	EstimateUserOperationGas(ctx context.Context, req *EstimateUserOperationGasRequest) (*GasEstimate, error)
	GetUserOperationByHash(ctx context.Context, req *UserOperationHashRequest) (*UserOperationByHash, error)
	GetUserOperationReceipt(ctx context.Context, req *UserOperationHashRequest) (*UserOperationReceipt, error)
	SupportedEntryPoints(ctx context.Context) ([]types.Address, error)
	ChainID(ctx context.Context) (*big.Int, error)
}

var _ IBundler = (*Bundler)(nil)

// Bundler calls an ERC-7769 bundler endpoint over a Client.
type Bundler struct {
	c                  rpc.Client
	shortEIP7702Marker bool
}

// New returns a Bundler calling the bundler behind c.
func New(c rpc.Client) *Bundler {
	return &Bundler{
		c: c,
	}
}

// WithShortEIP7702Marker sends the EIP-7702 factory marker as ERC-7769's recommended "0x7702" instead of the 20-byte address Alchemy requires.
// It changes b in place, so call it before sharing b and use separate Bundlers for different providers.
func (b *Bundler) WithShortEIP7702Marker() *Bundler {
	b.shortEIP7702Marker = true
	return b
}

// SendUserOperation submits req's op to the bundler mempool and returns its userOpHash.
func (b *Bundler) SendUserOperation(ctx context.Context, req *SendUserOperationRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7769: sendUserOperation: %w", err)
	}

	op, err := newUserOperationJSON(req.Op, req.Authorization, b.shortEIP7702Marker)
	if err != nil {
		return nil, fmt.Errorf("erc7769: sendUserOperation: %w", err)
	}

	var hashHex string
	if err := b.c.Call(ctx, rpc.NewElement("sendUserOperation", MethodSendUserOperation, []any{op, req.EntryPoint.String()}, &hashHex)); err != nil {
		return nil, fmt.Errorf("erc7769: sendUserOperation: %w", MapError(err))
	}

	hash, err := types.NewHashFromHex(hashHex)
	if err != nil {
		return nil, fmt.Errorf("erc7769: sendUserOperation: userOpHash: %w", err)
	}
	return hash, nil
}

// EstimateUserOperationGas returns the bundler's gas limits for req's op, rejecting any above uint120, and leaves nil gas and fee fields out of the request.
func (b *Bundler) EstimateUserOperationGas(ctx context.Context, req *EstimateUserOperationGasRequest) (*GasEstimate, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7769: estimateUserOperationGas: %w", err)
	}

	op, err := newUserOperationJSON(req.Op, req.Authorization, b.shortEIP7702Marker)
	if err != nil {
		return nil, fmt.Errorf("erc7769: estimateUserOperationGas: %w", err)
	}

	params := []any{op, req.EntryPoint.String()}
	if req.StateOverride != nil {
		params = append(params, req.StateOverride)
	}

	var out gasEstimateJSON
	if err := b.c.Call(ctx, rpc.NewElement("estimateUserOperationGas", MethodEstimateUserOperationGas, params, &out)); err != nil {
		return nil, fmt.Errorf("erc7769: estimateUserOperationGas: %w", MapError(err))
	}

	preVerificationGas, err := encoding.Hex.DecodeBig(out.PreVerificationGas)
	if err != nil {
		return nil, fmt.Errorf("erc7769: estimateUserOperationGas: preVerificationGas: %w", err)
	}
	verificationGasLimit, err := encoding.Hex.DecodeBig(out.VerificationGasLimit)
	if err != nil {
		return nil, fmt.Errorf("erc7769: estimateUserOperationGas: verificationGasLimit: %w", err)
	}
	callGasLimit, err := encoding.Hex.DecodeBig(out.CallGasLimit)
	if err != nil {
		return nil, fmt.Errorf("erc7769: estimateUserOperationGas: callGasLimit: %w", err)
	}

	var paymasterVerificationGasLimit, paymasterPostOpGasLimit *big.Int
	if out.PaymasterVerificationGasLimit != "" {
		paymasterVerificationGasLimit, err = encoding.Hex.DecodeBig(out.PaymasterVerificationGasLimit)
		if err != nil {
			return nil, fmt.Errorf("erc7769: estimateUserOperationGas: paymasterVerificationGasLimit: %w", err)
		}
	}
	if out.PaymasterPostOpGasLimit != "" {
		paymasterPostOpGasLimit, err = encoding.Hex.DecodeBig(out.PaymasterPostOpGasLimit)
		if err != nil {
			return nil, fmt.Errorf("erc7769: estimateUserOperationGas: paymasterPostOpGasLimit: %w", err)
		}
	}

	if !ops.IsUint(preVerificationGas, erc4337.MaxGasValueBits) {
		return nil, fmt.Errorf("erc7769: estimateUserOperationGas: preVerificationGas %s exceeds uint120, which EntryPoint rejects (AA94)", preVerificationGas)
	}
	if !ops.IsUint(verificationGasLimit, erc4337.MaxGasValueBits) {
		return nil, fmt.Errorf("erc7769: estimateUserOperationGas: verificationGasLimit %s exceeds uint120, which EntryPoint rejects (AA94)", verificationGasLimit)
	}
	if !ops.IsUint(callGasLimit, erc4337.MaxGasValueBits) {
		return nil, fmt.Errorf("erc7769: estimateUserOperationGas: callGasLimit %s exceeds uint120, which EntryPoint rejects (AA94)", callGasLimit)
	}
	if paymasterVerificationGasLimit != nil && !ops.IsUint(paymasterVerificationGasLimit, erc4337.MaxGasValueBits) {
		return nil, fmt.Errorf("erc7769: estimateUserOperationGas: paymasterVerificationGasLimit %s exceeds uint120, which EntryPoint rejects (AA94)", paymasterVerificationGasLimit)
	}
	if paymasterPostOpGasLimit != nil && !ops.IsUint(paymasterPostOpGasLimit, erc4337.MaxGasValueBits) {
		return nil, fmt.Errorf("erc7769: estimateUserOperationGas: paymasterPostOpGasLimit %s exceeds uint120, which EntryPoint rejects (AA94)", paymasterPostOpGasLimit)
	}

	return NewGasEstimate(preVerificationGas, verificationGasLimit, callGasLimit, paymasterVerificationGasLimit, paymasterPostOpGasLimit), nil
}

// GetUserOperationByHash returns the op behind req's hash, or nil when the bundler does not know it.
// A pending op has no transaction hash, block hash or block number, and a reply with only some of them is an error.
func (b *Bundler) GetUserOperationByHash(ctx context.Context, req *UserOperationHashRequest) (*UserOperationByHash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7769: getUserOperationByHash: %w", err)
	}

	var out *userOperationByHashJSON
	if err := b.c.Call(ctx, rpc.NewElement("getUserOperationByHash", MethodGetUserOperationByHash, []any{req.Hash.String()}, &out)); err != nil {
		return nil, fmt.Errorf("erc7769: getUserOperationByHash: %w", MapError(err))
	}
	if out == nil {
		return nil, nil
	}

	raw := &out.userOperationJSON
	if out.UserOperation != nil {
		raw = out.UserOperation
	}
	op, auth, err := raw.userOperation()
	if err != nil {
		return nil, fmt.Errorf("erc7769: getUserOperationByHash: %w", err)
	}

	entryPoint, err := types.NewAddressFromHex(out.EntryPoint)
	if err != nil {
		return nil, fmt.Errorf("erc7769: getUserOperationByHash: entryPoint: %w", err)
	}

	result := NewUserOperationByHash(op, auth, entryPoint, 0, nil, nil)
	switch {
	case out.TransactionHash == "" && out.BlockHash == "" && out.BlockNumber == "":
		return result, nil
	case out.TransactionHash == "" || out.BlockHash == "" || out.BlockNumber == "":
		return nil, fmt.Errorf("erc7769: getUserOperationByHash: transactionHash %q, blockHash %q and blockNumber %q must be all set or all null", out.TransactionHash, out.BlockHash, out.BlockNumber)
	}

	result.TransactionHash, err = types.NewHashFromHex(out.TransactionHash)
	if err != nil {
		return nil, fmt.Errorf("erc7769: getUserOperationByHash: transactionHash: %w", err)
	}
	result.BlockHash, err = types.NewHashFromHex(out.BlockHash)
	if err != nil {
		return nil, fmt.Errorf("erc7769: getUserOperationByHash: blockHash: %w", err)
	}
	result.BlockNumber, err = encoding.Hex.DecodeUint64(out.BlockNumber)
	if err != nil {
		return nil, fmt.Errorf("erc7769: getUserOperationByHash: blockNumber: %w", err)
	}
	return result, nil
}

// GetUserOperationReceipt returns req's op receipt, or nil while the op is not yet included.
func (b *Bundler) GetUserOperationReceipt(ctx context.Context, req *UserOperationHashRequest) (*UserOperationReceipt, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7769: getUserOperationReceipt: %w", err)
	}

	var out *userOperationReceiptJSON
	if err := b.c.Call(ctx, rpc.NewElement("getUserOperationReceipt", MethodGetUserOperationReceipt, []any{req.Hash.String()}, &out)); err != nil {
		return nil, fmt.Errorf("erc7769: getUserOperationReceipt: %w", MapError(err))
	}
	if out == nil {
		return nil, nil
	}

	receipt, err := out.userOperationReceipt()
	if err != nil {
		return nil, fmt.Errorf("erc7769: getUserOperationReceipt: %w", err)
	}
	if !receipt.UserOpHash.Equal(req.Hash) {
		return nil, fmt.Errorf("erc7769: getUserOperationReceipt: %w: got %s, want %s", ErrReceiptHashMismatch, receipt.UserOpHash, req.Hash)
	}
	return receipt, nil
}

// SupportedEntryPoints returns the bundler's EntryPoints, preferred first.
func (b *Bundler) SupportedEntryPoints(ctx context.Context) ([]types.Address, error) {
	var out []string
	if err := b.c.Call(ctx, rpc.NewElement("supportedEntryPoints", MethodSupportedEntryPoints, []any{}, &out)); err != nil {
		return nil, fmt.Errorf("erc7769: supportedEntryPoints: %w", MapError(err))
	}

	entryPoints := make([]types.Address, len(out))
	for i, hex := range out {
		entryPoint, err := types.NewAddressFromHex(hex)
		if err != nil {
			return nil, fmt.Errorf("erc7769: supportedEntryPoints: [%d]: %w", i, err)
		}
		entryPoints[i] = *entryPoint
	}
	return entryPoints, nil
}

// ChainID returns the bundler's EIP-155 chain id.
func (b *Bundler) ChainID(ctx context.Context) (*big.Int, error) {
	var out string
	if err := b.c.Call(ctx, rpc.ETHChainID("chainId", &out)); err != nil {
		return nil, fmt.Errorf("erc7769: chainId: %w", MapError(err))
	}

	chainID, err := encoding.Hex.DecodeBig(out)
	if err != nil {
		return nil, fmt.Errorf("erc7769: chainId: %w", err)
	}
	return chainID, nil
}
