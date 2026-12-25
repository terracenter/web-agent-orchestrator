// Paquete server: rutas HTTP y pintado de plantillas.
package server

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/terracenter/web-agent-orchestrator/internal/model"
)

// ListadorAgentes es lo que el servidor necesita del motor.
type ListadorAgentes interface {
	Agentes(ctx context.Context) ([]model.Agente, error)
}

// LectorCapacidad es lo que el servidor necesita de Observer.
type LectorCapacidad interface {
	Capacidad(ctx context.Context) ([]model.Capacidad, error)
}

// AlmacenTareas es lo que el servidor necesita de la base propia del panel.
type AlmacenTareas interface {
	CrearTarea(ctx context.Context, titulo string) (model.Tarea, error)
	ListarTareas(ctx context.Context) ([]model.Tarea, error)
	Tarea(ctx context.Context, id string) (model.Tarea, error)
	CambiarEstado(ctx context.Context, id, estado string) error
	Eventos(ctx context.Context, tareaID string) ([]model.Evento, error)
}

// Columna es una columna del tablero con sus tareas.
type Columna struct {
	Estado string
	Tareas []model.Tarea
}

// Servidor arma las rutas del Centro de Control.
type Servidor struct {
	agentes    ListadorAgentes
	capacidad  LectorCapacidad // nil: Observer no configurado
	tareas     AlmacenTareas   // nil: sin base de datos
	plantillas map[string]*template.Template
	estaticos  string
}

// Datos es lo que recibe cada plantilla.
type Datos struct {
	Titulo      string
	Agentes     []model.Agente
	Capacidades []model.Capacidad
	Mensaje     string
	Columnas    []Columna
	Tarea       model.Tarea
	Eventos     []model.Evento
	Revisiones  []model.Tarea
	Estados     []string
	Decisiones  []string
}

// Nuevo construye el manejador HTTP.
func Nuevo(agentes ListadorAgentes, capacidad LectorCapacidad, tareas AlmacenTareas, plantillas map[string]*template.Template, estaticos string) http.Handler {
	s := &Servidor{agentes: agentes, capacidad: capacidad, tareas: tareas, plantillas: plantillas, estaticos: estaticos}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.inicio)
	mux.HandleFunc("GET /agentes", s.listaAgentes)
	mux.HandleFunc("GET /capacidad", s.listaCapacidad)
	mux.HandleFunc("GET /tablero", s.tablero)
	mux.HandleFunc("POST /tareas", s.nuevaTarea)
	mux.HandleFunc("POST /tareas/{id}/estado", s.moverTarea)
	mux.HandleFunc("GET /hilos/{id}", s.hilo)
	mux.HandleFunc("GET /aprobaciones", s.aprobaciones)
	mux.HandleFunc("POST /aprobaciones/{id}/decision", s.decidirTarea)
	mux.HandleFunc("GET /salud", s.salud)
	mux.Handle("GET /estaticos/", http.StripPrefix("/estaticos/", http.FileServer(http.Dir(estaticos))))
	return mux
}

// CargarPlantillas prepara un juego por pagina (layout + componentes + pagina).
func CargarPlantillas(dir string) (map[string]*template.Template, error) {
	paginas, err := filepath.Glob(filepath.Join(dir, "pages", "*.html"))
	if err != nil {
		return nil, err
	}
	if len(paginas) == 0 {
		return nil, fmt.Errorf("no hay paginas en %s", dir)
	}

	juegos := make(map[string]*template.Template, len(paginas))
	for _, pagina := range paginas {
		nombre := strings.TrimSuffix(filepath.Base(pagina), ".html")
		juego, err := template.New(nombre).ParseGlob(filepath.Join(dir, "layouts", "*.html"))
		if err != nil {
			return nil, err
		}
		if _, err := juego.ParseGlob(filepath.Join(dir, "components", "*.html")); err != nil {
			return nil, err
		}
		if _, err := juego.ParseFiles(pagina); err != nil {
			return nil, err
		}
		juegos[nombre] = juego
	}
	return juegos, nil
}

func (s *Servidor) inicio(w http.ResponseWriter, _ *http.Request) {
	s.pintar(w, "inicio", Datos{Titulo: "Inicio"})
}

