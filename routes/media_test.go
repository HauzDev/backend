package routes_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"

	"github.com/gen2brain/avif"

	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/media"
	"hauz.dev/api/internal/testenv"
)

type seekable struct{ *bytes.Reader }

func (seekable) Close() error { return nil }

// memoryStore faz o papel do R2.
type memoryStore struct {
	sync.Mutex
	files map[string][]byte
}

func (s *memoryStore) Put(_ context.Context, name string, data []byte) error {
	s.Lock()
	defer s.Unlock()
	s.files[name] = data
	return nil
}

func (s *memoryStore) Get(_ context.Context, name string) (io.ReadCloser, int64, error) {
	s.Lock()
	defer s.Unlock()
	data, ok := s.files[name]
	if !ok {
		return nil, 0, media.ErrNotFound
	}
	return seekable{bytes.NewReader(data)}, int64(len(data)), nil
}

func (s *memoryStore) Delete(_ context.Context, name string) error {
	s.Lock()
	defer s.Unlock()
	delete(s.files, name)
	return nil
}

func useMemoryStore(t *testing.T) *memoryStore {
	store := &memoryStore{files: map[string][]byte{}}
	previous := media.Default
	media.Default = store
	t.Cleanup(func() { media.Default = previous })
	return store
}

func testImage(w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, color.NRGBA{uint8(x), uint8(y), 128, 255})
		}
	}
	return img
}

func pngBytes(t *testing.T, w, h int) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, testImage(w, h)); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func (e env) dimensions(store *memoryStore, name string, w, h int) {
	e.Helper()
	config, err := avif.DecodeConfig(bytes.NewReader(store.files[name]))
	if err != nil || config.Width != w || config.Height != h {
		e.Errorf("%s: %dx%d (esperado %dx%d): %v", name, config.Width, config.Height, w, h, err)
	}
}

func TestAvatarsAndBanners(t *testing.T) {
	w := newWorld(t)
	store := useMemoryStore(t)

	key := w.want(200, 0, "PUT", "/user/profile/avatar", w.owner.Token, pngBytes(t, 300, 200)).Str("avatar")
	for name, size := range map[string]int{"64": 64, "128": 128, "256": 256, "1024": 1024} {
		w.dimensions(store, media.FileName("avatar/"+key, name+".avif"), size, size)
	}
	if got := w.want(200, 0, "GET", "/user/me", w.owner.Token, nil).Str("avatar"); got != key {
		t.Error("avatar em /user/me:", got)
	}
	banner := w.want(200, 0, "PUT", "/user/profile/banner", w.owner.Token, pngBytes(t, 900, 300)).Str("banner")
	w.dimensions(store, media.FileName("banner/"+banner, "full.avif"), 900, 300)

	icon := w.want(200, 0, "PUT", "/communities/com/avatar", w.owner.Token, pngBytes(t, 64, 64)).Str("avatar")
	cover := w.want(200, 0, "PUT", "/communities/com/banner", w.owner.Token, pngBytes(t, 90, 30)).Str("banner")
	got := w.want(200, 0, "GET", "/communities/com", "", nil)
	if got.Str("avatar") != icon || got.Str("banner") != cover {
		t.Error(string(got.Raw))
	}
	w.want(403, 0, "PUT", "/communities/com/avatar", w.member.Token, pngBytes(t, 8, 8))
	w.want(404, 0, "PUT", "/communities/nada/avatar", w.owner.Token, pngBytes(t, 8, 8))
	w.want(401, 1, "PUT", "/user/profile/avatar", "", pngBytes(t, 8, 8))
	w.want(400, 1001, "PUT", "/user/profile/avatar", w.owner.Token, []byte("<svg/>"))
	w.want(413, 1002, "PUT", "/user/profile/avatar", w.owner.Token, make([]byte, 10<<20+1))

	// A rota de entrega fica fora de /v1.
	for path, status := range map[string]int{
		"/api/media/" + key + "/64.avif": 200, "/api/media/" + key + "/65.avif": 404, "/api/media/x/64.avif": 404,
	} {
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != status {
			t.Error(path, rec.Code)
		}
	}
	covered.Store("GET /api/media/:key/:file", true)

	// Trocar o avatar deixa o anterior órfão.
	next := w.want(200, 0, "PUT", "/user/profile/avatar", w.owner.Token, pngBytes(t, 8, 8)).Str("avatar")
	w.ok(w.db.Exec("UPDATE media SET created_at = now() - interval '1 hour'").Error)
	w.ok(db_helpers.PurgeOrphanMedia(media.Remove, w.db))
	if store.files[media.FileName("avatar/"+key, "64.avif")] != nil || store.files[media.FileName("avatar/"+next, "64.avif")] == nil ||
		store.files[media.FileName("banner/"+banner, "full.avif")] == nil || store.files[media.FileName("community-avatar/"+icon, "64.avif")] == nil {
		t.Error("limpeza errada")
	}
}

