package db

// NotificationsChannel é o canal do LISTEN/NOTIFY das notificações em tempo real. O payload é
// "profile_id:notification_id"; notification_id 0 significa que só o total de não lidas mudou.
// O Postgres só entrega o aviso depois do commit, para todas as instâncias da API.
const NotificationsChannel = "hauz_notifications"

// CommunitiesChannel avisa quem está numa comunidade do que mudou nela. O payload é
// "community_id:kind", com kind community, channels, roles, members ou presence. Não leva
// dados: o cliente busca de novo pela API, que confere o que ele pode ver.
const CommunitiesChannel = "hauz_communities"

// PostsChannel avisa que uma postagem ou comentário nasceu numa comunidade (gateway dos apps). O payload é
// "community_id:post_id:kind", com kind post ou comment. Não leva conteúdo: quem recebe busca a postagem
// pela API, que confere o que o perfil pode ver.
const PostsChannel = "hauz_posts"

// Avisos iguais na mesma transação chegam uma vez só.
var rawCommunityTriggers = []string{
	`CREATE OR REPLACE FUNCTION hauz_community_changed() RETURNS trigger LANGUAGE plpgsql AS $$
	DECLARE
		changed jsonb := to_jsonb(CASE WHEN TG_OP = 'DELETE' THEN OLD ELSE NEW END);
		community text := changed ->> TG_ARGV[1];
	BEGIN
		-- A permissão por cargo só guarda o canal.
		IF TG_ARGV[1] = 'community_channel_id' THEN
			SELECT community_id::text INTO community FROM community_channels WHERE id = community::bigint;
		END IF;
		IF community IS NOT NULL THEN
			PERFORM pg_notify('hauz_communities', community || ':' || TG_ARGV[0]);
		END IF;
		RETURN NULL;
	END $$`,
	`CREATE OR REPLACE TRIGGER hauz_community_changed AFTER UPDATE OR DELETE ON communities
	FOR EACH ROW EXECUTE FUNCTION hauz_community_changed('community', 'id')`,
	`CREATE OR REPLACE TRIGGER hauz_community_changed AFTER INSERT OR UPDATE OR DELETE ON community_channels
	FOR EACH ROW EXECUTE FUNCTION hauz_community_changed('channels', 'community_id')`,
	`CREATE OR REPLACE TRIGGER hauz_community_changed AFTER INSERT OR UPDATE OR DELETE ON community_channel_role_perms
	FOR EACH ROW EXECUTE FUNCTION hauz_community_changed('channels', 'community_channel_id')`,
	`CREATE OR REPLACE TRIGGER hauz_community_changed AFTER INSERT OR UPDATE OR DELETE ON community_channel_member_perms
	FOR EACH ROW EXECUTE FUNCTION hauz_community_changed('channels', 'community_id')`,
	`CREATE OR REPLACE TRIGGER hauz_community_changed AFTER INSERT OR UPDATE OR DELETE ON community_roles
	FOR EACH ROW EXECUTE FUNCTION hauz_community_changed('roles', 'community_id')`,
	`CREATE OR REPLACE TRIGGER hauz_community_changed AFTER INSERT OR DELETE ON community_members
	FOR EACH ROW EXECUTE FUNCTION hauz_community_changed('members', 'community_id')`,
	// A posição na lista de cada um não interessa aos outros.
	`CREATE OR REPLACE TRIGGER hauz_community_member_updated AFTER UPDATE ON community_members
	FOR EACH ROW WHEN ((OLD.status, OLD.muted_until, OLD.banned_until) IS DISTINCT FROM (NEW.status, NEW.muted_until, NEW.banned_until))
	EXECUTE FUNCTION hauz_community_changed('members', 'community_id')`,
	`CREATE OR REPLACE TRIGGER hauz_community_changed AFTER INSERT OR UPDATE OR DELETE ON community_member_roles
	FOR EACH ROW EXECUTE FUNCTION hauz_community_changed('members', 'community_id')`,

	`CREATE OR REPLACE FUNCTION hauz_member_changed(profile bigint, kind text) RETURNS void LANGUAGE sql AS $$
		SELECT pg_notify('hauz_communities', community_id::text || ':' || kind)
		FROM community_members WHERE profile_id = profile AND status = 'Active'
	$$`,
	`CREATE OR REPLACE FUNCTION hauz_profile_changed() RETURNS trigger LANGUAGE plpgsql AS $$
	BEGIN
		PERFORM hauz_member_changed(NEW.id, 'members');
		RETURN NULL;
	END $$`,
	`CREATE OR REPLACE TRIGGER hauz_profile_changed AFTER UPDATE ON profiles
	FOR EACH ROW WHEN ((OLD.username, OLD.name, OLD.avatar, OLD.verification) IS DISTINCT FROM (NEW.username, NEW.name, NEW.avatar, NEW.verification))
	EXECUTE FUNCTION hauz_profile_changed()`,
	// O socket renova seen_at a cada 30 s: só avisa quando o que os outros veem muda.
	// O intervalo é o presenceTTL.
	`CREATE OR REPLACE FUNCTION hauz_visible_presence(status text, seen timestamptz) RETURNS text LANGUAGE sql STABLE AS $$
		SELECT CASE WHEN seen > now() - interval '90 seconds' THEN status ELSE 'offline' END
	$$`,
	`CREATE OR REPLACE FUNCTION hauz_presence_changed() RETURNS trigger LANGUAGE plpgsql AS $$
	DECLARE
		before text := 'offline';
	BEGIN
		IF TG_OP = 'UPDATE' THEN
			before := hauz_visible_presence(OLD.status, OLD.seen_at);
		END IF;
		IF before IS DISTINCT FROM hauz_visible_presence(NEW.status, NEW.seen_at) THEN
			PERFORM hauz_member_changed(NEW.profile_id, 'presence');
		END IF;
		RETURN NULL;
	END $$`,
	`CREATE OR REPLACE TRIGGER hauz_presence_changed AFTER INSERT OR UPDATE ON profile_presences
	FOR EACH ROW EXECUTE FUNCTION hauz_presence_changed()`,
}

