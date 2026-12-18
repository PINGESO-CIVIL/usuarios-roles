# JWT de prueba para los otros grupos

Explica cómo conseguir tokens del servicio de Usuarios y Roles y cómo
validarlos en tu servicio. Los usuarios, roles y perfiles se guardan en la base PostgreSQL del
servicio.

- Repositorio: <https://github.com/PINGESO-CIVIL/usuarios-roles>
- Contrato: [`contracts/openapi.yaml`](../contracts/openapi.yaml). Cópialo a
  `contracts/externos/usuarios-roles.yaml` en tu repositorio.

## 1. Levantar el servicio

Con Docker Compose, desde la raíz del repositorio:

```bash
cp .env.example .env
# Completa POSTGRES_PASSWORD y la misma contraseña en DATABASE_URL.
# Deja JWT_LLAVE_PRIVADA_ARCHIVO vacía: en dev el servicio genera su propia llave.
docker compose up -d --build
```

Con eso ya están las cuentas de prueba: la API las carga al arrancar. Si además quieres el
servidor de correo de prueba (Mailpit, bandeja en `http://127.0.0.1:8025`), usa el perfil `dev`:
`docker compose --profile dev up -d --build`.

| Qué                       | Dirección                        |
| ------------------------- | -------------------------------- |
| API                       | `http://localhost:5161`          |
| Documentación interactiva | `http://localhost:5161/api/docs` |
| Aplicación web (login)    | `http://localhost:5160`          |

Sin Docker, con Go 1.26:

```bash
cd apps/api
API_PORT=5161 API_ENV=dev DATABASE_URL=postgres://x:y@localhost:5432/z \
FRONTEND_URL=http://localhost:5160 TZ=America/Santiago \
JWT_EMISOR=pingeso-identidad JWT_AUDIENCIA=pingeso JWT_TTL=15m \
go run ./cmd/api
```

En Windows usa PowerShell y define cada variable con `$env:`, por ejemplo
`$env:TZ='America/Santiago'`, git Bash no le pasa `TZ` a los programas de Windows. Sin Docker
igual necesitas un PostgreSQL con las migraciones de `apps/api/db/migrations` aplicadas, y
`DATABASE_URL` tiene que apuntar a esa base.

**Sobre la llave de firma:** si `JWT_LLAVE_PRIVADA_ARCHIVO` está vacía, cada reinicio crea una
llave nueva con otro `kid`, y los tokens anteriores dejan de servir. Basta con pedir un token
nuevo, `keyfunc` vuelve a descargar el JWKS cuando ve un `kid` que no conoce. Si necesitas que
los tokens sigan sirviendo después de reiniciar, crea una llave fija y apunta la variable a ese
archivo:

```bash
openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out .secretos/jwt.pem
```

`.secretos/` y los archivos `*.pem` no se suben al repositorio.

## 2. Usuarios de prueba

Solo existen con `API_ENV=dev` o `test`.

| Correo                          | Contraseña                      | Rol                       | ID del usuario                         |
| ------------------------------- | ------------------------------- | ------------------------- | -------------------------------------- |
| `admin@dev.local`               | `admin-dev-local`               | `administrador`           | `aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa` |
| `operador@dev.local`            | `operador-dev-local`            | `operador`                | `bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb` |
| `usuario@dev.local`             | `usuario-dev-local`             | `usuario`                 | `cccccccc-cccc-4ccc-8ccc-cccccccccccc` |
| `bloqueado@dev.local`           | `bloqueado-dev-local`           | Ninguno, cuenta bloqueada | `dddddddd-dddd-4ddd-8ddd-dddddddddddd` |
| `lector-documentos@dev.local`   | `lector-documentos-dev-local`   | `lector_documentos`       | `eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee` |
| `operador-documentos@dev.local` | `operador-documentos-dev-local` | `operador_documentos`     | `ffffffff-ffff-4fff-8fff-ffffffffffff` |

`bloqueado@dev.local` sirve para probar el rechazo de una cuenta bloqueada: su login responde
403 "La cuenta no está activa" (con una contraseña incorrecta, el 401 genérico de siempre).

| Rol                   | ID                                     | Permisos                                                       |
| --------------------- | -------------------------------------- | -------------------------------------------------------------- |
| `administrador`       | `11111111-1111-4111-8111-111111111111` | `perfiles:operar`, `roles:administrar`, `usuarios:administrar` |
| `operador`            | `22222222-2222-4222-8222-222222222222` | `perfiles:operar`                                              |
| `usuario`             | `33333333-3333-4333-8333-333333333333` | Ninguno: solo ve su sesión y su perfil                         |
| `lector_documentos`   | `44444444-4444-4444-8444-444444444444` | `documentos:leer`                                              |
| `operador_documentos` | `55555555-5555-4555-8555-555555555555` | `documentos:leer`, `documentos:operar`                         |

