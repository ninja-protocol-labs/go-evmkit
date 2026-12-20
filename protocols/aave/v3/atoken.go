package v3

import (
	"errors"

	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
)

var _ IAToken = (*AToken)(nil)

// IAToken mirrors IAToken's user surface: ERC-20 and permit through erc2612, plus the scaled balance getters.
type IAToken interface {
	erc2612.IERC2612
	IATokenReader
	IATokenWriter
}

// AToken calls any Aave V3 aToken over a Client, so build it with NewAToken and do not replace its embedded clients.
// Its permit domain is the token name, version "1", the chain and the aToken.
type AToken struct {
	*erc2612.ERC2612
	*ATokenReader
	*ATokenWriter
}

// NewAToken returns an AToken calling contracts via c.
func NewAToken(c rpc.Client) *AToken {
	return &AToken{
		ERC2612:      erc2612.New(c),
		ATokenReader: NewATokenReader(c),
		ATokenWriter: NewATokenWriter(c),
	}
}

// mapATokenRevertError maps Aave errors first, then the OpenZeppelin ERC-20 errors newer aTokens revert with.
func mapATokenRevertError(err error) error {
	mapped := MapRevertError(err)
	if !errors.Is(mapped, ErrUnknown) {
		return mapped
	}
	if fallback := erc20.MapRevertError(err); !errors.Is(fallback, erc20.ErrUnknown) {
		return fallback
	}

	return mapped
}
