package erc7674

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractTransientApprovals(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	topic := types.MustNewHashFromHex("0xe1c4d911c5f72c572e62f830f8d7646dc1fab1c4247b46194e36072e7aff44be")
	owner := types.MustNewHashFromHex("0x000000000000000000000000bc9512a5181070fdbe794eb261622463c1414c1f")
	spender := types.MustNewHashFromHex("0x0000000000000000000000002222222222222222222222222222222222222222")
	dirty := types.MustNewHashFromHex("0xff00000000000000000000002222222222222222222222222222222222222222")
	data, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000f4240")
	require.NoError(t, err)

	events, err := ExtractTransientApprovals([]core.Log{
		{Address: token},
		{Address: token, Topics: []types.Hash{{}}},
		{Address: token, Topics: []types.Hash{*topic, *owner}, Data: data},
		{Address: token, Topics: []types.Hash{*spender, *owner, *spender}, Data: data},
		{Address: token, Topics: []types.Hash{*topic, *owner, *spender}, Data: data},
	})
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.True(t, events[0].Contract.Equal(token))
	require.True(t, events[0].Owner.Equal(types.MustNewAddressFromHex("0xBC9512A5181070fDBE794Eb261622463c1414C1F")))
	require.True(t, events[0].Spender.Equal(types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")))
	require.Zero(t, events[0].Value.Cmp(big.NewInt(1_000_000)))

	_, err = ExtractTransientApprovals([]core.Log{{Address: token, Topics: []types.Hash{*topic, *owner, *spender}, Data: data[:31]}})
	require.ErrorContains(t, err, "erc7674: extractTransientApprovals: logs[0]")
	_, err = ExtractTransientApprovals([]core.Log{{Address: token, Topics: []types.Hash{*topic, *dirty, *spender}, Data: data}})
	require.ErrorContains(t, err, "erc7674: extractTransientApprovals: logs[0]")
}
