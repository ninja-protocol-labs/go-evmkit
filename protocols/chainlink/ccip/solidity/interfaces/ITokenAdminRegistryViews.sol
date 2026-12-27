// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

/// @notice Repo-authored ABI of the TokenAdminRegistry 1.5.0 views the SDK reads beyond ITokenAdminRegistry.
/// @dev Written from chainlink-ccip contracts-ccip-v2.0.0 chains/evm/contracts/tokenAdminRegistry/TokenAdminRegistry.sol (BUSL-1.1, not vendored).
interface ITokenAdminRegistryViews {
  struct TokenConfig {
    address administrator;
    address pendingAdministrator;
    address tokenPool;
  }

  function getPools(address[] calldata tokens) external view returns (address[] memory);

  function getTokenConfig(address token) external view returns (TokenConfig memory);

  function getAllConfiguredTokens(uint64 startIndex, uint64 maxCount) external view returns (address[] memory tokens);

  function isAdministrator(address localToken, address administrator) external view returns (bool);

  function typeAndVersion() external view returns (string memory);
}
