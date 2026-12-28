# Avisos de componentes de terceiros - LAB01 Serverless API

Imagem `ludsilva/dva-lab01:0.4.2`. Lista gerada em 28/12/2026 a partir da própria imagem: banco de
pacotes do Alpine (`/lib/apk/db/installed`) e metadados `*.dist-info` dos pacotes Python. Cada componente
mantém a sua licença; a licença do Cloud na Prática Labs (`LICENSE`) não a substitui. Refaça esta lista
a cada nova versão da imagem.

## Como obter o código-fonte

- **Pacotes do Alpine** (inclui os 21 com GPL ou LGPL, como `bash`, `nano`, `busybox` e `readline`):
  receitas de build em https://gitlab.alpinelinux.org/alpine/aports (ramo `3.24-stable`; os pacotes que o
  build atualiza do `edge` para corrigir vulnerabilidades estão no ramo `master`) e arquivos-fonte em
  https://distfiles.alpinelinux.org/distfiles/. A versão exata de cada pacote está na tabela abaixo.
- **Pacotes Python:** o código-fonte de cada pacote está no PyPI (https://pypi.org/project/NOME/VERSAO/).
- **Se não conseguir obter algum código-fonte**, abra uma issue em
  https://github.com/LuDevBr/cloud-na-pratica-labs/issues e ele será fornecido.
- A imagem não altera o código desses componentes.

## Componentes principais

| Componente | Versão | Licença | Observação |
|---|---|---|---|
| MiniStack | 1.5.39 | MIT | Copyright (c) 2026 MiniStack Contributors. Texto da licença abaixo. |
| xterm.js e addon-fit | 6.0.0 e 0.11.0 | MIT | Texto da licença na imagem em `/opt/xterm/LICENSE.xterm`. |
| AWS CLI v2 | 2.40.2 | Apache-2.0 | Pacote `aws-cli` do Alpine. A AWS CLI v1 da imagem base foi removida. |
| boto3 e botocore | 1.44.0 e 1.44.23 | Apache-2.0 | |
| Python | 3.13.18 e 3.15.3 | PSF-2.0 | 3.13 da imagem do MiniStack (emulador e ambiente do lab); 3.15 do Alpine (AWS CLI v2). |
| pytest | 9.0.3 | MIT | |
| websockets e Markdown | 17.4 e 3.11.4 | BSD-3-Clause | |
| GNU nano e GNU bash | 9.4 e 5.3.9 | GPL-3.0-or-later | Programas separados, executados pelo aluno no terminal. |

## Notas

- **asyncssh 2.24.1** (presente no ambiente do MiniStack): licença dupla EPL-2.0 ou GPL-2.0-or-later. Esta
  imagem o usa sem alterações, sob a EPL-2.0.
- **certifi e ca-certificates** (MPL-2.0): usados sem alterações.
- **docutils 0.23.1** (do PyPI, no lugar do 0.23 do pacote `py3-docutils` do Alpine, que ainda não tem a correção de segurança): partes em domínio público, BSD-2-Clause e GPL-3.0-or-later.
  Usado sem alterações, como dependência da AWS CLI v2.
- `.python-rundeps` (metapacote vazio do Alpine, sem licença informada) foi omitido da tabela.
- Os textos das licenças dos pacotes Python ficam no diretório `*.dist-info` de cada pacote, dentro da
  imagem. Os pacotes do Alpine não trazem os textos na imagem; eles estão no repositório do Alpine acima.

## Licença do MiniStack (MIT)

Copyright (c) 2026 MiniStack Contributors

Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated
documentation files (the "Software"), to deal in the Software without restriction, including without limitation
the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and
to permit persons to whom the Software is furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all copies or substantial portions of
the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO
THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF
CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS
IN THE SOFTWARE.

(Texto conferido em 27/12/2026 com o arquivo `LICENSE` do repositório https://github.com/ministackorg/ministack.)

## Pacotes do Alpine Linux (96)

| Pacote | Versão | Licença |
|---|---|---|
| alpine-baselayout | 3.7.2-r1 | GPL-2.0-only |
| alpine-baselayout-data | 3.7.2-r1 | GPL-2.0-only |
| alpine-keys | 2.6-r0 | MIT |
| alpine-release | 3.24.4-r0 | MIT |
| apk-tools | 3.0.15-r0 | GPL-2.0-only |
| aws-c-auth | 1.0.4-r0 | Apache-2.0 |
| aws-c-cal | 1.0.0-r0 | Apache-2.0 |
| aws-c-common | 1.0.3-r0 | Apache-2.0 |
| aws-c-compression | 1.0.0-r0 | Apache-2.0 |
| aws-c-event-stream | 1.0.0-r0 | Apache-2.0 |
| aws-checksums | 1.0.1-r0 | Apache-2.0 |
| aws-c-http | 1.2.0-r0 | Apache-2.0 |
| aws-c-io | 1.1.2-r0 | Apache-2.0 |
| aws-cli | 2.40.2-r1 | Apache-2.0 |
| aws-cli-pyc | 2.40.2-r1 | Apache-2.0 |
| aws-c-mqtt | 1.1.2-r1 | Apache-2.0 |
| aws-c-s3 | 1.5.2-r0 | Apache-2.0 |
| aws-c-sdkutils | 1.0.1-r0 | Apache-2.0 |
| bash | 5.3.9-r1 | GPL-3.0-or-later |
| brotli-libs | 1.2.1-r1 | MIT |
| busybox | 1.38.0-r13 | GPL-2.0-only |
| busybox-binsh | 1.38.0-r13 | GPL-2.0-only |
| ca-certificates | 20261020-r0 | MPL-2.0 AND MIT |
| ca-certificates-bundle | 20261020-r0 | MPL-2.0 AND MIT |
| c-ares | 1.34.9-r0 | MIT |
| curl | 8.24.0-r0 | curl |
| gdbm | 1.26-r0 | GPL-3.0-or-later |
| libapk | 3.0.15-r0 | GPL-2.0-only |
| libbz2 | 1.0.8-r6 | bzip2-1.0.6 |
| libcrypto3 | 3.5.10-r0 | Apache-2.0 |
| libcurl | 8.24.0-r0 | curl |
| libexpat | 2.11.0-r0 | MIT |
| libffi | 3.8.3-r0 | MIT |
| libgcc | 16.2.0-r2 | GPL-2.0-or-later AND LGPL-2.1-or-later |
| libidn2 | 2.3.8-r0 | GPL-2.0-or-later OR LGPL-3.0-or-later |
| libncursesw | 6.6_p20260516-r0 | X11 |
| libpanelw | 6.6_p20260516-r0 | X11 |
| libpsl | 0.21.5-r3 | MIT |
| libssl3 | 3.5.10-r0 | Apache-2.0 |
| libstdc++ | 16.2.0-r2 | GPL-2.0-or-later AND LGPL-2.1-or-later |
| libunistring | 1.4.2-r0 | GPL-2.0-or-later OR LGPL-3.0-or-later |
| libuuid | 2.42.3-r1 | BSD-3-Clause |
| mpdecimal | 4.0.1-r1 | BSD-2-Clause |
| musl | 1.2.6-r7 | MIT |
| musl-utils | 1.2.6-r7 | MIT AND BSD-2-Clause AND GPL-2.0-or-later |
| nano | 9.4-r0 | GPL-3.0-or-later |
| ncurses-terminfo-base | 6.6_p20260516-r0 | X11 |
| nghttp2-libs | 1.71.0-r0 | MIT |
| openssl | 3.5.10-r0 | Apache-2.0 |
| py3-awscrt | 0.38.3-r0 | Apache-2.0 |
| py3-awscrt-pyc | 0.38.3-r0 | Apache-2.0 |
| py3-certifi | 2026.11.20-r1 | MPL-2.0 |
| py3-certifi-pyc | 2026.11.20-r1 | MPL-2.0 |
| py3-cffi | 2.1.1-r1 | MIT |
| py3-cffi-pyc | 2.1.1-r1 | MIT |
| py3-colorama | 0.4.6-r8 | BSD-3-Clause |
| py3-colorama-pyc | 0.4.6-r8 | BSD-3-Clause |
| py3-cparser | 3.12-r0 | BSD-3-Clause |
| py3-cparser-pyc | 3.12-r0 | BSD-3-Clause |
| py3-cryptography | 51.0.1-r0 | Apache-2.0 OR BSD-3-Clause |
| py3-cryptography-pyc | 51.0.1-r0 | Apache-2.0 OR BSD-3-Clause |
| py3-dateutil | 4.0.0-r1 | Apache-2.0 AND BSD-3-Clause |
| py3-dateutil-pyc | 4.0.0-r1 | Apache-2.0 AND BSD-3-Clause |
| py3-distro | 1.9.0-r5 | Apache-2.0 |
| py3-distro-pyc | 1.9.0-r5 | Apache-2.0 |
| py3-docutils | 0.23-r1 | BSD-2-Clause AND GPL-3.0-or-later AND Python-2.0 |
| py3-docutils-pyc | 0.23-r1 | BSD-2-Clause AND GPL-3.0-or-later AND Python-2.0 |
| py3-jmespath | 1.1.0-r1 | MIT |
| py3-jmespath-pyc | 1.1.0-r1 | MIT |
| py3-prompt_toolkit | 3.0.52-r2 | BSD-3-Clause |
| py3-prompt_toolkit-pyc | 3.0.52-r2 | BSD-3-Clause |
| py3-ruamel.yaml | 0.19.1-r1 | MIT |
| py3-ruamel.yaml.clib | 0.2.15-r4 | MIT |
| py3-ruamel.yaml-pyc | 0.19.1-r1 | MIT |
| py3-tzdata | 2026.6-r2 | Apache-2.0 |
| py3-tzdata-pyc | 2026.6-r2 | Apache-2.0 |
| py3-urllib3 | 2.8.1-r1 | MIT |
| py3-urllib3-pyc | 2.8.1-r1 | MIT |
| py3-wcwidth | 0.6.0-r2 | MIT |
| py3-wcwidth-pyc | 0.6.0-r2 | MIT |
| py3-zipp | 4.1.2-r1 | MIT |
| py3-zipp-pyc | 4.1.2-r1 | MIT |
| pyc | 3.15.3-r0 | PSF-2.0 |
| python3 | 3.15.3-r0 | PSF-2.0 |
| python3-pyc | 3.15.3-r0 | PSF-2.0 |
| python3-pycache-pyc0 | 3.15.3-r0 | PSF-2.0 |
| readline | 8.3.3-r1 | GPL-3.0-or-later |
| s2n-tls | 1.7.3-r0 | Apache-2.0 |
| scanelf | 1.3.11-r0 | GPL-2.0-only |
| sqlite-libs | 3.55.0-r0 | blessing |
| ssl_client | 1.38.0-r13 | GPL-2.0-only |
| tini | 0.19.0-r3 | MIT |
| tzdata | 2026f-r0 | Public-Domain |
| xz-libs | 5.8.5-r0 | GPL-2.0-or-later AND 0BSD AND Public-Domain AND LGPL-2.1-or-later |
| zlib | 1.4-r0 | Zlib |
| zstd-libs | 1.6.0-r1 | BSD-3-Clause OR GPL-2.0-or-later |

## Pacotes Python (56, por nome e versão)

Algumas bibliotecas aparecem em duas versões porque o MiniStack, a AWS CLI v2 e o ambiente do lab têm
ambientes Python separados.

| Pacote | Versão | Licença |
|---|---|---|
| asyncssh | 2.24.1 | EPL-2.0 OR GPL-2.0-or-later |
| awscli | 2.40.2 | Apache-2.0 |
| awscrt | 0.38.3 | Apache-2.0 |
| boto3 | 1.43.124 | Apache-2.0 |
| boto3 | 1.44.0 | Apache-2.0 |
| botocore | 1.43.124 | Apache-2.0 |
| botocore | 1.44.23 | Apache-2.0 |
| cbor2 | 6.2.1 | MIT |
| certifi | 2026.10.23 | MPL-2.0 |
| certifi | 2026.11.20 | MPL-2.0 |
| cffi | 2.1.1 | MIT-0 |
| charset-normalizer | 3.5.2 | MIT |
| colorama | 0.4.6 | BSD-3-Clause |
| cryptography | 50.0.2 | Apache-2.0 OR BSD-3-Clause |
| cryptography | 51.0.1 | Apache-2.0 OR BSD-3-Clause |
| defusedxml | 0.7.1 | PSF-2.0 |
| distro | 1.9.0 | Apache-2.0 |
| docker | 7.2.0 | Apache-2.0 |
| docutils | 0.23.1 | Public-Domain, BSD-2-Clause, GPL-3.0-or-later (parte; ver nota) |
| graphql-core | 3.2.12 | MIT |
| h11 | 0.16.0 | MIT |
| h2 | 4.4.1 | MIT |
| hpack | 4.2.0 | MIT |
| Hypercorn | 0.18.0 | MIT |
| hyperframe | 6.1.0 | MIT |
| idna | 3.20 | BSD-3-Clause |
| iniconfig | 2.3.1 | MIT |
| jmespath | 1.1.0 | MIT |
| jsonata-python | 0.7.1 | Apache-2.0 |
| Markdown | 3.11.4 | BSD-3-Clause |
| packaging | 26.4 | Apache-2.0 OR BSD-2-Clause |
| pluggy | 1.7.0 | MIT |
| priority | 2.0.0 | MIT |
| prompt_toolkit | 3.0.52 | BSD-3-Clause |
| pyasn1 | 0.6.5 | BSD-2-Clause |
| pycparser | 3.12 | BSD-3-Clause |
| Pygments | 2.21.0 | BSD-2-Clause |
| PyMySQL | 1.2.3 | MIT |
| pytest | 9.0.3 | MIT |
| python-dateutil | 2.9.0.post0 | Apache-2.0 AND BSD-3-Clause |
| python-dateutil | 4.0.0 | BSD-3-Clause |
| PyYAML | 6.0.3 | MIT |
| requests | 2.34.2 | Apache-2.0 |
| rsa | 4.7.2 | Apache-2.0 |
| ruamel.yaml | 0.19.1 | MIT |
| s3transfer | 0.19.3 | Apache-2.0 |
| s3transfer | 0.19.4 | Apache-2.0 |
| six | 1.17.0 | MIT |
| typing_extensions | 4.16.0 | PSF-2.0 |
| tzdata | 2026.6 | Apache-2.0 |
| urllib3 | 2.8.0 | MIT |
| urllib3 | 2.8.1 | MIT |
| wcwidth | 0.6.0 | MIT |
| websockets | 17.4 | BSD-3-Clause |
| wsproto | 1.3.2 | MIT |
| zipp | 4.1.2 | MIT |
