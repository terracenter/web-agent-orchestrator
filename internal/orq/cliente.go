// Paquete orq: cliente del motor de agentes. La unica orden que se le da al
// binario (nombre y argumentos) vive aqui, nunca repartida por el codigo.
package orq

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"time"

	"github.com/terracenter/web-agent-orchestrator/internal/model"
)

// Cliente consulta el catalogo de agentes del motor.
type Cliente struct {
	binario string
	limite  time.Duration
	comando func(ctx context.Context, nombre string, args ...string) ([]byte, error)
}

// Nuevo crea el cliente real que habla con el binario de orq.
func Nuevo(binario string, limite time.Duration) *Cliente {
	return &Cliente{binario: binario, limite: limite, comando: ejecutar}
}

func ejecutar(ctx context.Context, nombre string, args ...string) ([]byte, error) {
	// #nosec G204 -- el binario y los argumentos vienen de config y constantes, nunca de entrada del usuario.
	return exec.CommandContext(ctx, nombre, args...).Output()
}

// Agentes lista el catalogo usando el contrato documentado de orq.
func (c *Cliente) Agentes(ctx context.Context) ([]model.Agente, error) {
	ctx, cancelar := context.WithTimeout(ctx, c.limite)
	defer cancelar()

	salida, err := c.comando(ctx, c.binario, "agents", "--format", "json")
	if err != nil {
		return nil, fmt.Errorf("consultando orq agents: %w", err)
	}
	var agentes []model.Agente
	if err := json.Unmarshal(salida, &agentes); err != nil {
		return nil, fmt.Errorf("leyendo la salida de orq agents: %w", err)
	}
	return agentes, nil
}
