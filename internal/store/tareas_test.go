package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/terracenter/web-agent-orchestrator/internal/model"
)

// almacenDePrueba abre la base real y la deja migrada y limpia al terminar.
// Sin OAW_DATABASE_URL se salta: las pruebas con base se corren en Docker en la miniPc.
func almacenDePrueba(t *testing.T) *Almacen {
	t.Helper()
	url := os.Getenv("OAW_DATABASE_URL")
	if url == "" {
		t.Skip("sin OAW_DATABASE_URL: se corre en Docker en la miniPc")
	}
	ctx, cancelar := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancelar)

	almacen, err := Abrir(ctx, url)
	if err != nil {
		t.Fatalf("abriendo la base: %v", err)
	}
	t.Cleanup(almacen.Cerrar)

	if err := almacen.Migrar(ctx, filepath.Join("..", "..", "migrations")); err != nil {
		t.Fatalf("migrando: %v", err)
	}
	t.Cleanup(func() {
		if err := almacen.Limpiar(ctx); err != nil {
			t.Errorf("limpiando la base: %v", err)
		}
	})
	return almacen
}

func TestTareasYCaminoDeLosHilos(t *testing.T) {
	almacen := almacenDePrueba(t)
	ctx := context.Background()

	tarea, err := almacen.CrearTarea(ctx, "revisar la pantalla de capacidad")
	if err != nil {
		t.Fatalf("creando la tarea: %v", err)
	}
	if tarea.Estado != model.EstadoPendiente {
		t.Fatalf("estado inicial = %q, se esperaba %q", tarea.Estado, model.EstadoPendiente)
	}

	tareas, err := almacen.ListarTareas(ctx)
	if err != nil || len(tareas) != 1 || tareas[0].ID != tarea.ID {
		t.Fatalf("listando tareas = %v (%v)", tareas, err)
	}

	// El alta ya deja una linea en el hilo.
	eventos, err := almacen.Eventos(ctx, tarea.ID)
	if err != nil || len(eventos) != 1 {
		t.Fatalf("hilo tras crear = %v (%v)", eventos, err)
	}

	if err := almacen.CambiarEstado(ctx, tarea.ID, model.EstadoRevision); err != nil {
		t.Fatalf("cambiando estado: %v", err)
	}
	guardada, err := almacen.Tarea(ctx, tarea.ID)
	if err != nil || guardada.Estado != model.EstadoRevision {
		t.Fatalf("tarea tras cambiar = %+v (%v)", guardada, err)
	}
	if eventos, err = almacen.Eventos(ctx, tarea.ID); err != nil || len(eventos) != 2 {
		t.Fatalf("hilo tras cambiar = %d eventos (%v), se esperaban 2", len(eventos), err)
	}
}

func TestCambiarEstadoRechazaLoInvalido(t *testing.T) {
	almacen := almacenDePrueba(t)
	ctx := context.Background()

	tarea, err := almacen.CrearTarea(ctx, "otra tarea")
	if err != nil {
		t.Fatalf("creando la tarea: %v", err)
	}

	if err := almacen.CambiarEstado(ctx, tarea.ID, "hecho"); err == nil {
		t.Fatal("se esperaba error con un estado que no es del tablero")
	}
	if err := almacen.CambiarEstado(ctx, "00000000-0000-0000-0000-000000000000", model.EstadoAprobada); !errors.Is(err, model.ErrNoExiste) {
		t.Fatalf("error con id inexistente = %v, se esperaba ErrNoExiste", err)
	}
	if _, err := almacen.Tarea(ctx, "00000000-0000-0000-0000-000000000000"); !errors.Is(err, model.ErrNoExiste) {
		t.Fatalf("error buscando id inexistente = %v, se esperaba ErrNoExiste", err)
	}
}

func TestCrearTareaExigeTitulo(t *testing.T) {
	almacen := almacenDePrueba(t)
	if _, err := almacen.CrearTarea(context.Background(), "  "); err == nil {
		t.Fatal("se esperaba error con un titulo vacio")
	}
}
