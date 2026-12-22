package ops

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestChunk(t *testing.T) {
	items := []int{0, 1, 2, 3, 4, 5, 6}
	require.Nil(t, Chunk([]int{}, 3))
	require.Nil(t, Chunk[int](nil, 3))
	require.Equal(t, [][]int{items}, Chunk(items, 0))
	require.Equal(t, [][]int{items}, Chunk(items, -1))
	require.Equal(t, [][]int{items}, Chunk(items, 7))
	require.Equal(t, [][]int{items}, Chunk(items, 100))
	require.Equal(t, [][]int{{0, 1, 2}, {3, 4, 5}, {6}}, Chunk(items, 3))
	require.Equal(t, [][]int{{0}, {1}, {2}, {3}, {4}, {5}, {6}}, Chunk(items, 1))
	require.Equal(t, [][]int{{0, 1, 2, 3, 4, 5}, {6}}, Chunk(items, 6))

	chunks := Chunk(items, 3)
	for _, c := range chunks {
		require.Equal(t, len(c), cap(c))
	}
	_ = append(chunks[0], 99)
	require.Equal(t, 3, items[3])
	whole := Chunk(items, 0)[0]
	_ = append(whole, 99)
	require.Len(t, items, 7)
	chunks[1][0] = 42
	require.Equal(t, 42, items[3])
}
