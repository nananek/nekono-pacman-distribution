# 設計判断の記録

## 2026-12-18: Muse 接続のための broker / builder 構成

### 決定

OpenCode への依存をやめ、Muse / ChatGPT の Tailscale connector（SSH）から
daily-ops を回す。構成は次のとおり:

- **ホスト (`teyvat`)**: rootful Docker のみ。専用ユーザー・systemd unit・
  Arch tool は追加しない。rootful だがコンテナは `cap_drop: ALL` +
  `no-new-privileges`、`/var/run/docker.sock` は渡さない。`/dev/kvm` と
  `/dev/vhost-vsock` を渡す。Docker 既定 seccomp は `socket(AF_VSOCK)` を
  拒否するため `deploy/broker/seccomp/broker.json` (既定 profile +
  AF_VSOCK 許可) を broker に適用する。
- **`tailscale` コンテナ**: `ghcr.io/nananek/ts-docker-distroless:nightly`
  (userspace networking、shell なし、Tailscale SSH 無効)。ephemeral auth
  key は環境変数のみ。`tailscale serve --tcp=22` を
  `127.0.0.1:2222` へ転送する。seccomp profile は
  `deploy/broker/seccomp/tailscale.json` (上流 repo から同梱)。
- **`nekono-pacman-broker` コンテナ**: 本 repo の
  `Dockerfile` から作る distroless イメージを
  `ghcr.io/nananek/nekono-pacman-broker` として GHCR に配布。中身は
  `cmd/nekono-pacman-broker` の静的 Go バイナリ + QEMU 実行に必要な
  qemu-system-x86_64 / qemu-img / xorriso と共有ライブラリのみ
  (shell なし)。`network_mode: service:tailscale` で sidecar と netns を
  共有し、ホスト port は公開しない。
- **SSH の着地点**: `teyvat` の tailscale sidecar ノード
  `nekono-pacman-broker.<tailnet>.ts.net:22`。SSH は broker コンテナの
  `127.0.0.1:2222` に着地し、**QEMU VM 内には sshd を置かない**。
  broker は公開鍵認証のみ受け付け、対話 shell を渡さず JSON-lines の
  typed tool リクエストだけを処理する。
- **実際の作業 (`nekono-pacman-builder`)**: SSH セッションの最初の tool
  呼び出しで broker が QEMU builder VM を 1 台起動する。VM は Arch cloud
  image + cloud-init seed で、repo (`/work`) と secrets
  (`/home/agent/.config`、read-only) を virtio-9p で受け、guest 内の
  `cmd/nekono-pacman-builder` が `internal/tool` の typed tool を実行する。
  セッション終了で VM・overlay・seed を破棄する。
- **egress allowlist**: `deploy/broker/egress-allowlist.txt`。Arch 公式
  mirror を地理特性を考慮して複数、pacman/makepkg、GitHub、dist host、
  **nvchecker が使うホスト** (GitHub/AUR/archlinux.org/PyPI/npm/crates、
  scraper の debuyoko.com / togilab.com) を含める。broker の allowlist
  proxy (`10.0.2.2:18080`、PKGBUILD の `source=` ホストを動的追加) と
  guest の nftables default-drop で強制する。

### 残課題

- broker は distroless (shell なし) のため外部ツールを持つことができず、
  `internal/tool` は builder VM 内で実行する。したがって gh auth /
  `publish.env` / rga 設定は broker の volume から builder VM の
  `/home/agent/.config` に **read-only の 9p mount** で渡る（Muse の SSH
  セッションからは見えず、`fs_read` も deny する）。VM 内で untrusted な
  `makepkg` を実行する uid と secret を読める tool 実行 uid の分離は
  seccomp / Landlock と合わせて image 側のセットアップで行う。
- builder のベース image は build 道具を事前に含む前提。公式 Arch cloud
  image を使う場合は初回に pacman で用意する必要がある。
- **skills**: `.claude/skills/` の daily-ops / package-lifecycle は参照用に
  残す。Muse 側が実行用スキルを持つ。
  (移行注記: 現在の skills は `.agent/skills/` に置く。daily-ops と
  package-lifecycle もそちらを参照する。)

### 却下した案

- **teyvat に専用ユーザーを作り broker を直接実行**: ホストを汚す。
  そのユーザーで SSH ログインさせる案も、ホスト shell と rga 証明書に
  触れ得るため不採用。
- **broker を rootless Podman で動かす**: `/dev/kvm` の受け渡しと loopback
  共有が複雑になるため rootful Docker を採用 (rootful でも host に user は
  作らない)。
- **SSH を builder VM 内の sshd に着地させる**: VM 内にログインアカウントと
  authorized_keys が増え、Muse に shell を渡す危険がある。broker の typed
  tool だけを窓口にする。
- **全 egress を broker の per-uid firewall だけで制限**: VM 内の
  pacman/makepkg/gh/nvchecker を許可しつつ pacman/makepkg の source= を
  動的に許可する必要があるため、allowlist を VM 側に渡す設計を併用する。
