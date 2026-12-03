package service_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/store/memoria"
)

// Pruebas de la renovación y el cambio de contraseña reales (Hito 2) y del límite de 72 bytes

// sesionDe inicia sesión y devuelve el contexto con la sesión del token emitido
func sesionDe(t *testing.T, e entorno, correo, contrasena string) context.Context {
	t.Helper()
	s, err := e.sesiones.Iniciar(context.Background(), correo, contrasena)
	if err != nil {
		t.Fatalf("login de %s: %v", correo, err)
	}
	sesion, err := e.sesiones.Autenticar(context.Background(), s.Token)
	if err != nil {
		t.Fatal(err)
	}
	return service.ConSesion(context.Background(), sesion)
}

func cambiarEstado(t *testing.T, e entorno, id uuid.UUID, estado service.EstadoUsuario) {
	t.Helper()
	if _, err := e.usuarios.Actualizar(context.Background(), id, service.CambiosUsuario{Estado: &estado}); err != nil {
		t.Fatal(err)
	}
}

func TestCambiarContrasenaGuardaLaNuevaYLaAnteriorDejaDeServir(t *testing.T) {
	e := nuevoEntorno(t)
	ctx := sesionDe(t, e, "usuario@dev.local", "usuario-dev-local")

	esperar(t, e.sesiones.CambiarContrasena(ctx, "otra-cosa", "nueva-clave-segura"), service.ErrValidacion)
	if err := e.sesiones.CambiarContrasena(ctx, "usuario-dev-local", "nueva-clave-segura"); err != nil {
		t.Fatal(err)
	}

	_, err := e.sesiones.Iniciar(context.Background(), "usuario@dev.local", "usuario-dev-local")
	esperar(t, err, service.ErrCredenciales)
	sesionDe(t, e, "usuario@dev.local", "nueva-clave-segura")

	// Con la contraseña ya cambiada, la anterior tampoco sirve como contraseña actual
	esperar(t, e.sesiones.CambiarContrasena(ctx, "usuario-dev-local", "una-tercera-clave"), service.ErrValidacion)

	u, err := e.almacen.ObtenerUsuario(context.Background(), memoria.IDUsuarioUsuario)
	if err != nil {
		t.Fatal(err)
	}
	if !u.ActualizadoEn.Equal(instante) || u.Estado != service.EstadoActivo || len(u.RolIDs) != 1 {
		t.Fatalf("el cambio solo debía tocar el hash y la fecha de actualización: %+v", u)
	}
}

func TestCambiarContrasenaValidaLaNueva(t *testing.T) {
	e := nuevoEntorno(t)
	ctx := sesionDe(t, e, "usuario@dev.local", "usuario-dev-local")

	casos := map[string]string{
		"corta":                 "corta",
		"73 bytes":              strings.Repeat("a", 73),
		"37 ñ (74 bytes)":       strings.Repeat("ñ", 37),
		"36 tildes y una letra": strings.Repeat("á", 36) + "x",
	}
	for nombre, nueva := range casos {
		t.Run(nombre, func(t *testing.T) {
			esperar(t, e.sesiones.CambiarContrasena(ctx, "usuario-dev-local", nueva), service.ErrValidacion)
		})
	}
	// Una contraseña actual de más de 72 bytes nunca puede coincidir
	esperar(t, e.sesiones.CambiarContrasena(ctx, "usuario-dev-local"+strings.Repeat("x", 60), "nueva-clave-segura"), service.ErrValidacion)

	// 36 ñ son 72 bytes: es el máximo permitido
	if err := e.sesiones.CambiarContrasena(ctx, "usuario-dev-local", strings.Repeat("ñ", 36)); err != nil {
		t.Fatal(err)
	}
	sesionDe(t, e, "usuario@dev.local", strings.Repeat("ñ", 36))
}

