package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/laragal/laragal/internal/services/caddy"
	"github.com/laragal/laragal/internal/services/mysql"
)

type ProjectDiagnostics struct {
	ProjectPath    string   `json:"project_path"`
	Domain         string   `json:"domain"`
	ProjectType    string   `json:"project_type"`
	PHPVersion     string   `json:"php_version"`
	PHPPort        int      `json:"php_port"`
	ProxyPort      int      `json:"proxy_port"`
	DocRoot        string   `json:"doc_root"`
	DocRootExists  bool     `json:"doc_root_exists"`
	HasIndexFile   bool     `json:"has_index_file"`
	IndexFile      string   `json:"index_file,omitempty"`
	HasEnvFile     bool     `json:"has_env_file"`
	HasVendorDir   bool     `json:"has_vendor_dir"`
	HasNodeModules bool     `json:"has_node_modules"`
	IsPortActive   bool     `json:"is_port_active"`
	Status         string   `json:"status"` // "healthy", "warning", "error"
	Issues         []string `json:"issues"`
	Suggestions    []string `json:"suggestions"`
}

// ScanProjectDatabases searches for preexisting schemas (.sql) and local MySQL databases for the given project
func (a *App) ScanProjectDatabases(projectPath string) ([]mysql.DiscoveredDatabase, error) {
	return mysql.ScanAllDatabases(projectPath)
}

// ImportProjectDatabase imports a discovered schema or legacy database and syncs the project's .env
func (a *App) ImportProjectDatabase(projectPath string, candidate mysql.DiscoveredDatabase) (bool, error) {
	err := mysql.ImportDiscoveredDatabase(projectPath, candidate)
	if err != nil {
		return false, err
	}
	return true, nil
}

