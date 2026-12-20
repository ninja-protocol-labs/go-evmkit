package verifiablefactory

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1967"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectors(t *testing.T) {
	for want, calldata := range map[string][]byte{
		"0x813845bc": EncodeProxyLogic(),
		"0x95c5c973": EncodeGetVerifiableProxyData(),
		"0x85369dd7": EncodeVerifiableProxyFactory(),
	} {
		require.Equal(t, want, encoding.Hex.EncodePrefixed(calldata))
	}

	for want, fn := range map[string]*abi.Function{
		"0x5d84121a": deployProxyFn,
		"0x17d35d7b": predictProxyAddressFn,
		"0x3d200b45": verifyContractFn,
		"0xd1f57894": initializeFn,
		"0x4f1ef286": upgradeToAndCallFn,
		"0xf41a143d": canUpgradeFromFn,
	} {
		require.Equal(t, want, encoding.Hex.EncodePrefixed(fn.SelectorBytes()))
	}

	for want, e := range map[string]*abi.Error{
		"0x4c87e2b6": errVerificationFailed,
		"0x19b991a8": errInitializationFailed,
		"0x0760838f": errImplementationCannotBeZeroAddress,
		"0x0dc149f0": errAlreadyInitialized,
		"0x40dde935": errImplementationNotSet,
		"0xca331687": errInvalidUpgradeTarget,
		"0x784cf700": errUpgradeNotAllowedInContext,
		"0x2be61883": errUnexpectedUpgrade,
	} {
		sel := e.Selector()
		require.Equal(t, want, encoding.Hex.EncodePrefixed(sel[:]))
	}

	topic0, ok := proxyDeployedEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0x0a2c575ff341b41da136c9ccae74ec230a927a024d18f0dccf46d123f28f5f54", encoding.Hex.EncodePrefixed(topic0[:]))
}

