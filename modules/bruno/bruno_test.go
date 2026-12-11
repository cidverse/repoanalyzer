package bruno

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cidverse/repoanalyzer/analyzerapi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnalyzer_AnalyzeBruno(t *testing.T) {
	ctx := analyzerapi.GetAnalyzerContext(analyzerapi.GetTestDataDir(t, "bruno"))

	result := Analyzer{}.Scan(ctx)

	require.Len(t, result, 1)
	assert.Equal(t, "Sample API", result[0].Name)
	assert.Equal(t, "sample-api", result[0].Slug)
	assert.Equal(t, analyzerapi.ModuleTypeBuildSystem, result[0].Type)
	assert.Equal(t, analyzerapi.BuildSystemBruno, result[0].BuildSystem)
	assert.Equal(t, analyzerapi.BuildSystemSyntaxDefault, result[0].BuildSystemSyntax)
	assert.Equal(t, analyzerapi.ModuleRoleTest, result[0].Role)
}

func TestAnalyzer_SkipsNonCollections(t *testing.T) {
	dir := t.TempDir()
	files := []string{
		writeFile(t, dir, "unnamed/bruno.json", `{"version":"1","type":"collection"}`),
		writeFile(t, dir, "other/bruno.json", `{"version":"1","name":"x","type":"something"}`),
		writeFile(t, dir, "broken/bruno.json", `{`),
	}
	ctx := analyzerapi.AnalyzerContext{ProjectDir: dir, Files: files, FilesByExtension: map[string][]string{"json": files}}

	result := Analyzer{}.Scan(ctx)

	require.Len(t, result, 1)
	assert.Equal(t, "unnamed", result[0].Name) // falls back to the directory name
}

func writeFile(t *testing.T, dir string, name string, content string) string {
	path := filepath.Join(dir, name)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}
