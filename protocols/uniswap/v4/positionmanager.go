package v4

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
)

var _ IPositionManager = (*PositionManager)(nil)

// IPositionManagerImmutables mirrors IImmutableState plus NativeWrapper's and Permit2Forwarder's immutable getters.
type IPositionManagerImmutables interface {
	IPositionManagerImmutablesReader
}

// IPositionManagerActions mirrors IPositionManager's batched-action entry points and views.
type IPositionManagerActions interface {
	IPositionManagerActionsReader
	IPositionManagerActionsWriter
}

// IPositionManagerNotifier mirrors INotifier.
type IPositionManagerNotifier interface {
	IPositionManagerNotifierReader
	IPositionManagerNotifierWriter
}

// IPositionManagerPoolInitializer mirrors IPoolInitializer_v4.
type IPositionManagerPoolInitializer interface {
	IPositionManagerPoolInitializerReader
	IPositionManagerPoolInitializerWriter
}

// IPositionManagerMulticall mirrors IMulticall_v4.
type IPositionManagerMulticall interface {
	IPositionManagerMulticallReader
	IPositionManagerMulticallWriter
}

// IPositionManagerUnorderedNonce mirrors IUnorderedNonce.
type IPositionManagerUnorderedNonce interface {
	IPositionManagerUnorderedNonceReader
	IPositionManagerUnorderedNonceWriter
}

// IPositionManagerPermit mirrors IERC721Permit_v4 plus IPermit2Forwarder.
type IPositionManagerPermit interface {
	IPositionManagerPermitReader
	IPositionManagerPermitWriter
}

// IPositionManager mirrors PositionManager: one interface per Solidity base contract plus the ERC721 surface of its position NFTs.
type IPositionManager interface {
	erc721.IERC721Metadata
	IPositionManagerImmutables
	IPositionManagerActions
	IPositionManagerNotifier
	IPositionManagerPoolInitializer
	IPositionManagerMulticall
	IPositionManagerUnorderedNonce
	IPositionManagerPermit
}

// PositionManager calls any PositionManager deployment over a Client, promoting ERC721 methods from the embedded *erc721.ERC721.
type PositionManager struct {
	*erc721.ERC721
	*PositionManagerImmutablesReader
	*PositionManagerActionsReader
	*PositionManagerActionsWriter
	*PositionManagerNotifierReader
	*PositionManagerNotifierWriter
	*PositionManagerPoolInitializerReader
	*PositionManagerPoolInitializerWriter
	*PositionManagerMulticallReader
	*PositionManagerMulticallWriter
	*PositionManagerUnorderedNonceReader
	*PositionManagerUnorderedNonceWriter
	*PositionManagerPermitReader
	*PositionManagerPermitWriter
}

// NewPositionManager returns a PositionManager calling deployments via c.
func NewPositionManager(c rpc.Client) *PositionManager {
	return &PositionManager{
		ERC721:                               erc721.New(c),
		PositionManagerImmutablesReader:      NewPositionManagerImmutablesReader(c),
		PositionManagerActionsReader:         NewPositionManagerActionsReader(c),
		PositionManagerActionsWriter:         NewPositionManagerActionsWriter(c),
		PositionManagerNotifierReader:        NewPositionManagerNotifierReader(c),
		PositionManagerNotifierWriter:        NewPositionManagerNotifierWriter(c),
		PositionManagerPoolInitializerReader: NewPositionManagerPoolInitializerReader(c),
		PositionManagerPoolInitializerWriter: NewPositionManagerPoolInitializerWriter(c),
		PositionManagerMulticallReader:       NewPositionManagerMulticallReader(c),
		PositionManagerMulticallWriter:       NewPositionManagerMulticallWriter(c),
		PositionManagerUnorderedNonceReader:  NewPositionManagerUnorderedNonceReader(c),
		PositionManagerUnorderedNonceWriter:  NewPositionManagerUnorderedNonceWriter(c),
		PositionManagerPermitReader:          NewPositionManagerPermitReader(c),
		PositionManagerPermitWriter:          NewPositionManagerPermitWriter(c),
	}
}
