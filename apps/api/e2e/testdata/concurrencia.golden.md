# Escenario: altas simultáneas con el mismo correo y ciclo de vida de la cuenta

Protege MF-22 (correo único sin distinguir mayúsculas) y MF-40 (una cuenta no activa no inicia sesión).

## 1. Altas simultáneas

- 20 altas a la vez con carrera@ejemplo.cl, en minúsculas y mayúsculas: 1 × 201, 19 × 409
- correo guardado: carrera@ejemplo.cl
- estado inicial: activo
- cuentas con ese correo en la base: 1

## 2. La cuenta nueva inicia sesión

- login con la contraseña correcta: 200
- roles: []
- permisos: []

## 3. Se le asigna un rol

- crear el rol recepcion_carrera: 201
- asignar el rol a la cuenta: 200
- login otra vez, para que el token traiga el rol: 200
- roles: [recepcion_carrera]
- permisos: [reservas:consultar, reservas:operar]

## 4. Bloqueo

- bloquear la cuenta: 200
- login con la contraseña correcta: 403
- login con una contraseña incorrecta: 401

## 5. Desactivación

- desactivar la cuenta: 204
- estado final: inactivo
- login con la contraseña correcta: 403
- el rol asignado no se puede eliminar: 409
