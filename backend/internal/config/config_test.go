package config

import "testing"

// baseline deja el proceso en un estado válido conocido; cada test
// sobreescribe solo la variable que le interesa, así el resultado no
// depende de qué haya en el entorno donde corre `go test`.
func baseline(t *testing.T) {
	t.Helper()
	t.Setenv("API_PORT", "")
	t.Setenv("API_ENV", "development")
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/db")
	t.Setenv("FEL_PROVIDER", "mock")
	t.Setenv("INFILE_BASE_URL", "")
	t.Setenv("INFILE_API_KEY", "")
	t.Setenv("INFILE_NIT_EMISOR", "")
	t.Setenv("CERT_WORKER_INTERVAL_SECONDS", "")
}

func TestLoad_ConfigValidaUsaDefaults(t *testing.T) {
	baseline(t)
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.Port != "8080" {
		t.Errorf("Port = %q, esperaba default 8080", c.Port)
	}
	if c.CertWorkerInterval.Seconds() != 15 {
		t.Errorf("CertWorkerInterval = %v, esperaba 15s por default", c.CertWorkerInterval)
	}
}

func TestLoad_FaltaDatabaseURL(t *testing.T) {
	baseline(t)
	t.Setenv("DATABASE_URL", "")
	if _, err := Load(); err == nil {
		t.Fatal("esperaba error sin DATABASE_URL")
	}
}

func TestLoad_InfileSinAPIKey(t *testing.T) {
	baseline(t)
	t.Setenv("FEL_PROVIDER", "infile")
	if _, err := Load(); err == nil {
		t.Fatal("esperaba error: FEL_PROVIDER=infile requiere INFILE_API_KEY")
	}
}

func TestLoad_InfileConAPIKeyEsValido(t *testing.T) {
	baseline(t)
	t.Setenv("FEL_PROVIDER", "infile")
	t.Setenv("INFILE_API_KEY", "clave-secreta")
	if _, err := Load(); err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
}

// Guardarraíl de seguridad: el certificador mock emite autorizaciones
// falsas; permitirlo en producción sería facturar sin validez legal sin
// que nadie lo note.
func TestLoad_MockProhibidoEnProduccion(t *testing.T) {
	baseline(t)
	t.Setenv("API_ENV", "production")
	t.Setenv("FEL_PROVIDER", "mock")
	if _, err := Load(); err == nil {
		t.Fatal("esperaba error: FEL_PROVIDER=mock no debe permitirse en producción")
	}
}

func TestLoad_IntervaloInvalido(t *testing.T) {
	baseline(t)
	for _, v := range []string{"0", "-5", "no-es-un-numero"} {
		t.Run(v, func(t *testing.T) {
			t.Setenv("CERT_WORKER_INTERVAL_SECONDS", v)
			if _, err := Load(); err == nil {
				t.Errorf("CERT_WORKER_INTERVAL_SECONDS=%q debía rechazarse", v)
			}
		})
	}
}
