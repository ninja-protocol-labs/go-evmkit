// Package stakemanager is a client for Polygon PoS delegation, whose StakeManager and per-validator ValidatorShare contracts live on Ethereum.
// Delegators buy, sell, restake and claim through a ValidatorShare with the POL entry points, and the logs come from the StakingInfo logger and the EventsHub.
// Validator-operator, governance and legacy MATIC calls are left out, and solidity/ holds the vendored pos-contracts sources with their provenance.
package stakemanager
