// SPDX-License-Identifier: BUSL-1.1
pragma solidity ^0.8.20;

/* ========== IMPORTS ========== */

import {EnumerableSet} from "../lib/openzeppelin-contracts/contracts/utils/structs/EnumerableSet.sol";
import {IStakingManagerRouter} from "./interfaces/IStakingManagerRouter.sol";
import {StakingManagerStorage} from "./StakingManagerStorage.sol";
import {IValidatorManager} from "./interfaces/IValidatorManager.sol";
import {IPauserRegistry} from "./interfaces/IPauserRegistry.sol";
import {IStakingAccountant} from "./interfaces/IStakingAccountant.sol";
import {IKHYPEToken} from "./interfaces/IKHYPE.sol";
import {InvalidAddress, InvalidMinStakeAmount, InvalidMaxStakeAmount, InvalidStakingLimit} from "./Errors.sol";

/* ========== CUSTOM ERRORS ========== */

error SelectorNotFound(bytes4 selector);
error FacetAddressZero();
error FacetHasNoCode(address facet);
error SelectorAlreadyExists(bytes4 selector);
error SelectorDoesNotExist(bytes4 selector);
error InvalidFacetCutAction();
error NoSelectorsProvided();
error FacetHasNoSelectors();
error UnauthorizedFacetRegistry();

/**
 * @title StakingManagerRouter
 * @notice Diamond-like router for modular StakingManager architecture
 * @dev Routes function calls to appropriate facets based on selector
 * @dev Inherits StakingManagerStorage to share state with facets
 * @dev UPGRADE-SAFE: Router storage uses EIP-1967 style fixed slots
 *
 * Architecture:
 * - Router holds all storage (StakingManagerStorage)
 * - Facets contain logic but use delegatecall to access Router's storage
 * - Selectors map to facet addresses for routing
 * - Router-specific storage uses fixed slots (not sequential) for upgrade safety
 *
 * Benefits:
 * - Contract size limit bypass (each facet < 24KB)
 * - Modular upgrades (upgrade individual facets)
 * - Shared storage across all facets
 * - Gas efficient (single proxy, no cross-contract calls)
 * - UPGRADE-COMPATIBLE with existing StakingManager
 */
