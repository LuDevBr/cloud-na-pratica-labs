# Cloud na Prática Labs

[Português](README.md) | **English**

> The Portuguese [README](README.md) is the main version. This translation may lag behind it.

Hands-on AWS labs that run on your computer, with no AWS account and no cost. Each lab is a Docker image with
an AWS emulator, a guide in the browser and a ready-to-use terminal.

## Table of contents

- [Available labs](#available-labs)
- [Requirements](#requirements)
- [How to run LAB01](#how-to-run-lab01)
  - [With the `cnp` CLI (recommended)](#with-the-cnp-cli-recommended)
    - [Windows](#windows)
    - [WSL2 and Linux (recommended)](#wsl2-and-linux-recommended)
  - [Other commands](#other-commands)
  - [From the terminal (without the CLI)](#from-the-terminal-without-the-cli)
  - [From Docker Desktop](#from-docker-desktop)
- [Issues and suggestions](#issues-and-suggestions)
- [License](#license)

## Available labs

| Lab | Topic | Certification | Image |
|---|---|---|---|
| [LAB01 - Serverless API](labs/lab01-serverless-api/lab.yaml) | API Gateway, Lambda and DynamoDB | AWS Certified Developer - Associate | `ludsilva/dva-lab01:0.4.2` |

## Requirements

- Windows 10/11 or Linux (Debian-based), on an x86-64 computer.
- Docker Desktop on Windows (with WSL2) or Docker Engine on Linux.
- About 1 GB of free disk space and 2 GB of memory.
- Internet access only to download the image the first time.

## How to run LAB01

### With the `cnp` CLI (recommended)

`cnp` is a command-line program: it **does not open a window**. If you double-click `cnp.exe`, a black window
flashes and closes, and nothing happens. Always use it from a terminal, as shown below.

**Linux (or WSL2) is the recommended environment.** Docker runs natively, without the extra layer of Docker
Desktop, and the lab is lighter and more stable. Windows also works, but use it only if you don't have access to
Linux.

#### Windows

1. Install [Docker Desktop](https://www.docker.com/products/docker-desktop/) and open it. Wait until
   "Engine running" appears in the bottom corner.
2. From the [latest release](../../releases/latest), download `cnp.exe` and `SHA256SUMS`. Keep both in the same
   folder, for example `C:\cnp`.
3. Open **PowerShell** (Start menu, type "PowerShell") and go to the folder:
   ```powershell
   cd C:\cnp
   ```
4. Check the file. Both values must match (upper and lower case don't matter):
   ```powershell
   (Get-FileHash .\cnp.exe -Algorithm SHA256).Hash
   Get-Content .\SHA256SUMS
   ```
5. Run the CLI. In PowerShell, the name goes with `.\` in front:
   ```powershell
   .\cnp.exe version
   .\cnp.exe lab list
   .\cnp.exe lab start lab01-serverless-api
   ```
   The first time, `start` downloads the lab image (about 350 MB) and may take a few minutes. When it finishes,
   it opens the browser at the guide address, with a token. If the browser doesn't open, copy the address shown
   in the terminal.
6. To finish, use the **Encerrar o laboratório** (end the lab) button at the end of the guide, or:
   ```powershell
   .\cnp.exe lab stop lab01-serverless-api
   ```

If **"Windows protected your PC"** (SmartScreen) appears: the binaries are not signed, and Windows flags every
file downloaded from the internet. Check the SHA-256 from step 4 and, if it matches, choose one of these options:

- click **More info** and then **Run anyway**; or
- in PowerShell, in the file's folder, remove the "downloaded from the internet" mark and run again:
  ```powershell
  Unblock-File .\cnp.exe
  .\cnp.exe version
  ```

If the **Run anyway** button doesn't appear, the computer has a policy that blocks unsigned programs (common on
company machines). Don't try to bypass the policy: contact IT support or use the `docker run` command below,
which doesn't need `cnp`.

#### WSL2 and Linux (recommended)

1. Confirm that Docker is working. On WSL2, open Docker Desktop on Windows (with the integration enabled for your
   distribution). On Linux, the Docker Engine service must be running. To test:
   ```bash
   docker version
   ```
   If the **Client** and **Server** sections appear, everything is fine.
2. Create a folder for the CLI and enter it:
   ```bash
   mkdir -p ~/cnp && cd ~/cnp
   ```
3. Download the binary and the checksum file from the latest release:
   ```bash
   curl -fLO https://github.com/LuDevBr/cloud-na-pratica-labs/releases/latest/download/cnp-linux-amd64
   curl -fLO https://github.com/LuDevBr/cloud-na-pratica-labs/releases/latest/download/SHA256SUMS
   ```
4. Check that the download was not altered. The output must be `cnp-linux-amd64: OK`:
   ```bash
   sha256sum -c --ignore-missing SHA256SUMS
   ```
5. Make it executable and rename the file to `cnp`:
   ```bash
   chmod +x cnp-linux-amd64
   mv cnp-linux-amd64 cnp
   ```
6. Start the lab:
   ```bash
   ./cnp lab start lab01-serverless-api
   ```
   The first time, `start` downloads the lab image (about 350 MB) and may take a few minutes. When it finishes,
   it shows the guide address, with a token. Open that address in the browser.
7. To finish, use the **Encerrar o laboratório** (end the lab) button at the end of the guide, or:
   ```bash
   ./cnp lab stop lab01-serverless-api
   ```

### Other commands

On Windows, use `.\cnp.exe` instead of `cnp`; on Linux, `./cnp`.

| Command | What it does |
|---|---|
| `cnp lab list` | lists the labs, their version and whether they are running |
| `cnp lab info lab01-serverless-api` | shows the lab description and image |
| `cnp lab start lab01-serverless-api --keep-code` | keeps your code between runs |
| `cnp lab start lab01-serverless-api --port 4590` | uses another port, if 4580 is taken |
| `cnp update` | updates `cnp` itself to the latest version |

More details in [cli/cnp/README.md](https://github.com/LuDevBr/cloud-na-pratica-labs/blob/main/cli/cnp/README.md).
Tested on Windows 10/11, WSL2 (x86-64) and Linux (Debian-based).

### From the terminal (without the CLI)

```bash
docker run --rm -it --name cnp-lab01 -p 127.0.0.1:4580:4580 --cap-drop ALL --security-opt no-new-privileges ludsilva/dva-lab01:0.4.2
```

After a few seconds, a line like this appears:

```text
[lab01]     http://127.0.0.1:4580/?token=Xy7...
```

Open that address in the browser. The token changes every time the lab starts.

To keep your code between runs, add `-v cnp-lab01-src:/lab/src` before the image name. To stop: use the
**Encerrar o laboratório** button at the end of the lab, or `Ctrl+C` in the terminal.

### From Docker Desktop

1. Under **Images**, look for `ludsilva/dva-lab01`, choose the `0.4.2` tag and click **Run**.
2. Open **Optional settings** and, under **Ports**, type `4580` in the **Host port** field. Without this, the
   guide is not reachable from the browser.
3. Click **Run** and open the **Logs** tab of the container. Copy the address that ends with `?token=...`
   and open it in the browser.

Docker Desktop publishes the port on all of the computer's network interfaces, not only on `127.0.0.1`. The
token prevents someone else on the same network from opening your terminal; don't share the address. From the
terminal, with `-p 127.0.0.1:4580:4580`, the port is reachable only from your computer.

## Issues and suggestions

Open an [issue](../../issues) and tell us the lab, the operating system, the Docker version and what
happened.

## License

This repository (catalog and documentation) is licensed under Apache-2.0. The lab images use the
PolyForm Noncommercial 1.0.0 license (free, non-commercial use): summary in [`LICENSE-IMAGE.md`](LICENSE-IMAGE.md)
and full text at `/lab/LICENSE` inside the image. Third-party licenses: [`THIRD-PARTY-NOTICES.md`](THIRD-PARTY-NOTICES.md).

"AWS" and service names are trademarks of Amazon.com, Inc. This project is not affiliated with AWS.
