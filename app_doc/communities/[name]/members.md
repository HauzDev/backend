---
title: "Membros"
description: "Listar membros e gerenciar cargos de membros."
---

## GET `/communities/:name/members`

Membros da comunidade. Lista vazia se o app não tem acesso.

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
[ { "profile": {}, "roles": ["123"], "joined_at": "2026-12-01T10:00:00Z" } ]
```

## POST `/communities/:name/members/:username/roles`

Dá um cargo a um membro ativo. O cargo precisa estar abaixo do cargo mais alto do app. Cargo de dono e cargo protegido de app não podem ser dados.

**Permissão necessária:** *Gerenciar cargos*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

<ParamField path="username" type="string" required>
  Username do membro.
</ParamField>

### Corpo (JSON)

<ParamField body="role_id" type="integer" required>
  ID do cargo.
</ParamField>

### Resposta `204`

Sem corpo.

### Erros

| Código | Significado |
|---|---|
| `9` | Comunidade inexistente ou sem acesso. |
| `14` | Sem permissão da comunidade. |
| `18` | Comunidade suspensa. |

## DELETE `/communities/:name/members/:username/roles`

Tira um cargo de um membro (mesmas regras). O app não pode tirar de si um cargo que seja o único a conceder alguma permissão dele.

**Permissão necessária:** *Gerenciar cargos*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

<ParamField path="username" type="string" required>
  Username do membro.
</ParamField>

### Corpo (JSON)

<ParamField body="role_id" type="integer" required>
  ID do cargo.
</ParamField>

### Resposta `204`

Sem corpo.

### Erros

| Código | Significado |
|---|---|
| `9` | Comunidade inexistente ou sem acesso. |
| `14` | Sem permissão da comunidade. |
| `18` | Comunidade suspensa. |
