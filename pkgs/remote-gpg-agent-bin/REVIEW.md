# remote-gpg-agent-bin review

## 状態

**review 済み、approve** (2026-12-25、初回 review、0.4.0-1)

AUR に `remote-gpg-agent` / `remote-gpg-agent-bin` は存在しない (2026-12-25 に AUR RPC
search で 0 件を確認)。Arch 公式 repo (core / extra / multilib) にも無い。
nananek 自身の upstream (remote-gpg-agent) が GitHub Pages で配布する Linux 向け
`.deb` を取得して `/opt/remote-gpg-agent` に展開するだけの自家 -bin PKGBUILD
(AUR fork ではない)。

## 用途

`remote-gpg-agent` の Linux デスクトップ承認クライアント (Compose Multiplatform)。
PWA と同じく、サーバから届いた署名要求を一覧・詳細で確認して承認する。サーバ URL
設定、端末登録 (`#device=<base64url(SPKI)>` をブラウザで開き戻りコードを貼る)、
承認待ち一覧、要求詳細、鍵一覧、設定の1画面構成。認証情報 (StoredDevice) は
Secret Service の1項目 (`service=work.chromoly.rga`, `account=device-store/v1`) に
保存し、秘密でない設定だけ `~/.config/remote-gpg-agent/linux.json` に置く。
server / CLI (`rga`) / PWA はこの package に含めない。

## Source

- AUR: **なし**
- Upstream: https://github.com/nananek/remote-gpg-agent
  - 主開発者 nananek (= 自家 upstream)、MIT License (`LICENSE`)
  - release `v0.4.0` (2026-12-24 公開、draft / prerelease ではない)
  - tag commit: `50d1da01b72ee73cfd96c08204078081951ad61b` (lightweight tag)
- 配布索引: `https://nananek.github.io/remote-gpg-agent/dist/latest.json`
  (version / file / sha256 / url を公開)
- 配布物: `https://nananek.github.io/remote-gpg-agent/dist/remote-gpg-agent_0.4.0-1_amd64.deb`
  - サイズ: 66,740,304 bytes
  - sha256 (実測): `e0096838b8fde47d3f2278009a737d9fe7a3e7b7eb0aa9f1b07c864134a1ccec`
    — `latest.json` の `sha256` と完全一致
  - `.deb` 自体に GPG 署名は無い (完全性は `latest.json` の sha256 と Pages の HTTPS で担保)

## 検証結果

- [x] 取得元の正当性
  - `.deb` は upstream 本人 (nananek) の GitHub Pages
    (`nananek.github.io/remote-gpg-agent/dist/`) で、リポジトリの公式配布経路
    (`docs/linux.md`「配布」に URL と書かれている)
  - typosquat / domain spoof の対象外
- [x] `sha256sums` 独立検証 (2026-12-25)
  - `.deb` を直接 download して実測: `e0096838...ccec`
  - `latest.json` の version `0.4.0` / file `remote-gpg-agent_0.4.0-1_amd64.deb` /
    sha256 が実物と一致
- [x] `.deb` の中身を実物で確認 (2026-12-25)
  - ar アーカイブ。`control.tar.zst` + `data.tar.zst` + `debian-binary`
  - control: `Package: remote-gpg-agent` / `Version: 0.4.0-1` /
    `Architecture: amd64` / `Installed-Size: 140882` /
    Depends: libasound2t64, libbrotli1, libbz2-1.0, libc6, libexpat1, libfontconfig1,
    libfreetype6, libgcc-s1, libgl1, libglvnd0, libglx0, libpng16-16t64, libstdc++6,
    libx11-6, libxau6, libxcb1, libxdmcp6, libxext6, libxi6, libxrender1, libxtst6,
    xdg-utils, zlib1g
  - maintainer スクリプトは preinst / prerm / postinst / postrm の4本。中身は
    `xdg-desktop-menu install|uninstall /opt/remote-gpg-agent/lib/remote-gpg-agent-remote-gpg-agent.desktop`
    だけで、ファイル操作・ネットワーク・secret の扱いは無い
  - data.tar.zst は 196 entry。`/opt/remote-gpg-agent/` 配下に次を置くだけ:
    - `bin/remote-gpg-agent` (ELF x86-64 ランチャ、32 KB)
    - `lib/libapplauncher.so` (1.5 MB)、`lib/remote-gpg-agent.png` (184 KB)
    - `lib/remote-gpg-agent-remote-gpg-agent.desktop`
    - `lib/app/` (60 MB): jar 群 + `libskiko-linux-x64.so` (+`.sha256`) +
      `remote-gpg-agent.cfg` (mainclass `work.chromoly.rga.desktop.MainKt`、
      `-Djpackage.app-version=0.4.0`)
    - `lib/runtime/` (76 MB): 同梱 JBR (conf / lib / legal)
    - `share/doc/copyright` (License: Unknown 表記)
  - インストール後に実行する install script・動的取得・secret は含まれない
