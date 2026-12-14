# Instala o Lord Books para o usuário atual, sem pedir administrador.
# Rodar de novo atualiza o programa; a biblioteca (.lordbooks) não é alterada.
param([switch]$Remover)
$ErrorActionPreference = 'Stop'

# Português se ele estiver entre os idiomas do Windows; senão, inglês. LB_LANG=pt|en força um.
$lingua = $env:LB_LANG
if (-not $lingua) {
  $idiomas = @((Get-UICulture).Name)
  try { $idiomas += (Get-WinUserLanguageList).LanguageTag } catch {}
  $lingua = if ($idiomas -match '^pt') { 'pt' } else { 'en' }
}
function Diz($pt, $en) { if ($lingua -eq 'pt') { Write-Host $pt } else { Write-Host $en } }

$dir = Join-Path $env:LOCALAPPDATA 'Programs\Lord Books'
$exe = Join-Path $dir 'lordbooks.exe'
$atalhos = @(
  (Join-Path ([Environment]::GetFolderPath('Programs')) 'Lord Books.lnk'),
  (Join-Path ([Environment]::GetFolderPath('Desktop')) 'Lord Books.lnk')
)

# Encerra a versão que estiver aberta: o Windows não deixa trocar um programa em uso.
function Encerrar {
  $abertos = @(Get-Process lordbooks -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $exe })
  if ($abertos.Count -eq 0) { return }
  try { Invoke-WebRequest -UseBasicParsing -Method Post -TimeoutSec 5 http://127.0.0.1:8484/api/quit | Out-Null } catch {}
  foreach ($p in $abertos) {
    if (-not $p.WaitForExit(5000)) { $p.Kill(); $p.WaitForExit() }
  }
}

if ($Remover) {
  Encerrar
  foreach ($a in $atalhos) { if (Test-Path -LiteralPath $a) { Remove-Item -LiteralPath $a } }
  if (Test-Path -LiteralPath $dir) { Remove-Item -LiteralPath $dir -Recurse -Force }
  $dados = Join-Path $env:USERPROFILE '.lordbooks'
  Diz "Lord Books removido. Seus livros continuam em $dados" "Lord Books removed. Your books are still in $dados"
  exit 0
}

Diz 'Instalando o Lord Books...' 'Installing Lord Books...'
$origem = Join-Path $PSScriptRoot 'lordbooks.exe'
$icone = Join-Path $PSScriptRoot 'LordBooks.ico'
New-Item -ItemType Directory -Force $dir | Out-Null
Encerrar

if (Test-Path -LiteralPath $origem) {
  Copy-Item -LiteralPath $origem $exe -Force
} else { # rodando de dentro do código-fonte
  $raiz = Join-Path $PSScriptRoot '..\..'
  if (-not (Test-Path (Join-Path $raiz 'go.mod')) -or -not (Get-Command go -ErrorAction SilentlyContinue)) {
    Diz 'Não encontrei o programa. Baixe LordBooks-Windows.zip, extraia tudo e execute o instalador.' `
        'The program is missing. Download LordBooks-Windows.zip, extract everything and run the installer.'
    exit 1
  }
  Diz 'Compilando a partir do código-fonte...' 'Building from source...'
  Push-Location $raiz
  try { go build -o $exe ./cmd/lordbooks; if ($LASTEXITCODE -ne 0) { exit 1 } } finally { Pop-Location }
  $icone = Join-Path $PSScriptRoot '..\icones\LordBooks.ico'
}
Copy-Item -LiteralPath $icone (Join-Path $dir 'LordBooks.ico') -Force
# Retira a marca de "baixado da internet" só deste programa, que a pessoa acabou de autorizar.
Unblock-File -LiteralPath $exe

$shell = New-Object -ComObject WScript.Shell
foreach ($a in $atalhos) {
  $s = $shell.CreateShortcut($a)
  $s.TargetPath = $exe
  $s.Arguments = '-open'
  $s.WorkingDirectory = $dir
  $s.IconLocation = Join-Path $dir 'LordBooks.ico'
  $s.WindowStyle = 7 # janela minimizada; fechá-la também encerra o programa
  $s.Save()
}

Write-Host ''
Diz 'Pronto! O Lord Books está no menu Iniciar e na área de trabalho.' `
    'Done! Lord Books is in the Start menu and on the desktop.'
Diz 'Para fechar o programa, use "Encerrar Lord Books" no menu lateral da página.' `
    'To quit the program, use "Quit Lord Books" in the page''s sidebar.'
if (-not $env:LB_NAO_ABRIR) { Start-Process -FilePath $atalhos[0] }
