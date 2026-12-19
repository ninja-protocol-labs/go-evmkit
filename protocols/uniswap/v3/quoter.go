package v3

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IQuoter = (*Quoter)(nil)

// IQuoterImmutables mirrors PeripheryImmutableState, the only state QuoterV2 itself holds.
type IQuoterImmutables interface {
	IQuoterImmutablesReader
}

// IQuoterQuotes mirrors IQuoterV2's quoting functions, which are only ever simulated via eth_call.
type IQuoterQuotes interface {
	IQuoterQuotesReader
}

// IQuoter mirrors IQuoterV2.
type IQuoter interface {
	IQuoterImmutables
	IQuoterQuotes
}

// Quoter calls any QuoterV2 contract over a Client and holds no contract address, so one instance serves every deployment.
type Quoter struct {
	*QuoterImmutablesReader
	*QuoterQuotesReader
}

// NewQuoter returns a Quoter calling quoters via c.
func NewQuoter(c rpc.Client) *Quoter {
	return &Quoter{
		QuoterImmutablesReader: NewQuoterImmutablesReader(c),
		QuoterQuotesReader:     NewQuoterQuotesReader(c),
	}
}
