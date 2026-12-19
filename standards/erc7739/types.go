package erc7739

import (
	"encoding/binary"
	"fmt"
	"math"
	"strings"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

// typedDataSignFields is the TypedDataSign member list after its contents field.
const typedDataSignFields = " contents,string name,string version,uint256 chainId,address verifyingContract,bytes32 salt)"

// ContentsDescription is the contents struct's Name and its Type: every struct it reaches, encoded and sorted as TypedDataSign lists them.
type ContentsDescription struct {
	Name string
	Type string
}

// NewContentsDescription derives primaryType's description from schema by encoding the TypedDataSign type that wraps it.
func NewContentsDescription(schema eip712.Types, primaryType string) (*ContentsDescription, error) {
	if _, ok := schema[primaryType]; !ok {
		return nil, fmt.Errorf("erc7739: newContentsDescription: %w: %q is not declared in the schema", ErrInvalidContentsDescription, primaryType)
	}
	if _, ok := schema["TypedDataSign"]; ok {
		return nil, fmt.Errorf("erc7739: newContentsDescription: %w: the schema already declares TypedDataSign", ErrInvalidContentsDescription)
	}

	wrapped := make(eip712.Types, len(schema)+1)
	for name, fields := range schema {
		wrapped[name] = fields
	}
	wrapped.Append("TypedDataSign",
		eip712.NewField("contents", primaryType),
		eip712.NewField("name", "string"),
		eip712.NewField("version", "string"),
		eip712.NewField("chainId", "uint256"),
		eip712.NewField("verifyingContract", "address"),
		eip712.NewField("salt", "bytes32"),
	)

	head := "TypedDataSign(" + primaryType + typedDataSignFields
	encoded := wrapped.EncodeType("TypedDataSign")
	if !strings.HasPrefix(encoded, head) {
		return nil, fmt.Errorf("erc7739: newContentsDescription: %w: unexpected TypedDataSign encoding %q", ErrInvalidContentsDescription, encoded)
	}

	desc := &ContentsDescription{
		Name: primaryType,
		Type: encoded[len(head):],
	}
	if err := desc.Validate(); err != nil {
		return nil, fmt.Errorf("erc7739: newContentsDescription: %w", err)
	}
	return desc, nil
}

// ParseContentsDescription splits an implicit (ends in ')') or explicit (Type then Name) descriptor and applies Validate.
func ParseContentsDescription(descr string) (*ContentsDescription, error) {
	if descr == "" {
		return nil, fmt.Errorf("erc7739: parseContentsDescription: %w: empty", ErrInvalidContentsDescription)
	}

	var desc *ContentsDescription
	if strings.HasSuffix(descr, ")") {
		name, _, _ := strings.Cut(descr, "(")
		desc = &ContentsDescription{
			Name: name,
			Type: descr,
		}
	} else {
		end := strings.LastIndexByte(descr, ')')
		desc = &ContentsDescription{
			Name: descr[end+1:],
			Type: descr[:end+1],
		}
	}

	if err := desc.Validate(); err != nil {
		return nil, fmt.Errorf("erc7739: parseContentsDescription: %w", err)
	}
	return desc, nil
}

// Validate applies ERC-7739's name rules (non-empty, no leading a-z or '(', none of ", )\x00(") and checks Type declares Name.
func (d *ContentsDescription) Validate() error {
	if d == nil {
		return fmt.Errorf("%w: description is nil", ErrInvalidContentsDescription)
	}
	if d.Name == "" {
		return fmt.Errorf("%w: contents name is empty", ErrInvalidContentsDescription)
	}
	if first := d.Name[0]; (first >= 'a' && first <= 'z') || first == '(' {
		return fmt.Errorf("%w: contents name %q starts with %q", ErrInvalidContentsDescription, d.Name, first)
	}
	if i := strings.IndexAny(d.Name, ", ()\x00"); i >= 0 {
		return fmt.Errorf("%w: contents name %q contains %q", ErrInvalidContentsDescription, d.Name, d.Name[i])
	}
	if !strings.HasSuffix(d.Type, ")") {
		return fmt.Errorf("%w: contents type %q does not end with ')'", ErrInvalidContentsDescription, d.Type)
	}
	if !strings.HasPrefix(d.Type, d.Name+"(") && !strings.Contains(d.Type, ")"+d.Name+"(") {
		return fmt.Errorf("%w: contents type %q does not declare %q", ErrInvalidContentsDescription, d.Type, d.Name)
	}
	return nil
}

// Implicit reports whether Type starts with Name, in which case the descriptor is Type alone rather than Type followed by Name.
func (d *ContentsDescription) Implicit() bool {
	return strings.HasPrefix(d.Type, d.Name+"(")
}

// Encode returns the contentsDescription the nested signature carries.
func (d *ContentsDescription) Encode() (string, error) {
	if err := d.Validate(); err != nil {
		return "", fmt.Errorf("erc7739: encodeContentsDescription: %w", err)
	}
	if d.Implicit() {
		return d.Type, nil
	}
	return d.Type + d.Name, nil
}

// TypedDataSignature is a TypedDataSign signature: the signer's own Signature plus what the account needs to rebuild the hash.
type TypedDataSignature struct {
	Signature           []byte
	AppDomainSeparator  [32]byte
	Contents            [32]byte
	ContentsDescription string
}

func NewTypedDataSignature(signature []byte, appDomainSeparator, contents [32]byte, contentsDescription string) *TypedDataSignature {
	return &TypedDataSignature{
		Signature:           signature,
		AppDomainSeparator:  appDomainSeparator,
		Contents:            contents,
		ContentsDescription: contentsDescription,
	}
}

// Encode returns Signature ‖ AppDomainSeparator ‖ Contents ‖ ContentsDescription ‖ uint16(len(ContentsDescription)).
func (s *TypedDataSignature) Encode() ([]byte, error) {
	if s == nil {
		return nil, fmt.Errorf("erc7739: encodeTypedDataSignature: %w: signature is nil", ErrInvalidSignatureEncoding)
	}
	if len(s.ContentsDescription) > math.MaxUint16 {
		return nil, fmt.Errorf("erc7739: encodeTypedDataSignature: %w: contents description is %d bytes, over 65535", ErrInvalidSignatureEncoding, len(s.ContentsDescription))
	}
	if _, err := ParseContentsDescription(s.ContentsDescription); err != nil {
		return nil, fmt.Errorf("erc7739: encodeTypedDataSignature: %w", err)
	}

	out := make([]byte, 0, len(s.Signature)+64+len(s.ContentsDescription)+2)
	out = append(out, s.Signature...)
	out = append(out, s.AppDomainSeparator[:]...)
	out = append(out, s.Contents[:]...)
	out = append(out, s.ContentsDescription...)
	return binary.BigEndian.AppendUint16(out, uint16(len(s.ContentsDescription))), nil
}

// AppHash returns eip712.TypedDataHash(AppDomainSeparator, Contents), the hash an app passes to isValidSignature with this signature.
func (s *TypedDataSignature) AppHash() *types.Hash {
	return eip712.TypedDataHash(types.NewHashFromBytes(s.AppDomainSeparator[:]), types.NewHashFromBytes(s.Contents[:]))
}

// SupportsERC7739Request is the support probe's input on Account.
type SupportsERC7739Request struct {
	Account *types.Address
}

func NewSupportsERC7739Request(account *types.Address) *SupportsERC7739Request {
	return &SupportsERC7739Request{
		Account: account,
	}
}

func (r *SupportsERC7739Request) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Account == nil {
		return fmt.Errorf("%w: account is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// IsValidTypedDataSignatureRequest asks Account to verify Signature against the app hash it encodes.
type IsValidTypedDataSignatureRequest struct {
	Account   *types.Address
	Signature *TypedDataSignature
}

func NewIsValidTypedDataSignatureRequest(account *types.Address, signature *TypedDataSignature) *IsValidTypedDataSignatureRequest {
	return &IsValidTypedDataSignatureRequest{
		Account:   account,
		Signature: signature,
	}
}

func (r *IsValidTypedDataSignatureRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Account == nil {
		return fmt.Errorf("%w: account is nil", bind.ErrInvalidRequest)
	}

	if r.Signature == nil {
		return fmt.Errorf("%w: signature is nil", bind.ErrInvalidRequest)
	}

	return nil
}