contract StakingManagerRouter is StakingManagerStorage, IStakingManagerRouter {
    using EnumerableSet for EnumerableSet.AddressSet;
    using EnumerableSet for EnumerableSet.Bytes32Set;

    /* ========== ROUTER STORAGE (EIP-7201 NAMESPACED) ========== */

    /// @dev EIP-7201 namespaced storage position for router data
    /// @dev keccak256(abi.encode(uint256(keccak256("kinetiq.storage.StakingManagerRouter")) - 1)) & ~bytes32(uint256(0xff))
    bytes32 private constant ROUTER_STORAGE_SLOT = 0x6703230243aeaed607941838c2f5bc686bffc74bf56dd55c6dc07acd381c6a00;

    /**
     * @dev Router storage structure - stored at fixed slot
     * @param selectorToFacet Mapping of function selector to facet address
     * @param facetAddresses Set of all registered facet addresses
     * @param facetSelectors Mapping of facet address to its selectors
     * @param facetRegistry Address of the FacetRegistry authorized to manage facets
     */
    struct RouterStorage {
        mapping(bytes4 => address) selectorToFacet;
        EnumerableSet.AddressSet facetAddresses;
        mapping(address => EnumerableSet.Bytes32Set) facetSelectors;
        address facetRegistry;
    }

    /**
     * @dev Returns the router storage pointer
     */
    function _getRouterStorage() private pure returns (RouterStorage storage rs) {
        bytes32 slot = ROUTER_STORAGE_SLOT;
        assembly {
            rs.slot := slot
        }
    }

    /**
     * @dev Modifier to restrict access to facet registry only
     */
    modifier onlyRegistry() {
        RouterStorage storage rs = _getRouterStorage();
        if (msg.sender != rs.facetRegistry) {
            revert UnauthorizedFacetRegistry();
        }
        _;
    }

    /* ========== EVENTS ========== */

    event FacetRegistrySet(address indexed oldRegistry, address indexed newRegistry);

    /* ========== CONSTRUCTOR ========== */

    /// @custom:oz-upgrades-unsafe-allow constructor
    constructor() {
        _disableInitializers();
    }

    /* ========== INITIALIZATION ========== */

    /**
     * @notice Initialize the router (matches original StakingManager signature for upgrade compatibility)
     * @param admin Address to be granted admin role
     * @param operator Address to be granted operator role
     * @param manager Address to be granted manager role
     * @param _pauserRegistry Address of the pauser registry contract
     * @param _token Address of the kHYPE token contract
     * @param _validatorManager Address of the validator manager contract
     * @param _stakingAccountant Address of the staking accountant contract
     * @param _treasury Address of the treasury
     * @param _minStakeAmount Minimum stake amount
     * @param _maxStakeAmount Maximum stake amount (0 = unlimited)
     * @param _stakingLimit Maximum total staking limit (0 = unlimited)
     * @param _hypeTokenId Token ID for HYPE on L1
     * @dev This matches the original StakingManager.initialize() signature for upgrade compatibility
     */
    function initialize(
        address admin,
        address operator,
        address manager,
        address _pauserRegistry,
        address _token,
        address _validatorManager,
        address _stakingAccountant,
        address _treasury,
        uint256 _minStakeAmount,
        uint256 _maxStakeAmount,
        uint256 _stakingLimit,
        uint64 _hypeTokenId
    ) public initializer {
        // Validate addresses
        if (_pauserRegistry == address(0)) revert InvalidAddress();
        if (_token == address(0)) revert InvalidAddress();
        if (_validatorManager == address(0)) revert InvalidAddress();
        if (_stakingAccountant == address(0)) revert InvalidAddress();
        if (admin == address(0)) revert InvalidAddress();
        if (operator == address(0)) revert InvalidAddress();
        if (manager == address(0)) revert InvalidAddress();
        if (_treasury == address(0)) revert InvalidAddress();

        // Validate staking parameters
        if (_minStakeAmount == 0) revert InvalidMinStakeAmount();
        if (_maxStakeAmount > 0) {
            if (_maxStakeAmount <= _minStakeAmount) {
                revert InvalidMaxStakeAmount();
            }
        }
        if (_stakingLimit > 0) {
            if (_stakingLimit <= _maxStakeAmount || _stakingLimit <= _minStakeAmount) revert InvalidStakingLimit();
        }

        // Initialize OpenZeppelin contracts
        __AccessControlEnumerable_init();
        __ReentrancyGuard_init();

        // Set contract references
        pauserRegistry = IPauserRegistry(_pauserRegistry);
        tokenAddress = IKHYPEToken(_token);
        validatorManager = IValidatorManager(_validatorManager);
        stakingAccountant = IStakingAccountant(_stakingAccountant);

        // Set roles
        _grantRole(DEFAULT_ADMIN_ROLE, admin);
        _grantRole(OPERATOR_ROLE, operator);
        _grantRole(MANAGER_ROLE, manager);
        _grantRole(TREASURY_ROLE, _treasury);

        // Set parameters
        treasury = _treasury;
        HYPE_TOKEN_ID = _hypeTokenId;
        minStakeAmount = _minStakeAmount;
        maxStakeAmount = _maxStakeAmount;
        stakingLimit = _stakingLimit;

        // Default configurations
        unstakeFeeRate = 10; // 0.1%
        withdrawalDelay = 7 days;
        quickWithdrawalDelay = 36 hours;
        whitelistEnabled = true;
    }

    /* ========== FALLBACK ========== */

    /**
     * @notice Routes calls to appropriate facet via delegatecall
     * @dev All function calls except router management are routed here
     */
    fallback() external payable {
        RouterStorage storage rs = _getRouterStorage();
        address facet = rs.selectorToFacet[msg.sig];
        if (facet == address(0)) revert SelectorNotFound(msg.sig);

        assembly {
            // Copy calldata to memory
            calldatacopy(0, 0, calldatasize())

            // Delegatecall to facet
            let result := delegatecall(gas(), facet, 0, calldatasize(), 0, 0)

            // Copy return data
            returndatacopy(0, 0, returndatasize())

            // Return or revert based on result
            switch result
            case 0 {
                revert(0, returndatasize())
            }
            default {
                return(0, returndatasize())
            }
        }
    }

    /**
     * @notice Accept ETH transfers
     */
    receive() external payable {}

    /* ========== VIEW FUNCTIONS ========== */

    /**
     * @notice Get facet address for a selector
     */
    function getFacetAddress(bytes4 selector) external view override returns (address) {
        return _getRouterStorage().selectorToFacet[selector];
    }

    /**
     * @notice Get all facets with their selectors
     */
    function getFacets() external view override returns (Facet[] memory) {
        RouterStorage storage rs = _getRouterStorage();
        uint256 facetCount = rs.facetAddresses.length();
        Facet[] memory facets = new Facet[](facetCount);

        for (uint256 i = 0; i < facetCount; i++) {
            address facetAddr = rs.facetAddresses.at(i);
            bytes4[] memory selectors = _getSelectorsForFacet(facetAddr);
            facets[i] = Facet({facetAddress: facetAddr, selectors: selectors});
        }

        return facets;
    }

    /**
     * @notice Get all selectors for a facet
     */
    function getFacetSelectors(address facet) external view override returns (bytes4[] memory) {
        return _getSelectorsForFacet(facet);
    }

    /**
     * @notice Get all facet addresses
     */
    function getFacetAddresses() external view override returns (address[] memory) {
        RouterStorage storage rs = _getRouterStorage();
        uint256 count = rs.facetAddresses.length();
        address[] memory addresses = new address[](count);
        for (uint256 i = 0; i < count; i++) {
            addresses[i] = rs.facetAddresses.at(i);
        }
        return addresses;
    }

    /**
     * @notice Check if selector is supported
     */
    function supportsSelector(bytes4 selector) external view override returns (bool) {
        return _getRouterStorage().selectorToFacet[selector] != address(0);
    }

    /**
     * @notice Get the current facet registry address
     */
    function getFacetRegistry() external view returns (address) {
        return _getRouterStorage().facetRegistry;
    }

    /* ========== ADMIN FUNCTIONS ========== */

    /**
     * @notice Set the facet registry address
     * @param registry Address of the FacetRegistry contract
     * @dev Only callable by admin. Set to address(0) to disable registry access.
     */
    function setFacetRegistry(address registry) external onlyRole(DEFAULT_ADMIN_ROLE) {
        RouterStorage storage rs = _getRouterStorage();
        address oldRegistry = rs.facetRegistry;
        rs.facetRegistry = registry;
        emit FacetRegistrySet(oldRegistry, registry);
    }

    /**
     * @notice Execute facet cuts
     * @dev Only callable by FacetRegistry — sole authority for facet management
     */
    function diamondCut(FacetCut[] calldata cuts) external override onlyRegistry {
        _diamondCut(cuts);
    }

    /* ========== INTERNAL FUNCTIONS ========== */

    function _diamondCut(FacetCut[] calldata cuts) internal {
        for (uint256 i = 0; i < cuts.length; i++) {
            FacetCut calldata cut = cuts[i];

            if (cut.action == FacetCutAction.Add) {
                _addFacet(cut.facetAddress, cut.selectors);
            } else if (cut.action == FacetCutAction.Replace) {
                _replaceFacet(cut.facetAddress, cut.selectors);
            } else if (cut.action == FacetCutAction.Remove) {
                _removeSelectors(cut.selectors);
            } else {
                revert InvalidFacetCutAction();
            }
        }

        emit DiamondCut(cuts);
    }

    function _addFacet(address facet, bytes4[] calldata selectors) internal {
        if (facet == address(0)) revert FacetAddressZero();
        if (facet.code.length == 0) revert FacetHasNoCode(facet);

        RouterStorage storage rs = _getRouterStorage();
        rs.facetAddresses.add(facet);

        for (uint256 i = 0; i < selectors.length; i++) {
            bytes4 selector = selectors[i];
            if (rs.selectorToFacet[selector] != address(0)) {
                revert SelectorAlreadyExists(selector);
            }

            rs.selectorToFacet[selector] = facet;
            rs.facetSelectors[facet].add(bytes32(selector));
        }

        emit FacetAdded(facet, selectors);
    }

    function _replaceFacet(address newFacet, bytes4[] calldata selectors) internal {
        if (newFacet == address(0)) revert FacetAddressZero();
        if (newFacet.code.length == 0) revert FacetHasNoCode(newFacet);

        RouterStorage storage rs = _getRouterStorage();
        rs.facetAddresses.add(newFacet);

        for (uint256 i = 0; i < selectors.length; i++) {
            bytes4 selector = selectors[i];
            address oldFacet = rs.selectorToFacet[selector];

            if (oldFacet == address(0)) {
                revert SelectorDoesNotExist(selector);
            }

            // Remove from old facet
            rs.facetSelectors[oldFacet].remove(bytes32(selector));

            // Clean up old facet if no selectors remain
            if (rs.facetSelectors[oldFacet].length() == 0) {
                rs.facetAddresses.remove(oldFacet);
            }

            // Add to new facet
            rs.selectorToFacet[selector] = newFacet;
            rs.facetSelectors[newFacet].add(bytes32(selector));
        }

        emit FacetReplaced(address(0), newFacet, selectors);
    }

    function _removeSelectors(bytes4[] calldata selectors) internal {
        RouterStorage storage rs = _getRouterStorage();
        for (uint256 i = 0; i < selectors.length; i++) {
            bytes4 selector = selectors[i];
            address facet = rs.selectorToFacet[selector];

            if (facet == address(0)) {
                revert SelectorDoesNotExist(selector);
            }

            delete rs.selectorToFacet[selector];
            rs.facetSelectors[facet].remove(bytes32(selector));

            // Clean up facet if no selectors remain
            if (rs.facetSelectors[facet].length() == 0) {
                rs.facetAddresses.remove(facet);
            }
        }

        emit FacetRemoved(address(0), selectors);
    }

    function _getSelectorsForFacet(address facet) internal view returns (bytes4[] memory) {
        RouterStorage storage rs = _getRouterStorage();
        uint256 count = rs.facetSelectors[facet].length();
        bytes4[] memory selectors = new bytes4[](count);

        for (uint256 i = 0; i < count; i++) {
            selectors[i] = bytes4(rs.facetSelectors[facet].at(i));
        }

        return selectors;
    }
}
