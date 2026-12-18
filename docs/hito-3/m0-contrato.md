# M0: contrato del catálogo de permisos y roles por producto

Contrato **0.3.0**. Fecha: 17 de diciembre de 2026. Rama `feat/m0-contrato`, PR a `develop`.

M0 fija las rutas, los structs y las reglas de acceso de toda la funcionalidad. Los handlers
llaman a interfaces del service y, mientras M2, M3 y M4 construyen la lógica real, responde
una implementación simulada con datos de ejemplo (`apps/api/internal/simulado`). M0 no tiene
migraciones, stores ni front.

Las decisiones E1 a E11 están en `docs/decisiones.md`, sección "Catálogo de permisos y roles
por producto", y el análisis previo en `docs/auditoria-catalogo.md`.

## 1. Rutas nuevas

Convenciones:

- `{producto}` y `{servicio}` son **códigos**, no UUID. `{id}` (rol, usuario o credencial) es
  un UUID.
- Las operaciones con JWT responden 401 sin token y 403 sin el permiso. Las de `x-permiso:
servicio` responden 401 sin credencial de servicio, con una inválida o revocada, o con un
  JWT, y 403 con la credencial de otro servicio.
- La validación del contrato responde 422.

### Productos

| Método | Ruta                                  | x-permiso               | Request                                      | Response                            | Errores                                                                      |
| ------ | ------------------------------------- | ----------------------- | -------------------------------------------- | ----------------------------------- | ---------------------------------------------------------------------------- |
| GET    | `/api/productos`                      | `productos:administrar` |                                              | 200 `{datos:[Producto]}`            |                                                                              |
| POST   | `/api/productos`                      | `productos:administrar` | `{codigo, nombre, descripcion?, servicios?}` | 201 `Producto`                      | 409 código ocupado, 422 servicio inexistente                                 |
| GET    | `/api/productos/{producto}`           | `roles:administrar`     |                                              | 200 `Producto`                      | 404                                                                          |
| PATCH  | `/api/productos/{producto}`           | `productos:administrar` | `{nombre?, descripcion?}`, al menos uno      | 200 `Producto`                      | 404, 409 si es `por_defecto`                                                 |
| DELETE | `/api/productos/{producto}`           | `productos:administrar` |                                              | 204                                 | 404, 409 si es `por_defecto` o tiene roles                                   |
| GET    | `/api/productos/{producto}/servicios` | `roles:administrar`     |                                              | 200 `{servicios:[{codigo,nombre}]}` | 404                                                                          |
| PUT    | `/api/productos/{producto}/servicios` | `productos:administrar` | `{servicios:[codigo]}`, reemplazo completo   | 200 `{servicios:[…]}`               | 404, 409 si un rol usa permisos del servicio quitado o es `por_defecto`, 422 |

### Servicios y credenciales

| Método | Ruta                                          | x-permiso               | Request                          | Response                                 | Errores |
| ------ | --------------------------------------------- | ----------------------- | -------------------------------- | ---------------------------------------- | ------- |
| GET    | `/api/servicios`                              | `productos:administrar` |                                  | 200 `{datos:[Servicio]}`                 |         |
| POST   | `/api/servicios`                              | `productos:administrar` | `{codigo, nombre, descripcion?}` | 201 `Servicio`                           | 409     |
| GET    | `/api/servicios/{servicio}`                   | `productos:administrar` |                                  | 200 `Servicio`                           | 404     |
| GET    | `/api/servicios/{servicio}/credenciales`      | `productos:administrar` |                                  | 200 `{datos:[Credencial]}`, sin secretos | 404     |
| POST   | `/api/servicios/{servicio}/credenciales`      | `productos:administrar` | `{descripcion?}`                 | 201 `CredencialEmitida` (con `secreto`)  | 404     |
| DELETE | `/api/servicios/{servicio}/credenciales/{id}` | `productos:administrar` |                                  | 204; revocar otra vez no falla           | 404     |

### Catálogo

| Método | Ruta                        | x-permiso           | Request                                                                                     | Response                         | Errores                                                                                 |
| ------ | --------------------------- | ------------------- | ------------------------------------------------------------------------------------------- | -------------------------------- | --------------------------------------------------------------------------------------- |
| PUT    | `/api/catalogos/{servicio}` | `servicio`          | Header `Idempotency-Key?`; `{permisos:[{codigo, descripcion, endpoints:[{metodo, ruta}]}]}` | 200 `ResultadoCatalogo`          | 401, 403, 409 código de otro servicio, 422 (validación o misma clave con otro catálogo) |
| GET    | `/api/catalogos`            | `roles:administrar` | query `producto?`                                                                           | 200 `{datos:[CatalogoServicio]}` | 404 producto                                                                            |
| GET    | `/api/catalogos/{servicio}` | `roles:administrar` |                                                                                             | 200 `CatalogoServicio`           | 404                                                                                     |

