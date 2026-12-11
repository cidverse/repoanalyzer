package gomod

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cidverse/repoanalyzer/analyzerapi"
	"github.com/stretchr/testify/assert"
)

func writeGoFiles(t *testing.T, dir string, files map[string]string) []string {
	var result []string
	for name, pkg := range files {
		path := filepath.Join(dir, name)
		assert.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		assert.NoError(t, os.WriteFile(path, []byte("package "+pkg+"\n"), 0o644))
		result = append(result, path)
	}
	return result
}

func TestDetectRole(t *testing.T) {
	tests := []struct {
		name     string
		files    map[string]string
		nested   []string
		expected analyzerapi.ModuleRole
	}{
		{"application", map[string]string{"cmd/app/main.go": "main", "pkg/lib.go": "lib"}, nil, analyzerapi.ModuleRoleApplication},
		{"library", map[string]string{"lib.go": "lib", "lib_test.go": "main"}, nil, analyzerapi.ModuleRoleLibrary},
		{"library with examples", map[string]string{"lib.go": "lib", "examples/demo/main.go": "main", "testdata/main.go": "main"}, nil, analyzerapi.ModuleRoleLibrary},
		{"library with nested app module", map[string]string{"lib.go": "lib", "tools/main.go": "main"}, []string{"tools"}, analyzerapi.ModuleRoleLibrary},
		{"no go files", map[string]string{}, nil, analyzerapi.ModuleRoleApplication},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			files := writeGoFiles(t, dir, tt.files)
			moduleDirs := []string{dir}
			for _, n := range tt.nested {
				moduleDirs = append(moduleDirs, filepath.Join(dir, n))
			}
			assert.Equal(t, tt.expected, detectRole(dir, files, moduleDirs))
		})
	}
}
