package v4

import (
	"math/big"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestTakerFunctionSelectors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"withdrawAllowanceFn", withdrawAllowanceFn, "0x8676a3d1"},
		{"borrowAllowanceFn", borrowAllowanceFn, "0xee4c1616"},
		{"approveWithdrawFn", approveWithdrawFn, "0xfff59f09"},
		{"approveBorrowFn", approveBorrowFn, "0x3c4af04f"},
		{"renounceWithdrawAllowanceFn", renounceWithdrawAllowanceFn, "0xeab073e3"},
		{"renounceBorrowAllowanceFn", renounceBorrowAllowanceFn, "0x5a4b72bc"},
		{"withdrawOnBehalfOfFn", withdrawOnBehalfOfFn, "0x0a250c6d"},
		{"borrowOnBehalfOfFn", borrowOnBehalfOfFn, "0x227e1df4"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}
}

func TestTakerCalldata(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	id := big.NewInt(7)
	amount := big.NewInt(1_000_000)
	spokeWord := "00000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c485"
	idWord := "0000000000000000000000000000000000000000000000000000000000000007"
	amountWord := "00000000000000000000000000000000000000000000000000000000000f4240"
	userWord := "000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"

	for _, tc := range []struct {
		name   string
		encode func(*types.Address, *big.Int, *types.Address, *big.Int) ([]byte, error)
		want   string
	}{
		{"approveWithdraw", EncodeApproveWithdraw, "0xfff59f09" + spokeWord + idWord + userWord + amountWord},
		{"approveBorrow", EncodeApproveBorrow, "0x3c4af04f" + spokeWord + idWord + userWord + amountWord},
	} {
		data, err := tc.encode(spoke, id, user, amount)
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(data), tc.name)
		_, err = tc.encode(spoke, id, user, big.NewInt(-1))
		require.ErrorIs(t, err, abi.ErrIntegerOutOfRange, tc.name)
		require.ErrorContains(t, err, "aavev4: encode", tc.name)
	}

	for _, tc := range []struct {
		name   string
		encode func(*types.Address, *big.Int, *big.Int, *types.Address) ([]byte, error)
		want   string
	}{
		{"withdrawOnBehalfOf", EncodeWithdrawOnBehalfOf, "0x0a250c6d" + spokeWord + idWord + amountWord + userWord},
		{"borrowOnBehalfOf", EncodeBorrowOnBehalfOf, "0x227e1df4" + spokeWord + idWord + amountWord + userWord},
	} {
		data, err := tc.encode(spoke, id, amount, user)
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(data), tc.name)
		_, err = tc.encode(spoke, big.NewInt(-1), amount, user)
		require.ErrorIs(t, err, abi.ErrIntegerOutOfRange, tc.name)
	}

	for _, tc := range []struct {
		name   string
		encode func(*types.Address, *big.Int, *types.Address) ([]byte, error)
		want   string
	}{
		{"renounceWithdrawAllowance", EncodeRenounceWithdrawAllowance, "0xeab073e3" + spokeWord + idWord + userWord},
		{"renounceBorrowAllowance", EncodeRenounceBorrowAllowance, "0x5a4b72bc" + spokeWord + idWord + userWord},
	} {
		data, err := tc.encode(spoke, id, user)
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(data), tc.name)
	}

	for _, tc := range []struct {
		name   string
		encode func(*types.Address, *big.Int, *types.Address, *types.Address) ([]byte, error)
		want   string
	}{
		{"withdrawAllowance", EncodeWithdrawAllowance, "0x8676a3d1" + spokeWord + idWord + userWord + userWord},
		{"borrowAllowance", EncodeBorrowAllowance, "0xee4c1616" + spokeWord + idWord + userWord + userWord},
	} {
		data, err := tc.encode(spoke, id, user, user)
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(data), tc.name)
	}
}

func TestTakerDecodeResults(t *testing.T) {
	pair, err := abi.Pack(withdrawOnBehalfOfFn.Outputs(), big.NewInt(974_471), big.NewInt(1_000_000))
	require.NoError(t, err)
	for name, decode := range map[string]func([]byte) (*ActionResult, error){
		"decodeWithdrawOnBehalfOf": DecodeWithdrawOnBehalfOf,
		"decodeBorrowOnBehalfOf":   DecodeBorrowOnBehalfOf,
	} {
		out, err := decode(pair)
		require.NoError(t, err, name)
		require.Equal(t, "974471", out.Shares.String(), name)
		require.Equal(t, "1000000", out.Amount.String(), name)
		_, err = decode(pair[:63])
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}

	word, err := abi.Pack(abi.NewTypes(abi.Uint256), MaxAmount())
	require.NoError(t, err)
	for name, decode := range map[string]func([]byte) (*big.Int, error){
		"decodeWithdrawAllowance": DecodeWithdrawAllowance,
		"decodeBorrowAllowance":   DecodeBorrowAllowance,
	} {
		out, err := decode(word)
		require.NoError(t, err, name)
		require.Zero(t, MaxAmount().Cmp(out), name)
		_, err = decode(word[:31])
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}
}