- `ResultadoCatalogo` = `{servicio, permisos, agregados, actualizados, retirados, reactivados}`.
- `PermisoCatalogo` = `{codigo, descripcion, endpoints, estado: activo|retirado, retirado_en?}`.
- Límites: 200 permisos por servicio, de 1 a 50 endpoints por permiso, descripción de 1 a 200
  caracteres, ruta de 1 a 200 caracteres que empieza con `/`.

### Roles y asignación por producto

| Método | Ruta                                            | x-permiso           | Request             | Response             | Errores                                                                      |
| ------ | ----------------------------------------------- | ------------------- | ------------------- | -------------------- | ---------------------------------------------------------------------------- |
| GET    | `/api/productos/{producto}/roles`               | `roles:administrar` |                     | 200 `{datos:[Rol]}`  | 404                                                                          |
| POST   | `/api/productos/{producto}/roles`               | `roles:administrar` | `SolicitudCrearRol` | 201 `Rol`            | 404, 409 nombre ocupado en el producto, 422 permiso no válido (E9)           |
| GET    | `/api/productos/{producto}/roles/{id}`          | `roles:administrar` |                     | 200 `Rol`            | 404, también si el rol es de otro producto                                   |
| PATCH  | `/api/productos/{producto}/roles/{id}`          | `roles:administrar` | `CambiosRol`        | 200 `Rol`            | 404, 409 `administrador` de `por_defecto`, 422                               |
| DELETE | `/api/productos/{producto}/roles/{id}`          | `roles:administrar` |                     | 204                  | 404, 409 asignado o `administrador`                                          |
| GET    | `/api/productos/{producto}/usuarios/{id}/roles` | `roles:administrar` |                     | 200 `RolesAsignados` | 404                                                                          |
| PUT    | `/api/productos/{producto}/usuarios/{id}/roles` | `roles:administrar` | `AsignacionRoles`   | 200 `RolesAsignados` | 404, 409 último administrador (solo `por_defecto`), 422 rol de otro producto |

En todas estas rutas, un token de otro producto que no sea el de la ruta responde 403 (E7).
Esa regla llega con M3 y M4: hoy el token no trae producto.

### Cambios aditivos en operaciones existentes

| Operación                              | Cambio                                                                                            |
| -------------------------------------- | ------------------------------------------------------------------------------------------------- |
| `POST /api/sesiones`                   | `producto` opcional. Si no existe, 422. **Hasta M4 solo se valida**: el token es de `por_defecto` |
| `POST /api/dev/tokens`                 | `producto` opcional, con la misma regla                                                           |
| `UsuarioActual`                        | `producto`, siempre presente                                                                      |
| `ClaimsToken`                          | `producto`                                                                                        |
| `Rol`                                  | `producto`. En `/api/roles` siempre es `por_defecto`                                              |
| `GET /api/permisos`                    | Suma `productos:administrar`                                                                      |
| `POST /api/sesiones/actual/renovacion` | Sin cambios en el contrato. Conservará el producto del token (M4)                                 |

`GET /api/roles`, `GET /api/permisos` y `PUT /api/usuarios/{id}/roles` conservan su significado
sobre `por_defecto` (D5 y D6 de la auditoría).

## 2. Token con producto (E8)

```json
{
  "iss": "pingeso-identidad",
  "sub": "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
  "aud": ["pingeso"],
  "exp": 1766000900,
  "iat": 1766000000,
  "nbf": 1766000000,
  "jti": "…",
  "producto": "gestor_documental",
  "roles": ["operador_documentos"],
  "permisos": ["documentos:leer", "documentos:operar"]
}
```

`iss`, `aud`, RS256, `kid` y `permisos` no cambian. Sin `producto` en el login, el token es el
de siempre más `"producto": "por_defecto"`. En M0 el claim solo existe en el contrato
(`ClaimsToken` de `/api/dev/tokens`, que lo completa con `por_defecto`); el emisor lo agrega en M4.

## 3. Decisiones de diseño de M0

