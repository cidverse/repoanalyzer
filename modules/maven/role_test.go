package maven

import (
	"encoding/xml"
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
		{"default jar", `<project><artifactId>a</artifactId></project>`, analyzerapi.ModuleRoleLibrary},
		{"war", `<project><packaging>war</packaging></project>`, analyzerapi.ModuleRoleApplication},
		{"spring boot", `<project><packaging>jar</packaging><build><plugins><plugin><groupId>org.springframework.boot</groupId><artifactId>spring-boot-maven-plugin</artifactId></plugin></plugins></build></project>`, analyzerapi.ModuleRoleApplication},
		{"maven plugin", `<project><packaging>maven-plugin</packaging></project>`, analyzerapi.ModuleRoleLibrary},
		{"aggregator", `<project><packaging>pom</packaging></project>`, analyzerapi.ModuleRoleApplication},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var pom PomXML
			assert.NoError(t, xml.Unmarshal([]byte(tt.input), &pom))
			assert.Equal(t, tt.expected, detectRole(pom))
		})
	}
}
