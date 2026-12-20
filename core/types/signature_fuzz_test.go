package types

import (
	"bytes"
	"encoding/hex"
	"math/big"
	"testing"
)

// go test -run '^$' -fuzz '^FuzzSignatureFromBytes$' -fuzztime=10s ./core/types
func FuzzSignatureFromBytes(f *testing.F) {
	valid := append(append(bytes.Repeat([]byte{0x11}, 32), bytes.Repeat([]byte{0x22}, 32)...), 0x01)
	f.Add(valid)
	f.Add(append(append(bytes.Repeat([]byte{0x11}, 32), append([]byte{0x80}, bytes.Repeat([]byte{0x22}, 31)...)...), 0x00))
	f.Add(append(append(bytes.Repeat([]byte{0x11}, 32), bytes.Repeat([]byte{0x22}, 32)...), 0x1b))
	f.Add(append(make([]byte, 64), 0x00))
	f.Add(append(bytes.Repeat([]byte{0xff}, 64), 0x00))
	f.Add(valid[:64])
	f.Fuzz(func(t *testing.T, b []byte) {
		n, _ := new(big.Int).SetString("fffffffffffffffffffffffffffffffebaaedce6af48a03bbfd25e8cd0364141", 16)
		sig, err := NewSignatureFromBytes(b)
		if len(b) != SignatureLength {
			if err == nil {
				t.Fatalf("accepted %d-byte signature", len(b))
			}
			return
		}
		r := new(big.Int).SetBytes(b[:32])
		s := new(big.Int).SetBytes(b[32:64])
		v := b[64]
		inRange := r.Sign() > 0 && s.Sign() > 0 && r.Cmp(n) < 0 && s.Cmp(n) < 0 && (v <= 1 || v == 27 || v == 28)
		if inRange != (err == nil) {
			t.Fatalf("r=%x s=%x v=%d in range %v but err = %v", r, s, v, inRange, err)
		}
		if err != nil {
			return
		}

		if legacy := sig.LegacyV().Uint64(); legacy != 27 && legacy != 28 {
			t.Fatalf("LegacyV() = %d, want 27 or 28", legacy)
		}
		if rb, sb := sig.RBytes(), sig.SBytes(); !bytes.Equal(rb[:], b[:32]) || !bytes.Equal(sb[:], b[32:64]) {
			t.Fatalf("RBytes/SBytes = %x/%x for %x", rb, sb, b)
		}
		if sig.R().Cmp(r) != 0 || sig.S().Cmp(s) != 0 {
			t.Fatalf("R/S = %s/%s, want %s/%s", sig.R(), sig.S(), r, s)
		}
		fromRSV, err := NewSignatureFromRSV(r, s, sig.RecoveryID())
		if err != nil || !fromRSV.Equal(sig) {
			t.Fatalf("NewSignatureFromRSV = %v, %v", fromRSV, err)
		}
		if fromBig, err := NewSignatureFromBig(new(big.Int).Neg(sig.Big())); err == nil {
			t.Fatalf("NewSignatureFromBig accepted a negative value: %v", fromBig)
		}
		if legacy := sig.LegacyBytes()[64]; legacy != 27 && legacy != 28 {
			t.Fatalf("LegacyBytes v = %d, want 27 or 28", legacy)
		}

		want := append([]byte{}, b...)
		if v >= 27 {
			want[64] = v - 27
		}
		if !bytes.Equal(sig.Bytes(), want) {
			t.Fatalf("Bytes() = %x, want %x", sig.Bytes(), want)
		}
		out := sig.Bytes()
		out[0] ^= 0xff
		if !bytes.Equal(sig.Bytes(), want) {
			t.Fatal("mutating Bytes() changed the signature")
		}
		if sig.String() != "0x"+hex.EncodeToString(want) {
			t.Fatalf("String() = %s, want 0x%x", sig.String(), want)
		}
		if sig.R().Cmp(r) != 0 || sig.S().Cmp(s) != 0 {
			t.Fatalf("R/S = %x/%x, want %x/%x", sig.R(), sig.S(), r, s)
		}
		sig.R().SetInt64(0)
		sig.S().SetInt64(0)
		if sig.R().Cmp(r) != 0 || sig.S().Cmp(s) != 0 {
			t.Fatal("mutating R()/S() changed the signature")
		}
		if sig.V().Uint64() != uint64(want[64]) {
			t.Fatalf("V() = %s, want %d", sig.V(), want[64])
		}
		if sig.LegacyV().Uint64() != uint64(want[64])+27 {
			t.Fatalf("LegacyV() = %s, want %d", sig.LegacyV(), uint64(want[64])+27)
		}
		if sig.LegacyBytes()[64] != want[64]+27 || !bytes.Equal(sig.LegacyBytes()[:64], b[:64]) {
			t.Fatalf("LegacyBytes() = %x", sig.LegacyBytes())
		}
		chainID := new(big.Int).SetBytes(b[:8])
		wantEIP155 := new(big.Int).Add(new(big.Int).Mul(chainID, big.NewInt(2)), big.NewInt(35+int64(want[64])))
		if sig.EIP155V(chainID).Cmp(wantEIP155) != 0 {
			t.Fatalf("EIP155V(%s) = %s, want %s", chainID, sig.EIP155V(chainID), wantEIP155)
		}
		if sig.IsLowS() != (s.Cmp(new(big.Int).Rsh(n, 1)) <= 0) {
			t.Fatalf("IsLowS() = %v for s=%x", sig.IsLowS(), s)
		}
		if sig.IsZero() {
			t.Fatal("valid signature reports IsZero")
		}

		fromHex, err := NewSignatureFromHex(sig.String())
		if err != nil || !fromHex.Equal(sig) || !sig.Equal(fromHex) {
			t.Fatalf("hex round trip = %v, %v", fromHex, err)
		}
		fromBig, err := NewSignatureFromBig(sig.Big())
		if err != nil || !fromBig.Equal(sig) {
			t.Fatalf("big round trip = %v, %v", fromBig, err)
		}

		compact := sig.CompactBytes()
		if !bytes.Equal(compact[:32], b[:32]) || compact[32]>>7 != want[64]|b[32]>>7 || compact[32]&0x7f != b[32]&0x7f || !bytes.Equal(compact[33:], b[33:64]) {
			t.Fatalf("CompactBytes() = %x for %x", compact, b)
		}
		fromCompact, err := NewSignatureFromCompact(compact)
		if b[32]&0x80 != 0 {
			if err == nil && fromCompact.Equal(sig) {
				t.Fatalf("compact round trip of a top-bit s %x must not be lossless", s)
			}
			return
		}
		if err != nil || !fromCompact.Equal(sig) {
			t.Fatalf("compact round trip = %v, %v", fromCompact, err)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzSignatureFromCompact$' -fuzztime=10s ./core/types
func FuzzSignatureFromCompact(f *testing.F) {
	f.Add(append(bytes.Repeat([]byte{0x11}, 32), bytes.Repeat([]byte{0x22}, 32)...))
	f.Add(append(bytes.Repeat([]byte{0x11}, 32), append([]byte{0xa2}, bytes.Repeat([]byte{0x22}, 31)...)...))
	f.Add(append(bytes.Repeat([]byte{0x11}, 32), append([]byte{0x80}, make([]byte, 31)...)...))
	f.Add(make([]byte, 64))
	f.Add(make([]byte, 63))
	f.Fuzz(func(t *testing.T, b []byte) {
		n, _ := new(big.Int).SetString("fffffffffffffffffffffffffffffffebaaedce6af48a03bbfd25e8cd0364141", 16)
		sig, err := NewSignatureFromCompact(b)
		if len(b) != CompactSignatureLength {
			if err == nil {
				t.Fatalf("accepted %d-byte compact signature", len(b))
			}
			return
		}
		r := new(big.Int).SetBytes(b[:32])
		sBytes := bytes.Clone(b[32:])
		v := sBytes[0] >> 7
		sBytes[0] &= 0x7f
		s := new(big.Int).SetBytes(sBytes)
		inRange := r.Sign() > 0 && s.Sign() > 0 && r.Cmp(n) < 0 && s.Cmp(n) < 0
		if inRange != (err == nil) {
			t.Fatalf("r=%x s=%x in range %v but err = %v", r, s, inRange, err)
		}
		if err != nil {
			return
		}
		if sig.V().Uint64() != uint64(v) || sig.R().Cmp(r) != 0 || sig.S().Cmp(s) != 0 {
			t.Fatalf("decoded r=%x s=%x v=%s, want r=%x s=%x v=%d", sig.R(), sig.S(), sig.V(), r, s, v)
		}
		full := sig.Bytes()
		if !bytes.Equal(full[:32], b[:32]) || !bytes.Equal(full[32:64], sBytes) || full[64] != v {
			t.Fatalf("Bytes() = %x for compact %x", full, b)
		}
		if compact := sig.CompactBytes(); !bytes.Equal(compact, b) {
			t.Fatalf("CompactBytes() = %x, want %x", compact, b)
		}
		fromFull, err := NewSignatureFromBytes(full)
		if err != nil || !fromFull.Equal(sig) {
			t.Fatalf("full round trip = %v, %v", fromFull, err)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzSignAndRecover$' -fuzztime=10s ./core/types
func FuzzSignAndRecover(f *testing.F) {
	f.Add(append(make([]byte, 31), 0x01), []byte("digest"))
	f.Add(bytes.Repeat([]byte{0x42}, 32), bytes.Repeat([]byte{0xff}, 32))
	f.Add([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xfe, 0xba, 0xae, 0xdc, 0xe6, 0xaf, 0x48, 0xa0, 0x3b, 0xbf, 0xd2, 0x5e, 0x8c, 0xd0, 0x36, 0x41, 0x40}, []byte{})
	f.Add(make([]byte, 32), []byte("zero key"))
	f.Fuzz(func(t *testing.T, key, digestBytes []byte) {
		priv, err := NewPrivateKeyFromBytes(key)
		if err != nil {
			return
		}
		pub := priv.PublicKey()
		digest := NewHashFromBytes(digestBytes)

		sig, err := priv.Sign(digest)
		if err != nil {
			t.Fatalf("Sign: %v", err)
		}
		if !sig.IsLowS() {
			t.Fatalf("Sign produced high-s %x", sig.S())
		}
		if sig.V().Uint64() > 1 {
			t.Fatalf("Sign produced recovery id %s", sig.V())
		}
		if !pub.Verify(digest, sig) {
			t.Fatal("Verify rejected a fresh signature")
		}
		recovered, err := sig.ECRecover(digest)
		if err != nil || !recovered.Equal(pub) {
			t.Fatalf("ECRecover = %v, %v", recovered, err)
		}

		parsed, err := NewSignatureFromBytes(sig.Bytes())
		if err != nil || !parsed.Equal(sig) || parsed.String() != sig.String() {
			t.Fatalf("bytes round trip = %v, %v", parsed, err)
		}
		compact := sig.CompactBytes()
		fromCompact, err := NewSignatureFromCompact(compact)
		if err != nil || !fromCompact.Equal(sig) {
			t.Fatalf("compact round trip = %v, %v", fromCompact, err)
		}
		recoveredCompact, err := fromCompact.ECRecover(digest)
		if err != nil || !recoveredCompact.Equal(pub) {
			t.Fatalf("ECRecover from compact = %v, %v", recoveredCompact, err)
		}

		other := digest.Copy()
		otherBytes := other.Bytes()
		otherBytes[HashLength-1] ^= 0x01
		other.SetBytes(otherBytes)
		if pub.Verify(other, sig) {
			t.Fatal("Verify accepted the signature for a different digest")
		}
		if wrong, err := sig.ECRecover(other); err == nil && wrong.Equal(pub) {
			t.Fatal("ECRecover on a different digest returned the signer")
		}
		if !digest.Equal(NewHashFromBytes(digestBytes)) {
			t.Fatal("mutating a copy of the digest changed the original")
		}
	})
}
