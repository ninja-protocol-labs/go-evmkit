package erc5564

import (
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strings"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// SchemeIDSECP256k1 is scheme 1: secp256k1 with view tags.
const SchemeIDSECP256k1 = 1

// MetaAddressLength is a compressed spending key plus a compressed viewing key, so one key alone is half of it.
const MetaAddressLength = 2 * types.PublicKeyCompressedLength

// MetadataLength is the recommended metadata: view tag, selector, token and amount or token id.
const MetadataLength = 1 + 4 + types.AddressLength + 32

// Markers of a native-currency transfer in the recommended metadata.
var (
	nativeSelector = [4]byte{0xee, 0xee, 0xee, 0xee}
	nativeToken    = types.MustNewAddressFromHex("0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE")
)

// NativeSelector returns the selector that marks a native-currency transfer in the recommended metadata.
func NativeSelector() [4]byte {
	return nativeSelector
}

// NativeToken returns the token address that marks a native-currency transfer in the recommended metadata.
func NativeToken() *types.Address {
	return nativeToken.Copy()
}

var (
	ErrInvalidMetaAddress     = errors.New("erc5564: invalid stealth meta-address")
	ErrInvalidMetadata        = errors.New("erc5564: invalid metadata")
	ErrStealthAddressMismatch = errors.New("erc5564: stealth key does not derive to the stealth address")
)

// MetaAddress is a recipient's spending and viewing public keys, where equal keys encode as one.
type MetaAddress struct {
	Spending *types.PublicKey
	Viewing  *types.PublicKey
}

func NewMetaAddress(spending, viewing *types.PublicKey) *MetaAddress {
	return &MetaAddress{
		Spending: spending,
		Viewing:  viewing,
	}
}

// NewMetaAddressFromBytes parses one compressed key used for both roles, or a spending key followed by a viewing key.
func NewMetaAddressFromBytes(b []byte) (*MetaAddress, error) {
	if len(b) != types.PublicKeyCompressedLength && len(b) != MetaAddressLength {
		return nil, fmt.Errorf("%w: length %d, not %d or %d", ErrInvalidMetaAddress, len(b), types.PublicKeyCompressedLength, MetaAddressLength)
	}

	spending, err := types.NewPublicKeyFromBytes(b[:types.PublicKeyCompressedLength])
	if err != nil {
		return nil, fmt.Errorf("%w: spending key: %w", ErrInvalidMetaAddress, err)
	}
	if len(b) == types.PublicKeyCompressedLength {
		return NewMetaAddress(spending, spending), nil
	}

	viewing, err := types.NewPublicKeyFromBytes(b[types.PublicKeyCompressedLength:])
	if err != nil {
		return nil, fmt.Errorf("%w: viewing key: %w", ErrInvalidMetaAddress, err)
	}
	return NewMetaAddress(spending, viewing), nil
}

// ParseMetaAddress parses st:<shortName>:0x<keys>, or the bare 0x<keys>.
func ParseMetaAddress(s string) (*MetaAddress, error) {
	if strings.HasPrefix(s, "st:") {
		parts := strings.Split(s, ":")
		if len(parts) != 3 || parts[1] == "" {
			return nil, fmt.Errorf("%w: format is st:<shortName>:0x<keys>", ErrInvalidMetaAddress)
		}
		s = parts[2]
	}
	if !strings.HasPrefix(s, "0x") {
		return nil, fmt.Errorf("%w: keys must be 0x-prefixed hex", ErrInvalidMetaAddress)
	}

	b, err := encoding.Hex.Decode(s)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidMetaAddress, err)
	}
	return NewMetaAddressFromBytes(b)
}

func (m *MetaAddress) Validate() error {
	if m == nil {
		return fmt.Errorf("%w: meta-address is nil", ErrInvalidMetaAddress)
	}

	if m.Spending.IsZero() {
		return fmt.Errorf("%w: spending key is unset", ErrInvalidMetaAddress)
	}

	if m.Viewing.IsZero() {
		return fmt.Errorf("%w: viewing key is unset", ErrInvalidMetaAddress)
	}

	return nil
}

