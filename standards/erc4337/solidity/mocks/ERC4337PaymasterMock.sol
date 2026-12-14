// go-evmkit test implementation: sponsors every UserOperation; paymasterData[0] 0x01 fails the signature, 0x02 makes postOp revert, 0x03 ‖ signer checks a v0.9 paymaster signature by signer over userOpHash, 0x04 returns a future v0.9 block range. Never deploy it outside a testnet.
// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.28;

import "../interfaces/IPaymaster.sol";
import "../interfaces/IEntryPoint.sol";

contract ERC4337PaymasterMock is IPaymaster {
    error PostOpFailed(address sender, uint256 actualGasCost);

    bytes8 private constant PAYMASTER_SIG_MAGIC = 0x22e325a297439656;
    uint256 private constant VALIDITY_BLOCK_RANGE_FLAG = 0x800000000000;

    IEntryPoint public immutable entryPoint;

    constructor(IEntryPoint anEntryPoint) {
        entryPoint = anEntryPoint;
    }

    function validatePaymasterUserOp(PackedUserOperation calldata userOp, bytes32 userOpHash, uint256)
    external view returns (bytes memory context, uint256 validationData) {
        require(msg.sender == address(entryPoint), "ERC4337PaymasterMock: not from EntryPoint");
        bytes calldata data = userOp.paymasterAndData;
        bytes1 mode = data.length > 52 ? data[52] : bytes1(0);
        if (mode == 0x01) {
            return ("", 1);
        }
        if (mode == 0x02) {
            return (abi.encode(userOp.sender), 0);
        }
        if (mode == 0x03) {
            uint256 n = data.length;
            if (n < 73 + 10 + 65 || bytes8(data[n - 8:]) != PAYMASTER_SIG_MAGIC || uint16(bytes2(data[n - 10:n - 8])) != 65) {
                return ("", 1);
            }
            bytes calldata sig = data[n - 75:n - 10];
            address recovered = ecrecover(userOpHash, uint8(sig[64]), bytes32(sig[0:32]), bytes32(sig[32:64]));
            return ("", recovered != address(0) && recovered == address(bytes20(data[53:73])) ? 0 : 1);
        }
        if (mode == 0x04) {
            uint256 validAfter = VALIDITY_BLOCK_RANGE_FLAG | (block.number + 1000);
            uint256 validUntil = VALIDITY_BLOCK_RANGE_FLAG | (block.number + 2000);
            return ("", validAfter << 208 | validUntil << 160);
        }
        return ("", 0);
    }

    function postOp(PostOpMode, bytes calldata context, uint256 actualGasCost, uint256) external view {
        require(msg.sender == address(entryPoint), "ERC4337PaymasterMock: not from EntryPoint");
        revert PostOpFailed(abi.decode(context, (address)), actualGasCost);
    }
}
