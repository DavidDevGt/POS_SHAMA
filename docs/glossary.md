# Glosario de dominio

| Término | Significado |
|---|---|
| **FEL** | Factura Electrónica en Línea — régimen obligatorio de la SAT (Guatemala) para emitir documentos tributarios electrónicos. |
| **SAT** | Superintendencia de Administración Tributaria — autoridad fiscal de Guatemala. |
| **DTE** | Documento Tributario Electrónico — término genérico para cualquier documento fiscal emitido bajo FEL (factura, nota de crédito, etc.). |
| **Certificador** | Entidad autorizada por la SAT que firma y valida un DTE antes de que sea válido legalmente (ej. INFILE, DIGIFACT). El sistema nunca certifica directamente — siempre delega a un certificador. |
| **FACT** | Tipo de DTE: factura estándar, régimen general. |
| **FCAM** | Tipo de DTE: factura cambiaria — se usa para ventas a crédito (fiado). |
| **FPEQ** | Tipo de DTE: factura de Pequeño Contribuyente. |
| **Pequeño Contribuyente** | Régimen fiscal simplificado (5% sobre ingresos brutos, tope ~Q465,381/año). Sus facturas (FPEQ) no generan crédito fiscal de IVA para quien las recibe. |
| **Régimen General** | Régimen fiscal estándar con IVA acreditable; emite FACT/FCAM. |
| **PAN** | Primary Account Number — el número de tarjeta de pago. El sistema nunca lo almacena ni lo procesa directamente (ver [ADR-0006](adr/0006-payment-tokenization-pci-scope.md)). |
| **PCI DSS** | Payment Card Industry Data Security Standard — estándar de seguridad obligatorio para cualquier sistema que maneje datos de tarjetas. Este proyecto busca quedar fuera de su alcance mediante tokenización. |
| **Cotización** | Documento borrador (`draft`) con ítems y precios propuestos a un cliente. No afecta inventario ni caja hasta que se convierte en Venta. |
| **Venta** | Transacción confirmada. Descuenta inventario y entra a los reportes de ingresos. |
| **Fiado** | Venta a crédito informal, común en el comercio minorista LATAM — el cliente se lleva el producto y paga después. Se modela como Venta con saldo pendiente, no como Cotización. |
| **Offline-first** | Patrón de arquitectura donde el cliente (POS) opera contra una base de datos local y sincroniza con el servidor cuando hay conexión, en vez de depender de una conexión activa para funcionar. |
