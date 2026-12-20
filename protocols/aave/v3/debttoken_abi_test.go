package v3

import (
	"bytes"
	"context"
	"math/big"
	"strings"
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

func TestDebtTokenFunctionSelectors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"approveDelegationFn", approveDelegationFn, "0xc04a8a10"},
		{"renounceDelegationFn", renounceDelegationFn, "0x91fb372d"},
		{"borrowAllowanceFn", borrowAllowanceFn, "0x6bd76d24"},
		{"delegationWithSigFn", delegationWithSigFn, "0x0b52d558"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}

	topic0, ok := borrowAllowanceDelegatedEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0xda919360433220e13b51e8c211e490d148e61a3bd53de8c097194e458b97f3e1", encoding.Hex.EncodePrefixed(topic0[:]))
	require.Equal(t, 4, borrowAllowanceDelegatedEvent.TopicCount())
}

func TestDebtTokenCalldata(t *testing.T) {
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	to := types.MustNewAddressFromHex("0x0A985E1558491B44D2de10c4D212A501FfD6840E")
	sig, err := types.NewSignatureFromBytes(append(append(bytes.Repeat([]byte{0x11}, 32), bytes.Repeat([]byte{0x22}, 32)...), 27))
	require.NoError(t, err)
	amount := big.NewInt(1_000_000_000_000_000)

	approve, err := EncodeApproveDelegation(to, amount)
	require.NoError(t, err)
	require.Equal(t, "0xc04a8a100000000000000000000000000a985e1558491b44d2de10c4d212a501ffd6840e00000000000000000000000000000000000000000000000000038d7ea4c68000", encoding.Hex.EncodePrefixed(approve))
	renounce, err := EncodeRenounceDelegation(user)
	require.NoError(t, err)
	require.Equal(t, "0x91fb372d000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", encoding.Hex.EncodePrefixed(renounce))
	allowance, err := EncodeBorrowAllowance(user, to)
	require.NoError(t, err)
	require.Equal(t, "0x6bd76d24000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000a985e1558491b44d2de10c4d212a501ffd6840e", encoding.Hex.EncodePrefixed(allowance))
	withSig, err := EncodeDelegationWithSig(user, to, amount, big.NewInt(1_800_000_000), sig)
	require.NoError(t, err)
	require.Equal(t, "0x0b52d558000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000a985e1558491b44d2de10c4d212a501ffd6840e00000000000000000000000000000000000000000000000000038d7ea4c68000000000000000000000000000000000000000000000000000000000006b49d200000000000000000000000000000000000000000000000000000000000000001b11111111111111111111111111111111111111111111111111111111111111112222222222222222222222222222222222222222222222222222222222222222", encoding.Hex.EncodePrefixed(withSig))

	for _, tc := range []struct {
		name   string
		encode func() ([]byte, error)
	}{
		{"encodeApproveDelegation", func() ([]byte, error) { return EncodeApproveDelegation(nil, amount) }},
		{"encodeApproveDelegation", func() ([]byte, error) { return EncodeApproveDelegation(to, nil) }},
		{"encodeRenounceDelegation", func() ([]byte, error) { return EncodeRenounceDelegation(nil) }},
		{"encodeBorrowAllowance", func() ([]byte, error) { return EncodeBorrowAllowance(user, nil) }},
		{"encodeDelegationWithSig", func() ([]byte, error) { return EncodeDelegationWithSig(user, to, amount, big.NewInt(1), nil) }},
		{"encodeDelegationWithSig", func() ([]byte, error) { return EncodeDelegationWithSig(nil, to, amount, big.NewInt(1), sig) }},
	} {
		data, err := tc.encode()
		require.Nil(t, data, tc.name)
		require.ErrorContains(t, err, "aavev3: "+tc.name+": ", tc.name)
	}

	word, err := abi.Pack(abi.NewTypes(abi.Uint256), amount)
	require.NoError(t, err)
	got, err := DecodeBorrowAllowance(word)
	require.NoError(t, err)
	require.Equal(t, "1000000000000000", got.String())
	got, err = DecodeBorrowAllowance(word[:31])
	require.Nil(t, got)
	require.ErrorContains(t, err, "aavev3: decodeBorrowAllowance: ")
}