func (s *Servidor) listaAgentes(w http.ResponseWriter, r *http.Request) {
	agentes, err := s.agentes.Agentes(r.Context())
	if err != nil {
		slog.Error("consultando el catalogo de agentes", "error", err)
		http.Error(w, "no se pudo consultar el catalogo de agentes", http.StatusBadGateway)
		return
	}
	s.pintar(w, "agentes", Datos{Titulo: "Agentes", Agentes: agentes})
}

func (s *Servidor) listaCapacidad(w http.ResponseWriter, r *http.Request) {
	if s.capacidad == nil {
		s.pintar(w, "capacidad", Datos{Titulo: "Capacidad", Mensaje: "Observer no esta configurado (falta OAW_OBSERVER_URL)."})
		return
	}
	capacidades, err := s.capacidad.Capacidad(r.Context())
	if err != nil {
		slog.Error("consultando la capacidad de observer", "error", err)
		w.WriteHeader(http.StatusBadGateway)
		s.pintar(w, "capacidad", Datos{Titulo: "Capacidad", Mensaje: "No se pudo leer la capacidad de Observer."})
		return
	}
	s.pintar(w, "capacidad", Datos{Titulo: "Capacidad", Capacidades: capacidades})
}

// cabeceraHtmx marca las peticiones parciales de HTMX.
const cabeceraHtmx = "HX-Request"

func (s *Servidor) tablero(w http.ResponseWriter, r *http.Request) {
	s.conTablero(w, r, "", http.StatusOK)
}

func (s *Servidor) nuevaTarea(w http.ResponseWriter, r *http.Request) {
	if s.tareas == nil {
		http.Error(w, "falta la base de datos", http.StatusServiceUnavailable)
		return
	}
	if _, err := s.tareas.CrearTarea(r.Context(), r.FormValue("titulo")); err != nil {
		s.conTablero(w, r, "No se pudo crear la tarea: "+err.Error(), http.StatusBadRequest)
		return
	}
	s.conTablero(w, r, "", http.StatusOK)
}

func (s *Servidor) moverTarea(w http.ResponseWriter, r *http.Request) {
	if s.tareas == nil {
		http.Error(w, "falta la base de datos", http.StatusServiceUnavailable)
		return
	}
	err := s.tareas.CambiarEstado(r.Context(), r.PathValue("id"), r.FormValue("estado"))
	switch {
	case errors.Is(err, model.ErrNoExiste):
		s.conTablero(w, r, "La tarea no existe.", http.StatusNotFound)
	case err != nil:
		s.conTablero(w, r, "No se pudo mover la tarea: "+err.Error(), http.StatusBadRequest)
	default:
		s.conTablero(w, r, "", http.StatusOK)
	}
}

func (s *Servidor) hilo(w http.ResponseWriter, r *http.Request) {
	if s.tareas == nil {
		s.pintar(w, "hilo", Datos{Titulo: "Hilo", Mensaje: "Falta la base de datos (OAW_DATABASE_URL)."})
		return
	}
	tarea, err := s.tareas.Tarea(r.Context(), r.PathValue("id"))
	if errors.Is(err, model.ErrNoExiste) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error("buscando la tarea", "error", err)
		http.Error(w, "no se pudo leer la tarea", http.StatusBadGateway)
		return
	}
	eventos, err := s.tareas.Eventos(r.Context(), tarea.ID)
	if err != nil {
		slog.Error("leyendo el hilo", "error", err)
		http.Error(w, "no se pudo leer el hilo", http.StatusBadGateway)
		return
	}
	s.pintar(w, "hilo", Datos{Titulo: "Hilo", Tarea: tarea, Eventos: eventos})
}

func (s *Servidor) aprobaciones(w http.ResponseWriter, r *http.Request) {
	s.conAprobaciones(w, r, "", http.StatusOK)
}

