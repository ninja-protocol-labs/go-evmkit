// SPDX-License-Identifier: MIT
// go-evmkit test implementation: an ERC-2981 royalty registry whose royalties anyone may set, reset or delete. Never deploy it outside a testnet.

pragma solidity ^0.8.20;

import {ERC2981} from "../ERC2981.sol";

contract ERC2981RoyaltyMock is ERC2981 {
    constructor(address receiver, uint96 feeNumerator) {
        _setDefaultRoyalty(receiver, feeNumerator);
    }

    function setDefaultRoyalty(address receiver, uint96 feeNumerator) external {
        _setDefaultRoyalty(receiver, feeNumerator);
    }

    function deleteDefaultRoyalty() external {
        _deleteDefaultRoyalty();
    }

    function setTokenRoyalty(uint256 tokenId, address receiver, uint96 feeNumerator) external {
        _setTokenRoyalty(tokenId, receiver, feeNumerator);
    }

    function resetTokenRoyalty(uint256 tokenId) external {
        _resetTokenRoyalty(tokenId);
    }
}
