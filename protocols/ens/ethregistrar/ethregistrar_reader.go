package ethregistrar

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IETHRegistrarReader = (*ETHRegistrarReader)(nil)

// IETHRegistrarReader is the read surface of IETHRegistrar.
type IETHRegistrarReader interface {
	IsAvailable(ctx context.Context, opts *bind.CallOptions, req *LabelRequest) (bool, error)
	IsRenewable(ctx context.Context, opts *bind.CallOptions, req *LabelRequest) (bool, error)
	GetRemainingGracePeriod(ctx context.Context, opts *bind.CallOptions, req *LabelRequest) (uint64, error)
	GetRegisterPrice(ctx context.Context, opts *bind.CallOptions, req *PriceRequest) (*RegisterPrice, error)
	GetRenewPrice(ctx context.Context, opts *bind.CallOptions, req *PriceRequest) (*big.Int, error)
	CommitmentAt(ctx context.Context, opts *bind.CallOptions, req *CommitmentRequest) (uint64, error)
	MakeCommitment(ctx context.Context, opts *bind.CallOptions, req *MakeCommitmentRequest) (*types.Hash, error)
	GracePeriod(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (uint64, error)
	MinCommitmentAge(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (uint64, error)
	MaxCommitmentAge(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (uint64, error)
	MinRegisterDuration(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (uint64, error)
	MinRenewDuration(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (uint64, error)
	ETHRegistry(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	Beneficiary(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	RentPriceOracle(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	Owner(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	CallRegister(ctx context.Context, opts *bind.CallOptions, req *RegisterRequest) (*big.Int, error)
}

// ETHRegistrarReader implements IETHRegistrarReader over a Client.
type ETHRegistrarReader struct {
	c rpc.Client
}

// NewETHRegistrarReader returns an ETHRegistrarReader calling contracts via c.
func NewETHRegistrarReader(c rpc.Client) *ETHRegistrarReader {
	return &ETHRegistrarReader{
		c: c,
	}
}

// IsAvailable reports whether req.Label can be registered: available and past any grace period.
func (r *ETHRegistrarReader) IsAvailable(ctx context.Context, opts *bind.CallOptions, req *LabelRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("ethregistrar: isAvailable: %w", err)
	}

	calldata, err := EncodeIsAvailable(req.Label)
	if err != nil {
		return false, fmt.Errorf("ethregistrar: isAvailable: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("ethregistrar: isAvailable: %w", MapRevertError(err))
	}

	return DecodeBool(raw)
}

// IsRenewable reports whether req.Label is registered or still in its grace period.
func (r *ETHRegistrarReader) IsRenewable(ctx context.Context, opts *bind.CallOptions, req *LabelRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("ethregistrar: isRenewable: %w", err)
	}

	calldata, err := EncodeIsRenewable(req.Label)
	if err != nil {
		return false, fmt.Errorf("ethregistrar: isRenewable: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("ethregistrar: isRenewable: %w", MapRevertError(err))
	}

	return DecodeBool(raw)
}

// GetRemainingGracePeriod returns the seconds left in req.Label's grace period, 0 outside it.
func (r *ETHRegistrarReader) GetRemainingGracePeriod(ctx context.Context, opts *bind.CallOptions, req *LabelRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("ethregistrar: getRemainingGracePeriod: %w", err)
	}

	calldata, err := EncodeGetRemainingGracePeriod(req.Label)
	if err != nil {
		return 0, fmt.Errorf("ethregistrar: getRemainingGracePeriod: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("ethregistrar: getRemainingGracePeriod: %w", MapRevertError(err))
	}

	return DecodeUint64(raw)
}

// GetRegisterPrice prices registering req.Label for req.Duration in req.PaymentToken and reverts unless the name is available.
func (r *ETHRegistrarReader) GetRegisterPrice(ctx context.Context, opts *bind.CallOptions, req *PriceRequest) (*RegisterPrice, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethregistrar: getRegisterPrice: %w", err)
	}

	calldata, err := EncodeGetRegisterPrice(req.Label, req.Duration, req.PaymentToken)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: getRegisterPrice: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: getRegisterPrice: %w", MapRevertError(err))
	}

	return DecodeGetRegisterPrice(raw)
}

// GetRenewPrice prices extending req.Label by req.Duration in req.PaymentToken and reverts unless the name is renewable.
func (r *ETHRegistrarReader) GetRenewPrice(ctx context.Context, opts *bind.CallOptions, req *PriceRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethregistrar: getRenewPrice: %w", err)
	}

	calldata, err := EncodeGetRenewPrice(req.Label, req.Duration, req.PaymentToken)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: getRenewPrice: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: getRenewPrice: %w", MapRevertError(err))
	}

	return DecodeUint256(raw)
}

// CommitmentAt returns when req.Commitment was committed, 0 if unknown or consumed.
func (r *ETHRegistrarReader) CommitmentAt(ctx context.Context, opts *bind.CallOptions, req *CommitmentRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("ethregistrar: commitmentAt: %w", err)
	}

	calldata, err := EncodeCommitmentAt(req.Commitment)
	if err != nil {
		return 0, fmt.Errorf("ethregistrar: commitmentAt: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("ethregistrar: commitmentAt: %w", MapRevertError(err))
	}

	return DecodeUint64(raw)
}

// MakeCommitment asks the contract for req.Registration's commitment, which ComputeCommitment gives offline.
func (r *ETHRegistrarReader) MakeCommitment(ctx context.Context, opts *bind.CallOptions, req *MakeCommitmentRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethregistrar: makeCommitment: %w", err)
	}

	calldata, err := EncodeMakeCommitment(req.Registration)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: makeCommitment: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: makeCommitment: %w", MapRevertError(err))
	}

	return DecodeMakeCommitment(raw)
}

// GracePeriod returns GRACE_PERIOD, the seconds after expiry a name stays renewable and unavailable.
func (r *ETHRegistrarReader) GracePeriod(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("ethregistrar: gracePeriod: %w", err)
	}

	calldata := EncodeGracePeriod()

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("ethregistrar: gracePeriod: %w", MapRevertError(err))
	}

	return DecodeUint64(raw)
}

// MinCommitmentAge returns MIN_COMMITMENT_AGE, the seconds a commitment must age before register.
func (r *ETHRegistrarReader) MinCommitmentAge(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("ethregistrar: minCommitmentAge: %w", err)
	}

	calldata := EncodeMinCommitmentAge()

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("ethregistrar: minCommitmentAge: %w", MapRevertError(err))
	}

	return DecodeUint64(raw)
}

