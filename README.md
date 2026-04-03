# Clipper

Backend em Go para transformar videos longos em clipes curtos automaticamente.

## Para que este projeto serve

O `clipper` recebe um video via API, cria um job assíncrono e processa esse video em uma pipeline:

1. extrai o áudio com `ffmpeg`
2. gera transcrição
3. pontua trechos com heurística
4. corta os melhores clipes
5. salva metadados no PostgreSQL e arquivos no disco

Hoje ele é ótimo para validar o fluxo ponta a ponta de geração de clipes. Por padrão, a transcrição é `mock` (dados simulados realistas), mas já é possível ativar `whisper` para transcrição real via API da OpenAI.

## Arquitetura

- API (`cmd/api`): upload e consulta de status/resultados.
- Worker (`cmd/worker`): consome jobs da fila e executa a pipeline.
- PostgreSQL: estado do processamento e metadados.
- Redis: fila de jobs pendentes.
- Storage local: arquivos em `uploads/videos`, `uploads/audio`, `uploads/clips`.

## Pipeline de processamento

1. `queued`: vídeo recebido, job criado.
2. `extract_audio`: áudio WAV é extraído.
3. `transcribe`: transcrição é gerada e salva.
4. `score`: janelas de 20-60s recebem score heurístico.
5. `generate_clips`: clipes são cortados e persistidos.
6. `done`: job finalizado (`completed`) ou marcado como `failed`.

## Pré-requisitos

- Docker + Docker Compose (caminho recomendado)
- `ffmpeg` no ambiente onde o worker roda
- `jq` para facilitar inspeção de JSON
- Go 1.24+ (apenas para execução local sem Docker)

## Quick Start (Docker)

1. Suba toda a stack:

```bash
make up
```

2. Verifique saúde da API:

```bash
make health
```

3. Gere um vídeo de teste:

```bash
./scripts/generate-test-video.sh
```

4. Rode teste end-to-end:

```bash
./scripts/test-api.sh test-video.mp4
```

5. Veja logs:

```bash
make logs-api
make logs-worker
```

6. Derrube o ambiente:

```bash
make down
```

## Uso manual da API

### Endpoints

- `GET /health`
- `POST /videos` (multipart com campo `video`)
- `GET /videos/{id}`
- `GET /videos/{id}/job`
- `GET /videos/{id}/candidates`
- `GET /videos/{id}/clips`
- `GET /clips/{id}/download`

### Exemplo completo com curl

```bash
# Upload
RESP=$(curl -s -X POST http://localhost:8080/videos -F "video=@test-video.mp4")
echo "$RESP" | jq .

# Captura ID
VIDEO_ID=$(echo "$RESP" | jq -r '.video.id')

# Status do job
curl -s "http://localhost:8080/videos/$VIDEO_ID/job" | jq .

# Candidatos
curl -s "http://localhost:8080/videos/$VIDEO_ID/candidates" | jq .

# Clipes gerados
curl -s "http://localhost:8080/videos/$VIDEO_ID/clips" | jq .

# Download do primeiro clipe gerado
CLIP_ID=$(curl -s "http://localhost:8080/videos/$VIDEO_ID/clips" | jq -r '.[0].id')
curl -L "http://localhost:8080/clips/$CLIP_ID/download" -o "clip-$CLIP_ID.mp4"
```

## Execução local sem Docker

1. Suba somente dependências:

```bash
docker compose up -d postgres redis
```

2. Aplique migration:

```bash
make migrate-up
```

3. Configure variáveis para ambiente local (`.env`), principalmente:

- `DB_HOST=localhost`
- `REDIS_ADDR=localhost:6379`
- `STORAGE_BASE_PATH=./uploads`
- `TRANSCRIPTION_PROVIDER=mock`

4. Em um terminal, rode a API:

```bash
make run-api
```

5. Em outro terminal, rode o worker:

```bash
make run-worker
```

## Variáveis de ambiente

Baseadas em `config/config.go` e `.env.example`:

- `SERVER_PORT` (default: `8080`)
- `SERVER_MAX_UPLOAD_MB` (default: `500`)
- `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_SSLMODE`
- `REDIS_ADDR`, `REDIS_PASSWORD`
- `STORAGE_BASE_PATH`
- `WORKER_POLL_INTERVAL` (default: `5s`)
- `WORKER_MAX_CLIPS` (default: `3`)
- `TRANSCRIPTION_PROVIDER` (`mock` por padrão; `whisper` para transcrição real)
- `OPENAI_API_KEY` (obrigatória se `TRANSCRIPTION_PROVIDER=whisper`)
- `WHISPER_MODEL` (default: `whisper-1`)

## Comandos úteis do Makefile

- `make build`
- `make up` / `make down`
- `make logs` / `make logs-api` / `make logs-worker`
- `make migrate-up` / `make migrate-down`
- `make sqlc`
- `make test`
- `make health`
- `make upload-test FILE=arquivo.mp4`

## Limitações atuais

- O `whisper` usa o endpoint de transcrição com limite de arquivo de áudio de 25MB.
- Não há autenticação/autorização na API.
- Não há endpoint para download/stream direto dos clipes.
- Não há suíte de testes automatizados (apenas scripts de validação manual).

## Troubleshooting rápido

- Job preso em `pending`: confirme que o worker está rodando e conectado ao Redis/DB.
- Erro de mídia: confirme `ffmpeg` e `ffprobe` instalados no ambiente do worker.
- Erro de provider: use `TRANSCRIPTION_PROVIDER=mock` ou configure `OPENAI_API_KEY` para `whisper`.
- Upload recusado: ajuste `SERVER_MAX_UPLOAD_MB` e verifique extensão suportada (`.mp4`, `.mov`, `.avi`, `.mkv`, `.webm`, `.flv`, `.wmv`).

## Ativando Whisper Real

1. No arquivo `.env`, configure:

```env
TRANSCRIPTION_PROVIDER=whisper
OPENAI_API_KEY=<SUA_CHAVE_OPENAI>
WHISPER_MODEL=whisper-1
```

2. Reinicie o worker (ou a stack inteira):

```bash
docker compose up -d --build worker
```

3. Faça um novo upload e acompanhe em:
- `GET /videos/{id}/job`
- `GET /videos/{id}/candidates`
- `GET /videos/{id}/clips`
