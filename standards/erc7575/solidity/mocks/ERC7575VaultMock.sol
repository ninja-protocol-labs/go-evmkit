// SPDX-License-Identifier: MIT
// go-evmkit test implementation: an ERC-7575 entry point that is not an ERC-20; shares live on an external ERC7575ShareMock at a fixed
// rate of 10^(18 - asset decimals) share units per asset unit. Only the owner may withdraw or redeem. Never deploy it outside a testnet.

pragma solidity ^0.8.24;

import {IERC20} from "../interfaces/IERC20.sol";
import {IERC20Metadata} from "../interfaces/IERC20Metadata.sol";
import {SafeERC20} from "../utils/SafeERC20.sol";
import {IERC4626} from "../interfaces/IERC4626.sol";
import {IERC7575} from "../interfaces/IERC7575.sol";
import {IERC165} from "../interfaces/IERC165.sol";
import {ERC7575ShareMock} from "./ERC7575ShareMock.sol";

contract ERC7575VaultMock is IERC165 {
    using SafeERC20 for IERC20;

    IERC20 private immutable _asset;
    ERC7575ShareMock private immutable _share;
    uint256 private immutable _rate;

    event Deposit(address indexed sender, address indexed owner, uint256 assets, uint256 shares);
    event Withdraw(address indexed sender, address indexed receiver, address indexed owner, uint256 assets, uint256 shares);

    error ERC7575VaultMockNotOwner(address caller, address owner);
    error ERC7575VaultMockExceededMaxWithdraw(address owner, uint256 assets, uint256 max);
    error ERC7575VaultMockExceededMaxRedeem(address owner, uint256 shares, uint256 max);

    constructor(IERC20 asset_, ERC7575ShareMock share_) {
        _asset = asset_;
        _share = share_;
        _rate = 10 ** (share_.decimals() - IERC20Metadata(address(asset_)).decimals());
    }

    function share() external view returns (address) {
        return address(_share);
    }

    function asset() external view returns (address) {
        return address(_asset);
    }

    function totalAssets() public view returns (uint256) {
        return _asset.balanceOf(address(this));
    }

    function convertToShares(uint256 assets) public view returns (uint256) {
        return assets * _rate;
    }

    function convertToAssets(uint256 shares) public view returns (uint256) {
        return shares / _rate;
    }

    function maxDeposit(address) external pure returns (uint256) {
        return type(uint256).max;
    }

    function maxMint(address) external pure returns (uint256) {
        return type(uint256).max;
    }

    function maxWithdraw(address owner) public view returns (uint256) {
        uint256 owned = convertToAssets(_share.balanceOf(owner));
        uint256 liquid = totalAssets();
        return owned < liquid ? owned : liquid;
    }

    function maxRedeem(address owner) public view returns (uint256) {
        uint256 owned = _share.balanceOf(owner);
        uint256 liquid = convertToShares(totalAssets());
        return owned < liquid ? owned : liquid;
    }

    function previewDeposit(uint256 assets) public view returns (uint256) {
        return convertToShares(assets);
    }

    function previewMint(uint256 shares) public view returns (uint256) {
        return (shares + _rate - 1) / _rate;
    }

    function previewWithdraw(uint256 assets) public view returns (uint256) {
        return convertToShares(assets);
    }

    function previewRedeem(uint256 shares) public view returns (uint256) {
        return convertToAssets(shares);
    }

    function deposit(uint256 assets, address receiver) external returns (uint256 shares) {
        shares = previewDeposit(assets);
        _asset.safeTransferFrom(msg.sender, address(this), assets);
        _share.mint(receiver, shares);
        emit Deposit(msg.sender, receiver, assets, shares);
    }

    function mint(uint256 shares, address receiver) external returns (uint256 assets) {
        assets = previewMint(shares);
        _asset.safeTransferFrom(msg.sender, address(this), assets);
        _share.mint(receiver, shares);
        emit Deposit(msg.sender, receiver, assets, shares);
    }

    function withdraw(uint256 assets, address receiver, address owner) external returns (uint256 shares) {
        require(msg.sender == owner, ERC7575VaultMockNotOwner(msg.sender, owner));
        uint256 max = maxWithdraw(owner);
        require(assets <= max, ERC7575VaultMockExceededMaxWithdraw(owner, assets, max));
        shares = previewWithdraw(assets);
        _share.burn(owner, shares);
        _asset.safeTransfer(receiver, assets);
        emit Withdraw(msg.sender, receiver, owner, assets, shares);
    }

    function redeem(uint256 shares, address receiver, address owner) external returns (uint256 assets) {
        require(msg.sender == owner, ERC7575VaultMockNotOwner(msg.sender, owner));
        uint256 max = maxRedeem(owner);
        require(shares <= max, ERC7575VaultMockExceededMaxRedeem(owner, shares, max));
        assets = previewRedeem(shares);
        _share.burn(owner, shares);
        _asset.safeTransfer(receiver, assets);
        emit Withdraw(msg.sender, receiver, owner, assets, shares);
    }

    function supportsInterface(bytes4 interfaceId) external pure returns (bool) {
        return interfaceId == (type(IERC4626).interfaceId ^ type(IERC7575).interfaceId) || interfaceId == type(IERC165).interfaceId;
    }
}
