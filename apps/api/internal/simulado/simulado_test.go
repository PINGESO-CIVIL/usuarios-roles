package simulado

import (
	"context"
	"testing"
)

// El valor cero de Credenciales rechaza la credencial fija: falla cerrado si alguien lo arma a mano
func TestCredencialFijaSoloSiSeHabilita(t *testing.T) {
	ctx := context.Background()
	if _, err := (Credenciales{}).AutenticarServicio(ctx, CredencialGestorDocumental); err == nil {
		t.Fatal("sin habilitarla, la credencial fija no debe pasar")
	}
	if _, err := Nuevo(false).Credenciales.AutenticarServicio(ctx, CredencialGestorDocumental); err == nil {
		t.Fatal("con aceptarCredencialFija=false la credencial fija no debe pasar")
	}
	servicio, err := Nuevo(true).Credenciales.AutenticarServicio(ctx, CredencialGestorDocumental)
	if err != nil || servicio != ServicioGestorDocumental {
		t.Fatalf("habilitada debe pasar como %s: %q, %v", ServicioGestorDocumental, servicio, err)
	}
	if _, err := Nuevo(true).Credenciales.AutenticarServicio(ctx, "srv_otra_cosa"); err == nil {
		t.Fatal("una credencial distinta no debe pasar")
	}
}
