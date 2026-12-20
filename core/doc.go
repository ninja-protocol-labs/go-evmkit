// Package core holds the transaction, block, receipt and log types shared by every other package.
//
// LegacyTx (type 0), DynamicFeeTx (type 2) and SetCodeTx (type 4) implement Transaction.
// Sign stores a signature over the fields as they are at that moment. Hash, EncodeRLP and Sender then use it as is,
// so editing a field after Sign leaves a signature for different content. Sign again, or edit a Copy.
//
// Transaction structs hold pointers and slices, so assigning one shares them. Copy returns a deep copy,
// and getters such as Amount and Chain return copies too.
// Block, Receipt, Log and TransactionInfo decode node responses and keep the raw JSON for chain-specific fields.
package core
