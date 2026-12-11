package composer

import (
	"github.com/cidverse/repoanalyzer/analyzerapi"
)

// detectRole maps the composer package type, a missing or unknown type falls back to application
func detectRole(composer ComposerJSON) analyzerapi.ModuleRole {
	switch composer.Type {
	case "project":
		return analyzerapi.ModuleRoleApplication
	case "library", "composer-plugin", "symfony-bundle":
		return analyzerapi.ModuleRoleLibrary
	}
	return analyzerapi.ModuleRoleApplication
}
