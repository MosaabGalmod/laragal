package projects

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	phpVersionRegex  = regexp.MustCompile(`(\d+)\.(\d+)`)
	phpPlatformRegex = regexp.MustCompile(`PHP_VERSION_ID\s*>=\s*(\d+)`)
)

type ProjectType string

const (
	TypeLaravel   ProjectType = "laravel"
	TypeWordPress ProjectType = "wordpress"
	TypePHP       ProjectType = "php"
	TypeStatic    ProjectType = "static"
	TypeNode      ProjectType = "node"
	TypeGo        ProjectType = "go"
	TypeRust      ProjectType = "rust"
	TypeDotNet    ProjectType = "dotnet"
	TypePython    ProjectType = "python"
	TypeRuby      ProjectType = "ruby"
	TypeJava      ProjectType = "java"
	TypeFlutter   ProjectType = "flutter"
	TypeProxy     ProjectType = "proxy"
	TypeNonWeb    ProjectType = "non_web"
)

type ProjectDatabaseInfo struct {
	Type           string `json:"type"`            // "sqlite" | "mysql" | "pgsql" | "none"
	Name           string `json:"name"`            // normalized name or database name
	Path           string `json:"path,omitempty"`  // absolute or relative path to sqlite file if sqlite
	Status         string `json:"status"`          // "ready" | "needs_migration" | "missing"
	TablesCount    int    `json:"tables_count"`    // approximate table count if inspectable
	NeedsMigration bool   `json:"needs_migration"` // true if database is missing, empty, or unmigrated
	Description    string `json:"description"`     // localized human-readable status
}

type DetectedProject struct {
	Name        string              `json:"name"`
	Path        string              `json:"path"`
	DocRoot     string              `json:"doc_root"`
	Type        ProjectType         `json:"type"`
	TypeLabel   string              `json:"type_label"`
	PHPVersion  string              `json:"php_version"`
	PHPPort     int                 `json:"php_port"`
	ProxyPort   int                 `json:"proxy_port,omitempty"`
	IsWeb       bool                `json:"is_web"`
	Domain      string              `json:"domain"`
	Database    ProjectDatabaseInfo `json:"database"`
}

// DetectProject inspects a folder to determine whether it is a web application or contains a web section
func DetectProject(projectDir string, defaultPHP string, domainSuffix string) DetectedProject {
	cleanDir := filepath.Clean(projectDir)
	name := filepath.Base(cleanDir)
	domain := CleanDomainName(name, domainSuffix)

	// 0. Ignore LaraGal desktop suite repository itself
	if strings.EqualFold(name, "laragal") || fileExists(filepath.Join(cleanDir, "wails.json")) {
		return DetectedProject{
			Name:       name,
			Path:       cleanDir,
			DocRoot:    cleanDir,
			Type:       TypeNonWeb,
			TypeLabel:  "ط؛ظٹط± ظˆظٹط¨ / ظ…ظ„ظپط§طھ",
			PHPVersion: "",
			PHPPort:    0,
			IsWeb:      false,
			Domain:     "",
		}
	}

	// 1. Direct root check
	rootResult := detectSingleDir(cleanDir, defaultPHP, domainSuffix)
	if rootResult.IsWeb {
		rootResult.Database = DetectProjectDatabase(cleanDir, name)
		return rootResult
	}

	// 2. Subdirectory check for multi-tier projects and monorepos
	webSubDirs := []string{
		"backend",
		"services",
		"server",
		"api",
		"web",
		"frontend",
		"client",
		"ui",
		"site",
		"apps",
		"admin",
		"app",
	}

	for _, sub := range webSubDirs {
		subPath := filepath.Join(cleanDir, sub)
		if !dirExists(subPath) {
			continue
		}

		subResult := detectSingleDir(subPath, defaultPHP, domainSuffix)
		if subResult.IsWeb {
			return DetectedProject{
				Name:        name,
				Path:        cleanDir,
				DocRoot:     subResult.DocRoot,
				Type:        subResult.Type,
				TypeLabel:   fmt.Sprintf("%s (%s)", subResult.TypeLabel, sub),
				PHPVersion:  subResult.PHPVersion,
				PHPPort:     subResult.PHPPort,
				ProxyPort:   subResult.ProxyPort,
				IsWeb:       true,
				Domain:      domain,
				Database:    DetectProjectDatabase(cleanDir, name),
			}
		}

		// Check one level deeper inside container folders like apps/ or services/
		if sub == "apps" || sub == "services" {
			subEntries, err := os.ReadDir(subPath)
			if err == nil {
				for _, se := range subEntries {
					if se.IsDir() {
						nestedPath := filepath.Join(subPath, se.Name())
						nestedResult := detectSingleDir(nestedPath, defaultPHP, domainSuffix)
						if nestedResult.IsWeb {
							return DetectedProject{
								Name:        name,
								Path:        cleanDir,
								DocRoot:     nestedResult.DocRoot,
								Type:        nestedResult.Type,
								TypeLabel:   fmt.Sprintf("%s (%s/%s)", nestedResult.TypeLabel, sub, se.Name()),
								PHPVersion:  nestedResult.PHPVersion,
								PHPPort:     nestedResult.PHPPort,
								ProxyPort:   nestedResult.ProxyPort,
								IsWeb:       true,
								Domain:      domain,
							}
						}
					}
				}
			}
		}
	}

	// 3. Genuine non-web folder
	return rootResult
}
