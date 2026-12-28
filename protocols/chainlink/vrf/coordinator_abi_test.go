package vrf

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestCoordinatorFunctionSelectors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"createSubscription", createSubscriptionFn, "0xa21a23e4"},
		{"getSubscription", getSubscriptionFn, "0xdc311dd3"},
		{"pendingRequestExists", pendingRequestExistsFn, "0x41af6c87"},
		{"getActiveSubscriptionIds", getActiveSubscriptionIdsFn, "0xaefb212f"},
		{"fundSubscriptionWithNative", fundSubscriptionWithNativeFn, "0x95b55cfc"},
		{"addConsumer", addConsumerFn, "0xbec4c08c"},
		{"removeConsumer", removeConsumerFn, "0xcb631797"},
		{"cancelSubscription", cancelSubscriptionFn, "0x0ae09540"},
		{"requestSubscriptionOwnerTransfer", requestSubscriptionOwnerTransferFn, "0xdac83d29"},
		{"acceptSubscriptionOwnerTransfer", acceptSubscriptionOwnerTransferFn, "0xb2a7cac5"},
		{"requestRandomWords", requestRandomWordsFn, "0x9b1c385e"},
		{"migrate", migrateFn, "0x405b84fa"},
		{"s_config", sConfigFn, "0x088070f5"},
		{"s_provingKeys", sProvingKeysFn, "0xda2f2610"},
		{"s_provingKeyHashes", sProvingKeyHashesFn, "0xd98e620e"},
		{"s_requestCommitments", sRequestCommitmentsFn, "0xee9d2d38"},
		{"LINK", linkFn, "0x1b6b6d23"},
		{"LINK_NATIVE_FEED", linkNativeFeedFn, "0x72e9d565"},
		{"BLOCKHASH_STORE", blockhashStoreFn, "0x689c4517"},
		{"s_fallbackWeiPerUnitLink", sFallbackWeiPerUnitLinkFn, "0x043bd6ae"},
		{"s_currentSubNonce", sCurrentSubNonceFn, "0x9d40a6fd"},
		{"s_totalBalance", sTotalBalanceFn, "0x86fe91c7"},
		{"s_totalNativeBalance", sTotalNativeBalanceFn, "0x18e3dd27"},
		{"owner", ownerFn, "0x8da5cb5b"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}
}

func TestCoordinatorEventTopics(t *testing.T) {
	for _, tc := range []struct {
		name string
		ev   *abi.Event
		want string
	}{
		{"SubscriptionCreated", subscriptionCreatedEvent, "0x1d3015d7ba850fa198dc7b1a3f5d42779313a681035f77c8c03764c61005518d"},
		{"SubscriptionFunded", subscriptionFundedEvent, "0x1ced9348ff549fceab2ac57cd3a9de38edaaab274b725ee82c23e8fc8c4eec7a"},
		{"SubscriptionFundedWithNative", subscriptionFundedWithNativeEvent, "0x7603b205d03651ee812f803fccde89f1012e545a9c99f0abfea9cedd0fd8e902"},
		{"SubscriptionConsumerAdded", subscriptionConsumerAddedEvent, "0x1e980d04aa7648e205713e5e8ea3808672ac163d10936d36f91b2c88ac1575e1"},
		{"SubscriptionConsumerRemoved", subscriptionConsumerRemovedEvent, "0x32158c6058347c1601b2d12bc696ac6901d8a9a9aa3ba10c27ab0a983e8425a7"},
		{"SubscriptionCanceled", subscriptionCanceledEvent, "0x8c74ce8b8cf87f5eb001275c8be27eb34ea2b62bfab6814fcc62192bb63e81c4"},
		{"SubscriptionOwnerTransferRequested", subscriptionOwnerTransferRequestedEvent, "0x21a4dad170a6bf476c31bbcf4a16628295b0e450672eec25d7c93308e05344a1"},
		{"SubscriptionOwnerTransferred", subscriptionOwnerTransferredEvent, "0xd4114ab6e9af9f597c52041f32d62dc57c5c4e4c0d4427006069635e216c9386"},
		{"RandomWordsRequested", randomWordsRequestedEvent, "0xeb0e3652e0f44f417695e6e90f2f42c99b65cd7169074c5a654b16b9748c3a4e"},
		{"RandomWordsFulfilled", randomWordsFulfilledEvent, "0xaeb4b4786571e184246d39587f659abf0e26f41f6a3358692250382c0cdb47b7"},
		{"MigrationCompleted", migrationCompletedEvent, "0xd63ca8cb945956747ee69bfdc3ea754c24a4caf7418db70e46052f7850be4187"},
		{"FallbackWeiPerUnitLinkUsed", fallbackWeiPerUnitLinkUsedEvent, "0x6ca648a381f22ead7e37773d934e64885dcf861fbfbb26c40354cbf0c4662d1a"},
		{"WrapperFulfillmentFailed", wrapperFulfillmentFailedEvent, "0xc551b83c151f2d1c7eeb938ac59008e0409f1c1dc1e2f112449d4d79b4589022"},
	} {
		topic, ok := tc.ev.Topic0()
		require.True(t, ok, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(topic[:]), tc.name)
	}
}

