package vrf

import (
	"bytes"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

// Limits the coordinator enforces on every request.
const (
	MaxConsumers            = 100
	MaxNumWords             = 500
	MaxRequestConfirmations = 200
)

// randomWordsRequestTuple is VRFV2PlusClient.RandomWordsRequest.
var randomWordsRequestTuple = abi.Tuple(abi.Bytes32, abi.Uint256, abi.Uint16, abi.Uint32, abi.Uint32, abi.Bytes)

// Function signatures from IVRFCoordinatorV2Plus and the public state of VRFCoordinatorV2_5.
var (
	createSubscriptionFn               = abi.NewFunction("createSubscription", nil, abi.NewTypes(abi.Uint256))
	getSubscriptionFn                  = abi.NewFunction("getSubscription", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint96, abi.Uint96, abi.Uint64, abi.Address, abi.Slice(abi.Address)))
	pendingRequestExistsFn             = abi.NewFunction("pendingRequestExists", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Bool))
	getActiveSubscriptionIdsFn         = abi.NewFunction("getActiveSubscriptionIds", abi.NewTypes(abi.Uint256, abi.Uint256), abi.NewTypes(abi.Slice(abi.Uint256)))
	fundSubscriptionWithNativeFn       = abi.NewFunction("fundSubscriptionWithNative", abi.NewTypes(abi.Uint256), nil)
	addConsumerFn                      = abi.NewFunction("addConsumer", abi.NewTypes(abi.Uint256, abi.Address), nil)
	removeConsumerFn                   = abi.NewFunction("removeConsumer", abi.NewTypes(abi.Uint256, abi.Address), nil)
	cancelSubscriptionFn               = abi.NewFunction("cancelSubscription", abi.NewTypes(abi.Uint256, abi.Address), nil)
	requestSubscriptionOwnerTransferFn = abi.NewFunction("requestSubscriptionOwnerTransfer", abi.NewTypes(abi.Uint256, abi.Address), nil)
	acceptSubscriptionOwnerTransferFn  = abi.NewFunction("acceptSubscriptionOwnerTransfer", abi.NewTypes(abi.Uint256), nil)
	requestRandomWordsFn               = abi.NewFunction("requestRandomWords", abi.NewTypes(randomWordsRequestTuple), abi.NewTypes(abi.Uint256))
	migrateFn                          = abi.NewFunction("migrate", abi.NewTypes(abi.Uint256, abi.Address), nil)
	sConfigFn                          = abi.NewFunction("s_config", nil, abi.NewTypes(abi.Uint16, abi.Uint32, abi.Bool, abi.Uint32, abi.Uint32, abi.Uint32, abi.Uint32, abi.Uint8, abi.Uint8))
	sProvingKeysFn                     = abi.NewFunction("s_provingKeys", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.Bool, abi.Uint64))
	sProvingKeyHashesFn                = abi.NewFunction("s_provingKeyHashes", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Bytes32))
	sRequestCommitmentsFn              = abi.NewFunction("s_requestCommitments", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Bytes32))
	linkFn                             = abi.NewFunction("LINK", nil, abi.NewTypes(abi.Address))
	linkNativeFeedFn                   = abi.NewFunction("LINK_NATIVE_FEED", nil, abi.NewTypes(abi.Address))
	blockhashStoreFn                   = abi.NewFunction("BLOCKHASH_STORE", nil, abi.NewTypes(abi.Address))
	sFallbackWeiPerUnitLinkFn          = abi.NewFunction("s_fallbackWeiPerUnitLink", nil, abi.NewTypes(abi.Int256))
	sCurrentSubNonceFn                 = abi.NewFunction("s_currentSubNonce", nil, abi.NewTypes(abi.Uint64))
	sTotalBalanceFn                    = abi.NewFunction("s_totalBalance", nil, abi.NewTypes(abi.Uint96))
	sTotalNativeBalanceFn              = abi.NewFunction("s_totalNativeBalance", nil, abi.NewTypes(abi.Uint96))
	ownerFn                            = abi.NewFunction("owner", nil, abi.NewTypes(abi.Address))
)

