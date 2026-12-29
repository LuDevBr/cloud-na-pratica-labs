# Cloud na Prática Labs

[Português](README.md) | **English**

> The Portuguese [README](README.md) is the main version. This translation may lag behind it.

Hands-on AWS labs that run on your computer, with no AWS account and no cost. Each lab is a Docker image with
an AWS emulator, a guide in the browser and a ready-to-use terminal.

## Table of contents

- [Available labs](#available-labs)
- [Requirements](#requirements)
- [Terms used in this guide](#terms-used-in-this-guide)
- [How to run LAB01](#how-to-run-lab01)
  - [Choose your path](#choose-your-path)
  - [With the `cnp` CLI (recommended)](#with-the-cnp-cli-recommended)
    - [Windows](#windows)
    - [WSL2 and Linux (recommended)](#wsl2-and-linux-recommended)
  - [Other commands](#other-commands)
  - [From the terminal (without the CLI)](#from-the-terminal-without-the-cli)
  - [From Docker Desktop](#from-docker-desktop)
  - [After the lab opens](#after-the-lab-opens)
- [Common problems and fixes](#common-problems-and-fixes)
- [Next steps](#next-steps)
- [Issues and suggestions](#issues-and-suggestions)
- [License](#license)

## Available labs

| Lab | Topic | Certification | Level | Duration | Image |
|---|---|---|---|---|---|
| [LAB01 - Serverless API](labs/lab01-serverless-api/lab.yaml) | API Gateway, Lambda and DynamoDB | AWS Certified Developer - Associate | Intermediate | 60 min | `ludsilva/dva-lab01:0.4.2` |

**What you do in LAB01.** A REST API for tasks, built with API Gateway, Lambda and DynamoDB, has defects that
really happen on AWS. In each challenge you see the defect happen in the emulator, understand the cause and fix it
with one or two lines that the guide shows. The lab has an introduction step and three challenges:

1. **Get to know the environment** (*Conheça o ambiente*): API Gateway proxy integration, Lambda `.zip` package,
   execution role and CloudWatch Logs.

2. **Write without losing data:** `PutItem` replaces the item; `ConditionExpression` with `attribute_not_exists`.

3. **Update without creating junk:** `UpdateItem` creates the item if it doesn't exist (upsert); `attribute_exists`;
   reserved words and `ExpressionAttributeNames`; idempotent `DeleteItem`.

4. **Read without scanning the table:** `Scan` vs `Query`; Global Secondary Index; pagination with
   `LastEvaluatedKey`.

The lab guide itself is in Portuguese.

## Requirements

- Windows 10/11 or Linux (Debian-based), on an x86-64 computer.
- **A graphical environment and a browser.** The lab guide opens in the browser. Don't use it on Linux without a
  graphical environment (such as a server accessed only over SSH).
- Docker Desktop on Windows (with WSL2) or Docker Engine on Linux.
- About 1 GB of free disk space and 2 GB of memory.
- Internet access only to download the image the first time.

## Terms used in this guide

| Term | What it means |
|---|---|
| **Docker** | A program that runs applications in isolated environments called *containers*. |
| **Image** | The ready-made "package" of the lab. Docker downloads the image and creates a container from it. |
| **Emulator** | A program that imitates AWS services on your computer. That is why the lab needs no AWS account and costs nothing. |
| **Terminal** | A window where you type commands (PowerShell on Windows; the Linux terminal). |
| **CLI** | A command-line program, used from the terminal. `cnp` is this project's CLI: it starts the lab for you. |
| **WSL2** | A Windows feature that runs Linux inside Windows. |
| **Token** | A code at the end of the guide address (`?token=...`). It stops other people from opening your lab. It changes on every run. |
| **SHA-256** | A "fingerprint" of the file. If the one you calculate matches the published one, the file was not corrupted or swapped along the way. |

## How to run LAB01

### Choose your path

| If you... | Use |
|---|---|
| have Linux (Debian or derivative) with a graphical environment | [CLI on Linux](#wsl2-and-linux-recommended) (the most recommended) |
| use WSL2 on Windows | [CLI on WSL2](#wsl2-and-linux-recommended) |
| only have Windows and want the simplest path | [CLI on Windows](#windows) |
| don't want to download `cnp` | [`docker run` from the terminal](#from-the-terminal-without-the-cli) |
| prefer clicking over typing commands | [Docker Desktop](#from-docker-desktop) |

### With the `cnp` CLI (recommended)

`cnp` is a command-line program: it **does not open a window**. If you double-click `cnp.exe`, a black window
flashes and closes, and nothing happens. Always use it from a terminal, as shown below.

**Linux is the most recommended environment.** Docker Engine runs natively, without the extra layer of Docker
Desktop, and the lab is lighter and more stable. On WSL2 you still depend on Docker Desktop on Windows, so the
advantage is smaller, but the steps are the same as for Linux. Windows also works, but use it only if you don't have
access to Linux.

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

   If Windows shows **"Windows protected your PC"**, see [Common problems and fixes](#common-problems-and-fixes).

6. To finish, use the **Encerrar o laboratório** (end the lab) button at the end of the guide, or:
   ```powershell
   .\cnp.exe lab stop lab01-serverless-api
   ```

> **Note:** the code you edit in the lab is **not kept** when you stop it. To keep it between runs, start with
> `.\cnp.exe lab start lab01-serverless-api --keep-code`.

#### WSL2 and Linux (recommended)

Prerequisite: Linux with a graphical environment and a browser (see [Requirements](#requirements)).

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
   it shows the guide address, with a token. If the browser doesn't open on its own, copy that address and open it.

7. To finish, use the **Encerrar o laboratório** (end the lab) button at the end of the guide, or:
   ```bash
   ./cnp lab stop lab01-serverless-api
   ```

> **Note:** the code you edit in the lab is **not kept** when you stop it. To keep it between runs, start with
> `./cnp lab start lab01-serverless-api --keep-code`.

### Other commands

On Windows, use `.\cnp.exe` instead of `cnp`; on Linux, `./cnp`.

| Command | What it does |
|---|---|
| `cnp version` | shows the `cnp` version |
| `cnp lab list` | lists the labs, their version and whether they are running |
| `cnp lab info lab01-serverless-api` | shows the lab description and image |
| `cnp lab start lab01-serverless-api` | downloads the image (if needed) and starts the lab |
| `cnp lab stop lab01-serverless-api` | stops the lab and removes the container |
| `cnp lab start lab01-serverless-api --keep-code` | keeps your code between runs |
| `cnp lab start lab01-serverless-api --port 4590` | uses another port, if 4580 is taken |
| `cnp lab start lab01-serverless-api --no-open` | doesn't open the browser; you open the address yourself |
| `cnp lab start lab01-serverless-api --dry-run` | only shows the `docker run` command the CLI would use, without running it |
| `cnp update` | updates the lab catalog and `cnp` itself; warns if a lab you already downloaded has a new version |
| `cnp update --check` | only reports what's new, without installing anything |

`--dry-run` is a good way to see what the CLI does for you: the command it prints is the same one shown in
[From the terminal](#from-the-terminal-without-the-cli).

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

To keep your code between runs, add `-v cnp-lab01-src:/lab/src` before the image name. Without it, the code is lost
when you stop the lab. To stop: use the **Encerrar o laboratório** button at the end of the lab, or `Ctrl+C` in the
terminal.

### From Docker Desktop

1. Under **Images**, look for `ludsilva/dva-lab01`, choose the `0.4.2` tag and click **Run**.

2. Open **Optional settings** and, under **Ports**, type `4580` in the **Host port** field. Without this, the
   guide is not reachable from the browser.

3. Click **Run** and open the **Logs** tab of the container. Copy the address that ends with `?token=...`
   and open it in the browser.

Docker Desktop publishes the port on all of the computer's network interfaces, not only on `127.0.0.1`. The
token prevents someone else on the same network from opening your terminal; don't share the address. From the
terminal, with `-p 127.0.0.1:4580:4580`, the port is reachable only from your computer.

### After the lab opens

You should see the LAB01 guide in the browser, with the lab steps and a ready-to-use terminal. Start with the
**Conheça o ambiente** step and go in order. Each step has a **Validar** (validate) button, which runs automated
tests inside the image to check whether you got it right. When you finish, use the **Encerrar o laboratório** button
at the end of the guide.

## Common problems and fixes

**Docker is not running**

- Symptom: `docker version` shows an error or only the **Client** section, and `start` fails. On Windows and WSL2,
  open Docker Desktop and wait for "Engine running". On Linux, start the Docker Engine service and run
  `docker version` again.

**Port 4580 is taken**

- Another program (or a previous lab) is using the port. Use another one:
  `cnp lab start lab01-serverless-api --port 4590`. If it is a previous lab, run `cnp lab stop lab01-serverless-api`.

**The browser didn't open**

- Copy the address with `?token=...` that the CLI printed in the terminal and paste it into the browser.

**The SHA-256 doesn't match**

- The file was corrupted or swapped. Delete it, download it again from the repository's
  [releases page](https://github.com/LuDevBr/cloud-na-pratica-labs/releases) and check again. Don't run a file that
  failed the check.

**Windows showed "Windows protected your PC" (SmartScreen)**

- The binaries are not signed, and Windows flags every file downloaded from the internet. Check the SHA-256
  (Windows step 4) and, if it matches, choose one of these options:
  - click **More info** and then **Run anyway**; or
  - in PowerShell, in the file's folder, remove the "downloaded from the internet" mark and run again:
    ```powershell
    Unblock-File .\cnp.exe
    .\cnp.exe version
    ```
- If the **Run anyway** button doesn't appear, the computer has a policy that blocks unsigned programs (common on
  company machines). Don't try to bypass the policy: contact IT support or use
  [`docker run`](#from-the-terminal-without-the-cli), which doesn't need `cnp`.

## Next steps

When you finish LAB01, run `cnp update` and then `cnp lab list` to see whether the catalog has new labs or a new
version of one you already downloaded.

## Issues and suggestions

Didn't find the fix above? Open an [issue](../../issues) and tell us the lab, the operating system, the Docker
version and what happened.

## License

This repository (catalog and documentation) is licensed under Apache-2.0. The lab images use the
PolyForm Noncommercial 1.0.0 license (free, non-commercial use): summary in [`LICENSE-IMAGE.md`](LICENSE-IMAGE.md)
and full text at `/lab/LICENSE` inside the image. Third-party licenses: [`THIRD-PARTY-NOTICES.md`](THIRD-PARTY-NOTICES.md).

"AWS" and service names are trademarks of Amazon.com, Inc. This project is not affiliated with AWS.
