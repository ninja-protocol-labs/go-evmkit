// Package abi encodes and decodes Solidity ABI data: function calls, return values, events and custom errors.
//
// NewFunction, NewEvent and NewError (and their Parse forms) deep-copy their types and cache the selector or topic.
// Treat the results as read-only: editing Name or the types afterwards leaves the cached selector stale.
// Read-only values are safe to share between goroutines, so build them once as package variables.
//
// Decoding returns bool, *types.Address, []byte for bytes and bytesN, string, native ints for 8, 16, 32 and 64 bits,
// *big.Int for every other width, and []any for arrays, slices and tuples. Dirty padding is rejected as Solidity does.
package abi
