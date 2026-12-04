# Escenario: una línea de log en JSON por petición

Cada petición queda en el log con servicio, version, request_id, metodo, ruta, estado y duracion_ms.

## Peticiones

- login con X-Request-Id propio: 200
- la respuesta trae el mismo X-Request-Id: true
- listar usuarios con Authorization: Bearer: 200
- login con una contraseña equivocada: 401
- healthz sin X-Request-Id: 200
- la API asigna un X-Request-Id: true

## Log de la API

- e2e-registro-login: POST /api/sesiones 200, campos completos: true
- e2e-registro-bearer: GET /api/usuarios 200, campos completos: true
- e2e-registro-fallido: POST /api/sesiones 401, campos completos: true
