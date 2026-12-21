package posts_common

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	. "hauz.dev/api/db/enums"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra"
)

const (
	MaxPollDurationMinutes = 50400 // 35 dias
	MaxImagePIDs           = 4     // por fragmento IMAGE
	MaxImages              = db_helpers.MaxPostImages
	MaxPollOptions         = 10
	MaxFragments           = 20
	MaxPollOptionSize      = 200
	MaxThreadReplies       = 10
)

type PostFragment struct {
	Type    PostFragmentType `json:"type" binding:"required"`
	Content string           `json:"content"`
	Title   string           `json:"title"`
	Options []string         `json:"options"`
	EndsAt  uint64           `json:"ends_at"`
	PID     []string         `json:"pid"`
}

type PostBody struct {
	Type      PostType       `json:"type"`
	Title     *string        `json:"title"`
	Data      []PostFragment `json:"data" binding:"required"`
	ParentID  *uint64        `json:"parent_id"`
	Community *string        `json:"community"`
	ChannelID *uint64        `json:"channel_id"`
	// Replies: comentários do próprio autor publicados junto, cada um respondendo ao anterior.
	Replies []PostReply `json:"replies"`
	extra.OptionalOrg
}

type PostReply struct {
	Data []PostFragment `json:"data"`
}

func (p PostBody) Validate() error {
	if len(p.Data) == 0 {
		return errors.New("data deve conter ao menos um fragmento")
	}
	if len(p.Data) > MaxFragments {
		return fmt.Errorf("data não pode ter mais de %d fragmentos", MaxFragments)
	}
	if p.Title != nil && utf8.RuneCountInString(*p.Title) > MaxPostTitleSize {
		return fmt.Errorf("title pode ter até %d caracteres", MaxPostTitleSize)
	}
	images := 0
	for i, f := range p.Data {
		if strings.EqualFold(string(f.Type), string(db_enums.PostFragmentImage)) {
			images += len(f.PID)
		}
		// Aceita "text", mas grava "TEXT": os limites e as enquetes comparam o tipo exato.
		f.Type = db_enums.PostFragmentType(strings.ToUpper(string(f.Type)))
		p.Data[i].Type = f.Type
		if err := f.Validate(); err != nil {
			return err
		}
	}
	if images > MaxImages {
		return fmt.Errorf("uma postagem pode ter até %d imagens", MaxImages)
	}

	return nil
}

// ValidateReplies aplica a cada comentário da sequência as regras do conteúdo da postagem.
func (p PostBody) ValidateReplies() error {
	if len(p.Replies) > MaxThreadReplies {
		return fmt.Errorf("replies não pode ter mais de %d itens", MaxThreadReplies)
	}
	for _, reply := range p.Replies {
		if err := (PostBody{Data: reply.Data}).Validate(); err != nil {
			return err
		}
	}
	return nil
}

func (f PostFragment) Validate() error {
	switch f.Type {
	case PostFragmentText:
		f.Content = strings.TrimSpace(f.Content)
		if strings.TrimSpace(f.Content) == "" {
			return errors.New("content é obrigatório para fragmento TEXT")
		}
		if f.Title != "" || len(f.Options) > 0 || f.EndsAt != 0 || len(f.PID) > 0 {
			return errors.New("fragmento TEXT não deve conter campos de IMAGE ou POLL")
		}

	case PostFragmentImage:
		if len(f.PID) == 0 {
			return errors.New("pid é obrigatório para fragmento IMAGE")
		}
		if len(f.PID) > MaxImagePIDs {
			return fmt.Errorf("pid não pode ter mais de %d itens", MaxImagePIDs)
		}
		if f.Content != "" || f.Title != "" || len(f.Options) > 0 || f.EndsAt != 0 {
			return errors.New("fragmento IMAGE não deve conter campos de TEXT ou POLL")
		}

	case PostFragmentVideo, PostFragmentFile:
		if len(f.PID) != 1 {
			return fmt.Errorf("fragmento %s leva exatamente um pid", f.Type)
		}
		if f.Content != "" || f.Title != "" || len(f.Options) > 0 || f.EndsAt != 0 {
			return errors.New("fragmento de arquivo não deve conter campos de TEXT ou POLL")
		}

	case PostFragmentPoll:
		if strings.TrimSpace(f.Title) == "" {
			return errors.New("title é obrigatório para fragmento POLL")
		}
		if len(f.Options) < 2 {
			return errors.New("options deve ter ao menos 2 opções para POLL")
		}
		if len(f.Options) > MaxPollOptions {
			return fmt.Errorf("options não pode ter mais de %d opções", MaxPollOptions)
		}
		if f.EndsAt <= 0 || f.EndsAt > MaxPollDurationMinutes {
			return fmt.Errorf("ends_at deve estar entre 1 e %d minutos", MaxPollDurationMinutes)
		}
		if utf8.RuneCountInString(f.Title) > MaxPostTitleSize {
			return fmt.Errorf("title pode ter até %d caracteres", MaxPostTitleSize)
		}
		for _, o := range f.Options {
			if strings.TrimSpace(o) == "" || utf8.RuneCountInString(o) > MaxPollOptionSize {
				return fmt.Errorf("cada opção precisa ter de 1 a %d caracteres", MaxPollOptionSize)
			}
		}
		if f.Content != "" || len(f.PID) > 0 {
			return errors.New("fragmento POLL não deve conter content ou pid")
		}

	default:
		return fmt.Errorf("tipo de fragmento inválido: %s", f.Type)
	}

	return nil
}

// Tamanho máximo do título de uma postagem.
const MaxPostTitleSize = 300
