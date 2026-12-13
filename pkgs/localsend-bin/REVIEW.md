# localsend-bin review

## 状態

**review 済み、approve** (最新: 2026-12-13 / 1.19.1-1)

AUR の `localsend-bin` PKGBUILD を fork。desktop file の解決だけ本 repo で改変
(v1.19.0 で arch 非対称になったため。詳細は「検証結果」と「更新履歴」)。

## Source

- AUR: https://aur.archlinux.org/packages/localsend-bin
  - maintainer: NourEddineX
- Upstream: https://github.com/localsend/localsend (= LocalSend organization、Apache-2.0、81k stars)

## 検証結果

- [x] `source_x86_64` URL = `github.com/localsend/localsend/releases/download/v1.19.1/LocalSend-1.19.1-linux-x86-64.deb`
  - upstream 公式 org `localsend/localsend` の release artifact、typosquatting / mirror spoof なし
- [x] `sha256sums` が upstream release と一致 (release asset digest と独立実測の両方)
  - x86_64 実測: `18b5973b332144b75470f1a28d51321da33ba698e286211226fe5278a0181ef8`
  - aarch64 実測: `de0d03fa5d00d2769009cb9f5457e25bb5268b4ba721cb55327ba965184d6095`
  - どちらも release API の `sha256:` digest と一致
  - x86_64 は `makepkg --verifysource` でも Passed
- [x] Tag `v1.19.1` の git commit (`e81861cbb444a423a86262b2731c917ba7ed2eaf`,
      message `release: 1.19.1+66 (#3847)`) は **GPG verified**
      (author `Tien Nam Do <38380847+Tienisto@...>` = 主開発者、committer `GitHub`、
      release asset は `github-actions[bot]` 発行)、tampering なし
- [x] release notes (`app/assets/CHANGELOG.md` の `## 1.19.1 (2026-12-11)`) を確認
  - **security fix を含む**: favorite 端末へ送る際に保存済み fingerprint を検証、
    JSON request body のサイズ制限 (memory exhaustion 対策)
  - Linux 向け: Dolphin など portal ベース file manager からの drag&drop 修正
  - 依存追加 / install script 変更を要求する記述はなし
- [x] `.deb` の payload を確認
  - この repo の client には deb を展開する tool が無い (`archive_*` は deb の
    ar 形式を扱えず "not a tar archive" で失敗)。payload の同一性は同 release の
    `LocalSend-1.19.1-linux-x86-64.tar.gz` (実測
    `da61fe11af4ce680082206cd8b59dcad214a960dd2336956fea04a7145b8a28e`、
    release API digest と一致) を列挙して確認した。deb は同じ Flutter bundle を
    `/opt/localsend_app` に置く構成で、tar.gz 側の entry は
    `opt` 相当 (`localsend_app`, `lib/`, `data/`) のみ
  - 1.19.0 と同じく `lib/librust_lib_localsend_app.so` を同梱
- [x] **desktop file 名の arch 非対称は 1.19.1 でも継続**
  - `.github/workflows/build_linux_deb_x64.yml` にのみ `flutter_app_packager` を
    `org.localsend.localsend_app.desktop` へ rename する sed step が入っており、
    `build_linux_deb_arm64.yml` には無い (両 workflow を実物で比較)
  - そのため `_desktop_file()` (glob で 1 個だけ解決、0 個 / 2 個以上は build 失敗)
    は 1.19.1 でも必要。今回 PKGBUILD の当該ロジックは変更なし
  - `app/linux/packaging/deb/make_config.yaml` の `startup_wm_class:
    org.localsend.localsend_app` も据え置き
- [x] `prepare()`: `tar -xf data.tar.zst` (1.18.0 以降の deb と同じ zst 構成、
      .deb の ar entry も `data.tar.zst` で 1.19.0 と同一)
- [x] `build()`: `.desktop` の `Exec` / `Icon` を `localsend_app` → `localsend`
      に sed 置換のみ (= 表示用 rename、外部処理なし)
- [x] `package()`:
  - `/usr/share/applications/localsend.desktop`
  - `/usr/share/icons/hicolor/{128x128,256x256}/apps/localsend.png`
  - `/opt/localsend/` (binary + bundled libapp.so / Flutter runtime)
  - `/usr/bin/localsend` (symlink to /opt/localsend/localsend)
  - すべて install -Dm / cp -a / mv / ln -s 標準コマンド、network fetch / eval なし
  - deb の `make_config.yaml` は icon を `assets/img/logo-512.png` から 1 枚だけ
    生成する構成で 1.19.0 と同一のため、`128x128` / `256x256` の rename 前提は維持
- [x] `depends`: `fuse2`, `xdg-user-dirs`, `libayatana-appindicator`,
      `libayatana-indicator`
  - 1.19.1 payload の `lib/libtray_manager_plugin.so` の `DT_NEEDED` を確認:
    `libayatana-appindicator3.so.1` / `libayatana-indicator3.so.7` は 1.19.0 と
    同じで、依存の追加・削除なし
  - `localsend_app` / `librust_lib_localsend_app.so` の要求 GLIBC 最大は `2.34`
    (Arch で問題なし)。deb の `pre_dependencies: libc6 (>= 2.34)` とも整合
- [x] license `Apache-2.0` — upstream 一致

## 結論

**approve** — そのまま build host で `makepkg -s --sign --key 483D...` 可。

