package server

import (
	"context"
	"errors"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/terracenter/web-agent-orchestrator/internal/model"
)

type listadorFalso struct {
	agentes []model.Agente
	err     error
}

func (l listadorFalso) Agentes(context.Context) ([]model.Agente, error) {
	return l.agentes, l.err
}

type lectorFalso struct {
	capacidad []model.Capacidad
	err       error
}

func (l lectorFalso) Capacidad(context.Context) ([]model.Capacidad, error) {
	return l.capacidad, l.err
}

func plantillasReales(t *testing.T) map[string]*template.Template {
	t.Helper()
	juegos, err := CargarPlantillas(filepath.Join("..", "..", "web", "templates"))
	if err != nil {
		t.Fatalf("cargando plantillas: %v", err)
	}
	return juegos
}

func pedir(t *testing.T, h http.Handler, ruta string) *httptest.ResponseRecorder {
	t.Helper()
	respuesta := httptest.NewRecorder()
	h.ServeHTTP(respuesta, httptest.NewRequest(http.MethodGet, ruta, nil))
	return respuesta
}

func TestAgentesPintaElCatalogo(t *testing.T) {
	h := Nuevo(listadorFalso{agentes: []model.Agente{{Nombre: "codex", Modelo: "gpt-5.5", Verificado: true}}}, nil, nil, plantillasReales(t), t.TempDir())

	respuesta := pedir(t, h, "/agentes")
	if respuesta.Code != http.StatusOK {
		t.Fatalf("codigo = %d, se esperaba 200", respuesta.Code)
	}
	cuerpo := respuesta.Body.String()
	for _, esperado := range []string{"codex", "gpt-5.5"} {
		if !strings.Contains(cuerpo, esperado) {
			t.Fatalf("la pagina no muestra %q", esperado)
		}
	}
}

func TestAgentesConErrorResponde502(t *testing.T) {
	h := Nuevo(listadorFalso{err: errors.New("orq no responde")}, nil, nil, plantillasReales(t), t.TempDir())
	if respuesta := pedir(t, h, "/agentes"); respuesta.Code != http.StatusBadGateway {
		t.Fatalf("codigo = %d, se esperaba 502", respuesta.Code)
	}
}

func TestSaludRespondeOk(t *testing.T) {
	h := Nuevo(listadorFalso{}, nil, nil, plantillasReales(t), t.TempDir())
	respuesta := pedir(t, h, "/salud")
	if respuesta.Code != http.StatusOK || strings.TrimSpace(respuesta.Body.String()) != "ok" {
		t.Fatalf("salud = %d %q", respuesta.Code, respuesta.Body.String())
	}
}

func TestInicioResponde(t *testing.T) {
	h := Nuevo(listadorFalso{}, nil, nil, plantillasReales(t), t.TempDir())
	if respuesta := pedir(t, h, "/"); respuesta.Code != http.StatusOK {
		t.Fatalf("codigo = %d, se esperaba 200", respuesta.Code)
	}
}

func TestCapacidadSinObserverLoDice(t *testing.T) {
	h := Nuevo(listadorFalso{}, nil, nil, plantillasReales(t), t.TempDir())
	respuesta := pedir(t, h, "/capacidad")
	if respuesta.Code != http.StatusOK {
		t.Fatalf("codigo = %d, se esperaba 200", respuesta.Code)
	}
	if !strings.Contains(respuesta.Body.String(), "no esta configurado") {
		t.Fatalf("la pagina no avisa de la falta de configuracion: %q", respuesta.Body.String())
	}
}

func TestCapacidadPintaLosDatos(t *testing.T) {
	usado := 27.5
	h := Nuevo(listadorFalso{}, lectorFalso{capacidad: []model.Capacidad{{Agente: "codex", Modelo: "gpt-5.5", Ventana: "semana", Usado: &usado}}}, nil, plantillasReales(t), t.TempDir())

	respuesta := pedir(t, h, "/capacidad")
	if respuesta.Code != http.StatusOK {
		t.Fatalf("codigo = %d, se esperaba 200", respuesta.Code)
	}
	cuerpo := respuesta.Body.String()
	for _, esperado := range []string{"codex", "gpt-5.5", "semana", "27.5%"} {
		if !strings.Contains(cuerpo, esperado) {
			t.Fatalf("la pagina no muestra %q", esperado)
		}
	}
}

func TestCapacidadSinDatosLoDice(t *testing.T) {
	h := Nuevo(listadorFalso{}, lectorFalso{}, nil, plantillasReales(t), t.TempDir())
	if cuerpo := pedir(t, h, "/capacidad").Body.String(); !strings.Contains(cuerpo, "no devolvio capacidad") {
		t.Fatalf("la pagina no avisa del catalogo vacio: %q", cuerpo)
	}
}

func TestCapacidadConErrorResponde502(t *testing.T) {
	h := Nuevo(listadorFalso{}, lectorFalso{err: errors.New("observer no responde")}, nil, plantillasReales(t), t.TempDir())
	if respuesta := pedir(t, h, "/capacidad"); respuesta.Code != http.StatusBadGateway {
		t.Fatalf("codigo = %d, se esperaba 502", respuesta.Code)
	}
}

