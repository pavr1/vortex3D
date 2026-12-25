package be

import (
	"fmt"
	"strings"
)

// LithoCode es el producto "Litofanía con tu foto" que se arma con el formulario (marco, caras, tamaño).
// Los precios son los de Finanzas (sources/propuesta-precios-vortex3d.md, 2026-12-25), pendientes de aprobación de Pablo.
const LithoCode = "vtx-02-001"

type LithoSize struct {
	Key   string `json:"key"`   // P, M, L
	Label string `json:"label"` // "10 x 15 cm"
}

type LithoShape struct {
	ID     string      `json:"id"`
	Name   string      `json:"name"`
	Orient bool        `json:"orient"` // admite horizontal/vertical (mismo precio)
	Sizes  []LithoSize `json:"sizes"`
	// Prices: por tamaño (P, M, L) -> {2 caras, 4 caras}
	Prices map[string][2]int `json:"prices"`
}

func ls(a, b, c string) []LithoSize {
	return []LithoSize{{"P", a}, {"M", b}, {"L", c}}
}

func pr(p2, p4, m2, m4, l2, l4 int) map[string][2]int {
	return map[string][2]int{"P": {p2, p4}, "M": {m2, m4}, "L": {l2, l4}}
}

var rectSizes = ls("10 x 15 cm", "13 x 18 cm", "15 x 20 cm")

// LithoShapes es el menú de marcos, en el orden en que se muestran.
var LithoShapes = []LithoShape{
	{"rect", "Rectángulo", true, rectSizes, pr(23500, 26000, 26500, 32000, 29500, 37000)},
	{"cuadrado", "Cuadrado", false, ls("10 x 10 cm", "13 x 13 cm", "15 x 15 cm"), pr(22000, 24000, 24500, 27500, 26000, 31500)},
	{"corazon", "Corazón", false, ls("10 cm", "13 cm", "16 cm"), pr(21000, 23000, 23000, 25000, 25000, 29000)},
	{"ovalo", "Óvalo", true, ls("10 x 13 cm", "13 x 18 cm", "15 x 20 cm"), pr(22000, 24000, 25000, 28500, 26500, 32500)},
	{"circulo", "Círculo", false, ls("10 cm", "13 cm", "16 cm"), pr(21500, 23000, 23000, 25500, 25500, 30000)},
	{"arco", "Arco", true, ls("10 x 13 cm", "13 x 18 cm", "15 x 20 cm"), pr(22500, 24500, 25500, 30500, 28000, 34500)},
	{"curva", "Placa curva", true, rectSizes, pr(25000, 27500, 27500, 34000, 31000, 39500)},
	{"hexagono", "Hexágono", false, ls("10 cm", "13 cm", "16 cm"), pr(21500, 23500, 23500, 26000, 26000, 31500)},
	{"tematico", "Marco temático", true, rectSizes, pr(25000, 27500, 27500, 34000, 31000, 39500)},
}

// LithoOption es una configuración ya validada.
type LithoOption struct {
	Shape  LithoShape
	Size   LithoSize
	Faces  int
	Orient string // "h", "v" o ""
	Price  int
}

// Key es la forma canónica "forma.tamaño.caras[.orientación]" (va en el carrito como talla).
func (o LithoOption) Key() string {
	k := fmt.Sprintf("%s.%s.%d", o.Shape.ID, o.Size.Key, o.Faces)
	if o.Orient != "" {
		k += "." + o.Orient
	}
	return k
}

func (o LithoOption) Name() string {
	n := fmt.Sprintf("Litofanía con tu foto: %s %s · %d caras", strings.ToLower(o.Shape.Name), o.Size.Label, o.Faces)
	switch o.Orient {
	case "h":
		n += " · horizontal"
	case "v":
		n += " · vertical"
	}
	return n
}

// ParseLitho valida "forma.tamaño.caras[.h|v]" y devuelve la configuración con su precio.
func ParseLitho(s string) (LithoOption, error) {
	parts := strings.Split(strings.ToLower(strings.TrimSpace(s)), ".")
	if len(parts) < 3 || len(parts) > 4 {
		return LithoOption{}, fmt.Errorf("litofanía: elegí marco, tamaño y caras")
	}
	var o LithoOption
	found := false
	for _, sh := range LithoShapes {
		if sh.ID == parts[0] {
			o.Shape, found = sh, true
		}
	}
	if !found {
		return LithoOption{}, fmt.Errorf("litofanía: marco inválido")
	}
	for _, z := range o.Shape.Sizes {
		if strings.EqualFold(z.Key, parts[1]) {
			o.Size = z
		}
	}
	if o.Size.Key == "" {
		return LithoOption{}, fmt.Errorf("litofanía: tamaño inválido")
	}
	switch parts[2] {
	case "2":
		o.Faces = 2
	case "4":
		o.Faces = 4
	default:
		return LithoOption{}, fmt.Errorf("litofanía: caras inválidas")
	}
	if len(parts) == 4 {
		if !o.Shape.Orient || (parts[3] != "h" && parts[3] != "v") {
			return LithoOption{}, fmt.Errorf("litofanía: orientación inválida")
		}
		o.Orient = parts[3]
	}
	o.Price = o.Shape.Prices[o.Size.Key][o.Faces/2-1]
	return o, nil
}

// LithoFrom es el precio más bajo del menú.
func LithoFrom() int {
	min := 0
	for _, sh := range LithoShapes {
		for _, p := range sh.Prices {
			for _, v := range p {
				if min == 0 || v < min {
					min = v
				}
			}
		}
	}
	return min
}
