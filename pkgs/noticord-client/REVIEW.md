# noticord-client review

## 状態

**review 済み、approve** (2026-12-21、新規作成)

AUR に `noticord` / `noticord-client` は存在しない (`aur.archlinux.org/rpc/v5/info` が
2026-12-21 時点で両方とも `resultcount: 0`)。Arch 公式 repo にも無い。
nananek 自身の upstream (noticord) から、Flutter 製デスクトップ client
(`client/`) だけを切り出して build する自家 source PKGBUILD (AUR fork ではない)。

## 用途

noticord (Discord 互換の通知・認可基盤) の Linux デスクトップ client。
接続先サーバーはユーザーが入力し、認証はブラウザリダイレクトで行う。
通知は SSE で受け、デバイストークン等の資格情報は `flutter_secure_storage`
経由で Secret Service (libsecret) に保存し、平文ファイルには置かない。

server 本体 (Go 実装) は Docker イメージで配布されており、この package には
含めない。package が入れるのは client の bundle と `.desktop` ファイルだけ。

## Source

- AUR: **なし** (2026-12-21 時点で RPC `info` が 0 件)
- Upstream: https://github.com/nananek/noticord
  - 主開発者 nananek (= 自家 upstream)
  - tag `v0.1.1` (commit `7080785493fbfa3e152c7aa11cf2587ed650a574`)
  - tag GPG 署名: **verified** (GitHub API の verification で valid を確認)
  - license: repo に LICENSE ファイルが無い (`license=('custom')` とした。後述)
- distfile 1: GitHub tag archive (`archive/refs/tags/v0.1.1.tar.gz`。
  GitHub Release `v0.1.1` は 2026-12-20 公開、draft / prerelease ではない、
  アセットは付いていない)
- distfile 2: Flutter SDK 3.50.3 公式 tarball
  (`storage.googleapis.com/flutter_infra_release/releases/stable/linux/flutter_linux_3.50.3-stable.tar.xz`。
  build 専用で、package には含めない)

## 検証結果

- [x] `source` URL = `github.com/nananek/noticord/archive/refs/tags/v0.1.1.tar.gz`
  - 自家 upstream、typosquat / domain spoof の対象外
- [x] `sha256sums` 独立検証
  - noticord tarball は直接 download して実測:
    `1bbe1b6c499194ef47470626e188b5fd6e1bfd3900169dfb7372ade29f743705`
  - Flutter SDK は Google 公式 release manifest (`releases_linux.json`) の
    sha256 `2e33e549e2dc61593bad95296ca55da2bae072c2d84e9c010d80a982037364ce`
    を採用し、実 file を直接 download して実測した値と一致することを確認した
  - `pkg_verifysource` は builder 側の download が 1.4 GiB の転送途中で
    切れて (TLS EOF、約82%) 完了しなかった。checksum の不一致ではない。
    初回 `build_run` で download から再試行される
- [x] Flutter SDK の版の整合
  - `client/.metadata` の framework revision `493b58a7f990b9f69491a0116208c713946ece77`
    は Flutter 3.50.3 の revision と一致する
  - SDK 3.50.3 同梱の Dart は 3.14.3 で、`pubspec.lock` の `sdks`
    (dart `>=3.14.3 <4.0.0`、flutter `>=3.47.0`) を満たす
  - upstream CI (`.github/workflows/fdroid.yml`) も `flutter-version: 3.50.3` を pin
- [x] `build()` / `check()` / `package()` に curl / wget / exec / eval /
  pipe-to-shell は無い。ただし flutter tool は build 時に engine artifact と
  pub package を network から取得する。pub package は `pubspec.lock` に
  sha256 が pin されており取得時に検証される (purrmit の Go module 取得と
  同じ性質)。SDK 本体と upstream tarball は `sha256sums` で pin 済み
- [x] runtime 依存の根拠
  - `client/linux/CMakeLists.txt` は pkg-config で `gtk+-3.0` を要求する
  - `client/linux/flutter/generated_plugins.cmake` の native plugin は
    `app_links_linux` / `flutter_secure_storage_linux` / `url_launcher_linux`。
    `flutter_secure_storage_linux` は libsecret-1 を link する
  - `flutter_local_notifications` は linux では Dart 実装 (dbus) で、
    native plugin を含まない
  - よって `depends=('gtk3' 'libsecret')`。Secret Service の実装
    (gnome-keyring 等) は利用者側の選択なので `optdepends` に
    `org.freedesktop.secrets` を置いた
- [x] 落とし穴 #1–7 の確認
  - #1: `pip install` の動的取得は無い。pub の取得は lock file の hash pin 付き (上記)
  - #4: 環境依存の source 分岐は無い
  - #6: prebuilt の Flutter engine (`libflutter_linux_gtk.so`) を同梱するため
    `options=('!strip' '!debug')` を指定
  - その他は非該当 (prebuilt bundle の Python 無し / 7z 無し / 自前 tarball 無し)
