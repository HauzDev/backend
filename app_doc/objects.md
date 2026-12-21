---
title: "Objetos"
description: "Formato dos objetos devolvidos pela API."
---


## Perfil

```json
{
  "name": "Meu App",
  "username": "meu_app",
  "bio": "Um bot útil",
  "pronoun": "",
  "is_private": false,
  "comments_from": "EVERYONE",
  "hide_follow_relations": false,
  "acknowledgments_from": "FRIENDS",
  "acknowledgment_comments_from": "FRIENDS",
  "verification": "APP_VERIFIED",
  "affiliated_by": "minha_org",
  "app_id": 291034857736212480,
  "created_at": "2026-11-02T14:00:00Z",
  "updated_at": "2026-12-01T09:12:44Z"
}
```

`verification`: `USER`, `ORGANIZATION`, `PLATFORM_OFFICIAL`, `IMPORTANT_TECH`, `GOVERNMENT` ou `APP_VERIFIED` (App verificado); ausente sem selo. `app_id` só existe em perfis de app.

## Postagem

```json
{
  "id": 291034857736212480,
  "title": "Lançamos!",
  "type": "POST",
  "fragments": [],
  "parent_id": 291034000000000000,
  "author": {},
  "community": {},
  "community_channel": {},
  "score": 3,
  "my_vote": "UPVOTE",
  "created_at": "2026-12-10T12:00:00Z",
  "updated_at": "2026-12-10T12:00:00Z"
}
```

`type`: `POST`, `REPOST`, `QUOTE`, `EVENT` ou `GITHUB`. `community` e `community_channel` só em postagens de comunidade.

## Fragmento

<ResponseField name="TEXT" type="object">`{ "id": 1, "type": "TEXT", "content": "Olá!" }`</ResponseField>
<ResponseField name="POLL" type="object">`{ "id": 2, "type": "POLL", "title": "...", "ends_at": "...", "options": [{ "id": 10, "option": "Go", "votes": 12 }], "my_vote": 10 }`. `votes` só aparece para quem votou, para o autor ou depois que a enquete acaba.</ResponseField>
<ResponseField name="EVENT" type="object">`{ "id": 3, "type": "EVENT", "title": "...", "content": "...", "starts_at": "...", "location": "Online", "attendees": 42 }`</ResponseField>

## Comunidade

```json
{ "name": "golang", "description": "Tudo sobre Go", "visibility": "PUBLIC" }
```

`visibility`: `PUBLIC`, `AUTHED` ou `PRIVATE`. `GET /communities/:name` acrescenta `me` com o registro de membro (`roles`, `joined_at`).

## Membro

```json
{ "profile": {}, "roles": ["123", "456"], "joined_at": "...", "muted_until": "...", "muted_remaining_seconds": 540 }
```

`muted_*` só aparece para quem gerencia membros.

## Canal

```json
{ "id": 77, "type": 1, "name": "geral", "parent_id": 70, "permissions": 1023, "position": 1 }
```

`type`: `1` fórum, `2` categoria, `3` link (clicar abre `url`, sem postagens). `permissions` são as permissões **efetivas** do perfil no canal.

## Cargo

```json
{ "id": 55, "name": "Moderador", "position": 10, "permissions": 2064, "color": 16711680, "hoist": false, "app_id": 291034857736212480 }
```

`app_id` só existe no cargo protegido de um app. Posições: `0` dono, `254` membro, `255` convidado, `253` cargo de app.

## Permissões de comunidade (máscara de bits)

| Bit | Permissão |
|---|---|
| `1<<0` | Admin |
| `1<<1` | Postar |
| `1<<2` | Comentar |
| `1<<3` | Ver postagens |
| `1<<4` | Apagar postagens de outros |
| `1<<5` | Fixar |
| `1<<6` | Gerenciar comunidade |
| `1<<7` | Gerenciar cargos |
| `1<<8` | Ver canais |
| `1<<9` | Gerenciar canais |
| `1<<10` | Ver auditoria |
| `1<<11` | Gerenciar membros |
| `1<<12` | Gerenciar eventos |
| `1<<13` | Repostar/citar postagens de outras comunidades |
| `1<<14` | Gerenciar apps |

## Notificação

```json
{
  "id": 300111,
  "type": "MENTION",
  "actor": {},
  "post_id": 291034857736212480,
  "read_at": null,
  "created_at": "2026-12-18T12:00:00Z"
}
```

`type`: `FOLLOW`, `FOLLOW_REQUEST`, `FOLLOW_ACCEPTED`, `BEST_FRIEND`, `COMMENT`, `MENTION`, `LIKE`, `REPOST`, `QUOTE`, `POLL_VOTE`, `ACKNOWLEDGMENT`, `ACKNOWLEDGMENT_APPROVED`, `ACKNOWLEDGMENT_COMMENT`, `EVENT_REMINDER`, `EVENT_STARTED`, `EVENT_UPDATED`, `EVENT_ATTENDEE`, `COMMUNITY_MEMBER`, `COMMUNITY_REQUEST`, `COMMUNITY_ROLE`, `COMMUNITY_MODERATION`, `ORGANIZATION_MEMBERSHIP`, `MODERATION`. Campos extras conforme o tipo: `action`, `reason`, `note`, `status`, `username`, `title`, `starts_at`, `community`, `organization_id`.

## App

```json
{
  "id": 291034857736212480,
  "profile": {},
  "public": true,
  "verified": false,
  "communities": 12,
  "organization": "minha_org",
  "created_at": "...",
  "updated_at": "..."
}
```

`organization` só aparece se o app for público.
