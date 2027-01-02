// SPDX-License-Identifier: BUSL-1.1
pragma solidity ^0.8.20;

/* ========== IMPORTS ========== */

import {Math} from "../../lib/openzeppelin-contracts/contracts/utils/math/Math.sol";
import {EnumerableSet} from "../../lib/openzeppelin-contracts/contracts/utils/structs/EnumerableSet.sol";
import {StakingManagerStorage} from "../StakingManagerStorage.sol";
import {IStakingManager} from "../interfaces/IStakingManager.sol";
import {IKHYPEToken} from "../interfaces/IKHYPE.sol";
import {L1Write} from "../lib/L1Write.sol";
import {IFacet} from "../interfaces/IFacet.sol";
import "../Errors.sol";

/**
 * @title QueuedWithdrawalFacet
 * @notice Handles queued withdrawal functionality for the StakingManager
 * @dev Used with StakingManagerRouter via delegatecall
 */
contract QueuedWithdrawalFacet is StakingManagerStorage, IFacet {
    using Math for uint256;
    using EnumerableSet for EnumerableSet.AddressSet;

    /* ========== CONSTANTS ========== */

    // Maximum pending operations to prevent DOS via gas exhaustion
    uint256 public constant MAX_PENDING_OPERATIONS = 1000;

    /* ========== EVENTS ========== */

    event WithdrawalQueued(
        address indexed staking,
        address indexed user,
        uint256 indexed withdrawalId,
        uint256 kHYPEAmount,
        uint256 hypeAmount,
        uint256 feeAmount
    );
    event WithdrawalConfirmed(address indexed user, uint256 indexed withdrawalId, uint256 amount);
    event BufferDecreased(uint256 amountRemoved, uint256 newTotal);
    event ValidatorWithdrawal(address indexed staking, address indexed validator, uint256 amount);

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

    /* ========== QUEUED WITHDRAWAL ========== */

    /**
     * @notice Queue a withdrawal request (from current delegation)
     * @param tokenAmount Amount of kHYPE to withdraw
     * @dev Virtual to allow override for HIP3 permissionless slashing in launch repo
     */
    function queueWithdrawal(uint256 tokenAmount) external virtual nonReentrant {
        address currentDelegation = validatorManager.getDelegation(address(this));
        if (currentDelegation == address(0)) revert InvalidAddress();
        _queueWithdrawalInternal(tokenAmount, currentDelegation);
    }

    /**
     * @notice Internal implementation for queuing withdrawals
     * @param tokenAmount Amount of kHYPE to withdraw
     * @param validator Validator to withdraw from
     * @dev Virtual to allow override for HIP3 permissionless slashing in launch repo
     */
    function _queueWithdrawalInternal(uint256 tokenAmount, address validator) internal virtual {
        _checkNotPaused();
        _checkWithdrawalNotPaused();
        _checkWhitelist(msg.sender);

        if (tokenAmount == 0) revert InvalidAmount();
        if (tokenAmount < minWithdrawalAmount) revert BelowMinimum();
        if (tokenAddress.balanceOf(msg.sender) < tokenAmount) {
            revert InsufficientTokenBalance();
        }

        uint256 tokenFee = msg.sender == treasury ? 0 : Math.mulDiv(tokenAmount, unstakeFeeRate, BASIS_POINTS);
        uint256 postFeeKHYPE = tokenAmount - tokenFee;
        uint256 hypeAmount = stakingAccountant.kHYPEToHYPE(postFeeKHYPE);

        tokenAddress.transferFrom(msg.sender, address(this), tokenAmount);

        uint256 withdrawalId = nextWithdrawalId[msg.sender];

        (uint256 bufferUsed,) =
            _withdrawFromValidator(validator, hypeAmount, IStakingManager.OperationType.UserWithdrawal);

        _withdrawalRequests[msg.sender][withdrawalId] = IStakingManager.WithdrawalRequest({
            hypeAmount: hypeAmount,
            kHYPEAmount: postFeeKHYPE,
            kHYPEFee: tokenFee,
            bufferUsed: bufferUsed,
            timestamp: block.timestamp
        });

        nextWithdrawalId[msg.sender]++;
        totalQueuedWithdrawals += hypeAmount;

        emit WithdrawalQueued(address(this), msg.sender, withdrawalId, tokenAmount, hypeAmount, tokenFee);
    }

    /**
     * @notice Confirm a withdrawal request
     * @param withdrawalId ID of the withdrawal request
     * @dev Virtual to allow override for HIP3 permissionless slashing in launch repo
     */
    function confirmWithdrawal(uint256 withdrawalId) external virtual nonReentrant {
        _checkNotPaused();
        uint256 amount = _processConfirmation(msg.sender, withdrawalId);
        if (amount == 0) revert InvalidWithdrawal();
        if (address(this).balance < amount) revert InsufficientNativeBalance();

        stakingAccountant.recordClaim(amount);

        (bool success,) = payable(msg.sender).call{value: amount}("");
        if (!success) revert TransferFailed();
    }

    /**
     * @notice Batch confirm withdrawals
     * @param withdrawalIds Array of withdrawal IDs to confirm
     * @dev Virtual to allow override for HIP3 permissionless slashing in launch repo
     */
    function batchConfirmWithdrawals(uint256[] calldata withdrawalIds) external virtual nonReentrant {
        _checkNotPaused();
        uint256 totalAmount = 0;

        for (uint256 i = 0; i < withdrawalIds.length;) {
            totalAmount += _processConfirmation(msg.sender, withdrawalIds[i]);
            unchecked {
                ++i;
            }
        }

        if (totalAmount > 0) {
            if (address(this).balance < totalAmount) {
                revert InsufficientNativeBalance();
            }
            stakingAccountant.recordClaim(totalAmount);

            (bool success,) = payable(msg.sender).call{value: totalAmount}("");
            if (!success) revert TransferFailed();
        }
    }

    /* ========== VIEW FUNCTIONS ========== */

    /**
     * @notice Gets withdrawal request details for a user
     * @param user User address
     * @param id Withdrawal ID
     * @return Request details struct
     */
    function withdrawalRequests(address user, uint256 id)
        external
        view
        returns (IStakingManager.WithdrawalRequest memory)
    {
        return _withdrawalRequests[user][id];
    }

    /**
     * @notice Confirm a withdrawal on behalf of a user (operator/keeper)
     * @param user Address of the withdrawal owner
     * @param withdrawalId ID of the withdrawal request
     * @dev Funds are sent to the user (the withdrawal owner), not the caller
     * @dev Callable by OPERATOR_ROLE for batch processing
     * @dev Virtual to allow override for HIP3 permissionless slashing in launch repo
     */
    function confirmWithdrawalFor(address user, uint256 withdrawalId)
        external
        virtual
        nonReentrant
        onlyRole(OPERATOR_ROLE)
    {
        _checkNotPaused();
        uint256 amount = _processConfirmation(user, withdrawalId);
        if (amount == 0) revert InvalidWithdrawal();
        if (address(this).balance < amount) revert InsufficientNativeBalance();

        stakingAccountant.recordClaim(amount);

        // Send funds to user (the withdrawal owner), not msg.sender (the operator)
        (bool success,) = payable(user).call{value: amount}("");
        if (!success) revert TransferFailed();
    }

    /**
     * @notice Batch confirm multiple withdrawals for a user (operator/keeper)
     * @param user Address of the withdrawal owner
     * @param withdrawalIds Array of withdrawal IDs to confirm for this user
     * @dev Funds are sent to the user (the withdrawal owner), not the caller
     * @dev Callable by OPERATOR_ROLE for batch processing of matured withdrawals
     * @dev Virtual to allow override for HIP3 permissionless slashing in launch repo
     */
    function batchConfirmWithdrawalsFor(address user, uint256[] calldata withdrawalIds)
        external
        virtual
        nonReentrant
        onlyRole(OPERATOR_ROLE)
    {
        _checkNotPaused();

        uint256 totalAmount = 0;

        // Process all confirmations for the user
        for (uint256 i = 0; i < withdrawalIds.length;) {
            totalAmount += _processConfirmation(user, withdrawalIds[i]);
            unchecked {
                ++i;
            }
        }

        if (totalAmount > 0) {
            if (address(this).balance < totalAmount) {
                revert InsufficientNativeBalance();
            }
            stakingAccountant.recordClaim(totalAmount);

            // Send all funds to the user (the withdrawal owner), not the caller
            (bool success,) = payable(user).call{value: totalAmount}("");
            if (!success) revert TransferFailed();
        }
    }

    /* ========== INTERNAL FUNCTIONS ========== */

    /**
     * @dev Virtual to allow override for HIP3 permissionless slashing in launch repo
     */
    function _processConfirmation(address user, uint256 withdrawalId) internal virtual returns (uint256) {
        IStakingManager.WithdrawalRequest memory request = _withdrawalRequests[user][withdrawalId];

        if (request.hypeAmount == 0) return 0;

        uint256 applicableDelay = (request.bufferUsed == request.hypeAmount) ? quickWithdrawalDelay : withdrawalDelay;

        if (block.timestamp < request.timestamp + applicableDelay) return 0;

        IKHYPEToken token = tokenAddress;
        if (token.balanceOf(address(this)) < request.kHYPEAmount + request.kHYPEFee) {
            revert InsufficientTokenBalance();
        }

        uint256 hypeAmount = request.hypeAmount;
        totalQueuedWithdrawals -= hypeAmount;
        totalClaimed += hypeAmount;
        delete _withdrawalRequests[user][withdrawalId];

        token.burn(address(this), request.kHYPEAmount);
        token.transfer(treasury, request.kHYPEFee);

        emit WithdrawalConfirmed(user, withdrawalId, hypeAmount);

        return hypeAmount;
    }

    /* ========== IFACET IMPLEMENTATION ========== */

    /**
     * @notice Returns the function selectors this facet exposes
     * @return selectors Array of function selectors
     */
    function getSelectors() external pure override returns (bytes4[] memory selectors) {
        selectors = new bytes4[](6);
        selectors[0] = this.queueWithdrawal.selector;
        selectors[1] = this.confirmWithdrawal.selector;
        selectors[2] = this.batchConfirmWithdrawals.selector;
        selectors[3] = this.confirmWithdrawalFor.selector;
        selectors[4] = this.batchConfirmWithdrawalsFor.selector;
        selectors[5] = this.withdrawalRequests.selector;
    }

    /**
     * @notice Returns the name of this facet
     * @return name Human-readable facet name
     */
    function facetName() external pure override returns (string memory) {
        return "QueuedWithdrawalFacet";
    }

    /**
     * @notice Returns whether this facet can be unwired
     * @return False - this facet is critical (users need to complete pending withdrawals)
     */
    function canUnwire() external pure override returns (bool) {
        return false;
    }
}
