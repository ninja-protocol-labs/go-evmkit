package v4

import (
	"errors"

	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
)

var _ ITokenizationSpoke = (*TokenizationSpoke)(nil)

// ITokenizationSpoke mirrors ITokenizationSpoke, an ERC-4626 vault over one Hub asset whose share permits and intents sign NewTokenizationSpokeDomain, not the share token name.
type ITokenizationSpoke interface {
	erc4626.IERC4626
	erc2612.IERC2612Reader
	erc2612.IERC2612Writer
	erc5267.IERC5267
	ITokenizationSpokeReader
	ITokenizationSpokeWriter
}

// TokenizationSpoke calls an Aave V4 TokenizationSpoke over a Client, its deposit, mint, withdraw and redeem coming from the V4 reader and writer, so build it with NewTokenizationSpoke and do not replace its embedded clients; calling through the ERC4626 field skips the V4 opts checks and error mapping.
type TokenizationSpoke struct {
	*erc4626.ERC4626
	*erc2612.ERC2612Reader
	*erc2612.ERC2612Writer
	*erc5267.ERC5267
	*TokenizationSpokeReader
	*TokenizationSpokeWriter
}

// NewTokenizationSpoke returns a TokenizationSpoke calling contracts via c.
func NewTokenizationSpoke(c rpc.Client) *TokenizationSpoke {
	return &TokenizationSpoke{
		ERC4626:                 erc4626.New(c),
		ERC2612Reader:           erc2612.NewERC2612Reader(c),
		ERC2612Writer:           erc2612.NewERC2612Writer(c),
		ERC5267:                 erc5267.New(c),
		TokenizationSpokeReader: NewTokenizationSpokeReader(c),
		TokenizationSpokeWriter: NewTokenizationSpokeWriter(c),
	}
}

// mapTokenizationRevertError maps Hub and intent errors first, then the ERC-4626 and ERC-20 errors of the shares or the asset.
func mapTokenizationRevertError(err error) error {
	mapped := MapRevertError(err)
	if !errors.Is(mapped, ErrUnknown) {
		return mapped
	}
	if fallback := erc4626.MapRevertError(err); !errors.Is(fallback, erc4626.ErrUnknown) {
		return fallback
	}

	return mapped
}