Los roles `lector_documentos` y `operador_documentos` y sus cuentas son para que el Gestor
Documental pruebe con el login real.

## 3. Conseguir un token

### Opción A: iniciar sesión, como lo hace el navegador

El login guarda el token en la cookie `sesion` (`HttpOnly`, `Secure`, `SameSite=Lax`,
`Path=/`) y no lo devuelve en el body.

```bash
curl -i -c cookies.txt -H 'Content-Type: application/json' \
  -d '{"correo":"admin@dev.local","contrasena":"admin-dev-local"}' \
  http://localhost:5161/api/sesiones

curl -b cookies.txt http://localhost:5161/api/sesiones/actual
```

### Opción B: `POST /api/dev/tokens`, para llamadas entre servicios

Solo existe con `API_ENV=dev`. Con `test` o `prod` responde 404. Devuelve el token en el body
para que lo uses en `Authorization: Bearer`. Además de los roles de prueba, acepta **permisos
de tu propio servicio** en `permisos_extra`.

```bash
curl -s -H 'Content-Type: application/json' \
  -d '{"roles":["operador"],"permisos_extra":["reservas:operar"],"duracion":"8h"}' \
  http://localhost:5161/api/dev/tokens
```

| Campo            | Obligatorio | Para qué sirve                                                                                                                       |
| ---------------- | ----------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| `roles`          | No          | Nombres de roles que existen. Sus permisos entran al token                                                                           |
| `permisos_extra` | No          | Permisos de tu servicio, con el formato `<recurso>:<accion>` en minúsculas                                                           |
| `usuario_id`     | No          | UUID que irá en `sub`. Si no lo mandas, se inventa uno                                                                               |
| `duracion`       | No          | Cuánto dura el token: de `1m` a `1440m`, o de `1h` a `24h`. Si no lo mandas, dura `15m`. Con otro formato o más de 24 h responde 422 |

Una `duracion` larga evita pedir un token cada 15 minutos mientras desarrollas. Aun así, el
token deja de servir si el servicio se reinicia con una llave temporal (sección 1).

Un token con un `usuario_id` inventado sirve para tu servicio, pero `GET /api/sesiones/actual`
lo rechaza con 401 porque ese usuario no existe aquí. Si necesitas que exista, usa uno de los
IDs de la sección 2.

Respuesta:

```json
{
  "token": "eyJhbGciOiJSUzI1NiIsImtpZCI6Ii4uLiIsInR5cCI6IkpXVCJ9.<payload>.<firma>",
  "expira_en": "2026-11-23T15:15:00Z",
  "claims": { "...": "los mismos de la sección 4" }
}
```

Después, en tus llamadas:

```bash
curl -H "Authorization: Bearer $TOKEN" http://localhost:5161/api/sesiones/actual
```

## 4. Contenido del token

```json
// header
{ "alg": "RS256", "typ": "JWT", "kid": "eTarqguzfSNc6aYMSuIX1nsITVo0zt8xS0by3E3l32g" }
// payload
{
  "iss": "pingeso-identidad",
  "sub": "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
  "aud": ["pingeso"],
  "exp": 1795464900,
  "iat": 1795464000,
  "nbf": 1795464000,
  "jti": "5f2d8a4e-1b3c-4d7e-8f90-a1b2c3d4e5f6",
  "roles": ["operador"],
  "permisos": ["perfiles:operar", "reservas:operar"]
}
```

- `sub` es el UUID del usuario, úsalo para referirte al usuario en tus datos.
- `aud` es un arreglo con un solo valor.
- El token del login dura 15 minutos (`JWT_TTL`). Los de prueba duran lo que pidas en
  `duracion`, hasta 24 h.
- El token no trae el correo ni otros datos personales, si los necesitas, pídelos a
  `GET /api/sesiones/actual` con el mismo token.
- `permisos` junta los permisos de todos sus roles. **Autoriza por permiso, no por nombre de
  rol**, porque los roles los configura cada producto.
- El `kid` cambia cuando cambia la llave, así que no lo dejes fijo en tu código.

## 5. Validar el token en tu servicio

Configura `AUTH_JWKS_URL` según dónde corra tu servicio:

| Tu servicio corre en                       | `AUTH_JWKS_URL`                                                      |
| ------------------------------------------ | -------------------------------------------------------------------- |
| Tu computador, sin Docker                  | `http://localhost:5161/.well-known/jwks.json`                        |
| Docker, con este servicio en tu computador | `http://host.docker.internal:5161/.well-known/jwks.json`             |
| La misma red de Compose                    | `http://backend:8080/.well-known/jwks.json` (el nombre del servicio) |

