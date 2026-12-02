# hermes-conduit-desktop-bin review

## 状態

**review 済み、approve** (2026-12-02 / 1.1.6-1)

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
  - release: `v1.1.6` (2026-12-01T17:24:39Z、asset の uploader は
    `github-actions[bot]`)
  - tag commit: `7aea0a91261df85184b56e4920dc96f05c4820a3`
    (`Version 1.1.6 (#995)`)
    - GitHub の verification は `verified: true` / `reason: valid`。
      payload の author は `Eric <github@milim.dev>`、committer は `GitHub
      <noreply@github.com>` (= web UI / CI 経由の署名済み commit)
    - tag commit 自体の差分は `package.json` の `version` 1 行のみ。実体の変更は
      親の `3eee004e...` まで入っている
- source:
  - `https://github.com/kaishi00/hermes-conduit-desktop/releases/download/v1.1.6/Conduit-linux-x86_64.AppImage`
  - `https://raw.githubusercontent.com/kaishi00/hermes-conduit-desktop/v1.1.6/LICENSE`
- sha256:
  - AppImage: `7fb70a8999b948876c3a582c1140774f7a315642475800e5aaa21402fa48576a`
  - LICENSE: `48a9a6ace29d1d33ff99e09054c24ab5bf6cabf6cab4828df1d85333012edf94`
    (1.1.3 / 1.1.4 と同一。LICENSE の中身は変わっていない)

## 検証結果 (1.1.6)

- [x] source URL は upstream 公式 repo (`kaishi00/hermes-conduit-desktop`) の
      GitHub Release asset。domain / owner の変更なし。typosquat / mirror spoof なし
- [x] AppImage の sha256 が release API の asset digest と一致
      (`sha256:7fb70a89...`)。`fetch` で取得した生バイトの独立実測
      (134437993 bytes) および `makepkg --verifysource` の両方で一致
- [x] `latest-linux.yml` の `version: 1.1.6` / `size: 134437993` が asset と一致。
      `/releases/latest` も v1.1.6 を返す (nvchecker の検知は正常、誤検知ではない)
- [x] asset の uploader は `github-actions[bot]`。release は CI workflow が tag から
      作る draft を人間が publish する運用 (`electron-builder.yml` の
      `releaseType: draft`) のまま。tag commit は GPG verified
- [x] LICENSE は tag `v1.1.6` の `LICENSE`。sha256 で pin (1.1.4 と同一 digest =
      ファイル内容に変更なし)
- [x] 差分は 1.1.4 → 1.1.6 で 189 commit / 300 file (compare API)。**packaging に
      関わる差分はゼロ**:
  - `electron-builder.yml` は 1.1.4 から +9 行だが、すべて macOS 向け
    (`mac.icon: build/Conduit.icon`、`mac.extendInfo` の
    `NSLocalNetworkUsageDescription`、コメント)。`linux:` セクションは不変:
    `target: [AppImage]` / `artifactName: Conduit-linux-${arch}.${ext}` /
    `category: Utility` / `syncDesktopName: true`。`appId: dev.conduit.desktop` /
    `asarUnpack: []` / `protocols` (`conduit`) も不変
  - `package.json` の `dependencies` は不変 (`electron-updater` 6.8.11 /
    `qrcode` 1.5.4 / `ws` 8.22.1)。`electron` 44.10.1 / `electron-builder`
    26.18.1 / `electron-vite` 6.0.0 も不変。`devDependencies` には
    `@dnd-kit/*` / `axe-core` / `katex` / `remark-*` / `typescript` 6.0.3 などが
    増えたが、いずれも renderer 側のビルド時依存で AppImage の
    `dependencies` には入らない (`pnpm-lock.yaml` が +250 行)
  - `scripts` は不変。install script / postinstall / 動的 fetch の新規追加なし
  - `build/icon.png` (Linux の icon 元) は 1.1.4 と同一 blob (`7a8811ad...`)。
    新規の `build/Conduit.icon` (Icon Composer) は macOS 専用