type tareasFalsas struct {
	tareas   []model.Tarea
	eventos  []model.Evento
	err      error
	errCrear error
	creadas  []string
	movidas  []string
}

func (f *tareasFalsas) CrearTarea(_ context.Context, titulo string) (model.Tarea, error) {
	if f.errCrear != nil {
		return model.Tarea{}, f.errCrear
	}
	if f.err != nil {
		return model.Tarea{}, f.err
	}
	f.creadas = append(f.creadas, titulo)
	tarea := model.Tarea{ID: "nueva", Titulo: titulo, Estado: model.EstadoPendiente}
	f.tareas = append(f.tareas, tarea)
	return tarea, nil
}

func (f *tareasFalsas) ListarTareas(context.Context) ([]model.Tarea, error) { return f.tareas, f.err }

func (f *tareasFalsas) Tarea(_ context.Context, id string) (model.Tarea, error) {
	for _, tarea := range f.tareas {
		if tarea.ID == id {
			return tarea, nil
		}
	}
	return model.Tarea{}, model.ErrNoExiste
}

func (f *tareasFalsas) CambiarEstado(_ context.Context, id, estado string) error {
	if f.err != nil {
		return f.err
	}
	for i := range f.tareas {
		if f.tareas[i].ID == id {
			f.tareas[i].Estado = estado
			f.movidas = append(f.movidas, id+"="+estado)
			return nil
		}
	}
	return model.ErrNoExiste
}

func (f *tareasFalsas) Eventos(context.Context, string) ([]model.Evento, error) {
	return f.eventos, f.err
}

func enviar(t *testing.T, h http.Handler, metodo, ruta string, forma url.Values, cabeceras map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	peticion := httptest.NewRequest(metodo, ruta, strings.NewReader(forma.Encode()))
	peticion.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for nombre, valor := range cabeceras {
		peticion.Header.Set(nombre, valor)
	}
	respuesta := httptest.NewRecorder()
	h.ServeHTTP(respuesta, peticion)
	return respuesta
}

func TestTableroSinBaseLoDice(t *testing.T) {
	h := Nuevo(listadorFalso{}, nil, nil, plantillasReales(t), t.TempDir())
	if cuerpo := pedir(t, h, "/tablero").Body.String(); !strings.Contains(cuerpo, "Falta la base de datos") {
		t.Fatalf("la pagina no avisa de la falta de base: %q", cuerpo)
	}
}

func TestTableroReparteLasTareasEnColumnas(t *testing.T) {
	falso := &tareasFalsas{tareas: []model.Tarea{
		{ID: "1", Titulo: "subir el panel", Estado: model.EstadoPendiente},
		{ID: "2", Titulo: "revisar el hilo", Estado: model.EstadoRevision},
	}}
	h := Nuevo(listadorFalso{}, nil, falso, plantillasReales(t), t.TempDir())

	cuerpo := pedir(t, h, "/tablero").Body.String()
	for _, esperado := range []string{"subir el panel", "revisar el hilo", model.EstadoPendiente, model.EstadoRevision} {
		if !strings.Contains(cuerpo, esperado) {
			t.Fatalf("el tablero no muestra %q", esperado)
		}
	}
	// Cada tarea aparece en su columna, no en otra: se comprueba por el orden del HTML.
	if strings.Index(cuerpo, model.EstadoRevision) > strings.Index(cuerpo, "revisar el hilo") {
		t.Fatal("la tarea de revision aparece antes de su columna")
	}
}

func TestCrearTareaDesdeElFormulario(t *testing.T) {
	falso := &tareasFalsas{}
	h := Nuevo(listadorFalso{}, nil, falso, plantillasReales(t), t.TempDir())

	respuesta := enviar(t, h, http.MethodPost, "/tareas", url.Values{"titulo": {"otra tarea"}}, nil)
	if respuesta.Code != http.StatusOK {
		t.Fatalf("codigo = %d, se esperaba 200", respuesta.Code)
	}
	if len(falso.creadas) != 1 || falso.creadas[0] != "otra tarea" {
		t.Fatalf("creadas = %v", falso.creadas)
	}
}

func TestCrearTareaSinTituloAvisa(t *testing.T) {
	falso := &tareasFalsas{errCrear: errors.New("el titulo no puede estar vacio")}
	h := Nuevo(listadorFalso{}, nil, falso, plantillasReales(t), t.TempDir())

	respuesta := enviar(t, h, http.MethodPost, "/tareas", url.Values{"titulo": {""}}, nil)
	if respuesta.Code != http.StatusBadRequest {
		t.Fatalf("codigo = %d, se esperaba 400", respuesta.Code)
	}
	if !strings.Contains(respuesta.Body.String(), "No se pudo crear la tarea") {
		t.Fatalf("no avisa del fallo: %q", respuesta.Body.String())
	}
}

