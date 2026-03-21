# AGENTS Guide

## Alcance del repositorio
- Proyecto Go mínimo con módulo en `src/` (`src/go.mod`) y ejecutable en `src/cmd/go-prototype.go`.
- `README.md` resume la estructura principal, comandos de arranque y endpoints de ejemplo.
- `src/pkg/` concentra utilidades de configuración y logging (`config` package).
- La lógica de negocio nueva vive en `src/internal/core/` y el adaptador HTTP en `src/internal/adapters/inbound/httpapi/`.

## Arquitectura y flujo actual
- Flujo de arranque: `main()` -> `config.GetConfig()` -> `config.GetLogging(viperCfg)` -> `config.GetInboundConfig()` -> construcción de servicios -> selección de adaptadores (`httpapi`/`grpcapi`) -> `inbound.Server.Run(ctx)`.
- `src/cmd/go-prototype.go` es el composition root: cablea config, logger, casos de uso y selecciona adaptadores de entrada por `inbound.adapters` (o `inbound.adapter` legacy).
- `src/internal/core/domain/` define payloads de negocio (`Greeting`, `Health`); `src/internal/core/ports/inbound/` define casos de uso.
- `src/internal/core/service/` implementa esos casos de uso sin depender de `viper` ni de `net/http`.
- `src/internal/adapters/inbound/httpapi/` expone `GET /health` y `GET /hello` con `net/http`.
- `src/internal/adapters/inbound/grpcapi/` provee un adaptador gRPC de ejemplo (health + reflection).
- `src/internal/adapters/outbound/mockrepo/` implementa un repositorio mock consumido por `RepositoryService`.
- `src/internal/adapters/outbound/postgresrepo/` implementa el repositorio contra PostgreSQL (`repository_items`).
- `src/internal/adapters/outbound/mongodbrepo/` implementa el repositorio contra MongoDB (`repository_items`).

## Convenciones observables
- Import del paquete con alias explícito: `import config "go-prototype/pkg"`.
- Naming en `pkg`: archivos por tema con sufijo `_config.go`.
- Mantén `viper` encapsulado en `src/pkg/`; fuera de `pkg` usa structs tipadas (`HTTPConfig`, `GreetingConfig`) o valores primitivos.
- Los adaptadores dependen de puertos (`internal/core/ports/...`), no al revés.
- Si cambias firmas públicas en `src/pkg/*.go`, sincroniza `src/cmd/go-prototype.go` en el mismo cambio.

## Workflows de desarrollo (verificados)
- Compilar/testear módulo desde `src/`:
```bash
cd /Users/oscar/projects/poc/go-prototype/src
go test ./...
```
- Ejecutar binario local y validar log JSON:
```bash
cd /Users/oscar/projects/poc/go-prototype/src
go run ./cmd
```
- Probar endpoints una vez levantado el servidor:
```bash
curl --silent http://127.0.0.1:8081/health
curl --silent 'http://127.0.0.1:8081/hello?name=Oscar'
curl --silent http://127.0.0.1:8081/repository-data
```
- Levantar adaptador gRPC por configuración:
```bash
APP_INBOUND_ADAPTER=grpc go run ./cmd
```
- Levantar HTTP y gRPC simultáneamente:
```bash
APP_INBOUND_ADAPTERS=http,grpc go run ./cmd
```
- Estado actual verificado: `go test ./...` pasa y `go run ./cmd` expone la API en el puerto configurado.

## Contenedor e integración
- `build/Dockerfile` compila con `golang:1.25` y empaqueta en `scratch` con usuario no root (`appuser`).
- El Dockerfile está preparado para construir desde la raíz del repo usando `docker build -f build/Dockerfile .` y `COPY src/...`.
- También copia `src/conf` a `/conf`, por lo que claves/archivos de config deberían vivir en `src/conf/`.
- Para pruebas locales de `postgresrepo`, usa `docker-compose.yml` + `build/postgres/init/001_repository_items.sql`.
- Para pruebas locales de `mongodbrepo`, usa `docker-compose.yml` + `build/mongodb/init/001_repository_items.js`.

## Reglas prácticas para agentes
- Si introduces carga real de configuración, impleméntala en `GetConfig()` y conserva `viper.Viper` como contrato.
- Mantén logging estructurado con `slog` JSON salvo requerimiento explícito contrario.
- Usa `net/http` y `ServeMux` como adaptador de entrada por defecto; evita frameworks HTTP nuevos para ejemplos básicos.
- Si añades endpoints, primero crea/ajusta el puerto de entrada y el caso de uso en `internal/core/`, luego cablea el handler.
- Evita añadir frameworks nuevos: con el estado actual, stdlib + `viper` cubre el alcance del prototipo.

