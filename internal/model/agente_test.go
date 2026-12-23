package model

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCamposDeOrqUnaSolaFuente falla si otro archivo del repo repite a mano los
// nombres de campo del catalogo de orq: deben vivir solo en agente.go.
func TestCamposDeOrqUnaSolaFuente(t *testing.T) {
	campos := []string{"cost_level", "review_only", "use_for"}

	raiz := filepath.Join("..", "..")
	fuente := filepath.Join(raiz, "internal", "model", "agente.go")

	err := filepath.WalkDir(raiz, func(ruta string, entrada fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entrada.IsDir() {
			if nombre := entrada.Name(); nombre == ".git" || nombre == "bin" {
				return filepath.SkipDir
			}
			return nil
		}
		// Solo se revisan Go y HTML; las pruebas pueden citar los campos como dato.
		esCodigo := strings.HasSuffix(ruta, ".go") || strings.HasSuffix(ruta, ".html")
		if !esCodigo || ruta == fuente || strings.HasSuffix(ruta, "_test.go") {
			return nil
		}
		datos, err := os.ReadFile(ruta)
		if err != nil {
			return err
		}
		for _, campo := range campos {
			if strings.Contains(string(datos), campo) {
				t.Errorf("%s repite el campo %q: debe usarse model.Agente", ruta, campo)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("recorriendo el repo: %v", err)
	}
}
