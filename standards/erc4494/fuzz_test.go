package erc4494

import (
	"encoding/json/jsontext"
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// go test -run '^$' -fuzz '^FuzzPermitSignEncodeRoundTrips$' -fuzztime=10s ./standards/erc4494
func FuzzPermitSignEncodeRoundTrips(f *testing.F) {
	f.Add([]byte{0x11}, []byte{0x2a}, []byte{0x03}, []byte{0x69, 0x55, 0xb9, 0x00}, false)
	f.Add([]byte{}, []byte{}, []byte{}, []byte{}, true)
	f.Add(make([]byte, 40), make([]byte, 32), make([]byte, 32), make([]byte, 32), true)
	f.Fuzz(func(t *testing.T, seed, tokenBytes, nonceBytes, deadlineBytes []byte, compact bool) {
		if len(tokenBytes) > 32 {
			tokenBytes = tokenBytes[:32]
		}
		if len(nonceBytes) > 32 {
			nonceBytes = nonceBytes[:32]
		}
		if len(deadlineBytes) > 32 {
			deadlineBytes = deadlineBytes[:32]
		}
		keyHash := core.Keccak256(append(append([]byte{}, seed...), 0x4b))
		key, err := types.NewPrivateKeyFromHex(keyHash.String())
		if err != nil {
			return
		}
		owner := core.PubkeyToAddress(key.PublicKey())
		token := types.NewAddressFromBytes(core.Keccak256(append(append([]byte{}, seed...), 0x54)).Bytes()[12:])
		spender := types.NewAddressFromBytes(core.Keccak256(append(append([]byte{}, seed...), 0x53)).Bytes()[12:])
		tokenID := new(big.Int).SetBytes(tokenBytes)
		deadline := new(big.Int).SetBytes(deadlineBytes)
		domain := eip712.NewDomain("evmkit test ERC4494", DefaultVersion, big.NewInt(11155111), token, nil)
		permit := NewPermit(spender, tokenID, new(big.Int).SetBytes(nonceBytes), deadline)

		sig, err := permit.Sign(domain, key)
		require.NoError(t, err)
		digest, err := permit.Hash(domain)
		require.NoError(t, err)
		pub, err := sig.ECRecover(digest)
		require.NoError(t, err)
		require.True(t, core.PubkeyToAddress(pub).Equal(owner))

		sigBytes := sig.LegacyBytes()
		if compact {
			sigBytes, err = sig.CompactBytes()
			require.NoError(t, err)
		}
		calldata, err := EncodePermit(spender, tokenID, deadline, sigBytes)
		require.NoError(t, err)
		vals, err := permitFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.True(t, spender.Equal(vals[0].(*types.Address)))
		require.Zero(t, tokenID.Cmp(vals[1].(*big.Int)))
		require.Zero(t, deadline.Cmp(vals[2].(*big.Int)))
		require.Equal(t, sigBytes, vals[3])
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./standards/erc4494
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0, 0x00, 0x00})
	f.Add([]byte{0x7e, 0x27, 0x32, 0x89})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		err := DecodeError(data)
		require.Error(t, err)
		matched := 0
		for _, sentinel := range []error{ErrExpiredPermit, ErrInvalidPermitSignature, erc721.ErrNonexistentToken, ErrUnknown} {
			if errors.Is(err, sentinel) {
				matched++
			}
		}
		require.Equal(t, 1, matched)

		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(data) + `"`)}
		mapped := MapRevertError(rpcErr)
		require.Error(t, mapped)
		require.ErrorIs(t, mapped, rpcErr)
	})
}

// go test -run '^$' -fuzz '^FuzzReasonRoundTrips$' -fuzztime=10s ./standards/erc4494
func FuzzReasonRoundTrips(f *testing.F) {
	f.Add("!PERMIT_DEADLINE_EXPIRED!")
	f.Add("!INVALID_PERMIT_SIGNATURE!")
	f.Add("!UNKNOWN_TOKEN!")
	f.Add("ERC721: owner query for nonexistent token")
	f.Add("")
	f.Fuzz(func(t *testing.T, reason string) {
		sel := errReason.Selector()
		args, err := abi.Pack(errReason.Inputs, reason)
		if err != nil {
			return
		}
		err = DecodeError(append(append([]byte{}, sel[:]...), args...))
		switch reason {
		case "!PERMIT_DEADLINE_EXPIRED!":
			require.ErrorIs(t, err, ErrExpiredPermit)
		case "!INVALID_PERMIT_SIGNATURE!":
			require.ErrorIs(t, err, ErrInvalidPermitSignature)
		case "!UNKNOWN_TOKEN!", "ERC721: owner query for nonexistent token", "ERC721: operator query for nonexistent token", "ERC721: approved query for nonexistent token":
			require.ErrorIs(t, err, erc721.ErrNonexistentToken)
		default:
			require.ErrorIs(t, err, ErrUnknown)
		}
	})
}
