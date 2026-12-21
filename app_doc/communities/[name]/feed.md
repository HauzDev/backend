---
title: "Feed e eventos"
description: "Feed da comunidade e eventos."
---

## GET `/communities/:name/feed`

Feed geral da comunidade (canais que o app vê). `page=0` começa do topo; as próximas páginas continuam sem repetir.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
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
[ { "id": 291034857736212480, "type": "POST", "fragments": [], "author": {}, "community": {}, "community_channel": {} } ]
```

### Erros

| Código | Significado |
|---|---|
| `9` | Comunidade inexistente. |

## GET `/communities/:name/events`

Eventos ativos da comunidade (`starts_at` no futuro ou iniciados há menos de 90 dias), em ordem cronológica.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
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
[ { "id": 1, "type": "EVENT", "fragments": [ { "type": "EVENT", "title": "Meetup", "starts_at": "2027-01-15T22:00:00Z", "attendees": 42 } ] } ]
```

## POST `/communities/:name/events`

Cria um evento. Com `channel_id` ele é anunciado (repost) no canal e o app precisa poder postar nele.

**Permissão necessária:** *Gerenciar eventos*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

### Corpo (JSON)

<ParamField body="title" type="string" required>
  Até 200 caracteres.
</ParamField>

<ParamField body="content" type="string">
  Descrição, até 2000.
</ParamField>

<ParamField body="starts_at" type="string" required>
  Data ISO 8601 no futuro, até 365 dias.
</ParamField>

<ParamField body="location" type="string">
  Até 200.
</ParamField>

<ParamField body="channel_id" type="integer">
  Canal do anúncio.
</ParamField>

### Resposta `201`

```json
{ "post": { "id": 1, "type": "EVENT", "fragments": [] } }
```

### Erros

| Código | Significado |
|---|---|
| `1003` | Campos ou canal inválidos. |
| `14` | Sem permissão da comunidade. |
