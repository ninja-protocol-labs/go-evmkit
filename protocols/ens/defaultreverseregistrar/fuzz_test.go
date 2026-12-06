package defaultreverseregistrar

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip191"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
)

// go test -run '^$' -fuzz '^FuzzCalldataRoundTrips$' -fuzztime=10s ./protocols/ens/defaultreverseregistrar
func FuzzCalldataRoundTrips(f *testing.F) {
	f.Add("evmkit.eth", uint64(1700000000), []byte{0x11}, true)
	f.Add("", uint64(0), []byte{}, false)
	f.Add("\x00\xff", ^uint64(0), make([]byte, 65), true)
	f.Fuzz(func(t *testing.T, name string, expiry uint64, seed []byte, enabled bool) {
		addr := types.NewAddressFromBytes(core.Keccak256(seed).Bytes()[12:])
		contract := types.NewAddressFromBytes(core.Keccak256(append([]byte{0x01}, seed...)).Bytes()[12:])

		calldata, err := EncodeSetName(name)
		require.NoError(t, err)
		vals, err := setNameFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.Equal(t, name, vals[0].(string))

		calldata, err = EncodeSetNameForAddr(addr, name)
		require.NoError(t, err)
		vals, err = setNameForAddrFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.True(t, addr.Equal(vals[0].(*types.Address)))
		require.Equal(t, name, vals[1].(string))

		calldata, err = EncodeSetNameForAddrWithSignature(addr, expiry, name, seed)
		require.NoError(t, err)
		vals, err = setNameForAddrWithSignatureFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.True(t, addr.Equal(vals[0].(*types.Address)))
		require.Equal(t, expiry, vals[1].(*big.Int).Uint64())
		require.Equal(t, name, vals[2].(string))
		require.Equal(t, len(seed), len(vals[3].([]byte)))

		calldata, err = EncodeSetController(addr, enabled)
		require.NoError(t, err)
		vals, err = setControllerFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.Equal(t, enabled, vals[1].(bool))

		hash, err := SetNameForAddrHash(contract, addr, expiry, name)
		require.NoError(t, err)
		packed := append(append(append(append(append([]byte{}, contract.Bytes()...), 0x01, 0x2a, 0x67, 0xbc), addr.Bytes()...), new(big.Int).SetUint64(expiry).FillBytes(make([]byte, 32))...), name...)
		require.Equal(t, eip191.Hash(core.Keccak256(packed).Bytes()).String(), hash.String())
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./protocols/ens/defaultreverseregistrar
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	f.Add([]byte{0x8b, 0xaa, 0x57, 0x9f})
	f.Add([]byte{0x08, 0x19, 0xbd, 0xcd})
	f.Add([]byte{0x5e, 0x49, 0x89, 0xee})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add([]byte{0x4e, 0x48, 0x7b, 0x71})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		err := DecodeError(data)
		require.Error(t, err)
		known := 0
		for _, sentinel := range []error{ErrInvalidSignature, ErrSignatureExpired, ErrSignatureExpiryTooHigh, ErrNotController, erc173.ErrUnauthorizedAccount, erc173.ErrInvalidOwner, ErrUnknown} {
			if errors.Is(err, sentinel) {
				known++
			}
		}
		require.Equal(t, 1, known)
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeReturnsNeverPanic$' -fuzztime=10s ./protocols/ens/defaultreverseregistrar
func FuzzDecodeReturnsNeverPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add(make([]byte, 64))
	f.Add(make([]byte, 96))
	f.Fuzz(func(t *testing.T, data []byte) {
		if name, err := DecodeNameForAddr(data); err == nil {
			require.LessOrEqual(t, len(name), len(data))
		}
		if enabled, err := DecodeControllers(data); err == nil {
			require.Equal(t, enabled, data[31] == 1)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzExtractNeverPanics$' -fuzztime=10s ./protocols/ens/defaultreverseregistrar
func FuzzExtractNeverPanics(f *testing.F) {
	f.Add(uint8(1), make([]byte, 64), []byte{0x01})
	f.Add(uint8(0), []byte{0x01}, []byte{})
	f.Add(uint8(2), make([]byte, 128), []byte{0x02})
	f.Fuzz(func(t *testing.T, topicCount uint8, data, seed []byte) {
		registrar := types.MustNewAddressFromHex("0x4F382928805ba0e23B30cFB75fC9E848e82DFD47")
		nameTopics := []*types.Hash{types.MustNewHashFromHex("0x8af7a4c7007a33f680904f3b64733396b730fef22d79555dee29801ca2e479a9")}
		controllerTopics := []*types.Hash{types.MustNewHashFromHex("0x4c97694570a07277810af7e5669ffd5f6a2d6b74b6e9a274b8b870fd5114cf87")}
		for i := range int(topicCount % 3) {
			topic := core.Keccak256(append([]byte{byte(i)}, seed...))
			nameTopics = append(nameTopics, topic)
			controllerTopics = append(controllerTopics, topic)
		}

		names, err := ExtractNamesForAddrChanged([]tx.Log{{Address: registrar, Topics: nameTopics, Data: data}})
		if err == nil && len(names) == 1 {
			require.Len(t, nameTopics, 2)
			require.Equal(t, nameTopics[1].Bytes()[12:], names[0].Addr.Bytes())
		}
		controllers, err := ExtractControllersChanged([]tx.Log{{Address: registrar, Topics: controllerTopics, Data: data}})
		if err == nil && len(controllers) == 1 {
			require.Len(t, controllerTopics, 2)
			require.Equal(t, controllers[0].Enabled, data[31] == 1)
		}
	})
}
