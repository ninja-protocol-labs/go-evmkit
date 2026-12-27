package ccip

import (
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

// Custom errors of the Router, OnRamp, OffRamp, FeeQuoter, TokenAdminRegistry, token pools, rate limiter and codec libraries.
var (
	errInvalidDataLength2                                       = abi.NewError("InvalidDataLength", abi.NewTypes(abi.Uint8, abi.Uint256))
	errInvalidExtraArgsTag2                                     = abi.NewError("InvalidExtraArgsTag", abi.NewTypes(abi.Bytes4, abi.Bytes4))
	errInvalidAddressLength                                     = abi.NewError("InvalidAddressLength", abi.NewTypes(abi.Uint256))
	errCCVArrayLengthMismatch                                   = abi.NewError("CCVArrayLengthMismatch", abi.NewTypes(abi.Uint256, abi.Uint256))
	errInvalidDataLength1                                       = abi.NewError("InvalidDataLength", abi.NewTypes(abi.Uint8))
	errInvalidEncodingVersion                                   = abi.NewError("InvalidEncodingVersion", abi.NewTypes(abi.Uint8))
	errInvalidRequestedFinality                                 = abi.NewError("InvalidRequestedFinality", abi.NewTypes(abi.Bytes4, abi.Bytes4))
	errRequestedFinalityCanOnlyHaveOneMode                      = abi.NewError("RequestedFinalityCanOnlyHaveOneMode", abi.NewTypes(abi.Bytes4))
	errInvalidEVMAddress                                        = abi.NewError("InvalidEVMAddress", abi.NewTypes(abi.Bytes))
	errInvalid32ByteAddress                                     = abi.NewError("Invalid32ByteAddress", abi.NewTypes(abi.Bytes))
	errInvalidTVMAddress                                        = abi.NewError("InvalidTVMAddress", abi.NewTypes(abi.Bytes))
	errUnsupportedDestinationChain                              = abi.NewError("UnsupportedDestinationChain", abi.NewTypes(abi.Uint64))
	errInsufficientFeeTokenAmount                               = abi.NewError("InsufficientFeeTokenAmount", abi.NewTypes())
	errInvalidMsgValue                                          = abi.NewError("InvalidMsgValue", abi.NewTypes())
	errOnlyOffRamp                                              = abi.NewError("OnlyOffRamp", abi.NewTypes())
	errFailedToSendValue                                        = abi.NewError("FailedToSendValue", abi.NewTypes())
	errInvalidRecipientAddress                                  = abi.NewError("InvalidRecipientAddress", abi.NewTypes(abi.Address))
	errOffRampMismatch                                          = abi.NewError("OffRampMismatch", abi.NewTypes(abi.Uint64, abi.Address))
	errBadARMSignal                                             = abi.NewError("BadARMSignal", abi.NewTypes())
	errCannotSendZeroTokens                                     = abi.NewError("CannotSendZeroTokens", abi.NewTypes())
	errDestinationChainNotSupportedByCCV                        = abi.NewError("DestinationChainNotSupportedByCCV", abi.NewTypes(abi.Address, abi.Uint64))
	errUnsupportedToken                                         = abi.NewError("UnsupportedToken", abi.NewTypes(abi.Address))
	errCanOnlySendOneTokenPerMessage                            = abi.NewError("CanOnlySendOneTokenPerMessage", abi.NewTypes())
	errMustBeCalledByRouter                                     = abi.NewError("MustBeCalledByRouter", abi.NewTypes())
	errRouterMustSetOriginalSender                              = abi.NewError("RouterMustSetOriginalSender", abi.NewTypes())
	errInvalidConfig                                            = abi.NewError("InvalidConfig", abi.NewTypes())
	errCursedByRMN1                                             = abi.NewError("CursedByRMN", abi.NewTypes(abi.Uint64))
	errGetSupportedTokensFunctionalityRemovedCheckAdminRegistry = abi.NewError("GetSupportedTokensFunctionalityRemovedCheckAdminRegistry", abi.NewTypes())
	errInvalidDestChainConfig                                   = abi.NewError("InvalidDestChainConfig", abi.NewTypes(abi.Uint64))
	errReentrancyGuardReentrantCall                             = abi.NewError("ReentrancyGuardReentrantCall", abi.NewTypes())
	errDestinationChainNotSupported                             = abi.NewError("DestinationChainNotSupported", abi.NewTypes(abi.Uint64))
	errInvalidDestChainAddress                                  = abi.NewError("InvalidDestChainAddress", abi.NewTypes(abi.Bytes))
	errFTFNotSupportedOnPoolV1                                  = abi.NewError("FTFNotSupportedOnPoolV1", abi.NewTypes())
	errTokenArgsNotSupportedOnPoolV1                            = abi.NewError("TokenArgsNotSupportedOnPoolV1", abi.NewTypes())
	errTokenReceiverNotAllowed                                  = abi.NewError("TokenReceiverNotAllowed", abi.NewTypes(abi.Uint64))
	errSourceTokenDataTooLarge3                                 = abi.NewError("SourceTokenDataTooLarge", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint32))
	errFeeExceedsMaxAllowed                                     = abi.NewError("FeeExceedsMaxAllowed", abi.NewTypes(abi.Uint256, abi.Uint32))
	errZeroChainSelectorNotAllowed                              = abi.NewError("ZeroChainSelectorNotAllowed", abi.NewTypes())
	errNoStateProgressMade                                      = abi.NewError("NoStateProgressMade", abi.NewTypes(abi.Bytes32, abi.Bytes))
	errOptionalCCVQuorumNotReached                              = abi.NewError("OptionalCCVQuorumNotReached", abi.NewTypes(abi.Uint256, abi.Uint256))
	errSourceChainNotEnabled                                    = abi.NewError("SourceChainNotEnabled", abi.NewTypes(abi.Uint64))
	errCanOnlySelfCall                                          = abi.NewError("CanOnlySelfCall", abi.NewTypes())
	errReceiverError                                            = abi.NewError("ReceiverError", abi.NewTypes(abi.Bytes))
	errTokenHandlingError                                       = abi.NewError("TokenHandlingError", abi.NewTypes(abi.Address, abi.Bytes))
	errNotACompatiblePool                                       = abi.NewError("NotACompatiblePool", abi.NewTypes(abi.Address))
	errInvalidVerifierResultsLength                             = abi.NewError("InvalidVerifierResultsLength", abi.NewTypes(abi.Uint256, abi.Uint256))
	errZeroAddressNotAllowed                                    = abi.NewError("ZeroAddressNotAllowed", abi.NewTypes())
	errInvalidMessageDestChainSelector                          = abi.NewError("InvalidMessageDestChainSelector", abi.NewTypes(abi.Uint64))
	errInsufficientGasToCompleteTx                              = abi.NewError("InsufficientGasToCompleteTx", abi.NewTypes(abi.Bytes4))
	errSkippedAlreadyExecutedMessage                            = abi.NewError("SkippedAlreadyExecutedMessage", abi.NewTypes(abi.Bytes32, abi.Uint64, abi.Uint64))
	errRequiredCCVMissing                                       = abi.NewError("RequiredCCVMissing", abi.NewTypes(abi.Address))
	errInvalidNumberOfTokens                                    = abi.NewError("InvalidNumberOfTokens", abi.NewTypes(abi.Uint256))
	errInvalidOnRamp                                            = abi.NewError("InvalidOnRamp", abi.NewTypes(abi.Bytes))
	errInvalidOffRamp                                           = abi.NewError("InvalidOffRamp", abi.NewTypes(abi.Address, abi.Bytes))
	errInboundImplementationNotFound                            = abi.NewError("InboundImplementationNotFound", abi.NewTypes(abi.Address, abi.Bytes))
	errInvalidGasLimitOverride                                  = abi.NewError("InvalidGasLimitOverride", abi.NewTypes(abi.Uint32, abi.Uint32))
	errInvalidOptionalThreshold                                 = abi.NewError("InvalidOptionalThreshold", abi.NewTypes(abi.Uint8, abi.Uint256))
	errGasCannotBeZero                                          = abi.NewError("GasCannotBeZero", abi.NewTypes())
	errInvalidTransferFeeBps                                    = abi.NewError("InvalidTransferFeeBps", abi.NewTypes(abi.Uint256))
	errInvalidTokenTransferFeeConfig                            = abi.NewError("InvalidTokenTransferFeeConfig", abi.NewTypes(abi.Uint64))
	errCallerIsNotARampOnRouter                                 = abi.NewError("CallerIsNotARampOnRouter", abi.NewTypes(abi.Address))
	errZeroAddressInvalid                                       = abi.NewError("ZeroAddressInvalid", abi.NewTypes())
	errNonExistentChain                                         = abi.NewError("NonExistentChain", abi.NewTypes(abi.Uint64))
	errChainNotAllowed                                          = abi.NewError("ChainNotAllowed", abi.NewTypes(abi.Uint64))
	errCursedByRMN0                                             = abi.NewError("CursedByRMN", abi.NewTypes())
	errChainAlreadyExists                                       = abi.NewError("ChainAlreadyExists", abi.NewTypes(abi.Uint64))
	errInvalidSourcePoolAddress                                 = abi.NewError("InvalidSourcePoolAddress", abi.NewTypes(abi.Bytes))
	errInvalidToken                                             = abi.NewError("InvalidToken", abi.NewTypes(abi.Address))
	errUnauthorized                                             = abi.NewError("Unauthorized", abi.NewTypes(abi.Address))
	errPoolAlreadyAdded                                         = abi.NewError("PoolAlreadyAdded", abi.NewTypes(abi.Uint64, abi.Bytes))
	errInvalidRemotePoolForChain                                = abi.NewError("InvalidRemotePoolForChain", abi.NewTypes(abi.Uint64, abi.Bytes))
	errInvalidRemoteChainDecimals                               = abi.NewError("InvalidRemoteChainDecimals", abi.NewTypes(abi.Bytes))
	errOverflowDetected                                         = abi.NewError("OverflowDetected", abi.NewTypes(abi.Uint8, abi.Uint8, abi.Uint256))
	errInvalidDecimalArgs                                       = abi.NewError("InvalidDecimalArgs", abi.NewTypes(abi.Uint8, abi.Uint8))
	errBucketOverfilled                                         = abi.NewError("BucketOverfilled", abi.NewTypes())
	errTokenMaxCapacityExceeded                                 = abi.NewError("TokenMaxCapacityExceeded", abi.NewTypes(abi.Uint256, abi.Uint256, abi.Address))
	errTokenRateLimitReached                                    = abi.NewError("TokenRateLimitReached", abi.NewTypes(abi.Uint256, abi.Uint256, abi.Address))
	errTokenNotSupported                                        = abi.NewError("TokenNotSupported", abi.NewTypes(abi.Address))
	errFeeTokenNotSupported                                     = abi.NewError("FeeTokenNotSupported", abi.NewTypes(abi.Address))
	errNoGasPriceAvailable                                      = abi.NewError("NoGasPriceAvailable", abi.NewTypes(abi.Uint64))
	errInvalidDestBytesOverhead                                 = abi.NewError("InvalidDestBytesOverhead", abi.NewTypes(abi.Address, abi.Uint32))
	errMessageGasLimitTooHigh                                   = abi.NewError("MessageGasLimitTooHigh", abi.NewTypes())
	errMessageComputeUnitLimitTooHigh                           = abi.NewError("MessageComputeUnitLimitTooHigh", abi.NewTypes())
	errDestinationChainNotEnabled                               = abi.NewError("DestinationChainNotEnabled", abi.NewTypes(abi.Uint64))
	errInvalidExtraArgsTag0                                     = abi.NewError("InvalidExtraArgsTag", abi.NewTypes())
	errInvalidExtraArgsData                                     = abi.NewError("InvalidExtraArgsData", abi.NewTypes())
	errSourceTokenDataTooLarge1                                 = abi.NewError("SourceTokenDataTooLarge", abi.NewTypes(abi.Address))
	errMessageFeeTooHigh                                        = abi.NewError("MessageFeeTooHigh", abi.NewTypes(abi.Uint256, abi.Uint256))
	errInvalidStaticConfig                                      = abi.NewError("InvalidStaticConfig", abi.NewTypes())
	errMessageTooLarge                                          = abi.NewError("MessageTooLarge", abi.NewTypes(abi.Uint256, abi.Uint256))
	errUnsupportedNumberOfTokens                                = abi.NewError("UnsupportedNumberOfTokens", abi.NewTypes(abi.Uint256, abi.Uint256))
	errInvalidChainFamilySelector                               = abi.NewError("InvalidChainFamilySelector", abi.NewTypes(abi.Bytes4))
	errInvalidTokenReceiver                                     = abi.NewError("InvalidTokenReceiver", abi.NewTypes())
	errTooManySVMExtraArgsAccounts                              = abi.NewError("TooManySVMExtraArgsAccounts", abi.NewTypes(abi.Uint256, abi.Uint256))
	errInvalidSVMExtraArgsWritableBitmap                        = abi.NewError("InvalidSVMExtraArgsWritableBitmap", abi.NewTypes(abi.Uint64, abi.Uint256))
	errTooManySuiExtraArgsReceiverObjectIds                     = abi.NewError("TooManySuiExtraArgsReceiverObjectIds", abi.NewTypes(abi.Uint256, abi.Uint256))
	errTokenTransferConfigMustBeEnabled                         = abi.NewError("TokenTransferConfigMustBeEnabled", abi.NewTypes(abi.Uint64, abi.Address))
	errOnlyRegistryModuleOrOwner                                = abi.NewError("OnlyRegistryModuleOrOwner", abi.NewTypes(abi.Address))
	errOnlyAdministrator                                        = abi.NewError("OnlyAdministrator", abi.NewTypes(abi.Address, abi.Address))
	errOnlyPendingAdministrator                                 = abi.NewError("OnlyPendingAdministrator", abi.NewTypes(abi.Address, abi.Address))
	errAlreadyRegistered                                        = abi.NewError("AlreadyRegistered", abi.NewTypes(abi.Address))
	errZeroAddress                                              = abi.NewError("ZeroAddress", abi.NewTypes())
	errInvalidTokenPoolToken                                    = abi.NewError("InvalidTokenPoolToken", abi.NewTypes(abi.Address))
)

