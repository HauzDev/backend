---
title: "Minhas comunidades"
description: "Lista e ordena as comunidades em que o app está instalado."
---

## GET `/communities`

Comunidades das quais o app faz parte (ou seja, onde está instalado), na ordem definida por `PATCH /communities`. As nunca ordenadas vêm no fim, por data de entrada.

### Resposta `200`

```json
[{ "name": "golang", "description": "Tudo sobre Go", "visibility": "PUBLIC" }]
```

## PATCH `/communities`

Move uma comunidade da lista para antes ou depois de outra. Envie só um entre `before` e `after`.

### Corpo (JSON)

<ParamField body="community" type="string" required>
  Nome da comunidade a mover.
</ParamField>

<ParamField body="before" type="string">
  Nome da comunidade que ficará depois.
</ParamField>

<ParamField body="after" type="string">
  Nome da comunidade que ficará antes.
</ParamField>

### Resposta `204`

Sem corpo.

### Erros

| Código | Significado |
|---|---|
| `400` | `before` e `after` juntos ou nenhum, ou a mesma comunidade. |
| `404` | A comunidade não está na lista. |
