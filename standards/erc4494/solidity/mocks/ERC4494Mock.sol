// SPDX-License-Identifier: MIT
// go-evmkit test implementation: the ERC-4494 reference ERC721WithPermit with open mint and burn. Never deploy it outside a testnet.
pragma solidity ^0.8.24;

import {ERC721} from "../ERC721.sol";
import {ERC721WithPermit} from "../ERC721WithPermit.sol";

contract ERC4494Mock is ERC721, ERC721WithPermit {
    constructor(string memory name_, string memory symbol_) ERC721(name_, symbol_) {}

    function mint(address to, uint256 tokenId) external {
        _mint(to, tokenId);
    }

    function burn(uint256 tokenId) external {
        require(_isApprovedOrOwner(msg.sender, tokenId), "!NOT_APPROVED!");
        _burn(tokenId);
    }

    function _transfer(address from, address to, uint256 tokenId) internal virtual override(ERC721, ERC721WithPermit) {
        super._transfer(from, to, tokenId);
    }

    function supportsInterface(bytes4 interfaceId) public view virtual override(ERC721, ERC721WithPermit) returns (bool) {
        return super.supportsInterface(interfaceId);
    }
}
