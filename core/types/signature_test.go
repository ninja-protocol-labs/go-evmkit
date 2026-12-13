package types

import (
	"bytes"
	"math/big"
	"sync"
	"testing"

	"github.com/ninja-protocol-labs/go-lib-cryptography/secp256k1"
)

func testSignature(t *testing.T) (*PrivateKey, *Hash, *Signature) {
	t.Helper()
	priv, err := GeneratePrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	digest := NewHashFromBytes([]byte("some 32 byte digest padded out!"))
	sig, err := priv.Sign(digest)
	if err != nil {
		t.Fatal(err)
	}
	return priv, digest, sig
}

func TestNewSignatureFromBytes(t *testing.T) {
	_, _, sig := testSignature(t)

	parsed, err := NewSignatureFromBytes(sig.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if !sig.Equal(parsed) {
		t.Error("roundtrip through bytes changed the signature")
	}

	tests := []struct {
		name string
		in   []byte
	}{
		{"too short", make([]byte, SignatureLength-1)},
		{"too long", make([]byte, SignatureLength+1)},
		{"all zero", make([]byte, SignatureLength)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewSignatureFromBytes(tt.in); err == nil {
				t.Error("expected error, got nil")
			}
		})
	}
}

func TestNewSignatureFromBytesNormalizesWalletV(t *testing.T) {
	_, digest, sig := testSignature(t)

	wallet := sig.LegacyBytes()
	if wallet[64] != 27 && wallet[64] != 28 {
		t.Fatalf("LegacyBytes v = %d, want 27 or 28", wallet[64])
	}
	parsed, err := NewSignatureFromBytes(wallet)
	if err != nil {
		t.Fatal(err)
	}
	if !sig.Equal(parsed) {
		t.Error("a 27/28 signature must parse to the same recovery id as its 0/1 form")
	}
	if got := parsed.V().Uint64(); got != uint64(wallet[64]-27) {
		t.Errorf("V() = %d, want %d", got, wallet[64]-27)
	}
	if got := parsed.LegacyV().Uint64(); got != uint64(wallet[64]) {
		t.Errorf("LegacyV() = %d, want %d", got, wallet[64])
	}
	if !bytes.Equal(parsed.LegacyBytes(), wallet) {
		t.Error("LegacyBytes of a parsed 27/28 signature must round-trip")
	}
	if !bytes.Equal(parsed.Bytes(), sig.Bytes()) {
		t.Error("Bytes of a parsed 27/28 signature must carry the 0/1 recovery id")
	}
	fromHex, err := NewSignatureFromHex(parsed.String()[:130] + "1c")
	if err != nil {
		t.Fatal(err)
	}
	if fromHex.V().Uint64() != 1 {
		t.Errorf("hex v 0x1c parsed to V() = %d, want 1", fromHex.V().Uint64())
	}
	pub, err := parsed.ECRecover(digest)
	if err != nil {
		t.Fatal(err)
	}
	want, err := sig.ECRecover(digest)
	if err != nil {
		t.Fatal(err)
	}
	if !pub.Equal(want) {
		t.Error("a 27/28 signature must recover the same key")
	}

	for _, v := range []byte{2, 3, 4, 26, 29, 30, 35, 36, 37, 38, 54, 55, 255} {
		in := sig.Bytes()
		in[64] = v
		if _, err := NewSignatureFromBytes(in); err == nil {
			t.Errorf("v = %d: expected error, got nil", v)
		}
	}
}

func TestNewSignatureFromHex(t *testing.T) {
	_, _, sig := testSignature(t)

	parsed, err := NewSignatureFromHex(sig.String())
	if err != nil {
		t.Fatal(err)
	}
	if !sig.Equal(parsed) {
		t.Error("roundtrip through hex changed the signature")
	}

	if _, err := NewSignatureFromHex("0x1234"); err == nil {
		t.Error("expected error for too-short hex, got nil")
	}
}

func TestNewSignatureFromBig(t *testing.T) {
	_, _, sig := testSignature(t)

	parsed, err := NewSignatureFromBig(sig.Big())
	if err != nil {
		t.Fatal(err)
	}
	if !sig.Equal(parsed) {
		t.Error("roundtrip through big.Int changed the signature")
	}

	tooLarge := new(big.Int).Lsh(big.NewInt(1), 8*(SignatureLength+1))
	if _, err := NewSignatureFromBig(tooLarge); err == nil {
		t.Error("expected error for oversized big.Int, got nil")
	}
}