// MaxCommitmentAge returns MAX_COMMITMENT_AGE, the seconds after which a commitment expires.
func (r *ETHRegistrarReader) MaxCommitmentAge(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("ethregistrar: maxCommitmentAge: %w", err)
	}

	calldata := EncodeMaxCommitmentAge()

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("ethregistrar: maxCommitmentAge: %w", MapRevertError(err))
	}

	return DecodeUint64(raw)
}

// MinRegisterDuration returns MIN_REGISTER_DURATION in seconds.
func (r *ETHRegistrarReader) MinRegisterDuration(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("ethregistrar: minRegisterDuration: %w", err)
	}

	calldata := EncodeMinRegisterDuration()

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("ethregistrar: minRegisterDuration: %w", MapRevertError(err))
	}

	return DecodeUint64(raw)
}

// MinRenewDuration returns MIN_RENEW_DURATION in seconds.
func (r *ETHRegistrarReader) MinRenewDuration(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("ethregistrar: minRenewDuration: %w", err)
	}

	calldata := EncodeMinRenewDuration()

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("ethregistrar: minRenewDuration: %w", MapRevertError(err))
	}

	return DecodeUint64(raw)
}

// ETHRegistry returns ETH_REGISTRY, the .eth PermissionedRegistry names are registered in.
func (r *ETHRegistrarReader) ETHRegistry(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethregistrar: ethRegistry: %w", err)
	}

	calldata := EncodeETHRegistry()

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: ethRegistry: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// Beneficiary returns BENEFICIARY, the address payments go to.
func (r *ETHRegistrarReader) Beneficiary(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethregistrar: beneficiary: %w", err)
	}

	calldata := EncodeBeneficiary()

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: beneficiary: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// RentPriceOracle returns the oracle pricing registrations and renewals.
func (r *ETHRegistrarReader) RentPriceOracle(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethregistrar: rentPriceOracle: %w", err)
	}

	calldata := EncodeRentPriceOracle()

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: rentPriceOracle: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// Owner returns the contract owner.
func (r *ETHRegistrarReader) Owner(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethregistrar: owner: %w", err)
	}

	calldata := EncodeOwner()

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: owner: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// CallRegister runs register via eth_call as opts.From and returns the token id it would mint.
func (r *ETHRegistrarReader) CallRegister(ctx context.Context, opts *bind.CallOptions, req *RegisterRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethregistrar: callRegister: %w", err)
	}

	calldata, err := EncodeRegister(req.Registration, req.PaymentToken)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: callRegister: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: callRegister: %w", MapRevertError(err))
	}

	return DecodeRegister(raw)
}
