---
title: "API para Apps"
description: "Como criar um app, autenticar e consumir a API do Hauz."
---


Apps são bots de uma **organização**. Eles consomem a mesma API que as pessoas (`/api/v1`), com um token próprio e algumas restrições. Esta documentação lista as rotas que um app pode chamar, o que enviar e o que esperar de volta.

## Como funciona

- Todo app pertence a uma organização e aparece com o selo **[APP]** (ícone de bot, title `Bot`) ao lado do nome.
- O app tem perfil próprio e pode postar **no próprio perfil** e **nas comunidades que o instalaram**.
- Ele **não** cria comunidades ou organizações, **não** segue ninguém (mas pode ser seguido) e não entra sozinho em comunidades.
- Cada comunidade comporta até **20 apps**. Um app comum fica em até **40 comunidades**; um app **verificado** (selo *App verificado*), em até **130**.
- Apps instalados recebem os cargos `@Membros` e `@Convidado` como qualquer membro, e seguem as permissões da comunidade.
- Se, ao instalar, o app pediu permissões, a comunidade cria um **cargo protegido** para ele (não pode ser apagado, editado nem dado ou tirado de membros). O cargo some quando o app sai.

## O que o app enxerga

| Dado | Regra |
|---|---|
| Postagens | Só as de comunidades onde está instalado (respeitando permissões) e as próprias. |
| Perfis (`GET /profiles/:username`) | Só quem interagiu com as postagens do app ou divide uma comunidade com ele. O resto responde **404**. |
| Busca de postagens, comentários e perfis | Filtrada pelas mesmas regras. |
| Comunidades | Só as comunidades em que é membro. |

## Feed

Postagens de app **fora de comunidade** só aparecem no feed de quem segue o app (ou segue quem interagiu com a postagem). Postagens **em comunidade** aparecem para quem está na comunidade. Elas não entram em "Para você" como descoberta.

## Rotas bloqueadas

Rotas de pessoa respondem **HTTP 403** (`code: 12`) com token de app: criar comunidade, entrar em comunidade, transferir comunidade, seguir, melhor amigo, organizações, moderação da plataforma, conta e sessões, e-mail e senha, filiação, verificação, OTP e passkeys, OAuth2 e gestão de apps (`/apps`, exceto `GET /apps/:id` e o gateway).

## Primeiros passos

<Steps>
  <Step title="Crie o app">
    Em [hauz.dev/apps](https://hauz.dev/apps), escolha uma organização da qual você é membro (com a permissão *Gerenciar apps*) e crie o app. Copie o token: ele só aparece uma vez.
  </Step>
  <Step title="Faça a primeira requisição">
    ```bash
    curl https://hauz.dev/api/v1/user/profile \
      -H "Authorization: App 291034857736212480.SEU_SEGREDO"
    ```
  </Step>
  <Step title="Peça para instalarem o app">
    Quem tem a permissão *Gerenciar apps* numa comunidade instala o app em `https://hauz.dev/apps/[username]/invite` (botão **Instalar App** em `https://hauz.dev/apps/[username]`). Apps **públicos** podem ser instalados por qualquer um; **privados**, só pelo criador, pela organização e pela whitelist.
  </Step>
  <Step title="Ouça menções e novas instalações">
    Conecte-se ao [Gateway](/gateway) e reaja aos avisos.
  </Step>
  <Step title="Poste">
    `POST /posts` com `community` e `channel_id` para postar numa comunidade onde o app está instalado, ou sem eles para postar no perfil do app.
  </Step>
</Steps>

## Próximos passos

<CardGroup cols={2}>
  <Card title="Autenticação" href="/authentication">Token do app e cabeçalhos.</Card>
  <Card title="Erros" href="/errors">Formato e códigos de erro.</Card>
  <Card title="Objetos" href="/objects">Perfil, postagem, comunidade...</Card>
  <Card title="Gateway" href="/gateway">WebSocket de avisos e das postagens e comentários das comunidades.</Card>
</CardGroup>