- [x] `prepare()` は無し (patch 無し)
- [x] `*.install` (post_install 等) は追加していない
- [x] `arch=('x86_64')` に限定 ([nekono] は `repo/x86_64/` のみ配信)
- [x] `pkgver` は literal (`0.1.1`)。`$` 展開を含まないので upstream 検知と比較可能
- [x] secret 混入なし。`.git` / download cache を package に含めない

## 依存方針 (自家 PKGBUILD の判断)

Flutter SDK を `makedepends` に入れない理由: `flutter` は Arch 公式 repo に
無く AUR のみ (2026-12-21 に archlinux.org の package 検索で確認)。
AUR-only 依存の新規導入は避けるため、公式 SDK tarball を `source` に
同梱して sha256 で固定する方式にした。公式 `dart` (extra、3.14.1) は
版が `pubspec.lock` の要求 (`>=3.14.3`) に届かず、そもそも Flutter app の
build には Dart 単体でなく Flutter SDK が要る。

bundle の配置は `/usr/lib/noticord-client/` に一式を置き、
`/usr/bin/noticord_client` をそこへの symlink にする (upstream の
`.desktop` の `Exec=noticord_client %u` に合わせる)。`.desktop` は
upstream の `client/linux/work.chromoly.noticord.desktop` をそのまま
`/usr/share/applications/` に配置する。

`license=('custom')` の根拠: upstream repo に LICENSE ファイルが無く、
README にも license の記載が無いため、推測で SPDX 名を書かない。
upstream への LICENSE 追加が望ましい (次回 bump 時の確認点に入れた)。

## 懸念・未検証 (build 前)

- 初回 `build_run` (2026-12-22、PR #974 の merge 後) は失敗した。
  download と checksum 検証、source の展開までは通ったが、`build()` の
  最初で flutter tool が `$HOME/.config/flutter` を作ろうとして失敗した
  (builder の HOME が read-only。`Error: Flutter failed to create a
  directory at "/home/agent/.config/flutter". The file system is
  read-only.`)。対策として `build()` / `check()` で
  `HOME="$srcdir/.home"` を export するよう PKGBUILD を直した
  (この修正の PR で対応)。pkgver / pkgrel は変えていない
  (まだ build・配信が済んでいない版のため)
- 修正後の `build_run` で確認する項目:
  - flutter tool の artifact 取得 (engine / pub) が builder の egress で通るか
  - clang 23 と runner の `-Werror` で build が通るか
  - `check()` の `flutter test` が headless 環境で通るか
    (upstream の client test は CI で回っていない)
  - `/usr/bin/noticord_client` の symlink 経由起動で `flutter_assets` を
    解決できるか
- builder の egress 経由の大きな download (Flutter SDK 1.4 GiB) が
  `pkg_verifysource` で1回切れた (上記)。`build_run` でも同じ download が
  走るため、切れた場合は再実行が要る。download が完了すれば makepkg の
  cache が `pkgs/noticord-client/` に残り、次回以降は再取得しない
- upstream に Linux 用の icon asset が無いため、`.desktop` の
  `Icon=work.chromoly.noticord` に対応する icon は package に含まれない
  (動作でなく見た目の問題)
- `nvchecker.toml` の `[noticord-client]` section と README の
  「配布パッケージ」への行は、この PR に含めた。broker では編集できない
  ファイルのため、user の明示指示による手動経路で配線した。
  section は github source + `use_latest_release` + `prefix = "v"`
  (purrmit 等の自家 package と同形式) で、`prefix` を除いた文字列が
  `pkgver` と同じ形式 (X.Y.Z) になる。upstream の最新 release が
  進めば、差分は check-upstream が通常の bump として検知する

## 更新履歴

| 日付 | release | review した PKGBUILD repo SHA | upstream tag commit | findings |
|---|---|---|---|---|
| 2026-12-21 | 0.1.1-1 | (#974) | `70807854` (tag `v0.1.1`) | 受入 (自家 PKGBUILD 新規作成) |
| 2026-12-22 | 0.1.1-1 | (修正 PR) | `70807854` (tag `v0.1.1`) | 初回 build_run が HOME read-only で失敗したため、`build()` / `check()` で HOME を srcdir 内へ向けた |

### 次回 bump 時の確認点

- tag は repo 全体 (server 含む) に打たれる。`client/` に変更が無い tag では
  追従せず、client の変更を含む release で `pkgver` を上げる
- `source` の tag と sha256 を再実測する。nvchecker は
  `use_latest_release` + `prefix = "v"` で追従する (配線済み)
- Flutter SDK の版が upstream CI の pin と `client/.metadata` の revision に
  合っているか。SDK を上げる場合は公式 manifest から sha256 を取り直す
- `pubspec.yaml` / `pubspec.lock` の依存追加で native plugin が増えたら
  `depends` を見直す (link する .so の追加)
- upstream に LICENSE が追加されたら `license=` と `package()` の
  license 配置を更新する
