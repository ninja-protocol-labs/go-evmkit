// SPDX-License-Identifier: BUSL-1.1
pragma solidity ^0.8.20;

/* ========== IMPORTS ========== */

import {Math} from "../../lib/openzeppelin-contracts/contracts/utils/math/Math.sol";
import {EnumerableSet} from "../../lib/openzeppelin-contracts/contracts/utils/structs/EnumerableSet.sol";
import {StakingManagerStorage} from "../StakingManagerStorage.sol";
import {IStakingManager} from "../interfaces/IStakingManager.sol";
import {IInstantUnstakePool} from "../interfaces/IInstantUnstakePool.sol";
import {IFacet} from "../interfaces/IFacet.sol";
import {L1Write} from "../lib/L1Write.sol";
import "../Errors.sol";

/**
 * @title StakingFacet
 * @notice Handles staking functionality for the StakingManager
 * @dev Used with StakingManagerRouter via delegatecall
 * @dev Shares storage layout with StakingManagerStorage
 * @dev Implements IFacet for self-describing selectors
 */
contract StakingFacet is StakingManagerStorage, IFacet {
    using Math for uint256;
    using EnumerableSet for EnumerableSet.AddressSet;

    /* ========== CONSTANTS ========== */

    // Maximum pending operations to prevent DOS via gas exhaustion
    uint256 public constant MAX_PENDING_OPERATIONS = 1000;

    /* ========== EVENTS ========== */

    event StakeReceived(address indexed staking, address indexed staker, uint256 amount);
    event Delegate(address indexed staking, address indexed validator, uint256 amount);
    event BufferIncreased(uint256 amountAdded, uint256 newTotal);
    event RedelegationRequested(
        address indexed user,
        address indexed fromValidator,
        address indexed toValidator,
        uint256 kHYPEAmount,
        uint256 hypeAmount,
        uint256 truncatedAmount
    );

    /* ========== INTERNAL CHECKS ========== */

    function _checkNotPaused() internal view {
        if (pauserRegistry.isPaused(address(this))) revert ContractPaused();
    }

    function _checkStakingNotPaused() internal view {
        if (stakingPaused) revert StakingIsPaused();
    }

    function _checkWhitelist(address account) internal view {
        if (whitelistEnabled && !_whitelist.contains(account)) {
            revert NotWhitelisted();
        }
    }

    /* ========== STAKING FUNCTIONS ========== */

    /**
     * @notice Stakes HYPE tokens with protocol-controlled delegation
     */
    function stake() external payable nonReentrant {
        address currentDelegation = validatorManager.getDelegation(address(this));
        if (currentDelegation == address(0)) revert InvalidAddress();
        _stakeInternal(msg.sender, currentDelegation);
    }

    /**
     * @notice Stakes HYPE tokens with explicit validator routing
     * @dev Allows users to express a preferred target for validator-bound stake flows
     * @param validator Validator address to route the L1 deposit to
     */
    function stake(address validator) external payable nonReentrant {
        if (validator == address(0)) revert InvalidAddress();
        if (!validatorManager.validatorActiveState(validator)) revert ValidatorNotActive();
        _stakeInternal(msg.sender, validator);
    }

    /**
     * @dev Internal staking logic — validator must be a resolved, non-zero address
     */
    function _stakeInternal(address staker, address validator) internal {
        _checkNotPaused();
        _checkStakingNotPaused();
        _checkWhitelist(staker);

        if (msg.value < minStakeAmount) revert BelowMinimum();
        if (maxStakeAmount > 0 && msg.value > maxStakeAmount) {
            revert AboveMaximum();
        }
        if (stakingLimit > 0) {
            // Get rewards from ValidatorManager to account for earned rewards
            // This approach uses global rewards but provides a reasonable approximation
            // for this StakingManager's available capacity
            uint256 rewardsAmount = validatorManager.totalRewards();
            uint256 netStaked = totalStaked + rewardsAmount - totalClaimed;
            if (netStaked + msg.value > stakingLimit) revert AboveMaximum();
        }

        totalStaked += msg.value;

        uint256 kHYPEAmount = stakingAccountant.HYPEToKHYPE(msg.value);
        tokenAddress.mint(staker, kHYPEAmount);

        _distributeStake(msg.value, validator);
        stakingAccountant.recordStake(msg.value);

        emit StakeReceived(address(this), staker, msg.value);
    }

    /**
     * @dev Distribute stake to buffers and validators
     * @param amount Amount of HYPE to distribute
     * @param validator Resolved validator address to route L1 deposit to
     */
    function _distributeStake(uint256 amount, address validator) internal {
        if (amount % 1e10 != 0) revert MustBeDivisibleBy1e10();

        // Priority 1: Fill instant unstake pool buffer
        IInstantUnstakePool pool = instantUnstakePool;
        if (address(pool) != address(0) && amount > 0) {
            uint256 effectiveBuffer = pool.getEffectiveBuffer();
            uint256 target = pool.targetInstantUnstakeBuffer();

            if (effectiveBuffer < target) {
                uint256 amountToBuffer = Math.min(amount, target - effectiveBuffer);
                pool.depositToBuffer{value: amountToBuffer}(amountToBuffer);
                unchecked {
                    amount -= amountToBuffer;
                }
            }
        }

        // Priority 2: Fill local buffer
        if (amount > 0 && hypeBuffer < targetBuffer) {
            uint256 amountToLocalBuffer = Math.min(amount, targetBuffer - hypeBuffer);
            hypeBuffer += amountToLocalBuffer;
            unchecked {
                amount -= amountToLocalBuffer;
            }
            emit BufferIncreased(amountToLocalBuffer, hypeBuffer);
        }

        if (amount == 0) return;

        // Handle remainder
        uint256 remainder = amount % 1e10;
        if (remainder > 0) {
            if (address(pool) != address(0)) {
                pool.depositToBuffer{value: remainder}(remainder);
            } else {
                hypeBuffer += remainder;
                emit BufferIncreased(remainder, hypeBuffer);
            }
            unchecked {
                amount -= remainder;
            }
            if (amount == 0) return;
        }

        // Move to L1
        (bool success,) = payable(L1_HYPE_CONTRACT).call{value: amount}("");
        if (!success) revert TransferFailed();

        uint256 truncatedAmount = _convertTo8Decimals(amount, false);

        L1Write.sendCDeposit(uint64(truncatedAmount));

        // Queue L1 operation
        _queueL1Operation(validator, truncatedAmount, IStakingManager.OperationType.UserDeposit);

        emit Delegate(address(this), validator, amount);
    }

    /* ========== REDELEGATION ========== */

    /**
     * @notice Request redelegation of stake from one validator to another
     * @dev Expresses a routed-stake preference for the off-chain operator bot to fulfill
     * @param fromValidator Validator to move stake from (address(0) resolves to protocol default)
     * @param toValidator Validator to move stake to (address(0) resolves to protocol default, must be active)
     * @param kHYPEAmount Amount of kHYPE representing the stake to redelegate
     */
    function redelegate(address fromValidator, address toValidator, uint256 kHYPEAmount) external nonReentrant {
        _checkNotPaused();
        _checkWhitelist(msg.sender);

        // Resolve address(0) to protocol default validator
        address delegation = validatorManager.getDelegation(address(this));
        if (fromValidator == address(0)) fromValidator = delegation;
        if (toValidator == address(0)) toValidator = delegation;

        if (fromValidator == toValidator) revert InvalidAddress();
        if (kHYPEAmount == 0) revert InvalidAmount();
        if (!validatorManager.validatorActiveState(toValidator)) revert ValidatorNotActive();
        if (tokenAddress.balanceOf(msg.sender) < kHYPEAmount) revert InsufficientTokenBalance();

        uint256 hypeAmount = stakingAccountant.kHYPEToHYPE(kHYPEAmount);
        uint256 truncatedAmount = _convertTo8Decimals(hypeAmount, false);

        emit RedelegationRequested(msg.sender, fromValidator, toValidator, kHYPEAmount, hypeAmount, truncatedAmount);
    }

    /* ========== IFACET IMPLEMENTATION ========== */

    /// @inheritdoc IFacet
    function getSelectors() external pure override returns (bytes4[] memory selectors) {
        selectors = new bytes4[](3);
        selectors[0] = bytes4(keccak256("stake()"));
        selectors[1] = bytes4(keccak256("stake(address)"));
        selectors[2] = this.redelegate.selector;
    }

    /// @inheritdoc IFacet
    function facetName() external pure override returns (string memory) {
        return "StakingFacet";
    }

    /// @inheritdoc IFacet
    function canUnwire() external pure override returns (bool) {
        return false;
    }
}
