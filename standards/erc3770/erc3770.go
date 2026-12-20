// Package erc3770 parses and formats ERC-3770 chain-specific addresses ("shortName:0x…").
package erc3770

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// chainsGzip is {shortName: chainId} for every chain in github.com/ethereum-lists/chains at fa0e7f9, sorted by chain id.
//
//go:embed data/chains.json.gz
var chainsGzip []byte

// defaultRegistry is the embedded ethereum-lists/chains registry, built at package init.
var defaultRegistry *Registry

func init() {
	zr, err := gzip.NewReader(bytes.NewReader(chainsGzip))
	if err != nil {
		panic("erc3770: embedded chains: " + err.Error())
	}
	var chains map[string]uint64
	if err := json.NewDecoder(zr).Decode(&chains); err != nil {
		panic("erc3770: embedded chains: " + err.Error())
	}
	if defaultRegistry, err = NewRegistry(chains); err != nil {
		panic("erc3770: embedded chains: " + err.Error())
	}
}

// ErrInvalidChainAddress, etc. are the failures Parse, Format, the lookups and NewRegistry wrap, for errors.Is.
var (
	ErrInvalidChainAddress = errors.New("invalid chain-specific address")
	ErrUnknownShortName    = errors.New("unknown chain short name")
	ErrUnknownChainID      = errors.New("unknown chain id")
	ErrInvalidRegistry     = errors.New("invalid chain registry")
)

// ChainAddress is an address together with the chain it lives on.
type ChainAddress struct {
	ShortName string
	ChainID   uint64
	Address   *types.Address
}

func NewChainAddress(shortName string, chainID uint64, address *types.Address) *ChainAddress {
	return &ChainAddress{
		ShortName: shortName,
		ChainID:   chainID,
		Address:   address,
	}
}

// String renders "shortName:address" with the address EIP-55 checksummed.
func (c *ChainAddress) String() string {
	return c.ShortName + ":" + c.Address.String()
}

// Registry maps chain short names to EIP-155 chain ids one-to-one, matching names exactly, case included.
type Registry struct {
	chainIDs   map[string]uint64
	shortNames map[uint64]string
}

// NewRegistry builds a registry from shortName → chain id, rejecting empty or malformed names, chain id 0 and shared ids.
func NewRegistry(chains map[string]uint64) (*Registry, error) {
	r := &Registry{
		chainIDs:   make(map[string]uint64, len(chains)),
		shortNames: make(map[uint64]string, len(chains)),
	}
	for name, id := range chains {
		if name == "" {
			return nil, fmt.Errorf("%w: short name %q must be letters, digits, '-' or '_'", ErrInvalidRegistry, name)
		}
		for i := range len(name) {
			if c := name[i]; !ops.IsAlnum(c) && c != '-' && c != '_' {
				return nil, fmt.Errorf("%w: short name %q must be letters, digits, '-' or '_'", ErrInvalidRegistry, name)
			}
		}
		if id == 0 {
			return nil, fmt.Errorf("%w: %s has chain id 0", ErrInvalidRegistry, name)
		}
		if other, ok := r.shortNames[id]; ok {
			return nil, fmt.Errorf("%w: chain id %d is both %s and %s", ErrInvalidRegistry, id, other, name)
		}
		r.chainIDs[name] = id
		r.shortNames[id] = name
	}
	return r, nil
}

// Len is the number of chains in the registry.
func (r *Registry) Len() int {
	return len(r.chainIDs)
}

// ChainID returns the EIP-155 chain id registered for shortName.
func (r *Registry) ChainID(shortName string) (uint64, error) {
	id, ok := r.chainIDs[shortName]
	if !ok {
		return 0, fmt.Errorf("%w: %q", ErrUnknownShortName, shortName)
	}
	return id, nil
}

// ShortName returns the short name registered for chainID.
func (r *Registry) ShortName(chainID uint64) (string, error) {
	name, ok := r.shortNames[chainID]
	if !ok {
		return "", fmt.Errorf("%w: %d", ErrUnknownChainID, chainID)
	}
	return name, nil
}

// Parse reads "shortName:0x…", where the address must be 40 hex digits, all one case or EIP-55 checksummed.
func (r *Registry) Parse(s string) (*ChainAddress, error) {
	name, hex, ok := strings.Cut(s, ":")
	if !ok {
		return nil, fmt.Errorf("%w: %q has no ':' separator", ErrInvalidChainAddress, s)
	}
	id, err := r.ChainID(name)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidChainAddress, err)
	}
	if len(hex) != 42 || !strings.HasPrefix(hex, "0x") {
		return nil, fmt.Errorf("%w: address %q is not 0x followed by 40 hex digits", ErrInvalidChainAddress, hex)
	}
	address, err := types.NewAddressFromHex(hex)
	if err != nil {
		return nil, fmt.Errorf("%w: address %q: %w", ErrInvalidChainAddress, hex, err)
	}
	if ops.HasMixedCase(hex[2:]) && address.String() != hex {
		return nil, fmt.Errorf("%w: address %q has a wrong EIP-55 checksum", ErrInvalidChainAddress, hex)
	}
	return NewChainAddress(name, id, address), nil
}

// Format renders address on chainID as "shortName:0x…" with an EIP-55 checksum.
func (r *Registry) Format(chainID uint64, address *types.Address) (string, error) {
	if address == nil {
		return "", fmt.Errorf("%w: address is nil", ErrInvalidChainAddress)
	}
	name, err := r.ShortName(chainID)
	if err != nil {
		return "", err
	}
	return NewChainAddress(name, chainID, address).String(), nil
}

// ChainID returns the chain id of shortName in the embedded ethereum-lists/chains registry.
func ChainID(shortName string) (uint64, error) {
	return defaultRegistry.ChainID(shortName)
}

// ShortName returns the short name of chainID in the embedded ethereum-lists/chains registry.
func ShortName(chainID uint64) (string, error) {
	return defaultRegistry.ShortName(chainID)
}

// Parse reads s against the embedded ethereum-lists/chains registry.
func Parse(s string) (*ChainAddress, error) {
	return defaultRegistry.Parse(s)
}

// Format renders address on chainID with the embedded ethereum-lists/chains registry.
func Format(chainID uint64, address *types.Address) (string, error) {
	return defaultRegistry.Format(chainID, address)
}
