package staking

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type provenanceSource struct {
	Name   string `json:"name"`
	Repo   string `json:"repo"`
	Ref    string `json:"ref"`
	Commit string `json:"commit"`
	Root   string `json:"root"`
	Path   string `json:"path"`
	Via    string `json:"via,omitempty"`
	Note   string `json:"note,omitempty"`
}

type provenanceRewrite struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Scope string `json:"scope"`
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
	Path      string `json:"path"`
	Source    string `json:"source"`
	SHA256    string `json:"sha256"`
	Rewritten bool   `json:"rewritten"`
}

type provenance struct {
	Sources  []provenanceSource  `json:"sources"`
	Rewrites []provenanceRewrite `json:"rewrites"`
	Compiler provenanceCompiler  `json:"compiler"`
	Files    []provenanceFile    `json:"files"`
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
		require.NotEmpty(t, (&p.Sources[i]).Repo, (&p.Sources[i]).Name)
		require.Regexp(t, `^[0-9a-f]{7,40}$`, (&p.Sources[i]).Commit, (&p.Sources[i]).Name)
		sources[(&p.Sources[i]).Name] = true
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
		rewritten := false
		for i := range p.Rewrites {
			if !strings.HasPrefix(rel, (&p.Rewrites[i]).To) && regexp.MustCompile(`"(\./|(\.\./)+)`+regexp.QuoteMeta((&p.Rewrites[i]).To)).Match(b) {
				rewritten = true
			}
		}
		require.Equal(t, f.Rewritten, rewritten, "%s rewritten flag", rel)
		delete(listed, rel)
		return nil
	}))
	require.Empty(t, listed, "listed in provenance.json but missing")
}
