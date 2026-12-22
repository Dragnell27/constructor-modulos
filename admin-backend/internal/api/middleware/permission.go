package middleware

// Este archivo implementa el middleware de autorización por permiso
// (RequirePermission). Exige que los permisos efectivos del usuario autenticado
// incluyan la dupla (recurso, acción) de la operación solicitada; en caso
// contrario responde 403 con el envoltorio de error normalizado y aborta la
// cadena antes de ejecutar el handler.
//
// Debe montarse después de SessionAuth (que deja los permisos efectivos en el
// contexto). Reutiliza abortUnauthorized (401) y abortForbidden (403) definidos
// en auth.go/role.go (mismo paquete) y el envoltorio errorBody.

import (
	"github.com/gin-gonic/gin"

	"admin-backend/internal/auth"
)

// RequirePermission construye el middleware de autorización por permiso para una
// ruta concreta, parametrizado por el (recurso, acción) que la operación
// requiere.
//
// Secuencia de evaluación:
//
//  1. Recupera los permisos efectivos del contexto con CurrentPermissions. Si
//     no hay (la ruta no pasó por SessionAuth), responde 401 con
//     abortUnauthorized. En la práctica SessionAuth corre antes y este caso no
//     ocurre, pero se comprueba de forma defensiva.
//  2. Evalúa auth.HasPermission(perms, resource, action). Si la dupla está
//     autorizada continúa la cadena (c.Next()); si no, responde 403 con
//     abortForbidden y el código estable "AUTH_FORBIDDEN".
func RequirePermission(resource auth.Resource, action auth.Action) gin.HandlerFunc {
	return func(c *gin.Context) {
		perms, ok := CurrentPermissions(c)
		if !ok {
			// La ruta no pasó por SessionAuth: no hay identidad autenticada.
			abortUnauthorized(c, "AUTH_MISSING_TOKEN", "Falta el token de sesión o el formato de la cabecera Authorization es inválido")
			return
		}

		if !auth.HasPermission(perms, resource, action) {
			abortForbidden(c, "AUTH_FORBIDDEN", "No tienes permisos para realizar esta operación")
			return
		}

		c.Next()
	}
}
