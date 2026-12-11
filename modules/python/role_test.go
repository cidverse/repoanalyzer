package python

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BurntSushi/toml"
	"github.com/cidverse/repoanalyzer/analyzerapi"
	"github.com/stretchr/testify/assert"
)

func TestDetectPyProjectRole(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected analyzerapi.ModuleRole
	}{
		{"project scripts", "[project]\nname = \"a\"\n[project.scripts]\na = \"a:main\"\n", analyzerapi.ModuleRoleApplication},
		{"poetry scripts", "[tool.poetry]\nname = \"a\"\n[tool.poetry.scripts]\na = \"a:main\"\n[build-system]\nrequires = [\"poetry-core\"]\n", analyzerapi.ModuleRoleApplication},
		{"library", "[project]\nname = \"a\"\n[build-system]\nrequires = [\"hatchling\"]\nbuild-backend = \"hatchling.build\"\n", analyzerapi.ModuleRoleLibrary},
		{"no build system", "[project]\nname = \"a\"\ndependencies = []\n", analyzerapi.ModuleRoleApplication},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var p PyProject
			assert.NoError(t, toml.Unmarshal([]byte(tt.input), &p))
			assert.Equal(t, tt.expected, detectPyProjectRole(p))
		})
	}
}

func TestDetectSetupPyRole(t *testing.T) {
	dir := t.TempDir()
	app := filepath.Join(dir, "app.py")
	lib := filepath.Join(dir, "lib.py")
	assert.NoError(t, os.WriteFile(app, []byte("setup(name='a', entry_points={'console_scripts': ['a=a:main']})"), 0o644))
	assert.NoError(t, os.WriteFile(lib, []byte("setup(name='a', packages=['a'])"), 0o644))

	assert.Equal(t, analyzerapi.ModuleRoleApplication, detectSetupPyRole(app))
	assert.Equal(t, analyzerapi.ModuleRoleLibrary, detectSetupPyRole(lib))
}
