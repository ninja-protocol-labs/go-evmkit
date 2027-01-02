// SPDX-License-Identifier: BUSL-1.1
pragma solidity ^0.8.20;

/* ========== IMPORTS ========== */

import {
    AccessControlEnumerableUpgradeable
} from "../lib/openzeppelin-contracts-upgradeable/contracts/access/extensions/AccessControlEnumerableUpgradeable.sol";
import {ReentrancyGuardUpgradeable} from "../lib/openzeppelin-contracts-upgradeable/contracts/utils/ReentrancyGuardUpgradeable.sol";
import {Initializable} from "../lib/openzeppelin-contracts-upgradeable/contracts/proxy/utils/Initializable.sol";
import {EnumerableSet} from "../lib/openzeppelin-contracts/contracts/utils/structs/EnumerableSet.sol";
import {Math} from "../lib/openzeppelin-contracts/contracts/utils/math/Math.sol";

import {IValidatorManager} from "./interfaces/IValidatorManager.sol";
import {InvalidAddress, InvalidAmount, UnrecognizedOperationType} from "./Errors.sol";
import {IStakingManager} from "./interfaces/IStakingManager.sol";
import {IPauserRegistry} from "./interfaces/IPauserRegistry.sol";
import {IStakingAccountant} from "./interfaces/IStakingAccountant.sol";
import {IInstantUnstakePool} from "./interfaces/IInstantUnstakePool.sol";
import {IRewardShareTracker} from "./interfaces/IRewardShareTracker.sol";
import {IOracleManager} from "./interfaces/IOracleManager.sol";
import {IKHYPEToken} from "./interfaces/IKHYPE.sol";

/* ========== CUSTOM ERRORS ========== */

error AmountExceedsUint64();

/**
 * @title StakingManagerStorage
 * @notice Storage layout contract for StakingManager - maintains exact v1 compatibility
 * @dev CRITICAL: Storage slot order must NEVER change for upgrade safety
 * @dev New variables must ONLY be added at the end, after existing slots
 *
 * Storage Layout:
 * - OpenZeppelin upgradeable contracts use EIP-7201 namespaced storage
 *   (not sequential slots), so they do not occupy slots 0+.
 * - StakingManager's own state variables start at slot 0.
 */
