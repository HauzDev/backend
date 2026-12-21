package media

import (
	"bytes"
	"context"
	"encoding/binary"
	"image/gif"
)

// maxGIFPixels limita a soma dos quadros: abrir um GIF gasta um byte por pixel de cada um.
const maxGIFPixels = 300_000_000

// IsGIF diz se o arquivo é um GIF.
func IsGIF(data []byte) bool {
	return bytes.HasPrefix(data, []byte("GIF87a")) || bytes.HasPrefix(data, []byte("GIF89a"))
}

// GIF regrava um GIF mantendo a animação e descartando comentários e metadados.
func GIF(ctx context.Context, data []byte) (*Converted, error) {
	select {
	case slots <- struct{}{}:
		defer func() { <-slots }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if !IsGIF(data) || !gifFits(data) {
		return nil, ErrInvalidFile
	}
	decoded, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil {
		return nil, ErrInvalidFile
	}
	var out bytes.Buffer
	if err := gif.EncodeAll(&out, decoded); err != nil {
		return nil, ErrInvalidFile
	}
	return &Converted{Files: map[string][]byte{"full.gif": out.Bytes()}, Format: "gif", Animated: true, Width: decoded.Config.Width, Height: decoded.Config.Height}, nil
}

// gifFits percorre os blocos, sem descomprimir, somando o tamanho dos quadros.
func gifFits(data []byte) bool {
	// table: bytes da tabela de cores anunciada por um campo de flags.
	table := func(flags byte) int {
		if flags&0x80 == 0 {
			return 0
		}
		return 3 << (flags&7 + 1)
	}
	// skip pula uma sequência de sub-blocos, terminada por um de tamanho zero.
	skip := func(i int) int {
		for i < len(data) && data[i] != 0 {
			i += int(data[i]) + 1
		}
		return i + 1
	}
	if len(data) < 13 {
		return false
	}
	total := 0
	for i := 13 + table(data[10]); i < len(data); {
		switch data[i] {
		case 0x3B: // fim
			return total > 0
		case 0x21: // extensão
			i = skip(i + 2)
		case 0x2C: // quadro
			if i+10 > len(data) {
				return false
			}
			total += int(binary.LittleEndian.Uint16(data[i+5:])) * int(binary.LittleEndian.Uint16(data[i+7:]))
			if total > maxGIFPixels {
				return false
			}
			i = skip(i + 10 + table(data[i+9]) + 1)
		default:
			return false
		}
	}
	return false
}
