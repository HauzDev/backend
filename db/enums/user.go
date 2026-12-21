package db_enums

type UserRole uint64

var (
	UserRoleMember    UserRole = 1 // Membros, sem permissão de moderação
	UserRoleModerator UserRole = 2 // Mods, abaixo do Admin
	UserRoleAdmin     UserRole = 3 // Admins, abaixo do Dono
	UserRoleOwner     UserRole = 4 // Dono da plataforma
)
