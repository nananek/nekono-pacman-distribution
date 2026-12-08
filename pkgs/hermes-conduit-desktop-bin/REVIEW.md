# hermes-conduit-desktop-bin review

## 状態

**review 済み、approve** (2026-12-08 / 1.1.12-1)

起動元の Issue は #900 (`1.1.11` -> `1.1.12`)。1.1.12 は `v1.1.11...v1.1.12` の
compare で範囲全体 (49 commit / 132 file) を確認している。

**PR #880 (1.1.5 -> 1.1.6) は close 済み。** 1.1.6 の内容は 1.1.7 / 1.1.8 /
1.1.11 / 1.1.12 がすべて含んでおり、1.1.11 の merge で supersede された
(現在 open な PR は無い)。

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
  - release: `v1.1.12` (published 2026-12-07T01:48:47Z、asset の uploader は
    `github-actions[bot]`。GitHub の "latest" が指す release でもある)
  - tag commit: `e9896d296d32cd26acdba99d5134ccac910398cc`
    - GitHub の verification は `verified: true` / `reason: valid`。
      payload の author は `Eric <github@milim.dev>`、committer は `GitHub
      <noreply@github.com>` (= web UI / CI 経由の署名済み commit)
- source:
  - `https://github.com/kaishi00/hermes-conduit-desktop/releases/download/v1.1.12/Conduit-linux-x86_64.AppImage`
  - `https://raw.githubusercontent.com/kaishi00/hermes-conduit-desktop/v1.1.12/LICENSE`
- sha256:
  - AppImage: `d95d4be44d3e2e206e17db99a10e47e20d3858b7541f38251edecfaf186b8e2d`
    (180930987 bytes)
  - LICENSE: `48a9a6ace29d1d33ff99e09054c24ab5bf6cabf6cab4828df1d85333012edf94`
    (1.1.3 / 1.1.5 / 1.1.7 / 1.1.8 / 1.1.11 と同一。LICENSE の中身は変わっていない)

## 検証結果 (1.1.12)

- [x] source URL は upstream 公式 repo (`kaishi00/hermes-conduit-desktop`) の
      GitHub Release asset。domain / owner の変更なし。typosquat / mirror spoof なし
- [x] AppImage の sha256 が release API の asset digest と一致
      (`sha256:d95d4be4...`)。`fetch` で取得した生バイトの独立実測
      (180930987 bytes) および `makepkg --verifysource` (2026-12-08、rc=0、
      stale cache の reuse hint 無し、両 file とも新規ダウンロード) の両方で一致
- [x] release の `latest-linux.yml` の version (`1.1.12`) と size (180930987) が
      asset と一致し、`path` / files の url も `Conduit-linux-x86_64.AppImage`
      のまま (x86_64 側の artifactName は不変)
- [x] **新しい点**: 1.1.12 から linux-arm64 の AppImage asset
      (`Conduit-linux-arm64.AppImage`) が増えた。この package は `arch=('x86_64')`
      のままで、source も x86_64 asset を指すので影響なし (`[nekono]` は
      `repo/x86_64/` のみ配信する方針)
- [x] asset の uploader は `github-actions[bot]`。release は CI workflow が tag から
      作る draft を人間が publish する運用 (`electron-builder.yml` の
      `releaseType: draft`)。tag commit は GPG verified
- [x] pre-release ではない (GitHub の latest release が `v1.1.12`)。beta ではなく
      通常 release なので nvchecker の誤検知ではない
- [x] LICENSE は tag `v1.1.12` の `LICENSE`。sha256 で pin (1.1.11 と同一 digest =
      ファイル内容に変更なし)
- [x] 差分は 49 commit / 132 file (v1.1.11 -> v1.1.12 の compare API)。
      **`electron-builder.yml` は compare のファイル一覧に現れない = 完全に未変更**。
      v1.1.11 と v1.1.12 の実 file を両方取得して sha256 で一致を確認
      (`a279fd2ce1bb6cc5c21a8ff41893e3ea282cf2d2428cdc8dea9cba9475dd4aad`):
  - `linux:` 節 (`target: [AppImage]` / `artifactName: Conduit-linux-${arch}.${ext}` /
    `category: Utility` / `syncDesktopName: true`)、`appId: dev.conduit.desktop`、
    `asarUnpack: []`、`extraResources` filter (`['tray*.png', 'app-icon-*.png']`)、
    `afterPack`、`files: [out/**, package.json]` はいずれも不変
  - `package()` が使う icon path (`usr/share/icons/hicolor/1024x1024/apps/
    conduit-desktop.png`) と desktop entry 名 (`dev.conduit.desktop`) は有効なまま
