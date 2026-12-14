#!/bin/bash
# Instala o Lord Books em ~/Applications. Não pede senha de administrador.
# Rodar de novo atualiza o programa; a biblioteca (~/.lordbooks) não é alterada.
set -euo pipefail
cd "$(dirname "$0")"

APP="$HOME/Applications/Lord Books.app"

# Português se ele estiver entre os idiomas do sistema; senão, inglês. LB_LANG=pt|en força um.
LINGUA="${LB_LANG:-}"
if [ -z "$LINGUA" ]; then
  if defaults read -g AppleLanguages 2>/dev/null | grep -qiE '^ *"?pt\b'; then LINGUA=pt; else LINGUA=en; fi
fi
diz() { if [ "$LINGUA" = pt ]; then echo "$1"; else echo "$2"; fi; } # português, inglês

fim() {
  local code=$?
  if [ "$code" -ne 0 ]; then
    echo
    diz "A instalação não terminou. Copie as mensagens acima e relate em:" \
        "The installation did not finish. Copy the messages above and report them at:"
    echo "https://github.com/LordRadamanthys/lord-books/issues"
  fi
  [ ! -t 0 ] || read -rp "$(diz "Pressione Enter para fechar." "Press Enter to close.") " || true
}
trap fim EXIT

diz "Instalando o Lord Books..." "Installing Lord Books..."

case "$(uname -m)" in
  arm64) BIN=programa/lordbooks-arm64 ;;
  *)     BIN=programa/lordbooks-intel ;;
esac
ICON=programa/LordBooks.icns
TMP=$(mktemp -d)
trap 'fim; rm -rf "$TMP"' EXIT

if [ ! -f "$BIN" ]; then # rodando de dentro do código-fonte
  if [ -f ../../go.mod ] && command -v go >/dev/null; then
    diz "Compilando a partir do código-fonte..." "Building from source..."
    (cd ../.. && go build -o "$TMP/lordbooks" ./cmd/lordbooks)
    BIN="$TMP/lordbooks"
    ICON=../icones/LordBooks.icns
  else
    diz "Não encontrei o programa. Baixe LordBooks-Mac.zip, abra-o e execute o instalador de dentro da pasta que aparecer." \
        "The program is missing. Download LordBooks-Mac.zip, open it and run the installer from inside the folder that appears."
    exit 1
  fi
fi

# Encerra a versão que estiver aberta, para poder trocá-la.
curl -fsS -m 5 -X POST http://127.0.0.1:8484/api/quit >/dev/null 2>&1 && sleep 1 || true

rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
cp "$BIN" "$APP/Contents/MacOS/lordbooks"
cp "$ICON" "$APP/Contents/Resources/LordBooks.icns"
cat > "$APP/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>CFBundleName</key><string>Lord Books</string>
  <key>CFBundleIdentifier</key><string>io.github.lordradamanthys.lord-books</string>
  <key>CFBundleExecutable</key><string>abrir</string>
  <key>CFBundleIconFile</key><string>LordBooks</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>0.1</string>
  <key>LSUIElement</key><true/>
</dict></plist>
PLIST
# O programa continua em segundo plano e este script termina, para que abrir o ícone de
# novo volte a mostrar a página.
cat > "$APP/Contents/MacOS/abrir" <<'SH'
#!/bin/bash
LOG="$HOME/Library/Logs/LordBooks.log"
mkdir -p "$HOME/Library/Logs"
nohup "$(dirname "$0")/lordbooks" -open >"$LOG" 2>&1 &
PID=$!
sleep 2
if ! kill -0 "$PID" 2>/dev/null && ! wait "$PID"; then
  if defaults read -g AppleLanguages 2>/dev/null | grep -qiE '^ *"?pt\b'; then
    osascript -e 'display alert "O Lord Books não abriu" message "Os detalhes estão em Biblioteca/Logs/LordBooks.log, na sua pasta de usuário."'
  else
    osascript -e 'display alert "Lord Books did not open" message "Details are in Library/Logs/LordBooks.log, in your home folder."'
  fi
fi
SH
chmod +x "$APP/Contents/MacOS/abrir" "$APP/Contents/MacOS/lordbooks"
# Arquivos baixados trazem uma marca que faria o macOS bloquear de novo o aplicativo que
# a pessoa acabou de autorizar ao abrir este instalador. Só a deste aplicativo é retirada.
xattr -dr com.apple.quarantine "$APP" 2>/dev/null || true

echo
diz "Pronto! O Lord Books está na pasta Aplicativos do seu usuário." \
    "Done! Lord Books is in your user's Applications folder."
diz "Procure por \"Lord Books\" no Spotlight (Cmd + Espaço) quando quiser abrir." \
    "Look for \"Lord Books\" in Spotlight (Cmd + Space) whenever you want to open it."
diz "Para fechar o programa, use \"Encerrar Lord Books\" no menu lateral da página." \
    "To quit the program, use \"Quit Lord Books\" in the page's sidebar."
echo
if [ -z "${LB_NAO_ABRIR:-}" ]; then open "$APP"; fi
