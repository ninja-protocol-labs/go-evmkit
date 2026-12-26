package v4

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
)

var _ ISpoke = (*Spoke)(nil)

// ISpoke mirrors ISpoke's user-facing surface, including its ERC-5267 eip712Domain.
type ISpoke interface {
	erc5267.IERC5267
	ISpokeReader
	ISpokeWriter
}

// Spoke calls any Aave V4 Spoke proxy over a Client, so build it with NewSpoke and do not replace its embedded clients.
type Spoke struct {
	*erc5267.ERC5267
	*SpokeReader
	*SpokeWriter
}

// NewSpoke returns a Spoke calling contracts via c.
func NewSpoke(c rpc.Client) *Spoke {
	return &Spoke{
		ERC5267:     erc5267.New(c),
		SpokeReader: NewSpokeReader(c),
		SpokeWriter: NewSpokeWriter(c),
	}
}
