package v4

import (
	"context"
	"fmt"
	"math/big"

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
	GetDomainSeparator(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error)
	GetSetGlobalPermissionPermitTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error)
	GetSetCanSetUsingAsCollateralPermissionPermitTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error)
	GetSetCanUpdateUserRiskPremiumPermissionPermitTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error)
	GetSetCanUpdateUserDynamicConfigPermissionPermitTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error)
	GetNonces(ctx context.Context, opts *bind.CallOptions, req *KeyedNonceRequest) (*big.Int, error)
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

// GetDomainSeparator returns the EIP-712 domain separator req.Contract hashes signed intents under.
func (r *ConfigPositionManagerReader) GetDomainSeparator(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: domainSeparator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeDomainSeparator())
	if err != nil {
		return nil, fmt.Errorf("aavev4: domainSeparator: %w", MapRevertError(err))
	}

	out, err := DecodeDomainSeparator(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: domainSeparator: %w", err)
	}

	return out, nil
}

// GetNonces returns req.Owner's next key-prefixed nonce under req.Key, the value to sign as an intent's Nonce.
func (r *ConfigPositionManagerReader) GetNonces(ctx context.Context, opts *bind.CallOptions, req *KeyedNonceRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: nonces: %w", err)
	}

	calldata, err := EncodeNonces(req.Owner, req.Key)
	if err != nil {
		return nil, fmt.Errorf("aavev4: nonces: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: nonces: %w", MapRevertError(err))
	}

	out, err := DecodeNonces(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: nonces: %w", err)
	}

	return out, nil
}

// GetSetGlobalPermissionPermitTypehash returns SET_GLOBAL_PERMISSION_PERMIT_TYPEHASH, the typehash req.Contract checks the signed struct against.
func (r *ConfigPositionManagerReader) GetSetGlobalPermissionPermitTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: setGlobalPermissionPermitTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeSetGlobalPermissionPermitTypehash())
	if err != nil {
		return nil, fmt.Errorf("aavev4: setGlobalPermissionPermitTypehash: %w", MapRevertError(err))
	}

	out, err := DecodeTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setGlobalPermissionPermitTypehash: %w", err)
	}

	return out, nil
}

// GetSetCanSetUsingAsCollateralPermissionPermitTypehash returns SET_CAN_SET_USING_AS_COLLATERAL_PERMISSION_PERMIT_TYPEHASH, the typehash req.Contract checks the signed struct against.
func (r *ConfigPositionManagerReader) GetSetCanSetUsingAsCollateralPermissionPermitTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: setCanSetUsingAsCollateralPermissionPermitTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeSetCanSetUsingAsCollateralPermissionPermitTypehash())
	if err != nil {
		return nil, fmt.Errorf("aavev4: setCanSetUsingAsCollateralPermissionPermitTypehash: %w", MapRevertError(err))
	}

	out, err := DecodeTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setCanSetUsingAsCollateralPermissionPermitTypehash: %w", err)
	}

	return out, nil
}

// GetSetCanUpdateUserRiskPremiumPermissionPermitTypehash returns SET_CAN_UPDATE_USER_RISK_PREMIUM_PERMISSION_PERMIT_TYPEHASH, the typehash req.Contract checks the signed struct against.
func (r *ConfigPositionManagerReader) GetSetCanUpdateUserRiskPremiumPermissionPermitTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: setCanUpdateUserRiskPremiumPermissionPermitTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeSetCanUpdateUserRiskPremiumPermissionPermitTypehash())
	if err != nil {
		return nil, fmt.Errorf("aavev4: setCanUpdateUserRiskPremiumPermissionPermitTypehash: %w", MapRevertError(err))
	}

	out, err := DecodeTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setCanUpdateUserRiskPremiumPermissionPermitTypehash: %w", err)
	}

	return out, nil
}

// GetSetCanUpdateUserDynamicConfigPermissionPermitTypehash returns SET_CAN_UPDATE_USER_DYNAMIC_CONFIG_PERMISSION_PERMIT_TYPEHASH, the typehash req.Contract checks the signed struct against.
func (r *ConfigPositionManagerReader) GetSetCanUpdateUserDynamicConfigPermissionPermitTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: setCanUpdateUserDynamicConfigPermissionPermitTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeSetCanUpdateUserDynamicConfigPermissionPermitTypehash())
	if err != nil {
		return nil, fmt.Errorf("aavev4: setCanUpdateUserDynamicConfigPermissionPermitTypehash: %w", MapRevertError(err))
	}

	out, err := DecodeTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setCanUpdateUserDynamicConfigPermissionPermitTypehash: %w", err)
	}

	return out, nil
}
