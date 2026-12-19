package v3

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
)

var _ INFPM = (*NFPM)(nil)

// INFPMImmutables mirrors PeripheryImmutableState.
type INFPMImmutables interface {
	INFPMImmutablesReader
}

// INFPMEnumerable mirrors IERC721Enumerable.
type INFPMEnumerable interface {
	INFPMEnumerableReader
}

// INFPMPermit mirrors IERC721Permit.
type INFPMPermit interface {
	INFPMPermitReader
	INFPMPermitWriter
}

// INFPMPoolInitializer mirrors IPoolInitializer.
type INFPMPoolInitializer interface {
	INFPMPoolInitializerReader
	INFPMPoolInitializerWriter
}

// INFPMPayments mirrors IPeripheryPayments.
type INFPMPayments interface {
	INFPMPaymentsWriter
}

// INFPMMulticall mirrors Multicall.
type INFPMMulticall interface {
	INFPMMulticallReader
	INFPMMulticallWriter
}

// INFPMActions mirrors INonfungiblePositionManager's own position-management surface.
type INFPMActions interface {
	INFPMActionsReader
	INFPMActionsWriter
}

// INFPM mirrors NonfungiblePositionManager: one small interface per Solidity base, plus the ERC721 (+ Metadata) surface positions live in.
type INFPM interface {
	erc721.IERC721Metadata
	INFPMImmutables
	INFPMEnumerable
	INFPMPermit
	INFPMPoolInitializer
	INFPMPayments
	INFPMMulticall
	INFPMActions
}

// NFPM calls any NonfungiblePositionManager over a Client, and the embedded *erc721.ERC721 serves the ERC721 (+ Metadata) surface.
type NFPM struct {
	*erc721.ERC721
	*NFPMImmutablesReader
	*NFPMEnumerableReader
	*NFPMPermitReader
	*NFPMPermitWriter
	*NFPMPoolInitializerReader
	*NFPMPoolInitializerWriter
	*NFPMPaymentsWriter
	*NFPMMulticallReader
	*NFPMMulticallWriter
	*NFPMActionsReader
	*NFPMActionsWriter
}

// NewNFPM returns an NFPM calling position managers via c.
func NewNFPM(c rpc.Client) *NFPM {
	return &NFPM{
		ERC721:                    erc721.New(c),
		NFPMImmutablesReader:      NewNFPMImmutablesReader(c),
		NFPMEnumerableReader:      NewNFPMEnumerableReader(c),
		NFPMPermitReader:          NewNFPMPermitReader(c),
		NFPMPermitWriter:          NewNFPMPermitWriter(c),
		NFPMPoolInitializerReader: NewNFPMPoolInitializerReader(c),
		NFPMPoolInitializerWriter: NewNFPMPoolInitializerWriter(c),
		NFPMPaymentsWriter:        NewNFPMPaymentsWriter(c),
		NFPMMulticallReader:       NewNFPMMulticallReader(c),
		NFPMMulticallWriter:       NewNFPMMulticallWriter(c),
		NFPMActionsReader:         NewNFPMActionsReader(c),
		NFPMActionsWriter:         NewNFPMActionsWriter(c),
	}
}
