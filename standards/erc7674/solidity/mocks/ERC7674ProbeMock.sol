// go-evmkit test implementation: holds tokens and spends a temporary allowance to itself inside one transaction. Never deploy it outside a testnet.
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {IERC7674} from "../interfaces/IERC7674.sol";

contract ERC7674ProbeMock {
    event Probed(uint256 allowanceAfterApprove, uint256 allowanceAfterSpend);

    function approve(IERC7674 token, uint256 value) external {
        token.approve(address(this), value);
    }

    function run(IERC7674 token, address to, uint256 temporary, uint256 spend) external returns (uint256, uint256) {
        token.temporaryApprove(address(this), temporary);
        uint256 before = token.allowance(address(this), address(this));
        token.transferFrom(address(this), to, spend);
        uint256 afterSpend = token.allowance(address(this), address(this));
        emit Probed(before, afterSpend);
        return (before, afterSpend);
    }
}
