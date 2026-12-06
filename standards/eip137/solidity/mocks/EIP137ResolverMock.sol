// SPDX-License-Identifier: CC0-1.0
// go-evmkit test implementation: the EIP-137 Appendix B public resolver ported to Solidity 0.8; only the registry owner of a node may set its addr. Never deploy it outside a testnet.

pragma solidity ^0.8.20;

import {EIP137RegistryMock} from "./EIP137RegistryMock.sol";

contract EIP137ResolverMock {
    event AddrChanged(bytes32 indexed node, address a);

    EIP137RegistryMock ens;
    mapping(bytes32 => address) addresses;

    modifier only_owner(bytes32 node) {
        require(ens.owner(node) == msg.sender);
        _;
    }

    constructor(address ensAddr) {
        ens = EIP137RegistryMock(ensAddr);
    }

    function addr(bytes32 node) external view returns (address) {
        return addresses[node];
    }

    function setAddr(bytes32 node, address addr_) external only_owner(node) {
        addresses[node] = addr_;
        emit AddrChanged(node, addr_);
    }

    function supportsInterface(bytes4 interfaceID) external pure returns (bool) {
        return interfaceID == 0x3b3b57de || interfaceID == 0x01ffc9a7;
    }

    fallback() external {
        revert();
    }
}
