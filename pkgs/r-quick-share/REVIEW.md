# r-quick-share review

## 状態

**review 済み、approve (2026-12-04、user 承認待ち)**

AUR の `r-quick-share` PKGBUILD (pkgver=0.11.5, pkgrel=7, AUR commit
`485900653aeb0f9cd652ba1eb9b69b448a799fe1`) を fork。AUR との diff は
**① arch を x86_64 のみに限定**、**② prepare() で bluer を 0.17.4 に上げる**
の 2 点 (関数の流れ・依存・ハッシュは無改変)。

初回 build は 2026-12-04 の build VM で **bluer 0.17.3 が現行 stable rustc
(1.100) でコンパイル不能** (19 errors、rust-lang/rust#148922 の never type
fallback 変更) となり失敗した。bluer 0.17.4 (2025-06-06、同じ 0.17 系列) が
同 rustc で通ることを手元で確認 (`cargo check` rc=0 / 0.17.3 は 19 errors) し、
prepare() で `cargo update -p bluer --precise 0.17.4` する形にした。

## 用途

Android の Quick Share / Nearby Share 互換クライアント (Linux 側)。
`Martichou/rquickshare` は Rust 実装 (`core_lib` = protobuf ベースの
ニアバイプロトコル + Tauri v2 + Vue の GUI)。Android 端末から Linux
機へファイルを送るのに使う。Android 側は Google の Quick Share アプリ
(または互換アプリ) をそのまま使える。

`conflicts` / `provides` に `rquickshare` を持つ (= AUR の別名 base pkg
`rquickshare` と同居させない)。

## Source

- AUR: https://aur.archlinux.org/packages/r-quick-share
  - maintainer: Mark Wagie <mark.wagie@proton.me>
  - PackageBase = `r-quick-share` (split ではない)、FirstSubmitted 2024-03-04
  - AUR 履歴は 2024 以降ずっと同一 maintainer。直近は
    `use frozen lockfile` (2026-08-07) / `provide and conflict with rquickshare`
    (2026-09-01) / `add missing build dependency on nodejs` (2026-10-18) で、
    source URL の domain / owner 変更や orphan 化は無い
- Upstream: https://github.com/Martichou/rquickshare
  - AUR `url` フィールドと一致 (typosquat / なりすましリスクなし)
  - tag `v0.11.5` → commit `2c5feed9496e4c6f382052a95d75d67c6f1caede`
    (release 2025-02-23、prerelease ではない)

## 検証結果

- [x] `source` URL = `github.com/Martichou/rquickshare/archive/refs/tags/v0.11.5.tar.gz`
  - GitHub Releases API の `releases/latest` も `v0.11.5` で一致
    (`v0.11.1` は prerelease)
- [x] `sha256sums` 独立検証
  - tarball 実測: `6a82d63412703aa42c343619806cc0dec28ffcf164fb04c5b0bfd17b22257af3`
    (= `curl -fsSL <url> | sha256sum`)。PKGBUILD 値と一致
  - `rquickshare.desktop` 実測: `e946b0ec6e081137d89931fa31f17a05496e751656d65c0483f1d705f5e391b7`
    (AUR 同梱ファイル、PKGBUILD 値と一致)
  - `makepkg --verifysource` で両方 `成功`
- [⚠] tag commit の署名検証は未実施 (upstream は commit signing 運用なし)。
      tarball sha256 pin + GitHub release URL で integrity 確保
- [x] `prepare()`:
  - `pnpm install --frozen-lockfile` — `app/main/pnpm-lock.yaml` の
    integrity hash に従う取得。ロックファイルを書き換えない
  - `cargo fetch --manifest-path src-tauri/Cargo.toml --target host-tuple` —
    `Cargo.lock` に従う取得 (本 repo の他 Rust pkg と同じ扱い)
  - `sed -i 's/"targets": "all"/"targets": "deb"/g' src-tauri/tauri.conf.json` —
    bundle target を `all` → `deb` に落とすだけ (AppImage 用の linuxdeploy
    依存を避ける)。`package()` は `target/release/rquickshare` を直接拾うので
    deb bundle 自体は使わない
  - curl / wget / pipe-to-shell / eval / `pip install` 等の素の動的取得は無い
- [x] `build()`: `pnpm build` = `tauri build` (`beforeBuildCommand` が
      `pnpm vite:build`、その後 cargo release build)。`CARGO_TARGET_DIR=target`
- [x] rustc 1.100 での bluer のコンパイル可否を独立確認 (scratch の最小 crate で
      `cargo check`): 0.17.3 = 19 errors (`!: ReadAll` 他) / 0.17.4 = ok
- [x] `package()`: `install -Dm755 target/release/rquickshare` + hicolor icon
      4 サイズ + desktop file の標準 install のみ。`*.install` hook 無し