| #   | Decisión                                                                                                                                                                                           |
| --- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| P1  | `{producto}` y `{servicio}` van por código en la ruta                                                                                                                                              |
| P2  | Un token de `por_defecto` con `roles:administrar` administra los roles de todos los productos; uno del producto X, solo los de X. Por eso ver un producto y sus servicios pide `roles:administrar` |
| P3  | Servicios y credenciales usan `productos:administrar`                                                                                                                                              |
| P4  | `x-permiso: servicio` marca el PUT del catálogo. El script de M5 descarta `publico`, `autenticado` y `servicio`                                                                                    |
| P5  | `productos:administrar` se agregó al rol `administrador` del seed (ver la sección 6)                                                                                                               |
| P6  | `producto` en el login y en `/api/dev/tokens` se acepta y se valida, pero el token sigue siendo de `por_defecto` hasta M4                                                                          |
| P7  | Quitarle a un producto un servicio cuyos permisos usa alguno de sus roles responde 409                                                                                                             |
| P8  | Se agregaron `GET /api/servicios/{servicio}` y `GET /api/servicios/{servicio}/credenciales`                                                                                                        |
| P9  | Un permiso retirado se conserva en los roles que ya lo tienen, pero no se puede agregar a un rol (422)                                                                                             |

### Credencial de servicio

- Forma: `srv_<id de la credencial, 32 hex sin guiones>_<secreto de 32 bytes en base64url>`.
- Se envía en `Authorization: Bearer`, nunca en la cookie. El middleware la reconoce por el
  prefijo `srv_`. Una credencial en una operación con JWT responde 401, y un JWT en el PUT del
  catálogo también.
- La respuesta de la emisión trae el secreto una sola vez. Las listas muestran solo el
  `prefijo` (`srv_<id>`). M2 guarda solo el hash SHA-256.
- Un servicio puede tener varias credenciales vigentes, para rotarlas sin cortes.

### Idempotency-Key

- Opcional en `PUT /api/catalogos/{servicio}`: letras, números, `-` y `_`, hasta 128
  caracteres.
- Misma clave y mismo catálogo: la misma respuesta. Misma clave y otro catálogo: 422.
- M2 define cuánto tiempo se recuerdan (propuesta: 24 horas, por servicio).

### Formatos de los códigos, para el manual (M7)

Los códigos de producto usan **guion bajo** y los de servicio, **guion**. Como se parecen, el
422 de un código mal formado dice el formato esperado con un ejemplo:

| Campo               | Formato                       | Mensaje del 422                                                                                     |
| ------------------- | ----------------------------- | --------------------------------------------------------------------------------------------------- |
| Código de producto  | `^[a-z][a-z0-9_]{2,39}$`      | El código de producto usa minúsculas, números y guion bajo, de 3 a 40 caracteres: gestor_documental |
| Código de servicio  | `^[a-z][a-z0-9-]{2,39}$`      | El código de servicio usa minúsculas, números y guiones, de 3 a 40 caracteres: gestor-documental    |
| Permiso             | `recurso:accion`              | El permiso tiene la forma recurso:accion, en minúsculas: documentos:leer                            |
| Ruta de un endpoint | empieza con `/`, sin espacios | La ruta empieza con / y no lleva espacios: /api/documentos/{id}                                     |
| `Idempotency-Key`   | `[A-Za-z0-9_-]{1,128}`        | La Idempotency-Key usa letras, números, guion y guion bajo, hasta 128 caracteres: 3f2a9c1e-ci-412   |

El mensaje aparece en `errors[].message` del problem+json. Para lograrlo, `servidor.go` cambia el
texto de Huma `expected string to be %s` por `%s`, y cada `patternDescription` del contrato es
una frase completa. Por eso también cambiaron los mensajes que ya existían: nombre de rol,
teléfono y duración del token de prueba.

## 4. Cómo probar

Con la API en dev o test, entrando como `admin@dev.local`. La credencial simulada del
`gestor-documental` solo se acepta con `API_ENV=dev` o `test`: en `prod`, o con cualquier otro
valor, responde 401.

