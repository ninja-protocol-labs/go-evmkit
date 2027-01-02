package safetymodule

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type provenanceSource struct {
	Name    string `json:"name"`
	ChainID uint64 `json:"chainId"`
	Address string `json:"address"`
	Match   string `json:"match"`
	Root    string `json:"root"`
	Path    string `json:"path"`
	Profile string `json:"profile"`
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
	profiles := map[string]bool{}
	for i := range p.Compiler.Profiles {
		require.NotEmpty(t, (&p.Compiler.Profiles[i]).Solc, (&p.Compiler.Profiles[i]).Name)
		require.NotEmpty(t, (&p.Compiler.Profiles[i]).EVM, (&p.Compiler.Profiles[i]).Name)
		require.NotEmpty(t, (&p.Compiler.Profiles[i]).BytecodeHash, (&p.Compiler.Profiles[i]).Name)
		profiles[(&p.Compiler.Profiles[i]).Name] = true
	}

	sources := map[string]string{}
	for i := range p.Sources {
		src := &p.Sources[i]
		require.NotZero(t, src.ChainID, src.Name)
		require.Regexp(t, `^0x[0-9a-fA-F]{40}$`, src.Address, src.Name)
		require.Contains(t, []string{"match", "exact_match"}, src.Match, src.Name)
		require.True(t, profiles[src.Profile], "%s profile %s", src.Name, src.Profile)
		require.NotContains(t, sources, src.Name)
		sources[src.Name] = src.Path
	}
	listed := map[string]*provenanceFile{}
	for i := range p.Files {
		f := &p.Files[i]
		dir, ok := sources[f.Source]
		require.True(t, ok, "%s source %s", f.Path, f.Source)
		require.True(t, strings.HasPrefix(f.Path, dir+"/"), "%s is outside %s", f.Path, dir)
		require.NotContains(t, listed, f.Path)
		listed[f.Path] = f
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
