# purrmit review

## 状態

**review 済み、approve** (2026-12-19、0.1.4 へ bump。初回 review は同じ日の自家 PKGBUILD 新規作成)

AUR に `purrmit` は存在しない (`aur.archlinux.org/rpc/v5/info?arg[]=purrmit` が
2026-12-19 時点で `resultcount: 0`)。Arch 公式 repo にも無い。nananek 自身の
upstream を GitHub Release tag archive から直接 build する自家 source PKGBUILD
(AUR fork ではない)。

## 用途

クラウドエージェント (Muse など) にローカルマシンや本番サーバーでシェル
コマンドを実行させる前に、コマンドごとの説明とユーザーの認可を必須にする
SSH ゲートウェイ。Tailscale の tsnet を内蔵し、ノードタグと SSH 公開鍵の
2 段階で接続元を検証する。認可画面は全画面 TUI で、説明、ターゲット、cwd、
コマンド全文を表示して認可・拒否・質問を返す。実行中のコマンドには
Ctrl+C (SIGINT) と確認付きの `K` (SIGKILL) を送れる。

常駐デーモンではなく、必要なときに端末から `purrmit [--conf PATH]` で起動する。
設定ファイルと auth key は `$XDG_CONFIG_HOME/purrmit/`、状態と監査ログは
`$XDG_STATE_HOME/purrmit/` に置く。package は binary とライセンス・README だけを
install し、設定ファイルや systemd unit は同梱しない。

## Source

- AUR: **なし** (2026-12-19 時点で RPC `info` が 0 件)
- Upstream: https://github.com/nananek/purrmit
  - 主開発者 nananek (= 自家 upstream)
  - tag `v0.1.4` (annotated tag object `4416e78e52c643f9c97c11989898247affd0a17e`、
    commit `c36f27fb9878e43606452051d7158235064c3902`)
  - tag GPG 署名: **verified** (tag 作成者の YubiKey 署名鍵
    `483DC691DF9F29327EA106BD030130E2F156CD74`、ローカル `git tag -v v0.1.4` で確認)
  - license: MIT
- distfile: GitHub Release archive (`archive/refs/tags/v0.1.4.tar.gz`。
  GitHub Release `v0.1.4` は 2026-12-19T14:26:13Z 公開、draft / prerelease ではない)

## 検証結果

- [x] `source` URL = `github.com/nananek/purrmit/archive/refs/tags/v0.1.4.tar.gz`
  - 自家 upstream、typosquat / domain spoof の対象外
- [x] `sha256sums` 独立検証
  - 実測 (2 回独立に取得して同一値、`makepkg --verifysource` も Passed):
    `cb5f1dfd9eba36cae8f02a5f95866cd9655cc99f952e6150046505e1e8888f2d`
- [x] `go.mod`: `go 1.27.4`、Arch 公式 `extra` の `go` は `2:1.27.5-1` で
  `.deps.lock` の version より新しく、`GOTOOLCHAIN=auto` の toolchain download は
  走らない。依存は `golang.org/x/crypto`、`golang.org/x/term`、`tailscale.com` と
  その間接依存のみで、`go.sum` で checksum pin 済み
- [x] `build()` / `check()` / `package()` に curl / wget / exec / eval /
  pipe-to-shell / 動的 fetch / `pip install` は無い。`go build` + `go test ./...`
  + `install` のみ
- [x] 落とし穴 #1–7 非該当 (Python 無し / prebuilt bundle 無し / 7z 無し /
  環境依存 source 分岐無し / prepare 専用 tool 無し / 自前 tarball 無し)
- [x] `prepare()` は無し (patch 無し)
- [x] `*.install` (post_install 等) は追加していない
- [x] `arch=('x86_64')` に限定 ([nekono] は `repo/x86_64/` のみ配信)
- [x] `pkgver` は literal (`0.1.4`)。`$` 展開を含まないので upstream 検知と比較可能
- [x] `source` / `sums` は tarball 1 点のみ。同梱の install script や hook は無い
- [x] secret 混入なし。`.git` / download cache を package に含めない
- [x] v0.1.3 → v0.1.4 の差分は 1 commit (`c36f27f` TUI 最上部を 3 行表示にし、
  local コマンドの既定 cwd を起動時 cwd 継承に変更)。`go.mod` / `go.sum` / 依存と
  `build()` / `check()` / `package()` の手順は不変