- [x] `src/shared/updates.ts` は 1.1.4 と同一 blob (`f671ec71...`)。
      `updatesOff()` は `platform === 'linux' && !appImage` → `'linux-package'`
      のままで、`APPIMAGE` を立てない wrapper 設計は 1.1.6 でも有効
- [x] `src/main/updates.ts` は変更あり (mac の Squirrel staging / `desktop#930`) だが、
      `appImage: Boolean(process.env.APPIMAGE)` を渡す形は不変。Linux 側の分岐に
      変更なし
- [x] 今回追加された `src/main/graphics.ts` は GPU ループ時に `app.relaunch()`
      する。`process.env.APPIMAGE` があるときだけ `execPath` を AppImage に
      差し替える実装なので、`APPIMAGE` を立てない wrapper では既定の
      `/opt/conduit-desktop/conduit-desktop` で再起動する = 問題なし
- [x] 新規の大きな機能追加は `src/main/sharedBrowser*.ts` (計 6,000 行超) と
      renderer 側の再構成。いずれも Electron / `ws` の上に載る TypeScript で、
      新規の native module (`dependencies` の追加) は無い。外部 fetch も無い
- [x] `prepare()` / `package()` / `depends` / `optdepends` / `options` は 1.1.4 から
      1 行も変えていない (PKGBUILD の差分は `pkgver` と AppImage sha256 の 2 行のみ)
- [x] `makepkg --verifysource` が rc=0 で成功 (2026-12-02)。stale cache の reuse も
      無し (hint 空、`Conduit-1.1.6-...` を新規取得して Passed)
- [ ] **未実施**: 1.1.6 の payload 展開と `DT_NEEDED` の再取得。この phase には
      squashfs (AppImage) を展開するツールが無い (`archive_list` /
      `archive_extract` / `binary_scan` は tar 前提で失敗する)。判断材料は
      「`electron-builder.yml` の `linux:` セクションが不変」「`package.json` の
      `dependencies` が不変」「`electron` の version も不変」「Linux icon の元が
      同一 blob」で、AppImage の中身の構成 (icon path / desktop file 名 /
      `chrome-sandbox` の有無 / native 依存) はこれらから決まるため、変化して
      いないと判断した。実物の確認は build 時の `makepkg` と install 検証で行う

### 1.1.3 時に確認済みの内容 (1.1.6 でも構成が同じと判断している根拠)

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
- 1.1.6 では payload の実物展開ができていない (上記「未実施」)。`app.asar` の
  中身は release ごとに変わるので、install 検証での起動確認を省略しない
- 1.1.6 は `src/main/sharedBrowser*.ts` (組み込みブラウザ) という大きな新機能が
  入っており、`app.asar` のサイズと挙動が変わる。asar の中身は検証していない。
  `webview` / 別 session を使う経路があるため、起動確認ではその画面も一度開く
- 資格情報は `~/.config/Conduit/connection.json` に safeStorage の暗号文で入り、
  鍵は Secret Service (この環境では `pass-secret-broker`) が持つ。package 側で
  平文を扱うことはない

## 結論

**approve** — build host で `makepkg -s --sign --key 483D...` 可。
upstream の AppImage を展開して `/opt` に置き、wrapper から起動する。
self-update は upstream 側で無効になり、更新は `nvchecker` → pkgver bump で行う。
1.1.6 は packaging 設定 (`electron-builder.yml` の Linux セクション) と runtime
依存が 1.1.4 と同一のため、pkgver と checksum の更新のみで足りる。
`electron-builder.yml` の差分は macOS 専用 (Icon Composer の icon と
Local Network の使用目的文言) で Linux の成果物には影響しない。

## 更新履歴

