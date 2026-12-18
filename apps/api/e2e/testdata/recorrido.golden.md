# Recorrido del contrato

Cada operación del contrato con sus respuestas esperadas, incluidos los rechazos.

## Usuarios

- crear ana@recorrido.cl con el rol operador: 201
- roles de ana: [operador]
- crear beto@recorrido.cl sin roles: 201
- crear ANA@Recorrido.cl (correo repetido): 409
- crear con un correo inválido: 422
- crear con una contraseña de 7 caracteres: 422
- crear con un rol que no existe: 422
- listar filtrando por correo (sin distinguir mayúsculas): 200
- correos: ana@recorrido.cl, beto@recorrido.cl
- listar la página 2 de a 1: 200
- correos: beto@recorrido.cl
- página, límite, total y páginas: [2 1 2 2]
- listar con un estado desconocido: 422
- listar con un límite sobre 100: 422
- listar filtrando por % (texto literal, no comodín): 200
- total: 0
- listar filtrando por un byte nulo: 422
- ver a ana: 200
- ver un usuario que no existe: 404
- ver con un id que no es UUID: 422
- cambiar el correo de beto: 200
- correo guardado: roberto@recorrido.cl
- cambiar el correo de beto al de ana: 409
- bloquear a beto: 200
- bloqueados: roberto@recorrido.cl
- reactivar a beto: 200
- editar sin campos: 422
- editar un usuario que no existe: 404
- bloquear al único administrador activo: 409
- desactivar al único administrador activo: 409
- quitarle el rol al único administrador activo: 409
- desactivar un usuario que no existe: 404

## Roles y permisos

- catálogo de permisos: 200
- permisos propios: [perfiles:operar, productos:administrar, roles:administrar, usuarios:administrar]
- listar roles: 200
- roles del seed: administrador [perfiles:operar, productos:administrar, roles:administrar, usuarios:administrar]; operador [perfiles:operar]; usuario []
- crear auditor_recorrido: 201
- permisos: [informes:consultar, informes:exportar]
- crear auditor_recorrido otra vez: 409
- crear con un nombre en mayúsculas: 422
- crear con un permiso sin formato: 422
- crear con un byte nulo en la descripción: 422
- ver auditor_recorrido: 200
- ver un rol que no existe: 404
- cambiar la descripción y los permisos: 200
- permisos: [informes:consultar]
- editar solo la descripción: 200
- editar sin campos: 422
- editar un rol que no existe: 404
- editar el rol administrador: 409
- eliminar el rol administrador: 409

## Asignación de roles

- asignar operador y auditor_recorrido a ana: 200
- ver los roles de ana: 200
- roles de ana: [auditor_recorrido, operador]
- asignar un rol que no existe: 422
- asignar roles a un usuario que no existe: 404
- ver los roles de un usuario que no existe: 404
- eliminar auditor_recorrido mientras ana lo tiene: 409
- dejar a ana solo con operador: 200
- eliminar auditor_recorrido: 204
- ver el rol eliminado: 404
- eliminarlo otra vez: 404

## Perfiles

- ver el perfil de ana, que todavía no tiene: 404
- guardar el perfil de ana: 200
- ver el perfil de ana: 200
- nombre, apellido y atributos: Ana · Pérez · [estatura_cm]
- guardar con un teléfono inválido: 422
- guardar sin apellido: 422
- guardar con un byte nulo en el nombre: 422
- guardar con un carácter nulo en los atributos: 422
- guardar el perfil de un usuario que no existe: 404
- ver el perfil de un usuario que no existe: 404
- usuario@dev.local ve su propio perfil: 200
- usuario@dev.local edita su propio perfil: 200
- usuario@dev.local ve el perfil de ana: 403
- usuario@dev.local edita el perfil de ana: 403
- operador@dev.local (perfiles:operar) ve el perfil de ana: 200

## Sesión, renovación y contraseña

- login de roberto@recorrido.cl: 200
- renovar la sesión: 200
- la renovación fija la cookie de sesión: true
- la sesión renovada sirve: 200
- cambiar la contraseña con una nueva de 7 caracteres: 422
- cambiar la contraseña con una actual incorrecta: 422
- cambiar la contraseña: 204
- login con la contraseña nueva: 200
- login con la contraseña anterior: 401
- renovar sin sesión: 401
- bloquear a roberto con su sesión abierta: 200
- roberto renueva su sesión: 401

## Salud y JWKS

- GET /healthz: 200
- GET /readyz: 200
- GET /api/docs (se publica en test): 200
- GET /.well-known/jwks.json sin sesión: 200
- Cache-Control: public, max-age=300
- llave: RSA sig RS256
