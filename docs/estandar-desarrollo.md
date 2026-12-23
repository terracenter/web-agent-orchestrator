# Estándar de desarrollo de OAW

Reglas fijas del proyecto. Toda tarea que no las cumpla no pasa la puerta de calidad.

## 1. Lenguajes y responsabilidades

| Capa | Lenguaje / tecnología | Responsabilidad |
|---|---|---|
| Pantalla | Go `html/template` + HTMX + Alpine.js + Tailwind CSS | vistas, componentes atómicos, interacción sin framework de JavaScript |
| Servidor | Go (`net/http`, mux nativo) + `pgx/v5` | API, sesiones, autenticación, observabilidad, cuotas |
| Motor | Rust (`orq-agent`) | ejecución, políticas, sandbox, delegación, recibos |
| Datos | PostgreSQL 17 (con `pgvector`) | estado operativo, eventos, capacidad |

- No se reescribe lo que ya funciona: `orq` y `observer-llm` se consumen por su CLI o su API.
- No se introduce otra base de datos ni otro lenguaje sin decisión escrita de Freddy.

## 2. Sin hardcode

- Cada lista o valor (agentes, modelos, estados, rutas, puertos) sale de un solo sitio: configuración o variable de entorno.
- Cada lista lleva una prueba que falla si alguien la vuelve a escribir a mano.
- Sin secretos ni `.env` reales en el repo.

## 3. Orden del código

- Estructura: `cmd/`, `internal/`, `migrations/`, `web/templates/{layouts,components,pages}` y `web/static/`.
- Plantillas atómicas: un componente por archivo, sin HTML repetido.
- `gofmt`, `go vet` y el linter del proyecto en verde antes de abrir el PR.

## 4. Puerta de calidad (QA)

1. Todo trabajo va en rama `dev-*` con PR abierto; nada directo a `main`.
2. QA escribe sus propias pruebas y deja recibo `VERDE` o `ROJO` con la causa exacta.
3. `VERDE` → el PR se une y la rama se borra, sin preguntar.
4. `ROJO` → vuelve al autor con la causa (tope 3 intentos; al tercero decide Freddy).
5. Sin recibo guardado no hay veredicto auditable.

## 5. Entorno de pruebas

- Las pruebas corren con Docker en la miniPc del taller.
- Si ya hay un contenedor de PostgreSQL encendido se reusa con una base propia de pruebas (`centro_control_test`): el test de migraciones limpia sus tablas al terminar y las migraciones son idempotentes, así que la base se puede reutilizar entre corridas.
- El contenedor de la aplicación entra a la misma red de Docker que la base y se conecta por nombre y puerto interno.
- La misma versión de PostgreSQL en pruebas y en uso real.

## 6. Documentación

- Cada cambio de comportamiento actualiza README, ARCHITECTURE o ROADMAP en el mismo PR.
- El vault del taller (fuente de verdad operativa) y este repo no pueden divergir: se sincroniza en la misma tarea.
