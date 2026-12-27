#!/usr/bin/env bash
# CLI cnp no WSL2 (bash). Uso: bash test-wsl.sh "<raiz do repo>" <saida>
set -u
R="${1:?raiz do repo}"; LOG="${2:?saida}"; : > "$LOG"
say() { printf '%s\n' "$*" >> "$LOG"; }
OK=0; BAD=0
check() { if [ "$2" = "1" ]; then OK=$((OK+1)); say "[APROVADO] $1 ${3:-}"; else BAD=$((BAD+1)); say "[REPROVADO] $1 ${3:-}"; fi; }
has() { printf '%s' "$1" | grep -Eq -- "$2"; }
hasnt() { ! printf '%s' "$1" | grep -Eq -- "$2"; }
D="$HOME/cnp-spike"; rm -rf "$D"; mkdir -p "$D"; cp "$R/cli/cnp/dist/cnp-linux-amd64" "$D/cnp"; chmod +x "$D/cnp"; CNP="$D/cnp"
LAB=lab01-serverless-api; C="cnp-$LAB"
docker rm -f "$C" >/dev/null 2>&1
say "# cnp - WSL2 - $(date -Is) - $(. /etc/os-release; echo "$PRETTY_NAME") - docker $(docker version --format '{{.Server.Version}}') - $(du -h "$CNP" | cut -f1) - $(df -T "$D" | awk 'NR==2{print $2}')"

# cn: roda a cnp com variáveis de ambiente opcionais ("VAR=valor"), devolve a saída; o código fica em $RC
cn() { local envs=(); while [ "${1:-}" != "--" ]; do envs+=("$1"); shift; done; shift; OUT=$(env "${envs[@]}" "$CNP" "$@" 2>&1); RC=$?; }

say ""; say "## Básicos"
cn -- version; check "cnp version" "$([ $RC = 0 ] && has "$OUT" '^cnp 0\.1\.0' && echo 1)" "$OUT"
cn -- ; check "sem argumentos mostra o uso (exit 2)" "$([ $RC = 2 ] && has "$OUT" 'cnp lab start' && echo 1)"
T0=$SECONDS; cn -- lab list; check "lab list (catálogo online)" "$([ $RC = 0 ] && has "$OUT" "$LAB.*0\.4\.1" && echo 1)" "em $((SECONDS-T0))s"; say "$OUT" | head -3
cn -- lab info $LAB; check "lab info" "$([ $RC = 0 ] && has "$OUT" 'ludsilva/dva-lab01:0\.4\.1' && has "$OUT" 'Query' && echo 1)"
cn -- lab info nao-existe; check "lab desconhecido lista os disponíveis" "$([ $RC = 1 ] && has "$OUT" "$LAB" && echo 1)"
cn -- lab start $LAB --version 9.9.9 --dry-run; check "versão inexistente informa as versões" "$([ $RC = 1 ] && has "$OUT" '0\.4\.1' && echo 1)"
cn -- lab start $LAB --port 80 --dry-run; check "porta fora da faixa recusada (exit 2)" "$([ $RC = 2 ] && echo 1)"

say ""; say "## Atualização"
cn -- update --check; check "update --check" "$([ $RC = 0 ] && has "$OUT" 'Catálogo atualizado' && echo 1)" "$(printf '%s' "$OUT" | tr '\n' ' ')"
cn -- update --foo; check "update recusa opção desconhecida (exit 2)" "$([ $RC = 2 ] && echo 1)"
cn HTTPS_PROXY=http://127.0.0.1:9 -- update --check; check "update sem internet: erro claro, exit 1" "$([ $RC = 1 ] && has "$OUT" 'sem conexão' && echo 1)"

