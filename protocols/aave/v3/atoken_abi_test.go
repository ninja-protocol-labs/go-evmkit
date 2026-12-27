package v3

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"fmt"
	"math/big"
	"strings"
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestATokenFunctionSelectors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"underlyingAssetAddressFn", underlyingAssetAddressFn, "0xb16a19de"},
		{"reserveTreasuryAddressFn", reserveTreasuryAddressFn, "0xae167335"},
		{"getIncentivesControllerFn", getIncentivesControllerFn, "0x75d26413"},
		{"scaledBalanceOfFn", scaledBalanceOfFn, "0x1da24f3e"},
		{"getScaledUserBalanceAndSupplyFn", getScaledUserBalanceAndSupplyFn, "0x0afbcdc9"},
		{"scaledTotalSupplyFn", scaledTotalSupplyFn, "0xb1bf962d"},
		{"getPreviousIndexFn", getPreviousIndexFn, "0xe0753986"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}
}

func TestATokenEventTopics(t *testing.T) {
	for _, tc := range []struct {
		name  string
		event *abi.Event
		want  string
		count int
	}{
		{"balanceTransferEvent", balanceTransferEvent, "0x4beccb90f994c31aced7a23b5611020728a23d8ec5cddd1a3e9d97b96fda8666", 3},
		{"scaledMintEvent", scaledMintEvent, "0x458f5fa412d0f69b08dd84872b0215675cc67bc1d5b6fd93300a1c3878b86196", 3},
		{"scaledBurnEvent", scaledBurnEvent, "0x4cf25bc1d991c17529c25213d3cc0cda295eeaad5f13f361969b12ea48015f90", 3},
	} {
		topic0, ok := tc.event.Topic0()
		require.True(t, ok, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(topic0[:]), tc.name)
		require.Equal(t, tc.count, tc.event.TopicCount(), tc.name)
	}
}

func TestATokenCalldata(t *testing.T) {
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	word := "000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"

	require.Equal(t, "0xb16a19de", encoding.Hex.EncodePrefixed(EncodeUnderlyingAssetAddress()))
	require.Equal(t, "0xae167335", encoding.Hex.EncodePrefixed(EncodeReserveTreasuryAddress()))
	require.Equal(t, "0x75d26413", encoding.Hex.EncodePrefixed(EncodeGetIncentivesController()))
	require.Equal(t, "0xb1bf962d", encoding.Hex.EncodePrefixed(EncodeScaledTotalSupply()))
	require.Equal(t, "0x7535d246", encoding.Hex.EncodePrefixed(EncodeProtocolPool()))

	for _, tc := range []struct {
		name   string
		encode func(*types.Address) ([]byte, error)
		want   string
	}{
		{"encodeScaledBalanceOf", EncodeScaledBalanceOf, "0x1da24f3e"},
		{"encodeGetScaledUserBalanceAndSupply", EncodeGetScaledUserBalanceAndSupply, "0x0afbcdc9"},
		{"encodeGetPreviousIndex", EncodeGetPreviousIndex, "0xe0753986"},
	} {
		data, err := tc.encode(user)
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want+word, encoding.Hex.EncodePrefixed(data), tc.name)
		data, err = tc.encode(nil)
		require.Nil(t, data, tc.name)
		require.ErrorContains(t, err, "aavev3: "+tc.name+": ", tc.name)
	}
}