func TestCambiarContrasenaRequiereUnaCuentaActiva(t *testing.T) {
	e := nuevoEntorno(t)
	ctx := sesionDe(t, e, "usuario@dev.local", "usuario-dev-local")

	cambiarEstado(t, e, memoria.IDUsuarioUsuario, service.EstadoBloqueado)
	esperar(t, e.sesiones.CambiarContrasena(ctx, "usuario-dev-local", "nueva-clave-segura"), service.ErrNoAutenticado)

	esperar(t, e.sesiones.CambiarContrasena(como(uuid.New()), "x", "nueva-clave-segura"), service.ErrNoAutenticado)
	esperar(t, e.sesiones.CambiarContrasena(context.Background(), "x", "nueva-clave-segura"), service.ErrNoAutenticado)
}

func TestRenovarReleeEstadoYRolesDeLaBase(t *testing.T) {
	e := nuevoEntorno(t)
	ctx := sesionDe(t, e, "operador@dev.local", "operador-dev-local")

	primera, err := e.sesiones.Renovar(ctx)
	if err != nil {
		t.Fatal(err)
	}
	segunda, err := e.sesiones.Renovar(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if primera.Claims.ID == "" || primera.Claims.ID == segunda.Claims.ID {
		t.Fatalf("cada renovación debe llevar un jti nuevo: %q y %q", primera.Claims.ID, segunda.Claims.ID)
	}

	// Los roles cambian después del login: la renovación entrega los nuevos, no los del token
	admin := como(memoria.IDUsuarioAdmin, "roles:administrar")
	if _, err := e.usuarios.AsignarRoles(admin, memoria.IDUsuarioOperador, []uuid.UUID{memoria.IDRolUsuario}); err != nil {
		t.Fatal(err)
	}
	renovado, err := e.sesiones.Renovar(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(renovado.Claims.Roles, []string{"usuario"}) || slices.Contains(renovado.Claims.Permisos, "reservas:operar") {
		t.Fatalf("la renovación debía traer los roles actuales: %v %v", renovado.Claims.Roles, renovado.Claims.Permisos)
	}

	for _, estado := range []service.EstadoUsuario{service.EstadoBloqueado, service.EstadoInactivo} {
		cambiarEstado(t, e, memoria.IDUsuarioOperador, estado)
		_, err = e.sesiones.Renovar(ctx)
		esperar(t, err, service.ErrNoAutenticado)
	}

	_, err = e.sesiones.Renovar(como(uuid.New()))
	esperar(t, err, service.ErrNoAutenticado)
}

// bcrypt solo mira los primeros 72 bytes: el login rechaza lo que pasa de ese largo (MF-41, MF-42)
func TestLoginRechazaContrasenasDeMasDe72Bytes(t *testing.T) {
	e := nuevoEntorno(t)
	admin := como(memoria.IDUsuarioAdmin, "usuarios:administrar")
	cuentas := map[string]string{
		"enie@ejemplo.cl":   strings.Repeat("ñ", 36),          // 72 bytes, 36 caracteres
		"tildes@ejemplo.cl": strings.Repeat("áéíóú", 7) + "ü", // 72 bytes
	}
	for correo, contrasena := range cuentas {
		if len(contrasena) != 72 {
			t.Fatalf("la contraseña de %s debía tener 72 bytes, tiene %d", correo, len(contrasena))
		}
		if _, err := e.usuarios.Crear(admin, service.NuevoUsuario{Correo: correo, Contrasena: contrasena}); err != nil {
			t.Fatal(err)
		}
		sesionDe(t, e, correo, contrasena)
		for _, sobra := range []string{"EXTRA", "x", "ñ"} {
			_, err := e.sesiones.Iniciar(context.Background(), correo, contrasena+sobra)
			esperar(t, err, service.ErrCredenciales)
		}
	}
	// Un correo que no existe con una contraseña larga da el mismo error
	_, err := e.sesiones.Iniciar(context.Background(), "nadie@ejemplo.cl", strings.Repeat("ñ", 40))
	esperar(t, err, service.ErrCredenciales)
}