- [x] `electron.vite.config.mts` も 1.1.11 と **byte 同一**
      (`1314aad443e96985c4801232a76e8dadd83c8262d0087967fc4cc2d97a1e38da`)。
      preload の entry 構成 (`index` / `wake` / `googleSignIn` / `benchPage`) と
      renderer の出力先 (`out/`) は不変で、同梱物の構成に影響なし。
      1.1.12 は preload に IPC が増えた (`src/preload/index.ts` +5/-0) が、
      entry の分割構成は同じ
- [x] `package.json` の差分は **`version` の 1 行のみ** (`+1/-1`)。v1.1.11 と
      v1.1.12 の全文を取得して比較:
  - `dependencies` は完全に同一 (`electron-updater` 6.8.11 / `mermaid` 12.3.0 /
    `qrcode` 1.5.4 / `ws` 8.22.1)。**1.1.12 では依存の追加・削除がゼロ**
  - `electron` 44.10.1 / `electron-builder` 26.18.1 / `electron-vite` 6.0.0 /
    `vite` 8.3.5 / `typescript` 6.0.3 / `react` 19.3.1 も据え置き
    (Chromium 側の更新なし)
  - `desktopName: dev.conduit` は不変 → `StartupWMClass` と `conduit://` handler は
    そのまま有効
  - `scripts` に install / postinstall / prepare / 動的 fetch の新規追加なし。
    既存の `install:linux-desktop` は手動実行の開発用 script で、package 時には走らない
- [x] AppImage のサイズは 180865212 -> 180930987 bytes (+65,775 bytes ≈ 64 KiB)。
      依存が増えていないことと合わせ、変化は `app.asar` (アプリ本体の JS/CSS) に
      閉じていると判断できる。**native 依存の追加ではないので `depends` の変更は
      不要**
- [x] `src/shared/updates.ts` の差分 (`+1/-1`) は **コメントの文言だけ**
      ("Settings > Updates:" -> "Settings > App > Updates:")。`updatesOff()` の
      `platform === 'linux' && !appImage` -> `'linux-package'` は byte 同一で、
      wrapper が `APPIMAGE` を立てない設計は 1.1.12 でも有効
      (v1.1.11 の file は sha256 `f671ec71...`、v1.1.12 は `838a0d83...` で、
      差分はこのコメント 1 行のみ)
- [x] `src/main/updates.ts` は compare のファイル一覧に現れない = 未変更。
      `appImage: Boolean(process.env.APPIMAGE)` を渡す形のまま
- [x] 1.1.12 の main プロセス側の変更を確認した (`/opt` 配置・desktop entry・
      sandbox 設定に影響しないこと):
  - 新規 `src/main/dashboardWindows.ts` / `src/shared/dashboardWindows.ts`
    (Hermes ごとにウィンドウを 1 枚持つ "dashboard window")。既存の
    `../renderer/index.html` を hash 付きで読むだけで、packaged の page 構成は
    同じ。`confineNavigation()` を通し、`contextIsolation: true` /
    `sandbox: true` / `nodeIntegration: false` は既存ウィンドウと同一。
    開いていたウィンドウの一覧は `userData/open-dashboard-windows.json` に置く
    (pacman 管理の `/opt` には書かない)
  - 新規 `src/main/windowCallStatus.ts` (Live call の状態を各ウィンドウへ配る
    純粋ロジック)。IPC の追加のみで新規の特権処理は無い
  - `src/main/hotkey.ts` (+88/-1) はグローバルショートカットが効かない
    Wayland compositor 向けに、フォーカス中のウィンドウの keydown でも同じ
    アクションを起こす fallback。二重発火は 250 ms の debounce で抑止。
    package 側の依存には影響しない
  - `src/main/index.ts` (+353/-38)、`src/main/keptHosts.ts` (+19/-8)、
    `src/main/quickAsk.ts` / `src/main/tray.ts` / `src/main/windowPlaces.ts` /
    `src/shared/windowPlaces.ts` / `src/shared/ipc.ts` (+20/-0) /
    `src/preload/index.ts` (+5/-0) は、いずれも上記ウィンドウ追加に伴う配線
    (`WindowKind` への `'dashboard'` 追加、`openDashboardWindow` の IPC 追加など)
  - 追加された書き込み先は `userData` 配下と既存の `conduit-file://` scheme のみで、
    `/opt` や `/usr` に書く経路は無い
