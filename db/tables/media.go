package db_tables

import "time"

// Media é um arquivo enviado (imagem, GIF, vídeo ou código). Fica no R2, em "<path>/<arquivo>". A linha não é
// apagada com o dono: ela conta na cota diária e permite à limpeza achar os arquivos órfãos.
type Media struct {
	Key    string `gorm:"primaryKey;type:varchar"`
	UserID uint64 `gorm:"not null;index:idx_media_user,priority:1"` // quem enviou
	Kind   string `gorm:"type:varchar;not null"`
	Size   int64  `gorm:"not null"`                             // bytes do arquivo enviado
	Format string `gorm:"type:varchar;not null;default:'avif'"` // extensão do que foi gravado
	Name   string `gorm:"type:varchar;not null;default:''"`     // nome original (arquivos de código)
	// GIF, ou vídeo sem áudio (exibido como GIF).
	Animated bool `gorm:"not null;default:false"`
	Width    int  `gorm:"not null"`
	Height   int  `gorm:"not null"`
	// Só POST: a postagem que usa a imagem.
	PostID    *uint64   `gorm:"index:idx_media_post"`
	Purged    bool      `gorm:"not null;default:false"` // arquivos já apagados
	CreatedAt time.Time `gorm:"not null;index:idx_media_user,priority:2"`
	// Pasta dos arquivos no R2. Vazia nos envios antigos, que ficam na pasta com o nome da chave.
	Path string `gorm:"type:varchar;not null;default:''"`
}

// Dir é a pasta dos arquivos do envio.
func (m Media) Dir() string {
	if m.Path == "" {
		return m.Key
	}
	return m.Path
}

// FragmentImage é uma imagem de um fragmento IMAGE.
type FragmentImage struct {
	ID       string `json:"id"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Animated bool   `json:"animated,omitempty"` // GIF
}

// FragmentAttachment é o vídeo de um fragmento VIDEO ou o arquivo de um fragmento FILE.
type FragmentAttachment struct {
	ID     string `json:"id"`
	Format string `json:"format"` // mp4, webm ou txt
	Size   int64  `json:"size"`
	Name   string `json:"name,omitempty"`
	// Vídeo sem áudio: exibido como GIF (em loop, sem controles).
	Animated bool `json:"animated,omitempty"`
	Width    int  `json:"width,omitempty"`
	Height   int  `json:"height,omitempty"`
}
