package media

import (
	"bytes"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Code aceita um arquivo de texto em UTF-8, de qualquer linguagem. Ele é sempre entregue como
// text/plain, então HTML ou SVG enviados aqui não são executados.
func Code(data []byte) (*Converted, error) {
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return nil, ErrInvalidFile
	}
	return &Converted{Files: map[string][]byte{"full.txt": data}, Format: "txt"}, nil
}

// CleanName reduz o nome enviado ao do arquivo, sem caminho nem caracteres de controle ou de direção
// (que disfarçam a extensão).
func CleanName(name string) string {
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == utf8.RuneError {
			return -1
		}
		return r
	}, name))
	if runes := []rune(name); len(runes) > 120 {
		name = string(runes[len(runes)-120:])
	}
	return name
}
