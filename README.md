# Lord Books

**Português** · [English](README.en.md)

**Sua biblioteca de e-books em um único programa, direto no navegador.** Organize EPUBs e PDFs,
leia no computador e envie livros para o seu e-reader por USB ou Wi-Fi.

É uma alternativa pequena e pessoal ao Calibre, feita em Go: um programa só, sem
conta e sem nuvem. Seus livros ficam no seu computador.

![Tela inicial do Lord Books](docs/images/inicio.png)

[Instalação](#instalação) ·
[Primeiros passos](#primeiros-passos) ·
[Funções](#funções) ·
[Aparelhos](#quais-aparelhos-funcionam) ·
[Privacidade](#privacidade-e-segurança) ·
[Problemas comuns](#problemas-comuns)

> **Estado do projeto:** versão 0.1, em desenvolvimento. A interface está em português e em
> inglês. Antes de testar com uma biblioteca importante, guarde uma cópia dos seus arquivos.

## Instalação

Baixe o pacote do seu sistema na [página de downloads](https://github.com/LordRadamanthys/lord-books/releases/latest),
extraia e execute o instalador. Não é preciso senha de administrador nem instalar mais nada.

| Sistema | Baixe | Execute |
|---|---|---|
| **Windows** | `LordBooks-Windows.zip` | Clique com o botão direito no ZIP, escolha **Extrair tudo** e abra `Instalar.bat` |
| **macOS** | `LordBooks-Mac.zip` | Abra o ZIP e dê dois cliques em `Instalar.command` |
| **Linux** | `LordBooks-Linux.tar.gz` | Extraia, clique com o botão direito em `instalar.sh` e escolha **Executar como programa** |

**O sistema vai pedir uma confirmação**, porque o Lord Books ainda não tem assinatura digital paga:

- **Windows:** na tela azul do SmartScreen, clique em **Mais informações** e em **Executar assim mesmo**.
- **macOS:** feche o aviso, abra **Ajustes do Sistema › Privacidade e Segurança**, clique em **Abrir Mesmo
  Assim** e confirme.

Só faça isso se baixou o arquivo da página acima.

**Para abrir**, procure por *Lord Books* no menu Iniciar, no Spotlight ou no menu de aplicativos. A página
abre no navegador. **Para fechar o programa**, use **Encerrar Lord Books** no menu lateral; fechar só a aba
deixa ele rodando.

**Para atualizar**, baixe o pacote novo e execute o instalador outra vez. **Para remover**, use
`Desinstalar.bat` no Windows, mova *Lord Books* da pasta Aplicativos do seu usuário para o Lixo no macOS,
ou rode `./instalar.sh --remover` no Linux. Nos três casos, sua biblioteca continua guardada.

<details>
<summary>Instalar a partir do código-fonte</summary>

Com [Git](https://git-scm.com) e [Go 1.26 ou mais novo](https://go.dev/dl/):

```bash
git clone https://github.com/LordRadamanthys/lord-books.git
cd lord-books
go run ./cmd/lordbooks
```

Abra **http://127.0.0.1:8484** no navegador. Para encerrar, use `Ctrl + C` no terminal. Os instaladores da
pasta `instaladores/` também funcionam daqui: se não acharem o programa pronto, compilam o código.

</details>

**Opcional:** com o [Calibre](https://calibre-ebook.com) instalado, o Lord Books converte EPUB para
AZW3 ao enviar livros para um Kindle.

## Primeiros passos

1. **Adicione livros.** Arraste EPUBs ou PDFs para a janela ou clique em **+ Importar livro**. Sem
   nenhum à mão? Abra **Livros grátis** e baixe um clássico.
2. **Leia.** Dê dois cliques em um livro, ou clique em **Ler** no painel de detalhes.
3. **Leve para o e-reader.** Conecte o aparelho pelo cabo e clique em **Sincronizar aparelho**, ou
   ligue uma das **Conexões Wi-Fi**.

## Funções

### Biblioteca

![Catálogo, modo lista, tema escuro e cores de destaque](docs/images/biblioteca.gif)

- Importação de **EPUB e PDF**, um ou vários de uma vez, inclusive arrastando para a janela
- Arquivos repetidos são reconhecidos pelo conteúdo e não entram duas vezes
- Título, autor, capa e outros dados são lidos do próprio EPUB
- Resumo com livros lidos, progresso médio e livros por tag, além de um atalho para continuar a leitura atual
- Visualização em **capas** ou **lista**, ordenada por data de entrada, título, autor, publicação ou série
- Tema claro e escuro, com quatro cores de destaque
- Interface em **português** ou **inglês**: segue o idioma do navegador, e você troca em **PT / EN**, no canto inferior direito

| Modo lista | Tema escuro |
|---|---|
| ![Modo lista](docs/images/lista.png) | ![Tema escuro](docs/images/escuro.png) |

### Busca, tags e status

![Busca por autor, nova tag e filtro por tag](docs/images/organizar.gif)

- Busca por título ou autor
- Tags livres, com filtro por tag na barra lateral
- Botão **Tags** no campo de busca: marque uma ou mais tags para ver os livros que têm todas elas, junto com a busca e o status
- Status **Quero ler**, **Lendo** e **Lido**

### Edição e metadados

![Edição dos dados de um livro](docs/images/editar.png)

- Edição de título, autores, série, editora, data, ISBN, idioma, descrição e capa
- **Buscar online** procura os dados no Google Books e na Open Library, compara com os atuais, e você
  escolhe campo a campo o que aplicar

### Leitor embutido

![Sumário, troca de página, tamanho da letra e temas do leitor](docs/images/leitor.gif)

- Páginas lado a lado, sumário e tela cheia
- Tamanho da letra, fonte, espaçamento, margens e justificação ajustáveis
- Temas branco, sépia, cinza e noite
- Guarda onde você parou em cada EPUB
- PDFs abrem no visualizador do navegador, sem essas opções e sem guardar a posição

| Tecla | Ação |
|---|---|
| `→` `↓` `PageDown` `Espaço` | Próxima página |
| `←` `↑` `PageUp` `Shift + Espaço` | Página anterior |
| `T` | Sumário |
| `F` | Tela cheia |
| `Esc` | Fechar o painel aberto ou voltar à biblioteca |
| `Ctrl + \` (ou `Cmd + \`) | Mostrar ou esconder o menu lateral |

### Livros grátis

![Busca no Project Gutenberg e livro adicionado à biblioteca](docs/images/livros-gratis.gif)

Busque livros em domínio público no **Project Gutenberg**, com filtro de idioma, e adicione à
biblioteca com um clique. Eles estão em domínio público nos Estados Unidos; confira as regras do seu país.

Também dá para buscar no **Standard Ebooks**, com clássicos em inglês bem diagramados. O download é feito no
site deles: o botão abre a página do livro, e depois você importa o arquivo.

### Importar do Calibre

Aponte para a pasta da sua biblioteca do Calibre. O Lord Books **copia** os livros em EPUB e PDF com
capa, autores, série, tags e descrição, e pula os que você já tem. A biblioteca do Calibre não é alterada.

### Enviar por USB

![Três livros enviados para um Xteink](docs/images/enviar.gif)

- Reconhece Kindle, Kobo, Xteink e cartões SD comuns, e mostra o espaço livre
- Envia vários livros de uma vez, para a pasta que você escolher
- Avisa quando o livro já está no aparelho, para não duplicar
- Mostra o que está no aparelho e permite **trazer para a biblioteca** ou **apagar**
- Converte EPUB para AZW3 no Kindle, se o Calibre estiver instalado
- Ejeta o aparelho com segurança

### Enviar por Wi-Fi

![Janela de conexões Wi-Fi](docs/images/wifi.png)

Em **Conexões Wi-Fi** há três serviços. Todos começam desligados; o computador e o aparelho precisam
estar na mesma rede.

| Serviço | Para quê | Porta padrão |
|---|---|---|
| **Conexão sem fio (Calibre)** | Você escolhe no computador e envia para o aparelho. Para Xteink (*Calibre Transfer*) e KOReader | 9090 |
| **Catálogo OPDS** | Você navega e baixa pelo próprio aparelho. Para Boox, KOReader, Moon+ Reader e outros. Aceita senha | 8080 |
| **Progresso de leitura** | O KOReader ou o CrossPoint envia onde você parou | 8081 |

O endereço para digitar no aparelho aparece na janela. Use `http://`, sem "s". Os menus do catálogo OPDS
no aparelho usam o idioma escolhido na página.

### Progresso de leitura sincronizado

![Progresso do Xteink lido ao conectar por USB](docs/images/progresso-usb.gif)

A porcentagem, a posição e o status do livro são atualizados de duas formas:

- **Por Wi-Fi**, com o KOReader ou o firmware CrossPoint (protocolo *kosync*). Crie um usuário e uma
  senha na janela de conexões e informe os mesmos dados no aparelho. Use **Binary** como forma de
  identificar os livros.
- **Por USB**, no Xteink com o firmware Licorice. Basta conectar com a página aberta. Nada é gravado no
  cartão nessa leitura. Vale a posição mais recente, e o caminho é só do aparelho para o app.

## Quais aparelhos funcionam

| Aparelho | USB | Wi-Fi | Progresso |
|---|---|---|---|
| **Xteink** | Sim (EPUB) | Calibre Transfer ou OPDS | USB no Licorice; Wi-Fi no CrossPoint |
| **Kobo** | Sim (EPUB, PDF) | Com KOReader | Com KOReader |
| **Kindle** | Sim (AZW3, MOBI, PDF) | Com KOReader | Com KOReader |
| **Boox e outros Android** | Não: usam MTP e não aparecem como disco | OPDS | Com KOReader |
| **Cartão SD ou pen drive** | Sim (EPUB, PDF) | — | — |

**O que já foi confirmado em aparelho de verdade:** o envio de livros e a leitura de progresso por USB
e o catálogo OPDS, em um Xteink. O restante passa em testes no computador, mas ainda precisa ser confirmado em cada aparelho. Se testar em um deles,
[conte como foi](https://github.com/LordRadamanthys/lord-books/issues).

## Onde ficam seus dados

Tudo fica na pasta `.lordbooks`, dentro da sua pasta de usuário: o banco de dados, as configurações e
uma **cópia** de cada livro importado. Para fazer backup, feche o programa e copie a pasta inteira.

**Remover** um livro apaga a cópia da biblioteca; o arquivo original que você importou continua onde estava.

Opções para quem abre pelo terminal:

| Opção | Para quê | Padrão |
|---|---|---|
| `-data` | Usar outra pasta de dados | `~/.lordbooks` |
| `-addr` | Trocar o endereço ou a porta | `127.0.0.1:8484` |
| `-open` | Abrir a página no navegador ao iniciar | desligado |
| `-google-key` | Chave da API do Google Books (ou a variável `LORDBOOKS_GOOGLE_KEY`) | sem chave |

Para experimentar a partir do código-fonte sem misturar com a sua biblioteca:

```bash
go run ./cmd/lordbooks -data ./teste -addr 127.0.0.1:8585
```

## Privacidade e segurança

- O Lord Books não tem conta nem telemetria, e não envia seus livros para a internet.
- A página de gerenciamento só responde ao próprio computador.
- Ele acessa a internet quando você busca metadados, capas ou livros grátis. A página também carrega as
  fontes do Google Fonts; sem internet, usa as fontes do sistema.
- Os serviços de Wi-Fi usam `http://`, sem criptografia. Ligue só em redes de confiança e desligue
  depois. O catálogo OPDS fica aberto para a rede se você não definir uma senha.

## Problemas comuns

**O aparelho não aparece na lista.** Confirme que ele aparece como disco no computador. Boox, outros
Androids e alguns Kindles novos usam MTP; para eles, use o Wi-Fi.

**O e-reader não acha o computador no Wi-Fi.** Confira se os dois estão na mesma rede, permita o Lord
Books no firewall e digite o endereço com `http://`.

**No Xteink, o catálogo OPDS não conecta.** Se você definiu uma senha, preencha também o campo de
usuário no aparelho, com qualquer nome.

**A busca de metadados mostra "limite de consultas excedido".** O Google Books limita o uso sem chave.
A Open Library continua funcionando; para usar os dois, informe uma chave com `-google-key`.

**O progresso não encontra o livro.** Escolha **Binary** no aparelho e use o mesmo arquivo nos dois
lados, de preferência enviado pelo Lord Books.

## Para quem quer mexer no código

```bash
go test ./...
node web/i18n_check.js   # confere se todo texto da interface tem tradução
```

| Pasta | O que tem |
|---|---|
| `cmd/lordbooks` | Ponto de entrada |
| `internal/server` | API e página local |
| `internal/library`, `internal/db` | Importação de livros e banco SQLite |
| `internal/devices` | Aparelhos por USB |
| `internal/wireless`, `internal/opds`, `internal/kosync` | Os três serviços de Wi-Fi |
| `instaladores` | Instaladores e geração dos pacotes (`make pacotes`) |
| `web/static` | Interface em HTML, CSS e JavaScript, embutida no executável |

Relatos de erro e sugestões são bem-vindos nas
[issues](https://github.com/LordRadamanthys/lord-books/issues).

## Licença

[MIT](LICENSE): pode usar, modificar e distribuir, mantendo o aviso de autoria.

---

<sub>As imagens são gravações do próprio app, com uma biblioteca de demonstração de livros do Project
Gutenberg. O Xteink que aparece é simulado por um cartão de teste, o cursor foi acrescentado à gravação,
as esperas da rede foram encurtadas e o endereço de rede foi ocultado.</sub>