func TestSignatureBytesLayout(t *testing.T) {
	_, _, sig := testSignature(t)

	b := sig.Bytes()
	if len(b) != SignatureLength {
		t.Fatalf("length = %d, want %d", len(b), SignatureLength)
	}

	r := sig.R().FillBytes(make([]byte, 32))
	s := sig.S().FillBytes(make([]byte, 32))
	v := byte(sig.V().Uint64())

	want := append(append(append([]byte{}, r...), s...), v)
	if !bytes.Equal(b, want) {
		t.Errorf("Bytes() layout mismatch: got %x want %x", b, want)
	}
}

func TestSignatureBytesIsCopy(t *testing.T) {
	_, _, sig := testSignature(t)

	b1 := sig.Bytes()
	b1[0] ^= 0xFF
	b2 := sig.Bytes()
	if bytes.Equal(b1, b2) {
		t.Error("Bytes() must return a fresh copy each time")
	}
}

func TestSignatureLegacyV(t *testing.T) {
	_, _, sig := testSignature(t)

	want := new(big.Int).Add(sig.V(), big.NewInt(27))
	if sig.LegacyV().Cmp(want) != 0 {
		t.Errorf("got %s want %s", sig.LegacyV(), want)
	}
}

func TestSignatureEIP155V(t *testing.T) {
	_, _, sig := testSignature(t)

	chainID := big.NewInt(1)
	want := new(big.Int).Mul(chainID, big.NewInt(2))
	want.Add(want, big.NewInt(35))
	want.Add(want, sig.V())

	if sig.EIP155V(chainID).Cmp(want) != 0 {
		t.Errorf("got %s want %s", sig.EIP155V(chainID), want)
	}
}

func TestSignatureEqual(t *testing.T) {
	_, digest, sig1 := testSignature(t)
	sig2, err := NewSignatureFromBytes(sig1.Bytes())
	if err != nil {
		t.Fatal(err)
	}

	priv3, err := GeneratePrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	sig3, err := priv3.Sign(digest)
	if err != nil {
		t.Fatal(err)
	}
	var nilSig *Signature

	if !sig1.Equal(sig2) {
		t.Error("equal signatures reported as different")
	}
	if sig1.Equal(sig3) {
		t.Error("different signatures reported as equal")
	}
	if sig1.Equal(nilSig) {
		t.Error("non-nil signature equal to nil signature")
	}
	if !nilSig.Equal(nil) {
		t.Error("nil signature should equal nil")
	}
}

func TestSignatureIsZero(t *testing.T) {
	var nilSig *Signature
	if !nilSig.IsZero() {
		t.Error("nil signature should be zero")
	}

	_, _, sig := testSignature(t)
	if sig.IsZero() {
		t.Error("generated signature reported as zero")
	}
}

func TestSignatureIsLowS(t *testing.T) {
	_, _, sig := testSignature(t)
	if !sig.IsLowS() {
		t.Fatal("a fresh signature must be low-s")
	}

	order := secp256k1.Order()
	raw := sig.Bytes()
	new(big.Int).Sub(new(big.Int).SetBytes(order[:]), sig.S()).FillBytes(raw[32:64])
	high, err := NewSignatureFromBytes(raw)
	if err != nil {
		t.Fatal(err)
	}
	if high.IsLowS() {
		t.Fatal("n-s must not be low-s")
	}
}

func TestSignatureStringStable(t *testing.T) {
	_, _, sig := testSignature(t)

	first := sig.String()
	second := sig.String()
	if first != second {
		t.Errorf("String() mismatch: %s vs %s", first, second)
	}
}

func TestSignatureConcurrentReads(t *testing.T) {
	priv, err := GeneratePrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	sig, err := priv.Sign(NewHashFromBytes([]byte("concurrent signature reads")))
	if err != nil {
		t.Fatal(err)
	}
	want := sig.String()
	wantR := sig.R()
	wantS := sig.S()

	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 100 {
				if sig.String() != want || sig.R().Cmp(wantR) != 0 || sig.S().Cmp(wantS) != 0 {
					t.Error("signature value changed under concurrent reads")
					return
				}
				_ = sig.Bytes()
				_ = sig.LegacyBytes()
				_, _ = sig.CompactBytes()
			}
		}()
	}
	wg.Wait()
}

