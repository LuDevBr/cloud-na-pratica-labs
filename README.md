# Cloud na Prática Labs

Laboratórios práticos de AWS que rodam no seu computador, sem conta AWS e sem custo. Cada lab é uma
imagem Docker com um emulador da AWS, um guia no navegador e um terminal pronto para usar.

## Labs disponíveis

| Lab | Tema | Certificação | Imagem |
|---|---|---|---|
| [LAB01 - Serverless API](labs/lab01-serverless-api/lab.yaml) | API Gateway, Lambda e DynamoDB | AWS Certified Developer - Associate | `ludsilva/dva-lab01:0.4.1` |

## Requisitos

- Docker Desktop (Windows 11, com WSL2) ou Docker Engine no Linux, em computador x86-64.
- Cerca de 1 GB livre em disco e 2 GB de memória.
- Internet só para baixar a imagem na primeira vez.

## Como rodar o LAB01

### Pela CLI `cnp`

A `cnp` sobe o lab com as opções de segurança já definidas (porta só em `127.0.0.1`, sem privilégios extras,
versão fixa da imagem) e mostra o endereço com o token. Baixe `cnp.exe` (Windows 11) ou `cnp-linux-amd64`
(WSL2 e Linux) na [página de releases](../../releases), junto com o `SHA256SUMS`, e confira o SHA-256. Os binários
não são assinados, e o Windows pode mostrar um aviso na primeira execução: veja [`cli/cnp/README.md`](cli/cnp/README.md#instalar).

```bash
cnp lab list
cnp lab start lab01-serverless-api
cnp lab stop lab01-serverless-api
```

Validada no Windows 11 e no WSL2 (x86-64). macOS e Linux nativo ainda não foram testados.
### Pelo terminal (sem a CLI)

```bash
docker run --rm -it --name cnp-lab01 -p 127.0.0.1:4580:4580 --cap-drop ALL --security-opt no-new-privileges ludsilva/dva-lab01:0.4.1
```

Em alguns segundos aparece uma linha como esta:

```text
[lab01]     http://127.0.0.1:4580/?token=Xy7...
```

Abra esse endereço no navegador. O token muda a cada vez que o lab sobe.

Para guardar o seu código entre uma execução e outra, acrescente `-v cnp-lab01-src:/lab/src` antes do
nome da imagem. Para parar: o botão **Encerrar o laboratório**, no fim do lab, ou `Ctrl+C` no terminal.

### Pelo Docker Desktop

1. Em **Images**, procure `ludsilva/dva-lab01`, escolha a tag `0.4.1` e clique em **Run**.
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