```bash
# Productos, servicios y catálogos (cookie de sesión del administrador)
curl -sc /tmp/c -H 'Content-Type: application/json' \
  -d '{"correo":"admin@dev.local","contrasena":"admin-dev-local","producto":"gestor_documental"}' \
  http://localhost:5161/api/sesiones
curl -sb /tmp/c http://localhost:5161/api/productos
curl -sb /tmp/c 'http://localhost:5161/api/catalogos?producto=gestor_documental'

# Registro del catálogo con la credencial simulada del gestor-documental: su valor está en
# simulado.CredencialGestorDocumental (apps/api/internal/simulado/datos.go)
CREDENCIAL_GESTOR='<valor de simulado.CredencialGestorDocumental>'
curl -s -X PUT http://localhost:5161/api/catalogos/gestor-documental \
  -H "Authorization: Bearer $CREDENCIAL_GESTOR" \
  -H 'Idempotency-Key: prueba-1' -H 'Content-Type: application/json' \
  -d '{"permisos":[{"codigo":"documentos:leer","descripcion":"Listar documentos","endpoints":[{"metodo":"GET","ruta":"/api/documentos"}]}]}'
```

La documentación interactiva está en `/api/docs`. Pruebas automáticas:

- `internal/api/catalogo_test.go`: comportamiento de cada ruta nueva sobre el simulador.
- `internal/api/acceso_*_test.go`: la matriz de acceso, ahora un archivo por recurso y con un
  quinto llamador (la credencial de servicio). `TestMatrizCubreTodasLasOperaciones` exige una
  fila por operación.

## 5. Qué queda simulado y para quién

El simulador no guarda nada: responde con los datos fijos de `internal/simulado/datos.go` y
con lo que trae la petición. Solo recuerda las respuestas por `Idempotency-Key`.

| Datos de ejemplo | Valores                                                                                                                                  |
| ---------------- | ---------------------------------------------------------------------------------------------------------------------------------------- |
| Productos        | `por_defecto` (todos los servicios, roles del seed) y `gestor_documental` (servicio `gestor-documental`)                                 |
| Servicios        | `usuarios-roles` (los 4 permisos propios) y `gestor-documental` (`documentos:leer`, `documentos:operar` y `documentos:auditar` retirado) |
| Roles del gestor | `lector` (`6666…`) y `editor` (`7777…`)                                                                                                  |
| Credencial       | La de `gestor-documental` (id `0d6f3a1c-…`), la única que acepta el simulador, y solo con `API_ENV=dev` o `test`                         |

| Módulo | Qué reemplaza                                                                                                                                                                                                                                                                                   |
| ------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| M2     | `ServicioRegistroServicios`, `ServicioCredenciales` y `ServicioCatalogo`: alta de servicios, emisión con hash, revocación, `ultimo_uso`, autenticación real de `srv_`, registro con E5, E6 y E10, plazo de las `Idempotency-Key`, auditoría y registro de nuestros propios permisos al arrancar |
| M3     | `ServicioProductos` y `ServicioRolesProducto`: CRUD de productos y servicios, roles por producto con E9, asignación, último administrador, alcance del token (E7) y que `/api/roles` y `PUT /api/usuarios/{id}/roles` lean `por_defecto`                                                        |
| M4     | Claim `producto` en el emisor, `Sesion.Producto`, login y renovación por producto, `/api/dev/tokens` que busca roles en el producto pedido y `UsuarioActual.Producto` (hoy el handler responde `por_defecto` si viene vacío)                                                                    |

Cuando las tres implementaciones reales existan, se borra `internal/simulado` y su conexión en
`cmd/api/main.go` y en `internal/api/entorno_test.go`.

## 6. Pendiente de reemplazar

Checklist para M8: cada casilla se marca cuando el módulo indicado entra a `develop` y la
prueba de la última columna pasa con la implementación real, no con el simulador.

### Rutas que hoy responde `internal/simulado`

| Hecho | Rutas                                                                                          | Interfaz (`internal/api/servicios.go`) | Módulo |
| ----- | ---------------------------------------------------------------------------------------------- | -------------------------------------- | ------ |
| [ ]   | `GET /api/servicios`, `POST /api/servicios` y `GET /api/servicios/{servicio}`                  | `ServicioRegistroServicios`            | M2     |
| [ ]   | `GET` y `POST /api/servicios/{servicio}/credenciales`, `DELETE …/credenciales/{id}`            | `ServicioRegistroServicios`            | M2     |
| [ ]   | `PUT /api/catalogos/{servicio}`, con E5, E6, E10 y el plazo de las `Idempotency-Key`           | `ServicioCatalogo`                     | M2     |
| [ ]   | `GET /api/catalogos` y `GET /api/catalogos/{servicio}`                                         | `ServicioCatalogo`                     | M2     |
| [ ]   | `GET` y `POST /api/productos`; `GET`, `PATCH` y `DELETE /api/productos/{producto}`             | `ServicioProductos`                    | M3     |
| [ ]   | `GET` y `PUT /api/productos/{producto}/servicios`                                              | `ServicioProductos`                    | M3     |
| [ ]   | `GET` y `POST /api/productos/{producto}/roles`; `GET`, `PATCH` y `DELETE …/roles/{id}`, con E9 | `ServicioRolesProducto`                | M3     |
| [ ]   | `GET` y `PUT /api/productos/{producto}/usuarios/{id}/roles`, con el último administrador       | `ServicioRolesProducto`                | M3     |

