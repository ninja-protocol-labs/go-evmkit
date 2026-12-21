package verifiablefactory

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1967"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestReadsSendCallAndDecode(t *testing.T) {
	factory := types.MustNewAddressFromHex("0xda70306c98e97ece36f997a21368e53298572991")
	proxy := types.MustNewAddressFromHex("0x7da65fc052d0a53a8f80ec19f006989371c4d204")
	impl := types.MustNewAddressFromHex("0x115eb53f0c60696633855f90b138178fb40b2b2c")
	deployer := types.MustNewAddressFromHex("0xc2d72cc58d7574c238ea258209076a7d9c719c2b")
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	opts := bind.NewCallOptions().WithFrom(from).WithBlock("0x1b4")

	for _, tc := range []struct {
		name     string
		to       *types.Address
		calldata string
		result   string
		call     func(f *VerifiableFactory) (any, error)
		want     string
	}{
		{"proxyLogic", factory, "0x813845bc", "0x000000000000000000000000c41576b4b809b99cf0ff2e5b41b4f147cd9b6bdd", func(f *VerifiableFactory) (any, error) {
			return f.ProxyLogic(t.Context(), opts, NewContractRequest(factory))
		}, "0xC41576B4B809B99CF0fF2e5B41b4F147cd9b6BDd"},
		{"predictProxyAddress", factory, "0x17d35d7b000000000000000000000000c2d72cc58d7574c238ea258209076a7d9c719c2b0000000000000000000000000000000000000000000000000000000000000309", "0x000000000000000000000000da5688cd7e439698be03dbcde6470f5436d4a324", func(f *VerifiableFactory) (any, error) {
			return f.PredictProxyAddress(t.Context(), opts, NewPredictProxyAddressRequest(factory, deployer, big.NewInt(777)))
		}, "0xDA5688Cd7e439698Be03DbCDe6470F5436D4A324"},
		{"verifyContract", factory, "0x3d200b450000000000000000000000007da65fc052d0a53a8f80ec19f006989371c4d204", "0x000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c", func(f *VerifiableFactory) (any, error) {
			return f.VerifyContract(t.Context(), opts, NewVerifyContractRequest(factory, proxy))
		}, "0x115eb53F0c60696633855F90b138178Fb40b2b2C"},
		{"callDeployProxy", factory, "0x5d84121a000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c000000000000000000000000000000000000000000000000000000000000030900000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000000", "0x000000000000000000000000da5688cd7e439698be03dbcde6470f5436d4a324", func(f *VerifiableFactory) (any, error) {
			return f.CallDeployProxy(t.Context(), opts, NewDeployProxyRequest(factory, impl, big.NewInt(777), nil))
		}, "0xDA5688Cd7e439698Be03DbCDe6470F5436D4A324"},
		{"getVerifiableProxyData", proxy, "0x95c5c973", "0xeadc02e4ae9a3422d2315fe7733c5c30494b781ae501c32bafee9fd5e3481638000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c", func(f *VerifiableFactory) (any, error) {
			data, err := f.GetVerifiableProxyData(t.Context(), opts, NewContractRequest(proxy))
			if err != nil {
				return nil, err
			}
			return fmt.Sprint(data.Salt, " ", data.Implementation), nil
		}, "0xeadc02e4ae9a3422d2315fe7733c5c30494b781ae501c32bafee9fd5e3481638 0x115eb53F0c60696633855F90b138178Fb40b2b2C"},
		{"verifiableProxyFactory", proxy, "0x85369dd7", "0x000000000000000000000000da70306c98e97ece36f997a21368e53298572991", func(f *VerifiableFactory) (any, error) {
			return f.VerifiableProxyFactory(t.Context(), opts, NewContractRequest(proxy))
		}, "0xDa70306C98E97eCe36F997a21368e53298572991"},
		{"canUpgradeFrom", impl, "0xf41a143d000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c", "0x0000000000000000000000000000000000000000000000000000000000000001", func(f *VerifiableFactory) (any, error) {
			return f.CanUpgradeFrom(t.Context(), opts, NewCanUpgradeFromRequest(impl, impl))
		}, "true"},
		{"callUpgradeToAndCall", proxy, "0x4f1ef286000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000021234000000000000000000000000000000000000000000000000000000000000", "0x", func(f *VerifiableFactory) (any, error) {
			return nil, f.CallUpgradeToAndCall(t.Context(), opts, NewUpgradeToAndCallRequest(proxy, impl, []byte{0x12, 0x34}))
		}, "<nil>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params, ok := e.Params.([]any)
				require.True(t, ok)
				require.Len(t, params, 2)
				call, ok := params[0].(*rpc.CallArgs)
				require.True(t, ok)
				require.Equal(t, tc.to.String(), call.To)
				require.Equal(t, from.String(), call.From)
				require.Equal(t, tc.calldata, call.Data)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = tc.result
				return nil
			}).Once()

			got, err := tc.call(New(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestCallsMapRevertToTypedErrors(t *testing.T) {
	factory := types.MustNewAddressFromHex("0xda70306c98e97ece36f997a21368e53298572991")
	proxy := types.MustNewAddressFromHex("0x7da65fc052d0a53a8f80ec19f006989371c4d204")
	impl := types.MustNewAddressFromHex("0x115eb53f0c60696633855f90b138178fb40b2b2c")

	for _, tc := range []struct {
		name   string
		data   string
		call   func(f *VerifiableFactory) error
		want   error
		prefix string
	}{
		{"verifyContract foreign", `"0x4c87e2b6000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c"`, func(f *VerifiableFactory) error {
			_, err := f.VerifyContract(t.Context(), nil, NewVerifyContractRequest(factory, impl))
			return err
		}, ErrVerificationFailed, "verifiablefactory: verifyContract: "},
		{"callDeployProxy zero implementation", `"0x0760838f"`, func(f *VerifiableFactory) error {
			_, err := f.CallDeployProxy(t.Context(), nil, NewDeployProxyRequest(factory, impl, big.NewInt(1), nil))
			return err
		}, ErrImplementationCannotBeZeroAddress, "verifiablefactory: callDeployProxy: "},
		{"callDeployProxy codeless implementation", `"0x4c9c8ce3000000000000000000000000000000000000000000000000000000000000dead"`, func(f *VerifiableFactory) error {
			_, err := f.CallDeployProxy(t.Context(), nil, NewDeployProxyRequest(factory, impl, big.NewInt(1), nil))
			return err
		}, erc1967.ErrInvalidImplementation, "verifiablefactory: callDeployProxy: "},
		{"callDeployProxy taken salt", `"0x"`, func(f *VerifiableFactory) error {
			_, err := f.CallDeployProxy(t.Context(), nil, NewDeployProxyRequest(factory, impl, big.NewInt(1), nil))
			return err
		}, ErrUnknown, "verifiablefactory: callDeployProxy: "},
		{"callUpgradeToAndCall rejected target", `"0xca331687000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c0000000000000000000000007da65fc052d0a53a8f80ec19f006989371c4d204"`, func(f *VerifiableFactory) error {
			return f.CallUpgradeToAndCall(t.Context(), nil, NewUpgradeToAndCallRequest(proxy, proxy, nil))
		}, ErrInvalidUpgradeTarget, "verifiablefactory: callUpgradeToAndCall: "},
		{"getVerifiableProxyData not a proxy", `"0x"`, func(f *VerifiableFactory) error {
			_, err := f.GetVerifiableProxyData(t.Context(), nil, NewContractRequest(impl))
			return err
		}, ErrUnknown, "verifiablefactory: getVerifiableProxyData: "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(tc.data)})).Once()

			err := tc.call(New(c))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, tc.prefix)
		})
	}
}

