# Cloud na Prática Labs

**Português** | [English](README.en.md)

Laboratórios práticos de AWS que rodam no seu computador, sem conta AWS e sem custo. Cada lab é uma
imagem Docker com um emulador da AWS, um guia no navegador e um terminal pronto para usar.

## Índice

- [Labs disponíveis](#labs-disponíveis)
- [Requisitos](#requisitos)
- [Como rodar o LAB01](#como-rodar-o-lab01)
  - [Pela CLI cnp (recomendado)](#pela-cli-cnp-recomendado)
    - [Windows](#windows)
    - [WSL2 e Linux (recomendado)](#wsl2-e-linux-recomendado)
  - [Outros comandos](#outros-comandos)
  - [Pelo terminal (sem a CLI)](#pelo-terminal-sem-a-cli)
  - [Pelo Docker Desktop](#pelo-docker-desktop)
- [Problemas e sugestões](#problemas-e-sugestões)
- [Licença](#licença)

## Labs disponíveis

| Lab | Tema | Certificação | Imagem |
|---|---|---|---|
| [LAB01 - Serverless API](labs/lab01-serverless-api/lab.yaml) | API Gateway, Lambda e DynamoDB | AWS Certified Developer - Associate | `ludsilva/dva-lab01:0.4.2` |

## Requisitos

- Windows 10/11 ou Linux (baseado em Debian), em computador x86-64.
- Docker Desktop no Windows (com WSL2) ou Docker Engine no Linux.
- Cerca de 1 GB livre em disco e 2 GB de memória.
- Internet só para baixar a imagem na primeira vez.

## Como rodar o LAB01

### Pela CLI `cnp` (recomendado)

A `cnp` é um programa de linha de comando: ele **não abre janela**. Se você der dois cliques no `cnp.exe`, uma
janela preta pisca e fecha, e nada acontece. Use sempre por um terminal, como abaixo.

**Linux (ou WSL2) é o ambiente mais recomendado.** O Docker roda nativamente, sem a camada extra do Docker Desktop, e o lab fica mais leve e estável. O Windows também funciona, mas use-o se não tiver acesso a Linux.

#### Windows

1. Instale o [Docker Desktop](https://www.docker.com/products/docker-desktop/) e abra-o. Espere aparecer
   "Engine running" no canto inferior.
2. Na [última release](../../releases/latest), baixe `cnp.exe` e `SHA256SUMS`. Guarde os dois numa pasta só,
   por exemplo `C:\cnp`.
3. Abra o **PowerShell** (menu Iniciar, digite "PowerShell") e entre na pasta:
   ```powershell
   cd C:\cnp
   ```
4. Confira o arquivo. Os dois valores precisam ser iguais (maiúsculas e minúsculas não importam):
   ```powershell
   (Get-FileHash .\cnp.exe -Algorithm SHA256).Hash
   Get-Content .\SHA256SUMS
   ```
5. Rode a CLI. No PowerShell, o nome vai com `.\` na frente:
   ```powershell
   .\cnp.exe version
   .\cnp.exe lab list
   .\cnp.exe lab start lab01-serverless-api
   ```
   Na primeira vez, o `start` baixa a imagem do lab (cerca de 350 MB) e pode levar alguns minutos. No fim, ele
   abre o navegador no endereço do guia, com um token. Se o navegador não abrir, copie o endereço que aparece no
   terminal.
6. Para terminar: o botão **Encerrar o laboratório**, no fim do guia, ou:
   ```powershell
   .\cnp.exe lab stop lab01-serverless-api
   ```

Se aparecer **"O Windows protegeu o computador"** (SmartScreen): os binários não são assinados, e o Windows
marca todo arquivo baixado da internet. Confira o SHA-256 do passo 4 e, se bater, escolha uma das opções:

- clique em **Mais informações** e depois em **Executar assim mesmo**; ou
- no PowerShell, na pasta do arquivo, tire a marca de "baixado da internet" e rode de novo:
  ```powershell
  Unblock-File .\cnp.exe
  .\cnp.exe version
  ```

Se não aparecer o botão **Executar assim mesmo**, o computador tem uma política que bloqueia programas não
assinados (comum em máquinas de empresa). Não tente contornar a política: fale com o suporte de TI ou use o
`docker run` mais abaixo, que não precisa da `cnp`.

#### WSL2 e Linux (recomendado)

1. Confirme que o Docker está funcionando. No WSL2, abra o Docker Desktop no Windows (com a integração
   com a sua distribuição ativada). No Linux, o serviço do Docker Engine precisa estar rodando. Para testar:
   ```bash
   docker version
   ```
   Se aparecerem as seções **Client** e **Server**, está tudo certo.
2. Crie uma pasta para a CLI e entre nela:
   ```bash
   mkdir -p ~/cnp && cd ~/cnp
   ```
3. Baixe o binário e o arquivo de checksums da última release:
   ```bash
   curl -fLO https://github.com/LuDevBr/cloud-na-pratica-labs/releases/latest/download/cnp-linux-amd64
   curl -fLO https://github.com/LuDevBr/cloud-na-pratica-labs/releases/latest/download/SHA256SUMS
   ```
4. Confira se o download não foi alterado. A saída precisa ser `cnp-linux-amd64: OK`:
   ```bash
   sha256sum -c --ignore-missing SHA256SUMS
   ```
5. Dê permissão de execução e renomeie o arquivo para `cnp`:
   ```bash
   chmod +x cnp-linux-amd64
   mv cnp-linux-amd64 cnp
   ```
6. Inicie o lab:
   ```bash
   ./cnp lab start lab01-serverless-api
   ```
   Na primeira vez, o `start` baixa a imagem do lab (cerca de 350 MB) e pode levar alguns minutos. No fim,
   ele mostra o endereço do guia, com um token. Abra esse endereço no navegador.
7. Para terminar, use o botão **Encerrar o laboratório**, no fim do guia, ou:
   ```bash
   ./cnp lab stop lab01-serverless-api
   ```

### Outros comandos

No Windows, use `.\cnp.exe` no lugar de `cnp`; no Linux, `./cnp`.

| Comando | O que faz |
|---|---|
| `cnp lab list` | lista os labs, a versão e se estão rodando |
| `cnp lab info lab01-serverless-api` | mostra a descrição e a imagem do lab |
| `cnp lab start lab01-serverless-api --keep-code` | guarda o seu código entre uma execução e outra |
| `cnp lab start lab01-serverless-api --port 4590` | usa outra porta, se a 4580 estiver ocupada |
| `cnp update` | atualiza a própria `cnp` para a versão mais recente |

Mais detalhes em [cli/cnp/README.md](https://github.com/LuDevBr/cloud-na-pratica-labs/blob/main/cli/cnp/README.md).
Validada no Windows 10/11, no WSL2 (x86-64) e no Linux (Debian based).

### Pelo terminal (sem a CLI)

```bash
docker run --rm -it --name cnp-lab01 -p 127.0.0.1:4580:4580 --cap-drop ALL --security-opt no-new-privileges ludsilva/dva-lab01:0.4.2
```

Em alguns segundos aparece uma linha como esta:

```text
[lab01]     http://127.0.0.1:4580/?token=Xy7...
```

Abra esse endereço no navegador. O token muda a cada vez que o lab sobe.

Para guardar o seu código entre uma execução e outra, acrescente `-v cnp-lab01-src:/lab/src` antes do
nome da imagem. Para parar: o botão **Encerrar o laboratório**, no fim do lab, ou `Ctrl+C` no terminal.

### Pelo Docker Desktop

1. Em **Images**, procure `ludsilva/dva-lab01`, escolha a tag `0.4.2` e clique em **Run**.
2. Abra **Optional settings** e, em **Ports**, digite `4580` no campo **Host port**. Sem isso, o guia
   não fica acessível pelo navegador.
3. Clique em **Run** e abra a aba **Logs** do container. Copie o endereço que termina com `?token=...`
   e abra no navegador.

O Docker Desktop publica a porta em todas as interfaces de rede do computador, não só no `127.0.0.1`. O
token impede que outra pessoa na mesma rede abra o seu terminal; não compartilhe o endereço. Pelo
terminal, com `-p 127.0.0.1:4580:4580`, a porta fica só no seu computador.

## Problemas e sugestões

Abra uma [issue](../../issues): conte o lab, o sistema operacional, a versão do Docker e o que
aconteceu.

## Licença

Este repositório (catálogo e documentação) está sob a licença Apache-2.0. As imagens dos labs usam a
PolyForm Noncommercial 1.0.0 (uso gratuito e não comercial): resumo em [`LICENSE-IMAGE.md`](LICENSE-IMAGE.md) e
texto em `/lab/LICENSE` dentro da imagem. Licenças de terceiros: [`THIRD-PARTY-NOTICES.md`](THIRD-PARTY-NOTICES.md).

"AWS" e os nomes dos serviços são marcas da Amazon.com, Inc. Este projeto não é afiliado à AWS.
