package auth

import "sort"

// EffectivePermissions es un conjunto de permisos sin duplicados por la dupla
// (Resource, Action). Representa los permisos efectivos de un usuario,
// típicamente resultado de unir los permisos de todos sus roles.
//
// El valor cero (EffectivePermissions{}) es un conjunto vacío usable: los
// métodos toleran un set interno nil.
type EffectivePermissions struct {
	set map[string]Permission
}

// permKey construye la clave compuesta estable para una dupla.
func permKey(r Resource, a Action) string {
	return string(r) + "|" + string(a)
}

// NewEffectivePermissions construye un conjunto de permisos efectivos a partir
// del slice dado, eliminando duplicados. No muta el slice de entrada.
func NewEffectivePermissions(perms []Permission) EffectivePermissions {
	set := make(map[string]Permission, len(perms))
	for _, p := range perms {
		set[permKey(p.Resource, p.Action)] = Permission{Resource: p.Resource, Action: p.Action}
	}
	return EffectivePermissions{set: set}
}

// Union devuelve un NUEVO conjunto con la unión de los permisos de e y other.
// No muta ninguno de los receptores.
func (e EffectivePermissions) Union(other EffectivePermissions) EffectivePermissions {
	set := make(map[string]Permission, len(e.set)+len(other.set))
	for k, v := range e.set {
		set[k] = v
	}
	for k, v := range other.set {
		set[k] = v
	}
	return EffectivePermissions{set: set}
}

// List devuelve los permisos del conjunto en orden estable (por resource y
// luego action), de modo que el resultado sea determinista para pruebas.
// Devuelve un slice vacío (no nil) cuando el conjunto está vacío.
func (e EffectivePermissions) List() []Permission {
	out := make([]Permission, 0, len(e.set))
	for _, p := range e.set {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Resource != out[j].Resource {
			return out[i].Resource < out[j].Resource
		}
		return out[i].Action < out[j].Action
	})
	return out
}

// HasPermission es la función pura central de autorización. Devuelve true si y
// solo si la dupla (r, a) pertenece al conjunto e. Nunca entra en pánico,
// incluso con un conjunto de valor cero.
func HasPermission(e EffectivePermissions, r Resource, a Action) bool {
	if e.set == nil {
		return false
	}
	_, ok := e.set[permKey(r, a)]
	return ok
}
