// Paquete model: tipos compartidos del Centro de Control.
package model

import (
	"errors"
	"time"
)

// Estados del tablero: UNICA fuente de los estados validos de una tarea.
// El orden es el de las columnas del tablero.
var Estados = [...]string{EstadoPendiente, EstadoEnCurso, EstadoRevision, EstadoAprobada, EstadoRechazada}

const (
	// EstadoPendiente es el estado con el que nace una tarea.
	EstadoPendiente = "pendiente"
	// EstadoEnCurso: alguien la esta trabajando.
	EstadoEnCurso = "en curso"
	// EstadoRevision: espera la decision de aprobacion.
	EstadoRevision = "en revision"
	// EstadoAprobada: la revision dijo que si.
	EstadoAprobada = "aprobada"
	// EstadoRechazada: la revision dijo que no.
	EstadoRechazada = "rechazada"

	// TipoEventoEstado marca en el hilo cada cambio de estado de la tarea.
	TipoEventoEstado = "estado"
)

// EstadoValido dice si el estado es uno de los del tablero.
func EstadoValido(estado string) bool {
	for _, conocido := range Estados {
		if estado == conocido {
			return true
		}
	}
	return false
}

// ErrNoExiste marca un id que no está en la base (HTTP 404 en la pantalla).
var ErrNoExiste = errors.New("no existe")

// Tarea es una pieza de trabajo del tablero (fila de la tabla tareas).
type Tarea struct {
	ID            string
	Titulo        string
	Estado        string
	CreadaEn      time.Time
	ActualizadaEn time.Time
}

// Evento es una linea del hilo de una tarea (fila de la tabla eventos).
type Evento struct {
	ID       int64
	TareaID  string
	Tipo     string
	Datos    string
	CreadoEn time.Time
}