// decidirTarea aprueba o rechaza una tarea en revision desde la pantalla de aprobaciones.
func (s *Servidor) decidirTarea(w http.ResponseWriter, r *http.Request) {
	if s.tareas == nil {
		http.Error(w, "falta la base de datos", http.StatusServiceUnavailable)
		return
	}
	estado := r.FormValue("estado")
	if estado != model.EstadoAprobada && estado != model.EstadoRechazada {
		s.conAprobaciones(w, r, "Solo se puede aprobar o rechazar.", http.StatusBadRequest)
		return
	}
	err := s.tareas.CambiarEstado(r.Context(), r.PathValue("id"), estado)
	switch {
	case errors.Is(err, model.ErrNoExiste):
		s.conAprobaciones(w, r, "La tarea no existe.", http.StatusNotFound)
	case err != nil:
		s.conAprobaciones(w, r, "No se pudo guardar la decision: "+err.Error(), http.StatusBadRequest)
	default:
		s.conAprobaciones(w, r, "", http.StatusOK)
	}
}

func (s *Servidor) conAprobaciones(w http.ResponseWriter, r *http.Request, mensaje string, codigo int) {
	if s.tareas == nil {
		s.pintar(w, "aprobaciones", Datos{Titulo: "Aprobaciones", Mensaje: "Falta la base de datos (OAW_DATABASE_URL)."})
		return
	}
	tareas, err := s.tareas.ListarTareas(r.Context())
	if err != nil {
		slog.Error("listando tareas", "error", err)
		http.Error(w, "no se pudo leer el tablero", http.StatusBadGateway)
		return
	}
	var revisiones []model.Tarea
	for _, tarea := range tareas {
		if tarea.Estado == model.EstadoRevision {
			revisiones = append(revisiones, tarea)
		}
	}
	if codigo != http.StatusOK {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(codigo)
	}
	s.pintarBloque(w, r, "aprobaciones", "aprobaciones", Datos{
		Titulo:     "Aprobaciones",
		Mensaje:    mensaje,
		Revisiones: revisiones,
		Decisiones: []string{model.EstadoAprobada, model.EstadoRechazada},
	})
}

// conTablero pinta el tablero completo o solo su bloque (peticiones de HTMX).
func (s *Servidor) conTablero(w http.ResponseWriter, r *http.Request, mensaje string, codigo int) {
	if s.tareas == nil {
		s.pintar(w, "tablero", Datos{Titulo: "Tablero", Mensaje: "Falta la base de datos (OAW_DATABASE_URL)."})
		return
	}
	tareas, err := s.tareas.ListarTareas(r.Context())
	if err != nil {
		slog.Error("listando tareas", "error", err)
		http.Error(w, "no se pudo leer el tablero", http.StatusBadGateway)
		return
	}
	columnas := make([]Columna, len(model.Estados))
	for i, estado := range model.Estados {
		columnas[i] = Columna{Estado: estado}
	}
	for _, tarea := range tareas {
		for i := range columnas {
			if columnas[i].Estado == tarea.Estado {
				columnas[i].Tareas = append(columnas[i].Tareas, tarea)
			}
		}
	}
	if codigo != http.StatusOK {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(codigo)
	}
	s.pintarBloque(w, r, "tablero", "tablero", Datos{
		Titulo:   "Tablero",
		Mensaje:  mensaje,
		Columnas: columnas,
		Estados:  model.Estados[:],
	})
}

func (s *Servidor) salud(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, "ok")
}

func (s *Servidor) pintar(w http.ResponseWriter, pagina string, datos Datos) {
	juego, existe := s.plantillas[pagina]
	if !existe {
		slog.Error("pagina desconocida", "pagina", pagina)
		http.Error(w, "pagina desconocida", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := juego.ExecuteTemplate(w, "base", datos); err != nil {
		slog.Error("pintando la pagina", "pagina", pagina, "error", err)
	}
}

// pintarBloque pinta solo el bloque pedido cuando la peticion viene de HTMX.
func (s *Servidor) pintarBloque(w http.ResponseWriter, r *http.Request, pagina, bloque string, datos Datos) {
	if r.Header.Get(cabeceraHtmx) == "" {
		s.pintar(w, pagina, datos)
		return
	}
	juego, existe := s.plantillas[pagina]
	if !existe {
		slog.Error("pagina desconocida", "pagina", pagina)
		http.Error(w, "pagina desconocida", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := juego.ExecuteTemplate(w, bloque, datos); err != nil {
		slog.Error("pintando el bloque", "pagina", pagina, "bloque", bloque, "error", err)
	}
}
