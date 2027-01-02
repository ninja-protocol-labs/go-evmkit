// SPDX-License-Identifier: BUSL-1.1
pragma solidity ^0.8.20;

/* ========== IMPORTS ========== */

import {Math} from "../../lib/openzeppelin-contracts/contracts/utils/math/Math.sol";
import {EnumerableSet} from "../../lib/openzeppelin-contracts/contracts/utils/structs/EnumerableSet.sol";
import {StakingManagerStorage} from "../StakingManagerStorage.sol";
import {IStakingManager} from "../interfaces/IStakingManager.sol";
import {IInstantUnstakePool} from "../interfaces/IInstantUnstakePool.sol";
import {IKHYPEToken} from "../interfaces/IKHYPE.sol";
import {IFacet} from "../interfaces/IFacet.sol";
import "../Errors.sol";

/**
 * @title InstantUnstakeFacet
 * @notice Handles instant unstake functionality for the StakingManager
 * @dev Used with StakingManagerRouter via delegatecall
 * @dev Preserves audited instant unstake logic from InstantUnstakePool integration
 */
contract InstantUnstakeFacet is StakingManagerStorage, IFacet {
    using Math for uint256;
    using EnumerableSet for EnumerableSet.AddressSet;

    /* ========== CONSTANTS ========== */

    // Maximum pending operations to prevent DOS via gas exhaustion
    uint256 public constant MAX_PENDING_OPERATIONS = 1000;

    /* ========== EVENTS ========== */

    event InstantUnstakeExecuted(
        address indexed user,
        uint256 kHYPEAmount,
        uint256 hypeReceived,
        uint256 kHYPEFee,
        uint256 feeRateBps,
        uint256 kHYPEFeeBurned,
        uint256 kHYPEFeeToTreasury
    );
    event BufferRebalanceWithdrawal(uint256 amount);
    event BufferRebalanceCompleted(uint256 indexed rebalanceId, uint256 amount);

    /* ========== INTERNAL CHECKS ========== */

    function _checkNotPaused() internal view {
        if (pauserRegistry.isPaused(address(this))) revert ContractPaused();
    }

    function _checkWithdrawalNotPaused() internal view {
        if (withdrawalPaused) revert WithdrawalIsPaused();
    }

    function _checkWhitelist(address account) internal view {
        if (whitelistEnabled && !_whitelist.contains(account)) {
            revert NotWhitelisted();
        }
    }

    /* ========== INSTANT UNSTAKE ========== */

    /**
     * @notice Instant unstake from buffer
     * @param tokenAmount Amount of kHYPE to unstake
     * @param minHYPEOut Minimum HYPE to receive (slippage protection)
     * @dev Preserves audited logic from InstantUnstakePool integration
     * @dev Fee calculation and distribution handled by InstantUnstakePool
     */
    function instantUnstake(uint256 tokenAmount, uint256 minHYPEOut) external nonReentrant {
        _checkNotPaused();
        _checkWithdrawalNotPaused();
        _checkWhitelist(msg.sender);

        if (address(instantUnstakePool) == address(0)) {
            revert InstantUnstakeNotEnabled();
        }
        if (tokenAmount < minWithdrawalAmount) revert BelowMinimum();
        if (tokenAddress.balanceOf(msg.sender) < tokenAmount) {
            revert InsufficientTokenBalance();
        }

        // Transfer kHYPE from user to this contract
        tokenAddress.transferFrom(msg.sender, address(this), tokenAmount);

        // Get fee configuration from InstantUnstakePool
        IInstantUnstakePool pool = instantUnstakePool;
        uint256 feeRate = pool.instantUnstakeFeeRate();
        uint256 burnBps = pool.feeDistributionBurnBps();

        // Calculate fees and amounts
        uint256 kHYPEFee = Math.mulDiv(tokenAmount, feeRate, BASIS_POINTS);
        uint256 postFeeKHYPE = tokenAmount - kHYPEFee;
        uint256 hypeToUser = stakingAccountant.kHYPEToHYPE(postFeeKHYPE);

        // Split fee between burn and treasury
        uint256 kHYPEFeeToBurn = Math.mulDiv(kHYPEFee, burnBps, BASIS_POINTS);
        uint256 kHYPEFeeToTreasury;
        unchecked {
            kHYPEFeeToTreasury = kHYPEFee - kHYPEFeeToBurn;
        }

        // Burn kHYPE (post-fee amount + burn portion of fee)
        tokenAddress.burn(address(this), postFeeKHYPE + kHYPEFeeToBurn);

        // Transfer treasury portion of fee
        if (kHYPEFeeToTreasury > 0) {
            tokenAddress.transfer(treasury, kHYPEFeeToTreasury);
        }

        // Update accounting
        totalClaimed += hypeToUser;
        stakingAccountant.recordClaim(hypeToUser);

        // Note: Delegation remapping is handled automatically by kHYPE's _update hook
        // when transferFrom is called above - no explicit recordStakeDecrease needed

        // Transfer HYPE from InstantUnstakePool buffer to user
        pool.transferFromBuffer(msg.sender, hypeToUser, minHYPEOut);

        emit InstantUnstakeExecuted(
            msg.sender, tokenAmount, hypeToUser, kHYPEFee, feeRate, kHYPEFeeToBurn, kHYPEFeeToTreasury
        );
    }

    /* ========== BUFFER REBALANCE ========== */

    /**
     * @notice Request buffer rebalance
     */
    function requestBufferRebalance() external nonReentrant onlyRole(OPERATOR_ROLE) {
        _checkNotPaused();
        IInstantUnstakePool pool = instantUnstakePool;
        if (address(pool) == address(0)) revert InstantUnstakePoolNotSet();

        (bool needsRebalance, uint256 amount) = pool.getBufferRebalanceStatus();
        if (!needsRebalance || amount == 0) revert InvalidAmount();

        address currentDelegation = validatorManager.getDelegation(address(this));

        // Withdraw from validator - uses buffer first, then queues L1 withdrawal
        (uint256 bufferUsed,) =
            _withdrawFromValidator(currentDelegation, amount, IStakingManager.OperationType.UserWithdrawal);

        pool.queueBufferRebalance(amount, bufferUsed == amount);

        emit BufferRebalanceWithdrawal(amount);
    }

    /**
     * @notice Complete buffer rebalance
     */
    function completeBufferRebalance() external nonReentrant onlyRole(OPERATOR_ROLE) {
        _checkNotPaused();
        IInstantUnstakePool pool = instantUnstakePool;
        if (address(pool) == address(0)) revert InstantUnstakePoolNotSet();

        (IInstantUnstakePool.PendingBufferRebalance memory rebalance, uint256 rebalanceId) =
            pool.getFirstMaturedRebalance();

        uint256 amount = rebalance.amount;
        if (address(this).balance < amount) revert InsufficientNativeBalance();

        pool.completeBufferRebalance{value: amount}();

        emit BufferRebalanceCompleted(rebalanceId, amount);
    }

    /* ========== IFACET IMPLEMENTATION ========== */

    /**
     * @notice Returns the function selectors this facet exposes
     * @return selectors Array of function selectors
     */
    function getSelectors() external pure override returns (bytes4[] memory selectors) {
        selectors = new bytes4[](3);
        selectors[0] = this.instantUnstake.selector;
        selectors[1] = this.requestBufferRebalance.selector;
        selectors[2] = this.completeBufferRebalance.selector;
    }

    /**
     * @notice Returns the name of this facet
     * @return name Human-readable facet name
     */
    function facetName() external pure override returns (string memory) {
        return "InstantUnstakeFacet";
    }

    /**
     * @notice Returns whether this facet can be unwired
     * @return True - this facet is optional and can be safely removed
     */
    function canUnwire() external pure override returns (bool) {
        return true;
    }
}
