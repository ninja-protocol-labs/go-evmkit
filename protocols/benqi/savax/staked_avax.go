package savax

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

var _ IStakedAvax = (*StakedAvax)(nil)

// IStakedAvax mirrors the sAVAX staker surface: ERC-20 through erc20, plus submit, the exchange rate, unlock and redeem.
type IStakedAvax interface {
	erc20.IERC20Metadata
	IStakedAvaxReader
	IStakedAvaxWriter
}

// StakedAvax calls the Benqi sAVAX contract over a Client, whose promoted ERC-20 methods map only erc20 reverts, so pass their errors to MapRevertError.
type StakedAvax struct {
	*erc20.ERC20
	*StakedAvaxReader
	*StakedAvaxWriter
}

// NewStakedAvax returns a StakedAvax calling contracts via c.
func NewStakedAvax(c rpc.Client) *StakedAvax {
	return &StakedAvax{
		ERC20:            erc20.New(c),
		StakedAvaxReader: NewStakedAvaxReader(c),
		StakedAvaxWriter: NewStakedAvaxWriter(c),
	}
}
