package gradle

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
		{"groovy application", "plugins {\n\tid 'java'\n\tid 'application'\n}", analyzerapi.ModuleRoleApplication},
		{"kotlin application", "plugins {\n\tjava\n\tapplication\n}", analyzerapi.ModuleRoleApplication},
		{"spring boot", "plugins {\n\tid(\"org.springframework.boot\") version \"3.4.0\"\n}", analyzerapi.ModuleRoleApplication},
		{"spring boot alias", "plugins {\n\talias(libs.plugins.spring.boot)\n}", analyzerapi.ModuleRoleApplication},
		{"legacy apply", "apply plugin: 'com.android.application'", analyzerapi.ModuleRoleApplication},
		{"groovy library", "plugins {\n\tid 'java-library'\n}", analyzerapi.ModuleRoleLibrary},
		{"kotlin library", "plugins {\n\t`java-library`\n}", analyzerapi.ModuleRoleLibrary},
		{"root with apply false", "plugins {\n\tid(\"org.springframework.boot\") version \"3.4.0\" apply false\n}", analyzerapi.ModuleRoleApplication},
		{"plain java", "plugins {\n\tid 'java'\n}", analyzerapi.ModuleRoleApplication},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, detectRole(tt.input))
		})
	}
}
