package domain

import (
	"time"

	"github.com/google/uuid"
)

// Rol define el nivel de acceso de un usuario. Un usuario = una persona
// (requisito de trazabilidad, ver architecture/security.md).
type Rol string

const (
	RolAdmin      Rol = "admin"      // configuración fiscal, usuarios
	RolVendedor   Rol = "vendedor"   // ventas, cotizaciones
	RolInventario Rol = "inventario" // solo catálogo/stock
)

type Usuario struct {
	ID        uuid.UUID
	NegocioID uuid.UUID
	Nombre    string
	Email     string
	Rol       Rol
	HashClave string // hash de contraseña (bcrypt/argon2) — nunca la clave en claro
	Activo    bool
	CreadoEn  time.Time
}
