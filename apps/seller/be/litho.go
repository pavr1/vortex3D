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
	// Prices: por tamaño (P, M, L) -> {1 cara, 2 caras, 4 caras}
	Prices map[string][3]int `json:"prices"`
}

func ls(a, b, c string) []LithoSize {
	return []LithoSize{{"P", a}, {"M", b}, {"L", c}}
}

func pr(p1, m1, l1, p2, p4, m2, m4, l2, l4 int) map[string][3]int {
	return map[string][3]int{"P": {p1, p2, p4}, "M": {m1, m2, m4}, "L": {l1, l2, l4}}
}

var rectSizes = ls("10 x 15 cm", "13 x 18 cm", "15 x 20 cm")

// LithoShapes es el menú de marcos, en el orden en que se muestran.
var LithoShapes = []LithoShape{
	{"rect", "Rectángulo", true, rectSizes, pr(22500, 24500, 27500, 23500, 26000, 26500, 32000, 29500, 37000)},
	{"cuadrado", "Cuadrado", false, ls("10 x 10 cm", "13 x 13 cm", "15 x 15 cm"), pr(21000, 23000, 24500, 22000, 24000, 24500, 27500, 26000, 31500)},
	{"corazon", "Corazón", false, ls("10 cm", "13 cm", "16 cm"), pr(20500, 22000, 23500, 21000, 23000, 23000, 25000, 25000, 29000)},
	{"ovalo", "Óvalo", true, ls("10 x 13 cm", "13 x 18 cm", "15 x 20 cm"), pr(21000, 23500, 24500, 22000, 24000, 25000, 28500, 26500, 32500)},
	{"circulo", "Círculo", false, ls("10 cm", "13 cm", "16 cm"), pr(20500, 22000, 24000, 21500, 23000, 23000, 25500, 25500, 30000)},
	{"arco", "Arco", true, ls("10 x 13 cm", "13 x 18 cm", "15 x 20 cm"), pr(21500, 24000, 26000, 22500, 24500, 25500, 30500, 28000, 34500)},
	{"curva", "Placa curva", true, rectSizes, map[string][3]int{"P": {19000, 0, 0}, "M": {20000, 0, 0}, "L": {21000, 0, 0}}},
	{"hexagono", "Hexágono", false, ls("10 cm", "13 cm", "16 cm"), pr(20500, 22500, 24500, 21500, 23500, 23500, 26000, 26000, 31500)},
	{"tematico", "Marco temático", true, rectSizes, pr(22500, 24500, 27500, 23500, 26000, 26500, 32000, 29500, 37000)},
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
	caras := fmt.Sprintf("%d caras", o.Faces)
	if o.Faces == 1 {
		caras = "1 cara"
	}
	n := fmt.Sprintf("Litofanía con tu foto: %s %s · %s", strings.ToLower(o.Shape.Name), o.Size.Label, caras)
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
	case "1":
		o.Faces = 1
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
	if o.Shape.ID == "curva" && o.Faces != 1 {
		return LithoOption{}, fmt.Errorf("litofanía: la placa curva es solo de 1 cara")
	}
	if o.Faces == 4 && !(o.Shape.ID == "rect" && o.Size.Key == "P" && o.Orient != "h") {
		return LithoOption{}, fmt.Errorf("litofanía: 4 caras solo existe en el rectángulo de 10 x 15 cm vertical")
	}
	o.Price = o.Shape.Prices[o.Size.Key][map[int]int{1: 0, 2: 1, 4: 2}[o.Faces]]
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

// DepthCm es el fondo de la caja: 1 o 2 caras = 9 cm; 4 caras = 10, 13 o 15 cm según P, M o L.
func (o LithoOption) DepthCm() float64 {
	if o.Faces == 4 {
		switch o.Size.Key {
		case "M":
			return 13
		case "L":
			return 15
		}
		return 10
	}
	return 9
}

// windowMm es la ventana visible de la caja del kit (mm, orientación natural del STL "con-caja-9cmDepth_caja"):
// el área donde se ve la foto. Medida en cada STL (corte del frente); marco = 12 mm por lado hasta el borde de la caja.
var windowMm = map[string]map[string][2]float64{
	"rect":     {"P": {92, 142}, "M": {122, 172}, "L": {142, 192}},
	"tematico": {"P": {92, 142}, "M": {122, 172}, "L": {142, 192}},
	"cuadrado": {"P": {92, 92}, "M": {122, 122}, "L": {142, 142}},
	"corazon":  {"P": {92, 76.4}, "M": {122, 102.8}, "L": {152, 129.2}},
	"ovalo":    {"P": {92, 122}, "M": {122, 172}, "L": {142, 192}},
	"circulo":  {"P": {92, 92}, "M": {122, 122}, "L": {152, 152}},
	"arco":     {"P": {92, 122}, "M": {122, 172}, "L": {142, 192}},
	"hexagono": {"P": {90.8, 78.6}, "M": {120.8, 104.6}, "L": {150.8, 130.6}},
}

// PanelCm devuelve ancho y alto (cm) de la foto de la cara i (0 = frente): la ventana visible del marco del kit
// (la placa curva usa el tamaño de su etiqueta). En 4 caras, derecha e izquierda miden fondo × alto.
func (o LithoOption) PanelCm(i int) (w, h float64) {
	if wm, ok := windowMm[o.Shape.ID][o.Size.Key]; ok {
		w, h = wm[0]/10, wm[1]/10
		if o.Shape.Orient && o.Orient == "h" {
			w, h = h, w
		}
		if o.Faces == 4 && i%2 == 1 {
			w = o.DepthCm()
		}
		return w, h
	}
	var nums []float64
	cur, has := 0.0, false
	for _, r := range o.Size.Label + " " {
		if r >= '0' && r <= '9' {
			cur, has = cur*10+float64(r-'0'), true
		} else if has {
			nums = append(nums, cur)
			cur, has = 0, false
		}
	}
	if len(nums) == 0 {
		nums = []float64{10}
	}
	a, b := nums[0], nums[0]
	if len(nums) > 1 {
		b = nums[1]
	}
	w, h = a, b
	if w > h {
		w, h = h, w
	}
	if o.Shape.Orient && o.Orient == "h" {
		w, h = h, w
	}
	if o.Faces == 4 && i%2 == 1 {
		w = o.DepthCm()
	}
	return w, h
}

// FaceNames son los nombres de las caras según cuántas haya.
func FaceNames(faces int) []string {
	switch faces {
	case 1:
		return []string{"frente"}
	case 2:
		return []string{"frente", "atras"}
	}
	return []string{"frente", "derecha", "atras", "izquierda"}
}
