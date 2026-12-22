package config

import (
	"strings"
	"testing"
)

// TestLoadRejectsInvalidIntegers verifica que valores no enteros o no positivos
// en BCRYPT_COST / ADMIN_JWT_EXPIRES_MINUTES impiden un arranque seguro.
func TestLoadRejectsInvalidIntegers(t *testing.T) {
	tests := []struct {
		name      string
		key       string
		value     string
		wantInErr string
	}{
		{name: "bcrypt no entero", key: "BCRYPT_COST", value: "abc", wantInErr: "BCRYPT_COST"},
		{name: "bcrypt cero", key: "BCRYPT_COST", value: "0", wantInErr: "BCRYPT_COST"},
		{name: "bcrypt negativo", key: "BCRYPT_COST", value: "-1", wantInErr: "BCRYPT_COST"},
		{name: "jwt expires no entero", key: "ADMIN_JWT_EXPIRES_MINUTES", value: "x", wantInErr: "ADMIN_JWT_EXPIRES_MINUTES"},
		{name: "jwt expires cero", key: "ADMIN_JWT_EXPIRES_MINUTES", value: "0", wantInErr: "ADMIN_JWT_EXPIRES_MINUTES"},
		{name: "jwt expires negativo", key: "ADMIN_JWT_EXPIRES_MINUTES", value: "-5", wantInErr: "ADMIN_JWT_EXPIRES_MINUTES"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(tc.key, tc.value)

			cfg, err := Load()
			if err == nil {
				t.Fatalf("Load() debía fallar con %s=%q, pero no devolvió error (cfg=%+v)", tc.key, tc.value, cfg)
			}
			if !strings.Contains(err.Error(), tc.wantInErr) {
				t.Errorf("el error debía mencionar %q, se obtuvo: %v", tc.wantInErr, err)
			}
		})
	}
}