func TestReadsRejectMalformedResult(t *testing.T) {
	factory := types.MustNewAddressFromHex("0xda70306c98e97ece36f997a21368e53298572991")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0xff00"
		return nil
	}).Times(3)

	f := NewVerifiableFactoryReader(c)
	_, err := f.ProxyLogic(t.Context(), nil, NewContractRequest(factory))
	require.ErrorContains(t, err, "verifiablefactory: decodeAddress: ")
	_, err = f.GetVerifiableProxyData(t.Context(), nil, NewContractRequest(factory))
	require.ErrorContains(t, err, "verifiablefactory: decodeGetVerifiableProxyData: ")
	_, err = f.CanUpgradeFrom(t.Context(), nil, NewCanUpgradeFromRequest(factory, factory))
	require.ErrorContains(t, err, "verifiablefactory: decodeCanUpgradeFrom: ")
}

func TestMethodsRejectInvalidRequestsWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	factory := types.MustNewAddressFromHex("0xda70306c98e97ece36f997a21368e53298572991")
	f := New(mocks.NewClient(t))
	topts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))

	for _, tc := range []struct {
		name string
		call func() error
		want string
	}{
		{"proxyLogic", func() error {
			_, err := f.ProxyLogic(t.Context(), nil, nil)
			return err
		}, "verifiablefactory: proxyLogic: invalid request: request is nil"},
		{"predictProxyAddress", func() error {
			_, err := f.PredictProxyAddress(t.Context(), nil, NewPredictProxyAddressRequest(factory, factory, nil))
			return err
		}, "verifiablefactory: predictProxyAddress: invalid request: salt is nil"},
		{"verifyContract", func() error {
			_, err := f.VerifyContract(t.Context(), nil, NewVerifyContractRequest(factory, nil))
			return err
		}, "verifiablefactory: verifyContract: invalid request: proxy is nil"},
		{"callDeployProxy", func() error {
			_, err := f.CallDeployProxy(t.Context(), nil, NewDeployProxyRequest(factory, nil, big.NewInt(1), nil))
			return err
		}, "verifiablefactory: callDeployProxy: invalid request: implementation is nil"},
		{"getVerifiableProxyData", func() error {
			_, err := f.GetVerifiableProxyData(t.Context(), nil, NewContractRequest(nil))
			return err
		}, "verifiablefactory: getVerifiableProxyData: invalid request: contract is nil"},
		{"verifiableProxyFactory", func() error {
			_, err := f.VerifiableProxyFactory(t.Context(), nil, nil)
			return err
		}, "verifiablefactory: verifiableProxyFactory: invalid request: request is nil"},
		{"canUpgradeFrom", func() error {
			_, err := f.CanUpgradeFrom(t.Context(), nil, NewCanUpgradeFromRequest(factory, nil))
			return err
		}, "verifiablefactory: canUpgradeFrom: invalid request: previous implementation is nil"},
		{"callUpgradeToAndCall", func() error {
			return f.CallUpgradeToAndCall(t.Context(), nil, NewUpgradeToAndCallRequest(factory, nil, nil))
		}, "verifiablefactory: callUpgradeToAndCall: invalid request: new implementation is nil"},
		{"deployProxy", func() error {
			signed, err := f.DeployProxy(t.Context(), topts, nil)
			require.Nil(t, signed)
			return err
		}, "verifiablefactory: deployProxy: invalid request: request is nil"},
		{"upgradeToAndCall", func() error {
			signed, err := f.UpgradeToAndCall(t.Context(), topts, nil)
			require.Nil(t, signed)
			return err
		}, "verifiablefactory: upgradeToAndCall: invalid request: request is nil"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestMethodsRejectOutOfRangeSaltWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	factory := types.MustNewAddressFromHex("0xda70306c98e97ece36f997a21368e53298572991")
	f := New(mocks.NewClient(t))

	_, err = f.PredictProxyAddress(t.Context(), nil, NewPredictProxyAddressRequest(factory, factory, big.NewInt(-1)))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "verifiablefactory: predictProxyAddress: invalid request: salt is out of uint256 range")
	_, err = f.CallDeployProxy(t.Context(), nil, NewDeployProxyRequest(factory, factory, new(big.Int).Lsh(big.NewInt(1), 256), nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "verifiablefactory: callDeployProxy: invalid request: salt is out of uint256 range")
	signed, err := f.DeployProxy(t.Context(), bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewDeployProxyRequest(factory, factory, big.NewInt(-1), nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "verifiablefactory: deployProxy: invalid request: salt is out of uint256 range")
	require.Nil(t, signed)
}

func TestDeployProxySignsAndSendsToTheFactory(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	factory := types.MustNewAddressFromHex("0xda70306c98e97ece36f997a21368e53298572991")
	impl := types.MustNewAddressFromHex("0x115eb53f0c60696633855f90b138178fb40b2b2c")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(3).
		WithGasLimit(300_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	var raw []byte
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		*e.Result.(*string) = core.Keccak256(raw).String()
		return nil
	}).Once()

	signed, err := NewVerifiableFactoryWriter(c).DeployProxy(t.Context(), bind.NewTransactOptions(key, tmpl), NewDeployProxyRequest(factory, impl, big.NewInt(777), []byte{0xde, 0xad, 0xbe, 0xef}))
	require.NoError(t, err)
	hash, err := signed.Hash()
	require.NoError(t, err)
	require.True(t, hash.Equal(core.Keccak256(raw)))
	require.Equal(t, uint64(3), signed.AddressNonce())

	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	dyn, ok := decoded.(*core.DynamicFeeTx)
	require.True(t, ok)
	require.True(t, dyn.To.Equal(factory))
	require.Zero(t, dyn.Value.Sign())
	require.Equal(t, "0x5d84121a000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c000000000000000000000000000000000000000000000000000000000000030900000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000004deadbeef00000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(dyn.Data))
	from, err := decoded.Sender()
	require.NoError(t, err)
	require.True(t, from.Equal(sender))
}

func TestUpgradeToAndCallSignsAndSendsToTheProxy(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	proxy := types.MustNewAddressFromHex("0x7da65fc052d0a53a8f80ec19f006989371c4d204")
	impl := types.MustNewAddressFromHex("0x115eb53f0c60696633855f90b138178fb40b2b2c")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(4).
		WithGasLimit(200_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	var raw []byte
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		*e.Result.(*string) = core.Keccak256(raw).String()
		return nil
	}).Once()

	signed, err := NewVerifiableFactoryWriter(c).UpgradeToAndCall(t.Context(), bind.NewTransactOptions(key, tmpl), NewUpgradeToAndCallRequest(proxy, impl, []byte{0x12, 0x34}))
	require.NoError(t, err)
	hash, err := signed.Hash()
	require.NoError(t, err)
	require.True(t, hash.Equal(core.Keccak256(raw)))

	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	dyn, ok := decoded.(*core.DynamicFeeTx)
	require.True(t, ok)
	require.True(t, dyn.To.Equal(proxy))
	require.Equal(t, "0x4f1ef286000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000021234000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(dyn.Data))
}

func TestTransactionsMapEstimateRevertToTypedErrors(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	factory := types.MustNewAddressFromHex("0xda70306c98e97ece36f997a21368e53298572991")
	proxy := types.MustNewAddressFromHex("0x7da65fc052d0a53a8f80ec19f006989371c4d204")
	impl := types.MustNewAddressFromHex("0x115eb53f0c60696633855f90b138178fb40b2b2c")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(5).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, 1, elems.Len())
		require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
		return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x0760838f"`)})
	}).Once()
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, 1, elems.Len())
		require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
		return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x40dde935"`)})
	}).Once()

	signed, err := NewVerifiableFactoryWriter(c).DeployProxy(t.Context(), bind.NewTransactOptions(key, tmpl), NewDeployProxyRequest(factory, impl, big.NewInt(1), nil))
	require.ErrorIs(t, err, ErrImplementationCannotBeZeroAddress)
	require.ErrorContains(t, err, "verifiablefactory: deployProxy: ")
	require.Nil(t, signed)

	signed, err = NewVerifiableFactoryWriter(c).UpgradeToAndCall(t.Context(), bind.NewTransactOptions(key, tmpl), NewUpgradeToAndCallRequest(proxy, impl, nil))
	require.ErrorIs(t, err, ErrImplementationNotSet)
	require.ErrorContains(t, err, "verifiablefactory: upgradeToAndCall: ")
	require.Nil(t, signed)
}
