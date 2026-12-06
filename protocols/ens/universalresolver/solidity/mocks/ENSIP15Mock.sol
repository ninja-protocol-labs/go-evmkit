// go-evmkit test implementation: an IENSIP15 that lower-cases ASCII and rejects "!"; not ENSIP-15 normalization. Never deploy it outside a testnet.
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.25;

contract ENSIP15Mock {
    error CannotNormalize(string label);

    function normalize(string calldata label) external pure returns (string memory) {
        bytes memory out = bytes(label);
        for (uint256 i; i < out.length; ++i) {
            if (out[i] == "!") {
                revert CannotNormalize(label);
            }
            if (out[i] >= "A" && out[i] <= "Z") {
                out[i] = bytes1(uint8(out[i]) + 32);
            }
        }
        return string(out);
    }
}
