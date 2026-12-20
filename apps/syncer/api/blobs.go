package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Storage layout (see requirements section 3):
//   public/images/{modelId}/{sha16}.webp   served by nginx
//   private/stl/{modelId}/{name}.stl       API only
//   staging/{sha256}                       temporary sync blobs

type storage struct{ root string }

func (s storage) staging(sha string) string { return filepath.Join(s.root, "staging", sha) }
func (s storage) abs(key string) string     { return filepath.Join(s.root, filepath.FromSlash(key)) }
func (s storage) has(sha string) bool {
	_, err := os.Stat(s.staging(sha))
	return err == nil
}

func (s storage) init() error {
	for _, d := range []string{"public/images", "private/stl", "staging"} {
		if err := os.MkdirAll(filepath.Join(s.root, filepath.FromSlash(d)), 0o755); err != nil {
			return err
		}
	}
	return nil
}

// putStaging streams r into staging/{sha} while hashing it. The file only appears under its final
// name if the hash matches (wantSHA may be empty when the hash is not known yet: URL sources).
func (s storage) putStaging(r io.Reader, wantSHA string, max int64) (sha string, size int64, err error) {
	tmp, err := os.CreateTemp(filepath.Join(s.root, "staging"), ".tmp-*")
	if err != nil {
		return "", 0, err
	}
	defer os.Remove(tmp.Name())
	h := sha256.New()
	lr := &io.LimitedReader{R: r, N: max + 1}
	size, err = io.Copy(io.MultiWriter(tmp, h), lr)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", 0, err
	}
	if size > max {
		return "", 0, errors.New("file is too large")
	}
	sha = hex.EncodeToString(h.Sum(nil))
	if wantSHA != "" && sha != wantSHA {
		return "", 0, errors.New("sha256 mismatch")
	}
	if err := os.Rename(tmp.Name(), s.staging(sha)); err != nil {
		return "", 0, err
	}
	return sha, size, nil
}

// cleanStaging removes staging blobs older than maxAge (blobs are idempotent: re-uploading is cheap).
func (s storage) cleanStaging(maxAge time.Duration) {
	dir := filepath.Join(s.root, "staging")
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if info, err := e.Info(); err == nil && time.Since(info.ModTime()) > maxAge {
			os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

// validSTL accepts binary STL (size must match the triangle count) or ASCII STL ("solid ...").
func validSTL(f *os.File) error {
	st, err := f.Stat()
	if err != nil {
		return err
	}
	head := make([]byte, 84)
	n, _ := io.ReadFull(f, head)
	if n == 84 {
		tri := int64(binary.LittleEndian.Uint32(head[80:84]))
		if st.Size() == 84+50*tri {
			return nil
		}
	}
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(string(head[:n]))), "solid") {
		return nil
	}
	return errors.New("not a valid STL file")
}

// PUT /api/sync/blobs/{sha256}: upload one file to staging (idempotent, streamed).
func (a *App) putBlob(w http.ResponseWriter, r *http.Request) {
	sha := r.PathValue("sha256")
	if !validSHA(sha) {
		writeErr(w, 400, "invalid sha256")
		return
	}
	if a.store.has(sha) {
		io.Copy(io.Discard, io.LimitReader(r.Body, 1<<20))
		w.WriteHeader(http.StatusNoContent)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, a.cfg.MaxFileBytes)
	if _, _, err := a.store.putStaging(r.Body, sha, a.cfg.MaxFileBytes); err != nil {
		writeErr(w, 400, fmt.Sprintf("upload failed: %v", err))
		return
	}
	w.WriteHeader(http.StatusCreated)
}
