// SPDX-License-Identifier: CC0-1.0
// go-evmkit test implementation: an EIP-205 ABI resolver; only the EIP-137 registry owner of a node may setABI. Never deploy it outside a testnet.

pragma solidity ^0.8.20;

interface IEIP137Owner {
    function owner(bytes32 node) external view returns (address);
}

contract EIP205ABIResolverMock {
    IEIP137Owner ens;
    mapping(bytes32 => mapping(uint256 => bytes)) abis;

    modifier only_owner(bytes32 node) {
        require(ens.owner(node) == msg.sender);
        _;
    }

    constructor(address ensAddr) {
        ens = IEIP137Owner(ensAddr);
    }

    function ABI(bytes32 node, uint256 contentTypes) external view returns (uint256, bytes memory) {
        for (uint256 contentType = 1; contentType != 0 && contentType <= contentTypes; contentType <<= 1) {
            if (contentType & contentTypes != 0 && abis[node][contentType].length > 0) {
                return (contentType, abis[node][contentType]);
            }
        }
        return (0, "");
    }

    function setABI(bytes32 node, uint256 contentType, bytes calldata data) external only_owner(node) {
        require(contentType != 0 && contentType & (contentType - 1) == 0);
        abis[node][contentType] = data;
    }

    function supportsInterface(bytes4 interfaceID) external pure returns (bool) {
        return interfaceID == 0x2203ab56 || interfaceID == 0x01ffc9a7;
    }

    fallback() external {
        revert();
    }
}
