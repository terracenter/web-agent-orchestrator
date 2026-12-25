// Paquete server: rutas HTTP y pintado de plantillas.
package server

import (
	"context"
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

// Servidor arma las rutas del Centro de Control.
type Servidor struct {
	agentes    ListadorAgentes
	capacidad  LectorCapacidad // nil: Observer no configurado
	plantillas map[string]*template.Template
	estaticos  string
}

// Datos es lo que recibe cada plantilla.
type Datos struct {
	Titulo      string
	Agentes     []model.Agente
	Capacidades []model.Capacidad
	Mensaje     string
}

// Nuevo construye el manejador HTTP.
func Nuevo(agentes ListadorAgentes, capacidad LectorCapacidad, plantillas map[string]*template.Template, estaticos string) http.Handler {
	s := &Servidor{agentes: agentes, capacidad: capacidad, plantillas: plantillas, estaticos: estaticos}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.inicio)
	mux.HandleFunc("GET /agentes", s.listaAgentes)
	mux.HandleFunc("GET /capacidad", s.listaCapacidad)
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
