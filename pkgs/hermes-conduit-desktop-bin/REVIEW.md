# hermes-conduit-desktop-bin review

## 状態

**review 済み、approve** (2026-12-01 / 1.1.5-1)

AUR には存在しない自家 package (`aur.archlinux.org` の RPC で
`hermes-conduit-desktop-bin` / `hermes-conduit-desktop` / `conduit-desktop-bin`
/ `conduit-desktop` のいずれも 0 件、`hermes-conduit` の search も 0 件)。
upstream は `kaishi00/hermes-conduit-desktop`。iOS 版 Hermes Conduit
(`kaishi00/hermes-conduit`) と同じ作者で、同じ Hermes dashboard につなぐ
Electron + React のデスクトップクライアント。

**cogwheel0/conduit とは別プロジェクト。** あちらは Open WebUI クライアントで、
こちらは Hermes Agent 専用。名前が衝突するので package 名は upstream の repo 名
`hermes-conduit-desktop` に `-bin` を付けた。

## Source

- Upstream: https://github.com/kaishi00/hermes-conduit-desktop
  - license: MIT (`LICENSE` を tag から取得して同梱)
  - release: `v1.1.5` (2026-11-30T10:50:51Z、author `github-actions[bot]`)
  - tag commit: `f30a888f0ce5fb4039ccecca66083b9db6566732`
    - GitHub の verification は `verified: true` / `reason: valid`。
      payload の author は `Eric <github@milim.dev>`、committer は `GitHub
      <noreply@github.com>` (= web UI / CI 経由の署名済み commit)
- source:
  - `https://github.com/kaishi00/hermes-conduit-desktop/releases/download/v1.1.5/Conduit-linux-x86_64.AppImage`
  - `https://raw.githubusercontent.com/kaishi00/hermes-conduit-desktop/v1.1.5/LICENSE`
- sha256:
  - AppImage: `858921f57b6dccad07652eb3c5f0d303621a037c1333d2a65853622272c7a669`
    (134306633 bytes)
  - LICENSE: `48a9a6ace29d1d33ff99e09054c24ab5bf6cabf6cab4828df1d85333012edf94`
    (1.1.3 / 1.1.4 と同一。LICENSE の中身は変わっていない)

## 検証結果 (1.1.5)

- [x] source URL は upstream 公式 repo (`kaishi00/hermes-conduit-desktop`) の
      GitHub Release asset。domain / owner の変更なし。typosquat / mirror spoof なし
- [x] AppImage の sha256 が release API の asset digest と一致
      (`sha256:858921f5...`)。`fetch` で取得した生バイトの独立実測
      (134306633 bytes) および `makepkg --verifysource` の両方で一致
      (2026-12-01、rc=0、stale cache の reuse hint 無し)
- [x] asset の uploader は `github-actions[bot]`。release は CI workflow が tag から
      作る draft を人間が publish する運用 (`electron-builder.yml` の
      `releaseType: draft`)。tag commit は GPG verified
- [x] LICENSE は tag `v1.1.5` の `LICENSE`。sha256 で pin (1.1.4 と同一 digest =
      ファイル内容に変更なし)
- [x] 差分は 122 commit / 285 file だが、**Linux の packaging に関わる差分はゼロ**:
  - `electron-builder.yml` の `linux:` 節は 1.1.4 と完全に同一
    (`target: [AppImage]` / `artifactName: Conduit-linux-${arch}.${ext}` /
    `category: Utility` / `syncDesktopName: true`)
  - `appId: dev.conduit.desktop`、`package.json` の `desktopName: dev.conduit`、
    `asarUnpack: []`、`extraResources` (`['tray*.png', 'app-icon-*.png']`) も不変。
    `package()` が使う icon path (`usr/share/icons/hicolor/1024x1024/apps/
    conduit-desktop.png`) と desktop entry 名 (`dev.conduit.desktop`) は有効なまま
  - 1.1.5 で `electron-builder.yml` に入った差分は mac 側のみ
    (`mac.icon: build/Conduit.icon` / Icon Composer 対応 / `extendInfo` への
    `NSLocalNetworkUsageDescription`)。`resources/app-icon-dark-mac.png` が消え、
    `build/Conduit.icon/` が加わったが、linux の `extraResources` の filter
    (`app-icon-*.png`) と Linux 実行時の icon 名 (`app-icon-<choice>.png`) は不変
  - `package.json` の `dependencies` は不変 (`electron-updater` 6.8.11 /
    `qrcode` 1.5.4 / `ws` 8.22.1)。`devDependencies` の差分は描画用の追加のみ
    (`katex` / `rehype-katex` / `remark-math`)。`electron` 44.10.1 /
    `electron-builder` 26.18.1 / `electron-vite` 6.0.0 は据え置き
  - `scripts` に install / postinstall / prepare / 動的 fetch の新規追加なし
    (新しい `scripts/sync-hermes-preview-act.sh` は開発用で、package 時には走らない)
