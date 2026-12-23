package orq

import (
	"context"
	"errors"
	"testing"
	"time"
)

func clienteFalso(salida string, err error, capturado *[]string) *Cliente {
	return &Cliente{
		binario: "orq",
		limite:  time.Second,
		comando: func(_ context.Context, nombre string, args ...string) ([]byte, error) {
			if capturado != nil {
				*capturado = append([]string{nombre}, args...)
			}
			return []byte(salida), err
		},
	}
}

func TestAgentesLeeElContratoDeOrq(t *testing.T) {
	var orden []string
	c := clienteFalso(`[{"agent":"codex","provider":"openai","model":"gpt-5.5","cost_level":2,"use_for":"codigo","review_only":false,"verified":true}]`, nil, &orden)

	agentes, err := c.Agentes(context.Background())
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(agentes) != 1 || agentes[0].Nombre != "codex" || agentes[0].Modelo != "gpt-5.5" {
		t.Fatalf("catalogo leido mal: %+v", agentes)
	}
	esperado := []string{"orq", "agents", "--format", "json"}
	if len(orden) != len(esperado) {
		t.Fatalf("orden = %v, se esperaba %v", orden, esperado)
	}
	for i := range esperado {
		if orden[i] != esperado[i] {
			t.Fatalf("orden = %v, se esperaba %v", orden, esperado)
		}
	}
}

func TestAgentesPropagaElError(t *testing.T) {
	c := clienteFalso("", errors.New("binario ausente"), nil)
	if _, err := c.Agentes(context.Background()); err == nil {
		t.Fatal("se esperaba error")
	}
}

func TestAgentesRechazaSalidaInvalida(t *testing.T) {
	c := clienteFalso("no es json", nil, nil)
	if _, err := c.Agentes(context.Background()); err == nil {
		t.Fatal("se esperaba error de formato")
	}
}
