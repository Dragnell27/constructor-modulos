// @vitest-environment jsdom
// Pruebas puras del estado de carpetas del menú lateral (collapsible folders).
// Cubren el helper puro `folderPath` (construcción de la ruta completa estable)
// e `isExpanded` (contraído por defecto, expandido/contraído explícito, unicidad
// por ruta anidada y auto-expandido de los ancestros de la ruta activa, con el
// contraído explícito ganando siempre), además del ciclo de persistencia en
// localStorage de setFolderExpanded/toggleFolder/getExpandedFolders.

import { afterEach, beforeEach, describe, expect, it } from "vitest";

import {
  __resetFoldersCacheForTests,
  folderPath,
  getExpandedFolders,
  isExpanded,
  setFolderExpanded,
  SIDEBAR_FOLDERS_KEY,
  toggleFolder,
} from "@/lib/sidebar-folders";

describe("folderPath", () => {
  it("usa la etiqueta tal cual cuando el padre es la raíz (\"\")", () => {
    expect(folderPath("", "Empresa")).toBe("Empresa");
  });

  it("une padre e hijo con «/» formando la ruta completa", () => {
    expect(folderPath("Empresa", "Ventas")).toBe("Empresa/Ventas");
    expect(folderPath("Empresa/Ventas", "GT")).toBe("Empresa/Ventas/GT");
  });
});

describe("isExpanded", () => {
  it("por defecto (sin estado) una carpeta está contraída", () => {
    expect(isExpanded({}, "Empresa")).toBe(false);
  });

  it("respeta el expandido explícito (true)", () => {
    expect(isExpanded({ Empresa: true }, "Empresa")).toBe(true);
  });

  it("respeta el contraído explícito (false)", () => {
    expect(isExpanded({ Empresa: false }, "Empresa")).toBe(false);
  });

  it("distingue carpetas homónimas por su ruta completa", () => {
    const map = { "Empresa/Ventas": true };
    // Misma etiqueta «Ventas» en otra rama: no comparte estado.
    expect(isExpanded(map, "Empresa/Ventas")).toBe(true);
    expect(isExpanded(map, "OTRO/Ventas")).toBe(false);
  });

  it("auto-expande los ancestros de la ruta activa si no hay estado explícito", () => {
    const ancestors = new Set(["Empresa", "Empresa/Ventas"]);
    expect(isExpanded({}, "Empresa", ancestors)).toBe(true);
    expect(isExpanded({}, "Empresa/Ventas", ancestors)).toBe(true);
    expect(isExpanded({}, "Empresa/Otro", ancestors)).toBe(false);
  });

  it("el contraído explícito gana sobre el auto-expandido de la ruta activa", () => {
    const ancestors = new Set(["Empresa"]);
    expect(isExpanded({ Empresa: false }, "Empresa", ancestors)).toBe(false);
  });
});

describe("persistencia en localStorage", () => {
  beforeEach(() => {
    window.localStorage.clear();
    __resetFoldersCacheForTests();
  });
  afterEach(() => {
    window.localStorage.clear();
    __resetFoldersCacheForTests();
  });

  it("arranca vacío (todo contraído) sin estado almacenado", () => {
    expect(getExpandedFolders()).toEqual({});
  });

  it("setFolderExpanded persiste el estado expandido y lo relee", () => {
    setFolderExpanded("Empresa/Ventas", true);
    expect(getExpandedFolders()).toEqual({ "Empresa/Ventas": true });
    expect(window.localStorage.getItem(SIDEBAR_FOLDERS_KEY)).toBe(
      JSON.stringify({ "Empresa/Ventas": true }),
    );
  });

  it("setFolderExpanded(false) guarda el contraído explícito", () => {
    setFolderExpanded("Empresa", false);
    expect(getExpandedFolders()).toEqual({ Empresa: false });
  });

  it("toggleFolder alterna entre expandido y contraído", () => {
    toggleFolder("Empresa");
    expect(getExpandedFolders()).toEqual({ Empresa: true });
    toggleFolder("Empresa");
    expect(getExpandedFolders()).toEqual({ Empresa: false });
  });

  it("ignora un valor almacenado inválido degradando a vacío", () => {
    window.localStorage.setItem(SIDEBAR_FOLDERS_KEY, "no-es-json");
    __resetFoldersCacheForTests();
    expect(getExpandedFolders()).toEqual({});
  });
});
