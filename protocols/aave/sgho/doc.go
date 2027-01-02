// Package sgho is the client for sGHO, Aave's ERC-4626 GHO savings vault that grows a yield index at a governance-set target rate, with no cooldown and a supply cap.
// Redeems pay out of the vault's GHO balance, so maxRedeem and maxWithdraw can be below a holder's shares.
// GHO is a solmate ERC-20, so a short GHO allowance or balance reverts with panic 0x11 (ErrUnknown), not an ERC-20 error.
// Rate, cap and pause controls are governance-only and left out.
// solidity/ vendors the Sourcify sources of the implementation, see solidity/provenance.json.
package sgho
