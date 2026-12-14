// SPDX-License-Identifier: MIT
// go-evmkit test implementation: an ERC-7579 executor letting one operator per account call executeFromExecutor. Never deploy it outside a testnet.

pragma solidity ^0.8.26;

import {IERC7579Module, IERC7579Execution, MODULE_TYPE_EXECUTOR} from "../interfaces/draft-IERC7579.sol";

contract ERC7579ExecutorMock is IERC7579Module {
    mapping(address account => address) public operators;

    error ERC7579ExecutorMockAlreadyInstalled(address account);
    error ERC7579ExecutorMockNotInstalled(address account);
    error ERC7579ExecutorMockInvalidOperator();
    error ERC7579ExecutorMockUnauthorized(address caller);

    function onInstall(bytes calldata data) external {
        require(operators[msg.sender] == address(0), ERC7579ExecutorMockAlreadyInstalled(msg.sender));
        require(data.length == 20 && address(bytes20(data)) != address(0), ERC7579ExecutorMockInvalidOperator());
        operators[msg.sender] = address(bytes20(data));
    }

    function onUninstall(bytes calldata) external {
        require(operators[msg.sender] != address(0), ERC7579ExecutorMockNotInstalled(msg.sender));
        delete operators[msg.sender];
    }

    function isModuleType(uint256 moduleTypeId) external pure returns (bool) {
        return moduleTypeId == MODULE_TYPE_EXECUTOR;
    }

    function execute(
        address account,
        bytes32 mode,
        bytes calldata executionCalldata
    ) external payable returns (bytes[] memory) {
        require(
            operators[account] != address(0) && operators[account] == msg.sender,
            ERC7579ExecutorMockUnauthorized(msg.sender)
        );
        return IERC7579Execution(account).executeFromExecutor{value: msg.value}(mode, executionCalldata);
    }
}
