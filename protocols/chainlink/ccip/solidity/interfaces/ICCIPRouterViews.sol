// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

/// @notice Repo-authored ABI of the Router 1.2.0 views and events the SDK calls that IRouter and IRouterClient leave out.
/// @dev Written from chainlink-ccip contracts-ccip-v2.0.0 chains/evm/contracts/Router.sol (BUSL-1.1, not vendored).
interface ICCIPRouterViews {
  struct OffRamp {
    uint64 sourceChainSelector;
    address offRamp;
  }

  error FailedToSendValue();
  error InvalidRecipientAddress(address to);
  error OffRampMismatch(uint64 chainSelector, address offRamp);
  error BadARMSignal();

  event MessageExecuted(bytes32 messageId, uint64 sourceChainSelector, address offRamp, bytes32 calldataHash);

  function getWrappedNative() external view returns (address);

  function getArmProxy() external view returns (address);

  function getOffRamps() external view returns (OffRamp[] memory);

  function typeAndVersion() external view returns (string memory);
}
