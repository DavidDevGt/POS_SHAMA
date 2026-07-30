import { describe, expect, it } from 'vitest';
import { enlaceWhatsApp, formatearQuetzales } from './domain.models';

describe('formatearQuetzales', () => {
  it('formatea centavos enteros con dos decimales', () => {
    expect(formatearQuetzales(8500)).toBe('Q85.00');
    expect(formatearQuetzales(12345)).toBe('Q123.45');
    expect(formatearQuetzales(0)).toBe('Q0.00');
  });

  it('rellena centavos de un solo dígito con cero a la izquierda', () => {
    expect(formatearQuetzales(105)).toBe('Q1.05');
  });

  it('maneja montos negativos (ej. saldos a favor)', () => {
    expect(formatearQuetzales(-500)).toBe('-Q5.00');
  });
});

describe('enlaceWhatsApp', () => {
  it('construye un deep-link wa.me con el mensaje codificado (ADR-0007)', () => {
    const url = enlaceWhatsApp('5025 5551234', 'Hola, aquí tu cotización');
    expect(url).toBe('https://wa.me/50255551234?text=Hola%2C%20aqu%C3%AD%20tu%20cotizaci%C3%B3n');
  });

  it('limpia cualquier carácter no numérico del teléfono', () => {
    const url = enlaceWhatsApp('+502 (555) 1234', 'hola');
    expect(url).toContain('https://wa.me/5025551234?');
  });
});
