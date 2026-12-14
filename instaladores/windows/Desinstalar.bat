@echo off
setlocal
title Lord Books
if not exist "%~dp0programa\instalar.ps1" if not exist "%~dp0instalar.ps1" (
  echo Extraia o arquivo ZIP inteiro antes de desinstalar:
  echo clique com o botao direito no ZIP e escolha "Extrair tudo".
  echo.
  echo Extract the whole ZIP file before uninstalling:
  echo right-click the ZIP and choose "Extract All".
  goto fim
)
set "PS1=%~dp0programa\instalar.ps1"
if not exist "%PS1%" set "PS1=%~dp0instalar.ps1"
powershell -NoProfile -ExecutionPolicy Bypass -File "%PS1%" -Remover
if errorlevel 1 (
  echo Algo deu errado. Copie as mensagens acima e relate em:
  echo Something went wrong. Copy the messages above and report them at:
  echo https://github.com/LordRadamanthys/lord-books/issues
)
:fim
echo.
if not defined LB_NAO_ABRIR pause
