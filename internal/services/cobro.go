package services

import (
	"errors"

	"contrex/internal/models"
)

var (
	ErrVacio  = errors.New("El carrito esta vacio")
	ErrMetodo = errors.New("Metodo de pago no valido")
)

type Guardador interface {
	GuardarVenta(v *models.Venta) error
}

func Cobrar(g Guardador, c *Carrito, uid int64, metodo models.MetodoPago, pagado int64) (models.Venta, error) {
	if c.Vacio() {
		return models.Venta{}, ErrVacio
	}

	total := c.Total()
	var cambio int64

	switch metodo {
	case models.PagoEfectivo:
		var err error
		if cambio, err = Cambio(total, pagado); err != nil {
			return models.Venta{}, err
		}
	case models.PagoTarjeta:
		pagado = total
	default:
		return models.Venta{}, ErrMetodo
	}

	v := models.Venta{
		UsuarioID:      uid,
		TotalCentavos:  total,
		PagadoCentavos: pagado,
		CambioCentavos: cambio,
		MetodoPago:     metodo,
	}
	for _, it := range c.Items() {
		v.Detalles = append(v.Detalles, models.DetalleVenta{
			ProductoID:             it.Prod.ID,
			Cantidad:               it.Cant,
			PrecioUnitarioCentavos: it.Prod.PrecioCentavos,
			SubtotalCentavos:       it.Subtotal(),
		})
	}

	if err := g.GuardarVenta(&v); err != nil {
		return models.Venta{}, err
	}
	c.Vaciar()
	return v, nil
}