func TestCoordinatorCalldata(t *testing.T) {
	key := types.MustNewHashFromHex("0x9e1344a1247c8a1785d0a4681a27152bffdb43666ae5bf7d14d24a5efd44bf71")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	sub := big.NewInt(7)
	word := "0000000000000000000000000000000000000000000000000000000000000007"
	addr := "000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"

	data, err := EncodeRequestRandomWords(key, sub, 3, 200_000, 2, EncodeExtraArgsV1(true))
	require.NoError(t, err)
	require.Equal(t, "0x9b1c385e00000000000000000000000000000000000000000000000000000000000000209e1344a1247c8a1785d0a4681a27152bffdb43666ae5bf7d14d24a5efd44bf71000000000000000000000000000000000000000000000000000000000000000700000000000000000000000000000000000000000000000000000000000000030000000000000000000000000000000000000000000000000000000000030d40000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000c0000000000000000000000000000000000000000000000000000000000000002492fd1338000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))
	_, err = EncodeRequestRandomWords(nil, sub, 3, 200_000, 2, nil)
	require.EqualError(t, err, "vrf: encodeRequestRandomWords: keyHash is nil")
	_, err = EncodeRequestRandomWords(key, big.NewInt(-1), 3, 200_000, 2, nil)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)

	data, err = EncodeGetProvingKey(key)
	require.NoError(t, err)
	require.Equal(t, "0xda2f26109e1344a1247c8a1785d0a4681a27152bffdb43666ae5bf7d14d24a5efd44bf71", encoding.Hex.EncodePrefixed(data))
	_, err = EncodeGetProvingKey(nil)
	require.EqualError(t, err, "vrf: encodeGetProvingKey: keyHash is nil")

	data, err = EncodeGetActiveSubscriptionIDs(big.NewInt(1), big.NewInt(10))
	require.NoError(t, err)
	require.Equal(t, "0xaefb212f0000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000000a", encoding.Hex.EncodePrefixed(data))

	for _, tc := range []struct {
		name   string
		encode func(*big.Int, *types.Address) ([]byte, error)
		want   string
	}{
		{"addConsumer", EncodeAddConsumer, "0xbec4c08c" + word + addr},
		{"removeConsumer", EncodeRemoveConsumer, "0xcb631797" + word + addr},
		{"cancelSubscription", EncodeCancelSubscription, "0x0ae09540" + word + addr},
		{"requestSubscriptionOwnerTransfer", EncodeRequestSubscriptionOwnerTransfer, "0xdac83d29" + word + addr},
		{"migrate", EncodeMigrate, "0x405b84fa" + word + addr},
	} {
		data, err := tc.encode(sub, user)
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(data), tc.name)
		_, err = tc.encode(new(big.Int).Lsh(big.NewInt(1), 256), user)
		require.ErrorIs(t, err, abi.ErrIntegerOutOfRange, tc.name)
		require.ErrorContains(t, err, "vrf: encode", tc.name)
	}

	for _, tc := range []struct {
		name   string
		encode func(*big.Int) ([]byte, error)
		want   string
	}{
		{"getSubscription", EncodeGetSubscription, "0xdc311dd3" + word},
		{"pendingRequestExists", EncodePendingRequestExists, "0x41af6c87" + word},
		{"fundSubscriptionWithNative", EncodeFundSubscriptionWithNative, "0x95b55cfc" + word},
		{"acceptSubscriptionOwnerTransfer", EncodeAcceptSubscriptionOwnerTransfer, "0xb2a7cac5" + word},
		{"s_provingKeyHashes", EncodeGetProvingKeyHash, "0xd98e620e" + word},
		{"s_requestCommitments", EncodeGetRequestCommitment, "0xee9d2d38" + word},
		{"subscriptionFunding", EncodeSubscriptionFunding, "0x" + word},
	} {
		data, err := tc.encode(sub)
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(data), tc.name)
		_, err = tc.encode(big.NewInt(-1))
		require.ErrorIs(t, err, abi.ErrIntegerOutOfRange, tc.name)
	}

	for _, tc := range []struct {
		name string
		data []byte
		want string
	}{
		{"createSubscription", EncodeCreateSubscription(), "0xa21a23e4"},
		{"s_config", EncodeGetConfig(), "0x088070f5"},
		{"LINK", EncodeGetLink(), "0x1b6b6d23"},
		{"LINK_NATIVE_FEED", EncodeGetLinkNativeFeed(), "0x72e9d565"},
		{"BLOCKHASH_STORE", EncodeGetBlockhashStore(), "0x689c4517"},
		{"owner", EncodeGetOwner(), "0x8da5cb5b"},
		{"s_fallbackWeiPerUnitLink", EncodeGetFallbackWeiPerUnitLink(), "0x043bd6ae"},
		{"s_currentSubNonce", EncodeGetCurrentSubNonce(), "0x9d40a6fd"},
		{"s_totalBalance", EncodeGetTotalBalance(), "0x86fe91c7"},
		{"s_totalNativeBalance", EncodeGetTotalNativeBalance(), "0x18e3dd27"},
	} {
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.data), tc.name)
	}
}