// Sentinels for every mapped CCIP revert, one per error name.
var (
	ErrUnknown                                                  = errors.New("unknown ccip error")
	ErrInvalidDataLength                                        = errors.New("invalid data length")
	ErrInvalidExtraArgsTag                                      = errors.New("invalid extra args tag")
	ErrInvalidAddressLength                                     = errors.New("invalid address length")
	ErrCCVArrayLengthMismatch                                   = errors.New("ccv array length mismatch")
	ErrInvalidEncodingVersion                                   = errors.New("invalid encoding version")
	ErrInvalidRequestedFinality                                 = errors.New("invalid requested finality")
	ErrRequestedFinalityCanOnlyHaveOneMode                      = errors.New("requested finality can only have one mode")
	ErrInvalidEVMAddress                                        = errors.New("invalid evm address")
	ErrInvalid32ByteAddress                                     = errors.New("invalid32 byte address")
	ErrInvalidTVMAddress                                        = errors.New("invalid tvm address")
	ErrUnsupportedDestinationChain                              = errors.New("unsupported destination chain")
	ErrInsufficientFeeTokenAmount                               = errors.New("insufficient fee token amount")
	ErrInvalidMsgValue                                          = errors.New("invalid msg value")
	ErrOnlyOffRamp                                              = errors.New("only off ramp")
	ErrFailedToSendValue                                        = errors.New("failed to send value")
	ErrInvalidRecipientAddress                                  = errors.New("invalid recipient address")
	ErrOffRampMismatch                                          = errors.New("off ramp mismatch")
	ErrBadARMSignal                                             = errors.New("bad arm signal")
	ErrCannotSendZeroTokens                                     = errors.New("cannot send zero tokens")
	ErrDestinationChainNotSupportedByCCV                        = errors.New("destination chain not supported by ccv")
	ErrUnsupportedToken                                         = errors.New("unsupported token")
	ErrCanOnlySendOneTokenPerMessage                            = errors.New("can only send one token per message")
	ErrMustBeCalledByRouter                                     = errors.New("must be called by router")
	ErrRouterMustSetOriginalSender                              = errors.New("router must set original sender")
	ErrInvalidConfig                                            = errors.New("invalid config")
	ErrCursedByRMN                                              = errors.New("cursed by rmn")
	ErrGetSupportedTokensFunctionalityRemovedCheckAdminRegistry = errors.New("get supported tokens functionality removed check admin registry")
	ErrInvalidDestChainConfig                                   = errors.New("invalid dest chain config")
	ErrReentrancyGuardReentrantCall                             = errors.New("reentrancy guard reentrant call")
	ErrDestinationChainNotSupported                             = errors.New("destination chain not supported")
	ErrInvalidDestChainAddress                                  = errors.New("invalid dest chain address")
	ErrFTFNotSupportedOnPoolV1                                  = errors.New("ftf not supported on pool v1")
	ErrTokenArgsNotSupportedOnPoolV1                            = errors.New("token args not supported on pool v1")
	ErrTokenReceiverNotAllowed                                  = errors.New("token receiver not allowed")
	ErrSourceTokenDataTooLarge                                  = errors.New("source token data too large")
	ErrFeeExceedsMaxAllowed                                     = errors.New("fee exceeds max allowed")
	ErrZeroChainSelectorNotAllowed                              = errors.New("zero chain selector not allowed")
	ErrNoStateProgressMade                                      = errors.New("no state progress made")
	ErrOptionalCCVQuorumNotReached                              = errors.New("optional ccv quorum not reached")
	ErrSourceChainNotEnabled                                    = errors.New("source chain not enabled")
	ErrCanOnlySelfCall                                          = errors.New("can only self call")
	ErrReceiverError                                            = errors.New("receiver error")
	ErrTokenHandlingError                                       = errors.New("token handling error")
	ErrNotACompatiblePool                                       = errors.New("not a compatible pool")
	ErrInvalidVerifierResultsLength                             = errors.New("invalid verifier results length")
	ErrZeroAddressNotAllowed                                    = errors.New("zero address not allowed")
	ErrInvalidMessageDestChainSelector                          = errors.New("invalid message dest chain selector")
	ErrInsufficientGasToCompleteTx                              = errors.New("insufficient gas to complete tx")
	ErrSkippedAlreadyExecutedMessage                            = errors.New("skipped already executed message")
	ErrRequiredCCVMissing                                       = errors.New("required ccv missing")
	ErrInvalidNumberOfTokens                                    = errors.New("invalid number of tokens")
	ErrInvalidOnRamp                                            = errors.New("invalid on ramp")
	ErrInvalidOffRamp                                           = errors.New("invalid off ramp")
	ErrInboundImplementationNotFound                            = errors.New("inbound implementation not found")
	ErrInvalidGasLimitOverride                                  = errors.New("invalid gas limit override")
	ErrInvalidOptionalThreshold                                 = errors.New("invalid optional threshold")
	ErrGasCannotBeZero                                          = errors.New("gas cannot be zero")
	ErrInvalidTransferFeeBps                                    = errors.New("invalid transfer fee bps")
	ErrInvalidTokenTransferFeeConfig                            = errors.New("invalid token transfer fee config")
	ErrCallerIsNotARampOnRouter                                 = errors.New("caller is not a ramp on router")
	ErrZeroAddressInvalid                                       = errors.New("zero address invalid")
	ErrNonExistentChain                                         = errors.New("non existent chain")
	ErrChainNotAllowed                                          = errors.New("chain not allowed")
	ErrChainAlreadyExists                                       = errors.New("chain already exists")
	ErrInvalidSourcePoolAddress                                 = errors.New("invalid source pool address")
	ErrInvalidToken                                             = errors.New("invalid token")
	ErrUnauthorized                                             = errors.New("unauthorized")
	ErrPoolAlreadyAdded                                         = errors.New("pool already added")
	ErrInvalidRemotePoolForChain                                = errors.New("invalid remote pool for chain")
	ErrInvalidRemoteChainDecimals                               = errors.New("invalid remote chain decimals")
	ErrOverflowDetected                                         = errors.New("overflow detected")
	ErrInvalidDecimalArgs                                       = errors.New("invalid decimal args")
	ErrBucketOverfilled                                         = errors.New("bucket overfilled")
	ErrTokenMaxCapacityExceeded                                 = errors.New("token max capacity exceeded")
	ErrTokenRateLimitReached                                    = errors.New("token rate limit reached")
	ErrTokenNotSupported                                        = errors.New("token not supported")
	ErrFeeTokenNotSupported                                     = errors.New("fee token not supported")
	ErrNoGasPriceAvailable                                      = errors.New("no gas price available")
	ErrInvalidDestBytesOverhead                                 = errors.New("invalid dest bytes overhead")
	ErrMessageGasLimitTooHigh                                   = errors.New("message gas limit too high")
	ErrMessageComputeUnitLimitTooHigh                           = errors.New("message compute unit limit too high")
	ErrDestinationChainNotEnabled                               = errors.New("destination chain not enabled")
	ErrInvalidExtraArgsData                                     = errors.New("invalid extra args data")
	ErrMessageFeeTooHigh                                        = errors.New("message fee too high")
	ErrInvalidStaticConfig                                      = errors.New("invalid static config")
	ErrMessageTooLarge                                          = errors.New("message too large")
	ErrUnsupportedNumberOfTokens                                = errors.New("unsupported number of tokens")
	ErrInvalidChainFamilySelector                               = errors.New("invalid chain family selector")
	ErrInvalidTokenReceiver                                     = errors.New("invalid token receiver")
	ErrTooManySVMExtraArgsAccounts                              = errors.New("too many svm extra args accounts")
	ErrInvalidSVMExtraArgsWritableBitmap                        = errors.New("invalid svm extra args writable bitmap")
	ErrTooManySuiExtraArgsReceiverObjectIds                     = errors.New("too many sui extra args receiver object ids")
	ErrTokenTransferConfigMustBeEnabled                         = errors.New("token transfer config must be enabled")
	ErrOnlyRegistryModuleOrOwner                                = errors.New("only registry module or owner")
	ErrOnlyAdministrator                                        = errors.New("only administrator")
	ErrOnlyPendingAdministrator                                 = errors.New("only pending administrator")
	ErrAlreadyRegistered                                        = errors.New("already registered")
	ErrZeroAddress                                              = errors.New("zero address")
	ErrInvalidTokenPoolToken                                    = errors.New("invalid token pool token")
)

