import { HttpHandlerFn, HttpRequest, HttpResponse } from '@angular/common/http';
import { of } from 'rxjs';
import { describe, expect, it, vi } from 'vitest';
import { contextInterceptor } from './context.interceptor';

describe('contextInterceptor', () => {
  it('adjunta X-Negocio-ID y X-Usuario-ID a toda petición saliente', () => {
    const req = new HttpRequest('GET', '/api/v1/productos');
    const next: HttpHandlerFn = vi.fn(() => of(new HttpResponse()));

    contextInterceptor(req, next);

    expect(next).toHaveBeenCalledTimes(1);
    const cloned = vi.mocked(next).mock.calls[0][0];
    expect(cloned.headers.get('X-Negocio-ID')).toBe('00000000-0000-0000-0000-000000000001');
    expect(cloned.headers.get('X-Usuario-ID')).toBe('00000000-0000-0000-0000-000000000002');
  });
});