func TestDecodeATokenResults(t *testing.T) {
	asset := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), asset)
	require.NoError(t, err)
	ray, ok := new(big.Int).SetString("1000000000000000000000000000", 10)
	require.True(t, ok)
	intWord, err := abi.Pack(abi.NewTypes(abi.Uint256), ray)
	require.NoError(t, err)
	pair, err := abi.Pack(getScaledUserBalanceAndSupplyFn.Outputs(), big.NewInt(5), big.NewInt(9))
	require.NoError(t, err)

	for name, decode := range map[string]func([]byte) (*types.Address, error){
		"decodeUnderlyingAssetAddress":  DecodeUnderlyingAssetAddress,
		"decodeReserveTreasuryAddress":  DecodeReserveTreasuryAddress,
		"decodeGetIncentivesController": DecodeGetIncentivesController,
	} {
		got, err := decode(addrWord)
		require.NoError(t, err, name)
		require.True(t, got.Equal(asset), name)
		got, err = decode(addrWord[:31])
		require.Nil(t, got, name)
		require.ErrorContains(t, err, "aavev3: "+name+": ", name)
		got, err = decode(append([]byte{0x01}, addrWord[1:]...))
		require.Nil(t, got, name)
		require.ErrorContains(t, err, "aavev3: "+name+": ", name)
	}
	for name, decode := range map[string]func([]byte) (*big.Int, error){
		"decodeScaledBalanceOf":   DecodeScaledBalanceOf,
		"decodeScaledTotalSupply": DecodeScaledTotalSupply,
		"decodeGetPreviousIndex":  DecodeGetPreviousIndex,
	} {
		got, err := decode(intWord)
		require.NoError(t, err, name)
		require.Zero(t, got.Cmp(ray), name)
		got, err = decode(intWord[:31])
		require.Nil(t, got, name)
		require.ErrorContains(t, err, "aavev3: "+name+": ", name)
	}

	got, err := DecodeGetScaledUserBalanceAndSupply(pair)
	require.NoError(t, err)
	require.Equal(t, "5 9", fmt.Sprint(got.ScaledBalance, got.ScaledTotalSupply))
	got, err = DecodeGetScaledUserBalanceAndSupply(pair[:63])
	require.Nil(t, got)
	require.ErrorContains(t, err, "aavev3: decodeGetScaledUserBalanceAndSupply: ")
}

func TestExtractATokenEvents(t *testing.T) {
	aToken := types.MustNewAddressFromHex("0x96e32dE4B1d1617B8c2AE13a88B9cC287239b13f")
	from := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	to := types.MustNewAddressFromHex("0x0A985E1558491B44D2de10c4D212A501FfD6840E")
	transferTopic, ok := balanceTransferEvent.Topic0()
	require.True(t, ok)
	mintTopic, ok := scaledMintEvent.Topic0()
	require.True(t, ok)
	burnTopic, ok := scaledBurnEvent.Topic0()
	require.True(t, ok)
	pair, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(100), big.NewInt(1_050))
	require.NoError(t, err)
	triple, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(100), big.NewInt(3), big.NewInt(1_050))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: aToken, Topics: []types.Hash{*types.NewHashFromBytes([]byte(strings.Repeat("\x11", 32)))}, Data: pair},
		{Address: aToken, Topics: []types.Hash{*types.NewHashFromBytes(transferTopic[:]), *types.NewHashFromBytes(from.Bytes()), *types.NewHashFromBytes(to.Bytes())}, Data: pair},
		{Address: aToken, Topics: []types.Hash{*types.NewHashFromBytes(mintTopic[:]), *types.NewHashFromBytes(from.Bytes()), *types.NewHashFromBytes(to.Bytes())}, Data: triple},
		{Address: aToken, Topics: []types.Hash{*types.NewHashFromBytes(burnTopic[:]), *types.NewHashFromBytes(from.Bytes()), *types.NewHashFromBytes(to.Bytes())}, Data: triple},
		{Address: aToken, Topics: []types.Hash{*types.NewHashFromBytes(transferTopic[:]), *types.NewHashFromBytes(from.Bytes())}, Data: pair},
		{Address: aToken},
	}

	transfers, err := ExtractBalanceTransfers(logs)
	require.NoError(t, err)
	require.Len(t, transfers, 1)
	require.True(t, transfers[0].Contract.Equal(aToken))
	require.True(t, transfers[0].From.Equal(from))
	require.True(t, transfers[0].To.Equal(to))
	require.Equal(t, "100 1050", fmt.Sprint(transfers[0].Value, transfers[0].Index))

	mints, err := ExtractScaledMints(logs)
	require.NoError(t, err)
	require.Len(t, mints, 1)
	require.True(t, mints[0].Caller.Equal(from))
	require.True(t, mints[0].OnBehalfOf.Equal(to))
	require.Equal(t, "100 3 1050", fmt.Sprint(mints[0].Value, mints[0].BalanceIncrease, mints[0].Index))

	burns, err := ExtractScaledBurns(logs)
	require.NoError(t, err)
	require.Len(t, burns, 1)
	require.True(t, burns[0].From.Equal(from))
	require.True(t, burns[0].Target.Equal(to))
	require.Equal(t, "100 3 1050", fmt.Sprint(burns[0].Value, burns[0].BalanceIncrease, burns[0].Index))

	logs[1].Data = pair[:32]
	logs[2].Data = triple[:64]
	logs[3].Data = nil
	_, err = ExtractBalanceTransfers(logs)
	require.ErrorContains(t, err, "aavev3: extractBalanceTransfers: logs[1]: ")
	_, err = ExtractScaledMints(logs)
	require.ErrorContains(t, err, "aavev3: extractScaledMints: logs[2]: ")
	_, err = ExtractScaledBurns(logs)
	require.ErrorContains(t, err, "aavev3: extractScaledBurns: logs[3]: ")
}

func TestATokenWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa70))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	aToken := types.MustNewAddressFromHex("0x96e32dE4B1d1617B8c2AE13a88B9cC287239b13f")
	owner := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	to := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	sig, err := types.NewSignatureFromBytes(append(append(bytes.Repeat([]byte{0x11}, 32), bytes.Repeat([]byte{0x22}, 32)...), 27))
	require.NoError(t, err)

	transferData, err := erc20.EncodeTransfer(to, big.NewInt(100))
	require.NoError(t, err)
	approveData, err := erc20.EncodeApprove(to, big.NewInt(50))
	require.NoError(t, err)
	approveZeroData, err := erc20.EncodeApprove(to, big.NewInt(0))
	require.NoError(t, err)
	transferFromData, err := erc20.EncodeTransferFrom(owner, to, big.NewInt(25))
	require.NoError(t, err)
	permitData, err := erc2612.EncodePermit(owner, to, big.NewInt(10), big.NewInt(1_800_000_000), sig)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(a *AToken, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"transfer", transferData, func(a *AToken, opts *bind.TransactOptions) (core.Transaction, error) {
			return a.Transfer(t.Context(), opts, erc20.NewTransferRequest(aToken, to, big.NewInt(100)))
		}},
		{"approve", approveData, func(a *AToken, opts *bind.TransactOptions) (core.Transaction, error) {
			return a.Approve(t.Context(), opts, erc20.NewApproveRequest(aToken, to, big.NewInt(50)))
		}},
		{"approve zero amount", approveZeroData, func(a *AToken, opts *bind.TransactOptions) (core.Transaction, error) {
			return a.Approve(t.Context(), opts, erc20.NewApproveRequest(aToken, to, big.NewInt(0)))
		}},
		{"transferFrom", transferFromData, func(a *AToken, opts *bind.TransactOptions) (core.Transaction, error) {
			return a.TransferFrom(t.Context(), opts, erc20.NewTransferFromRequest(aToken, owner, to, big.NewInt(25)))
		}},
		{"permit", permitData, func(a *AToken, opts *bind.TransactOptions) (core.Transaction, error) {
			return a.Permit(t.Context(), opts, erc2612.NewPermitRequest(aToken, owner, to, big.NewInt(10), big.NewInt(1_800_000_000), sig))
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

			signed, err := tc.send(NewAToken(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(aToken))
			require.Equal(t, "0", dyn.Value.String())
			require.Equal(t, tc.calldata, dyn.Data)
			got, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, got.Equal(sender))
		})
	}
}

func TestATokenMethodsRejectInvalidRequestWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa70))
	require.NoError(t, err)
	aToken := types.MustNewAddressFromHex("0x96e32dE4B1d1617B8c2AE13a88B9cC287239b13f")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	sig, err := types.NewSignatureFromBytes(append(append(bytes.Repeat([]byte{0x11}, 32), bytes.Repeat([]byte{0x22}, 32)...), 27))
	require.NoError(t, err)
	one := big.NewInt(1)
	deadline := big.NewInt(1_800_000_000)
	a := NewAToken(mocks.NewClient(t))
	ctx := t.Context()
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))
	paying := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(1))

	for _, tc := range []struct {
		name string
		call func() error
		want string
	}{
		{"callTransfer", func() error { _, err := a.CallTransfer(ctx, nil, nil); return err }, "request is nil"},
		{"callTransfer", func() error {
			_, err := a.CallTransfer(ctx, nil, erc20.NewTransferRequest(zero, user, one))
			return err
		}, "contract is the zero address"},
		{"callTransfer", func() error {
			_, err := a.CallTransfer(ctx, nil, erc20.NewTransferRequest(aToken, zero, one))
			return err
		}, "to is the zero address"},
		{"callApprove", func() error { _, err := a.CallApprove(ctx, nil, erc20.NewApproveRequest(zero, user, one)); return err }, "contract is the zero address"},
		{"callApprove", func() error {
			_, err := a.CallApprove(ctx, nil, erc20.NewApproveRequest(aToken, zero, one))
			return err
		}, "spender is the zero address"},
		{"callTransferFrom", func() error {
			_, err := a.CallTransferFrom(ctx, nil, erc20.NewTransferFromRequest(zero, user, user, one))
			return err
		}, "contract is the zero address"},
		{"callTransferFrom", func() error {
			_, err := a.CallTransferFrom(ctx, nil, erc20.NewTransferFromRequest(aToken, zero, user, one))
			return err
		}, "from is the zero address"},
		{"callTransferFrom", func() error {
			_, err := a.CallTransferFrom(ctx, nil, erc20.NewTransferFromRequest(aToken, user, zero, one))
			return err
		}, "to is the zero address"},
		{"callTransfer", func() error {
			_, err := a.CallTransfer(ctx, nil, erc20.NewTransferRequest(aToken, user, one))
			return err
		}, "opts.From is unset, and the aToken would simulate for the zero address"},
		{"callTransfer", func() error {
			_, err := a.CallTransfer(ctx, bind.NewCallOptions(), erc20.NewTransferRequest(aToken, user, one))
			return err
		}, "opts.From is unset, and the aToken would simulate for the zero address"},
		{"callTransfer", func() error {
			_, err := a.CallTransfer(ctx, bind.NewCallOptions().WithFrom(zero), erc20.NewTransferRequest(aToken, user, one))
			return err
		}, "opts.From is unset, and the aToken would simulate for the zero address"},
		{"callTransfer", func() error {
			_, err := a.CallTransfer(ctx, bind.NewCallOptions().WithFrom(user).WithValue(one), erc20.NewTransferRequest(aToken, user, one))
			return err
		}, "value 1 sent to a nonpayable function"},
		{"callApprove", func() error {
			_, err := a.CallApprove(ctx, nil, erc20.NewApproveRequest(aToken, user, one))
			return err
		}, "opts.From is unset, and the aToken would simulate for the zero address"},
		{"callApprove", func() error {
			_, err := a.CallApprove(ctx, bind.NewCallOptions(), erc20.NewApproveRequest(aToken, user, one))
			return err
		}, "opts.From is unset, and the aToken would simulate for the zero address"},
		{"callApprove", func() error {
			_, err := a.CallApprove(ctx, bind.NewCallOptions().WithFrom(zero), erc20.NewApproveRequest(aToken, user, one))
			return err
		}, "opts.From is unset, and the aToken would simulate for the zero address"},
		{"callApprove", func() error {
			_, err := a.CallApprove(ctx, bind.NewCallOptions().WithFrom(user).WithValue(one), erc20.NewApproveRequest(aToken, user, one))
			return err
		}, "value 1 sent to a nonpayable function"},
		{"callTransferFrom", func() error {
			_, err := a.CallTransferFrom(ctx, nil, erc20.NewTransferFromRequest(aToken, user, user, one))
			return err
		}, "opts.From is unset, and the aToken would simulate for the zero address"},
		{"callTransferFrom", func() error {
			_, err := a.CallTransferFrom(ctx, bind.NewCallOptions(), erc20.NewTransferFromRequest(aToken, user, user, one))
			return err
		}, "opts.From is unset, and the aToken would simulate for the zero address"},
		{"callTransferFrom", func() error {
			_, err := a.CallTransferFrom(ctx, bind.NewCallOptions().WithFrom(zero), erc20.NewTransferFromRequest(aToken, user, user, one))
			return err
		}, "opts.From is unset, and the aToken would simulate for the zero address"},
		{"callTransferFrom", func() error {
			_, err := a.CallTransferFrom(ctx, bind.NewCallOptions().WithFrom(user).WithValue(one), erc20.NewTransferFromRequest(aToken, user, user, one))
			return err
		}, "value 1 sent to a nonpayable function"},
		{"transfer", func() error { _, err := a.Transfer(ctx, opts, nil); return err }, "request is nil"},
		{"transfer", func() error { _, err := a.Transfer(ctx, opts, erc20.NewTransferRequest(zero, user, one)); return err }, "contract is the zero address"},
		{"transfer", func() error { _, err := a.Transfer(ctx, opts, erc20.NewTransferRequest(aToken, zero, one)); return err }, "to is the zero address"},
		{"transfer", func() error {
			_, err := a.Transfer(ctx, paying, erc20.NewTransferRequest(aToken, user, one))
			return err
		}, "value 1 sent to a nonpayable function"},
		{"approve", func() error { _, err := a.Approve(ctx, opts, erc20.NewApproveRequest(zero, user, one)); return err }, "contract is the zero address"},
		{"approve", func() error { _, err := a.Approve(ctx, opts, erc20.NewApproveRequest(aToken, zero, one)); return err }, "spender is the zero address"},
		{"approve", func() error { _, err := a.Approve(ctx, paying, erc20.NewApproveRequest(aToken, user, one)); return err }, "value 1 sent to a nonpayable function"},
		{"transferFrom", func() error {
			_, err := a.TransferFrom(ctx, opts, erc20.NewTransferFromRequest(zero, user, user, one))
			return err
		}, "contract is the zero address"},
		{"transferFrom", func() error {
			_, err := a.TransferFrom(ctx, opts, erc20.NewTransferFromRequest(aToken, zero, user, one))
			return err
		}, "from is the zero address"},
		{"transferFrom", func() error {
			_, err := a.TransferFrom(ctx, opts, erc20.NewTransferFromRequest(aToken, user, zero, one))
			return err
		}, "to is the zero address"},
		{"transferFrom", func() error {
			_, err := a.TransferFrom(ctx, paying, erc20.NewTransferFromRequest(aToken, user, user, one))
			return err
		}, "value 1 sent to a nonpayable function"},
		{"permit", func() error {
			_, err := a.Permit(ctx, opts, erc2612.NewPermitRequest(zero, user, user, one, deadline, sig))
			return err
		}, "contract is the zero address"},
		{"permit", func() error {
			_, err := a.Permit(ctx, opts, erc2612.NewPermitRequest(aToken, zero, user, one, deadline, sig))
			return err
		}, "owner is the zero address"},
		{"permit", func() error {
			_, err := a.Permit(ctx, opts, erc2612.NewPermitRequest(aToken, user, zero, one, deadline, sig))
			return err
		}, "spender is the zero address"},
		{"permit", func() error {
			_, err := a.Permit(ctx, paying, erc2612.NewPermitRequest(aToken, user, user, one, deadline, sig))
			return err
		}, "value 1 sent to a nonpayable function"},
	} {
		err := tc.call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, err, "aavev3: "+tc.name+": invalid request: "+tc.want)
	}
}

