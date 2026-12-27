# CLI cnp: testes no Windows. Na raiz do repositório:
#   powershell -NoProfile -ExecutionPolicy Bypass -File cli\cnp\test-windows.ps1
# Resultado: docs\validation\cnp-0.1.0\windows.txt
$repo = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$exe = Join-Path $repo "cli\cnp\dist\cnp.exe"
$out = Join-Path $repo "docs\validation\cnp-0.1.0\windows.txt"
New-Item -ItemType Directory -Force (Split-Path $out) | Out-Null
Set-Content $out "# cnp - Windows - $(Get-Date -Format s)" -Encoding UTF8
function S($m) { Add-Content $out $m -Encoding UTF8 }
$script:ok = 0; $script:bad = 0
function Check($label, [bool]$cond, $detail = "") { if ($cond) { $script:ok++; S "[APROVADO] $label $detail" } else { $script:bad++; S "[REPROVADO] $label $detail" } }
[Console]::OutputEncoding = [Text.Encoding]::UTF8
function Cnp([string[]]$a, [hashtable]$envs = @{}) {
  $saved = @{}
  foreach ($k in $envs.Keys) { $saved[$k] = [Environment]::GetEnvironmentVariable($k, "Process"); [Environment]::SetEnvironmentVariable($k, $envs[$k], "Process") }
  try { $sw = [Diagnostics.Stopwatch]::StartNew(); $o = & $exe @a 2>&1 | ForEach-Object { "$_" }; $c = $LASTEXITCODE; $t = $sw.Elapsed.TotalSeconds }
  finally { foreach ($k in $envs.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k], "Process") } }
  @{ out = ($o -join "`n"); code = $c; secs = [math]::Round($t, 1) }
}
function Show($r, $n = 6) { ($r.out -split "`n" | Select-Object -First $n | ForEach-Object { "      | $_" }) -join "`n" }
$LAB = "lab01-serverless-api"; $C = "cnp-$LAB"

docker rm -f $C 2>&1 | Out-Null
S "docker $(docker version --format '{{.Server.Version}}') | $(Get-Item $exe | ForEach-Object { '{0} {1:N1} MB' -f $_.Name, ($_.Length / 1MB) })"

S ""; S "## Básicos"
$r = Cnp @("version"); Check "cnp version" ($r.code -eq 0 -and $r.out -match "^cnp 0\.1\.0") $r.out
$r = Cnp @(); Check "sem argumentos mostra o uso (exit 2)" ($r.code -eq 2 -and $r.out -match "cnp lab start")
$r = Cnp @("lab", "list"); Check "lab list (catálogo online)" ($r.code -eq 0 -and $r.out -match $LAB -and $r.out -match "0\.4\.1") "em $($r.secs)s"; S (Show $r)
$r = Cnp @("lab", "info", $LAB); Check "lab info" ($r.code -eq 0 -and $r.out -match "ludsilva/dva-lab01:0\.4\.1" -and $r.out -match "Desafio 3" -and $r.out -match "Query"); S (Show $r 4)
$r = Cnp @("lab", "info", "nao-existe"); Check "lab desconhecido lista os disponíveis" ($r.code -eq 1 -and $r.out -match $LAB); S (Show $r 3)
$r = Cnp @("lab", "start", $LAB, "--version", "9.9.9", "--dry-run"); Check "versão inexistente informa as versões" ($r.code -eq 1 -and $r.out -match "0\.4\.1")
$r = Cnp @("lab", "start", $LAB, "--port", "80", "--dry-run"); Check "porta fora da faixa recusada (exit 2)" ($r.code -eq 2)
$r = Cnp @("lab", "start", $LAB, "--foo"); Check "opção desconhecida recusada (exit 2)" ($r.code -eq 2)

S ""; S "## Atualização"
$r = Cnp @("update", "--check"); Check "update --check" ($r.code -eq 0 -and $r.out -match "Catálogo atualizado"); S (Show $r)
$r = Cnp @("update", "--foo"); Check "update recusa opção desconhecida (exit 2)" ($r.code -eq 2)
$r = Cnp @("update", "--check") @{ HTTPS_PROXY = "http://127.0.0.1:9" }; Check "update sem internet: erro claro, exit 1" ($r.code -eq 1 -and $r.out -match "sem conexão"); S (Show $r 3)

