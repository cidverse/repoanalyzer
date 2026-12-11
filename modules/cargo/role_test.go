package cargo

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cidverse/repoanalyzer/analyzerapi"
	"github.com/stretchr/testify/assert"
)

func TestDetectRole(t *testing.T) {
	tests := []struct {
		name     string
		manifest string
		files    []string
		expected analyzerapi.ModuleRole
	}{
		{"bin target", "[package]\nname = \"a\"\n[[bin]]\nname = \"a\"\npath = \"cli.rs\"\n", nil, analyzerapi.ModuleRoleApplication},
		{"main.rs", "[package]\nname = \"a\"\n", []string{"src/main.rs", "src/lib.rs"}, analyzerapi.ModuleRoleApplication},
		{"lib.rs", "[package]\nname = \"a\"\n", []string{"src/lib.rs"}, analyzerapi.ModuleRoleLibrary},
		{"lib section", "[package]\nname = \"a\"\n[lib]\npath = \"x.rs\"\n", nil, analyzerapi.ModuleRoleLibrary},
		{"workspace", "[workspace]\nmembers = [\"a\"]\n", []string{"src/main.rs"}, analyzerapi.ModuleRoleApplication},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, f := range tt.files {
				assert.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, f)), 0o755))
				assert.NoError(t, os.WriteFile(filepath.Join(dir, f), nil, 0o644))
			}
			cfg, err := parseCargoFileFromByteArray([]byte(tt.manifest))
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, detectRole(cfg, dir))
		})
	}
}
