---
title: "Erros"
description: "Formato e códigos de erro da API."
---


Todo erro tem este formato:

```json
{
  "code": 5,
  "message": "texto opcional",
  "timestamp": "2026-12-18T12:00:00Z"
}
```

## Códigos gerais

| Código | Significado |
|---|---|
| `1` | Precisa de login (token ausente, inválido ou invalidado). |
| `4` | Ratelimit (vem com `end_at`). |
| `5` | Argumentos faltando ou inválidos. |
| `6` | Erro inesperado no servidor. |
| `7` | Precisa ter um perfil. |
| `8` | Organização inválida ou sem acesso. |
| `9` | Comunidade inválida, inexistente ou sem acesso. |
| `10` | Bloqueado pela automoderação. |
| `11` | Postagem não existe ou você não pode vê-la. |
| `12` | Sem permissão da plataforma. É também o `403` de **rota bloqueada para apps**. |
| `14` | Sem permissão da comunidade. |
| `15` | Conta suspensa ou banida. |
| `18` | Organização ou comunidade suspensa. |
| `20` | O autor da postagem bloqueou você. |
| `21` | Limite atingido (apps por comunidade, comunidades por app...). |

Cada rota pode ter códigos próprios a partir de `1001`; o mesmo número significa coisas diferentes em rotas diferentes. Consulte sempre a rota.
