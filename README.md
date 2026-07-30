# POS SHAMA

Sistema de punto de venta para pymes (Guatemala primero), offline-first, con facturación electrónica FEL y comunicación por WhatsApp.

- **Por qué existe y por qué es así:** [docs/architecture/overview.md](docs/architecture/overview.md) (documento maestro).
- **Visión de producto:** [IDEA.md](IDEA.md).
- **Decisiones de arquitectura:** [docs/adr/](docs/adr/).

## Estructura del repositorio

```
backend/    API en Go (Gin) — reglas de negocio, autoridad de datos, orquestación FEL/pagos
frontend/   PWA Angular (standalone + Signals) — UI del punto de venta, offline-first
docs/       Arquitectura, ADRs, modelo de dominio, seguridad, glosario
```

## Requisitos

- Go ≥ 1.24
- Node.js ≥ 22 + npm
- Docker (para PostgreSQL local)

## Arranque rápido

```bash
cp .env.example .env          # revisa/ajusta valores
make db-up                    # PostgreSQL en Docker
make migrate-up               # aplica migraciones
make api                      # backend en :8080 (FEL en modo mock)
make web                      # frontend Angular en :4200
```

Verificación: `curl http://localhost:8080/healthz`

## Comandos

| Comando | Qué hace |
|---|---|
| `make db-up` / `make db-down` | Levanta / detiene PostgreSQL local |
| `make migrate-up` / `make migrate-down` | Aplica / revierte migraciones |
| `make api` | Corre el backend (`go run`) |
| `make test` | Tests unitarios del backend (fakes en memoria, sin Docker) |
| `make test-integration` | Tests de integración contra Postgres real (crea `pos_shama_test`, aplica migraciones) |
| `make test-all` | `test` + `test-integration` |
| `make lint` | `go vet` + `gofmt` check |
| `make web` | Dev server del frontend |
| `make web-test` | Tests del frontend (vitest + jsdom, sin navegador) |
| `make web-build` | Build de producción del frontend (PWA) |

## Testing

La suite tiene tres niveles, cada uno con un propósito distinto — ver [docs/testing.md](docs/testing.md) para el detalle de qué cubre cada uno y por qué:

1. **Unitarios de backend** (`make test`) — dominio, casos de uso (`internal/app`), HTTP (`internal/httpapi`) y el worker de certificación, todos contra dobles de prueba en memoria (`internal/storage/storagetest`). Rápidos y deterministas.
2. **Integración de backend** (`make test-integration`) — `internal/storage/postgres` contra un PostgreSQL real, para validar lo que un fake no puede: CHECKs, atomicidad de transacciones. Quedan fuera de `go test ./...` por el build tag `integration`.
3. **Frontend** (`make web-test`) — Vitest sobre jsdom (sin Chrome real) vía el builder experimental `@angular/build:unit-test`.

CI (`.github/workflows/ci.yml`) corre los tres en cada push/PR.

## Decisiones que este código asume (no las re-decidas sin leer el ADR)

- Cotización y Venta son entidades separadas; la conversión copia ítems ([ADR-0004](docs/adr/0004-quote-sale-state-pattern.md)).
- El tipo de DTE se deriva del régimen del negocio, nunca se pregunta en la venta ([ADR-0009](docs/adr/0009-fiscal-regime-as-business-config.md)).
- El fiado es una Venta con saldo derivado de los pagos ([ADR-0010](docs/adr/0010-fiado-as-sale-with-balance.md)).
- La certificación FEL es asíncrona: la venta nunca espera al certificador ([ADR-0011](docs/adr/0011-async-fel-certification.md)).
- La venta bajo pedido es un estado por ítem (`estado_entrega`), no una entidad aparte: la venta se factura igual, solo cambia cuándo sale ese ítem ([ADR-0012](docs/adr/0012-venta-bajo-pedido-estado-entrega-item.md)).
- El core nunca conoce a un proveedor concreto: FEL detrás de `fel.Certificador` ([ADR-0005](docs/adr/0005-fel-certifier-abstraction.md)); el PAN jamás entra al sistema ([ADR-0006](docs/adr/0006-payment-tokenization-pci-scope.md)).
- Todos los montos son **centavos en enteros** (`domain.Centavos`) — nunca floats para dinero.

## Estado

Boilerplate inicial. Pendientes marcados con `TODO(...)` en el código; los dos spikes que desbloquean lo demás están en el roadmap del documento maestro: API real de INFILE y prueba de conflictos PowerSync.
