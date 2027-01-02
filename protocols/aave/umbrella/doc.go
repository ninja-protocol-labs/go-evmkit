// Package umbrella is the client for Aave Umbrella: stake tokens, ERC-4626 vaults with a cooldown and withdrawal window, its rewards controller and the batch helper that routes tokens, aTokens and StataTokens in and out.
// The Umbrella core is read-only here, slashing and admin calls being governance-only; stkAAVE is in safetymodule and StataToken wrapping is left to the helper.
// solidity/ vendors the Sourcify sources of the four implementations, see solidity/provenance.json.
package umbrella
