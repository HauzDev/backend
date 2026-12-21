---
title: "Regras"
description: "Ler, definir e aceitar regras de comunidade e de canal."
---

## GET `/communities/:name/rules`

Regras da comunidade e (opcional) de um canal, com o estado de aceite de quem pergunta.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

### Parâmetros de query

<ParamField query="channel_id" type="integer">
  Canal para ler as regras dele também.
</ParamField>

### Resposta `200`

```json
{ "community": { "rules": [ { "title": "Respeito", "description": "...", "subrules": [] } ], "version": 3, "accepted": true }, "channel": null }
```

### Erros

| Código | Significado |
|---|---|
| `1001` | Canal não existe. |

## PUT `/communities/:name/rules`

Define as regras. Cada mudança sobe a versão e obriga a aceitar de novo.

**Permissão necessária:** *Gerenciar comunidade* (comunidade) ou *Gerenciar canais* no canal (canal).

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

### Corpo (JSON)

<ParamField body="channel_id" type="integer">
  0 ou ausente: regras da comunidade.
</ParamField>

<ParamField body="rules" type="array" required>
  Lista de `{ title, description?, subrules? }` (um nível de subregras).
</ParamField>

### Resposta `204`

Sem corpo.

### Erros

| Código | Significado |
|---|---|
| `9` | Comunidade inexistente ou sem acesso. |
| `14` | Sem permissão da comunidade. |
| `18` | Comunidade suspensa. |

## POST `/communities/:name/rules/accept`

Aceita as regras na versão atual.

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

### Corpo (JSON)

<ParamField body="channel_id" type="integer">
  Canal, se for regra de canal.
</ParamField>

<ParamField body="community_version" type="integer" required>
  Versão das regras da comunidade.
</ParamField>

<ParamField body="channel_version" type="integer">
  Versão das regras do canal.
</ParamField>

### Resposta `204`

Sem corpo.

### Erros

| Código | Significado |
|---|---|
| `409` | As regras mudaram: leia de novo e aceite a nova versão. |
