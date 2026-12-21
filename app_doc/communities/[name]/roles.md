---
title: "Cargos"
description: "Criar e editar cargos da comunidade."
---

## GET `/communities/:name/roles`

Cargos da comunidade.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

### Resposta `200`

```json
[ { "id": 55, "name": "Moderador", "position": 10, "permissions": 2064, "color": 16711680 } ]
```

## POST `/communities/:name/roles`

Cria um cargo. Ele precisa ficar abaixo do cargo mais alto do app e não pode ter permissões que o app não tem.

**Permissão necessária:** *Gerenciar cargos*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

### Corpo (JSON)

<ParamField body="name" type="string" required>
  Nome.
</ParamField>

<ParamField body="position" type="integer" required>
  1 a 253 (menor = mais alto).
</ParamField>

<ParamField body="permissions" type="integer">
  Máscara de permissões.
</ParamField>

<ParamField body="color" type="integer">
  Cor RGB.
</ParamField>

<ParamField body="hoist" type="boolean">
  Mostra num grupo próprio na lista de membros.
</ParamField>

### Resposta `201`

```json
{ "id": 55, "name": "Moderador", "position": 10, "permissions": 2064, "color": 16711680 }
```

### Erros

| Código | Significado |
|---|---|
| `9` | Comunidade inexistente ou sem acesso. |
| `14` | Sem permissão da comunidade. |
| `18` | Comunidade suspensa. |

## PATCH `/communities/:name/roles/:id`

Edita um cargo (todos os campos opcionais; envie ao menos um). Cargos de dono não mudam; nos de membro (254) e convidado (255) só `permissions` muda. **Cargos protegidos de app** (`app_id`) não podem ser editados.

**Permissão necessária:** *Gerenciar cargos*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

<ParamField path="id" type="string" required>
  ID do cargo.
</ParamField>

### Corpo (JSON)

<ParamField body="name" type="string">
  Nome.
</ParamField>

<ParamField body="position" type="integer">
  Posição.
</ParamField>

<ParamField body="permissions" type="integer">
  Permissões.
</ParamField>

<ParamField body="color" type="integer">
  Cor.
</ParamField>

<ParamField body="hoist" type="boolean">
  Agrupar.
</ParamField>

### Resposta `200`

```json
{ "id": 55, "name": "Moderador", "position": 10, "permissions": 2064, "color": 16711680 }
```

### Erros

| Código | Significado |
|---|---|
| `9` | Comunidade inexistente ou sem acesso. |
| `14` | Sem permissão da comunidade. |
| `18` | Comunidade suspensa. |

## DELETE `/communities/:name/roles/:id`

Apaga um cargo. Reservados e cargos protegidos de app não podem ser apagados.

**Permissão necessária:** *Gerenciar cargos*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

<ParamField path="id" type="string" required>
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
