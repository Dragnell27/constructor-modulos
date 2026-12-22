// Pruebas puras de `selectVisibleNavEntries` (HOME dinámico): el HOME deriva sus
// tarjetas de la MISMA lógica de permisos que el sidebar, así que aquí se valida
// que un recurso fijo con permiso `ver` aparece, un módulo dinámico visible
// aparece enlazado a /modules/<slug>, y que los que NO tienen `ver` se ocultan
// (Req. 9.2, 9.3).

import { describe, expect, it } from "vitest";

import type {
  EffectivePermissions,
  ModulePermissions,
} from "@/lib/permissions";
import type { ModuleSummary } from "@/features/modules/types";
import {
  selectVisibleNavEntries,
  type NavEntry,
} from "@/features/navigation/nav-items";

/** Permiso `ver` sobre un recurso fijo. */
function verFijo(resource: string): EffectivePermissions[number] {
  return {
    resource: resource as EffectivePermissions[number]["resource"],
    action: "ver",
  };
}

/** Permiso `ver` sobre un slug de módulo (o slug reservado). */
function verModulo(slug: string): ModulePermissions[number] {
  return { slug, action: "ver" };
}

/** Localiza una tarjeta por su href. */
function byHref(entries: readonly NavEntry[], href: string): NavEntry | undefined {
  return entries.find((e) => e.href === href);
}

describe("selectVisibleNavEntries", () => {
  it("incluye un recurso fijo con permiso `ver`", () => {
    const entries = selectVisibleNavEntries({
      perms: [verFijo("users")],
      modperms: [],
      modules: [],
    });
    expect(byHref(entries, "/users")).toMatchObject({ label: "Usuarios" });
  });

  it("oculta un recurso fijo sin permiso `ver`", () => {
    const entries = selectVisibleNavEntries({
      perms: [verFijo("users")],
      modperms: [],
      modules: [],
    });
    // `roles` no tiene permiso: no debe aparecer.
    expect(byHref(entries, "/roles")).toBeUndefined();
  });


  it("incluye un módulo dinámico visible enlazado a /modules/<slug>", () => {
    const modules: ModuleSummary[] = [
      { slug: "ventas-gt", name: "Cuentas por cobrar GT", menuPath: "Empresa/Ventas/GT" },
    ];
    const entries = selectVisibleNavEntries({
      perms: [],
      modperms: [verModulo("ventas-gt")],
      modules,
    });
    expect(byHref(entries, "/modules/ventas-gt")).toMatchObject({
      label: "Cuentas por cobrar GT",
    });
  });

  it("oculta un módulo dinámico sin permiso `ver`", () => {
    const modules: ModuleSummary[] = [
      { slug: "ventas-gt", name: "Cuentas por cobrar GT" },
    ];
    const entries = selectVisibleNavEntries({
      perms: [],
      modperms: [], // sin canModule(..., "ver")
      modules,
    });
    expect(byHref(entries, "/modules/ventas-gt")).toBeUndefined();
  });

  it("incluye las entradas reservadas (Constructor y Conexiones) solo con su permiso", () => {
    const entries = selectVisibleNavEntries({
      perms: [],
      modperms: [verModulo("__defs__"), verModulo("__connections__")],
      modules: [],
    });
    expect(byHref(entries, "/module-defs")).toMatchObject({ label: "Módulos" });
    expect(byHref(entries, "/connection-templates")).toMatchObject({
      label: "Conexiones",
    });
  });

  it("devuelve vacío cuando el usuario no puede ver nada (estado vacío del HOME)", () => {
    const entries = selectVisibleNavEntries({
      perms: [],
      modperms: [],
      modules: [{ slug: "x", name: "X" }],
    });
    expect(entries).toHaveLength(0);
  });

  it("ordena: recursos fijos, luego reservadas, luego módulos por nombre", () => {
    const modules: ModuleSummary[] = [
      { slug: "b", name: "Beta" },
      { slug: "a", name: "Alfa" },
    ];
    const entries = selectVisibleNavEntries({
      perms: [verFijo("users")],
      modperms: [
        verModulo("__defs__"),
        verModulo("a"),
        verModulo("b"),
      ],
      modules,
    });
    expect(entries.map((e) => e.href)).toEqual([
      "/users",
      "/module-defs",
      "/modules/a",
      "/modules/b",
    ]);
  });
});
