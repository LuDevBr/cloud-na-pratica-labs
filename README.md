# Cloud na Prática Labs

**Português** | [English](README.en.md)

Laboratórios práticos de AWS que rodam no seu computador, sem conta AWS e sem custo. Cada lab é uma
imagem Docker com um emulador da AWS, um guia no navegador e um terminal pronto para usar.

## Índice

- [Labs disponíveis](#labs-disponíveis)
- [Requisitos](#requisitos)
- [Termos usados neste guia](#termos-usados-neste-guia)
- [Como rodar o LAB01](#como-rodar-o-lab01)
  - [Escolha o seu caminho](#escolha-o-seu-caminho)
  - [Pela CLI cnp (recomendado)](#pela-cli-cnp-recomendado)
    - [Windows](#windows)
    - [WSL2 e Linux (recomendado)](#wsl2-e-linux-recomendado)
  - [Outros comandos](#outros-comandos)
  - [Pelo terminal (sem a CLI)](#pelo-terminal-sem-a-cli)
  - [Pelo Docker Desktop](#pelo-docker-desktop)
  - [Depois que o lab abrir](#depois-que-o-lab-abrir)
- [Problemas comuns e soluções](#problemas-comuns-e-soluções)
- [Próximos passos](#próximos-passos)
- [Problemas e sugestões](#problemas-e-sugestões)
- [Licença](#licença)

## Labs disponíveis

| Lab | Tema | Certificação | Nível | Duração | Imagem |
|---|---|---|---|---|---|
| [LAB01 - Serverless API](labs/lab01-serverless-api/lab.yaml) | API Gateway, Lambda e DynamoDB | AWS Certified Developer - Associate | Intermediário | 60 min | `ludsilva/dva-lab01:0.4.2` |

**O que você faz no LAB01.** Uma API REST de tarefas, montada com API Gateway, Lambda e DynamoDB, tem defeitos que
acontecem de verdade na AWS. Em cada desafio você vê o defeito acontecer no emulador, entende a causa e corrige com
uma ou duas linhas que o guia mostra. O lab tem uma etapa de apresentação e três desafios:

1. **Conheça o ambiente:** integração proxy do API Gateway, pacote `.zip` da Lambda, role de execução e CloudWatch Logs.

2. **Gravar sem perder dados:** `PutItem` substitui o item; `ConditionExpression` com `attribute_not_exists`.

3. **Atualizar sem criar lixo:** `UpdateItem` cria o item se ele não existir (upsert); `attribute_exists`; palavras
   reservadas e `ExpressionAttributeNames`; `DeleteItem` idempotente.

4. **Ler sem varrer a tabela:** `Scan` x `Query`; Global Secondary Index; paginação com `LastEvaluatedKey`.

## Requisitos

- Windows 10/11 ou Linux (baseado em Debian), em computador x86-64.
- **Ambiente gráfico e navegador.** O guia do lab abre no navegador. Não use em Linux sem ambiente gráfico (como um
  servidor acessado só por SSH).
- Docker Desktop no Windows (com WSL2) ou Docker Engine no Linux.
- Cerca de 1 GB livre em disco e 2 GB de memória.
- Internet só para baixar a imagem na primeira vez.

## Termos usados neste guia

| Termo | O que significa |
|---|---|
| **Docker** | Programa que roda aplicações em ambientes isolados, chamados *containers*. |
| **Imagem** | O "pacote" do lab, já pronto. O Docker baixa a imagem e cria um container a partir dela. |
| **Emulador** | Programa que imita serviços da AWS no seu computador. É por isso que o lab não precisa de conta AWS nem gera custo. |
| **Terminal** | Janela onde você digita comandos (PowerShell no Windows; o terminal do Linux). |
| **CLI** | Programa de linha de comando, usado pelo terminal. A `cnp` é a CLI deste projeto: ela sobe o lab para você. |
| **WSL2** | Recurso do Windows que roda Linux dentro do Windows. |
| **Token** | Código no fim do endereço do guia (`?token=...`). Ele impede que outra pessoa abra o seu lab. Muda a cada execução. |
| **SHA-256** | Uma "impressão digital" do arquivo. Se a que você calcular for igual à publicada, o arquivo não foi corrompido nem trocado no caminho. |

## Como rodar o LAB01

### Escolha o seu caminho

| Se você... | Use |
|---|---|
| tem Linux (Debian ou derivado) com ambiente gráfico | [CLI no Linux](#wsl2-e-linux-recomendado) (o mais recomendado) |
| usa WSL2 no Windows | [CLI no WSL2](#wsl2-e-linux-recomendado) |
| só tem Windows e quer o caminho mais simples | [CLI no Windows](#windows) |
| não quer baixar a `cnp` | [`docker run` pelo terminal](#pelo-terminal-sem-a-cli) |
| prefere clicar em vez de digitar comandos | [Docker Desktop](#pelo-docker-desktop) |

### Pela CLI `cnp` (recomendado)

A `cnp` é um programa de linha de comando: ele **não abre janela**. Se você der dois cliques no `cnp.exe`, uma
janela preta pisca e fecha, e nada acontece. Use sempre por um terminal, como abaixo.

**Linux é o ambiente mais recomendado.** O Docker Engine roda nativamente, sem a camada extra do Docker Desktop, e o
lab fica mais leve e estável. No WSL2 você ainda depende do Docker Desktop no Windows, então a vantagem é menor, mas
o passo a passo é o mesmo do Linux. O Windows também funciona, mas use-o se não tiver acesso a Linux.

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

   Se o Windows mostrar **"O Windows protegeu o computador"**, veja [Problemas comuns e soluções](#problemas-comuns-e-soluções).

6. Para terminar: o botão **Encerrar o laboratório**, no fim do guia, ou:
   ```powershell
   .\cnp.exe lab stop lab01-serverless-api
   ```

> **Atenção:** o código que você edita no lab **não é guardado** ao encerrar. Para guardá-lo entre uma execução e
> outra, inicie com `.\cnp.exe lab start lab01-serverless-api --keep-code`.

#### WSL2 e Linux (recomendado)

Pré-requisito: Linux com ambiente gráfico e navegador (veja [Requisitos](#requisitos)).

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
   ele mostra o endereço do guia, com um token. Se o navegador não abrir sozinho, copie esse endereço e abra-o.

7. Para terminar, use o botão **Encerrar o laboratório**, no fim do guia, ou:
   ```bash
   ./cnp lab stop lab01-serverless-api
   ```

> **Atenção:** o código que você edita no lab **não é guardado** ao encerrar. Para guardá-lo entre uma execução e
> outra, inicie com `./cnp lab start lab01-serverless-api --keep-code`.

### Outros comandos

No Windows, use `.\cnp.exe` no lugar de `cnp`; no Linux, `./cnp`.

| Comando | O que faz |
|---|---|
| `cnp version` | mostra a versão da `cnp` |
| `cnp lab list` | lista os labs, a versão e se estão rodando |
| `cnp lab info lab01-serverless-api` | mostra a descrição e a imagem do lab |
| `cnp lab start lab01-serverless-api` | baixa a imagem (se preciso) e sobe o lab |
| `cnp lab stop lab01-serverless-api` | para o lab e remove o container |
| `cnp lab start lab01-serverless-api --keep-code` | guarda o seu código entre uma execução e outra |
| `cnp lab start lab01-serverless-api --port 4590` | usa outra porta, se a 4580 estiver ocupada |
| `cnp lab start lab01-serverless-api --no-open` | não abre o navegador; você abre o endereço à mão |
| `cnp lab start lab01-serverless-api --dry-run` | só mostra o comando `docker run` que a CLI usaria, sem executar |
| `cnp update` | atualiza o catálogo de labs e a própria `cnp`; avisa se algum lab que você já baixou tem versão nova |
| `cnp update --check` | só avisa se há novidade, sem instalar nada |

O `--dry-run` é uma boa forma de ver o que a CLI faz por você: o comando que ele mostra é o mesmo da seção
[Pelo terminal](#pelo-terminal-sem-a-cli).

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
nome da imagem. Sem isso, o código é perdido ao encerrar. Para parar: o botão **Encerrar o laboratório**, no fim
do lab, ou `Ctrl+C` no terminal.

### Pelo Docker Desktop

1. Em **Images**, procure `ludsilva/dva-lab01`, escolha a tag `0.4.2` e clique em **Run**.

2. Abra **Optional settings** e, em **Ports**, digite `4580` no campo **Host port**. Sem isso, o guia
   não fica acessível pelo navegador.

3. Clique em **Run** e abra a aba **Logs** do container. Copie o endereço que termina com `?token=...`
   e abra no navegador.

O Docker Desktop publica a porta em todas as interfaces de rede do computador, não só no `127.0.0.1`. O
token impede que outra pessoa na mesma rede abra o seu terminal; não compartilhe o endereço. Pelo
terminal, com `-p 127.0.0.1:4580:4580`, a porta fica só no seu computador.

### Depois que o lab abrir

Você deve ver o guia do LAB01 no navegador, com as etapas do lab e um terminal pronto para usar. Comece pela etapa
**Conheça o ambiente** e siga na ordem. Cada etapa tem um botão **Validar**, que roda testes automatizados dentro da
imagem para confirmar se você acertou. Ao terminar, use o botão **Encerrar o laboratório**, no fim do guia.

## Problemas comuns e soluções

**O Docker não está rodando**

- Sintoma: o `docker version` mostra erro ou só a seção **Client**, e o `start` falha. No Windows e no WSL2, abra o
  Docker Desktop e espere o "Engine running". No Linux, inicie o serviço do Docker Engine e rode `docker version`
  de novo.

**A porta 4580 está ocupada**

- Outro programa (ou um lab anterior) usa a porta. Use outra: `cnp lab start lab01-serverless-api --port 4590`.
  Se for um lab anterior, `cnp lab stop lab01-serverless-api`.

**O navegador não abriu**

- Copie o endereço com `?token=...` que a CLI mostrou no terminal e cole no navegador.

**O SHA-256 não bate**

- O arquivo veio corrompido ou foi trocado. Apague-o, baixe de novo da
  [página de releases](https://github.com/LuDevBr/cloud-na-pratica-labs/releases) do repositório e confira outra vez.
  Não rode um arquivo que não passou na conferência.

**O Windows mostrou "O Windows protegeu o computador" (SmartScreen)**

- Os binários não são assinados, e o Windows marca todo arquivo baixado da internet. Confira o SHA-256 (passo 4 do
  Windows) e, se bater, escolha uma das opções:
  - clique em **Mais informações** e depois em **Executar assim mesmo**; ou
  - no PowerShell, na pasta do arquivo, tire a marca de "baixado da internet" e rode de novo:
    ```powershell
    Unblock-File .\cnp.exe
    .\cnp.exe version
    ```
- Se não aparecer o botão **Executar assim mesmo**, o computador tem uma política que bloqueia programas não
  assinados (comum em máquinas de empresa). Não tente contornar a política: fale com o suporte de TI ou use o
  [`docker run`](#pelo-terminal-sem-a-cli), que não precisa da `cnp`.

## Próximos passos

Quando terminar o LAB01, rode `cnp update` e depois `cnp lab list` para ver se o catálogo ganhou labs novos ou uma
versão nova do que você já baixou.

## Problemas e sugestões

Não encontrou a solução acima? Abra uma [issue](../../issues): conte o lab, o sistema operacional, a versão do
Docker e o que aconteceu.

## Licença

Este repositório (catálogo e documentação) está sob a licença Apache-2.0. As imagens dos labs usam a
PolyForm Noncommercial 1.0.0 (uso gratuito e não comercial): resumo em [`LICENSE-IMAGE.md`](LICENSE-IMAGE.md) e
texto em `/lab/LICENSE` dentro da imagem. Licenças de terceiros: [`THIRD-PARTY-NOTICES.md`](THIRD-PARTY-NOTICES.md).

"AWS" e os nomes dos serviços são marcas da Amazon.com, Inc. Este projeto não é afiliado à AWS.
