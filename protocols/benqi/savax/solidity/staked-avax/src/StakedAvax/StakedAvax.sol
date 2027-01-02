// SPDX-License-Identifier: GPL-3.0

pragma solidity 0.6.12;
pragma experimental ABIEncoderV2;

import "../../lib/openzeppelin-contracts-upgradeable/token/ERC20/IERC20Upgradeable.sol";
import "../../lib/openzeppelin-contracts-upgradeable/access/AccessControlUpgradeable.sol";
import "../../lib/openzeppelin-contracts-upgradeable/utils/ReentrancyGuardUpgradeable.sol";
import "../../lib/openzeppelin-contracts-upgradeable/utils/PausableUpgradeable.sol";
import "../../lib/openzeppelin-contracts-upgradeable/math/SafeMathUpgradeable.sol";
import "./StakedAvaxStorage.sol";


contract StakedAvax is
    IERC20Upgradeable,
    AccessControlUpgradeable,
    ReentrancyGuardUpgradeable,
    PausableUpgradeable,
    StakedAvaxStorage
{
    using SafeMathUpgradeable for uint;

    /// @notice Emitted when a user stakes AVAX
    event Submitted(address indexed user, uint avaxAmount, uint shareAmount);

    /// @notice Emitted when a user requests sAVAX to be converted back to AVAX
    event UnlockRequested(address indexed user, uint shareAmount);

    /// @notice Emitted when a user redeems delegated AVAX
    event Redeem(address indexed user, uint unlockRequestedAt, uint shareAmount, uint avaxAmount);

    /// @notice Emitted when expired legacy shares are returned
    event RedeemOverdueShares(address indexed user, uint shareAmount);

    /// @notice Emitted when a warden withdraws AVAX for delegation
    event Withdraw(address indexed user, uint amount);

    /// @notice Emitted when a warden deposits AVAX into the contract
    event Deposit(address indexed user, uint amount);

    /// @notice Emitted when the cooldown period is updated
    event CooldownPeriodUpdated(uint oldCooldownPeriod, uint newCooldownPeriod);

    /// @notice Emitted when the maximum pooled AVAX amount is changed
    event TotalPooledAvaxCapUpdated(uint oldTotalPooldAvaxCap, uint newTotalPooledAvaxCap);

    /// @notice Emitted when rewards are distributed into the pool
    event AccrueRewards(uint userRewardAmount, uint protocolRewardAmount);

    /// @notice Emitted when sAVAX minting is paused
    event MintingPaused(address user);

    /// @notice Emitted when sAVAX minting is resumed
    event MintingResumed(address user);

    /// @notice Emitted when the protocol reward share recipient is updated
    event ProtocolRewardShareRecipientUpdated(
        address oldProtocolRewardShareRecipient,
        address newProtocolRewardShareRecipient
    );

    /// @notice Emitted when the protocol reward share percentage is updated
    event ProtocolRewardShareUpdated(uint oldProtocolRewardShare, uint newProtocolRewardShare);

    /// @notice Emitted when a new request receives its fixed AVAX amount
    event WithdrawalRequested(
        address indexed user,
        uint startedAt,
        uint shareAmount,
        uint avaxAmount,
        uint cumulativeEnd
    );

    /// @notice Identifies the funding position paid by a redemption; zero for legacy requests
    event WithdrawalRedeemed(address indexed user, uint indexed cumulativeEnd, uint avaxAmount);

    constructor() initializer public {}

    /**
     * @notice Initialize the StakedAvax contract
     */
    function initialize() initializer public {
        _setupRole(DEFAULT_ADMIN_ROLE, msg.sender);

        cooldownPeriod = 2 days;
        emit CooldownPeriodUpdated(0, cooldownPeriod);

        totalPooledAvaxCap = uint(-1);
        emit TotalPooledAvaxCapUpdated(0, totalPooledAvaxCap);
    }

    /**
     * @return The name of the token.
     */
    function name() public pure returns (string memory) {
        return "Staked AVAX";
    }

    /**
     * @return The symbol of the token.
     */
    function symbol() public pure returns (string memory) {
        return "sAVAX";
    }

    /**
     * @return The number of decimals for getting user representation of a token amount.
     */
    function decimals() public pure returns (uint8) {
        return 18;
    }

    /**
     * @return The amount of tokens in existence.
     */
    function totalSupply() public view override returns (uint) {
        return totalShares;
    }

    /**
     * @return The amount of sAVAX tokens owned by the `account`.
     */
    function balanceOf(address account) public view override returns (uint) {
        return shares[account];
    }

    /**
     * @notice Moves `amount` tokens from the caller's account to the `recipient` account.
     * Emits a `Transfer` event.
     *
     * Requirements:
     *
     * - `recipient` cannot be the zero address.
     * - the caller must have a balance of at least `amount`.
     * - the contract must not be paused.
     *
     * @return A boolean value indicating whether the operation succeeded.
     */
    function transfer(address recipient, uint amount) public override returns (bool) {
        _transfer(msg.sender, recipient, amount);

        return true;
    }

    /**
     * @return The remaining number of tokens that `spender` is allowed to spend on behalf of `owner`
     * through `transferFrom`. This is zero by default.
     *
     * @dev This value changes when `approve` or `transferFrom` is called.
     */
    function allowance(address owner, address spender) public view override returns (uint) {
        return allowances[owner][spender];
    }

    /**
     * @notice Sets `amount` as the allowance of `spender` over the caller's tokens.
     * Emits an `Approval` event.
     *
     * Requirements:
     *
     * - `spender` cannot be the zero address.
     * - the contract must not be paused.
     *
     * @return A boolean value indicating whether the operation succeeded.
     */
    function approve(address spender, uint amount) public override returns (bool) {
        _approve(msg.sender, spender, amount);

        return true;
    }

    /**
     * @notice Moves `amount` tokens from `sender` to `recipient` using the allowance mechanism. `amount`
     * is then deducted from the caller's allowance.
     *
     * @return A boolean value indicating whether the operation succeeded.
     *
     * Emits a `Transfer` event.
     * Emits an `Approval` event indicating the updated allowance.
     *
     * Requirements:
     *
     * - `sender` and `recipient` cannot be the zero addresses.
     * - `sender` must have a balance of at least `amount`.
     * - the caller must have allowance for `sender`'s tokens of at least `amount`.
     * - the contract must not be paused.
     */
    function transferFrom(address sender, address recipient, uint amount) public override returns (bool) {
        uint currentAllowance = allowances[sender][msg.sender];
        require(currentAllowance >= amount, "TRANSFER_AMOUNT_EXCEEDS_ALLOWANCE");

        _transfer(sender, recipient, amount);
        _approve(sender, msg.sender, currentAllowance.sub(amount));

        return true;
    }

    /**
     * @return Shares corresponding to `avaxAmount` at the active-backing exchange rate, excluding fixed withdrawal liabilities.
     */
    function getSharesByPooledAvax(uint avaxAmount) public view returns (uint) {
        if (totalPooledAvax == 0) {
            return 0;
        }

        uint shares = avaxAmount.mul(totalShares).div(totalPooledAvax);
        require(shares > 0, "Invalid share count");

        return shares;
    }

    /**
     * @return The amount of AVAX that corresponds to `shareAmount` token shares.
     */
    function getPooledAvaxByShares(uint shareAmount) public view returns (uint) {
        if (totalShares == 0) {
            return 0;
        }

        return shareAmount.mul(totalPooledAvax).div(totalShares);
    }

    /**
     * @notice Burn shares and fix their AVAX withdrawal amount
     * @param shareAmount Amount of shares to unlock
     */
    function requestUnlock(uint shareAmount) external nonReentrant whenNotPaused {
        require(shareAmount > 0, "Invalid unlock amount");
        require(shareAmount <= shares[msg.sender], "Unlock amount too large");

        uint avaxAmount = getPooledAvaxByShares(shareAmount);
        uint index = userUnlockRequests[msg.sender].length;
        userUnlockRequests[msg.sender].push(UnlockRequest(block.timestamp, shareAmount));
        _createWithdrawal(msg.sender, index, avaxAmount);

        emit UnlockRequested(msg.sender, shareAmount);
    }

    /**
     * @notice Get the number of active unlock requests by user
     * @param user User address
     */
    function getUnlockRequestCount(address user) external view returns (uint) {
        return userUnlockRequests[user].length;
    }

    /**
     * @notice Get exact request values in current array order
     * @param user User account address
     * @param from Inclusive start index
     * @param to Exclusive end index, clamped to the array length
     * @return Requests with original timestamps, shares, fixed AVAX amounts, and funding positions
     */
    function getWithdrawalRequests(address user, uint from, uint to)
        external
        view
        returns (WithdrawalRequest[] memory)
    {
        uint length = userUnlockRequests[user].length;
        if (to > length) {
            to = length;
        }

        require(from <= to, "Invalid withdrawal range");
        WithdrawalRequest[] memory requests = new WithdrawalRequest[](to.sub(from));
        for (uint i = from; i < to; i = i.add(1)) {
            UnlockRequest storage request = userUnlockRequests[user][i];
            UnlockRequestAmounts memory amounts = _withdrawalData(user, i);
            requests[i.sub(from)] = WithdrawalRequest(
                request.startedAt,
                request.shareAmount,
                amounts.avaxAmount,
                amounts.cumulativeEnd
            );
        }

        return requests;
    }

    /**
     * @return Fixed AVAX still owed to request owners, in wei
     */
    function outstandingWithdrawalAvax() public view returns (uint) {
        return totalWithdrawalAvaxRequested.sub(totalWithdrawalAvaxClaimed);
    }

    /**
     * @return Cumulative funding boundary in wei, including AVAX already paid
     */
    function fundedWithdrawalAvax() public view returns (uint) {
        uint outstanding = outstandingWithdrawalAvax();
        uint balance = address(this).balance;
        uint reserved = balance < outstanding ? balance : outstanding;

        return totalWithdrawalAvaxClaimed.add(reserved);
    }

    /**
     * @return AVAX available for delegation after reserving unpaid withdrawals, in wei
     */
    function withdrawableAvax() public view returns (uint) {
        uint outstanding = outstandingWithdrawalAvax();
        uint balance = address(this).balance;

        return balance > outstanding ? balance.sub(outstanding) : 0;
    }

    /**
     * @notice Redeem all redeemable AVAX from all unlocks
     */
    function redeem() external nonReentrant whenNotPaused {
        uint i;
        while (i < userUnlockRequests[msg.sender].length) {
            if (_isRedeemable(msg.sender, i)) {
                _redeem(i);
            } else {
                i = i.add(1);
            }
        }
    }

    /**
     * @notice Redeem AVAX after cooldown has finished and funding is available
     * @param unlockIndex Index number of the redeemed unlock request
     */
    function redeem(uint unlockIndex) external nonReentrant whenNotPaused {
        _redeem(unlockIndex);
    }

    /**
     * @notice Redeem all sAVAX held in custody for overdue unlock requests
     */
    function redeemOverdueShares() external nonReentrant whenNotPaused {
        uint totalOverdueShares;
        uint i;
        while (i < userUnlockRequests[msg.sender].length) {
            if (_isExpiredLegacyRequest(msg.sender, i)) {
                totalOverdueShares = totalOverdueShares.add(userUnlockRequests[msg.sender][i].shareAmount);
                _removeUnlockRequest(msg.sender, i);
            } else {
                i = i.add(1);
            }
        }

        if (totalOverdueShares > 0) {
            _transfer(address(this), msg.sender, totalOverdueShares);
            emit RedeemOverdueShares(msg.sender, totalOverdueShares);
        }
    }

    /**
     * @notice Redeem sAVAX held in custody for the given unlock request
     * @param unlockIndex Unlock request array index
     */
    function redeemOverdueShares(uint unlockIndex) external nonReentrant whenNotPaused {
        require(unlockIndex < userUnlockRequests[msg.sender].length, "Invalid unlock index");
        require(_isExpiredLegacyRequest(msg.sender, unlockIndex), "Unlock request is not expired");

        uint shareAmount = userUnlockRequests[msg.sender][unlockIndex].shareAmount;
        _removeUnlockRequest(msg.sender, unlockIndex);
        _transfer(address(this), msg.sender, shareAmount);

        emit RedeemOverdueShares(msg.sender, shareAmount);
    }

    /**
     * @notice Reserve all live legacy withdrawals and burn their custody shares in one call
     * @dev Verify the complete live list and totals off-chain. ProxyAdmin may call through upgradeAndCall.
     * @param cutoff Timestamp of the pause that froze legacy requests, in seconds
     * @param sharesToBurn Sum of live legacy custody shares
     * @param avaxToReserve Sum of individually floored payouts at expectedRate, in wei
     * @param expectedRate AVAX wei per 1e18 shares used to calculate avaxToReserve
     */
    function initializeMigration(uint cutoff, uint sharesToBurn, uint avaxToReserve, uint expectedRate)
        external
        nonReentrant
        whenPaused
    {
        // EIP-1967 admin: upgradeAndCall delegates here with ProxyAdmin as msg.sender.
        address proxyAdmin;
        bytes32 adminSlot = 0xb53127684a568b3173ae13b9f8a6016e243e63b6e8ee1178d6a717850b5d6103;
        assembly { proxyAdmin := sload(adminSlot) }

        require(hasRole(DEFAULT_ADMIN_ROLE, msg.sender) || msg.sender == proxyAdmin, "DEFAULT_ADMIN_ROLE");
        // This cumulative total never decreases, so initialization cannot run twice.
        require(totalWithdrawalAvaxRequested == 0, "WITHDRAWALS_ALREADY_STARTED");
        require(cutoff <= block.timestamp, "INVALID_MIGRATION_CUTOFF");

        uint oldCooldownPeriod = cooldownPeriod;

        legacyExpiryThreshold = cutoff.sub(oldCooldownPeriod).sub(redeemPeriod);
        migrationRate = getPooledAvaxByShares(1e18);
        require(migrationRate == expectedRate, "MIGRATION_RATE_CHANGED");
        require(avaxToReserve > 0, "ZERO_WITHDRAWAL_AVAX");
        require(avaxToReserve <= sharesToBurn.mul(migrationRate).div(1e18), "RESERVE_EXCEEDS_BURNED_VALUE");

        _burnShares(address(this), sharesToBurn);
        totalPooledAvax = totalPooledAvax.sub(avaxToReserve);
        require(totalShares > 0 || totalPooledAvax == 0, "ZERO_SHARES_WITH_BACKING");

        emit Transfer(address(this), address(0), sharesToBurn);

        totalWithdrawalAvaxRequested = avaxToReserve;
        cooldownPeriod = 2 days;

        emit CooldownPeriodUpdated(oldCooldownPeriod, cooldownPeriod);
    }

    /**
     * @notice Process user deposit, mints liquid tokens and increase the pool buffer
     * @return Amount of sAVAX shares generated
     */
    function submit() public payable nonReentrant whenNotPaused returns (uint) {
        address sender = msg.sender;
        uint deposit = msg.value;

        require(deposit != 0, "ZERO_DEPOSIT");

        uint shareAmount = getSharesByPooledAvax(deposit);
        if (shareAmount == 0) {
            shareAmount = deposit;
        }

        _mintShares(sender, shareAmount);
        totalPooledAvax = totalPooledAvax.add(deposit);

        emit Transfer(address(0), sender, shareAmount);
        emit Submitted(sender, deposit, shareAmount);

        return shareAmount;
    }

    receive() external payable {
        submit();
    }


    /*********************************************************************************
     *                                                                               *
     *                             INTERNAL FUNCTIONS                                *
     *                                                                               *
     *********************************************************************************/


    /**
     * @notice Moves `amount` tokens from `sender` to `recipient`.
     * Emits a `Transfer` event.
     */
    function _transfer(address sender, address recipient, uint amount) internal {
        _transferShares(sender, recipient, amount);

        emit Transfer(sender, recipient, amount);
    }

    /**
     * @notice Sets `amount` as the allowance of `spender` over the `owner`s tokens.
     *
     * Emits an `Approval` event.
     *
     * Requirements:
     *
     * - `owner` cannot be the zero address.
     * - `spender` cannot be the zero address.
     * - the contract must not be paused.
     */
    function _approve(address owner, address spender, uint amount) internal whenNotPaused {
        require(owner != address(0), "APPROVE_FROM_ZERO_ADDRESS");
        require(spender != address(0), "APPROVE_TO_ZERO_ADDRESS");

        allowances[owner][spender] = amount;

        emit Approval(owner, spender, amount);
    }

    /**
     * @notice Moves `shareAmount` shares from `sender` to `recipient`.
     *
     * Requirements:
     *
     * - `sender` cannot be the zero address.
     * - `recipient` cannot be the zero address.
     * - `sender` must hold at least `shareAmount` shares.
     * - the contract must not be paused.
     */
    function _transferShares(address sender, address recipient, uint shareAmount) internal whenNotPaused {
        require(sender != address(0), "TRANSFER_FROM_THE_ZERO_ADDRESS");
        require(recipient != address(0), "TRANSFER_TO_THE_ZERO_ADDRESS");
        require(sender != recipient, "TRANSFER_TO_SELF");

        uint currentSenderShares = shares[sender];
        require(shareAmount <= currentSenderShares, "TRANSFER_AMOUNT_EXCEEDS_BALANCE");
        require(shareAmount > 0, "TRANSFER_ZERO_VALUE");

        if (shares[recipient] == 0) {
            stakerCount = stakerCount.add(1);
        }

        shares[sender] = currentSenderShares.sub(shareAmount);
        shares[recipient] = shares[recipient].add(shareAmount);

        if (shares[sender] == 0) {
            stakerCount = stakerCount.sub(1);
        }
    }

    /**
     * @notice Creates `shareAmount` shares and assigns them to `recipient`, increasing the total amount of shares.
     * @dev This doesn't increase the token total supply.
     *
     * Requirements:
     *
     * - `recipient` cannot be the zero address
     * - the contract must not be paused
     * - minting must not be paused
     * - total pooled AVAX cap must not be exceeded
     */
    function _mintShares(address recipient, uint shareAmount) internal whenNotPaused returns (uint) {
        require(!mintingPaused, "Minting paused");
        require(recipient != address(0), "MINT_TO_THE_ZERO_ADDRESS");
        require(shareAmount > 0, "MINT_ZERO_VALUE");

        uint avaxAmount = getPooledAvaxByShares(shareAmount);
        require(totalPooledAvax.add(avaxAmount) <= totalPooledAvaxCap, "TOTAL_POOLED_AVAX_CAP_EXCEEDED");

        if (shares[recipient] == 0) {
            stakerCount = stakerCount.add(1);
        }

        totalShares = totalShares.add(shareAmount);
        shares[recipient] = shares[recipient].add(shareAmount);

        return totalShares;
    }

    /**
     * @notice Destroys `shareAmount` shares from `account`'s holdings, decreasing the total amount of shares.
     * @dev This doesn't decrease the token total supply.
     *
     * Requirements:
     *
     * - `account` cannot be the zero address.
     * - `account` must hold at least `shareAmount` shares.
     * - caller enforces request or migration access.
     */
    function _burnShares(address account, uint shareAmount) internal returns (uint) {
        require(account != address(0), "BURN_FROM_THE_ZERO_ADDRESS");
        require(shareAmount > 0, "BURN_ZERO_VALUE");

        uint accountShares = shares[account];
        require(shareAmount <= accountShares, "BURN_AMOUNT_EXCEEDS_BALANCE");

        totalShares = totalShares.sub(shareAmount);
        shares[account] = accountShares.sub(shareAmount);

        if (shares[account] == 0) {
            stakerCount = stakerCount.sub(1);
        }

        return totalShares;
    }

    /**
     * @notice Burn a request's shares and record its fixed AVAX amount and funding position
     * @param user Request owner
     * @param index New request slot
     * @param avaxAmount Fixed withdrawal amount, in wei
     */
    function _createWithdrawal(address user, uint index, uint avaxAmount) internal {
        require(avaxAmount > 0, "ZERO_WITHDRAWAL_AVAX");
        UnlockRequest storage request = userUnlockRequests[user][index];

        _burnShares(user, request.shareAmount);
        totalPooledAvax = totalPooledAvax.sub(avaxAmount);
        require(totalShares > 0 || totalPooledAvax == 0, "ZERO_SHARES_WITH_BACKING");

        totalWithdrawalAvaxRequested = totalWithdrawalAvaxRequested.add(avaxAmount);
        userUnlockRequestAmounts[user][index] = UnlockRequestAmounts(avaxAmount, totalWithdrawalAvaxRequested);

        emit Transfer(user, address(0), request.shareAmount);
        emit WithdrawalRequested(user, request.startedAt, request.shareAmount, avaxAmount, totalWithdrawalAvaxRequested);
    }

    /**
     * @dev Legacy slots have no stored AVAX data. Live ones use the frozen rate and no FIFO position.
     */
    function _withdrawalData(address user, uint index) internal view returns (UnlockRequestAmounts memory amounts) {
        amounts = userUnlockRequestAmounts[user][index];
        UnlockRequest storage request = userUnlockRequests[user][index];

        if (amounts.avaxAmount == 0 && request.startedAt >= legacyExpiryThreshold) {
            amounts.avaxAmount = request.shareAmount.mul(migrationRate).div(1e18);
        }
    }

    /**
     * @notice Remove a request and move the last slot and its AVAX data into its place
     * @param user Request owner
     * @param index Current request index
     */
    function _removeUnlockRequest(address user, uint index) internal {
        uint lastIndex = userUnlockRequests[user].length.sub(1);
        if (index != lastIndex) {
            userUnlockRequests[user][index] = userUnlockRequests[user][lastIndex];
            userUnlockRequestAmounts[user][index] = userUnlockRequestAmounts[user][lastIndex];
        }

        delete userUnlockRequestAmounts[user][lastIndex];
        userUnlockRequests[user].pop();
    }

    /**
     * @param user Request owner
     * @param index Existing request index
     * @return Whether the legacy request expired before the migration cutoff
     */
    function _isExpiredLegacyRequest(address user, uint index) internal view returns (bool) {
        return userUnlockRequestAmounts[user][index].avaxAmount == 0
            && userUnlockRequests[user][index].startedAt < legacyExpiryThreshold;
    }

    /**
     * @param user Request owner
     * @param index Existing request index
     * @return Whether the request is mature and has sufficient funding
     */
    function _isRedeemable(address user, uint index) internal view returns (bool) {
        UnlockRequestAmounts memory amounts = _withdrawalData(user, index);
        bool funded = amounts.cumulativeEnd == 0
            ? amounts.avaxAmount <= address(this).balance
            : amounts.cumulativeEnd <= fundedWithdrawalAvax();

        return amounts.avaxAmount > 0
            && userUnlockRequests[user][index].startedAt.add(cooldownPeriod) <= block.timestamp
            && amounts.avaxAmount <= outstandingWithdrawalAvax()
            && funded;
    }

    /**
     * @notice Pay the caller's fixed AVAX withdrawal and remove the request
     * @param index Current request index
     */
    function _redeem(uint index) internal {
        require(index < userUnlockRequests[msg.sender].length, "Invalid unlock request index");
        UnlockRequest memory request = userUnlockRequests[msg.sender][index];
        UnlockRequestAmounts memory amounts = _withdrawalData(msg.sender, index);

        require(amounts.avaxAmount > 0, "NO_WITHDRAWAL_AVAX");
        require(request.startedAt.add(cooldownPeriod) <= block.timestamp, "Unlock request is not redeemable");
        require(amounts.avaxAmount <= outstandingWithdrawalAvax(), "WITHDRAWAL_EXCEEDS_OUTSTANDING");

        if (amounts.cumulativeEnd == 0) {
            require(amounts.avaxAmount <= address(this).balance, "WITHDRAWAL_NOT_FUNDED");
        } else {
            require(amounts.cumulativeEnd <= fundedWithdrawalAvax(), "WITHDRAWAL_NOT_FUNDED");
        }

        _removeUnlockRequest(msg.sender, index);
        totalWithdrawalAvaxClaimed = totalWithdrawalAvaxClaimed.add(amounts.avaxAmount);

        // Pay before the sweep checks the next request's funding boundary.
        (bool success, ) = msg.sender.call{ value: amounts.avaxAmount }("");
        require(success, "AVAX transfer failed");

        emit Redeem(msg.sender, request.startedAt, request.shareAmount, amounts.avaxAmount);
        emit WithdrawalRedeemed(msg.sender, amounts.cumulativeEnd, amounts.avaxAmount);
    }

    /*********************************************************************************
     *                                                                               *
     *                            ADMIN-ONLY FUNCTIONS                               *
     *                                                                               *
     *********************************************************************************/

    /**
     * @notice Accrue staking rewards to the pool
     */
    function accrueRewards() external payable nonReentrant {
        require(hasRole(ROLE_ACCRUE_REWARDS, msg.sender), "ROLE_ACCRUE_REWARDS");
        require(totalShares > 0, "NO_SHARES");
        require(msg.value > 0, "ZERO_ACCRUAL");
        require(
            protocolRewardShare == 0 || protocolRewardShareRecipient != address(0),
            "INVALID_PROTOCOL_REWARDS_SETTINGS"
        );

        uint protocolRewardAmount;
        uint userRewardAmount = msg.value;

        if (protocolRewardShare != 0) {
            protocolRewardAmount = msg.value.mul(protocolRewardShare).div(1e18);
            userRewardAmount = msg.value.sub(protocolRewardAmount);
        }

        totalPooledAvax = totalPooledAvax.add(userRewardAmount);

        if (protocolRewardAmount > 0) {
            (bool success, ) = protocolRewardShareRecipient.call{ value: protocolRewardAmount}("");
            require(success, "AVAX_TRANSFER_FAILED");
        }

        emit AccrueRewards(userRewardAmount, protocolRewardAmount);
    }

    /**
     * @notice Withdraw AVAX from the contract for delegation
     * @param amount Amount of AVAX to withdraw
     */
    function withdraw(uint amount) external nonReentrant {
        require(hasRole(ROLE_WITHDRAW, msg.sender), "ROLE_WITHDRAW");
        require(amount <= withdrawableAvax(), "AVAX_RESERVED_FOR_WITHDRAWALS");

        (bool success, ) = msg.sender.call{ value: amount }("");
        require(success, "AVAX transfer failed");

        emit Withdraw(msg.sender, amount);
    }

    /**
     * @notice Deposit AVAX into the contract without minting sAVAX
     */
    function deposit() external payable nonReentrant {
        require(hasRole(ROLE_DEPOSIT, msg.sender), "ROLE_DEPOSIT");
        require(msg.value > 0, "Zero value");

        emit Deposit(msg.sender, msg.value);
    }

    /**
     * @notice Update the minimum withdrawal age for existing and future requests
     * @dev On upgraded proxies, migration must be initialized first
     * @param newCooldownPeriod New cooldown period, in seconds
     */
    function setCooldownPeriod(uint newCooldownPeriod) external {
        require(hasRole(DEFAULT_ADMIN_ROLE, msg.sender), "DEFAULT_ADMIN_ROLE");

        // Fresh deployments have no legacy redeem window.
        require(redeemPeriod == 0 || migrationRate > 0, "MIGRATION_NOT_INITIALIZED");

        uint oldCooldownPeriod = cooldownPeriod;
        cooldownPeriod = newCooldownPeriod;

        emit CooldownPeriodUpdated(oldCooldownPeriod, newCooldownPeriod);
    }

    /**
     * @notice Set a upper limit for the total pooled AVAX amount
     * @param newTotalPooledAvaxCap The pool cap
     */
    function setTotalPooledAvaxCap(uint newTotalPooledAvaxCap) external {
        require(hasRole(ROLE_SET_TOTAL_POOLED_AVAX_CAP, msg.sender), "ROLE_SET_TOTAL_POOLED_AVAX_CAP");

        uint oldTotalPooledAvaxCap = totalPooledAvaxCap;
        totalPooledAvaxCap = newTotalPooledAvaxCap;

        emit TotalPooledAvaxCapUpdated(oldTotalPooledAvaxCap, newTotalPooledAvaxCap);
    }

    /**
     * @notice Set the address where the protocol reward share is sent to
     * @param newProtocolRewardShareRecipient Address of the new protocol reward share recipient
     */
    function setProtocolRewardShareRecipient(address payable newProtocolRewardShareRecipient) external {
        require(hasRole(DEFAULT_ADMIN_ROLE, msg.sender), "DEFAULT_ADMIN_ROLE");

        if (newProtocolRewardShareRecipient == address(0)) {
            require(protocolRewardShare == 0, "NON_ZERO_PROTOCOL_REWARD_SHARE");
        }

        emit ProtocolRewardShareRecipientUpdated(protocolRewardShareRecipient, newProtocolRewardShareRecipient);
        protocolRewardShareRecipient = newProtocolRewardShareRecipient;
    }

    /**
     * @notice Set the protocol reward share percentage
     * @param newProtocolRewardShare New protocol reward share percentage
     */
    function setProtocolRewardShare(uint newProtocolRewardShare) external {
        require(hasRole(DEFAULT_ADMIN_ROLE, msg.sender), "DEFAULT_ADMIN_ROLE");
        require(newProtocolRewardShare <= 1e18, "PROTOCOL_REWARD_SHARE_TOO_LARGE");

        if (newProtocolRewardShare != 0) {
            require(protocolRewardShareRecipient != address(0), "PROTOCOL_REWARD_SHARE_RECIPIENT_NOT_SET");
        }

        emit ProtocolRewardShareUpdated(protocolRewardShare, newProtocolRewardShare);
        protocolRewardShare = newProtocolRewardShare;
    }

    /**
     * @notice Stop pool routine operations
     */
    function pause() external {
        require(hasRole(ROLE_PAUSE, msg.sender), "ROLE_PAUSE");

        _pause();
    }

    /**
     * @notice Resume pool routine operations
     */
    function resume() external {
        require(hasRole(ROLE_RESUME, msg.sender), "ROLE_RESUME");

        _unpause();
    }

    /**
     * @notice Stop minting
     */
    function pauseMinting() external {
        require(hasRole(ROLE_PAUSE_MINTING, msg.sender), "ROLE_PAUSE_MINTING");
        require(!mintingPaused, "Minting is already paused");

        mintingPaused = true;
        emit MintingPaused(msg.sender);
    }

    /**
     * @notice Resume minting
     */
    function resumeMinting() external {
        require(hasRole(ROLE_RESUME_MINTING, msg.sender), "ROLE_RESUME_MINTING");
        require(mintingPaused, "Minting is not paused");

        mintingPaused = false;
        emit MintingResumed(msg.sender);
    }
}
