// SPDX-License-Identifier: MIT
// go-evmkit test implementation: an 18-decimal ERC-1363 token anyone may mint or burn. Never deploy it outside a testnet.

pragma solidity ^0.8.20;

import {ERC20} from "../ERC20.sol";
import {ERC1363} from "../ERC1363.sol";

contract ERC1363TokenMock is ERC1363 {
    constructor(string memory name_, string memory symbol_) ERC20(name_, symbol_) {}

    function mint(address to, uint256 amount) external {
        _mint(to, amount);
    }

    function burn(address from, uint256 amount) external {
        _burn(from, amount);
    }
}
