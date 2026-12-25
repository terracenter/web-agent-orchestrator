package model

import "testing"

func TestEstadoValido(t *testing.T) {
	for _, estado := range Estados {
		if !EstadoValido(estado) {
			t.Fatalf("el estado propio %q deberia ser valido", estado)
		}
	}
	for _, estado := range []string{"", "hecho", "PENDIENTE", "aprobada "} {
		if EstadoValido(estado) {
			t.Fatalf("el estado %q no deberia ser valido", estado)
		}
	}
}

func TestEstadosSinRepetir(t *testing.T) {
	vistos := map[string]bool{}
	for _, estado := range Estados {
		if vistos[estado] {
			t.Fatalf("el estado %q esta repetido", estado)
		}
		vistos[estado] = true
	}
}
