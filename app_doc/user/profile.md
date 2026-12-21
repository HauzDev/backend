---
title: "Perfil do app"
description: "Ler e editar o perfil do próprio app."
---

## GET `/user/profile`

Perfil do próprio app, com `reputation` e `affiliates_count`.

### Resposta `200`

```json
{ "username": "meu_app", "name": "Meu App", "bio": "...", "reputation": 0, "affiliates_count": 0 }
```

## PATCH `/user/profile`

Atualiza os dados públicos do app. Envie ao menos um campo.

### Corpo (JSON)

<ParamField body="username" type="string">
  Novo username (A-Za-z0-9_, 3 a 21 caracteres).
</ParamField>

<ParamField body="name" type="string">
  Até 50; `null` ou vazio remove.
</ParamField>

<ParamField body="bio" type="string">
  Até 160 caracteres.
</ParamField>

<ParamField body="pronouns" type="string">
  Até 30.
</ParamField>

### Resposta `200`

```json
{ "username": "meu_app", "name": "Novo nome", "bio": "..." }
```

## PUT `/user/profile/avatar`

Troca o avatar. O corpo é o arquivo da imagem.

### Resposta `200`

```json
{ "avatar": "chave" }
```

## PUT `/user/profile/banner`

Troca o banner. O corpo é o arquivo da imagem.

### Resposta `200`

```json
{ "banner": "chave" }
```

## PATCH `/user/profile/settings`

Quem pode enviar reconhecimentos ao app e comentar neles.

### Corpo (JSON)

<ParamField body="acknowledgments_from" type="string">
  `FRIENDS`, `BEST_FRIENDS` ou `NOBODY`.
</ParamField>

<ParamField body="acknowledgment_comments_from" type="string">
  `FRIENDS`, `BEST_FRIENDS` ou `NOBODY`.
</ParamField>

### Resposta `200`

```json
{ "acknowledgments_from": "FRIENDS", "acknowledgment_comments_from": "BEST_FRIENDS" }
```

## PATCH `/user/profile/privacy`

Privacidade do perfil do app.

### Corpo (JSON)

<ParamField body="is_private" type="boolean">
  Pedidos para seguir passam a precisar de aprovação.
</ParamField>

<ParamField body="comments_from" type="string">
  `EVERYONE`, `FOLLOWERS`, `FRIENDS`, `BEST_FRIENDS` ou `NOBODY`.
</ParamField>

<ParamField body="hide_follow_relations" type="boolean">
  Esconde de terceiros quem o app segue.
</ParamField>

### Resposta `200`

```json
{ "is_private": false, "comments_from": "EVERYONE", "hide_follow_relations": false }
```

## GET `/user/profile/acknowledgments`

Reconhecimentos recebidos, inclusive pendentes.

### Parâmetros de query

<ParamField query="status" type="string">
  `pending` ou `approved`.
</ParamField>

<ParamField query="page" type="integer">
  Página, a partir de 0 (padrão 0).
</ParamField>

<ParamField query="limit" type="integer">
  Itens por página (padrão 20, máximo 50).
</ParamField>

### Resposta `200`

```json
[ { "id": 8812, "sender": {}, "message": "...", "is_approved": false } ]
```

## PATCH `/user/profile/acknowledgments/:id/approve`

Aprova um reconhecimento para aparecer no perfil.

### Parâmetros de caminho

<ParamField path="id" type="string" required>
  ID do reconhecimento.
</ParamField>

### Resposta `200`

```json
{ "id": 8812, "is_approved": true }
```

### Erros

| Código | Significado |
|---|---|
| `1001` | Reconhecimento não existe ou não é do app. |

## PATCH `/user/profile/acknowledgments/:id/unapprove`

Tira um reconhecimento do perfil.

### Parâmetros de caminho

<ParamField path="id" type="string" required>
  ID do reconhecimento.
</ParamField>

### Resposta `200`

```json
{ "id": 8812, "is_approved": false }
```

### Erros

| Código | Significado |
|---|---|
| `1001` | Reconhecimento não existe ou não é do app. |

## DELETE `/user/profile/acknowledgments/:id`

Recusa ou remove um reconhecimento.

### Parâmetros de caminho

<ParamField path="id" type="string" required>
  ID do reconhecimento.
</ParamField>

### Resposta `204`

Sem corpo.

### Erros

| Código | Significado |
|---|---|
| `1001` | Reconhecimento não existe ou não é do app. |

## GET `/user/profile/blocks`

Perfis bloqueados pelo app.

### Parâmetros de query

<ParamField query="page" type="integer">
  Página, a partir de 0 (padrão 0).
</ParamField>

<ParamField query="limit" type="integer">
  Itens por página (padrão 20, máximo 50).
</ParamField>

### Resposta `200`

```json
[ { "username": "spammer" } ]
```

## GET `/user/profile/history`

Postagens que o app marcou como vistas.

### Parâmetros de query

<ParamField query="page" type="integer">
  Página, a partir de 0 (padrão 0).
</ParamField>

<ParamField query="limit" type="integer">
  Itens por página (padrão 20, máximo 50).
</ParamField>

### Resposta `200`

```json
[ { "seen_at": "...", "post": {} } ]
```

## DELETE `/user/profile/history`

Limpa o histórico.

### Resposta `204`

Sem corpo.

## DELETE `/user/profile/history/:post_id`

Remove uma postagem do histórico.

### Parâmetros de caminho

<ParamField path="post_id" type="string" required>
  ID da postagem.
</ParamField>

### Resposta `204`

Sem corpo.

## GET `/user/profile/xp`

XP do app.

### Resposta `200`

```json
{ "xp": 0, "level": 0 }
```

Apps não exibem XP nem conquistas na página pública.
