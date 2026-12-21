---
title: "Moderação"
description: "Banir, mutar, expulsar, pedidos de entrada, denúncias e auditoria."
---

## DELETE `/communities/:name/mod/post/:id`

Oculta uma postagem da comunidade.

**Permissão necessária:** *Apagar postagens de outros*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

<ParamField path="id" type="string" required>
  ID da postagem.
</ParamField>

### Resposta `204`

Sem corpo.

### Erros

| Código | Significado |
|---|---|
| `9` | Comunidade inexistente ou sem acesso. |
| `14` | Sem permissão da comunidade. |
| `18` | Comunidade suspensa. |

## POST `/communities/:name/mod/post/:id/restore`

Restaura uma postagem ocultada pela comunidade (não as apagadas pelo autor ou pela plataforma).

**Permissão necessária:** *Apagar postagens de outros*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

<ParamField path="id" type="string" required>
  ID da postagem.
</ParamField>

### Resposta `204`

Sem corpo.

### Erros

| Código | Significado |
|---|---|
| `9` | Comunidade inexistente ou sem acesso. |
| `14` | Sem permissão da comunidade. |
| `18` | Comunidade suspensa. |

## POST `/communities/:name/mod/user/:username/ban`

Bloqueia entrar e interagir (permanente). Só atinge quem está abaixo do app na hierarquia (o dono nunca é alvo). Fica na auditoria.

**Permissão necessária:** *Gerenciar membros*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

<ParamField path="username" type="string" required>
  Username do alvo.
</ParamField>

### Corpo (JSON)

<ParamField body="reason" type="string">
  Motivo, até 500 caracteres.
</ParamField>

### Resposta `204`

Sem corpo.

### Erros

| Código | Significado |
|---|---|
| `1001` | Perfil não existe ou é o próprio app. |
| `9` | Comunidade inexistente ou sem acesso. |
| `14` | Sem permissão da comunidade. |
| `18` | Comunidade suspensa. |

## POST `/communities/:name/mod/user/:username/unban`

Tira o banimento; a pessoa precisa entrar de novo. Só atinge quem está abaixo do app na hierarquia (o dono nunca é alvo). Fica na auditoria.

**Permissão necessária:** *Gerenciar membros*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

<ParamField path="username" type="string" required>
  Username do alvo.
</ParamField>

### Corpo (JSON)

<ParamField body="reason" type="string">
  Motivo, até 500 caracteres.
</ParamField>

### Resposta `204`

Sem corpo.

### Erros

| Código | Significado |
|---|---|
| `1001` | Perfil não existe ou é o próprio app. |
| `9` | Comunidade inexistente ou sem acesso. |
| `14` | Sem permissão da comunidade. |
| `18` | Comunidade suspensa. |

## POST `/communities/:name/mod/user/:username/kick`

Tira da comunidade. Só atinge quem está abaixo do app na hierarquia (o dono nunca é alvo). Fica na auditoria.

**Permissão necessária:** *Gerenciar membros*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

<ParamField path="username" type="string" required>
  Username do alvo.
</ParamField>

### Corpo (JSON)

<ParamField body="reason" type="string">
  Motivo, até 500 caracteres.
</ParamField>

### Resposta `204`

Sem corpo.

### Erros

| Código | Significado |
|---|---|
| `1001` | Perfil não existe ou é o próprio app. |
| `9` | Comunidade inexistente ou sem acesso. |
| `14` | Sem permissão da comunidade. |
| `18` | Comunidade suspensa. |

## POST `/communities/:name/mod/user/:username/mute`

Impede interagir por um tempo. Só atinge quem está abaixo do app na hierarquia (o dono nunca é alvo). Fica na auditoria.

**Permissão necessária:** *Gerenciar membros*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

<ParamField path="username" type="string" required>
  Username do alvo.
</ParamField>

### Corpo (JSON)

<ParamField body="reason" type="string">
  Motivo, até 500 caracteres.
</ParamField>

<ParamField body="duration_minutes" type="integer" required>
  Duração em minutos, 1 a 525600.
