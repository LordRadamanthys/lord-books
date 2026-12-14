// Interface language. The Portuguese text in the page and in the scripts is also the key:
//   tr("Lendo {name}...", { name })          translated text
//   trn(n, "{n} livro", "{n} livros")        the same, with singular and plural
//   trServer(message)                        messages that come from the server
// A text missing from the tables below stays in Portuguese. `node web/i18n_check.js` lists those.
const LANG = (() => {
  let saved = null;
  try { saved = localStorage.getItem("lb-lang"); } catch {}
  if (saved === "pt" || saved === "en") return saved;
  const langs = navigator.languages && navigator.languages.length ? navigator.languages : [navigator.language || "pt"];
  return langs.some((l) => /^pt\b/i.test(l)) ? "pt" : "en";
})();
const LOCALE = LANG === "pt" ? "pt-BR" : "en";

const EN = {
  // ── Page ──
  "Solte para importar": "Drop to import",
  "Biblioteca pessoal": "Personal library",
  "Servidor ativo": "Server running",
  "● Servidor ativo": "● Server running",
  "Biblioteca local": "Local library",
  "Nenhum aparelho": "No device",
  "Wi-Fi desligado": "Wi-Fi off",
  "Wi-Fi: desligado": "Wi-Fi: off",
  "Recolher menu lateral": "Collapse sidebar",
  "Mostrar menu lateral": "Show sidebar",
  "Menu lateral (Ctrl/Cmd + \\)": "Sidebar (Ctrl/Cmd + \\)",
  "Cor de destaque": "Accent color",
  "Cobre": "Copper",
  "Ardósia": "Slate",
  "Ocre": "Ochre",
  "Buscar título ou autor...": "Search title or author...",
  "Filtrar por tags": "Filter by tags",
  "Procurar tag...": "Find a tag...",
  "Procurar tag": "Find a tag",
  "Livros com todas as tags marcadas": "Books with all checked tags",
  "Limpar": "Clear",
  "Sincronizar aparelho": "Sync device",
  "+ Importar livro": "+ Import book",
  "Coleção": "Collection",
  "Todos os livros": "All books",
  "Lendo": "Reading",
  "Quero ler": "Want to read",
  "Lidos": "Read",
  "Nova tag...": "New tag...",
  "Criar tag": "Create tag",
  "Ferramentas": "Tools",
  "Importar arquivos": "Import files",
  "Importar do Calibre": "Import from Calibre",
  "Livros grátis": "Free books",
  "Enviar para dispositivo": "Send to device",
  "Encerrar Lord Books": "Quit Lord Books",
  "Conexões sem fio": "Wireless connections",
  "Conexões Wi-Fi": "Wi-Fi connections",
  "Ligado": "On",
  "Desligado": "Off",
  "desligado": "off",
  "Calibre (sem fio)": "Calibre (wireless)",
  "Catálogo OPDS": "OPDS catalog",
  "Progresso": "Progress",
  "Abrir conexões →": "Open connections →",
  "Pronto": "Ready",
  "Resumo da biblioteca": "Library overview",
  "Sua leitura em números": "Your reading in numbers",
  "lidos": "read",
  "0 / 0 livros": "0 / 0 books",
  "Concluídos na biblioteca": "Finished in the library",
  "em andamento": "in progress",
  "Progresso médio": "Average progress",
  "dos livros que você está lendo": "of the books you are reading",
  "Livros por tag": "Books by tag",
  "Lendo agora": "Reading now",
  "Continuar leitura": "Continue reading",
  "Ver detalhes": "View details",
  "Catálogo da biblioteca": "Library catalog",
  "Ordenar": "Sort",
  "Recentes": "Recent",
  "Título": "Title",
  "Autor": "Author",
  "Publicação": "Published",
  "Série": "Series",
  "Capas": "Covers",
  "Lista": "List",
  "Nenhum livro encontrado": "No books found",
  "Limpar busca e filtros": "Clear search and filters",
  "Sua biblioteca está vazia": "Your library is empty",
  "empty-hint": "Drag EPUBs or PDFs here, or click <strong>Import</strong>",
  "Detalhes do livro": "Book details",
  "Fechar": "Close",
  "Trocar capa": "Change cover",
  "Autores": "Authors",
  "edit-authors": "Authors <em>one per line</em>",
  "N.º": "No.",
  "Editora": "Publisher",
  "Data": "Date",
  "AAAA-MM-DD": "YYYY-MM-DD",
  "Idioma": "Language",
  "Português": "Portuguese",
  "Inglês": "English",
  "Espanhol": "Spanish",
  "Francês": "French",
  "Alemão": "German",
  "Italiano": "Italian",
  "Japonês": "Japanese",
  "Descrição": "Description",
  "Cancelar": "Cancel",
  "Salvar": "Save",
  "Ler": "Read",
  "Adicionar tag...": "Add tag...",
  "Metadados": "Metadata",
  "Editar": "Edit",
  "Buscar online": "Search online",
  "Enviar": "Send",
  "Baixar": "Download",
  "Remover": "Remove",
  "menu-hint": "Press <kbd>Ctrl + \\</kbd> for the menu",
  "Alternar tema": "Toggle theme",
  "Idioma da interface": "Interface language",

  // ── Online metadata ──
  "Buscar metadados": "Search metadata",
  "Título e autor": "Title and author",
  "Buscar": "Search",
  "Selecione um resultado para comparar com os dados atuais.": "Select a result to compare it with the current data.",
  "Aplicar selecionados": "Apply selected",
  "Buscando...": "Searching...",
  "Buscando em Google Books e OpenLibrary...": "Searching Google Books and OpenLibrary...",
  "Nenhum resultado. Tente outro termo.": "No results. Try another search.",
  "{n} resultado": "{n} result",
  "{n} resultados": "{n} results",
  "Falha na busca: {error}": "Search failed: {error}",
  "Falha ao aplicar: {error}": "Could not apply: {error}",
  "Sem capa": "No cover",
  "Usar esta capa": "Use this cover",
  "Usar {field}": "Use {field}",
  "igual": "same",
  "Atual": "Current",
  "Campo": "Field",
  "Novo": "New",
  "Aplicando...": "Applying...",

  // ── Calibre import ──
  "calibre-folder": "Calibre library folder (the one that contains <code>metadata.db</code>). Files are copied; Calibre is not changed.",
  "Escolher pasta": "Choose folder",
  "Traz título, autores, capa, descrição, tags, série, editora, ISBN e idioma. Livros que já estão na biblioteca são pulados. Só EPUB e PDF são importados.":
    "Brings title, authors, cover, description, tags, series, publisher, ISBN and language. Books already in the library are skipped. Only EPUB and PDF are imported.",
  "Importar": "Import",
  "Aguardando...": "Waiting...",
  "Essa pasta não tem metadata.db. Escolha a pasta raiz da biblioteca do Calibre.":
    "That folder has no metadata.db. Choose the root folder of the Calibre library.",
  "Não foi possível abrir o seletor: {error}. Digite o caminho no campo.":
    "Could not open the folder picker: {error}. Type the path in the field.",
  "Lendo biblioteca do Calibre...": "Reading the Calibre library...",
  "{done} de {total}": "{done} of {total}",
  "{n} importados": "{n} imported",
  "{n} já existiam": "{n} already there",
  "{n} sem EPUB/PDF": "{n} without EPUB/PDF",
  "{n} com erro": "{n} failed",
  "Importando...": "Importing...",
  "Concluído": "Done",

  // ── Free books ──
  "Livros grátis (domínio público)": "Free books (public domain)",
  "Acervo": "Source",
  "Título ou autor": "Title or author",
  "Todos os idiomas": "All languages",
  "Mais de 70 mil livros em domínio público, inclusive clássicos brasileiros e portugueses.":
    "More than 70,000 public domain books.",
  "Clássicos em inglês com revisão e diagramação cuidadosas. O download é feito no site deles; depois, importe o arquivo aqui.":
    "Classics in English, carefully proofread and typeset. You download on their site, then import the file here.",
  "Abrir no site": "Open on site",
  "Nenhum livro encontrado.": "No books found.",
  "Na biblioteca": "In library",
  "Baixando...": "Downloading...",
  "Tentar de novo": "Try again",
  "Adicionar": "Add",
  "{n} downloads": "{n} downloads",
  "Baixando \"{title}\"...": "Downloading \"{title}\"...",
  "\"{title}\" já estava na biblioteca.": "\"{title}\" was already in the library.",
  "\"{title}\" adicionado à biblioteca.": "\"{title}\" added to the library.",

  // ── Wi-Fi ──
  "Ligue só quando for usar. Enquanto estiver ligado, aparelhos na mesma rede Wi-Fi conseguem se conectar ao Lord Books.":
    "Turn these on only when you need them. While on, devices on the same Wi-Fi network can connect to Lord Books.",
  "Conexão sem fio (Calibre)": "Wireless connection (Calibre)",
  "Para Xteink (Calibre Transfer), KOReader e outros que se conectam ao Calibre. Você envia os livros daqui.":
    "For Xteink (Calibre Transfer), KOReader and others that connect to Calibre. You send the books from here.",
  "Ligar": "Turn on",
  "Desligar": "Turn off",
  "Conecte o aparelho na mesma rede Wi-Fi deste computador.": "Connect the device to the same Wi-Fi network as this computer.",
  "wl-step-open": "On the Xteink, open <strong>Calibre Transfer</strong> (on KOReader: <em>Calibre &rsaquo; Connect</em>).",
  "wl-step-address": "If the device asks for an address, use <code id=\"wl-address\"></code>.",
  "Para Boox, KOReader, Moon+ Reader e outros leitores com OPDS. Você escolhe e baixa os livros no próprio aparelho.":
    "For Boox, KOReader, Moon+ Reader and other readers with OPDS. You browse and download books on the device itself.",
  "Porta": "Port",
  "opds-password": "Password <em>optional, for the catalog</em>",
  "sem senha": "no password",
  "Progresso de leitura (KOReader)": "Reading progress (KOReader)",
  "O aparelho envia onde você parou e o livro aparece atualizado aqui. Para KOReader e Xteink com CrossPoint.":
    "The device sends where you stopped and the book is updated here. For KOReader and Xteink with CrossPoint.",
  "Usuário": "User",
  "Senha": "Password",
  "Como configurar o aparelho": "How to set up the device",
  "sync-help-koreader": "<strong>KOReader</strong> (with a book open): <em>Tools &rsaquo; Progress sync</em>. Under <em>Custom sync server</em>, type the address above, with <strong>http://</strong>. Then log in with this user and password.",
  "sync-help-crosspoint": "<strong>Xteink with CrossPoint</strong>: <em>Settings &rsaquo; Connectivity &rsaquo; CrossPoint Sync</em>. Fill in the user, password and <em>Sync Server URL</em>; for <em>Server Type</em> choose <strong>KoSync</strong> and for <em>Document Matching</em>, <strong>Binary</strong>. Finally, <em>Authenticate</em>.",
  "sync-help-binary": "Use <strong>Binary</strong> on every device so each one picks up where the other stopped.",
  "Se o aparelho não encontrar o computador, permita o Lord Books no firewall do sistema.":
    "If the device can't find the computer, allow Lord Books in the system firewall.",
  "senha salva": "password saved",
  "senha salva (digite para trocar)": "password saved (type to change)",
  "Ligado. Endereço do servidor:": "On. Server address:",
  "Nenhuma rede encontrada neste computador.": "No network found on this computer.",
  "um livro": "a book",
  "Último envio: {what}, {percent}%, de {device} ({when})": "Last update: {what}, {percent}%, from {device} ({when})",
  "Esse livro não foi reconhecido na biblioteca. Use o mesmo arquivo do Lord Books e o modo Binary no aparelho.":
    "That book was not recognized in the library. Use the same file as Lord Books and the Binary mode on the device.",
  "porta {port}": "port {port}",
  "Conectado": "Connected",
  "Conectado: {name} ({address})": "Connected: {name} ({address})",
  "Envie livros em <strong>Enviar para dispositivo</strong>, escolhendo \"{name}\".":
    "Send books with <strong>Send to device</strong>, choosing \"{name}\".",
  "Aguardando o aparelho na porta {port}": "Waiting for the device on port {port}",
  "A busca automática não está disponível; digite o endereço no aparelho.":
    "Automatic discovery is not available; type the address on the device.",
  "Ligado com senha. No aparelho, adicione o catálogo:": "On, with a password. On the device, add the catalog:",
  "Ligado sem senha. No aparelho, adicione o catálogo:": "On, without a password. On the device, add the catalog:",
  "Digite com <strong>http://</strong> (sem \"s\").": "Type it with <strong>http://</strong> (no \"s\").",
  "Usuário: preencha com qualquer nome (o Xteink só envia a senha se houver usuário). Senha: a que você definiu.":
    "User: fill in any name (the Xteink only sends the password if there is a user). Password: the one you set.",

  // ── Devices ──
  "Dispositivos": "Devices",
  "Atualizar": "Refresh",
  "Tipo": "Type",
  "send-folder": "Folder on the device <em>empty = root</em>",
  "Escolher": "Choose",
  "Usar esta pasta": "Use this folder",
  "Enviar mesmo se já houver uma cópia com o mesmo título e autor": "Send even if there is already a copy with the same title and author",
  "Ejetar com segurança": "Eject safely",
  "Desconectar": "Disconnect",
  "Enviar livros": "Send books",
  "No dispositivo": "On the device",
  "Filtrar livros...": "Filter books...",
  "Todos": "All",
  "Nenhum": "None",
  "Filtrar livros no dispositivo...": "Filter books on the device...",
  "Seleciona os livros que não estão na biblioteca": "Selects the books that are not in the library",
  "Selecionar só no dispositivo": "Select device-only",
  "Trazer para a biblioteca": "Copy to library",
  "Trazer {n} para a biblioteca": "Copy {n} to library",
  "Apagar do dispositivo": "Delete from device",
  "Apagar {n} do dispositivo": "Delete {n} from device",
  "enviado": "sent",
  "já estava": "already there",
  "provável duplicado": "likely duplicate",
  "formato incompatível": "unsupported format",
  "erro": "error",
  "convertido e enviado": "converted and sent",
  "Procurando...": "Searching...",
  "Erro ao listar dispositivos: {error}": "Could not list devices: {error}",
  "Nenhum dispositivo encontrado. Conecte o e-reader pelo cabo (ou o cartão SD no leitor) e clique em <strong>Atualizar</strong>.":
    "No device found. Connect the e-reader with the cable (or put the SD card in the reader) and click <strong>Refresh</strong>.",
  "Boox e outros leitores Android usam MTP e não aparecem como disco; Kindles mais novos podem ter o mesmo problema no Mac.":
    "Boox and other Android readers use MTP and don't show up as a disk; newer Kindles may have the same problem on a Mac.",
  "{free} livres de {total}": "{free} free of {total}",
  "{free} livres": "{free} free",
  "Nenhum dispositivo selecionado.": "No device selected.",
  "Lendo {name}... (a primeira leitura de um cartão pode levar alguns segundos)":
    "Reading {name}... (the first read of a card can take a few seconds)",
  "{n} livro": "{n} book",
  "{n} livros": "{n} books",
  "{n} na biblioteca": "{n} in the library",
  "{n} só no dispositivo": "{n} only on the device",
  "Nenhum livro corresponde ao filtro.": "No book matches the filter.",
  "Nenhum livro (EPUB, PDF, AZW3, MOBI) encontrado neste dispositivo.": "No books (EPUB, PDF, AZW3, MOBI) found on this device.",
  "na biblioteca": "in library",
  "parecido na biblioteca": "similar in library",
  "só no dispositivo": "device only",
  "Selecionar {title}": "Select {title}",
  "... e mais {n}": "... and {n} more",
  "Apagar {n} livro de {name}?": "Delete {n} book from {name}?",
  "Apagar {n} livros de {name}?": "Delete {n} books from {name}?",
  "Os arquivos serão apagados do dispositivo e isso não pode ser desfeito. A biblioteca não é alterada.":
    "The files will be deleted from the device and this cannot be undone. The library is not changed.",
  "Apagando de {name}...": "Deleting from {name}...",
  "{n} apagado": "{n} deleted",
  "{n} apagados": "{n} deleted",
  "{n} com erro: {error}": "{n} failed: {error}",
  "Copiando {n} livro de {name}...": "Copying {n} book from {name}...",
  "Copiando {n} livros de {name}...": "Copying {n} books from {name}...",
  "{n} importado para a biblioteca": "{n} imported to the library",
  "{n} importados para a biblioteca": "{n} imported to the library",
  "{n} já estava na biblioteca": "{n} was already in the library",
  "{n} já estavam na biblioteca": "{n} were already in the library",
  "Carregando...": "Loading...",
  "Nenhuma subpasta. Use esta, ou digite um nome novo no campo para criar.":
    "No subfolders. Use this one, or type a new name in the field to create it.",
  "Formatos aceitos: {formats}": "Supported formats: {formats}",
  "{from} será convertido para {to} com o Calibre.": "{from} will be converted to {to} with Calibre.",
  "A primeira conversão de cada livro leva alguns segundos.": "The first conversion of each book takes a few seconds.",
  "Já está no dispositivo em: {path}": "Already on the device at: {path}",
  "Gravado como: {path}": "Saved as: {path}",
  "Enviar {n} livro": "Send {n} book",
  "Enviar {n} livros": "Send {n} books",
  "Convertendo com o Calibre e copiando para {name}...": "Converting with Calibre and copying to {name}...",
  "Copiando para {name}...": "Copying to {name}...",
  "{n} enviado": "{n} sent",
  "{n} enviados": "{n} sent",
  "{n} já estava lá": "{n} was already there",
  "{n} já estavam lá": "{n} were already there",
  "{n} provável duplicado (passe o mouse para ver onde)": "{n} likely duplicate (hover to see where)",
  "{n} prováveis duplicados (passe o mouse para ver onde)": "{n} likely duplicates (hover to see where)",
  "{n} em formato incompatível": "{n} in an unsupported format",
  "Desconectando {name}...": "Disconnecting {name}...",
  "Ejetando {name}...": "Ejecting {name}...",
  "{name} foi desconectado.": "{name} was disconnected.",
  "{name} pode ser desconectado.": "{name} can be unplugged.",
  "Não foi possível ejetar: {error}": "Could not eject: {error}",
  "{title} e mais {n}": "{title} and {n} more",
  "Progresso lido do {device}: {list}": "Progress read from {device}: {list}",

  // ── Library, details, upload ──
  "quero ler": "want to read",
  "lendo": "reading",
  "lido": "read",
  "{n} volume": "{n} book",
  "{n} volumes": "{n} books",
  "{n} em leitura": "{n} in progress",
  "{read} / {total} livros": "{read} / {total} books",
  "do livro em leitura": "of the book in progress",
  "média dos {n} livros em leitura": "average of the {n} books in progress",
  "nenhum livro em leitura": "no book in progress",
  "Crie tags para ver a distribuição": "Create tags to see the distribution",
  "{tags} tags · {n} marcações": "{tags} tags · used {n} times",
  "Desconhecido": "Unknown",
  "Progresso {percent}%": "Progress {percent}%",
  "Formato": "Format",
  "Tamanho": "Size",
  "Leitura de {format} indisponível": "Can't read {format} here",
  "Continuar lendo · {percent}%": "Continue reading · {percent}%",
  "Ler de novo": "Read again",
  "Editar Livro": "Edit book",
  "Detalhes do Livro": "Book details",
  "Informe ao menos um autor.": "Enter at least one author.",
  "Número da série inválido.": "Invalid series number.",
  "Remover \"{title}\"?": "Remove \"{title}\"?",
  "Importando {n} arquivo...": "Importing {n} file...",
  "Importando {n} arquivos...": "Importing {n} files...",
  "Enviando... {percent}%": "Uploading... {percent}%",
  "{n} importado": "{n} imported",
  "{n} duplicado": "{n} duplicate",
  "{n} duplicados": "{n} duplicates",
  "{n} erro": "{n} error",
  "{n} erros": "{n} errors",
  "Erro no upload": "Upload failed",
  "Nenhuma tag": "No tags",
  "Nenhuma tag encontrada": "No tags found",
  "Nenhuma tag criada": "No tags created",
  "Remover tag": "Remove tag",
  "Remover filtro {name}": "Remove filter {name}",
  "Remover esta tag?": "Remove this tag?",
  "Sem tags": "No tags",
  "Encerrar o Lord Books? As conexões Wi-Fi também serão desligadas.": "Quit Lord Books? The Wi-Fi connections will be turned off too.",
  "Lord Books encerrado": "Lord Books has quit",
  "Pode fechar esta aba. Para voltar, abra o Lord Books de novo.": "You can close this tab. To come back, open Lord Books again.",
  "Não foi possível encerrar o Lord Books.": "Could not quit Lord Books.",

  // ── Reader ──
  "Voltar para a biblioteca": "Back to the library",
  "Biblioteca": "Library",
  "Sumário": "Contents",
  "Aparência": "Appearance",
  "Tela inteira": "Full screen",
  "Tela inteira (F)": "Full screen (F)",
  "Página anterior": "Previous page",
  "Próxima página": "Next page",
  "Conteúdo do livro": "Book content",
  "Posição no livro": "Position in the book",
  "Fechar sumário": "Close contents",
  "Diminuir letra": "Smaller text",
  "Aumentar letra": "Larger text",
  "Tema": "Theme",
  "Branco": "White",
  "Sépia": "Sepia",
  "Cinza": "Gray",
  "Noite": "Night",
  "Fonte": "Font",
  "Espaçamento": "Spacing",
  "Compacto": "Compact",
  "Amplo": "Wide",
  "Margens": "Margins",
  "Estreitas": "Narrow",
  "Normais": "Normal",
  "Largas": "Wide",
  "Páginas": "Pages",
  "Automático": "Automatic",
  "Uma": "One",
  "Duas": "Two",
  "Justificar texto": "Justify text",
  "Original do livro": "Book's own",
  "Sem serifa": "Sans serif",
  "Não foi possível abrir o livro: {error}": "Could not open the book: {error}",
  "O leitor abre EPUB e PDF. Este livro está em {format}.": "The reader opens EPUB and PDF. This book is in {format}.",
  "Pág. {page} de {pages}": "Page {page} of {pages}",
  "Este livro não tem sumário.": "This book has no table of contents.",
};