- [x] `makepkg -sfc --noconfirm` で build + `go test ./...` (全 8 package PASS) +
  packaging が成功
  - 生成物は `/usr/bin/purrmit` (ELF x86-64、statically linked、stripped)、
    `/usr/share/licenses/purrmit/LICENSE`、`/usr/share/doc/purrmit/README.md`
  - 集約 package の `purrmit-0.1.4-1-x86_64.pkg.tar.zst` を確認

## 依存方針 (upstream の build 手順との diff)

upstream の build 手順は
`CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/purrmit ./cmd/purrmit`。
PKGBUILD では出力先を `purrmit` に変え、`-buildvcs=false` を追加した
(`buildvcs` を無効化して tarball build を再現可能にする。既存の `eleos` と同じ)。

`depends=()` の根拠: `CGO_ENABLED=0` で build した完全 static ELF で、実行時に
共有ライブラリを必要としない。`local` 実行は `/bin/sh` (= base の `bash`) を使い、
SSH ターゲットは任意でシステムの `ssh` を使うため `optdepends` に `openssh` を
置いた。`makedepends=('go')` のみで、`go` は Arch 公式 `extra` で監視対象。

`check()` では `/var/tmp/purrmit-check.XXXXXX` を `TMPDIR` にして
`go test ./...` を実行する。`/tmp` が `noexec` の環境では Go のテストバイナリが
exec できずに落ちるため (実際に system_hardening 適用後の host で
`fork/exec ... permission denied` を踏んだ)、exec 可能な `/var/tmp` を使う。
`$srcdir` 配下は builder VM の virtio-9p 上で Go linker の mmap が EINVAL に
なるため使わない。

## 更新履歴

| 日付 | release | review した PKGBUILD repo SHA | upstream tag commit | findings |
|---|---|---|---|---|
| 2026-12-19 | 0.1.0-1 | (this PR) | `7092d104` (tag `v0.1.0`) | 受入 (自家 PKGBUILD 新規作成) |
| 2026-12-19 | 0.1.0-1 (build fix) | (this PR) | — (PKGBUILD のみ) | `check()` の `TMPDIR` を `$srcdir` から `/var/tmp` の一時 dir に変更。builder VM の virtio-9p 上で Go linker の mmap が EINVAL になったため |
| 2026-12-19 | 0.1.2-1 | (this PR) | `168e45f2` (tag `v0.1.2`) | 受入。0.1.0 からの差分は `listen_port` 既定 22 と TUI 最上部の接続情報表示のみ。`go.mod` / `go.sum` / 依存と build 手順は不変 |
| 2026-12-19 | 0.1.3-1 | (this PR) | `b45616bc` (tag `v0.1.3`) | 受入。既定の `tailscale.hostname` を起動ごとの `purrmit-<5桁の16進>` に変更。明示時は固定可。`go.mod` / `go.sum` / 依存と build 手順は不変 |
| 2026-12-19 | 0.1.4-1 | (this PR) | `c36f27fb` (tag `v0.1.4`) | 受入。TUI 接続情報を 3 行に分割し、local の既定 cwd を起動時 cwd 継承に変更。`go.mod` / `go.sum` / 依存と build 手順は不変 |

### 次回 bump 時の確認点

- `source` の tag と sha256 を再実測する。GitHub Release を切る運用なので
  nvchecker は `use_latest_release` + `prefix = "v"` で追従する
- `go.mod` の `go` directive が Arch の `go` より新しくないか確認する
  (`GOTOOLCHAIN=auto` の toolchain download を避ける)
- `go.mod` / `go.sum` の依存追加と、`internal/tailnet` など tsnet まわりの
  変更で runtime 依存 (kernel / 環境) が増えていないか確認する
- 設定ファイルや systemd unit を同梱するようになった場合は、`backup` /
  unit 配置を package に追加するか検討する (現時点では利用者が XDG 配下に
  置く前提で同梱しない)
