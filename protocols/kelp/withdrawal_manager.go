package kelp

import (
	"fmt"
	"math/big"
	"slices"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IWithdrawalManager = (*WithdrawalManager)(nil)

// IWithdrawalManager mirrors the withdrawer surface of the Kelp LRTWithdrawalManager.
type IWithdrawalManager interface {
	IWithdrawalManagerReader
	IWithdrawalManagerWriter
}

// WithdrawalManager calls the Kelp LRTWithdrawalManager over a Client.
type WithdrawalManager struct {
	*WithdrawalManagerReader
	*WithdrawalManagerWriter
}

// NewWithdrawalManager returns a WithdrawalManager calling contracts via c.
func NewWithdrawalManager(c rpc.Client) *WithdrawalManager {
	return &WithdrawalManager{
		WithdrawalManagerReader: NewWithdrawalManagerReader(c),
		WithdrawalManagerWriter: NewWithdrawalManagerWriter(c),
	}
}

// RequestID returns keccak256(abi.encodePacked(asset, nonce)), the key getRequestId gives a withdrawal of asset.
func RequestID(asset *types.Address, nonce *big.Int) (*types.Hash, error) {
	if asset == nil {
		return nil, fmt.Errorf("kelp: requestID: asset is nil")
	}
	if nonce == nil || !ops.IsUint(nonce, 256) {
		return nil, fmt.Errorf("kelp: requestID: nonce is nil or out of uint256 range")
	}
	return core.Keccak256(slices.Concat(asset.Bytes(), nonce.FillBytes(make([]byte, 32)))), nil
}