func TestPostImages(t *testing.T) {
	e := setup(t)
	store := useMemoryStore(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	upload := func(token string) string {
		t.Helper()
		return e.want(201, 0, "POST", "/media", token, pngBytes(t, 20, 10)).Str("id")
	}
	images := func(ids ...string) M { return M{"data": []M{{"type": "IMAGE", "pid": ids}}} }

	one, two := upload(a.Token), upload(a.Token)
	e.dimensions(store, media.FileName("posts/pending/"+one, "full.avif"), 20, 10)
	e.want(400, 1005, "POST", "/posts", b.Token, images(one))
	e.want(400, 1005, "POST", "/posts", a.Token, images(one, one))
	e.want(400, 1001, "POST", "/posts", a.Token, images("1", "2", "3", "4", "5"))
	res := e.want(201, 0, "POST", "/posts", a.Token, images(one, two))
	if field(res.JSON, "post.fragments.0.images.1.id") != two || str(field(res.JSON, "post.fragments.0.images.0.width")) != "20" {
		t.Error(string(res.Raw))
	}
	post := str(field(res.JSON, "post.id"))
	e.want(400, 1005, "POST", "/posts", a.Token, images(one))

	// Editar mantém a imagem que continua e libera a que saiu.
	e.want(200, 0, "PATCH", "/posts/"+post, a.Token, images(two))
	e.ok(e.db.Exec("UPDATE media SET created_at = now() - interval '1 hour'").Error)
	e.ok(db_helpers.PurgeOrphanMedia(media.Remove, e.db))
	if len(store.files) != 1 || store.files[media.FileName("posts/"+post+"/"+two, "full.avif")] == nil {
		t.Error("arquivos:", len(store.files))
	}

	e.want(201, 0, "POST", "/posts/"+post+"/quote", b.Token, images(upload(b.Token)))

	// Cota de 1,5 GiB por dia.
	e.ok(e.db.Model(&tables.Media{}).Where("key = ?", two).Update("created_at", e.db.NowFunc()).Update("size", db_helpers.DailyUploadLimit).Error)
	e.want(403, 1003, "POST", "/media", a.Token, pngBytes(t, 4, 4))
	e.want(400, 1006, "PATCH", "/posts/"+post, a.Token, images(two))
}

// A orientação do EXIF é aplicada antes de descartar os metadados.
func TestConvertOrientation(t *testing.T) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, testImage(40, 20), nil); err != nil {
		t.Fatal(err)
	}
	exif := []byte("Exif\x00\x00II*\x00\x08\x00\x00\x00\x01\x00\x12\x01\x03\x00\x01\x00\x00\x00\x06\x00\x00\x00\x00\x00\x00\x00")
	head := binary.BigEndian.AppendUint16([]byte{0xFF, 0xD8, 0xFF, 0xE1}, uint16(len(exif)+2))
	data := append(append(head, exif...), buf.Bytes()[2:]...)
	out, err := media.Convert(context.Background(), data, false)
	if err != nil || out.Width != 20 || out.Height != 40 {
		t.Fatal(out, err)
	}
}

