// SPDX-License-Identifier: MIT
// go-evmkit test implementation: an ERC-1271 account whose ECDSA signer is checked through ERC-7739 nested hashes. Never deploy it outside a testnet.

pragma solidity ^0.8.24;

import {EIP712} from "../utils/EIP712.sol";
import {ERC7739} from "../utils/ERC7739.sol";
import {SignerECDSA} from "../utils/SignerECDSA.sol";

contract ERC7739AccountMock is ERC7739, SignerECDSA {
    constructor(string memory name_, string memory version_, address signer_) EIP712(name_, version_) SignerECDSA(signer_) {}
}
