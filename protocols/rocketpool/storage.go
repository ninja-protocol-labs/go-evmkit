package rocketpool

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStorage = (*Storage)(nil)

// IStorage is the read surface of RocketStorage, the registry that resolves the Rocket Pool contracts replaced on upgrade.
type IStorage interface {
	GetAddress(ctx context.Context, opts *bind.CallOptions, req *GetAddressRequest) (*types.Address, error)
}

// Storage calls the RocketStorage contract over a Client.
type Storage struct {
	c rpc.Client
}

// NewStorage returns a Storage calling contracts via c.
func NewStorage(c rpc.Client) *Storage {
	return &Storage{
		c: c,
	}
}

// GetAddress returns the address stored under req.Key, the zero address for an unset key.
func (s *Storage) GetAddress(ctx context.Context, opts *bind.CallOptions, req *GetAddressRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("rocketpool: getAddress: %w", err)
	}

	calldata, err := EncodeGetAddress(req.Key)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getAddress: %w", err)
	}

	data, err := bind.Call(ctx, s.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getAddress: %w", MapRevertError(err))
	}

	out, err := DecodeGetAddress(data)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getAddress: %w", err)
	}

	return out, nil
}
