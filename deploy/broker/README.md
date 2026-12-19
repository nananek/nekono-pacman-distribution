# nekono-pacman-broker (teyvat 上の Docker Compose)

接続する harness が Tailscale 経由で SSH で入り、repo の daily-ops を
実行するためのスタック。**`teyvat` にユーザーや systemd unit は追加しない**。
ホストには rootful Docker とこの compose project だけを置く。

## 構成

```text
[接続する harness の実行環境]
   ssh -i broker_key agent@nekono-pacman-broker.<tailnet>.ts.net
        │ Tailscale (SSH のみ)
        ▼
[teyvat: Docker Compose project]
  ├─ tailscale (ghcr.io/nananek/ts-docker-distroless:nightly)
  │    userspace networking。tailscale serve --tcp=22 → 127.0.0.1:2222
  │    ephemeral auth key は container 環境変数のみ
  │
  └─ nekono-pacman-broker (ghcr.io/nananek/nekono-pacman-broker:latest)
       network_mode: service:tailscale (ホスト port は publish しない)
       127.0.0.1:2222 で SSH 待ち受け。shell なし。JSON lines の typed tool のみ
       初回の tool 呼び出しで QEMU builder VM を 1 台起動
       /var/lib/nekono-pacman-broker (Docker volume) に state を置く
            │ vsock (AF_VSOCK)
            ▼
       nekono-pacman-builder-<run-id> (Arch cloud image の ephemeral VM)
         - 秘密なし / tailnet なし / sshd なし
         - 9p で repo (/work) と secrets (/home/agent/.config, ro) を mount
         - nekono-pacman-builder が internal/tool の typed tool を実行
         - 終了時に VM と overlay / seed を破棄
```

## 前提

- teyvat は Arch Linux、rootful Docker、`/dev/kvm` が使えること。
- コンテナ image は Actions (`broker-image.yml`) が
  `ghcr.io/nananek/nekono-pacman-broker:latest` に push する。
- 初回起動時、broker は公式 Arch cloud image
  (`https://geo.mirror.pkgbuild.com/images/latest/Arch-Linux-x86_64-cloudimg.qcow2`)
  を `broker-state` volume にダウンロードし、`.SHA256` と照合する。
  別 image を使う場合は `NEKONO_BUILDER_IMAGE` / `_URL` / `_SHA256_URL` を変える。
- **builder VM のベース image に道具が必要**: 公式 cloud image そのままでは
  `sudo` / `git` / `gh` / `rclone` / `base-devel` / `nvchecker` / `fakeroot` /
  `gnupg` / `nftables` が入っていないため、既存の build VM image（または
  pacman でこれらと rga 署名経路を入れた Arch image）を volume の
  `Arch-Linux-x86_64-cloudimg.qcow2` に置くか、`NEKONO_BUILDER_IMAGE` で
  指定する。VM 起動ごとに overlay を作るのでベース image 自体は書き換えない。
  起動時 (cloud-init) に egress proxy 経由で `pacman -Syu --noconfirm` を実行し、
  pacman db を同期・更新する (builder image の `/etc/pacman.conf` には `[nekono]`
  repo も含まれるが db が空のままだと `makepkg -s` が依存を導入できないため)。
  `nftables` が無いと egress firewall は適用されない。
- QEMU は broker コンテナ内で動くため、ホストに qemu package は不要。
  渡す device は `/dev/kvm` と `/dev/vhost-vsock` だけ（`doctor` 等のため
  privileged にはしない）。ホスト側で `modprobe vhost_vsock`（または
  `/etc/modules-load.d/` で module をロード）しておく。
- Docker の既定 seccomp は `socket(AF_VSOCK)` を拒否するため、broker は
  `seccomp/broker.json`（Docker 既定 profile + AF_VSOCK 許可）を使う。
  tailscale sidecar は `seccomp/tailscale.json`。

## セットアップ

```sh
cd deploy/broker
cp .env.example .env
# .env を編集:
#   TS_AUTHKEY=...  (短命の ephemeral auth key)
#   TS_HOSTNAME=nekono-pacman-broker
#   BROKER_IMAGE=ghcr.io/nananek/nekono-pacman-broker:latest

# 接続する harness 側の SSH 公開鍵を 1 行で置く (秘密鍵は harness 側だけに置く)
install -m 600 /dev/null authorized_keys
$EDITOR authorized_keys

# repo と secrets を用意する (data/ と secrets/ は .gitignore 済み)
mkdir -p data/repo secrets
# repo: このリポジトリの checkout を置く (初回は git clone など)
git clone https://github.com/nananek/nekono-pacman-distribution.git data/repo
# data/repo は named volume ではなく bind mount なので、ホスト側で編集/確認できる

# secrets: builder VM の /home/agent/.config としてそのまま read-only mount される。
#   secrets/gh/                 gh auth 設定 (gh auth login 相当)
#   secrets/nekono-pacman/publish.env   bin/publish が読む rclone/WebDAV 資格情報
#   secrets/remote-gpg-agent/   rga クライアント設定 (signing を builder で行う場合)
# 値は表示しないこと。secrets/ は broker コンテナに read-only で渡る。

docker compose up -d
docker compose logs -f nekono-pacman-broker
```

