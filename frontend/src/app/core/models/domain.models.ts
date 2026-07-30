// Espejo TypeScript del modelo de dominio del backend
// (docs/architecture/data-model.md). Los montos son SIEMPRE centavos
// enteros — mismo principio que domain.Centavos en Go.

export type Centavos = number;

export type RegimenFiscal = 'general' | 'pequeno_contribuyente';
export type TipoDTE = 'FACT' | 'FCAM' | 'FPEQ';

export type EstadoCotizacion = 'draft' | 'sent' | 'accepted' | 'expired' | 'converted_to_sale';
export type EstadoCertificacion = 'pendiente_certificacion' | 'certificada' | 'error_certificacion';
export type MetodoPago = 'efectivo' | 'tarjeta' | 'abono_fiado';
export type EstadoEntregaItem = 'entregado' | 'pendiente_abastecimiento';

export interface Producto {
  ID: string;
  Nombre: string;
  Descripcion: string;
  Categoria: string;
  PrecioVenta: Centavos;
  Stock: number;
  Activo: boolean;
}

export interface Cliente {
  ID: string;
  Nombre: string;
  Telefono: string;
  NIT: string;
  CreadoEn?: string;
}

export interface CotizacionItem {
  ID: string;
  ProductoID: string;
  Descripcion: string;
  Cantidad: number;
  PrecioUnitario: Centavos;
}

export interface Cotizacion {
  ID: string;
  ClienteID: string;
  Estado: EstadoCotizacion;
  Items: CotizacionItem[];
  FechaExpiracion: string;
  VentaID: string | null;
}

export interface VentaItem {
  ID: string;
  ProductoID: string;
  Descripcion: string;
  Cantidad: number;
  PrecioUnitario: Centavos;
  EstadoEntrega: EstadoEntregaItem;
}

export interface Pago {
  ID: string;
  VentaID: string;
  Metodo: MetodoPago;
  Monto: Centavos;
  ReferenciaPasarela: string;
  RecibidoEn: string;
}

export interface Venta {
  ID: string;
  ClienteID: string | null;
  CotizacionOrigenID: string | null;
  Items: VentaItem[];
  Pagos: Pago[];
  EsCredito: boolean;
  EstadoCertificacion: EstadoCertificacion;
  RegimenAlVender: RegimenFiscal;
  CreadaEn: string;
}

/** Envoltura de venta con los derivados calculados por el dominio (nunca en el front). */
export interface VentaDetalle {
  venta: Venta;
  total_cent: Centavos;
  pagado_cent: Centavos;
  saldo_pendiente_cent: Centavos;
  saldada: boolean;
  tiene_pendientes: boolean;
}

/** Fila del listado de ventas (GET /ventas). */
export interface VentaResumen {
  ID: string;
  ClienteID: string | null;
  EsCredito: boolean;
  EstadoCertificacion: EstadoCertificacion;
  TotalCent: Centavos;
  SaldoPendienteCent: Centavos;
  TienePendientes: boolean;
  CreadaEn: string;
}

/** Ítem vendido bajo pedido aún sin abastecer (GET /entregas-pendientes). */
export interface ItemPendiente {
  VentaID: string;
  ItemID: string;
  ProductoID: string;
  ClienteID: string | null;
  Descripcion: string;
  Cantidad: number;
  CreadaEn: string;
}

export function formatearQuetzales(c: Centavos): string {
  const negativo = c < 0 ? '-' : '';
  const abs = Math.abs(c);
  return `${negativo}Q${Math.trunc(abs / 100)}.${String(abs % 100).padStart(2, '0')}`;
}

/**
 * Deep-link wa.me (ADR-0007): compartir por WhatsApp no requiere API ni
 * costo — se abre la conversación con el mensaje prellenado.
 */
export function enlaceWhatsApp(telefono: string, mensaje: string): string {
  const tel = telefono.replace(/\D/g, '');
  return `https://wa.me/${tel}?text=${encodeURIComponent(mensaje)}`;
}
