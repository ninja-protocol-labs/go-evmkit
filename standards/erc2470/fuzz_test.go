package erc2470

import (
	"context"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// go test -run '^$' -fuzz '^FuzzCallDeploySurvivesArbitraryResult$' -fuzztime=10s ./standards/erc2470
func FuzzCallDeploySurvivesArbitraryResult(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 31))
	f.Add(make([]byte, 32))
	f.Add(append(make([]byte, 12), make([]byte, 20)...))
	f.Add(append(make([]byte, 31), 0x01))

	factory := types.MustNewAddressFromHex("0xce0042B868300000d44A59004Da54A005ffdcf9f")
	req := deploy.NewCreate2Request(factory, deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment([]byte{0x60, 0x80}, nil, nil), [32]byte{}))

	f.Fuzz(func(t *testing.T, result []byte) {
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			*e.Result.(*string) = encoding.Hex.EncodePrefixed(result)
			return nil
		}).Once()

		addr, err := NewERC2470Reader(c).CallDeploy(t.Context(), nil, req)
		require.True(t, (err == nil) != (addr == nil))
		if addr != nil {
			require.False(t, addr.Equal(types.ZeroAddress()))
		}
	})
}
