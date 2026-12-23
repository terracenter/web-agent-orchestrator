package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestMigrar necesita una base real. Sin OAW_DATABASE_URL se salta: las pruebas
// con base se corren en Docker en la miniPc (compose.test.yml).
func TestMigrar(t *testing.T) {
	url := os.Getenv("OAW_DATABASE_URL")
	if url == "" {
		t.Skip("sin OAW_DATABASE_URL: se corre en Docker en la miniPc")
	}

	ctx, cancelar := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelar()

	almacen, err := Abrir(ctx, url)
	if err != nil {
		t.Fatalf("abriendo la base: %v", err)
	}
	defer almacen.Cerrar()

	dir := filepath.Join("..", "..", "migrations")
	if err := almacen.Migrar(ctx, dir); err != nil {
		t.Fatalf("migrando: %v", err)
	}
	// Se aplica dos veces: la segunda no debe fallar (es idempotente).
	if err := almacen.Migrar(ctx, dir); err != nil {
		t.Fatalf("migrando de nuevo: %v", err)
	}

	tablas, err := almacen.Tablas(ctx)
	if err != nil {
		t.Fatalf("listando tablas: %v", err)
	}
	buscada := map[string]bool{}
	for _, nombre := range tablas {
		buscada[nombre] = true
	}
	for _, esperada := range []string{"tareas", "eventos", "migraciones_aplicadas"} {
		if !buscada[esperada] {
			t.Fatalf("falta la tabla %q en %v", esperada, tablas)
		}
	}
}
