package tokens

import (
	"crypto/x509"
	"encoding/pem"
	"testing"
	"time"
)

// Rotación de la llave (docs/rotacion-de-llave.md): al reemplazar el archivo .pem y reiniciar,
// el JWKS publica solo la llave nueva con otro kid, los tokens nuevos se validan y los firmados
// con la llave anterior se rechazan
func TestRotacionDeLlave(t *testing.T) {
	escribirLlave := func(l *Llave) string {
		pkcs8, err := x509.MarshalPKCS8PrivateKey(l.privada)
		if err != nil {
			t.Fatal(err)
		}
		return escribir(t, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8}))
	}
	reloj := func() time.Time { return instante }

	// Antes: el servicio arranca con la llave vieja
	vieja, err := GenerarLlave()
	if err != nil {
		t.Fatal(err)
	}
	cargadaVieja, err := CargarLlave(escribirLlave(vieja))
	if err != nil {
		t.Fatal(err)
	}
	antes := NuevoEmisor(cargadaVieja, "pingeso-identidad", "pingeso", 15*time.Minute).ConReloj(reloj)
	tokenViejo, _, err := antes.Emitir("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Después: se reemplaza el archivo por una llave nueva y el servicio se reinicia
	nueva, err := GenerarLlave()
	if err != nil {
		t.Fatal(err)
	}
	cargadaNueva, err := CargarLlave(escribirLlave(nueva))
	if err != nil {
		t.Fatal(err)
	}
	despues := NuevoEmisor(cargadaNueva, "pingeso-identidad", "pingeso", 15*time.Minute).ConReloj(reloj)

	jwks := despues.JWKS()
	if len(jwks) != 1 || jwks[0].Kid != cargadaNueva.Kid() || jwks[0].Kid == cargadaVieja.Kid() {
		t.Fatalf("el JWKS debe publicar solo la llave nueva: %+v", jwks)
	}
	if _, err := despues.Validar(tokenViejo); err == nil {
		t.Fatal("un token firmado con la llave anterior debe rechazarse después de rotar")
	}
	tokenNuevo, _, err := despues.Emitir("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := despues.Validar(tokenNuevo); err != nil {
		t.Fatalf("el token nuevo debe validarse: %v", err)
	}
}
