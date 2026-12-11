package dotnet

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
		{"console", `<Project Sdk="Microsoft.NET.Sdk"><PropertyGroup><OutputType>Exe</OutputType></PropertyGroup></Project>`, analyzerapi.ModuleRoleApplication},
		{"web", `<Project Sdk="Microsoft.NET.Sdk.Web"><PropertyGroup><TargetFramework>net9.0</TargetFramework></PropertyGroup></Project>`, analyzerapi.ModuleRoleApplication},
		{"class library", `<Project Sdk="Microsoft.NET.Sdk"><PropertyGroup><TargetFramework>net9.0</TargetFramework></PropertyGroup></Project>`, analyzerapi.ModuleRoleLibrary},
		{"explicit library", `<Project Sdk="Microsoft.NET.Sdk.Razor"><PropertyGroup><OutputType>Library</OutputType></PropertyGroup></Project>`, analyzerapi.ModuleRoleLibrary},
		{"test project", `<Project Sdk="Microsoft.NET.Sdk"><ItemGroup><PackageReference Include="Microsoft.NET.Test.Sdk" Version="17.0.0" /></ItemGroup></Project>`, analyzerapi.ModuleRoleApplication},
		{"legacy project", `<Project><ItemGroup><Compile Include="a.cs"/></ItemGroup></Project>`, analyzerapi.ModuleRoleApplication},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, detectRole([]byte(tt.input)))
		})
	}
}
