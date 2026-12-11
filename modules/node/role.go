package node

import (
	"encoding/json"

	"github.com/cidverse/repoanalyzer/analyzerapi"
)

// appFrameworks are dependencies that indicate the package is an application
var appFrameworks = []string{"next", "nuxt", "react-scripts", "@angular/cli", "@nestjs/core", "@remix-run/react", "electron"}

// detectRole returns library for publishable packages without cli/framework signals, otherwise application
func detectRole(pkg PackageJSON) analyzerapi.ModuleRole {
	if present(pkg.Bin) {
		return analyzerapi.ModuleRoleApplication
	}
	for _, dep := range appFrameworks {
		if _, ok := pkg.Dependencies[dep]; ok {
			return analyzerapi.ModuleRoleApplication
		}
		if _, ok := pkg.DevDependencies[dep]; ok {
			return analyzerapi.ModuleRoleApplication
		}
	}
	if !present(pkg.Workspaces) && !pkg.Private && (pkg.Main != "" || pkg.Module != "" || pkg.Types != "" || present(pkg.Exports)) {
		return analyzerapi.ModuleRoleLibrary
	}
	return analyzerapi.ModuleRoleApplication
}

func present(raw json.RawMessage) bool {
	return len(raw) > 0 && string(raw) != "null"
}
