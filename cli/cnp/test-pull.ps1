$ErrorActionPreference = 'Continue'
$out = Join-Path $PSScriptRoot '..\..\docs\validation\cnp-spike\pull-dockerhub-0.4.1.txt'
$cnp = Join-Path $PSScriptRoot 'dist\cnp.exe'
$img = 'ludsilva/dva-lab01:0.4.1'
$lines = @()
$lines += "# cnp lab start contra a imagem publicada - $(Get-Date -Format s)"
docker rm -f cnp-lab01-serverless-api 2>&1 | Out-Null
$r = docker rmi $img 2>&1 | Out-String
$lines += "rmi: $($r.Trim())"
$t0 = Get-Date
$o = & $cnp lab start lab01-serverless-api --no-open --port 4595 2>&1 | Out-String
$lines += "start em $([int]((Get-Date) - $t0).TotalSeconds)s"
$lines += $o
$lines += "digest local: " + (docker image inspect $img --format '{{index .RepoDigests 0}}')
$lines += "container: " + (docker ps --filter name=cnp-lab01 --format '{{.Names}} {{.Status}} {{.Ports}}')
$url = [regex]::Match($o, 'http://127\.0\.0\.1:4595/\?token=[A-Za-z0-9_-]+').Value
if ($url) {
  $c1 = (curl.exe -s -o NUL -w '%{http_code}' http://127.0.0.1:4595/)
  $c2 = (curl.exe -s -o NUL -w '%{http_code}' $url)
  $lines += "sem token: $c1 (esperado 401); com token: $c2 (esperado 302)"
}
& $cnp lab stop lab01-serverless-api 2>&1 | Out-Null
$lines += "containers restantes: " + (docker ps -aq --filter label=cnp.lab | Measure-Object).Count
$lines += 'FIM'
[IO.File]::WriteAllLines($out, $lines, (New-Object Text.UTF8Encoding $true))
