**Español** · [English](README.en.md)

# OAW — Orquestador de Agentes Web

> [!IMPORTANT]
> Estado actual: proyecto conceptual y roadmap vivo. No es todavía una plataforma funcional.

OAW será una interfaz web AGPLv3 para orquestar, supervisar y auditar agentes, tareas, herramientas y workflows.

## Arquitectura inicial

| Capa | Tecnología | Responsabilidad |
|---|---|---|
| Control plane | Go | API web, auth, sesiones, Observer y cuotas |
| Ejecución | Rust | políticas, sandbox, delegación, failover y receipts |
| UI | Go templates + HTMX + Alpine.js + Tailwind CSS | navegador, móvil y futura PWA |
| Datos | PostgreSQL 17 (con pgvector) + Engram/Kuzu | estado operativo, memoria y relaciones |

## Configuración

Todo se lee del entorno (los nombres y sus valores por defecto viven en `internal/config`):

| Variable | Para qué |
|---|---|
| `OAW_DIRECCION` | dirección del servidor (por defecto `:8095`) |
| `OAW_DATABASE_URL` | PostgreSQL; sin ella el panel funciona solo leyendo el motor |
| `OAW_ORQ_BIN` | binario de `orq` (por defecto `orq`) |
| `OAW_PLANTILLAS` | carpeta de las plantillas HTML (por defecto `web/templates`) |
| `OAW_ESTATICOS` | carpeta de los archivos estáticos (por defecto `web/static`) |
| `OAW_MIGRACIONES` | carpeta de las migraciones SQL (por defecto `migrations`) |
| `OAW_OBSERVER_URL` | API de Observer-LLM; sin ella la pantalla de capacidad avisa de que falta |
| `OAW_OBSERVER_USUARIO` / `OAW_OBSERVER_CLAVE` | sesión con la que se consulta Observer |

## Pantallas

| Ruta | Qué muestra |
|---|---|
| `/agentes` | el catálogo de agentes del motor `orq` |
| `/capacidad` | consumo y cupo que quedan, según Observer-LLM |
| `/tablero` | las tareas en columnas por estado, con alta y movimiento |
| `/hilos/<id>` | el hilo de una tarea: su estado y todos sus eventos |
| `/aprobaciones` | las tareas en revisión, con botones para aprobar o rechazar |

## Seguridad

- El navegador nunca ejecutará agentes directamente.
- Cada tarea tendrá `task_id`, eventos y receipt.
- No se commitean secretos, tokens ni `.env` reales.
- Las aprobaciones y políticas serán fail-closed.

## Inspiraciones y créditos

OAW toma ideas de `agent-orchestrator`, Orque y [`hermes-webui`](https://github.com/nesquena/hermes-webui). Hermes WebUI se distribuye bajo MIT. Las atribuciones completas están en [CREDITS.md](CREDITS.md).

## Uso

- [Instalación y uso](docs/instalacion.md): de cero a la pantalla funcionando (requisitos, configuración, base de datos, pruebas en Docker).
- [Runbook](docs/runbook.md): qué hacer cuando algo no responde (base, `orq`, Observer), respaldos, rotar claves y actualizar.

## Documentación

- [Visión](PRODUCT-VISION.md)
- [Roadmap](ROADMAP.md)
- [Arquitectura](ARCHITECTURE.md)
- [Seguridad](SECURITY.md)
- [Releases](RELEASES.md)
- [Contribución](CONTRIBUTING.md)
- [Estándar de desarrollo](docs/estandar-desarrollo.md)
- [Créditos](CREDITS.md)

## Licencia

El código original de OAW se publica bajo AGPLv3. Ver [LICENSE](LICENSE) y [NOTICE](NOTICE).