// Events from SubscriptionAPI and VRFCoordinatorV2_5 that subscription owners and consumers see.
var (
	subscriptionCreatedEvent = abi.NewEvent("SubscriptionCreated", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address},
	}, false)
	subscriptionFundedEvent = abi.NewEvent("SubscriptionFunded", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	subscriptionFundedWithNativeEvent = abi.NewEvent("SubscriptionFundedWithNative", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	subscriptionConsumerAddedEvent = abi.NewEvent("SubscriptionConsumerAdded", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address},
	}, false)
	subscriptionConsumerRemovedEvent = abi.NewEvent("SubscriptionConsumerRemoved", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address},
	}, false)
	subscriptionCanceledEvent = abi.NewEvent("SubscriptionCanceled", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	subscriptionOwnerTransferRequestedEvent = abi.NewEvent("SubscriptionOwnerTransferRequested", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address},
		{Type: abi.Address},
	}, false)
	subscriptionOwnerTransferredEvent = abi.NewEvent("SubscriptionOwnerTransferred", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address},
		{Type: abi.Address},
	}, false)
	randomWordsRequestedEvent = abi.NewEvent("RandomWordsRequested", []abi.EventParam{
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Uint16},
		{Type: abi.Uint32},
		{Type: abi.Uint32},
		{Type: abi.Bytes},
		{Type: abi.Address, Indexed: true},
	}, false)
	randomWordsFulfilledEvent = abi.NewEvent("RandomWordsFulfilled", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Uint96},
		{Type: abi.Bool},
		{Type: abi.Bool},
		{Type: abi.Bool},
	}, false)
	migrationCompletedEvent = abi.NewEvent("MigrationCompleted", []abi.EventParam{
		{Type: abi.Address},
		{Type: abi.Uint256},
	}, false)
	fallbackWeiPerUnitLinkUsedEvent = abi.NewEvent("FallbackWeiPerUnitLinkUsed", []abi.EventParam{
		{Type: abi.Uint256},
		{Type: abi.Int256},
	}, false)
)

var extraArgsV1Tag = abi.Selector(core.Keccak256([]byte("VRF ExtraArgsV1")).Bytes()[:4])

// ExtraArgsV1Tag returns bytes4(keccak256("VRF ExtraArgsV1")), the prefix of an encoded VRFV2PlusClient.ExtraArgsV1.
func ExtraArgsV1Tag() abi.Selector {
	return extraArgsV1Tag
}

// Custom errors from SubscriptionAPI, VRFCoordinatorV2_5, OptimismL1Fees and VRFConsumerBaseV2Plus.
var (
	errTooManyConsumers                        = abi.NewError("TooManyConsumers", abi.NewTypes())
	errInsufficientBalance                     = abi.NewError("InsufficientBalance", abi.NewTypes())
	errInvalidConsumer                         = abi.NewError("InvalidConsumer", abi.NewTypes(abi.Uint256, abi.Address))
	errInvalidSubscription                     = abi.NewError("InvalidSubscription", abi.NewTypes())
	errOnlyCallableFromLink                    = abi.NewError("OnlyCallableFromLink", abi.NewTypes())
	errInvalidCalldata                         = abi.NewError("InvalidCalldata", abi.NewTypes())
	errMustBeSubOwner                          = abi.NewError("MustBeSubOwner", abi.NewTypes(abi.Address))
	errPendingRequestExists                    = abi.NewError("PendingRequestExists", abi.NewTypes())
	errMustBeRequestedOwner                    = abi.NewError("MustBeRequestedOwner", abi.NewTypes(abi.Address))
	errLinkAlreadySet                          = abi.NewError("LinkAlreadySet", abi.NewTypes())
	errFailedToSendNative                      = abi.NewError("FailedToSendNative", abi.NewTypes())
	errFailedToTransferLink                    = abi.NewError("FailedToTransferLink", abi.NewTypes())
	errIndexOutOfRange                         = abi.NewError("IndexOutOfRange", abi.NewTypes())
	errLinkNotSet                              = abi.NewError("LinkNotSet", abi.NewTypes())
	errReentrant                               = abi.NewError("Reentrant", abi.NewTypes())
	errInvalidRequestConfirmations             = abi.NewError("InvalidRequestConfirmations", abi.NewTypes(abi.Uint16, abi.Uint16, abi.Uint16))
	errGasLimitTooBig                          = abi.NewError("GasLimitTooBig", abi.NewTypes(abi.Uint32, abi.Uint32))
	errNumWordsTooBig                          = abi.NewError("NumWordsTooBig", abi.NewTypes(abi.Uint32, abi.Uint32))
	errMsgDataTooBig                           = abi.NewError("MsgDataTooBig", abi.NewTypes(abi.Uint256, abi.Uint32))
	errProvingKeyAlreadyRegistered             = abi.NewError("ProvingKeyAlreadyRegistered", abi.NewTypes(abi.Bytes32))
	errNoSuchProvingKey                        = abi.NewError("NoSuchProvingKey", abi.NewTypes(abi.Bytes32))
	errInvalidLinkWeiPrice                     = abi.NewError("InvalidLinkWeiPrice", abi.NewTypes(abi.Int256))
	errLinkDiscountTooHigh                     = abi.NewError("LinkDiscountTooHigh", abi.NewTypes(abi.Uint32, abi.Uint32))
	errInvalidPremiumPercentage                = abi.NewError("InvalidPremiumPercentage", abi.NewTypes(abi.Uint8, abi.Uint8))
	errNoCorrespondingRequest                  = abi.NewError("NoCorrespondingRequest", abi.NewTypes())
	errIncorrectCommitment                     = abi.NewError("IncorrectCommitment", abi.NewTypes())
	errBlockhashNotInStore                     = abi.NewError("BlockhashNotInStore", abi.NewTypes(abi.Uint256))
	errPaymentTooLarge                         = abi.NewError("PaymentTooLarge", abi.NewTypes())
	errInvalidExtraArgsTag                     = abi.NewError("InvalidExtraArgsTag", abi.NewTypes())
	errGasPriceExceeded                        = abi.NewError("GasPriceExceeded", abi.NewTypes(abi.Uint256, abi.Uint256))
	errCoordinatorNotRegistered                = abi.NewError("CoordinatorNotRegistered", abi.NewTypes(abi.Address))
	errCoordinatorAlreadyRegistered            = abi.NewError("CoordinatorAlreadyRegistered", abi.NewTypes(abi.Address))
	errInvalidL1FeeCalculationMode             = abi.NewError("InvalidL1FeeCalculationMode", abi.NewTypes(abi.Uint8))
	errInvalidL1FeeCoefficient                 = abi.NewError("InvalidL1FeeCoefficient", abi.NewTypes(abi.Uint8))
	errOnlyCoordinatorCanFulfill               = abi.NewError("OnlyCoordinatorCanFulfill", abi.NewTypes(abi.Address, abi.Address))
	errOnlyOwnerOrCoordinator                  = abi.NewError("OnlyOwnerOrCoordinator", abi.NewTypes(abi.Address, abi.Address, abi.Address))
	errZeroAddress                             = abi.NewError("ZeroAddress", abi.NewTypes())
	errIncorrectExtraArgsLength                = abi.NewError("IncorrectExtraArgsLength", abi.NewTypes(abi.Uint16, abi.Uint16))
	errNativePaymentInOnTokenTransfer          = abi.NewError("NativePaymentInOnTokenTransfer", abi.NewTypes())
	errLinkPaymentInRequestRandomWordsInNative = abi.NewError("LINKPaymentInRequestRandomWordsInNative", abi.NewTypes())
	errSubscriptionIDMissing                   = abi.NewError("SubscriptionIdMissing", abi.NewTypes())
	errOnlyVRFWrapperCanFulfill                = abi.NewError("OnlyVRFWrapperCanFulfill", abi.NewTypes(abi.Address, abi.Address))
)

