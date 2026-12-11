package hugo

import (
	"path/filepath"
	"slices"

	"github.com/cidverse/cidverseutils/filesystem"
	"github.com/cidverse/repoanalyzer/analyzerapi"
	"github.com/gosimple/slug"
)

// Analyzer for the Hugo Static Site Generator - https://gohugo.io/
type Analyzer struct{}

func (a Analyzer) GetName() string {
	return "hugo"
}

// hugoConfigFiles are hugo-specific config names (hugo >= 0.110)
var hugoConfigFiles = []string{"hugo.toml", "hugo.yaml", "hugo.yml", "hugo.json"}

// legacyConfigFiles are generic config names, only accepted if a content directory exists
var legacyConfigFiles = []string{"config.toml", "config.yaml", "config.yml", "config.json"}

func (a Analyzer) Scan(ctx analyzerapi.AnalyzerContext) []*analyzerapi.ProjectModule {
	var result []*analyzerapi.ProjectModule

	var candidates []string
	for _, ext := range []string{"toml", "yaml", "yml", "json"} {
		candidates = append(candidates, ctx.FilesByExtension[ext]...)
	}

	for _, file := range candidates {
		filename := filepath.Base(file)
		hugoDir := filepath.Dir(file)
		if !slices.Contains(hugoConfigFiles, filename) {
			if !slices.Contains(legacyConfigFiles, filename) || !filesystem.DirectoryExists(filepath.Join(hugoDir, "content")) {
				continue
			}
		}

		module := analyzerapi.ProjectModule{
			ID:                analyzerapi.GetSlugFromPath(ctx.ProjectDir, file, a.GetName()),
			RootDirectory:     ctx.ProjectDir,
			Directory:         hugoDir,
			Name:              filepath.Base(hugoDir),
			Slug:              slug.Make(filepath.Base(hugoDir)),
			Discovery:         []analyzerapi.ProjectModuleDiscovery{{File: file}},
			Type:              analyzerapi.ModuleTypeBuildSystem,
			Category:          analyzerapi.ModuleCategoryGo, // go.mod in a hugo site is used for hugo modules, not a real go module
			Role:              analyzerapi.ModuleRoleSite,
			BuildSystem:       analyzerapi.BuildSystemHugo,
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
