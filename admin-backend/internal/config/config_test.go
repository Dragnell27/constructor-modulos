package config

import (
	"reflect"
	"strings"
	"testing"
)

// TestLoadDefaultsToSingleCountry verifica que, sin COUNTRIES ni
// DEFAULT_COUNTRY, se habilita un único país por defecto.
func TestLoadDefaultsToSingleCountry(t *testing.T) {
	t.Setenv("COUNTRIES", "")
	t.Setenv("DEFAULT_COUNTRY", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() devolvió error inesperado: %v", err)
	}
	if want := []string{"co"}; !reflect.DeepEqual(cfg.Countries, want) {
		t.Errorf("Countries = %v, se esperaba %v", cfg.Countries, want)
	}
	if cfg.DefaultCountry != "co" {
		t.Errorf("DefaultCountry = %q, se esperaba %q", cfg.DefaultCountry, "co")
	}
}

// TestLoadParsesCountries verifica que COUNTRIES se normaliza: minúsculas, sin
// espacios, sin vacíos ni duplicados, conservando el orden.
func TestLoadParsesCountries(t *testing.T) {
	t.Setenv("COUNTRIES", " CO, mx,,pe ,co ")
	t.Setenv("DEFAULT_COUNTRY", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() devolvió error inesperado: %v", err)
	}
	if want := []string{"co", "mx", "pe"}; !reflect.DeepEqual(cfg.ConfiguredCountries(), want) {
		t.Errorf("ConfiguredCountries() = %v, se esperaba %v", cfg.ConfiguredCountries(), want)
	}
	if cfg.DefaultCountry != "co" {
		t.Errorf("DefaultCountry = %q, se esperaba el primero de la lista", cfg.DefaultCountry)
	}
}

// TestLoadNormalizesDefaultCountry verifica que DEFAULT_COUNTRY se normaliza.
func TestLoadNormalizesDefaultCountry(t *testing.T) {
	t.Setenv("COUNTRIES", "co,mx")
	t.Setenv("DEFAULT_COUNTRY", "  MX ")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() devolvió error inesperado: %v", err)
	}
	if cfg.DefaultCountry != "mx" {
		t.Errorf("DefaultCountry = %q, se esperaba %q", cfg.DefaultCountry, "mx")
	}
}

// TestLoadRejectsDefaultCountryOutsideList verifica que un país por defecto que
// no está en COUNTRIES impide el arranque.
func TestLoadRejectsDefaultCountryOutsideList(t *testing.T) {
	t.Setenv("COUNTRIES", "co,mx")
	t.Setenv("DEFAULT_COUNTRY", "ar")

	cfg, err := Load()
	if err == nil {
		t.Fatalf("Load() debía fallar con DEFAULT_COUNTRY fuera de la lista (cfg=%+v)", cfg)
	}
	if !strings.Contains(err.Error(), "DEFAULT_COUNTRY") {
		t.Errorf("el error debía mencionar DEFAULT_COUNTRY, se obtuvo: %v", err)
	}
}

// TestLoadRejectsEmptyCountryList verifica que una lista sin códigos válidos
// impide el arranque.
func TestLoadRejectsEmptyCountryList(t *testing.T) {
	t.Setenv("COUNTRIES", " , ,")
	t.Setenv("DEFAULT_COUNTRY", "")

	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "COUNTRIES") {
		t.Fatalf("Load() debía fallar mencionando COUNTRIES, se obtuvo: %v", err)
	}
}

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
