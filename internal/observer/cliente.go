// Paquete observer: cliente de la API de Observer-LLM. Las rutas y el formato
// del inicio de sesion viven aqui, nunca repartidos por el codigo.
package observer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/terracenter/web-agent-orchestrator/internal/model"
)

// Contrato con Observer: rutas y nombre de la cookie de sesion.
const (
	rutaSesion    = "/api/auth/login"
	rutaCapacidad = "/api/capacity/latest"
	cookieSesion  = "session_email"
)

// Cliente consulta la API de Observer guardando la sesion entre llamadas.
type Cliente struct {
	base    string
	usuario string
	clave   string
	limite  time.Duration
	http    *http.Client

	mu     sync.Mutex
	cookie string
}

// Nuevo crea el cliente real contra la API de Observer.
func Nuevo(base, usuario, clave string, limite time.Duration) *Cliente {
	return &Cliente{base: base, usuario: usuario, clave: clave, limite: limite, http: &http.Client{}}
}

// Capacidad devuelve el ultimo consumo por grupo. Si la sesion caduco, inicia
// sesion de nuevo y repite la consulta una sola vez.
func (c *Cliente) Capacidad(ctx context.Context) ([]model.Capacidad, error) {
	ctx, cancelar := context.WithTimeout(ctx, c.limite)
	defer cancelar()

	c.mu.Lock()
	defer c.mu.Unlock()

	cuerpo, err := c.leerCapacidad(ctx)
	if err != nil {
		return nil, err
	}
	if cuerpo == nil {
		if err := c.iniciarSesion(ctx); err != nil {
			return nil, err
		}
		cuerpo, err = c.leerCapacidad(ctx)
		if err != nil {
			return nil, err
		}
		if cuerpo == nil {
			return nil, fmt.Errorf("observer rechazo la sesion recien iniciada")
		}
	}

	var capacidad []model.Capacidad
	if err := json.Unmarshal(cuerpo, &capacidad); err != nil {
		return nil, fmt.Errorf("leyendo la capacidad de observer: %w", err)
	}
	return capacidad, nil
}

// leerCapacidad pide la capacidad; devuelve nil sin error cuando Observer
// responde que no hay sesion valida.
func (c *Cliente) leerCapacidad(ctx context.Context) ([]byte, error) {
	peticion, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+rutaCapacidad, nil)
	if err != nil {
		return nil, fmt.Errorf("armando la peticion a observer: %w", err)
	}
	if c.cookie != "" {
		// #nosec G124 -- es la cookie de sesion que se ENVIA a Observer, no una cookie que este servidor entregue al navegador: Secure y HttpOnly los decide Observer.
		peticion.AddCookie(&http.Cookie{Name: cookieSesion, Value: c.cookie})
	}
	respuesta, err := c.http.Do(peticion)
	if err != nil {
		return nil, fmt.Errorf("consultando la capacidad en observer: %w", err)
	}
	defer respuesta.Body.Close()

	switch respuesta.StatusCode {
	case http.StatusOK:
		return leerCuerpo(respuesta)
	case http.StatusUnauthorized, http.StatusForbidden:
		c.cookie = ""
		return nil, nil
	default:
		return nil, fmt.Errorf("observer respondio %d al pedir la capacidad", respuesta.StatusCode)
	}
}

// iniciarSesion entra con usuario y clave y guarda la cookie de sesion.
func (c *Cliente) iniciarSesion(ctx context.Context) error {
	cuerpo, err := json.Marshal(map[string]string{"email": c.usuario, "password": c.clave})
	if err != nil {
		return fmt.Errorf("armando el inicio de sesion: %w", err)
	}
	peticion, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+rutaSesion, bytes.NewReader(cuerpo))
	if err != nil {
		return fmt.Errorf("armando la peticion a observer: %w", err)
	}
	peticion.Header.Set("Content-Type", "application/json")
	respuesta, err := c.http.Do(peticion)
	if err != nil {
		return fmt.Errorf("iniciando sesion en observer: %w", err)
	}
	defer respuesta.Body.Close()
	if respuesta.StatusCode != http.StatusOK {
		return fmt.Errorf("observer respondio %d al iniciar sesion", respuesta.StatusCode)
	}
	for _, galleta := range respuesta.Cookies() {
		if galleta.Name == cookieSesion {
			c.cookie = galleta.Value
			return nil
		}
	}
	return fmt.Errorf("observer no devolvio la cookie %q", cookieSesion)
}

func leerCuerpo(respuesta *http.Response) ([]byte, error) {
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(respuesta.Body); err != nil {
		return nil, fmt.Errorf("leyendo la respuesta de observer: %w", err)
	}
	return buf.Bytes(), nil
}
