---
title: "Perfis"
description: "Consultar perfis, relações e reconhecimentos."
---

## GET `/profiles/:username`

Perfil público. **Para apps**: só retorna quem interagiu com as postagens do app ou divide com ele uma comunidade; os demais respondem `404`.

### Parâmetros de caminho

<ParamField path="username" type="string" required>
  Username do perfil.
</ParamField>

### Resposta `200`

```json
{ "username": "maria_dev", "name": "Maria", "bio": "...", "is_private": false, "followers_count": 10, "following_count": 4, "affiliates_count": 0, "reputation": 12, "blocked_by_you": false, "blocks_you": false, "presence": "offline", "app_id": null }
```

Em perfis de app vem `app_id`, e todo objeto de perfil (postagens, comentários, listas) traz `"is_app": true`.

### Erros

| Código | Significado |
|---|---|
| `1001` | Perfil não existe, não é visível ao app ou está suspenso (HTTP 404). |

## GET `/profiles/:username/posts`

Postagens do perfil.

### Parâmetros de caminho

<ParamField path="username" type="string" required>
  Username do perfil.
</ParamField>

### Parâmetros de query

<ParamField query="type" type="string">
  `all` (padrão), `post` ou `comment`.
</ParamField>

<ParamField query="scope" type="string">
  `all` (padrão), `profile` (só o que foi feito no próprio perfil) ou `community` (só o que foi feito em comunidades, e que quem pergunta pode ver).
</ParamField>

<ParamField query="sort" type="string">
  `new` (padrão), `popular`, `views`, `top`, `worst` ou `comments`.
</ParamField>

<ParamField query="page" type="integer">
  Página, a partir de 0 (padrão 0).
</ParamField>

<ParamField query="limit" type="integer">
  Itens por página (padrão 20, máximo 50).
</ParamField>

### Resposta `200`

```json
[{ "id": 291034857736212480, "type": "POST", "title": "Olá", "fragments": [ { "id": 1, "type": "TEXT", "content": "Texto" } ], "author": {}, "score": 0, "created_at": "2026-12-18T12:00:00Z", "updated_at": "2026-12-18T12:00:00Z" }]
```

## GET `/profiles/:username/followers`

Seguidores do perfil.

### Parâmetros de caminho

<ParamField path="username" type="string" required>
  Username do perfil.
</ParamField>

### Parâmetros de query

<ParamField query="page" type="integer">
  Página, a partir de 0 (padrão 0).
</ParamField>

<ParamField query="limit" type="integer">
  Itens por página (padrão 20, máximo 50).
</ParamField>

### Resposta `200`

```json
[ { "profile_id": 1, "username": "bia", "name": "Bia", "avatar": "" } ]
```

### Erros

| Código | Significado |
|---|---|
| `1001` | Perfil não existe. |
| `1002` | Relações ocultas ou perfil privado. |

## GET `/profiles/:username/follows`

Perfis que o perfil segue.

### Parâmetros de caminho

<ParamField path="username" type="string" required>
  Username do perfil.
</ParamField>

### Parâmetros de query

<ParamField query="page" type="integer">
  Página, a partir de 0 (padrão 0).
</ParamField>

<ParamField query="limit" type="integer">
  Itens por página (padrão 20, máximo 50).
</ParamField>

### Resposta `200`

```json
[ { "profile_id": 1, "username": "bia", "name": "Bia", "avatar": "" } ]
```

### Erros

| Código | Significado |
|---|---|
| `1001` | Perfil não existe. |
| `1002` | Relações ocultas ou perfil privado. |

## GET `/profiles/:username/following`

Relação entre o app e o perfil.

### Parâmetros de caminho

<ParamField path="username" type="string" required>
  Username do perfil.
</ParamField>

### Resposta `200`

```json
{ "you_follow": null, "follows_you": "accepted", "friends": false, "you_marked_best": false, "they_marked_best": false, "best_friends": false }
```

Apps não seguem ninguém, então `you_follow` é sempre `null`; `follows_you` indica se o perfil segue o app.

## GET `/profiles/:username/following/:other`

Relação entre dois perfis (só seguimentos aceitos).

### Parâmetros de caminho

<ParamField path="username" type="string" required>
  Username do perfil.
</ParamField>

<ParamField path="other" type="string" required>
  Username do outro perfil.
</ParamField>

### Resposta `200`

```json
{ "follows": true, "followed_by": false, "friends": false, "best_friends": false }
```

### Erros

| Código | Significado |
|---|---|
| `1001` | Algum dos perfis não existe. |
| `1002` | Perfil privado ou com relações ocultas. |

## GET `/profiles/:username/affiliates`

