package be

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// Imágenes de los modelos del Syncer: se descargan una sola vez de su origen, se reducen a un
// tamaño razonable, se guardan en disco (volumen) y se sirven con caché larga. Así la tienda
// nunca depende de que el sitio de origen esté arriba ni carga fotos de varios MB.

var mediaWidths = map[int]bool{240: true, 480: true, 800: true}

type MediaCache struct {
	dir   string
	sem   chan struct{}
	locks sync.Map // clave de archivo -> *sync.Mutex
	bad   sync.Map // código -> time.Time hasta cuando no reintentar
	cli   *http.Client
}

func NewMediaCache(dir string) *MediaCache {
	_ = os.MkdirAll(dir, 0o755)
	d := &net.Dialer{Timeout: 8 * time.Second, Control: func(_, address string, _ syscall.RawConn) error {
		host, _, err := net.SplitHostPort(address)
		if err != nil {
			return err
		}
		ip := net.ParseIP(host)
		if ip == nil || ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() {
			return errors.New("destino no permitido")
		}
		return nil
	}}
	return &MediaCache{dir: dir, sem: make(chan struct{}, 6), cli: &http.Client{
		Timeout:   20 * time.Second,
		Transport: &http.Transport{DialContext: d.DialContext, TLSHandshakeTimeout: 8 * time.Second, MaxIdleConnsPerHost: 4},
		CheckRedirect: func(_ *http.Request, via []*http.Request) error {
			if len(via) > 4 {
				return errors.New("demasiadas redirecciones")
			}
			return nil
		},
	}}
}

// RemoteImage devuelve la URL de origen de la imagen de un modelo público.
func (s *Store) RemoteImage(ctx context.Context, code string) (string, error) {
	var u string
	err := s.pool.QueryRow(ctx, `SELECT remote_image FROM products WHERE code=$1 AND sellable AND active`, code).Scan(&u)
	if err != nil || u == "" {
		return "", ErrNotFound
	}
	return u, nil
}

// Serve responde con la imagen reducida (JPEG) del modelo. width: 240, 480 u 800.
func (m *MediaCache) Serve(w http.ResponseWriter, r *http.Request, store *Store, code string, width int) {
	if !mediaWidths[width] {
		width = 480
	}
	if strings.ContainsAny(code, `/\.`) || len(code) > 40 {
		http.NotFound(w, r)
		return
	}
	file := filepath.Join(m.dir, fmt.Sprintf("%s_%d.jpg", code, width))
	if _, err := os.Stat(file); err != nil {
		if until, ok := m.bad.Load(code); ok && time.Now().Before(until.(time.Time)) {
			http.NotFound(w, r)
			return
		}
		mu, _ := m.locks.LoadOrStore(file, &sync.Mutex{})
		mu.(*sync.Mutex).Lock()
		defer mu.(*sync.Mutex).Unlock()
		if _, err := os.Stat(file); err != nil { // otro pedido pudo haberla creado mientras esperábamos
			src, err := store.RemoteImage(r.Context(), code)
			if err == nil {
				err = m.build(r.Context(), src, code, file, width)
			}
			if err != nil {
				m.bad.Store(code, time.Now().Add(10*time.Minute))
				http.NotFound(w, r)
				return
			}
		}
	}
	f, err := os.Open(file)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	st, _ := f.Stat()
	h := w.Header()
	h.Set("Content-Type", "image/jpeg")
	h.Set("Cache-Control", "public, max-age=604800")
	h.Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, "", st.ModTime(), f)
}

func (m *MediaCache) build(ctx context.Context, src, code, file string, width int) error {
	select {
	case m.sem <- struct{}{}:
		defer func() { <-m.sem }()
	case <-ctx.Done():
		return ctx.Err()
	}
	req, err := http.NewRequestWithContext(ctx, "GET", src, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; VortexSeller/1.0)")
	resp, err := m.cli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("origen respondió %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 25<<20))
	if err != nil {
		return err
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return err
	}
	out := ResizeCover(img, width)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: 82}); err != nil {
		return err
	}
	tmp := file + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, file)
}

// ResizeCover recorta al centro en cuadrado y reduce a width x width sobre fondo blanco (las
// tarjetas son cuadradas). Nunca agranda.
func ResizeCover(src image.Image, width int) image.Image {
	b := src.Bounds()
	side := b.Dx()
	if b.Dy() < side {
		side = b.Dy()
	}
	x0 := b.Min.X + (b.Dx()-side)/2
	y0 := b.Min.Y + (b.Dy()-side)/2
	crop := image.Rect(x0, y0, x0+side, y0+side)
	if side < width {
		width = side
	}
	dst := image.NewRGBA(image.Rect(0, 0, width, width))
	draw.Draw(dst, dst.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, crop, xdraw.Over, nil)
	return dst
}
