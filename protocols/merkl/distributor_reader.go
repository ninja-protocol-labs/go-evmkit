package merkl

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IDistributorReader = (*DistributorReader)(nil)

// IDistributorReader is the Distributor read surface for reward claimers: roots, claimed amounts, operators, recipients, and eth_call simulations of the claimer calls.
type IDistributorReader interface {
	GetTree(ctx context.Context, opts *bind.CallOptions, req *DistributorRequest) (*MerkleTree, error)
	GetLastTree(ctx context.Context, opts *bind.CallOptions, req *DistributorRequest) (*MerkleTree, error)
	GetMerkleRoot(ctx context.Context, opts *bind.CallOptions, req *DistributorRequest) (*types.Hash, error)
	GetEpochDuration(ctx context.Context, opts *bind.CallOptions, req *DistributorRequest) (uint32, error)
	GetEndOfDisputePeriod(ctx context.Context, opts *bind.CallOptions, req *DistributorRequest) (uint64, error)
	GetDisputePeriod(ctx context.Context, opts *bind.CallOptions, req *DistributorRequest) (uint64, error)
	GetDisputer(ctx context.Context, opts *bind.CallOptions, req *DistributorRequest) (*types.Address, error)
	GetClaimed(ctx context.Context, opts *bind.CallOptions, req *UserTokenRequest) (*Claim, error)
	GetClaimRecipient(ctx context.Context, opts *bind.CallOptions, req *UserTokenRequest) (*types.Address, error)
	IsOperator(ctx context.Context, opts *bind.CallOptions, req *OperatorRequest) (bool, error)
	IsMainOperator(ctx context.Context, opts *bind.CallOptions, req *MainOperatorRequest) (bool, error)
	CallClaim(ctx context.Context, opts *bind.CallOptions, req *ClaimRequest) error
	CallClaimWithRecipient(ctx context.Context, opts *bind.CallOptions, req *ClaimWithRecipientRequest) error
	CallToggleOperator(ctx context.Context, opts *bind.CallOptions, req *OperatorRequest) error
	CallSetClaimRecipient(ctx context.Context, opts *bind.CallOptions, req *SetClaimRecipientRequest) error
}

// DistributorReader reads the Distributor over a Client.
type DistributorReader struct {
	c rpc.Client
}

func NewDistributorReader(c rpc.Client) *DistributorReader {
	return &DistributorReader{
		c: c,
	}
}

// GetTree returns the latest tree, which claims use only after its dispute period ends undisputed.
func (r *DistributorReader) GetTree(ctx context.Context, opts *bind.CallOptions, req *DistributorRequest) (*MerkleTree, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("merkl: tree: %w", err)
	}

	calldata := EncodeTree()

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("merkl: tree: %w", MapRevertError(err))
	}

	out, err := DecodeTree(data)
	if err != nil {
		return nil, fmt.Errorf("merkl: tree: %w", err)
	}

	return out, nil
}

// GetLastTree returns the tree that claims use while the latest one is still disputable.
func (r *DistributorReader) GetLastTree(ctx context.Context, opts *bind.CallOptions, req *DistributorRequest) (*MerkleTree, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("merkl: lastTree: %w", err)
	}

	calldata := EncodeLastTree()

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("merkl: lastTree: %w", MapRevertError(err))
	}

	out, err := DecodeTree(data)
	if err != nil {
		return nil, fmt.Errorf("merkl: lastTree: %w", err)
	}

	return out, nil
}

// GetMerkleRoot returns the root claims are verified against at the call's block.
func (r *DistributorReader) GetMerkleRoot(ctx context.Context, opts *bind.CallOptions, req *DistributorRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("merkl: getMerkleRoot: %w", err)
	}

	calldata := EncodeGetMerkleRoot()

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("merkl: getMerkleRoot: %w", MapRevertError(err))
	}

	out, err := DecodeGetMerkleRoot(data)
	if err != nil {
		return nil, fmt.Errorf("merkl: getMerkleRoot: %w", err)
	}

	return out, nil
}

// GetEpochDuration returns the epoch length in seconds that dispute periods are counted in.
func (r *DistributorReader) GetEpochDuration(ctx context.Context, opts *bind.CallOptions, req *DistributorRequest) (uint32, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("merkl: getEpochDuration: %w", err)
	}

	calldata := EncodeGetEpochDuration()

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("merkl: getEpochDuration: %w", MapRevertError(err))
	}

	out, err := DecodeGetEpochDuration(data)
	if err != nil {
		return 0, fmt.Errorf("merkl: getEpochDuration: %w", err)
	}

	return out, nil
}

// GetEndOfDisputePeriod returns the timestamp from which the latest tree becomes the claim root.
func (r *DistributorReader) GetEndOfDisputePeriod(ctx context.Context, opts *bind.CallOptions, req *DistributorRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("merkl: endOfDisputePeriod: %w", err)
	}

	calldata := EncodeEndOfDisputePeriod()

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("merkl: endOfDisputePeriod: %w", MapRevertError(err))
	}

	out, err := DecodeUint48(data)
	if err != nil {
		return 0, fmt.Errorf("merkl: endOfDisputePeriod: %w", err)
	}

	return out, nil
}

// GetDisputePeriod returns how many epochs a new tree waits before claims use it.
func (r *DistributorReader) GetDisputePeriod(ctx context.Context, opts *bind.CallOptions, req *DistributorRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("merkl: disputePeriod: %w", err)
	}

	calldata := EncodeDisputePeriod()

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("merkl: disputePeriod: %w", MapRevertError(err))
	}

	out, err := DecodeUint48(data)
	if err != nil {
		return 0, fmt.Errorf("merkl: disputePeriod: %w", err)
	}

	return out, nil
}

