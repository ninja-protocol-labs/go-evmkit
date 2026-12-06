package erc2309

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestEventSignatureAndTopics(t *testing.T) {
	require.Equal(t, "ConsecutiveTransfer(uint256,uint256,address,address)", consecutiveTransferEvent.Signature())
	topic0, ok := consecutiveTransferEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0xdeaa91b6123d068f5821d0fb0678463d1a8a6079fe8af5de3ce5e896dcf9133d", encoding.Hex.EncodePrefixed(topic0[:]))
	require.Equal(t, core.Keccak256([]byte("ConsecutiveTransfer(uint256,uint256,address,address)")).Bytes(), topic0[:])
	require.Equal(t, 4, consecutiveTransferEvent.TopicCount(), "fromTokenId, fromAddress and toAddress are indexed; toTokenId is not")
}