// Sentinels for the coordinator, wrapper and consumer base errors, including the wrapper and owner revert strings.
var (
	ErrUnknown                                 = errors.New("unknown vrf error")
	ErrTooManyConsumers                        = errors.New("too many consumers")
	ErrInsufficientBalance                     = errors.New("insufficient balance")
	ErrInvalidConsumer                         = errors.New("invalid consumer")
	ErrInvalidSubscription                     = errors.New("invalid subscription")
	ErrOnlyCallableFromLink                    = errors.New("only callable from link")
	ErrInvalidCalldata                         = errors.New("invalid calldata")
	ErrMustBeSubOwner                          = errors.New("must be subscription owner")
	ErrPendingRequestExists                    = errors.New("pending request exists")
	ErrMustBeRequestedOwner                    = errors.New("must be requested owner")
	ErrLinkAlreadySet                          = errors.New("link already set")
	ErrFailedToSendNative                      = errors.New("failed to send native")
	ErrFailedToTransferLink                    = errors.New("failed to transfer link")
	ErrIndexOutOfRange                         = errors.New("index out of range")
	ErrLinkNotSet                              = errors.New("link not set")
	ErrReentrant                               = errors.New("reentrant")
	ErrInvalidRequestConfirmations             = errors.New("invalid request confirmations")
	ErrGasLimitTooBig                          = errors.New("gas limit too big")
	ErrNumWordsTooBig                          = errors.New("num words too big")
	ErrMsgDataTooBig                           = errors.New("msg data too big")
	ErrProvingKeyAlreadyRegistered             = errors.New("proving key already registered")
	ErrNoSuchProvingKey                        = errors.New("no such proving key")
	ErrInvalidLinkWeiPrice                     = errors.New("invalid link wei price")
	ErrLinkDiscountTooHigh                     = errors.New("link discount too high")
	ErrInvalidPremiumPercentage                = errors.New("invalid premium percentage")
	ErrNoCorrespondingRequest                  = errors.New("no corresponding request")
	ErrIncorrectCommitment                     = errors.New("incorrect commitment")
	ErrBlockhashNotInStore                     = errors.New("blockhash not in store")
	ErrPaymentTooLarge                         = errors.New("payment too large")
	ErrInvalidExtraArgsTag                     = errors.New("invalid extra args tag")
	ErrGasPriceExceeded                        = errors.New("gas price exceeded")
	ErrCoordinatorNotRegistered                = errors.New("coordinator not registered")
	ErrCoordinatorAlreadyRegistered            = errors.New("coordinator already registered")
	ErrInvalidL1FeeCalculationMode             = errors.New("invalid l1 fee calculation mode")
	ErrInvalidL1FeeCoefficient                 = errors.New("invalid l1 fee coefficient")
	ErrOnlyCoordinatorCanFulfill               = errors.New("only coordinator can fulfill")
	ErrOnlyOwnerOrCoordinator                  = errors.New("only owner or coordinator")
	ErrZeroAddress                             = errors.New("zero address")
	ErrIncorrectExtraArgsLength                = errors.New("incorrect extra args length")
	ErrNativePaymentInOnTokenTransfer          = errors.New("native payment in onTokenTransfer")
	ErrLinkPaymentInRequestRandomWordsInNative = errors.New("link payment in requestRandomWordsInNative")
	ErrSubscriptionIDMissing                   = errors.New("subscription id missing")
	ErrOnlyVRFWrapperCanFulfill                = errors.New("only vrf wrapper can fulfill")
	ErrFeeTooLow                               = errors.New("fee too low")
	ErrNumWordsTooHigh                         = errors.New("num words too high")
	ErrWrapperNotConfigured                    = errors.New("wrapper is not configured")
	ErrWrapperDisabled                         = errors.New("wrapper is disabled")
	ErrOnlyCallableByOwner                     = errors.New("only callable by owner")
)

