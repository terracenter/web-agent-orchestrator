// Paquete model: tipos compartidos y UNICA fuente de los nombres de campo que
// vienen del catalogo de orq.
package model

import "time"

// Capacidad es una entrada de `GET /api/capacity/latest` de Observer-LLM: el
// ultimo consumo conocido de un grupo de proveedor/modelo en una ventana.
type Capacidad struct {
	Agente      string     `json:"agent"`
	Proveedor   string     `json:"provider_group"`
	Modelo      string     `json:"model_group"`
	Restante    *float64   `json:"remaining_percent"`
	Usado       *float64   `json:"used_percent"`
	Ventana     string     `json:"window"`
	ReiniciaEn  *time.Time `json:"resets_at"`
	CapturadoEn time.Time  `json:"captured_at"`
}