// DiagnoseProject analyzes a project configuration, checks disk files, ports, and env
func (a *App) DiagnoseProject(projectPath string) ProjectDiagnostics {
	cleanPath := filepath.Clean(projectPath)
	pName := filepath.Base(cleanPath)

	var matchedSite *caddy.SiteDef
	for i := range a.sites {
		if filepath.Clean(a.sites[i].Path) == cleanPath || filepath.Clean(a.sites[i].RootPath) == cleanPath || a.sites[i].Name == pName {
			matchedSite = &a.sites[i]
			break
		}
	}

	pType := "php"
	domain := pName + a.cfg.DomainSuffix
	docRoot := cleanPath
	phpPort := 9083
	phpVer := a.cfg.DefaultPHP
	proxyPort := 0

	if matchedSite != nil {
		pType = matchedSite.ProjectType
		domain = matchedSite.Domain
		docRoot = filepath.Clean(matchedSite.RootPath)
		phpPort = matchedSite.PHPPort
		phpVer = matchedSite.PHPVersion
		proxyPort = matchedSite.ProxyPort
	}

	diag := ProjectDiagnostics{
		ProjectPath: filepath.ToSlash(cleanPath),
		Domain:      domain,
		ProjectType: pType,
		PHPVersion:  phpVer,
		PHPPort:     phpPort,
		ProxyPort:   proxyPort,
		DocRoot:     filepath.ToSlash(docRoot),
		Status:      "healthy",
		Issues:      make([]string, 0),
		Suggestions: make([]string, 0),
	}

	// 1. Check Document Root
	if _, err := os.Stat(docRoot); err == nil {
		diag.DocRootExists = true
	} else {
		diag.DocRootExists = false
		diag.Status = "error"
		diag.Issues = append(diag.Issues, fmt.Sprintf("مجلد الويب المحدد (%s) غير موجود على القرص.", filepath.Base(docRoot)))
		diag.Suggestions = append(diag.Suggestions, "يرجى تعديل مجلد الويب واختيار المسار الصحيح للمشروع (مثل public أو dist).")
	}

	// Check index file in docRoot
	indexCandidates := []string{"index.php", "index.html", "index.htm"}
	for _, idx := range indexCandidates {
		if fileExists(filepath.Join(docRoot, idx)) {
			diag.HasIndexFile = true
			diag.IndexFile = idx
			break
		}
	}
	if !diag.HasIndexFile && pType != "go" && pType != "rust" && pType != "dotnet" && pType != "python" {
		diag.Status = "warning"
		diag.Issues = append(diag.Issues, "لم يتم العثور على ملف بداية (index.php أو index.html) داخل مجلد الويب.")
		diag.Suggestions = append(diag.Suggestions, "تأكد من اختيار المجلد الفرعي الذي يحتوي على ملف التشغيل (مثل مجلد public).")
	}

	// 2. Check PHP projects (.env, vendor, fastcgi)
	if pType == "laravel" || pType == "wordpress" || pType == "php" {
		envPath := filepath.Join(cleanPath, ".env")
		if fileExists(envPath) {
			diag.HasEnvFile = true
		} else {
			diag.HasEnvFile = false
			if pType == "laravel" {
				diag.Status = "warning"
				diag.Issues = append(diag.Issues, "ملف إعدادات البيئة (.env) غير موجود.")
				if fileExists(filepath.Join(cleanPath, ".env.example")) {
					diag.Suggestions = append(diag.Suggestions, "يمكنك إنشاء ملف .env تلقائياً بنقرة واحدة من زر «إنشاء .env».")
				} else {
					diag.Suggestions = append(diag.Suggestions, "قم بإنشاء ملف .env وضبط مفتاح التطبيق وقاعدة البيانات.")
				}
			}
		}

		vendorPath := filepath.Join(cleanPath, "vendor", "autoload.php")
		if fileExists(vendorPath) {
			diag.HasVendorDir = true
		} else {
			diag.HasVendorDir = false
			if fileExists(filepath.Join(cleanPath, "composer.json")) {
				diag.Status = "warning"
				diag.Issues = append(diag.Issues, "حزم وتبعية المشروع غير مثبتة (vendor/autoload.php مفقود).")
				diag.Suggestions = append(diag.Suggestions, "يرجى تشغيل أمر «composer install» في مجلد المشروع لتثبيت التبعيات.")
			}
		}

		if phpPort > 0 {
			if a.IsPortListening(phpPort) {
				diag.IsPortActive = true
			} else {
				diag.IsPortActive = false
				diag.Status = "error"
				diag.Issues = append(diag.Issues, fmt.Sprintf("خادم PHP FastCGI غير متصل على المنفذ :%d.", phpPort))
				diag.Suggestions = append(diag.Suggestions, "تأكد من تشغيل خدمة PHP أو اختيار إصدار PHP متوفر على جهازك.")
			}
		}
	}

	// 3. Check Proxy projects (Go, Rust, .NET, Python, Node)
	if proxyPort > 0 {
		if a.IsPortListening(proxyPort) {
			diag.IsPortActive = true
		} else {
			diag.IsPortActive = false
			if diag.Status != "error" {
				diag.Status = "warning"
			}
			diag.Issues = append(diag.Issues, fmt.Sprintf("خادم التطبيق غير مشغل على المنفذ :%d.", proxyPort))
			diag.Suggestions = append(diag.Suggestions, "اضغط على زر «تشغيل التطبيق» في بطاقة المشروع لتشغيل خادم التطبيق الداخلي.")
		}
	}

	// 4. Node projects (node_modules)
	if pType == "node" {
		if dirExists(filepath.Join(cleanPath, "node_modules")) {
			diag.HasNodeModules = true
		} else if fileExists(filepath.Join(cleanPath, "package.json")) {
			diag.HasNodeModules = false
			diag.Status = "warning"
			diag.Issues = append(diag.Issues, "مجلد الحزم node_modules غير موجود.")
			diag.Suggestions = append(diag.Suggestions, "قم بتشغيل أمر «npm install» أو بناء المشروع «npm run build».")
		}
	}

	return diag
}

// FixProjectEnv creates .env from .env.example if missing
func (a *App) FixProjectEnv(projectPath string) (bool, error) {
	cleanPath := filepath.Clean(projectPath)
	envPath := filepath.Join(cleanPath, ".env")
	examplePath := filepath.Join(cleanPath, ".env.example")

	if fileExists(envPath) {
		return true, nil
	}

	if !fileExists(examplePath) {
		return false, fmt.Errorf("ملف .env.example غير موجود في المجلد")
	}

	data, err := os.ReadFile(examplePath)
	if err != nil {
		return false, err
	}

	if err := os.WriteFile(envPath, data, 0644); err != nil {
		return false, err
	}

	return true, nil
}
