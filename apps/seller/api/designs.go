package main

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"vortex3d/seller/be"
)

// Diseños de litofanía: el navegador sube, ya hecho el pedido, la foto original de cada cara, el recorte final
// (exactamente lo que se ve en el marco, en alta resolución) y el encuadre. Quedan en ORDERS_DIR/<pedido>/linea-N/.
const (
	maxOrigBytes  = 10 << 20
	maxCropBytes  = 12 << 20
	maxDesignBody = 64 << 20
	maxImgDim     = 9000
)

var (
	orderCodeRe = regexp.MustCompile(`^VX-\d{6}-\d{3}$`)
	lineDirRe   = regexp.MustCompile(`^linea-\d{1,2}$`)
	fileNameRe  = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{0,60}$`)
)

type clientFace struct {
	Zoom float64 `json:"zoom"`
	OX   float64 `json:"ox"`
	OY   float64 `json:"oy"`
}

type clientDesign struct {
	Theme string       `json:"theme"`
	Faces []clientFace `json:"faces"`
}

type faceFile struct {
	data []byte
	ext  string
	w, h int
}

// imageKind valida el contenido real (no el nombre ni el tipo que declara el cliente): solo JPEG o PNG.
func imageKind(b []byte) (ext string, w, h int, ok bool) {
	switch {
	case len(b) > 3 && b[0] == 0xFF && b[1] == 0xD8 && b[2] == 0xFF:
		ext = "jpg"
	case len(b) > 8 && bytes.Equal(b[:8], []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}):
		ext = "png"
	default:
		return "", 0, 0, false
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || cfg.Width < 16 || cfg.Height < 16 || cfg.Width > maxImgDim || cfg.Height > maxImgDim {
		return "", 0, 0, false
	}
	return ext, cfg.Width, cfg.Height, true
}

func readPart(r *http.Request, field string, max int64) ([]byte, error) {
	f, _, err := r.FormFile(field)
	if err != nil {
		return nil, fmt.Errorf("falta %s", field)
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil || int64(len(b)) > max {
		return nil, fmt.Errorf("%s es demasiado grande", field)
	}
	return b, nil
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

type faceCfg struct {
	N         int        `json:"cara"`
	Nombre    string     `json:"nombre"`
	Zoom      float64    `json:"zoom"`
	OffsetX   float64    `json:"desplazamiento_x"`
	OffsetY   float64    `json:"desplazamiento_y"`
	Original  string     `json:"foto_original"`
	OrigPx    [2]int     `json:"foto_original_px"`
	Recorte   string     `json:"recorte"`
	RecortePx [2]int     `json:"recorte_px"`
	PanelCm   [2]float64 `json:"panel_cm"`
}

// designUpload: POST /api/v1/orders/{code}/designs/{design} (multipart). Solo acepta un diseño que ya pertenece a una
// línea del pedido y no lo reemplaza si ya está guardado.
func (a *api) designUpload(w http.ResponseWriter, r *http.Request) {
	if a.ordersDir == "" {
		writeErr(w, http.StatusNotFound, "no disponible")
		return
	}
	code, design := r.PathValue("code"), r.PathValue("design")
	if !orderCodeRe.MatchString(code) || !be.ValidDesignID(design) {
		writeErr(w, http.StatusBadRequest, "pedido o diseño inválido")
		return
	}
	if !a.uploadLimit.allow(clientIP(r)) {
		w.Header().Set("Retry-After", "600")
		writeErr(w, http.StatusTooManyRequests, "Demasiadas subidas desde tu conexión. Esperá unos minutos e intentá de nuevo.")
		return
	}
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Now().Add(3 * time.Minute))
	_ = rc.SetWriteDeadline(time.Now().Add(3 * time.Minute))
	r.Body = http.MaxBytesReader(w, r.Body, maxDesignBody)
	line, err := a.store.OrderDesign(r.Context(), code, design)
	if err != nil {
		writeErr(w, http.StatusNotFound, "Ese diseño no pertenece a ese pedido.")
		return
	}
	opt, err := be.ParseLitho(line.SizeKey)
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, "La línea del pedido no es una litofanía.")
		return
	}
	lineDir := filepath.Join(a.ordersDir, code, fmt.Sprintf("linea-%d", line.Position+1))
	if _, err := os.Stat(filepath.Join(lineDir, "config.json")); err == nil {
		a.designDone(w, r, code, true) // ya estaba guardado: no se sobrescribe
		return
	}
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		writeErr(w, http.StatusBadRequest, "No pudimos leer los archivos (¿muy grandes?).")
		return
	}
	defer r.MultipartForm.RemoveAll()
	var cd clientDesign
	cfgRaw := r.FormValue("config")
	if len(cfgRaw) > 64<<10 || json.Unmarshal([]byte(cfgRaw), &cd) != nil || len(cd.Faces) != opt.Faces {
		writeErr(w, http.StatusUnprocessableEntity, "La configuración de la litofanía no es válida.")
		return
	}
	theme := strings.TrimSpace(cd.Theme)
	if len([]rune(theme)) > 80 {
		theme = string([]rune(theme)[:80])
	}
	names := be.FaceNames(opt.Faces)
	origs, crops := make([]faceFile, opt.Faces), make([]faceFile, opt.Faces)
	for i := 0; i < opt.Faces; i++ {
		f := cd.Faces[i]
		if !finite(f.Zoom) || !finite(f.OX) || !finite(f.OY) || f.Zoom < 1 || f.Zoom > 4 || math.Abs(f.OX) > 1 || math.Abs(f.OY) > 1 {
			writeErr(w, http.StatusUnprocessableEntity, "El encuadre de una foto no es válido.")
			return
		}
		specs := []struct {
			field string
			max   int64
			dst   *faceFile
		}{{fmt.Sprintf("original%d", i+1), maxOrigBytes, &origs[i]}, {fmt.Sprintf("crop%d", i+1), maxCropBytes, &crops[i]}}
		for _, spec := range specs {
			b, err := readPart(r, spec.field, spec.max)
			if err != nil {
				writeErr(w, http.StatusUnprocessableEntity, "Falta o es muy grande una foto: "+spec.field)
				return
			}
			ext, iw, ih, ok := imageKind(b)
			if !ok {
				writeErr(w, http.StatusUnprocessableEntity, "Solo se aceptan fotos JPG o PNG válidas ("+spec.field+").")
				return
			}
			*spec.dst = faceFile{b, ext, iw, ih}
		}
		pw, ph := opt.PanelCm(i)
		if ratio := (float64(crops[i].w) / float64(crops[i].h)) / (pw / ph); ratio < 0.97 || ratio > 1.03 {
			writeErr(w, http.StatusUnprocessableEntity, "El recorte de una foto no tiene la proporción del marco.")
			return
		}
	}
	// todo validado: se escribe en una carpeta temporal y se renombra (nunca queda un diseño a medias)
	orderDir := filepath.Join(a.ordersDir, code)
	if err := os.MkdirAll(orderDir, 0o755); err != nil {
		fail(w, err)
		return
	}
	var rnd [6]byte
	_, _ = rand.Read(rnd[:])
	tmp := filepath.Join(orderDir, ".tmp-"+hex.EncodeToString(rnd[:]))
	if err := os.Mkdir(tmp, 0o755); err != nil {
		fail(w, err)
		return
	}
	defer os.RemoveAll(tmp)
	faces := []faceCfg{}
	for i := 0; i < opt.Faces; i++ {
		on := fmt.Sprintf("cara-%d-%s-original.%s", i+1, names[i], origs[i].ext)
		cn := fmt.Sprintf("cara-%d-%s-recorte.%s", i+1, names[i], crops[i].ext)
		if err := os.WriteFile(filepath.Join(tmp, on), origs[i].data, 0o644); err != nil {
			fail(w, err)
			return
		}
		if err := os.WriteFile(filepath.Join(tmp, cn), crops[i].data, 0o644); err != nil {
			fail(w, err)
			return
		}
		pw, ph := opt.PanelCm(i)
		faces = append(faces, faceCfg{i + 1, names[i], cd.Faces[i].Zoom, cd.Faces[i].OX, cd.Faces[i].OY,
			on, [2]int{origs[i].w, origs[i].h}, cn, [2]int{crops[i].w, crops[i].h}, [2]float64{pw, ph}})
	}
	cfg := map[string]any{
		"pedido": code, "linea": line.Position + 1, "producto": line.Name, "cantidad": line.Qty,
		"clave": line.SizeKey, "marco": opt.Shape.ID, "marco_nombre": opt.Shape.Name, "tamano": opt.Size.Key, "tamano_cm": opt.Size.Label,
		"orientacion": opt.Orient, "caras": opt.Faces, "profundidad_cm": opt.DepthCm(), "tema": theme,
		"nota":   "El recorte es lo que el cliente vio dentro del marco (rectángulo completo del panel, sin máscara de forma ni tono). zoom 1 = la foto cubre el marco; desplazamiento -1..1 mueve la foto dentro del sobrante.",
		"subido": time.Now().UTC().Format(time.RFC3339), "caras_detalle": faces,
	}
	cj, _ := json.MarshalIndent(cfg, "", "  ")
	if err := os.WriteFile(filepath.Join(tmp, "config.json"), cj, 0o644); err != nil {
		fail(w, err)
		return
	}
	_ = os.RemoveAll(lineDir)
	if err := os.Rename(tmp, lineDir); err != nil {
		fail(w, err)
		return
	}
	a.designDone(w, r, code, false)
}

// designDone responde y marca el pedido como completo cuando todos sus diseños ya tienen archivos.
func (a *api) designDone(w http.ResponseWriter, r *http.Request, code string, already bool) {
	complete, err := a.store.MarkFilesIfComplete(r.Context(), code, func(d string) bool {
		l, err := a.store.OrderDesign(r.Context(), code, d)
		if err != nil {
			return false
		}
		_, err = os.Stat(filepath.Join(a.ordersDir, code, fmt.Sprintf("linea-%d", l.Position+1), "config.json"))
		return err == nil
	})
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "already": already, "complete": complete})
}

// ---------- Administración (solo con ADMIN_TOKEN) ----------

func (a *api) adminOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if a.adminToken == "" || a.ordersDir == "" {
			writeErr(w, http.StatusNotFound, "no disponible")
			return
		}
		if !a.adminLimit.allow(clientIP(r)) {
			writeErr(w, http.StatusTooManyRequests, "demasiados intentos")
			return
		}
		got := r.Header.Get("X-Admin-Token")
		if subtle.ConstantTimeCompare([]byte(got), []byte(a.adminToken)) != 1 {
			writeErr(w, http.StatusUnauthorized, "clave de administración incorrecta")
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		next(w, r)
	}
}

// adminOrders: GET /api/v1/admin/orders — pedidos recientes y los archivos de cada línea con diseño.
func (a *api) adminOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := a.store.AdminOrders(r.Context(), 100)
	if err != nil {
		fail(w, err)
		return
	}
	type fileInfo struct {
		Line  string   `json:"line"`
		Files []string `json:"files"`
	}
	out := []map[string]any{}
	for _, o := range orders {
		files := []fileInfo{}
		ents, _ := os.ReadDir(filepath.Join(a.ordersDir, o.Code))
		for _, e := range ents {
			if !e.IsDir() || !lineDirRe.MatchString(e.Name()) {
				continue
			}
			fs, _ := os.ReadDir(filepath.Join(a.ordersDir, o.Code, e.Name()))
			fi := fileInfo{Line: e.Name(), Files: []string{}}
			for _, f := range fs {
				fi.Files = append(fi.Files, f.Name())
			}
			files = append(files, fi)
		}
		out = append(out, map[string]any{"order": o, "files": files})
	}
	writeJSON(w, 200, map[string]any{"orders": out})
}

// adminFile: GET /api/v1/admin/orders/{code}/files/{line}/{name}
func (a *api) adminFile(w http.ResponseWriter, r *http.Request) {
	code, line, name := r.PathValue("code"), r.PathValue("line"), r.PathValue("name")
	if !orderCodeRe.MatchString(code) || !lineDirRe.MatchString(line) || !fileNameRe.MatchString(name) {
		writeErr(w, http.StatusBadRequest, "ruta inválida")
		return
	}
	p := filepath.Join(a.ordersDir, code, line, name)
	st, err := os.Stat(p)
	if err != nil || st.IsDir() {
		writeErr(w, http.StatusNotFound, "no encontrado")
		return
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeFile(w, r, p)
}

// adminZip: GET /api/v1/admin/orders/{code}/zip — todos los archivos del pedido en un .zip.
func (a *api) adminZip(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if !orderCodeRe.MatchString(code) {
		writeErr(w, http.StatusBadRequest, "pedido inválido")
		return
	}
	root := filepath.Join(a.ordersDir, code)
	if st, err := os.Stat(root); err != nil || !st.IsDir() {
		writeErr(w, http.StatusNotFound, "ese pedido no tiene archivos")
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+code+`.zip"`)
	zw := zip.NewWriter(w)
	defer zw.Close()
	ents, _ := os.ReadDir(root)
	for _, e := range ents {
		if !e.IsDir() || !lineDirRe.MatchString(e.Name()) {
			continue
		}
		fs, _ := os.ReadDir(filepath.Join(root, e.Name()))
		for _, f := range fs {
			if f.IsDir() {
				continue
			}
			src, err := os.Open(filepath.Join(root, e.Name(), f.Name()))
			if err != nil {
				continue
			}
			dst, err := zw.Create(code + "/" + e.Name() + "/" + f.Name())
			if err == nil {
				_, _ = io.Copy(dst, src)
			}
			src.Close()
		}
	}
}
