# Estrategia de testing

## Problema

Este sistema maneja dinero, inventario e impuestos — los tres dominios donde un bug silencioso cuesta más que en un CRUD cualquiera (una factura mal derivada, un stock que miente, un saldo que no cuadra). Al mismo tiempo, buena parte de la lógica que más importa proteger (la máquina de estados Cotización→Venta, la derivación de FACT/FCAM/FPEQ, el saldo de fiado, la venta bajo pedido) vive en código que cambia mientras el producto todavía se está descubriendo. La pregunta de diseño no es "¿probamos o no?" sino **qué nivel de test corresponde a qué tipo de garantía**, para no pagar el costo de una suite lenta por una garantía que un test más barato ya te da.

## Restricciones

- El entorno de desarrollo (y de CI) no tiene garantizado un navegador real disponible — no se puede asumir Chrome para tests de frontend.
- Postgres real es necesario para validar invariantes que solo la base de datos garantiza (`CHECK (stock >= 0)`, atomicidad transaccional) — pero levantar Postgres en cada test individual sería lento y frágil si cada test tuviera que orquestar su propio contenedor.
- El equipo es chico: una suite que requiere pasos manuales para correr no se corre.

## Principios

1. **Cada nivel de test prueba lo que solo él puede probar.** Un test unitario no debe fingir que valida una garantía de base de datos; un test de integración no debe repetir lo que un test de dominio ya cubre gratis y rápido.
2. **Los dobles de prueba (fakes) son compartidos, no duplicados.** Un solo conjunto de fakes (`internal/storage/storagetest`) sirve a los tests de `app`, `httpapi` y `worker` — si cada capa inventara su propio mock, un cambio de contrato exigiría tocar N lugares.
3. **Los tests de integración son opt-in, no accidentales.** Deben poder excluirse de un `go test ./...` normal sin gestos especiales, para que la suite rápida siga siendo la que corre por defecto.
4. **Un bug encontrado en producción (o en una verificación manual) se convierte en test antes de cerrarse.** Ver el ejemplo real más abajo.

## Los tres niveles

### 1. Dominio (`internal/domain/*_test.go`)

Prueba las reglas de negocio en su forma más pura: la máquina de estados de `Cotización` (ADR-0004), la derivación de tipo de DTE (ADR-0009), el saldo derivado del fiado (ADR-0010), el estado de entrega por ítem de la venta bajo pedido (ADR-0012). Sin HTTP, sin base de datos, sin mocks — son funciones puras sobre structs de Go. Es el nivel más barato y el que más rápido detecta una regresión conceptual.

### 2. Unitarios de orquestación (`internal/app`, `internal/httpapi`, `internal/worker`)

Prueban que los casos de uso coordinan bien el dominio y el storage — por ejemplo, que `ConvertirCotizacion` congela el régimen fiscal vigente al vender y no el actual (ADR-0009/0011), o que el worker de certificación certifica una venta aunque tenga ítems bajo pedido sin entregar (ADR-0012). Corren contra `internal/storage/storagetest`: dobles de prueba en memoria que satisfacen los mismos contratos (`storage.ProductoRepo`, `storage.VentaRepo`, etc.) que usa la implementación real de Postgres, pero sin tocar una base de datos. `internal/httpapi` además prueba el mapeo de errores de dominio a códigos HTTP — la traducción de `ErrStockInsuficiente` a `409`, de `ErrNoEncontrado` a `404`, etc.

Se corren con `make test` — sin Docker, sin red, en milisegundos.

### 3. Integración de storage (`internal/storage/postgres/*_integration_test.go`)

Prueban lo que un fake no puede: las garantías que solo Postgres impone de verdad — el `CHECK (stock >= 0)`, la atomicidad de `VentaRepo.Crear` (si un ítem falla, ningún stock se descuenta), el comportamiento real de `EntregarItem`. Corren con el build tag `integration` (excluidas de `go test ./...` por defecto) contra una base de datos desechable (`pos_shama_test`, separada de la de desarrollo). `make test-integration` la crea, aplica migraciones y corre estos tests.

**Ejemplo real de por qué este nivel existe:** al implementar la venta bajo pedido (ADR-0012), un test unitario con fakes no hubiera detectado que `EntregarItem` dejaba fallar la violación del `CHECK` de Postgres como un error 500 genérico en vez de `ErrStockInsuficiente` — porque el fake no reproduce ese constraint salvo que se le pida explícitamente. El bug se encontró verificando manualmente contra Postgres real, se corrigió, y quedó fijado como test de integración (`TestIntegration_VentaRepo_EntregarItem_StockInsuficiente`) para que no regrese en silencio.

### Frontend (`frontend/src/**/*.spec.ts`)

Angular 20 incluye un builder experimental (`@angular/build:unit-test`) que corre Vitest sobre **jsdom** en vez de un navegador real — se eligió sobre Karma+Chrome precisamente porque no hay que garantizar que el entorno (local o CI) tenga un navegador instalado. Cubre modelos puros (`domain.models.ts`), el interceptor de contexto, el cliente HTTP (contra `HttpTestingController`, sin red real) y componentes (`TestBed` + `HttpTestingController`, verificando DOM renderizado y conversión quetzales↔centavos).

## Consecuencias

**Positivas**
- `make test` (unitarios) corre en milisegundos y no requiere Docker — se puede correr en cada guardado.
- Los fakes compartidos en `storagetest` documentan el contrato de las interfaces de storage tanto como cualquier comentario.
- Un bug de integración real (el de `EntregarItem`) ya tiene una regresión automatizada, no solo la corrección puntual.

**Negativas / trade-offs aceptados**
- Los fakes de `storagetest` replican una porción de la lógica de Postgres (el descuento de stock por ítem) para que las pruebas de orquestación sean significativas — hay que mantener esa réplica alineada con el comportamiento real; si diverge, los tests de integración son el respaldo que lo detecta.
- El builder `@angular/build:unit-test` es experimental (advertencia de Angular en cada corrida) — aceptado porque la alternativa (Karma+Chrome real) es más frágil en un entorno sin navegador garantizado, y el builder puede reemplazarse sin reescribir los specs si cambia de motor.
- Los tests de integración no corren automáticamente en `go test ./...` — quien solo corre eso puede tener una falsa sensación de cobertura completa si olvida que existen; mitigado documentándolo aquí y en el README.

## Referencias

- `backend/internal/storage/storagetest/fakes.go` — dobles de prueba compartidos.
- `backend/internal/storage/postgres/postgres_integration_test.go` — tests de integración, incluida la regresión del bug de `EntregarItem`.
- `frontend/angular.json` (target `test`) — configuración del builder de Vitest.
- [ADR-0012](adr/0012-venta-bajo-pedido-estado-entrega-item.md) — el caso real que motivó el nivel de integración.
