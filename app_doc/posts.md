---
title: "Postagens"
description: "Criar, editar, comentar, votar e participar de enquetes."
---

## POST `/posts`

Cria uma postagem ou um comentário (com `parent_id`). Eventos não são criados aqui (veja [Eventos](/events)). O app só posta no próprio perfil e em comunidades que o instalaram.

### Corpo (JSON)

<ParamField body="title" type="string">
  Opcional, até 300 caracteres.
</ParamField>

<ParamField body="data" type="array" required>
  Fragmentos. `{ "type": "TEXT", "content": "..." }` ou `{ "type": "POLL", "title": "...", "options": ["A", "B"], "ends_at": 1440 }` (`ends_at` em minutos, 1 a 50400; de 2 a 10 opções). Até 5000 caracteres de texto.
</ParamField>

<ParamField body="parent_id" type="integer">
  Responde a uma postagem (comentário).
</ParamField>

<ParamField body="community" type="string">
  Nome da comunidade, para postar nela.
</ParamField>

<ParamField body="channel_id" type="integer">
  Canal. Obrigatório com `community` (comentários usam o canal da postagem pai).
</ParamField>

### Resposta `201`

```json
{ "post": { "id": 291034857736212480, "type": "POST", "title": "Olá", "fragments": [ { "id": 1, "type": "TEXT", "content": "Texto" } ], "author": {}, "score": 0, "created_at": "2026-12-18T12:00:00Z", "updated_at": "2026-12-18T12:00:00Z" } }
```

### Erros

| Código | Significado |
|---|---|
| `1001` | Dados inválidos (fragmento malformado...). |
| `1002` | Mais de 5000 caracteres de texto. |
| `1003` | O autor da postagem pai não aceita seus comentários. |
| `1004` | Postagem em comunidade sem `channel_id`. |
| `10` | Bloqueado pela automoderação. |
| `14` | Sem permissão no canal. |
| `11` | Postagem pai inexistente ou invisível. |

## GET `/posts/:id`

Uma postagem. Resultados de enquete ficam ocultos até o app votar.

### Parâmetros de caminho

<ParamField path="id" type="string" required>
  ID da postagem.
</ParamField>

### Resposta `200`

```json
{ "id": 291034857736212480, "type": "POST", "title": "Olá", "fragments": [ { "id": 1, "type": "TEXT", "content": "Texto" } ], "author": {}, "score": 0, "created_at": "2026-12-18T12:00:00Z", "updated_at": "2026-12-18T12:00:00Z" }
```

### Erros

| Código | Significado |
|---|---|
| `11` | Não existe ou o app não pode vê-la. |

## PATCH `/posts/:id`

Edita uma postagem do app (`POST` ou `QUOTE`). Envie `title`, `data` ou os dois; `data` substitui todos os fragmentos.

### Parâmetros de caminho

<ParamField path="id" type="string" required>
  ID da postagem.
</ParamField>

### Corpo (JSON)

<ParamField body="title" type="string">
  Novo título (até 300).
</ParamField>

<ParamField body="data" type="array">
  Novos fragmentos.
</ParamField>

### Resposta `200`

```json
{ "post": { "id": 291034857736212480, "type": "POST", "title": "Olá", "fragments": [ { "id": 1, "type": "TEXT", "content": "Texto" } ], "author": {}, "score": 0, "created_at": "2026-12-18T12:00:00Z", "updated_at": "2026-12-18T12:00:00Z" } }
```

### Erros

| Código | Significado |
|---|---|
| `1001` | Dados inválidos. |
| `1002` | Mais de 5000 caracteres. |
| `1003` | Tipo não editável (`REPOST`, `GITHUB`, `EVENT`). |
| `1004` | Postagem com enquete: só o título muda. |
| `12` | A postagem não é do app. |

## DELETE `/posts/:id`

Apaga uma postagem do app. Eventos de comunidade exigem *Gerenciar eventos*.

### Parâmetros de caminho

<ParamField path="id" type="string" required>
  ID da postagem.
</ParamField>

### Resposta `200`

```json
{ "deleted": true }
```

### Erros

| Código | Significado |
|---|---|
| `1001` | Postagem não existe. |
| `12` | A postagem não é do app. |
| `14` | Sem permissão da comunidade (eventos). |

## GET `/posts/:id/comments`

Comentários, do mais antigo para o mais novo.

### Parâmetros de caminho