- [x] `src/shared/updates.ts` の `updatesOff()` は不変
      (`platform === 'linux' && !appImage` → `'linux-package'`)。
      `src/main/updates.ts` も `appImage: Boolean(process.env.APPIMAGE)` を渡す形のまま。
      wrapper が `APPIMAGE` を立てない設計は 1.1.5 でも有効
  - 補足: 新規の `src/main/graphics.ts` の `restartApp()` は `process.env.APPIMAGE`
    があればそれを relaunch する。この package では未設定なので
    `app.relaunch()` の既定 (実行中の `/opt/conduit-desktop/conduit-desktop`) になり、
    GPU ループ時の自動再起動も問題なく動く
- [x] `prepare()` / `package()` / `depends` / `optdepends` / `options` は 1.1.4 から
      1 行も変えていない (PKGBUILD の差分は `pkgver` と AppImage sha256 の 2 行のみ)
- [x] `makepkg --verifysource` が rc=0 で成功 (2026-12-01)。
      `Conduit-1.1.5-...AppImage` / LICENSE とも新規取得して Passed
- [ ] **未実施**: 1.1.5 の payload 展開と `DT_NEEDED` の再取得。この phase には
      squashfs (AppImage) を展開するツールが無い (`archive_list` /
      `archive_extract` は tar 前提で失敗する)。判断材料は
      「`electron-builder.yml` の linux 節が 1.1.4 と完全一致」
      「`package.json` の `dependencies` と `electron` の version が不変」
      「`asarUnpack` が空のまま」で、AppImage の中身の構成 (icon path /
      desktop file 名 / `chrome-sandbox` の有無 / native 依存) はこれらから
      決まるため、変化していないと判断した。
      実物の確認は build 時の `makepkg` と install 検証で行う

### 1.1.3 時に確認済みの内容 (1.1.4 / 1.1.5 でも構成が同じと判断している根拠)

- [x] AppImage は type 2 (ELF + squashfs)。payload を展開して実物を列挙
  - `conduit-desktop` (Electron 本体、228 MB)
  - `resources/app.asar` / `resources/app.asar.unpacked`
  - `chrome-sandbox` (mode 0777)、`libffmpeg.so`、`libvk_swiftshader.so`
  - `usr/share/icons/hicolor/1024x1024/apps/conduit-desktop.png`
  - `dev.conduit.desktop` (upstream の AppImage 用 entry、`Exec=AppRun --no-sandbox %U`)
  - install script / postinst / 外部 fetch は無し
- [x] mode normalize: AppImage の squashfs は 0666 / 0777 を持つため、
      ディレクトリ 0755 / 実行ファイル 0755 / それ以外 0644 に揃える
  - 展開ルートが 0700 のままだと一般ユーザーが実行できないので、この処理は必須
- [x] `chrome-sandbox` は **setuid にしない** (0755 のまま)
  - Arch は unprivileged user namespace が有効なので、Electron は namespace
    sandbox で動く。実際に `--type=renderer` の argv に `--enable-sandbox` が
    付くことを確認した
  - root 所有の setuid binary を pacman 管理外の `/opt` に増やさない