</ParamField>

### Resposta `204`

Sem corpo.

### Erros

| Código | Significado |
|---|---|
| `1001` | Perfil não existe ou é o próprio app. |
| `9` | Comunidade inexistente ou sem acesso. |
| `14` | Sem permissão da comunidade. |
| `18` | Comunidade suspensa. |

## POST `/communities/:name/mod/user/:username/unmute`

Tira o mute. Só atinge quem está abaixo do app na hierarquia (o dono nunca é alvo). Fica na auditoria.

**Permissão necessária:** *Gerenciar membros*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

<ParamField path="username" type="string" required>
  Username do alvo.
</ParamField>

### Corpo (JSON)

<ParamField body="reason" type="string">
  Motivo, até 500 caracteres.
</ParamField>

### Resposta `204`

Sem corpo.

### Erros

| Código | Significado |
|---|---|
| `1001` | Perfil não existe ou é o próprio app. |
| `9` | Comunidade inexistente ou sem acesso. |
| `14` | Sem permissão da comunidade. |
| `18` | Comunidade suspensa. |

## GET `/communities/:name/mod/bans`

Banidos da comunidade.

**Permissão necessária:** *Gerenciar membros*.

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
[ { "profile": {}, "reason": "Spam", "banned_until": null } ]
```

## GET `/communities/:name/mod/requests`

Pedidos para entrar em comunidade privada.

**Permissão necessária:** *Gerenciar membros*.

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
[ { "profile": {}, "joined_at": "2026-12-18T12:00:00Z" } ]
```

## POST `/communities/:name/mod/requests/:username/approve`

Aprova um pedido de entrada.

**Permissão necessária:** *Gerenciar membros*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

<ParamField path="username" type="string" required>
  Username de quem pediu.
</ParamField>

### Resposta `204`

Sem corpo.

### Erros

| Código | Significado |
|---|---|
| `1001` | Não há pedido desse perfil. |

## POST `/communities/:name/mod/requests/:username/reject`

Recusa um pedido de entrada.

**Permissão necessária:** *Gerenciar membros*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

<ParamField path="username" type="string" required>
  Username de quem pediu.
</ParamField>

### Resposta `204`

Sem corpo.

### Erros

| Código | Significado |
|---|---|
| `1001` | Não há pedido desse perfil. |

## GET `/communities/:name/mod/reports`

Denúncias de postagens da comunidade (sem mostrar quem denunciou). Fila separada da plataforma.

**Permissão necessária:** *Apagar postagens de outros*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

### Parâmetros de query

<ParamField query="status" type="string">
  `OPEN` (padrão), `RESOLVED` ou `DISMISSED`.
</ParamField>

<ParamField query="page" type="integer">
  Página, a partir de 0 (padrão 0).
</ParamField>

<ParamField query="limit" type="integer">
  Itens por página (padrão 20, máximo 50).
</ParamField>

### Resposta `200`

```json
[ { "id": 1, "target_type": "POST", "post_id": 291034857736212480, "reason": "SPAM", "details": "...", "status": "OPEN", "community_status": "OPEN", "post": {}, "created_at": "..." } ]
```

## PATCH `/communities/:name/mod/reports/:id`

Trata uma denúncia. Não tira a denúncia da fila da plataforma.

**Permissão necessária:** *Apagar postagens de outros*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

<ParamField path="id" type="string" required>
  ID da denúncia.
</ParamField>

### Corpo (JSON)

<ParamField body="status" type="string" required>
  `RESOLVED` ou `DISMISSED`.
</ParamField>

<ParamField body="note" type="string">
  Observação opcional.
</ParamField>

### Resposta `204`

Sem corpo.

## GET `/communities/:name/audit-logs`

Auditoria da comunidade, do mais recente para o mais antigo (`limit` padrão 50).

**Permissão necessária:** *Ver auditoria*.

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
[ { "id": 1, "action_flag": 2, "action": "user_banned", "metadata": "{}", "author": {}, "created_at": "..." } ]
```
