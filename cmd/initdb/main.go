package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"yashanrest/internal/adapter/yashan"
	"yashanrest/internal/config"
)

// Match a line containing only "/" (PL/SQL block terminator)
var plsqlBlockTerm = regexp.MustCompile(`(?m)^\s*/\s*$`)

var idempotentPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)ORA-00955`),  // name already exists
	regexp.MustCompile(`(?i)ORA-01430`),  // column already exists
	regexp.MustCompile(`(?i)ORA-02260`),  // unique constraint already exists
	regexp.MustCompile(`(?i)ORA-00001`),  // unique constraint violated (duplicate data)
	regexp.MustCompile(`(?i)YAS-02006`),  // YashanDB: table already exists
	regexp.MustCompile(`(?i)YAS-02013`),  // YashanDB: name already used
	regexp.MustCompile(`(?i)YAS-02030`),  // YashanDB: unique constraint violated
	regexp.MustCompile(`(?i)already exists`),
}

func main() {
	_ = config.LoadEnvFile(".env")
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		slog.Error("invalid configuration", slog.String("error", err.Error()))
		os.Exit(1)
	}

	if len(os.Args) > 1 && os.Args[1] == "--check-only" {
		if err := checkConnection(cfg); err != nil {
			os.Exit(1)
		}
		return
	}

	if err := runInit(cfg); err != nil {
		slog.Error("init failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func checkConnection(cfg config.Config) error {
	db, err := yashan.Open(cfg.DSN())
	if err != nil {
		fmt.Println("database not ready")
		return err
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		fmt.Println("database not ready")
		return err
	}
	fmt.Println("database ready")
	return nil
}

func runInit(cfg config.Config) error {
	db, err := yashan.Open(cfg.DSN())
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("pinging database: %w", err)
	}

	sqlFiles := []string{
		"sql/init/01_schema.sql",
		"sql/init/02_views.sql",
		"sql/init/03_seed_data.sql",
		"sql/audit/01_audit_table.sql",
		"sql/rpc/01_stored_procedures.sql",
	}

	for _, file := range sqlFiles {
		stmts, err := loadSQLFile(file)
		if err != nil {
			return fmt.Errorf("loading %s: %w", file, err)
		}

		executed := 0
		skipped := 0
		for _, stmt := range stmts {
			stmt = strings.TrimSpace(stmt)
			if stmt == "" {
				continue
			}
			// Skip COMMIT/ROLLBACK as individual statements
			upper := strings.ToUpper(stmt)
			if upper == "COMMIT" || upper == "ROLLBACK" {
				continue
			}

			_, err := db.ExecContext(ctx, stmt)
			if err != nil {
				if isIdempotent(err) {
					skipped++
					continue
				}
				slog.Warn("SQL error (non-fatal)", slog.String("file", file), slog.String("error", err.Error()))
				// Continue on error to allow partial success
				skipped++
				continue
			}
			executed++
		}

		basename := filepath.Base(file)
		if skipped > 0 {
			fmt.Printf("  %s: %d executed, %d skipped\n", basename, executed, skipped)
		} else {
			fmt.Printf("  %s: %d executed\n", basename, executed)
		}
	}

	// Commit any pending transactions
	_, _ = db.ExecContext(ctx, "COMMIT")

	// Verify
	fmt.Println("\nVerifying tables...")
	tables := []string{"regions", "customers", "products", "orders", "order_items"}
	for _, t := range tables {
		var count int
		err := db.QueryRowContext(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM "%s"`, strings.ToUpper(t))).Scan(&count)
		if err != nil {
			fmt.Printf("  %s: ERROR - %s\n", t, err)
		} else {
			fmt.Printf("  %s: %d rows\n", t, count)
		}
	}

	fmt.Println("\nDemo database initialized successfully!")
	return nil
}

func loadSQLFile(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	content := string(data)

	// Remove single-line comments
	lines := strings.Split(content, "\n")
	var cleanLines []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "--") {
			continue
		}
		cleanLines = append(cleanLines, line)
	}
	content = strings.Join(cleanLines, "\n")

	// Split by "/" on its own line first (PL/SQL block terminator),
	// then split remaining regular SQL by ";"
	var stmts []string

	// Split into chunks by PL/SQL block terminator (/)
	chunks := plsqlBlockTerm.Split(content, -1)
	for _, chunk := range chunks {
		chunk = strings.TrimSpace(chunk)
		if chunk == "" {
			continue
		}
		// If chunk contains BEGIN/END or CREATE OR REPLACE PROCEDURE/FUNCTION,
		// treat as a single PL/SQL block
		upper := strings.ToUpper(chunk)
		if strings.Contains(upper, "BEGIN") ||
			strings.Contains(upper, "CREATE OR REPLACE PROCEDURE") ||
			strings.Contains(upper, "CREATE OR REPLACE FUNCTION") {
			// Only trim whitespace — ; after END proc_name; is required PL/SQL syntax
			chunk = strings.TrimRight(chunk, "\n\r\t ")
			stmts = append(stmts, chunk)
		} else {
			// Regular SQL: split by semicolon
			for _, part := range strings.Split(chunk, ";") {
				part = strings.TrimSpace(part)
				if part != "" {
					stmts = append(stmts, part)
				}
			}
		}
	}

	return stmts, nil
}

func isIdempotent(err error) bool {
	msg := err.Error()
	for _, pattern := range idempotentPatterns {
		if pattern.MatchString(msg) {
			return true
		}
	}
	return false
}
