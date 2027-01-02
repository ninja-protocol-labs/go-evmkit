// SPDX-License-Identifier: BUSL-1.1
pragma solidity ^0.8.20;

/* ========== IMPORTS ========== */

import {
    AccessControlEnumerableUpgradeable
} from "../lib/openzeppelin-contracts-upgradeable/contracts/access/extensions/AccessControlEnumerableUpgradeable.sol";
import {ReentrancyGuardUpgradeable} from "../lib/openzeppelin-contracts-upgradeable/contracts/utils/ReentrancyGuardUpgradeable.sol";
import {Initializable} from "../lib/openzeppelin-contracts-upgradeable/contracts/proxy/utils/Initializable.sol";
import {Math} from "../lib/openzeppelin-contracts/contracts/utils/math/Math.sol";
import {EnumerableSet} from "../lib/openzeppelin-contracts/contracts/utils/structs/EnumerableSet.sol";

import {IStakingManager} from "./interfaces/IStakingManager.sol";
import {IStakingAccountant} from "./interfaces/IStakingAccountant.sol";
import {IInstantUnstakePool} from "./interfaces/IInstantUnstakePool.sol";
import {
    InvalidAddress,
    InvalidAmount,
    TransferFailed,
    OnlyStakingManager,
    AlreadyCompleted,
    NotMatured,
    InvalidPercentage
} from "./Errors.sol";

/* ========== CUSTOM ERRORS ========== */

error OutputBelowMinimum();
error InsufficientBufferLiquidity();
error AmountMismatch();
error NoPendingRebalances();
error InvalidWaterMark();
error FeeTooHigh();
error OnlyTreasury();
error InsufficientCredit();
error InsufficientBalanceForBuffer();
error PendingRebalancesExist();
error MaxActiveRebalancesExceeded();

/**
 * @title InstantUnstakePool
 * @notice Manages instant unstake liquidity buffer for a StakingManager instance
 * @dev Optional module - StakingManager can operate without it
 * @dev Tracks pending rebalances with maturity timestamps to solve async buffer issue
 */
