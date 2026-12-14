// SPDX-License-Identifier: MIT
// go-evmkit test implementation: a call target for ERC-7579 executions that logs who called it, or reverts on demand. Never deploy it outside a testnet.

pragma solidity ^0.8.26;

contract ERC7579TargetMock {
    event Hit(address indexed sender, address indexed self, uint256 value, uint256 tag);

    error ERC7579TargetMockFailed(uint256 tag);

    function hit(uint256 tag) external payable returns (uint256) {
        emit Hit(msg.sender, address(this), msg.value, tag);
        return tag * 2;
    }

    function fail(uint256 tag) external pure {
        revert ERC7579TargetMockFailed(tag);
    }
}