say ""; say "## Comando docker montado (--dry-run)"
cn -- lab start $LAB --port 4590 --keep-code --dry-run; say "      $OUT"
check "porta só em 127.0.0.1" "$(has "$OUT" '-p 127\.0\.0\.1:4590:4580' && echo 1)"
check "cap-drop, no-new-privileges, memória" "$(has "$OUT" '--cap-drop ALL' && has "$OUT" '--security-opt no-new-privileges' && has "$OUT" '--memory 2g' && echo 1)"
check "volume com --keep-code" "$(has "$OUT" "-v cnp-$LAB-src:/lab/src" && echo 1)"
check "nenhuma opção perigosa" "$(hasnt "$OUT" '--privileged|docker\.sock|--network host|--pid' && echo 1)"

say ""; say "## Catálogo adulterado"
CAT="$D/evil"; mkdir -p "$CAT/labs/ok"
cat > "$CAT/index.yaml" <<'EOF'
apiVersion: v1
entries:
  evil-ns:
    - {name: evil-ns, version: "1.0.0", image: "evil/x:1", url: "labs/ok/lab.yaml"}
  evil-flag:
    - {name: evil-flag, version: "1.0.0", image: "--privileged/x:1", url: "labs/ok/lab.yaml"}
  evil-path:
    - {name: evil-path, version: "1.0.0", image: "ludsilva/x:1", url: "../../etc/passwd.yaml"}
  nao-publicada:
    - {name: nao-publicada, version: "0.0.1", image: "ludsilva/nao-existe-zz:0.0.1", url: "labs/ok/lab.yaml"}
EOF
cat > "$CAT/labs/ok/lab.yaml" <<'EOF'
apiVersion: cloudnapratica/v1
kind: Lab
metadata: {name: nao-publicada, version: "0.0.1", title: Teste}
spec: {environment: {image: "ludsilva/nao-existe-zz:0.0.1", port: 4580}}
EOF
for n in evil-ns evil-flag evil-path; do cn CNP_CATALOG="$CAT" -- lab start $n --dry-run; check "$n recusado" "$([ $RC = 1 ] && has "$OUT" 'inválid|recusada' && echo 1)" "$(printf '%s' "$OUT" | head -1)"; done
cn CNP_CATALOG="$CAT" -- lab start nao-publicada --port 4593; check "imagem não publicada: erro claro, sem container" "$([ $RC = 1 ] && has "$OUT" 'baixar' && [ -z "$(docker ps -aq --filter name=cnp-nao-publicada)" ] && echo 1)"
printf 'apiVersion: v2\nentries: {}\n' > "$CAT/index.yaml"
cn CNP_CATALOG="$CAT" -- lab list; check "apiVersion desconhecida pede atualizar a cnp" "$([ $RC = 1 ] && has "$OUT" 'Atualize' && echo 1)"

say ""; say "## Docker indisponível"
cn DOCKER_HOST=tcp://127.0.0.1:9 -- lab start $LAB; check "Docker parado: mensagem amigável" "$([ $RC = 1 ] && has "$OUT" 'não responde' && echo 1)"; say "      $(printf '%s' "$OUT" | head -1)"
cn DOCKER_HOST=tcp://127.0.0.1:9 -- lab stop $LAB; check "stop com Docker parado" "$([ $RC = 1 ] && has "$OUT" 'não responde' && echo 1)"
cn DOCKER_HOST=tcp://127.0.0.1:9 -- lab list; check "list funciona sem Docker" "$([ $RC = 0 ] && has "$OUT" "$LAB" && echo 1)"
cn PATH=/usr/local/sbin:/sbin -- lab start $LAB; check "Docker não instalado: mensagem amigável" "$([ $RC = 1 ] && has "$OUT" 'não foi encontrado' && echo 1)"

