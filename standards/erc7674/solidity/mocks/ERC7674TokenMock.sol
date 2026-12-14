// go-evmkit test implementation: OpenZeppelin ERC20TemporaryApproval with an open mint. Never deploy it outside a testnet.
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {ERC20} from "../ERC20.sol";
import {ERC20TemporaryApproval} from "../ERC20TemporaryApproval.sol";

contract ERC7674TokenMock is ERC20TemporaryApproval {
    constructor(string memory name_, string memory symbol_) ERC20(name_, symbol_) {}

    function mint(address to, uint256 value) external {
        _mint(to, value);
    }
}
