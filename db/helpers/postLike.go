package db_helpers

import (
	"errors"

	"gorm.io/gorm"

	. "hauz.dev/api/db/enums"
	. "hauz.dev/api/db/tables"
)

func GetPostLikeByProfileAndPost(profile *Profile, post *Post, data *gorm.DB) (*PostLike, error) {
	if profile == nil || profile.ID == 0 || post == nil || post.ID == 0 {
		return nil, errors.New("Perfil ou Post inválido")
	}
	var db = getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}

	var like PostLike
	err := db.Where("profile_id = ? AND post_id = ?", profile.ID, post.ID).First(&like).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &like, nil
}

func CreatePostLike(profile *Profile, post *Post, likeType PostLikeType, data *gorm.DB) (*PostLike, error) {
	if profile == nil || profile.ID == 0 || post == nil || post.ID == 0 {
		return nil, errors.New("Perfil ou Post inválido")
	}
	if likeType != PostLikeTypeLike && likeType != PostLikeTypeDislike {
		return nil, errors.New("Tipo de like inválido")
	}
	var db = getWriteDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}

	like := PostLike{
		ProfileID: profile.ID,
		PostID:    post.ID,
		Type:      likeType,
	}

	err := db.Create(&like).Error
	if err != nil {
		return nil, err
	}
	return &like, nil
}

func ModifyPostLike(user *Profile, post *Post, newType PostLikeType, data *gorm.DB) (*PostLike, error) {
	if user == nil || user.ID == 0 || post == nil || post.ID == 0 {
		return nil, errors.New("Perfil ou Post inválido")
	}
	if newType != PostLikeTypeLike && newType != PostLikeTypeDislike {
		return nil, errors.New("Tipo de like inválido")
	}
	var db = getWriteDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}

	existingLike, err := GetPostLikeByProfileAndPost(user, post, db)
	if err != nil {
		return nil, err
	}
	if existingLike == nil {
		return nil, errors.New("Like não encontrado para modificar")
	}

	existingLike.Type = newType
	err = db.Save(existingLike).Error
	if err != nil {
		return nil, err
	}
	return existingLike, nil
}

func DeletePostLike(profile *Profile, post *Post, data *gorm.DB) error {
	if profile == nil || profile.ID == 0 || post == nil || post.ID == 0 {
		return errors.New("Perfil ou Post inválido")
	}
	var db = getWriteDB(data)
	if db == nil {
		return errors.New("DB não disponível")
	}

	existingLike, err := GetPostLikeByProfileAndPost(profile, post, db)
	if err != nil {
		return err
	}
	if existingLike == nil {
		return errors.New("Like não encontrado para deletar")
	}

	err = db.Delete(existingLike).Error
	if err != nil {
		return err
	}
	return nil
}
