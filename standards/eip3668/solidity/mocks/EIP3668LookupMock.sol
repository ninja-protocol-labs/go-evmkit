// SPDX-License-Identifier: CC0-1.0
// go-evmkit test implementation: an EIP-3668 contract whose gateway answers are signed by a fixed signer, with chained lookups and a non-CCIP-aware nested call. Never deploy it outside a testnet.

pragma solidity ^0.8.20;

contract EIP3668LookupMock {
    error OffchainLookup(address sender, string[] urls, bytes callData, bytes4 callbackFunction, bytes extraData);
    error ResponseExpired(uint64 expires);
    error InvalidSigner(address recovered);

    address public immutable signer;

    constructor(address signer_) {
        signer = signer_;
    }

    // Asks the gateway about query; each answer becomes the next query until rounds run out.
    function lookup(string[] calldata urls, bytes calldata query, uint256 rounds) external view returns (bytes memory) {
        revert OffchainLookup(address(this), urls, query, this.lookupCallback.selector, abi.encode(urls, query, rounds));
    }

    // Checks the gateway's EIP-191 version 0 signature over (this, expires, query, result) before trusting result.
    function lookupCallback(bytes calldata response, bytes calldata extraData) external view returns (bytes memory) {
        (string[] memory urls, bytes memory query, uint256 rounds) = abi.decode(extraData, (string[], bytes, uint256));
        (bytes memory result, uint64 expires, bytes memory sig) = abi.decode(response, (bytes, uint64, bytes));
        if (block.timestamp > expires) {
            revert ResponseExpired(expires);
        }
        bytes32 digest = keccak256(abi.encodePacked(hex"1900", address(this), expires, keccak256(query), keccak256(result)));
        bytes32 r;
        bytes32 s;
        uint8 v;
        assembly {
            r := mload(add(sig, 32))
            s := mload(add(sig, 64))
            v := byte(0, mload(add(sig, 96)))
        }
        address recovered = sig.length == 65 ? ecrecover(digest, v, r, s) : address(0);
        if (recovered != signer || recovered == address(0)) {
            revert InvalidSigner(recovered);
        }
        if (rounds > 1) {
            revert OffchainLookup(address(this), urls, result, this.lookupCallback.selector, abi.encode(urls, result, rounds - 1));
        }
        return result;
    }

    // Calls target.lookup and bubbles its revert as is, the behaviour the spec forbids for CCIP-aware callers.
    function nested(address target, string[] calldata urls, bytes calldata query) external view returns (bytes memory) {
        (bool ok, bytes memory ret) = target.staticcall(abi.encodeCall(this.lookup, (urls, query, 1)));
        if (!ok) {
            assembly {
                revert(add(ret, 32), mload(ret))
            }
        }
        return abi.decode(ret, (bytes));
    }
}