- [x] `depends` は実行ファイルの `DT_NEEDED` から確認
  - `alsa-lib` (libasound.so.2)
  - `gtk3` (libgtk-3.so.0。closure で glib2 / cairo / pango / at-spi2-core /
    libx11 / libxcb / libxcomposite / libxdamage / libxext / libxfixes /
    libxrandr / libxkbcommon / libcups / dbus / systemd-libs が入る)
  - `libsecret` (`libsecret-1.so.0` を dlopen。safeStorage の Secret Service
    保存に必要。無いと資格情報がその起動中しか保持されない)
  - `mesa` (libgbm.so.1)
  - `nss` (libnss3.so / libnspr4.so / libsmime3.so)
- [x] `options=(!strip !debug)` — upstream で strip 済みの Electron binary を
      makepkg に再 strip / debug 生成させない
- [x] `makepkg -f --nodeps` が成功 (2026-11-28、bwsandbox 内)。圧縮 120 MiB /
      展開後 325 MiB
- [x] 展開ツリーを Sway (Wayland) で起動し、native Wayland
      (`--ozone-platform=wayland`) と renderer sandbox を確認
  - `vaCreateContext failed` は VA-API の解像度非対応による warning で、動作に影響なし

## 意図的な設計

| 項目 | 内容 | 理由 |
|---|---|---|
| 配置 | `/opt/conduit-desktop/` + `/usr/bin/conduit-desktop` wrapper | upstream は AppImage しか配布しない。pacman 管理下に置くには展開が必要 |
| `APPIMAGE` を立てない | wrapper は `APPDIR` と `LD_LIBRARY_PATH` だけ組む | `APPIMAGE` があると electron-updater が有効になり、root 所有の `/opt` を書き換えようとして失敗する。無ければ upstream が `linux-package` と判定して自動更新を止める (`src/shared/updates.ts` の `updatesOff`) |
| 更新 | PKGBUILD の `pkgver` で行う | 上記のとおり self-update は無効。`nvchecker.toml` で upstream release を監視する |
| setuid なし | `chrome-sandbox` は 0755 | user namespace sandbox で足りる。setuid binary を増やさない |
| arch | `x86_64` のみ | `[nekono]` は `repo/x86_64/` のみ配信。upstream は arm64 AppImage も出すが、この repo の対象外 |
| desktop entry | `dev.conduit.desktop` / `StartupWMClass=dev.conduit` | upstream の app id に合わせる。`conduit://` の handler もこの entry |
| package 名 | `hermes-conduit-desktop-bin` | AUR に無い。`cogwheel0/conduit` (Open WebUI クライアント) と区別する |

## リスク

- upstream の desktop repo は 2026-11-17 作成、v1.0.0 が 2026-11-23 と新しい。
  iPhone 版は以前から運用されているが、デスクトップ版の履歴は浅い。bump の
  たびに release notes と payload の差分を確認する
- prebuilt Electron bundle を信頼する形なので、依存の追加・`app.asar` の
  内容変化は bump 時に確認する
- 1.1.4 / 1.1.5 では payload の実物展開ができていない (上記「未実施」)。
  `app.asar` の中身は release ごとに変わるので、install 検証での起動確認を
  省略しない
- 1.1.5 は機能追加が大きい (shared browser / graphics 設定 / vendored
  `hermes-preview-act` / `thinking-orbs`)。`asarUnpack` が空のままで同梱物は
  すべて `app.asar` 内に閉じているが、install 検証では新機能の起動も一度見る
- 資格情報は `~/.config/Conduit/connection.json` に safeStorage の暗号文で入り、
  鍵は Secret Service (この環境では `pass-secret-broker`) が持つ。package 側で
  平文を扱うことはない

## 結論

**approve** — build host で `makepkg -s --sign --key 483D...` 可。
upstream の AppImage を展開して `/opt` に置き、wrapper から起動する。
self-update は upstream 側で無効になり、更新は `nvchecker` → pkgver bump で行う。
1.1.5 は Linux の packaging 設定 (electron-builder.yml の linux 節)、`appId` /
`desktopName`、`dependencies`、`electron` の version がいずれも 1.1.4 と同一のため、
pkgver と checksum の更新のみで足りる。

