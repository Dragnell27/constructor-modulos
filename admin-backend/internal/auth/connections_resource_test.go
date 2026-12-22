package auth

import "testing"

// TestAllResourcesIncludeConnections verifica que el recurso `connections`
// pertenece al catálogo cerrado (Req. 5).
func TestAllResourcesIncludeConnections(t *testing.T) {
	found := false
	for _, r := range AllResources() {
		if r == ResourceConnections {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("AllResources() debería incluir ResourceConnections")
	}
}

// TestActionsForConnections verifica las 4 acciones del CRUD de plantillas
// (Req. 5.2).
func TestActionsForConnections(t *testing.T) {
	actions := ActionsForResource(ResourceConnections)
	want := map[Action]bool{ActionVer: false, ActionCrear: false, ActionEditar: false, ActionEliminar: false}
	if len(actions) != len(want) {
		t.Fatalf("se esperaban %d acciones, got %d: %v", len(want), len(actions), actions)
	}
	for _, a := range actions {
		if _, ok := want[a]; !ok {
			t.Errorf("acción inesperada %q", a)
		}
		want[a] = true
	}
	for a, seen := range want {
		if !seen {
			t.Errorf("falta la acción %q", a)
		}
	}
}

// TestSplitEffectivePermissions_RoutesConnections verifica que un permiso
// `connections` se enruta a modperms bajo el slug reservado __connections__
// (paridad con module-builder → __defs__).
func TestSplitEffectivePermissions_RoutesConnections(t *testing.T) {
	eff := NewEffectivePermissions([]Permission{
		{Resource: ResourceConnections, Action: ActionCrear},
		{Resource: ResourceModuleBuilder, Action: ActionVer},
		{Resource: ResourceUsers, Action: ActionVer},
	})
	static, modperms := SplitEffectivePermissions(eff)

	// connections NO debe quedar en el conjunto estático.
	for _, p := range static.List() {
		if p.Resource == ResourceConnections {
			t.Fatal("connections no debería permanecer en el conjunto estático")
		}
	}
	// users sí permanece en el conjunto estático.
	if !HasPermission(static, ResourceUsers, ActionVer) {
		t.Fatal("users debería permanecer en el conjunto estático")
	}
	// connections debe evaluarse bajo __connections__.
	if !HasModulePermission(modperms, ConnectionsSlug, ActionCrear) {
		t.Fatal("connections debería autorizarse bajo __connections__")
	}
	// Una acción no concedida no autoriza.
	if HasModulePermission(modperms, ConnectionsSlug, ActionEliminar) {
		t.Fatal("connections no debería autorizar una acción no concedida")
	}
	// Paridad: module-builder sigue bajo __defs__.
	if !HasModulePermission(modperms, ModuleDefsSlug, ActionVer) {
		t.Fatal("module-builder debería autorizarse bajo __defs__ (paridad)")
	}
}
