// SPDX-License-Identifier: MIT
// go-evmkit test implementation: an ERC721Consecutive that batch-mints receivers[i] amounts[i] tokens from offset in its constructor, after which anyone may mint or burn. Never deploy it outside a testnet.

pragma solidity ^0.8.20;

import {ERC721} from "../ERC721.sol";
import {ERC721Consecutive} from "../ERC721Consecutive.sol";

contract ERC2309TokenMock is ERC721Consecutive {
    uint96 private immutable _offset;

    constructor(
        string memory name_,
        string memory symbol_,
        uint96 offset_,
        address[] memory receivers,
        uint96[] memory amounts
    ) ERC721(name_, symbol_) {
        _offset = offset_;
        for (uint256 i = 0; i < receivers.length; ++i) {
            _mintConsecutive(receivers[i], amounts[i]);
        }
    }

    function mint(address to, uint256 tokenId) external {
        _mint(to, tokenId);
    }

    function burn(uint256 tokenId) external {
        _burn(tokenId);
    }

    function _firstConsecutiveId() internal view virtual override returns (uint96) {
        return _offset;
    }
}
