# fiapx-processor-service

Worker da FIAP X que transforma vídeos em `.zip` de frames. Consome `video.uploaded`, baixa o vídeo do storage S3, extrai um frame por intervalo com **ffmpeg**, compacta, envia o zip e publica o resultado. Sem estado: escala por réplicas e por goroutines.

Documentação completa da arquitetura: repositório `fiapx-docs`.

## Fluxo

1. Publica `video.processing`.
2. Baixa o vídeo para um diretório temporário.
3. `ffmpeg -vf fps=1/N` gera `frame_0001.png`, `frame_0002.png`, ...
4. Compacta em zip e envia para `zips/{user}/{video}.zip`.
5. Publica `video.processed` (com `zip_key` e `frame_count`) ou, em qualquer falha, apaga o zip parcial e publica `video.failed` com o motivo.

## Arquitetura

```text
cmd/processor-service        composição (main)
internal/domain              Job, Result e erros de domínio
internal/application         ProcessVideo + portas
internal/infrastructure      ffmpeg, archive (zip), storage (s3), messaging (rabbitmq)
internal/interfaces/metrics  Prometheus (/metrics, /health)
```

## Configuração

| Variável | Padrão | Descrição |
| --- | --- | --- |
| `RABBITMQ_URL` | — | AMQP |
| `WORKER_CONCURRENCY` | `2` | Vídeos em paralelo por réplica (`prefetch`) |
| `FRAME_INTERVAL_SECONDS` | `1` | Um frame a cada N segundos |
| `FFMPEG_BINARY` | `ffmpeg` | Caminho do ffmpeg |
| `WORK_DIR` | `os.TempDir()` | Diretório temporário |
| `METRICS_ADDR` | `:8081` | Métricas e health |
| `STORAGE_*` | — | Storage S3 |

## Métricas

`videos_processed_total{result}`, `video_processing_duration_seconds{result}`, `videos_processing_in_flight`.

## Rodando

```bash
make build
make test       # precisa do ffmpeg instalado para os testes de integração (sem ele, são pulados)
make coverage   # gate de 80 %
make coverage-html   # relatório navegável em coverage.html
make lint
```

## Qualidade

- Cobertura: **90,7 %**
- Cenários de compensação testados: falha no download, vídeo corrompido, nenhum frame, falha no zip e falha no upload
- CI instala o ffmpeg e roda os testes de integração com um vídeo gerado na hora
