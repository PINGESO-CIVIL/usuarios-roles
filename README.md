# MS Usuarios y Roles

Servicio base de autenticación, usuarios, roles y perfiles. Emite los JWT que validan los demás servicios.

## Evidencia

- Pipeline: https://github.com/PINGESO-CIVIL/usuarios-roles/actions
- SonarQube: https://sonarcloud.io/project/overview?id=catalinacovarrubias_usuarios-roles
- Contrato: [`contracts/openapi.yaml`](contracts/openapi.yaml)
- Modos de falla: [`docs/modos-de-falla.md`](docs/modos-de-falla.md)
- Desviaciones del DAS: [`docs/decisiones.md`](docs/decisiones.md)
- JWT de prueba para los otros grupos: [`docs/jwt-de-prueba.md`](docs/jwt-de-prueba.md)

## Puertos locales

| Componente | URL                            |
| ---------- | ------------------------------ |
| API        | http://localhost:5161          |
| Docs API   | http://localhost:5161/api/docs |
| Web        | http://localhost:5160          |

## Puesta en marcha

```bash
pnpm install
pnpm exec lefthook install
cp .env.example .env   # completar los valores replace-with-*
docker compose up -d --build
```

En `.env`, `JWT_LLAVE_PRIVADA_ARCHIVO` va vacía en desarrollo: el servicio genera una llave al
arrancar. La contraseña de `POSTGRES_PASSWORD` tiene que ser la misma que va en `DATABASE_URL`.

Para entrar a la app web se pueden usar los usuarios de prueba, por ejemplo `admin@dev.local`
con la contraseña `admin-dev-local`. `bloqueado@dev.local` (`bloqueado-dev-local`) es una
cuenta bloqueada para ver el 403. La lista completa está en
[`docs/jwt-de-prueba.md`](docs/jwt-de-prueba.md).

### Perfil `dev`

```bash
docker compose --profile dev up -d --build
docker compose --profile dev down
```

Además de lo anterior, levanta dos servicios:

- `seed`: carga los roles y las cuentas de prueba que falten y termina. La API también las carga
  sola al arrancar con `API_ENV=dev` o `test`, así que sin el perfil igual existen. Correr el
  seed varias veces no duplica nada.
- `mailpit`: servidor de correo de prueba, con su bandeja en http://127.0.0.1:8025.

Sin `--profile dev` no se levanta ninguno de los dos.

## Para los servicios que nos consumen

El servicio no depende de otros servicios, solo de su propia base PostgreSQL.

| Qué                               | Valor                                                                              |
| --------------------------------- | ---------------------------------------------------------------------------------- |
| Imagen de la API                  | `ghcr.io/pingeso-civil/usuarios-roles-api` (tags: SHA corto del commit y `latest`) |
| Imagen de migraciones             | `ghcr.io/pingeso-civil/usuarios-roles-migrate` (mismos tags)                       |
| `AUTH_JWKS_URL` dentro de Compose | `http://usuarios-roles-api:8080/.well-known/jwks.json`                             |
| Emisor (`iss`)                    | `pingeso-identidad`                                                                |
| Audiencia (`aud`)                 | `pingeso`                                                                          |
| Algoritmo                         | `RS256`                                                                            |
| Duración del token                | 15 minutos                                                                         |

Variables de entorno que necesita la API: `API_PORT`, `API_ENV`, `DATABASE_URL`, `FRONTEND_URL`,
`TZ`, `JWT_EMISOR`, `JWT_AUDIENCIA`, `JWT_TTL` y `JWT_LLAVE_PRIVADA_ARCHIVO` (ruta al PEM con la
llave RSA de 2048 bits). En [`compose.integracion.yaml`](compose.integracion.yaml) están todas con
los valores del entorno integrado: se pueden copiar los servicios `usuarios-roles-*` al compose
de cada grupo.

**Orígenes del front.** Las operaciones que cambian datos con la cookie de sesión (por ejemplo,
cerrar sesión) se rechazan con 403 si el `Origin` del navegador no está permitido. Se aceptan:

- el mismo origen que atiende la petición: si tu front reenvía `/api` a la API con un proxy que
  conserva el `Host` (como nuestro `spa-server` o el proxy de Vite), no hay que configurar nada;
