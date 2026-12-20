package eip1577

import (
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// Multicodec codes EIP-1577 names: the storage protocols, and the CID content types and hash functions of its examples.
const (
	CodecIPFS                uint64 = 0xe3
	CodecSwarm               uint64 = 0xe4
	ContentTypeDagPB         uint64 = 0x70
	ContentTypeSwarmManifest uint64 = 0xfa
	HashSHA2256              uint64 = 0x12
	HashKeccak256            uint64 = 0x1b
)

var (
	// ErrInvalidContenthash is returned for bytes or text that are not a well-formed contenthash.
	ErrInvalidContenthash = errors.New("eip1577: invalid contenthash")
	// ErrUnsupportedCodec is returned when FormatContenthash or ParseContenthash meets a protocol EIP-1577 gives no text form for.
	ErrUnsupportedCodec = errors.New("eip1577: unsupported codec")
)

// Contenthash is a contenthash split into its protocol code and value, with CID set for IPFS and Swarm, whose value is a CIDv1.
type Contenthash struct {
	Codec uint64
	Value []byte
	CID   *CID
}

// CID is a version 1 CID without a multibase prefix: version, content type and multihash.
type CID struct {
	Version      uint64
	ContentType  uint64
	HashFunction uint64
	Digest       []byte
}

// SplitContenthash parses data as <protoCode uvarint><value>, and the value as a CIDv1 for IPFS and Swarm.
func SplitContenthash(data []byte) (*Contenthash, error) {
	codec, n, err := uvarint(data)
	if err != nil {
		return nil, fmt.Errorf("%w: protocol code: %w", ErrInvalidContenthash, err)
	}
	contenthash := &Contenthash{Codec: codec, Value: data[n:]}
	if codec != CodecIPFS && codec != CodecSwarm {
		return contenthash, nil
	}

	rest := contenthash.Value
	var fields [4]uint64
	for i, name := range []string{"cid version", "content type", "hash function", "digest length"} {
		field, n, err := uvarint(rest)
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %w", ErrInvalidContenthash, name, err)
		}
		fields[i], rest = field, rest[n:]
	}
	if fields[0] != 1 {
		return nil, fmt.Errorf("%w: cid version %d, want 1", ErrInvalidContenthash, fields[0])
	}
	if fields[3] != uint64(len(rest)) {
		return nil, fmt.Errorf("%w: digest length %d, have %d bytes", ErrInvalidContenthash, fields[3], len(rest))
	}
	contenthash.CID = &CID{Version: fields[0], ContentType: fields[1], HashFunction: fields[2], Digest: rest}
	return contenthash, nil
}

// Bytes encodes c back to <protoCode uvarint><value>, rebuilding the value from CID when it is set.
func (c *Contenthash) Bytes() []byte {
	out := binary.AppendUvarint(nil, c.Codec)
	if c.CID == nil {
		return append(out, c.Value...)
	}
	for _, field := range []uint64{c.CID.Version, c.CID.ContentType, c.CID.HashFunction, uint64(len(c.CID.Digest))} {
		out = binary.AppendUvarint(out, field)
	}
	return append(out, c.CID.Digest...)
}

// FormatContenthash renders an IPFS contenthash as ipfs://<CIDv0 or base32 CIDv1> and a Swarm one as bzz://<hex>, as EIP-1577's examples do.
func FormatContenthash(data []byte) (string, error) {
	contenthash, err := SplitContenthash(data)
	if err != nil {
		return "", err
	}
	cid := contenthash.CID
	switch contenthash.Codec {
	case CodecIPFS:
		if cid.ContentType == ContentTypeDagPB && cid.HashFunction == HashSHA2256 && len(cid.Digest) == 32 {
			return "ipfs://" + encoding.Base58.Encode(slices.Concat([]byte{byte(HashSHA2256), 32}, cid.Digest)), nil
		}
		return "ipfs://b" + strings.ToLower(encoding.Base32Raw.Encode(contenthash.Value)), nil
	case CodecSwarm:
		if cid.ContentType != ContentTypeSwarmManifest || cid.HashFunction != HashKeccak256 || len(cid.Digest) != 32 {
			return "", fmt.Errorf("%w: swarm content type 0x%x hash 0x%x is not a 32-byte keccak256 manifest", ErrUnsupportedCodec, cid.ContentType, cid.HashFunction)
		}
		return "bzz://" + encoding.Hex.Encode(cid.Digest), nil
	}
	return "", fmt.Errorf("%w: 0x%x", ErrUnsupportedCodec, contenthash.Codec)
}

// ParseContenthash converts ipfs://<CIDv0 Qm…, base32 b… or base58btc z… CIDv1> or bzz://<64 hex> to contenthash bytes.
func ParseContenthash(uri string) ([]byte, error) {
	if digest, ok := strings.CutPrefix(uri, "bzz://"); ok {
		raw, err := encoding.Hex.Decode(digest)
		if err != nil || len(digest) != 64 {
			return nil, fmt.Errorf("%w: %q is not bzz://<32-byte hex>", ErrInvalidContenthash, uri)
		}
		return (&Contenthash{Codec: CodecSwarm, CID: &CID{Version: 1, ContentType: ContentTypeSwarmManifest, HashFunction: HashKeccak256, Digest: raw}}).Bytes(), nil
	}

	cid, ok := strings.CutPrefix(uri, "ipfs://")
	if !ok {
		return nil, fmt.Errorf("%w: %q is neither ipfs:// nor bzz://", ErrUnsupportedCodec, uri)
	}
	var raw []byte
	var err error
	switch {
	case strings.HasPrefix(cid, "Qm") && len(cid) == 46:
		multihash, err := encoding.Base58.Decode(cid)
		if err != nil || len(multihash) != 34 || multihash[0] != byte(HashSHA2256) || multihash[1] != 32 {
			return nil, fmt.Errorf("%w: %q is not a sha2-256 CIDv0", ErrInvalidContenthash, uri)
		}
		return (&Contenthash{Codec: CodecIPFS, CID: &CID{Version: 1, ContentType: ContentTypeDagPB, HashFunction: HashSHA2256, Digest: multihash[2:]}}).Bytes(), nil
	case strings.HasPrefix(cid, "b") && cid == strings.ToLower(cid):
		raw, err = encoding.Base32Raw.Decode(strings.ToUpper(cid[1:]))
	case strings.HasPrefix(cid, "z"):
		raw, err = encoding.Base58.Decode(cid[1:])
	default:
		return nil, fmt.Errorf("%w: %q is not a CIDv0 or a base32/base58btc CIDv1", ErrInvalidContenthash, uri)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %q: %w", ErrInvalidContenthash, uri, err)
	}
	data := slices.Concat(binary.AppendUvarint(nil, CodecIPFS), raw)
	if _, err := SplitContenthash(data); err != nil {
		return nil, fmt.Errorf("%w (from %q)", err, uri)
	}
	return data, nil
}

// uvarint reads one minimally encoded multiformats unsigned varint, at most 9 bytes.
func uvarint(data []byte) (uint64, int, error) {
	value, n := binary.Uvarint(data)
	if n <= 0 || n > 9 {
		return 0, 0, fmt.Errorf("truncated or overlong varint")
	}
	var b [binary.MaxVarintLen64]byte
	if binary.PutUvarint(b[:], value) != n {
		return 0, 0, fmt.Errorf("non-minimal varint")
	}
	return value, n, nil
}
