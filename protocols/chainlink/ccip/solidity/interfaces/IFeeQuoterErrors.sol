// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

/// @notice Repo-authored list of the FeeQuoter 2.0.0 and TokenAdminRegistry 1.5.0 errors a ccipSend or getFee can surface.
/// @dev Written from chainlink-ccip contracts-ccip-v2.0.0 chains/evm/contracts/FeeQuoter.sol and tokenAdminRegistry/TokenAdminRegistry.sol (BUSL-1.1, not vendored).
interface IFeeQuoterErrors {
  error TokenNotSupported(address token);
  error FeeTokenNotSupported(address token);
  error NoGasPriceAvailable(uint64 destChainSelector);
  error InvalidDestBytesOverhead(address token, uint32 destBytesOverhead);
  error MessageGasLimitTooHigh();
  error MessageComputeUnitLimitTooHigh();
  error DestinationChainNotEnabled(uint64 destChainSelector);
  error InvalidExtraArgsTag();
  error InvalidExtraArgsData();
  error SourceTokenDataTooLarge(address token);
  error InvalidDestChainConfig(uint64 destChainSelector);
  error MessageFeeTooHigh(uint256 msgFeeJuels, uint256 maxFeeJuelsPerMsg);
  error InvalidStaticConfig();
  error MessageTooLarge(uint256 maxSize, uint256 actualSize);
  error UnsupportedNumberOfTokens(uint256 numberOfTokens, uint256 maxNumberOfTokensPerMsg);
  error InvalidChainFamilySelector(bytes4 chainFamilySelector);
  error InvalidTokenReceiver();
  error TooManySVMExtraArgsAccounts(uint256 numAccounts, uint256 maxAccounts);
  error InvalidSVMExtraArgsWritableBitmap(uint64 accountIsWritableBitmap, uint256 numAccounts);
  error TooManySuiExtraArgsReceiverObjectIds(uint256 numReceiverObjectIds, uint256 maxReceiverObjectIds);
  error TokenTransferConfigMustBeEnabled(uint64 destChainSelector, address token);
  error OnlyRegistryModuleOrOwner(address sender);
  error OnlyAdministrator(address sender, address token);
  error OnlyPendingAdministrator(address sender, address token);
  error AlreadyRegistered(address token);
  error ZeroAddress();
  error InvalidTokenPoolToken(address token);
}
