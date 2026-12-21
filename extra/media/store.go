// Package media guarda e converte as imagens enviadas.
package media

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var ErrNotFound = errors.New("arquivo não encontrado")

// Store é onde os arquivos ficam. Os testes trocam Default por um em memória.
type Store interface {
	Put(ctx context.Context, name string, data []byte) error
	// Get devolve também o tamanho. O leitor deve permitir Seek, para pedidos de trechos (vídeo).
	Get(ctx context.Context, name string) (io.ReadCloser, int64, error)
	Delete(ctx context.Context, name string) error
}

// ContentTypes dos arquivos guardados, pela extensão. Código sai sempre como texto, nunca executável.
var ContentTypes = map[string]string{
	".avif": "image/avif", ".gif": "image/gif", ".mp4": "video/mp4", ".webm": "video/webm",
	".txt": "text/plain; charset=utf-8",
}

// CacheControl: o nome de um arquivo nunca é reaproveitado.
const CacheControl = "public, max-age=31536000, immutable"

var Default Store = &r2{}

type r2 struct {
	once   sync.Once
	client *minio.Client
	err    error
}

// ConfigError diz o que falta para usar o R2; nil se está tudo configurado.
func ConfigError() error {
	var missing []string
	for _, name := range []string{"R2_ACCOUNT_ID", "R2_ACCESS_KEY_ID", "R2_SECRET_ACCESS_KEY", "R2_BUCKET"} {
		if os.Getenv(name) == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return errors.New("faltam as variáveis " + strings.Join(missing, ", "))
	}
	return nil
}

func (s *r2) conn() (*minio.Client, error) {
	s.once.Do(func() {
		if s.err = ConfigError(); s.err != nil {
			return
		}
		s.client, s.err = minio.New(os.Getenv("R2_ACCOUNT_ID")+".r2.cloudflarestorage.com", &minio.Options{
			Creds:  credentials.NewStaticV4(os.Getenv("R2_ACCESS_KEY_ID"), os.Getenv("R2_SECRET_ACCESS_KEY"), ""),
			Secure: true,
			Region: "auto",
		})
	})
	return s.client, s.err
}

func (s *r2) Put(ctx context.Context, name string, data []byte) error {
	client, err := s.conn()
	if err != nil {
		return err
	}
	_, err = client.PutObject(ctx, os.Getenv("R2_BUCKET"), name, bytes.NewReader(data), int64(len(data)),
		minio.PutObjectOptions{ContentType: ContentTypes[path.Ext(name)], CacheControl: CacheControl})
	return err
}

func (s *r2) Get(ctx context.Context, name string) (io.ReadCloser, int64, error) {
	client, err := s.conn()
	if err != nil {
		return nil, 0, err
	}
	object, err := client.GetObject(ctx, os.Getenv("R2_BUCKET"), name, minio.GetObjectOptions{})
	if err != nil {
		return nil, 0, err
	}
	info, err := object.Stat()
	if err != nil {
		object.Close()
		if minio.ToErrorResponse(err).Code == "NoSuchKey" {
			return nil, 0, ErrNotFound
		}
		return nil, 0, err
	}
	return object, info.Size, nil
}

func (s *r2) Delete(ctx context.Context, name string) error {
	client, err := s.conn()
	if err != nil {
		return err
	}
	return client.RemoveObject(ctx, os.Getenv("R2_BUCKET"), name, minio.RemoveObjectOptions{})
}

// FileName é o nome de um arquivo no armazenamento; dir é a pasta do envio.
func FileName(dir, file string) string { return dir + "/" + file }

// Files são os nomes que um envio pode ter.
var Files = []string{"64.avif", "128.avif", "256.avif", "1024.avif", "full.avif", "full.gif", "full.mp4", "full.webm", "full.txt"}

// Remove apaga todos os arquivos de um envio (apagar o que não existe não é erro).
func Remove(dir string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for _, file := range Files {
		if err := Default.Delete(ctx, FileName(dir, file)); err != nil {
			return err
		}
	}
	return nil
}
