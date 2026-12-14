package erc5564

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

var (
	announceFn        = abi.NewFunction("announce", abi.NewTypes(abi.Uint256, abi.Address, abi.Bytes, abi.Bytes), nil)
	announcementEvent = abi.NewEvent("Announcement", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Bytes},
		{Type: abi.Bytes},
	}, false)
)

// EncodeAnnounce returns the calldata for announce(schemeId, stealthAddress, ephemeralPubKey, metadata).
func EncodeAnnounce(schemeID *big.Int, stealthAddress *types.Address, ephemeralPubKey, metadata []byte) ([]byte, error) {
	if ephemeralPubKey == nil {
		ephemeralPubKey = []byte{}
	}
	if metadata == nil {
		metadata = []byte{}
	}
	data, err := announceFn.EncodeCall(schemeID, stealthAddress, ephemeralPubKey, metadata)
	if err != nil {
		return nil, fmt.Errorf("erc5564: encodeAnnounce: %w", err)
	}
	return data, nil
}

// EncodeMetadata packs m as view tag ‖ selector ‖ token ‖ uint256 amount, MetadataLength bytes.
func EncodeMetadata(m *Metadata) ([]byte, error) {
	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("erc5564: encodeMetadata: %w", err)
	}

	b := make([]byte, MetadataLength)
	b[0] = m.ViewTag
	copy(b[1:5], m.Selector[:])
	copy(b[5:25], m.Token.Bytes())
	m.Amount.FillBytes(b[25:])
	return b, nil
}

// DecodeMetadata reads the recommended layout from the first MetadataLength bytes of b and ignores the rest.
func DecodeMetadata(b []byte) (*Metadata, error) {
	var selector [4]byte

	if len(b) < MetadataLength {
		return nil, fmt.Errorf("erc5564: decodeMetadata: %w: length %d, want at least %d", ErrInvalidMetadata, len(b), MetadataLength)
	}

	copy(selector[:], b[1:5])
	return NewMetadata(b[0], selector, types.NewAddressFromBytes(b[5:25]), new(big.Int).SetBytes(b[25:MetadataLength])), nil
}
