// Package kinetiq is a client for Kinetiq liquid staking on HyperEVM, whose kHYPE grows in HYPE as validator rewards accrue.
// Stakers stake HYPE through the StakingManager diamond, then queue kHYPE withdrawals confirmed after the delay or unstake instantly from the pool at a fee.
// kHYPE itself is an ERC-20 with ERC-2612 permits served by the standards packages, and solidity/ holds the vendored sources with their provenance.
package kinetiq