## 更新履歴

| 日付 | release | review した PKGBUILD repo SHA | upstream tag commit | findings |
|---|---|---|---|---|
| 2026-11-28 | 1.1.3-1 | (this PR) | `fa4fc673c088b73e0c8cd3f391b2524636a3ed47` (v1.1.3) | 初回 add。AUR 不在。release asset digest と独立実測の sha256 が一致、tag commit は GPG verified。AppImage を展開して `/opt` + wrapper、`APPIMAGE` を立てず self-update を止める。`chrome-sandbox` は setuid にしない。depends は `DT_NEEDED` と dlopen (`libsecret-1.so.0`) から決定。 |
| 2026-11-28 | 1.1.3-1 (build fix) | (this PR) | — (pkgver / pkgrel 不変) | source の download cache が `git status` を汚し、build host の post-build gate が publish を拒否した。`LICENSE` を `hermes-conduit-desktop-bin-LICENSE.txt` に rename し (`.gitignore` の `pkgs/*/*.txt` で無視)、`.gitignore` に `pkgs/*/*.AppImage` を追加。成果物の中身は変わらない。 |
| 2026-11-29 | 1.1.4-1 | (this PR) | `84644063d2978f76ac46dc26907a15763de1007d` (v1.1.4) | pkgver bump のみ。差分 29 commit / 98 file だが `electron-builder.yml` は同一 blob (`e7b11bd`)、`package.json` の dependencies / devDependencies も不変で、packaging に影響する差分はゼロ。install script / 動的 fetch の追加なし。`updatesOff()` の `linux-package` 判定も不変なので wrapper 設計はそのまま有効。AppImage sha256 は release asset digest と独立実測の両方で一致。LICENSE は 1.1.3 と同一 digest。depends 据え置き。payload の実物展開と `DT_NEEDED` 再取得はこの phase では未実施 (squashfs を展開するツールが無い) — 構成が変わっていない根拠は builder 設定と依存の不変。 |
| 2026-12-01 | 1.1.5-1 | (this PR) | `f30a888f0ce5fb4039ccecca66083b9db6566732` (v1.1.5) | pkgver bump のみ。差分 122 commit / 285 file と大きいが、`electron-builder.yml` の `linux:` 節は 1.1.4 と完全一致 (差分は mac 側の Icon Composer 対応と `NSLocalNetworkUsageDescription` のみ)。`appId` / `desktopName` / `asarUnpack` / `extraResources` filter も不変で `package()` の icon path と desktop entry 名は有効なまま。`dependencies` と `electron` / `electron-builder` の version も不変、install / postinstall / 動的 fetch の新規追加なし。`updatesOff()` の `linux-package` 判定は不変。新規 `graphics.ts` の `restartApp()` は `APPIMAGE` 未設定でも既定の relaunch で動く。AppImage sha256 は release asset digest と独立実測 (134306633 bytes) の両方で一致し `makepkg --verifysource` rc=0。LICENSE は 1.1.4 と同一 digest。depends 据え置き。payload の実物展開と `DT_NEEDED` 再取得はこの phase でも未実施 (squashfs を展開するツールが無い)。 |

## 更新方針

upstream の新 release が出たら:

1. `nvchecker` の検知 (または release page) で tag を確認
2. `PKGBUILD` の `pkgver` と 2 つの `sha256sums_x86_64` を更新
   - AppImage は release API の asset digest と `sha256sum` の両方で照合
3. tag commit が GPG verified か `gh api` で確認
4. `electron-builder.yml` と `package.json` の dependencies の差分を確認
   (AppImage の artifactName / appId / desktopName が変わると `package()` の
   icon path と desktop entry 名が壊れる)
5. payload を展開し、`conduit-desktop` 以外の構成 (desktop file 名、icon path、
   `chrome-sandbox` の有無) が変わっていないか確認
6. `DT_NEEDED` を再取得し、depends の追加・削除を確認
7. `.SRCINFO` と `.deps.lock` を更新し、REVIEW.md の更新履歴に 1 行追記
8. `makepkg -f --nodeps` で build 確認
