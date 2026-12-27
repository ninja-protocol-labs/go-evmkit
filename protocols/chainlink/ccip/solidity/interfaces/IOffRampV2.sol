// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

/// @notice Repo-authored ABI of the OffRamp 2.0.0 views, manual execution, event and errors the SDK uses.
/// @dev Written from chainlink-ccip contracts-ccip-v2.0.0 chains/evm/contracts/offRamp/OffRamp.sol (BUSL-1.1, not vendored).
interface IOffRampV2 {
  struct StaticConfig {
    uint64 localChainSelector;
    uint16 gasForCallExactCheck;
    address rmnRemote;
    address tokenAdminRegistry;
    uint32 maxGasBufferToUpdateState;
  }

  struct SourceChainConfig {
    address router;
    bool isEnabled;
    bytes[] onRamps;
    address[] defaultCCVs;
    address[] laneMandatedCCVs;
  }

  error ZeroChainSelectorNotAllowed();
  error NoStateProgressMade(bytes32 messageId, bytes err);
  error OptionalCCVQuorumNotReached(uint256 wanted, uint256 got);
  error SourceChainNotEnabled(uint64 sourceChainSelector);
  error CanOnlySelfCall();
  error ReceiverError(bytes err);
  error TokenHandlingError(address target, bytes err);
  error CursedByRMN(uint64 sourceChainSelector);
  error NotACompatiblePool(address notPool);
  error InvalidVerifierResultsLength(uint256 expected, uint256 got);
  error ZeroAddressNotAllowed();
  error InvalidMessageDestChainSelector(uint64 messageDestChainSelector);
  error InsufficientGasToCompleteTx(bytes4 err);
  error SkippedAlreadyExecutedMessage(bytes32 messageId, uint64 sourceChainSelector, uint64 messageNumber);
  error ReentrancyGuardReentrantCall();
  error RequiredCCVMissing(address requiredCCV);
  error InvalidNumberOfTokens(uint256 numTokens);
  error InvalidOnRamp(bytes got);
  error InvalidOffRamp(address expected, bytes got);
  error InboundImplementationNotFound(address ccvAddress, bytes verifierResults);
  error InvalidGasLimitOverride(uint32 messageGasLimit, uint32 gasLimitOverride);
  error InvalidOptionalThreshold(uint8 wanted, uint256 got);
  error GasCannotBeZero();

  event ExecutionStateChanged(
    uint64 indexed sourceChainSelector,
    uint64 indexed messageNumber,
    bytes32 indexed messageId,
    uint8 state,
    bytes returnData
  );

  function getExecutionState(bytes32 messageId) external view returns (uint8);

  function execute(
    bytes calldata encodedMessage,
    address[] calldata ccvs,
    bytes[] calldata verifierResults,
    uint32 gasLimitOverride
  ) external;

  function getCCVsForMessage(bytes calldata encodedMessage)
    external
    view
    returns (address[] memory requiredCCVs, address[] memory optionalCCVs, uint8 threshold);

  function getStaticConfig() external view returns (StaticConfig memory);

  function getSourceChainConfig(uint64 sourceChainSelector) external view returns (SourceChainConfig memory);

  function typeAndVersion() external view returns (string memory);
}
