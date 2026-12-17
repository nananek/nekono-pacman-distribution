# pass-secret-broker review

## 状態

**review 済み、approve** (2026-11-29)

AUR には存在しない自家 package。upstream は `nananek/pass-secret-broker`。
`pass-secret-service` を置き換え、sandbox 内アプリごとに Secret Service の
store を分離する broker と、その systemd user unit を配布する。

## Source

- Upstream: https://github.com/nananek/pass-secret-broker
  - license: MIT
  - release: `v0.2.0` (signed annotated tag)
  - tag commit: `57c45698e855119a56c714361dc8887eb8a0bde1`
- source URL: `https://github.com/nananek/pass-secret-broker/archive/refs/tags/v0.2.0.tar.gz`
- b2sum: `d895405419a88054937b1019ecab7544389bbd6fc9e5e6213c64bac8af71b0fcc5f2264b44061d76dc7213f3d17ce5156f5283b78c07f54730ec616fb267cf7a`
- sha256 (参考): `1f0faf1dec4e31f6a5eee2cd61df6a0abe5aaa7b135218d13811bdf4ff889165`

## 検証結果

- [x] source URL は upstream の tag archive。tag は Nekono GPG で署名済み
- [x] b2sums がダウンロードした tarball と一致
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