var revertErrors = map[abi.Selector]error{
	errTooManyConsumers.Selector():                        ErrTooManyConsumers,
	errInsufficientBalance.Selector():                     ErrInsufficientBalance,
	errInvalidConsumer.Selector():                         ErrInvalidConsumer,
	errInvalidSubscription.Selector():                     ErrInvalidSubscription,
	errOnlyCallableFromLink.Selector():                    ErrOnlyCallableFromLink,
	errInvalidCalldata.Selector():                         ErrInvalidCalldata,
	errMustBeSubOwner.Selector():                          ErrMustBeSubOwner,
	errPendingRequestExists.Selector():                    ErrPendingRequestExists,
	errMustBeRequestedOwner.Selector():                    ErrMustBeRequestedOwner,
	errLinkAlreadySet.Selector():                          ErrLinkAlreadySet,
	errFailedToSendNative.Selector():                      ErrFailedToSendNative,
	errFailedToTransferLink.Selector():                    ErrFailedToTransferLink,
	errIndexOutOfRange.Selector():                         ErrIndexOutOfRange,
	errLinkNotSet.Selector():                              ErrLinkNotSet,
	errReentrant.Selector():                               ErrReentrant,
	errInvalidRequestConfirmations.Selector():             ErrInvalidRequestConfirmations,
	errGasLimitTooBig.Selector():                          ErrGasLimitTooBig,
	errNumWordsTooBig.Selector():                          ErrNumWordsTooBig,
	errMsgDataTooBig.Selector():                           ErrMsgDataTooBig,
	errProvingKeyAlreadyRegistered.Selector():             ErrProvingKeyAlreadyRegistered,
	errNoSuchProvingKey.Selector():                        ErrNoSuchProvingKey,
	errInvalidLinkWeiPrice.Selector():                     ErrInvalidLinkWeiPrice,
	errLinkDiscountTooHigh.Selector():                     ErrLinkDiscountTooHigh,
	errInvalidPremiumPercentage.Selector():                ErrInvalidPremiumPercentage,
	errNoCorrespondingRequest.Selector():                  ErrNoCorrespondingRequest,
	errIncorrectCommitment.Selector():                     ErrIncorrectCommitment,
	errBlockhashNotInStore.Selector():                     ErrBlockhashNotInStore,
	errPaymentTooLarge.Selector():                         ErrPaymentTooLarge,
	errInvalidExtraArgsTag.Selector():                     ErrInvalidExtraArgsTag,
	errGasPriceExceeded.Selector():                        ErrGasPriceExceeded,
	errCoordinatorNotRegistered.Selector():                ErrCoordinatorNotRegistered,
	errCoordinatorAlreadyRegistered.Selector():            ErrCoordinatorAlreadyRegistered,
	errInvalidL1FeeCalculationMode.Selector():             ErrInvalidL1FeeCalculationMode,
	errInvalidL1FeeCoefficient.Selector():                 ErrInvalidL1FeeCoefficient,
	errOnlyCoordinatorCanFulfill.Selector():               ErrOnlyCoordinatorCanFulfill,
	errOnlyOwnerOrCoordinator.Selector():                  ErrOnlyOwnerOrCoordinator,
	errZeroAddress.Selector():                             ErrZeroAddress,
	errIncorrectExtraArgsLength.Selector():                ErrIncorrectExtraArgsLength,
	errNativePaymentInOnTokenTransfer.Selector():          ErrNativePaymentInOnTokenTransfer,
	errLinkPaymentInRequestRandomWordsInNative.Selector(): ErrLinkPaymentInRequestRandomWordsInNative,
	errSubscriptionIDMissing.Selector():                   ErrSubscriptionIDMissing,
	errOnlyVRFWrapperCanFulfill.Selector():                ErrOnlyVRFWrapperCanFulfill,
}

