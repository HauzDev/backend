package db_helpers

import (
	"errors"
	"log"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

const (
	MediaAvatar          = "AVATAR"
	MediaBanner          = "BANNER"
	MediaCommunityAvatar = "COMMUNITY_AVATAR"
	MediaCommunityBanner = "COMMUNITY_BANNER"
	MediaPost            = "POST"

	// DailyUploadLimit é o quanto uma conta envia em 24 horas.
	DailyUploadLimit  = 1536 << 20
	MaxPostImages     = 20
	MaxPostMediaBytes = 100 << 20

	// Imagem enviada e não usada em postagem é apagada depois disto.
	unusedMediaTTL = 24 * time.Hour
)

var (
	ErrDailyUploadLimit = errors.New("cota diária de envio atingida")
	ErrInvalidMedia     = errors.New("arquivo inexistente ou já usado")
	ErrPostMediaTooBig  = errors.New("arquivos da postagem passam do limite")
)

// pendingPostDir guarda o que foi enviado e ainda não entrou numa postagem.
const pendingPostDir = "posts/pending/"

var mediaDirs = map[string]string{
	MediaAvatar:          "avatar/",
	MediaBanner:          "banner/",
	MediaCommunityAvatar: "community-avatar/",
	MediaCommunityBanner: "community-banner/",
	MediaPost:            pendingPostDir,
}

// NewMediaDir é a pasta de um envio novo. Não leva id nem nome de quem enviou.
func NewMediaDir(kind, key string) string { return mediaDirs[kind] + key }

// PostMediaDir é a pasta definitiva de um arquivo usado numa postagem.
func PostMediaDir(postID uint64, key string) string {
	return "posts/" + strconv.FormatUint(postID, 10) + "/" + key
}

// IsPendingMediaDir diz se os arquivos da pasta ainda vão ser movidos.
func IsPendingMediaDir(dir string) bool { return strings.HasPrefix(dir, pendingPostDir) }

// GetMedia devolve o envio da chave, ou nil se não existe.
func GetMedia(key string, tx *gorm.DB) (*_db.Media, error) {
	var list []_db.Media
	if err := getReadDB(tx).Where("key = ?", key).Limit(1).Find(&list).Error; err != nil || len(list) == 0 {
		return nil, err
	}
	return &list[0], nil
}

// ListPendingPostMedia lista os arquivos das postagens que ainda estão na pasta provisória.
func ListPendingPostMedia(postIDs []uint64, tx *gorm.DB) ([]_db.Media, error) {
	var list []_db.Media
	err := getWriteDB(tx).Where("post_id IN ? AND purged = false AND path LIKE ?", postIDs, pendingPostDir+"%").Find(&list).Error
	return list, err
}

// SetMediaPath grava a pasta nova de um envio.
func SetMediaPath(key, dir string, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.Media{}).Where("key = ?", key).Update("path", dir).Error
}

// UploadedToday soma os bytes que a conta enviou nas últimas 24 horas.
func UploadedToday(userID uint64, tx *gorm.DB) (int64, error) {
	var total int64
	err := getWriteDB(tx).Model(&_db.Media{}).Where("user_id = ? AND created_at > ?", userID, time.Now().Add(-24*time.Hour)).
		Select("COALESCE(SUM(size), 0)").Scan(&total).Error
	return total, err
}

// CreateMedia registra um envio, se couber na cota. Precisa de transação.
func CreateMedia(media *_db.Media, tx *gorm.DB) error {
	db := getWriteDB(tx)
	// A trava na conta impede que envios simultâneos passem juntos da cota.
	var id uint64
	if err := db.Raw("SELECT id FROM users WHERE id = ? FOR UPDATE", media.UserID).Scan(&id).Error; err != nil {
		return err
	}
	used, err := UploadedToday(media.UserID, db)
	if err != nil {
		return err
	}
	if used+media.Size > DailyUploadLimit {
		return ErrDailyUploadLimit
	}
	return db.Create(media).Error
}

// SetCommunityImage grava o avatar ou o banner; column é "avatar" ou "banner".
func SetCommunityImage(communityID uint64, column, key string, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.Community{}).Where("id = ?", communityID).Update(column, key).Error
}

// postFormats: o que cada tipo de fragmento aceita.
var postFormats = map[db_enums.PostFragmentType][]string{
	db_enums.PostFragmentImage: {"avif", "gif"},
	db_enums.PostFragmentVideo: {"mp4", "webm"},
	db_enums.PostFragmentFile:  {"txt"},
}

