package media

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"strconv"

	"github.com/gen2brain/avif"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// AvatarSizes: pequeno, médio, maior e gigante.
var AvatarSizes = []int{64, 128, 256, 1024}

// Full é o nome da variante única de banners e imagens de postagem.
const Full = "full"

// maxPixels limita a memória gasta para abrir uma imagem (um PNG pequeno pode declarar bilhões).
const maxPixels = 50_000_000

var ErrInvalidFile = errors.New("arquivo inválido ou em formato não suportado")

// slots limita as conversões simultâneas, que usam muita CPU e memória.
var slots = make(chan struct{}, 2)

// Converted é o que será gravado: nome do arquivo ("64.avif", "full.gif"...) -> conteúdo.
type Converted struct {
	Files         map[string][]byte
	Format        string // extensão da variante principal
	Animated      bool   // GIF, ou vídeo sem áudio
	Width, Height int    // da maior variante
}

// Convert aceita PNG, JPEG, GIF (só o primeiro quadro; ver GIF para manter a animação), WebP e AVIF. Com square, recorta o centro e
// gera AvatarSizes; sem, mantém a resolução. Os metadados (EXIF, GPS) não são copiados.
func Convert(ctx context.Context, data []byte, square bool) (*Converted, error) {
	select {
	case slots <- struct{}{}:
		defer func() { <-slots }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width < 1 || config.Height < 1 || config.Width > maxPixels/config.Height {
		return nil, ErrInvalidFile
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrInvalidFile
	}
	if format == "jpeg" {
		src = orient(src, exifOrientation(data))
	}
	out := &Converted{Files: map[string][]byte{}, Format: "avif"}
	encode := func(name string, img image.Image) error {
		var buf bytes.Buffer
		if err := avif.Encode(&buf, img, avif.Options{Quality: 65, QualityAlpha: 70, Speed: 8}); err != nil {
			return err
		}
		out.Files[name+".avif"] = buf.Bytes()
		return nil
	}
	bounds := src.Bounds()
	if !square {
		out.Width, out.Height = bounds.Dx(), bounds.Dy()
		return out, encode(Full, src)
	}
	side := min(bounds.Dx(), bounds.Dy())
	corner := image.Pt(bounds.Min.X+(bounds.Dx()-side)/2, bounds.Min.Y+(bounds.Dy()-side)/2)
	crop := image.Rectangle{Min: corner, Max: corner.Add(image.Pt(side, side))}
	for _, size := range AvatarSizes {
		dst := image.NewNRGBA(image.Rect(0, 0, size, size))
		draw.CatmullRom.Scale(dst, dst.Bounds(), src, crop, draw.Src, nil)
		if err := encode(strconv.Itoa(size), dst); err != nil {
			return nil, err
		}
		out.Width, out.Height = size, size
	}
	return out, nil
}

// exifOrientation lê a orientação (1 a 8) do EXIF de um JPEG; 1 se não houver.
func exifOrientation(data []byte) int {
	for i := 2; i+4 <= len(data) && data[i] == 0xFF; {
		marker, length := data[i+1], int(binary.BigEndian.Uint16(data[i+2:]))
		if marker == 0xDA || length < 2 || i+2+length > len(data) {
			break
		}
		segment := data[i+4 : i+2+length]
		i += 2 + length
		if marker != 0xE1 || !bytes.HasPrefix(segment, []byte("Exif\x00\x00")) || len(segment) < 14 {
			continue
		}
		tiff := segment[6:]
		var order binary.ByteOrder = binary.BigEndian
		if tiff[0] == 'I' {
			order = binary.LittleEndian
		}
		offset := int(order.Uint32(tiff[4:]))
		if offset < 0 || offset+2 > len(tiff) {
			break
		}
		for n, entry := int(order.Uint16(tiff[offset:])), offset+2; n > 0 && entry+12 <= len(tiff); n, entry = n-1, entry+12 {
			if order.Uint16(tiff[entry:]) == 0x0112 {
				if v := int(order.Uint16(tiff[entry+8:])); v >= 1 && v <= 8 {
					return v
				}
			}
		}
		break
	}
	return 1
}

// orient aplica a orientação do EXIF, já que ele não vai para o arquivo final.
func orient(src image.Image, orientation int) image.Image {
	if orientation == 1 {
		return src
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dw, dh := w, h
	if orientation >= 5 {
		dw, dh = h, w
	}
	dst := image.NewNRGBA(image.Rect(0, 0, dw, dh))
	for y := range h {
		for x := range w {
			var dx, dy int
			switch orientation {
			case 2:
				dx, dy = w-1-x, y
			case 3:
				dx, dy = w-1-x, h-1-y
			case 4:
				dx, dy = x, h-1-y
			case 5:
				dx, dy = y, x
			case 6:
				dx, dy = h-1-y, x
			case 7:
				dx, dy = h-1-y, w-1-x
			case 8:
				dx, dy = y, w-1-x
			}
			dst.Set(dx, dy, src.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}
