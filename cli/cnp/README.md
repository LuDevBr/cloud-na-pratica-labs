# cnp - CLI do Cloud na Prática Labs

Versão 0.1.0 ([releases](https://github.com/LuDevBr/cloud-na-pratica-labs/releases)). Sobe os laboratórios do [catálogo público](https://github.com/LuDevBr/cloud-na-pratica-labs) com o Docker que você já tem instalado, usando opções de segurança por padrão.

Licença do código da CLI: Apache-2.0 (arquivo `LICENSE` na raiz do repositório). A licença das imagens dos laboratórios é outra: veja `LICENSE-IMAGE.md`.

## Requisitos

- Windows 10/11, WSL2 ou Linux baseado em Debian (x86-64), com Docker Desktop ou Docker Engine em execução.
- Use em computador com ambiente gráfico e navegador: o guia do lab abre no navegador. Linux sem ambiente gráfico (como servidor acessado só por SSH) não é indicado.
- macOS: não validado.

## Instalar

Os binários ficam na [página de releases](https://github.com/LuDevBr/cloud-na-pratica-labs/releases): `cnp.exe` (Windows 10/11), `cnp-linux-amd64` (WSL2 e Linux) e `SHA256SUMS`.

**Os binários não são assinados** (o projeto não tem custo de certificado). Por isso:

- **Windows:** ao abrir o `cnp.exe` pela primeira vez, o SmartScreen pode mostrar "O Windows protegeu o computador" ou "Editor desconhecido". Isso é esperado. Confira o SHA-256 (abaixo) e, se bater, clique em **Mais informações** e depois em **Executar assim mesmo**. Se preferir, rode pelo PowerShell: `.\cnp.exe version`.
- **Confira o arquivo antes de rodar.** Baixe também o `SHA256SUMS` e compare:
  - Windows (PowerShell): `(Get-FileHash .\cnp.exe -Algorithm SHA256).Hash` deve ser igual ao valor da linha `cnp.exe` do `SHA256SUMS` (maiúsculas e minúsculas não importam).
  - Linux e WSL2: `sha256sum -c --ignore-missing SHA256SUMS`, na pasta dos arquivos baixados.
- Baixe só da página de releases do repositório acima. O SHA-256 detecta download corrompido ou trocado no caminho; ele não prova quem publicou.
## Comandos

```text
cnp lab list                         lista os labs do catálogo
cnp lab info  <lab>                  mostra a descrição, a versão e a imagem
cnp lab start <lab> [opções]         baixa a imagem (se preciso) e sobe o lab
cnp lab stop  <lab>                  para e remove o container
cnp update [--check]                 atualiza o catálogo e a própria cnp
cnp version
```

Opções do `start`:

| Opção | O que faz |
|---|---|
| `--version <v>` | escolhe uma versão do catálogo (padrão: a mais recente) |
| `--port <n>` | porta no seu computador, de 1024 a 65535 (padrão 4580) |
| `--keep-code` | guarda o código que você edita num volume Docker (`cnp-<lab>-src`) |
| `--no-open` | não abre o navegador |
| `--dry-run` | só mostra o comando `docker run`, sem executar |

Exemplo:

```text
cnp lab start lab01-serverless-api
```

A CLI mostra um endereço como `http://127.0.0.1:4580/?token=...`. O token muda a cada vez que o lab sobe.

## Atualizar

`cnp update` faz duas coisas:

- busca o catálogo de novo e avisa quais labs que você já baixou têm versão nova. A imagem nova só é baixada no próximo `cnp lab start`, e nada é apagado;
- procura uma versão nova da `cnp` nas [releases](https://github.com/LuDevBr/cloud-na-pratica-labs/releases). Se houver, baixa, confere o SHA-256, testa se o binário roda e só então substitui o atual.

`cnp update --check` só avisa, sem instalar. A `cnp` nunca se atualiza sozinha. Se ela estiver numa pasta protegida (como `/usr/local/bin`), rode o `update` com permissão de escrita nessa pasta.

## O que a CLI faz por você

O `docker run` é montado pela própria CLI. Nada executável vem do catálogo.

- publica a porta só em `127.0.0.1`;
- `--cap-drop ALL` e `--security-opt no-new-privileges`;
- `--memory 2g`;
- versão fixa da imagem (nunca `latest`);
- `--rm`, nome `cnp-<lab>` e rótulo `cnp.lab`.

Para ver o comando exato: `cnp lab start <lab> --dry-run`.

## Segurança

- O catálogo é tratado como dado não confiável: nome, versão, imagem e caminho são validados e o que for estranho é recusado.
- Só imagens do namespace `ludsilva/` são aceitas. Para testes, `CNP_ALLOW_ANY_IMAGE=1` desliga essa regra. Não use com catálogo de terceiros.
- O `update` confere o SHA-256 do binário com o `SHA256SUMS` da mesma release. Isso detecta download corrompido ou trocado no caminho, mas não protege se a conta que publica as releases for invadida: os binários não são assinados.
- Sem internet, a CLI usa a última cópia guardada do catálogo e avisa a data.
- Não publique a porta 4566 (emulador) nem use `-p 4580:4580` sem `127.0.0.1`: o token só protege o guia (4580), e o emulador não tem autenticação.

## Variáveis de ambiente

| Variável | Uso |
|---|---|
| `CNP_CATALOG` | endereço do catálogo (`https://...` ou pasta local) |
| `CNP_ALLOW_ANY_IMAGE` | `1` aceita imagens fora de `ludsilva/` (só para testes) |

## Compilar

No Windows não precisa instalar Go. O script testa e compila dentro de um container com a imagem do Go fixada por digest:

```powershell
cd cli\cnp
powershell -NoProfile -ExecutionPolicy Bypass -File build.ps1
```

No Linux, com o Go instalado: `./build.sh`.

Saída em `dist/`: `cnp.exe` (Windows), `cnp-linux-amd64` e `SHA256SUMS`. A versão vem do arquivo `VERSION`.

Testes unitários: `go test ./...`. Testes com Docker: `test-windows.ps1` e `test-wsl.sh`.

## Publicar uma versão

1. Mude o arquivo `VERSION`, compile e rode os testes no Windows e no WSL2.
2. Crie no repositório público a tag `v<versão>` (exemplo: `v0.1.0`) e uma release com os três arquivos de `dist/`, sem mudar os nomes. O `cnp update` depende desses nomes e de a release da `cnp` ser a marcada como mais recente ("Latest").

## Problemas

Abra uma issue: https://github.com/LuDevBr/cloud-na-pratica-labs/issues

Projeto independente, sem afiliação com a Amazon Web Services.
