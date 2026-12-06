// go-evmkit test implementation: an ENSIP-10 resolver answering through a CCIP Read gateway with no proof. Never deploy it outside a testnet.
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.25;

contract OffchainResolverMock {
    error OffchainLookup(address sender, string[] urls, bytes callData, bytes4 callbackFunction, bytes extraData);
    error MockResolverFailure(bytes32 node);

    string public url;

    function supportsInterface(bytes4 interfaceId) external pure returns (bool) {
        return interfaceId == 0x01ffc9a7 || interfaceId == 0x9061b923;
    }

    function resolve(bytes calldata, bytes calldata data) external view returns (bytes memory) {
        bytes4 selector = bytes4(data);
        if (selector == 0xbc1c58d1) {
            revert MockResolverFailure(bytes32(data[4:36]));
        }
        if (selector != 0x3b3b57de && selector != 0x59d1d43c && selector != 0xf1cb7e06) {
            assembly {
                return(0, 0)
            }
        }
        string[] memory urls = new string[](1);
        urls[0] = url;
        revert OffchainLookup(address(this), urls, data, this.resolveCallback.selector, data);
    }

    function resolveCallback(bytes calldata response, bytes calldata) external pure returns (bytes memory) {
        return response;
    }
}
