package erc7674

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectorAndTopic(t *testing.T) {
	sel := temporaryApproveFn.Selector()
	require.Equal(t, "0x42232a4c", encoding.Hex.EncodePrefixed(sel[:]))
	topic, ok := transientApprovalEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0xe1c4d911c5f72c572e62f830f8d7646dc1fab1c4247b46194e36072e7aff44be", encoding.Hex.EncodePrefixed(topic[:]))
	require.Equal(t, 3, transientApprovalEvent.TopicCount())
}

func TestEncodeTemporaryApprove(t *testing.T) {
	data, err := EncodeTemporaryApprove(types.MustNewAddressFromHex("0xBC9512A5181070fDBE794Eb261622463c1414C1F"), big.NewInt(1_000_000))
	require.NoError(t, err)
	require.Equal(t, "0x42232a4c000000000000000000000000bc9512a5181070fdbe794eb261622463c1414c1f00000000000000000000000000000000000000000000000000000000000f4240", encoding.Hex.EncodePrefixed(data))

	_, err = EncodeTemporaryApprove(types.MustNewAddressFromHex("0xBC9512A5181070fDBE794Eb261622463c1414C1F"), big.NewInt(-1))
	require.Error(t, err)
}

func TestDecodeTemporaryApprove(t *testing.T) {
	cases := []struct {
		name string
		data string
		want bool
		err  bool
	}{
		{"true", "0x0000000000000000000000000000000000000000000000000000000000000001", true, false},
		{"false", "0x0000000000000000000000000000000000000000000000000000000000000000", false, false},
		{"empty", "0x", false, true},
		{"short", "0x01", false, true},
		{"not a bool", "0x0000000000000000000000000000000000000000000000000000000000000002", false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data, err := encoding.Hex.Decode(tc.data)
			require.NoError(t, err)
			got, err := DecodeTemporaryApprove(data)
			if tc.err {
				require.ErrorContains(t, err, "erc7674: decodeTemporaryApprove: ")
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestRequestValidation(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	spender := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	cases := []struct {
		name string
		req  *TemporaryApproveRequest
		want string
	}{
		{"nil contract", NewTemporaryApproveRequest(nil, spender, big.NewInt(1)), "contract is nil"},
		{"nil spender", NewTemporaryApproveRequest(token, nil, big.NewInt(1)), "spender is nil"},
		{"nil amount", NewTemporaryApproveRequest(token, spender, nil), "amount must be a uint256"},
		{"negative amount", NewTemporaryApproveRequest(token, spender, big.NewInt(-1)), "amount must be a uint256"},
		{"wide amount", NewTemporaryApproveRequest(token, spender, new(big.Int).Lsh(big.NewInt(1), 256)), "amount must be a uint256"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorContains(t, tc.req.Validate(), tc.want)
		})
	}
	require.NoError(t, NewTemporaryApproveRequest(token, spender, new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))).Validate())
}
