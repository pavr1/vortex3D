package be

import (
	"hash/fnv"
	"math"
	"strings"
	"unicode"
)

// EmbedDim is the vector dimension. It must match vector(256) in db/init/001_schema.sql and 003_kb.sql.
// Changing it (for example to use a real embedding model) needs a schema change AND a full reindex:
// see docs/chat-agent.md, "Changing the embedder".
const EmbedDim = 256
const embedDim = EmbedDim

// Embedder turns text into a vector of Dim() floats. The default is HashEmbedder (local, no network).
// Swap it for a model-backed implementation with Store.SetEmbedder; Name() is part of every chunk hash,
// so a different embedder makes the knowledge base re-embed itself on the next sync.
type Embedder interface {
	Name() string
	Dim() int
	Embed(text string) ([]float32, error)
}

// HashEmbedder is the default embedder: hashing of words and letter trigrams, 256 dimensions.
type HashEmbedder struct{}

func (HashEmbedder) Name() string                      { return "hash-v1" }
func (HashEmbedder) Dim() int                          { return EmbedDim }
func (HashEmbedder) Embed(t string) ([]float32, error) { return Embed(t), nil }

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
