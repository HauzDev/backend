# Hauz — API

Backend do [Hauz](https://hauz.dev), escrito em **Go** com Gin, GORM/PostgreSQL, Redis, WebSocket, WebAuthn e armazenamento S3-compatível (MinIO). Serve a API REST em `/api/v1` e o gateway em tempo real. O frontend fica no repositório `hauzdev-frontend`.

## Requisitos

- Go 1.26+
- PostgreSQL
- Redis
- Storage S3-compatível (MinIO/Cloudflare R2)

## Configuração

Crie um `.env` na raiz:

| Variável               | Descrição                                          |
| ---------------------- | -------------------------------------------------- |
| `DATABASE_URL`         | Conexão PostgreSQL                                 |
| `REDIS_URL`            | Conexão Redis                                      |
| `DOMAIN`               | Domínio da aplicação                               |
| `TURNSTILE_SECRET_KEY` | Chave secreta do Cloudflare Turnstile (captcha)    |
| `FRONT_SECRET`         | Segredo compartilhado com o front (32+ caracteres) |
| `PROD`                 | Ativa o modo produção                              |

## Rodando

```sh
go run .          # escuta em 0.0.0.0:8080
go build ./... && go vet ./...
scripts/test.sh     # testes com Postgres e Redis descartáveis (Docker)
```


## Estrutura

```
main.go       ponto de entrada e servidor HTTP
routes/       uma rota por arquivo, agrupadas por domínio (posts, communities,
              organizations, apps, oauth2, moderation, ...)
db/           tabelas, enums, init e helpers/ (todas as queries)
extra/        utilitários: sessão, e-mail, rate limit, hashing, TOTP, mídia
app_doc/      documentação pública da API para apps
```

## Regras de contribuição

obrigatório para pessoas e agentes:

1. **Nada de GORM/SQL em `routes/`.** Toda query vive em `db/helpers/`; a rota só abre a transação e chama os helpers.
2. **Um arquivo por rota**, nomeado pela ação. Código compartilhado fica em `common.go`, `shared/` ou `db/helpers/`.
3. Antes de concluir: `go build ./... && go vet ./...` e os testes do pacote afetado.

## Documentação

- [app_doc/](app_doc/index.md) — API para apps (autenticação, gateway, objetos, erros)

## Licença

[FSL-1.1-MIT](LICENSE.md)
