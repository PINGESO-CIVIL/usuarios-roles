# F1: orígenes permitidos (403 al cerrar sesión)

Fecha: 17 de diciembre de 2026. Rama `fix/origenes-permitidos`, PR a `main`.

## Problema

Un grupo iniciaba sesión en `http://127.0.0.1:5160` y al cerrar sesión recibía 403. Desde
`http://localhost:5160` funcionaba.

## Causa confirmada

Se reprodujo con la API real (`API_ENV=dev`, `FRONTEND_URL=http://localhost:5160`):

| Petición                                                         | Antes del arreglo |
| ---------------------------------------------------------------- | ----------------- |
| Login y logout con cookie, `Origin: http://localhost:5160`       | 200 y 204         |
| Login y logout con cookie, `Origin: http://127.0.0.1:5160`       | 200 y **403**     |
| Logout con `Authorization: Bearer` sin cookie, desde `127.0.0.1` | 204               |

`middlewareOrigen` (`apps/api/internal/api/origen.go`), la protección contra CSRF de las
peticiones con cookie, comparaba el `Origin` con un solo valor: el origen de `FRONTEND_URL`. Para
el navegador, `localhost` y `127.0.0.1` son orígenes distintos. El login no fallaba porque todavía
no lleva cookie.

## Qué cambió

Una operación que cambia datos y trae la cookie de sesión se acepta si su `Origin` es:

1. **el mismo origen que atiende la petición**: el esquema sale de `X-Forwarded-Proto` (lo agrega
   el `spa-server`), o `https` si la conexión es TLS, o `http`; el host sale de `Host` (el
   `spa-server` y el proxy de Vite lo conservan). Un sitio ajeno no puede fijar `Host` ni agregar
   `X-Forwarded-Proto` sin un preflight de CORS, que la API no acepta;
2. **uno de los orígenes permitidos**: el origen de `FRONTEND_URL` más los de la variable nueva
   `ORIGENES_PERMITIDOS`.

Si no trae `Origin`, sigue la regla anterior: se rechaza solo con `Sec-Fetch-Site: cross-site`.
Las llamadas con Bearer sin cookie no se revisan, igual que antes.

`ORIGENES_PERMITIDOS`:

- Es una lista opcional, separada por comas. Cada valor debe ser `http(s)://host[:puerto]`, sin
  ruta (ni siquiera una `/` final), query, fragmento ni usuario. No acepta `*` ni comodines.
- Se valida en `config.Cargar`: con un valor inválido el proceso no arranca, y el error nombra
  la variable y el valor.
- Solo en `dev`, si está vacía, se aceptan `http://localhost:5160` y `http://127.0.0.1:5160`. En
  `test` y `prod` no hay valores por defecto.
- `FRONTEND_URL` no cambia: se sigue aceptando su origen, sin validación nueva, para no romper
  ninguna configuración existente.

## Archivos

- `apps/api/internal/config/config.go`: `OrigenesPermitidos`, `armarOrigenesPermitidos` y
  `validarOrigen`.
- `apps/api/internal/api/origen.go`: regla de mismo origen y lista. `servidor.go`:
  `Dependencias.OrigenesPermitidos` (antes `OrigenFrontend`). `cmd/api/main.go` conecta la
  configuración con el servidor.
- Pruebas:
  - `internal/api/origen_test.go`: `TestCerrarSesionSegunOrigen`, que cubre localhost,
    127.0.0.1, un origen no permitido, el mismo origen detrás del spa-server con y sin TLS, otro
    esquema y Bearer sin cookie.
  - `internal/config/config_test.go`: valores por defecto de dev, test y prod, normalización y
    16 valores inválidos.
  - `cmd/api/main_test.go`: `TestLevantarServidorFallaConOrigenesInvalidos`.
  - `e2e/origenes_test.go`: binario real, con un proxy igual al `spa-server`.
- Configuración y documentación:
  - `.env.example`, `docker-compose.yaml` (variable opcional) y `compose.integracion.yaml`, con
    los dos orígenes porque usa `API_ENV=test`.
  - `README.md` (sección para los consumidores) y `docs/jwt-de-prueba.md` (tabla de errores).
  - `docs/modos-de-falla.md` (MF-34 actualizada y MF-35 nueva, en P) y `docs/decisiones.md`
    (desviación: variable no listada en el DAS).

## Para los grupos que ya nos usan

- Si su front pasa por el `spa-server` o por el proxy de Vite, el arreglo funciona sin
  configurar nada, porque es el mismo origen.
- Si llaman a la API directamente desde otro origen, tienen que agregarlo a
  `ORIGENES_PERMITIDOS`.
- Con `compose.integracion.yaml`, `localhost` y `127.0.0.1` ya quedan aceptados.

## Pendiente

Cuando se una a `main`, abrir un PR de `main` a `develop`.