// Server messages. Those with a variable part are [pattern, text], where $1 is kept and
// {1} is itself a server message ("could not open the book: " + the reason).
const EN_SERVER = {
  "Cartão SD / USB": "SD card / USB",
  "O Kindle não abre EPUB copiado por USB. Instale o Calibre para converter EPUB em AZW3 automaticamente.":
    "Kindle can't open EPUB copied over USB. Install Calibre to convert EPUB to AZW3 automatically.",
  "defina um usuário e uma senha para a sincronização": "set a user and a password for sync",
  "escolha um usuário (sem dois-pontos) e uma senha para a sincronização": "choose a user (without a colon) and a password for sync",
  "porta inválida (use entre 1024 e 65535)": "invalid port (use 1024 to 65535)",
  "imagem vazia": "empty image",
  "status inválido": "invalid status",
  "título vazio ou nota fora de 0 a 5": "empty title or rating outside 0 to 5",
  "nenhuma biblioteca do Calibre (metadata.db) nessa pasta": "no Calibre library (metadata.db) in that folder",
  "imagem muito grande (máx. 15 MB)": "image too large (max. 15 MB)",
  "o arquivo não é uma imagem JPG, PNG, WEBP ou GIF": "the file is not a JPG, PNG, WEBP or GIF image",
  "o título não pode ficar vazio": "the title can't be empty",
  "informe ao menos um autor": "enter at least one author",
  "o aparelho sem fio foi desconectado": "the wireless device was disconnected",
  "o aparelho sem fio escolhe a própria pasta": "the wireless device chooses its own folder",
  "nenhum aparelho conectado por Wi-Fi": "no device connected over Wi-Fi",
  "a biblioteca só aceita EPUB e PDF": "the library only accepts EPUB and PDF",
  "já está na biblioteca": "already in the library",
  "livro não encontrado": "book not found",
  "o Lord Books só aceita conexões deste computador": "Lord Books only accepts connections from this computer",
  "posição inválida": "invalid position",
  "fonte desconhecida": "unknown source",
  "já existe uma importação em andamento": "an import is already running",
  "seleção cancelada": "selection canceled",
  "seletor de pastas indisponível neste sistema": "no folder picker available on this system",
  "o aparelho recusou a versão do protocolo": "the device refused the protocol version",
  "o aparelho informou um tamanho de pacote inválido": "the device reported an invalid packet size",
  "o aparelho não enviou o arquivo": "the device did not send the file",
  "limite de consultas excedido": "query limit exceeded",
  "acesso negado (verifique a chave de API)": "access denied (check the API key)",
  "arquivo grande demais dentro do EPUB": "file too large inside the EPUB",
  "o livro não tem capítulos legíveis": "the book has no readable chapters",
  "arquivo não encontrado no livro": "file not found in the book",
  "digite o que procurar": "type something to search for",
  "o catálogo demorou demais para responder": "the catalog took too long to answer",
  "livro inválido": "invalid book",
  "arquivo grande demais": "file too large",
  "o arquivo baixado não é um EPUB": "the downloaded file is not an EPUB",
  "caminho vazio": "empty path",
  "não é um arquivo de livro": "not a book file",
  "arquivo não encontrado no dispositivo": "file not found on the device",
  "não é um arquivo comum": "not a regular file",
  "dispositivo não encontrado; ele foi desconectado?": "device not found; was it disconnected?",
  "pasta de destino inválida": "invalid destination folder",
  "a pasta aponta para fora do dispositivo (atalho)": "the folder points outside the device (shortcut)",
  "cancelado": "canceled",
  "não foi possível ejetar; feche arquivos abertos no dispositivo e tente de novo":
    "could not eject; close any files open on the device and try again",
};
const EN_SERVER_PATTERNS = [
  [/^não foi possível abrir a porta (\d+): (.*)$/s, "could not open port $1: {2}"],
  [/^não foi possível abrir a porta da conexão sem fio: (.*)$/s, "could not open the wireless connection port: {1}"],
  [/^não foi possível ler o progresso do dispositivo: (.*)$/s, "could not read the progress from the device: {1}"],
  [/^não foi possível ler os livros do (?:aparelho|dispositivo): (.*)$/s, "could not read the books on the device: {1}"],
  [/^não foi possível abrir a pasta: (.*)$/s, "could not open the folder: {1}"],
  [/^não foi possível abrir o livro: (.*)$/s, "could not open the book: {1}"],
  [/^não foi possível baixar: (.*)$/s, "could not download: {1}"],
  [/^metadata\.db não encontrado em (.*)$/s, "metadata.db not found in $1"],
  [/^ler livros do Calibre: (.*)$/s, "reading the Calibre books: {1}"],
  [/^capa: (.*)$/s, "cover: {1}"],
  [/^capa com dimensões fora do normal \((.*)\)$/, "cover with unusual dimensions ($1)"],
  [/^(.*) não abre (\S+)$/, "{1} can't open $2"],
  [/^(.*) não aceita (\S+)$/, "$1 doesn't accept $2"],
  [/^conversão demorou mais de (.*)$/, "conversion took longer than $1"],
  [/^ebook-convert falhou: (.*)$/s, "ebook-convert failed: $1"],
  [/^(\S+) está fora do ar no momento \(manutenção\)$/, "$1 is down at the moment (maintenance)"],
  [/^(\S+) respondeu com erro (\d+)$/, "$1 answered with error $2"],
  [/^busca no Gutenberg indisponível agora \((.*); site oficial: (.*)\)\. Tente de novo em alguns minutos$/s,
    "Gutenberg search is not available right now ({1}; official site: {2}). Try again in a few minutes"],
  [/^resposta inválida do Gutenberg: (.*)$/s, "invalid answer from Gutenberg: {1}"],
  [/^busca na Standard Ebooks: (.*)$/s, "Standard Ebooks search: {1}"],
  [/^fonte desconhecida: (.*)$/, "unknown source: $1"],
  [/^o aparelho informou um arquivo de (\d+) MB \(máximo (\d+) MB\)$/, "the device reported a $1 MB file (maximum $2 MB)"],
  [/^lista de livros: o aparelho informou (\d+) livros$/, "book list: the device reported $1 books"],
  [/^inicialização: (.*)$/s, "startup: {1}"],
  [/^informações do aparelho: (.*)$/s, "device information: {1}"],
  [/^registro do aparelho: (.*)$/s, "device registration: {1}"],
  [/^informações da biblioteca: (.*)$/s, "library information: {1}"],
  [/^espaço livre: (.*)$/s, "free space: {1}"],
  [/^lista de livros: (.*)$/s, "book list: {1}"],
  [/^metadados dos livros: (.*)$/s, "book metadata: {1}"],
  [/^apagar livros: (.*)$/s, "deleting books: {1}"],
  [/^resposta inesperada \(opcode (\d+)\)$/, "unexpected answer (opcode $1)"],
  [/^(Google Books|OpenLibrary|Open Library): (.*)$/s, "$1: {2}"],
];

