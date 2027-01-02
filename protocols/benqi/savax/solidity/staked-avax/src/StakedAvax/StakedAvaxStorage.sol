// SPDX-License-Identifier: GPL-3.0

pragma solidity 0.6.12;


contract StakedAvaxStorage {
    struct UnlockRequest {
        // The timestamp at which the `shareAmount` was requested to be unlocked
        uint startedAt;

        // The original requested shares, including shares already burned
        uint shareAmount;
    }

    struct WithdrawalRequest {
        // Original request timestamp, in seconds
        uint startedAt;
        // Original share amount, retained after burning
        uint shareAmount;
        // Fixed AVAX amount in wei; zero for expired legacy requests
        uint avaxAmount;
        // Cumulative AVAX funding position, in wei; zero for legacy requests
        uint cumulativeEnd;
    }

    bytes32 public constant ROLE_WITHDRAW = keccak256("ROLE_WITHDRAW");
    bytes32 public constant ROLE_PAUSE = keccak256("ROLE_PAUSE");
    bytes32 public constant ROLE_RESUME = keccak256("ROLE_RESUME");
    bytes32 public constant ROLE_ACCRUE_REWARDS = keccak256("ROLE_ACCRUE_REWARDS");
    bytes32 public constant ROLE_DEPOSIT = keccak256("ROLE_DEPOSIT");
    bytes32 public constant ROLE_PAUSE_MINTING = keccak256("ROLE_PAUSE_MINTING");
    bytes32 public constant ROLE_RESUME_MINTING = keccak256("ROLE_RESUME_MINTING");
    bytes32 public constant ROLE_SET_TOTAL_POOLED_AVAX_CAP = keccak256("ROLE_SET_TOTAL_POOLED_AVAX_CAP");

    // AVAX backing outstanding shares, excluding fixed withdrawals
    uint public totalPooledAvax;

    // The total number of sAVAX shares
    uint public totalShares;

    /**
     * @dev sAVAX balances are shares. Their AVAX value uses active backing, excluding
     * fixed withdrawal liabilities: shares[account] * totalPooledAvax / totalShares.
    */
    mapping(address => uint256) internal shares;

    // Allowances are nominated in tokens, not token shares.
    mapping(address => mapping(address => uint256)) internal allowances;

    // Minimum age of an AVAX withdrawal
    uint public cooldownPeriod;

    // Legacy window, retained for migration initialization
    uint internal redeemPeriod;

    // User-specific details of requested AVAX unlocks
    mapping(address => UnlockRequest[]) public userUnlockRequests;

    // Retired custody counter; keep the storage slot
    mapping(address => uint) internal userSharesInCustody;

    // Retired rate history; keep the storage slot
    mapping(uint => uint) internal historicalExchangeRatesByTimestamp;

    // An ordered list of `historicalExchangeRates` keys
    uint[] internal historicalExchangeRateTimestamps;

    // Set if minting has been paused
    bool public mintingPaused;

    // Cap on active backing, excluding fixed withdrawals
    uint public totalPooledAvaxCap;

    // Number of wallets which have sAVAX
    uint public stakerCount;

    // The percentage of accrued rewards that are paid to the protocol. 0-1e18 for 0-100 %.
    uint public protocolRewardShare;

    // Recipient address of the protocol rewards
    address payable public protocolRewardShareRecipient;

    struct UnlockRequestAmounts {
        // Fixed AVAX amount in wei; zero for legacy requests
        uint avaxAmount;
        // Cumulative AVAX funding position, in wei; zero for legacy requests
        uint cumulativeEnd;
    }

    /// @dev Fixed AVAX data at each owner's current request index
    mapping(address => mapping(uint => UnlockRequestAmounts)) internal userUnlockRequestAmounts;

    /// @notice Cumulative AVAX assigned to withdrawal requests, in wei
    uint public totalWithdrawalAvaxRequested;

    /// @notice Cumulative AVAX paid through redemption, in wei
    uint public totalWithdrawalAvaxClaimed;

    /// @notice Legacy requests started before this timestamp are expired
    uint public legacyExpiryThreshold;

    /// @notice AVAX wei per 1e18 shares, frozen at migration initialization
    uint public migrationRate;
}
