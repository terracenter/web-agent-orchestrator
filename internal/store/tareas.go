package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/terracenter/web-agent-orchestrator/internal/model"
)

// ejecutor es lo minimo que comparten el pool y una transaccion para escribir.
type ejecutor interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// CrearTarea guarda una tarea nueva en el estado inicial y abre su hilo.
func (a *Almacen) CrearTarea(ctx context.Context, titulo string) (model.Tarea, error) {
	titulo = strings.TrimSpace(titulo)
	if titulo == "" {
		return model.Tarea{}, errors.New("el titulo no puede estar vacio")
	}
	var tarea model.Tarea
	err := a.pool.QueryRow(ctx, `
		INSERT INTO tareas (titulo, estado) VALUES ($1, $2)
		RETURNING id, titulo, estado, creada_en, actualizada_en`,
		titulo, model.EstadoPendiente,
	).Scan(&tarea.ID, &tarea.Titulo, &tarea.Estado, &tarea.CreadaEn, &tarea.ActualizadaEn)
	if err != nil {
		return model.Tarea{}, fmt.Errorf("creando la tarea: %w", err)
	}
	if err := a.anotar(ctx, nil, tarea.ID, model.TipoEventoEstado, map[string]string{"estado": tarea.Estado}); err != nil {
		return model.Tarea{}, err
	}
	return tarea, nil
}

// ListarTareas devuelve todas las tareas, la mas reciente primero.
func (a *Almacen) ListarTareas(ctx context.Context) ([]model.Tarea, error) {
	filas, err := a.pool.Query(ctx, `SELECT id, titulo, estado, creada_en, actualizada_en FROM tareas ORDER BY creada_en DESC`)
	if err != nil {
		return nil, fmt.Errorf("listando tareas: %w", err)
	}
	defer filas.Close()

	var tareas []model.Tarea
	for filas.Next() {
		var tarea model.Tarea
		if err := filas.Scan(&tarea.ID, &tarea.Titulo, &tarea.Estado, &tarea.CreadaEn, &tarea.ActualizadaEn); err != nil {
			return nil, err
		}
		tareas = append(tareas, tarea)
	}
	return tareas, filas.Err()
}

// Tarea busca una tarea por id.
func (a *Almacen) Tarea(ctx context.Context, id string) (model.Tarea, error) {
	var tarea model.Tarea
	err := a.pool.QueryRow(ctx, `SELECT id, titulo, estado, creada_en, actualizada_en FROM tareas WHERE id = $1`, id).
		Scan(&tarea.ID, &tarea.Titulo, &tarea.Estado, &tarea.CreadaEn, &tarea.ActualizadaEn)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Tarea{}, model.ErrNoExiste
	}
	if err != nil {
		return model.Tarea{}, fmt.Errorf("buscando la tarea: %w", err)
	}
	return tarea, nil
}

// CambiarEstado mueve la tarea y anota el cambio en su hilo, todo o nada.
func (a *Almacen) CambiarEstado(ctx context.Context, id, estado string) error {
	if !model.EstadoValido(estado) {
		return fmt.Errorf("el estado %q no es del tablero", estado)
	}
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	orden, err := tx.Exec(ctx, `UPDATE tareas SET estado = $1, actualizada_en = now() WHERE id = $2`, estado, id)
	if err != nil {
		return fmt.Errorf("cambiando el estado: %w", err)
	}
	if orden.RowsAffected() == 0 {
		return model.ErrNoExiste
	}
	if err := a.anotar(ctx, tx, id, model.TipoEventoEstado, map[string]string{"estado": estado}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Eventos devuelve el hilo de una tarea, del mas viejo al mas nuevo.
func (a *Almacen) Eventos(ctx context.Context, tareaID string) ([]model.Evento, error) {
	filas, err := a.pool.Query(ctx, `SELECT id, tarea_id, tipo, datos::text, creado_en FROM eventos WHERE tarea_id = $1 ORDER BY creado_en, id`, tareaID)
	if err != nil {
		return nil, fmt.Errorf("listando el hilo: %w", err)
	}
	defer filas.Close()

	var eventos []model.Evento
	for filas.Next() {
		var evento model.Evento
		if err := filas.Scan(&evento.ID, &evento.TareaID, &evento.Tipo, &evento.Datos, &evento.CreadoEn); err != nil {
			return nil, err
		}
		eventos = append(eventos, evento)
	}
	return eventos, filas.Err()
}

// anotar escribe una linea del hilo; con tx nil usa el pool directo.
func (a *Almacen) anotar(ctx context.Context, tx ejecutor, tareaID, tipo string, datos map[string]string) error {
	cuerpo, err := json.Marshal(datos)
	if err != nil {
		return fmt.Errorf("armando el evento: %w", err)
	}
	var destino ejecutor = a.pool
	if tx != nil {
		destino = tx
	}
	if _, err := destino.Exec(ctx, `INSERT INTO eventos (tarea_id, tipo, datos) VALUES ($1, $2, $3)`, tareaID, tipo, cuerpo); err != nil {
		return fmt.Errorf("anotando el evento: %w", err)
	}
	return nil
}
