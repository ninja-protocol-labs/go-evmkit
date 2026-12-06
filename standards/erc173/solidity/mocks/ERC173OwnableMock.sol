// SPDX-License-Identifier: MIT
// go-evmkit test implementation: OpenZeppelin Ownable made ERC-173 compliant (ERC-165 id, transferOwnership(address(0)) renounces); IERC173 is not inherited since its event duplicates Ownable's. Never deploy it outside a testnet.

pragma solidity ^0.8.20;

import {Ownable} from "../Ownable.sol";
import {ERC165} from "../utils/ERC165.sol";
import {IERC173} from "../interfaces/IERC173.sol";

contract ERC173OwnableMock is Ownable, ERC165 {
    constructor(address initialOwner) Ownable(initialOwner) {}

    function transferOwnership(address newOwner) public virtual override onlyOwner {
        _transferOwnership(newOwner);
    }

    function supportsInterface(bytes4 interfaceId) public view virtual override returns (bool) {
        return interfaceId == type(IERC173).interfaceId || super.supportsInterface(interfaceId);
    }
}
