package evmkit

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestImportLayering(t *testing.T) {
	const module = "github.com/ninja-protocol-labs/go-evmkit/"
	allowed := map[string][]string{
		"core": {"core"},
		"rpc":  {"core", "rpc"},
		"tx":   {"core", "rpc", "tx"},
		"bind": {"core", "rpc", "tx", "bind"},
	}
	files := 0
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != "." && (strings.HasPrefix(d.Name(), "_") || strings.HasPrefix(d.Name(), ".") || d.Name() == "testdata") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		files++
		dir := filepath.ToSlash(filepath.Dir(path))
		layer, _, _ := strings.Cut(dir, "/")
		test := strings.HasSuffix(path, "_test.go")
		for _, spec := range f.Imports {
			imp, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if strings.HasPrefix(imp, "github.com/ethereum/go-ethereum") && dir != "core/rlp" {
				t.Errorf("%s imports %s", path, imp)
			}
			rel, ok := strings.CutPrefix(imp, module)
			if !ok {
				continue
			}
			if dir == "core/ops" && !test {
				t.Errorf("%s imports %s, core/ops imports no project packages", path, imp)
			}
			layers, ok := allowed[layer]
			if !ok {
				continue
			}
			top, _, _ := strings.Cut(rel, "/")
			if test && (top == "internal" || top == "standards") {
				continue
			}
			if !slices.Contains(layers, top) {
				t.Errorf("%s imports %s, %s may import only %v", path, imp, layer, layers)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if files == 0 {
		t.Fatal("no Go files found")
	}
}
