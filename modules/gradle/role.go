package gradle

import (
	"regexp"
	"slices"
	"strings"

	"github.com/cidverse/repoanalyzer/analyzerapi"
)

var (
	appPluginIDs = []string{"application", "org.springframework.boot", "io.quarkus", "io.micronaut.application", "com.android.application", "com.google.cloud.tools.jib"}
	libPluginIDs = []string{"java-library", "com.android.library", "java-gradle-plugin", "io.micronaut.library"}

	// version catalog aliases, e.g. alias(libs.plugins.spring.boot)
	appPluginAliases = []string{"spring.boot", "springboot", "quarkus", "android.application", "micronaut.application", "jib"}
	libPluginAliases = []string{"android.library", "micronaut.library"}

	pluginIDRegex    = regexp.MustCompile(`(?:\bid\s*\(?\s*|apply\s+plugin:\s*)["']([^"']+)["']`)
	pluginKtsRegex   = regexp.MustCompile("^\\s*(application|`java-library`)\\s*$")
	pluginAliasRegex = regexp.MustCompile(`alias\s*\(\s*libs\.plugins\.([\w.]+)\s*\)`)
)

// detectRole derives the module role from the applied gradle plugins
func detectRole(content string) analyzerapi.ModuleRole {
	ids, aliases := gradlePlugins(content)

	for _, id := range ids {
		if slices.Contains(appPluginIDs, id) {
			return analyzerapi.ModuleRoleApplication
		}
	}
	if aliasMatches(aliases, appPluginAliases) {
		return analyzerapi.ModuleRoleApplication
	}
	for _, id := range ids {
		if slices.Contains(libPluginIDs, id) {
			return analyzerapi.ModuleRoleLibrary
		}
	}
	if aliasMatches(aliases, libPluginAliases) {
		return analyzerapi.ModuleRoleLibrary
	}
	return analyzerapi.ModuleRoleApplication
}

// gradlePlugins returns the applied plugin ids and version catalog aliases, ignoring plugins declared with apply false
func gradlePlugins(content string) (ids []string, aliases []string) {
	for _, line := range strings.Split(content, "\n") {
		if strings.Contains(line, "apply false") || strings.Contains(line, "apply(false)") {
			continue
		}
		for _, m := range pluginIDRegex.FindAllStringSubmatch(line, -1) {
			ids = append(ids, m[1])
		}
		if m := pluginKtsRegex.FindStringSubmatch(strings.TrimRight(line, "\r")); m != nil {
			ids = append(ids, strings.Trim(m[1], "`"))
		}
		for _, m := range pluginAliasRegex.FindAllStringSubmatch(line, -1) {
			aliases = append(aliases, strings.ToLower(m[1]))
		}
	}
	return ids, aliases
}

func aliasMatches(aliases []string, candidates []string) bool {
	for _, alias := range aliases {
		for _, c := range candidates {
			if strings.Contains(alias, c) {
				return true
			}
		}
	}
	return false
}
