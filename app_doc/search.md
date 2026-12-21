---
title: "Busca"
description: "Pesquisar postagens, comentários e perfis."
---

## GET `/search/posts`

Busca postagens por texto.

### Parâmetros de query

<ParamField query="q" type="string" required>
  1 a 100 caracteres.
</ParamField>

<ParamField query="limit" type="integer">
  1 a 50 (padrão 20).
</ParamField>

<ParamField query="community" type="string">
  Restringe a uma comunidade.
</ParamField>

<ParamField query="channel" type="integer">
  Restringe a um canal.
</ParamField>

### Resposta `200`

```json
[{ "id": 291034857736212480, "type": "POST", "title": "Olá", "fragments": [ { "id": 1, "type": "TEXT", "content": "Texto" } ], "author": {}, "score": 0, "created_at": "2026-12-18T12:00:00Z", "updated_at": "2026-12-18T12:00:00Z" }]
```

O resultado só inclui postagens que o app pode ver (comunidades onde está instalado e as próprias).

### Erros

| Código | Significado |
|---|---|
| `5` | Parâmetros inválidos. |

## GET `/search/comments`

Busca comentários por texto. Mesmos parâmetros e filtro de `/search/posts`.

### Parâmetros de query

<ParamField query="q" type="string" required>
  1 a 100 caracteres.
</ParamField>

<ParamField query="limit" type="integer">
  1 a 50.
</ParamField>

<ParamField query="community" type="string">
  Comunidade.
</ParamField>

<ParamField query="channel" type="integer">
  Canal.
</ParamField>

### Resposta `200`

```json
[{ "id": 291034857736212480, "type": "POST", "title": "Olá", "fragments": [ { "id": 1, "type": "TEXT", "content": "Texto" } ], "author": {}, "score": 0, "created_at": "2026-12-18T12:00:00Z", "updated_at": "2026-12-18T12:00:00Z" }]
```

## GET `/search/profiles`

Busca perfis por username ou nome.

### Parâmetros de query

<ParamField query="q" type="string" required>
  1 a 100 caracteres.
</ParamField>

<ParamField query="limit" type="integer">
  1 a 50.
</ParamField>

### Resposta `200`

```json
[ { "profile_id": 1, "username": "bia", "name": "Bia", "verification": "", "is_private": false, "avatar": "" } ]
```

Para apps, só aparecem perfis que interagiram com o app ou dividem uma comunidade com ele.
