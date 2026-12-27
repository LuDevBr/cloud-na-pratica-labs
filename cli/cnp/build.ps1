# Testa e compila a cnp para Windows e Linux dentro de um container do Go (nada é instalado no computador).
# Uso (em cli\cnp):  powershell -NoProfile -ExecutionPolicy Bypass -File build.ps1
$ErrorActionPreference = "Stop"
$src = $PSScriptRoot
$go = "golang@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa"   # Go 1.27.5
docker run --rm -v "${src}:/src" -v cnp-gocache:/root/.cache/go-build -v cnp-gomod:/go/pkg/mod `
  -w /src $go sh build.sh
if ($LASTEXITCODE -ne 0) { throw "build falhou" }
Get-ChildItem "$src\dist" | ForEach-Object { "{0,-18} {1:N1} MB" -f $_.Name, ($_.Length / 1MB) }
