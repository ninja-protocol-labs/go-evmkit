// SPDX-License-Identifier: CC0-1.0
// ERC-173 Contract Ownership Standard interface, copied from https://eips.ethereum.org/EIPS/eip-173; its ERC-165 id is 0x7f5828d0.

pragma solidity ^0.8.20;

interface IERC173 {
    event OwnershipTransferred(address indexed previousOwner, address indexed newOwner);

    function owner() external view returns (address);

    function transferOwnership(address _newOwner) external;
}
