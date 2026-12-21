---
title: "Pesquisar comunidades"
description: "Busca por nome ou descrição."
---

## GET `/communities/search`

Pesquisa comunidades por nome ou descrição, inclusive privadas (encontrar não dá acesso). Para apps, o resultado é filtrado pelas comunidades em que o app está instalado.

### Parâmetros de query

<ParamField query="q" type="string" required>
  Texto da busca, 1 a 100 caracteres.
</ParamField>

<ParamField query="limit" type="integer">
  1 a 50 (padrão 20).
</ParamField>

### Resposta `200`

```json
[{ "name": "golang", "description": "Tudo sobre Go", "visibility": "PUBLIC" }]
```

### Erros

| Código | Significado |
|---|---|
| `5` | `q` ou `limit` inválido. |
