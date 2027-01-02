// Package gsm is the client for Aave's GHO Stability Module, which swaps GHO one-for-one against an ERC-4626 stata token of a stablecoin, such as waEthUSDC, at a fixed price and fee.
// Sell the underlying for GHO up to the exposure cap and the GhoReserve limit, buy it back with GHO up to the held liquidity, or have anyone relay a signed trade with the WithSig calls.
// Wrap the stablecoin into its stata token first, since the GSM never takes USDC or USDT itself.
// Ethereum runs OpenZeppelin 4 builds that revert with strings, and Arbitrum and Monad run OpenZeppelin 5 builds with custom errors, and DecodeError maps both.
// GHO is a solmate ERC-20, so a short GHO allowance or balance on a buy reverts with panic 0x11 (ErrUnknown).
// Freeze, seize, rescue and configuration calls are role-gated and left out, and so is Avalanche's PermissionedGsm4626, whose trades need a role.
// solidity/ vendors the Sourcify sources of both builds, see solidity/provenance.json.
package gsm
