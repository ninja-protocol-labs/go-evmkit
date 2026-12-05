package erc7739

import (
	"math/big"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip191"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestTypedDataSignTypehashMatchesCast(t *testing.T) {
	mail, err := TypedDataSignTypehash(&ContentsDescription{Name: "Mail", Type: "Mail(address to,string contents)"})
	require.NoError(t, err)
	require.Equal(t, "0x647ee0b8fff03e7c84e66dad9938275a4c2bd25d93a12610e63174d4968b2a88", mail.String())

	order, err := TypedDataSignTypehash(&ContentsDescription{Name: "Order", Type: "Asset(address token,uint256 id)Order(Asset asset,uint256 amount)"})
	require.NoError(t, err)
	require.Equal(t, "0x986ef1c58047ca6b5d7d4893372deb5b4065b08944cbe3e2fe13890e6fd9bef1", order.String())

	_, err = TypedDataSignTypehash(&ContentsDescription{Name: "mail", Type: "mail(address to)"})
	require.ErrorIs(t, err, ErrInvalidContentsDescription)
}

func TestTypedDataSignMailSignatureMatchesCastWallet(t *testing.T) {
	key, err := types.NewPrivateKeyFromHex("0x59c6995e998f97a5a0044966f0945389dc9e86dae88c7a8412f4603b6b78690d")
	require.NoError(t, err)
	app := types.MustNewAddressFromHex("0x9fe46736679d2d9a65f0992f2272de9f3c7fa6e0")
	account := types.MustNewAddressFromHex("0x5fbdb2315678afecb367f032d93f642f64180aa3")
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	appDomain := eip712.NewDomain("evmkit 7739 app", "1", big.NewInt(31337), app, nil)
	accountDomain := erc5267.NewEIP712Domain(0x0f, "evmkit 7739 account", "1", big.NewInt(31337), account, nil, nil)
	schema := eip712.NewTypes("Mail", eip712.NewField("to", "address"), eip712.NewField("contents", "string"))
	message := eip712.Message{"to": to, "contents": "hello 7739"}

	appSeparator, err := eip712.DomainSeparator(appDomain)
	require.NoError(t, err)
	require.Equal(t, "0x541d3dc2fd173e3e59900b177d4caf6f1d00d1d4ac5e4365e8cb55f6a326f6ca", appSeparator.String())
	contents, err := schema.HashStruct("Mail", message)
	require.NoError(t, err)
	require.Equal(t, "0xa34b4ef0404ced1b9058b1d5f580e36e945797da14df696e10c30d3ce0b5cb84", contents.String())
	desc, err := NewContentsDescription(schema, "Mail")
	require.NoError(t, err)

	digest, err := TypedDataSignHash([32]byte(appSeparator.Bytes()), [32]byte(contents.Bytes()), desc, accountDomain)
	require.NoError(t, err)

	wallet := eip712.NewTypes("Mail", eip712.NewField("to", "address"), eip712.NewField("contents", "string"))
	wallet.Append("TypedDataSign",
		eip712.NewField("contents", "Mail"),
		eip712.NewField("name", "string"),
		eip712.NewField("version", "string"),
		eip712.NewField("chainId", "uint256"),
		eip712.NewField("verifyingContract", "address"),
		eip712.NewField("salt", "bytes32"),
	)
	walletDigest, err := eip712.Hash(appDomain, "TypedDataSign", wallet, eip712.Message{
		"contents":          message,
		"name":              "evmkit 7739 account",
		"version":           "1",
		"chainId":           big.NewInt(31337),
		"verifyingContract": account,
		"salt":              make([]byte, 32),
	})
	require.NoError(t, err)
	require.Equal(t, walletDigest.String(), digest.String(), "eth_signTypedData over TypedDataSign signs the same digest")

	sig, err := key.Sign(digest)
	require.NoError(t, err)
	require.Equal(t, "0x7329e1107284abdfa960a587013bd127779cea5f5faf73f4d6babd5738ea57e02ee79ee66604ccc7f083d5acb8243676382ec614578ee9948af2467f90c9ec781c", encoding.Hex.EncodePrefixed(sig.LegacyBytes()))

	appHash, err := eip712.Hash(appDomain, "Mail", schema, message)
	require.NoError(t, err)
	require.Equal(t, appHash.String(), NewTypedDataSignature(nil, [32]byte(appSeparator.Bytes()), [32]byte(contents.Bytes()), "Mail(address to,string contents)").AppHash().String())
}