El JWKS es público y responde con `Cache-Control: public, max-age=300`. Trae un campo extra,
`$schema`, que agrega Huma y que `keyfunc` ignora.

Ejemplo en Go con `github.com/MicahParks/keyfunc/v3 v3.9.1` y `github.com/golang-jwt/jwt/v5
v5.3.1`, probado contra un token y un JWKS de este servicio:

```go
package identidad

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
)

// Claims son los datos que trae el token del servicio de identidad
type Claims struct {
	jwt.RegisteredClaims
	Roles    []string `json:"roles"`
	Permisos []string `json:"permisos"`
}

// Validador valida tokens con el JWKS del servicio de identidad
type Validador struct {
	jwks keyfunc.Keyfunc
}

// NuevoValidador descarga el JWKS de AUTH_JWKS_URL y lo mantiene actualizado
func NuevoValidador(ctx context.Context, jwksURL string) (*Validador, error) {
	k, err := keyfunc.NewDefaultCtx(ctx, []string{jwksURL})
	if err != nil {
		return nil, fmt.Errorf("no se pudo leer el JWKS: %w", err)
	}
	return &Validador{jwks: k}, nil
}

// Validar revisa la firma RS256, iss, aud y exp, y que el token traiga el permiso pedido
func (v *Validador) Validar(token, permiso string) (*Claims, error) {
	claims := &Claims{}
	_, err := jwt.ParseWithClaims(token, claims, v.jwks.Keyfunc,
		jwt.WithValidMethods([]string{"RS256"}), // rechaza alg none y HS256
		jwt.WithIssuer("pingeso-identidad"),
		jwt.WithAudience("pingeso"),
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(30*time.Second),
	)
	if err != nil {
		return nil, fmt.Errorf("token inválido: %w", err) // responder 401
	}
	if !slices.Contains(claims.Permisos, permiso) {
		return nil, errors.New("falta el permiso " + permiso) // responder 403
	}
	return claims, nil
}
```

En tu middleware, lee primero `Authorization: Bearer <token>` y, si no viene, la cookie
`sesion`. Cuando tu servicio llame a otro, reenvía el mismo token en `Authorization`.

## 6. Errores

Todos los errores vienen en formato `application/problem+json` (RFC 9457):

| Estado | Cuándo                                                                                                                                                                                                                                         |
| ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 401    | Sin token, con un token inválido o vencido, con credenciales incorrectas en el login, o al renovar o cambiar la contraseña con una cuenta que ya no está activa                                                                                |
| 403    | El token es válido pero no tiene el permiso del endpoint, la cuenta del login está bloqueada o inactiva, o un cambio con la cookie de sesión viene de un origen no permitido (ni el mismo origen, ni `FRONTEND_URL`, ni `ORIGENES_PERMITIDOS`) |
| 404    | El recurso no existe, o se llama a `/api/dev/tokens` fuera de `dev`                                                                                                                                                                            |
| 409    | Correo o nombre de rol repetido, se intenta borrar un rol asignado o quitar al último administrador                                                                                                                                            |
| 422    | El body o los parámetros no cumplen el contrato, o la contraseña actual no coincide al cambiarla                                                                                                                                               |
| 429    | El login recibió 5 intentos fallidos con ese correo en 15 minutos: queda bloqueado 15 minutos                                                                                                                                                  |

Cada respuesta trae la cabecera `X-Request-Id`. Si tu servicio manda la suya (de 1 a 128
caracteres: letras, números, `.`, `_` o `-`), la API la usa en su log y la devuelve igual, así
una petición se puede seguir entre servicios. Si no la manda, o viene con otro formato, la API
asigna una nueva.

## 7. Renovación y cambio de contraseña

- `POST /api/sesiones/actual/renovacion` vuelve a leer el estado, los roles y los permisos
  del usuario y emite un token nuevo con ellos. Si la cuenta se bloqueó, se desactivó o no
  existe, responde 401 y no entrega cookie nueva: hay que volver a iniciar sesión. Por eso un
  token de `/api/dev/tokens` con un usuario inventado no se puede renovar; pide otro.
- `PUT /api/sesiones/actual/contrasena` verifica la contraseña actual (422 si no coincide),
  valida la nueva (de 8 a 72 bytes) y la guarda. Desde ese momento la anterior deja de servir.
- El login rechaza las contraseñas de más de 72 bytes con el mismo 401 genérico.

## 8. Riesgo aceptado

Si se quita un rol o se bloquea a un usuario, sus tokens ya emitidos siguen sirviendo hasta
que vencen (15 minutos como máximo). Lo que sí cambia es que ya no se pueden renovar.
