import { HttpInterceptorFn } from '@angular/common/http';

// TODO(auth): estos headers son el stub de desarrollo del backend
// (httpapi/middleware.go). Cuando exista autenticación real, este
// interceptor adjuntará el JWT y desaparecerán los IDs manuales.
const NEGOCIO_DEV = '00000000-0000-0000-0000-000000000001';
const USUARIO_DEV = '00000000-0000-0000-0000-000000000002';

export const contextInterceptor: HttpInterceptorFn = (req, next) => {
  return next(
    req.clone({
      setHeaders: {
        'X-Negocio-ID': NEGOCIO_DEV,
        'X-Usuario-ID': USUARIO_DEV,
      },
    }),
  );
};
