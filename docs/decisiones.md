# Decisiones y desviaciones del DAS

Aquí se registra en qué se aparta el servicio del documento DAS (Desarrollo de
Microservicios) y por qué

Última actualización: 3 de diciembre de 2026.

## Desviaciones

| Qué cambiamos                                                                                                                                           | Qué pide el DAS                              | Por qué                                                                                                                                                           | Estado    |
| ------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------- |
| Go 1.26.11                                                                                                                                              | Go 1.26.5                                    | La 1.26.5 tiene vulnerabilidades en la librería estándar que detecta govulncheck. La 1.26.11 es un parche de la misma versión                                     | Pendiente |
| `golang.org/x/crypto` v0.58.0                                                                                                                           | v0.54.0                                      | La v0.54.0 tiene una vulnerabilidad alta (CVE-2026-56854) y el DAS no permite hallazgos altos o críticos que tengan corrección                                    | Pendiente |
| vite 8.1.6, vitest y `@vitest/coverage-v8` 4.1.12                                                                                                       | vite 8.1.5 y vitest 4.1.10                   | Con las versiones del DAS, `pnpm audit` encuentra vulnerabilidades altas (GHSA-587h-7wmj-h5pm)                                                                    | Pendiente |
| goose v3.24.1 compilado desde su propio módulo (`apps/api/herramientas/goose`), solo con el driver de PostgreSQL y con brotli v1.2.7 y compress v1.20.2 | `go install` de goose v3.24.1                | Con `go install`, la imagen de migraciones queda con 28 vulnerabilidades altas o críticas. Así se mantiene la versión del DAS sin vulnerabilidades                | Pendiente |
| Gitleaks con su CLI, versión 8.30.1                                                                                                                     | `gitleaks/gitleaks-action`                   | La action pide licencia cuando el repositorio es de una organización y dejó de funcionar con el traspaso                                                          | Pendiente |
| Proyecto de SonarCloud creado a mano (`catalinacovarrubias_usuarios-roles`), sin vínculo con GitHub                                                     | Proyecto vinculado al repositorio            | Después del traspaso, el proyecto vinculado no podía leer los PR de la organización. El ayudante nos indicó resolverlo como pudiéramos                            | Pendiente |
| Dependencias que no están en la tabla del DAS: `google/uuid` y las del frontend (lista abajo)                                                           | Solo las de la tabla                         | Se usan para los identificadores, las pruebas, los componentes de shadcn, los mocks y las fuentes                                                                 | Pendiente |
| Dependencias del frontend en `apps/web/package.json`, no todas en el catalog                                                                            | Todas en el catalog de `pnpm-workspace.yaml` | El DAS se contradice: la sección 9 pide el catalog y la tabla de la sección 3 las pone en `apps/web/package.json`                                                 | Pendiente |
| Microcomponentes en `src/componentes/`                                                                                                                  | `src/features/` en el árbol de la sección 3  | El DAS se contradice: la sección de microcomponentes dice `src/componentes/`, y seguimos esa                                                                      | Pendiente |
| Sin Prism ni react-router                                                                                                                               | Prism para los mocks                         | Los mocks del frontend se hacen con MSW, que el DAS también permite, y la aplicación no tiene rutas                                                               | Pendiente |
| El `spa-server` reenvía también `/.well-known`                                                                                                          | Solo `/api`                                  | Así el JWKS queda en el mismo origen que la aplicación                                                                                                            | Pendiente |
| Una línea corregida en `src/components/ui/`                                                                                                             | No editar lo que genera shadcn               | La CLI de shadcn generó un import roto (`from "cn"` en vez de `@/lib/utils`)                                                                                      | Pendiente |
| La cobertura de Go que lee SonarCloud suma la del e2e y la de las pruebas unitarias                                                                     | 60 % de cobertura medida desde el e2e        | El Quality Gate de SonarCloud (el predeterminado) exige 80 % en el código nuevo, y parte del código, como `store/memoria`, solo lo ejecutan las pruebas unitarias | Pendiente |

### Dependencias del frontend que no están en la tabla del DAS

Todas van con versión exacta.

| Paquete                                                                 | Versión                        |
| ----------------------------------------------------------------------- | ------------------------------ |
| `@fontsource-variable/atkinson-hyperlegible-next` y `-mono`             | 5.3.0                          |
| `@vitest/coverage-v8`                                                   | 4.1.12                         |
| `@testing-library/react`, `dom`, `user-event` y `jest-dom`              | 16.3.3, 10.4.2, 14.6.8 y 7.0.1 |
| `jsdom`                                                                 | 30.1.3                         |
| `@types/react`, `@types/react-dom` y `@types/node`                      | 19.2.18, 19.2.7 y 22.20.5      |
| `yaml`                                                                  | 2.9.1                          |
| `class-variance-authority`, `clsx`, `tailwind-merge` y `tw-animate-css` | 0.7.1, 2.1.1, 3.7.0 y 1.4.0    |
| `lucide-react`                                                          | 1.70.0                         |
| CLI `shadcn` (no se instala, se usa con `pnpm dlx`)                     | 4.23.0                         |

## Decisiones dentro de lo que permite el DAS

| Decisión                                                                                                                                                                                                                                                                  | Qué permite el DAS                               | Por qué                                                                                                                                                                                                                                |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| El e2e usa `TEST_DATABASE_URL` y crea su propia base, `usuarios_roles_e2e`, en ese servidor. No usa Testcontainers. En el CI es el mismo PostgreSQL que levanta el job `calidad` para las pruebas del store                                                               | Testcontainers o `TEST_DATABASE_URL` (sección 9) | Testcontainers agrega decenas de dependencias nuevas que Trivy revisa en cada PR. La base propia evita chocar con las pruebas del store, que borran el esquema de su base                                                              |
| Perfil `dev` de Docker Compose con los servicios `seed` y `mailpit`. `seed` es el subcomando `seed` del binario de la API: carga en una transacción los roles y las cuentas de prueba que falten y termina. La API sigue cargando el seed sola con `API_ENV=dev` o `test` | Perfil `dev` con seed y Mailpit (sección 4)      | Los otros grupos levantan el servicio con `docker compose up` sin perfil y necesitan las cuentas de prueba, así que el seed automático se mantiene. El seed revisa cada elemento por id: correrlo varias veces no duplica nada         |
| Mailpit v1.31.3 fijado por el digest del índice multi-arquitectura (`sha256:ed9b00c609e77e99c79b93f1178255ebc271868920f2c69a8d166bd5634ed10d`), con la bandeja web solo en `127.0.0.1:8025`                                                                               | Mailpit en el perfil `dev`                       | El digest asegura la misma imagen en amd64 y arm64. Trivy encuentra 10 hallazgos HIGH con arreglo en sus paquetes de Alpine (3 de diciembre). No es una imagen nuestra: solo corre en el perfil `dev`, nunca en el CI ni en producción |

## Acuerdos del equipo

- **Dependabot:** sus PR no se unen antes del 4 de diciembre, porque cambian versiones que
  fija el DAS. Falta acordar si se cierran o se dejan abiertos.
