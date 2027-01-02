package stakemanager

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

var _ IValidatorShare = (*ValidatorShare)(nil)

// IValidatorShare mirrors a validator's ValidatorShare: ERC-20 share reads and the POL delegation, reward and unbond calls.
type IValidatorShare interface {
	erc20.IERC20Reader
	erc20.IERC20MetadataReader
	IValidatorShareReader
	IValidatorShareWriter
}

// ValidatorShare calls a validator's ValidatorShare over a Client, leaving out the ERC-20 writes because transfer pays rewards in MATIC.
type ValidatorShare struct {
	*erc20.ERC20Reader
	*erc20.ERC20MetadataReader
	*ValidatorShareReader
	*ValidatorShareWriter
}

// NewValidatorShare returns a ValidatorShare calling contracts via c.
func NewValidatorShare(c rpc.Client) *ValidatorShare {
	return &ValidatorShare{
		ERC20Reader:          erc20.NewERC20Reader(c),
		ERC20MetadataReader:  erc20.NewERC20MetadataReader(c),
		ValidatorShareReader: NewValidatorShareReader(c),
		ValidatorShareWriter: NewValidatorShareWriter(c),
	}
}
