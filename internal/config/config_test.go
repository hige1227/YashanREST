package config

import (
	"os"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	cfg := Load()
	if cfg.DBHost != "127.0.0.1" {
		t.Errorf("expected default host 127.0.0.1, got %s", cfg.DBHost)
	}
	if cfg.DBPort != 1688 {
		t.Errorf("expected default port 1688, got %d", cfg.DBPort)
	}
	if cfg.MaxOpenConns != 50 {
		t.Errorf("expected default max open conns 50, got %d", cfg.MaxOpenConns)
	}
	if cfg.ServerPort != 8080 {
		t.Errorf("expected default server port 8080, got %d", cfg.ServerPort)
	}
}

func TestLoadFromEnv(t *testing.T) {
	os.Setenv("YASDB_HOST", "10.0.0.1")
	os.Setenv("YASDB_PORT", "3306")
	os.Setenv("YASDB_USER", "admin")
	os.Setenv("YASDB_PASSWORD", "secret")
	os.Setenv("SERVER_PORT", "9090")
	defer func() {
		os.Unsetenv("YASDB_HOST")
		os.Unsetenv("YASDB_PORT")
		os.Unsetenv("YASDB_USER")
		os.Unsetenv("YASDB_PASSWORD")
		os.Unsetenv("SERVER_PORT")
	}()

	cfg := Load()
	if cfg.DBHost != "10.0.0.1" {
		t.Errorf("expected host from env, got %s", cfg.DBHost)
	}
	if cfg.DBPort != 3306 {
		t.Errorf("expected port from env, got %d", cfg.DBPort)
	}
	if cfg.DBUser != "admin" {
		t.Errorf("expected user from env, got %s", cfg.DBUser)
	}
	if cfg.DBPassword != "secret" {
		t.Errorf("expected password from env, got %s", cfg.DBPassword)
	}
	if cfg.ServerPort != 9090 {
		t.Errorf("expected server port from env, got %d", cfg.ServerPort)
	}
}

func TestDSN(t *testing.T) {
	cfg := Config{
		DBUser:     "sys",
		DBPassword: "pass",
		DBHost:     "127.0.0.1",
		DBPort:     1688,
	}
	expected := "DRIVER={YashanDB};SERVER=127.0.0.1;PORT=1688;UID=sys;PWD=pass"
	if got := cfg.DSN(); got != expected {
		t.Errorf("expected DSN %q, got %q", expected, got)
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{
			name: "valid config",
			cfg: Config{
				DBHost:     "127.0.0.1",
				DBPort:     1688,
				DBUser:     "sys",
				DBPassword: "secret",
			},
			wantErr: false,
		},
		{
			name: "missing host",
			cfg: Config{
				DBPort:     1688,
				DBUser:     "sys",
				DBPassword: "secret",
			},
			wantErr: true,
		},
		{
			name: "missing password",
			cfg: Config{
				DBHost: "127.0.0.1",
				DBPort: 1688,
				DBUser: "sys",
			},
			wantErr: true,
		},
		{
			name: "invalid port",
			cfg: Config{
				DBHost:     "127.0.0.1",
				DBPort:     -1,
				DBUser:     "sys",
				DBPassword: "secret",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoadEnvFile(t *testing.T) {
	// Create a temp .env file
	f, err := os.CreateTemp("", ".env-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())

	content := "# comment\nTEST_KEY_1=value1\n\nTEST_KEY_2=value2\n"
	f.WriteString(content)
	f.Close()

	// Clear any existing values
	os.Unsetenv("TEST_KEY_1")
	os.Unsetenv("TEST_KEY_2")
	defer func() {
		os.Unsetenv("TEST_KEY_1")
		os.Unsetenv("TEST_KEY_2")
	}()

	err = LoadEnvFile(f.Name())
	if err != nil {
		t.Fatalf("LoadEnvFile failed: %v", err)
	}

	if v := os.Getenv("TEST_KEY_1"); v != "value1" {
		t.Errorf("expected TEST_KEY_1=value1, got %s", v)
	}
	if v := os.Getenv("TEST_KEY_2"); v != "value2" {
		t.Errorf("expected TEST_KEY_2=value2, got %s", v)
	}
}

func TestLoadEnvFileMissing(t *testing.T) {
	err := LoadEnvFile("/nonexistent/.env")
	if err == nil {
		t.Error("expected error for missing .env file")
	}
}
