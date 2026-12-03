package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestSeedFallaSinConfiguracion(t *testing.T) {
	for _, variable := range variablesDelServicio {
		t.Setenv(variable, "")
	}
	if err := ejecutar(context.Background(), []string{"seed"}, &bytes.Buffer{}); err == nil {
		t.Fatal("se esperaba error por configuración faltante")
	}
}

func TestSeedNoCorreEnProduccion(t *testing.T) {
	definirEntornoValido(t)
	t.Setenv("API_ENV", "prod")
	err := ejecutar(context.Background(), []string{"seed"}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "API_ENV=prod") {
		t.Fatalf("el seed no debía correr en producción: %v", err)
	}
}

func TestSeedFallaSiLaBaseNoResponde(t *testing.T) {
	definirEntornoValido(t) // DATABASE_URL apunta a un puerto sin PostgreSQL
	err := ejecutar(context.Background(), []string{"seed"}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "no se pudo cargar el seed") {
		t.Fatalf("se esperaba el error de la base: %v", err)
	}
}

func TestSeedConDatabaseURLInvalida(t *testing.T) {
	definirEntornoValido(t)
	t.Setenv("DATABASE_URL", "esto-no-es-una-url://")
	if err := ejecutar(context.Background(), []string{"seed"}, &bytes.Buffer{}); err == nil {
		t.Fatal("se esperaba error por DATABASE_URL inválida")
	}
}
