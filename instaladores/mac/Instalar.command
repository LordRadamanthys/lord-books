#!/bin/bash
# Instala o Lord Books em ~/Applications. Não pede senha de administrador.
# Rodar de novo atualiza o programa; a biblioteca (~/.lordbooks) não é alterada.
set -euo pipefail
cd "$(dirname "$0")"

APP="$HOME/Applications/Lord Books.app"

fim() {
  local code=$?
  if [ "$code" -ne 0 ]; then
    echo
    echo "A instalação não terminou. Copie as mensagens acima e relate em:"
    echo "https://github.com/LordRadamanthys/lord-books/issues"
  fi
  [ ! -t 0 ] || read -rp "Pressione Enter para fechar. " || true
}
trap fim EXIT

echo "Instalando o Lord Books..."

case "$(uname -m)" in
  arm64) BIN=programa/lordbooks-arm64 ;;
  *)     BIN=programa/lordbooks-intel ;;
esac
ICON=programa/LordBooks.icns
TMP=$(mktemp -d)
trap 'fim; rm -rf "$TMP"' EXIT

if [ ! -f "$BIN" ]; then # rodando de dentro do código-fonte
  if [ -f ../../go.mod ] && command -v go >/dev/null; then
    echo "Compilando a partir do código-fonte..."
    (cd ../.. && go build -o "$TMP/lordbooks" ./cmd/lordbooks)
    BIN="$TMP/lordbooks"
    ICON=../icones/LordBooks.icns
  else
    echo "Não encontrei o programa. Baixe o arquivo LordBooks-Mac.zip, abra-o e"
    echo "execute o instalador de dentro da pasta que aparecer."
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
  osascript -e 'display alert "O Lord Books não abriu" message "Os detalhes estão em Biblioteca/Logs/LordBooks.log, na sua pasta de usuário."'
fi
SH
chmod +x "$APP/Contents/MacOS/abrir" "$APP/Contents/MacOS/lordbooks"
# Arquivos baixados trazem uma marca que faria o macOS bloquear de novo o aplicativo que
# a pessoa acabou de autorizar ao abrir este instalador. Só a deste aplicativo é retirada.
xattr -dr com.apple.quarantine "$APP" 2>/dev/null || true

echo
echo "Pronto! O Lord Books está na pasta Aplicativos do seu usuário."
echo "Procure por \"Lord Books\" no Spotlight (Cmd + Espaço) quando quiser abrir."
echo "Para fechar o programa, use \"Encerrar Lord Books\" no menu lateral da página."
echo
if [ -z "${LB_NAO_ABRIR:-}" ]; then open "$APP"; fi
