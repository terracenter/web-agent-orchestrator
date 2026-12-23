package server

import (
	"context"
	"errors"
	"html/template"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/terracenter/web-agent-orchestrator/internal/model"
)

type listadorFalso struct {
	agentes []model.Agente
	err     error
}

func (l listadorFalso) Agentes(context.Context) ([]model.Agente, error) {
	return l.agentes, l.err
}

func plantillasReales(t *testing.T) map[string]*template.Template {
	t.Helper()
	juegos, err := CargarPlantillas(filepath.Join("..", "..", "web", "templates"))
	if err != nil {
		t.Fatalf("cargando plantillas: %v", err)
	}
	return juegos
}

func pedir(t *testing.T, h http.Handler, ruta string) *httptest.ResponseRecorder {
	t.Helper()
	respuesta := httptest.NewRecorder()
	h.ServeHTTP(respuesta, httptest.NewRequest(http.MethodGet, ruta, nil))
	return respuesta
}

func TestAgentesPintaElCatalogo(t *testing.T) {
	h := Nuevo(listadorFalso{agentes: []model.Agente{{Nombre: "codex", Modelo: "gpt-5.5", Verificado: true}}}, plantillasReales(t), t.TempDir())

	respuesta := pedir(t, h, "/agentes")
	if respuesta.Code != http.StatusOK {
		t.Fatalf("codigo = %d, se esperaba 200", respuesta.Code)
	}
	cuerpo := respuesta.Body.String()
	for _, esperado := range []string{"codex", "gpt-5.5"} {
		if !strings.Contains(cuerpo, esperado) {
			t.Fatalf("la pagina no muestra %q", esperado)
		}
	}
}

func TestAgentesConErrorResponde502(t *testing.T) {
	h := Nuevo(listadorFalso{err: errors.New("orq no responde")}, plantillasReales(t), t.TempDir())
	if respuesta := pedir(t, h, "/agentes"); respuesta.Code != http.StatusBadGateway {
		t.Fatalf("codigo = %d, se esperaba 502", respuesta.Code)
	}
}

func TestSaludRespondeOk(t *testing.T) {
	h := Nuevo(listadorFalso{}, plantillasReales(t), t.TempDir())
	respuesta := pedir(t, h, "/salud")
	if respuesta.Code != http.StatusOK || strings.TrimSpace(respuesta.Body.String()) != "ok" {
		t.Fatalf("salud = %d %q", respuesta.Code, respuesta.Body.String())
	}
}

func TestInicioResponde(t *testing.T) {
	h := Nuevo(listadorFalso{}, plantillasReales(t), t.TempDir())
	if respuesta := pedir(t, h, "/"); respuesta.Code != http.StatusOK {
		t.Fatalf("codigo = %d, se esperaba 200", respuesta.Code)
	}
}
