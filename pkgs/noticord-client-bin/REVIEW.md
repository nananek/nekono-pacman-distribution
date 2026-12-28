# noticord-client-bin review

## 状態

**review 済み、approve** (2026-12-28、0.3.1 へ bump)

AUR に `noticord` / `noticord-client` / `noticord-client-bin` は存在しない
(旧 `noticord-client` 作成時の 2026-12-21 時点の確認)。Arch 公式 repo にも無い。
nananek 自身の upstream (noticord) が GitHub Pages で配布する Linux 向け
公式 prebuilt bundle を取得して配置するだけの自家 -bin PKGBUILD
(AUR fork ではない)。

旧 package `noticord-client` (0.1.1-1、ソースビルド) は、builder の
egress が `pub.dev` を 403 で拒否するため `flutter pub get` が通らず
ビルドできないことが 2026-12-22 に確認された。そのため配布 bundle を
使う本 package へ置き換える。`provides=('noticord-client')` と
`conflicts=('noticord-client')` で、旧 package からの移行を示す。
旧 package の撤廃は別 commit (retire) で行う。

## 用途

noticord (Discord 互換の通知・認可基盤) の Linux デスクトップ client。
接続先サーバーはユーザーが入力し、認証はブラウザリダイレクトで行う。
デバイストークン等の資格情報は `flutter_secure_storage` 経由で
Secret Service (libsecret) に保存し、平文ファイルには置かない。

server 本体 (Go 実装) は Docker イメージで配布されており、この package
には含めない。package が入れるのは client の bundle と `.desktop`
ファイルだけである。

## Source

- AUR: **なし**
- Upstream: https://github.com/nananek/noticord
  - 主開発者 nananek (= 自家 upstream)
  - release `v0.3.1` (2026-12-28 JST 公開、draft / prerelease ではない)
  - tag commit: `54275b944dcf6febeff542d19d9aba9e0a3cb3be` (lightweight tag)
  - Issue #1006 に対応 (nvchecker 検知の 0.3.1 が最新版。
    0.2.0 からの間にある 0.3.0 とまとめて 0.3.1 に集約)
- distfile 1: 公式 Linux 配布 tarball
  (`https://nananek.github.io/noticord/dist/noticord-client-linux-x64-0.3.1.tar.gz`。
  同 directory の索引 `latest.json` が version / file / sha256 / url を
  公開しており、取得元の正当性はこの索引と実測の一致で担保する)
- distfile 2: `.desktop` ファイル
  (`raw.githubusercontent.com/nananek/noticord/v0.3.1/client/linux/work.chromoly.noticord.desktop`。
  配布 tarball には `.desktop` と icon が含まれないため、upstream の
  tag 付き file を sha256 で pin して取得する。旧 `noticord-client` が
  tag archive から配置していたものと同一 file)

## 検証結果

- [x] 取得元の正当性
  - tarball は upstream 本人 (nananek) の GitHub Pages
    (`nananek.github.io/noticord/dist/`) で、リポジトリの公式配布経路
  - typosquat / domain spoof の対象外
- [x] `sha256sums` 独立検証 (2026-12-28、0.3.1 で再検証)
  - tarball を直接 download して実測:
    `c45bc83ead7d49264e92cd0707b99fac40076202f29ed277fa4c7e659240607a`
  - `latest.json` の `sha256` と完全一致。`latest.json` の
    version `0.3.1` / file `noticord-client-linux-x64-0.3.1.tar.gz` /
    url も実物と一致
  - `.desktop` を tag `v0.3.1` から直接取得して実測:
    `c916d93beb09d7c2c20a8f92a4d813578ad39bc663766d65c6d122479d1cf415`
    (0.1.13 / 0.1.14 / 0.1.15 / 0.2.0 / 0.3.1 で変更なし)
- [x] tarball の中身を実物で確認 (2026-12-28、0.3.1 で再確認)
  - 構成は Flutter Linux bundle そのまま: `noticord_client`
    (ELF x86-64)、`data/` (`icudtl.dat`、`flutter_assets/`)、
    `lib/` (plugin は `app_links` / `flutter_secure_storage` /
    `url_launcher` の 3 本 + `libflutter_linux_gtk.so` + `libdartjni.so` +
    `libapp.so`)。tar entry は dir 込み 31 件で、0.1.15 の記録と一致
    (旧 tarball は `dist/` から削除済みで 404 のため、新旧の実物比較は
    できない。REVIEW の既存記録との照合で確認)
  - 新規の依存は無い。NEEDED の和集合は gtk3 / libsecret の依存一式
    (libgtk-3, libgdk-3, libpango*, libcairo*, libatk, libharfbuzz,
    libepoxy, libwayland-*, libfontconfig, libglib 系) と libjvm.so
    (libdartjni) のみ。要求 GLIBC の最大は `2.38`
    (`libflutter_secure_storage_linux_plugin.so`。`noticord_client` と
    `libdartjni.so` は `2.34`、`libflutter_linux_gtk.so` は `2.17`)。
    0.1.15 の記録から変化なし。Arch の glibc で問題ない
  - install script、動的取得を行う file、secret は含まれない
  - `data/flutter_assets/version.json` の実体値は broker tool の制約
    (scratch 上の抽出 file を読む tool が無い) で未確認。bundle の
    sha256 / 索引 / plugin 構成の一致で担保する
- [x] `package()` に curl / wget / exec / eval / pipe-to-shell は無い。
  取得は `source` の sha256 pin 済み 2 file だけで、build はしない
