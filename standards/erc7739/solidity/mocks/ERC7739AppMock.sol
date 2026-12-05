// SPDX-License-Identifier: MIT
// go-evmkit test implementation: an EIP-712 app that checks ERC-1271 signatures over structs that, like Permit2's, do not name the signing account. Never deploy it outside a testnet.

pragma solidity ^0.8.24;

import {EIP712} from "../utils/EIP712.sol";
import {IERC1271} from "../interfaces/IERC1271.sol";

contract ERC7739AppMock is EIP712 {
    struct Asset {
        address token;
        uint256 id;
    }

    struct Order {
        Asset asset;
        uint256 amount;
    }

    bytes32 private constant MAIL_TYPEHASH = keccak256("Mail(address to,string contents)");
    bytes32 private constant ASSET_TYPEHASH = keccak256("Asset(address token,uint256 id)");
    bytes32 private constant ORDER_TYPEHASH = keccak256("Order(Asset asset,uint256 amount)Asset(address token,uint256 id)");

    constructor(string memory name_, string memory version_) EIP712(name_, version_) {}

    function mailHash(address to, string calldata contents) public view returns (bytes32) {
        return _hashTypedDataV4(keccak256(abi.encode(MAIL_TYPEHASH, to, keccak256(bytes(contents)))));
    }

    function orderHash(Order calldata order) public view returns (bytes32) {
        bytes32 asset = keccak256(abi.encode(ASSET_TYPEHASH, order.asset.token, order.asset.id));
        return _hashTypedDataV4(keccak256(abi.encode(ORDER_TYPEHASH, asset, order.amount)));
    }

    function isValidMail(address account, address to, string calldata contents, bytes calldata signature) external view returns (bool) {
        return _isValidERC1271Signature(account, mailHash(to, contents), signature);
    }

    function isValidOrder(address account, Order calldata order, bytes calldata signature) external view returns (bool) {
        return _isValidERC1271Signature(account, orderHash(order), signature);
    }

    function _isValidERC1271Signature(address account, bytes32 hash, bytes calldata signature) private view returns (bool) {
        if (account.code.length == 0) {
            return false;
        }
        try IERC1271(account).isValidSignature(hash, signature) returns (bytes4 magic) {
            return magic == IERC1271.isValidSignature.selector;
        } catch {
            return false;
        }
    }
}
