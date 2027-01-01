// Package etherfi is the client for ether.fi's Ethereum liquid staking: LiquidityPool to stake ETH for eETH and request withdrawals, eETH, weETH with wrap and the exchange rate, and WithdrawRequestNFT to track and claim requests.
// A withdrawal request is an NFT finalized later by the oracle, so claim it once IsFinalized is true; RedemptionManager instant redemption is not covered.
// solidity/ vendors the Sourcify sources of each deployed implementation under its own directory, see solidity/provenance.json.
package etherfi