// GetDisputer returns the address disputing the latest tree, the zero address when there is no dispute.
func (r *DistributorReader) GetDisputer(ctx context.Context, opts *bind.CallOptions, req *DistributorRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("merkl: disputer: %w", err)
	}

	calldata := EncodeDisputer()

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("merkl: disputer: %w", MapRevertError(err))
	}

	out, err := DecodeAddress(data)
	if err != nil {
		return nil, fmt.Errorf("merkl: disputer: %w", err)
	}

	return out, nil
}

// GetClaimed returns the cumulative amount of req.Token already paid to req.User and when it was last claimed.
func (r *DistributorReader) GetClaimed(ctx context.Context, opts *bind.CallOptions, req *UserTokenRequest) (*Claim, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("merkl: claimed: %w", err)
	}

	calldata, err := EncodeClaimed(req.User, req.Token)
	if err != nil {
		return nil, fmt.Errorf("merkl: claimed: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("merkl: claimed: %w", MapRevertError(err))
	}

	out, err := DecodeClaimed(data)
	if err != nil {
		return nil, fmt.Errorf("merkl: claimed: %w", err)
	}

	return out, nil
}

// GetClaimRecipient returns the recipient req.User set for req.Token, the zero address when claims pay req.User or its default.
func (r *DistributorReader) GetClaimRecipient(ctx context.Context, opts *bind.CallOptions, req *UserTokenRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("merkl: claimRecipient: %w", err)
	}

	calldata, err := EncodeClaimRecipient(req.User, req.Token)
	if err != nil {
		return nil, fmt.Errorf("merkl: claimRecipient: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("merkl: claimRecipient: %w", MapRevertError(err))
	}

	out, err := DecodeAddress(data)
	if err != nil {
		return nil, fmt.Errorf("merkl: claimRecipient: %w", err)
	}

	return out, nil
}

// IsOperator reports whether req.Operator may claim for req.User.
func (r *DistributorReader) IsOperator(ctx context.Context, opts *bind.CallOptions, req *OperatorRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("merkl: operators: %w", err)
	}

	calldata, err := EncodeOperators(req.User, req.Operator)
	if err != nil {
		return false, fmt.Errorf("merkl: operators: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("merkl: operators: %w", MapRevertError(err))
	}

	out, err := DecodeFlag(data)
	if err != nil {
		return false, fmt.Errorf("merkl: operators: %w", err)
	}

	return out, nil
}

// IsMainOperator reports whether req.Operator may claim req.Token for any user.
func (r *DistributorReader) IsMainOperator(ctx context.Context, opts *bind.CallOptions, req *MainOperatorRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("merkl: mainOperators: %w", err)
	}

	calldata, err := EncodeMainOperators(req.Operator, req.Token)
	if err != nil {
		return false, fmt.Errorf("merkl: mainOperators: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("merkl: mainOperators: %w", MapRevertError(err))
	}

	out, err := DecodeFlag(data)
	if err != nil {
		return false, fmt.Errorf("merkl: mainOperators: %w", err)
	}

	return out, nil
}

// CallClaim simulates claim as opts.From, which must be each leaf's user, an operator of it or a main operator of the token.
func (r *DistributorReader) CallClaim(ctx context.Context, opts *bind.CallOptions, req *ClaimRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("merkl: callClaim: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("merkl: callClaim: %w: opts.From is unset, and Distributor would check the zero address against each leaf's user", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("merkl: callClaim: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaim(req.Leaves)
	if err != nil {
		return fmt.Errorf("merkl: callClaim: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("merkl: callClaim: %w", MapRevertError(err))
	}

	return nil
}

// CallClaimWithRecipient simulates claimWithRecipient as opts.From, whose leaf recipients apply only where opts.From is the leaf's user.
func (r *DistributorReader) CallClaimWithRecipient(ctx context.Context, opts *bind.CallOptions, req *ClaimWithRecipientRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("merkl: callClaimWithRecipient: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("merkl: callClaimWithRecipient: %w: opts.From is unset, and Distributor would check the zero address against each leaf's user", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("merkl: callClaimWithRecipient: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimWithRecipient(req.Leaves)
	if err != nil {
		return fmt.Errorf("merkl: callClaimWithRecipient: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("merkl: callClaimWithRecipient: %w", MapRevertError(err))
	}

	return nil
}

// CallToggleOperator simulates toggleOperator as opts.From, which must be req.User.
func (r *DistributorReader) CallToggleOperator(ctx context.Context, opts *bind.CallOptions, req *OperatorRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("merkl: callToggleOperator: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("merkl: callToggleOperator: %w: opts.From is unset, and Distributor would check the zero address against req.User", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("merkl: callToggleOperator: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeToggleOperator(req.User, req.Operator)
	if err != nil {
		return fmt.Errorf("merkl: callToggleOperator: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("merkl: callToggleOperator: %w", MapRevertError(err))
	}

	return nil
}

// CallSetClaimRecipient simulates setClaimRecipient, which sets the recipient of opts.From.
func (r *DistributorReader) CallSetClaimRecipient(ctx context.Context, opts *bind.CallOptions, req *SetClaimRecipientRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("merkl: callSetClaimRecipient: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("merkl: callSetClaimRecipient: %w: opts.From is unset, and Distributor would set the zero address's recipient", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("merkl: callSetClaimRecipient: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetClaimRecipient(req.Recipient, req.Token)
	if err != nil {
		return fmt.Errorf("merkl: callSetClaimRecipient: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("merkl: callSetClaimRecipient: %w", MapRevertError(err))
	}

	return nil
}
