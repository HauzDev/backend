package db_tables

import (
	"time"

	. "hauz.dev/api/db/enums"
)

type Profile struct {
	HiddenTableID
	Name       *string `gorm:"type:varchar" json:"name,omitempty"`
	Username   string  `gorm:"uniqueIndex:idx_profile_username;not null;type:varchar" json:"username"`
	LcUsername string  `gorm:"uniqueIndex:idx_profile_username2;not null;type:varchar" json:"-"`
	Bio        string  `gorm:"type:text" json:"bio"`
	Pronoun    string  `gorm:"type:varchar" json:"pronoun"`
	IsPrivate  bool    `gorm:"default:false;not null" json:"is_private"`
	// Contas em outras redes (nome de usuário; no Discord, pode ser um ID antigo). Vazio: não informada.
	Twitter   string `gorm:"type:varchar;default:'';not null" json:"twitter,omitempty"`
	Youtube   string `gorm:"type:varchar;default:'';not null" json:"youtube,omitempty"`
	Reddit    string `gorm:"type:varchar;default:'';not null" json:"reddit,omitempty"`
	Instagram string `gorm:"type:varchar;default:'';not null" json:"instagram,omitempty"`
	Discord   string `gorm:"type:varchar;default:'';not null" json:"discord,omitempty"`
	Github    string `gorm:"type:varchar;default:'';not null" json:"github,omitempty"`
	// Chaves das imagens (tabela media); vazio: sem imagem.
	Avatar string `gorm:"type:varchar;default:'';not null" json:"avatar,omitempty"`
	Banner string `gorm:"type:varchar;default:'';not null" json:"banner,omitempty"`

	// Calculada uma vez por dia (db_helpers.RecalculateReputations); somente leitura pelo modelo.
	Reputation   int64      `gorm:"<-:false;default:0;not null" json:"-"`
	ReputationAt *time.Time `gorm:"<-:false" json:"-"`

	// Perfil de um app (tabela apps): o front mostra o selo [APP] e abre /apps/:id.
	IsApp bool `gorm:"default:false;not null" json:"is_app,omitempty"`

	// Selo de verificação (só Admin altera, em /moderation).
	Verification VerificationType `gorm:"type:varchar;default:'';not null" json:"verification,omitempty"`

	// Filiação (/user/profile/affiliation): organização escolhida pelo dono do perfil. Só vale enquanto ele
	// for membro aceito e a organização não estiver suspensa. AffiliatedBy (username da organização) é
	// preenchido na leitura.
	AffiliatedOrganizationID *uint64 `gorm:"index:idx_profile_affiliation" json:"-"`
	AffiliatedBy             *string `gorm:"-" json:"affiliated_by,omitempty"`

	// Privacidade (PATCH /user/profile/privacy)
	// Obsoleto: não é mais usado (visibilidade segue is_private). Coluna mantida, nula, até ser removida.
	PostsVisibleTo      *ProfileAudience `gorm:"type:varchar" json:"-"`
	CommentsFrom        ProfileAudience  `gorm:"type:varchar;default:'EVERYONE';not null" json:"comments_from"`
	HideFollowRelations bool             `gorm:"default:false;not null" json:"hide_follow_relations"`
	// Esconde as conquistas dos outros. Organizações nascem com true (CreateOrganization).
	HideAchievements bool `gorm:"default:false;not null" json:"hide_achievements"`

	// Configurações (PATCH /user/profile/settings)
	AcknowledgmentsFrom        ProfileAudience   `gorm:"type:varchar;default:'FRIENDS';not null" json:"acknowledgments_from"`
	AcknowledgmentCommentsFrom ProfileAudience   `gorm:"type:varchar;default:'FRIENDS';not null" json:"acknowledgment_comments_from"`
	Followers                  []ProfileFollow   `gorm:"foreignKey:FollowingID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Following                  []ProfileFollow   `gorm:"foreignKey:FollowerID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Acknowledgments            []Acknowledgment  `gorm:"foreignKey:ReceiverID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"acknowledgments,omitempty"`
	CreatedAt                  time.Time         `gorm:"not null" json:"created_at"`
	UpdatedAt                  time.Time         `gorm:"not null" json:"updated_at"`
	Posts                      []Post            `gorm:"foreignKey:ProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	CommunitiesOwner           []Community       `gorm:"foreignKey:OwnerID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"-"`
	Communities                []CommunityMember `gorm:"foreignKey:ProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
}

type ProfileFollow struct {
	FollowerID   uint64    `gorm:"primaryKey;autoIncrement:false" json:"follower_id"`
	FollowingID  uint64    `gorm:"primaryKey;autoIncrement:false;index:idx_follow_following" json:"following_id"`
	Follower     Profile   `gorm:"foreignKey:FollowerID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Following    Profile   `gorm:"foreignKey:FollowingID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Status       string    `gorm:"type:varchar;not null;index:idx_follow_status;check:status IN ('pending','accepted')" json:"status"` // pending, accepted
	IsBestFriend bool      `gorm:"default:false;not null;index:idx_follow_best_friend;check:status <> 'pending' OR is_best_friend = false" json:"is_best_friend"`
	CreatedAt    time.Time `gorm:"not null" json:"created_at"`
}
