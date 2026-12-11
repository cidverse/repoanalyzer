package gomod

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"

	"github.com/cidverse/repoanalyzer/analyzerapi"
)

// ignoredDirs are directories whose main packages don't make the module an application
var ignoredDirs = map[string]bool{"testdata": true, "example": true, "examples": true}

// detectRole returns library if the module only contains non-main packages, otherwise application
func detectRole(moduleDir string, goFiles []string, otherModuleDirs []string) analyzerapi.ModuleRole {
	role := analyzerapi.ModuleRoleApplication
	for _, file := range goFiles {
		if !isModuleSource(moduleDir, file, otherModuleDirs) {
			continue
		}

		f, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.PackageClauseOnly)
		if err != nil {
			continue
		}
		if f.Name.Name == "main" {
			return analyzerapi.ModuleRoleApplication
		}
		role = analyzerapi.ModuleRoleLibrary
	}

	return role
}

// isModuleSource checks if a non-test go file belongs to the module and is not in an ignored or nested module directory
func isModuleSource(moduleDir string, file string, otherModuleDirs []string) bool {
	if strings.HasSuffix(file, "_test.go") {
		return false
	}

	rel, err := filepath.Rel(moduleDir, file)
	if err != nil || strings.HasPrefix(rel, "..") {
		return false
	}
	for _, part := range strings.Split(filepath.ToSlash(filepath.Dir(rel)), "/") {
		if ignoredDirs[part] || strings.HasPrefix(part, "_") || (strings.HasPrefix(part, ".") && part != ".") {
			return false
		}
	}

	for _, other := range otherModuleDirs {
		if strings.HasPrefix(other, moduleDir+string(filepath.Separator)) && strings.HasPrefix(file, other+string(filepath.Separator)) {
			return false
		}
	}

	return true
}
