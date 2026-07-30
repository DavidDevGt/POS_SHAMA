# Seguridad — decisiones y modelo de amenazas

El sistema custodia tres cosas que no le pertenecen: el dinero del negocio, la relación fiscal del negocio con la SAT, y los datos de sus clientes. Cada decisión de este documento parte de la misma pregunta: **¿qué es lo peor que puede pasar con este dato, y cómo hacemos que no pueda pasar?** De ahí sale el patrón que se repite abajo — la mejor defensa de un dato sensible es no tenerlo (tarjetas), y cuando hay que tenerlo, concentrarlo donde se puede proteger (credenciales FEL solo en backend) y nunca confiar en el eslabón que opera en la calle (el dispositivo POS).

## Alcance PCI DSS

Decisión de diseño ([ADR-0006](../adr/0006-payment-tokenization-pci-scope.md)): el sistema **nunca recibe, transmite ni almacena el PAN** (número de tarjeta). Todo cobro con tarjeta pasa directo del cliente a la pasarela tokenizada (Recurrente / NeoNet / BAC); el sistema solo guarda el token/referencia devuelto. Esto saca al proyecto del alcance pesado de PCI DSS (auditorías, cifrado de datos de tarjeta, segmentación de red) desde el diseño, no como parche posterior.

## Autenticación y control de acceso

- Un usuario = una persona. Sin cuentas compartidas de "cajero genérico" — es requisito tanto de trazabilidad (saber quién hizo qué venta/anulación) como de buena práctica de punto de venta.
- El dispositivo POS no debe usarse para navegación general — reduce superficie de ataque (phishing, malware) sobre el equipo que procesa ventas.
- Roles mínimos previstos: `admin` (configuración fiscal, usuarios), `vendedor` (ventas, cotizaciones), `inventario` (solo catálogo/stock). El detalle de permisos se define al implementar, no se sobre-diseña aquí.

## Datos en tránsito y en reposo

- Toda comunicación entre la app Angular, el backend Go, PowerSync y servicios externos (certificador FEL, pasarela, WhatsApp) va sobre HTTPS/TLS — sin excepciones, incluso en red local.
- SQLite local en el dispositivo contiene datos operativos (ventas, inventario, clientes) — no contiene credenciales de pago (no hay PAN que proteger) ni credenciales del certificador FEL (esas viven solo en el backend, nunca se replican al cliente).
- Si el dispositivo se pierde/roba, el riesgo es exposición de datos de clientes (nombre, teléfono) y catálogo — no de instrumentos de pago. Esto es una consecuencia directa, no accidental, de la decisión de tokenización.

## Facturación electrónica (FEL) como superficie de confianza

- Las credenciales del certificador (llave/token de API) son secretos de backend — nunca se exponen al cliente Angular ni se replican vía PowerSync.
- Todo DTE generado se valida contra la respuesta del certificador antes de marcarse como emitido; no se asume éxito solo por haber enviado la solicitud.

## Amenazas consideradas (resumen, no exhaustivo)

| Amenaza | Mitigación |
|---|---|
| Robo de datos de tarjeta desde el POS | No aplica — el sistema nunca los tiene (tokenización). |
| Empleado deshonesto anula ventas para ocultar robo de inventario | Trazabilidad por usuario individual + log de anulaciones (a definir en detalle en implementación). |
| Dispositivo offline comprometido inyecta ventas falsas al sincronizar | Validación de reglas de negocio en el backend al recibir el sync, no solo en el cliente — el cliente nunca es la autoridad final. |
| Suplantación del certificador FEL (MITM) | TLS + verificación de certificado; credenciales de API rotables. |
| Fuga de credenciales del certificador FEL | Secretos gestionados en backend (variables de entorno / secret manager), nunca en el bundle de la app Angular. |
