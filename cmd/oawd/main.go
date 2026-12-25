// Comando oawd: servidor web del Centro de Control (OAW).
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/terracenter/web-agent-orchestrator/internal/config"
	"github.com/terracenter/web-agent-orchestrator/internal/observer"
	"github.com/terracenter/web-agent-orchestrator/internal/orq"
	"github.com/terracenter/web-agent-orchestrator/internal/server"
	"github.com/terracenter/web-agent-orchestrator/internal/store"
)

func main() {
	if err := correr(); err != nil {
		slog.Error("oawd termino con error", "error", err)
		os.Exit(1)
	}
}

func correr() error {
	cfg := config.Cargar(os.Getenv)

	plantillas, err := server.CargarPlantillas(cfg.PlantillasDir)
	if err != nil {
		return err
	}

	cliente := orq.Nuevo(cfg.BinarioOrq, cfg.LimiteOrq)
	// Observer es opcional: sin URL, la pantalla de capacidad lo dice y el resto funciona.
	var capacidad server.LectorCapacidad
	if cfg.ObserverURL != "" {
		capacidad = observer.Nuevo(cfg.ObserverURL, cfg.ObserverUsuario, cfg.ObserverClave, cfg.LimiteObserver)
	}
	manejador := server.Nuevo(cliente, capacidad, plantillas, cfg.EstaticosDir)

	srv := &http.Server{
		Addr:              cfg.Direccion,
		Handler:           manejador,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, parar := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer parar()

	// La base es opcional para la pantalla: si no hay URL configurada, el panel
	// funciona solo leyendo el motor. Si la hay, se migra al arrancar.
	if cfg.BaseDeDatos != "" {
		almacen, err := store.Abrir(ctx, cfg.BaseDeDatos)
		if err != nil {
			return err
		}
		defer almacen.Cerrar()
		if err := almacen.Migrar(ctx, cfg.MigracionesDir); err != nil {
			return err
		}
	}

	errServidor := make(chan error, 1)
	go func() { errServidor <- srv.ListenAndServe() }()

	select {
	case err := <-errServidor:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		apagado, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelar()
		if err := srv.Shutdown(apagado); err != nil {
			return err
		}
	}
	return nil
}
