package domain

import "fmt"

// Centavos representa un monto en centavos de quetzal (GTQ).
// Todo el dinero del sistema se maneja como enteros: los floats
// introducen errores de redondeo inaceptables en cálculo fiscal.
type Centavos int64

func (c Centavos) String() string {
	neg := ""
	v := c
	if v < 0 {
		neg = "-"
		v = -v
	}
	return fmt.Sprintf("%sQ%d.%02d", neg, v/100, v%100)
}
