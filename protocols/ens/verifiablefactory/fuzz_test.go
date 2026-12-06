package verifiablefactory

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
)

// go test -run '^$' -fuzz '^FuzzEncodeDeployProxyRoundTrips$' -fuzztime=10s ./protocols/ens/verifiablefactory
func FuzzEncodeDeployProxyRoundTrips(f *testing.F) {
	f.Add([]byte{0x11}, []byte{0x03, 0x09}, []byte{})
	f.Add([]byte{}, []byte{}, []byte{0xde, 0xad, 0xbe, 0xef})
	f.Add(make([]byte, 40), make([]byte, 32), make([]byte, 100))
	f.Fuzz(func(t *testing.T, seed, saltBytes, data []byte) {
		if len(saltBytes) > 32 {
			saltBytes = saltBytes[:32]
		}
		impl := types.NewAddressFromBytes(core.Keccak256(seed).Bytes()[12:])
		salt := new(big.Int).SetBytes(saltBytes)

		calldata, err := EncodeDeployProxy(impl, salt, data)
		require.NoError(t, err)
		vals, err := deployProxyFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.True(t, impl.Equal(vals[0].(*types.Address)))
		require.Zero(t, salt.Cmp(vals[1].(*big.Int)))
		require.Equal(t, append([]byte{}, data...), vals[2].([]byte))

		upgrade, err := EncodeUpgradeToAndCall(impl, data)
		require.NoError(t, err)
		vals, err = upgradeToAndCallFn.DecodeCall(upgrade)
		require.NoError(t, err)
		require.True(t, impl.Equal(vals[0].(*types.Address)))
		require.Equal(t, append([]byte{}, data...), vals[1].([]byte))
	})
}

// go test -run '^$' -fuzz '^FuzzComputeProxyAddressIsCreate2$' -fuzztime=10s ./protocols/ens/verifiablefactory
func FuzzComputeProxyAddressIsCreate2(f *testing.F) {
	f.Add([]byte{0x01}, []byte{0x02}, []byte{0x03}, []byte{0x03, 0x09})
	f.Add([]byte{}, []byte{}, []byte{}, []byte{})
	f.Add(make([]byte, 20), make([]byte, 20), make([]byte, 20), make([]byte, 32))
	f.Fuzz(func(t *testing.T, factorySeed, logicSeed, deployerSeed, saltBytes []byte) {
		if len(saltBytes) > 32 {
			saltBytes = saltBytes[:32]
		}
		factory := types.NewAddressFromBytes(core.Keccak256(factorySeed).Bytes()[12:])
		logic := types.NewAddressFromBytes(core.Keccak256(logicSeed).Bytes()[12:])
		deployer := types.NewAddressFromBytes(core.Keccak256(deployerSeed).Bytes()[12:])
		salt := new(big.Int).SetBytes(saltBytes)

		got, err := ComputeProxyAddress(factory, logic, deployer, salt)
		require.NoError(t, err)

		packed, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256), deployer, salt)
		require.NoError(t, err)
		outer := core.Keccak256(packed).Bytes()
		initCode := append([]byte{0x3d, 0x60, 0x4d, 0x80, 0x60, 0x0a, 0x3d, 0x39, 0x81, 0xf3, 0x36, 0x3d, 0x3d, 0x37, 0x3d, 0x3d, 0x3d, 0x36, 0x3d, 0x73}, logic.Bytes()...)
		initCode = append(initCode, 0x5a, 0xf4, 0x3d, 0x82, 0x80, 0x3e, 0x90, 0x3d, 0x91, 0x60, 0x2b, 0x57, 0xfd, 0x5b, 0xf3)
		initCode = append(initCode, outer...)
		require.Len(t, initCode, 87)
		preimage := append(append(append([]byte{0xff}, factory.Bytes()...), outer...), core.Keccak256(initCode).Bytes()...)
		require.True(t, got.Equal(types.NewAddressFromBytes(core.Keccak256(preimage).Bytes()[12:])))

		outerSalt, err := OuterSalt(deployer, salt)
		require.NoError(t, err)
		require.Equal(t, outer, outerSalt.Bytes())
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./protocols/ens/verifiablefactory
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	f.Add([]byte{0x4c, 0x87, 0xe2, 0xb6})
	f.Add([]byte{0xca, 0x33, 0x16, 0x87, 0x00})
	f.Add([]byte{0x07, 0x60, 0x83, 0x8f})
	f.Add([]byte{0x4c, 0x9c, 0x8c, 0xe3})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		err := DecodeError(data)
		require.Error(t, err)
		matched := 0
		for _, sentinel := range []error{ErrUnknown, ErrVerificationFailed, ErrInitializationFailed, ErrImplementationCannotBeZeroAddress, ErrAlreadyInitialized, ErrImplementationNotSet, ErrInvalidUpgradeTarget, ErrUpgradeNotAllowedInContext, ErrUnexpectedUpgrade} {
			if errors.Is(err, sentinel) {
				matched++
			}
		}
		require.Equal(t, 1, matched)
	})
}

// go test -run '^$' -fuzz '^FuzzExtractProxyDeployedNeverPanics$' -fuzztime=10s ./protocols/ens/verifiablefactory
func FuzzExtractProxyDeployedNeverPanics(f *testing.F) {
	f.Add([]byte{0x01}, []byte{0x02}, []byte{0x6c, 0x89})
	f.Add([]byte{}, []byte{}, make([]byte, 64))
	f.Add(make([]byte, 32), make([]byte, 32), make([]byte, 63))
	f.Fuzz(func(t *testing.T, senderWord, proxyWord, data []byte) {
		topic0, ok := proxyDeployedEvent.Topic0()
		require.True(t, ok)
		topics := []*types.Hash{types.NewHashFromBytes(topic0[:]), core.Keccak256(senderWord), core.Keccak256(proxyWord)}
		logs := []tx.Log{{Address: types.MustNewAddressFromHex("0xda70306c98e97ece36f997a21368e53298572991"), Topics: topics, Data: data}}

		events, err := ExtractProxyDeployed(logs)
		if err == nil && len(events) == 1 {
			require.Equal(t, topics[1].Bytes()[12:], events[0].Sender.Bytes())
			require.Equal(t, topics[2].Bytes()[12:], events[0].Proxy.Bytes())
			require.Zero(t, new(big.Int).SetBytes(data[:32]).Cmp(events[0].Salt))
		}
	})
}