// Bytes returns the spending key then the viewing key, compressed, or the one key when they are equal.
func (m *MetaAddress) Bytes() []byte {
	if m.Spending.Equal(m.Viewing) {
		return m.Spending.Bytes()
	}
	return slices.Concat(m.Spending.Bytes(), m.Viewing.Bytes())
}

// URI returns st:<shortName>:0x<keys>, shortName being the chain's ERC-3770 short name such as eth.
func (m *MetaAddress) URI(shortName string) string {
	return "st:" + shortName + ":" + encoding.Hex.EncodePrefixed(m.Bytes())
}

// StealthAddress is what a sender derives for a recipient: the address, and what to announce for it.
type StealthAddress struct {
	Address            *types.Address
	EphemeralPublicKey *types.PublicKey
	ViewTag            byte
}

func NewStealthAddress(address *types.Address, ephemeralPublicKey *types.PublicKey, viewTag byte) *StealthAddress {
	return &StealthAddress{
		Address:            address,
		EphemeralPublicKey: ephemeralPublicKey,
		ViewTag:            viewTag,
	}
}

// Metadata is the recommended announcement metadata, where Amount is the token id for non-fungible tokens.
type Metadata struct {
	ViewTag  byte
	Selector [4]byte
	Token    *types.Address
	Amount   *big.Int
}

func NewMetadata(viewTag byte, selector [4]byte, token *types.Address, amount *big.Int) *Metadata {
	return &Metadata{
		ViewTag:  viewTag,
		Selector: selector,
		Token:    token,
		Amount:   amount,
	}
}

// NewNativeMetadata returns the recommended metadata for sending amount of the native currency.
func NewNativeMetadata(viewTag byte, amount *big.Int) *Metadata {
	return NewMetadata(viewTag, nativeSelector, nativeToken.Copy(), amount)
}

func (m *Metadata) Validate() error {
	if m == nil {
		return fmt.Errorf("%w: metadata is nil", ErrInvalidMetadata)
	}

	if m.Token == nil {
		return fmt.Errorf("%w: token is nil", ErrInvalidMetadata)
	}

	if !ops.IsUint(m.Amount, 256) {
		return fmt.Errorf("%w: amount must be a uint256", ErrInvalidMetadata)
	}

	return nil
}

// AnnounceRequest is announce on Contract, where Metadata must start with the view tag.
type AnnounceRequest struct {
	Contract        *types.Address
	SchemeID        *big.Int
	StealthAddress  *types.Address
	EphemeralPubKey []byte
	Metadata        []byte
}

func NewAnnounceRequest(contract *types.Address, schemeID *big.Int, stealthAddress *types.Address, ephemeralPubKey, metadata []byte) *AnnounceRequest {
	return &AnnounceRequest{
		Contract:        contract,
		SchemeID:        schemeID,
		StealthAddress:  stealthAddress,
		EphemeralPubKey: ephemeralPubKey,
		Metadata:        metadata,
	}
}

func (r *AnnounceRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.SchemeID, 256) {
		return fmt.Errorf("%w: schemeId must be a uint256", bind.ErrInvalidRequest)
	}

	if r.StealthAddress == nil {
		return fmt.Errorf("%w: stealth address is nil", bind.ErrInvalidRequest)
	}

	if len(r.Metadata) == 0 {
		return fmt.Errorf("%w: metadata must start with the view tag", bind.ErrInvalidRequest)
	}

	return nil
}

// AnnouncementEvent is Announcement: Caller announced EphemeralPubKey and Metadata for StealthAddress under SchemeID.
type AnnouncementEvent struct {
	Contract        *types.Address
	SchemeID        *big.Int
	StealthAddress  *types.Address
	Caller          *types.Address
	EphemeralPubKey []byte
	Metadata        []byte
}

func NewAnnouncementEvent(contract *types.Address, schemeID *big.Int, stealthAddress, caller *types.Address, ephemeralPubKey, metadata []byte) *AnnouncementEvent {
	return &AnnouncementEvent{
		Contract:        contract,
		SchemeID:        schemeID,
		StealthAddress:  stealthAddress,
		Caller:          caller,
		EphemeralPubKey: ephemeralPubKey,
		Metadata:        metadata,
	}
}
