// Package vrf is the Chainlink VRF v2.5 client for the subscription coordinator and the direct funding wrapper.
//
// solidity/ holds only the interfaces, libraries and consumer bases taken verbatim, with import paths rewritten,
// from the Sourcify-verified sources of the Base Sepolia coordinator 0x5C210eF41CD1a72de73bF76eC39637bB0d3d7BEE
// and wrapper 0x7a1BaC17Ccc5b313516C5E16fb24f7659aA5ebed (smartcontractkit/chainlink contracts/src/v0.8, solc 0.8.19).
//
// The custom errors, events and require strings mapped here come from the same verified sources, files not vendored:
// vrf/dev/SubscriptionAPI.sol, vrf/dev/VRFCoordinatorV2_5.sol and vrf/dev/VRFV2PlusWrapper.sol.
package vrf
