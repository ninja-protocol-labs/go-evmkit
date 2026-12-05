// go-evmkit test implementation: staticcalls P256VERIFY and reports the gas the call consumed, run through a state override. Never deploy it outside a testnet.
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

contract P256VerifyGasProbe {
    address private constant P256VERIFY = address(0x100);

    function measure(bytes calldata input) external view returns (bool success, bytes memory output, uint256 gasUsed) {
        uint256 before = gasleft();
        (success, output) = P256VERIFY.staticcall(input);
        gasUsed = before - gasleft();
    }
}