func TestTypedDataSignOrderSignatureMatchesCastWallet(t *testing.T) {
	key, err := types.NewPrivateKeyFromHex("0x59c6995e998f97a5a0044966f0945389dc9e86dae88c7a8412f4603b6b78690d")
	require.NoError(t, err)
	app := types.MustNewAddressFromHex("0x9fe46736679d2d9a65f0992f2272de9f3c7fa6e0")
	account := types.MustNewAddressFromHex("0x5fbdb2315678afecb367f032d93f642f64180aa3")
	schema := eip712.NewTypes("Order", eip712.NewField("asset", "Asset"), eip712.NewField("amount", "uint256"))
	schema.Append("Asset", eip712.NewField("token", "address"), eip712.NewField("id", "uint256"))
	contents, err := schema.HashStruct("Order", eip712.Message{
		"asset":  eip712.Message{"token": types.MustNewAddressFromHex("0x000000000000000000000000000000000000c0De"), "id": big.NewInt(7)},
		"amount": big.NewInt(1000),
	})
	require.NoError(t, err)
	require.Equal(t, "0xdf1e723755b3786fca0d8332f3d155d51c530a3afedd67b28bd762972c0c8c5e", contents.String())
	appSeparator, err := eip712.DomainSeparator(eip712.NewDomain("evmkit 7739 app", "1", big.NewInt(31337), app, nil))
	require.NoError(t, err)
	desc, err := NewContentsDescription(schema, "Order")
	require.NoError(t, err)

	digest, err := TypedDataSignHash([32]byte(appSeparator.Bytes()), [32]byte(contents.Bytes()), desc, erc5267.NewEIP712Domain(0x0f, "evmkit 7739 account", "1", big.NewInt(31337), account, nil, nil))
	require.NoError(t, err)
	sig, err := key.Sign(digest)
	require.NoError(t, err)
	require.Equal(t, "0x2a4af672d09199922b19d51ac6262bdc6e524566fe0f465d3f2bd2ce39f1b0496f96317b255b9f7874af30feb563ac3c253490778cc14a4406bcabedd8e27a581b", encoding.Hex.EncodePrefixed(sig.LegacyBytes()))
}

func TestPersonalSignSignatureMatchesCastWallet(t *testing.T) {
	key, err := types.NewPrivateKeyFromHex("0x59c6995e998f97a5a0044966f0945389dc9e86dae88c7a8412f4603b6b78690d")
	require.NoError(t, err)
	account := types.MustNewAddressFromHex("0x5fbdb2315678afecb367f032d93f642f64180aa3")
	hash := eip191.Hash([]byte("hello 7739"))
	require.Equal(t, "0x4a9c5faa6a3b8324e53d3c1a50e0c798d8945c2b30c847752bc6f74e396c0dbf", hash.String())

	digest, err := PersonalSignHash(erc5267.NewEIP712Domain(0x0f, "evmkit 7739 account", "1", big.NewInt(31337), account, nil, nil), [32]byte(hash.Bytes()))
	require.NoError(t, err)
	sig, err := key.Sign(digest)
	require.NoError(t, err)
	require.Equal(t, "0xe17b0dedc802c2d120f62f4894851f4729e82e7775289c584e9506256c5515bf757690b45db8803b0ea4c4e0d5a99b089d39af725ed82a7a21d39240504b8cde1c", encoding.Hex.EncodePrefixed(sig.LegacyBytes()))

	other, err := PersonalSignHash(erc5267.NewEIP712Domain(0x0f, "evmkit 7739 account", "1", big.NewInt(31337), types.MustNewAddressFromHex("0xe7f1725e7734ce288f8367e1bb143e90bb3f0512"), nil, nil), [32]byte(hash.Bytes()))
	require.NoError(t, err)
	require.NotEqual(t, digest.String(), other.String(), "a second account under the same key gets a different digest")
}

