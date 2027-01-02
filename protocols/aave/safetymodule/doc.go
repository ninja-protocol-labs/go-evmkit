// Package safetymodule is the client for Aave's legacy Safety Module: StakedTokenV3 deployments such as stkAAVE, where stake, cooldown, then redeem inside the unstake window, and claim AAVE rewards.
// StakedAaveV3 adds claimRewardsAndStake for stkAAVE; slashing, admin roles and governance delegation are left out, and Umbrella, the staking that replaces it, is not covered here.
// solidity/ vendors the Sourcify sources of the StakedAaveV3 implementation, see solidity/provenance.json.
package safetymodule
