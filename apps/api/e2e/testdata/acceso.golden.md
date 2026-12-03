# Rechazos de autenticación y autorización

Los tokens se fabrican en la prueba con la misma llave de la API, salvo donde se indica.

## Autenticación (GET /api/usuarios)

- sin token: 401
- con Authorization: Basic: 401
- token que no es un JWT: 401
- token fabricado con la llave de la API y los datos correctos (control): 200
- el mismo token con el contenido alterado: 401
- vencido hace una hora: 401
- sin exp: 401
- emitido una hora en el futuro: 401
- con otra audiencia: 401
- con otro emisor: 401
- con un kid desconocido: 401
- firmado con otra llave y nuestro kid: 401
- firmado con HS256: 401
- con un sub que no es UUID: 401
- sesión actual de un usuario que no existe: 401
- login de bloqueado@dev.local, la cuenta bloqueada del seed: 403
- login de bloqueado@dev.local con una contraseña incorrecta: 401

## Autorización

- operador lista usuarios (falta usuarios:administrar): 403
- operador crea un rol (falta roles:administrar): 403
- usuario asigna roles (falta roles:administrar): 403
- usuario ve su sesión: 200
- token con permisos de más, pero sin roles:administrar, crea un rol: 403

## Herramientas de desarrollo

- POST /api/dev/tokens con API_ENV=test: 404
