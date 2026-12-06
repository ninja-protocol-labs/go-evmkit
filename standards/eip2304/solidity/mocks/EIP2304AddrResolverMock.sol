// SPDX-License-Identifier: CC0-1.0
// go-evmkit test implementation: the EIP-2304 example AddrResolver ported to Solidity 0.8, authorised by EIP-137 registry ownership. Never deploy it outside a testnet.

pragma solidity ^0.8.20;

interface IEIP137Owner {
    function owner(bytes32 node) external view returns (address);
}

contract EIP2304AddrResolverMock {
    bytes4 constant private ADDR_INTERFACE_ID = 0x3b3b57de;
    bytes4 constant private ADDRESS_INTERFACE_ID = 0xf1cb7e06;
    uint constant private COIN_TYPE_ETH = 60;

    event AddrChanged(bytes32 indexed node, address a);
    event AddressChanged(bytes32 indexed node, uint coinType, bytes newAddress);

    IEIP137Owner ens;
    mapping(bytes32 => mapping(uint => bytes)) _addresses;

    modifier authorised(bytes32 node) {
        require(ens.owner(node) == msg.sender);
        _;
    }

    constructor(address ensAddr) {
        ens = IEIP137Owner(ensAddr);
    }

    function setAddr(bytes32 node, address a) external authorised(node) {
        setAddr(node, COIN_TYPE_ETH, abi.encodePacked(a));
    }

    function addr(bytes32 node) public view returns (address) {
        bytes memory a = addr(node, COIN_TYPE_ETH);
        if (a.length == 0) {
            return address(0);
        }
        return bytesToAddress(a);
    }

    function setAddr(bytes32 node, uint coinType, bytes memory a) public authorised(node) {
        emit AddressChanged(node, coinType, a);
        if (coinType == COIN_TYPE_ETH) {
            emit AddrChanged(node, bytesToAddress(a));
        }
        _addresses[node][coinType] = a;
    }

    function addr(bytes32 node, uint coinType) public view returns (bytes memory) {
        return _addresses[node][coinType];
    }

    function supportsInterface(bytes4 interfaceID) public pure returns (bool) {
        return interfaceID == ADDR_INTERFACE_ID || interfaceID == ADDRESS_INTERFACE_ID || interfaceID == 0x01ffc9a7;
    }

    function bytesToAddress(bytes memory b) internal pure returns (address) {
        require(b.length == 20);
        return address(bytes20(b));
    }

    fallback() external {
        revert();
    }
}
