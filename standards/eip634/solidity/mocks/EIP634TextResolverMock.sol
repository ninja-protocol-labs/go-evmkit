// SPDX-License-Identifier: CC0-1.0
// go-evmkit test implementation: an IERC634 text resolver in the style of the EIP-137 public resolver; only the registry owner of a node may setText. Never deploy it outside a testnet.

pragma solidity ^0.8.20;

interface IEIP137Owner {
    function owner(bytes32 node) external view returns (address);
}

contract EIP634TextResolverMock {
    IEIP137Owner ens;
    mapping(bytes32 => mapping(string => string)) texts;

    modifier only_owner(bytes32 node) {
        require(ens.owner(node) == msg.sender);
        _;
    }

    constructor(address ensAddr) {
        ens = IEIP137Owner(ensAddr);
    }

    function text(bytes32 node, string calldata key) external view returns (string memory) {
        return texts[node][key];
    }

    function setText(bytes32 node, string calldata key, string calldata value) external only_owner(node) {
        texts[node][key] = value;
    }

    function supportsInterface(bytes4 interfaceID) external pure returns (bool) {
        return interfaceID == 0x59d1d43c || interfaceID == 0x01ffc9a7;
    }

    fallback() external {
        revert();
    }
}