var revertReasons = map[string]error{
	"fee too low":               ErrFeeTooLow,
	"numWords too high":         ErrNumWordsTooHigh,
	"only callable from LINK":   ErrOnlyCallableFromLink,
	"wrapper is not configured": ErrWrapperNotConfigured,
	"wrapper is disabled":       ErrWrapperDisabled,
	"Only callable by owner":    ErrOnlyCallableByOwner,
}

// DecodeError maps a coordinator, wrapper or consumer base revert to its sentinel, else ErrUnknown with the reason or raw data.
func DecodeError(data []byte) error {
	if len(data) < 4 {
		return fmt.Errorf("%w: %s", ErrUnknown, abi.TruncateRevertData(data))
	}
	if err, ok := revertErrors[abi.Selector(data[:4])]; ok {
		return err
	}

	reason, err := abi.DecodeRevert(data)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrUnknown, abi.TruncateRevertData(data))
	}
	if sentinel, ok := revertReasons[reason]; ok {
		return sentinel
	}
	return fmt.Errorf("%w: %s", ErrUnknown, abi.TruncateRevertReason(reason))
}

// MapRevertError maps a revert in err to DecodeError's result, keeping err in the chain.
func MapRevertError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if ok && rpcErr == nil {
		return nil
	}

	data, ok := rpcErr.RevertData()
	if !ok {
		return err
	}

	return fmt.Errorf("%w: %w", DecodeError(data), err)
}

// EncodeExtraArgsV1 returns VRFV2PlusClient._argsToBytes(ExtraArgsV1(nativePayment)), the extraArgs of a request.
func EncodeExtraArgsV1(nativePayment bool) []byte {
	word := make([]byte, 32)
	if nativePayment {
		word[31] = 1
	}
	return append(extraArgsV1Tag[:], word...)
}

// DecodeExtraArgsV1 reads extraArgs like the coordinator, where empty bytes mean LINK payment.
func DecodeExtraArgsV1(data []byte) (bool, error) {
	if len(data) == 0 {
		return false, nil
	}
	if len(data) < 4 || !bytes.Equal(data[:4], extraArgsV1Tag[:]) {
		return false, fmt.Errorf("vrf: decodeExtraArgsV1: %w", ErrInvalidExtraArgsTag)
	}

	vals, err := abi.Unpack(abi.NewTypes(abi.Bool), data[4:])
	if err != nil {
		return false, fmt.Errorf("vrf: decodeExtraArgsV1: %w", err)
	}
	native, ok := vals[0].(bool)
	if !ok {
		return false, fmt.Errorf("vrf: decodeExtraArgsV1: unexpected decoded type for nativePayment: %T", vals[0])
	}
	return native, nil
}

// EncodeSubscriptionFunding returns abi.encode(subId), the transferAndCall data that funds subscription subID with LINK.
func EncodeSubscriptionFunding(subID *big.Int) ([]byte, error) {
	data, err := abi.Pack(abi.NewTypes(abi.Uint256), subID)
	if err != nil {
		return nil, fmt.Errorf("vrf: encodeSubscriptionFunding: %w", err)
	}
	return data, nil
}

// EncodeCreateSubscription returns the calldata for createSubscription().
func EncodeCreateSubscription() []byte {
	return createSubscriptionFn.SelectorBytes()
}

// DecodeCreateSubscription decodes the subscription id createSubscription returns.
func DecodeCreateSubscription(data []byte) (*big.Int, error) {
	out, err := createSubscriptionFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("vrf: decodeCreateSubscription: %w", err)
	}
	return out, nil
}

// EncodeGetSubscription returns the calldata for getSubscription(subId).
func EncodeGetSubscription(subID *big.Int) ([]byte, error) {
	data, err := getSubscriptionFn.EncodeCall(subID)
	if err != nil {
		return nil, fmt.Errorf("vrf: encodeGetSubscription: %w", err)
	}
	return data, nil
}

