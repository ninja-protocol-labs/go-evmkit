// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

interface ICoreWriter {
    function sendRawAction(bytes calldata data) external;
}

library L1Write {
    // System contract address
    address constant CORE_WRITER = 0x3333333333333333333333333333333333333333;

    // Action encoding helper
    function _encodeAction(uint24 actionId, bytes memory data) internal pure returns (bytes memory) {
        return abi.encodePacked(uint8(1), actionId, data); // Version 1 + Action ID (3 bytes) + Data
    }

    function sendIocOrder(uint16 perp, bool isBuy, uint64 limitPx, uint64 sz) internal {
        // Action ID 1: Limit order (asset, isBuy, limitPx, sz, reduceOnly, encodedTif, cloid)
        bytes memory actionData = abi.encode(uint32(perp), isBuy, limitPx, sz, false, uint8(3), uint128(0)); // Ioc, no cloid
        ICoreWriter(CORE_WRITER).sendRawAction(_encodeAction(1, actionData));
    }

    function sendVaultTransfer(address vault, bool isDeposit, uint64 usd) internal {
        // Action ID 2: Vault transfer (vault, isDeposit, usd)
        bytes memory actionData = abi.encode(vault, isDeposit, usd);
        ICoreWriter(CORE_WRITER).sendRawAction(_encodeAction(2, actionData));
    }

    function sendTokenDelegate(address validator, uint64 _wei, bool isUndelegate) internal {
        // Action ID 3: Token delegate (validator, wei, isUndelegate)
        bytes memory actionData = abi.encode(validator, _wei, isUndelegate);
        ICoreWriter(CORE_WRITER).sendRawAction(_encodeAction(3, actionData));
    }

    function sendCDeposit(uint64 _wei) internal {
        // Action ID 4: Staking deposit (wei)
        bytes memory actionData = abi.encode(_wei);
        ICoreWriter(CORE_WRITER).sendRawAction(_encodeAction(4, actionData));
    }

    function sendCWithdrawal(uint64 _wei) internal {
        // Action ID 5: Staking withdraw (wei)
        bytes memory actionData = abi.encode(_wei);
        ICoreWriter(CORE_WRITER).sendRawAction(_encodeAction(5, actionData));
    }

    function sendSpot(address destination, uint64 token, uint64 _wei) internal {
        // Action ID 6: Spot send (destination, token, wei)
        bytes memory actionData = abi.encode(destination, token, _wei);
        ICoreWriter(CORE_WRITER).sendRawAction(_encodeAction(6, actionData));
    }

    function sendUsdClassTransfer(uint64 ntl, bool toPerp) internal {
        // Action ID 7: USD class transfer (ntl, toPerp)
        bytes memory actionData = abi.encode(ntl, toPerp);
        ICoreWriter(CORE_WRITER).sendRawAction(_encodeAction(7, actionData));
    }
}