say ""; say "## Catálogo sem internet"
cn -- lab list >/dev/null
cn HTTPS_PROXY=http://127.0.0.1:9 -- lab list; check "sem internet usa a cópia guardada e avisa" "$([ $RC = 0 ] && has "$OUT" 'cópia guardada' && has "$OUT" "$LAB" && echo 1)"; say "      $(printf '%s' "$OUT" | head -1)"
cn HTTPS_PROXY=http://127.0.0.1:9 -- lab info $LAB; check "info sem internet também usa a cópia" "$([ $RC = 0 ] && has "$OUT" 'Query' && echo 1)"
mkdir -p "$D/emptycache"
cn HTTPS_PROXY=http://127.0.0.1:9 XDG_CACHE_HOME="$D/emptycache" -- lab list; check "sem internet e sem cópia: erro claro" "$([ $RC = 1 ] && has "$OUT" 'primeira vez' && echo 1)"; say "      $(printf '%s' "$OUT" | head -1)"

say ""; say "## Subir, repetir, parar"
cn -- lab start $LAB --no-open; check "start sobe o lab" "$([ $RC = 0 ] && has "$OUT" 'http://127\.0\.0\.1:4580/\?token=' && echo 1)" "$(printf '%s' "$OUT" | tail -4 | tr '\n' ' ')"
URL=$(printf '%s' "$OUT" | grep -Eo 'http://127\.0\.0\.1:4580/\?token=[A-Za-z0-9_-]+' | head -1)
check "página sem token: 401" "$([ "$(curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:4580/)" = 401 ] && echo 1)"
check "endereço com token: 302" "$([ "$(curl -s -o /dev/null -w '%{http_code}' "$URL")" = 302 ] && echo 1)"
INS=$(docker inspect $C --format '{{.HostConfig.CapDrop}} {{.HostConfig.SecurityOpt}} {{.HostConfig.Memory}} {{json .HostConfig.PortBindings}} {{.HostConfig.AutoRemove}}')
say "      inspect: $INS"
check "container criado com os padrões seguros" "$(has "$INS" '\[ALL\]' && has "$INS" 'no-new-privileges' && has "$INS" '2147483648' && has "$INS" '"HostIp":"127\.0\.0\.1"' && has "$INS" 'true$' && echo 1)"
cn -- lab list; check "list mostra 'rodando'" "$(has "$OUT" 'rodando' && echo 1)"
cn -- lab start $LAB --no-open; check "start de novo: reaproveita e mostra o mesmo endereço" "$([ $RC = 0 ] && has "$OUT" 'já estava rodando' && printf '%s' "$OUT" | grep -qF "$URL" && echo 1)"
docker rm -f $C >/dev/null 2>&1
python3 -c "import socket,time; s=socket.socket(); s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1); s.bind(('0.0.0.0',4591)); s.listen(1); time.sleep(25)" &
BLK=$!; sleep 1
cn -- lab start $LAB --no-open --port 4591; check "porta ocupada: erro claro e sugere outra" "$([ $RC = 1 ] && has "$OUT" '4591' && has "$OUT" '4592' && echo 1)" "$(printf '%s' "$OUT" | head -2 | tr '\n' ' ')"
kill $BLK 2>/dev/null; wait $BLK 2>/dev/null
cn -- lab start $LAB --no-open --port 4592 --keep-code; check "porta alternativa + --keep-code" "$([ $RC = 0 ] && has "$OUT" ':4592/\?token=' && has "$OUT" "cnp-$LAB-src" && echo 1)"
T0=$SECONDS; cn -- lab stop $LAB; check "stop para e remove" "$([ $RC = 0 ] && has "$OUT" 'parado' && [ -z "$(docker ps -aq --filter name=^$C\$)" ] && echo 1)" "em $((SECONDS-T0))s"
cn -- lab stop $LAB; check "stop de novo: avisa que não está rodando (exit 0)" "$([ $RC = 0 ] && has "$OUT" 'não está rodando' && echo 1)"
check "o volume do código sobreviveu ao stop" "$([ -n "$(docker volume ls -q --filter name=cnp-$LAB-src)" ] && echo 1)"
docker volume rm -f "cnp-$LAB-src" >/dev/null 2>&1

say ""; say "containers restantes: $(docker ps -aq --filter label=cnp.lab | wc -l)"
say "APROVADOS: $OK  REPROVADOS: $BAD"; say "FIM"
cd "$HOME"; rm -rf "$D"
