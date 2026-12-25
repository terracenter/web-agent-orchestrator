# Instalación y uso

Cómo dejar el Centro de Control (OAW) funcionando en una máquina, desde cero.

## 1. Requisitos

| Pieza | Versión | ¿Obligatoria? |
|---|---|---|
| Go | la de `go.mod` (el host baja el toolchain que falte) | sí, para compilar |
| `orq` | el del taller (`orq --help`) | sí, para la pantalla de agentes |
| PostgreSQL | 17 | no: sin base el panel funciona, pero el tablero avisa y no guarda |
| Observer-LLM | el desplegado del taller | no: sin él la pantalla de capacidad avisa |
| Docker | con Compose V2 | solo para las pruebas con base (miniPc) |

## 2. Compilar

```bash
make build        # deja el binario en bin/oawd
make lint         # gofmt + go vet
make test         # pruebas normales, con -race y vet
```

## 3. Configurar

Todo se lee del entorno; los nombres y sus valores por defecto viven en `internal/config`:

| Variable | Para qué | Por defecto |
|---|---|---|
| `OAW_DIRECCION` | dirección donde escucha el servidor | `:8095` |
| `OAW_DATABASE_URL` | PostgreSQL del panel | vacío (sin base) |
| `OAW_ORQ_BIN` | binario de `orq` | `orq` |
| `OAW_PLANTILLAS` | carpeta de las plantillas HTML | `web/templates` |
| `OAW_ESTATICOS` | carpeta de los archivos estáticos (CSS, JS) | `web/static` |
| `OAW_MIGRACIONES` | carpeta de las migraciones SQL | `migrations` |
| `OAW_OBSERVER_URL` | API de Observer-LLM | vacío (sin Observer) |
| `OAW_OBSERVER_USUARIO` / `OAW_OBSERVER_CLAVE` | sesión con la que se consulta Observer | vacío |

Ejemplo:

```bash
export OAW_DIRECCION=:8095
export OAW_DATABASE_URL='postgres://usuario:clave@localhost:5432/centro_control?sslmode=disable'
export OAW_ORQ_BIN=orq
export OAW_OBSERVER_URL='http://observer:8080'
export OAW_OBSERVER_USUARIO='usuario'
export OAW_OBSERVER_CLAVE='clave'
```

Las claves no se escriben en el repo ni en archivos versionados: van por entorno.

## 4. Base de datos (opcional)

1. Crea la base y el usuario (una vez):

   ```sql
   CREATE DATABASE centro_control;
   CREATE USER oaw WITH PASSWORD '...';
   GRANT ALL PRIVILEGES ON DATABASE centro_control TO oaw;
   ```

   Y dentro de esa base, el permiso para crear tablas en el esquema `public`
   (en PostgreSQL 15 y posteriores el esquema ya no deja crear a cualquiera):

   ```sql
   \c centro_control
   GRANT ALL ON SCHEMA public TO oaw;
   ```

2. Al arrancar, `oawd` aplica solo las migraciones de `migrations/` que falten
   (cada una en una transacción y se registra en `migraciones_aplicadas`).

## 5. Arrancar

```bash
make dev                      # go run ./cmd/oawd
# o
./bin/oawd
```

Comprobación rápida: `curl -s localhost:8095/salud` debe responder `ok`.

| Ruta | Qué muestra |
|---|---|
| `/agentes` | el catálogo de agentes del motor `orq` |
| `/capacidad` | consumo y cupo que quedan, según Observer-LLM |
| `/tablero` | las tareas en columnas por estado, con alta y movimiento |
| `/hilos/<id>` | el hilo de una tarea: su estado y todos sus eventos |
| `/aprobaciones` | las tareas en revisión, con botones para aprobar o rechazar |

## 6. Pruebas con base en Docker (miniPc)

Reusa el PostgreSQL que ya está encendido en la miniPc (`humanbyte-postgres`);
no se levanta otra base. Desde la copia del repo en la miniPc:

```bash
OAW_RED_PRUEBAS=<red-de-humanbyte-postgres> \
OAW_DATABASE_URL='postgres://<usuario>:<clave>@humanbyte-postgres:5432/centro_control_test?sslmode=disable' \
docker compose -f compose.test.yml run --rm tests
```

La red y la URL se piden por entorno a propósito: no se escriben datos de
conexión en el repo.

## 7. Parar

El servidor atiende `SIGINT` (Ctrl-C) y `SIGTERM`: deja de aceptar peticiones y
da hasta 10 segundos a las que están en curso antes de cerrar.
