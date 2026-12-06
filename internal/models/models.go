package models

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type Producto struct {
	ID             int64
	CodigoBarras   string
	Nombre         string
	PrecioCentavos int64
	CostoCentavos  int64
	Stock          int64
	StockMinimo    int64
	Activo         bool
}

// Validar revisa que el producto tenga datos correcto antes de guardarlo
func (p Producto) Validar() error {
	if strings.TrimSpace(p.CodigoBarras) == "" {
		return errors.New("El codigo de barras es obligatorio")
	}
	if strings.TrimSpace(p.Nombre) == "" {
		return errors.New("El nombre es obligatorio")
	}
	if p.PrecioCentavos < 0 || p.CostoCentavos < 0 {
		return errors.New("El stock no puede ser negativo")
	}
	return nil
}

// Marca Stockbajo si hay que resurtir este producto
func (p Producto) StockBajo() bool {
	return p.Stock <= p.StockMinimo
}

// Rol del usuario dentro del sistema
type Rol string

const (
	RolAdmin  Rol = "admin"
	RolCajero Rol = "cajero"
)

// Si el usuario es una persona que usa el POS "Cajero o administrador"
type Usuario struct {
	ID           int64
	Nombre       string
	Usuario      string // Nombre para iniciar sesion
	PasswordHash string // No se guarda la contraseña en texto plano
	Rol          Rol
	Activo       bool
}

// Metodo de pago
type MetodoPago string

const (
	PagoEfectivo MetodoPago = "efectivo"
	PagoTargeta  MetodoPago = "targeta"
)

// Venta para el ticket completp
type Venta struct {
	ID             int64
	UsuarioID      int64 // Informacion del usuario que cobro
	TotalCentavos  int64
	PagadoCentavos int64
	CambioCentavos int64
	MetodoPago     MetodoPago
	Fecha          time.Time
	Detalles       []DetalleVenta // Detalles del ticket
}

// Detelle de venta del ticket
type DetalleVenta struct {
	ID                     int64
	VentaID                int64
	ProductoID             int64
	Cantidad               int64
	PrecioUnitarioCentavos int64
	SubtotalCentavos       int64
}

// C0onvierte centavos a texto para mostrarlo
func FormatoPesos(centavos int64) string {
	signo := ""
	if centavos < 0 {
		signo = "-"
		centavos = -centavos
	}
	pesos := centavos / 100
	resto := centavos % 100

	// Comas cada tres digitos
	texto := fmt.Sprintf("%d", pesos)
	var conComas strings.Builder
	for i, digito := range texto {
		if i > 0 && (len(texto)-i)%3 == 0 {
			conComas.WriteRune(',')
		}
		conComas.WriteRune(digito)
	}
	return fmt.Sprintf("%s$%s.%02d", signo, conComas.String(), resto)
}
