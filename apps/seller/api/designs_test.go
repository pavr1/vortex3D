package main

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"testing"

	"vortex3d/seller/be"
)

func pngBytes(w, h int) []byte {
	var b bytes.Buffer
	_ = png.Encode(&b, image.NewRGBA(image.Rect(0, 0, w, h)))
	return b.Bytes()
}

func TestImageKind(t *testing.T) {
	var j bytes.Buffer
	_ = jpeg.Encode(&j, image.NewRGBA(image.Rect(0, 0, 64, 32)), nil)
	if ext, w, h, ok := imageKind(j.Bytes()); !ok || ext != "jpg" || w != 64 || h != 32 {
		t.Fatalf("jpeg: %s %d %d %v", ext, w, h, ok)
	}
	if ext, _, _, ok := imageKind(pngBytes(40, 40)); !ok || ext != "png" {
		t.Fatal("png debería ser válido")
	}
	for name, b := range map[string][]byte{
		"vacío": nil, "texto": []byte("<script>alert(1)</script>"), "svg": []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`),
		"png cortado": pngBytes(40, 40)[:20], "diminuta": pngBytes(4, 4), "gif": []byte("GIF89a......"),
	} {
		if _, _, _, ok := imageKind(b); ok {
			t.Errorf("%s no debería aceptarse", name)
		}
	}
}

func TestPanelCm(t *testing.T) {
	o, err := be.ParseLitho("rect.P.4.v")
	if err != nil {
		t.Fatal(err)
	}
	if w, h := o.PanelCm(0); w != 9.2 || h != 14.2 {
		t.Errorf("frente vertical 10x15 (ventana 92 x 142 mm): %v x %v", w, h)
	}
	if w, h := o.PanelCm(1); w != 10 || h != 14.2 {
		t.Errorf("lado en 4 caras P (fondo 10): %v x %v", w, h)
	}
	if o.DepthCm() != 10 {
		t.Errorf("fondo 4 caras P = 10, no %v", o.DepthCm())
	}
	o1, _ := be.ParseLitho("rect.L.1")
	if o1.DepthCm() != 9 {
		t.Errorf("1 cara = 9 cm, no %v", o1.DepthCm())
	}
}
