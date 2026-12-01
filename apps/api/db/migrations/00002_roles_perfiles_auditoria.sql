-- Roles, permisos de cada rol, asignación de roles, perfiles y auditoría
-- También ajusta usuarios, agrega el estado inactivo, el último acceso y el correo único sin distinguir mayúsculas

-- +goose Up

-- Usuarios
ALTER TABLE usuarios DROP CONSTRAINT usuarios_estado_check;
ALTER TABLE usuarios ADD CONSTRAINT usuarios_estado_check
    CHECK (estado IN ('activo', 'bloqueado', 'inactivo'));

ALTER TABLE usuarios DROP CONSTRAINT usuarios_correo_key;
-- EVIDENCIA EN ROJO (rama descartable): se quita a propósito el índice único sobre lower(correo)

ALTER TABLE usuarios ADD COLUMN ultimo_acceso timestamptz;

-- Roles
CREATE TABLE roles (
    id             uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre         text        NOT NULL UNIQUE CHECK (nombre ~ '^[a-z][a-z0-9_]{2,39}$'),
    descripcion    text        NOT NULL DEFAULT '' CHECK (length(descripcion) <= 200),
    creado_en      timestamptz NOT NULL DEFAULT now(),
    actualizado_en timestamptz NOT NULL DEFAULT now()
);

-- Permisos de cada rol, con formato <recurso>:<accion>
-- Pueden ser del servicio o de otros servicios (por ejemplo reservas:operar), por eso no hay tabla de catálogo
CREATE TABLE rol_permisos (
    rol_id  uuid NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    permiso text NOT NULL CHECK (permiso ~ '^[a-z][a-z0-9_]*:[a-z][a-z0-9_]*$'),
    PRIMARY KEY (rol_id, permiso)
);

-- Roles asignados a cada usuario
-- Un rol asignado no se puede borrar (RESTRICT), igual que la regla del service
CREATE TABLE usuario_roles (
    usuario_id uuid NOT NULL REFERENCES usuarios (id) ON DELETE CASCADE,
    rol_id     uuid NOT NULL REFERENCES roles (id) ON DELETE RESTRICT,
    PRIMARY KEY (usuario_id, rol_id)
);

CREATE INDEX usuario_roles_rol ON usuario_roles (rol_id);

-- Perfil de cada usuario, atributos guarda los campos propios de cada cliente
CREATE TABLE perfiles (
    usuario_id     uuid        PRIMARY KEY REFERENCES usuarios (id) ON DELETE CASCADE,
    nombre         text        NOT NULL CHECK (length(nombre) BETWEEN 1 AND 80),
    apellido       text        NOT NULL CHECK (length(apellido) BETWEEN 1 AND 80),
    telefono       text,
    foto_url       text        CHECK (length(foto_url) <= 500),
    atributos      jsonb       NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(atributos) = 'object'),
    actualizado_en timestamptz NOT NULL DEFAULT now()
);

-- Auditoría: quién hizo qué, sobre qué y cuándo
-- actor_id es el sub del token, y queda vacío si la acción no la hizo un usuario (por ejemplo el seed)
CREATE TABLE auditoria (
    id          bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ocurrido_en timestamptz NOT NULL DEFAULT now(),
    actor_id    uuid,
    accion      text        NOT NULL,
    recurso     text        NOT NULL,
    recurso_id  uuid,
    detalle     jsonb       NOT NULL DEFAULT '{}'
);

CREATE INDEX auditoria_recurso ON auditoria (recurso, recurso_id);
CREATE INDEX auditoria_ocurrido_en ON auditoria (ocurrido_en);

-- +goose Down
DROP TABLE auditoria;
DROP TABLE perfiles;
DROP TABLE usuario_roles;
DROP TABLE rol_permisos;
DROP TABLE roles;

ALTER TABLE usuarios DROP COLUMN ultimo_acceso;

-- (el índice no existe en esta rama)
ALTER TABLE usuarios ADD CONSTRAINT usuarios_correo_key UNIQUE (correo);

UPDATE usuarios SET estado = 'bloqueado' WHERE estado = 'inactivo';
ALTER TABLE usuarios DROP CONSTRAINT usuarios_estado_check;
ALTER TABLE usuarios ADD CONSTRAINT usuarios_estado_check
    CHECK (estado IN ('activo', 'bloqueado'));
