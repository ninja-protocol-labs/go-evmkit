// Package v3 is a client for Uniswap V3's factory, pools, NonfungiblePositionManager, SwapRouter02 and QuoterV2.
//
// A multi-hop path is token | fee | token | ... | token, built by EncodePath with one fee per hop.
// Exact-input swaps and quotes take the path from tokenIn to tokenOut.
// Exact-output swaps and quotes take it reversed, from tokenOut to tokenIn, as the contracts expect.
package v3
