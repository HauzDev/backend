---
title: "Eventos"
description: "Inscrever, editar e iniciar eventos de comunidade."
---

## POST `/communities/:name/events`

Cria um evento numa comunidade. Veja [Feed e eventos](/communities/[name]/feed).

### Parâmetros de caminho

<ParamField path="name" type="string" required>
  Nome da comunidade.
</ParamField>

### Resposta `201`

```json
{ "post": {} }
```

## POST `/events/:id/attendees`

Inscreve o app no evento. Repetir não muda nada. `:id` é o `id` do fragmento `EVENT`.

### Parâmetros de caminho

<ParamField path="id" type="string" required>
  ID do evento (fragmento).
</ParamField>

### Resposta `200`

```json
{ "event_id": 3, "attending": true, "attendees": 43 }
```

### Erros

| Código | Significado |
|---|---|
| `1001` | Evento não existe ou não é visível. |
| `1002` | O evento já começou. |

## DELETE `/events/:id/attendees`

Cancela a inscrição.

### Parâmetros de caminho

<ParamField path="id" type="string" required>
  ID do evento (fragmento).
</ParamField>

### Resposta `200`

```json
{ "event_id": 3, "attending": false, "attendees": 42 }
```

### Erros

| Código | Significado |
|---|---|
| `1001` | Evento não existe. |

## PATCH `/events/:id`

Edita o evento. Envie ao menos um campo.

**Permissão necessária:** *Gerenciar eventos* na comunidade.

### Parâmetros de caminho

<ParamField path="id" type="string" required>
  ID do evento (fragmento).
</ParamField>

### Corpo (JSON)

<ParamField body="title" type="string">
  Até 200.
</ParamField>

<ParamField body="content" type="string">
  Até 2000.
</ParamField>

<ParamField body="starts_at" type="string">
  Data ISO 8601 no futuro.
</ParamField>

<ParamField body="location" type="string">
  Até 200.
</ParamField>

### Resposta `200`

```json
{ "event": { "id": 3, "type": "EVENT", "title": "Meetup de Go #2", "starts_at": "2027-01-16T22:00:00Z", "location": "São Paulo", "attendees": 42 } }
```

### Erros

| Código | Significado |
|---|---|
| `1001` | Evento não existe. |
| `1002` | O evento já começou. |
| `1003` | Campos inválidos. |
| `14` | Sem permissão da comunidade. |

## POST `/events/:id/start`

Começa o evento agora, antes do horário. Os inscritos recebem `EVENT_STARTED`.

**Permissão necessária:** *Gerenciar eventos* na comunidade.

### Parâmetros de caminho

<ParamField path="id" type="string" required>
  ID do evento (fragmento).
</ParamField>

### Resposta `200`

```json
{ "event": { "id": 3, "type": "EVENT", "starts_at": "2026-12-18T12:00:00Z" } }
```

### Erros

| Código | Significado |
|---|---|
| `1001` | Evento não existe. |
| `1002` | O evento já começou. |
| `14` | Sem permissão da comunidade. |
