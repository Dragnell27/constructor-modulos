import { describe, expect, it } from "vitest";

import { showsCountrySelector } from "@/lib/country-routes";

describe("showsCountrySelector", () => {
  it("muestra el selector en las vistas de módulos", () => {
    for (const path of ["/modules/ventas", "/modules/clientes-activos"]) {
      expect(showsCountrySelector(path)).toBe(true);
    }
  });

  it("NO muestra el selector fuera de las vistas por país", () => {
    for (const path of [
      "/",
      "/module-defs",
      "/module-defs/new",
      "/module-defs/facturas/edit",
      "/connection-templates",
      "/roles",
      "/users",
      "/audit",
    ]) {
      expect(showsCountrySelector(path)).toBe(false);
    }
  });

  it("no confunde prefijos textuales que no son segmentos de ruta", () => {
    expect(showsCountrySelector("/modules-extra")).toBe(false);
  });

  it("devuelve false con pathname nulo o vacío", () => {
    expect(showsCountrySelector(null)).toBe(false);
    expect(showsCountrySelector("")).toBe(false);
  });
});
