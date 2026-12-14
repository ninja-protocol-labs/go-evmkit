// SPDX-License-Identifier: MIT
// go-evmkit test implementation: an OpenZeppelin AccountERC7579Hooked bound to EntryPoint v0.8 that installs its first validator in the constructor. Never deploy it outside a testnet.

pragma solidity ^0.8.26;

import {IEntryPoint} from "../interfaces/IERC4337.sol";
import {MODULE_TYPE_VALIDATOR} from "../interfaces/draft-IERC7579.sol";
import {AccountERC7579Hooked} from "../account/extensions/draft-AccountERC7579Hooked.sol";

contract ERC7579AccountMock is AccountERC7579Hooked {
    constructor(address validator, bytes memory initData) {
        _installModule(MODULE_TYPE_VALIDATOR, validator, initData);
    }

    function entryPoint() public view virtual override returns (IEntryPoint) {
        return IEntryPoint(0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108);
    }
}
