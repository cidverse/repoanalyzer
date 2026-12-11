package bruno

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/cidverse/repoanalyzer/analyzerapi"
	"github.com/gosimple/slug"
)

// Analyzer for Bruno API test collections - https://www.usebruno.com/
type Analyzer struct{}

type brunoJSON struct {
	Version string `json:"version"`
	Name    string `json:"name"`
	Type    string `json:"type"`
}

func (a Analyzer) GetName() string {
	return "bruno"
}

func (a Analyzer) Scan(ctx analyzerapi.AnalyzerContext) []*analyzerapi.ProjectModule {
	var result []*analyzerapi.ProjectModule

	for _, file := range ctx.FilesByExtension["json"] {
		if filepath.Base(file) != "bruno.json" {
			continue
		}

		content, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		var cfg brunoJSON
		if err = json.Unmarshal(content, &cfg); err != nil || cfg.Type != "collection" {
			continue
		}

		name := strings.TrimSpace(cfg.Name)
		if name == "" {
			name = filepath.Base(filepath.Dir(file))
		}

		module := analyzerapi.ProjectModule{
			ID:                analyzerapi.GetSlugFromPath(ctx.ProjectDir, file, a.GetName()),
			RootDirectory:     ctx.ProjectDir,
			Directory:         filepath.Dir(file),
			Name:              name,
			Slug:              slug.Make(name),
			Discovery:         []analyzerapi.ProjectModuleDiscovery{{File: file}},
			Type:              analyzerapi.ModuleTypeBuildSystem,
			Role:              analyzerapi.ModuleRoleTest,
			BuildSystem:       analyzerapi.BuildSystemBruno,
			BuildSystemSyntax: analyzerapi.BuildSystemSyntaxDefault,
			Language:          nil,
			Dependencies:      nil,
			Submodules:        nil,
			Files:             ctx.Files,
			FilesByExtension:  ctx.FilesByExtension,
		}
		analyzerapi.AddModuleToResult(&result, &module)
	}

	return result
}
