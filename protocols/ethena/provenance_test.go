package ethena

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

type provenanceSource struct {
	Name    string `json:"name"`
	Repo    string `json:"repo,omitempty"`
	Ref     string `json:"ref,omitempty"`
	Commit  string `json:"commit,omitempty"`
	ChainID uint64 `json:"chainId,omitempty"`
	Address string `json:"address,omitempty"`
	Match   string `json:"match,omitempty"`
	Root    string `json:"root"`
	Path    string `json:"path"`
	Via     string `json:"via,omitempty"`
	Note    string `json:"note,omitempty"`
}

type provenanceProfile struct {
	Name          string `json:"name"`
	Solc          string `json:"solc"`
	EVM           string `json:"evm"`
	OptimizerRuns int    `json:"optimizerRuns"`
	ViaIR         bool   `json:"viaIR"`
	BytecodeHash  string `json:"bytecodeHash"`
}

type provenanceCompiler struct {
	Remappings []string            `json:"remappings"`
	Profiles   []provenanceProfile `json:"profiles"`
}

type provenanceFile struct {
	Path   string `json:"path"`
	Source string `json:"source"`
	SHA256 string `json:"sha256"`
}

type provenance struct {
	Sources  []provenanceSource `json:"sources"`
	Compiler provenanceCompiler `json:"compiler"`
	Files    []provenanceFile   `json:"files"`
}

func TestSolidityMatchesProvenance(t *testing.T) {
	raw, err := os.ReadFile("solidity/provenance.json")
	require.NoError(t, err)
	var p provenance
	require.NoError(t, json.Unmarshal(raw, &p, json.RejectUnknownMembers(true)))
	require.NotEmpty(t, p.Compiler.Profiles)
	for i := range p.Compiler.Profiles {
		require.NotEmpty(t, (&p.Compiler.Profiles[i]).Solc, (&p.Compiler.Profiles[i]).Name)
		require.NotEmpty(t, (&p.Compiler.Profiles[i]).EVM, (&p.Compiler.Profiles[i]).Name)
		require.NotEmpty(t, (&p.Compiler.Profiles[i]).BytecodeHash, (&p.Compiler.Profiles[i]).Name)
	}

	sources := map[string]bool{}
	for i := range p.Sources {
		src := &p.Sources[i]
		if src.Repo != "" {
			require.Regexp(t, `^[0-9a-f]{7,40}$`, src.Commit, src.Name)
			require.Zero(t, src.ChainID, src.Name)
			require.Empty(t, src.Address, src.Name)
		} else {
			require.NotZero(t, src.ChainID, src.Name)
			require.Regexp(t, `^0x[0-9a-fA-F]{40}$`, src.Address, src.Name)
			require.Equal(t, "exact_match", src.Match, src.Name)
			require.Empty(t, src.Commit, src.Name)
		}
		sources[src.Name] = true
	}
	listed := map[string]*provenanceFile{}
	for i := range p.Files {
		require.True(t, sources[(&p.Files[i]).Source], "%s source %s", (&p.Files[i]).Path, (&p.Files[i]).Source)
		require.NotContains(t, listed, (&p.Files[i]).Path)
		listed[(&p.Files[i]).Path] = &p.Files[i]
	}

	require.NoError(t, filepath.WalkDir("solidity", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".sol" {
			return err
		}
		rel, err := filepath.Rel("solidity", path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		f, ok := listed[rel]
		require.True(t, ok, "%s is not in provenance.json", rel)
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(b)
		require.Equal(t, f.SHA256, hex.EncodeToString(sum[:]), rel)
		delete(listed, rel)
		return nil
	}))
	require.Empty(t, listed, "listed in provenance.json but missing")
}
