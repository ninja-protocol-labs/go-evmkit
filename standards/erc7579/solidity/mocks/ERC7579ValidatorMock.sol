// SPDX-License-Identifier: MIT
// go-evmkit test implementation: an ERC-7579 validator holding one ECDSA signer per account over raw hashes. Never deploy it outside a testnet.

pragma solidity ^0.8.26;

import {PackedUserOperation} from "../interfaces/IERC4337.sol";
import {IERC1271} from "../interfaces/IERC1271.sol";
import {
    IERC7579Validator,
    MODULE_TYPE_VALIDATOR,
    VALIDATION_SUCCESS,
    VALIDATION_FAILED
} from "../interfaces/draft-IERC7579.sol";
import {ECDSA} from "../utils/cryptography/ECDSA.sol";

contract ERC7579ValidatorMock is IERC7579Validator {
    mapping(address account => address) public signers;

    error ERC7579ValidatorMockAlreadyInstalled(address account);
    error ERC7579ValidatorMockNotInstalled(address account);
    error ERC7579ValidatorMockInvalidSigner();

    function onInstall(bytes calldata data) external {
        require(signers[msg.sender] == address(0), ERC7579ValidatorMockAlreadyInstalled(msg.sender));
        require(data.length == 20 && address(bytes20(data)) != address(0), ERC7579ValidatorMockInvalidSigner());
        signers[msg.sender] = address(bytes20(data));
    }

    function onUninstall(bytes calldata) external {
        require(signers[msg.sender] != address(0), ERC7579ValidatorMockNotInstalled(msg.sender));
        delete signers[msg.sender];
    }

    function isModuleType(uint256 moduleTypeId) external pure returns (bool) {
        return moduleTypeId == MODULE_TYPE_VALIDATOR;
    }

    function validateUserOp(PackedUserOperation calldata userOp, bytes32 userOpHash) external view returns (uint256) {
        return _isSigner(msg.sender, userOpHash, userOp.signature) ? VALIDATION_SUCCESS : VALIDATION_FAILED;
    }

    function isValidSignatureWithSender(address, bytes32 hash, bytes calldata signature) external view returns (bytes4) {
        return _isSigner(msg.sender, hash, signature) ? IERC1271.isValidSignature.selector : bytes4(0xffffffff);
    }

    function _isSigner(address account, bytes32 hash, bytes calldata signature) private view returns (bool) {
        (address recovered, ECDSA.RecoverError err, ) = ECDSA.tryRecoverCalldata(hash, signature);
        return err == ECDSA.RecoverError.NoError && recovered != address(0) && recovered == signers[account];
    }
}
