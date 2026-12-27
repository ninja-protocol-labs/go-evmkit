package ccip

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ITokenPool = (*TokenPool)(nil)

// ITokenPool mirrors the public token pool views; lockOrBurn and releaseOrMint are ramp-only and admin calls are left out.
type ITokenPool interface {
	ITokenPoolReader
}

// TokenPool reads a CCIP token pool over a Client, so build it with NewTokenPool and do not replace its embedded client.
type TokenPool struct {
	*TokenPoolReader
}

// NewTokenPool returns a TokenPool calling contracts via c.
func NewTokenPool(c rpc.Client) *TokenPool {
	return &TokenPool{
		TokenPoolReader: NewTokenPoolReader(c),
	}
}