func TestHashInputsAreBoundAndChecked(t *testing.T) {
	account := types.MustNewAddressFromHex("0x5fbdb2315678afecb367f032d93f642f64180aa3")
	desc := &ContentsDescription{Name: "Mail", Type: "Mail(address to)"}
	base := erc5267.NewEIP712Domain(0x0f, "acct", "1", big.NewInt(1), account, nil, nil)
	salted := erc5267.NewEIP712Domain(0x1f, "acct", "1", big.NewInt(1), account, types.NewHashFromBytes([]byte{0x01}), nil)

	plain, err := TypedDataSignStructHash(desc, [32]byte{0x01}, base)
	require.NoError(t, err)
	withSalt, err := TypedDataSignStructHash(desc, [32]byte{0x01}, salted)
	require.NoError(t, err)
	require.NotEqual(t, plain.String(), withSalt.String())
	otherContents, err := TypedDataSignStructHash(desc, [32]byte{0x02}, base)
	require.NoError(t, err)
	require.NotEqual(t, plain.String(), otherContents.String())

	unsetChain := erc5267.NewEIP712Domain(0x0b, "acct", "1", nil, account, nil, nil)
	zeroChain := erc5267.NewEIP712Domain(0x0f, "acct", "1", big.NewInt(0), account, nil, nil)
	unset, err := TypedDataSignStructHash(desc, [32]byte{0x01}, unsetChain)
	require.NoError(t, err)
	zero, err := TypedDataSignStructHash(desc, [32]byte{0x01}, zeroChain)
	require.NoError(t, err)
	require.Equal(t, zero.String(), unset.String(), "an unset member encodes as zero, as OpenZeppelin's _buildDomainBytes does")

	_, err = TypedDataSignStructHash(desc, [32]byte{}, nil)
	require.ErrorIs(t, err, ErrInvalidAccountDomain)
	_, err = TypedDataSignStructHash(desc, [32]byte{}, erc5267.NewEIP712Domain(0x0f, "acct", "1", big.NewInt(-1), account, nil, nil))
	require.ErrorIs(t, err, ErrInvalidAccountDomain)
	_, err = TypedDataSignHash([32]byte{}, [32]byte{}, &ContentsDescription{Name: "", Type: "()"}, base)
	require.ErrorIs(t, err, ErrInvalidContentsDescription)

	_, err = PersonalSignHash(nil, [32]byte{})
	require.ErrorIs(t, err, ErrInvalidAccountDomain)
	_, err = PersonalSignHash(erc5267.NewEIP712Domain(0x00, "", "", nil, nil, nil, nil), [32]byte{})
	require.ErrorIs(t, err, ErrInvalidAccountDomain)
	_, err = PersonalSignHash(erc5267.NewEIP712Domain(0x0f, "acct", "1", big.NewInt(1), account, nil, []*big.Int{big.NewInt(1)}), [32]byte{})
	require.ErrorIs(t, err, ErrInvalidAccountDomain)
}

func TestTypedDataSignatureEncodeDecode(t *testing.T) {
	sig := NewTypedDataSignature([]byte{0xaa, 0xbb, 0xcc}, [32]byte{0x01}, [32]byte{0x02}, "Mail(address to)")
	encoded, err := sig.Encode()
	require.NoError(t, err)
	require.Equal(t, "0xaabbcc"+
		"0100000000000000000000000000000000000000000000000000000000000000"+
		"0200000000000000000000000000000000000000000000000000000000000000"+
		"4d61696c286164647265737320746f29"+
		"0010", encoding.Hex.EncodePrefixed(encoded))

	decoded, err := DecodeTypedDataSignature(encoded)
	require.NoError(t, err)
	require.Equal(t, sig, decoded)
	encoded[0] = 0x00
	require.Equal(t, byte(0xaa), decoded.Signature[0], "the decoded signature does not alias the input")

	empty := NewTypedDataSignature(nil, [32]byte{}, [32]byte{}, "A(uint256 a)")
	emptyEncoded, err := empty.Encode()
	require.NoError(t, err)
	require.Len(t, emptyEncoded, 64+12+2)
	emptyDecoded, err := DecodeTypedDataSignature(emptyEncoded)
	require.NoError(t, err)
	require.Empty(t, emptyDecoded.Signature)

	_, err = (*TypedDataSignature)(nil).Encode()
	require.ErrorIs(t, err, ErrInvalidSignatureEncoding)
	_, err = NewTypedDataSignature(nil, [32]byte{}, [32]byte{}, "mail(address to)").Encode()
	require.ErrorIs(t, err, ErrInvalidContentsDescription)
	_, err = NewTypedDataSignature(nil, [32]byte{}, [32]byte{}, "A"+strings.Repeat("a", 65535)+"(uint256 a)").Encode()
	require.ErrorIs(t, err, ErrInvalidSignatureEncoding)

	_, err = DecodeTypedDataSignature(make([]byte, 65))
	require.ErrorIs(t, err, ErrInvalidSignatureEncoding)
	overrun := make([]byte, 70)
	overrun[68], overrun[69] = 0x00, 0x05
	_, err = DecodeTypedDataSignature(overrun)
	require.ErrorIs(t, err, ErrInvalidSignatureEncoding)
	exact := make([]byte, 70)
	exact[68], exact[69] = 0x00, 0x04
	fit, err := DecodeTypedDataSignature(exact)
	require.NoError(t, err)
	require.Empty(t, fit.Signature)
	require.Len(t, fit.ContentsDescription, 4)

	require.Equal(t, eip712.TypedDataHash(types.NewHashFromBytes(sig.AppDomainSeparator[:]), types.NewHashFromBytes(sig.Contents[:])).String(), "0x"+encoding.Hex.Encode(core.Keccak256(append(append([]byte{0x19, 0x01}, sig.AppDomainSeparator[:]...), sig.Contents[:]...)).Bytes()))
	require.Equal(t, "0x"+encoding.Hex.Encode(core.Keccak256(append(append([]byte{0x19, 0x01}, sig.AppDomainSeparator[:]...), sig.Contents[:]...)).Bytes()), sig.AppHash().String())
}