func TestATokenPreviewsRequireOneBoolWord(t *testing.T) {
	aToken := types.MustNewAddressFromHex("0x96e32dE4B1d1617B8c2AE13a88B9cC287239b13f")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	to := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")

	trueWord, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	falseWord, err := abi.Pack(abi.NewTypes(abi.Bool), false)
	require.NoError(t, err)
	transferData, err := erc20.EncodeTransfer(to, big.NewInt(100))
	require.NoError(t, err)
	approveData, err := erc20.EncodeApprove(to, big.NewInt(50))
	require.NoError(t, err)
	transferFromData, err := erc20.EncodeTransferFrom(user, to, big.NewInt(25))
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		call     func(a *AToken) (bool, error)
	}{
		{"callTransfer", transferData, func(a *AToken) (bool, error) {
			return a.CallTransfer(t.Context(), opts, erc20.NewTransferRequest(aToken, to, big.NewInt(100)))
		}},
		{"callApprove", approveData, func(a *AToken) (bool, error) {
			return a.CallApprove(t.Context(), opts, erc20.NewApproveRequest(aToken, to, big.NewInt(50)))
		}},
		{"callTransferFrom", transferFromData, func(a *AToken) (bool, error) {
			return a.CallTransferFrom(t.Context(), opts, erc20.NewTransferFromRequest(aToken, user, to, big.NewInt(25)))
		}},
	} {
		for _, reply := range []struct {
			result []byte
			want   bool
			err    string
		}{
			{trueWord, true, ""},
			{falseWord, false, ""},
			{nil, false, "reply is 0 bytes, want one 32-byte bool"},
			{append(trueWord, trueWord...), false, "reply is 64 bytes, want one 32-byte bool"},
			{trueWord[:31], false, "reply is 31 bytes, want one 32-byte bool"},
		} {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params, ok := e.Params.([]any)
				require.True(t, ok)
				require.Len(t, params, 2)
				call, ok := params[0].(*rpc.CallArgs)
				require.True(t, ok)
				require.Equal(t, aToken.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(reply.result)
				return nil
			}).Once()

			got, err := tc.call(NewAToken(c))
			if reply.err != "" {
				require.False(t, got, tc.name)
				require.EqualError(t, err, "aavev3: "+tc.name+": "+reply.err)
				continue
			}
			require.NoError(t, err, tc.name)
			require.Equal(t, reply.want, got, tc.name)
		}
	}
}

