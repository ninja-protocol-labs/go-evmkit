// SPDX-License-Identifier: CC0-1.0
// go-evmkit test implementation: the EIP-137 Appendix A registry ported to Solidity 0.8, declaring the NewTTL event the appendix emits but never declares. Never deploy it outside a testnet.

pragma solidity ^0.8.20;

contract EIP137RegistryMock {
    struct Record {
        address owner;
        address resolver;
        uint64 ttl;
    }

    mapping(bytes32 => Record) records;

    event NewOwner(bytes32 indexed node, bytes32 indexed label, address owner);
    event Transfer(bytes32 indexed node, address owner);
    event NewResolver(bytes32 indexed node, address resolver);
    event NewTTL(bytes32 indexed node, uint64 ttl);

    modifier only_owner(bytes32 node) {
        require(records[node].owner == msg.sender);
        _;
    }

    constructor(address owner_) {
        records[bytes32(0)].owner = owner_;
    }

    function owner(bytes32 node) external view returns (address) {
        return records[node].owner;
    }

    function resolver(bytes32 node) external view returns (address) {
        return records[node].resolver;
    }

    function ttl(bytes32 node) external view returns (uint64) {
        return records[node].ttl;
    }

    function setOwner(bytes32 node, address owner_) external only_owner(node) {
        emit Transfer(node, owner_);
        records[node].owner = owner_;
    }

    function setSubnodeOwner(bytes32 node, bytes32 label, address owner_) external only_owner(node) {
        bytes32 subnode = keccak256(abi.encodePacked(node, label));
        emit NewOwner(node, label, owner_);
        records[subnode].owner = owner_;
    }

    function setResolver(bytes32 node, address resolver_) external only_owner(node) {
        emit NewResolver(node, resolver_);
        records[node].resolver = resolver_;
    }

    function setTTL(bytes32 node, uint64 ttl_) external only_owner(node) {
        emit NewTTL(node, ttl_);
        records[node].ttl = ttl_;
    }
}
