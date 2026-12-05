package erc4906

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestEventSignaturesAndTopics(t *testing.T) {
	require.Equal(t, "MetadataUpdate(uint256)", metadataUpdateEvent.Signature())
	require.Equal(t, "BatchMetadataUpdate(uint256,uint256)", batchMetadataUpdateEvent.Signature())

	metadataTopic, ok := metadataUpdateEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0xf8e1a15aba9398e019f0b49df1a4fde98ee17ae345cb5f6b5e2c27f5033e8ce7", encoding.Hex.EncodePrefixed(metadataTopic[:]))
	batchTopic, ok := batchMetadataUpdateEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0x6bd5c950a8d8df17f772f5af37cb3655737899cbf903264b9795592da439661c", encoding.Hex.EncodePrefixed(batchTopic[:]))

	require.Equal(t, 1, metadataUpdateEvent.TopicCount(), "no parameter is indexed")
	require.Equal(t, 1, batchMetadataUpdateEvent.TopicCount())
}

func TestInterfaceID(t *testing.T) {
	require.Equal(t, "0x49064906", encoding.Hex.EncodePrefixed(InterfaceID[:]))
}
