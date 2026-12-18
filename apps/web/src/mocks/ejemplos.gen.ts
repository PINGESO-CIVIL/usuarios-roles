// Generado por scripts/generar-mocks.mjs desde contracts/openapi.yaml. No editar a mano:
// se regenera con `pnpm codegen`.
import type { components } from "@/api/esquema"

type Esquemas = components["schemas"]

export const ejemplos = {
  AsignacionRoles: {
    "roles": [
      "11111111-1111-4111-8111-111111111111"
    ]
  },
  AsignacionServicios: {
    "servicios": [
      "gestor-documental"
    ]
  },
  CambiosProducto: {
    "nombre": "Gestor Documental"
  },
  CambiosRol: {},
  CambiosUsuario: {
    "correo": "ana@ejemplo.cl"
  },
  CatalogoServicio: {
    "permisos": [
      {
        "codigo": "documentos:leer",
        "descripcion": "Listar y descargar documentos",
        "endpoints": [
          {
            "metodo": "GET",
            "ruta": "/api/documentos/{id}"
          }
        ],
        "estado": "activo"
      }
    ],
    "servicio": {
      "codigo": "gestor-documental",
      "nombre": "Gestor Documental"
    }
  },
  ClaimsToken: {
    "aud": [
      "pingeso"
    ],
    "exp": 0,
    "iat": 0,
    "iss": "pingeso-identidad",
    "jti": "00000000-0000-4000-8000-000000000000",
    "nbf": 0,
    "permisos": [
      "perfiles:operar",
      "reservas:operar"
    ],
    "producto": "por_defecto",
    "roles": [
      "operador"
    ],
    "sub": "00000000-0000-4000-8000-000000000000"
  },
  Credencial: {
    "creada_en": "2026-01-15T12:00:00Z",
    "descripcion": "CI del Gestor Documental",
    "id": "0d6f3a1c-9b8e-4f7a-a2c5-d8e1f4b7a0c3",
    "prefijo": "srv_0d6f3a1c9b8e4f7aa2c5d8e1f4b7a0c3"
  },
  CredencialEmitida: {
    "creada_en": "2026-01-15T12:00:00Z",
    "descripcion": "CI del Gestor Documental",
    "id": "0d6f3a1c-9b8e-4f7a-a2c5-d8e1f4b7a0c3",
    "prefijo": "srv_0d6f3a1c9b8e4f7aa2c5d8e1f4b7a0c3",
    "secreto": "srv_0d6f3a1c9b8e4f7aa2c5d8e1f4b7a0c3_Jm9vYmFyLXNvbG8tZWplbXBsby1uby1lcy1zZWNyZXRv"
  },
  DatosPerfil: {
    "apellido": "Pérez",
    "foto_url": "https://boveda.example.cl/archivos/foto.jpg",
    "nombre": "Ana",
    "telefono": "+56912345678"
  },
  Endpoint: {
    "metodo": "GET",
    "ruta": "/api/documentos/{id}"
  },
  ErrorDetail: {},
  ErrorModel: {
    "detail": "Property foo is required but is missing.",
    "instance": "https://example.com/error-log/abc123",
    "status": 400,
    "title": "Bad Request",
    "type": "https://example.com/errors/example"
  },
  JWK: {
    "alg": "RS256",
    "e": "AQAB",
    "kid": "texto",
    "kty": "RSA",
    "n": "texto",
    "use": "sig"
  },
  JWKS: {
    "keys": [
      {
        "alg": "RS256",
        "e": "AQAB",
        "kid": "texto",
        "kty": "RSA",
        "n": "texto",
        "use": "sig"
      }
    ]
  },
  ListaCatalogos: {
    "datos": [
      {
        "permisos": [
          {
            "codigo": "documentos:leer",
            "descripcion": "Listar y descargar documentos",
            "endpoints": [
              {
                "metodo": null,
                "ruta": null
              }
            ],
            "estado": "activo"
          }
        ],
        "servicio": {
          "codigo": "gestor-documental",
          "nombre": "Gestor Documental"
        }
      }
    ]
  },
  ListaCredenciales: {
    "datos": [
      {
        "creada_en": "2026-01-15T12:00:00Z",
        "descripcion": "CI del Gestor Documental",
        "id": "0d6f3a1c-9b8e-4f7a-a2c5-d8e1f4b7a0c3",
        "prefijo": "srv_0d6f3a1c9b8e4f7aa2c5d8e1f4b7a0c3"
      }
    ]
  },
  ListaPermisos: {
    "datos": [
      {
        "codigo": "usuarios:administrar",
        "descripcion": "Crear, editar, desactivar y listar usuarios"
      }
    ]
  },
  ListaProductos: {
    "datos": [
      {
        "actualizado_en": "2026-01-15T12:00:00Z",
        "codigo": "gestor_documental",
        "creado_en": "2026-01-15T12:00:00Z",
        "descripcion": "Aplicación del Gestor Documental",
        "nombre": "Gestor Documental",
        "servicios": [
          {
            "codigo": "gestor-documental",
            "nombre": "Gestor Documental"
          }
        ]
      }
    ]
  },
  ListaRoles: {
    "datos": [
      {
        "actualizado_en": "2026-01-15T12:00:00Z",
        "creado_en": "2026-01-15T12:00:00Z",
        "descripcion": "Administra usuarios, roles y perfiles",
        "id": "11111111-1111-4111-8111-111111111111",
        "nombre": "administrador",
        "permisos": [
          "perfiles:operar",
          "roles:administrar",
          "usuarios:administrar"
        ],
        "producto": "por_defecto"
      }
    ]
  },
  ListaServicios: {
    "datos": [
      {
        "codigo": "gestor-documental",
        "creado_en": "2026-01-15T12:00:00Z",
        "descripcion": "Carga, consulta y auditoría de documentos",
        "nombre": "Gestor Documental",
        "permisos_activos": 2
      }
    ]
  },
  ListaUsuarios: {
    "datos": [
      {
        "actualizado_en": "2026-01-15T12:00:00Z",
        "correo": "admin@dev.local",
        "creado_en": "2026-01-15T12:00:00Z",
        "estado": "activo",
        "id": "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
        "roles": [
          {
            "id": "11111111-1111-4111-8111-111111111111",
            "nombre": "administrador"
          }
        ]
      }
    ],
    "paginacion": {
      "limite": 20,
      "pagina": 1,
      "total": 57,
      "total_paginas": 3
    }
  },
  Paginacion: {
    "limite": 20,
    "pagina": 1,
    "total": 57,
    "total_paginas": 3
  },
  Perfil: {
    "actualizado_en": "2026-01-15T12:00:00Z",
    "apellido": "Pérez",
    "atributos": {},
    "foto_url": "https://boveda.example.cl/archivos/foto.jpg",
    "nombre": "Ana",
    "telefono": "+56912345678",
    "usuario_id": "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
  },
  Permiso: {
    "codigo": "usuarios:administrar",
    "descripcion": "Crear, editar, desactivar y listar usuarios"
  },
  PermisoCatalogo: {
    "codigo": "documentos:leer",
    "descripcion": "Listar y descargar documentos",
    "endpoints": [
      {
        "metodo": "GET",
        "ruta": "/api/documentos/{id}"
      }
    ],
    "estado": "activo"
  },
  PermisoDeclarado: {
    "codigo": "usuarios:administrar",
    "descripcion": "Listar y descargar documentos",
    "endpoints": [
      {
        "metodo": "GET",
        "ruta": "/api/documentos/{id}"
      }
    ]
  },
  Producto: {
    "actualizado_en": "2026-01-15T12:00:00Z",
    "codigo": "gestor_documental",
    "creado_en": "2026-01-15T12:00:00Z",
    "descripcion": "Aplicación del Gestor Documental",
    "nombre": "Gestor Documental",
    "servicios": [
      {
        "codigo": "gestor-documental",
        "nombre": "Gestor Documental"
      }
    ]
  },
  Renovacion: {
    "expira_en": "2026-01-15T12:00:00Z"
  },
  ResultadoCatalogo: {
    "actualizados": [],
    "agregados": [
      "documentos:compartir"
    ],
    "permisos": [
      {
        "codigo": "documentos:leer",
        "descripcion": "Listar y descargar documentos",
        "endpoints": [
          {
            "metodo": "GET",
            "ruta": "/api/documentos/{id}"
          }
        ],
        "estado": "activo"
      }
    ],
    "reactivados": [],
    "retirados": [],
    "servicio": "gestor-documental"
  },
  Rol: {
    "actualizado_en": "2026-01-15T12:00:00Z",
    "creado_en": "2026-01-15T12:00:00Z",
    "descripcion": "Administra usuarios, roles y perfiles",
    "id": "11111111-1111-4111-8111-111111111111",
    "nombre": "administrador",
    "permisos": [
      "perfiles:operar",
      "roles:administrar",
      "usuarios:administrar"
    ],
    "producto": "por_defecto"
  },
  RolResumen: {
    "id": "11111111-1111-4111-8111-111111111111",
    "nombre": "administrador"
  },
  RolesAsignados: {
    "roles": [
      {
        "id": "11111111-1111-4111-8111-111111111111",
        "nombre": "administrador"
      }
    ]
  },
  SaludRespuestaBody: {
    "estado": "ok"
  },
  Servicio: {
    "codigo": "gestor-documental",
    "creado_en": "2026-01-15T12:00:00Z",
    "descripcion": "Carga, consulta y auditoría de documentos",
    "nombre": "Gestor Documental",
    "permisos_activos": 2
  },
  ServicioResumen: {
    "codigo": "gestor-documental",
    "nombre": "Gestor Documental"
  },
  ServiciosProducto: {
    "servicios": [
      {
        "codigo": "gestor-documental",
        "nombre": "Gestor Documental"
      }
    ]
  },
  SolicitudCambioContrasena: {
    "contrasena_actual": "admin-dev-local",
    "contrasena_nueva": "una-clave-nueva-segura"
  },
  SolicitudCatalogo: {
    "permisos": [
      {
        "codigo": "usuarios:administrar",
        "descripcion": "Listar y descargar documentos",
        "endpoints": [
          {
            "metodo": "GET",
            "ruta": "/api/documentos/{id}"
          }
        ]
      }
    ]
  },
  SolicitudCrearProducto: {
    "codigo": "gestor_documental",
    "descripcion": "Aplicación del Gestor Documental",
    "nombre": "Gestor Documental"
  },
  SolicitudCrearRol: {
    "descripcion": "Atiende la recepción",
    "nombre": "recepcionista",
    "permisos": [
      "usuarios:administrar"
    ]
  },
  SolicitudCrearServicio: {
    "codigo": "gestor-documental",
    "descripcion": "Carga, consulta y auditoría de documentos",
    "nombre": "Gestor Documental"
  },
  SolicitudCrearUsuario: {
    "contrasena": "una-clave-segura",
    "correo": "ana@ejemplo.cl"
  },
  SolicitudCredencial: {
    "descripcion": "CI del Gestor Documental"
  },
  SolicitudSesion: {
    "contrasena": "admin-dev-local",
    "correo": "admin@dev.local",
    "producto": "gestor_documental"
  },
  SolicitudTokenPrueba: {
    "duracion": "2h",
    "producto": "gestor_documental",
    "roles": [
      "operador"
    ],
    "usuario_id": "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
  },
  TokenPrueba: {
    "claims": {
      "aud": [
        "pingeso"
      ],
      "exp": 0,
      "iat": 0,
      "iss": "pingeso-identidad",
      "jti": "00000000-0000-4000-8000-000000000000",
      "nbf": 0,
      "permisos": [
        "perfiles:operar",
        "reservas:operar"
      ],
      "producto": "por_defecto",
      "roles": [
        "operador"
      ],
      "sub": "00000000-0000-4000-8000-000000000000"
    },
    "expira_en": "2026-01-15T12:00:00Z",
    "token": "texto"
  },
  Usuario: {
    "actualizado_en": "2026-01-15T12:00:00Z",
    "correo": "admin@dev.local",
    "creado_en": "2026-01-15T12:00:00Z",
    "estado": "activo",
    "id": "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
    "roles": [
      {
        "id": "11111111-1111-4111-8111-111111111111",
        "nombre": "administrador"
      }
    ]
  },
  UsuarioActual: {
    "actualizado_en": "2026-01-15T12:00:00Z",
    "correo": "admin@dev.local",
    "creado_en": "2026-01-15T12:00:00Z",
    "estado": "activo",
    "expira_en": "2026-01-15T12:00:00Z",
    "id": "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
    "permisos": [
      "perfiles:operar",
      "roles:administrar",
      "usuarios:administrar"
    ],
    "producto": "por_defecto",
    "roles": [
      {
        "id": "11111111-1111-4111-8111-111111111111",
        "nombre": "administrador"
      }
    ]
  },
} satisfies { [K in keyof Esquemas]: Esquemas[K] }
