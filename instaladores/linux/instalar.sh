#!/bin/sh
# Instala o Lord Books para o usuário atual, sem sudo.
# Rodar de novo atualiza o programa; a biblioteca (~/.lordbooks) não é alterada.
# Para remover: ./instalar.sh --remover (ou --remove)
set -eu
cd "$(dirname "$0")"

DATA="${XDG_DATA_HOME:-$HOME/.local/share}"
DIR="$DATA/lord-books"
MENU="$DATA/applications/lord-books.desktop"
LINK="$HOME/.local/bin/lordbooks"

# Português se ele estiver entre os idiomas do sistema; senão, inglês. LB_LANG=pt|en força um.
LINGUA="${LB_LANG:-}"
if [ -z "$LINGUA" ]; then
  case ":${LC_ALL:-${LC_MESSAGES:-${LANG:-}}}:${LANGUAGE:-}" in
    *:pt*) LINGUA=pt ;;
    *)     LINGUA=en ;;
  esac
fi
diz() { if [ "$LINGUA" = pt ]; then echo "$1"; else echo "$2"; fi; } # português, inglês

# Encerra a versão que estiver aberta.
encerrar() {
  if command -v curl >/dev/null; then
    curl -fsS -m 5 -X POST http://127.0.0.1:8484/api/quit >/dev/null 2>&1 && sleep 1 || true
  fi
}

if [ "${1:-}" = "--remover" ] || [ "${1:-}" = "--remove" ]; then
  encerrar
  rm -rf "$DIR"
  rm -f "$MENU" "$LINK"
  diz "Lord Books removido. Seus livros continuam em $HOME/.lordbooks" \
      "Lord Books removed. Your books are still in $HOME/.lordbooks"
  exit 0
fi

diz "Instalando o Lord Books..." "Installing Lord Books..."
case "$(uname -m)" in
  x86_64|amd64)  BIN=programa/lordbooks-amd64 ;;
  aarch64|arm64) BIN=programa/lordbooks-arm64 ;;
  *) diz "Este computador ($(uname -m)) não tem um programa pronto. Compile a partir do código-fonte." \
         "There is no ready-made program for this computer ($(uname -m)). Build it from source."
     exit 1 ;;
esac
ICON=programa/LordBooks.png

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
if [ ! -f "$BIN" ]; then # rodando de dentro do código-fonte
  if [ -f ../../go.mod ] && command -v go >/dev/null; then
    diz "Compilando a partir do código-fonte..." "Building from source..."
    (cd ../.. && go build -o "$TMP/lordbooks" ./cmd/lordbooks)
    BIN="$TMP/lordbooks"
    ICON=../icones/LordBooks.png
  else
    diz "Não encontrei o programa. Baixe LordBooks-Linux.tar.gz, extraia tudo e rode o instalador de dentro da pasta." \
        "The program is missing. Download LordBooks-Linux.tar.gz, extract everything and run the installer from inside the folder."
    exit 1
  fi
fi

encerrar
mkdir -p "$DIR" "$DATA/applications" "$HOME/.local/bin"
# Copia com outro nome e renomeia: substituir um programa em uso direto daria erro.
cp "$BIN" "$DIR/lordbooks.novo"
chmod 755 "$DIR/lordbooks.novo"
mv -f "$DIR/lordbooks.novo" "$DIR/lordbooks"
cp "$ICON" "$DIR/LordBooks.png"
ln -sf "$DIR/lordbooks" "$LINK"
cat > "$MENU" <<DESKTOP
[Desktop Entry]
Type=Application
Name=Lord Books
Comment=E-book library
Comment[pt]=Biblioteca de e-books
Exec="$DIR/lordbooks" -open
Icon=$DIR/LordBooks.png
Categories=Office;Literature;
Terminal=false
DESKTOP
chmod 644 "$MENU"

echo
diz "Pronto! Procure por \"Lord Books\" no menu de aplicativos." \
    "Done! Look for \"Lord Books\" in your applications menu."
diz "Para fechar o programa, use \"Encerrar Lord Books\" no menu lateral da página." \
    "To quit the program, use \"Quit Lord Books\" in the page's sidebar."
if [ -z "${LB_NAO_ABRIR:-}" ]; then
  nohup "$DIR/lordbooks" -open >/dev/null 2>&1 &
fi