// DecodeGetSubscription decodes the balances, request count, owner and consumers getSubscription returns.
func DecodeGetSubscription(data []byte) (*Subscription, error) {
	vals, err := getSubscriptionFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: decodeGetSubscription: %w", err)
	}
	if len(vals) != 5 {
		return nil, fmt.Errorf("vrf: decodeGetSubscription: %d return values, not 5", len(vals))
	}

	balance, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeGetSubscription: unexpected decoded type for balance: %T", vals[0])
	}
	nativeBalance, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeGetSubscription: unexpected decoded type for nativeBalance: %T", vals[1])
	}
	reqCount, ok := vals[2].(uint64)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeGetSubscription: unexpected decoded type for reqCount: %T", vals[2])
	}
	owner, ok := vals[3].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeGetSubscription: unexpected decoded type for owner: %T", vals[3])
	}
	raw, ok := vals[4].([]any)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeGetSubscription: unexpected decoded type for consumers: %T", vals[4])
	}
	consumers := make([]*types.Address, len(raw))
	for i := range raw {
		consumers[i], ok = raw[i].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("vrf: decodeGetSubscription: unexpected decoded type for consumers[%d]: %T", i, raw[i])
		}
	}

	return NewSubscription(balance, nativeBalance, reqCount, owner, consumers), nil
}

// EncodePendingRequestExists returns the calldata for pendingRequestExists(subId).
func EncodePendingRequestExists(subID *big.Int) ([]byte, error) {
	data, err := pendingRequestExistsFn.EncodeCall(subID)
	if err != nil {
		return nil, fmt.Errorf("vrf: encodePendingRequestExists: %w", err)
	}
	return data, nil
}

// DecodePendingRequestExists decodes the return data of pendingRequestExists.
func DecodePendingRequestExists(data []byte) (bool, error) {
	out, err := pendingRequestExistsFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("vrf: decodePendingRequestExists: %w", err)
	}
	return out, nil
}

// EncodeGetActiveSubscriptionIDs returns the calldata for getActiveSubscriptionIds(startIndex, maxCount).
func EncodeGetActiveSubscriptionIDs(startIndex, maxCount *big.Int) ([]byte, error) {
	data, err := getActiveSubscriptionIdsFn.EncodeCall(startIndex, maxCount)
	if err != nil {
		return nil, fmt.Errorf("vrf: encodeGetActiveSubscriptionIds: %w", err)
	}
	return data, nil
}

// DecodeGetActiveSubscriptionIDs decodes the subscription ids getActiveSubscriptionIds returns.
func DecodeGetActiveSubscriptionIDs(data []byte) ([]*big.Int, error) {
	raw, err := getActiveSubscriptionIdsFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("vrf: decodeGetActiveSubscriptionIds: %w", err)
	}
	ids := make([]*big.Int, len(raw))
	for i := range raw {
		id, ok := raw[i].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: decodeGetActiveSubscriptionIds: unexpected decoded type for ids[%d]: %T", i, raw[i])
		}
		ids[i] = id
	}
	return ids, nil
}

// EncodeFundSubscriptionWithNative returns the calldata for fundSubscriptionWithNative(subId).
func EncodeFundSubscriptionWithNative(subID *big.Int) ([]byte, error) {
	data, err := fundSubscriptionWithNativeFn.EncodeCall(subID)
	if err != nil {
		return nil, fmt.Errorf("vrf: encodeFundSubscriptionWithNative: %w", err)
	}
	return data, nil
}

// EncodeAddConsumer returns the calldata for addConsumer(subId, consumer).
func EncodeAddConsumer(subID *big.Int, consumer *types.Address) ([]byte, error) {
	data, err := addConsumerFn.EncodeCall(subID, consumer)
	if err != nil {
		return nil, fmt.Errorf("vrf: encodeAddConsumer: %w", err)
	}
	return data, nil
}

// EncodeRemoveConsumer returns the calldata for removeConsumer(subId, consumer).
func EncodeRemoveConsumer(subID *big.Int, consumer *types.Address) ([]byte, error) {
	data, err := removeConsumerFn.EncodeCall(subID, consumer)
	if err != nil {
		return nil, fmt.Errorf("vrf: encodeRemoveConsumer: %w", err)
	}
	return data, nil
}

// EncodeCancelSubscription returns the calldata for cancelSubscription(subId, to).
func EncodeCancelSubscription(subID *big.Int, to *types.Address) ([]byte, error) {
	data, err := cancelSubscriptionFn.EncodeCall(subID, to)
	if err != nil {
		return nil, fmt.Errorf("vrf: encodeCancelSubscription: %w", err)
	}
	return data, nil
}

// EncodeRequestSubscriptionOwnerTransfer returns the calldata for requestSubscriptionOwnerTransfer(subId, newOwner).
func EncodeRequestSubscriptionOwnerTransfer(subID *big.Int, newOwner *types.Address) ([]byte, error) {
	data, err := requestSubscriptionOwnerTransferFn.EncodeCall(subID, newOwner)
	if err != nil {
		return nil, fmt.Errorf("vrf: encodeRequestSubscriptionOwnerTransfer: %w", err)
	}
	return data, nil
}

