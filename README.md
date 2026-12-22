# Constructor de módulos

**Pantallas de administración sobre tus bases de datos, sin programar.**

Un panel *low-code* para conectar bases de datos PostgreSQL y armar, desde un asistente visual, módulos de consulta y edición (listados, formularios, filtros y acciones) con permisos por rol y por país, auditoría y credenciales cifradas.

Pensado para equipos que hoy piden a desarrollo "una pantallita para ver y corregir esta tabla": con el constructor, un administrador la configura en minutos y queda disponible en el menú para quien tenga permiso.

## Funcionalidades

- **Plantillas de conexión**: datos de acceso a cada base de datos guardados una vez y reutilizados por varios módulos, con valores fijos y variables, cifrados con AES-256.
- **Asistente visual de módulos**:
  - Tablas, columnas visibles y uniones entre varias tablas.
  - Acciones de listar, buscar, crear, editar, eliminar y acciones personalizadas.
  - Condiciones y filtros con operadores (igual, distinto, mayor, menor, contiene, en lista…).
  - Catálogos y tablas auxiliares para llenar campos desde otra tabla, con buscador.
  - Reglas de unicidad antes de insertar y estrategias de llenado por campo.
- **Menú en árbol**: cada módulo se ubica en una ruta de carpetas (p. ej. `Empresa/Ventas/Norte`).
- **Roles y permisos**: matriz por recurso, acción y país; cada módulo genera sus propios permisos.
- **Multi-país**: los permisos se asignan por país y cada usuario ve solo los módulos habilitados para el país seleccionado.
- **Auditoría**: bitácora de todas las operaciones de escritura y de los fallos, con quién, qué, cuándo y resultado.
- **Usuarios**: alta con contraseña generada, roles múltiples y activación/desactivación.
- **Tema claro y oscuro**.

## Seguridad

- El frontend nunca habla con las bases de datos: todo pasa por el backend, que es el único ejecutor.
- Consultas siempre parametrizadas y validadas contra una lista blanca de tablas, columnas y operadores: nada del usuario se interpola en el SQL.
- Credenciales cifradas en reposo (AES-256-GCM) y nunca devueltas al navegador.
- Errores de conexión depurados antes de registrarlos, sin exponer usuarios, contraseñas ni direcciones.
- Sesión con JWT, contraseñas con bcrypt y permisos verificados en cada petición.

## Arquitectura

| Capa | Tecnología |
|---|---|
| Frontend | Next.js 15, React 19, TypeScript, Tailwind CSS, shadcn/ui, TanStack Query, React Hook Form + Zod |
| Backend | Go, Gin, GORM, migraciones con golang-migrate |
| Base de datos del panel | PostgreSQL 16 |
| Orígenes de datos | PostgreSQL (DynamoDB previsto) |
| Calidad | Pruebas en Go (incluidas pruebas basadas en propiedades), Vitest + Testing Library, ESLint, GitHub Actions |

```
admin-frontend (Next.js) ──▶ admin-backend (Go + Gin) ──▶ PostgreSQL del panel
                               ├─ modules       definiciones de módulos y validación
                               ├─ engine        ejecución segura contra el origen
                               ├─ connections   plantillas de conexión cifradas
                               ├─ auth / roles  sesión, permisos por país
                               └─ audit         bitácora
                                         │
                                         ▼
                               Bases de datos de origen (PostgreSQL)
```

El motor expone una interfaz común por tipo de origen: hoy está implementado PostgreSQL, y la arquitectura deja lista la incorporación de otros orígenes.

## Cómo levantarlo

### Con Docker

```bash
cp .env.example .env
# Completa en .env: ADMIN_JWT_SECRET, MODULE_SECRETS_KEY (openssl rand -base64 32),
# SEED_ADMIN_PASSWORD y los países (COUNTRIES, DEFAULT_COUNTRY).
docker compose up --build
docker compose run --rm admin-backend /app/seed   # crea el administrador inicial
```

Abre <http://localhost:3000> e inicia sesión con `SEED_ADMIN_USERNAME` / `SEED_ADMIN_PASSWORD`.

### En local

Requiere Go 1.26+, Node 20+ y PostgreSQL.

```bash
# Backend
cd admin-backend
cp .env.example .env      # ajusta la base de datos y las claves
go run ./cmd/api          # aplica las migraciones al arrancar
go run ./cmd/seed         # administrador inicial

# Frontend
cd admin-frontend
cp .env.example .env.local
npm install
npm run dev
```

### Pruebas

```bash
cd admin-backend && go test ./...
cd admin-frontend && npm test
```

## Variables principales

| Variable | Descripción |
|---|---|
| `ADMIN_JWT_SECRET` | Secreto para firmar la sesión (largo y aleatorio) |
| `MODULE_SECRETS_KEY` | Clave AES-256 en base64 para cifrar las credenciales de las conexiones |
| `COUNTRIES` | Países habilitados, separados por coma (p. ej. `co,mx,pe`) |
| `DEFAULT_COUNTRY` | País por defecto; debe estar en `COUNTRIES` |
| `DB_*` | Conexión a la base de datos del panel |
| `NEXT_PUBLIC_ADMIN_API_URL` | URL del backend vista desde el navegador |

## Autor

Desarrollado por **Jaider Valencia**, desarrollador full stack. ¿Necesitas un panel de administración para tu negocio? Escríbeme por [GitHub](https://github.com/Dragnell27).
