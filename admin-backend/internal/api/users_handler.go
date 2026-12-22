package api

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"admin-backend/internal/auth"
	"admin-backend/internal/roles"
	"admin-backend/internal/users"
)

// UsersHandler expone la administración RBAC de usuarios del panel: listar,
// detalle, crear (con contraseña generada), editar (roles + estado) y resetear
// contraseña. Ninguna respuesta incluye NUNCA el hash de contraseña.
//
// Los permisos efectivos de un usuario son la unión de los de sus roles. La
// edición y la auto-protección del último administrador razonan sobre ellos.
type UsersHandler struct {
	users      users.Repository
	roles      roles.Repository
	bcryptCost int
}

// NewUsersHandler construye un UsersHandler.
func NewUsersHandler(usersRepo users.Repository, rolesRepo roles.Repository, bcryptCost int) *UsersHandler {
	return &UsersHandler{
		users:      usersRepo,
		roles:      rolesRepo,
		bcryptCost: bcryptCost,
	}
}

// userRoleView es la forma mínima de un rol en la vista pública de un usuario.
type userRoleView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// userPublic es la vista pública de un Usuario_Admin: id, username, estado,
// roles asignados. NUNCA incluye el hash.
type userPublic struct {
	ID       string         `json:"id"`
	Username string         `json:"username"`
	IsActive bool           `json:"isActive"`
	Roles    []userRoleView `json:"roles"`
}

// toUserPublic arma la vista pública de un usuario SIN exponer el hash.
func toUserPublic(u users.User, rolesView []userRoleView) userPublic {
	if rolesView == nil {
		rolesView = []userRoleView{}
	}
	return userPublic{
		ID:       u.ID,
		Username: u.Username,
		IsActive: u.IsActive,
		Roles:    rolesView,
	}
}

// userCreateBody es el cuerpo de POST /users: username y roles. La contraseña
// NO viaja: la genera el servidor.
type userCreateBody struct {
	Username string   `json:"username"`
	RoleIDs  []string `json:"roleIds"`
}

// userEditBody es el cuerpo de PUT /users.
type userEditBody struct {
	ID       string   `json:"id"`
	RoleIDs  []string `json:"roleIds"`
	IsActive bool     `json:"isActive"`
}

// userResetPasswordBody es el cuerpo de POST /users/reset-password.
type userResetPasswordBody struct {
	ID string `json:"id"`
}

// userCreatedData es la carga útil de POST /users.
type userCreatedData struct {
	User              userPublic `json:"user"`
	GeneratedPassword string     `json:"generatedPassword"`
}

// userEditedData es la carga útil de PUT /users.
type userEditedData struct {
	User userPublic `json:"user"`
}

// userResetPasswordData es la carga útil de POST /users/reset-password.
type userResetPasswordData struct {
	GeneratedPassword string `json:"generatedPassword"`
}

// resolveUserView resuelve los roles (id+name) de un usuario para su vista
// pública. Tolera errores devolviendo un slice vacío no nil.
func (h *UsersHandler) resolveUserView(ctx context.Context, u users.User) userPublic {
	rolesView := []userRoleView{}
	if refs, err := h.roles.RolesForUser(ctx, u.ID); err == nil {
		for _, ref := range refs {
			rolesView = append(rolesView, userRoleView{ID: ref.ID, Name: ref.Name})
		}
	}
	return toUserPublic(u, rolesView)
}

// List maneja GET /users.
func (h *UsersHandler) List(c *gin.Context) {
	ctx := c.Request.Context()
	list, err := h.users.List(ctx)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "E500", "No se pudieron listar los usuarios")
		return
	}

	out := make([]userPublic, 0, len(list))
	for _, u := range list {
		out = append(out, h.resolveUserView(ctx, u))
	}
	writeOK(c, http.StatusOK, out, "")
}

