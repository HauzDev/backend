package db_enums

type PostType string

const (
	PostTypePost   PostType = "POST"
	PostTypeRepost PostType = "REPOST"
	PostTypeQuote  PostType = "QUOTE"
	PostTypeEvent  PostType = "EVENT"  // Criada por POST /communities/:name/events, editada por PATCH /events/[id]
	PostTypeGithub PostType = "GITHUB" // Criada pelo webhook do GitHub, não editável
)

type PostFragmentType string

const (
	PostFragmentText  PostFragmentType = "TEXT"
	PostFragmentImage PostFragmentType = "IMAGE"
	PostFragmentVideo PostFragmentType = "VIDEO"
	PostFragmentFile  PostFragmentType = "FILE" // arquivo de código
	PostFragmentPoll  PostFragmentType = "POLL"
	PostFragmentEvent PostFragmentType = "EVENT"
)

type PostLikeType string

const (
	PostLikeTypeLike    PostLikeType = "UPVOTE"
	PostLikeTypeDislike PostLikeType = "DOWNVOTE"
)
