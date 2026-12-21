package verifiablefactory

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestConstructors(t *testing.T) {
	factory := types.MustNewAddressFromHex("0xda70306c98e97ece36f997a21368e53298572991")
	impl := types.MustNewAddressFromHex("0x115eb53f0c60696633855f90b138178fb40b2b2c")
	proxy := types.MustNewAddressFromHex("0x7da65fc052d0a53a8f80ec19f006989371c4d204")
	salt := big.NewInt(777)
	hash := types.MustNewHashFromHex("0xeadc02e4ae9a3422d2315fe7733c5c30494b781ae501c32bafee9fd5e3481638")

	require.Equal(t, &ContractRequest{Contract: factory}, NewContractRequest(factory))
	require.Equal(t, &PredictProxyAddressRequest{Contract: factory, Deployer: impl, Salt: salt}, NewPredictProxyAddressRequest(factory, impl, salt))
	require.Equal(t, &VerifyContractRequest{Contract: factory, Proxy: proxy}, NewVerifyContractRequest(factory, proxy))
	require.Equal(t, &DeployProxyRequest{Contract: factory, Implementation: impl, Salt: salt, Data: []byte{1}}, NewDeployProxyRequest(factory, impl, salt, []byte{1}))
	require.Equal(t, &CanUpgradeFromRequest{Contract: impl, PreviousImplementation: proxy}, NewCanUpgradeFromRequest(impl, proxy))
	require.Equal(t, &UpgradeToAndCallRequest{Contract: proxy, NewImplementation: impl, Data: []byte{2}}, NewUpgradeToAndCallRequest(proxy, impl, []byte{2}))
	require.Equal(t, &VerifiableProxyData{Salt: hash, Implementation: impl}, NewVerifiableProxyData(hash, impl))
	require.Equal(t, &ProxyDeployedEvent{Contract: factory, Sender: impl, Proxy: proxy, Salt: salt, Implementation: impl}, NewProxyDeployedEvent(factory, impl, proxy, salt, impl))
	require.Equal(t, &VerificationFailedError{Proxy: proxy}, NewVerificationFailedError(proxy))
	require.Equal(t, &InvalidUpgradeTargetError{Current: impl, New: proxy}, NewInvalidUpgradeTargetError(impl, proxy))
	require.ErrorIs(t, NewVerificationFailedError(proxy), ErrVerificationFailed)
	require.ErrorIs(t, NewInvalidUpgradeTargetError(impl, proxy), ErrInvalidUpgradeTarget)
}

func TestValidate(t *testing.T) {
	factory := types.MustNewAddressFromHex("0xda70306c98e97ece36f997a21368e53298572991")
	addr := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	salt := big.NewInt(1)

	tests := []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"ContractRequest nil", (*ContractRequest)(nil), "invalid request: request is nil"},
		{"ContractRequest contract", NewContractRequest(nil), "invalid request: contract is nil"},
		{"PredictProxyAddressRequest nil", (*PredictProxyAddressRequest)(nil), "invalid request: request is nil"},
		{"PredictProxyAddressRequest contract", NewPredictProxyAddressRequest(nil, addr, salt), "invalid request: contract is nil"},
		{"PredictProxyAddressRequest deployer", NewPredictProxyAddressRequest(factory, nil, salt), "invalid request: deployer is nil"},
		{"PredictProxyAddressRequest salt", NewPredictProxyAddressRequest(factory, addr, nil), "invalid request: salt is nil"},
		{"VerifyContractRequest nil", (*VerifyContractRequest)(nil), "invalid request: request is nil"},
		{"VerifyContractRequest contract", NewVerifyContractRequest(nil, addr), "invalid request: contract is nil"},
		{"VerifyContractRequest proxy", NewVerifyContractRequest(factory, nil), "invalid request: proxy is nil"},
		{"DeployProxyRequest nil", (*DeployProxyRequest)(nil), "invalid request: request is nil"},
		{"DeployProxyRequest contract", NewDeployProxyRequest(nil, addr, salt, nil), "invalid request: contract is nil"},
		{"DeployProxyRequest implementation", NewDeployProxyRequest(factory, nil, salt, nil), "invalid request: implementation is nil"},
		{"DeployProxyRequest salt", NewDeployProxyRequest(factory, addr, nil, nil), "invalid request: salt is nil"},
		{"CanUpgradeFromRequest nil", (*CanUpgradeFromRequest)(nil), "invalid request: request is nil"},
		{"CanUpgradeFromRequest contract", NewCanUpgradeFromRequest(nil, addr), "invalid request: contract is nil"},
		{"CanUpgradeFromRequest previous", NewCanUpgradeFromRequest(addr, nil), "invalid request: previous implementation is nil"},
		{"UpgradeToAndCallRequest nil", (*UpgradeToAndCallRequest)(nil), "invalid request: request is nil"},
		{"UpgradeToAndCallRequest contract", NewUpgradeToAndCallRequest(nil, addr, nil), "invalid request: contract is nil"},
		{"UpgradeToAndCallRequest implementation", NewUpgradeToAndCallRequest(addr, nil, nil), "invalid request: new implementation is nil"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}

	require.NoError(t, NewContractRequest(factory).Validate())
	require.NoError(t, NewPredictProxyAddressRequest(factory, addr, salt).Validate())
	require.NoError(t, NewVerifyContractRequest(factory, addr).Validate())
	require.NoError(t, NewDeployProxyRequest(factory, addr, salt, nil).Validate())
	require.NoError(t, NewCanUpgradeFromRequest(addr, addr).Validate())
	require.NoError(t, NewUpgradeToAndCallRequest(addr, addr, nil).Validate())
}

func TestRequestsRejectOutOfRangeValues(t *testing.T) {
	factory := types.MustNewAddressFromHex("0xda70306c98e97ece36f997a21368e53298572991")
	impl := types.MustNewAddressFromHex("0x115eb53f0c60696633855f90b138178fb40b2b2c")
	top := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	over := new(big.Int).Lsh(big.NewInt(1), 256)

	for _, v := range []*big.Int{big.NewInt(-1), over} {
		for _, r := range []interface{ Validate() error }{
			NewPredictProxyAddressRequest(factory, impl, v),
			NewDeployProxyRequest(factory, impl, v, nil),
		} {
			err := r.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest, "%T %s", r, v)
			require.EqualError(t, err, "invalid request: salt is out of uint256 range", "%T %s", r, v)
		}
	}
	for _, r := range []interface{ Validate() error }{
		NewPredictProxyAddressRequest(factory, impl, top),
		NewDeployProxyRequest(factory, impl, top, nil),
	} {
		require.NoError(t, r.Validate(), "%T", r)
	}
}