func gifBytes(t *testing.T) []byte {
	frame := image.NewPaletted(image.Rect(0, 0, 8, 6), color.Palette{color.Black, color.White})
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, &gif.GIF{Image: []*image.Paletted{frame, frame}, Delay: []int{5, 5}}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// videoBytes gera um MP4 com localização nos metadados.
func videoBytes(t *testing.T, codec string, audio bool) []byte {
	if media.FFmpegError() != nil {
		t.Skip("sem ffmpeg")
	}
	out := filepath.Join(t.TempDir(), "v.mp4")
	args := []string{"-v", "error", "-f", "lavfi", "-i", "testsrc=size=64x48:duration=1:rate=5"}
	if audio {
		args = append(args, "-f", "lavfi", "-i", "sine=duration=1", "-c:a", "aac")
	}
	cmd := exec.Command("ffmpeg", append(args, "-c:v", codec, "-pix_fmt", "yuv420p", "-metadata", "location=+10.0000+020.0000/", out)...)
	if message, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(string(message))
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestPostFiles(t *testing.T) {
	e := setup(t)
	store := useMemoryStore(t)
	a := testenv.NewAccount(t, e.db, "ana")
	fragment := func(kind, id string) M { return M{"data": []M{{"type": kind, "pid": []string{id}}}} }

	res := e.want(201, 0, "POST", "/media", a.Token, gifBytes(t))
	animated := res.Str("id")
	saved, err := gif.DecodeAll(bytes.NewReader(store.files["posts/pending/"+animated+"/full.gif"]))
	if err != nil || len(saved.Image) != 2 || res.Obj()["animated"] != true {
		t.Fatal("o GIF perdeu a animação", err)
	}

	code := e.want(201, 0, "POST", "/media/file?name=..%2F..%2Fmain.go", a.Token, []byte("package main\n")).Str("id")
	e.want(400, 5, "POST", "/media/file", a.Token, []byte("x"))
	e.want(400, 1001, "POST", "/media/file?name=a.bin", a.Token, []byte{0, 1, 2})
	e.want(413, 1002, "POST", "/media/file?name=a.txt", a.Token, make([]byte, 1<<20+1))

	video := videoBytes(t, "libx264", true)
	clip := e.want(201, 0, "POST", "/media/video", a.Token, video).Str("id")
	if stored := store.files["posts/pending/"+clip+"/full.mp4"]; len(stored) == 0 || bytes.Contains(stored, []byte("+020.0000")) {
		t.Error("vídeo sem gravar ou com a localização")
	}
	e.want(400, 1001, "POST", "/media/video", a.Token, []byte("#EXTM3U\nfile:///etc/passwd\n"))
	e.want(400, 1001, "POST", "/media/video", a.Token, videoBytes(t, "mpeg4", true))

	res = e.want(201, 0, "POST", "/media/video", a.Token, videoBytes(t, "libx264", false))
	silent := res.Str("id")
	if res.Obj()["animated"] != true || res.Obj()["format"] != "mp4" {
		t.Fatal("vídeo sem áudio devia ser animado", string(res.Raw))
	}
	res = e.want(201, 0, "POST", "/posts", a.Token, fragment("VIDEO", silent))
	if field(res.JSON, "post.fragments.0.attachment.animated") != true {
		t.Error(string(res.Raw))
	}

	// Cada tipo de fragmento só aceita o seu tipo de arquivo.
	e.want(400, 1005, "POST", "/posts", a.Token, fragment("VIDEO", code))
	e.want(400, 1005, "POST", "/posts", a.Token, fragment("FILE", animated))
	res = e.want(201, 0, "POST", "/posts", a.Token, M{"data": []M{
		{"type": "IMAGE", "pid": []string{animated}}, {"type": "VIDEO", "pid": []string{clip}}, {"type": "FILE", "pid": []string{code}},
	}})
	if field(res.JSON, "post.fragments.0.images.0.animated") != true || field(res.JSON, "post.fragments.1.attachment.format") != "mp4" ||
		field(res.JSON, "post.fragments.2.attachment.name") != "main.go" {
		t.Error(string(res.Raw))
	}
	// Ao publicar, os arquivos saem da pasta provisória para a da postagem.
	post := str(field(res.JSON, "post.id"))
	for _, name := range []string{animated + "/full.gif", clip + "/full.mp4", code + "/full.txt"} {
		if store.files["posts/"+post+"/"+name] == nil || store.files["posts/pending/"+name] != nil {
			t.Error("arquivo não movido:", name)
		}
	}
	e.ok(e.db.Exec("UPDATE media SET created_at = now() - interval '2 days'").Error)
	e.ok(db_helpers.PurgeOrphanMedia(media.Remove, e.db))
	if len(store.files) != 4 {
		t.Error("a limpeza apagou arquivos em uso:", len(store.files))
	}

	get := func(path, rangeHeader string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", path, nil)
		if rangeHeader != "" {
			req.Header.Set("Range", rangeHeader)
		}
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		return rec
	}
	if rec := get("/api/media/"+clip+"/full.mp4", "bytes=0-9"); rec.Code != 206 || rec.Body.Len() != 10 {
		t.Error("trecho:", rec.Code, rec.Body.Len())
	}
	if rec := get("/api/media/"+code+"/full.txt", ""); rec.Header().Get("Content-Type") != "text/plain; charset=utf-8" || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Error(rec.Header())
	}
}
