package eip712

import (
	"math/big"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestEIP712EncodeTypeMail(t *testing.T) {
	ts := NewTypes("Person",
		NewField("name", abi.String.String()),
		NewField("wallet", abi.Address.String()),
	)
	ts.Append("Mail",
		NewField("from", "Person"),
		NewField("to", "Person"),
		NewField("contents", abi.String.String()),
	)
	got := ts.EncodeType("Mail")
	require.Equal(t, "Mail(Person from,Person to,string contents)Person(string name,address wallet)", got)
}

func TestEIP712TypeHashMail(t *testing.T) {
	ts := NewTypes("Person",
		NewField("name", abi.String.String()),
		NewField("wallet", abi.Address.String()),
	)
	ts.Append("Mail",
		NewField("from", "Person"),
		NewField("to", "Person"),
		NewField("contents", abi.String.String()),
	)
	got := ts.TypeHash("Mail")
	want, err := encoding.Hex.Decode("a0cedeb2dc280ba39b857546d74f5549c3a1d7bdc2dd96bf881f76108e23dac2")
	require.NoError(t, err)
	require.Equal(t, want, got.Bytes())
}

func TestEIP712EncodeTypeTransaction(t *testing.T) {
	ts := NewTypes("Transaction",
		NewField("from", "Person"),
		NewField("to", "Person"),
		NewField("tx", "Asset"),
	)
	ts.Append("Asset",
		NewField("token", abi.Address.String()),
		NewField("amount", abi.Uint256.String()),
	)
	ts.Append("Person",
		NewField("wallet", abi.Address.String()),
		NewField("name", abi.String.String()),
	)
	got := ts.EncodeType("Transaction")
	require.Equal(t, "Transaction(Person from,Person to,Asset tx)Asset(address token,uint256 amount)Person(address wallet,string name)", got)
}

func TestEIP712TypeHashTransaction(t *testing.T) {
	ts := NewTypes("Transaction",
		NewField("from", "Person"),
		NewField("to", "Person"),
		NewField("tx", "Asset"),
	)
	ts.Append("Asset",
		NewField("token", abi.Address.String()),
		NewField("amount", abi.Uint256.String()),
	)
	ts.Append("Person",
		NewField("wallet", abi.Address.String()),
		NewField("name", abi.String.String()),
	)
	got := ts.TypeHash("Transaction")
	want, err := encoding.Hex.Decode("358262ad2b1b6af9edb8b4f81ee9a13ec2ed2473132bcfe1721ac7a2e191791e")
	require.NoError(t, err)
	require.Equal(t, want, got.Bytes())
}

func TestEIP712EncodeTypeNoReferences(t *testing.T) {
	ts := NewTypes("Person",
		NewField("name", abi.String.String()),
		NewField("wallet", abi.Address.String()),
	)
	require.Equal(t, "Person(string name,address wallet)", ts.EncodeType("Person"))
}

func TestEIP712EncodeTypeArrayReference(t *testing.T) {
	ts := NewTypes("Group", NewField("members", "Person[]"))
	ts.Append("Person", NewField("name", abi.String.String()))
	got := ts.EncodeType("Group")
	require.Equal(t, "Group(Person[] members)Person(string name)", got)
}

func TestEIP712EncodeTypeUnknownType(t *testing.T) {
	require.Equal(t, "", Types{}.EncodeType("Nonexistent"))
}

func TestEIP712BaseTypeName(t *testing.T) {
	require.Equal(t, "Person", baseTypeName("Person"))
	require.Equal(t, "Person", baseTypeName("Person[]"))
	require.Equal(t, "Person", baseTypeName("Person[3]"))
	require.Equal(t, "Person", baseTypeName("Person[3][]"))
}

func TestEIP712EncodeTypeMutualCycle(t *testing.T) {
	ts := NewTypes("A", NewField("b", "B"))
	ts.Append("B", NewField("a", "A"))
	got := ts.EncodeType("A")
	require.Equal(t, "A(B b)B(A a)", got)
}

func TestEIP712EncodeTypeSelfReference(t *testing.T) {
	ts := NewTypes("Node",
		NewField("value", abi.Uint256.String()),
		NewField("children", "Node[]"),
	)
	got := ts.EncodeType("Node")
	require.Equal(t, "Node(uint256 value,Node[] children)", got)
}

func TestEIP712EncodeTypeDiamond(t *testing.T) {
	ts := NewTypes("Top",
		NewField("l", "Left"),
		NewField("r", "Right"),
	)
	ts.Append("Left", NewField("shared", "Shared"))
	ts.Append("Right", NewField("shared", "Shared"))
	ts.Append("Shared", NewField("value", abi.Uint256.String()))
	got := ts.EncodeType("Top")
	require.Equal(t, "Top(Left l,Right r)Left(Shared shared)Right(Shared shared)Shared(uint256 value)", got)
}

func TestEIP712HashStructPerson(t *testing.T) {
	ts := NewTypes("Person",
		NewField("name", abi.String.String()),
		NewField("wallet", abi.Address.String()),
	)
	ts.Append("Mail",
		NewField("from", "Person"),
		NewField("to", "Person"),
		NewField("contents", abi.String.String()),
	)
	wallet, err := types.NewAddressFromHex("0xCD2a3d9F938E13CD947Ec05AbC7FE734Df8DD826")
	require.NoError(t, err)
	cow := Message{
		"name":   "Cow",
		"wallet": wallet,
	}
	got, err := ts.HashStruct("Person", cow)
	require.NoError(t, err)
	want, err := encoding.Hex.Decode("fc71e5fa27ff56c350aa531bc129ebdf613b772b6604664f5d8dbe21b85eb0c8")
	require.NoError(t, err)
	require.Equal(t, want, got.Bytes())
}

func TestEIP712HashStructMail(t *testing.T) {
	ts := NewTypes("Person",
		NewField("name", abi.String.String()),
		NewField("wallet", abi.Address.String()),
	)
	ts.Append("Mail",
		NewField("from", "Person"),
		NewField("to", "Person"),
		NewField("contents", abi.String.String()),
	)
	cowWallet, err := types.NewAddressFromHex("0xCD2a3d9F938E13CD947Ec05AbC7FE734Df8DD826")
	require.NoError(t, err)
	bobWallet, err := types.NewAddressFromHex("0xbBbBBBBbbBBBbbbBbbBbbbbBBbBbbbbBbBbbBBbB")
	require.NoError(t, err)
	mail := Message{
		"from": Message{
			"name":   "Cow",
			"wallet": cowWallet,
		},
		"to": Message{
			"name":   "Bob",
			"wallet": bobWallet,
		},
		"contents": "Hello, Bob!",
	}
	got, err := ts.HashStruct("Mail", mail)
	require.NoError(t, err)
	want, err := encoding.Hex.Decode("c52c0ee5d84264471806290a3f2c4cecfc5490626bf912d01f240d7a274b371e")
	require.NoError(t, err)
	require.Equal(t, want, got.Bytes())
}

func TestEIP712EncodeDataFieldCountMismatchIgnored(t *testing.T) {
	ts := NewTypes("Simple", NewField("a", abi.Uint256.String()))
	_, err := ts.EncodeData("Simple", Message{"a": big.NewInt(1), "extra": "ignored"})
	require.NoError(t, err)
}

func TestEIP712EncodeDataMissingFieldErrors(t *testing.T) {
	ts := NewTypes("Simple", NewField("a", abi.Address.String()))
	_, err := ts.EncodeData("Simple", Message{})
	require.Error(t, err)
}

func TestEIP712EncodeDataArrayOfStructs(t *testing.T) {
	ts := NewTypes("Group", NewField("members", "Person[]"))
	ts.Append("Person", NewField("name", abi.String.String()))
	group := Message{
		"members": []any{
			Message{"name": "Alice"},
			Message{"name": "Bob"},
		},
	}
	got, err := ts.HashStruct("Group", group)
	require.NoError(t, err)
	require.Len(t, got.Bytes(), 32)
}

func TestEIP712EncodeDataArrayOfBytes32(t *testing.T) {
	ts := NewTypes("Batch", NewField("ids", abi.Slice(abi.Bytes32).String()))
	id1 := make([]byte, 32)
	id1[0] = 0x01
	id2 := make([]byte, 32)
	id2[0] = 0x02

	got, err := ts.EncodeData("Batch", Message{"ids": [][]byte{id1, id2}})
	require.NoError(t, err)
	require.Len(t, got, 64)
}

func TestEIP712EncodeDataUnknownFieldTypeErrors(t *testing.T) {
	ts := NewTypes("Bad", NewField("x", "notarealtype"))
	_, err := ts.EncodeData("Bad", Message{"x": "whatever"})
	require.Error(t, err)
}

func TestEIP712EncodeDataArrayWrongGoTypeErrors(t *testing.T) {
	ts := NewTypes("Bad", NewField("x", abi.Slice(abi.Uint256).String()))
	_, err := ts.EncodeData("Bad", Message{"x": "not a slice"})
	require.Error(t, err)
}

func TestEIP712DomainSeparator(t *testing.T) {
	contract, err := types.NewAddressFromHex("0xCcCCccccCCCCcCCCCCCcCcCccCcCCCcCcccccccC")
	require.NoError(t, err)
	domain := NewDomain("Ether Mail", "1", big.NewInt(1), contract, nil)

	got, err := DomainSeparator(domain)
	require.NoError(t, err)
	want, err := encoding.Hex.Decode("f2cee375fa42b42143804025fc449deafd50cc031ca257e0b194a650a912090f")
	require.NoError(t, err)
	require.Equal(t, want, got.Bytes())
}

func TestEIP712DomainSeparatorOmitsUnsetFields(t *testing.T) {
	domain := NewDomain("Only Name", "", nil, nil, nil)
	fields, data := domain.fieldsAndData()
	require.Len(t, fields, 1)
	require.Equal(t, "name", fields[0].Name)
	require.Len(t, data, 1)
}

func TestEIP712DomainSeparatorRejectsEmptyDomain(t *testing.T) {
	_, err := DomainSeparator(NewDomain("", "", nil, nil, nil))
	require.Error(t, err)
}

func TestEIP712Hash(t *testing.T) {
	contract, err := types.NewAddressFromHex("0xCcCCccccCCCCcCCCCCCcCcCccCcCCCcCcccccccC")
	require.NoError(t, err)
	domain := NewDomain("Ether Mail", "1", big.NewInt(1), contract, nil)
	cowWallet, err := types.NewAddressFromHex("0xCD2a3d9F938E13CD947Ec05AbC7FE734Df8DD826")
	require.NoError(t, err)
	bobWallet, err := types.NewAddressFromHex("0xbBbBBBBbbBBBbbbBbbBbbbbBBbBbbbbBbBbbBBbB")
	require.NoError(t, err)
	mail := Message{
		"from": Message{
			"name":   "Cow",
			"wallet": cowWallet,
		},
		"to": Message{
			"name":   "Bob",
			"wallet": bobWallet,
		},
		"contents": "Hello, Bob!",
	}
	ts := NewTypes("Person",
		NewField("name", abi.String.String()),
		NewField("wallet", abi.Address.String()),
	)
	ts.Append("Mail",
		NewField("from", "Person"),
		NewField("to", "Person"),
		NewField("contents", abi.String.String()),
	)

	got, err := Hash(domain, "Mail", ts, mail)
	require.NoError(t, err)
	want, err := encoding.Hex.Decode("be609aee343fb3c4b28e1df9e632fca64fcfaede20f02e86244efddf30957bd2")
	require.NoError(t, err)
	require.Equal(t, want, got.Bytes())
}

func TestEIP712HashErrorsOnBadMessage(t *testing.T) {
	contract, err := types.NewAddressFromHex("0xCcCCccccCCCCcCCCCCCcCcCccCcCCCcCcccccccC")
	require.NoError(t, err)
	domain := NewDomain("Ether Mail", "1", big.NewInt(1), contract, nil)
	ts := NewTypes("Person",
		NewField("name", abi.String.String()),
		NewField("wallet", abi.Address.String()),
	)
	ts.Append("Mail",
		NewField("from", "Person"),
		NewField("to", "Person"),
		NewField("contents", abi.String.String()),
	)
	_, err = Hash(domain, "Mail", ts, Message{})
	require.Error(t, err)
}

func TestEIP712DomainSeparatorWithSalt(t *testing.T) {
	contract, err := types.NewAddressFromHex("0xCcCCccccCCCCcCCCCCCcCcCccCcCCCcCcccccccC")
	require.NoError(t, err)
	salt := types.NewHashFromBytes([]byte("some salt value"))

	domain := NewDomain("Ether Mail", "1", big.NewInt(1), contract, salt)
	fields, data := domain.fieldsAndData()
	require.Len(t, fields, 5)
	require.Equal(t, "salt", fields[4].Name)
	require.Equal(t, "bytes32", fields[4].Type)
	require.Equal(t, salt.Bytes(), data["salt"])

	got, err := DomainSeparator(domain)
	require.NoError(t, err)
	require.Len(t, got.Bytes(), 32)
}

func TestEIP712EncodeDataBoolField(t *testing.T) {
	ts := NewTypes("Simple", NewField("ok", abi.Bool.String()))

	got, err := ts.EncodeData("Simple", Message{"ok": true})
	require.NoError(t, err)
	require.Len(t, got, 64)

	gotFalse, err := ts.EncodeData("Simple", Message{"ok": false})
	require.NoError(t, err)
	require.NotEqual(t, got, gotFalse)
}

func TestEIP712EncodeDataNegativeInt256Field(t *testing.T) {
	ts := NewTypes("Simple", NewField("delta", abi.Int256.String()))

	got, err := ts.EncodeData("Simple", Message{"delta": big.NewInt(-42)})
	require.NoError(t, err)
	require.Len(t, got, 64)
	require.Equal(t, byte(0xff), got[32])
}

func TestEIP712EncodeDataSelfReferencingTree(t *testing.T) {
	ts := NewTypes("Node",
		NewField("value", abi.Uint256.String()),
		NewField("children", "Node[]"),
	)
	leaf := Message{"value": big.NewInt(2), "children": []any{}}
	root := Message{"value": big.NewInt(1), "children": []any{leaf}}

	got, err := ts.HashStruct("Node", root)
	require.NoError(t, err)
	require.Len(t, got.Bytes(), 32)

	leafHash, err := ts.HashStruct("Node", leaf)
	require.NoError(t, err)
	require.NotEqual(t, got.Bytes(), leafHash.Bytes())
}

func TestEIP712EncodeDataNestedArray(t *testing.T) {
	ts := NewTypes("Matrix", NewField("rows", abi.Slice(abi.Slice(abi.Uint256)).String()))

	got, err := ts.EncodeData("Matrix", Message{
		"rows": [][]*big.Int{
			{big.NewInt(1), big.NewInt(2)},
			{big.NewInt(3), big.NewInt(4), big.NewInt(5)},
		},
	})
	require.NoError(t, err)
	require.Len(t, got, 64)
}

func TestEIP712EncodeDataNestedUint8ArrayFollowsSchema(t *testing.T) {
	ts := NewTypes("Matrix", NewField("rows", abi.Slice(abi.Slice(abi.Uint8)).String()))
	got, err := ts.EncodeData("Matrix", Message{
		"rows": [][]uint8{{1, 2}, {3, 4, 5}},
	})
	require.NoError(t, err)

	words := make([][]byte, 6)
	for i := range words {
		words[i] = make([]byte, 32)
		words[i][31] = byte(i)
	}
	row0 := core.Keccak256(slices.Concat(words[1], words[2]))
	row1 := core.Keccak256(slices.Concat(words[3], words[4], words[5]))
	rows := core.Keccak256(slices.Concat(row0.Bytes(), row1.Bytes()))
	want := slices.Concat(core.Keccak256([]byte("Matrix(uint8[][] rows)")).Bytes(), rows.Bytes())
	require.Equal(t, want, got)
}

func TestEIP712BytesArrayIsNotUint8Array(t *testing.T) {
	ts := NewTypes("Both",
		NewField("blobs", "bytes[]"),
		NewField("nums", "uint8[]"),
	)
	got, err := ts.EncodeData("Both", Message{
		"blobs": [][]byte{{0x01, 0x02}, {}},
		"nums":  []byte{0x01, 0x02},
	})
	require.NoError(t, err)

	one := make([]byte, 32)
	one[31] = 0x01
	two := make([]byte, 32)
	two[31] = 0x02
	blobs := core.Keccak256(slices.Concat(core.Keccak256([]byte{0x01, 0x02}).Bytes(), core.Keccak256(nil).Bytes()))
	nums := core.Keccak256(slices.Concat(one, two))
	want := slices.Concat(core.Keccak256([]byte("Both(bytes[] blobs,uint8[] nums)")).Bytes(), blobs.Bytes(), nums.Bytes())
	require.Equal(t, want, got)
}

func TestEIP712NestedArraysMatchAlloy(t *testing.T) {
	ts := NewTypes("Arrays",
		NewField("fixed", "uint256[2]"),
		NewField("matrix", "uint8[][]"),
		NewField("blobs", "bytes[]"),
		NewField("ids", "bytes32[2]"),
		NewField("pairs", "Person[2][]"),
		NewField("flags", "bool[][2]"),
	)
	ts.Append("Person",
		NewField("name", "string"),
		NewField("wallet", "address"),
	)
	verifying, err := types.NewAddressFromHex("0xCcCCccccCCCCcCCCCCCcCcCccCcCCCcCcccccccC")
	require.NoError(t, err)
	domain := NewDomain("evmkit arrays", "1", big.NewInt(1), verifying, nil)
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	id0 := make([]byte, 32)
	id0[0] = 0x01
	id1 := make([]byte, 32)
	id1[31] = 0xff
	message := Message{
		"fixed":  []*big.Int{big.NewInt(1), maxUint256},
		"matrix": [][]uint8{{1, 2}, {}, {255}},
		"blobs":  [][]byte{{0xaa}, {}, {0xbb, 0xcc}},
		"ids":    [][]byte{id0, id1},
		"pairs": [][]any{
			{
				Message{"name": "Alice", "wallet": types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")},
				Message{"name": "Bob", "wallet": types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")},
			},
			{
				Message{"name": "", "wallet": types.ZeroAddress()},
				Message{"name": "Carol", "wallet": types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")},
			},
		},
		"flags": [][]bool{{true, false}, {}},
	}

	digest, err := Hash(domain, "Arrays", ts, message)
	require.NoError(t, err)

	sigBytes, err := encoding.Hex.Decode("0x13d8a9f12b4f9bad7a4c8b1d58aed54edda5093be1d09df8deeabc1b2c1606492ab5d8567c6fcc7c31d0f4e4df6997608802d8b087218d1d3e1486d6f94c5bd31c")
	require.NoError(t, err)
	sigBytes[64] -= 27
	sig, err := types.NewSignatureFromBytes(sigBytes)
	require.NoError(t, err)
	pub, err := sig.ECRecover(digest)
	require.NoError(t, err)
	require.Equal(t, "0x7E5F4552091A69125d5DfCb7b8C2659029395Bdf", core.PubkeyToAddress(pub).String())
}

func TestEIP712ArrayLengthMustMatchFixedSize(t *testing.T) {
	alice := Message{"name": "Alice", "wallet": types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")}
	cases := []struct {
		name    string
		typ     string
		value   any
		wantErr bool
	}{
		{"uint256[2] with 2", "uint256[2]", []*big.Int{big.NewInt(1), big.NewInt(2)}, false},
		{"uint256[2] with 1", "uint256[2]", []*big.Int{big.NewInt(1)}, true},
		{"uint256[2] with 3", "uint256[2]", []*big.Int{big.NewInt(1), big.NewInt(2), big.NewInt(3)}, true},
		{"uint256[2] with 0", "uint256[2]", []*big.Int{}, true},
		{"uint256[1] with Go array", "uint256[1]", [1]*big.Int{big.NewInt(9)}, false},
		{"Person[2][] rows of 2", "Person[2][]", [][]any{{alice, alice}, {alice, alice}}, false},
		{"Person[2][] empty outer", "Person[2][]", [][]any{}, false},
		{"Person[2][] second row of 3", "Person[2][]", [][]any{{alice, alice}, {alice, alice, alice}}, true},
		{"Person[][2] outer of 1", "Person[][2]", [][]any{{alice}}, true},
		{"Person[][2] outer of 2 ragged", "Person[][2]", [][]any{{alice}, {}}, false},
		{"bool[2][2][2] full", "bool[2][2][2]", [][][]bool{{{true, false}, {false, true}}, {{true, true}, {false, false}}}, false},
		{"bool[2][2][2] innermost short", "bool[2][2][2]", [][][]bool{{{true, false}, {false, true}}, {{true, true}, {false}}}, true},
	}
	for _, c := range cases {
		ts := NewTypes("Holder", NewField("v", c.typ))
		ts.Append("Person", NewField("name", "string"), NewField("wallet", "address"))
		_, err := ts.EncodeData("Holder", Message{"v": c.value})
		if !c.wantErr {
			require.NoError(t, err, c.name)
			continue
		}
		require.ErrorIs(t, err, ErrArrayLength, c.name)
	}
}

func TestEIP712ArrayDimensionsMustMatchSchema(t *testing.T) {
	cases := []struct {
		name  string
		typ   string
		value any
	}{
		{"uint256[] given a matrix", "uint256[]", [][]*big.Int{{big.NewInt(1)}}},
		{"uint256[][] given a flat slice", "uint256[][]", []*big.Int{big.NewInt(1)}},
		{"bytes[] given a flat byte slice", "bytes[]", []byte{0x01}},
		{"string[] given a string", "string[]", "abc"},
		{"Person[] given messages one level too deep", "Person[]", [][]any{{Message{"name": "A", "wallet": types.ZeroAddress()}}}},
		{"uint256[2][] given rows of strings", "uint256[2][]", [][]string{{"a", "b"}}},
	}
	for _, c := range cases {
		ts := NewTypes("Holder", NewField("v", c.typ))
		ts.Append("Person", NewField("name", "string"), NewField("wallet", "address"))
		_, err := ts.EncodeData("Holder", Message{"v": c.value})
		require.Error(t, err, c.name)
	}
}

func TestEIP712InvalidArrayTypesError(t *testing.T) {
	for _, typ := range []string{"uint256[0]", "uint256[01]", "uint256[x]", "uint256[-1]", "uint256[+1]", "uint256[ 1]", "[2]", "[]", "uint256]", "uint256[1]]", "uint256[99999999999999999999]"} {
		ts := NewTypes("Holder", NewField("v", typ))
		var err error
		require.NotPanics(t, func() { _, err = ts.EncodeData("Holder", Message{"v": []*big.Int{big.NewInt(1)}}) }, typ)
		require.Error(t, err, typ)
	}
}

func TestEIP712UndeclaredPrimaryTypeErrors(t *testing.T) {
	ts := NewTypes("Mail", NewField("contents", "string"))
	domain := NewDomain("evmkit", "1", big.NewInt(1), nil, nil)

	_, err := ts.EncodeData("Mial", Message{"contents": "hi"})
	require.ErrorIs(t, err, ErrUnknownType)
	require.EqualError(t, err, `eip712: type not declared in schema: "Mial"`)
	_, err = ts.HashStruct("Mial", Message{"contents": "hi"})
	require.ErrorIs(t, err, ErrUnknownType)
	_, err = Hash(domain, "", ts, Message{})
	require.ErrorIs(t, err, ErrUnknownType)
	_, err = ts.HashStructWithTypeHash(ts.TypeHash("Mail"), "Mial", Message{"contents": "hi"})
	require.ErrorIs(t, err, ErrUnknownType)
	_, err = ts.HashStructWithTypeHash(nil, "Mail", Message{"contents": "hi"})
	require.EqualError(t, err, `eip712: nil type hash for "Mail"`)

	ts.Append("Mial", NewField("contents", "string"))
	_, err = ts.EncodeData("Mial", Message{"contents": "hi"})
	require.NoError(t, err)

	empty := NewTypes("Empty")
	got, err := empty.EncodeData("Empty", Message{})
	require.NoError(t, err)
	require.Equal(t, core.Keccak256([]byte("Empty()")).Bytes(), got)
}

func TestNewDomain(t *testing.T) {
	contract, err := types.NewAddressFromHex("0xCcCCccccCCCCcCCCCCCcCcCccCcCCCcCcccccccC")
	require.NoError(t, err)
	chainID := big.NewInt(1)
	salt := types.NewHashFromBytes([]byte("salt"))

	d := NewDomain("Ether Mail", "1", chainID, contract, salt)
	require.Equal(t, "Ether Mail", d.Name)
	require.Equal(t, "1", d.Version)
	require.Same(t, chainID, d.ChainID)
	require.Same(t, contract, d.VerifyingContract)
	require.Same(t, salt, d.Salt)
}

func TestNewField(t *testing.T) {
	f := NewField("wallet", "address")
	require.Equal(t, Field{Name: "wallet", Type: "address"}, f)
}

func mailTestFixture(t *testing.T) (*Domain, Types, Message) {
	t.Helper()
	contract, err := types.NewAddressFromHex("0xCcCCccccCCCCcCCCCCCcCcCccCcCCCcCcccccccC")
	require.NoError(t, err)
	domain := NewDomain("Ether Mail", "1", big.NewInt(1), contract, nil)
	cowWallet, err := types.NewAddressFromHex("0xCD2a3d9F938E13CD947Ec05AbC7FE734Df8DD826")
	require.NoError(t, err)
	bobWallet, err := types.NewAddressFromHex("0xbBbBBBBbbBBBbbbBbbBbbbbBBbBbbbbBbBbbBBbB")
	require.NoError(t, err)
	mail := Message{
		"from":     Message{"name": "Cow", "wallet": cowWallet},
		"to":       Message{"name": "Bob", "wallet": bobWallet},
		"contents": "Hello, Bob!",
	}
	ts := NewTypes("Person",
		NewField("name", abi.String.String()),
		NewField("wallet", abi.Address.String()),
	)
	ts.Append("Mail",
		NewField("from", "Person"),
		NewField("to", "Person"),
		NewField("contents", abi.String.String()),
	)
	return domain, ts, mail
}

func TestFinalizeHashMatchesHash(t *testing.T) {
	domain, ts, mail := mailTestFixture(t)

	msgHash, err := ts.HashStruct("Mail", mail)
	require.NoError(t, err)

	got, err := FinalizeHash(domain, msgHash)
	require.NoError(t, err)

	want, err := Hash(domain, "Mail", ts, mail)
	require.NoError(t, err)
	require.Equal(t, want.Bytes(), got.Bytes())

	wantHex, err := encoding.Hex.Decode("be609aee343fb3c4b28e1df9e632fca64fcfaede20f02e86244efddf30957bd2")
	require.NoError(t, err)
	require.Equal(t, wantHex, got.Bytes())
}

func TestFinalizeHashDeterministic(t *testing.T) {
	domain, ts, mail := mailTestFixture(t)
	msgHash, err := ts.HashStruct("Mail", mail)
	require.NoError(t, err)

	h1, err := FinalizeHash(domain, msgHash)
	require.NoError(t, err)
	h2, err := FinalizeHash(domain, msgHash)
	require.NoError(t, err)
	require.Equal(t, h1.Bytes(), h2.Bytes())
}

func TestFinalizeHashSensitiveToStructHash(t *testing.T) {
	domain, _, _ := mailTestFixture(t)

	h1, err := FinalizeHash(domain, types.NewHashFromBytes([]byte("struct hash one, 32 bytes long!")))
	require.NoError(t, err)
	h2, err := FinalizeHash(domain, types.NewHashFromBytes([]byte("struct hash two, 32 bytes long!")))
	require.NoError(t, err)
	require.NotEqual(t, h1.Bytes(), h2.Bytes())
}

func TestFinalizeHashRejectsEmptyDomain(t *testing.T) {
	_, err := FinalizeHash(&Domain{}, types.NewHashFromBytes([]byte("struct hash, 32 bytes long here")))
	require.Error(t, err)
}

func TestHashStructWithTypeHashMatchesHashStruct(t *testing.T) {
	_, ts, mail := mailTestFixture(t)

	want, err := ts.HashStruct("Mail", mail)
	require.NoError(t, err)

	got, err := ts.HashStructWithTypeHash(ts.TypeHash("Mail"), "Mail", mail)
	require.NoError(t, err)
	require.Equal(t, want.Bytes(), got.Bytes())
}

func TestHashStructWithTypeHashSensitiveToTypeHash(t *testing.T) {
	_, ts, mail := mailTestFixture(t)

	h1, err := ts.HashStructWithTypeHash(ts.TypeHash("Mail"), "Mail", mail)
	require.NoError(t, err)

	fakeTypeHash := types.NewHashFromBytes([]byte("a totally different type hash!!"))
	h2, err := ts.HashStructWithTypeHash(fakeTypeHash, "Mail", mail)
	require.NoError(t, err)

	require.NotEqual(t, h1.Bytes(), h2.Bytes())
}

func TestHashStructWithTypeHashErrorsOnBadMessage(t *testing.T) {
	_, ts, _ := mailTestFixture(t)
	_, err := ts.HashStructWithTypeHash(ts.TypeHash("Mail"), "Mail", Message{})
	require.Error(t, err)
}

func TestTypedDataHashMatchesFinalizeHash(t *testing.T) {
	domain := NewDomain("Ether Mail", "1", big.NewInt(1), types.MustNewAddressFromHex("0xCcCCccccCCCCcCCCCCCcCcCccCcCCCcCcccccccC"), nil)
	separator, err := DomainSeparator(domain)
	require.NoError(t, err)
	structHash := types.NewHashFromBytes([]byte("struct hash one, 32 bytes long!"))

	finalized, err := FinalizeHash(domain, structHash)
	require.NoError(t, err)
	require.Equal(t, finalized.Bytes(), TypedDataHash(separator, structHash).Bytes())

	want := core.Keccak256(append(append([]byte{0x19, 0x01}, separator.Bytes()...), structHash.Bytes()...))
	require.Equal(t, want.Bytes(), TypedDataHash(separator, structHash).Bytes())
	require.NotEqual(t, want.Bytes(), TypedDataHash(structHash, separator).Bytes(), "the separator comes first")
}
