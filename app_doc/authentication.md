---
title: "Autenticação"
description: "Token do app, ratelimit e sessões."
---


Base: `https://[DOMAIN]/api/v1`. Corpo e resposta em JSON (`Content-Type: application/json`).

## Token

Cada app tem **um único token**, no formato:

```
App [ID].[Segredo]
```

Envie-o no cookie `Authorization` ou no cabeçalho `Authorization`:

```bash
curl https://hauz.dev/api/v1/user/profile \
  -H "Authorization: App 291034857736212480.k3J8...Zq"
```

- O token é mostrado **uma única vez**: ao criar o app em [hauz.dev/apps](https://hauz.dev/apps) e sempre que for resetado. Guarde-o como um segredo (variável de ambiente, cofre); nunca no código nem em repositório.
- Não há validade: ele vale até ser resetado, invalidado ou o app ser apagado.
- **Resetar o token** (em hauz.dev/apps) exige a permissão *Resetar token de app* na organização, pede o OTP ou a passkey da conta, se ela tiver, e gera um novo, o anterior para de funcionar na hora e **os WebSockets abertos com ele são encerrados** (código `4001`).
- Com mais de **150 sessões simultâneas** no gateway, o token é invalidado automaticamente e todos os membros da organização são notificados.
- Token inválido ou invalidado: HTTP 401, `code: 1`.

## Ratelimit

O limite é **individual por app** (por token). Ao passar dele a rota responde HTTP `429`:

```json
{ "code": 4, "end_at": 1797208212000, "timestamp": "2026-12-18T12:00:00Z" }
```

`end_at` é quando a próxima requisição volta a ser aceita (Unix em ms); o mesmo tempo, em segundos, vem no cabeçalho `Retry-After`. Os valores podem mudar: use `end_at` em vez de fixar números no código.

## IDs

IDs são inteiros de 64 bits (snowflake) e passam de `Number.MAX_SAFE_INTEGER`. Em JavaScript use um parser que preserve inteiros grandes (ex.: `json-bigint`) ou trate IDs como texto.

## Paginação

Listas aceitam `page` (a partir de 0) e `limit` (padrão 20, máximo 50).

## `organization_id`

Muitas rotas aceitam `organization_id` para agir como uma organização. **Um app não tem esse papel**: não envie o campo.
