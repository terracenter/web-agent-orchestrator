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

// TestCamposExternosUnaSolaFuente falla si otro archivo del repo repite a mano
// los nombres de campo de los contratos externos (orq, Observer): deben vivir
// solo en su archivo del paquete model.
//
// La lista de campos se saca del propio tipo con reflexion: si se agrega un
// campo al contrato, la guarda lo cubre sin tocar la prueba.
func TestCamposExternosUnaSolaFuente(t *testing.T) {
	casos := []reflect.Type{reflect.TypeOf(Agente{}), reflect.TypeOf(Capacidad{})}

	raiz := filepath.Join("..", "..")
	// Los archivos del paquete model son las fuentes de los contratos: entre
	// ellos un mismo nombre de campo puede repetirse (varios JSON traen "agent").
	dirModelo := filepath.Join(raiz, "internal", "model")
	for _, tipo := range casos {
		if tipo.NumField() == 0 {
			t.Fatalf("el tipo %s no tiene campos", tipo.Name())
		}
		nombreCampo := tipo.Name()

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
			if !esCodigo || strings.HasPrefix(ruta, dirModelo) || strings.HasSuffix(ruta, "_test.go") {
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
					t.Errorf("%s repite el campo %q: debe usarse model.%s", ruta, campo, nombreCampo)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatalf("recorriendo el repo para %s: %v", nombreCampo, err)
		}
	}
}
