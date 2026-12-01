package e2e

import (
	"net/http"
	"slices"
	"strings"
	"testing"
)

// Cuentas del seed de desarrollo, que también se carga con API_ENV=test (docs/jwt-de-prueba.md)
const (
	correoAdmin        = "admin@dev.local"
	contrasenaAdmin    = "admin-dev-local"
	correoOperador     = "operador@dev.local"
	contrasenaOperador = "operador-dev-local"
	correoUsuario      = "usuario@dev.local"
	contrasenaUsuario  = "usuario-dev-local"

	idAdminSeed        = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	idRolAdministrador = "11111111-1111-4111-8111-111111111111"
	idInexistente      = "99999999-9999-4999-8999-999999999999"
)

// Lo que se lee de las respuestas de la API, solo los campos que revisan las pruebas

type rolResumen struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
}

type usuario struct {
	ID     string       `json:"id"`
	Correo string       `json:"correo"`
	Estado string       `json:"estado"`
	Roles  []rolResumen `json:"roles"`
}

type usuarioActual struct {
	usuario
	Permisos []string `json:"permisos"`
}

type listaUsuarios struct {
	Datos      []usuario `json:"datos"`
	Paginacion struct {
		Pagina       int `json:"pagina"`
		Limite       int `json:"limite"`
		Total        int `json:"total"`
		TotalPaginas int `json:"total_paginas"`
	} `json:"paginacion"`
}

type rol struct {
	ID          string   `json:"id"`
	Nombre      string   `json:"nombre"`
	Descripcion string   `json:"descripcion"`
	Permisos    []string `json:"permisos"`
}

type perfil struct {
	Nombre    string         `json:"nombre"`
	Apellido  string         `json:"apellido"`
	Telefono  *string        `json:"telefono"`
	Atributos map[string]any `json:"atributos"`
}

// correos devuelve los correos de una lista de usuarios, en el orden de la API
func correos(us []usuario) string {
	lista := make([]string, 0, len(us))
	for _, u := range us {
		lista = append(lista, u.Correo)
	}
	return strings.Join(lista, ", ")
}

// nombresDeRoles devuelve los nombres de los roles, en el orden de la API
func nombresDeRoles(rs []rolResumen) string {
	lista := make([]string, 0, len(rs))
	for _, r := range rs {
		lista = append(lista, r.Nombre)
	}
	return "[" + strings.Join(lista, ", ") + "]"
}

// lista muestra una lista de textos ordenada, para el reporte
func lista(valores []string) string {
	ordenados := slices.Clone(valores)
	slices.Sort(ordenados)
	return "[" + strings.Join(ordenados, ", ") + "]"
}

// sesionDe inicia sesión y falla la prueba si no responde 200
func sesionDe(t *testing.T, correo, contrasena string) *cliente {
	t.Helper()
	c := nuevoCliente()
	esperar(t, c.iniciarSesion(t, correo, contrasena), http.StatusOK)
	return c
}
