# Roadmap vivo

> Este roadmap es exploratorio y cambiará hasta fijar el norte definitivo.

## Fase 0 — Definición

- [x] Elegir nombre: OAW — Orquestador de Agentes Web.
- [x] Definir licencia objetivo: AGPLv3.
- [x] Registrar inspiraciones y atribuciones.
- [ ] Definir API de tareas.
- [ ] Definir contrato de eventos.
- [ ] Definir modelo de sesiones y proyectos.
- [x] Decidir límites Go/Rust/frontend: Go para web, API, sesiones y observabilidad; Rust para la ejecución; HTMX para la interfaz (2026-12-23).
- [ ] Prototipar flujos principales.

## Fase 1 — Consola mínima

- [ ] Autenticación local.
- [ ] Entorno de pruebas con Docker en la miniPc, reusando el PostgreSQL encendido (no levantar otro).
- [ ] Prueba de ausencia de hardcode.
- [ ] Puerta de calidad: QA escribe las pruebas y deja recibo VERDE antes de unir.
- [ ] Cadena de compilación de Tailwind sobre las plantillas (hoy hay CSS propio con las mismas variables).
- [ ] Lista y creación de sesiones.
- [ ] Crear tarea y asignar `task_id`.
- [ ] Streaming SSE.
- [ ] Cancelación.
- [ ] Receipt visible.
- [ ] Estados de éxito y error.

## Fase 2 — Operación segura

- [ ] Aprobaciones.
- [ ] Políticas y permisos.
- [ ] Workspace confinado.
- [ ] Estado Git.
- [ ] Auditoría de eventos.
- [ ] Rate limiting y seguridad de despliegue.

## Fase 3 — Control del Orquestador

- [ ] Routing de agentes/modelos.
- [ ] Capacidades y cuotas.
- [ ] Confiabilidad observada.
- [ ] Fallback y explicación de decisiones.
- [ ] Integración completa con Observer.
- [ ] Memoria Engram/Kuzu.

## Fase 4 — Plataforma

- [ ] Usuarios, equipos y roles.
- [ ] OIDC.
- [ ] PWA/móvil.
- [ ] Workflows.
- [ ] Tareas programadas.
- [ ] Agentes persistentes.
