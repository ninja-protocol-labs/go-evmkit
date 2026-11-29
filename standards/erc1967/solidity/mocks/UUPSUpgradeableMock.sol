// SPDX-License-Identifier: MIT
// go-evmkit test implementation: UUPS with an open _authorizeUpgrade. Never deploy it outside a testnet.

pragma solidity ^0.8.22;

import {UUPSUpgradeable} from "../proxy/utils/UUPSUpgradeable.sol";

contract UUPSUpgradeableMock is UUPSUpgradeable {
    uint256 public immutable version;

    constructor(uint256 version_) {
        version = version_;
    }

    function _authorizeUpgrade(address) internal override {}
}