Perfis filiados a uma organização.

### Parâmetros de caminho

<ParamField path="username" type="string" required>
  Username do perfil.
</ParamField>

### Parâmetros de query

<ParamField query="page" type="integer">
  Página, a partir de 0 (padrão 0).
</ParamField>

<ParamField query="limit" type="integer">
  Itens por página (padrão 20, máximo 50).
</ParamField>

### Resposta `200`

```json
[ { "username": "maria_dev" } ]
```

## POST `/profiles/:username/follow-requests/:requester/accept`

Aceita um pedido para seguir o perfil do app (`:username` é o próprio app).

### Parâmetros de caminho

<ParamField path="username" type="string" required>
  Username do perfil.
</ParamField>

<ParamField path="requester" type="string" required>
  Quem pediu.
</ParamField>

### Resposta `200`

```json
{ "status": "accepted" }
```

### Erros

| Código | Significado |
|---|---|
| `1001` | Perfil ou pedido não existe. |

## DELETE `/profiles/:username/follow-requests/:requester`

Recusa um pedido para seguir o app.

### Parâmetros de caminho

<ParamField path="username" type="string" required>
  Username do perfil.
</ParamField>

<ParamField path="requester" type="string" required>
  Quem pediu.
</ParamField>

### Resposta `204`

Sem corpo.

### Erros

| Código | Significado |
|---|---|
| `1001` | Perfil ou pedido não existe. |

## GET `/profiles/:username/acknowledgments`

Reconhecimentos aprovados do perfil.

### Parâmetros de caminho

<ParamField path="username" type="string" required>
  Username do perfil.
</ParamField>

### Parâmetros de query

<ParamField query="page" type="integer">
  Página, a partir de 0 (padrão 0).
</ParamField>

<ParamField query="limit" type="integer">
  Itens por página (padrão 20, máximo 50).
</ParamField>

### Resposta `200`

```json
[ { "id": 8812, "sender": {}, "message": "Me ajudou!", "is_approved": true, "comments": [] } ]
```

### Erros

| Código | Significado |
|---|---|
| `1001` | Perfil não existe. |
| `1002` | Perfil privado. |

## POST `/profiles/:username/acknowledgments`

Envia um reconhecimento (fica pendente até o perfil aprovar). Os dois precisam ser amigos e o perfil precisa aceitar de você.

### Parâmetros de caminho

<ParamField path="username" type="string" required>
  Username do perfil.
</ParamField>

### Corpo (JSON)

<ParamField body="message" type="string" required>
  1 a 500 caracteres.
</ParamField>

### Resposta `201`

```json
{ "id": 8812, "message": "Me ajudou!", "is_approved": false }
```

### Erros

| Código | Significado |
|---|---|
| `1001` | Perfil não existe. |
| `1003` | Não são amigos ou o perfil não aceita. |

## POST `/profiles/:username/acknowledgments/:id/comment`

Comenta num reconhecimento aprovado.

### Parâmetros de caminho

<ParamField path="username" type="string" required>
  Username do perfil.
</ParamField>

<ParamField path="id" type="string" required>
  ID do reconhecimento.
</ParamField>

### Corpo (JSON)

<ParamField body="content" type="string" required>
  1 a 500 caracteres.
</ParamField>

### Resposta `201`

```json
{ "id": 9001, "author": {}, "content": "Concordo!", "created_at": "..." }
```

### Erros

| Código | Significado |
|---|---|
| `1003` | Não são amigos ou o perfil não aceita. |
| `1004` | Reconhecimento não existe ou não foi aprovado. |

## POST `/profiles/:username/block`

Bloqueia um perfil.

### Parâmetros de caminho

<ParamField path="username" type="string" required>
  Username do perfil.
</ParamField>

### Resposta `204`

Sem corpo.

## DELETE `/profiles/:username/block`

Desbloqueia.

### Parâmetros de caminho

<ParamField path="username" type="string" required>
  Username do perfil.
</ParamField>

### Resposta `204`

Sem corpo.

## POST `/profiles/:username/report`

Denuncia um perfil.

### Parâmetros de caminho

<ParamField path="username" type="string" required>
  Username do perfil.
</ParamField>

### Corpo (JSON)

<ParamField body="reason" type="string" required>
  `SPAM`, `HARASSMENT`, `HATE`, `SEXUAL`, `VIOLENCE`, `ILLEGAL`, `IMPERSONATION` ou `OTHER`.
</ParamField>

<ParamField body="details" type="string">
  Até 1000.
</ParamField>

### Resposta `204`

Sem corpo.

### Erros

| Código | Significado |
|---|---|
| `1002` | Já existe denúncia em aberto. |