var rawNotificationTriggers = []string{
	`CREATE OR REPLACE FUNCTION hauz_notification_created() RETURNS trigger LANGUAGE plpgsql AS $$
	BEGIN
		PERFORM pg_notify('hauz_notifications', NEW.profile_id::text || ':' || NEW.id::text);
		RETURN NULL;
	END $$`,
	`CREATE OR REPLACE TRIGGER hauz_notification_created AFTER INSERT ON notifications
	FOR EACH ROW EXECUTE FUNCTION hauz_notification_created()`,
	// Um aviso por perfil, mesmo quando "marcar todas como lidas" muda milhares de linhas.
	`CREATE OR REPLACE FUNCTION hauz_notification_read() RETURNS trigger LANGUAGE plpgsql AS $$
	BEGIN
		PERFORM pg_notify('hauz_notifications', profile_id::text || ':0') FROM (SELECT DISTINCT profile_id FROM changed) c;
		RETURN NULL;
	END $$`,
	`CREATE OR REPLACE TRIGGER hauz_notification_read AFTER UPDATE ON notifications
	REFERENCING NEW TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION hauz_notification_read()`,
}

var rawPostTriggers = []string{
	`CREATE OR REPLACE FUNCTION hauz_post_created() RETURNS trigger LANGUAGE plpgsql AS $$
	BEGIN
		PERFORM pg_notify('hauz_posts', NEW.community_id::text || ':' || NEW.id::text || ':' ||
			CASE WHEN NEW.parent_id IS NOT NULL AND NEW.type = 'POST' THEN 'comment' ELSE 'post' END);
		RETURN NULL;
	END $$`,
	`CREATE OR REPLACE TRIGGER hauz_post_created AFTER INSERT ON posts
	FOR EACH ROW WHEN (NEW.community_id IS NOT NULL) EXECUTE FUNCTION hauz_post_created()`,
}
