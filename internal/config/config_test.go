package config

import (
	"slices"
	"testing"
)

func setEnv(t *testing.T, env map[string]string) {
	t.Helper()
	for _, k := range []string{"PORT", "DATABASE_URL", "JWT_SECRET", "CORS_ALLOWED_ORIGINS", "TRUSTED_PROXIES"} {
		t.Setenv(k, env[k])
	}
}

func TestLoad(t *testing.T) {
	valid := map[string]string{
		"DATABASE_URL":         "postgres://db",
		"JWT_SECRET":           "secret",
		"CORS_ALLOWED_ORIGINS": "http://a.test, http://b.test,",
	}
	tests := []struct {
		name    string
		drop    string
		wantErr string
	}{
		{name: "valid"},
		{name: "no database url", drop: "DATABASE_URL", wantErr: "DATABASE_URL is required"},
		{name: "no jwt secret", drop: "JWT_SECRET", wantErr: "JWT_SECRET is required"},
		{name: "no cors origins", drop: "CORS_ALLOWED_ORIGINS", wantErr: "CORS_ALLOWED_ORIGINS is required"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := map[string]string{}
			for k, v := range valid {
				if k != tt.drop {
					env[k] = v
				}
			}
			setEnv(t, env)
			cfg, err := Load()
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("err = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Port != "8080" {
				t.Errorf("port = %q, want default 8080", cfg.Port)
			}
			if !slices.Equal(cfg.CORSAllowedOrigins, []string{"http://a.test", "http://b.test"}) {
				t.Errorf("origins = %q", cfg.CORSAllowedOrigins)
			}
			if cfg.TrustedProxies != nil {
				t.Errorf("trusted proxies = %q, want none", cfg.TrustedProxies)
			}
		})
	}
}
