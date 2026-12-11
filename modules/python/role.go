package python

import (
	"os"
	"regexp"

	"github.com/cidverse/repoanalyzer/analyzerapi"
)

var setupPyScriptsRegex = regexp.MustCompile(`console_scripts|gui_scripts|\bscripts\s*=`)

// detectPyProjectRole returns library for buildable packages without entry point scripts, otherwise application
func detectPyProjectRole(p PyProject) analyzerapi.ModuleRole {
	if len(p.Project.Scripts) > 0 || len(p.Project.GUIScripts) > 0 || len(p.Tool.Poetry.Scripts) > 0 {
		return analyzerapi.ModuleRoleApplication
	}
	if p.BuildSystem != nil {
		return analyzerapi.ModuleRoleLibrary
	}
	return analyzerapi.ModuleRoleApplication // e.g. uv/poetry projects used only for dependency management
}

// detectSetupPyRole returns application if setup.py declares scripts, otherwise library
func detectSetupPyRole(file string) analyzerapi.ModuleRole {
	content, err := os.ReadFile(file)
	if err != nil {
		return analyzerapi.ModuleRoleApplication
	}
	if setupPyScriptsRegex.Match(content) {
		return analyzerapi.ModuleRoleApplication
	}
	return analyzerapi.ModuleRoleLibrary
}
