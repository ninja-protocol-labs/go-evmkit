// SPDX-License-Identifier: MIT
// go-evmkit test implementation: an ERC-7575 share token that any linked entry point may mint and burn. Never deploy it outside a testnet.

pragma solidity ^0.8.24;

import {ERC20} from "../ERC20.sol";
import {IERC7575Share} from "../interfaces/IERC7575.sol";
import {IERC165} from "../interfaces/IERC165.sol";

contract ERC7575ShareMock is ERC20, IERC7575Share, IERC165 {
    mapping(address asset => address) public vault;
    mapping(address entryPoint => bool) public isEntryPoint;

    event VaultUpdate(address indexed asset, address vault);

    error ERC7575ShareMockUnauthorized(address caller);

    constructor(string memory name_, string memory symbol_) ERC20(name_, symbol_) {}

    function updateVault(address asset, address vault_) external {
        isEntryPoint[vault[asset]] = false;
        vault[asset] = vault_;
        isEntryPoint[vault_] = true;
        emit VaultUpdate(asset, vault_);
    }

    function mint(address to, uint256 amount) external {
        require(isEntryPoint[msg.sender], ERC7575ShareMockUnauthorized(msg.sender));
        _mint(to, amount);
    }

    function burn(address from, uint256 amount) external {
        require(isEntryPoint[msg.sender], ERC7575ShareMockUnauthorized(msg.sender));
        _burn(from, amount);
    }

    function supportsInterface(bytes4 interfaceId) external pure returns (bool) {
        return interfaceId == type(IERC7575Share).interfaceId || interfaceId == type(IERC165).interfaceId;
    }
}
