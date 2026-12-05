// SPDX-License-Identifier: MIT
// go-evmkit test implementation: a fully asynchronous ERC-7540 vault (its own ERC-7575 share) where anyone may fulfill requests. Never deploy it outside a testnet.

pragma solidity ^0.8.31;

import {IERC20} from "../interfaces/IERC20.sol";
import {ERC20} from "../ERC20.sol";
import {ERC7540} from "../ERC7540.sol";
import {ERC7540AdminDeposit} from "../ERC7540AdminDeposit.sol";
import {ERC7540AdminRedeem} from "../ERC7540AdminRedeem.sol";

contract ERC7540AdminVaultMock is ERC7540AdminDeposit, ERC7540AdminRedeem {
    constructor(IERC20 asset_) ERC20("ERC7540 Admin Vault", "E7540") ERC7540(asset_) {}

    function fulfillDeposit(uint256 assets, uint256 shares, address controller) external {
        _fulfillDeposit(assets, shares, controller);
    }

    function fulfillRedeem(uint256 shares, uint256 assets, address controller) external {
        _fulfillRedeem(shares, assets, controller);
    }

    function _requestDeposit(
        uint256 assets,
        address controller,
        address owner,
        uint256 requestId
    ) internal virtual override(ERC7540, ERC7540AdminDeposit) {
        super._requestDeposit(assets, controller, owner, requestId);
    }

    function _requestRedeem(
        uint256 shares,
        address controller,
        address owner,
        uint256 requestId
    ) internal virtual override(ERC7540, ERC7540AdminRedeem) {
        super._requestRedeem(shares, controller, owner, requestId);
    }
}
