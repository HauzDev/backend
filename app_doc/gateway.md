---
title: "Gateway (WebSocket)"
description: "Receba menções, avisos e as postagens e comentários das comunidades onde o app está instalado."
---


## `GET /apps/gateway` (WebSocket)

Entrega os avisos do perfil do app (menções, comentários, instalação em comunidade...). Depois do `ready`, o app escolhe o que quer: [notificações](#notificacoes) por flags e [postagens e comentários](#postagens-e-comentarios-de-comunidade). Para receber as postagens e comentários das comunidades, o app se [inscreve](#postagens-e-comentarios-de-comunidade) por mensagem.

Autentique com o token do app (cabeçalho ou cookie `Authorization`):

```js
// Node.js (pacote `ws`); navegadores não permitem cabeçalhos no WebSocket.
const ws = new WebSocket("wss://hauz.dev/api/v1/apps/gateway", { headers: { Authorization: "App 123.segredo" } })
```

### Mensagens do servidor

```json
{ "type": "ready" }
{ "type": "notification", "notification": { "id": 300111, "type": "MENTION", "post_id": 1, "actor": {}, "created_at": "..." } }
{ "type": "unread" }
```

- `ready`: conexão estabelecida.
- `notification`: um novo aviso (ver [Notificação](/objects)).
- `unread`: algo mudou nas notificações (por exemplo, foram marcadas como lidas); busque de novo `GET /user/me/notifications`.

## Notificações

Nenhuma notificação é enviada até o app pedir. Cada tipo tem uma flag (`1 << 0`, `1 << 1`, `1 << 2`...); some as que quiser.

```json
{ "type": "subscribe_notifications", "events": 1536 }
```

A resposta é `{ "type": "subscribed", "scope": "notifications", "events": 1536 }`. Enviar de novo troca as flags; `events: 0` para de receber. Flag inexistente responde `error` com `code: 1`. A inscrição vale só enquanto o socket está aberto.

| Notificação | Flag |
|---|---|
| `FOLLOW` | `1 << 0` |
| `ORGANIZATION_INVITE` | `1 << 1` |
| `FOLLOW_REQUEST` | `1 << 2` |
| `ACKNOWLEDGMENT` | `1 << 3` |
| `EVENT_REMINDER` | `1 << 4` |
| `EVENT_STARTED` | `1 << 5` |
| `EVENT_UPDATED` | `1 << 6` |
| `INVITE_RECEIVED` | `1 << 7` |
| `COMMENT` | `1 << 8` |
| `MENTION` | `1 << 9` |
| `LIKE` | `1 << 10` |
| `REPOST` | `1 << 11` |
| `QUOTE` | `1 << 12` |
| `POLL_VOTE` | `1 << 13` |
| `FOLLOW_ACCEPTED` | `1 << 14` |
| `BEST_FRIEND` | `1 << 15` |
| `ACKNOWLEDGMENT_APPROVED` | `1 << 16` |
| `ACKNOWLEDGMENT_COMMENT` | `1 << 17` |
| `EVENT_ATTENDEE` | `1 << 18` |
| `ORGANIZATION_MEMBER` | `1 << 19` |
| `ORGANIZATION_MEMBERSHIP` | `1 << 20` |
| `COMMUNITY_MEMBER` | `1 << 21` |
| `COMMUNITY_REQUEST` | `1 << 22` |
| `COMMUNITY_ROLE` | `1 << 23` |
| `COMMUNITY_MODERATION` | `1 << 24` |
| `POLL_ENDED` | `1 << 25` |
| `INVITE_USED` | `1 << 26` |
| `MODERATION` | `1 << 27` |

Só os tipos inscritos geram `notification`. A mensagem `unread` também só é enviada a quem tem alguma flag.

## Postagens e comentários de comunidade

O app pode receber **todas** as postagens e comentários novos das comunidades onde está instalado. Nada chega sem inscrição, e ela é **global**: vale para todas as comunidades do app, inclusive as instaladas depois (em até 30 segundos). O app escolhe os eventos com a flag `events` (soma das flags).

| Flag | Valor | Evento | Quando |
|---|---|---|---|
| `POST_CREATED` | `1 << 0` | `POST_CREATED` | Postagem nova (inclui citações, reposts e eventos). |
| `COMMENT_CREATED` | `1 << 1` | `COMMENT_CREATED` | Comentário novo em qualquer postagem da comunidade. |

Use `3` para receber os dois. Só chegam os eventos das flags pedidas.

### Mensagens do cliente

```json
{ "type": "subscribe_posts", "events": 3 }
```

- `subscribe_posts`: inscreve o app nas comunidades onde está instalado. Repetir **troca** as flags. `events: 0` cancela.
- Mensagens têm no máximo 1024 bytes.

### Respostas e eventos do servidor

```json
{ "type": "subscribed", "scope": "posts", "events": 3 }
{ "type": "post", "event": "POST_CREATED", "community": "sala", "post": {} }
{ "type": "error", "code": 1 }
```

- `subscribed`: confirma a inscrição. Se o app for desinstalado de uma comunidade, chega sozinho `{ "type": "unsubscribed", "community": "sala", "reason": "uninstalled" }`.
- `post`: o evento, com a [postagem](/objects) completa como o app a veria em `GET /posts/:id`. Postagens que o app não pode ver (canal restrito, apagada) não são enviadas.
- `error`: a mensagem não foi aplicada.

| `code` | Significado |
|---|---|
| `1` | Mensagem, tipo ou flags inválidos (só valem `1`, `2` e `3`). |
| `4` | Conexões demais. |

A inscrição vale só enquanto o socket está aberto: ao reconectar, inscreva-se de novo. Os eventos do período em que o socket esteve fora não são reenviados; busque-os por [`GET /communities/:name/feed`](/communities/[name]/feed).

```js
ws.on("open", () => ws.send(JSON.stringify({ type: "subscribe_posts", events: 3 })))
ws.on("message", (raw) => {
  const m = JSON.parse(raw)
  if (m.type === "post" && m.event === "COMMENT_CREATED") console.log(m.post)
})
```

### Fechamento

| Código | Significado |
|---|---|
| `4001` | Token resetado, invalidado ou organização suspensa. **Não reconecte** com o mesmo token. |
| `4002` | Passou de 150 sessões simultâneas: o token foi **invalidado** e a organização notificada. |
| `1013` | Conexões demais ou reinício: reconecte depois de um tempo. |

O servidor confere o token a cada 30 segundos e envia pings; responda-os (bibliotecas padrão já fazem isso).

### Erros ao conectar

| HTTP | Código | Significado |
|---|---|---|
| `401` | `1` | Token ausente, inválido ou invalidado. |

## Avisos de comunidade

`GET /communities/:name/ws` avisa quando algo muda na comunidade (`community`, `channels`, `roles`, `members`, `presence`), sem dados: busque de novo pela API. Veja [Comunidade](/communities/[name]/overview).
