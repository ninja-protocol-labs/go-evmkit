// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

/// @notice Repo-authored ABI of the token pool views the SDK reads, for 2.0.0 pools and the 1.5.x pools still on 2.0 lanes.
/// @dev Written from chainlink-ccip contracts-ccip-v2.0.0 chains/evm/contracts/pools/TokenPool.sol and libraries/RateLimiter.sol (BUSL-1.1, not vendored); the v1 rate limiter views follow TokenPool 1.5.1.
interface ITokenPoolViews {
  struct TokenBucket {
    uint128 tokens;
    uint32 lastUpdated;
    bool isEnabled;
    uint128 capacity;
    uint128 rate;
  }

  struct TokenTransferFeeConfig {
    uint32 destGasOverhead;
    uint32 destBytesOverhead;
    uint32 finalityFeeUSDCents;
    uint32 fastFinalityFeeUSDCents;
    uint16 finalityTransferFeeBps;
    uint16 fastFinalityTransferFeeBps;
    bool isEnabled;
  }

  error InvalidTransferFeeBps(uint256 bps);
  error InvalidTokenTransferFeeConfig(uint64 destChainSelector);
  error CallerIsNotARampOnRouter(address caller);
  error ZeroAddressInvalid();
  error NonExistentChain(uint64 remoteChainSelector);
  error ChainNotAllowed(uint64 remoteChainSelector);
  error CursedByRMN();
  error ChainAlreadyExists(uint64 chainSelector);
  error InvalidSourcePoolAddress(bytes sourcePoolAddress);
  error InvalidToken(address token);
  error Unauthorized(address caller);
  error PoolAlreadyAdded(uint64 remoteChainSelector, bytes remotePoolAddress);
  error InvalidRemotePoolForChain(uint64 remoteChainSelector, bytes remotePoolAddress);
  error InvalidRemoteChainDecimals(bytes sourcePoolData);
  error OverflowDetected(uint8 remoteDecimals, uint8 localDecimals, uint256 remoteAmount);
  error InvalidDecimalArgs(uint8 expected, uint8 actual);
  error BucketOverfilled();
  error TokenMaxCapacityExceeded(uint256 capacity, uint256 requested, address tokenAddress);
  error TokenRateLimitReached(uint256 minWaitInSeconds, uint256 available, address tokenAddress);

  function typeAndVersion() external view returns (string memory);

  function getToken() external view returns (address);

  function getTokenDecimals() external view returns (uint8);

  function isSupportedToken(address token) external view returns (bool);

  function isSupportedChain(uint64 remoteChainSelector) external view returns (bool);

  function getSupportedChains() external view returns (uint64[] memory);

  function getRemoteToken(uint64 remoteChainSelector) external view returns (bytes memory);

  function getRemotePools(uint64 remoteChainSelector) external view returns (bytes[] memory);

  function getAllowedFinalityConfig() external view returns (bytes4);

  function getCurrentRateLimiterState(uint64 remoteChainSelector, bool fastFinality)
    external
    view
    returns (TokenBucket memory outboundRateLimiterState, TokenBucket memory inboundRateLimiterState);

  function getTokenTransferFeeConfig(
    address localToken,
    uint64 destChainSelector,
    bytes4 requestedFinalityConfig,
    bytes calldata tokenArgs
  ) external view returns (TokenTransferFeeConfig memory);

  function getCurrentOutboundRateLimiterState(uint64 remoteChainSelector) external view returns (TokenBucket memory);

  function getCurrentInboundRateLimiterState(uint64 remoteChainSelector) external view returns (TokenBucket memory);
}
