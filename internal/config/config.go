// Paquete config: UNICA fuente de los valores del proceso. El resto del codigo
// nunca escribe puertos, rutas ni nombres de binarios a mano: los recibe resueltos.
package config

import "time"

// Config reune lo que el proceso necesita para arrancar.
type Config struct {
	Direccion       string
	BaseDeDatos     string
	BinarioOrq      string
	PlantillasDir   string
	EstaticosDir    string
	MigracionesDir  string
	ObserverURL     string
	ObserverUsuario string
	ObserverClave   string
	LimiteOrq       time.Duration
	LimiteObserver  time.Duration
}

// Valores por defecto: viven SOLO aqui.
const (
	direccionPorDefecto      = ":8095"
	binarioOrqPorDefecto     = "orq"
	plantillasPorDefecto     = "web/templates"
	estaticosPorDefecto      = "web/static"
	migracionesPorDefecto    = "migrations"
	limiteOrqPorDefecto      = 15 * time.Second
	limiteObserverPorDefecto = 10 * time.Second
)

// Cargar arma la configuracion desde el entorno. getenv se inyecta para poder probarla.
func Cargar(getenv func(string) string) Config {
	return Config{
		Direccion:      valor(getenv, "OAW_DIRECCION", direccionPorDefecto),
		BaseDeDatos:    getenv("OAW_DATABASE_URL"), // sin valor por defecto: una URL con clave no se escribe en el codigo
		BinarioOrq:     valor(getenv, "OAW_ORQ_BIN", binarioOrqPorDefecto),
		PlantillasDir:  valor(getenv, "OAW_PLANTILLAS", plantillasPorDefecto),
		EstaticosDir:   valor(getenv, "OAW_ESTATICOS", estaticosPorDefecto),
		MigracionesDir: valor(getenv, "OAW_MIGRACIONES", migracionesPorDefecto),
		// Observer es opcional: sin URL, la pantalla lo dice en vez de fallar al arrancar.
		ObserverURL:     getenv("OAW_OBSERVER_URL"),
		ObserverUsuario: getenv("OAW_OBSERVER_USUARIO"),
		ObserverClave:   getenv("OAW_OBSERVER_CLAVE"),
		LimiteOrq:       limiteOrqPorDefecto,
		LimiteObserver:  limiteObserverPorDefecto,
	}
}

func valor(getenv func(string) string, nombre, porDefecto string) string {
	if v := getenv(nombre); v != "" {
		return v
	}
	return porDefecto
}