- [x] `depends`: `gtk3` `webkit2gtk-4.1` `libsoup3` は Tauri v2 の Linux
      ランタイム要件、`libayatana-appindicator` は `tray-icon` feature (常駐
      トレイ) 用。妥当
- [x] `makedepends`: `cargo` (Arch では `rust` が `provides=cargo`)、
      `nodejs` (vite / tauri CLI)、`pnpm` (frontend)、`protobuf`
      (`core_lib` の proto codegen)。妥当
- [x] `secrets` 混入なし (`.git` / AUR ローカルの `.gitignore` /
      `.nvchecker.toml` / `LICENSE` は本 repo に持ち込まない)
- [x] AUR との diff: `arch=('x86_64' 'aarch64')` → `arch=('x86_64')` のみ
      ([nekono] は `repo/x86_64/` のみ配信)

## 依存方針

- `arch` を x86_64 に絞った以外は AUR と同構成。aarch64 は配信対象外なので
  build しない (upstream 側で arch 別の名前分岐等は無く、単に build しないだけ)。
- **bluer は prepare() で 0.17.4 に上げる**。upstream の `Cargo.lock` が pin する
  0.17.3 は現行 stable rustc (1.100) の never type fallback 変更
  (rust-lang/rust#148922) で 19 errors になるため。0.17.4 は crates.io 上の
  0.17 系列の修正版で、checksum は cargo が検証する。upstream が
  `Cargo.lock` を更新したらこの行は不要になる (bump 時に見直す)。
- `cargo` は Arch 公式に同名 package が無く `rust` の virtual provide で解決する
  (`.deps.lock` では `# MISSING cargo` として監視対象外。rust の bump では
  pkgrel bump PR が来ない点に注意)。
- `provides` / `conflicts` の `rquickshare` は AUR のまま維持する。

## 更新方針

upstream の新 release (0.11.6 等) が出たら:

1. AUR `r-quick-share` の PKGBUILD 差分を確認 (pkgrel が上がっていれば
   その理由 = build fix を読む)
2. pkgver / sha256sums を差し替え (`# Contributor:` 行と nekono 改変
   コメントは維持)
3. tarball の sha256 を独立再計算して照合
4. tag commit (`git/ref/tags/v<ver>`) の author を GitHub API で確認
5. `app/main/package.json` / `src-tauri/Cargo.toml` の依存変化と
   `tauri.conf.json` の `bundle.targets` 表記 (sed の当たり所) を確認
6. `.SRCINFO` / `.deps.lock` を更新し、更新履歴に 1 行追記

## 更新履歴

| 日付 | release | review した PKGBUILD repo SHA | upstream tag commit | findings |
|---|---|---|---|---|
| 2026-12-04 | 0.11.5-7 | (this PR) | `2c5feed9496e4c6f382052a95d75d67c6f1caede` (v0.11.5) | 初回 review。sha256 (tarball / desktop) 実測一致、`makepkg --verifysource` 通過。AUR との diff は arch x86_64 限定のみ。build は未実施 (依存 package 未導入 + sudo 不可) で user 承認待ち |
| 2026-12-04 | 0.11.5-7 (build fix) | (this PR) | `2c5feed9496e4c6f382052a95d75d67c6f1caede` (v0.11.5) | build VM で bluer 0.17.3 が現行 stable rustc で 19 errors (never type fallback)。prepare() に `cargo update -p bluer --precise 0.17.4` を追加 (0.17.4 が同 rustc で通ることを最小 crate で実測)。pkgrel は AUR と同じ 7 のまま (まだ未 publish) |
| 2026-12-06 | 0.11.5-8 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): nodejs 26.13.1-2 → 26.14.0-1, pnpm 12.25.1-1 → 12.26.0-1 |
| 2026-12-08 | 0.11.5-9 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): pnpm 12.26.0-1 → 12.27.0-1, protobuf 36.1-1 → 36.2-1 |
| 2026-12-09 | 0.11.5-10 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): nodejs 26.14.0-1 → 26.14.0-2, pnpm 12.27.0-1 → 12.28.0-1 |
| 2026-12-10 | 0.11.5-11 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): nodejs 26.14.0-2 → 26.15.0-1 |
| 2026-12-15 | 0.11.5-12 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): webkit2gtk-4.1 2.54.4-1 → 2.54.5-1 |
| 2026-12-16 | 0.11.5-13 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): libsoup3 3.8.1-1 → 3.8.2-1, pnpm 12.28.0-1 → 12.29.0-1 |
| 2026-12-17 | 0.11.5-14 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): protobuf 36.2-1 → 37.0-1 |
| 2026-12-18 | 0.11.5-15 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): nodejs 26.15.0-1 → 26.15.1-1 |
| 2026-12-22 | 0.11.5-16 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): protobuf 37.0-1 → 37.1-1 |
| 2026-12-25 | 0.11.5-17 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): webkit2gtk-4.1 2.54.5-1 → 2.54.6-1 |
