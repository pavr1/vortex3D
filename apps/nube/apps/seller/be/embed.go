package be

import (
	"hash/fnv"
	"math"
	"strings"
	"unicode"
)

// Dimensión de los vectores. Debe coincidir con vector(256) en db/init/001_schema.sql.
const embedDim = 256

var accentMap = strings.NewReplacer(
	"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n",
	"à", "a", "è", "e", "ì", "i", "ò", "o", "ù", "u",
)

// normalize pasa a minúsculas, quita acentos y deja solo letras, números y espacios.
func Normalize(s string) string {
	s = accentMap.Replace(strings.ToLower(s))
	var b strings.Builder
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		default:
			b.WriteRune(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// embed convierte un texto en un vector normalizado (hashing de palabras y trigramas de letras).
// Es local, determinista y no necesita servicio externo: "perrito" queda cerca de "perro" y
// tolera errores de escritura. Si algún día se usa un modelo de lenguaje, solo cambia esta función
// (y la dimensión del esquema).
func Embed(text string) []float32 {
	v := make([]float32, embedDim)
	add := func(tok string, w float32) {
		h := fnv.New32a()
		h.Write([]byte(tok))
		sum := h.Sum32()
		idx := int(sum % embedDim)
		if (sum>>16)&1 == 1 {
			w = -w
		}
		v[idx] += w
	}
	for _, word := range strings.Fields(Normalize(text)) {
		add("w:"+word, 1.0)
		r := []rune("^" + word + "$")
		for i := 0; i+3 <= len(r); i++ {
			add("t:"+string(r[i:i+3]), 0.5)
		}
	}
	var n float64
	for _, x := range v {
		n += float64(x) * float64(x)
	}
	if n == 0 {
		return v
	}
	inv := float32(1 / math.Sqrt(n))
	for i := range v {
		v[i] *= inv
	}
	return v
}

// vectorLiteral da el formato de texto que entiende pgvector: [0.1,0.2,...]
func VectorLiteral(v []float32) string {
	var b strings.Builder
	b.WriteByte('[')
	for i, x := range v {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(formatFloat(x))
	}
	b.WriteByte(']')
	return b.String()
}
