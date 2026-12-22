# pass-secret-broker review

## 状態

**review 済み、approve** (2026-12-23、0.2.2 へ bump。初回 review は 2026-11-28)

AUR には存在しない自家 package。upstream は `nananek/pass-secret-broker`。
`pass-secret-service` を置き換え、sandbox 内アプリごとに Secret Service の
store を分離する broker と、その systemd user unit を配布する。

## Source

- Upstream: https://github.com/nananek/pass-secret-broker
  - license: MIT
  - release: `v0.2.2` (lightweight tag。v0.2.0 の署名付き annotated tag とは異なる)
  - tag commit: `5bb7c1ef608f80ae8b5a17c8209b92048ef432ff`
- source URL: `https://github.com/nananek/pass-secret-broker/archive/refs/tags/v0.2.2.tar.gz`
- b2sum: `e285b19a1df9e05032837aad917e0b156ec7280b0f6ffeab8072b2fd7d6ca2980c1b28d3544766c8b72b0e3b6e69d58d288581c768011ee354256df525bc309c`
- sha256 (参考): `4dd1846a2ff98d00896979eecc6797fb515f44a021191c51ad3d8457938bbe1c`

## 検証結果

- [x] source URL は upstream の tag archive。v0.2.2 の tag は lightweight で
  署名は無いため、正当性は b2sum / sha256 の独立実測と GitHub Release
  (2026-12-22 公開、draft / prerelease ではない) の公開状態で担保する
- [x] b2sums がダウンロードした tarball と一致 (独立実測)
- [x] v0.2.0 → v0.2.2 の差分は `Cargo.toml` / `Cargo.lock` の依存更新
  (num-bigint 0.4 → 0.5、toml 0.8 → 1.2 ほか) と CI / dependabot 設定のみ。
  Rust ソースと systemd unit 2 本は不変で、`build()` / `check()` /
  `package()` の手順も不変
- [x] `prepare()` は `cargo fetch --locked` のみ。build は `cargo build --frozen`
- [x] `build()` / `package()` に curl / wget / eval / pipe-to-shell 無し
- [x] `check()` で `cargo test --frozen --features test-support` を実行
  - 32 integration tests + 54 unit tests が成功
  - 監査ログに secret / label / attribute の値が出ないこともテスト済み
- [x] depends: `gcc-libs` / `glibc` / `dbus` / `gnupg`
  - `dbus`: provider の private bus を起動する `dbus-daemon`
  - `gnupg`: 内蔵 provider が secret を暗号化・復号する `gpg`
- [x] makedepends: `rust` (`cargo` を含む)
- [x] package 内容: binary / systemd user unit 2 本 / license / docs
- [x] `pass-secret-service` を `provides` / `replaces` / `conflicts` で置換え
- [x] デスクトップ通知は実装しない。監査は broker の journal ログで行う

## check() の TMPDIR

provider-run の private bus socket は D-Bus の path 長制限 (100 bytes 未満)
を受ける。`$srcdir` 配下を TMPDIR にすると path が長すぎてテストが落ちるため、
`check()` では `mktemp -d /var/tmp/pass-secret-broker-check.XXXXXX` を使う。
`/var/tmp` は exec 可能で、テストが一時 dir に置く fake `gpg` も実行できる。

## 意図的な差分 (AUR との比較ではなく設計判断)

| 項目 | 内容 | 理由 |
|---|---|---|
| package 名 | `pass-secret-broker` | upstream の repo 名に合わせる |
| `provides` / `replaces` | `pass-secret-service` を置換え | 同じ `org.freedesktop.secrets` を所有するため共存できない |
| unit の配置 | `/usr/lib/systemd/user/` | package 提供 unit。ansible は enable のみ |
| 通知 | 実装しない | 読み出しごとの通知は日常操作で絶えず、監査の役に立たない |
| 監査 | broker の journal ログ | app ID / 呼び出し元 PID / sender / method / object path を記録 |

## 結論

**approve** — build host で `makepkg -s --sign --key 483D...` 可。
`pass-secret-service` からの移行は ansible の `pass_secret_broker` role と
dotfiles の wrapper 登録で行う。旧 `Default/` store は自動移行しない。

## 更新履歴

| 日付 | release | review した PKGBUILD repo SHA | upstream tag commit | findings |
|---|---|---|---|---|
| 2026-11-28 | 0.1.0-1 | (this PR) | `daff4e7` (v0.1.0) | 初回 add。自家 source、`pass-secret-service` 置換え、通知なし・監査ログあり |
| 2026-11-28 | 0.1.1-1 | (this PR) | `1163a65` (v0.1.1) | systemd sandbox 内の `[[direct]]` を cmdline argv[0] fallback で解決。effective UID / starttime / 絶対パス / サイズ上限を検証。`/etc` の full unit override が不要になる。b2sum 独立確認 |
| 2026-11-29 | 0.2.0-1 | (this PR) | `57c4569` (v0.2.0) | PIN 未入力の store を locked として公開し、`Unlock` で gpg / pinentry に PGP カード PIN を要求。provider private bus の sender 認証、起動前 socket の不信頼、bus config の symlink 対策、registry の UID 検証を追加。Cargo の依存と systemd unit は 0.1.1 から不変。b2sum / sha256 を独立実測 |
| 2026-11-29 | 0.2.0-2 | (this PR) | `groups=('pass')` を削除。group 名 `pass` が公式 package `pass` と衝突し、Ansible の pacman module が `-S pass` を group 展開して廃止済み `pass-secret-service` を引き込んでいた。package 本体と unit は 0.2.0 から不変 |
| 2026-12-01 | 0.2.0-3 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): rust 1:1.100.0-1 → 1:1.100.1-1 |
| 2026-12-11 | 0.2.0-4 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): dbus 1.16.4-1 → 1.16.6-1, glibc 2.44+r78+gfcfb867c58ab-1 → 2.44+r95+ga19add984c22-1 |
| 2026-12-17 | 0.2.0-5 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): rust 1:1.100.1-1 → 1:1.100.1-2 |
| 2026-12-23 | 0.2.2-1 | (this PR) | `5bb7c1e` (v0.2.2) | 受入。依存更新のみ (num-bigint 0.4 → 0.5、toml 0.8 → 1.2 ほか Cargo.lock 更新)。本体コードと unit は 0.2.0 から不変。b2sum / sha256 を独立実測 |