func TestExtraArgsV1(t *testing.T) {
	require.Equal(t, "0x92fd1338", encoding.Hex.EncodePrefixed(extraArgsV1Tag[:]))
	require.Equal(t, "0x92fd13380000000000000000000000000000000000000000000000000000000000000001", encoding.Hex.EncodePrefixed(EncodeExtraArgsV1(true)))
	require.Equal(t, "0x92fd13380000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(EncodeExtraArgsV1(false)))

	native, err := DecodeExtraArgsV1(EncodeExtraArgsV1(true))
	require.NoError(t, err)
	require.True(t, native)
	native, err = DecodeExtraArgsV1(EncodeExtraArgsV1(false))
	require.NoError(t, err)
	require.False(t, native)
	native, err = DecodeExtraArgsV1(nil)
	require.NoError(t, err)
	require.False(t, native)

	_, err = DecodeExtraArgsV1([]byte{0x92, 0xfd})
	require.ErrorIs(t, err, ErrInvalidExtraArgsTag)
	_, err = DecodeExtraArgsV1(append([]byte{0x01, 0x02, 0x03, 0x04}, make([]byte, 32)...))
	require.ErrorIs(t, err, ErrInvalidExtraArgsTag)
	require.EqualError(t, err, "vrf: decodeExtraArgsV1: invalid extra args tag")
	dirty := EncodeExtraArgsV1(true)
	dirty[35] = 2
	_, err = DecodeExtraArgsV1(dirty)
	require.ErrorIs(t, err, abi.ErrDirtyPadding)
	_, err = DecodeExtraArgsV1(extraArgsV1Tag[:])
	require.ErrorContains(t, err, "vrf: decodeExtraArgsV1: ")
}

func TestCoordinatorDecodeResults(t *testing.T) {
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	one := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000001")

	raw, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000138800000000000000000000000000000000000000000000000000000000000017700000000000000000000000000000000000000000000000000000000000000003000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d5200000000000000000000000000000000000000000000000000000000000000a00000000000000000000000000000000000000000000000000000000000000002000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	sub, err := DecodeGetSubscription(raw)
	require.NoError(t, err)
	require.Equal(t, "5000", sub.Balance.String())
	require.Equal(t, "6000", sub.NativeBalance.String())
	require.Equal(t, uint64(3), sub.ReqCount)
	require.True(t, sub.Owner.Equal(user))
	require.Len(t, sub.Consumers, 2)
	require.True(t, sub.Consumers[0].Equal(user))
	require.True(t, sub.Consumers[1].Equal(one))
	_, err = DecodeGetSubscription(raw[:200])
	require.ErrorContains(t, err, "vrf: decodeGetSubscription: ")
	wide := append([]byte{}, raw...)
	wide[19] = 1
	_, err = DecodeGetSubscription(wide)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)

	cfg, err := abi.Pack(sConfigFn.Outputs(), uint16(0), uint32(2_500_000), false, uint32(172_800), uint32(42_500), uint32(7), uint32(3), uint8(60), uint8(50))
	require.NoError(t, err)
	c, err := DecodeGetConfig(cfg)
	require.NoError(t, err)
	require.Equal(t, CoordinatorConfig{MaxGasLimit: 2_500_000, StalenessSeconds: 172_800, GasAfterPaymentCalculation: 42_500, FulfillmentFlatFeeNativePPM: 7, FulfillmentFlatFeeLinkDiscountPPM: 3, NativePremiumPercentage: 60, LinkPremiumPercentage: 50}, *c)
	_, err = DecodeGetConfig(cfg[:256])
	require.ErrorContains(t, err, "vrf: decodeGetConfig: ")

	pk, err := abi.Pack(sProvingKeysFn.Outputs(), true, uint64(30_000_000_000))
	require.NoError(t, err)
	key, err := DecodeGetProvingKey(pk)
	require.NoError(t, err)
	require.Equal(t, ProvingKey{Exists: true, MaxGas: 30_000_000_000}, *key)
	_, err = DecodeGetProvingKey(pk[:32])
	require.ErrorContains(t, err, "vrf: decodeGetProvingKey: ")

	ids, err := abi.Pack(getActiveSubscriptionIdsFn.Outputs(), []any{big.NewInt(9), big.NewInt(11)})
	require.NoError(t, err)
	got, err := DecodeGetActiveSubscriptionIDs(ids)
	require.NoError(t, err)
	require.Equal(t, "[9 11]", fmt.Sprint(got))
	empty, err := abi.Pack(getActiveSubscriptionIdsFn.Outputs(), []any{})
	require.NoError(t, err)
	got, err = DecodeGetActiveSubscriptionIDs(empty)
	require.NoError(t, err)
	require.Empty(t, got)

	h := make([]byte, 32)
	h[0] = 0xab
	hash, err := DecodeGetProvingKeyHash(h)
	require.NoError(t, err)
	require.Equal(t, h, hash.Bytes())
	hash, err = DecodeGetRequestCommitment(make([]byte, 32))
	require.NoError(t, err)
	require.True(t, hash.IsZero())

	word := make([]byte, 32)
	word[31] = 7
	for name, decode := range map[string]func([]byte) (*big.Int, error){
		"decodeCreateSubscription":        DecodeCreateSubscription,
		"decodeRequestRandomWords":        DecodeRequestRandomWords,
		"decodeGetFallbackWeiPerUnitLink": DecodeGetFallbackWeiPerUnitLink,
		"decodeGetTotalBalance":           DecodeGetTotalBalance,
		"decodeUint256":                   DecodeUint256,
	} {
		out, err := decode(word)
		require.NoError(t, err, name)
		require.Equal(t, "7", out.String(), name)
		_, err = decode(word[:31])
		require.ErrorContains(t, err, "vrf: "+name+": ", name)
	}
	negative := make([]byte, 32)
	for i := range negative {
		negative[i] = 0xff
	}
	fallback, err := DecodeGetFallbackWeiPerUnitLink(negative)
	require.NoError(t, err)
	require.Equal(t, "-1", fallback.String())

	nonce, err := DecodeGetCurrentSubNonce(word)
	require.NoError(t, err)
	require.Equal(t, uint64(7), nonce)
	exists, err := DecodePendingRequestExists(append(make([]byte, 31), 1))
	require.NoError(t, err)
	require.True(t, exists)
	_, err = DecodePendingRequestExists(word)
	require.ErrorContains(t, err, "vrf: decodePendingRequestExists: ")
	addr, err := DecodeAddress(append(make([]byte, 12), user.Bytes()...))
	require.NoError(t, err)
	require.True(t, addr.Equal(user))
	_, err = DecodeAddress(negative)
	require.ErrorIs(t, err, abi.ErrDirtyPadding)
}

