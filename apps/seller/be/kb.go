package be

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Knowledge base loader. Documents live in seller/kb/*.md (customer-safe text only). Numbers are never
// typed by hand: markers such as {{free_shipping_min}} are replaced with live values from the database
// before the text is split into chunks and embedded. Only chunks whose hash changed are re-embedded.

// Chunk size targets, in estimated tokens.
const (
	chunkMinTokens = 150
	chunkMaxTokens = 300
)

// skipDocs are files in the kb folder that are not documents for search.
var skipDocs = map[string]bool{"system-prompt.md": true, "README.md": true}

// KBData is the live data that markers read. It only holds public, customer-safe values.
type KBData struct {
	Settings map[string]json.RawMessage // from v_chat_settings
	Tiers    map[string][]Tier          // category slug -> tiers (v_chat_tiers)
	LeadDays map[string]int             // category slug -> minimum days (v_chat_categories)
	Prices   map[string]int             // product code -> unit price for 1 unit (v_chat_products)
}

// KBSource provides KBData (the Store reads the v_chat_* views).
type KBSource interface {
	LoadKBData(ctx context.Context) (KBData, error)
}

// KBStore is where chunks are kept (the Store implements it with kb_chunks).
type KBStore interface {
	KBDim(ctx context.Context) (int, error)
	KBHashes(ctx context.Context) (map[string]string, error) // key = ChunkKey(source, section)
	KBUpsert(ctx context.Context, c Chunk, hash string, vec []float32) error
	KBDelete(ctx context.Context, keys []string) error
}

type Chunk struct {
	SourceKey string
	Section   string
	Content   string
	Lang      string
}

func ChunkKey(source, section string) string { return source + "\x00" + section }

// KBReport says what a sync did.
type KBReport struct {
	Docs, Chunks, Added, Updated, Unchanged, Deleted int
}

func (r KBReport) String() string {
	return fmt.Sprintf("%d documents, %d chunks: %d new, %d updated, %d unchanged, %d removed", r.Docs, r.Chunks, r.Added, r.Updated, r.Unchanged, r.Deleted)
}

// Money formats colones like the store does: ₡10,000.
func Money(n int) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := strconv.Itoa(n)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	if neg {
		return "-₡" + b.String()
	}
	return "₡" + b.String()
}

// TierText describes quantity prices in Spanish, e.g. "1 unidad: ₡3,000; desde 2 unidades: ₡2,500 c/u".
func TierText(tiers []Tier) string {
	t := append([]Tier(nil), tiers...)
	sort.Slice(t, func(i, j int) bool { return t[i].MinQty < t[j].MinQty })
	parts := make([]string, 0, len(t))
	for i, x := range t {
		switch {
		case i == 0 && x.MinQty == 1:
			parts = append(parts, "1 unidad: "+Money(x.UnitPrice))
		case x.MinQty == 1:
			parts = append(parts, Money(x.UnitPrice))
		default:
			parts = append(parts, fmt.Sprintf("desde %d unidades: %s c/u", x.MinQty, Money(x.UnitPrice)))
		}
	}
	return strings.Join(parts, "; ")
}

var markerRe = regexp.MustCompile(`\{\{\s*([a-z_]+)(?::([a-z0-9-]+))?\s*\}\}`)

// RenderMarkers replaces every {{marker}} with live data. An unknown marker or a missing value is an error,
// so a typo in a document stops the sync instead of publishing a wrong number.
//
//	{{free_shipping_min}}   free-shipping threshold, e.g. ₡10,000
//	{{min_lead_days}}       minimum days for made-to-order items (setting made_to_order_min_days)
//	{{contact_phone}}       public number, e.g. 8844-3317 (setting whatsapp)
//	{{tier:llaveros}}       quantity prices of a category
//	{{lead_days:litofanias}} minimum days of a category
//	{{price:vtx-02-001}}    unit price of one public model
func RenderMarkers(text string, d KBData) (string, error) {
	var firstErr error
	out := markerRe.ReplaceAllStringFunc(text, func(m string) string {
		sub := markerRe.FindStringSubmatch(m)
		name, arg := sub[1], sub[2]
		fail := func(msg string) string {
			if firstErr == nil {
				firstErr = fmt.Errorf("marker %s: %s", m, msg)
			}
			return m
		}
		setInt := func(key string) (int, bool) {
			raw, ok := d.Settings[key]
			if !ok {
				return 0, false
			}
			var n int
			if json.Unmarshal(raw, &n) != nil {
				return 0, false
			}
			return n, true
		}
		switch name {
		case "free_shipping_min":
			n, ok := setInt("free_shipping_min")
			if !ok {
				return fail("setting free_shipping_min is missing")
			}
			return Money(n)
		case "min_lead_days":
			n, ok := setInt("made_to_order_min_days")
			if !ok {
				return fail("setting made_to_order_min_days is missing")
			}
			return strconv.Itoa(n)
		case "contact_phone":
			var w string
			if raw, ok := d.Settings["whatsapp"]; ok {
				_ = json.Unmarshal(raw, &w)
			}
			if p, ok := NormalizePhone(w); ok {
				return p[:4] + "-" + p[4:]
			}
			return fail("setting whatsapp is missing or invalid")
		case "tier":
			t, ok := d.Tiers[arg]
			if !ok || len(t) == 0 {
				return fail("no quantity prices for category " + arg)
			}
			return TierText(t)
		case "lead_days":
			n, ok := d.LeadDays[arg]
			if !ok {
				return fail("unknown category " + arg)
			}
			return strconv.Itoa(n)
		case "price":
			n, ok := d.Prices[arg]
			if !ok {
				return fail("model not public or unknown: " + arg)
			}
			return Money(n)
		}
		return fail("unknown marker")
	})
	return out, firstErr
}

func estTokens(s string) int { return len(strings.Fields(s))*3/2 + 1 }

type rawSection struct{ name, body string }

// BuildChunks splits a rendered document (markdown) into chunks of about 150 to 300 tokens.
// "# Title" is the document title; "## Heading" starts a section. Long sections are split on blank lines,
// short neighbours are merged. Each chunk starts with "Title - Section" so it makes sense on its own.
func BuildChunks(sourceKey, rendered string) []Chunk {
	title := sourceKey
	var secs []rawSection
	cur := rawSection{name: "Resumen"}
	flush := func() {
		if strings.TrimSpace(cur.body) != "" {
			cur.body = strings.TrimSpace(cur.body)
			secs = append(secs, cur)
		}
	}
	for _, line := range strings.Split(strings.ReplaceAll(rendered, "\r\n", "\n"), "\n") {
		switch {
		case strings.HasPrefix(line, "# "):
			title = strings.TrimSpace(line[2:])
		case strings.HasPrefix(line, "## "):
			flush()
			cur = rawSection{name: strings.TrimSpace(line[3:])}
		default:
			cur.body += line + "\n"
		}
	}
	flush()

	var parts []rawSection
	for _, s := range secs {
		if estTokens(s.body) <= chunkMaxTokens {
			parts = append(parts, s)
			continue
		}
		n, buf := 1, ""
		emit := func() {
			if strings.TrimSpace(buf) == "" {
				return
			}
			name := s.name
			if n > 1 {
				name = fmt.Sprintf("%s (%d)", s.name, n)
			}
			parts = append(parts, rawSection{name, strings.TrimSpace(buf)})
			n++
			buf = ""
		}
		for _, para := range strings.Split(s.body, "\n\n") {
			if buf != "" && estTokens(buf+"\n\n"+para) > chunkMaxTokens {
				emit()
			}
			if buf != "" {
				buf += "\n\n"
			}
			buf += para
		}
		emit()
	}

	var merged []rawSection
	for _, p := range parts {
		if k := len(merged) - 1; k >= 0 && estTokens(merged[k].body) < chunkMinTokens &&
			estTokens(merged[k].body)+estTokens(p.body) <= chunkMaxTokens {
			merged[k].name += " / " + p.name
			merged[k].body += "\n\n## " + p.name + "\n" + p.body
			continue
		}
		merged = append(merged, p)
	}
	seen := map[string]int{}
	out := make([]Chunk, 0, len(merged))
	for _, m := range merged {
		name := m.name
		if seen[name]++; seen[name] > 1 {
			name = fmt.Sprintf("%s (%d)", name, seen[name])
		}
		out = append(out, Chunk{SourceKey: sourceKey, Section: name, Lang: "es",
			Content: title + " - " + name + "\n" + m.body})
	}
	return out
}

// ChunkHash identifies a chunk for one embedder: a different text, section, embedder or dimension changes it.
func ChunkHash(emb Embedder, c Chunk) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%s|%d|%s|%s", emb.Name(), emb.Dim(), c.Section, c.Content)))
	return hex.EncodeToString(h[:])
}

// SyncKB renders and chunks every kb/*.md, embeds only the chunks that changed and removes the ones that
// disappeared. It is idempotent: a second run with the same documents and data does nothing.
func SyncKB(ctx context.Context, dir string, st KBStore, src KBSource, emb Embedder) (KBReport, error) {
	var rep KBReport
	dim, err := st.KBDim(ctx)
	if err != nil {
		return rep, err
	}
	if dim != emb.Dim() {
		return rep, fmt.Errorf("embedder %q makes %d-dimension vectors but kb_chunks.embedding is vector(%d): change the column and reindex (docs/chat-agent.md)", emb.Name(), emb.Dim(), dim)
	}
	data, err := src.LoadKBData(ctx)
	if err != nil {
		return rep, err
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return rep, err
	}
	sort.Strings(files)
	var want []Chunk
	for _, f := range files {
		base := filepath.Base(f)
		if skipDocs[base] || strings.HasPrefix(base, "_") {
			continue
		}
		raw, err := os.ReadFile(f)
		if err != nil {
			return rep, err
		}
		key := strings.TrimSuffix(base, ".md")
		text, err := RenderMarkers(string(raw), data)
		if err != nil {
			return rep, fmt.Errorf("%s: %w", base, err)
		}
		want = append(want, BuildChunks(key, text)...)
		rep.Docs++
	}
	if len(want) == 0 {
		return rep, errors.New("no knowledge-base documents found in " + dir)
	}
	have, err := st.KBHashes(ctx)
	if err != nil {
		return rep, err
	}
	keep := map[string]bool{}
	for _, c := range want {
		k := ChunkKey(c.SourceKey, c.Section)
		keep[k] = true
		rep.Chunks++
		h := ChunkHash(emb, c)
		old, exists := have[k]
		if exists && old == h {
			rep.Unchanged++
			continue
		}
		vec, err := emb.Embed(c.Content)
		if err != nil {
			return rep, err
		}
		if len(vec) != emb.Dim() {
			return rep, fmt.Errorf("embedder returned %d values, expected %d", len(vec), emb.Dim())
		}
		if err := st.KBUpsert(ctx, c, h, vec); err != nil {
			return rep, err
		}
		if exists {
			rep.Updated++
		} else {
			rep.Added++
		}
	}
	var stale []string
	for k := range have {
		if !keep[k] {
			stale = append(stale, k)
		}
	}
	if len(stale) > 0 {
		if err := st.KBDelete(ctx, stale); err != nil {
			return rep, err
		}
		rep.Deleted = len(stale)
	}
	return rep, nil
}
