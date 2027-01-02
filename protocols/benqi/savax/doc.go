// Package savax is a client for Benqi liquid staking on Avalanche C-Chain, whose sAVAX shares grow in AVAX as rewards accrue.
// Stakers submit AVAX, queue unlock requests that burn shares at the current rate, and redeem them after the cooldown once the queue is funded.
// Role-gated admin, reward and treasury calls are left out, and solidity/ holds the vendored StakedAvax sources with their provenance.
package savax
