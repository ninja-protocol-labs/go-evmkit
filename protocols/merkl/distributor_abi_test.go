package merkl

import (
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestDistributorCalldataMatchesCast(t *testing.T) {
	user := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	token := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	recipient := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	proof := []types.Hash{
		*types.MustNewHashFromHex("0x17bed8ed070f1361cfdb01481c8da6280e81816c128ebfed062f68d66e55e07a"),
		*types.MustNewHashFromHex("0x9500ea6dae0b59d39b0697301cc4c629650900e0238415e9feebeb43de3a7773"),
	}

	claim, err := EncodeClaim([]ClaimLeaf{
		*NewClaimLeaf(user, token, big.NewInt(1_000), proof),
		*NewClaimLeaf(token, recipient, big.NewInt(2_000), nil),
	})
	require.NoError(t, err)
	claimWithRecipient, err := EncodeClaimWithRecipient([]RecipientClaimLeaf{
		*NewRecipientClaimLeaf(NewClaimLeaf(user, token, big.NewInt(1_000), proof[:1]), recipient, []byte{0xde, 0xad, 0xbe, 0xef}),
	})
	require.NoError(t, err)
	toggleOperator, err := EncodeToggleOperator(user, recipient)
	require.NoError(t, err)
	setClaimRecipient, err := EncodeSetClaimRecipient(recipient, token)
	require.NoError(t, err)
	claimed, err := EncodeClaimed(user, token)
	require.NoError(t, err)
	operators, err := EncodeOperators(user, recipient)
	require.NoError(t, err)
	mainOperators, err := EncodeMainOperators(recipient, token)
	require.NoError(t, err)
	claimRecipient, err := EncodeClaimRecipient(user, token)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		cast     string
	}{
		{"claim", claim, "0x71ee95c0000000000000000000000000000000000000000000000000000000000000008000000000000000000000000000000000000000000000000000000000000000e0000000000000000000000000000000000000000000000000000000000000014000000000000000000000000000000000000000000000000000000000000001a0000000000000000000000000000000000000000000000000000000000000000200000000000000000000000011111111111111111111111111111111111111110000000000000000000000002222222222222222222222222222222222222222000000000000000000000000000000000000000000000000000000000000000200000000000000000000000022222222222222222222222222222222222222220000000000000000000000003333333333333333333333333333333333333333000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000003e800000000000000000000000000000000000000000000000000000000000007d00000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000a0000000000000000000000000000000000000000000000000000000000000000217bed8ed070f1361cfdb01481c8da6280e81816c128ebfed062f68d66e55e07a9500ea6dae0b59d39b0697301cc4c629650900e0238415e9feebeb43de3a77730000000000000000000000000000000000000000000000000000000000000000"},
		{"claimWithRecipient", claimWithRecipient, "0x9fb67b5800000000000000000000000000000000000000000000000000000000000000c0000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000001400000000000000000000000000000000000000000000000000000000000000180000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000002400000000000000000000000000000000000000000000000000000000000000001000000000000000000000000111111111111111111111111111111111111111100000000000000000000000000000000000000000000000000000000000000010000000000000000000000002222222222222222222222222222222222222222000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000003e800000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000117bed8ed070f1361cfdb01481c8da6280e81816c128ebfed062f68d66e55e07a00000000000000000000000000000000000000000000000000000000000000010000000000000000000000003333333333333333333333333333333333333333000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000004deadbeef00000000000000000000000000000000000000000000000000000000"},
		{"toggleOperator", toggleOperator, "0xbdac7ca300000000000000000000000011111111111111111111111111111111111111110000000000000000000000003333333333333333333333333333333333333333"},
		{"setClaimRecipient", setClaimRecipient, "0x68508c9800000000000000000000000033333333333333333333333333333333333333330000000000000000000000002222222222222222222222222222222222222222"},
		{"claimed", claimed, "0x0c9cbf0e00000000000000000000000011111111111111111111111111111111111111110000000000000000000000002222222222222222222222222222222222222222"},
		{"operators", operators, "0x2637588e00000000000000000000000011111111111111111111111111111111111111110000000000000000000000003333333333333333333333333333333333333333"},
		{"mainOperators", mainOperators, "0x6b5e479d00000000000000000000000033333333333333333333333333333333333333330000000000000000000000002222222222222222222222222222222222222222"},
		{"claimRecipient", claimRecipient, "0x4d272d9500000000000000000000000011111111111111111111111111111111111111110000000000000000000000002222222222222222222222222222222222222222"},
		{"tree", EncodeTree(), "0xfd54b228"},
		{"lastTree", EncodeLastTree(), "0xcce80e7a"},
		{"getMerkleRoot", EncodeGetMerkleRoot(), "0x49590657"},
		{"getEpochDuration", EncodeGetEpochDuration(), "0x5d3ea8f1"},
		{"endOfDisputePeriod", EncodeEndOfDisputePeriod(), "0x5cec892a"},
		{"disputePeriod", EncodeDisputePeriod(), "0x5bf31d4d"},
		{"disputer", EncodeDisputer(), "0x6ac56103"},
	} {
		require.Equal(t, tc.cast, encoding.Hex.EncodePrefixed(tc.calldata), tc.name)
	}

	for _, tc := range []struct {
		event *abi.Event
		topic string
	}{
		{claimedEvent, "0xf7a40077ff7a04c7e61f6f26fb13774259ddf1b6bce9ecf26a8276cdd3992683"},
		{claimRecipientUpdatedEvent, "0x65e683f3800bc24dc7a30e42fb2e833290a4725be8b3658038a3f5d502f3d29f"},
		{operatorToggledEvent, "0x42343f44c66ea1eaffa334760d3da2cb731d2a0b3b3e30423df997faa36cc95c"},
		{treeUpdatedEvent, "0x23aa2e4f757a7bd974085d3e11439a843b137b30905e3ffd51b2097c34aef62e"},
	} {
		topic, ok := tc.event.Topic0()
		require.True(t, ok)
		require.Equal(t, tc.topic, encoding.Hex.EncodePrefixed(topic[:]))
	}
}

