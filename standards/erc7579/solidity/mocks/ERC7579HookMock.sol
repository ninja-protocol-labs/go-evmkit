// SPDX-License-Identifier: MIT
// go-evmkit test implementation: an ERC-7579 hook logging every preCheck and postCheck, with hookData counting checks per account. Never deploy it outside a testnet.

pragma solidity ^0.8.26;

import {IERC7579Hook, MODULE_TYPE_HOOK} from "../interfaces/draft-IERC7579.sol";

contract ERC7579HookMock is IERC7579Hook {
    mapping(address account => bool) public installed;
    mapping(address account => uint256) public checks;

    event PreCheck(address indexed account, address msgSender, uint256 value, bytes4 selector);
    event PostCheck(address indexed account, bytes hookData);

    error ERC7579HookMockAlreadyInstalled(address account);
    error ERC7579HookMockNotInstalled(address account);

    function onInstall(bytes calldata) external {
        require(!installed[msg.sender], ERC7579HookMockAlreadyInstalled(msg.sender));
        installed[msg.sender] = true;
    }

    function onUninstall(bytes calldata) external {
        require(installed[msg.sender], ERC7579HookMockNotInstalled(msg.sender));
        delete installed[msg.sender];
    }

    function isModuleType(uint256 moduleTypeId) external pure returns (bool) {
        return moduleTypeId == MODULE_TYPE_HOOK;
    }

    function preCheck(address msgSender, uint256 value, bytes calldata msgData) external returns (bytes memory) {
        emit PreCheck(msg.sender, msgSender, value, bytes4(msgData));
        return abi.encode(++checks[msg.sender]);
    }

    function postCheck(bytes calldata hookData) external {
        emit PostCheck(msg.sender, hookData);
    }
}
