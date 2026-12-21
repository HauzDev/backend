---
title: "Conta e notificações"
description: "Notificações, status e preferências do app."
---

## GET `/user/me`

Dados da conta do app.

### Resposta `200`

```json
{ "id": 123, "username": "meu_app" }
```

## GET `/user/me/notifications`

Notificações do perfil do app (menções, comentários, curtidas...).

### Parâmetros de query

<ParamField query="unread" type="boolean">
  `true` lista só as não lidas.
</ParamField>

<ParamField query="page" type="integer">
  Página, a partir de 0 (padrão 0).
</ParamField>

<ParamField query="limit" type="integer">
  Itens por página (padrão 20, máximo 50).
</ParamField>

### Resposta `200`

```json
{ "notifications": [ { "id": 300111, "type": "MENTION", "actor": {}, "post_id": 1, "read_at": null, "created_at": "..." } ], "unread": 3 }
```

## POST `/user/me/notifications/read`

Marca notificações como lidas.

### Corpo (JSON)

<ParamField body="ids" type="array">
  IDs; vazio ou ausente marca todas.
</ParamField>

### Resposta `204`

Sem corpo.

## DELETE `/user/me/notifications/read`

Apaga as notificações já lidas.

### Resposta `204`

Sem corpo.

## PATCH `/user/me/notifications`

Liga ou desliga cada tipo de notificação. Sem corpo devolve os atuais.

### Corpo (JSON)

<ParamField body="mentions" type="boolean">
  Menções.
</ParamField>

<ParamField body="comments" type="boolean">
  Comentários.
</ParamField>

<ParamField body="likes" type="boolean">
  Curtidas.
</ParamField>

<ParamField body="reposts" type="boolean">
  Reposts.
</ParamField>

<ParamField body="quotes" type="boolean">
  Citações.
</ParamField>

<ParamField body="events" type="boolean">
  Atalho para os três tipos de evento.
</ParamField>

### Resposta `200`

```json
{ "mentions": true, "comments": true, "likes": false, "reposts": true, "quotes": true, "events": true }
```

Outros tipos (`follows`, `poll_votes`, `community_members`, `community_roles`...) seguem o mesmo padrão.

## GET `/user/me/notifications/ws`

WebSocket de notificações. Para apps, prefira o [Gateway](/gateway).

### Resposta `101`

```json
{ "type": "ready", "unread": 3 }
```

## GET `/user/me/status`

Status de presença escolhido.

### Resposta `200`

```json
{ "status": "available" }
```

## PUT `/user/me/status`

Define o status.

### Corpo (JSON)

<ParamField body="status" type="string" required>
  `available`, `dnd`, `afk` ou `offline`.
</ParamField>

### Resposta `204`

Sem corpo.

## GET `/user/me/feed-mutes`

O que o app pediu para não ver recomendado.

### Resposta `200`

```json
[ { "kind": "COMMUNITY", "target": "golang" } ]
```

## PUT `/user/me/feed-mutes`

Silencia comunidade, canal ou perfil nas recomendações.

### Corpo (JSON)

<ParamField body="kind" type="string" required>
  `COMMUNITY`, `CHANNEL` ou `PROFILE`.
</ParamField>

<ParamField body="target" type="string" required>
  Nome ou ID do alvo.
</ParamField>

### Resposta `204`

Sem corpo.

### Erros

| Código | Significado |
|---|---|
| `5` | Alvo inexistente. |

## DELETE `/user/me/feed-mutes/:kind/:target`

Remove um silenciamento.

### Parâmetros de caminho

<ParamField path="kind" type="string" required>
  Tipo.
</ParamField>

<ParamField path="target" type="string" required>
  Alvo.
</ParamField>

### Resposta `204`

Sem corpo.

## GET `/user/me/interests`

Sinais de interesse registrados do app.

### Resposta `200`

```json
{ "retention_days": 180, "authors": [ { "name": "bia", "score": 8.5 } ], "communities": [], "post_types": [] }
```

## DELETE `/user/me/interests`

Apaga todos os sinais.

### Resposta `204`

Sem corpo.

## PATCH `/user/me/privacy`

Configurações gerais de privacidade (sem corpo devolve as atuais).

### Corpo (JSON)

<ParamField body="telemetry_post_opens" type="boolean">
  Telemetria opcional de abertura de postagens.
</ParamField>

### Resposta `200`

```json
{ "telemetry_post_opens": true }
```

## PATCH `/user/me/language`

Idioma. Sem o campo, devolve o salvo.

### Corpo (JSON)

<ParamField body="language" type="string">
  `pt`, `en`, `es` ou `fr`.
</ParamField>

### Resposta `200`

```json
{ "language": "pt" }
```

## GET `/user/me/flags`

Flags de teste ativas.

### Resposta `200`

```json
{ "algo": true }
```