func TestDistributorDecoders(t *testing.T) {
	root := types.MustNewHashFromHex("0x4b71180d2c197c764795db3810e7f7a326774be7bec575197f883e34a19cb917")
	treeWords, err := abi.Pack(abi.NewTypes(abi.Bytes32, abi.Bytes32), root.Bytes(), make([]byte, 32))
	require.NoError(t, err)
	tree, err := DecodeTree(treeWords)
	require.NoError(t, err)
	require.True(t, tree.MerkleRoot.Equal(root))
	require.True(t, tree.IPFSHash.IsZero())

	merkleRoot, err := DecodeGetMerkleRoot(root.Bytes())
	require.NoError(t, err)
	require.True(t, merkleRoot.Equal(root))

	epochWord, err := abi.Pack(abi.NewTypes(abi.Uint32), uint32(3_600))
	require.NoError(t, err)
	epoch, err := DecodeGetEpochDuration(epochWord)
	require.NoError(t, err)
	require.Equal(t, uint32(3_600), epoch)

	endWord, err := abi.Pack(abi.NewTypes(abi.Uint48), big.NewInt(1_798_552_800))
	require.NoError(t, err)
	end, err := DecodeUint48(endWord)
	require.NoError(t, err)
	require.Equal(t, uint64(1_798_552_800), end)
	_, err = DecodeUint48(make([]byte, 31))
	require.Error(t, err)
	dirty := make([]byte, 32)
	dirty[25] = 1
	_, err = DecodeUint48(dirty)
	require.Error(t, err)

	disputer := types.MustNewAddressFromHex("0xA61BeB4A3d02decb01039e378237032B351125B4")
	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), disputer)
	require.NoError(t, err)
	addr, err := DecodeAddress(addrWord)
	require.NoError(t, err)
	require.True(t, addr.Equal(disputer))

	amount, ok := new(big.Int).SetString("8890748423144751199811", 10)
	require.True(t, ok)
	claimedWords, err := abi.Pack(abi.NewTypes(abi.Uint208, abi.Uint48, abi.Bytes32), amount, big.NewInt(1_798_537_500), root.Bytes())
	require.NoError(t, err)
	claimed, err := DecodeClaimed(claimedWords)
	require.NoError(t, err)
	require.Equal(t, "8890748423144751199811", claimed.Amount.String())
	require.Equal(t, uint64(1_798_537_500), claimed.Timestamp)
	require.True(t, claimed.MerkleRoot.Equal(root))

	for _, tc := range []struct {
		value *big.Int
		flag  bool
	}{
		{big.NewInt(0), false},
		{big.NewInt(1), true},
		{big.NewInt(2), true},
	} {
		word, err := abi.Pack(abi.NewTypes(abi.Uint256), tc.value)
		require.NoError(t, err)
		flag, err := DecodeFlag(word)
		require.NoError(t, err)
		require.Equal(t, tc.flag, flag, tc.value.String())
	}

	_, err = DecodeTree(make([]byte, 32))
	require.Error(t, err)
	_, err = DecodeClaimed(make([]byte, 64))
	require.Error(t, err)
	_, err = DecodeFlag(nil)
	require.Error(t, err)
}

