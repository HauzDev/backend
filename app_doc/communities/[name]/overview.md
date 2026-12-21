---
title: "Comunidade"
description: "Dados, avatar, banner, sidebar e avisos em tempo real."
---

## GET `/communities/:name`

Dados da comunidade e o registro de membro do app (`me`), se houver.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

### Resposta `200`

```json
{ "name": "golang", "description": "Tudo sobre Go", "visibility": "PUBLIC", "me": { "roles": ["55"], "joined_at": "2026-12-01T10:00:00Z" } }
```

### Erros

| Código | Significado |
|---|---|
| `9` | Comunidade inexistente. |

## PATCH `/communities/:name`

Muda nome, descrição e/ou visibilidade. Envie ao menos um campo. Depois de renomear, as rotas usam o novo nome.

**Permissão necessária:** *Gerenciar comunidade* (descrição) ou *Admin* (nome e visibilidade).

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

### Corpo (JSON)

<ParamField body="name" type="string">
  Novo nome.
</ParamField>

<ParamField body="description" type="string">
  Até 700 bytes; vazia apaga.
</ParamField>

<ParamField body="visibility" type="string">
  `PUBLIC`, `AUTHED` ou `PRIVATE`.
</ParamField>

### Resposta `200`

```json
{ "name": "golang", "description": "Tudo sobre Go", "visibility": "PUBLIC" }
```

Deixar de ser `PRIVATE` aceita os pedidos de entrada pendentes.

### Erros

| Código | Significado |
|---|---|
| `1001` | Nome em uso ou reservado. |
| `9` | Comunidade inexistente ou sem acesso. |
| `14` | Sem permissão da comunidade. |
| `18` | Comunidade suspensa. |

## POST `/communities/:name/leave`

O app sai da comunidade. Isso o desinstala e apaga o cargo protegido dele, se houver.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

### Resposta `204`

Sem corpo.

### Erros

| Código | Significado |
|---|---|
| `9` | Comunidade inexistente. |

## PUT `/communities/:name/avatar`

Troca o avatar. O **corpo da requisição é o arquivo da imagem** (não JSON).

**Permissão necessária:** *Gerenciar comunidade*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

### Resposta `200`

```json
{ "avatar": "chave-da-imagem" }
```

### Erros

| Código | Significado |
|---|---|
| `9` | Comunidade inexistente ou sem acesso. |
| `14` | Sem permissão da comunidade. |
| `18` | Comunidade suspensa. |

## PUT `/communities/:name/banner`

Troca o banner. O corpo é o arquivo da imagem.

**Permissão necessária:** *Gerenciar comunidade*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

### Resposta `200`

```json
{ "banner": "chave-da-imagem" }
```

### Erros

| Código | Significado |
|---|---|
| `9` | Comunidade inexistente ou sem acesso. |
| `14` | Sem permissão da comunidade. |
| `18` | Comunidade suspensa. |

## GET `/communities/:name/sidebar`

Contadores e lista de membros da barra lateral.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

### Parâmetros de query

<ParamField query="channel_id" type="integer">
  Restringe a quem vê o canal.
</ParamField>

### Resposta `200`

```json
{
  "total": 120,
  "online": 14,
  "online_only": false,
  "members": [ { "profile": {}, "joined_at": "...", "presence": "online" } ],
  "hoisted_roles": [ { "id": 55, "name": "Moderador", "position": 10, "permissions": 2064 } ]
}
```

### Erros

| Código | Significado |
|---|---|
| `14` | Não vê nenhum canal (ou o canal pedido). |

## POST `/communities/:name/seen`

Marca como lidos todos os canais que o app vê na comunidade.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

### Resposta `204`

Sem corpo.

## POST `/communities/:name/channels/:id/seen`

Marca um canal como lido.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

<ParamField path="id" type="string" required>
  ID do canal.
</ParamField>

### Resposta `204`

Sem corpo.

### Erros

| Código | Significado |
|---|---|
| `1001` | Canal não existe ou não é visível. |

## GET `/communities/:name/ws`

WebSocket que avisa o que mudou na comunidade, **sem os dados**: busque de novo pela API. Mensagens: `{ "type": "ready" }` e `{ "type": "changed", "kind": "community|channels|roles|members|presence" }`. Fechamento `4001`: acesso encerrado.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

### Resposta `101`

```json
{ "type": "changed", "kind": "members" }
```
