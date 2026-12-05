package eip7951

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSpecVectorsMatchVerifyOffchain(t *testing.T) {
	raw, err := os.ReadFile("testdata/test-vectors.json")
	require.NoError(t, err)
	var vectors []struct {
		Input    string
		Expected string
		Name     string
	}
	require.NoError(t, json.Unmarshal(raw, &vectors))
	require.Len(t, vectors, 781)

	valid := 0
	for _, v := range vectors {
		data, err := encoding.Hex.Decode(v.Input)
		require.NoError(t, err, v.Name)
		in, err := DecodeInput(data)
		require.NoError(t, err, v.Name)
		require.Equal(t, data, in.Encode(), v.Name)

		expected, err := encoding.Hex.Decode(v.Expected)
		require.NoError(t, err, v.Name)
		want, err := DecodeVerify(expected)
		require.NoError(t, err, v.Name)
		require.Equal(t, want, in.VerifyOffchain(), v.Name)
		if want {
			valid++
			require.NoError(t, in.Validate(), v.Name)
		}
	}
	require.Equal(t, 566, valid)
}
