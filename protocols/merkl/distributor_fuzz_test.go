package merkl

import (
	"bytes"
	"math/big"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzDistributorDecodersNeverPanic$' -fuzztime=10s ./protocols/merkl
func FuzzDistributorDecodersNeverPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 96))
	f.Add([]byte{0x58, 0x4a, 0x79, 0x38})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0, 0x00})

	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = DecodeTree(data)
		_, _ = DecodeGetMerkleRoot(data)
		_, _ = DecodeGetEpochDuration(data)
		_, _ = DecodeUint48(data)
		_, _ = DecodeAddress(data)
		_, _ = DecodeClaimed(data)
		_, _ = DecodeFlag(data)
		require.Error(t, DecodeError(data))

		claimed, ok := claimedEvent.Topic0()
		require.True(t, ok)
		recipient, ok := claimRecipientUpdatedEvent.Topic0()
		require.True(t, ok)
		toggled, ok := operatorToggledEvent.Topic0()
		require.True(t, ok)
		tree, ok := treeUpdatedEvent.Topic0()
		require.True(t, ok)
		word := types.NewHashFromBytes(data[:min(len(data), 32)])
		logs := []core.Log{
			{Topics: []types.Hash{*types.NewHashFromBytes(claimed[:]), *word, *word}, Data: data},
			{Topics: []types.Hash{*types.NewHashFromBytes(recipient[:]), *word, *word, *word}, Data: data},
			{Topics: []types.Hash{*types.NewHashFromBytes(toggled[:]), *word, *word}, Data: data},
			{Topics: []types.Hash{*types.NewHashFromBytes(tree[:])}, Data: data},
			{Data: data},
		}
		_, _ = ExtractClaims(logs)
		_, _ = ExtractClaimRecipientUpdates(logs)
		_, _ = ExtractOperatorToggles(logs)
		_, _ = ExtractTreeUpdates(logs)
	})
}