// revertError pairs a CCIP error definition with its sentinel.
type revertError struct {
	def      *abi.Error
	sentinel error
}

var revertErrors = map[abi.Selector]revertError{
	errInvalidDataLength2.Selector():                                       {errInvalidDataLength2, ErrInvalidDataLength},
	errInvalidExtraArgsTag2.Selector():                                     {errInvalidExtraArgsTag2, ErrInvalidExtraArgsTag},
	errInvalidAddressLength.Selector():                                     {errInvalidAddressLength, ErrInvalidAddressLength},
	errCCVArrayLengthMismatch.Selector():                                   {errCCVArrayLengthMismatch, ErrCCVArrayLengthMismatch},
	errInvalidDataLength1.Selector():                                       {errInvalidDataLength1, ErrInvalidDataLength},
	errInvalidEncodingVersion.Selector():                                   {errInvalidEncodingVersion, ErrInvalidEncodingVersion},
	errInvalidRequestedFinality.Selector():                                 {errInvalidRequestedFinality, ErrInvalidRequestedFinality},
	errRequestedFinalityCanOnlyHaveOneMode.Selector():                      {errRequestedFinalityCanOnlyHaveOneMode, ErrRequestedFinalityCanOnlyHaveOneMode},
	errInvalidEVMAddress.Selector():                                        {errInvalidEVMAddress, ErrInvalidEVMAddress},
	errInvalid32ByteAddress.Selector():                                     {errInvalid32ByteAddress, ErrInvalid32ByteAddress},
	errInvalidTVMAddress.Selector():                                        {errInvalidTVMAddress, ErrInvalidTVMAddress},
	errUnsupportedDestinationChain.Selector():                              {errUnsupportedDestinationChain, ErrUnsupportedDestinationChain},
	errInsufficientFeeTokenAmount.Selector():                               {errInsufficientFeeTokenAmount, ErrInsufficientFeeTokenAmount},
	errInvalidMsgValue.Selector():                                          {errInvalidMsgValue, ErrInvalidMsgValue},
	errOnlyOffRamp.Selector():                                              {errOnlyOffRamp, ErrOnlyOffRamp},
	errFailedToSendValue.Selector():                                        {errFailedToSendValue, ErrFailedToSendValue},
	errInvalidRecipientAddress.Selector():                                  {errInvalidRecipientAddress, ErrInvalidRecipientAddress},
	errOffRampMismatch.Selector():                                          {errOffRampMismatch, ErrOffRampMismatch},
	errBadARMSignal.Selector():                                             {errBadARMSignal, ErrBadARMSignal},
	errCannotSendZeroTokens.Selector():                                     {errCannotSendZeroTokens, ErrCannotSendZeroTokens},
	errDestinationChainNotSupportedByCCV.Selector():                        {errDestinationChainNotSupportedByCCV, ErrDestinationChainNotSupportedByCCV},
	errUnsupportedToken.Selector():                                         {errUnsupportedToken, ErrUnsupportedToken},
	errCanOnlySendOneTokenPerMessage.Selector():                            {errCanOnlySendOneTokenPerMessage, ErrCanOnlySendOneTokenPerMessage},
	errMustBeCalledByRouter.Selector():                                     {errMustBeCalledByRouter, ErrMustBeCalledByRouter},
	errRouterMustSetOriginalSender.Selector():                              {errRouterMustSetOriginalSender, ErrRouterMustSetOriginalSender},
	errInvalidConfig.Selector():                                            {errInvalidConfig, ErrInvalidConfig},
	errCursedByRMN1.Selector():                                             {errCursedByRMN1, ErrCursedByRMN},
	errGetSupportedTokensFunctionalityRemovedCheckAdminRegistry.Selector(): {errGetSupportedTokensFunctionalityRemovedCheckAdminRegistry, ErrGetSupportedTokensFunctionalityRemovedCheckAdminRegistry},
	errInvalidDestChainConfig.Selector():                                   {errInvalidDestChainConfig, ErrInvalidDestChainConfig},
	errReentrancyGuardReentrantCall.Selector():                             {errReentrancyGuardReentrantCall, ErrReentrancyGuardReentrantCall},
	errDestinationChainNotSupported.Selector():                             {errDestinationChainNotSupported, ErrDestinationChainNotSupported},
	errInvalidDestChainAddress.Selector():                                  {errInvalidDestChainAddress, ErrInvalidDestChainAddress},
	errFTFNotSupportedOnPoolV1.Selector():                                  {errFTFNotSupportedOnPoolV1, ErrFTFNotSupportedOnPoolV1},
	errTokenArgsNotSupportedOnPoolV1.Selector():                            {errTokenArgsNotSupportedOnPoolV1, ErrTokenArgsNotSupportedOnPoolV1},
	errTokenReceiverNotAllowed.Selector():                                  {errTokenReceiverNotAllowed, ErrTokenReceiverNotAllowed},
	errSourceTokenDataTooLarge3.Selector():                                 {errSourceTokenDataTooLarge3, ErrSourceTokenDataTooLarge},
	errFeeExceedsMaxAllowed.Selector():                                     {errFeeExceedsMaxAllowed, ErrFeeExceedsMaxAllowed},
	errZeroChainSelectorNotAllowed.Selector():                              {errZeroChainSelectorNotAllowed, ErrZeroChainSelectorNotAllowed},
	errNoStateProgressMade.Selector():                                      {errNoStateProgressMade, ErrNoStateProgressMade},
	errOptionalCCVQuorumNotReached.Selector():                              {errOptionalCCVQuorumNotReached, ErrOptionalCCVQuorumNotReached},
	errSourceChainNotEnabled.Selector():                                    {errSourceChainNotEnabled, ErrSourceChainNotEnabled},
	errCanOnlySelfCall.Selector():                                          {errCanOnlySelfCall, ErrCanOnlySelfCall},
	errReceiverError.Selector():                                            {errReceiverError, ErrReceiverError},
	errTokenHandlingError.Selector():                                       {errTokenHandlingError, ErrTokenHandlingError},
	errNotACompatiblePool.Selector():                                       {errNotACompatiblePool, ErrNotACompatiblePool},
	errInvalidVerifierResultsLength.Selector():                             {errInvalidVerifierResultsLength, ErrInvalidVerifierResultsLength},
	errZeroAddressNotAllowed.Selector():                                    {errZeroAddressNotAllowed, ErrZeroAddressNotAllowed},
	errInvalidMessageDestChainSelector.Selector():                          {errInvalidMessageDestChainSelector, ErrInvalidMessageDestChainSelector},
	errInsufficientGasToCompleteTx.Selector():                              {errInsufficientGasToCompleteTx, ErrInsufficientGasToCompleteTx},
	errSkippedAlreadyExecutedMessage.Selector():                            {errSkippedAlreadyExecutedMessage, ErrSkippedAlreadyExecutedMessage},
	errRequiredCCVMissing.Selector():                                       {errRequiredCCVMissing, ErrRequiredCCVMissing},
	errInvalidNumberOfTokens.Selector():                                    {errInvalidNumberOfTokens, ErrInvalidNumberOfTokens},
	errInvalidOnRamp.Selector():                                            {errInvalidOnRamp, ErrInvalidOnRamp},
	errInvalidOffRamp.Selector():                                           {errInvalidOffRamp, ErrInvalidOffRamp},
	errInboundImplementationNotFound.Selector():                            {errInboundImplementationNotFound, ErrInboundImplementationNotFound},
	errInvalidGasLimitOverride.Selector():                                  {errInvalidGasLimitOverride, ErrInvalidGasLimitOverride},
	errInvalidOptionalThreshold.Selector():                                 {errInvalidOptionalThreshold, ErrInvalidOptionalThreshold},
	errGasCannotBeZero.Selector():                                          {errGasCannotBeZero, ErrGasCannotBeZero},
	errInvalidTransferFeeBps.Selector():                                    {errInvalidTransferFeeBps, ErrInvalidTransferFeeBps},
	errInvalidTokenTransferFeeConfig.Selector():                            {errInvalidTokenTransferFeeConfig, ErrInvalidTokenTransferFeeConfig},
	errCallerIsNotARampOnRouter.Selector():                                 {errCallerIsNotARampOnRouter, ErrCallerIsNotARampOnRouter},
	errZeroAddressInvalid.Selector():                                       {errZeroAddressInvalid, ErrZeroAddressInvalid},
	errNonExistentChain.Selector():                                         {errNonExistentChain, ErrNonExistentChain},
	errChainNotAllowed.Selector():                                          {errChainNotAllowed, ErrChainNotAllowed},
	errCursedByRMN0.Selector():                                             {errCursedByRMN0, ErrCursedByRMN},
	errChainAlreadyExists.Selector():                                       {errChainAlreadyExists, ErrChainAlreadyExists},
	errInvalidSourcePoolAddress.Selector():                                 {errInvalidSourcePoolAddress, ErrInvalidSourcePoolAddress},
	errInvalidToken.Selector():                                             {errInvalidToken, ErrInvalidToken},
	errUnauthorized.Selector():                                             {errUnauthorized, ErrUnauthorized},
	errPoolAlreadyAdded.Selector():                                         {errPoolAlreadyAdded, ErrPoolAlreadyAdded},
	errInvalidRemotePoolForChain.Selector():                                {errInvalidRemotePoolForChain, ErrInvalidRemotePoolForChain},
	errInvalidRemoteChainDecimals.Selector():                               {errInvalidRemoteChainDecimals, ErrInvalidRemoteChainDecimals},
	errOverflowDetected.Selector():                                         {errOverflowDetected, ErrOverflowDetected},
	errInvalidDecimalArgs.Selector():                                       {errInvalidDecimalArgs, ErrInvalidDecimalArgs},
	errBucketOverfilled.Selector():                                         {errBucketOverfilled, ErrBucketOverfilled},
	errTokenMaxCapacityExceeded.Selector():                                 {errTokenMaxCapacityExceeded, ErrTokenMaxCapacityExceeded},
	errTokenRateLimitReached.Selector():                                    {errTokenRateLimitReached, ErrTokenRateLimitReached},
	errTokenNotSupported.Selector():                                        {errTokenNotSupported, ErrTokenNotSupported},
	errFeeTokenNotSupported.Selector():                                     {errFeeTokenNotSupported, ErrFeeTokenNotSupported},
	errNoGasPriceAvailable.Selector():                                      {errNoGasPriceAvailable, ErrNoGasPriceAvailable},
	errInvalidDestBytesOverhead.Selector():                                 {errInvalidDestBytesOverhead, ErrInvalidDestBytesOverhead},
	errMessageGasLimitTooHigh.Selector():                                   {errMessageGasLimitTooHigh, ErrMessageGasLimitTooHigh},
	errMessageComputeUnitLimitTooHigh.Selector():                           {errMessageComputeUnitLimitTooHigh, ErrMessageComputeUnitLimitTooHigh},
	errDestinationChainNotEnabled.Selector():                               {errDestinationChainNotEnabled, ErrDestinationChainNotEnabled},
	errInvalidExtraArgsTag0.Selector():                                     {errInvalidExtraArgsTag0, ErrInvalidExtraArgsTag},
	errInvalidExtraArgsData.Selector():                                     {errInvalidExtraArgsData, ErrInvalidExtraArgsData},
	errSourceTokenDataTooLarge1.Selector():                                 {errSourceTokenDataTooLarge1, ErrSourceTokenDataTooLarge},
	errMessageFeeTooHigh.Selector():                                        {errMessageFeeTooHigh, ErrMessageFeeTooHigh},
	errInvalidStaticConfig.Selector():                                      {errInvalidStaticConfig, ErrInvalidStaticConfig},
	errMessageTooLarge.Selector():                                          {errMessageTooLarge, ErrMessageTooLarge},
	errUnsupportedNumberOfTokens.Selector():                                {errUnsupportedNumberOfTokens, ErrUnsupportedNumberOfTokens},
	errInvalidChainFamilySelector.Selector():                               {errInvalidChainFamilySelector, ErrInvalidChainFamilySelector},
	errInvalidTokenReceiver.Selector():                                     {errInvalidTokenReceiver, ErrInvalidTokenReceiver},
	errTooManySVMExtraArgsAccounts.Selector():                              {errTooManySVMExtraArgsAccounts, ErrTooManySVMExtraArgsAccounts},
	errInvalidSVMExtraArgsWritableBitmap.Selector():                        {errInvalidSVMExtraArgsWritableBitmap, ErrInvalidSVMExtraArgsWritableBitmap},
	errTooManySuiExtraArgsReceiverObjectIds.Selector():                     {errTooManySuiExtraArgsReceiverObjectIds, ErrTooManySuiExtraArgsReceiverObjectIds},
	errTokenTransferConfigMustBeEnabled.Selector():                         {errTokenTransferConfigMustBeEnabled, ErrTokenTransferConfigMustBeEnabled},
	errOnlyRegistryModuleOrOwner.Selector():                                {errOnlyRegistryModuleOrOwner, ErrOnlyRegistryModuleOrOwner},
	errOnlyAdministrator.Selector():                                        {errOnlyAdministrator, ErrOnlyAdministrator},
	errOnlyPendingAdministrator.Selector():                                 {errOnlyPendingAdministrator, ErrOnlyPendingAdministrator},
	errAlreadyRegistered.Selector():                                        {errAlreadyRegistered, ErrAlreadyRegistered},
	errZeroAddress.Selector():                                              {errZeroAddress, ErrZeroAddress},
	errInvalidTokenPoolToken.Selector():                                    {errInvalidTokenPoolToken, ErrInvalidTokenPoolToken},
}

// DecodeError maps a CCIP custom error to its sentinel with the decoded arguments, else ErrUnknown with the reason or raw data.
func DecodeError(data []byte) error {
	if len(data) < 4 {
		return fmt.Errorf("%w: %s", ErrUnknown, abi.TruncateRevertData(data))
	}
	if e, ok := revertErrors[abi.Selector(data[:4])]; ok {
		args, err := e.def.Decode(data)
		if err != nil || len(args) == 0 {
			return e.sentinel
		}
		return fmt.Errorf("%w: %v", e.sentinel, args)
	}

	reason, err := abi.DecodeRevert(data)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrUnknown, abi.TruncateRevertData(data))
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
