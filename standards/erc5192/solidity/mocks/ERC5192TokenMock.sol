// SPDX-License-Identifier: MIT
// go-evmkit test implementation: an ERC-721 with ERC-5192 soulbinding whose tokens and locks anyone may change. Never deploy it outside a testnet.

pragma solidity ^0.8.20;

import {ERC721} from "../ERC721.sol";
import {IERC5192} from "../interfaces/IERC5192.sol";

contract ERC5192TokenMock is ERC721, IERC5192 {
    error ERC5192Locked(uint256 tokenId);

    mapping(uint256 tokenId => bool) private _locked;

    constructor(string memory name_, string memory symbol_) ERC721(name_, symbol_) {}

    function supportsInterface(bytes4 interfaceId) public view override returns (bool) {
        return interfaceId == type(IERC5192).interfaceId || super.supportsInterface(interfaceId);
    }

    function locked(uint256 tokenId) external view returns (bool) {
        _requireOwned(tokenId);
        return _locked[tokenId];
    }

    function mint(address to, uint256 tokenId, bool lock_) external {
        _locked[tokenId] = lock_;
        _mint(to, tokenId);
        if (lock_) {
            emit Locked(tokenId);
        } else {
            emit Unlocked(tokenId);
        }
    }

    function burn(uint256 tokenId) external {
        _burn(tokenId);
    }

    function lock(uint256 tokenId) external {
        _requireOwned(tokenId);
        _locked[tokenId] = true;
        emit Locked(tokenId);
    }

    function unlock(uint256 tokenId) external {
        _requireOwned(tokenId);
        _locked[tokenId] = false;
        emit Unlocked(tokenId);
    }

    function _update(address to, uint256 tokenId, address auth) internal override returns (address) {
        address from = _ownerOf(tokenId);
        if (from != address(0) && to != address(0) && _locked[tokenId]) {
            revert ERC5192Locked(tokenId);
        }
        return super._update(to, tokenId, auth);
    }
}