func TestATokenMapsAaveRevertsAndKeepsCause(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa70))
	require.NoError(t, err)
	aToken := types.MustNewAddressFromHex("0x96e32dE4B1d1617B8c2AE13a88B9cC287239b13f")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	sig, err := types.NewSignatureFromBytes(append(append(bytes.Repeat([]byte{0x11}, 32), bytes.Repeat([]byte{0x22}, 32)...), 27))
	require.NoError(t, err)
	paused := errReservePaused.Selector()
	expired := errInvalidExpiration.Selector()
	allowanceErr := abi.NewError("ERC20InsufficientAllowance", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256))
	allowanceSel := allowanceErr.Selector()
	allowanceArgs, err := abi.Pack(allowanceErr.Inputs(), user, big.NewInt(1), big.NewInt(2))
	require.NoError(t, err)
	insufficient := append(allowanceSel[:], allowanceArgs...)

	for _, tc := range []struct {
		name string
		data []byte
		call func(c *mocks.Client) error
		want error
	}{
		{"callTransfer paused", paused[:], func(c *mocks.Client) error {
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(paused[:]) + `"`)})).Once()
			_, err := NewATokenReader(c).CallTransfer(t.Context(), bind.NewCallOptions().WithFrom(user), erc20.NewTransferRequest(aToken, user, big.NewInt(1)))
			return err
		}, ErrReservePaused},
		{"callTransferFrom paused", paused[:], func(c *mocks.Client) error {
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(paused[:]) + `"`)})).Once()
			_, err := NewATokenReader(c).CallTransferFrom(t.Context(), bind.NewCallOptions().WithFrom(user), erc20.NewTransferFromRequest(aToken, user, user, big.NewInt(1)))
			return err
		}, ErrReservePaused},
		{"transfer paused", paused[:], func(c *mocks.Client) error {
			c.EXPECT().Batch(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_estimateGas: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(paused[:]) + `"`)})).Once()
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithChainID(big.NewInt(84532)).WithNonce(1).WithGasFeeCap(big.NewInt(30_000_000_000)).WithGasTipCap(big.NewInt(1_000_000_000))
			signed, err := NewATokenWriter(c).Transfer(t.Context(), bind.NewTransactOptions(key, tmpl), erc20.NewTransferRequest(aToken, user, big.NewInt(1)))
			require.Nil(t, signed)
			return err
		}, ErrReservePaused},
		{"permit expired", expired[:], func(c *mocks.Client) error {
			c.EXPECT().Batch(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_estimateGas: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(expired[:]) + `"`)})).Once()
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithChainID(big.NewInt(84532)).WithNonce(1).WithGasFeeCap(big.NewInt(30_000_000_000)).WithGasTipCap(big.NewInt(1_000_000_000))
			signed, err := NewATokenWriter(c).Permit(t.Context(), bind.NewTransactOptions(key, tmpl), erc2612.NewPermitRequest(aToken, user, user, big.NewInt(1), big.NewInt(1), sig))
			require.Nil(t, signed)
			return err
		}, ErrInvalidExpiration},
		{"callTransferFrom over allowance", insufficient, func(c *mocks.Client) error {
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(insufficient) + `"`)})).Once()
			_, err := NewATokenReader(c).CallTransferFrom(t.Context(), bind.NewCallOptions().WithFrom(user), erc20.NewTransferFromRequest(aToken, user, user, big.NewInt(2)))
			return err
		}, erc20.ErrInsufficientAllowance},
		{"transferFrom over allowance", insufficient, func(c *mocks.Client) error {
			c.EXPECT().Batch(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_estimateGas: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(insufficient) + `"`)})).Once()
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithChainID(big.NewInt(84532)).WithNonce(1).WithGasFeeCap(big.NewInt(30_000_000_000)).WithGasTipCap(big.NewInt(1_000_000_000))
			signed, err := NewATokenWriter(c).TransferFrom(t.Context(), bind.NewTransactOptions(key, tmpl), erc20.NewTransferFromRequest(aToken, user, user, big.NewInt(2)))
			require.Nil(t, signed)
			return err
		}, erc20.ErrInsufficientAllowance},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call(mocks.NewClient(t))
			require.ErrorIs(t, err, tc.want)
			var rpcErr *rpc.ResponseError
			require.ErrorAs(t, err, &rpcErr)
			require.ErrorContains(t, err, "aavev3: ")
			require.NotContains(t, err.Error(), "unknown revert")
		})
	}
}

func TestATokenWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa70))
	require.NoError(t, err)
	aToken := types.MustNewAddressFromHex("0x96e32dE4B1d1617B8c2AE13a88B9cC287239b13f")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(84532)).
		WithNonce(4).
		WithGasLimit(200_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "insufficient funds for gas * price + value"}).Twice()

	signed, err := NewATokenWriter(c).Transfer(t.Context(), bind.NewTransactOptions(key, tmpl), erc20.NewTransferRequest(aToken, user, big.NewInt(1)))
	require.ErrorContains(t, err, "aavev3: transfer: ")
	require.ErrorContains(t, err, "insufficient funds")
	require.NotNil(t, signed)
	require.Equal(t, uint64(4), signed.AddressNonce())
}