`.deb` を source にして Flutter SDK build chain を回避する判断は plan
通り。upstream の release CI に乗った prebuilt binary を信頼境界に入れる
形 (= LocalSend org の release pipeline 信頼)。改変 step は cosmetic
rename のみで、実行 binary は upstream そのまま。

## 更新履歴

| 日付 | release | review した PKGBUILD repo SHA | upstream tag commit | findings |
|---|---|---|---|---|
| 2026-06-21 | 1.17.0-2 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): libayatana-appindicator 0.5.94-1 → 0.6.0-1 |
| 2026-08-11 | 1.18.0 (build fix) | — (upstream bump) | `82471a523411906d52f410e71503093c563ba44a` | pkgver bump、depends 変更なし。v1.18.0 の `.deb` が `data.tar.zst` と `opt/localsend_app` を使用するため `prepare()` / `package()` の対象を更新。実行ファイルの配置方針は不変、checksum 検証機能追加と Rust コアリライトは upstream CI 内で完結 |
| 2026-08-30 | 1.18.2 | (this PR) | `v1.18.2` (release author `github-actions[bot]`、CI 発行) | safe-to-bump (Issue #562)。v1.18.0→1.18.2 累積 diff (42 commits/110 files) は主に 1.17.0 以前との後方互換性回復、drag&drop 改善、web share ページのカスタマイズ機能追加。**security fix 含む**: peer が送る HTTP redirect を追従しないよう変更 (SSRF/redirect 悪用対策)。`.deb` の内部構造 (`data.tar.zst`、`opt/localsend_app/localsend_app`、`usr/share/applications/localsend_app.desktop`、`usr/share/icons/hicolor/{128x128,256x256}/apps/localsend_app.png`) は 1.18.0 と完全一致、`prepare()`/`build()`/`package()` 変更不要。depends 変更なし。sha256sums_x86_64/aarch64 を独立実測で更新。Closes #562。 |
| 2026-09-04 | 1.18.2-2 | (this PR) | — (pkgrel bump のみ) | runtime dependency fix。実行時エラー `libayatana-indicator3.so.7: cannot open shared object file` を確認。ELFの`DT_NEEDED`と`pacman -Qo`で、同ライブラリの提供元が既存依存`libayatana-appindicator`ではなく別packageの`libayatana-indicator`であることを確認し、直接依存へ追加。併せて`.deps.lock`を現在のArch repo versionへ更新。 |
| 2026-10-13 | 1.18.2-3 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): libayatana-appindicator 0.6.0-2 → 0.6.1-1 |
| 2026-11-26 | 1.19.0 | (this PR) | `44f48f18a5503c43873570ff489d27ff1983e198` | safe-to-bump (Issue #843、保留 Issue #847 の判断もここで確定)。release は `github-actions[bot]` 発行、tag commit は `Tienisto` 署名で GPG verified、`.deb` 2 つの digest は release API と独立実測が一致。payload を実物で列挙し、`opt/localsend_app/` とアイコンは不変、**desktop file 名だけ x86_64 = `org.localsend.localsend_app.desktop` / aarch64 = `localsend_app.desktop`** と arch 非対称であることを確認。単一 `_pkgdesktop` では x86_64 で build が壊れるため、`build()` / `package()` が `usr/share/applications/*.desktop` を 1 個だけ解決する `_desktop_file()` を使う形に変更 (0 個 / 2 個以上は build 失敗)。AUR 1.19.0-2 は x86_64 名を固定していて aarch64 が壊れるので、この glob は意図的 diff。upstream が 1.19.0 で `StartupWMClass=org.localsend.localsend_app` を両 arch の desktop file に追加済み。`libtray_manager_plugin.so` の `DT_NEEDED` は 1.18.2 と同じで depends 変更なし。x86_64 は `makepkg -f --nodeps` でビルド成功、aarch64 payload でも glob 解決を確認。Closes #843, closes #847。 |
| 2026-12-13 | 1.19.1 | (this PR) | `e81861cbb444a423a86262b2731c917ba7ed2eaf` | safe-to-bump (Issue #924)。release (`1.19.1+66`, PR #3847) は `github-actions[bot]` 発行、tag commit は `Tienisto` 署名で GPG verified。`.deb` 2 つの sha256 (`18b5973b…1ef8` / `de0d03fa…6095`) は release API digest と独立実測が一致し、x86_64 は `makepkg --verifysource` も Passed。v1.19.0→v1.19.1 は 22 commits / 77 files で、**security fix を含む** (favorite 送信時の fingerprint 検証、JSON request body のサイズ制限)。elf `DT_NEEDED` は `libayatana-appindicator3.so.1` / `libayatana-indicator3.so.7` で 1.19.0 と同一、GLIBC 最大 2.34 のままで **depends 変更なし** (`.deps.lock` も更新不要)。desktop file 名の arch 非対称は 1.19.1 でも継続 (x64 の deb workflow にだけ rename step) のため `_desktop_file()` の glob 解決は据え置き、`build()` / `package()` のロジック変更なし。deb を client で展開する tool が無いため payload 同一性は同 release の `linux-x86-64.tar.gz` 列挙で確認 (install script / 動的 fetch の新規追加なし)。Closes #924。 |

## 更新方針

upstream の新 release (v1.18.0 等) が出たら:
1. AUR で pkgver / sha256sums の値を確認
2. 本 dir の PKGBUILD を差し替え
3. sha256 を独立に再計算 (= `curl -fsSL <url> | sha256sum` で照合)
4. tag commit が GPG verified か gh api で確認
5. REVIEW.md に確認日 + 結論 update
