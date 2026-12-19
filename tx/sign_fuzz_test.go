package tx

import (
	"errors"
	"math/big"
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
)

// go test -run '^$' -fuzz '^FuzzSignSelfAuthorizationNonce$' -fuzztime=10s ./tx
func FuzzSignSelfAuthorizationNonce(f *testing.F) {
	f.Add(uint64(7), uint64(8), uint64(9), false)
	f.Add(uint64(7), uint64(7), uint64(8), false)
	f.Add(uint64(0), uint64(1), uint64(3), true)
	f.Add(^uint64(0)-2, ^uint64(0)-1, ^uint64(0), false)
	f.Add(^uint64(0), uint64(0), uint64(1), false)
	f.Add(uint64(7), uint64(8), ^uint64(0), true)
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	if err != nil {
		f.Fatal(err)
	}
	other, err := types.NewPrivateKeyFromBig(big.NewInt(0xb0b))
	if err != nil {
		f.Fatal(err)
	}
	to := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	f.Fuzz(func(t *testing.T, txNonce, firstNonce, secondNonce uint64, secondByOther bool) {
		first := core.Authorization{ChainID: big.NewInt(1), Address: to, Nonce: firstNonce}
		if err := first.Sign(key); err != nil {
			t.Fatal(err)
		}
		second := core.Authorization{ChainID: big.NewInt(1), Address: to, Nonce: secondNonce}
		signer := key
		if secondByOther {
			signer = other
		}
		if err := second.Sign(signer); err != nil {
			t.Fatal(err)
		}
		cfg := NewSetCodeTxConfigurator(nil, to, big.NewInt(0), nil, core.AuthorizationList{first, second}).
			WithChainID(big.NewInt(1)).WithNonce(txNonce).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))

		_, err := Sign(t.Context(), mocks.NewClient(t), cfg.Builder(), cfg, key)
		maxNonce := ^uint64(0)
		firstOK := txNonce < maxNonce-1 && firstNonce == txNonce+1
		want := firstOK && secondNonce != maxNonce && (secondByOther || secondNonce == firstNonce+1)
		if want && err != nil {
			t.Fatalf("tx nonce %d, auth nonces %d %d (other %v): %v", txNonce, firstNonce, secondNonce, secondByOther, err)
		}
		if !want && !errors.Is(err, core.ErrNonceMax) && !errors.Is(err, ErrAuthorizationNonce) && !errors.Is(err, ErrAuthorizationNonceMax) {
			t.Fatalf("tx nonce %d, auth nonces %d %d (other %v): got %v, want ErrNonceMax, ErrAuthorizationNonce or ErrAuthorizationNonceMax", txNonce, firstNonce, secondNonce, secondByOther, err)
		}
	})
}