- [x] runtime 依存の根拠 (同梱 ELF 27 本の DT_NEEDED を実物で確認)
  - 外部 NEEDED の和集合: `libGL.so.1` / `libX11.so.6` / `libXext.so.6` /
    `libXi.so.6` / `libXrender.so.1` / `libXtst.so.6` / `libasound.so.2` /
    `libfontconfig.so.1` / `libstdc++.so.6` / libc, libm, libdl, libpthread, librt,
    `ld-linux-x86-64.so.2`
  - それ以外 (`libawt*`, `libjava`, `libjvm`, `libnet`, `libfreetype`) は
    `lib/runtime/lib/` に同梱
  - 対応 Arch package: `alsa-lib` `fontconfig` `gcc-libs` `glibc` `libglvnd`
    `libx11` `libxext` `libxi` `libxrender` `libxtst`。macOS/Darwin 側の依存や
    GTK は不要 (deb の Depends のうち libbrotli1 / libbz2 / libexpat1 / libpng /
    libxau / libxcb / libxdmcp / zlib は上記 Arch package の推移依存)
  - `xdg-utils` は端末登録フローのブラウザ起動 (`xdg-open`) に使う (deb の Depends と
    同じ扱い)
  - 要求 GLIBC の最大は `2.17` (`lib/app/libskiko-linux-x64.so`)、他は 2.4 程度。
    Arch の glibc で問題ない
- [x] release notes (v0.4.0): 初の Linux デスクトップ版 (Compose Multiplatform の
  承認 UI、端末登録フロー、Secret Service 保管) を Linux 向け `.deb` として追加
- [x] 落とし穴の確認
  - #1: 動的取得は無い (取得は source のみ。postinst 等は xdg-desktop-menu だけ)
  - #4: 環境依存の source 分岐は無い
  - #6: 同梱 JBR / skiko の `.so` を strip しないよう
    `options=('!strip' '!debug')` を指定
  - その他は非該当
- [x] `build()` / `prepare()` は無し (ビルドしない)。`package()` は `.deb` を
  `bsdtar` で2段展開して配置するだけ
- [x] `*.install` (post_install 等) は追加していない (`xdg-desktop-menu` の代わりに
  `.desktop` を `/usr/share/applications` へ置く)
- [x] `arch=('x86_64')` に限定 (配布 `.deb` は amd64 のみ、`[nekono]` は
  `repo/x86_64/` のみ配信)
- [x] `pkgver` は literal (`0.4.0`)
- [x] secret 混入なし
- [x] ライセンス表記: オリジナルコードは MIT (`LICENSE`)。同梱物として JBR
  (GPL-2.0-only WITH Classpath-exception-2.0、`lib/runtime/legal/` に全文)、
  skiko / okhttp / kotlinx / Compose など (Apache-2.0 等) が含まれるため
  `license=('MIT' 'Apache-2.0' 'GPL-2.0-only WITH Classpath-exception-2.0')`。
  OpenPGP.js (LGPL-3.0-or-later) は server 側の `web/dist` にバンドルされるもので
  この package には含まれない

## 依存方針・配置方針 (自家 PKGBUILD の判断)

- `.deb` をそのまま展開し、`/opt/remote-gpg-agent/` を deb と同一のレイアウトで置く。
  `noextract` に `.deb` を入れ、`package()` で `bsdtar` により
  `data.tar.zst` → `$pkgdir` の2段展開を行う (makepkg に `.deb` の自動展開は期待しない)
- `.desktop` は deb の `postinst` が `xdg-desktop-menu` で入れていたものを
  `/usr/share/applications/remote-gpg-agent.desktop` に置いて置き換える。
  deb の `.desktop` は `Exec=/opt/remote-gpg-agent/bin/remote-gpg-agent`、
  `Icon=/opt/remote-gpg-agent/lib/remote-gpg-agent.png` の絶対パス指定なので
  そのまま使える
- `/usr/bin/remote-gpg-agent` は `/opt/remote-gpg-agent/bin/remote-gpg-agent` への
  symlink を追加する (deb には無いが、端末から起動しやすくするため)
- `provides=('remote-gpg-agent')` / `conflicts=('remote-gpg-agent')`
  (同名 package との重複を防ぐ)
- `options=('!strip' '!debug')`: 同梱 JBR と skiko の `.so` を削らないため

## 懸念・未検証 (build 前)

- upstream の `docs/linux.md` 自体が、GUI の実画面確認はデスクトップ環境の無い検証
  VM では未実施と書いている (Compose のコンパイル・画面コードのテストまで)。
  実機での表示・操作は利用者側で確認する
- broker 経路では merge 前の test build は行わない。`pkg_verifysource` で sha256 を
  確認するところまでが merge 前の検証で、package の中身の最終確認は merge 後の
  `build_run` と `build_verify` で行う

## 更新履歴

| 日付 | release | review した PKGBUILD repo SHA | upstream tag commit | findings |
|---|---|---|---|---|
| 2026-12-25 | 0.4.0-1 | (this PR) | `50d1da0` (v0.4.0) | 初回 add。Linux デスクトップ版 `.deb` を展開する -bin。AUR / Arch 公式に無い。sha256 は実測と latest.json が一致。NEEDED から depends 11 本、GLIBC 最大 2.17 |
| 2026-12-25 | 0.4.0-2 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): fontconfig 2.18.4-1 → 2:2.18.4-1 |

### 次回 bump 時の確認点

- `latest.json` の version / file / sha256 を確認し、`.deb` を download して sha256 を
  再実測する。nvchecker は GitHub release の `use_latest_release` + `prefix = "v"` で
  追従する
- `.deb` の data.tar.zst の構成変化 (同梱物の追加、`.desktop` の Exec/Icon 変更、
  `lib/runtime` の有無) を `tar -tf` で確認し、`depends` を見直す
- deb の `Depends` と同梱 ELF の NEEDED を突き合わせ、新しい soname が増えた場合は
  Arch package に読み替えて追加する
- maintainer スクリプト (preinst / postinst / prerm / postrm) の内容が変わったら、
  xdg-desktop-menu だけか確認する
