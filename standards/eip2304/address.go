package eip2304

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// SLIP-44 coin types of the chains whose address encoding EIP-2304 specifies.
const (
	CoinTypeBitcoin         uint64 = 0
	CoinTypeLitecoin        uint64 = 2
	CoinTypeDogecoin        uint64 = 3
	CoinTypeMonacoin        uint64 = 22
	CoinTypeEthereum        uint64 = 60
	CoinTypeEthereumClassic uint64 = 61
	CoinTypeRootstock       uint64 = 137
	CoinTypeRipple          uint64 = 144
	CoinTypeBitcoinCash     uint64 = 145
	CoinTypeBinance         uint64 = 714
)

var (
	// ErrUnsupportedCoinType is returned for a coin type outside EIP-2304's Address Encoding table.
	ErrUnsupportedCoinType = errors.New("eip2304: unsupported coin type")
	// ErrInvalidAddress is returned for a text or binary address that is not valid for its coin type.
	ErrInvalidAddress = errors.New("eip2304: invalid address")
)

// base58Versions are the P2PKH and P2SH version bytes and SegWit hrp per coin, where the first P2SH version is the one formatted.
var base58Versions = map[uint64]struct {
	p2pkh byte
	p2sh  []byte
	hrp   string
}{
	CoinTypeBitcoin:     {0x00, []byte{0x05}, "bc"},
	CoinTypeLitecoin:    {0x30, []byte{0x32, 0x05}, "ltc"},
	CoinTypeDogecoin:    {0x1e, []byte{0x16}, ""},
	CoinTypeMonacoin:    {0x32, []byte{0x05}, ""},
	CoinTypeBitcoinCash: {0x00, []byte{0x05}, ""},
}

const (
	rippleAlphabet  = "rpshnaf39wBUDNEGHJKLM4PQRST7VWXYZ2bcdeCg65jkm8oFqi1tuvAxyz"
	bitcoinAlphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	cashAddrPrefix  = "bitcoincash"
)

