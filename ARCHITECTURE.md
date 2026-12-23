# Arquitectura inicial

```text
Browser / PWA
     |
     | HTTPS + SSE/WebSocket
     v
Control Plane Go
     |
     +-- sesiones, auth, API, Observer, cuotas
     |
     +-- Orquestador Rust
             |
             +-- políticas, sandbox, delegación, receipts
             +-- agentes y procesos delegados

PostgreSQL  <── estado operativo
Engram/Kuzu <── memoria y relaciones
```

## Límites iniciales

- **Go:** API web, autenticación, sesiones, Observer, persistencia y gateway de eventos.
- **Rust:** ejecución segura, políticas, sandbox, delegación, identidad de tarea, failover y receipts.
- **Frontend:** interfaz web desacoplada de procesos y filesystem, hecha con plantillas de Go + HTMX + Alpine.js + Tailwind CSS (diseño atómico), sin framework de JavaScript.

La primera versión debe usar SSE para streaming. WebSocket queda como evolución para control bidireccional cuando el contrato de eventos esté estable.

## Entorno de pruebas

Las pruebas se corren con Docker en la miniPc del taller. Si ya hay un contenedor de base de datos encendido se **reusa** (se crea dentro una base propia por corrida), nunca se levanta otro. El contenedor de pruebas entra a la misma red de Docker que la base y se conecta por nombre y puerto interno.

## Puerta de calidad

Nada se une a `main` sin revisión de QA: QA escribe sus propias pruebas, siembra un defecto en una copia y deja recibo `VERDE` o `ROJO` con la causa. `VERDE` publica; `ROJO` vuelve al autor. Detalle en [Estándar de desarrollo](docs/estandar-desarrollo.md).