// go test -run '^$' -fuzz '^FuzzClaimRoundTrip$' -fuzztime=10s ./protocols/merkl
func FuzzClaimRoundTrip(f *testing.F) {
	f.Add([]byte{0x80, 0x45}, []byte{0x2c, 0x71}, []byte{0x01, 0xe2}, []byte{0x17, 0xbe}, uint8(2), uint8(3), false)
	f.Add(make([]byte, 20), make([]byte, 20), make([]byte, 27), []byte{}, uint8(0), uint8(0), true)
	f.Add([]byte{}, []byte{0x01}, []byte{}, make([]byte, 64), uint8(7), uint8(1), false)

	f.Fuzz(func(t *testing.T, userRaw, tokenRaw, amountRaw, seed []byte, count, depth uint8, negative bool) {
		user := types.NewAddressFromBytes(userRaw[:min(len(userRaw), 20)])
		token := types.NewAddressFromBytes(tokenRaw[:min(len(tokenRaw), 20)])
		amount := new(big.Int).SetBytes(amountRaw[:min(len(amountRaw), 40)])
		if negative {
			amount.Neg(amount)
		}
		proof := make([]types.Hash, int(depth)%8)
		for i := range proof {
			proof[i] = *core.Keccak256(append(slices.Clone(seed), byte(i)))
		}
		leaves := make([]ClaimLeaf, int(count)%4)
		for i := range leaves {
			leaves[i] = *NewClaimLeaf(user, token, new(big.Int).Add(amount, big.NewInt(int64(i))), proof[:i%(len(proof)+1)])
		}
		contract := types.MustNewAddressFromHex("0x3Ef3D8bA38EBe18DB133cEc108f4D14CE00Dd9Ae")

		err := NewClaimRequest(contract, leaves).Validate()
		if len(leaves) == 0 || user.IsZero() || token.IsZero() || amount.Sign() < 0 || new(big.Int).Add(amount, big.NewInt(int64(len(leaves)-1))).BitLen() > 208 {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)

		calldata, err := EncodeClaim(leaves)
		require.NoError(t, err)
		vals, err := claimFn.DecodeCall(calldata)
		require.NoError(t, err)
		users := vals[0].([]any)
		tokens := vals[1].([]any)
		amounts := vals[2].([]any)
		proofs := vals[3].([]any)
		require.Len(t, users, len(leaves))
		for i := range leaves {
			require.True(t, (&leaves[i]).User.Equal(users[i].(*types.Address)))
			require.True(t, (&leaves[i]).Token.Equal(tokens[i].(*types.Address)))
			require.Zero(t, (&leaves[i]).Amount.Cmp(amounts[i].(*big.Int)))
			elems := proofs[i].([]any)
			require.Len(t, elems, len((&leaves[i]).Proof))
			for j := range elems {
				require.Equal(t, (&(&leaves[i]).Proof[j]).Bytes(), elems[j].([]byte))
			}
		}

		recipientLeaves := make([]RecipientClaimLeaf, len(leaves))
		for i := range leaves {
			recipientLeaves[i] = *NewRecipientClaimLeaf(&leaves[i], token, seed)
		}
		require.NoError(t, NewClaimWithRecipientRequest(contract, recipientLeaves).Validate())
		calldata, err = EncodeClaimWithRecipient(recipientLeaves)
		require.NoError(t, err)
		vals, err = claimWithRecipientFn.DecodeCall(calldata)
		require.NoError(t, err)
		recipients := vals[4].([]any)
		datas := vals[5].([]any)
		for i := range recipientLeaves {
			require.True(t, token.Equal(recipients[i].(*types.Address)))
			require.True(t, bytes.Equal(seed, datas[i].([]byte)))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzClaimLeafVerify$' -fuzztime=10s ./protocols/merkl
func FuzzClaimLeafVerify(f *testing.F) {
	f.Add([]byte{0x80, 0x45}, []byte{0x2c, 0x71}, uint64(5_000), uint64(7_000), []byte{0x17})
	f.Add(make([]byte, 20), []byte{0x01}, uint64(0), uint64(0), []byte{})
	f.Add([]byte{0xff}, make([]byte, 20), uint64(1)<<63, uint64(1), make([]byte, 40))

	f.Fuzz(func(t *testing.T, userRaw, tokenRaw []byte, amountA, amountB uint64, seed []byte) {
		user := types.NewAddressFromBytes(userRaw[:min(len(userRaw), 20)])
		token := types.NewAddressFromBytes(tokenRaw[:min(len(tokenRaw), 20)])
		if user.IsZero() || token.IsZero() {
			return
		}
		a := NewClaimLeaf(user, token, new(big.Int).SetUint64(amountA), nil)
		b := NewClaimLeaf(token, user, new(big.Int).SetUint64(amountB), nil)
		hashA, err := a.Hash()
		require.NoError(t, err)
		hashB, err := b.Hash()
		require.NoError(t, err)
		sibling := core.Keccak256(seed)
		var pair []byte
		if bytes.Compare(hashA.Bytes(), hashB.Bytes()) < 0 {
			pair = slices.Concat(hashA.Bytes(), hashB.Bytes())
		} else {
			pair = slices.Concat(hashB.Bytes(), hashA.Bytes())
		}
		node := core.Keccak256(pair)
		var top []byte
		if bytes.Compare(node.Bytes(), sibling.Bytes()) < 0 {
			top = slices.Concat(node.Bytes(), sibling.Bytes())
		} else {
			top = slices.Concat(sibling.Bytes(), node.Bytes())
		}
		root := core.Keccak256(top)

		a.Proof = []types.Hash{*hashB, *sibling}
		b.Proof = []types.Hash{*hashA, *sibling}
		valid, err := a.Verify(root)
		require.NoError(t, err)
		require.True(t, valid)
		valid, err = b.Verify(root)
		require.NoError(t, err)
		require.True(t, valid)

		a.Amount = new(big.Int).Add(a.Amount, big.NewInt(1))
		valid, err = a.Verify(root)
		require.NoError(t, err)
		require.False(t, valid)
	})
}

// go test -run '^$' -fuzz '^FuzzClaimable$' -fuzztime=10s ./protocols/merkl
func FuzzClaimable(f *testing.F) {
	f.Add([]byte{0x01, 0xe2}, []byte{0x01, 0xdf})
	f.Add([]byte{}, []byte{})
	f.Add(make([]byte, 33), []byte{0x01})

	f.Fuzz(func(t *testing.T, cumulativeRaw, claimedRaw []byte) {
		cumulative := new(big.Int).SetBytes(cumulativeRaw)
		claimed := new(big.Int).SetBytes(claimedRaw)
		out, err := Claimable(cumulative, claimed)
		if cumulative.BitLen() > 256 || claimed.BitLen() > 256 {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		if cumulative.Cmp(claimed) < 0 {
			require.ErrorIs(t, err, ErrCumulativeBelowClaimed)
			return
		}
		require.NoError(t, err)
		require.Zero(t, new(big.Int).Add(out, claimed).Cmp(cumulative))
	})
}
