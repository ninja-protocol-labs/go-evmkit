// Package v3 is a client for Aave V3's Pool, PoolAddressesProvider, AaveProtocolDataProvider, UiPoolDataProviderV3,
// AaveOracle, aTokens, variable debt tokens and WrappedTokenGatewayV3, built against aave-v3-origin V3.8 and decoding v3.6 errors too.
//
// solidity/ is aave-dao/aave-v3-origin feat/V3.8 commit aedc9dd (OpenZeppelin v5.1.0 under deps/) with import paths made relative.
// It compiles standalone with solc 0.8.27, optimizer 200 runs, evm cancun, as upstream foundry.toml sets.
// solidity/provenance.json pins each file's source, sha256 and import rewrite, and TestSolidityMatchesProvenance checks it.
//
// Pool follows V3.8, and methods older revisions lack say so in their comments.
// The math helpers take the POOL_REVISION from GetRevision, since rounding and interest formulas changed between revisions.
// UiPoolDataProvider decodes the V3.8 layout only, so older deployments fail to decode.
//
// aTokens and debt tokens store scaled balances, the amount divided by the liquidity or borrow index.
// balanceOf returns the actual amount, and ATokenBalance and VariableDebtBalance convert a scaled balance the same way.
//
// An account is in at most one eMode category, 0 meaning none, which changes its LTV, threshold and borrowable reserves.
// CalculateUserAccountData rebuilds getUserAccountData offline with that category applied.
//
// A WrappedTokenGatewayV3 is deployed against one Pool and current gateways ignore the pool argument,
// so compare the gateway's Pool getter with the intended pool before sending.
package v3