contract InstantUnstakePool is
    Initializable,
    AccessControlEnumerableUpgradeable,
    ReentrancyGuardUpgradeable,
    IInstantUnstakePool
{
    /// @custom:oz-upgrades-unsafe-allow constructor
    constructor() {
        _disableInitializers();
    }

    using Math for uint256;
    using EnumerableSet for EnumerableSet.UintSet;

    /* ========== STATE VARIABLES ========== */

    // Roles
    bytes32 public constant OPERATOR_ROLE = keccak256("OPERATOR_ROLE");
    bytes32 public constant MANAGER_ROLE = keccak256("MANAGER_ROLE");

    // Core contract references
    IStakingManager public stakingManager;
    IStakingAccountant public stakingAccountant;
    address public treasury;

    // Buffer management
    uint256 public instantUnstakeBuffer; // Current instant unstake buffer amount
    uint256 public targetInstantUnstakeBuffer; // Target instant unstake buffer size
    uint256 public lowWaterMark; // Low water mark % (in basis points)

    // Fee structure
    uint256 public instantUnstakeFeeRate; // Fee rate in basis points
    uint256 public feeDistributionBurnBps; // % of fees to burn (in basis points)

    // Pending rebalances tracking
    uint256 public constant MAX_ACTIVE_REBALANCES = 100; // Maximum number of active rebalances
    uint256 public nextRebalanceId; // Next rebalance ID to assign
    mapping(uint256 => IInstantUnstakePool.PendingBufferRebalance) public pendingRebalances;
    EnumerableSet.UintSet private _activeRebalanceIds; // Set of active rebalance IDs for iteration

    // Treasury credit tracking
    uint256 public treasuryCredit; // Amount treasury has deposited to fill buffer (to be repaid)

    /* ========== MODIFIERS ========== */

    modifier onlyStakingManager() {
        if (msg.sender != address(stakingManager)) revert OnlyStakingManager();
        _;
    }

    /* ========== HELPER FUNCTIONS ========== */

    /**
     * @notice Get BASIS_POINTS constant from StakingManager
     * @return Basis points value (10000 = 100%)
     */
    function BASIS_POINTS() public view returns (uint256) {
        return stakingManager.BASIS_POINTS();
    }

    /**
     * @notice Get rebalance delay from StakingManager's withdrawalDelay
     * @return Delay in seconds
     */
    function REBALANCE_DELAY() public view returns (uint256) {
        return stakingManager.withdrawalDelay();
    }

    /**
     * @notice Get quick withdrawal delay from StakingManager's quickWithdrawalDelay
     * @return Delay in seconds
     */
    function QUICK_REBALANCE_DELAY() public view returns (uint256) {
        return stakingManager.quickWithdrawalDelay();
    }

    /* ========== INITIALIZATION ========== */

    /**
     * @notice Initializes the InstantUnstakePool contract
     * @param admin Address to be granted admin role
     * @param operator Address to be granted operator role
     * @param manager Address to be granted manager role
     * @param _stakingManager Address of the StakingManager contract
     * @param _stakingAccountant Address of the StakingAccountant contract
     * @param _treasury Address of the treasury
     * @dev Token address is read from StakingManager.token()
     */
    function initialize(
        address admin,
        address operator,
        address manager,
        address _stakingManager,
        address _stakingAccountant,
        address _treasury
    ) public initializer {
        if (admin == address(0)) revert InvalidAddress();
        if (operator == address(0)) revert InvalidAddress();
        if (manager == address(0)) revert InvalidAddress();
        if (_stakingManager == address(0)) revert InvalidAddress();
        if (_stakingAccountant == address(0)) revert InvalidAddress();
        if (_treasury == address(0)) revert InvalidAddress();

        __AccessControlEnumerable_init();
        __ReentrancyGuard_init();

        _grantRole(DEFAULT_ADMIN_ROLE, admin);
        _grantRole(OPERATOR_ROLE, operator);
        _grantRole(MANAGER_ROLE, manager);

        stakingManager = IStakingManager(_stakingManager);
        stakingAccountant = IStakingAccountant(_stakingAccountant);
        treasury = _treasury;

        // Default configuration
        instantUnstakeFeeRate = 20; // 0.2%
        feeDistributionBurnBps = 5000; // 50% burned, 50% to treasury
        lowWaterMark = 5000; // 50%
    }

    /* ========== MAIN FUNCTIONS ========== */

    /**
     * @notice Transfer HYPE from buffer to user (called by StakingManager after burning kHYPE)
     * @param user Address of the user
     * @param hypeAmount Amount of HYPE to transfer
     * @param minHYPEOut Minimum HYPE to receive (slippage protection)
     * @dev Can only be called by StakingManager
     * @dev StakingManager handles all kHYPE operations (fee calculation, burning, treasury transfer)
     */
    function transferFromBuffer(address user, uint256 hypeAmount, uint256 minHYPEOut)
        external
        nonReentrant
        onlyStakingManager
    {
        if (hypeAmount == 0) revert InvalidAmount();

        // Slippage protection - ensure user gets at least minHYPEOut
        if (hypeAmount < minHYPEOut) revert OutputBelowMinimum();

        // Check buffer has sufficient liquidity
        if (instantUnstakeBuffer < hypeAmount) revert InsufficientBufferLiquidity();

        // Decrease buffer by the amount user receives
        instantUnstakeBuffer -= hypeAmount;

        // Transfer HYPE to user
        (bool success,) = payable(user).call{value: hypeAmount}("");
        if (!success) revert TransferFailed();

        emit BufferWithdrawn(user, hypeAmount, instantUnstakeBuffer);
    }

    /**
     * @notice Deposit HYPE to buffer (called by StakingManager during stake())
     * @param amount Amount to deposit
     */
    function depositToBuffer(uint256 amount) external payable onlyStakingManager {
        if (msg.value != amount) revert AmountMismatch();
        instantUnstakeBuffer += amount;
        emit BufferDeposited(amount, instantUnstakeBuffer);
    }

    /**
     * @notice Treasury deposits HYPE to quickly fill buffer when rebalances are pending
     * @dev Creates a credit that will be repaid when pending rebalances complete
     * @dev Only callable by treasury address
     */
    function treasuryDepositCredit() external payable {
        if (msg.sender != treasury) revert OnlyTreasury();
        if (msg.value == 0) revert InvalidAmount();

        instantUnstakeBuffer += msg.value;
        treasuryCredit += msg.value;

        emit TreasuryCreditDeposited(msg.value, treasuryCredit, instantUnstakeBuffer);
    }

    /**
     * @notice Repay treasury credit when rebalances complete
     * @param amount Amount to repay to treasury
     * @dev Callable by MANAGER_ROLE or treasury itself
     * @dev Typically called after pending rebalances are completed
     */
    function repayTreasuryCredit(uint256 amount) external nonReentrant {
        // Only MANAGER_ROLE or treasury can repay
        if (!hasRole(MANAGER_ROLE, msg.sender) && msg.sender != treasury) {
            revert OnlyTreasury();
        }

        if (amount == 0) revert InvalidAmount();
        if (amount > treasuryCredit) revert InsufficientCredit();
        if (instantUnstakeBuffer < amount) revert InsufficientBufferLiquidity();

        treasuryCredit -= amount;
        instantUnstakeBuffer -= amount;

        // Transfer to treasury
        (bool success,) = payable(treasury).call{value: amount}("");
        if (!success) revert TransferFailed();

        emit TreasuryCreditRepaid(amount, treasuryCredit, instantUnstakeBuffer);
    }

    /**
     * @notice Queue a buffer rebalance (called by StakingManager on behalf of operator)
     * @param amount Amount to request from validators
     * @param fromBuffer True if fulfilled from StakingManager's buffer, false if from validator
     * @dev Only callable by StakingManager
     * @dev Creates a pending rebalance entry with request timestamp
     */
    function queueBufferRebalance(uint256 amount, bool fromBuffer)
        external
        onlyStakingManager
        returns (uint256 rebalanceId)
    {
        if (amount == 0) revert InvalidAmount();

        // Check if adding a new rebalance would exceed the limit
        if (_activeRebalanceIds.length() >= MAX_ACTIVE_REBALANCES) {
            revert MaxActiveRebalancesExceeded();
        }

        rebalanceId = nextRebalanceId++;

        pendingRebalances[rebalanceId] = IInstantUnstakePool.PendingBufferRebalance({
            amount: amount, requestTime: block.timestamp, fromBuffer: fromBuffer, completed: false
        });

        _activeRebalanceIds.add(rebalanceId);

        emit RebalanceRequested(rebalanceId, amount, block.timestamp);

        return rebalanceId;
    }

    /**
     * @notice Complete the first matured buffer rebalance request (HYPE arrived from L1)
     * @dev Only callable by StakingManager
     * @dev StakingManager transfers HYPE to this contract before calling this function
     * @dev Uses dynamic delay: quickWithdrawalDelay if fromBuffer, else withdrawalDelay
     * @dev Processes rebalances in FIFO order, completing the first one that has matured
     *      since different rebalances have different delays (quick vs regular)
     */
    function completeBufferRebalance() external payable onlyStakingManager {
        uint256 rebalanceId = _findFirstMaturedRebalanceId();
        IInstantUnstakePool.PendingBufferRebalance storage rebalance = pendingRebalances[rebalanceId];

        if (rebalance.completed) revert AlreadyCompleted();
        if (msg.value != rebalance.amount) revert AmountMismatch();

        // Mark as completed in storage
        rebalance.completed = true;
        instantUnstakeBuffer += rebalance.amount;

        _activeRebalanceIds.remove(rebalanceId);

        emit RebalanceCompleted(rebalanceId, rebalance.amount);
    }

    /**
     * @notice Emergency clear: Repay treasury credit and return remaining HYPE to StakingManager
     * @dev Mandatory operation for contract migration or emergency shutdown
     * @dev Only callable by StakingManager
     * @dev Automatically repays any outstanding treasury credit, then transfers rest to StakingManager
     * @dev Sanity check: ensures remaining balance >= instantUnstakeBuffer (unless bypassed)
     * @dev NOTE: If treasury credit was the sole source of buffer liquidity and was fully consumed
     *      by instant unstakes, the credit cannot be fully repaid — partial repayment occurs when
     *      forceClear is true, and the remaining credit is written off.
     * @param forceClear If true, skips the sanity check (use only when certain all assets are safe)
     * @return amountReturned The amount of HYPE returned to StakingManager
     */
    function emergencyClear(bool forceClear) external nonReentrant onlyStakingManager returns (uint256 amountReturned) {
        uint256 balance = address(this).balance;
        uint256 creditToRepay = treasuryCredit;
        uint256 currentBuffer = instantUnstakeBuffer;

        // Repay treasury credit immediately if any exists
        if (creditToRepay > 0) {
            // If forceClear is false, ensure we have enough balance to repay full credit
            if (!forceClear && balance < creditToRepay) {
                revert InsufficientBalanceForBuffer();
            }

            // Repay what we can (full amount if enough balance, otherwise partial when forceClear is true)
            uint256 actualRepayment = balance < creditToRepay ? balance : creditToRepay;

            if (actualRepayment > 0) {
                treasuryCredit -= actualRepayment;
                // credit was added to buffer via treasuryDepositCredit, but instant unstakes
                // may have consumed buffer since then, so use safe subtraction
                currentBuffer = currentBuffer >= actualRepayment ? currentBuffer - actualRepayment : 0;
                (bool success,) = payable(treasury).call{value: actualRepayment}("");
                if (!success) revert TransferFailed();
                emit TreasuryCreditRepaid(actualRepayment, treasuryCredit, 0);
            }
        }

        // Calculate remaining balance after treasury repayment
        uint256 remainingBalance = address(this).balance;

        // Sanity check: ensure remaining balance covers the instantUnstakeBuffer
        // This protects against clearing when there are pending unstakes
        /// @dev in most cases, forceClear should not be needed as the buffer should be empty when clearing
        /// and under the right accountant rules, remainingBalance will definitely cover the buffer
        /// given the forceClear just in case
        if (!forceClear) {
            if (remainingBalance < currentBuffer) {
                revert InsufficientBalanceForBuffer();
            }
            // Also verify no unclosed pending rebalances
            if (_activeRebalanceIds.length() > 0) {
                revert PendingRebalancesExist();
            }
        }

        // Reset buffers to 0
        targetInstantUnstakeBuffer = 0;
        instantUnstakeBuffer = 0;

        // Transfer all remaining HYPE back to StakingManager
        if (remainingBalance > 0) {
            (bool success,) = payable(address(stakingManager)).call{value: remainingBalance}("");
            if (!success) revert TransferFailed();
        }

        emit EmergencyCleared(remainingBalance);
        emit TargetBufferUpdated(0);

        return remainingBalance;
    }

    /* ========== VIEW FUNCTIONS ========== */

    /**
     * @notice Get effective buffer including ALL pending rebalances
     * @return Effective buffer amount
     * @dev Includes all pending rebalances to prevent duplicate rebalance requests
     */
    function getEffectiveBuffer() public view returns (uint256) {
        uint256 effective = instantUnstakeBuffer;

        // Add ALL pending rebalances (regardless of maturity time)
        // This prevents requesting duplicate rebalances when one is already in flight
        uint256 length = _activeRebalanceIds.length();
        for (uint256 i = 0; i < length;) {
            uint256 rebalanceId = _activeRebalanceIds.at(i);
            IInstantUnstakePool.PendingBufferRebalance storage rebalance = pendingRebalances[rebalanceId];

            if (!rebalance.completed) {
                effective += rebalance.amount;
            }

            unchecked {
                ++i;
            }
        }

        // Subtract treasury credit (debt that must be repaid to treasury)
        // Although the credited HYPE can be used for instant unstakes while in the buffer,
        // it is a liability that reduces the effective buffer for rebalance decisions
        if (effective >= treasuryCredit) {
            unchecked {
                effective -= treasuryCredit;
            }
        } else {
            // If treasury credit exceeds effective buffer, return 0
            effective = 0;
        }

        return effective;
    }

    /**
     * @notice Check if buffer needs rebalancing
     * @return needsRebalance Whether buffer needs rebalancing
     * @return amount Amount to withdraw from validators
     */
    function getBufferRebalanceStatus() external view returns (bool needsRebalance, uint256 amount) {
        if (targetInstantUnstakeBuffer == 0) return (false, 0);

        uint256 effectiveBuffer = getEffectiveBuffer();
        uint256 utilizationBps = Math.mulDiv(effectiveBuffer, BASIS_POINTS(), targetInstantUnstakeBuffer);

        if (utilizationBps < lowWaterMark) {
            needsRebalance = true;
            // Only fill up to the low water mark level, not the full target
            uint256 lowWaterMarkLevel = Math.mulDiv(targetInstantUnstakeBuffer, lowWaterMark, BASIS_POINTS());
            amount = lowWaterMarkLevel - effectiveBuffer;
        }

        return (needsRebalance, amount);
    }

    /**
     * @notice Get the first matured pending rebalance (next to be completed)
     * @return rebalance The first matured pending rebalance
     * @return rebalanceId The ID of the first matured pending rebalance
     * @dev Returns the first rebalance that has matured based on its specific delay
     * @dev This matches the logic used in completeBufferRebalance()
     */
    function getFirstMaturedRebalance()
        external
        view
        returns (IInstantUnstakePool.PendingBufferRebalance memory rebalance, uint256 rebalanceId)
    {
        rebalanceId = _findFirstMaturedRebalanceId();
        rebalance = pendingRebalances[rebalanceId];
        return (rebalance, rebalanceId);
    }

    /**
     * @notice Get all pending rebalances
     * @return Array of pending rebalances
     */
    function getPendingRebalances() external view returns (IInstantUnstakePool.PendingBufferRebalance[] memory) {
        uint256 length = _activeRebalanceIds.length();
        IInstantUnstakePool.PendingBufferRebalance[] memory rebalances =
            new IInstantUnstakePool.PendingBufferRebalance[](length);

        for (uint256 i = 0; i < length;) {
            uint256 rebalanceId = _activeRebalanceIds.at(i);
            rebalances[i] = pendingRebalances[rebalanceId];
            unchecked {
                ++i;
            }
        }

        return rebalances;
    }

    /**
     * @notice Get count of pending (incomplete) rebalances
     * @return count Number of pending rebalances
     */
    function getPendingRebalanceCount() external view returns (uint256 count) {
        return _activeRebalanceIds.length();
    }

    /**
     * @notice Preview instant unstake
     * @param kHYPEAmount Amount of kHYPE to unstake
     * @return hypeAmount Amount of HYPE user will receive (post-fee)
     * @return kHYPEFee Fee amount in kHYPE
     * @return feeRateBps Fee rate applied in basis points
     * @return bufferSufficient Whether buffer has sufficient liquidity
     */
    function previewInstantUnstake(uint256 kHYPEAmount)
        external
        view
        returns (uint256 hypeAmount, uint256 kHYPEFee, uint256 feeRateBps, bool bufferSufficient)
    {
        // Calculate fee in kHYPE
        kHYPEFee = Math.mulDiv(kHYPEAmount, instantUnstakeFeeRate, BASIS_POINTS());
        uint256 postFeeKHYPE = kHYPEAmount - kHYPEFee;

        // Convert to HYPE
        hypeAmount = stakingAccountant.kHYPEToHYPE(postFeeKHYPE);

        // Check buffer (use actual buffer for instant liquidity)
        bufferSufficient = instantUnstakeBuffer >= hypeAmount;

        feeRateBps = instantUnstakeFeeRate;

        return (hypeAmount, kHYPEFee, feeRateBps, bufferSufficient);
    }

    /**
     * @notice Get buffer status information
     * @return currentBuffer Current buffer amount
     * @return effectiveBuffer Effective buffer (including pending rebalances)
     * @return target Target buffer amount
     * @return utilizationBps Buffer utilization in basis points
     * @return pendingAmount Total amount in pending rebalances
     */
    function getBufferStatus()
        external
        view
        returns (
            uint256 currentBuffer,
            uint256 effectiveBuffer,
            uint256 target,
            uint256 utilizationBps,
            uint256 pendingAmount
        )
    {
        currentBuffer = instantUnstakeBuffer;
        effectiveBuffer = getEffectiveBuffer();
        target = targetInstantUnstakeBuffer;

        if (target > 0) {
            utilizationBps = Math.mulDiv(effectiveBuffer, BASIS_POINTS(), target);
        }

        // Calculate total pending amount
        uint256 length = _activeRebalanceIds.length();
        for (uint256 i = 0; i < length; i++) {
            uint256 rebalanceId = _activeRebalanceIds.at(i);
            IInstantUnstakePool.PendingBufferRebalance storage rebalance = pendingRebalances[rebalanceId];

            if (!rebalance.completed) {
                pendingAmount += rebalance.amount;
            }
        }

        return (currentBuffer, effectiveBuffer, target, utilizationBps, pendingAmount);
    }

    /* ========== ADMIN FUNCTIONS ========== */

    /**
     * @notice Set target buffer size
     * @param newTarget New target buffer amount
     */
    function setTargetBuffer(uint256 newTarget) external onlyRole(MANAGER_ROLE) {
        targetInstantUnstakeBuffer = newTarget;
        emit TargetBufferUpdated(newTarget);
    }

    /**
     * @notice Set low water mark for rebalancing
     * @param newMark New low water mark in basis points
     */
    function setLowWaterMark(uint256 newMark) external onlyRole(MANAGER_ROLE) {
        if (newMark >= BASIS_POINTS()) revert InvalidWaterMark();
        lowWaterMark = newMark;
        emit LowWaterMarkUpdated(newMark);
    }

    /**
     * @notice Set instant unstake fee rate
     * @param newRate New fee rate in basis points
     */
    function setInstantUnstakeFeeRate(uint256 newRate) external onlyRole(MANAGER_ROLE) {
        if (newRate > 1000) revert FeeTooHigh(); // Max 10%
        instantUnstakeFeeRate = newRate;
        emit InstantUnstakeFeeRateUpdated(newRate);
    }

    /**
     * @notice Set fee distribution between burn and treasury
     * @param newBurnBps New burn percentage in basis points
     */
    function setFeeDistributionBurn(uint256 newBurnBps) external onlyRole(MANAGER_ROLE) {
        if (newBurnBps > BASIS_POINTS()) revert InvalidPercentage();
        feeDistributionBurnBps = newBurnBps;
        emit FeeDistributionBurnUpdated(newBurnBps);
    }

    /**
     * @notice Set treasury address
     * @param newTreasury New treasury address
     */
    function setTreasury(address newTreasury) external onlyRole(DEFAULT_ADMIN_ROLE) {
        if (newTreasury == address(0)) revert InvalidAddress();
        treasury = newTreasury;
    }

    /**
     * @notice Receive function to accept HYPE from anywhere
     */
    receive() external payable {
        // Accept HYPE from anywhere
    }

    /* ========== INTERNAL FUNCTIONS ========== */

    /**
     * @notice Find the first matured rebalance ID by iterating through active rebalances
     * @return rebalanceId The ID of the first matured rebalance
     * @dev Iterates through active rebalances in order and returns the first one that has matured
     * @dev Reverts with NoPendingRebalances if no active rebalances exist
     * @dev Reverts with NotMatured if no matured rebalance is found
     */
    function _findFirstMaturedRebalanceId() internal view returns (uint256 rebalanceId) {
        if (_activeRebalanceIds.length() == 0) revert NoPendingRebalances();

        // Iterate through all active rebalances to find the first matured one
        /// @dev Assume _activeRebalanceIds.length() is limited because only Operator has the power to request rebalances
        uint256 length = _activeRebalanceIds.length();
        for (uint256 i = 0; i < length;) {
            uint256 currentId = _activeRebalanceIds.at(i);
            IInstantUnstakePool.PendingBufferRebalance memory currentRebalance = pendingRebalances[currentId];

            if (!currentRebalance.completed) {
                // Determine applicable delay based on fromBuffer flag
                uint256 applicableDelay = currentRebalance.fromBuffer ? QUICK_REBALANCE_DELAY() : REBALANCE_DELAY();
                uint256 maturityTime = currentRebalance.requestTime + applicableDelay;

                // Check if this rebalance has matured
                if (block.timestamp >= maturityTime) {
                    // Return the first matured rebalance found (FIFO order)
                    return currentId;
                }
            }

            unchecked {
                ++i;
            }
        }

        // If no matured rebalance found, revert
        revert NotMatured();
    }
}