func TestCoordinatorErrorSelectors(t *testing.T) {
	for _, tc := range []struct {
		abiErr   *abi.Error
		want     string
		sentinel error
	}{
		{errTooManyConsumers, "0x05a48e0f", ErrTooManyConsumers},
		{errInsufficientBalance, "0xf4d678b8", ErrInsufficientBalance},
		{errInvalidConsumer, "0x79bfd401", ErrInvalidConsumer},
		{errInvalidSubscription, "0x1f6a65b6", ErrInvalidSubscription},
		{errOnlyCallableFromLink, "0x44b0e3c3", ErrOnlyCallableFromLink},
		{errInvalidCalldata, "0x8129bbcd", ErrInvalidCalldata},
		{errMustBeSubOwner, "0xd8a3fb52", ErrMustBeSubOwner},
		{errPendingRequestExists, "0xb42f66e8", ErrPendingRequestExists},
		{errMustBeRequestedOwner, "0xd084e975", ErrMustBeRequestedOwner},
		{errLinkAlreadySet, "0x2d118a6e", ErrLinkAlreadySet},
		{errFailedToSendNative, "0x950b2479", ErrFailedToSendNative},
		{errFailedToTransferLink, "0x7c07fc4c", ErrFailedToTransferLink},
		{errIndexOutOfRange, "0x1390f2a1", ErrIndexOutOfRange},
		{errLinkNotSet, "0xc1f0c0a1", ErrLinkNotSet},
		{errReentrant, "0xed3ba6a6", ErrReentrant},
		{errInvalidRequestConfirmations, "0xa7386976", ErrInvalidRequestConfirmations},
		{errGasLimitTooBig, "0xf5d7e01e", ErrGasLimitTooBig},
		{errNumWordsTooBig, "0x47386bec", ErrNumWordsTooBig},
		{errMsgDataTooBig, "0x0f28961b", ErrMsgDataTooBig},
		{errProvingKeyAlreadyRegistered, "0x4a0b8fa7", ErrProvingKeyAlreadyRegistered},
		{errNoSuchProvingKey, "0x77f5b84c", ErrNoSuchProvingKey},
		{errInvalidLinkWeiPrice, "0x43d4cf66", ErrInvalidLinkWeiPrice},
		{errLinkDiscountTooHigh, "0x2780dcb2", ErrLinkDiscountTooHigh},
		{errInvalidPremiumPercentage, "0x3acc511a", ErrInvalidPremiumPercentage},
		{errNoCorrespondingRequest, "0x3688124a", ErrNoCorrespondingRequest},
		{errIncorrectCommitment, "0xd529142c", ErrIncorrectCommitment},
		{errBlockhashNotInStore, "0x175dadad", ErrBlockhashNotInStore},
		{errPaymentTooLarge, "0xe80fa381", ErrPaymentTooLarge},
		{errInvalidExtraArgsTag, "0x5247fdce", ErrInvalidExtraArgsTag},
		{errGasPriceExceeded, "0x86bca65a", ErrGasPriceExceeded},
		{errCoordinatorNotRegistered, "0x5428d449", ErrCoordinatorNotRegistered},
		{errCoordinatorAlreadyRegistered, "0xac8a27ef", ErrCoordinatorAlreadyRegistered},
		{errInvalidL1FeeCalculationMode, "0x1c300f00", ErrInvalidL1FeeCalculationMode},
		{errInvalidL1FeeCoefficient, "0x1a8a06a0", ErrInvalidL1FeeCoefficient},
		{errOnlyCoordinatorCanFulfill, "0x1cf993f4", ErrOnlyCoordinatorCanFulfill},
		{errOnlyOwnerOrCoordinator, "0x061db9c1", ErrOnlyOwnerOrCoordinator},
		{errZeroAddress, "0xd92e233d", ErrZeroAddress},
		{errIncorrectExtraArgsLength, "0x51200dce", ErrIncorrectExtraArgsLength},
		{errNativePaymentInOnTokenTransfer, "0x6048aa68", ErrNativePaymentInOnTokenTransfer},
		{errLinkPaymentInRequestRandomWordsInNative, "0x6b81746e", ErrLinkPaymentInRequestRandomWordsInNative},
		{errSubscriptionIDMissing, "0xa81c0bef", ErrSubscriptionIDMissing},
		{errOnlyVRFWrapperCanFulfill, "0x8ba9316e", ErrOnlyVRFWrapperCanFulfill},
	} {
		sel := tc.abiErr.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.sentinel.Error())
		require.ErrorIs(t, DecodeError(append(sel[:], make([]byte, 64)...)), tc.sentinel)
	}
	require.Len(t, revertErrors, 42)
}