### Comportamientos provisorios

| Hecho | Qué es provisorio                                                                                                                                                                | Dónde está                                             | Módulo |
| ----- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------ | ------ |
| [ ]   | Credencial fija `srv_0d6f3a1c…` del `gestor-documental`, publicada en el repositorio (solo dev y test). Se reemplaza por credenciales emitidas, guardadas como hash y revocables | `simulado.CredencialGestorDocumental` y `Credenciales` | M2     |
| [ ]   | La emisión de credenciales devuelve un secreto al azar que nadie recuerda: no sirve para autenticarse                                                                            | `Servicios.EmitirCredencial`                           | M2     |
| [ ]   | Nuestros propios permisos (`usuarios-roles`) son datos fijos; deben registrarse al arrancar, leyendo `x-permiso` de las operaciones de Huma                                      | `simulado/datos.go`                                    | M2     |
| [ ]   | Ninguna ruta aplica el alcance del token (E7): un token de otro producto debe recibir 403                                                                                        | Rutas `/api/productos/{producto}/…`                    | M3     |
| [ ]   | `GET /api/roles` y `PUT /api/usuarios/{id}/roles` siguen sobre los roles globales; deben actuar sobre `por_defecto`                                                              | `service.Roles` y `service.Usuarios`                   | M3     |
| [ ]   | **El login con `producto` sigue emitiendo el token de `por_defecto`**: solo valida que el producto exista entre los simulados                                                    | `verificarProducto` en `sesiones.go`                   | M4     |
| [ ]   | `POST /api/dev/tokens` con `producto` también emite el token de `por_defecto` y busca los roles por nombre en los globales                                                       | `dev.go` y `Sesiones.EmitirTokenPrueba`                | M4     |
| [ ]   | `ClaimsToken.producto` lo completa el handler con `por_defecto`; el emisor todavía no firma el claim                                                                             | `dev.go` y `service/tokens/emisor.go`                  | M4     |
| [ ]   | `UsuarioActual.producto` sale de `productoOPorDefecto`, porque `service.UsuarioActual.Producto` siempre viene vacío                                                              | `comunes.go` y `service/sesiones.go`                   | M4     |
| [ ]   | La renovación no conserva el producto del token (todavía no hay producto que conservar)                                                                                          | `Sesiones.Renovar`                                     | M4     |
| [ ]   | Las bases ya sembradas no tienen `productos:administrar` en el rol `administrador`                                                                                               | Migración `00003`                                      | M1     |

### Cierre

| Hecho | Qué                                                                                                                                         | Módulo |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| [ ]   | Borrar `internal/simulado` y su conexión en `cmd/api/main.go`, `internal/api/entorno_test.go` y `cmd/api/dev_test.go`                       | M8     |
| [ ]   | Revisar que `catalogo_test.go` y la matriz de acceso pasen contra los services reales; quitar los casos que dependen de los datos simulados | M8     |
| [ ]   | Quitar de este documento y de las descripciones del contrato las menciones a "hasta M4"                                                     | M8     |

## 7. Para M1: permiso nuevo en el seed

El commit `feat(api): agrega productos:administrar al rol administrador del seed` (`a36c8da`)
toca `internal/store/memoria/seed.go` y agrega la constante `PermisoProductosAdministrar` en
`internal/service/modelo.go`. **Consérvalo al actualizar la rama de M1.** Las bases ya
sembradas no lo reciben solas, porque el seed solo inserta lo que falta: la migración `00003`
puede agregarlo al rol `administrador` de `por_defecto`.

## 8. Verificación

- `gofmt`, `go vet ./...` y `go test ./...` (también contra PostgreSQL).
- e2e: solo cambió `recorrido.golden.md`, por `productos:administrar` en los permisos propios
  y en el rol `administrador`.
- `pnpm codegen` sin diferencias y `pnpm verify`.
- `oasdiff breaking` (v1.35.0) contra `main`: sin cambios incompatibles. El changelog tiene 33
  cambios, todos de nivel info.
