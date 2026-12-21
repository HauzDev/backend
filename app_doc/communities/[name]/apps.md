---
title: "Apps instalados"
description: "Instalar, listar e remover apps da comunidade."
---

## GET `/communities/:name/apps`

Apps instalados na comunidade.

**Permissão necessária:** *Gerenciar apps*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

### Resposta `200`

```json
[ { "id": 291034857736212480, "profile": {}, "public": true, "verified": false, "permissions": 2, "communities": 12 } ]
```

## POST `/communities/:name/apps/:id`

Instala um app. Se `permissions` não for `0`, só valem as que quem instala também tem, e o app ganha um **cargo protegido**. Quem instala precisa poder instalar o app (público, criador, whitelist ou *Gerenciar apps* na organização do app).

**Permissão necessária:** *Gerenciar apps*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

<ParamField path="id" type="string" required>
  ID do app.
</ParamField>

### Corpo (JSON)

<ParamField body="permissions" type="integer">
  Máscara de permissões dadas ao app. Ausente: as que o app pede (`permissions` do objeto do app). Só valem as que quem instala também tem.
</ParamField>

### Resposta `204`

Sem corpo.

### Erros

| Código | Significado |
|---|---|
| `21` | Limite: 20 apps na comunidade, ou o app já está em 40 comunidades (130 se verificado). |
| `23` | App inexistente ou privado sem autorização. |
| `5` | App já instalado. |
| `9` | Comunidade inexistente ou sem acesso. |
| `14` | Sem permissão da comunidade. |
| `18` | Comunidade suspensa. |

## DELETE `/communities/:name/apps/:id`

Desinstala o app: ele sai da comunidade e perde o cargo protegido.

**Permissão necessária:** *Gerenciar apps*.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

<ParamField path="id" type="string" required>
  ID do app.
</ParamField>

### Resposta `204`

Sem corpo.

### Erros

| Código | Significado |
|---|---|
| `23` | O app não está instalado. |
| `9` | Comunidade inexistente ou sem acesso. |
| `14` | Sem permissão da comunidade. |
| `18` | Comunidade suspensa. |
