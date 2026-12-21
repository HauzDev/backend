package shared

import (
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/extra/media"
)

const (
	MaxAvatarBytes = 10 << 20
	MaxBannerBytes = 25 << 20
	// Uma imagem, GIF ou vídeo pode usar o limite da postagem inteira.
	MaxPostMediaBytes = db_helpers.MaxPostMediaBytes
	MaxCodeBytes      = 1 << 20

	InvalidFileCode      = 1001
	FileTooLargeCode     = 1002
	DailyUploadLimitCode = 1003
)

// ReadImage lê o corpo (o próprio arquivo) até max bytes e confere a cota diária da conta.
func ReadUpload(c *gin.Context, userID uint64, max int64) ([]byte, error) {
	// Os prazos do servidor são curtos para um envio grande seguido da conversão.
	control := http.NewResponseController(c.Writer)
	_ = control.SetReadDeadline(time.Now().Add(10 * time.Minute))
	_ = control.SetWriteDeadline(time.Now().Add(15 * time.Minute))

	used, err := db_helpers.UploadedToday(userID, db.GetReadDB())
	if err != nil {
		return nil, err
	}
	if used >= db_helpers.DailyUploadLimit || used+c.Request.ContentLength > db_helpers.DailyUploadLimit {
		return nil, Err(http.StatusForbidden, DailyUploadLimitCode)
	}
	if c.Request.ContentLength > max {
		return nil, Err(http.StatusRequestEntityTooLarge, FileTooLargeCode)
	}
	data, err := io.ReadAll(io.LimitReader(c.Request.Body, max+1))
	if int64(len(data)) > max {
		return nil, Err(http.StatusRequestEntityTooLarge, FileTooLargeCode)
	}
	if err != nil || len(data) == 0 {
		return nil, Err(http.StatusBadRequest, api_errors.MissingArgs)
	}
	return data, nil
}

// SaveImage converte a imagem e a guarda. Numa postagem, um GIF mantém a animação.
func SaveImage(c *gin.Context, userID uint64, kind string, data []byte, apply func(key string, tx *gorm.DB) error) (*_db.Media, error) {
	var converted *media.Converted
	var err error
	if kind == db_helpers.MediaPost && media.IsGIF(data) {
		converted, err = media.GIF(c.Request.Context(), data)
	} else {
		square := kind == db_helpers.MediaAvatar || kind == db_helpers.MediaCommunityAvatar
		converted, err = media.Convert(c.Request.Context(), data, square)
	}
	if err != nil {
		return nil, convertErr(err)
	}
	return SaveMedia(c, &_db.Media{UserID: userID, Kind: kind, Size: int64(len(data))}, converted, apply)
}

func convertErr(err error) error {
	if errors.Is(err, media.ErrInvalidFile) {
		return Err(http.StatusBadRequest, InvalidFileCode)
	}
	return err
}

// SaveVideo valida o vídeo, tira os metadados e o guarda para uma postagem.
func SaveVideo(c *gin.Context, userID uint64, data []byte) (*_db.Media, error) {
	converted, err := media.Video(c.Request.Context(), data)
	if err != nil {
		return nil, convertErr(err)
	}
	return SaveMedia(c, &_db.Media{UserID: userID, Kind: db_helpers.MediaPost, Size: int64(len(data))}, converted, nil)
}

// SaveCode guarda um arquivo de código para uma postagem.
func SaveCode(c *gin.Context, userID uint64, name string, data []byte) (*_db.Media, error) {
	converted, err := media.Code(data)
	if err != nil {
		return nil, convertErr(err)
	}
	return SaveMedia(c, &_db.Media{UserID: userID, Kind: db_helpers.MediaPost, Size: int64(len(data)), Name: name}, converted, nil)
}

// SaveMedia grava os arquivos e registra o envio. apply roda na mesma transação e liga o arquivo a
// quem vai usá-lo. Se algo falhar, os arquivos são apagados.
func SaveMedia(c *gin.Context, row *_db.Media, converted *media.Converted, apply func(key string, tx *gorm.DB) error) (*_db.Media, error) {
	// A chave é o que protege o arquivo: quem tem o endereço o vê.
	key, err := extra.GenString(32)
	if err != nil {
		return nil, err
	}
	row.Key, row.Format, row.Animated, row.Width, row.Height = key, converted.Format, converted.Animated, converted.Width, converted.Height
	row.Path = db_helpers.NewMediaDir(row.Kind, key)
	err = func() error {
		for name, file := range converted.Files {
			if err := media.Default.Put(c.Request.Context(), media.FileName(row.Path, name), file); err != nil {
				return err
			}
		}
		return db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
			if err := db_helpers.CreateMedia(row, tx); err != nil {
				if errors.Is(err, db_helpers.ErrDailyUploadLimit) {
					return Err(http.StatusForbidden, DailyUploadLimitCode)
				}
				return err
			}
			if apply == nil {
				return nil
			}
			return apply(key, tx)
		})
	}()
	if err != nil {
		if cleanup := media.Remove(row.Path); cleanup != nil {
			log.Println("mídia: falha ao apagar envio recusado:", cleanup)
		}
		return nil, err
	}
	return row, nil
}
