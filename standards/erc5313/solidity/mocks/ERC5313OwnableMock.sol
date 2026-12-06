// SPDX-License-Identifier: MIT
// go-evmkit test implementation: OpenZeppelin Ownable declared as IERC5313, so owner() follows transferOwnership and renounceOwnership. Never deploy it outside a testnet.

pragma solidity ^0.8.20;

import {Ownable} from "../Ownable.sol";
import {IERC5313} from "../interfaces/IERC5313.sol";

contract ERC5313OwnableMock is Ownable, IERC5313 {
    constructor(address initialOwner) Ownable(initialOwner) {}

    function owner() public view override(Ownable, IERC5313) returns (address) {
        return super.owner();
    }
}