// ParseAddress converts a text address of coinType to the binary form EIP-2304 stores on chain.
func ParseAddress(coinType uint64, text string) ([]byte, error) {
	switch coinType {
	case CoinTypeEthereum, CoinTypeEthereumClassic, CoinTypeRootstock:
		if !ops.IsHexBytes(text, types.AddressLength) {
			return nil, fmt.Errorf("%w: %q is not 0x-prefixed 20-byte hex", ErrInvalidAddress, text)
		}
		data, err := encoding.Hex.Decode(text)
		if err != nil {
			return nil, fmt.Errorf("%w: %q: %w", ErrInvalidAddress, text, err)
		}
		if ops.HasMixedCase(text[2:]) {
			formatted, err := FormatAddress(coinType, data)
			if err != nil {
				return nil, err
			}
			if formatted != text {
				return nil, fmt.Errorf("%w: %q has a bad checksum, checksummed form %q", ErrInvalidAddress, text, formatted)
			}
		}
		return data, nil

	case CoinTypeRipple:
		translated := []byte(text)
		for i := range translated {
			index := strings.IndexByte(rippleAlphabet, translated[i])
			if index < 0 {
				return nil, fmt.Errorf("%w: %q: %w", ErrInvalidAddress, text, encoding.ErrInvalidCharacter)
			}
			translated[i] = bitcoinAlphabet[index]
		}
		data, err := encoding.Base58Check.Decode(string(translated))
		if err != nil {
			return nil, fmt.Errorf("%w: %q: %w", ErrInvalidAddress, text, err)
		}
		if !(len(data) == 21 && data[0] == 0x00) && !(len(data) == 31 && data[0] == 0x05 && data[1] == 0x44) {
			return nil, fmt.Errorf("%w: %q is neither an r-address nor a mainnet X-address", ErrInvalidAddress, text)
		}
		return data, nil

	case CoinTypeBinance:
		hrp, data, err := encoding.Bech32.DecodeBytes(text)
		if err != nil {
			return nil, fmt.Errorf("%w: %q: %w", ErrInvalidAddress, text, err)
		}
		if hrp != "bnb" || len(data) != 20 {
			return nil, fmt.Errorf("%w: %q is not a 20-byte bnb address", ErrInvalidAddress, text)
		}
		return data, nil
	}

	versions, ok := base58Versions[coinType]
	if !ok {
		return nil, fmt.Errorf("%w: %d", ErrUnsupportedCoinType, coinType)
	}

	if coinType == CoinTypeBitcoinCash && (strings.Contains(text, ":") || len(text) == 42) {
		if ops.HasMixedCase(text) {
			return nil, fmt.Errorf("%w: %q mixes cases", ErrInvalidAddress, text)
		}
		lower := strings.ToLower(text)
		prefix, payload, found := strings.Cut(lower, ":")
		if !found {
			prefix, payload = cashAddrPrefix, lower
		}
		if prefix != cashAddrPrefix {
			return nil, fmt.Errorf("%w: %q has prefix %q, not %q", ErrInvalidAddress, text, prefix, cashAddrPrefix)
		}
		values := make([]byte, 0, len(prefix)+1+len(payload))
		for i := range len(prefix) {
			values = append(values, prefix[i]&0x1f)
		}
		values = append(values, 0)
		for i := range len(payload) {
			d := strings.IndexByte(encoding.Bech32Charset, payload[i])
			if d < 0 {
				return nil, fmt.Errorf("%w: %q: %w", ErrInvalidAddress, text, encoding.ErrInvalidCharacter)
			}
			values = append(values, byte(d))
		}
		if len(payload) < 8 || cashAddrPolymod(values) != 0 {
			return nil, fmt.Errorf("%w: %q: %w", ErrInvalidAddress, text, encoding.ErrInvalidChecksum)
		}
		decoded, err := encoding.ConvertBits(values[len(prefix)+1:len(values)-8], 5, 8, false)
		if err != nil {
			return nil, fmt.Errorf("%w: %q: %w", ErrInvalidAddress, text, err)
		}
		if len(decoded) != 21 || decoded[0]&^0x08 != 0 {
			return nil, fmt.Errorf("%w: %q is not a 160-bit P2PKH or P2SH CashAddr", ErrInvalidAddress, text)
		}
		if decoded[0] == 0x08 {
			return slices.Concat([]byte{0xa9, 0x14}, decoded[1:], []byte{0x87}), nil
		}
		return slices.Concat([]byte{0x76, 0xa9, 0x14}, decoded[1:], []byte{0x88, 0xac}), nil
	}

	if versions.hrp != "" && strings.HasPrefix(strings.ToLower(text), versions.hrp+"1") {
		hrp, data, err := encoding.Bech32.Decode(text)
		bech32m := false
		if errors.Is(err, encoding.ErrInvalidChecksum) {
			hrp, data, err = encoding.Bech32m.Decode(text)
			bech32m = true
		}
		if err != nil {
			return nil, fmt.Errorf("%w: %q: %w", ErrInvalidAddress, text, err)
		}
		if hrp != versions.hrp || len(data) == 0 || data[0] > 16 {
			return nil, fmt.Errorf("%w: %q is not a %s segwit address", ErrInvalidAddress, text, versions.hrp)
		}
		program, err := encoding.ConvertBits(data[1:], 5, 8, false)
		if err != nil {
			return nil, fmt.Errorf("%w: %q: %w", ErrInvalidAddress, text, err)
		}
		version := data[0]
		if (version == 0) == bech32m || len(program) < 2 || len(program) > 40 || version == 0 && len(program) != 20 && len(program) != 32 {
			return nil, fmt.Errorf("%w: %q has witness version %d with a %d-byte program", ErrInvalidAddress, text, version, len(program))
		}
		opcode := version
		if version > 0 {
			opcode = 0x50 + version
		}
		return slices.Concat([]byte{opcode, byte(len(program))}, program), nil
	}

	data, err := encoding.Base58Check.Decode(text)
	if err != nil {
		return nil, fmt.Errorf("%w: %q: %w", ErrInvalidAddress, text, err)
	}
	if len(data) != 21 {
		return nil, fmt.Errorf("%w: %q decodes to %d bytes, not 21", ErrInvalidAddress, text, len(data))
	}
	if data[0] == versions.p2pkh {
		return slices.Concat([]byte{0x76, 0xa9, 0x14}, data[1:], []byte{0x88, 0xac}), nil
	}
	if slices.Contains(versions.p2sh, data[0]) {
		return slices.Concat([]byte{0xa9, 0x14}, data[1:], []byte{0x87}), nil
	}
	return nil, fmt.Errorf("%w: %q has version byte 0x%02x", ErrInvalidAddress, text, data[0])
}

