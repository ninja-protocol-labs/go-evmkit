package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IConfigPositionManagerReader = (*ConfigPositionManagerReader)(nil)

// IConfigPositionManagerReader is the read surface of IConfigPositionManager.
type IConfigPositionManagerReader interface {
	IsSpokeRegistered(ctx context.Context, opts *bind.CallOptions, req *IsSpokeRegisteredRequest) (bool, error)
	GetRescueGuardian(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Address, error)
	GetConfigPermissions(ctx context.Context, opts *bind.CallOptions, req *GetConfigPermissionsRequest) (*ConfigPermissions, error)
}

// ConfigPositionManagerReader reads an Aave V4 ConfigPositionManager over a Client.
type ConfigPositionManagerReader struct {
	c rpc.Client
}

func NewConfigPositionManagerReader(c rpc.Client) *ConfigPositionManagerReader {
	return &ConfigPositionManagerReader{
		c: c,
	}
}

// IsSpokeRegistered reports whether req.Contract accepts actions on req.Spoke.
func (r *ConfigPositionManagerReader) IsSpokeRegistered(ctx context.Context, opts *bind.CallOptions, req *IsSpokeRegisteredRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("aavev4: isSpokeRegistered: %w", err)
	}

	calldata, err := EncodeIsSpokeRegistered(req.Spoke)
	if err != nil {
		return false, fmt.Errorf("aavev4: isSpokeRegistered: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("aavev4: isSpokeRegistered: %w", MapRevertError(err))
	}

	out, err := DecodeIsSpokeRegistered(data)
	if err != nil {
		return false, fmt.Errorf("aavev4: isSpokeRegistered: %w", err)
	}

	return out, nil
}

// GetRescueGuardian returns the account allowed to rescue tokens stuck in req.Contract.
func (r *ConfigPositionManagerReader) GetRescueGuardian(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: rescueGuardian: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRescueGuardian())
	if err != nil {
		return nil, fmt.Errorf("aavev4: rescueGuardian: %w", MapRevertError(err))
	}

	out, err := DecodeRescueGuardian(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: rescueGuardian: %w", err)
	}

	return out, nil
}

// GetConfigPermissions returns what req.OnBehalfOf lets req.Delegatee configure on req.Spoke through req.Contract.
func (r *ConfigPositionManagerReader) GetConfigPermissions(ctx context.Context, opts *bind.CallOptions, req *GetConfigPermissionsRequest) (*ConfigPermissions, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getConfigPermissions: %w", err)
	}

	calldata, err := EncodeConfigPermissions(req.Spoke, req.Delegatee, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getConfigPermissions: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getConfigPermissions: %w", MapRevertError(err))
	}

	out, err := DecodeConfigPermissions(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getConfigPermissions: %w", err)
	}

	return out, nil
}
