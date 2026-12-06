// SPDX-License-Identifier: CC0-1.0
// go-evmkit test implementation: an EIP-1577 contenthash resolver; only the EIP-137 registry owner of a node may setContenthash. Never deploy it outside a testnet.

pragma solidity ^0.8.20;

interface IEIP137Owner {
    function owner(bytes32 node) external view returns (address);
}

contract EIP1577ContenthashResolverMock {
    IEIP137Owner ens;
    mapping(bytes32 => bytes) hashes;

    modifier only_owner(bytes32 node) {
        require(ens.owner(node) == msg.sender);
        _;
    }

    constructor(address ensAddr) {
        ens = IEIP137Owner(ensAddr);
    }

    function contenthash(bytes32 node) external view returns (bytes memory) {
        return hashes[node];
    }

    function setContenthash(bytes32 node, bytes calldata hash) external only_owner(node) {
        hashes[node] = hash;
    }

    function supportsInterface(bytes4 interfaceID) external pure returns (bool) {
        return interfaceID == 0xbc1c58d1 || interfaceID == 0x01ffc9a7;
    }

    fallback() external {
        revert();
    }
}
