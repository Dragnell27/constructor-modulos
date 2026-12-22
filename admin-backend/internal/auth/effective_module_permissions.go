package auth

import (
	"sort"
	"strings"
)

// EffectiveModulePermissions es el análogo de EffectivePermissions para los
// recursos dinámicos del constructor de módulos (module-builder). Representa,
// sin duplicados, las duplas (slug de módulo × acción) que un usuario posee
// sobre módulos creados en runtime.
//
// Se mantiene SEPARADO de EffectivePermissions porque los permisos de módulo no
// viajan en el bitmask compacto de perm_codec (que no escala a recursos
// arbitrarios), sino en el claim `modperms` del JWT.
//
// El valor cero (EffectiveModulePermissions{}) es un conjunto vacío usable.
type EffectiveModulePermissions struct {
	set map[string]struct{}
}

// ModulePermission es la dupla atómica de autorización de un módulo: slug ×
// acción.
type ModulePermission struct {
	Slug   string
	Action Action
}

// modulePermKey construye la clave compuesta estable (slug|acción).
func modulePermKey(slug string, a Action) string {
	return slug + "|" + string(a)
}

// NewEffectiveModulePermissions construye el conjunto a partir de las duplas
// dadas, eliminando duplicados. No muta la entrada.
func NewEffectiveModulePermissions(perms []ModulePermission) EffectiveModulePermissions {
	set := make(map[string]struct{}, len(perms))
	for _, p := range perms {
		set[modulePermKey(p.Slug, p.Action)] = struct{}{}
	}
	return EffectiveModulePermissions{set: set}
}

// HasModulePermission es la función pura central de autorización de módulos.
// Devuelve true si el conjunto concede la acción sobre el módulo `slug`. Nunca
// entra en pánico, incluso con el conjunto de valor cero.
func HasModulePermission(e EffectiveModulePermissions, slug string, a Action) bool {
	if e.set == nil {
		return false
	}
	_, ok := e.set[modulePermKey(slug, a)]
	return ok
}

// List devuelve las duplas del conjunto en orden estable (slug, acción), de modo
// que el resultado sea determinista para pruebas y serialización. Devuelve un
// slice vacío (no nil) cuando el conjunto está vacío.
func (e EffectiveModulePermissions) List() []ModulePermission {
	out := make([]ModulePermission, 0, len(e.set))
	for key := range e.set {
		slug, action, _ := strings.Cut(key, "|")
		out = append(out, ModulePermission{Slug: slug, Action: Action(action)})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Slug != out[j].Slug {
			return out[i].Slug < out[j].Slug
		}
		return out[i].Action < out[j].Action
	})
	return out
}

// CompactModulePerms es la forma embebible en el claim `modperms` del JWT de
// sesión: slug -> lista de acciones. Es independiente del bitmask compacto de
// perm_codec (CompactPerms); al listar solo las duplas que el usuario posee,
// mantiene el token razonablemente pequeño.
type CompactModulePerms map[string][]string

// EncodeModulePermissions produce la forma compacta `modperms` a partir del
// conjunto efectivo de permisos de módulo, agrupando por slug. El orden de las
// acciones es estable (el de List) para que la serialización sea determinista.
func EncodeModulePermissions(e EffectiveModulePermissions) CompactModulePerms {
	out := make(CompactModulePerms)
	for _, p := range e.List() {
		out[p.Slug] = append(out[p.Slug], string(p.Action))
	}
	return out
}

// DecodeModulePermissions reconstruye el conjunto efectivo de permisos de módulo
// desde la forma compacta `modperms`. Nunca entra en pánico.
func DecodeModulePermissions(c CompactModulePerms) EffectiveModulePermissions {
	perms := make([]ModulePermission, 0, len(c))
	for slug, actions := range c {
		for _, a := range actions {
			perms = append(perms, ModulePermission{Slug: slug, Action: Action(a)})
		}
	}
	return NewEffectiveModulePermissions(perms)
}