func TestMoverTarea(t *testing.T) {
	falso := &tareasFalsas{tareas: []model.Tarea{{ID: "1", Titulo: "subir el panel", Estado: model.EstadoPendiente}}}
	h := Nuevo(listadorFalso{}, nil, falso, plantillasReales(t), t.TempDir())

	respuesta := enviar(t, h, http.MethodPost, "/tareas/1/estado", url.Values{"estado": {model.EstadoEnCurso}}, nil)
	if respuesta.Code != http.StatusOK {
		t.Fatalf("codigo = %d, se esperaba 200", respuesta.Code)
	}
	if len(falso.movidas) != 1 || falso.movidas[0] != "1="+model.EstadoEnCurso {
		t.Fatalf("movidas = %v", falso.movidas)
	}
}

func TestMoverTareaInexistenteResponde404(t *testing.T) {
	h := Nuevo(listadorFalso{}, nil, &tareasFalsas{}, plantillasReales(t), t.TempDir())
	respuesta := enviar(t, h, http.MethodPost, "/tareas/99/estado", url.Values{"estado": {model.EstadoAprobada}}, nil)
	if respuesta.Code != http.StatusNotFound {
		t.Fatalf("codigo = %d, se esperaba 404", respuesta.Code)
	}
}

func TestHiloMuestraLosEventos(t *testing.T) {
	falso := &tareasFalsas{
		tareas:  []model.Tarea{{ID: "1", Titulo: "subir el panel", Estado: model.EstadoEnCurso}},
		eventos: []model.Evento{{ID: 1, Tipo: model.TipoEventoEstado, Datos: `{"estado":"en curso"}`}},
	}
	h := Nuevo(listadorFalso{}, nil, falso, plantillasReales(t), t.TempDir())

	respuesta := pedir(t, h, "/hilos/1")
	if respuesta.Code != http.StatusOK {
		t.Fatalf("codigo = %d, se esperaba 200", respuesta.Code)
	}
	for _, esperado := range []string{"subir el panel", model.TipoEventoEstado, "en curso"} {
		if !strings.Contains(respuesta.Body.String(), esperado) {
			t.Fatalf("el hilo no muestra %q", esperado)
		}
	}
}

func TestHiloInexistenteResponde404(t *testing.T) {
	h := Nuevo(listadorFalso{}, nil, &tareasFalsas{}, plantillasReales(t), t.TempDir())
	if respuesta := pedir(t, h, "/hilos/99"); respuesta.Code != http.StatusNotFound {
		t.Fatalf("codigo = %d, se esperaba 404", respuesta.Code)
	}
}

func TestAprobacionesSoloMuestraRevisiones(t *testing.T) {
	falso := &tareasFalsas{tareas: []model.Tarea{
		{ID: "1", Titulo: "lista para ver", Estado: model.EstadoRevision},
		{ID: "2", Titulo: "todavia en curso", Estado: model.EstadoEnCurso},
	}}
	h := Nuevo(listadorFalso{}, nil, falso, plantillasReales(t), t.TempDir())

	cuerpo := pedir(t, h, "/aprobaciones").Body.String()
	if !strings.Contains(cuerpo, "lista para ver") || strings.Contains(cuerpo, "todavia en curso") {
		t.Fatalf("la pantalla de aprobaciones filtra mal: %q", cuerpo)
	}
}

func TestDecidirSoloAprobarORechazar(t *testing.T) {
	falso := &tareasFalsas{tareas: []model.Tarea{{ID: "1", Titulo: "lista para ver", Estado: model.EstadoRevision}}}
	h := Nuevo(listadorFalso{}, nil, falso, plantillasReales(t), t.TempDir())

	if respuesta := enviar(t, h, http.MethodPost, "/aprobaciones/1/decision", url.Values{"estado": {"en curso"}}, nil); respuesta.Code != http.StatusBadRequest {
		t.Fatalf("codigo con estado no permitido = %d, se esperaba 400", respuesta.Code)
	}
	if respuesta := enviar(t, h, http.MethodPost, "/aprobaciones/1/decision", url.Values{"estado": {model.EstadoAprobada}}, nil); respuesta.Code != http.StatusOK {
		t.Fatalf("codigo aprobando = %d, se esperaba 200", respuesta.Code)
	}
	if len(falso.movidas) != 1 || falso.movidas[0] != "1="+model.EstadoAprobada {
		t.Fatalf("movidas = %v", falso.movidas)
	}
}

func TestPeticionHtmxDevuelveSoloElBloque(t *testing.T) {
	falso := &tareasFalsas{tareas: []model.Tarea{{ID: "1", Titulo: "subir el panel", Estado: model.EstadoPendiente}}}
	h := Nuevo(listadorFalso{}, nil, falso, plantillasReales(t), t.TempDir())

	cuerpo := enviar(t, h, http.MethodPost, "/tareas", url.Values{"titulo": {"x"}}, map[string]string{"HX-Request": "true"}).Body.String()
	if strings.Contains(cuerpo, "<html") || !strings.Contains(cuerpo, `id="tablero"`) {
		t.Fatalf("la respuesta HTMX no es el bloque del tablero: %q", cuerpo)
	}
}
