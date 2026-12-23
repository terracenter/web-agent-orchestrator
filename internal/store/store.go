package store

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Almacen envuelve el pool de conexiones.
type Almacen struct {
	pool *pgxpool.Pool
}

// Abrir conecta y comprueba que la base responde.
func Abrir(ctx context.Context, url string) (*Almacen, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("conectando a la base: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("la base no responde: %w", err)
	}
	return &Almacen{pool: pool}, nil
}

// Cerrar suelta las conexiones.
func (a *Almacen) Cerrar() { a.pool.Close() }

// Migrar aplica en orden los .sql de la carpeta que aun no esten registrados.
func (a *Almacen) Migrar(ctx context.Context, dir string) error {
	if _, err := a.pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS migraciones_aplicadas (
		nombre text PRIMARY KEY,
		aplicada_en timestamptz NOT NULL DEFAULT now()
	)`); err != nil {
		return fmt.Errorf("creando la tabla de migraciones: %w", err)
	}

	archivos, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil {
		return err
	}
	sort.Strings(archivos)

	for _, archivo := range archivos {
		nombre := filepath.Base(archivo)

		var existe bool
		if err := a.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM migraciones_aplicadas WHERE nombre = $1)`, nombre).Scan(&existe); err != nil {
			return err
		}
		if existe {
			continue
		}

		// #nosec G304 -- la ruta sale de la carpeta de migraciones configurada, no de entrada externa.
		sql, err := os.ReadFile(archivo)
		if err != nil {
			return err
		}

		tx, err := a.pool.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(sql)); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("aplicando %s: %w", nombre, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO migraciones_aplicadas (nombre) VALUES ($1)`, nombre); err != nil {
			_ = tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

// Tablas lista las tablas del esquema public, incluida la de migraciones.
func (a *Almacen) Tablas(ctx context.Context) ([]string, error) {
	filas, err := a.pool.Query(ctx, `SELECT tablename FROM pg_tables WHERE schemaname = 'public' ORDER BY tablename`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	var tablas []string
	for filas.Next() {
		var nombre string
		if err := filas.Scan(&nombre); err != nil {
			return nil, err
		}
		tablas = append(tablas, nombre)
	}
	return tablas, filas.Err()
}

// Limpiar borra todas las tablas (solo para entornos de prueba): deja la base
// como la encontro, para que la proxima corrida vuelva a migrar desde cero.
func (a *Almacen) Limpiar(ctx context.Context) error {
	tablas, err := a.Tablas(ctx)
	if err != nil {
		return err
	}
	for _, tabla := range tablas {
		sentencia := fmt.Sprintf("DROP TABLE IF EXISTS %s CASCADE", pgx.Identifier{tabla}.Sanitize())
		if _, err := a.pool.Exec(ctx, sentencia); err != nil {
			return err
		}
	}
	return nil
}
