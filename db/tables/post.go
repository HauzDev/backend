package db_tables

import (
	"time"

	"gorm.io/gorm"

	. "hauz.dev/api/db/enums"
)

type Post struct {
	TableID

	Title     string         `gorm:"type:varchar" json:"title,omitempty"`
	Type      PostType       `gorm:"type:varchar;not null;index:idx_post_type" json:"type"` // text, poll, event, github, etc.
	Fragments []PostFragment `gorm:"foreignKey:PostID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"fragments,omitempty"`

	ParentID *uint64 `gorm:"index:idx_post_parent" json:"parent_id,omitempty"`
	Parent   *Post   `gorm:"foreignKey:ParentID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"-"`
	// Comentários que os feeds mostram junto da postagem: os do próprio autor e os de quem o perfil segue.
	Thread             []Post            `gorm:"-" json:"thread,omitempty"`
	ProfileID          uint64            `gorm:"not null;index:idx_post_profile;index:idx_post_profile_created,priority:1" json:"-"`
	Profile            Profile           `gorm:"foreignKey:ProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"author,omitempty"`
	OrgUserID          *uint64           `gorm:"index:idx_post_org_user" json:"-"`
	OrgUser            *User             `gorm:"foreignKey:OrgUserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"-"`
	CommunityID        *uint64           `gorm:"index:idx_post_community" json:"-"`
	Community          *Community        `gorm:"foreignKey:CommunityID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"community,omitempty"`
	CommunityChannelID *uint64           `gorm:"index:idx_post_community_channel;index:idx_post_channel_created,priority:1" json:"-"`
	CommunityChannel   *CommunityChannel `gorm:"foreignKey:CommunityChannelID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"community_channel,omitempty"`

	Deleted   bool       `gorm:"default:false;not null;index:idx_post_deleted" json:"-"`
	DeletedAt *time.Time `gorm:"index:idx_post_deleted_at" json:"-"`
	RemovedBy string     `gorm:"type:varchar;default:'';not null" json:"removed_by,omitempty"` // "", COMMUNITY ou PLATFORM
	// Só true quando a postagem removida pela moderação é devolvida ao autor ou à moderação (GetRemovedPostForReview).
	Removed bool `gorm:"-" json:"removed,omitempty"`

	// Original de REPOST/QUOTE, devolvido como "parent" só se quem vê pode ver o original (FilterVisiblePosts).
	// Em GET /posts/:id, também o pai de um comentário, e o pai dele, até a raiz (AttachAncestors).
	Original *Post `gorm:"-" json:"parent,omitempty"`

	// Pai que quem vê não pode ver: só id e parent_id são verdadeiros.
	Unavailable bool `gorm:"-" json:"unavailable,omitempty"`

	Seen bool `gorm:"-" json:"seen"` // Preenchido nos feeds a partir do histórico
	// Reason: por que o Douglas entregou a postagem (DOUGLAS.md, seção 14); só nos feeds.
	Reason string `gorm:"-" json:"feed_reason,omitempty"`

	Score int64 `gorm:"-" json:"score"` // upvotes - downvotes, preenchido por AfterFind
	// Voto do perfil que está vendo (preenchido na leitura pelos helpers); vazio: não votou
	MyVote PostLikeType `gorm:"-" json:"my_vote,omitempty"`

	// Preenchidos na leitura pelos helpers; ausentes onde não foram calculados.
	CommentCount *int64 `gorm:"-" json:"comment_count,omitempty"` // só os comentários que quem está vendo pode ver
	RepostCount  *int64 `gorm:"-" json:"repost_count,omitempty"`  // todos os reposts não apagados (citações não contam)

	Likes []PostLike `gorm:"foreignKey:PostID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`

	CreatedAt time.Time `gorm:"not null;index:idx_post_created;index:idx_post_profile_created,priority:2;index:idx_post_channel_created,priority:2" json:"created_at"`
	UpdatedAt time.Time `gorm:"not null" json:"updated_at"`
}

// AfterFind calcula o saldo de votos em toda leitura, para qualquer rota que devolva a postagem.
func (p *Post) AfterFind(tx *gorm.DB) error {
	if p.ID == 0 {
		return nil
	}
	return tx.Session(&gorm.Session{NewDB: true}).
		Raw("SELECT COALESCE(SUM(CASE type WHEN ? THEN 1 WHEN ? THEN -1 ELSE 0 END), 0) FROM post_likes WHERE post_id = ?",
			PostLikeTypeLike, PostLikeTypeDislike, p.ID).
		Scan(&p.Score).Error
}

type PostFragment struct {
	TableID
	PostID  uint64           `gorm:"not null;index:idx_post_fragment_post" json:"-"`
	Post    Post             `gorm:"foreignKey:PostID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Type    PostFragmentType `gorm:"type:varchar;not null;index:idx_post_fragment_type" json:"type"` // text, image, poll, etc.
	Content string           `gorm:"type:text" json:"content,omitempty"`
	Title   string           `gorm:"type:varchar" json:"title,omitempty"`
	EndsAt  *time.Time       `gorm:"index:idx_post_fragment_ends_at" json:"ends_at,omitempty"`
	// POLL: o resultado já foi avisado (ver db_helpers.RunPollEndings).
	EndNotified bool         `gorm:"default:false;not null" json:"-"`
	Options     []PollOption `gorm:"foreignKey:FragmentID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"options,omitempty"`

	// POLL: voto do perfil que está vendo (preenchido por db_helpers.ApplyPollVisibility)
	MyVote *uint64 `gorm:"-" json:"my_vote,omitempty"`

	// EVENT
	StartsAt  *time.Time `gorm:"index:idx_post_fragment_starts_at" json:"starts_at,omitempty"`
	Location  string     `gorm:"type:varchar" json:"location,omitempty"`
	Attendees *int64     `gorm:"-" json:"attendees,omitempty"`
	// Canal onde o evento foi anunciado (repost no canal); vazio: não foi anunciado.
	AnnounceChannelID *uint64 `gorm:"index:idx_post_fragment_announce_channel" json:"announce_channel_id,omitempty"`
	// IMAGE: de 1 a 4 imagens.
	Images []FragmentImage `gorm:"type:text;serializer:json" json:"images,omitempty"`
	// VIDEO e FILE.
	Attachment *FragmentAttachment `gorm:"type:text;serializer:json" json:"attachment,omitempty"`
}

type PostLike struct {
	PostID    uint64       `gorm:"primaryKey;autoIncrement:false" json:"-"`
	ProfileID uint64       `gorm:"primaryKey;autoIncrement:false;index:idx_post_like_profile" json:"-"`
	Post      Post         `gorm:"foreignKey:PostID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Profile   Profile      `gorm:"foreignKey:ProfileID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Type      PostLikeType `gorm:"not null;index:idx_post_like_value" json:"-"` // UPVOTE ou DOWNVOTE
	CreatedAt time.Time    `gorm:"not null" json:"-"`
}
