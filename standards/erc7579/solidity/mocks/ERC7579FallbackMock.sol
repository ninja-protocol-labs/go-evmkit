// SPDX-License-Identifier: MIT
// go-evmkit test implementation: an ERC-7579 fallback handler reading the ERC-2771 sender and answering ERC-165 for the account. Never deploy it outside a testnet.

pragma solidity ^0.8.26;

import {
    IERC7579Module,
    IERC7579Execution,
    IERC7579AccountConfig,
    IERC7579ModuleConfig,
    MODULE_TYPE_FALLBACK
} from "../interfaces/draft-IERC7579.sol";
import {IERC1271} from "../interfaces/IERC1271.sol";

contract ERC7579FallbackMock is IERC7579Module {
    error ERC7579FallbackMockFailed(address account, address sender);

    function onInstall(bytes calldata) external {}

    function onUninstall(bytes calldata) external {}

    function isModuleType(uint256 moduleTypeId) external pure returns (bool) {
        return moduleTypeId == MODULE_TYPE_FALLBACK;
    }

    function whoCalled() external view returns (address account, address sender) {
        return (msg.sender, _msgSender());
    }

    function fail() external view {
        revert ERC7579FallbackMockFailed(msg.sender, _msgSender());
    }

    function supportsInterface(bytes4 interfaceId) external pure returns (bool) {
        return
            interfaceId == 0x01ffc9a7 ||
            interfaceId == type(IERC1271).interfaceId ||
            interfaceId == type(IERC7579Execution).interfaceId ||
            interfaceId == type(IERC7579AccountConfig).interfaceId ||
            interfaceId == type(IERC7579ModuleConfig).interfaceId;
    }

    function _msgSender() private pure returns (address) {
        return address(bytes20(msg.data[msg.data.length - 20:]));
    }
}