// EncodeAcceptSubscriptionOwnerTransfer returns the calldata for acceptSubscriptionOwnerTransfer(subId).
func EncodeAcceptSubscriptionOwnerTransfer(subID *big.Int) ([]byte, error) {
	data, err := acceptSubscriptionOwnerTransferFn.EncodeCall(subID)
	if err != nil {
		return nil, fmt.Errorf("vrf: encodeAcceptSubscriptionOwnerTransfer: %w", err)
	}
	return data, nil
}

// EncodeRequestRandomWords returns the calldata for requestRandomWords((keyHash, subId, requestConfirmations, callbackGasLimit, numWords, extraArgs)).
func EncodeRequestRandomWords(keyHash *types.Hash, subID *big.Int, requestConfirmations uint16, callbackGasLimit, numWords uint32, extraArgs []byte) ([]byte, error) {
	if keyHash == nil {
		return nil, fmt.Errorf("vrf: encodeRequestRandomWords: keyHash is nil")
	}
	data, err := requestRandomWordsFn.EncodeCall([]any{keyHash.Bytes(), subID, requestConfirmations, callbackGasLimit, numWords, extraArgs})
	if err != nil {
		return nil, fmt.Errorf("vrf: encodeRequestRandomWords: %w", err)
	}
	return data, nil
}

// DecodeRequestRandomWords decodes the request id requestRandomWords returns.
func DecodeRequestRandomWords(data []byte) (*big.Int, error) {
	out, err := requestRandomWordsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("vrf: decodeRequestRandomWords: %w", err)
	}
	return out, nil
}

// EncodeMigrate returns the calldata for migrate(subId, newCoordinator).
func EncodeMigrate(subID *big.Int, newCoordinator *types.Address) ([]byte, error) {
	data, err := migrateFn.EncodeCall(subID, newCoordinator)
	if err != nil {
		return nil, fmt.Errorf("vrf: encodeMigrate: %w", err)
	}
	return data, nil
}

// EncodeGetConfig returns the calldata for s_config().
func EncodeGetConfig() []byte {
	return sConfigFn.SelectorBytes()
}

// DecodeGetConfig decodes the coordinator Config struct s_config returns.
func DecodeGetConfig(data []byte) (*CoordinatorConfig, error) {
	vals, err := sConfigFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: decodeGetConfig: %w", err)
	}
	if len(vals) != 9 {
		return nil, fmt.Errorf("vrf: decodeGetConfig: %d return values, not 9", len(vals))
	}

	minConfirmations, ok := vals[0].(uint16)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeGetConfig: unexpected decoded type for minimumRequestConfirmations: %T", vals[0])
	}
	maxGasLimit, ok := vals[1].(uint32)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeGetConfig: unexpected decoded type for maxGasLimit: %T", vals[1])
	}
	lock, ok := vals[2].(bool)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeGetConfig: unexpected decoded type for reentrancyLock: %T", vals[2])
	}
	staleness, ok := vals[3].(uint32)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeGetConfig: unexpected decoded type for stalenessSeconds: %T", vals[3])
	}
	gasAfter, ok := vals[4].(uint32)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeGetConfig: unexpected decoded type for gasAfterPaymentCalculation: %T", vals[4])
	}
	flatFeeNative, ok := vals[5].(uint32)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeGetConfig: unexpected decoded type for fulfillmentFlatFeeNativePPM: %T", vals[5])
	}
	linkDiscount, ok := vals[6].(uint32)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeGetConfig: unexpected decoded type for fulfillmentFlatFeeLinkDiscountPPM: %T", vals[6])
	}
	nativePremium, ok := vals[7].(uint8)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeGetConfig: unexpected decoded type for nativePremiumPercentage: %T", vals[7])
	}
	linkPremium, ok := vals[8].(uint8)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeGetConfig: unexpected decoded type for linkPremiumPercentage: %T", vals[8])
	}

	return NewCoordinatorConfig(minConfirmations, maxGasLimit, lock, staleness, gasAfter, flatFeeNative, linkDiscount, nativePremium, linkPremium), nil
}

// EncodeGetProvingKey returns the calldata for s_provingKeys(keyHash).
func EncodeGetProvingKey(keyHash *types.Hash) ([]byte, error) {
	if keyHash == nil {
		return nil, fmt.Errorf("vrf: encodeGetProvingKey: keyHash is nil")
	}
	data, err := sProvingKeysFn.EncodeCall(keyHash.Bytes())
	if err != nil {
		return nil, fmt.Errorf("vrf: encodeGetProvingKey: %w", err)
	}
	return data, nil
}