abstract contract StakingManagerStorage is
    Initializable,
    AccessControlEnumerableUpgradeable,
    ReentrancyGuardUpgradeable
{
    using EnumerableSet for EnumerableSet.AddressSet;

    /* ========== CONSTANTS (no storage slots) ========== */

    address public constant L1_HYPE_CONTRACT = 0x2222222222222222222222222222222222222222;
    uint256 public constant BASIS_POINTS = 10000;

    bytes32 public constant OPERATOR_ROLE = keccak256("OPERATOR_ROLE");
    bytes32 public constant MANAGER_ROLE = keccak256("MANAGER_ROLE");
    bytes32 public constant TREASURY_ROLE = keccak256("TREASURY_ROLE");
    bytes32 public constant SENTINEL_ROLE = keccak256("SENTINEL_ROLE");

    /* ========== V1 STORAGE - DO NOT MODIFY ORDER ========== */

    // Slot 0: validatorManager (address = 20 bytes)
    IValidatorManager public validatorManager;

    // Slot 1: pauserRegistry (address = 20 bytes)
    IPauserRegistry public pauserRegistry;

    // Slot 2: stakingAccountant (address = 20 bytes)
    IStakingAccountant public stakingAccountant;

    // Slot 3: tokenAddress (address = 20 bytes)
    IKHYPEToken public tokenAddress;

    // Slot 4: treasury (address = 20 bytes) + HYPE_TOKEN_ID (uint64 = 8 bytes) — packed
    address public treasury;
    uint64 public HYPE_TOKEN_ID;

    // Slot 5: totalStaked (uint256 = 32 bytes)
    uint256 public totalStaked;

    // Slot 6: totalClaimed (uint256 = 32 bytes)
    uint256 public totalClaimed;

    // Slot 7: totalQueuedWithdrawals (uint256 = 32 bytes)
    uint256 public totalQueuedWithdrawals;

    // Slot 8: hypeBuffer (uint256 = 32 bytes)
    uint256 public hypeBuffer;

    // Slot 9: targetBuffer (uint256 = 32 bytes)
    uint256 public targetBuffer;

    // Slot 10: stakingLimit (uint256 = 32 bytes)
    uint256 public stakingLimit;

    // Slot 11: minStakeAmount (uint256 = 32 bytes)
    uint256 public minStakeAmount;

    // Slot 12: minWithdrawalAmount (uint256 = 32 bytes)
    uint256 public minWithdrawalAmount;

    // Slot 13: maxStakeAmount (uint256 = 32 bytes)
    uint256 public maxStakeAmount;

    // Slot 14: withdrawalDelay (uint256 = 32 bytes)
    uint256 public withdrawalDelay;

    // Slot 15: unstakeFeeRate (uint256 = 32 bytes)
    uint256 public unstakeFeeRate;

    // Slot 16: stakingPaused + withdrawalPaused + whitelistEnabled (packed bools)
    bool public stakingPaused;
    bool public withdrawalPaused;
    bool public whitelistEnabled;

    // Slot 17: nextWithdrawalId mapping
    mapping(address => uint256) public nextWithdrawalId;

    // Slot 18: _withdrawalRequests mapping
    mapping(address => mapping(uint256 => IStakingManager.WithdrawalRequest)) internal _withdrawalRequests;

    // Slot 19-20: _whitelist EnumerableSet (occupies 2 slots internally)
    EnumerableSet.AddressSet internal _whitelist;

    // Slot 21: _pendingWithdrawals dynamic array
    IStakingManager.L1Operation[] internal _pendingWithdrawals;

    // Slot 22: _pendingDeposits dynamic array
    IStakingManager.L1Operation[] internal _pendingDeposits;

    // Slot 23: _withdrawalProcessingIndex
    uint256 internal _withdrawalProcessingIndex;

    // Slot 24: _depositProcessingIndex
    uint256 internal _depositProcessingIndex;

    // Slot 25: _cancelledWithdrawalAmount
    uint256 internal _cancelledWithdrawalAmount;

    /* ========== V1.1 STORAGE - INSTANT UNSTAKE ========== */

    // Slot 26: quickWithdrawalDelay (uint256 = 32 bytes)
    uint256 public quickWithdrawalDelay;

    // Slot 27: instantUnstakePool (address = 20 bytes)
    IInstantUnstakePool public instantUnstakePool;

    /* ========== V2.0 STORAGE - KIP-2 ========== */

    // Slot 28: rewardShareTracker (address = 20 bytes)
    IRewardShareTracker public rewardShareTracker;

    // Slot 29: oracleManager (address = 20 bytes)
    IOracleManager public oracleManager;

    /* ========== MODIFIERS ========== */

    modifier onlyOracleManager() {
        require(msg.sender == address(oracleManager), "Only OracleManager");
        _;
    }

    /* ========== INTERNAL UTILITIES ========== */

    /**
     * @notice Converts amount from 18 decimals to 8 decimals for L1 operations
     * @param amount Amount in 18 decimals
     * @param roundUp Whether to round up (for withdrawals) or down (for deposits)
     * @return truncatedAmount Amount in 8 decimals
     */
    function _convertTo8Decimals(uint256 amount, bool roundUp) internal pure returns (uint256 truncatedAmount) {
        truncatedAmount = amount / 1e10;

        // For withdrawals, round up to ensure users get at least the requested amount
        if (roundUp && amount % 1e10 > 0) {
            truncatedAmount += 1;
        }

        // Add check for uint64 overflow
        if (truncatedAmount > type(uint64).max) revert AmountExceedsUint64();

        return truncatedAmount;
    }

    /**
     * @notice Internal function to withdraw from validator
     * @param validator Validator address
     * @param amount Amount to withdraw (in 18 decimals)
     * @param operationType Type of operation (UserWithdrawal or RebalanceWithdrawal)
     * @return bufferUsed Amount fulfilled from buffer
     * @return validatorUsed Amount to be withdrawn from validator
     */
    function _withdrawFromValidator(address validator, uint256 amount, IStakingManager.OperationType operationType)
        internal
        returns (uint256 bufferUsed, uint256 validatorUsed)
    {
        if (validator == address(0)) revert InvalidAddress();
        if (amount == 0) revert InvalidAmount();

        // Initialize return values
        bufferUsed = 0;
        validatorUsed = 0;

        // For user withdrawals, try to fulfill from buffer first
        if (operationType == IStakingManager.OperationType.UserWithdrawal) {
            // Buffer handling uses 18 decimal precision
            bufferUsed = Math.min(amount, hypeBuffer);

            if (bufferUsed > 0) {
                unchecked {
                    hypeBuffer -= bufferUsed; // Safe: bufferUsed <= hypeBuffer
                    amount -= bufferUsed; // Safe: bufferUsed <= amount
                }
                emit IStakingManager.BufferDecreased(bufferUsed, hypeBuffer);
            }

            // If fully fulfilled from buffer, return
            if (amount == 0) {
                return (bufferUsed, 0);
            }
        } else if (operationType == IStakingManager.OperationType.RebalanceWithdrawal) {
            // For rebalance withdrawals, skip buffer and withdraw directly from validator
        } else {
            revert UnrecognizedOperationType();
        }

        // Convert to 8 decimals, rounding up for withdrawals
        uint256 truncatedAmount = _convertTo8Decimals(amount, true);

        // Queue the withdrawal operation
        _queueL1Operation(validator, truncatedAmount, operationType);

        emit IStakingManager.ValidatorWithdrawal(address(this), validator, amount);

        validatorUsed = amount;
        return (bufferUsed, validatorUsed);
    }

    /**
     * @notice Queue an L1 operation (deposit or withdrawal)
     * @param validator Validator address for the operation
     * @param amount Amount in 8 decimals
     * @param operationType Type of operation
     * @dev Aggregates with existing operations for the same validator/type
     */
    function _queueL1Operation(address validator, uint256 amount, IStakingManager.OperationType operationType)
        internal
    {
        bool isWithdrawal = operationType == IStakingManager.OperationType.UserWithdrawal
            || operationType == IStakingManager.OperationType.RebalanceWithdrawal;

        IStakingManager.L1Operation[] storage queue = isWithdrawal ? _pendingWithdrawals : _pendingDeposits;
        uint256 startIndex = isWithdrawal ? _withdrawalProcessingIndex : _depositProcessingIndex;

        // Try to aggregate with existing operation
        for (uint256 i = startIndex; i < queue.length; i++) {
            if (queue[i].validator == validator && queue[i].operationType == operationType) {
                queue[i].amount += amount;
                if (queue[i].amount > type(uint64).max) {
                    revert AmountExceedsUint64();
                }
                emit IStakingManager.L1OperationAggregated(
                    address(this), validator, amount, queue[i].amount, operationType
                );
                return;
            }
        }

        queue.push(IStakingManager.L1Operation({validator: validator, amount: amount, operationType: operationType}));
        emit IStakingManager.L1DelegationQueued(address(this), validator, amount, operationType);
    }

    /* ========== STORAGE GAP FOR FUTURE UPGRADES ========== */

    /// @dev Reserved storage slots for future versions
    /// @dev When adding new storage, reduce gap size accordingly
    /// @dev Reduced gap by 2 for rewardShareTracker and oracleManager
    uint256[48] private __gap;
}
