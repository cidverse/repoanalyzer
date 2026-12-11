package maven

import (
	"slices"

	"github.com/cidverse/repoanalyzer/analyzerapi"
)

// appPlugins are build plugins that produce a runnable artifact
var appPlugins = []string{"spring-boot-maven-plugin", "quarkus-maven-plugin", "micronaut-maven-plugin", "jib-maven-plugin"}

// detectRole derives the module role from the packaging and build plugins
func detectRole(pom PomXML) analyzerapi.ModuleRole {
	switch pom.Packaging {
	case "war", "ear":
		return analyzerapi.ModuleRoleApplication
	case "", "jar":
		for _, plugin := range pom.Build.Plugins {
			if slices.Contains(appPlugins, plugin.ArtifactID) {
				return analyzerapi.ModuleRoleApplication
			}
		}
		return analyzerapi.ModuleRoleLibrary
	case "maven-plugin", "bundle":
		return analyzerapi.ModuleRoleLibrary
	}
	return analyzerapi.ModuleRoleApplication // pom aggregators and unknown packaging fall back to application
}
