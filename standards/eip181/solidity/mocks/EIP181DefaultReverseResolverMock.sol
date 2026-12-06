// SPDX-License-Identifier: CC0-1.0
// go-evmkit test implementation: the EIP-181 Appendix 1 DefaultReverseResolver ported to Solidity 0.8; like the appendix (and the resolver behind vitalik.eth's reverse record) it has no supportsInterface. Never deploy it outside a testnet.

pragma solidity ^0.8.20;

interface IEIP137Owner {
    function owner(bytes32 node) external view returns (address);
}

contract EIP181DefaultReverseResolverMock {
    IEIP137Owner public ens;
    mapping(bytes32 => string) public name;

    modifier owner_only(bytes32 node) {
        require(msg.sender == ens.owner(node));
        _;
    }

    constructor(address ensAddr) {
        ens = IEIP137Owner(ensAddr);
    }

    function setName(bytes32 node, string calldata _name) external owner_only(node) {
        name[node] = _name;
    }
}
