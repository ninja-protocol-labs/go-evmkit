// SPDX-License-Identifier: CC0-1.0
// go-evmkit test implementation: the EIP-181 Appendix 1 ReverseRegistrar ported to Solidity 0.8, hex-encoding the caller with a loop instead of assembly. Never deploy it outside a testnet.

pragma solidity ^0.8.20;

interface IEIP137Registry {
    function owner(bytes32 node) external view returns (address);
    function resolver(bytes32 node) external view returns (address);
    function setSubnodeOwner(bytes32 node, bytes32 label, address owner) external;
    function setResolver(bytes32 node, address resolver) external;
}

interface INameSetter {
    function setName(bytes32 node, string calldata name) external;
}

contract EIP181ReverseRegistrarMock {
    // namehash('addr.reverse')
    bytes32 constant ADDR_REVERSE_NODE = 0x91d1777781884d03a6757a803996e38de2a42967fb37eeaca72729271025a9e2;

    IEIP137Registry public ens;
    INameSetter public defaultResolver;

    constructor(address ensAddr, address resolverAddr) {
        ens = IEIP137Registry(ensAddr);
        defaultResolver = INameSetter(resolverAddr);
    }

    function claim(address owner) external returns (bytes32) {
        return claimWithResolver(owner, address(0));
    }

    function claimWithResolver(address owner, address resolver) public returns (bytes32 reverseNode) {
        bytes32 label = sha3HexAddress(msg.sender);
        reverseNode = keccak256(abi.encodePacked(ADDR_REVERSE_NODE, label));
        address currentOwner = ens.owner(reverseNode);

        if (resolver != address(0) && resolver != ens.resolver(reverseNode)) {
            if (currentOwner != address(this)) {
                ens.setSubnodeOwner(ADDR_REVERSE_NODE, label, address(this));
                currentOwner = address(this);
            }
            ens.setResolver(reverseNode, resolver);
        }

        if (currentOwner != owner) {
            ens.setSubnodeOwner(ADDR_REVERSE_NODE, label, owner);
        }

        return reverseNode;
    }

    function setName(string calldata name) external returns (bytes32 reverseNode) {
        reverseNode = claimWithResolver(address(this), address(defaultResolver));
        defaultResolver.setName(reverseNode, name);
        return reverseNode;
    }

    function node(address addr) external pure returns (bytes32) {
        return keccak256(abi.encodePacked(ADDR_REVERSE_NODE, sha3HexAddress(addr)));
    }

    function sha3HexAddress(address addr) private pure returns (bytes32) {
        bytes16 lookup = "0123456789abcdef";
        bytes memory hex_ = new bytes(40);
        uint160 value = uint160(addr);
        for (uint256 i = 40; i > 0; ) {
            i--;
            hex_[i] = lookup[value & 0xf];
            value >>= 4;
        }
        return keccak256(hex_);
    }
}
