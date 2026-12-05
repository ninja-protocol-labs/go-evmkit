package erc1363

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzDecodersDoNotPanic$' -fuzztime=10s ./standards/erc1363
func FuzzDecodersDoNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add([]byte{0x88, 0xa7, 0xca, 0x5c})

	f.Fuzz(func(t *testing.T, data []byte) {
		for _, decode := range []func([]byte) (bool, error){
			DecodeTransferAndCall, DecodeTransferAndCallWithData, DecodeTransferFromAndCall,
			DecodeTransferFromAndCallWithData, DecodeApproveAndCall, DecodeApproveAndCallWithData,
		} {
			out, err := decode(data)
			if err != nil {
				require.False(t, out)
			}
		}
		for _, decode := range []func([]byte) ([4]byte, error){DecodeOnTransferReceived, DecodeOnApprovalReceived} {
			out, err := decode(data)
			if err != nil {
				require.Zero(t, out)
			} else {
				require.Equal(t, out[:], data[:4])
			}
		}
	})
}

// go test -run '^$' -fuzz '^FuzzWithDataEncodingCarriesData$' -fuzztime=10s ./standards/erc1363
func FuzzWithDataEncodingCarriesData(f *testing.F) {
	f.Add([]byte{}, uint64(0))
	f.Add([]byte{0xc0, 0xff, 0xee}, uint64(1000))
	f.Add(make([]byte, 33), uint64(1<<62))

	to := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	from := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	f.Fuzz(func(t *testing.T, data []byte, amount uint64) {
		value := new(big.Int).SetUint64(amount)
		withData, err := EncodeTransferAndCallWithData(to, value, data)
		require.NoError(t, err)
		without, err := EncodeTransferAndCall(to, value)
		require.NoError(t, err)
		require.Equal(t, without[4:], withData[4:68], "head words match the data-less overload")
		require.Len(t, withData, 4+32*4+(len(data)+31)/32*32)
		require.Equal(t, data, withData[4+32*4:4+32*4+len(data)])

		received, err := EncodeOnTransferReceived(from, from, value, data)
		require.NoError(t, err)
		decoded, err := onTransferReceivedFn.DecodeCall(received)
		require.NoError(t, err)
		require.Zero(t, value.Cmp(decoded[2].(*big.Int)))
		require.Equal(t, data, decoded[3])
	})
}
