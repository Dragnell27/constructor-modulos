/**
 * Rutas del panel que operan datos de un país concreto y por tanto muestran el
 * SELECTOR DE PAÍS en la barra superior (el cliente HTTP envía la cabecera
 * `X-Country`): las vistas de los módulos dinámicos (`/modules/*`).
 *
 * El constructor de módulos (`/module-defs`), las conexiones
 * (`/connection-templates`), los roles, los usuarios, la auditoría y el inicio
 * no dependen del país: ahí el selector se oculta.
 *
 * Se decide por la ruta (prefijo del `pathname`), no por estado de app, para que
 * sea puro y testeable sin React.
 */

/** Prefijos de ruta que usan el selector de país. */
export const COUNTRY_SCOPED_PREFIXES = ["/modules"] as const;

/**
 * Indica si en `pathname` debe mostrarse el selector de país: true solo cuando
 * la ruta es (o cuelga de) uno de los prefijos por país. Coincidencia por
 * segmento: `/modules/ventas` cuenta, pero `/modules-algo` no. Función pura;
 * `pathname` suele venir de `usePathname()`.
 */
export function showsCountrySelector(pathname: string | null): boolean {
  if (!pathname) {
    return false;
  }
  return COUNTRY_SCOPED_PREFIXES.some(
    (prefix) => pathname === prefix || pathname.startsWith(`${prefix}/`),
  );
}
