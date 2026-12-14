// go-evmkit test implementation: an account that defers every signature check to its aggregator and runs execute(target, value, data). Never deploy it outside a testnet.
// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.28;

import "../interfaces/IAccount.sol";
import "../interfaces/IEntryPoint.sol";

contract ERC4337AggregatedAccountMock is IAccount {
    IEntryPoint public immutable entryPoint;
    address public immutable aggregator;

    constructor(IEntryPoint anEntryPoint, address anAggregator) {
        entryPoint = anEntryPoint;
        aggregator = anAggregator;
    }

    function validateUserOp(PackedUserOperation calldata, bytes32, uint256 missingAccountFunds) external returns (uint256) {
        require(msg.sender == address(entryPoint), "ERC4337AggregatedAccountMock: not from EntryPoint");
        if (missingAccountFunds > 0) {
            (bool ok,) = payable(msg.sender).call{value: missingAccountFunds}("");
            (ok);
        }
        return uint256(uint160(aggregator));
    }

    function execute(address target, uint256 value, bytes calldata data) external {
        require(msg.sender == address(entryPoint), "ERC4337AggregatedAccountMock: not from EntryPoint");
        (bool ok, bytes memory ret) = target.call{value: value}(data);
        if (!ok) {
            assembly ("memory-safe") {
                revert(add(ret, 32), mload(ret))
            }
        }
    }

    receive() external payable {}
}
