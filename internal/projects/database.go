package projects

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var sqliteCreateTableRegex = regexp.MustCompile(`(?i)CREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?[\x60\"\'\[]?([a-zA-Z0-9_]+)`)

// DetectProjectDatabase inspects .env, database/ folder, and sqlite files to determine DB type and health
func DetectProjectDatabase(projectDir string, projectName string) ProjectDatabaseInfo {
	cleanDir := filepath.Clean(projectDir)

	// 1. Locate .env or .env.example
	envPath := filepath.Join(cleanDir, ".env")
	if !fileExists(envPath) {
		if fileExists(filepath.Join(cleanDir, "backend", ".env")) {
			envPath = filepath.Join(cleanDir, "backend", ".env")
		} else if fileExists(filepath.Join(cleanDir, ".env.example")) {
			envPath = filepath.Join(cleanDir, ".env.example")
		}
	}

	dbConn := ""
	dbName := ""
	if fileExists(envPath) {
		if data, err := os.ReadFile(envPath); err == nil {
			for _, line := range strings.Split(string(data), "\n") {
				line = strings.TrimSpace(line)
				if strings.HasPrefix(line, "DB_CONNECTION=") {
					dbConn = strings.ToLower(strings.Trim(strings.TrimPrefix(line, "DB_CONNECTION="), `"' `))
				} else if strings.HasPrefix(line, "DB_DATABASE=") {
					dbName = strings.Trim(strings.TrimPrefix(line, "DB_DATABASE="), `"' `)
				}
			}
		}
	}

	isLaravel := fileExists(filepath.Join(cleanDir, "artisan")) || fileExists(filepath.Join(cleanDir, "backend", "artisan"))

	// 2. Identify candidate SQLite database file
	sqliteCandidate := filepath.Join(cleanDir, "database", "database.sqlite")
	if !fileExists(sqliteCandidate) && fileExists(filepath.Join(cleanDir, "backend", "database", "database.sqlite")) {
		sqliteCandidate = filepath.Join(cleanDir, "backend", "database", "database.sqlite")
	} else if !fileExists(sqliteCandidate) && dbName != "" && (strings.HasSuffix(strings.ToLower(dbName), ".sqlite") || strings.HasSuffix(strings.ToLower(dbName), ".db")) {
		if filepath.IsAbs(dbName) {
			sqliteCandidate = dbName
		} else {
			sqliteCandidate = filepath.Join(cleanDir, dbName)
		}
	}

	// 3. Check SQLite
	if dbConn == "sqlite" || fileExists(sqliteCandidate) || (isLaravel && dbConn == "") {
		info, err := os.Stat(sqliteCandidate)
		if err == nil && !info.IsDir() {
			sz := info.Size()
			if sz == 0 {
				return ProjectDatabaseInfo{
					Type:           "sqlite",
					Name:           filepath.Base(sqliteCandidate),
					Path:           sqliteCandidate,
					Status:         "needs_migration",
					TablesCount:    0,
					NeedsMigration: true,
					Description:    "قاعدة بيانات SQLite فارغة (اضغط لتفعيل الهجرة وإنشاء الجداول)",
				}
			}

			tablesCount := 0
			hasMigrations := false
			if data, rErr := os.ReadFile(sqliteCandidate); rErr == nil {
				matches := sqliteCreateTableRegex.FindAllSubmatch(data, -1)
				seen := make(map[string]bool)
				for _, m := range matches {
					if len(m) > 1 {
						tName := strings.ToLower(string(m[1]))
						if !strings.HasPrefix(tName, "sqlite_") && !seen[tName] {
							seen[tName] = true
							if tName == "migrations" {
								hasMigrations = true
							}
						}
					}
				}
				tablesCount = len(seen)
			}

			if tablesCount == 0 || !hasMigrations {
				return ProjectDatabaseInfo{
					Type:           "sqlite",
					Name:           filepath.Base(sqliteCandidate),
					Path:           sqliteCandidate,
					Status:         "needs_migration",
					TablesCount:    tablesCount,
					NeedsMigration: true,
					Description:    fmt.Sprintf("قاعدة بيانات SQLite غير مهجرة (%d جدول، يرجى تشغيل migrate)", tablesCount),
				}
			}

			return ProjectDatabaseInfo{
				Type:           "sqlite",
				Name:           filepath.Base(sqliteCandidate),
				Path:           sqliteCandidate,
				Status:         "ready",
				TablesCount:    tablesCount,
				NeedsMigration: false,
				Description:    fmt.Sprintf("قاعدة بيانات SQLite جاهزة (%d جدول)", tablesCount),
			}
		}

		if isLaravel || dbConn == "sqlite" {
			return ProjectDatabaseInfo{
				Type:           "sqlite",
				Name:           "database.sqlite",
				Path:           sqliteCandidate,
				Status:         "missing",
				TablesCount:    0,
				NeedsMigration: true,
				Description:    "قاعدة بيانات SQLite مفقودة (اضغط لتفعيل الهجرة وإنشاء الجداول)",
			}
		}
	}

	// 4. Check MySQL / MariaDB
	if dbConn == "mysql" || strings.Contains(dbConn, "mariadb") {
		targetDB := dbName
		if targetDB == "" {
			targetDB = NormalizeTargetDB(projectName)
		} else {
			targetDB = NormalizeTargetDB(targetDB)
		}
		return ProjectDatabaseInfo{
			Type:           "mysql",
			Name:           targetDB,
			Status:         "ready",
			TablesCount:    0,
			NeedsMigration: false,
			Description:    fmt.Sprintf("قاعدة بيانات MySQL: %s", targetDB),
		}
	}

	// 5. Check PostgreSQL
	if dbConn == "pgsql" || dbConn == "postgres" || strings.Contains(dbConn, "postgres") {
		return ProjectDatabaseInfo{
			Type:           "pgsql",
			Name:           dbName,
			Status:         "ready",
			Description:    fmt.Sprintf("قاعدة بيانات PostgreSQL: %s", dbName),
		}
	}

	return ProjectDatabaseInfo{
		Type:        "none",
		Status:      "none",
		Description: "",
	}
}

// NormalizeTargetDB cleans a project/database name into a valid SQL identifier
func NormalizeTargetDB(name string) string {
	clean := strings.TrimSpace(name)
	var sb strings.Builder
	for _, r := range clean {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			sb.WriteRune(r)
		} else {
			sb.WriteRune('_')
		}
	}
	res := strings.Trim(sb.String(), "_")
	for strings.Contains(res, "__") {
		res = strings.ReplaceAll(res, "__", "_")
	}
	if res == "" {
		return "laragal_db"
	}
	return res
}