// ResolvePostMedia confere os arquivos dos fragmentos e preenche os dados deles. keys tem, para cada
// fragmento, as chaves pedidas. Vale arquivo enviado pela conta e ainda sem uso, ou já desta postagem
// (postID diferente de zero, na edição).
func ResolvePostMedia(userID, postID uint64, fragments []_db.PostFragment, keys [][]string, tx *gorm.DB) error {
	var images int
	var size int64
	seen := map[string]bool{}
	for i := range fragments {
		for _, key := range keys[i] {
			var media _db.Media
			err := getWriteDB(tx).Where("key = ? AND kind = ? AND format IN ? AND purged = false AND ((post_id IS NULL AND user_id = ?) OR post_id = ?)",
				key, MediaPost, postFormats[fragments[i].Type], userID, postID).Limit(1).Find(&media).Error
			if err != nil {
				return err
			}
			if media.Key == "" || seen[key] {
				return ErrInvalidMedia
			}
			seen[key] = true
			size += media.Size
			if fragments[i].Type == db_enums.PostFragmentImage {
				images++
				fragments[i].Images = append(fragments[i].Images, _db.FragmentImage{ID: key, Width: media.Width, Height: media.Height, Animated: media.Animated})
				continue
			}
			fragments[i].Attachment = &_db.FragmentAttachment{ID: key, Format: media.Format, Size: media.Size, Name: media.Name, Animated: media.Animated, Width: media.Width, Height: media.Height}
		}
	}
	if images > MaxPostImages || size > MaxPostMediaBytes {
		return ErrPostMediaTooBig
	}
	return nil
}

// AttachPostMedia marca os arquivos como usados pela postagem.
func AttachPostMedia(postID uint64, fragments []_db.PostFragment, tx *gorm.DB) error {
	for _, fragment := range fragments {
		var keys []string
		for _, image := range fragment.Images {
			keys = append(keys, image.ID)
		}
		if fragment.Attachment != nil {
			keys = append(keys, fragment.Attachment.ID)
		}
		for _, key := range keys {
			res := getWriteDB(tx).Model(&_db.Media{}).Where("key = ? AND (post_id IS NULL OR post_id = ?)", key, postID).Update("post_id", postID)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return ErrInvalidMedia
			}
		}
	}
	return nil
}

// orphanMedia: imagens que ninguém mais usa (trocadas, postagem editada ou apagada, conta excluída,
// envio abandonado).
const orphanMedia = `purged = false AND (
	(kind IN ('AVATAR', 'BANNER') AND NOT EXISTS (SELECT 1 FROM profiles p WHERE p.avatar = media.key OR p.banner = media.key))
	OR (kind IN ('COMMUNITY_AVATAR', 'COMMUNITY_BANNER') AND NOT EXISTS (SELECT 1 FROM communities c WHERE c.avatar = media.key OR c.banner = media.key))
	OR (kind = 'POST' AND post_id IS NULL AND created_at < ?)
	OR (kind = 'POST' AND post_id IS NOT NULL AND NOT EXISTS (
		SELECT 1 FROM post_fragments f WHERE f.post_id = media.post_id AND (f.images LIKE '%' || media.key || '%' OR f.attachment LIKE '%' || media.key || '%'))))`

// PurgeOrphanMedia apaga os arquivos órfãos, com remove, e marca as linhas.
func PurgeOrphanMedia(remove func(dir string) error, data *gorm.DB) error {
	var list []_db.Media
	// O intervalo evita apagar um envio cujo dono ainda está sendo gravado.
	err := getWriteDB(data).Where("created_at < ?", time.Now().Add(-time.Minute)).
		Where(orphanMedia, time.Now().Add(-unusedMediaTTL)).Limit(500).Find(&list).Error
	if err != nil {
		return err
	}
	for _, media := range list {
		if err := remove(media.Dir()); err != nil {
			return err
		}
		if err := getWriteDB(data).Model(&_db.Media{}).Where("key = ?", media.Key).Update("purged", true).Error; err != nil {
			return err
		}
	}
	return nil
}

// StartMediaPurgeJob roda PurgeOrphanMedia de hora em hora.
func StartMediaPurgeJob(remove func(dir string) error) {
	go func() {
		for {
			if err := PurgeOrphanMedia(remove, nil); err != nil {
				log.Println("mídia: falha ao apagar arquivos órfãos:", err)
			}
			time.Sleep(time.Hour)
		}
	}()
}
