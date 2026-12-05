package erc7739

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

func TestNewContentsDescriptionImplicit(t *testing.T) {
	schema := eip712.NewTypes("Mail", eip712.NewField("to", "address"), eip712.NewField("contents", "string"))
	desc, err := NewContentsDescription(schema, "Mail")
	require.NoError(t, err)
	require.Equal(t, "Mail", desc.Name)
	require.Equal(t, "Mail(address to,string contents)", desc.Type)
	require.True(t, desc.Implicit())
	encoded, err := desc.Encode()
	require.NoError(t, err)
	require.Equal(t, "Mail(address to,string contents)", encoded)
	require.Len(t, schema, 1, "the caller's schema is not modified")
}

func TestNewContentsDescriptionExplicitForSortedDependencies(t *testing.T) {
	schema := eip712.NewTypes("Order", eip712.NewField("asset", "Asset"), eip712.NewField("amount", "uint256"))
	schema.Append("Asset", eip712.NewField("token", "address"), eip712.NewField("id", "uint256"))
	desc, err := NewContentsDescription(schema, "Order")
	require.NoError(t, err)
	require.Equal(t, "Asset(address token,uint256 id)Order(Asset asset,uint256 amount)", desc.Type, "TypedDataSign sorts Asset before its contents type")
	require.False(t, desc.Implicit())
	encoded, err := desc.Encode()
	require.NoError(t, err)
	require.Equal(t, "Asset(address token,uint256 id)Order(Asset asset,uint256 amount)Order", encoded)
	require.Equal(t, "Order(Asset asset,uint256 amount)Asset(address token,uint256 id)", schema.EncodeType("Order"), "the app's own encoding keeps Order first")
}

func TestNewContentsDescriptionRejects(t *testing.T) {
	schema := eip712.NewTypes("Mail", eip712.NewField("to", "address"))
	_, err := NewContentsDescription(schema, "Order")
	require.ErrorIs(t, err, ErrInvalidContentsDescription)

	clash := eip712.NewTypes("Mail", eip712.NewField("to", "address"))
	clash.Append("TypedDataSign", eip712.NewField("x", "uint256"))
	_, err = NewContentsDescription(clash, "Mail")
	require.ErrorIs(t, err, ErrInvalidContentsDescription)

	lower := eip712.NewTypes("mail", eip712.NewField("to", "address"))
	_, err = NewContentsDescription(lower, "mail")
	require.ErrorIs(t, err, ErrInvalidContentsDescription)
}

func TestParseContentsDescription(t *testing.T) {
	implicit, err := ParseContentsDescription("Mail(address to,string contents)")
	require.NoError(t, err)
	require.Equal(t, &ContentsDescription{Name: "Mail", Type: "Mail(address to,string contents)"}, implicit)

	explicit, err := ParseContentsDescription("Asset(address token,uint256 id)Order(Asset asset,uint256 amount)Order")
	require.NoError(t, err)
	require.Equal(t, &ContentsDescription{Name: "Order", Type: "Asset(address token,uint256 id)Order(Asset asset,uint256 amount)"}, explicit)

	explicitFirst, err := ParseContentsDescription("Mail(address to)Mail")
	require.NoError(t, err)
	require.True(t, explicitFirst.Implicit(), "an explicit descriptor whose type starts with the name is re-encoded implicitly")
	reencoded, err := explicitFirst.Encode()
	require.NoError(t, err)
	require.Equal(t, "Mail(address to)", reencoded)

	for _, descr := range []string{
		"",
		"Mail",
		"(address to)",
		"mail(address to)",
		"Ma il(address to)",
		"Ma\x00il(address to)",
		"Asset(address token)Ord,er",
		"Asset(address token)Or der",
		"Asset(address token)order",
		"Asset(address token)Order",
		"Asset(address token)",
		strings.Repeat("A", 10),
	} {
		desc, err := ParseContentsDescription(descr)
		if descr == "Asset(address token)" {
			require.NoError(t, err, "an implicit descriptor naming its first type is valid")
			require.Equal(t, "Asset", desc.Name)
			continue
		}
		require.ErrorIs(t, err, ErrInvalidContentsDescription, "%q", descr)
		require.Nil(t, desc)
	}
}

func TestContentsDescriptionValidate(t *testing.T) {
	require.ErrorIs(t, (*ContentsDescription)(nil).Validate(), ErrInvalidContentsDescription)
	require.ErrorIs(t, (&ContentsDescription{Name: "Mail", Type: "Mail(address to"}).Validate(), ErrInvalidContentsDescription)
	require.ErrorIs(t, (&ContentsDescription{Name: "Mail", Type: "Other(address to)"}).Validate(), ErrInvalidContentsDescription)
	require.ErrorIs(t, (&ContentsDescription{Name: "Mail)", Type: "Mail)(address to)"}).Validate(), ErrInvalidContentsDescription)
	require.NoError(t, (&ContentsDescription{Name: "Mail", Type: "Asset(address a)Mail(Asset a)"}).Validate())
	require.NoError(t, (&ContentsDescription{Name: "_Mail", Type: "_Mail(address a)"}).Validate(), "only a-z and '(' are banned as a first byte")

	_, err := (&ContentsDescription{Name: "mail", Type: "mail(address to)"}).Encode()
	require.ErrorContains(t, err, "erc7739: encodeContentsDescription: ")
}

func TestRequestsValidate(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	sig := NewTypedDataSignature([]byte{0x01}, [32]byte{0x02}, [32]byte{0x03}, "Mail(address to)")
	require.Equal(t, &TypedDataSignature{Signature: []byte{0x01}, AppDomainSeparator: [32]byte{0x02}, Contents: [32]byte{0x03}, ContentsDescription: "Mail(address to)"}, sig)

	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"supports nil", (*SupportsERC7739Request)(nil).Validate(), "invalid request: request is nil"},
		{"supports account", NewSupportsERC7739Request(nil).Validate(), "invalid request: account is nil"},
		{"supports ok", NewSupportsERC7739Request(account).Validate(), ""},
		{"typed nil", (*IsValidTypedDataSignatureRequest)(nil).Validate(), "invalid request: request is nil"},
		{"typed account", NewIsValidTypedDataSignatureRequest(nil, sig).Validate(), "invalid request: account is nil"},
		{"typed signature", NewIsValidTypedDataSignatureRequest(account, nil).Validate(), "invalid request: signature is nil"},
		{"typed ok", NewIsValidTypedDataSignatureRequest(account, sig).Validate(), ""},
	} {
		if tc.want == "" {
			require.NoError(t, tc.err, tc.name)
			continue
		}
		require.ErrorIs(t, tc.err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, tc.err, tc.want, tc.name)
	}
}
