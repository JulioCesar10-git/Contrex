package ticket

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func venta() Venta {
	return Venta{
		Folio: 42, Fecha: "17/12/2026 23:15", Cajero: "Ana López", Metodo: "efectivo",
		Total: 9400, Pagado: 10000, Cambio: 600,
		Lineas: []Linea{
			{Nombre: "Coca-Cola 600ml", Cant: 2, Precio: 2200, Subtotal: 4400},
			{Nombre: "Pan blanco grande Bimbo integral con ajonjolí", Cant: 1, Precio: 5000, Subtotal: 5000},
		},
	}
}

func TestTextoNoSeSaleDelPapel(t *testing.T) {
	n := Negocio{Nombre: "Abarrotes Contreras", Direccion: "Av. Juárez 123, Col. Centro, Toluca", RFC: "coja900101abc", Mensaje: "¡Gracias por su compra!"}
	for _, ancho := range []int{Ancho58, Ancho80} {
		txt := Texto(n, venta(), ancho)
		for _, r := range strings.Split(txt, "\n") {
			if utf8.RuneCountInString(r) > ancho {
				t.Errorf("ancho %d: renglón de %d letras: %q", ancho, utf8.RuneCountInString(r), r)
			}
		}
		for _, debe := range []string{"ABARROTES CONTRERAS", "RFC: COJA900101ABC", "Folio: 000042", "$94.00", "Cambio", "$6.00", "Gracias"} {
			if !strings.Contains(txt, debe) {
				t.Errorf("ancho %d: falta %q en\n%s", ancho, debe, txt)
			}
		}
	}
}

func TestTarjetaSinCambio(t *testing.T) {
	v := venta()
	v.Metodo, v.Pagado, v.Cambio = "tarjeta", 9400, 0
	txt := Texto(Negocio{Nombre: "X"}, v, Ancho58)
	if strings.Contains(txt, "Cambio") || !strings.Contains(txt, "Pago con tarjeta") {
		t.Errorf("ticket con tarjeta:\n%s", txt)
	}
}

func TestPesos(t *testing.T) {
	casos := map[int64]string{0: "$0.00", 5: "$0.05", 123450: "$1,234.50", 100000000: "$1,000,000.00", -600: "-$6.00"}
	for c, want := range casos {
		if got := Pesos(c); got != want {
			t.Errorf("Pesos(%d) = %s, quería %s", c, got, want)
		}
	}
}