// Detail maneja GET /users/:id.
func (h *UsersHandler) Detail(c *gin.Context) {
	ctx := c.Request.Context()
	id := c.Param("id")

	user, err := h.users.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, users.ErrNotFound) {
			writeError(c, http.StatusNotFound, "E404", "Usuario no encontrado")
			return
		}
		writeError(c, http.StatusInternalServerError, "E500", "No se pudo obtener el usuario")
		return
	}

	writeOK(c, http.StatusOK, h.resolveUserView(ctx, *user), "")
}

// Create maneja POST /users. Exige username y al menos un rol.
func (h *UsersHandler) Create(c *gin.Context) {
	var body userCreateBody
	if err := c.ShouldBindJSON(&body); err != nil {
		writeError(c, http.StatusBadRequest, "E400", "Solicitud inválida")
		return
	}

	ctx := c.Request.Context()

	username := trimRequired(body.Username)
	if username == "" {
		writeError(c, http.StatusBadRequest, "E400", "El nombre de usuario es obligatorio")
		return
	}

	roleIDs := sanitizeStrings(body.RoleIDs)
	if len(roleIDs) == 0 {
		writeError(c, http.StatusBadRequest, "E400", "Se requiere al menos un rol para crear el usuario")
		return
	}

	exists, err := h.users.ExistsByUsername(ctx, username)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "E500", "No se pudo verificar el nombre de usuario")
		return
	}
	if exists {
		writeError(c, http.StatusConflict, "USER_USERNAME_TAKEN", "Ya existe un usuario con ese nombre")
		return
	}

	plainPassword, err := auth.GeneratePassword()
	if err != nil {
		writeError(c, http.StatusInternalServerError, "E500", "No se pudo generar la contraseña")
		return
	}

	hash, err := auth.HashPassword(plainPassword, h.bcryptCost)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "E500", "No se pudo proteger la contraseña")
		return
	}

	user := &users.User{
		Username:     username,
		PasswordHash: hash,
		IsActive:     true,
	}
	if err := h.users.Create(ctx, user); err != nil {
		writeError(c, http.StatusInternalServerError, "E500", "No se pudo crear el usuario")
		return
	}

	if err := h.users.SetRoles(ctx, user.ID, roleIDs); err != nil {
		writeError(c, http.StatusInternalServerError, "E500", "No se pudieron asignar los roles al usuario")
		return
	}

	// Fija el id del usuario creado para la bitácora de auditoría.
	SetAuditObjectID(c, user.ID)

	writeOK(c, http.StatusCreated, userCreatedData{
		User:              h.resolveUserView(ctx, *user),
		GeneratedPassword: plainPassword,
	}, "Usuario creado correctamente")
}

