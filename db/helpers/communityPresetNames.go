package db_helpers

// Tradução dos nomes das categorias e canais dos presets. A chave é o nome em
// português, o padrão quando o idioma não está na lista.
var presetNames = map[string]map[string]string{
	"Informações":           {"en": "Information", "es": "Información", "fr": "Informations"},
	"Conversas":             {"en": "Chat", "es": "Conversaciones", "fr": "Discussions"},
	"Projeto":               {"en": "Project", "es": "Proyecto", "fr": "Projet"},
	"Estudos":               {"en": "Studies", "es": "Estudios", "fr": "Études"},
	"Carreira":              {"en": "Career", "es": "Carrera", "fr": "Carrière"},
	"Suporte":               {"en": "Support", "es": "Soporte", "fr": "Assistance"},
	"Produto":               {"en": "Product", "es": "Producto", "fr": "Produit"},
	"Desenvolvimento":       {"en": "Development", "es": "Desarrollo", "fr": "Développement"},
	"Projetos":              {"en": "Projects", "es": "Proyectos", "fr": "Projets"},
	"boas-vindas":           {"en": "welcome", "es": "bienvenida", "fr": "bienvenue"},
	"informações":           {"en": "information", "es": "información", "fr": "informations"},
	"anúncios":              {"en": "announcements", "es": "anuncios", "fr": "annonces"},
	"como-contribuir":       {"en": "contributing", "es": "cómo-contribuir", "fr": "comment-contribuer"},
	"releases":              {"en": "releases", "es": "lanzamientos", "fr": "versions"},
	"geral":                 {"en": "general", "es": "general", "fr": "général"},
	"sugestões":             {"en": "suggestions", "es": "sugerencias", "fr": "suggestions"},
	"off-topic":             {"en": "off-topic", "es": "off-topic", "fr": "hors-sujet"},
	"ajuda":                 {"en": "help", "es": "ayuda", "fr": "aide"},
	"bugs":                  {"en": "bugs", "es": "errores", "fr": "bugs"},
	"ideias":                {"en": "ideas", "es": "ideas", "fr": "idées"},
	"pull-requests":         {"en": "pull-requests", "es": "pull-requests", "fr": "pull-requests"},
	"roadmap":               {"en": "roadmap", "es": "hoja-de-ruta", "fr": "feuille-de-route"},
	"apresentações":         {"en": "introductions", "es": "presentaciones", "fr": "présentations"},
	"dúvidas":               {"en": "questions", "es": "dudas", "fr": "questions"},
	"code-review":           {"en": "code-review", "es": "revisión-de-código", "fr": "revue-de-code"},
	"desafios":              {"en": "challenges", "es": "retos", "fr": "défis"},
	"materiais":             {"en": "resources", "es": "materiales", "fr": "ressources"},
	"vagas":                 {"en": "jobs", "es": "empleos", "fr": "emplois"},
	"currículo-e-portfólio": {"en": "resume-and-portfolio", "es": "currículum-y-portafolio", "fr": "cv-et-portfolio"},
	"entrevistas":           {"en": "interviews", "es": "entrevistas", "fr": "entretiens"},
	"changelog":             {"en": "changelog", "es": "cambios", "fr": "journal-des-modifications"},
	"feedback":              {"en": "feedback", "es": "comentarios", "fr": "retours"},
	"mostre-o-que-fez":      {"en": "show-and-tell", "es": "muestra-lo-que-hiciste", "fr": "montrez-vos-créations"},
	"programação":           {"en": "programming", "es": "programación", "fr": "programmation"},
	"arte-e-áudio":          {"en": "art-and-audio", "es": "arte-y-audio", "fr": "art-et-audio"},
	"game-design":           {"en": "game-design", "es": "diseño-de-juegos", "fr": "game-design"},
	"devlogs":               {"en": "devlogs", "es": "devlogs", "fr": "devlogs"},
	"playtests":             {"en": "playtests", "es": "pruebas-de-juego", "fr": "playtests"},
	"procurando-equipe":     {"en": "looking-for-team", "es": "buscando-equipo", "fr": "recherche-équipe"},
	"game-jams":             {"en": "game-jams", "es": "game-jams", "fr": "game-jams"},
}

func presetName(name, language string) string {
	if translated, ok := presetNames[name][language]; ok {
		return translated
	}
	return name
}