func TestTakerEventTopics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		event  *abi.Event
		want   string
		topics int
	}{
		{"WithdrawApproval", withdrawApprovalEvent, "0xec8a0b6aaec9ed8c794a89ebd867432a947f42adbf13509dd7b4e851865ba7be", 4},
		{"BorrowApproval", borrowApprovalEvent, "0xdf4d753dd201490c3513cd26e927507cdc3b375efbd01a0078ffa1b1ec5fab0a", 4},
		{"WithdrawOnBehalfOf", withdrawOnBehalfOfEvent, "0x4e79a982b60bc32361a1f1fd9462e76c51c121ef5b4458191e32eafa33cb481e", 4},
		{"BorrowOnBehalfOf", borrowOnBehalfOfEvent, "0xe848b9c976bbfe8a81cae95295517e945534729e2b9aa7b5ca988273b5d91910", 4},
	} {
		topic, ok := tc.event.Topic0()
		require.True(t, ok, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(topic[:]), tc.name)
		require.Equal(t, tc.topics, tc.event.TopicCount(), tc.name)
	}
}

func TestTakerPermitSelectorsAndCalldata(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	spender := types.MustNewAddressFromHex("0x6E3B91A951DA9b515a5E98F0c7D210a697382e7F")
	nonce, err := PackKeyNonce(big.NewInt(5), 3)
	require.NoError(t, err)
	sig, err := encoding.Hex.Decode("0x" + strings.Repeat("ab", 65))
	require.NoError(t, err)

	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"approveWithdrawWithSigFn", approveWithdrawWithSigFn, "0xa6484847"},
		{"approveBorrowWithSigFn", approveBorrowWithSigFn, "0x65c143f2"},
		{"withdrawPermitTypehashFn", withdrawPermitTypehashFn, "0xf10f2d53"},
		{"borrowPermitTypehashFn", borrowPermitTypehashFn, "0x01f8c1c8"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}
	require.Equal(t, "0xf10f2d53", encoding.Hex.EncodePrefixed(EncodeWithdrawPermitTypehash()))
	require.Equal(t, "0x01f8c1c8", encoding.Hex.EncodePrefixed(EncodeBorrowPermitTypehash()))

	tail := "00000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c485" +
		"0000000000000000000000000000000000000000000000000000000000000007" +
		"000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52" +
		"0000000000000000000000006e3b91a951da9b515a5e98f0c7d210a697382e7f" +
		"00000000000000000000000000000000000000000000000000000000000f4240" +
		"0000000000000000000000000000000000000000000000050000000000000003" +
		"000000000000000000000000000000000000000000000000000000006b49d200" +
		"0000000000000000000000000000000000000000000000000000000000000100" +
		"0000000000000000000000000000000000000000000000000000000000000041" +
		strings.Repeat("ab", 65) + strings.Repeat("00", 31)
	data, err := EncodeApproveWithdrawWithSig(NewWithdrawPermit(spoke, big.NewInt(7), user, spender, big.NewInt(1_000_000), nonce, big.NewInt(1_800_000_000)), sig)
	require.NoError(t, err)
	require.Equal(t, "0xa6484847"+tail, encoding.Hex.EncodePrefixed(data))
	data, err = EncodeApproveBorrowWithSig(NewBorrowPermit(spoke, big.NewInt(7), user, spender, big.NewInt(1_000_000), nonce, big.NewInt(1_800_000_000)), sig)
	require.NoError(t, err)
	require.Equal(t, "0x65c143f2"+tail, encoding.Hex.EncodePrefixed(data))

	_, err = EncodeApproveWithdrawWithSig(nil, sig)
	require.EqualError(t, err, "aavev4: encodeApproveWithdrawWithSig: params are nil")
	_, err = EncodeApproveBorrowWithSig(NewBorrowPermit(spoke, big.NewInt(-7), user, spender, big.NewInt(1), nonce, big.NewInt(1)), sig)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev4: encodeApproveBorrowWithSig: ")
}