function fillText(text, vars) {
  return vars ? text.replace(/\{(\w+)\}/g, (all, k) => (k in vars ? vars[k] : all)) : text;
}
function tr(text, vars) {
  return fillText((LANG === "en" && EN[text]) || text, vars);
}
function trn(n, one, many, vars) {
  return tr(n === 1 ? one : many, { n, ...vars });
}
function trServer(message) {
  const text = String(message || "").trim();
  if (LANG !== "en" || !text) return text;
  if (EN_SERVER[text]) return EN_SERVER[text];
  for (const [re, out] of EN_SERVER_PATTERNS) {
    const m = text.match(re);
    if (m) return out.replace(/\$(\d)|\{(\d)\}/g, (_, keep, again) => (keep ? m[keep] : trServer(m[again])));
  }
  return text;
}

// The markup is in Portuguese: in English, swap its texts before the other scripts run.
// Sentences with tags inside carry data-i18n and are replaced whole.
function translatePage() {
  document.documentElement.lang = LANG === "pt" ? "pt-BR" : "en";
  if (LANG === "pt") return;
  document.querySelectorAll("[data-i18n]").forEach((el) => {
    if (EN[el.dataset.i18n]) el.innerHTML = EN[el.dataset.i18n];
  });
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  while (walker.nextNode()) {
    const node = walker.currentNode;
    const key = node.data.trim().replace(/\s+/g, " ");
    if (key && EN[key] && !node.parentElement.closest("script, style, [data-i18n]")) {
      node.data = node.data.match(/^\s*/)[0] + EN[key] + node.data.match(/\s*$/)[0];
    }
  }
  for (const attr of ["placeholder", "title", "aria-label"]) {
    document.querySelectorAll(`[${attr}]`).forEach((el) => {
      const text = EN[el.getAttribute(attr)];
      if (text) el.setAttribute(attr, text);
    });
  }
}
translatePage();

document.querySelectorAll("#lang-switch [data-lang]").forEach((btn) => {
  btn.setAttribute("aria-pressed", String(btn.dataset.lang === LANG));
  btn.addEventListener("click", () => {
    if (btn.dataset.lang === LANG) return;
    try { localStorage.setItem("lb-lang", btn.dataset.lang); } catch {}
    location.reload();
  });
});
