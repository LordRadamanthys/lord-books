# Lord Books

Gerenciador de biblioteca de ebooks — alternativa pessoal ao Calibre, com visual de e-reader.

## Rodar
```bash
make run   # abre em http://127.0.0.1:8484
```

## Gerar binários para outros PCs
```bash
make dist
```

## Estrutura
- `cmd/lordbooks` — ponto de entrada
- `internal/server` — HTTP + API
- `web/static` — interface (embutida no binário via go:embed)

## Progresso de leitura (KOReader)
Em **Conexões Wi-Fi › Progresso de leitura**, o Lord Books funciona como servidor de
sincronização do KOReader (protocolo *kosync*). O KOReader e o CrossPoint (Xteink) enviam
a posição de leitura, que atualiza a % e o status do livro. Use **Binary** como forma de
identificar os livros no aparelho.

No **Xteink** com o firmware Licorice, o progresso também é lido do cartão quando o aparelho
é conectado por USB (somente leitura).

## Roadmap do MVP
1. Biblioteca: importar livros, SQLite, busca e filtros
2. Metadados e capas: OPF do EPUB, Google Books / Open Library
3. Envio por USB para o cartão do e-reader
4. Servidor OPDS e envio por Wi-Fi (CrossPoint)
