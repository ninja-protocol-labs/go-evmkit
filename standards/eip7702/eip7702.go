// Package eip7702 prepares and reads EIP-7702 delegations: the delegation designator codec, account code lookup and authorization constructors.
package eip7702

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IEIP7702 = (*EIP7702)(nil)

// IEIP7702 is implemented by *EIP7702.
type IEIP7702 interface {
	IEIP7702Reader
}

// EIP7702 reads account code over a Client and holds no address, so one instance serves every account.
type EIP7702 struct {
	*EIP7702Reader
}

// NewEIP7702 returns an EIP7702 reading via c.
func NewEIP7702(c rpc.Client) *EIP7702 {
	return &EIP7702{
		EIP7702Reader: NewEIP7702Reader(c),
	}
}

// GetDelegationElement validates opts and req and builds the eth_getCode element decoding into result, for sending in an rpc batch.
func GetDelegationElement(id string, opts *bind.CallOptions, req *GetDelegationRequest, result *AccountCode) (rpc.Element, error) {
	if err := req.Validate(); err != nil {
		return rpc.Element{}, fmt.Errorf("eip7702: getDelegation: %w", err)
	}
	if result == nil {
		return rpc.Element{}, fmt.Errorf("eip7702: getDelegation: %w: result is nil", bind.ErrInvalidRequest)
	}
	if opts == nil {
		opts = bind.NewCallOptions()
	}
	if opts.StateOverride != nil {
		return rpc.Element{}, fmt.Errorf("eip7702: getDelegation: %w: eth_getCode takes no state override", bind.ErrInvalidOptions)
	}

	block, err := opts.BlockParam()
	if err != nil {
		return rpc.Element{}, fmt.Errorf("eip7702: getDelegation: %w", err)
	}

	*result = AccountCode{}
	return rpc.NewElement(id, rpc.MethodETHGetCode, []any{req.Account.String(), block}, result), nil
}
