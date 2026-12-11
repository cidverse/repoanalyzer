package dotnet

import (
	"encoding/xml"
	"os"
	"strings"

	"github.com/cidverse/repoanalyzer/analyzerapi"
)

type csproj struct {
	Sdk            string `xml:"Sdk,attr"`
	PropertyGroups []struct {
		OutputType    string `xml:"OutputType"`
		IsTestProject string `xml:"IsTestProject"`
	} `xml:"PropertyGroup"`
	PackageReferences []struct {
		Include string `xml:"Include,attr"`
	} `xml:"ItemGroup>PackageReference"`
}

// appSdks are project sdks that produce a runnable artifact
var appSdks = []string{"Microsoft.NET.Sdk.Web", "Microsoft.NET.Sdk.Worker", "Microsoft.NET.Sdk.BlazorWebAssembly"}

// detectRoleFromFile reads a csproj file and derives the module role
func detectRoleFromFile(file string) analyzerapi.ModuleRole {
	content, err := os.ReadFile(file)
	if err != nil {
		return analyzerapi.ModuleRoleApplication
	}
	return detectRole(content)
}

// detectRole derives the module role from the project sdk and output type, falls back to application
func detectRole(content []byte) analyzerapi.ModuleRole {
	var proj csproj
	if err := xml.Unmarshal(content, &proj); err != nil {
		return analyzerapi.ModuleRoleApplication
	}

	outputType := ""
	for _, pg := range proj.PropertyGroups {
		if strings.EqualFold(strings.TrimSpace(pg.IsTestProject), "true") {
			return analyzerapi.ModuleRoleApplication
		}
		if pg.OutputType != "" {
			outputType = strings.TrimSpace(pg.OutputType)
		}
	}
	for _, ref := range proj.PackageReferences {
		if ref.Include == "Microsoft.NET.Test.Sdk" {
			return analyzerapi.ModuleRoleApplication
		}
	}

	sdk := strings.SplitN(proj.Sdk, "/", 2)[0]
	switch {
	case strings.EqualFold(outputType, "Exe") || strings.EqualFold(outputType, "WinExe"):
		return analyzerapi.ModuleRoleApplication
	case containsFold(appSdks, sdk):
		return analyzerapi.ModuleRoleApplication
	case strings.EqualFold(outputType, "Library"):
		return analyzerapi.ModuleRoleLibrary
	case outputType == "" && strings.HasPrefix(sdk, "Microsoft.NET.Sdk"):
		return analyzerapi.ModuleRoleLibrary // sdk-style projects default to Library
	}
	return analyzerapi.ModuleRoleApplication
}

func containsFold(values []string, s string) bool {
	for _, v := range values {
		if strings.EqualFold(v, s) {
			return true
		}
	}
	return false
}
