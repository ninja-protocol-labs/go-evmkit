package ops

// Chunk splits items into consecutive sub-slices of at most size items, each capped so appending to one never writes into the next; size <= 0 or a short list gives one chunk, and an empty list gives none.
func Chunk[T any](items []T, size int) [][]T {
	if len(items) == 0 {
		return nil
	}
	if size <= 0 || len(items) <= size {
		return [][]T{items[:len(items):len(items)]}
	}
	out := make([][]T, 0, (len(items)+size-1)/size)
	for start := 0; start < len(items); start += size {
		end := min(start+size, len(items))
		out = append(out, items[start:end:end])
	}
	return out
}
