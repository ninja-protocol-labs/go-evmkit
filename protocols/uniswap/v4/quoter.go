package v4

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IQuoter = (*Quoter)(nil)

// IQuoterImmutables mirrors IImmutableState plus IMsgSender, the only state V4Quoter exposes.
type IQuoterImmutables interface {
	IQuoterImmutablesReader
}

// IQuoterQuotes mirrors IV4Quoter's quoting functions, which only simulate, so only eth_call-backed Call* methods exist.
type IQuoterQuotes interface {
	IQuoterQuotesReader
}

// IQuoter mirrors IV4Quoter.
type IQuoter interface {
	IQuoterImmutables
	IQuoterQuotes
}

// Quoter calls any V4Quoter deployment over a Client and holds no contract address.
type Quoter struct {
	*QuoterImmutablesReader
	*QuoterQuotesReader
}

// NewQuoter returns a Quoter calling V4Quoter deployments via c.
func NewQuoter(c rpc.Client) *Quoter {
	return &Quoter{
		QuoterImmutablesReader: NewQuoterImmutablesReader(c),
		QuoterQuotesReader:     NewQuoterQuotesReader(c),
	}
}
