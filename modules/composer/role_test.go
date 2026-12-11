package composer

import (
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
		{"project", `{"type":"project"}`, analyzerapi.ModuleRoleApplication},
		{"library", `{"type":"library"}`, analyzerapi.ModuleRoleLibrary},
		{"bundle", `{"type":"symfony-bundle"}`, analyzerapi.ModuleRoleLibrary},
		{"missing type", `{"require":{"php":">=8.0"}}`, analyzerapi.ModuleRoleApplication},
		{"metapackage", `{"type":"metapackage"}`, analyzerapi.ModuleRoleApplication},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			composer, err := ParseComposerJSONFromByteArray([]byte(tt.input))
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, detectRole(composer))
		})
	}
}
