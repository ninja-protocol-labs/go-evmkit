// Package types defines Address, Hash, Signature and the key types.
//
// A nil *Address or *Hash means the value is absent, for example the To of a contract creation,
// while the all-zero value is a real address or hash. IsZero is true for both and Equal tells them apart.
// Bytes, String and Copy need a non-nil receiver. Bytes returns a copy, so editing it does not change the value.
package types