S ""; S "## Comando docker montado (--dry-run)"
$r = Cnp @("lab", "start", $LAB, "--port", "4590", "--keep-code", "--dry-run"); S "      $($r.out)"
Check "porta só em 127.0.0.1, na porta pedida" ($r.out -match "-p 127\.0\.0\.1:4590:4580")
Check "--cap-drop ALL, no-new-privileges e limite de memória" ($r.out -match "--cap-drop ALL" -and $r.out -match "--security-opt no-new-privileges" -and $r.out -match "--memory 2g")
Check "--rm, nome e rótulo" ($r.out -match "--rm" -and $r.out -match "--name $C" -and $r.out -match "--label cnp\.lab=$LAB")
Check "volume do código com --keep-code" ($r.out -match "-v cnp-$LAB-src:/lab/src")
Check "nenhuma opção perigosa" ($r.out -notmatch "--privileged|docker\.sock|--network host|--pid")

S ""; S "## Catálogo adulterado (pasta local)"
$cat = Join-Path $env:TEMP "cnp-evil-catalog"; Remove-Item -Recurse -Force $cat -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force "$cat\labs\ok" | Out-Null
$idx = @"
apiVersion: v1
entries:
  evil-ns:
    - {name: evil-ns, version: "1.0.0", image: "evil/x:1", url: "labs/ok/lab.yaml"}
  evil-flag:
    - {name: evil-flag, version: "1.0.0", image: "--privileged/x:1", url: "labs/ok/lab.yaml"}
  evil-path:
    - {name: evil-path, version: "1.0.0", image: "ludsilva/x:1", url: "../../etc/passwd.yaml"}
  evil-name:
    - {name: "Evil Name;rm", version: "1.0.0", image: "ludsilva/x:1", url: "labs/ok/lab.yaml"}
  nao-publicada:
    - {name: nao-publicada, version: "0.0.1", image: "ludsilva/nao-existe-zz:0.0.1", url: "labs/ok/lab.yaml"}
"@
[IO.File]::WriteAllText("$cat\index.yaml", $idx)
$labYaml = @"
apiVersion: cloudnapratica/v1
kind: Lab
metadata: {name: nao-publicada, version: "0.0.1", title: Teste}
spec: {environment: {image: "ludsilva/nao-existe-zz:0.0.1", port: 4580}}
"@
[IO.File]::WriteAllText("$cat\labs\ok\lab.yaml", $labYaml)
$e = @{ CNP_CATALOG = $cat }
foreach ($n in "evil-ns", "evil-flag", "evil-path") { $r = Cnp @("lab", "start", $n, "--dry-run") $e; Check "$n recusado" ($r.code -eq 1 -and $r.out -match "inválid|recusada") (($r.out -split "`n")[0]) }
$r = Cnp @("lab", "start", "Evil Name;rm", "--dry-run") $e; Check "nome com caracteres perigosos recusado" ($r.code -eq 1)
$r = Cnp @("lab", "start", "nao-publicada", "--port", "4593") $e; Check "imagem não publicada: erro claro, sem container" ($r.code -eq 1 -and $r.out -match "baixar" -and -not (docker ps -aq --filter "name=cnp-nao-publicada")) (($r.out -split "`n" | Select-Object -Last 3) -join " / ")
[IO.File]::WriteAllText("$cat\index.yaml", "apiVersion: v2`nentries: {}`n")
$r = Cnp @("lab", "list") $e; Check "apiVersion desconhecida pede atualizar a cnp" ($r.code -eq 1 -and $r.out -match "v2" -and $r.out -match "Atualize")

S ""; S "## Docker indisponível"
$r = Cnp @("lab", "start", $LAB) @{ DOCKER_HOST = "tcp://127.0.0.1:9" }; Check "Docker parado: mensagem amigável, exit 1" ($r.code -eq 1 -and $r.out -match "não responde") "em $($r.secs)s"; S (Show $r 3)
$r = Cnp @("lab", "stop", $LAB) @{ DOCKER_HOST = "tcp://127.0.0.1:9" }; Check "stop com Docker parado" ($r.code -eq 1 -and $r.out -match "não responde")
$r = Cnp @("lab", "list") @{ DOCKER_HOST = "tcp://127.0.0.1:9" }; Check "list funciona sem Docker (situação '-')" ($r.code -eq 0 -and $r.out -match $LAB)
$r = Cnp @("lab", "start", $LAB) @{ PATH = "$env:SystemRoot\System32" }; Check "Docker não instalado: mensagem amigável" ($r.code -eq 1 -and $r.out -match "não foi encontrado"); S (Show $r 2)

