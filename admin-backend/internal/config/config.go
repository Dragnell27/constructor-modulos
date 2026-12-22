// Package config carga la configuración del backend desde variables de
// entorno. Ningún valor sensible (secretos, contraseñas) se embebe en el
// código: todo proviene del entorno.
package config

import (
	"encoding/base64"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// defaultCountries es la lista de países que se usa si COUNTRIES no está
// definida. Los países delimitan el alcance de permisos y de los módulos
// multi-país (cada país puede tener su propia conexión de datos).
const defaultCountries = "co"

// Config agrupa toda la configuración del admin-backend.
type Config struct {
	// Servidor HTTP
	Port              string
	CORSAllowedOrigin string

	// Base de datos (PostgreSQL)
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	// JWT de sesión del admin
	AdminJWTSecret         string
	AdminJWTExpiresMinutes int

	// Clave de cifrado en reposo del constructor de módulos (module-builder).
	// Proviene de MODULE_SECRETS_KEY (base64 de 32 bytes = AES-256) y se expone
	// ya decodificada para que internal/secrets la use directamente. Es
	// OPCIONAL en la carga: si está ausente, ModuleSecretsKey queda nil y la
	// feature module-builder no puede cifrar/descifrar (quien la necesite debe
	// comprobarlo). Se decidió opcional para no romper arranques ni tests
	// existentes que no definen la variable; cuando está presente, se valida
	// que sea base64 válido de exactamente 32 bytes (ver validate).
	ModuleSecretsKey []byte

	// Hashing de contraseñas
	BcryptCost int

	// Seed del administrador inicial
	SeedAdminUsername string
	SeedAdminPassword string
	SeedAdminRole     string

	// Países habilitados (códigos en minúsculas, p. ej. co, mx, pe) y país por
	// defecto de cada petición. Se configuran con COUNTRIES y DEFAULT_COUNTRY.
	Countries      []string
	DefaultCountry string
}

// Load lee la configuración desde variables de entorno, aplica valores por
// defecto no sensibles y valida las invariantes de arranque. Devuelve un error
// si DEFAULT_COUNTRY no pertenece a COUNTRIES o si alguna variable con formato
// inválido impide un arranque seguro.
func Load() (*Config, error) {
	// En desarrollo local el binario puede leer un archivo .env del
	// admin-backend para no tener que exportar las variables a mano. Las
	// variables ya presentes en el entorno del proceso tienen prioridad sobre
	// el archivo. En contenedores no suele existir el .env y la configuración
	// llega por el entorno (docker-compose), por lo que esto es un no-op.
	loadDotEnvIfPresent()

	cfg := &Config{
		Port:              getEnvDefault("PORT", "8081"),
		CORSAllowedOrigin: getEnvDefault("CORS_ALLOWED_ORIGIN", "http://localhost:3000"),

		DBHost:     getEnvDefault("DB_HOST", "localhost"),
		DBPort:     getEnvDefault("DB_PORT", "5432"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
		DBSSLMode:  getEnvDefault("DB_SSLMODE", "disable"),

		AdminJWTSecret: os.Getenv("ADMIN_JWT_SECRET"),

		SeedAdminUsername: getEnvDefault("SEED_ADMIN_USERNAME", "admin"),
		SeedAdminPassword: os.Getenv("SEED_ADMIN_PASSWORD"),
		SeedAdminRole:     getEnvDefault("SEED_ADMIN_ROLE", "admin"),

		Countries: parseCountries(getEnvDefault("COUNTRIES", defaultCountries)),
	}
	cfg.DefaultCountry = strings.ToLower(strings.TrimSpace(os.Getenv("DEFAULT_COUNTRY")))
	if cfg.DefaultCountry == "" && len(cfg.Countries) > 0 {
		cfg.DefaultCountry = cfg.Countries[0]
	}

	// Clave de cifrado de module-builder (opcional). Si está presente, debe ser
	// base64 válido de exactamente 32 bytes; si está ausente, se deja nil.
	moduleKey, err := decodeModuleSecretsKey(os.Getenv("MODULE_SECRETS_KEY"))
	if err != nil {
		return nil, err
	}
	cfg.ModuleSecretsKey = moduleKey

	// Enteros con valores por defecto no sensibles.
	expiresMinutes, err := getEnvInt("ADMIN_JWT_EXPIRES_MINUTES", 480)
	if err != nil {
		return nil, err
	}
	cfg.AdminJWTExpiresMinutes = expiresMinutes

	bcryptCost, err := getEnvInt("BCRYPT_COST", 12)
	if err != nil {
		return nil, err
	}
	cfg.BcryptCost = bcryptCost

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// validate comprueba las invariantes de arranque.
func (c *Config) validate() error {
	if len(c.Countries) == 0 {
		return fmt.Errorf("COUNTRIES debe contener al menos un código de país")
	}
	if !c.isConfiguredCountry(c.DefaultCountry) {
		return fmt.Errorf("DEFAULT_COUNTRY %q debe ser uno de %v", c.DefaultCountry, c.Countries)
	}
	if c.BcryptCost <= 0 {
		return fmt.Errorf("BCRYPT_COST debe ser un entero positivo, se obtuvo %d", c.BcryptCost)
	}
	if c.AdminJWTExpiresMinutes <= 0 {
		return fmt.Errorf("ADMIN_JWT_EXPIRES_MINUTES debe ser un entero positivo, se obtuvo %d", c.AdminJWTExpiresMinutes)
	}
	return nil
}

// ConfiguredCountries devuelve la lista de países habilitados, en el orden de
// COUNTRIES. Es la que el frontend usa para poblar el selector de país.
func (c *Config) ConfiguredCountries() []string {
	out := make([]string, len(c.Countries))
	copy(out, c.Countries)
	return out
}

// isConfiguredCountry indica si el país pertenece a la lista habilitada.
func (c *Config) isConfiguredCountry(country string) bool {
	for _, cc := range c.Countries {
		if cc == country {
			return true
		}
	}
	return false
}

// parseCountries convierte "co, MX,pe" en ["co","mx","pe"], sin vacíos ni
// duplicados.
func parseCountries(raw string) []string {
	seen := map[string]struct{}{}
	out := []string{}
	for _, part := range strings.Split(raw, ",") {
		cc := strings.ToLower(strings.TrimSpace(part))
		if cc == "" {
			continue
		}
		if _, ok := seen[cc]; ok {
			continue
		}
		seen[cc] = struct{}{}
		out = append(out, cc)
	}
	return out
}

// getEnvDefault devuelve el valor de la variable o el valor por defecto si está
// vacía o ausente.
func getEnvDefault(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

// decodeModuleSecretsKey interpreta el valor crudo de MODULE_SECRETS_KEY. Si
// está vacío o ausente devuelve (nil, nil): la clave es opcional y su ausencia
// no impide el arranque (la feature module-builder la exigirá cuando se use).
// Si está presente, debe ser base64 (estándar) de EXACTAMENTE 32 bytes
// (AES-256); en caso contrario devuelve un error de arranque claro. No incluye
// el valor de la clave en el mensaje de error.
func decodeModuleSecretsKey(raw string) ([]byte, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	key, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return nil, fmt.Errorf("MODULE_SECRETS_KEY debe ser base64 válido: %w", err)
	}
	if len(key) != 32 {
		return nil, fmt.Errorf("MODULE_SECRETS_KEY debe decodificar a 32 bytes (AES-256), se obtuvieron %d", len(key))
	}
	return key, nil
}

// getEnvInt lee una variable entera, aplicando un valor por defecto si está
// ausente y devolviendo error si el valor presente no es un entero válido.
func getEnvInt(key string, def int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return def, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s debe ser un entero válido: %w", key, err)
	}
	return v, nil
}
