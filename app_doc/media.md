---
title: "Mídia"
description: "Upload de imagens, arquivos e vídeos para postagens."
---

## POST `/media`

Envia uma imagem ou GIF de postagem. O **corpo é o arquivo**. Use o `id` devolvido em `pid` de um fragmento `IMAGE`, em até 24 horas.

### Resposta `201`

```json
{ "id": "chave", "width": 800, "height": 600, "animated": false }
```

## POST `/media/file`

Envia o arquivo de código de um fragmento `FILE`. O corpo é o arquivo.

### Parâmetros de query

<ParamField query="name" type="string" required>
  Nome do arquivo, ex.: `main.go`.
</ParamField>

### Resposta `201`

```json
{ "id": "chave", "name": "main.go", "size": 1024 }
```

## POST `/media/video`

Envia um vídeo (MP4 ou WebM). Sem áudio, vira `animated: true` (exibido como GIF).

### Resposta `201`

```json
{ "id": "chave", "format": "mp4", "width": 1280, "height": 720, "size": 1048576, "animated": false }
```

### Erros

| Código | Significado |
|---|---|
| `1001/503` | Envio de vídeo indisponível no servidor. |
