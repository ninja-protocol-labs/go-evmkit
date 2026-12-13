package core

import (
	"bytes"
	"math/big"
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzTransactionCopyEncodesTheSame$' -fuzztime=10s ./core
func FuzzTransactionCopyEncodesTheSame(f *testing.F) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	if err != nil {
		f.Fatal(err)
	}
	other, err := types.NewPrivateKeyFromBig(big.NewInt(0xb0b))
	if err != nil {
		f.Fatal(err)
	}
	to := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	auth := Authorization{ChainID: big.NewInt(1), Address: to, Nonce: 8}
	if err := auth.Sign(key); err != nil {
		f.Fatal(err)
	}
	for _, txn := range []Transaction{
		&LegacyTx{ChainID: big.NewInt(1), Nonce: 7, GasPrice: big.NewInt(10), GasLimit: 21_000, To: to, Value: big.NewInt(1), Data: []byte{0x01}},
		&DynamicFeeTx{ChainID: big.NewInt(1), Nonce: 7, GasTipCap: big.NewInt(1), GasFeeCap: big.NewInt(10), GasLimit: 21_000, To: to, Value: big.NewInt(1), AccessList: AccessList{{Address: to, StorageKeys: []types.Hash{{}}}}},
		&SetCodeTx{ChainID: big.NewInt(1), Nonce: 7, GasTipCap: big.NewInt(1), GasFeeCap: big.NewInt(10), GasLimit: 80_000, To: to, Value: big.NewInt(0), AuthList: AuthorizationList{auth}},
	} {
		if err := txn.Sign(key); err != nil {
			f.Fatal(err)
		}
		raw, err := txn.EncodeRLP()
		if err != nil {
			f.Fatal(err)
		}
		f.Add(raw)
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		txn, err := DecodeTransaction(raw)
		if err != nil {
			return
		}
		want, err := txn.EncodeRLP()
		if err != nil {
			return
		}
		var cp Transaction
		switch v := txn.(type) {
		case *LegacyTx:
			cp = v.Copy()
		case *DynamicFeeTx:
			cp = v.Copy()
		case *SetCodeTx:
			cp = v.Copy()
		default:
			return
		}
		if err := txn.Sign(other); err != nil {
			return
		}
		got, err := cp.EncodeRLP()
		if err != nil {
			t.Fatalf("copy of %x does not encode: %v", raw, err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("copy encodes %x, want %x", got, want)
		}
	})
}