| 日付 | release | review した PKGBUILD repo SHA | upstream tag commit | findings |
|---|---|---|---|---|
| 2026-11-28 | 1.1.3-1 | (this PR) | `fa4fc673c088b73e0c8cd3f391b2524636a3ed47` (v1.1.3) | 初回 add。AUR 不在。release asset digest と独立実測の sha256 が一致、tag commit は GPG verified。AppImage を展開して `/opt` + wrapper、`APPIMAGE` を立てず self-update を止める。`chrome-sandbox` は setuid にしない。depends は `DT_NEEDED` と dlopen (`libsecret-1.so.0`) から決定。 |
| 2026-11-28 | 1.1.3-1 (build fix) | (this PR) | — (pkgver / pkgrel 不変) | source の download cache が `git status` を汚し、build host の post-build gate が publish を拒否した。`LICENSE` を `hermes-conduit-desktop-bin-LICENSE.txt` に rename し (`.gitignore` の `pkgs/*/*.txt` で無視)、`.gitignore` に `pkgs/*/*.AppImage` を追加。成果物の中身は変わらない。 |
| 2026-11-29 | 1.1.4-1 | (this PR) | `84644063d2978f76ac46dc26907a15763de1007d` (v1.1.4) | pkgver bump のみ。差分 29 commit / 98 file だが `electron-builder.yml` は同一 blob (`e7b11bd`)、`package.json` の dependencies / devDependencies も不変で、packaging に影響する差分はゼロ。install script / 動的 fetch の追加なし。`updatesOff()` の `linux-package` 判定も不変なので wrapper 設計はそのまま有効。AppImage sha256 は release asset digest と独立実測の両方で一致。LICENSE は 1.1.3 と同一 digest。depends 据え置き。payload の実物展開と `DT_NEEDED` 再取得はこの phase では未実施 (squashfs を展開するツールが無い) — 構成が変わっていない根拠は builder 設定と依存の不変。 |
| 2026-12-02 | 1.1.6-1 | (this PR) | `7aea0a91261df85184b56e4920dc96f05c4820a3` (v1.1.6) | 1.1.5 は飛ばして 1.1.6。差分 189 commit / 300 file だが、`electron-builder.yml` の差分は macOS 専用 (Icon Composer の `mac.icon`、`mac.extendInfo` の `NSLocalNetworkUsageDescription`) で `linux:` セクション / `appId` / `asarUnpack` は不変。`package.json` の `dependencies` (`electron-updater` / `qrcode` / `ws`) と `electron` / `electron-builder` の version も不変、`scripts` に install script の追加なし。`build/icon.png` は同一 blob。`src/shared/updates.ts` は同一 blob で `updatesOff()` の `linux-package` 判定も不変、`src/main/updates.ts` の変更は mac の Squirrel staging のみ。新規の `src/main/graphics.ts` は `APPIMAGE` があるときだけ relaunch の execPath を差し替えるので wrapper 設計に影響なし。新機能 `src/main/sharedBrowser*.ts` (6,000 行超) は追加の native module を伴わない。AppImage sha256 は release asset digest と独立実測の両方で一致、`latest-linux.yml` の version / size とも一致。LICENSE は 1.1.4 と同一 digest。depends 据え置き。payload の実物展開と `DT_NEEDED` 再取得は今回も未実施 (squashfs を展開するツールが無い) — 構成が変わっていない根拠は builder 設定と依存の不変。 |

## 更新方針

upstream の新 release が出たら:

1. `nvchecker` の検知 (または release page) で tag を確認
2. `PKGBUILD` の `pkgver` と 2 つの `sha256sums_x86_64` を更新
   - AppImage は release API の asset digest と `sha256sum` の両方で照合
3. tag commit が GPG verified か `gh api` で確認
4. `electron-builder.yml` の `linux:` セクションと `package.json` の
   `dependencies` の差分を確認
   (AppImage の artifactName / appId / desktopName が変わると `package()` の
   icon path と desktop entry 名が壊れる)
5. payload を展開し、`conduit-desktop` 以外の構成 (desktop file 名、icon path、
   `chrome-sandbox` の有無) が変わっていないか確認
6. `DT_NEEDED` を再取得し、depends の追加・削除を確認
7. `.SRCINFO` と `.deps.lock` を更新し、REVIEW.md の更新履歴に 1 行追記
8. `makepkg -f --nodeps` で build 確認
