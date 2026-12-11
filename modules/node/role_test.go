package node

import (
	"encoding/json"
	"testing"

	"github.com/cidverse/repoanalyzer/analyzerapi"
	"github.com/stretchr/testify/assert"
)

func TestDetectRole(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected analyzerapi.ModuleRole
	}{
		{"cli", `{"name":"a","main":"index.js","bin":{"a":"cli.js"}}`, analyzerapi.ModuleRoleApplication},
		{"next app", `{"name":"a","private":true,"dependencies":{"next":"15.0.0"}}`, analyzerapi.ModuleRoleApplication},
		{"angular app", `{"name":"a","devDependencies":{"@angular/cli":"19.0.0"}}`, analyzerapi.ModuleRoleApplication},
		{"library main", `{"name":"a","main":"dist/index.js"}`, analyzerapi.ModuleRoleLibrary},
		{"library exports", `{"name":"a","exports":{".":"./dist/index.js"}}`, analyzerapi.ModuleRoleLibrary},
		{"private package", `{"name":"a","private":true,"main":"index.js"}`, analyzerapi.ModuleRoleApplication},
		{"workspace root", `{"name":"a","main":"index.js","workspaces":["packages/*"]}`, analyzerapi.ModuleRoleApplication},
		{"no signal", `{"name":"a","dependencies":{"rspress":"1.0.0"}}`, analyzerapi.ModuleRoleApplication},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var pkg PackageJSON
			assert.NoError(t, json.Unmarshal([]byte(tt.input), &pkg))
			assert.Equal(t, tt.expected, detectRole(pkg))
		})
	}
}