func TestExtractBorrowAllowanceDelegations(t *testing.T) {
	debt := types.MustNewAddressFromHex("0x562abf6562d6A2b165aDa02b5946bc3E7b4dD653")
	from := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	to := types.MustNewAddressFromHex("0x0568130e794429D2eEBC4dafE18f25Ff1a1ed8b6")
	asset := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	topic, ok := borrowAllowanceDelegatedEvent.Topic0()
	require.True(t, ok)
	transfer, ok := balanceTransferEvent.Topic0()
	require.True(t, ok)
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(77))
	require.NoError(t, err)
	mx, err := abi.Pack(abi.NewTypes(abi.Uint256), MaxAmount())
	require.NoError(t, err)

	logs := []core.Log{
		{Address: debt, Topics: []types.Hash{*types.NewHashFromBytes([]byte(strings.Repeat("\x11", 32)))}, Data: word},
		{Address: debt, Topics: []types.Hash{*types.NewHashFromBytes(topic[:]), *types.NewHashFromBytes(from.Bytes()), *types.NewHashFromBytes(to.Bytes()), *types.NewHashFromBytes(asset.Bytes())}, Data: word},
		{Address: debt, Topics: []types.Hash{*types.NewHashFromBytes(transfer[:]), *types.NewHashFromBytes(from.Bytes()), *types.NewHashFromBytes(to.Bytes())}, Data: word},
		{Address: debt, Topics: []types.Hash{*types.NewHashFromBytes(topic[:]), *types.NewHashFromBytes(from.Bytes()), *types.NewHashFromBytes(to.Bytes())}, Data: word},
		{Address: asset, Topics: []types.Hash{*types.NewHashFromBytes(topic[:]), *types.NewHashFromBytes(to.Bytes()), *types.NewHashFromBytes(from.Bytes()), *types.NewHashFromBytes(asset.Bytes())}, Data: mx},
		{Address: debt, Topics: []types.Hash{{}}},
		{Address: debt},
	}

	got, err := ExtractBorrowAllowanceDelegations(logs)
	require.NoError(t, err)
	require.Len(t, got, 2)
	require.True(t, got[0].Contract.Equal(debt))
	require.True(t, got[0].FromUser.Equal(from))
	require.True(t, got[0].ToUser.Equal(to))
	require.True(t, got[0].Asset.Equal(asset))
	require.Equal(t, "77", got[0].Amount.String())
	require.True(t, got[1].Contract.Equal(asset))
	require.True(t, got[1].FromUser.Equal(to))
	require.True(t, got[1].ToUser.Equal(from))
	require.Zero(t, got[1].Amount.Cmp(MaxAmount()))

	none, err := ExtractBorrowAllowanceDelegations(nil)
	require.NoError(t, err)
	require.Empty(t, none)

	logs[4].Data = mx[:31]
	_, err = ExtractBorrowAllowanceDelegations(logs)
	require.ErrorContains(t, err, "aavev3: extractBorrowAllowanceDelegations: logs[4]: ")
}

func TestDebtTokenWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa70))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	debt := types.MustNewAddressFromHex("0x562abf6562d6A2b165aDa02b5946bc3E7b4dD653")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	gateway := types.MustNewAddressFromHex("0x0568130e794429D2eEBC4dafE18f25Ff1a1ed8b6")
	sig, err := types.NewSignatureFromBytes(append(append(bytes.Repeat([]byte{0x11}, 32), bytes.Repeat([]byte{0x22}, 32)...), 27))
	require.NoError(t, err)
	deadline := big.NewInt(1_800_000_000)

	approveData, err := EncodeApproveDelegation(gateway, MaxAmount())
	require.NoError(t, err)
	approveZeroData, err := EncodeApproveDelegation(gateway, big.NewInt(0))
	require.NoError(t, err)
	renounceData, err := EncodeRenounceDelegation(user)
	require.NoError(t, err)
	withSigData, err := EncodeDelegationWithSig(user, gateway, big.NewInt(5), deadline, sig)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(v *VariableDebtToken, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"approveDelegation", approveData, func(v *VariableDebtToken, opts *bind.TransactOptions) (core.Transaction, error) {
			return v.ApproveDelegation(t.Context(), opts, NewApproveDelegationRequest(debt, gateway, MaxAmount()))
		}},
		{"approveDelegation zero", approveZeroData, func(v *VariableDebtToken, opts *bind.TransactOptions) (core.Transaction, error) {
			return v.ApproveDelegation(t.Context(), opts, NewApproveDelegationRequest(debt, gateway, big.NewInt(0)))
		}},
		{"renounceDelegation", renounceData, func(v *VariableDebtToken, opts *bind.TransactOptions) (core.Transaction, error) {
			return v.RenounceDelegation(t.Context(), opts, NewRenounceDelegationRequest(debt, user))
		}},
		{"delegationWithSig", withSigData, func(v *VariableDebtToken, opts *bind.TransactOptions) (core.Transaction, error) {
			return v.DelegationWithSig(t.Context(), opts, NewDelegationWithSigRequest(debt, user, gateway, big.NewInt(5), deadline, sig))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(84532)).
				WithNonce(3).
				WithGasLimit(200_000).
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

			signed, err := tc.send(NewVariableDebtToken(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(debt))
			require.Equal(t, "0", dyn.Value.String())
			require.Equal(t, tc.calldata, dyn.Data)
			got, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, got.Equal(sender))
		})
	}
}

func TestDebtTokenWritesRejectInvalidRequestWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa70))
	require.NoError(t, err)
	debt := types.MustNewAddressFromHex("0x562abf6562d6A2b165aDa02b5946bc3E7b4dD653")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	sig, err := types.NewSignatureFromBytes(append(append(bytes.Repeat([]byte{0x11}, 32), bytes.Repeat([]byte{0x22}, 32)...), 27))
	require.NoError(t, err)
	v := NewVariableDebtTokenWriter(mocks.NewClient(t))
	ctx := t.Context()
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))
	paying := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(1))

	for _, tc := range []struct {
		name string
		call func() (core.Transaction, error)
		want string
	}{
		{"approveDelegation", func() (core.Transaction, error) { return v.ApproveDelegation(ctx, opts, &ApproveDelegationRequest{}) }, "contract is nil"},
		{"approveDelegation", func() (core.Transaction, error) {
			return v.ApproveDelegation(ctx, paying, NewApproveDelegationRequest(debt, user, big.NewInt(1)))
		}, "value 1 sent to a nonpayable function"},
		{"renounceDelegation", func() (core.Transaction, error) { return v.RenounceDelegation(ctx, opts, &RenounceDelegationRequest{}) }, "contract is nil"},
		{"renounceDelegation", func() (core.Transaction, error) {
			return v.RenounceDelegation(ctx, paying, NewRenounceDelegationRequest(debt, user))
		}, "value 1 sent to a nonpayable function"},
		{"delegationWithSig", func() (core.Transaction, error) { return v.DelegationWithSig(ctx, opts, &DelegationWithSigRequest{}) }, "contract is nil"},
		{"delegationWithSig", func() (core.Transaction, error) {
			return v.DelegationWithSig(ctx, paying, NewDelegationWithSigRequest(debt, user, user, big.NewInt(1), big.NewInt(1), sig))
		}, "value 1 sent to a nonpayable function"},
	} {
		signed, err := tc.call()
		require.Nil(t, signed, tc.name)
		require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.name)
		require.ErrorContains(t, err, "aavev3: "+tc.name+": ", tc.name)
		require.ErrorContains(t, err, tc.want, tc.name)
	}
}
