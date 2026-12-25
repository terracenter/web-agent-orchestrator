package observer

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

const capacidadDeEjemplo = `[{"agent":"codex","provider_group":"openai","model_group":"gpt-5.5","remaining_percent":72.5,"used_percent":27.5,"window":"semana","resets_at":"2026-12-30T00:00:00Z","captured_at":"2026-12-24T12:00:00Z"}]`

// observerFalso imita la API real: exige la cookie de sesion para la capacidad
// y la entrega al iniciar sesion.
type observerFalso struct {
	inicios     atomic.Int32
	capacidades atomic.Int32
	sinCookie   bool
	capacidad   string
	estado      int
}

func (o *observerFalso) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case rutaSesion:
		o.inicios.Add(1)
		var creds map[string]string
		if err := json.NewDecoder(r.Body).Decode(&creds); err != nil || creds["email"] == "" || creds["password"] == "" {
			http.Error(w, "credenciales", http.StatusBadRequest)
			return
		}
		if !o.sinCookie {
			http.SetCookie(w, &http.Cookie{Name: cookieSesion, Value: "sesion-1", Path: "/"})
		}
		w.WriteHeader(http.StatusOK)
	case rutaCapacidad:
		o.capacidades.Add(1)
		if o.estado != 0 {
			http.Error(w, "falla", o.estado)
			return
		}
		galleta, err := r.Cookie(cookieSesion)
		if err != nil || galleta.Value != "sesion-1" {
			http.Error(w, "sin sesion", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if o.capacidad != "" {
			w.Write([]byte(o.capacidad))
			return
		}
		w.Write([]byte(capacidadDeEjemplo))
	default:
		http.NotFound(w, r)
	}
}

func clienteDePrueba(t *testing.T, falso *observerFalso) *Cliente {
	t.Helper()
	servidor := httptest.NewServer(falso)
	t.Cleanup(servidor.Close)
	return Nuevo(servidor.URL, "centro@control", "clave-larga", 5*time.Second)
}

func TestCapacidadIniciaSesionYLee(t *testing.T) {
	falso := &observerFalso{}
	capacidad, err := clienteDePrueba(t, falso).Capacidad(context.Background())
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(capacidad) != 1 || capacidad[0].Agente != "codex" || capacidad[0].Ventana != "semana" {
		t.Fatalf("capacidad leida mal: %+v", capacidad)
	}
	if falso.inicios.Load() != 1 {
		t.Fatalf("inicios = %d, se esperaba 1", falso.inicios.Load())
	}
}

func TestCapacidadRenuevaLaSesionVencida(t *testing.T) {
	falso := &observerFalso{}
	c := clienteDePrueba(t, falso)
	c.cookie = "vieja"

	if _, err := c.Capacidad(context.Background()); err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if falso.capacidades.Load() != 2 {
		t.Fatalf("consultas = %d, se esperaba 2 (una rechazada y una buena)", falso.capacidades.Load())
	}
	if falso.inicios.Load() != 1 {
		t.Fatalf("inicios = %d, se esperaba 1", falso.inicios.Load())
	}
}

func TestCapacidadReusaLaSesion(t *testing.T) {
	falso := &observerFalso{}
	c := clienteDePrueba(t, falso)
	for i := 0; i < 2; i++ {
		if _, err := c.Capacidad(context.Background()); err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
	}
	if falso.inicios.Load() != 1 {
		t.Fatalf("inicios = %d, se esperaba 1 (la sesion se guarda)", falso.inicios.Load())
	}
}

func TestCapacidadFallaSiNoHayCookie(t *testing.T) {
	if _, err := clienteDePrueba(t, &observerFalso{sinCookie: true}).Capacidad(context.Background()); err == nil {
		t.Fatal("se esperaba error por falta de cookie")
	}
}

func TestCapacidadPropagaElErrorDeObserver(t *testing.T) {
	if _, err := clienteDePrueba(t, &observerFalso{estado: http.StatusInternalServerError}).Capacidad(context.Background()); err == nil {
		t.Fatal("se esperaba error")
	}
}

func TestCapacidadRechazaSalidaInvalida(t *testing.T) {
	if _, err := clienteDePrueba(t, &observerFalso{capacidad: "no es json"}).Capacidad(context.Background()); err == nil {
		t.Fatal("se esperaba error de formato")
	}
}
