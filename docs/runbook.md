# Runbook (operación)

Qué hacer cuando algo del Centro de Control (OAW) no responde como debería.
Todo lo que escribe el servidor va a la salida estándar con `slog`.

## Arranque y parada

- Arrancar: `./bin/oawd` (o `make dev`).
- Parar: Ctrl-C o `SIGTERM`. Cierra ordenado (hasta 10 s para lo que esté en curso).
- Comprobar que vive: `curl -s localhost:8095/salud` → `ok`.

## Problemas comunes

### El tablero dice «Falta la base de datos»

- Causa: `OAW_DATABASE_URL` sin definir, base caída o usuario sin permiso.
- Comprobar: `echo "$OAW_DATABASE_URL"` (sin imprimir la clave), y conectar con
  `psql "<url>" -c 'select 1'`.
- Arreglar: definir la URL correcta y reiniciar. El resto del panel sigue
  funcionando sin base.

### El arranque falla al migrar

- El log dice qué archivo de `migrations/` falló. Cada migración corre en una
  transacción: si falla, no queda a medias ni se registra en `migraciones_aplicadas`.
- Revisar permisos del usuario y volver a arrancar: reintenta la misma.

### `/agentes` responde 502 o la lista sale vacía

- Causa: `orq` no está en el PATH o `OAW_ORQ_BIN` apunta mal.
- Comprobar: `orq agents --format json` a mano debe devolver JSON.
- Arreglar: instalar `orq` o corregir `OAW_ORQ_BIN` y reiniciar.

### `/capacidad` avisa de que no puede leer Observer

- Causa: `OAW_OBSERVER_URL`, usuario o clave mal; o la sesión caducó y el
  inicio de sesión falla.
- Comprobar el login a mano:
  `curl -s -X POST "$OAW_OBSERVER_URL/api/auth/login" -H 'Content-Type: application/json' -d '{"email":"...","password":"..."}'`
  debe devolver 200 y la cookie `session_email`.
- El cliente de OAW pide sesión nueva una vez si la guardada caduca; si sigue
  fallando, es usuario/clave o URL.

### Una tarea no aparece en el tablero

- El tablero reparte por estado válido: `pendiente`, `en curso`, `en revision`,
  `aprobada`, `rechazada` (la única fuente es `internal/model/tarea.go`).
- Comprobar: `psql "<url>" -c 'select id, titulo, estado from tareas'`. Un estado
  escrito a mano fuera de esa lista no se pinta.

### El hilo de una tarea sale vacío

- Cada alta y cada cambio de estado anota un evento. Si el hilo está vacío, la
  tarea se creó fuera de la aplicación: `select * from eventos where tarea_id = '<id>'`.

## Respaldos

La base guarda el estado del panel (tareas y eventos):

```bash
pg_dump "<url>" -Fc -f respaldo-centro-control.dump
# restaurar
pg_restore -d "<url>" respaldo-centro-control.dump
```

## Rotar claves

- Clave de Observer: cambiar `OAW_OBSERVER_CLAVE` (o usuario) y reiniciar.
- Clave de la base: cambiarla en PostgreSQL y en `OAW_DATABASE_URL`, y reiniciar.

## Actualizar

```bash
rtk git pull             # en la copia del repo
make test && make build
# reiniciar el servicio: las migraciones nuevas se aplican solas al arrancar
```

## Qué mirar primero

1. `/salud` responde `ok` → el servidor vive.
2. El log de la salida estándar: ahí quedan los errores de `orq`, base y Observer.
3. Cada pantalla avisa ella misma lo que le falta (base, Observer, datos vacíos).
