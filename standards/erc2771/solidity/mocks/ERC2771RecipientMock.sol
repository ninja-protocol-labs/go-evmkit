// SPDX-License-Identifier: MIT
// go-evmkit test implementation: an ERC-2771 recipient that records the sender it resolves through its trusted forwarder. Never deploy it outside a testnet.
pragma solidity ^0.8.24;

import {ERC2771Context} from "../ERC2771Context.sol";

contract ERC2771RecipientMock is ERC2771Context {
    event Recorded(address indexed sender, address indexed caller, uint256 value, bytes data);

    error Rejected(address sender);

    mapping(address account => uint256) public counts;
    address public lastSender;
    bytes public lastData;

    constructor(address trustedForwarder_) ERC2771Context(trustedForwarder_) {}

    function record(bytes calldata note) external payable returns (address) {
        note;
        address sender = _msgSender();
        counts[sender]++;
        lastSender = sender;
        lastData = _msgData();
        emit Recorded(sender, msg.sender, msg.value, _msgData());
        return sender;
    }

    function reject() external view {
        revert Rejected(_msgSender());
    }

    function burn(uint256 rounds) external returns (uint256) {
        uint256 acc;
        for (uint256 i; i < rounds; ++i) {
            acc = uint256(keccak256(abi.encode(acc, i)));
        }
        counts[_msgSender()] += 1;
        return acc;
    }
}
