# pass-secret-broker review

## 状態

**review 済み、approve** (2026-12-25、0.2.3 へ bump。初回 review は 2026-11-28)

AUR には存在しない自家 package。upstream は `nananek/pass-secret-broker`。
`pass-secret-service` を置き換え、sandbox 内アプリごとに Secret Service の
store を分離する broker と、その systemd user unit を配布する。

## Source

- Upstream: https://github.com/nananek/pass-secret-broker
  - license: MIT
  - release: `v0.2.3` (lightweight tag。v0.2.0 の署名付き annotated tag とは異なる)
  - tag commit: `350d1f1587da3502b3960c752d75e965d514daf5`
- source URL: `https://github.com/nananek/pass-secret-broker/archive/refs/tags/v0.2.3.tar.gz`
- b2sum: `7090d7f00f5c3b09295121e4aee5c71b575e0427ceb36c5104d9573bd45d31a71322e794fe46f5941a09064e343b1e5f94e2eac0f2d75087326b55e624a98dae`
- sha256 (参考): `3333313dfb037727b264c15b99f240d36708ad45bf8d6b7cb3fea1245f1a16c5`

## 検証結果

- [x] source URL は upstream の tag archive。v0.2.3 の tag は lightweight で
  署名は無いため、正当性は b2sum / sha256 の独立実測と GitHub Release
  (2026-12-24 公開、draft / prerelease ではない) の公開状態で担保する
- [x] b2sums がダウンロードした tarball と一致 (独立実測)
- [x] v0.2.2 → v0.2.3 の差分は dependabot による `aes` 0.8.4 → 0.9.4 /
  `cbc` 0.1.2 → 0.2.1 の更新と `Cargo.lock`、および
  `src/secret_service/transfer.rs` の新 API 追従
  (`GenericArray` / `from_slice` を `new_from_slices` と
  `decrypt_padded_vec` / `encrypt_padded_vec` に置換) のみ。
  暗号のアルゴリズム (AES-128-CBC + PKCS7 + HKDF)、IV 長、鍵導出は不変。
  `Cargo.toml` の他フィールド、systemd unit 2 本、docs、`build()` / `check()` /
  `package()` の手順も不変
- [x] 新規 crate は crates.io の `cpubits` と `hybrid-array` (aes 0.9 / cipher 0.5
  の推移依存)。`Cargo.lock` の source はすべて crates.io registry で、
  git 依存や registry 外 source の増加は無し
- [x] `prepare()` は `cargo fetch --locked` のみ。build は `cargo build --frozen`
- [x] `build()` / `package()` に curl / wget / eval / pipe-to-shell 無し
- [x] `check()` で `cargo test --frozen --features test-support` を実行 (手順は不変)
  - 32 integration tests + 54 unit tests が成功 (0.2.2 の実測。0.2.3 の test 差分は無し)
  - 監査ログに secret / label / attribute の値が出ないこともテスト済み
- [x] depends: `gcc-libs` / `glibc` / `dbus` / `gnupg` (変更なし)
  - `dbus`: provider の private bus を起動する `dbus-daemon`
  - `gnupg`: 内蔵 provider が secret を暗号化・復号する `gpg`
- [x] makedepends: `rust` (変更なし)
- [x] package 内容: binary / systemd user unit 2 本 / license / docs (変更なし)
- [x] `pass-secret-service` を `provides` / `replaces` / `conflicts` で置換え (変更なし)
- [x] デスクトップ通知は実装しない。監査は broker の journal ログで行う (変更なし)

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
| 2026-12-25 | 0.2.3-1 | (this PR) | `350d1f1` (v0.2.3) | 受入。dependabot の aes 0.8 → 0.9 / cbc 0.1 → 0.2 更新に伴う `transfer.rs` の API 追従のみ。新規 crate は cpubits / hybrid-array (crates.io)、git 依存なし。unit・docs・build 手順は不変。b2sum / sha256 を独立実測 |
| 2026-12-28 | 0.2.3-2 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): rust 1:1.100.1-2 → 1:1.101.0-1 |
