// SPDX-License-Identifier: MIT
// go-evmkit test implementation: an ERC-721 with ERC-4906 metadata updates whose tokens, URIs and base URI anyone may change. Never deploy it outside a testnet.

pragma solidity ^0.8.20;

import {ERC721} from "../ERC721.sol";
import {ERC721URIStorage} from "../ERC721URIStorage.sol";

contract ERC4906TokenMock is ERC721URIStorage {
    string private _base;

    constructor(string memory name_, string memory symbol_, string memory baseURI_) ERC721(name_, symbol_) {
        _base = baseURI_;
    }

    function mint(address to, uint256 tokenId) external {
        _mint(to, tokenId);
    }

    function burn(uint256 tokenId) external {
        _burn(tokenId);
    }

    function setTokenURI(uint256 tokenId, string calldata tokenURI_) external {
        _setTokenURI(tokenId, tokenURI_);
    }

    function setBaseURI(string calldata baseURI_) external {
        _base = baseURI_;
        emit BatchMetadataUpdate(0, type(uint256).max);
    }

    function refreshRange(uint256 fromTokenId, uint256 toTokenId) external {
        emit BatchMetadataUpdate(fromTokenId, toTokenId);
    }

    function _baseURI() internal view override returns (string memory) {
        return _base;
    }
}