- el origen de `FRONTEND_URL`;
- los de `ORIGENES_PERMITIDOS`: lista opcional separada por comas, cada valor
  `esquema://host[:puerto]` sin ruta (por ejemplo `http://localhost:5160,http://127.0.0.1:5160`).
  No acepta `*` ni comodines, y si un valor es inválido la API no arranca. Solo con `API_ENV=dev`,
  si está vacía, se aceptan `http://localhost:5160` y `http://127.0.0.1:5160`.

Para el navegador `localhost` y `127.0.0.1` son orígenes distintos: si tu front se abre de las dos
formas, pon las dos en la lista. Las llamadas con `Authorization: Bearer` y sin cookie no se revisan.

Con `API_ENV=test` el login es el real y se cargan las cuentas de prueba de
[`docs/jwt-de-prueba.md`](docs/jwt-de-prueba.md). `POST /api/dev/tokens` no existe en ese
ambiente.

### Entorno integrado

```bash
mkdir .secretos
openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out .secretos/jwt.pem
docker compose -f compose.integracion.yaml up -d
docker compose -f compose.integracion.yaml down -v
```

## Comandos

| Comando            | Qué hace                                                                                                        |
| ------------------ | --------------------------------------------------------------------------------------------------------------- |
| `pnpm codegen`     | Regenera el contrato y los tipos del frontend desde los structs de Go                                           |
| `pnpm test`        | Corre todas las pruebas: API, frontend y spa-server                                                             |
| `pnpm test:api`    | Corre solo las pruebas de la API                                                                                |
| `pnpm test:api:tz` | Corre las pruebas de la API con `TZ=UTC` y con `TZ=Pacific/Auckland` (Linux o macOS; en Windows Go ignora `TZ`) |
| `pnpm verify`      | Revisa formato, lint y `go vet`                                                                                 |

## Pruebas e2e

El e2e de la API (`apps/api/e2e/`) compila el binario real, crea desde cero la base
`usuarios_roles_e2e`, aplica las migraciones con goose, levanta la API con `API_ENV=test` y le
habla por HTTP. Necesita un PostgreSQL en `TEST_DATABASE_URL`, con un usuario que pueda crear
bases. El e2e no toca la base de esa URL, que usan las pruebas del store.

```bash
docker run -d --name pg-pruebas -e POSTGRES_USER=pruebas -e POSTGRES_PASSWORD=pruebas \
  -e POSTGRES_DB=pruebas -p 127.0.0.1:55432:5432 \
  postgres:17.11@sha256:ff87138949ad9a46f32ff23bd6852b52ce024a13dffe9b4087be98292cdd3b4f
export TEST_DATABASE_URL='postgres://pruebas:pruebas@127.0.0.1:55432/pruebas?sslmode=disable'
pnpm test:e2e:api
```

En PowerShell la variable se define con `$env:TEST_DATABASE_URL='...'`. Con la misma variable,
`pnpm test:api` también corre las pruebas del store contra PostgreSQL.

| Comando                       | Qué hace                                                                              |
| ----------------------------- | ------------------------------------------------------------------------------------- |
| `pnpm test:e2e:api`           | Corre el e2e, en cualquier sistema                                                    |
| `pnpm test:api:cobertura`     | Corre las pruebas unitarias de la API y guarda su cobertura en `.cobertura-unitarias` |
| `pnpm test:e2e:api:cobertura` | Corre el e2e y guarda la cobertura de la API en `.cobertura-e2e`                      |
| `pnpm cobertura:api`          | Suma las dos coberturas en `coverage.out`, que lee SonarQube, y muestra el total      |

Los tres de cobertura funcionan solo en Linux o macOS y los usa el CI, en ese orden. La
cobertura del e2e necesita que la API se apague con SIGTERM para escribirla, y Windows no puede
enviar esa señal a otro proceso: en Windows el e2e corre igual, pero sin cobertura. La suma con
las unitarias es una desviación del DAS registrada en [`docs/decisiones.md`](docs/decisiones.md).

Cada escenario termina en un reporte en Markdown (solo pasos y códigos de estado, sin ids,
tokens ni fechas) que se compara con su golden en `apps/api/e2e/testdata/`. Si un cambio de
comportamiento es intencional, se regenera con `cd apps/api && go test -count=1 ./e2e/ -e2e -update`
y el diff del golden se revisa en el PR.