- [x] runtime 依存の根拠 (実物の ELF の DT_NEEDED で裏取り)
  - `noticord_client` と plugin 群は `libgtk-3.so.0` を要求する
    (gtk3 の依存一式で満たされる)
  - `libflutter_secure_storage_linux_plugin.so` は
    `libsecret-1.so.0` を要求する
  - よって `depends=('gtk3' 'libsecret')` (0.1.12 から変更なし)。
    Secret Service の実装 (gnome-keyring 等) は利用者側の選択なので
    `optdepends` に `org.freedesktop.secrets` を置いた
- [x] release notes (v0.3.0 + v0.3.1 を 1 本に集約)
  - v0.3.0 (#78): メールボックス式 UI と未読・未対応管理の追加
  - v0.3.1 (#79): メールボックスの既読/未読/削除・一括削除・高さ調整と SQL 高速化
  - client (Dart) と server (Go) の変更のみで、`client/linux/` は不変
    (`.desktop` の sha256 も一致)。install script や build 手順の変更は無い
- [x] 落とし穴の確認
  - #1: 動的取得は無い (取得は source のみ)
  - #4: 環境依存の source 分岐は無い
  - #6: prebuilt の Flutter engine (`libflutter_linux_gtk.so`) を
    同梱するため `options=('!strip' '!debug')` を指定
  - その他は非該当
- [x] `prepare()` / `build()` は無し (patch 無し、ビルドしない)
- [x] `*.install` (post_install 等) は追加していない
- [x] `arch=('x86_64')` に限定 ([nekono] は `repo/x86_64/` のみ配信、
  配布 tarball も linux-x64 のみ)
- [x] `pkgver` は literal (`0.2.0`)
- [x] secret 混入なし

## 依存方針・配置方針 (自家 PKGBUILD の判断)

bundle の配置は旧 `noticord-client` の設計を引き継ぐ。
`/usr/lib/noticord-client/` に一式を置き、`/usr/bin/noticord_client`
をそこへの symlink にする (upstream の `.desktop` の
`Exec=noticord_client %u` に合わせる)。あわせて package 名と同名の
`/usr/bin/noticord-client` symlink も置く。`.desktop` は
`/usr/share/applications/work.chromoly.noticord.desktop` に配置する。

`license=('custom')` の根拠: upstream repo に LICENSE ファイルが無く、
README にも license の記載が無いため、推測で SPDX 名を書かない
(旧 package と同じ判断)。

icon について: upstream に Linux 用の icon asset が無く、配布 tarball
にも含まれないため、`.desktop` の `Icon=work.chromoly.noticord` に
対応する icon は package に含まれない (旧 package と同じ。動作でなく
見た目の問題)。

置き換えの影響: `noticord-client` を install 済みの client では、
本 package が `conflicts` により旧 package と置き換わる。配置先
(`/usr/lib/noticord-client/`、`/usr/bin/noticord_client`、
`.desktop`) は旧 package と同一に揃えてあるため、移行でパスは変わらない。

## 懸念・未検証 (build 前)

- broker 経路では merge 前の test build は行わない。`pkg_verifysource`
  で sha256 を確認するところまでが merge 前の検証で、package の中身の
  最終確認は merge 後の `build_run` と `build_verify` で行う
- インストール済み環境での実機確認 (起動と通知の動作) は未実施

## 更新履歴

| 日付 | release | review した PKGBUILD repo SHA | upstream tag commit | findings |
|---|---|---|---|---|
| 2026-12-22 | 0.1.9-1 | (this PR) | `v0.1.9` | 受入 (自家 -bin PKGBUILD 新規作成。旧 noticord-client を置き換え) |
| 2026-12-22 | 0.1.12-1 | (this PR) | `v0.1.12` | 受入 (pkgver と tarball の sha256 のみの機械的更新。.desktop の sha256・構成・依存に変更なし) |
| 2026-12-25 | 0.1.15-1 | (this PR) | `215a9da` (v0.1.15) | 受入 (0.1.13 / 0.1.14 を飛ばして最新 0.1.15 に集約。#989 を Closes。pkgver と tarball の sha256 のみの更新。.desktop の sha256・構成・plugin・依存に変更なし。GLIBC 要求が 2.34 → 2.38) |
| 2026-12-26 | 0.2.0-1 | (this PR) | `7e21be2` (v0.2.0) | 受入 (pkgver と tarball の sha256 のみの機械的更新。#997 を Closes。.desktop の sha256・構成・plugin・依存に変更なし。GLIBC 最大 2.38 のまま) |
| 2026-12-28 | 0.3.1-1 | (this PR) | `54275b9` (v0.3.1) | 受入 (pkgver と tarball の sha256 のみの機械的更新。0.3.0 を飛ばして 0.3.1 に集約し #1006 を Closes。.desktop の sha256・構成・plugin・依存に変更なし。GLIBC 最大 2.38 のまま) |

### 次回 bump 時の確認点

- `latest.json` の version / file / sha256 を確認し、tarball を
  download して sha256 を再実測する。nvchecker は GitHub release の
  `use_latest_release` + `prefix = "v"` で追従する (section は
  `[noticord-client-bin]` へ付け替え済みの前提)
- tarball の構成 (bundle の file 追加・削除) と plugin の追加が
  あれば `depends` を見直す (link する .so の追加)
- `.desktop` の取得元 tag と sha256 を追従させる
- upstream に LICENSE が追加されたら `license=` を更新する