func TestSignatureRSAreCopies(t *testing.T) {
	priv, err := GeneratePrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	sig, err := priv.Sign(NewHashFromBytes([]byte("r and s are copies")))
	if err != nil {
		t.Fatal(err)
	}
	want := sig.String()

	sig.R().SetInt64(0)
	sig.S().SetInt64(0)
	if sig.String() != want {
		t.Errorf("mutating R()/S() results changed the signature to %s", sig.String())
	}
}

func TestSignatureECRecover(t *testing.T) {
	priv, digest, sig := testSignature(t)

	recovered, err := sig.ECRecover(digest)
	if err != nil {
		t.Fatal(err)
	}
	if !recovered.Equal(priv.PublicKey()) {
		t.Error("ECRecover did not return the signer's public key")
	}

	wrongDigest := NewHashFromBytes([]byte("a completely different digest!!"))
	recovered2, err := sig.ECRecover(wrongDigest)
	if err == nil && recovered2.Equal(priv.PublicKey()) {
		t.Error("ECRecover with the wrong digest should not recover the same key")
	}
}

func TestSignatureCompactRoundTrip(t *testing.T) {
	_, _, sig := testSignature(t)

	compact, err := sig.CompactBytes()
	if err != nil {
		t.Fatal(err)
	}
	if len(compact) != CompactSignatureLength {
		t.Fatalf("compact length = %d, want %d", len(compact), CompactSignatureLength)
	}

	parsed, err := NewSignatureFromCompact(compact)
	if err != nil {
		t.Fatal(err)
	}
	if !sig.Equal(parsed) {
		t.Error("roundtrip through compact bytes changed the signature")
	}
}

func TestSignatureCompactEncodesRecoveryIDInTopBit(t *testing.T) {
	_, _, sig := testSignature(t)

	compact, err := sig.CompactBytes()
	if err != nil {
		t.Fatal(err)
	}

	gotYParity := compact[32] >> 7
	if byte(sig.V().Uint64()) != gotYParity {
		t.Errorf("top bit of compact[32] = %d, want recovery id %d", gotYParity, sig.V().Uint64())
	}
}

func TestSignatureCompactRejectsHighRecoveryID(t *testing.T) {
	_, _, sig := testSignature(t)
	sig.v = 2

	if _, err := sig.CompactBytes(); err == nil {
		t.Error("expected an error for a recovery id above 1")
	}
}

func TestNewSignatureFromCompactRejectsWrongLength(t *testing.T) {
	tests := []struct {
		name string
		in   []byte
	}{
		{"too short", make([]byte, CompactSignatureLength-1)},
		{"too long", make([]byte, CompactSignatureLength+1)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewSignatureFromCompact(tt.in); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func TestSignatureCompactBytesDoesNotAliasCaller(t *testing.T) {
	_, _, sig := testSignature(t)

	compact, err := sig.CompactBytes()
	if err != nil {
		t.Fatal(err)
	}
	original := bytes.Clone(compact)
	compact[0] ^= 0xff

	again, err := sig.CompactBytes()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(again, original) {
		t.Error("mutating a returned compact encoding affected a later call")
	}
}

func TestSignatureCopyIsIndependent(t *testing.T) {
	key, err := NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	if err != nil {
		t.Fatal(err)
	}
	other, err := NewPrivateKeyFromBig(big.NewInt(0xb0b))
	if err != nil {
		t.Fatal(err)
	}
	digest := MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000001")
	sig, err := key.Sign(digest)
	if err != nil {
		t.Fatal(err)
	}
	otherSig, err := other.Sign(digest)
	if err != nil {
		t.Fatal(err)
	}

	want := sig.Bytes()
	cp := sig.Copy()
	*sig = *otherSig
	if !bytes.Equal(cp.Bytes(), want) {
		t.Fatalf("copy changed with the original: %x, want %x", cp.Bytes(), want)
	}
	if (*Signature)(nil).Copy() != nil {
		t.Fatal("nil signature copy is not nil")
	}
	if !(&Signature{}).Copy().IsZero() {
		t.Fatal("zero signature copy is not zero")
	}
}
