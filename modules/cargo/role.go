package cargo

import (
	"path/filepath"

	"github.com/cidverse/cidverseutils/filesystem"
	"github.com/cidverse/repoanalyzer/analyzerapi"
)

// detectRole returns library for lib-only crates, otherwise application
func detectRole(cfg Config, dir string) analyzerapi.ModuleRole {
	if cfg.Package.Name == "" {
		return analyzerapi.ModuleRoleApplication // workspace manifest
	}
	if len(cfg.Bin) > 0 || filesystem.FileExists(filepath.Join(dir, "src", "main.rs")) || filesystem.DirectoryExists(filepath.Join(dir, "src", "bin")) {
		return analyzerapi.ModuleRoleApplication
	}
	if cfg.Lib != nil || filesystem.FileExists(filepath.Join(dir, "src", "lib.rs")) {
		return analyzerapi.ModuleRoleLibrary
	}
	return analyzerapi.ModuleRoleApplication
}
