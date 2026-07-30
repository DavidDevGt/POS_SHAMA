package httpapi

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	ctxNegocioID = "negocioID"
	ctxUsuarioID = "usuarioID"
)

// authStub — TODO(auth): reemplazar por autenticación real (JWT emitido por
// el backend, un usuario = una persona según security.md). Por ahora el
// usuario se identifica con el header X-Usuario-ID para poder ejercitar los
// flujos de punta a punta en desarrollo.
func authStub() gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := uuid.Parse(c.GetHeader("X-Usuario-ID"))
		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{"error": "X-Usuario-ID requerido (auth real pendiente)"})
			return
		}
		c.Set(ctxUsuarioID, id)
		c.Next()
	}
}

// tenant resuelve el negocio (tenant) de la petición. TODO(auth): derivarlo
// del token, no de un header — un usuario autenticado pertenece a un negocio.
func tenant() gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := uuid.Parse(c.GetHeader("X-Negocio-ID"))
		if err != nil {
			c.AbortWithStatusJSON(400, gin.H{"error": "X-Negocio-ID requerido"})
			return
		}
		c.Set(ctxNegocioID, id)
		c.Next()
	}
}

func negocioID(c *gin.Context) uuid.UUID { return c.MustGet(ctxNegocioID).(uuid.UUID) }
func usuarioID(c *gin.Context) uuid.UUID { return c.MustGet(ctxUsuarioID).(uuid.UUID) }

func requestLogger(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		inicio := time.Now()
		c.Next()
		log.Info("http",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"ms", time.Since(inicio).Milliseconds(),
		)
	}
}
