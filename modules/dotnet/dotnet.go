package dotnet

import (
	"path/filepath"
	"strings"

	"github.com/cidverse/repoanalyzer/analyzerapi"
	"github.com/gosimple/slug"
)

type Analyzer struct{}

func (a Analyzer) GetName() string {
	return "dotnet"
}

func (a Analyzer) Scan(ctx analyzerapi.AnalyzerContext) []*analyzerapi.ProjectModule {
	var result []*analyzerapi.ProjectModule

	// find solution files
	for _, file := range ctx.FilesByExtension["sln"] {
		filename := filepath.Base(file)
		if strings.HasSuffix(filename, ".sln") {
			module := analyzerapi.ProjectModule{
				ID:                analyzerapi.GetSlugFromPath(ctx.ProjectDir, file, a.GetName()),
				RootDirectory:     ctx.ProjectDir,
				Directory:         filepath.Dir(file),
				Name:              filepath.Base(filepath.Dir(file)),
				Slug:              slug.Make(filepath.Base(filepath.Dir(file))),
				Discovery:         []analyzerapi.ProjectModuleDiscovery{{File: file}},
				Type:              analyzerapi.ModuleTypeBuildSystem,
				Category:          analyzerapi.ModuleCategoryDotNet,
				BuildSystem:       analyzerapi.BuildSystemDotNet,
				BuildSystemSyntax: analyzerapi.BuildSystemSyntaxDotNetSLN,
				Role:              analyzerapi.ModuleRoleApplication,
				Language:          nil,
				Dependencies:      nil,
				Repositories:      nugetRepositories(filepath.Dir(file), ctx.ProjectDir),
				Submodules:        nil,
				Files:             ctx.Files,
				FilesByExtension:  ctx.FilesByExtension,
			}
			analyzerapi.AddModuleToResult(&result, &module)
		}
	}
	for _, file := range ctx.FilesByExtension["slnx"] {
		filename := filepath.Base(file)
		if strings.HasSuffix(filename, ".slnx") {
			module := analyzerapi.ProjectModule{
				ID:                analyzerapi.GetSlugFromPath(ctx.ProjectDir, file, a.GetName()),
				RootDirectory:     ctx.ProjectDir,
				Directory:         filepath.Dir(file),
				Name:              filepath.Base(filepath.Dir(file)),
				Slug:              slug.Make(filepath.Base(filepath.Dir(file))),
				Discovery:         []analyzerapi.ProjectModuleDiscovery{{File: file}},
				Type:              analyzerapi.ModuleTypeBuildSystem,
				Category:          analyzerapi.ModuleCategoryDotNet,
				BuildSystem:       analyzerapi.BuildSystemDotNet,
				BuildSystemSyntax: analyzerapi.BuildSystemSyntaxDotNetSLNX,
				Role:              analyzerapi.ModuleRoleApplication,
				Language:          nil,
				Dependencies:      nil,
				Repositories:      nugetRepositories(filepath.Dir(file), ctx.ProjectDir),
				Submodules:        nil,
				Files:             ctx.Files,
				FilesByExtension:  ctx.FilesByExtension,
			}
			analyzerapi.AddModuleToResult(&result, &module)
		}
	}

	// find project files
	for _, file := range ctx.FilesByExtension["csproj"] {
		filename := filepath.Base(file)
		if strings.HasSuffix(filename, ".csproj") {
			module := analyzerapi.ProjectModule{
				ID:                analyzerapi.GetSlugFromPath(ctx.ProjectDir, file, a.GetName()),
				RootDirectory:     ctx.ProjectDir,
				Directory:         filepath.Dir(file),
				Name:              filepath.Base(filepath.Dir(file)),
				Slug:              slug.Make(filepath.Base(filepath.Dir(file))),
				Discovery:         []analyzerapi.ProjectModuleDiscovery{{File: file}},
				Type:              analyzerapi.ModuleTypeBuildSystem,
				Category:          analyzerapi.ModuleCategoryDotNet,
				BuildSystem:       analyzerapi.BuildSystemDotNet,
				BuildSystemSyntax: analyzerapi.BuildSystemSyntaxDotNetCSProj,
				Role:              detectRoleFromFile(file),
				Language:          nil,
				Dependencies:      nil,
				Repositories:      nugetRepositories(filepath.Dir(file), ctx.ProjectDir),
				Submodules:        nil,
				Files:             ctx.Files,
				FilesByExtension:  ctx.FilesByExtension,
			}
			analyzerapi.AddModuleToResult(&result, &module)
		}
	}

	return result
}
