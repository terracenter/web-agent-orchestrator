// Paquete model: tipos compartidos y UNICA fuente de los nombres de campo que
// vienen del catalogo de orq.
package model

// Agente es una entrada de `orq agents --format json`.
type Agente struct {
	Nombre       string `json:"agent"`
	Proveedor    string `json:"provider"`
	Modelo       string `json:"model"`
	NivelCosto   int    `json:"cost_level"`
	UsoPara      string `json:"use_for"`
	SoloRevision bool   `json:"review_only"`
	Verificado   bool   `json:"verified"`
}
