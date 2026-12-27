// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

/// @notice Repo-authored ABI of the OnRamp 2.0.0 views, event and errors the SDK uses.
/// @dev Written from chainlink-ccip contracts-ccip-v2.0.0 chains/evm/contracts/onRamp/OnRamp.sol (BUSL-1.1, not vendored).
interface IOnRampV2 {
  struct StaticConfig {
    uint64 chainSelector;
    address rmnRemote;
    uint32 maxUSDCentsPerMessage;
    address tokenAdminRegistry;
  }

  struct DynamicConfig {
    address feeQuoter;
    bool reentrancyGuardEntered;
    address feeAggregator;
  }

  struct DestChainConfig {
    address router;
    uint64 messageNumber;
    uint8 addressBytesLength;
    bool tokenReceiverAllowed;
    uint16 messageNetworkFeeUSDCents;
    uint16 tokenNetworkFeeUSDCents;
    uint32 baseExecutionGasCost;
    address defaultExecutor;
    address[] laneMandatedCCVs;
    address[] defaultCCVs;
    bytes offRamp;
  }

  struct Receipt {
    address issuer;
    uint32 destGasLimit;
    uint32 destBytesOverhead;
    uint256 feeTokenAmount;
    bytes extraArgs;
  }

  error CannotSendZeroTokens();
  error DestinationChainNotSupportedByCCV(address ccvAddress, uint64 destChainSelector);
  error UnsupportedToken(address token);
  error CanOnlySendOneTokenPerMessage();
  error MustBeCalledByRouter();
  error RouterMustSetOriginalSender();
  error InvalidConfig();
  error CursedByRMN(uint64 destChainSelector);
  error GetSupportedTokensFunctionalityRemovedCheckAdminRegistry();
  error InvalidDestChainConfig(uint64 destChainSelector);
  error ReentrancyGuardReentrantCall();
  error DestinationChainNotSupported(uint64 destChainSelector);
  error InvalidDestChainAddress(bytes destChainAddress);
  error FTFNotSupportedOnPoolV1();
  error TokenArgsNotSupportedOnPoolV1();
  error InsufficientFeeTokenAmount();
  error TokenReceiverNotAllowed(uint64 destChainSelector);
  error SourceTokenDataTooLarge(address token, uint256 actualLength, uint32 maxLength);
  error FeeExceedsMaxAllowed(uint256 feeUSDCents, uint32 maxUSDCentsPerMessage);

  event CCIPMessageSent(
    uint64 indexed destChainSelector,
    address indexed sender,
    bytes32 indexed messageId,
    address feeToken,
    uint256 tokenAmountBeforeTokenPoolFees,
    bytes encodedMessage,
    Receipt[] receipts,
    bytes[] verifierBlobs
  );

  function getExpectedNextMessageNumber(uint64 destChainSelector) external view returns (uint64);

  function getStaticConfig() external view returns (StaticConfig memory);

  function getDynamicConfig() external view returns (DynamicConfig memory);

  function getDestChainConfig(uint64 destChainSelector) external view returns (DestChainConfig memory);

  function getAllDestChainConfigs() external view returns (uint64[] memory, DestChainConfig[] memory);

  function getPoolBySourceToken(uint64 destChainSelector, address sourceToken) external view returns (address);

  function typeAndVersion() external view returns (string memory);
}
