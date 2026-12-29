package merkl

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestDistributorReadsSendCallAndDecode(t *testing.T) {
	distributor := types.MustNewAddressFromHex("0x3Ef3D8bA38EBe18DB133cEc108f4D14CE00Dd9Ae")
	user := types.MustNewAddressFromHex("0x804528Cbf2D6d27f3B0b35BDDd7CBaFBE06e83BA")
	token := types.MustNewAddressFromHex("0x2c71f70e2Ec720AE061Ae7E0316fC9654d94f417")
	other := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	root := types.MustNewHashFromHex("0x4b71180d2c197c764795db3810e7f7a326774be7bec575197f883e34a19cb917")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x49419cd")
	leaves := []ClaimLeaf{*NewClaimLeaf(user, token, big.NewInt(5_000), []types.Hash{*root})}

	treeWords, err := abi.Pack(abi.NewTypes(abi.Bytes32, abi.Bytes32), root.Bytes(), make([]byte, 32))
	require.NoError(t, err)
	epochWord, err := abi.Pack(abi.NewTypes(abi.Uint32), uint32(3_600))
	require.NoError(t, err)
	uint48Word, err := abi.Pack(abi.NewTypes(abi.Uint48), big.NewInt(1_798_552_800))
	require.NoError(t, err)
	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), other)
	require.NoError(t, err)
	claimedWords, err := abi.Pack(abi.NewTypes(abi.Uint208, abi.Uint48, abi.Bytes32), big.NewInt(4_000), big.NewInt(1_798_537_500), root.Bytes())
	require.NoError(t, err)
	oneWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1))
	require.NoError(t, err)

	claimed, err := EncodeClaimed(user, token)
	require.NoError(t, err)
	claimRecipient, err := EncodeClaimRecipient(user, token)
	require.NoError(t, err)
	operators, err := EncodeOperators(user, other)
	require.NoError(t, err)
	mainOperators, err := EncodeMainOperators(other, token)
	require.NoError(t, err)
	claim, err := EncodeClaim(leaves)
	require.NoError(t, err)
	claimWithRecipient, err := EncodeClaimWithRecipient([]RecipientClaimLeaf{*NewRecipientClaimLeaf(&leaves[0], other, nil)})
	require.NoError(t, err)
	toggleOperator, err := EncodeToggleOperator(user, other)
	require.NoError(t, err)
	setClaimRecipient, err := EncodeSetClaimRecipient(other, token)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(d *Distributor) (any, error)
		want     string
	}{
		{"tree", EncodeTree(), treeWords, func(d *Distributor) (any, error) {
			out, err := d.GetTree(t.Context(), opts, NewDistributorRequest(distributor))
			if err != nil {
				return nil, err
			}
			return out.MerkleRoot, nil
		}, root.String()},
		{"lastTree", EncodeLastTree(), treeWords, func(d *Distributor) (any, error) {
			out, err := d.GetLastTree(t.Context(), opts, NewDistributorRequest(distributor))
			if err != nil {
				return nil, err
			}
			return out.IPFSHash, nil
		}, types.NewHashFromBytes(nil).String()},
		{"getMerkleRoot", EncodeGetMerkleRoot(), root.Bytes(), func(d *Distributor) (any, error) {
			return d.GetMerkleRoot(t.Context(), opts, NewDistributorRequest(distributor))
		}, root.String()},
		{"getEpochDuration", EncodeGetEpochDuration(), epochWord, func(d *Distributor) (any, error) {
			return d.GetEpochDuration(t.Context(), opts, NewDistributorRequest(distributor))
		}, "3600"},
		{"endOfDisputePeriod", EncodeEndOfDisputePeriod(), uint48Word, func(d *Distributor) (any, error) {
			return d.GetEndOfDisputePeriod(t.Context(), opts, NewDistributorRequest(distributor))
		}, "1798552800"},
		{"disputePeriod", EncodeDisputePeriod(), uint48Word, func(d *Distributor) (any, error) {
			return d.GetDisputePeriod(t.Context(), opts, NewDistributorRequest(distributor))
		}, "1798552800"},
		{"disputer", EncodeDisputer(), addrWord, func(d *Distributor) (any, error) {
			return d.GetDisputer(t.Context(), opts, NewDistributorRequest(distributor))
		}, other.String()},
		{"claimed", claimed, claimedWords, func(d *Distributor) (any, error) {
			out, err := d.GetClaimed(t.Context(), opts, NewUserTokenRequest(distributor, user, token))
			if err != nil {
				return nil, err
			}
			return fmt.Sprint(out.Amount, " ", out.Timestamp, " ", out.MerkleRoot), nil
		}, "4000 1798537500 " + root.String()},
		{"claimRecipient", claimRecipient, addrWord, func(d *Distributor) (any, error) {
			return d.GetClaimRecipient(t.Context(), opts, NewUserTokenRequest(distributor, user, token))
		}, other.String()},
		{"operators", operators, oneWord, func(d *Distributor) (any, error) {
			return d.IsOperator(t.Context(), opts, NewOperatorRequest(distributor, user, other))
		}, "true"},
		{"mainOperators", mainOperators, oneWord, func(d *Distributor) (any, error) {
			return d.IsMainOperator(t.Context(), opts, NewMainOperatorRequest(distributor, other, token))
		}, "true"},
		{"callClaim", claim, nil, func(d *Distributor) (any, error) {
			return "done", d.CallClaim(t.Context(), opts, NewClaimRequest(distributor, leaves))
		}, "done"},
		{"callClaimWithRecipient", claimWithRecipient, nil, func(d *Distributor) (any, error) {
			return "done", d.CallClaimWithRecipient(t.Context(), opts, NewClaimWithRecipientRequest(distributor, []RecipientClaimLeaf{*NewRecipientClaimLeaf(&leaves[0], other, nil)}))
		}, "done"},
		{"callToggleOperator", toggleOperator, nil, func(d *Distributor) (any, error) {
			return "done", d.CallToggleOperator(t.Context(), opts, NewOperatorRequest(distributor, user, other))
		}, "done"},
		{"callSetClaimRecipient", setClaimRecipient, nil, func(d *Distributor) (any, error) {
			return "done", d.CallSetClaimRecipient(t.Context(), opts, NewSetClaimRecipientRequest(distributor, other, token))
		}, "done"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params, ok := e.Params.([]any)
				require.True(t, ok)
				require.Len(t, params, 2)
				call, ok := params[0].(*rpc.CallArgs)
				require.True(t, ok)
				require.Equal(t, distributor.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Equal(t, "0x49419cd", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewDistributor(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestDistributorWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	distributor := types.MustNewAddressFromHex("0x3Ef3D8bA38EBe18DB133cEc108f4D14CE00Dd9Ae")
	token := types.MustNewAddressFromHex("0x2c71f70e2Ec720AE061Ae7E0316fC9654d94f417")
	other := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	leaves := []ClaimLeaf{*NewClaimLeaf(sender, token, big.NewInt(5_000), []types.Hash{*types.MustNewHashFromHex("0x4b71180d2c197c764795db3810e7f7a326774be7bec575197f883e34a19cb917")})}
	recipientLeaves := []RecipientClaimLeaf{*NewRecipientClaimLeaf(&leaves[0], other, []byte{0x01})}

	claim, err := EncodeClaim(leaves)
	require.NoError(t, err)
	claimWithRecipient, err := EncodeClaimWithRecipient(recipientLeaves)
	require.NoError(t, err)
	toggleOperator, err := EncodeToggleOperator(sender, other)
	require.NoError(t, err)
	setClaimRecipient, err := EncodeSetClaimRecipient(other, token)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(d *Distributor, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"claim", claim, func(d *Distributor, opts *bind.TransactOptions) (core.Transaction, error) {
			return d.Claim(t.Context(), opts, NewClaimRequest(distributor, leaves))
		}},
		{"claimWithRecipient", claimWithRecipient, func(d *Distributor, opts *bind.TransactOptions) (core.Transaction, error) {
			return d.ClaimWithRecipient(t.Context(), opts, NewClaimWithRecipientRequest(distributor, recipientLeaves))
		}},
		{"toggleOperator", toggleOperator, func(d *Distributor, opts *bind.TransactOptions) (core.Transaction, error) {
			return d.ToggleOperator(t.Context(), opts, NewOperatorRequest(distributor, sender, other))
		}},
		{"setClaimRecipient", setClaimRecipient, func(d *Distributor, opts *bind.TransactOptions) (core.Transaction, error) {
			return d.SetClaimRecipient(t.Context(), opts, NewSetClaimRecipientRequest(distributor, other, token))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(8453)).
				WithNonce(7).
				WithGasLimit(400_000).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			var raw []byte
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
				raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
				require.NoError(t, err)
				*e.Result.(*string) = core.Keccak256(raw).String()
				return nil
			}).Once()

			signed, err := tc.send(NewDistributor(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(distributor))
			require.Zero(t, dyn.Value.Sign())
			require.Equal(t, tc.calldata, dyn.Data)
		})
	}
}

func TestDistributorRejectsBadInputAndMapsReverts(t *testing.T) {
	distributor := types.MustNewAddressFromHex("0x3Ef3D8bA38EBe18DB133cEc108f4D14CE00Dd9Ae")
	user := types.MustNewAddressFromHex("0x804528Cbf2D6d27f3B0b35BDDd7CBaFBE06e83BA")
	token := types.MustNewAddressFromHex("0x2c71f70e2Ec720AE061Ae7E0316fC9654d94f417")
	one := big.NewInt(1)
	leaves := []ClaimLeaf{*NewClaimLeaf(user, token, one, nil)}
	ctx := t.Context()
	var d IDistributor = NewDistributor(mocks.NewClient(t))

	for _, opts := range []*bind.CallOptions{nil, bind.NewCallOptions(), bind.NewCallOptions().WithFrom(types.NewAddressFromBytes(nil)), bind.NewCallOptions().WithFrom(user).WithValue(one)} {
		for name, call := range map[string]func() error{
			"callClaim": func() error {
				return d.CallClaim(ctx, opts, NewClaimRequest(distributor, leaves))
			},
			"callClaimWithRecipient": func() error {
				return d.CallClaimWithRecipient(ctx, opts, NewClaimWithRecipientRequest(distributor, []RecipientClaimLeaf{*NewRecipientClaimLeaf(&leaves[0], user, nil)}))
			},
			"callToggleOperator": func() error {
				return d.CallToggleOperator(ctx, opts, NewOperatorRequest(distributor, user, token))
			},
			"callSetClaimRecipient": func() error {
				return d.CallSetClaimRecipient(ctx, opts, NewSetClaimRecipientRequest(distributor, user, token))
			},
		} {
			err := call()
			require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
			require.ErrorContains(t, err, "merkl: "+name+": invalid request: ", name)
		}
	}

	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	valued := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(one)
	_, err = d.Claim(ctx, valued, NewClaimRequest(distributor, leaves))
	require.EqualError(t, err, "merkl: claim: invalid request: value 1 sent to a nonpayable function")
	_, err = d.Claim(ctx, nil, NewClaimRequest(distributor, nil))
	require.EqualError(t, err, "merkl: claim: invalid request: leaves is empty")
	_, err = d.ClaimWithRecipient(ctx, nil, NewClaimWithRecipientRequest(distributor, []RecipientClaimLeaf{*NewRecipientClaimLeaf(&leaves[0], nil, nil)}))
	require.EqualError(t, err, "merkl: claimWithRecipient: leaves[0]: invalid request: recipient is nil")
	_, err = d.ToggleOperator(ctx, nil, NewOperatorRequest(distributor, user, nil))
	require.EqualError(t, err, "merkl: toggleOperator: invalid request: operator is nil")
	_, err = d.SetClaimRecipient(ctx, nil, nil)
	require.EqualError(t, err, "merkl: setClaimRecipient: invalid request: request is nil")
	_, err = d.GetClaimed(ctx, nil, NewUserTokenRequest(distributor, nil, token))
	require.EqualError(t, err, "merkl: claimed: invalid request: user is nil")
	_, err = d.GetTree(ctx, nil, NewDistributorRequest(nil))
	require.EqualError(t, err, "merkl: tree: invalid request: contract is nil")

	notWhitelisted := fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"0x584a7938"`)})
	invalidProof := fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"0x09bde339"`)})
	dial := errors.New("dial tcp: connection refused")
	for _, tc := range []struct {
		rpcErr   error
		sentinel error
	}{
		{notWhitelisted, ErrNotWhitelisted},
		{invalidProof, ErrInvalidProof},
		{dial, dial},
	} {
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).Return(tc.rpcErr).Once()
		err := NewDistributor(c).CallClaim(ctx, bind.NewCallOptions().WithFrom(user), NewClaimRequest(distributor, leaves))
		require.ErrorIs(t, err, tc.sentinel)
		require.ErrorContains(t, err, "merkl: callClaim: ")
	}
}