S ""; S "## Catálogo sem internet"
$r = Cnp @("lab", "list") @{ HTTPS_PROXY = "http://127.0.0.1:9" }; Check "sem internet usa a cópia guardada e avisa" ($r.code -eq 0 -and $r.out -match "cópia guardada" -and $r.out -match $LAB); S (Show $r 3)
$r = Cnp @("lab", "info", $LAB) @{ HTTPS_PROXY = "http://127.0.0.1:9" }; Check "info sem internet também usa a cópia" ($r.code -eq 0 -and $r.out -match "Query")
$empty = Join-Path $env:TEMP "cnp-empty-cache"; Remove-Item -Recurse -Force $empty -ErrorAction SilentlyContinue; New-Item -ItemType Directory $empty | Out-Null
$r = Cnp @("lab", "list") @{ HTTPS_PROXY = "http://127.0.0.1:9"; LOCALAPPDATA = $empty }; Check "sem internet e sem cópia: erro claro" ($r.code -eq 1 -and $r.out -match "primeira vez"); S (Show $r 2)

S ""; S "## Subir, repetir, parar"
$r = Cnp @("lab", "start", $LAB, "--no-open"); Check "start sobe o lab" ($r.code -eq 0 -and $r.out -match "http://127\.0\.0\.1:4580/\?token=") "em $($r.secs)s"; S (Show $r 8)
$url = [regex]::Match($r.out, "http://127\.0\.0\.1:4580/\?token=[A-Za-z0-9_-]+").Value
Check "página sem token: 401" ((curl.exe -s -o NUL -w "%{http_code}" "http://127.0.0.1:4580/") -eq "401")
Check "endereço com token: 302 (grava o cookie)" ((curl.exe -s -o NUL -w "%{http_code}" $url) -eq "302")
$ins = docker inspect $C --format "{{.HostConfig.CapDrop}} {{.HostConfig.SecurityOpt}} {{.HostConfig.Memory}} {{json .HostConfig.PortBindings}} {{.HostConfig.AutoRemove}}"
S "      inspect: $ins"
Check "container criado com os padrões seguros" ($ins -match "\[ALL\]" -and $ins -match "no-new-privileges" -and $ins -match "2147483648" -and $ins -match '"HostIp":"127\.0\.0\.1"' -and $ins -match "true$")
$r = Cnp @("lab", "list"); Check "list mostra 'rodando'" ($r.out -match "rodando")
$r = Cnp @("lab", "start", $LAB, "--no-open"); Check "start de novo: reaproveita e mostra o mesmo endereço" ($r.code -eq 0 -and $r.out -match "já estava rodando" -and $r.out -match [regex]::Escape($url)) "em $($r.secs)s"
$blk = [Net.Sockets.TcpListener]::new([Net.IPAddress]::Any, 4591); $blk.Start()
docker rm -f $C 2>&1 | Out-Null
$r = Cnp @("lab", "start", $LAB, "--no-open", "--port", "4591"); Check "porta ocupada: erro claro e sugere outra" ($r.code -eq 1 -and $r.out -match "4591" -and $r.out -match "4592") (($r.out -split "`n")[0..1] -join " / ")
$blk.Stop()
$r = Cnp @("lab", "start", $LAB, "--no-open", "--port", "4592", "--keep-code"); Check "porta alternativa + --keep-code" ($r.code -eq 0 -and $r.out -match ":4592/\?token=" -and $r.out -match "cnp-$LAB-src")
$r = Cnp @("lab", "stop", $LAB); Check "stop para e remove" ($r.code -eq 0 -and $r.out -match "parado" -and -not (docker ps -aq --filter "name=^$C$")) "em $($r.secs)s"; S (Show $r 3)
$r = Cnp @("lab", "stop", $LAB); Check "stop de novo: avisa que não está rodando (exit 0)" ($r.code -eq 0 -and $r.out -match "não está rodando")
Check "o volume do código sobreviveu ao stop" ([bool](docker volume ls -q --filter "name=cnp-$LAB-src"))
docker volume rm -f "cnp-$LAB-src" 2>&1 | Out-Null

S ""; S "## Console do Windows (página de código)"
[Console]::OutputEncoding = [Text.Encoding]::GetEncoding(850)
$r = Cnp @("lab", "list"); S "      com a página de código 850 (padrão do PowerShell 5.1): $(($r.out -split "`n")[0])"
S "      (informativo: este teste captura a saída com a decodificação 850 do PowerShell; o que importa é o console interativo, a conferir à mão)"
[Console]::OutputEncoding = [Text.Encoding]::UTF8

S ""; S "containers restantes: $(@(docker ps -aq --filter 'label=cnp.lab' | Where-Object { $_ }).Count)"
S "APROVADOS: $script:ok  REPROVADOS: $script:bad"; S "FIM"
