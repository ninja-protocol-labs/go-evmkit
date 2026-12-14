// go-evmkit test implementation: the aggregated signature is the concatenation of every op's userOpHash. Never deploy it outside a testnet.
// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.28;

import "../interfaces/IAggregator.sol";
import "../interfaces/IEntryPoint.sol";

contract ERC4337AggregatorMock is IAggregator {
    IEntryPoint public immutable entryPoint;

    constructor(IEntryPoint anEntryPoint) {
        entryPoint = anEntryPoint;
    }

    function validateSignatures(PackedUserOperation[] calldata userOps, bytes calldata signature) external view {
        require(keccak256(signature) == keccak256(aggregateSignatures(userOps)), "ERC4337AggregatorMock: signature mismatch");
    }

    function validateUserOpSignature(PackedUserOperation calldata) external pure returns (bytes memory) {
        return "";
    }

    function aggregateSignatures(PackedUserOperation[] calldata userOps) public view returns (bytes memory aggregatedSignature) {
        for (uint256 i = 0; i < userOps.length; i++) {
            aggregatedSignature = bytes.concat(aggregatedSignature, entryPoint.getUserOpHash(userOps[i]));
        }
    }
}
