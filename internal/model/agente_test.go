package model

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// TestCamposDeOrqUnaSolaFuente falla si otro archivo del repo repite a mano los
// nombres de campo del catalogo de orq: deben vivir solo en agente.go.
//
// La lista de campos se saca del propio tipo con reflexion: si se agrega un campo
// al contrato, la guarda lo cubre sin tocar la prueba.
func TestCamposDeOrqUnaSolaFuente(t *testing.T) {
	tipo := reflect.TypeOf(Agente{})
	if tipo.NumField() == 0 {
		t.Fatal("el tipo Agente no tiene campos")
	}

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
		for i := 0; i < tipo.NumField(); i++ {
			campo := tipo.Field(i).Tag.Get("json")
			if campo == "" || campo == "-" {
				continue
			}
			if strings.Contains(string(datos), fmt.Sprintf(`json:"%s"`, campo)) {
				t.Errorf("%s repite el campo %q: debe usarse model.Agente", ruta, campo)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("recorriendo el repo: %v", err)
	}
}