func TestDecodeErrorReasonsAndUnknown(t *testing.T) {
	errorSel := abi.NewError("Error", abi.NewTypes(abi.String)).Selector()
	for reason, sentinel := range map[string]error{
		"fee too low":               ErrFeeTooLow,
		"numWords too high":         ErrNumWordsTooHigh,
		"only callable from LINK":   ErrOnlyCallableFromLink,
		"wrapper is not configured": ErrWrapperNotConfigured,
		"wrapper is disabled":       ErrWrapperDisabled,
		"Only callable by owner":    ErrOnlyCallableByOwner,
	} {
		packed, err := abi.Pack(abi.NewTypes(abi.String), reason)
		require.NoError(t, err)
		require.ErrorIs(t, DecodeError(append(errorSel[:], packed...)), sentinel, reason)
	}

	packed, err := abi.Pack(abi.NewTypes(abi.String), "request not found")
	require.NoError(t, err)
	err = DecodeError(append(errorSel[:], packed...))
	require.ErrorIs(t, err, ErrUnknown)
	require.EqualError(t, err, "unknown vrf error: request not found")

	err = DecodeError([]byte{0x01, 0x02})
	require.ErrorIs(t, err, ErrUnknown)
	require.EqualError(t, err, "unknown vrf error: 0x0102")
	err = DecodeError([]byte{0xde, 0xad, 0xbe, 0xef, 0x01})
	require.ErrorIs(t, err, ErrUnknown)
	require.EqualError(t, err, "unknown vrf error: 0xdeadbeef01")
}

func TestMapRevertError(t *testing.T) {
	require.NoError(t, MapRevertError(nil))
	require.NoError(t, MapRevertError((*rpc.ResponseError)(nil)))

	plain := errors.New("dial tcp: refused")
	require.Same(t, plain, MapRevertError(plain))

	noData := &rpc.ResponseError{Code: -32000, Message: "nonce too low"}
	require.Equal(t, noData, MapRevertError(noData))

	pending := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xb42f66e8"`)}
	err := MapRevertError(fmt.Errorf("rpc: eth_call: %w", pending))
	require.ErrorIs(t, err, ErrPendingRequestExists)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)
	require.Same(t, pending, rpcErr)
}

func TestConstantsReturnCopies(t *testing.T) {
	extraArgsV1TagCopy := ExtraArgsV1Tag()
	extraArgsV1TagCopy[0] ^= 0xff
	require.NotEqual(t, extraArgsV1TagCopy, ExtraArgsV1Tag())
}
