package hugo

import (
	"testing"

	"github.com/cidverse/repoanalyzer/analyzerapi"
	"github.com/stretchr/testify/assert"
)

func TestAnalyzer_AnalyzeHugo(t *testing.T) {
	ctx := analyzerapi.GetAnalyzerContext(analyzerapi.GetTestDataDir(t, "hugo"))

	analyzer := Analyzer{}
	result := analyzer.Scan(ctx)

	// module
	assert.Len(t, result, 1)
	assert.Equal(t, "hugo", result[0].Name)
	assert.Equal(t, analyzerapi.ModuleRoleSite, result[0].Role)

	// print result
	for i, item := range result {
		t.Logf("result[%d]: %+v", i, *item)
	}
}

func TestAnalyzer_AnalyzeHugoWithGoMod(t *testing.T) {
	ctx := analyzerapi.GetAnalyzerContext(analyzerapi.GetTestDataDir(t, "hugo-gomod"))

	analyzer := Analyzer{}
	result := analyzer.Scan(ctx)

	assert.Len(t, result, 1)
	assert.Equal(t, "hugo-gomod", result[0].Name)
	assert.Equal(t, analyzerapi.ModuleCategoryGo, result[0].Category)
	assert.Equal(t, analyzerapi.ModuleRoleSite, result[0].Role)
}