func TestEncodeCalls(t *testing.T) {
	impl := types.MustNewAddressFromHex("0x115eb53f0c60696633855f90b138178fb40b2b2c")
	deployer := types.MustNewAddressFromHex("0xc2d72cc58d7574c238ea258209076a7d9c719c2b")
	proxy := types.MustNewAddressFromHex("0x7da65fc052d0a53a8f80ec19f006989371c4d204")

	deploy, err := EncodeDeployProxy(impl, big.NewInt(777), nil)
	require.NoError(t, err)
	require.Equal(t, "0x5d84121a000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c000000000000000000000000000000000000000000000000000000000000030900000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(deploy))
	deployData, err := EncodeDeployProxy(impl, big.NewInt(777), []byte{0xde, 0xad, 0xbe, 0xef})
	require.NoError(t, err)
	require.Equal(t, "0x5d84121a000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c000000000000000000000000000000000000000000000000000000000000030900000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000004deadbeef00000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(deployData))
	predict, err := EncodePredictProxyAddress(deployer, big.NewInt(777))
	require.NoError(t, err)
	require.Equal(t, "0x17d35d7b000000000000000000000000c2d72cc58d7574c238ea258209076a7d9c719c2b0000000000000000000000000000000000000000000000000000000000000309", encoding.Hex.EncodePrefixed(predict))
	verify, err := EncodeVerifyContract(proxy)
	require.NoError(t, err)
	require.Equal(t, "0x3d200b450000000000000000000000007da65fc052d0a53a8f80ec19f006989371c4d204", encoding.Hex.EncodePrefixed(verify))
	initialize, err := EncodeInitialize(impl, nil)
	require.NoError(t, err)
	require.Equal(t, "0xd1f57894000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c00000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(initialize))
	upgrade, err := EncodeUpgradeToAndCall(impl, []byte{0x12, 0x34})
	require.NoError(t, err)
	require.Equal(t, "0x4f1ef286000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000021234000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(upgrade))
	upgradeNil, err := EncodeUpgradeToAndCall(impl, nil)
	require.NoError(t, err)
	require.Equal(t, encoding.Hex.EncodePrefixed(initialize)[10:], encoding.Hex.EncodePrefixed(upgradeNil)[10:])
	can, err := EncodeCanUpgradeFrom(impl)
	require.NoError(t, err)
	require.Equal(t, "0xf41a143d000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c", encoding.Hex.EncodePrefixed(can))

	_, err = EncodeDeployProxy(impl, big.NewInt(-1), nil)
	require.ErrorContains(t, err, "verifiablefactory: encodeDeployProxy: ")
	_, err = EncodeDeployProxy(impl, new(big.Int).Lsh(big.NewInt(1), 256), nil)
	require.ErrorContains(t, err, "verifiablefactory: encodeDeployProxy: ")
	_, err = EncodePredictProxyAddress(deployer, big.NewInt(-1))
	require.ErrorContains(t, err, "verifiablefactory: encodePredictProxyAddress: ")
}

func TestOuterSaltAndComputeProxyAddress(t *testing.T) {
	factory := types.MustNewAddressFromHex("0xda70306c98e97ece36f997a21368e53298572991")
	logic := types.MustNewAddressFromHex("0xc41576b4b809b99cf0ff2e5b41b4f147cd9b6bdd")
	deployer := types.MustNewAddressFromHex("0xc2d72cc58d7574c238ea258209076a7d9c719c2b")
	salt, ok := new(big.Int).SetString("6c89a48996a88483e6c71c89eb38556822d41302b9f3cfcc1bf72e7174c0203e", 16)
	require.True(t, ok)

	outer, err := OuterSalt(deployer, salt)
	require.NoError(t, err)
	require.Equal(t, "0xeadc02e4ae9a3422d2315fe7733c5c30494b781ae501c32bafee9fd5e3481638", outer.String())
	outer777, err := OuterSalt(deployer, big.NewInt(777))
	require.NoError(t, err)
	require.Equal(t, "0x480ceb2ff8079f7aacf32f5dd5a480f29fb701c22ca0993ba39eb0040c4d4596", outer777.String())

	proxy, err := ComputeProxyAddress(factory, logic, deployer, salt)
	require.NoError(t, err)
	require.Equal(t, "0x7DA65fc052D0a53a8F80eC19f006989371c4D204", proxy.String())
	proxy777, err := ComputeProxyAddress(factory, logic, deployer, big.NewInt(777))
	require.NoError(t, err)
	require.Equal(t, "0xDA5688Cd7e439698Be03DbCDe6470F5436D4A324", proxy777.String())

	_, err = OuterSalt(deployer, big.NewInt(-1))
	require.ErrorContains(t, err, "verifiablefactory: outerSalt: ")
	_, err = ComputeProxyAddress(factory, logic, deployer, big.NewInt(-1))
	require.ErrorContains(t, err, "verifiablefactory: computeProxyAddress: verifiablefactory: outerSalt: ")
	for _, args := range [][3]*types.Address{{nil, logic, deployer}, {factory, nil, deployer}, {factory, logic, nil}} {
		_, err = ComputeProxyAddress(args[0], args[1], args[2], salt)
		require.EqualError(t, err, "verifiablefactory: computeProxyAddress: factory, proxy logic, deployer and salt are required")
	}
	_, err = ComputeProxyAddress(factory, logic, deployer, nil)
	require.EqualError(t, err, "verifiablefactory: computeProxyAddress: factory, proxy logic, deployer and salt are required")
}

func TestDecodeReturns(t *testing.T) {
	addrWord, err := encoding.Hex.Decode("0x000000000000000000000000c41576b4b809b99cf0ff2e5b41b4f147cd9b6bdd")
	require.NoError(t, err)
	addr, err := DecodeAddress(addrWord)
	require.NoError(t, err)
	require.Equal(t, "0xC41576B4B809B99CF0fF2e5B41b4F147cd9b6BDd", addr.String())
	_, err = DecodeAddress([]byte{0x01})
	require.ErrorContains(t, err, "verifiablefactory: decodeAddress: ")

	proxyData, err := encoding.Hex.Decode("0xeadc02e4ae9a3422d2315fe7733c5c30494b781ae501c32bafee9fd5e3481638000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c")
	require.NoError(t, err)
	data, err := DecodeGetVerifiableProxyData(proxyData)
	require.NoError(t, err)
	require.Equal(t, "0xeadc02e4ae9a3422d2315fe7733c5c30494b781ae501c32bafee9fd5e3481638", data.Salt.String())
	require.Equal(t, "0x115eb53F0c60696633855F90b138178Fb40b2b2C", data.Implementation.String())
	_, err = DecodeGetVerifiableProxyData(make([]byte, 32))
	require.ErrorContains(t, err, "verifiablefactory: decodeGetVerifiableProxyData: ")

	trueWord, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	yes, err := DecodeCanUpgradeFrom(trueWord)
	require.NoError(t, err)
	require.True(t, yes)
	no, err := DecodeCanUpgradeFrom(make([]byte, 32))
	require.NoError(t, err)
	require.False(t, no)
	_, err = DecodeCanUpgradeFrom(nil)
	require.ErrorContains(t, err, "verifiablefactory: decodeCanUpgradeFrom: ")
}

func TestExtractProxyDeployed(t *testing.T) {
	factory := types.MustNewAddressFromHex("0xda70306c98e97ece36f997a21368e53298572991")
	proxy := types.MustNewAddressFromHex("0x7da65fc052d0a53a8f80ec19f006989371c4d204")
	deployedData, err := encoding.Hex.Decode("0x6c89a48996a88483e6c71c89eb38556822d41302b9f3cfcc1bf72e7174c0203e000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c")
	require.NoError(t, err)
	logs := []core.Log{
		{
			Address: proxy,
			Topics: []types.Hash{
				*types.MustNewHashFromHex("0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b"),
				*types.MustNewHashFromHex("0x000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c"),
			},
		},
		{Address: proxy},
		{Address: proxy, Topics: []types.Hash{{}}},
		{
			Address: factory,
			Topics: []types.Hash{
				*types.MustNewHashFromHex("0x0a2c575ff341b41da136c9ccae74ec230a927a024d18f0dccf46d123f28f5f54"),
				*types.MustNewHashFromHex("0x000000000000000000000000c2d72cc58d7574c238ea258209076a7d9c719c2b"),
			},
			Data: deployedData,
		},
		{
			Address: factory,
			Topics: []types.Hash{
				*types.MustNewHashFromHex("0x0a2c575ff341b41da136c9ccae74ec230a927a024d18f0dccf46d123f28f5f54"),
				*types.MustNewHashFromHex("0x000000000000000000000000c2d72cc58d7574c238ea258209076a7d9c719c2b"),
				*types.MustNewHashFromHex("0x0000000000000000000000007da65fc052d0a53a8f80ec19f006989371c4d204"),
			},
			Data: deployedData,
		},
	}

	events, err := ExtractProxyDeployed(logs)
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.True(t, events[0].Contract.Equal(factory))
	require.Equal(t, "0xC2D72Cc58d7574C238ea258209076a7d9C719c2b", events[0].Sender.String())
	require.True(t, events[0].Proxy.Equal(proxy))
	require.Equal(t, "6c89a48996a88483e6c71c89eb38556822d41302b9f3cfcc1bf72e7174c0203e", events[0].Salt.Text(16))
	require.Equal(t, "0x115eb53F0c60696633855F90b138178Fb40b2b2C", events[0].Implementation.String())

	logs[4].Data = logs[4].Data[:40]
	_, err = ExtractProxyDeployed(logs)
	require.ErrorContains(t, err, "verifiablefactory: extractProxyDeployed: logs[4]: ")

	events, err = ExtractProxyDeployed(nil)
	require.NoError(t, err)
	require.Empty(t, events)
}

func TestDecodeError(t *testing.T) {
	for _, tc := range []struct {
		name string
		data string
		want error
	}{
		{"verification failed", "0x4c87e2b6000000000000000000000000c2d72cc58d7574c238ea258209076a7d9c719c2b", ErrVerificationFailed},
		{"verification failed truncated", "0x4c87e2b6", ErrVerificationFailed},
		{"initialization failed", "0x19b991a8", ErrInitializationFailed},
		{"zero implementation", "0x0760838f", ErrImplementationCannotBeZeroAddress},
		{"already initialized", "0x0dc149f0", ErrAlreadyInitialized},
		{"implementation not set", "0x40dde935", ErrImplementationNotSet},
		{"invalid upgrade target", "0xca331687000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c0000000000000000000000007da65fc052d0a53a8f80ec19f006989371c4d204", ErrInvalidUpgradeTarget},
		{"invalid upgrade target truncated", "0xca331687000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c", ErrInvalidUpgradeTarget},
		{"upgrade not allowed in context", "0x784cf700", ErrUpgradeNotAllowedInContext},
		{"unexpected upgrade", "0x2be61883", ErrUnexpectedUpgrade},
		{"empty", "0x", ErrUnknown},
		{"short", "0x4c87e2", ErrUnknown},
		{"foreign", "0x4c9c8ce3000000000000000000000000000000000000000000000000000000000000dead", ErrUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := encoding.Hex.Decode(tc.data)
			require.NoError(t, err)
			require.ErrorIs(t, DecodeError(raw), tc.want)
		})
	}

	short, err := encoding.Hex.Decode("0x4c87e2")
	require.NoError(t, err)
	require.EqualError(t, DecodeError(short), "unknown revert: 0x4c87e2")
}

func TestDecodeErrorTypedFields(t *testing.T) {
	failedData, err := encoding.Hex.Decode("0x4c87e2b6000000000000000000000000c2d72cc58d7574c238ea258209076a7d9c719c2b")
	require.NoError(t, err)
	failed := DecodeError(failedData)
	verification, ok := errors.AsType[*VerificationFailedError](failed)
	require.True(t, ok)
	require.Equal(t, "0xC2D72Cc58d7574C238ea258209076a7d9C719c2b", verification.Proxy.String())
	require.EqualError(t, failed, "proxy verification failed: 0xC2D72Cc58d7574C238ea258209076a7d9C719c2b")

	targetData, err := encoding.Hex.Decode("0xca331687000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c0000000000000000000000007da65fc052d0a53a8f80ec19f006989371c4d204")
	require.NoError(t, err)
	target := DecodeError(targetData)
	invalid, ok := errors.AsType[*InvalidUpgradeTargetError](target)
	require.True(t, ok)
	require.Equal(t, "0x115eb53F0c60696633855F90b138178Fb40b2b2C", invalid.Current.String())
	require.Equal(t, "0x7DA65fc052D0a53a8F80eC19f006989371c4D204", invalid.New.String())
	require.EqualError(t, target, "invalid upgrade target: 0x7DA65fc052D0a53a8F80eC19f006989371c4D204 cannot upgrade from 0x115eb53F0c60696633855F90b138178Fb40b2b2C")

	truncated, err := encoding.Hex.Decode("0x4c87e2b6")
	require.NoError(t, err)
	_, ok = errors.AsType[*VerificationFailedError](DecodeError(truncated))
	require.False(t, ok)
}

func TestMapRevertError(t *testing.T) {
	require.NoError(t, MapRevertError(nil))
	var success *rpc.ResponseError
	require.NoError(t, MapRevertError(success))

	plain := errors.New("dial tcp: connection refused")
	require.Equal(t, plain, MapRevertError(plain))

	for _, data := range []string{``, `"0x"`, `"0xzz"`, `"0x0760"`, `{"x":1}`, `"0x4b27a133"`} {
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(data)}
		mapped := MapRevertError(rpcErr)
		require.ErrorIs(t, mapped, ErrUnknown, data)
		require.NotErrorIs(t, mapped, erc1967.ErrUnknown, data)
		require.ErrorIs(t, mapped, rpcErr, data)
	}

	var rpcErr *rpc.ResponseError
	zero := MapRevertError(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x0760838f"`)}))
	require.ErrorIs(t, zero, ErrImplementationCannotBeZeroAddress)
	require.ErrorAs(t, zero, &rpcErr)
	require.ErrorContains(t, zero, "implementation is the zero address: rpc: eth_call: ")

	eoa := MapRevertError(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x4c9c8ce3000000000000000000000000000000000000000000000000000000000000dead"`)}))
	require.ErrorIs(t, eoa, erc1967.ErrInvalidImplementation)
	require.NotErrorIs(t, eoa, ErrUnknown)
	require.ErrorAs(t, eoa, &rpcErr)
}
