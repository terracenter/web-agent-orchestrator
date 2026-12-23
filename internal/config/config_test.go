package config

import "testing"

func entorno(valores map[string]string) func(string) string {
	return func(nombre string) string { return valores[nombre] }
}

func TestCargarUsaLosValoresPorDefecto(t *testing.T) {
	c := Cargar(entorno(nil))
	if c.Direccion != direccionPorDefecto {
		t.Fatalf("direccion = %q, se esperaba %q", c.Direccion, direccionPorDefecto)
	}
	if c.BinarioOrq != binarioOrqPorDefecto {
		t.Fatalf("binario orq = %q, se esperaba %q", c.BinarioOrq, binarioOrqPorDefecto)
	}
	if c.BaseDeDatos != "" {
		t.Fatalf("base de datos = %q, se esperaba vacia (sin defecto)", c.BaseDeDatos)
	}
}

func TestCargarRespetaElEntorno(t *testing.T) {
	c := Cargar(entorno(map[string]string{
		"OAW_DIRECCION":    ":9000",
		"OAW_DATABASE_URL": "postgres://prueba",
	}))
	if c.Direccion != ":9000" {
		t.Fatalf("direccion = %q, se esperaba :9000", c.Direccion)
	}
	if c.BaseDeDatos != "postgres://prueba" {
		t.Fatalf("base de datos = %q", c.BaseDeDatos)
	}
}