<ParamField path="id" type="string" required>
  ID da postagem.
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
[{ "id": 291034857736212480, "type": "POST", "title": "Olá", "fragments": [ { "id": 1, "type": "TEXT", "content": "Texto" } ], "author": {}, "score": 0, "created_at": "2026-12-18T12:00:00Z", "updated_at": "2026-12-18T12:00:00Z" }]
```

## POST `/posts/:id/repost`

Reposta. Sem `community` vai para o perfil do app; com ela, `channel_id` é obrigatório e o app precisa poder postar no canal. Postagem de comunidade privada só pode ser repostada na própria comunidade (ou no perfil).

### Parâmetros de caminho

<ParamField path="id" type="string" required>
  ID da postagem.
</ParamField>

### Corpo (JSON)

<ParamField body="community" type="string">
  Comunidade de destino.
</ParamField>

<ParamField body="channel_id" type="integer">
  Canal de destino.
</ParamField>

### Resposta `201`

```json
{ "post": { "type": "REPOST", "parent_id": 291034857736212480 } }
```

### Erros

| Código | Significado |
|---|---|
| `14` | Sem permissão no canal (repostar de outra comunidade exige *Repostar/citar de outras comunidades*). |

## POST `/posts/:id/quote`

Cita uma postagem. Mesmas regras do repost; `EVENT` não é aceito.

### Parâmetros de caminho

<ParamField path="id" type="string" required>
  ID da postagem.
</ParamField>

### Corpo (JSON)

<ParamField body="title" type="string">
  Título.
</ParamField>

<ParamField body="data" type="array">
  Fragmentos.
</ParamField>

<ParamField body="community" type="string">
  Comunidade de destino.
</ParamField>

<ParamField body="channel_id" type="integer">
  Canal de destino.
</ParamField>

### Resposta `201`

```json
{ "post": { "type": "QUOTE", "parent_id": 291034857736212480 } }
```

### Erros

| Código | Significado |
|---|---|
| `1001` | Dados inválidos. |
| `1002` | Mais de 5000 caracteres. |

## POST `/posts/:id/like`

Vota na postagem.

### Parâmetros de caminho

<ParamField path="id" type="string" required>
  ID da postagem.
</ParamField>

### Corpo (JSON)

<ParamField body="type" type="string" required>
  `UPVOTE` ou `DOWNVOTE`.
</ParamField>

### Resposta `201`

```json
{ "liked": true }
```

### Erros

| Código | Significado |
|---|---|
| `1001` | O app já votou. |

## PATCH `/posts/:id/like`

Troca o voto.

### Parâmetros de caminho

<ParamField path="id" type="string" required>
  ID da postagem.
</ParamField>

### Corpo (JSON)

<ParamField body="type" type="string" required>
  `UPVOTE` ou `DOWNVOTE`.
</ParamField>

### Resposta `201`

```json
{ "changed": true }
```

### Erros

| Código | Significado |
|---|---|
| `1001` | O app não votou. |
| `1002` | O tipo já era esse. |

## DELETE `/posts/:id/like`

Remove o voto.

### Parâmetros de caminho

<ParamField path="id" type="string" required>
  ID da postagem.
</ParamField>

### Resposta `201`

```json
{ "deleted": true }
```

### Erros

| Código | Significado |
|---|---|
| `1001` | O app não votou. |

## POST `/posts/:id/polls/:fragment-id/vote`

Vota numa enquete.

### Parâmetros de caminho

<ParamField path="id" type="string" required>
  ID da postagem.
</ParamField>

<ParamField path="fragment-id" type="string" required>
  ID do fragmento da enquete.
</ParamField>

### Corpo (JSON)

<ParamField body="option_id" type="integer" required>
  ID da opção.
</ParamField>

### Resposta `200`

```json
{ "voted": true, "timestamp": "2026-12-18T12:00:00Z" }
```

### Erros

| Código | Significado |
|---|---|
| `1001` | Fragmento não existe ou não é enquete. |
| `1002` | Opção não é dessa enquete. |
| `1003` | O app já votou. |
| `1004` | A enquete já acabou. |

## GET `/posts/:id/polls/:fragment-id/votes`

Resultado de uma enquete. Liberado para quem votou, para o autor e para todos depois que acaba.

### Parâmetros de caminho

<ParamField path="id" type="string" required>
  ID da postagem.
</ParamField>

<ParamField path="fragment-id" type="string" required>
  ID do fragmento da enquete.
</ParamField>

### Resposta `200`

```json
{
  "fragment_id": 2,
  "title": "Qual linguagem?",
  "ended": false,
  "ends_at": "2026-12-20T12:00:00Z",
  "total": 30,
  "my_vote": 10,
  "options": [ { "id": 10, "option": "Go", "votes": 18 }, { "id": 11, "option": "Rust", "votes": 12 } ]
}
```

### Erros

| Código | Significado |
|---|---|
| `1001` | Fragmento não existe ou não é enquete. |
| `1002` | Resultado ainda oculto. |

## POST `/posts/:id/report`

Denuncia uma postagem.

### Parâmetros de caminho

<ParamField path="id" type="string" required>
  ID da postagem.
</ParamField>

### Corpo (JSON)

<ParamField body="reason" type="string" required>
  `SPAM`, `HARASSMENT`, `HATE`, `SEXUAL`, `VIOLENCE`, `ILLEGAL`, `IMPERSONATION` ou `OTHER`.
</ParamField>

<ParamField body="details" type="string">
  Até 1000 caracteres.
</ParamField>

### Resposta `204`

Sem corpo.

### Erros

| Código | Significado |
|---|---|
| `1002` | Já existe uma denúncia em aberto para esse alvo. |

## POST `/posts/:id/seen`

Marca uma postagem como vista (histórico).

### Parâmetros de caminho

<ParamField path="id" type="string" required>
  ID da postagem.
</ParamField>

### Resposta `204`

Sem corpo.

## POST `/posts/seen`

Marca várias postagens como vistas.

### Corpo (JSON)

<ParamField body="post_ids" type="array" required>
  Até 100 IDs (texto).
</ParamField>

### Resposta `204`

Sem corpo.