- [x] `src/renderer/**` の変更 (App.tsx +179/-40、ControlDock.tsx、ScheduledJobs.tsx、
      state/* の追加など) はすべて `out/` に bundle される renderer 側で、
      packaging には影響しない。`src/renderer/src/styles/app.css` (+280/-8) も CSS のみ
- [x] `prepare()` / `package()` / `depends` / `optdepends` / `options` は 1.1.11 から
      1 行も変えていない (PKGBUILD の差分は `pkgver` と AppImage sha256 の 2 行のみ。
      `.deps.lock` も据え置き)
- [x] `makepkg --verifysource` が rc=0 で成功 (2026-12-08)。
      `Conduit-1.1.12-...AppImage` / LICENSE とも新規取得して Passed
- [ ] **未実施**: 1.1.12 の payload 展開と `DT_NEEDED` の再取得。この phase には
      squashfs (AppImage) を展開するツールが無い (`archive_list` /
      `archive_extract` / `binary_scan` はいずれも tar 前提で
      "This does not look like a tar archive" で失敗する。1.1.12 でも再確認済み)。
      判断材料は「`electron-builder.yml` が byte 同一」「`electron.vite.config.mts` が
      byte 同一」「`electron` の version が不変」「`asarUnpack` が空のまま」
      「`dependencies` が 1 つも変わっていない」「サイズ増が 64 KiB だけ」で、
      AppImage の中身の構成 (icon path / desktop file 名 / `chrome-sandbox` の有無 /
      native 依存) はこれらから決まるため、変化していないと判断した。
      実物の確認は build 時の `makepkg` と install 検証で行う

## 検証結果 (1.1.11、履歴)

- [x] source URL は upstream 公式 repo (`kaishi00/hermes-conduit-desktop`) の
      GitHub Release asset。domain / owner の変更なし。typosquat / mirror spoof なし
- [x] AppImage の sha256 が release API の asset digest と一致
      (`sha256:07766ec8...`)。`fetch` で取得した生バイトの独立実測
      (180865212 bytes) および `makepkg --verifysource` (2026-12-06、rc=0、
      stale cache の reuse hint 無し、両 file とも新規ダウンロード) の両方で一致
- [x] release の `latest-linux.yml` の version (`1.1.11`) と size (180865212) が
      asset と一致し、`path` / files の url も `Conduit-linux-x86_64.AppImage`
      のまま (linux-x64 は 1 asset 構成)。linux-x64 の artifactName は不変
- [x] asset の uploader は `github-actions[bot]`。release は CI workflow が tag から
      作る draft を人間が publish する運用 (`electron-builder.yml` の
      `releaseType: draft`)。tag commit は GPG verified
- [x] pre-release ではない (GitHub の latest release が `v1.1.11`)。beta ではなく
      通常 release なので nvchecker の誤検知ではない
- [x] LICENSE は tag `v1.1.11` の `LICENSE`。sha256 で pin (1.1.8 と同一 digest =
      ファイル内容に変更なし)
- [x] 差分は 121 commit / 275 file (v1.1.8 -> v1.1.11 の compare API)。
      **`electron-builder.yml` は compare のファイル一覧に現れない = 完全に未変更**。
      v1.1.8 と v1.1.11 の実 file を両方取得して sha256 で一致を確認
      (`a279fd2ce1bb6cc5c21a8ff41893e3ea282cf2d2428cdc8dea9cba9475dd4aad`):
  - `linux:` 節 (`target: [AppImage]` / `artifactName: Conduit-linux-${arch}.${ext}` /
    `category: Utility` / `syncDesktopName: true`)、`appId: dev.conduit.desktop`、
    `asarUnpack: []`、`extraResources` filter (`['tray*.png', 'app-icon-*.png']`)、
    `afterPack`、`files: [out/**, package.json]` はいずれも不変
  - `package()` が使う icon path (`usr/share/icons/hicolor/1024x1024/apps/
    conduit-desktop.png`) と desktop entry 名 (`dev.conduit.desktop`) は有効なまま
  - `build/` 配下 (icon の元 file) も 1.1.8 と同一 blob (`icon.png` =
    `7a8811ad`、`build/Conduit.icon` = `f76ff5f2`)。renderer の icon 生成に変化なし
- [x] `electron.vite.config.mts` も 1.1.8 と **byte 同一**
      (`1314aad443e96985c4801232a76e8dadd83c8262d0087967fc4cc2d97a1e38da`)。
      preload の entry 構成 (`index` / `wake` / `googleSignIn` / `benchPage`) と
      renderer の出力先 (`out/`) は不変で、同梱物の構成に影響なし
- [x] `package.json` の差分は `dependencies` への **`mermaid` 12.3.0 の追加 1 行**
      (+ `version` の更新)。v1.1.8 と v1.1.11 の全文を取得して比較:
  - `electron-updater` 6.8.11 / `qrcode` 1.5.4 / `ws` 8.22.1 は据え置き
  - `electron` 44.10.1 / `electron-builder` 26.18.1 / `electron-vite` 6.0.0 /
    `vite` 8.3.5 / `typescript` 6.0.3 も据え置き (Chromium 側の更新なし)
  - `desktopName: dev.conduit` は不変 -> `StartupWMClass` と `conduit://` handler は
    そのまま有効
  - `scripts` に install / postinstall / prepare / 動的 fetch の新規追加なし。
    既存の `install:linux-desktop` は手動実行の開発用 script で、package 時には走らない
  - devDependencies の追加は `unified` / `remark-*` / `rehype-katex` など
    Markdown 描画系で、いずれも `asarUnpack` が空のままなので `app.asar` 内に閉じる
- [x] AppImage のサイズが 134626700 -> 180865212 bytes (+約 46 MiB) に増えた。
      原因は `dependencies` に入った `mermaid` 12.3.0 (と新しい Markdown 描画系) で、
      `src/renderer/src/components/MermaidDiagram.tsx` が `import('mermaid')` を
      初回描画まで遅延させている (純 JS。native module / install script ではない)。
      **native 依存の追加ではないので `depends` の変更は不要**
- [x] `src/shared/updates.ts` の `updatesOff()` は不変
      (`platform === 'linux' && !appImage` -> `'linux-package'`)。wrapper が
      `APPIMAGE` を立てない設計は 1.1.11 でも有効
- [x] 新規 `src/renderer/src/components/MermaidDiagram.tsx` は Mermaid を
      `securityLevel: 'strict'` で初期化し、SVG を
      `dangerouslySetInnerHTML` で差し込む。strict は SVG 内の script / click
      handler を無効化しラベルを sanitize する設定で、upstream が明示的に選んでいる。
      renderer 側の表示だけで、main / `/opt` 配置に副作用なし
- [x] `src/main/wallpaper.ts` は bot ごとの背景画像 (`bot-<version>.png`) を持つ形に
      拡張されたが、`wallpaperRequestFile()` (`src/shared/backgroundRules.ts`) が
      `conduit-file://background/` の host と `wallpaper.png` / `bot-<整数>.png` の
      形だけを通す。任意 path を page から読ませる経路は無く、`userData/background/`
      配下に閉じている。`/opt` 配置の packaged 実行に副作用なし
- [x] **注意して見た点**: `src/main/browserSignins.ts` (+185/-21) が
      ユーザー自身の Chrome / Edge / Brave / Chromium を「プロファイルのコピー上で
      hidden 起動」し、cookie を DevTools の pipe 経由で読む機能を持つ。
      これは 1.1.11 で新規に入った権限の広い処理なので記録しておく:
  - 起動はユーザーが明示的に頼んだときだけ (Settings > Browser > この computer)。
    自動・無条件には走らない
  - Conduit 自身は cookie を復号しない。ユーザーのブラウザに自分の store を
    復号させる。読み取りは `--remote-debugging-pipe` で Conduit が起動した
    プロセスとの pipe のみ (TCP port は開かない)
  - コピーした profile は cookie store だけを持ち、読み終わり次第削除する
  - ブラウザ本体は PATH / `/opt/<bin>/<bin>` / `/snap/bin` から見つけるのみで、
    package 側の依存ではない (無ければ機能が「提供されない」だけで落ちない)。
    `depends` / `optdepends` の追加は不要
  - package 時・build 時に走る処理ではない (install script でも postinst でもない)
- [x] macOS 専用の `appBoundSignins` (Chrome / Edge on Windows の app-bound
      encryption 判定) は Linux では常に false 側で、Linux の分岐に影響しない
- [x] `src/main/index.ts` (+59/-9) の差分は docked chat / webview の preload と
      browser tab の扱いで、`/opt` 配置・desktop entry・sandbox 設定の変更は無い
      (`chrome-sandbox` を setuid にしない方針はそのまま成立)
- [x] `prepare()` / `package()` / `depends` / `optdepends` / `options` は 1.1.8 から
      1 行も変えていない (PKGBUILD の差分は `pkgver` / `pkgrel` / AppImage sha256 の
      3 行のみ)
- [x] `makepkg --verifysource` が rc=0 で成功 (2026-12-06)。
      `Conduit-1.1.11-...AppImage` / LICENSE とも新規取得して Passed
- [ ] **未実施**: 1.1.11 の payload 展開と `DT_NEEDED` の再取得 (squashfs を
      展開するツールが無い)

## 検証結果 (1.1.8、履歴)

- [x] source URL は upstream 公式 repo (`kaishi00/hermes-conduit-desktop`) の
      GitHub Release asset。domain / owner の変更なし。typosquat / mirror spoof なし
- [x] AppImage の sha256 が release API の asset digest と一致
      (`sha256:3ac648f9...`)。`fetch` で取得した生バイトの独立実測
      (134626700 bytes) および `makepkg --verifysource` (2026-12-03、rc=0、
      stale cache の reuse hint 無し、両 file とも新規ダウンロード) の両方で一致
- [x] release の `latest-linux.yml` の version (`1.1.8`) と size (134626700) が
      asset と一致し、`path` / files の url も `Conduit-linux-x86_64.AppImage`
      のまま (1 asset 構成)。linux-x64 の artifactName は不変
- [x] asset の uploader は `github-actions[bot]`。release は CI workflow が tag から
      作る draft を人間が publish する運用 (`electron-builder.yml` の
      `releaseType: draft`)。tag commit は GPG verified
- [x] LICENSE は tag `v1.1.8` の `LICENSE`。sha256 で pin (1.1.7 と同一 digest =
      ファイル内容に変更なし)
- [x] 差分は 49 commit / 156 file (1.1.7 -> 1.1.8)。**`electron-builder.yml` は
      compare API のファイル一覧に現れない = 完全に未変更**:
  - `linux:` 節 (`target: [AppImage]` / `artifactName: Conduit-linux-${arch}.${ext}` /
    `category: Utility` / `syncDesktopName: true`)、`appId: dev.conduit.desktop`、
    `asarUnpack: []`、`extraResources` filter (`['tray*.png', 'app-icon-*.png']`)、
    `afterPack` はいずれも v1.1.8 の実 file で確認済み
  - `package()` が使う icon path (`usr/share/icons/hicolor/1024x1024/apps/
    conduit-desktop.png`) と desktop entry 名 (`dev.conduit.desktop`) は有効なまま
- [x] `package.json` の差分は **`version` の 1 行のみ** (v1.1.7 と v1.1.8 の全文を
      取得して比較)。`dependencies` (`electron-updater` 6.8.11 / `qrcode` 1.5.4 /
      `ws` 8.22.1)、`electron` 44.10.1 / `electron-builder` 26.18.1 /
      `electron-vite` 6.0.0、`desktopName: dev.conduit`、`scripts` はすべて不変
  - install / postinstall / prepare / 動的 fetch の新規追加なし。既存の
    `install:linux-desktop` は手動実行の開発用 script で、package 時には走らない
- [x] `electron.vite.config.mts` の差分は preload の build 設定のみ
      (`isolatedEntries: true` と `benchPage` の entry 追加)。sandboxed page の
      preload が共有 chunk を require できないための分割で、renderer / main の
      build 構成と出力先 (`out/`) は不変。`files: [out/**, package.json]` の
      同梱物構成に影響なし
- [x] `src/shared/updates.ts` の `updatesOff()` は不変
      (`platform === 'linux' && !appImage` -> `'linux-package'`)。wrapper が
      `APPIMAGE` を立てない設計は 1.1.8 でも有効
- [x] 新規 `src/main/wallpaper.ts` (背景画像) は `dialog.showOpenDialog` で選ばれた
      file を自前で検査し、decode した画素を `app.getPath('userData')/background/`
      に PNG で書き直す。network も外部 URL fetch も無く、page 側から任意 path を
      読ませる経路も無い (`conduit-file://background/` のみ)。`/opt` 配置の
      packaged 実行に副作用なし
- [x] `prepare()` / `package()` / `depends` / `optdepends` / `options` は 1.1.7 から
      1 行も変えていない (PKGBUILD の差分は `pkgver` と AppImage sha256 の 2 行のみ)
- [x] `makepkg --verifysource` が rc=0 で成功 (2026-12-03)。
      `Conduit-1.1.8-...AppImage` / LICENSE とも新規取得して Passed
- [ ] **未実施**: 1.1.8 の payload 展開と `DT_NEEDED` の再取得 (squashfs を
      展開するツールが無い)

## 検証結果 (1.1.7、履歴)

- [x] source URL は upstream 公式 repo (`kaishi00/hermes-conduit-desktop`) の
      GitHub Release asset。domain / owner の変更なし。typosquat / mirror spoof なし
- [x] AppImage の sha256 が release API の asset digest と一致
      (`sha256:b9f9a987...`)。`fetch` で取得した生バイトの独立実測
      (134519775 bytes) および `makepkg --verifysource` (2026-12-03、rc=0、
      stale cache の reuse hint 無し) の両方で一致
- [x] release の `latest-linux.yml` の version (`1.1.7`) と size (134519775) が
      asset と一致。linux-x64 の artifact は `Conduit-linux-x86_64.AppImage` のまま
- [x] asset の uploader は `github-actions[bot]`。release は CI workflow が tag から
      作る draft を人間が publish する運用 (`electron-builder.yml` の
      `releaseType: draft`)。tag commit は GPG verified
      (tag `v1.1.7` -> `b3cc182db658f5f9ed1edd8adcf3ef2b26918152`)
- [x] LICENSE は tag `v1.1.7` の `LICENSE`。sha256 で pin (1.1.5 と同一 digest =
      ファイル内容に変更なし)
- [x] 差分は 143 commit / 300 file だが、**Linux の packaging に関わる差分は
      `electron-builder.yml` の `afterPack: ./scripts/mac-executable-uuid.mjs` 1 行のみ
      (mac 専用)**:
  - `electron-builder.yml` の `linux:` 節は 1.1.5 と完全に同一
    (`target: [AppImage]` / `artifactName: Conduit-linux-${arch}.${ext}` /
    `category: Utility` / `syncDesktopName: true`)
  - 新規の `afterPack` は `context.electronPlatformName` が `darwin` / `mas`
    以外なら即 return する hook。Linux の AppImage 生成には作用しない
    (`scripts/mac-executable-uuid.mjs` の `afterPack` 冒頭で確認)
  - `appId: dev.conduit.desktop`、`package.json` の `desktopName: dev.conduit`、
    `asarUnpack: []`、`extraResources` (`['tray*.png', 'app-icon-*.png']`) も不変。
    `package()` が使う icon path (`usr/share/icons/hicolor/1024x1024/apps/
    conduit-desktop.png`) と desktop entry 名 (`dev.conduit.desktop`) は有効なまま
  - `package.json` の `dependencies` は不変 (`electron-updater` 6.8.11 /
    `qrcode` 1.5.4 / `ws` 8.22.1)。`electron` 44.10.1 / `electron-builder` 26.18.1 /
    `electron-vite` 6.0.0 も据え置き。`devDependencies` の追加は描画・操作系のみ
    (`@dnd-kit/core` / `@dnd-kit/sortable` / `@dnd-kit/utilities` / `axe-core` /
    `playwright` など) で、`asarUnpack` が空のままなので同梱物は `app.asar` 内
  - `scripts` に install / postinstall / prepare / 動的 fetch の新規追加なし
    (追加された `build:demo` / `test:demo` は demo renderer の開発用)。
    既存の `install:linux-desktop` は手動実行の開発用 script で、package 時には走らない
- [x] `src/shared/updates.ts` の `updatesOff()` は不変
      (`platform === 'linux' && !appImage` -> `'linux-package'`)。
      `src/main/updates.ts` も `appImage: Boolean(process.env.APPIMAGE)` を渡す形のまま。
      1.1.7 で入った差分は macOS の Squirrel 向け staging 待ち (`squirrel =
      process.platform === 'darwin'`) で、Linux の分岐には触れていない。
      wrapper が `APPIMAGE` を立てない設計は 1.1.7 でも有効
- [x] `src/main/graphics.ts` の `restartApp()` は 1.1.5 と同じ
      (`process.env.APPIMAGE` があればそれを relaunch、無ければ既定の
      `app.relaunch()`)。この package では未設定なので実行中の
      `/opt/conduit-desktop/conduit-desktop` を再起動する
- [x] 新規 `src/main/devProfile.ts` は `!app.isPackaged` のときだけ data folder を
      切り替える。`/opt` 配置の packaged 実行では発動しない (副作用なし)
- [x] `prepare()` / `package()` / `depends` / `optdepends` / `options` は 1.1.5 から
      1 行も変えていない (PKGBUILD の差分は `pkgver` と AppImage sha256 の 2 行のみ)
- [x] `makepkg --verifysource` が rc=0 で成功 (2026-12-03)。
      `Conduit-1.1.7-...AppImage` / LICENSE とも新規取得して Passed
- [ ] **未実施**: 1.1.7 の payload 展開と `DT_NEEDED` の再取得 (squashfs を
      展開するツールが無い)

## 検証結果 (1.1.5、履歴)

- [x] source URL は upstream 公式 repo の GitHub Release asset。domain / owner の変更なし
- [x] AppImage の sha256 が release API の asset digest と一致
      (`sha256:858921f5...`)。独立実測 (134306633 bytes) と
      `makepkg --verifysource` (2026-12-01、rc=0) の両方で一致
- [x] tag commit `f30a888f0ce5fb4039ccecca66083b9db6566732` は GPG verified
- [x] 差分は 122 commit / 285 file だが、Linux の packaging に関わる差分はゼロ:
  - `electron-builder.yml` の linux 節は 1.1.4 と完全一致。差分は mac 側のみ
    (`mac.icon: build/Conduit.icon` / Icon Composer 対応 / `extendInfo` への
    `NSLocalNetworkUsageDescription`)
  - `package.json` の `dependencies` は不変 (`electron-updater` 6.8.11 /
    `qrcode` 1.5.4 / `ws` 8.22.1)。`electron` 44.10.1 /
    `electron-builder` 26.18.1 / `electron-vite` 6.0.0 は据え置き
  - `scripts` に install / postinstall / prepare / 動的 fetch の新規追加なし
- [x] `src/shared/updates.ts` の `updatesOff()` は不変
      (`platform === 'linux' && !appImage` -> `'linux-package'`)。wrapper 設計は有効
- [x] `makepkg --verifysource` が rc=0 で成功 (2026-12-01)
- [ ] **未実施**: 1.1.5 の payload 展開と `DT_NEEDED` の再取得 (squashfs を
      展開するツールが無い)。1.1.7 / 1.1.8 / 1.1.11 / 1.1.12 でも同じ理由で未実施

### 1.1.3 時に確認済みの内容 (1.1.4 以降も構成が同じと判断している根拠)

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
| arch | `x86_64` のみ | `[nekono]` は `repo/x86_64/` のみ配信。upstream は arm64 AppImage も出す (1.1.12 から) が、この repo の対象外 |
| desktop entry | `dev.conduit.desktop` / `StartupWMClass=dev.conduit` | upstream の app id に合わせる。`conduit://` の handler もこの entry |
| package 名 | `hermes-conduit-desktop-bin` | AUR に無い。`cogwheel0/conduit` (Open WebUI クライアント) と区別する |
| Node 依存の扱い | `dependencies` の `mermaid` などを pacman 依存にしない | `mermaid` は純 JS で `out/` に bundle され `app.asar` 内に入る。pacman 側に同名 package を要求すると version 衝突の元になるだけで、実行時には使われない |

## リスク

- upstream の desktop repo は 2026-11-17 作成、v1.0.0 が 2026-11-23 と新しい。
  iPhone 版は以前から運用されているが、デスクトップ版の履歴は浅い。bump の
  たびに release notes と payload の差分を確認する
- prebuilt Electron bundle を信頼する形なので、依存の追加・`app.asar` の
  内容変化は bump 時に確認する
- 1.1.4 以降 payload の実物展開ができていない (上記「未実施」)。
  `app.asar` の中身は release ごとに変わるので、install 検証での起動確認を
  省略しない
- 1.1.12 は dashboard window (Hermes ごとにウィンドウを 1 枚持つ) と、
  Wayland 向けのホットキー fallback が中心。`asarUnpack` は空のまま、
  `dependencies` も 1 つも変わっていないので同梱物は `app.asar` 内に閉じているが、
  install 検証では (1) 2 つ目の dashboard window を開く、(2) Quick Ask / Live call
  のホットキーが Wayland で効く、の 2 点を一度確認する。
  ホットキーの fallback はフォーカス中ウィンドウの keydown でも同じアクションを
  起こすので、二重発火しないこと (250 ms debounce) も見ておく
- 1.1.12 は `src/main/index.ts` が +353/-38、`src/renderer/src/App.tsx` が
  +179/-40 と大きいが、いずれもウィンドウ管理と UI 配線。packaging には影響しない
- 1.1.11 の `src/main/browserSignins.ts` はユーザーのブラウザの cookie を
  (ブラウザ自身に復号させて) 読む。ユーザーが明示的に頼んだときだけ動く設計で
  1.1.12 では未変更だが、権限の広い処理なので、install 検証では「勝手には
  走らない」ことを確認する。Linux では Chrome / Edge / Brave / Chromium /
  Firefox を PATH 等から探すだけで、package 側の依存にはしない
  (無ければ機能が提供されないだけ)
- 1.1.11 で `dependencies` に `mermaid` が入った (+46 MiB)。1.1.12 でさらに
  64 KiB 増えている。install 検証でディスク使用量と、Mermaid 図を含む返答の
  描画 (```mermaid ブロック) を一度確認する。`MermaidDiagram.tsx` は
  `securityLevel: 'strict'` 固定だが、描画結果を `dangerouslySetInnerHTML` で
  入れているので、レンダリングの確認は省略しない
- 資格情報は `~/.config/Conduit/connection.json` に safeStorage の暗号文で入り、
  鍵は Secret Service (この環境では `pass-secret-broker`) が持つ。package 側で
  平文を扱うことはない

## 結論

**approve** — build host で `makepkg -s --sign --key 483D...` 可。
upstream の AppImage を展開して `/opt` に置き、wrapper から起動する。
self-update は upstream 側で無効になり、更新は `nvchecker` -> pkgver bump で行う。
1.1.12 は `electron-builder.yml` と `electron.vite.config.mts` が byte 同一、
`package.json` の差分は `version` の 1 行のみ (`dependencies` も据え置き)、
`electron` の version / `desktopName` / `updatesOff()` 判定がいずれも 1.1.11 と同一の
ため、pkgver と checksum の更新のみで足りる (`depends` の変更は不要)。
dashboard window と Wayland ホットキー fallback だけは install 検証で実物を確認する。

## 更新履歴

1.1.12 以前の行は、上の各 release の検証結果セクションの要約
(詳細と根拠はそのセクションに残している)。

| 日付 | release | review した PKGBUILD repo SHA | upstream tag commit | findings |
|---|---|---|---|---|
| 2026-11-28 | 1.1.3-1 | (this PR) | `fa4fc673c088b73e0c8cd3f391b2524636a3ed47` (v1.1.3) | 初回 add。AUR 不在。release asset digest と独立実測の sha256 が一致、tag commit は GPG verified。AppImage を展開して `/opt` + wrapper、`APPIMAGE` を立てず self-update を止める。`chrome-sandbox` は setuid にしない。depends は `DT_NEEDED` と dlopen (`libsecret-1.so.0`) から決定。 |
| 2026-11-28 | 1.1.3-1 (build fix) | (this PR) | — (pkgver / pkgrel 不変) | source の download cache が `git status` を汚し、build host の post-build gate が publish を拒否した。`LICENSE` を `hermes-conduit-desktop-bin-LICENSE.txt` に rename し (`.gitignore` の `pkgs/*/*.txt` で無視)、`.gitignore` に `pkgs/*/*.AppImage` を追加。成果物の中身は変わらない。 |
| 2026-11-29 | 1.1.4-1 | (this PR) | `84644063d2978f76ac46dc26907a15763de1007d` (v1.1.4) | pkgver bump のみ。差分 29 commit / 98 file だが `electron-builder.yml` は同一 blob (`e7b11bd`)、`package.json` の dependencies / devDependencies も不変で、packaging に影響する差分はゼロ。install script / 動的 fetch の追加なし。`updatesOff()` の `linux-package` 判定も不変なので wrapper 設計はそのまま有効。AppImage sha256 は release asset digest と独立実測の両方で一致。LICENSE は 1.1.3 と同一 digest。depends 据え置き。payload の実物展開と `DT_NEEDED` 再取得はこの phase では未実施 (squashfs を展開するツールが無い) — 構成が変わっていない根拠は builder 設定と依存の不変。 |
| 2026-12-01 | 1.1.5-1 | (this PR) | `f30a888f0ce5fb4039ccecca66083b9db6566732` (v1.1.5) | pkgver bump のみ。差分 122 commit / 285 file と大きいが、`electron-builder.yml` の `linux:` 節は 1.1.4 と完全一致 (差分は mac 側の Icon Composer 対応と `NSLocalNetworkUsageDescription` のみ)。`dependencies` / `electron` 44.10.1 / `desktopName` / `updatesOff()` も不変。install script / 動的 fetch の追加なし。depends 据え置き。payload 展開は未実施。 |
| 2026-12-02 | 1.1.6-1 (PR #880、close 済み) | (PR #880) | `7aea0a91...` (v1.1.6) | pkgver bump のみで packaging 差分なし。1.1.6 で入った `src/main/sharedBrowser*.ts` (組み込みブラウザ、6,000 行超) が `app.asar` を大きく変える点だけ記録。1.1.11 の merge で supersede され close。 |
| 2026-12-03 | 1.1.7-1 | (this PR) | `b3cc182db658f5f9ed1edd8adcf3ef2b26918152` (v1.1.7) | 差分 143 commit / 300 file だが Linux packaging の差分は `electron-builder.yml` の `afterPack: ./scripts/mac-executable-uuid.mjs` 1 行のみ (mac 専用、darwin/mas 以外は即 return)。`dependencies` / `electron` 据え置き、`updatesOff()` 不変。payload 展開は未実施。 |
| 2026-12-03 | 1.1.8-1 | (this PR) | `9b80fa191f2ddd6ff400ad26368287d3e1ad12ce` (v1.1.8) | pkgver bump のみ (`package.json` の差分は `version` 1 行)。`electron-builder.yml` は完全に未変更。新規 `wallpaper.ts` は `userData/background/` に閉じる。preload の `benchPage` entry 追加は `out/` 構成に影響なし。payload 展開は未実施。 |
| 2026-12-06 | 1.1.11-1 | (this PR) | `100cba01cbe06ae57bb6cbd55049bb438483926f` (v1.1.11) | `dependencies` に純 JS の `mermaid` 12.3.0 が入り AppImage が +46 MiB。`electron-builder.yml` / `electron.vite.config.mts` は byte 同一、`electron` / `desktopName` / `updatesOff()` 不変なので depends 変更なし。新規 `browserSignins.ts` (ユーザーのブラウザの cookie をユーザー操作時のみ読む) を記録。payload 展開は未実施。 |
| 2026-12-08 | 1.1.12-1 | (this PR) | `e9896d296d32cd26acdba99d5134ccac910398cc` (v1.1.12) | pkgver bump のみ。差分 49 commit / 132 file。`electron-builder.yml` と `electron.vite.config.mts` は byte 同一、`package.json` の差分は `version` の 1 行のみで **`dependencies` も据え置き**。AppImage は 180865212 -> 180930987 bytes (+64 KiB)。`updatesOff()` の差分はコメント文言だけ。dashboard window / Wayland ホットキー fallback は main+renderer の配線で packaging に影響なし。1.1.12 から linux-arm64 asset が増えたが `arch=x86_64` のまま。payload 展開は未実施。 |