// Edit maneja PUT /users. Reemplaza roles y estado de forma atómica,
// con la auto-protección del último administrador (Req. 14).
func (h *UsersHandler) Edit(c *gin.Context) {
	var body userEditBody
	if err := c.ShouldBindJSON(&body); err != nil {
		writeError(c, http.StatusBadRequest, "E400", "Solicitud inválida")
		return
	}

	id := trimRequired(body.ID)
	if id == "" {
		writeError(c, http.StatusBadRequest, "E400", "El id del usuario es obligatorio")
		return
	}

	ctx := c.Request.Context()

	current, err := h.users.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, users.ErrNotFound) {
			writeError(c, http.StatusNotFound, "E404", "Usuario no encontrado")
			return
		}
		writeError(c, http.StatusInternalServerError, "E500", "No se pudo obtener el usuario")
		return
	}

	roleIDs := sanitizeStrings(body.RoleIDs)

	// --- Auto-protección del último administrador (Req. 14) ---
	activeAdmins, err := h.roles.CountActiveAdmins(ctx)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "E500", "No se pudo evaluar la auto-protección del administrador")
		return
	}

	// ¿Es admin activo HOY? Sus permisos efectivos actuales habilitan la
	// administración y está activo.
	currentPerms, err := h.roles.PermissionsForUser(ctx, id)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "E500", "No se pudieron resolver los permisos del usuario")
		return
	}
	targetIsActiveAdmin := current.IsActive && auth.IsAdminPermissions(currentPerms)

	// ¿Seguiría siendo admin activo tras el cambio? Permisos resultantes = unión
	// de los permisos de los nuevos roles.
	resultingPerms, err := h.resolveEffectiveForRoles(ctx, roleIDs)
	if err != nil {
		if errors.Is(err, roles.ErrNotFound) {
			writeError(c, http.StatusBadRequest, "E400", "Uno de los roles indicados no existe")
			return
		}
		writeError(c, http.StatusInternalServerError, "E500", "No se pudieron resolver los permisos de los roles")
		return
	}
	targetRemainsAdmin := body.IsActive && auth.IsAdminPermissions(resultingPerms)

	state := auth.AdminState{
		ActiveAdmins:        int(activeAdmins),
		TargetIsActiveAdmin: targetIsActiveAdmin,
	}
	op := auth.AdminOp{
		Kind:                    auth.OpEditUserRoles,
		TargetRemainsAdminAfter: targetRemainsAdmin,
		ResultingActiveAdmins:   -1,
	}
	if auth.WouldLeaveNoAdmin(state, op) {
		writeError(c, http.StatusConflict, "AUTH_LAST_ADMIN", "La operación dejaría al sistema sin ningún administrador activo")
		return
	}

	if err := h.users.UpdateRolesAndStatus(ctx, id, roleIDs, body.IsActive); err != nil {
		if errors.Is(err, users.ErrNotFound) {
			writeError(c, http.StatusNotFound, "E404", "Usuario no encontrado")
			return
		}
		writeError(c, http.StatusInternalServerError, "E500", "No se pudo actualizar el usuario")
		return
	}

	updated := *current
	updated.IsActive = body.IsActive
	writeOK(c, http.StatusOK, userEditedData{User: h.resolveUserView(ctx, updated)}, "Usuario actualizado correctamente")
}

// ResetPassword maneja POST /users/reset-password.
func (h *UsersHandler) ResetPassword(c *gin.Context) {
	var body userResetPasswordBody
	if err := c.ShouldBindJSON(&body); err != nil {
		writeError(c, http.StatusBadRequest, "E400", "Solicitud inválida")
		return
	}

	id := trimRequired(body.ID)
	if id == "" {
		writeError(c, http.StatusBadRequest, "E400", "El id del usuario es obligatorio")
		return
	}

	plainPassword, err := auth.GeneratePassword()
	if err != nil {
		writeError(c, http.StatusInternalServerError, "E500", "No se pudo generar la contraseña")
		return
	}

	hash, err := auth.HashPassword(plainPassword, h.bcryptCost)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "E500", "No se pudo proteger la contraseña")
		return
	}

	if err := h.users.UpdatePasswordHash(c.Request.Context(), id, hash); err != nil {
		if errors.Is(err, users.ErrNotFound) {
			writeError(c, http.StatusNotFound, "E404", "Usuario no encontrado")
			return
		}
		writeError(c, http.StatusInternalServerError, "E500", "No se pudo restablecer la contraseña")
		return
	}

	writeOK(c, http.StatusOK, userResetPasswordData{GeneratedPassword: plainPassword}, "Contraseña restablecida correctamente")
}

// resolveEffectiveForRoles calcula los permisos efectivos que resultarían de la
// unión de los permisos (recurso×acción) de los roles dados. Devuelve
// roles.ErrNotFound si algún rol no existe.
func (h *UsersHandler) resolveEffectiveForRoles(ctx context.Context, roleIDs []string) (auth.EffectivePermissions, error) {
	perms := make([]auth.Permission, 0)
	for _, rid := range roleIDs {
		role, err := h.roles.FindByID(ctx, rid)
		if err != nil {
			return auth.EffectivePermissions{}, err
		}
		perms = append(perms, role.Permissions...)
	}
	return auth.NewEffectivePermissions(perms), nil
}

// trimRequired recorta espacios de un campo obligatorio de texto.
func trimRequired(s string) string {
	return strings.TrimSpace(s)
}

// sanitizeStrings recorta, descarta vacíos y deduplica conservando el orden.
func sanitizeStrings(ids []string) []string {
	out := make([]string, 0, len(ids))
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}
