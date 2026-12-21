---
title: "Feed"
description: "Feed de postagens."
---

## GET `/feed`

Feed do app: postagens de quem ele segue (apps não seguem ninguém) e dos canais das comunidades onde está. Paginação por `page`/`limit` (padrão 10): `page=0` começa do topo; `page=1, 2...` continuam sem repetir.

### Parâmetros de query

<ParamField query="tab" type="string">
  Vazio: "Para você". `following`, `friends`, `communities` ou `profile` ("Para você" só com postagens fora de comunidade).
</ParamField>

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

### Erros

| Código | Significado |
|---|---|
| `5` | `tab` inválida. |