// FormatAddress converts a binary address of coinType to its canonical text form: EIP-55/RSKIP60 checksummed hex, CashAddr for Bitcoin Cash, lower-case bech32.
func FormatAddress(coinType uint64, data []byte) (string, error) {
	switch coinType {
	case CoinTypeEthereum, CoinTypeEthereumClassic, CoinTypeRootstock:
		if len(data) != 20 {
			return "", fmt.Errorf("%w: %d bytes, not 20", ErrInvalidAddress, len(data))
		}
		lower := encoding.Hex.Encode(data)
		preimage := lower
		if coinType == CoinTypeRootstock {
			preimage = "30" + "0x" + lower
		}
		hash := core.Keccak256([]byte(preimage)).Bytes()
		checksummed := []byte(lower)
		for i, c := range checksummed {
			if ops.IsLower(c) && hash[i/2]>>(4*(1-i%2))&0x0f >= 8 {
				checksummed[i] = c - 'a' + 'A'
			}
		}
		return "0x" + string(checksummed), nil

	case CoinTypeRipple:
		if !(len(data) == 21 && data[0] == 0x00) && !(len(data) == 31 && data[0] == 0x05 && data[1] == 0x44) {
			return "", fmt.Errorf("%w: %d bytes is neither an r-address nor a mainnet X-address", ErrInvalidAddress, len(data))
		}
		translated := []byte(encoding.Base58Check.Encode(data))
		for i := range translated {
			translated[i] = rippleAlphabet[strings.IndexByte(bitcoinAlphabet, translated[i])]
		}
		return string(translated), nil

	case CoinTypeBinance:
		if len(data) != 20 {
			return "", fmt.Errorf("%w: %d bytes, not 20", ErrInvalidAddress, len(data))
		}
		text, err := encoding.Bech32.EncodeBytes("bnb", data)
		if err != nil {
			return "", fmt.Errorf("%w: %w", ErrInvalidAddress, err)
		}
		return text, nil
	}

	versions, ok := base58Versions[coinType]
	if !ok {
		return "", fmt.Errorf("%w: %d", ErrUnsupportedCoinType, coinType)
	}

	var version byte
	var hash []byte
	switch {
	case len(data) == 25 && bytes.HasPrefix(data, []byte{0x76, 0xa9, 0x14}) && bytes.HasSuffix(data, []byte{0x88, 0xac}):
		version, hash = versions.p2pkh, data[3:23]
	case len(data) == 23 && bytes.HasPrefix(data, []byte{0xa9, 0x14}) && data[22] == 0x87:
		version, hash = versions.p2sh[0], data[2:22]
	case versions.hrp != "" && len(data) >= 4 && len(data) <= 42 && (data[0] == 0x00 || data[0] >= 0x51 && data[0] <= 0x60) && int(data[1]) == len(data)-2:
		witnessVersion := data[0]
		codec := encoding.Bech32
		if witnessVersion != 0 {
			witnessVersion -= 0x50
			codec = encoding.Bech32m
		}
		if witnessVersion == 0 && len(data) != 22 && len(data) != 34 {
			return "", fmt.Errorf("%w: witness version 0 with a %d-byte program", ErrInvalidAddress, len(data)-2)
		}
		program, err := encoding.ConvertBits(data[2:], 8, 5, true)
		if err != nil {
			return "", fmt.Errorf("%w: %w", ErrInvalidAddress, err)
		}
		text, err := codec.Encode(versions.hrp, slices.Concat([]byte{witnessVersion}, program))
		if err != nil {
			return "", fmt.Errorf("%w: %w", ErrInvalidAddress, err)
		}
		return text, nil
	default:
		return "", fmt.Errorf("%w: %x is not a P2PKH, P2SH or segwit script for coin type %d", ErrInvalidAddress, data, coinType)
	}

	if coinType != CoinTypeBitcoinCash {
		return encoding.Base58Check.Encode(slices.Concat([]byte{version}, hash)), nil
	}

	versionByte := byte(0x00)
	if version == versions.p2sh[0] {
		versionByte = 0x08
	}
	payload, err := encoding.ConvertBits(slices.Concat([]byte{versionByte}, hash), 8, 5, true)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidAddress, err)
	}
	values := make([]byte, 0, len(cashAddrPrefix)+1+len(payload)+8)
	for i := range len(cashAddrPrefix) {
		values = append(values, cashAddrPrefix[i]&0x1f)
	}
	values = append(values, 0)
	values = append(values, payload...)
	values = append(values, make([]byte, 8)...)
	checksum := cashAddrPolymod(values)
	var text strings.Builder
	text.WriteString(cashAddrPrefix + ":")
	for _, d := range payload {
		text.WriteByte(encoding.Bech32Charset[d])
	}
	for i := range 8 {
		text.WriteByte(encoding.Bech32Charset[checksum>>(5*(7-i))&0x1f])
	}
	return text.String(), nil
}

// cashAddrPolymod is the CashAddr BCH checksum over 5-bit values, where zero means a valid checksum.
func cashAddrPolymod(values []byte) uint64 {
	c := uint64(1)
	for _, d := range values {
		c0 := c >> 35
		c = (c&0x07ffffffff)<<5 ^ uint64(d)
		for i, g := range [5]uint64{0x98f2bc8e61, 0x79b76d99e2, 0xf33e5fb3c4, 0xae2eabe2a8, 0x1e4f43e470} {
			if c0>>i&1 == 1 {
				c ^= g
			}
		}
	}
	return c ^ 1
}