// DecodeGetProvingKey decodes whether a gas lane exists and its max gas price, as s_provingKeys returns them.
func DecodeGetProvingKey(data []byte) (*ProvingKey, error) {
	vals, err := sProvingKeysFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: decodeGetProvingKey: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("vrf: decodeGetProvingKey: %d return values, not 2", len(vals))
	}

	exists, ok := vals[0].(bool)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeGetProvingKey: unexpected decoded type for exists: %T", vals[0])
	}
	maxGas, ok := vals[1].(uint64)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeGetProvingKey: unexpected decoded type for maxGas: %T", vals[1])
	}

	return NewProvingKey(exists, maxGas), nil
}

// EncodeGetProvingKeyHash returns the calldata for s_provingKeyHashes(index).
func EncodeGetProvingKeyHash(index *big.Int) ([]byte, error) {
	data, err := sProvingKeyHashesFn.EncodeCall(index)
	if err != nil {
		return nil, fmt.Errorf("vrf: encodeGetProvingKeyHash: %w", err)
	}
	return data, nil
}

// DecodeGetProvingKeyHash decodes the key hash s_provingKeyHashes returns.
func DecodeGetProvingKeyHash(data []byte) (*types.Hash, error) {
	out, err := sProvingKeyHashesFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("vrf: decodeGetProvingKeyHash: %w", err)
	}
	return types.NewHashFromBytes(out), nil
}

// EncodeGetRequestCommitment returns the calldata for s_requestCommitments(requestId).
func EncodeGetRequestCommitment(requestID *big.Int) ([]byte, error) {
	data, err := sRequestCommitmentsFn.EncodeCall(requestID)
	if err != nil {
		return nil, fmt.Errorf("vrf: encodeGetRequestCommitment: %w", err)
	}
	return data, nil
}

// DecodeGetRequestCommitment decodes the commitment s_requestCommitments returns, zero once fulfilled or never made.
func DecodeGetRequestCommitment(data []byte) (*types.Hash, error) {
	out, err := sRequestCommitmentsFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("vrf: decodeGetRequestCommitment: %w", err)
	}
	return types.NewHashFromBytes(out), nil
}

// EncodeGetLink returns the calldata for LINK().
func EncodeGetLink() []byte {
	return linkFn.SelectorBytes()
}

// EncodeGetLinkNativeFeed returns the calldata for LINK_NATIVE_FEED().
func EncodeGetLinkNativeFeed() []byte {
	return linkNativeFeedFn.SelectorBytes()
}

// EncodeGetBlockhashStore returns the calldata for BLOCKHASH_STORE().
func EncodeGetBlockhashStore() []byte {
	return blockhashStoreFn.SelectorBytes()
}

// EncodeGetOwner returns the calldata for owner().
func EncodeGetOwner() []byte {
	return ownerFn.SelectorBytes()
}

// DecodeAddress decodes the single address LINK, LINK_NATIVE_FEED, BLOCKHASH_STORE, owner and the wrapper address getters return.
func DecodeAddress(data []byte) (*types.Address, error) {
	out, err := ownerFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("vrf: decodeAddress: %w", err)
	}
	return out, nil
}

// EncodeGetFallbackWeiPerUnitLink returns the calldata for s_fallbackWeiPerUnitLink().
func EncodeGetFallbackWeiPerUnitLink() []byte {
	return sFallbackWeiPerUnitLinkFn.SelectorBytes()
}

// DecodeGetFallbackWeiPerUnitLink decodes the int256 s_fallbackWeiPerUnitLink returns.
func DecodeGetFallbackWeiPerUnitLink(data []byte) (*big.Int, error) {
	out, err := sFallbackWeiPerUnitLinkFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("vrf: decodeGetFallbackWeiPerUnitLink: %w", err)
	}
	return out, nil
}

// EncodeGetCurrentSubNonce returns the calldata for s_currentSubNonce().
func EncodeGetCurrentSubNonce() []byte {
	return sCurrentSubNonceFn.SelectorBytes()
}

// DecodeGetCurrentSubNonce decodes the uint64 s_currentSubNonce returns.
func DecodeGetCurrentSubNonce(data []byte) (uint64, error) {
	out, err := sCurrentSubNonceFn.DecodeSingleReturn[uint64](data)
	if err != nil {
		return 0, fmt.Errorf("vrf: decodeGetCurrentSubNonce: %w", err)
	}
	return out, nil
}

// EncodeGetTotalBalance returns the calldata for s_totalBalance().
func EncodeGetTotalBalance() []byte {
	return sTotalBalanceFn.SelectorBytes()
}

// EncodeGetTotalNativeBalance returns the calldata for s_totalNativeBalance().
func EncodeGetTotalNativeBalance() []byte {
	return sTotalNativeBalanceFn.SelectorBytes()
}

// DecodeGetTotalBalance decodes the uint96 s_totalBalance or s_totalNativeBalance returns.
func DecodeGetTotalBalance(data []byte) (*big.Int, error) {
	out, err := sTotalBalanceFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("vrf: decodeGetTotalBalance: %w", err)
	}
	return out, nil
}
