---
title: "Canais"
description: "Criar, listar, mover e configurar permissões de canais."
---

## GET `/communities/:name/channels`

Canais que o app pode ver.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

### Resposta `200`

```json
[ { "id": 77, "type": 1, "name": "geral", "parent_id": 70, "permissions": 1023, "position": 1 } ]
```

### Erros

| Código | Significado |
|---|---|
| `9` | Comunidade inexistente. |

## POST `/communities/:name/channels`

Cria um canal ou categoria.

**Permissão necessária:** *Gerenciar canais* (e também na categoria pai, se houver).

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

### Corpo (JSON)

<ParamField body="name" type="string" required>
  Nome do canal.
</ParamField>

<ParamField body="type" type="integer" required>
  `1` fórum, `2` categoria, `3` link.
</ParamField>

<ParamField body="parent_id" type="integer">
  Categoria pai (não vale para `type` 2).
</ParamField>

<ParamField body="url" type="string">
  Destino, só em canais de link.
</ParamField>

### Resposta `201`

```json
{ "id": 77, "type": 1, "name": "geral", "parent_id": 70, "permissions": 1023, "position": 1 }
```

### Erros

| Código | Significado |
|---|---|
| `9` | Comunidade inexistente ou sem acesso. |
| `14` | Sem permissão da comunidade. |
| `18` | Comunidade suspensa. |

## PATCH `/communities/:name/channels`

Muda um canal ou categoria de lugar.

**Permissão necessária:** *Gerenciar canais*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

### Corpo (JSON)

<ParamField body="channel_id" type="integer" required>
  Canal a mover.
</ParamField>

<ParamField body="before_id" type="integer">
  Fica antes deste.
</ParamField>

<ParamField body="after_id" type="integer">
  Fica depois deste.
</ParamField>

<ParamField body="parent_id" type="integer">
  Nova categoria.
</ParamField>

<ParamField body="root" type="boolean">
  `true` tira da categoria.
</ParamField>

### Resposta `204`

Sem corpo.

### Erros

| Código | Significado |
|---|---|
| `5` | Combinação inválida (categoria dentro de categoria, por exemplo). |
| `1001` | Canal não existe. |
| `9` | Comunidade inexistente ou sem acesso. |
| `14` | Sem permissão da comunidade. |
| `18` | Comunidade suspensa. |

## GET `/communities/:name/channels/:id`

Um canal.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

<ParamField path="id" type="string" required>
  ID do canal.
</ParamField>

### Resposta `200`

```json
{ "id": 77, "type": 1, "name": "geral", "parent_id": 70, "permissions": 1023, "position": 1 }
```

### Erros

| Código | Significado |
|---|---|
| `1001` | Canal não existe ou o app não pode vê-lo. |

## PATCH `/communities/:name/channels/:id`

Renomeia ou muda a categoria do canal.

**Permissão necessária:** *Gerenciar canais*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

<ParamField path="id" type="string" required>
  ID do canal.
</ParamField>

### Corpo (JSON)

<ParamField body="name" type="string">
  Novo nome.
</ParamField>

<ParamField body="parent_id" type="integer">
  Nova categoria (categoria não entra em categoria).
</ParamField>

### Resposta `200`

```json
{ "id": 77, "type": 1, "name": "novo-nome", "parent_id": 70 }
```

### Erros

| Código | Significado |
|---|---|
| `9` | Comunidade inexistente ou sem acesso. |
| `14` | Sem permissão da comunidade. |
| `18` | Comunidade suspensa. |

## DELETE `/communities/:name/channels/:id`

Apaga o canal.

**Permissão necessária:** *Gerenciar canais*.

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
| `9` | Comunidade inexistente ou sem acesso. |
| `14` | Sem permissão da comunidade. |
| `18` | Comunidade suspensa. |

## GET `/communities/:name/channels/:id/permissions`

Overrides de permissão do canal, por cargo e por membro.

**Permissão necessária:** *Gerenciar canais* no canal.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

<ParamField path="id" type="string" required>
  ID do canal.
</ParamField>

### Resposta `200`

```json
{
  "role_permissions": [ { "allowed_perms": 2, "denied_perms": 4, "community_role": {}, "community_channel": {} } ],
  "member_permissions": [ { "allowed_perms": 0, "denied_perms": 2, "community_member": {}, "community_channel": {} } ]
}
```

### Erros

| Código | Significado |
|---|---|
| `9` | Comunidade inexistente ou sem acesso. |
| `14` | Sem permissão da comunidade. |
| `18` | Comunidade suspensa. |

## PATCH `/communities/:name/channels/:id/permissions`

Define o override de **um** cargo ou membro no canal. Só pode conceder permissões que o app tem, e não pode negar as dele. O alvo precisa estar abaixo do app na hierarquia.

**Permissão necessária:** *Gerenciar canais*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

<ParamField path="id" type="string" required>
  ID do canal.
</ParamField>

### Corpo (JSON)

<ParamField body="role_id" type="integer">
  Cargo alvo (ou `profile_id`).
</ParamField>

<ParamField body="profile_id" type="integer">
  Perfil alvo (no lugar de `role_id`).
</ParamField>

<ParamField body="allowed_perms" type="integer">
  Máscara de permissões permitidas.
</ParamField>

<ParamField body="denied_perms" type="integer">
  Máscara de permissões negadas.
</ParamField>

### Resposta `200`

```json
{ "allowed_perms": 2, "denied_perms": 4 }
```

Se `allowed_perms` e `denied_perms` forem `0`, o override é removido e a resposta é `204`.

### Erros

| Código | Significado |
|---|---|
| `9` | Comunidade inexistente ou sem acesso. |
| `14` | Sem permissão da comunidade. |
| `18` | Comunidade suspensa. |

## GET `/communities/:name/channels/:id/feed`

Feed de um canal. Paginação do feed: `page=0` começa do topo; `page=1, 2...` continuam sem repetir o que veio (o servidor guarda por 6 h). Uma página pode vir com menos itens que `limit`; vazia: acabou.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

<ParamField path="id" type="string" required>
  ID do canal.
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
[ { "id": 291034857736212480, "type": "POST", "fragments": [], "author": {} } ]
```

### Erros

| Código | Significado |
|---|---|
| `1001` | Canal não existe ou não visível. |