func TestDistributorDecodeAndMapRevertError(t *testing.T) {
	safeCast, err := abi.NewError("Error", abi.NewTypes(abi.String)).Encode("SafeCast: value doesn't fit in 208 bits")
	require.NoError(t, err)
	safeERC20, err := abi.NewError("Error", abi.NewTypes(abi.String)).Encode("SafeERC20: ERC20 operation did not succeed")
	require.NoError(t, err)
	exceeds, err := abi.NewError("Error", abi.NewTypes(abi.String)).Encode("ERC20: transfer amount exceeds balance")
	require.NoError(t, err)
	for _, tc := range []struct {
		data     []byte
		sentinel error
	}{
		{[]byte{0x58, 0x4a, 0x79, 0x38}, ErrNotWhitelisted},
		{[]byte{0x09, 0xbd, 0xe3, 0x39}, ErrInvalidProof},
		{[]byte{0x1d, 0xf8, 0x9e, 0x8b}, ErrInvalidLengths},
		{[]byte{0xc2, 0x2a, 0x64, 0x8e}, ErrNotTrusted},
		{[]byte{0x09, 0x4a, 0xd6, 0x58}, ErrInvalidUninitializedRoot},
		{safeCast, ErrAmountAboveUint208},
		{safeERC20, ErrTransferFailed},
		{exceeds, ErrUnknown},
		{[]byte{0x01, 0x02, 0x03, 0x04}, ErrUnknown},
	} {
		require.ErrorIs(t, DecodeError(tc.data), tc.sentinel, encoding.Hex.EncodePrefixed(tc.data))
	}
	require.EqualError(t, DecodeError(exceeds), "unknown revert: ERC20: transfer amount exceeds balance")

	insufficient, err := abi.NewError("ERC20InsufficientBalance", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256)).Encode(types.MustNewAddressFromHex("0x3Ef3D8bA38EBe18DB133cEc108f4D14CE00Dd9Ae"), big.NewInt(1), big.NewInt(2))
	require.NoError(t, err)
	dial := errors.New("dial tcp: connection refused")

	mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"0x584a7938"`)}))
	require.ErrorIs(t, mapped, ErrNotWhitelisted)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, mapped, &rpcErr)
	require.ErrorIs(t, MapRevertError(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"` + encoding.Hex.EncodePrefixed(insufficient) + `"`)}), erc20.ErrInsufficientBalance)
	require.ErrorIs(t, MapRevertError(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"0x01020304"`)}), ErrUnknown)
	require.Equal(t, dial, MapRevertError(dial))
	require.NoError(t, MapRevertError(nil))
}