> `secrets/` を host bind しているため、`docker inspect` / host root からは
> 読める。「ホストを汚さない」は「追加ユーザー・追加 systemd unit・追加 host
> package を作らない」の意味。docker volume `broker-state` に repo/base
> image/overlay が残る。完全撤去は `docker compose down -v`。

## SSH の使い方

接続先は tailscale sidecar のノード (`nekono-pacman-broker.<tailnet>.ts.net`)。
SSH の TCP は sidecar に着地し、同じ netns の broker `127.0.0.1:2222` に
転送される。broker に shell はなく、`nekono-pacman-broker` を exec するか
shell channel を開くと JSON-lines の tool ループになる。

```sh
ssh -i ~/.ssh/broker_key agent@nekono-pacman-broker.<tailnet>.ts.net nekono-pacman-broker
```

SSH セッション上で 1 行 1 JSON の tool リクエストを送る:

```json
{"id":"1","tool":"ping"}
{"id":"2","tool":"list_tools"}
{"id":"3","tool":"preflight"}
{"id":"4","tool":"fs_read","args":{"path":"AGENTS.md"}}
{"id":"5","tool":"gh_pr","args":{"method":"list"}}
{"id":"6","tool":"step_merge","args":{"number":942}}
```

応答も 1 行 1 JSON:

```json
{"id":"6","ok":true,"summary":"step-merge 942: rc=0","data":{"rc":0,"output":"..."}}
```

- `ping` は broker が直接返す（VM を起動しない）。
- それ以外の tool は最初の呼び出しで builder VM を起動し、その SSH
  セッションが閉じるまで使い回す。セッションが切れると VM も破棄される。
- `exec` で許可するコマンドは `nekono-pacman-broker`（と `/usr/local/bin/nekono-pacman-broker`）、
  または shell channel。それ以外の `exec` はエラーを返して切る。
- PTY 要求は受け付けるが使用しない。port forwarding / agent forwarding /
  X11 は全て拒否する。

## ネットワークと egress allowlist

`deploy/broker/egress-allowlist.txt` を broker image の
`/etc/nekono-pacman-broker/egress-allowlist.txt` に同梱し、builder VM の
`/etc/nekono-pacman/egress-allowlist.txt` に配置する。daily-ops と
接続する harness の調査が詰まらないよう、次を含む:

- 複数の Arch Linux 公式 mirror（geo 考慮）
- `pacman` / `makepkg` が必要とする AUR / PKGBUILD `source=` ホスト
- `gh` / `git push` 用の GitHub ホスト
- **nvchecker / `bin/check-upstream` が使うホスト**（GitHub releases/assets、
  AUR、archlinux.org、PyPI、npm、crates.io、dl.google.com、releases.astral.sh）
- `nekono-dist0`（tailnet 内; 実 hostname は必要なら追記）

強制の仕組み:

1. broker コンテナ内の egress proxy (`127.0.0.1:18080`) は
   `egress-allowlist.txt` と `data/repo/pkgs/*/PKGBUILD` の `source=` URL
   ホストだけに行き先を許す（ポートは 80 / 443 / 8080 / 8443 のみ）。
   それ以外の CONNECT / HTTP は 403。PKGBUILD はテキストとして regex で
   読むだけで実行しない。
2. builder VM は cloud-init で `/etc/nekono-pacman/egress.nft` を nftables に
   適用し、output を default drop にして loopback・slirp DNS・
   `10.0.2.2:18080` の proxy だけ許可する。
3. builder agent と子プロセスは `http_proxy` / `https_proxy` =
   `http://10.0.2.2:18080` を使う（sudo は `env_keep` で透過）。
   Node 系のビルド処理向けに `ELECTRON_GET_USE_PROXY=1`・`NODE_USE_ENV_PROXY=1`・
   `GLOBAL_AGENT_*` (`@electron/get` / `got` 用) と `YARN_*`・`npm_config_*` proxy も渡す。

前提として **builder のベース image に `nftables` が入っていること**。
無い場合 cloud-init は警告を出すだけで firewall は適用されない
（`nekono: nftables is missing; egress allowlist not enforced`）。
`namcap` 等の base に含まれない場合は image 準備時に `pacman -S nftables`。

## 検証

```sh
go test ./internal/builder ./internal/broker ./internal/qemu ./internal/tool
go vet ./...
```

- `internal/builder/protocol_test.go`: vsock JSON RPC
- `internal/broker/server_test.go`: SSH 認証・typed tool 転送・ping が VM を起動しないこと
- `internal/qemu/qemu_test.go`: qemu 引数・cloud-init・image の checksum 検証

## 既存の `bin/*` との関係

- builder VM 内の `nekono-pacman-builder` は `internal/tool` の typed tool
  集合を公開する。`bin/build-all`、`bin/step-*`、`bin/publish` は VM 内の
  `/work` で従来どおり動く (VM が Arch 環境を持つため)。typed tool は
  その入口を呼ぶ形で、判断と進行は接続する harness が担う。
- 以前あった nekono-pacman-agent の LLM ループは無くなり、進行と判断は
  接続する harness が broker 経由で行う。認証情報は broker の Docker volume と
  `secrets/` に閉じ、harness には tool の応答だけが返る。
