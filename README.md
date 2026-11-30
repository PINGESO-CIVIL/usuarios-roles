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
con la contraseña `admin-dev-local`. La lista completa está en
[`docs/jwt-de-prueba.md`](docs/jwt-de-prueba.md).

## Comandos

| Comando         | Qué hace                                                              |
| --------------- | --------------------------------------------------------------------- |
| `pnpm codegen`  | Regenera el contrato y los tipos del frontend desde los structs de Go |
| `pnpm test`     | Corre todas las pruebas: API, frontend y spa-server                   |
| `pnpm test:api` | Corre solo las pruebas de la API                                      |
| `pnpm verify`   | Revisa formato, lint y `go vet`                                       |
