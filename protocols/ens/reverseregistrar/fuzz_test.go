package reverseregistrar

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
)

// go test -run '^$' -fuzz '^FuzzCalldataRoundTrips$' -fuzztime=10s ./protocols/ens/reverseregistrar
func FuzzCalldataRoundTrips(f *testing.F) {
	f.Add("evmkit.eth", []byte{0x11}, true)
	f.Add("", []byte{}, false)
	f.Add("\x00\xff", make([]byte, 65), true)
	f.Fuzz(func(t *testing.T, name string, seed []byte, enabled bool) {
		addr := types.NewAddressFromBytes(core.Keccak256(seed).Bytes()[12:])
		owner := types.NewAddressFromBytes(core.Keccak256(append([]byte{0x01}, seed...)).Bytes()[12:])
		resolver := types.NewAddressFromBytes(core.Keccak256(append([]byte{0x02}, seed...)).Bytes()[12:])

		calldata, err := EncodeClaimForAddr(addr, owner, resolver)
		require.NoError(t, err)
		vals, err := claimForAddrFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.True(t, addr.Equal(vals[0].(*types.Address)))
		require.True(t, owner.Equal(vals[1].(*types.Address)))
		require.True(t, resolver.Equal(vals[2].(*types.Address)))

		calldata, err = EncodeSetNameForAddr(addr, owner, resolver, name)
		require.NoError(t, err)
		vals, err = setNameForAddrFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.True(t, addr.Equal(vals[0].(*types.Address)))
		require.Equal(t, name, vals[3].(string))

		calldata, err = EncodeSetController(owner, enabled)
		require.NoError(t, err)
		vals, err = setControllerFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.True(t, owner.Equal(vals[0].(*types.Address)))
		require.Equal(t, enabled, vals[1].(bool))

		calldata, err = EncodeSetDefaultResolver(resolver)
		require.NoError(t, err)
		vals, err = setDefaultResolverFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.True(t, resolver.Equal(vals[0].(*types.Address)))
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./protocols/ens/reverseregistrar
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add([]byte{0x4e, 0x48, 0x7b, 0x71})
	f.Add([]byte{0xde, 0xad, 0xbe, 0xef})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		err := DecodeError(data)
		require.Error(t, err)
		known := 0
		for _, sentinel := range []error{ErrUnauthorised, ErrZeroResolver, erc173.ErrUnauthorizedAccount, erc173.ErrInvalidOwner, ErrUnknown} {
			if errors.Is(err, sentinel) {
				known++
			}
		}
		require.Equal(t, 1, known)
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeReturnsNeverPanic$' -fuzztime=10s ./protocols/ens/reverseregistrar
func FuzzDecodeReturnsNeverPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add(make([]byte, 64))
	f.Fuzz(func(t *testing.T, data []byte) {
		if addr, err := DecodeAddress(data); err == nil {
			require.Equal(t, data[12:32], addr.Bytes())
		}
		if enabled, err := DecodeControllers(data); err == nil {
			require.Equal(t, enabled, data[31] == 1)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzExtractNeverPanics$' -fuzztime=10s ./protocols/ens/reverseregistrar
func FuzzExtractNeverPanics(f *testing.F) {
	f.Add(uint8(2), make([]byte, 32), []byte{0x01})
	f.Add(uint8(1), []byte{0x01}, []byte{})
	f.Add(uint8(0), make([]byte, 64), []byte{0x02})
	f.Fuzz(func(t *testing.T, topicCount uint8, data, seed []byte) {
		registrar := types.MustNewAddressFromHex("0xA0a1AbcDAe1a2a4A2EF8e9113Ff0e02DD81DC0C6")
		var extra []*types.Hash
		for i := range int(topicCount % 3) {
			extra = append(extra, core.Keccak256(append([]byte{byte(i)}, seed...)))
		}
		claimTopics := append([]*types.Hash{types.MustNewHashFromHex("0x6ada868dd3058cf77a48a74489fd7963688e5464b2b0fa957ace976243270e92")}, extra...)
		resolverTopics := append([]*types.Hash{types.MustNewHashFromHex("0xeae17a84d9eb83d8c8eb317f9e7d64857bc363fa51674d996c023f4340c577cf")}, extra...)
		controllerTopics := append([]*types.Hash{types.MustNewHashFromHex("0x4c97694570a07277810af7e5669ffd5f6a2d6b74b6e9a274b8b870fd5114cf87")}, extra...)

		claims, err := ExtractReverseClaims([]tx.Log{{Address: registrar, Topics: claimTopics, Data: data}})
		if err == nil && len(claims) == 1 {
			require.Len(t, claimTopics, 3)
			require.True(t, claimTopics[2].Equal(claims[0].Node))
		}
		resolvers, err := ExtractDefaultResolversChanged([]tx.Log{{Address: registrar, Topics: resolverTopics, Data: data}})
		if err == nil && len(resolvers) == 1 {
			require.Len(t, resolverTopics, 2)
			require.Equal(t, resolverTopics[1].Bytes()[12:], resolvers[0].Resolver.Bytes())
		}
		controllers, err := ExtractControllersChanged([]tx.Log{{Address: registrar, Topics: controllerTopics, Data: data}})
		if err == nil && len(controllers) == 1 {
			require.Len(t, controllerTopics, 2)
			require.Equal(t, controllers[0].Enabled, data[31] == 1)
		}
	})
}
