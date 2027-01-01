// Package rocketpool is the client for Rocket Pool's Ethereum liquid staking: RocketStorage for the current contract addresses, RocketDepositPool to stake ETH for rETH, the deposit settings, and rETH with its exchange rate and burn.
// rETH has no withdrawal queue, so Burn pays only from the ETH collateral on hand and the backend decides whether to swap instead.
// solidity/ vendors the Sourcify sources of each deployed contract under its own directory, see solidity/provenance.json.
package rocketpool
