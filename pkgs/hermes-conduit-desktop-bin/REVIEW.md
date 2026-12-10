# hermes-conduit-desktop-bin review

## 状態

**review 済み、approve** (2026-12-10 / 1.1.13-1)

起動元の Issue は #911 (`1.1.12` -> `1.1.13`)。1.1.13 は `v1.1.12...v1.1.13` の
compare で範囲全体 (85 commit / 300 file) を確認している。

**PR #880 (1.1.5 -> 1.1.6) は close 済み。** 1.1.6 の内容は 1.1.7 / 1.1.8 /
1.1.11 / 1.1.12 / 1.1.13 がすべて含んでおり、1.1.11 の merge で supersede された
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
  - release: `v1.1.13` (published 2026-12-10T02:49:57Z、asset の uploader は
    `github-actions[bot]`。GitHub の "latest" が指す release でもある)
  - tag commit: `7129354b34b42d04390d4ab34e2f724b00633d67`
    ("Version 1.1.13 (#1542)")
    - GitHub の verification は `verified: true` / `reason: valid`。
      payload の author は `Eric <github@milim.dev>`、committer は `GitHub
      <noreply@github.com>` (= web UI / CI 経由の署名済み commit)
- source:
  - `https://github.com/kaishi00/hermes-conduit-desktop/releases/download/v1.1.13/Conduit-linux-x86_64.AppImage`
  - `https://raw.githubusercontent.com/kaishi00/hermes-conduit-desktop/v1.1.13/LICENSE`
- sha256:
  - AppImage: `cce230f379e1b0921178c945cb471356e7b9f2c02c94cbf04609f22eef993dcf`
    (185297244 bytes)
  - LICENSE: `48a9a6ace29d1d33ff99e09054c24ab5bf6cabf6cab4828df1d85333012edf94`
    (1.1.3 / 1.1.5 / 1.1.7 / 1.1.8 / 1.1.11 / 1.1.12 と同一。LICENSE の中身は
    変わっていない)

## 検証結果 (1.1.13)

- [x] source URL は upstream 公式 repo (`kaishi00/hermes-conduit-desktop`) の
      GitHub Release asset。domain / owner の変更なし。typosquat / mirror spoof なし
- [x] AppImage の sha256 が release API の asset digest と一致
      (`sha256:cce230f3...`)。`fetch` で取得した生バイトの独立実測
      (185297244 bytes) および `makepkg --verifysource` (2026-12-10、rc=0、
      stale cache の reuse hint 無し、両 file とも新規ダウンロード) の両方で一致
- [x] release の `latest-linux.yml` の version (`1.1.13`) と size (185297244) が
      asset と一致し、`path` / files の url も `Conduit-linux-x86_64.AppImage`
      のまま (x86_64 側の artifactName は不変)
- [x] linux-arm64 の AppImage asset (`Conduit-linux-arm64.AppImage`、
      186486437 bytes、`sha256:4d836c35...`) も引き続き同梱されている。この package は
      `arch=('x86_64')` のままで、source も x86_64 asset を指すので影響なし
      (`[nekono]` は `repo/x86_64/` のみ配信する方針)
- [x] asset の uploader は `github-actions[bot]`。release は CI workflow が tag から
      作る draft を人間が publish する運用 (`electron-builder.yml` の
      `releaseType: draft`)。tag commit は GPG verified
- [x] pre-release ではない (GitHub の latest release が `v1.1.13`)。beta ではなく
      通常 release なので nvchecker の誤検知ではない
- [x] LICENSE は tag `v1.1.13` の `LICENSE`。sha256 で pin (1.1.12 と同一 digest =
      ファイル内容に変更なし)
- [x] 差分は 85 commit / 300 file (v1.1.12 -> v1.1.13 の compare API)。
      **`electron-builder.yml` は compare のファイル一覧に現れない = 完全に未変更**。
      v1.1.13 の実 file を取得して sha256 が 1.1.12 と一致することを再確認
      (`a279fd2ce1bb6cc5c21a8ff41893e3ea282cf2d2428cdc8dea9cba9475dd4aad`):
  - `linux:` 節 (`target: [AppImage]` / `artifactName: Conduit-linux-${arch}.${ext}` /
    `category: Utility` / `syncDesktopName: true`)、`appId: dev.conduit.desktop`、
    `asarUnpack: []`、`extraResources` filter (`['tray*.png', 'app-icon-*.png']`)、
    `afterPack`、`files: [out/**, package.json]` はいずれも不変
  - `package()` が使う icon path (`usr/share/icons/hicolor/1024x1024/apps/
    conduit-desktop.png`) と desktop entry 名 (`dev.conduit.desktop`) は有効なまま。
    icon の元 file `build/icon.png` も 1.1.12 と byte 同一
    (`e89eca0d2a966fb9caad56f47aa34e0eecb835edfabb7a2a47073b3aeb5fbf7e`)
- [x] `electron.vite.config.mts` は今回 **変更あり** (+2/-1)。
      1.1.12 = `1314aad443e96985c4801232a76e8dadd83c8262d0087967fc4cc2d97a1e38da`、
      1.1.13 = `2a6a2e47defa2492b02acd0aafdcfa63d3792445d8b838d0a46f9058e0734edd`。
      差分は renderer の `resolve.alias` に `'@': src/vendor/hermes-ui` を足した 1 行と
      その説明コメントだけで、
  - preload の `rollupOptions.input` (`index` / `wake` / `googleSignIn` /
    `benchPage`) は不変 -> 新しい preload entry は増えていない
  - renderer の `rollupOptions.input` (`index` / `wake`) も不変。出力先は `out/` のまま
  - `isolatedEntries: true` / `externalizeDeps: true` も不変
  -> 同梱物の構成 (preload 分割・renderer の page) に影響なし
- [x] `package.json` の差分は `version` + `dependencies` の追加 (+10/-1)。
      v1.1.12 と v1.1.13 の全文を取得して比較:
  - `dependencies` に 8 つ追加: `@tanstack/react-query` 5.108.7 /
    `@vscode/codicons` 0.0.46-24 / `class-variance-authority` 0.7.1 / `clsx` 2.1.1 /
    `nanostores` 1.5.5 / `radix-ui` 1.7.0 / `tailwind-merge` 3.7.0 /
    `tailwindcss` 4.3.3。**いずれも renderer 用の pure JS** で、install /
    postinstall script を持つものではない (`files: [out/**, package.json]` で、
    bundle 済みの `out/` にだけ入る)
  - devDependencies は `pdfjs-dist` 6.5.438 と `@types/*` の追加のみ。devDependencies
    は出荷物に入らない (`asarUnpack: []` のまま)
  - `electron-updater` 6.8.11 / `mermaid` 12.3.0 / `qrcode` 1.5.4 / `ws` 8.22.1 は据え置き
  - `electron` 44.10.1 / `electron-builder` 26.18.1 / `electron-vite` 6.0.0 /
    `vite` 8.3.5 / `typescript` 6.0.3 / `react` 19.3.1 も据え置き
    (Chromium 側の更新なし)
  - `desktopName: dev.conduit` は不変 -> `StartupWMClass` と `conduit://` handler は
    そのまま有効
  - `scripts` に install / postinstall / prepare / 動的 fetch の新規追加なし。
    既存の `install:linux-desktop` は手動実行の開発用 script で、package 時には走らない
- [x] AppImage のサイズは 180930987 -> 185297244 bytes (+4,366,257 bytes ≈ 4.2 MiB)。
      増分は `dependencies` の追加 (tailwindcss 4 / radix-ui / react-query /
      vendor した hermes-ui) で説明がつき、native binary の追加 (数十 MiB 級) ではない。
      **`depends` の変更は不要**と判断
- [x] `src/shared/updates.ts` は compare のファイル一覧に現れない = 未変更
      (v1.1.13 の実 file も sha256 `838a0d83...` で 1.1.12 と同一)。`updatesOff()` の
      `platform === 'linux' && !appImage` -> `'linux-package'` はそのままなので、
      wrapper が `APPIMAGE` を立てない設計は 1.1.13 でも有効
      (`src/main/updates.ts` も未変更)
- [x] 1.1.13 の main プロセス側の変更 (`/opt` 配置・desktop entry・sandbox に
      影響しないこと):
  - `src/main/index.ts` (+46/-7) / `src/main/keptHosts.ts` (+50/-11) /
    `src/main/connection.ts` (+75/-19) / `src/main/auth.ts` (+29/-9) /
    `src/main/oidc.ts` (+10/-0) / `src/main/wake.ts` (+77/-12) /
    `src/main/pcControl.ts` (+54/-6) / `src/main/pcExecutor.ts` (+8/-1) は接続・
    サインイン・wake・Control の配線。`chrome-sandbox` を setuid にしない方針に
    影響する変更は無い
  - 新規 `src/main/callNotice.ts` (着信を OS の通知にする。Linux では通知に
    ボタンが出ないだけで、クリックでウィンドウが開く)。`src/main/wakeWants.ts` /
    `src/main/wakeModels.ts` / 新規 `src/shared/wakeModel.ts` /
    `src/shared/hostAddress.ts` (http/https で scheme だけ違う保存先を同一
    dashboard とみなす) も純粋ロジック
  - 新規 `src/main/pages.ts` の `conduit-page://` scheme は renderer が描く page 用で、
    sandbox された frame + 独自 CSP (`default-src 'none'`)。`/opt` へ書く経路は無く、
    書き込み先は従来どおり `userData` 配下
- [x] **注意して見た点 (1) — 実行時の動的 fetch が増えた**: `src/main/pcDriver.ts`
      (+17/-1) に **linux-x64 / linux-arm64 の artifact が追加**され、
      "Control from Hermes" (bot がこの computer を操作する機能) が Linux でも
      動くようになった。supply-chain 上重要な変更なので記録する:
  - 取得先は `https://github.com/trycua/cua/releases/download/cua-driver-rs-v0.52.0/`
    の固定 asset で、`ARTIFACTS` に sha256 を pin。取得したバイトの sha256 が
    一致しなければ捨てる。宛先は `userData/cua-driver/<version>/` で、`/opt` や
    `/usr` には置かない (pacman 管理外の root 所有 file は増えない)
  - 走るのはユーザーが Settings > Browser & this computer で明示的に on にした
    ときだけ (起動時は「進行中だった download の再開」のみ)。package 時 / build 時
    には走らない
  - **pin の妥当性を実測で確認**: linux-x64 の
    `cua-driver-rs-0.52.0-linux-x86_64-binary.tar.gz` を取得し、sha256 が
    pin (`55c99ec4177170b1a440a5efd41e55bacae1e9fe257c96dcd9e5b81ef9085036`)
    と一致することを確認した (30050882 bytes)
  - 展開に system の `tar` を使う (Linux)。`tar` は Arch base にあるので
    `depends` の追加は不要。Linux では展開後に `chmod 0755` する (issue 1394)
- [x] **注意して見た点 (2) — Hermes Desktop plugin の実行**: 1.1.13 で
      **Hermes Desktop の plugin を Conduit の window 内で実行する**仕組みが入った
      (`src/renderer/src/plugins/*` を新規に多数追加、`src/vendor/hermes-ui/` に
      Hermes Desktop の UI component を vendor 同梱)。権限の広い変更なので記録する:
  - plugin の一覧・取得元はユーザー自身の dashboard (`/api/plugins/
    conduit_push/desktop-plugins`、無ければ `/api/desktop-plugins/*`) で、
    Conduit 側に新しい外部 fetch 先は無い
  - **既定はすべて off** (`$plugins` の `enabled` は localStorage の
    `conduit.hermesPlugins.v1` に載っているものだけ)。ユーザーが 1 つずつ明示的に
    on にしたときだけ読み込む
  - 読み込みは `URL.createObjectURL(new Blob(...))` を `import()` する形で、
    import できる specifier を `@hermes/plugin-sdk` / `react` /
    `react/jsx-runtime` / `react/jsx-dev-runtime` に制限する
    (`plugins/imports.ts` の `rewriteImports`)。ただしその file 自身が
    "a tripwire for honest plugins ... and no sandbox" と書いているとおり、
    **sandbox ではない**。on にした plugin は window と同じ権限を持つ
  - そのため `src/renderer/index.html` の CSP が `script-src 'self'` ->
    `script-src 'self' blob:` に緩和された (blob URL の module を読むため。
    compare の `+1/-1` はこの 1 行)。`default-src` / `connect-src` は `'self'` の
    ままで、外部 origin への読み込みは増えていない
  - plugin を on にすると `tailwindcss` (新規 dependency) を renderer 側で
    compile して `@scope` で plugin の surface に閉じて当てる。初回 on 時に遅延
    import される純 JS で、package 側の依存追加にはならない
  - `/opt` 配置・desktop entry・sandbox 設定への影響は無い (すべて renderer 側)
- [x] `src/renderer/**` の変更 (App.tsx +368/-65、components / state の大量追加、
      `src/renderer/src/styles/*.css`) はすべて `out/` に bundle される renderer 側で、
      packaging には影響しない
- [x] `src/shared/strings.json` (+1128/-48) は文言のみ
- [x] `prepare()` / `package()` / `depends` / `optdepends` / `options` は 1.1.12 から
      1 行も変えていない (PKGBUILD の差分は `pkgver` と AppImage sha256 の 2 行のみ。
      `.deps.lock` も据え置き)
- [x] `makepkg --verifysource` が rc=0 で成功 (2026-12-10)。
      `Conduit-1.1.13-...AppImage` / LICENSE とも新規取得して Passed
- [ ] **未実施**: 1.1.13 の payload 展開と `DT_NEEDED` の再取得。この phase には
      squashfs (AppImage) を展開するツールが無い (`archive_list` /
      `archive_extract` / `binary_scan` はいずれも tar 前提で
      "This does not look like a tar archive" で失敗する。1.1.12 でも再確認済み)。
      判断材料は「`electron-builder.yml` が byte 同一」「`electron` の version が
      不変」「`asarUnpack` が空のまま」「native 依存の追加が無い」「サイズ増が
      4.2 MiB だけ」で、AppImage の中身の構成 (icon path / desktop file 名 /
      `chrome-sandbox` の有無 / native 依存) はこれらから決まるため、変化して
      いないと判断した。実物の確認は build 時の `makepkg` と install 検証で行う
- [ ] **残る不確実性 (実物で未確認)**: `dependencies` に入った `tailwindcss` 4.3.3 の
      compile API は、実際に動くとき native な `@tailwindcss/oxide` を要求しうる。
      1.1.13 の `package.json` には oxide が無く `asarUnpack` も空なので、bundle に
      native module が入る形ではないと判断したが、plugin のスタイル適用が実際に
      動くかは squashfs を展開できないため未確認。**packaging (depends / 配置) には
      影響しない**が、install 検証で plugin を 1 つ on にして見る

## 検証結果 (1.1.12、履歴)

- [x] source URL は upstream 公式 repo (`kaishi00/hermes-conduit-desktop`) の
      GitHub Release asset。domain / owner の変更なし。typosquat / mirror spoof なし
- [x] AppImage の sha256 が release API の asset digest と一致
      (`sha256:d95d4be4...`)。`fetch` で取得した生バイトの独立実測
      (180930987 bytes) および `makepkg --verifysource` (2026-12-08、rc=0、
      stale cache の reuse hint 無し、両 file とも新規ダウンロード) の両方で一致
- [x] release の `latest-linux.yml` の version (`1.1.12`) と size (180930987) が
      asset と一致し、`path` / files の url も `Conduit-linux-x86_64.AppImage`
      のまま (x86_64 側の artifactName は不変)
- [x] 1.1.12 から linux-arm64 の AppImage asset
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
  - `desktopName: dev.conduit` は不変 -> `StartupWMClass` と `conduit://` handler は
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
- [ ] **未実施**: 1.1.12 の payload 展開と `DT_NEEDED` の再取得 (squashfs を
      展開するツールが無い。判断材料は `electron-builder.yml` byte 同一 /
      `electron.vite.config.mts` byte 同一 / `electron` の version 不変 /
      `asarUnpack: []` / `dependencies` が 1 つも変わっていない / サイズ増が
      64 KiB だけ)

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
      (`a279fd2ce1bb6cc5c21a8ff41893e3ea282cf2d2428cdc8dea9cba9475dd4aad`)
- [x] `electron.vite.config.mts` も 1.1.8 と **byte 同一**
      (`1314aad443e96985c4801232a76e8dadd83c8262d0087967fc4cc2d97a1e38da`)
- [x] `package.json` の差分は `dependencies` への **`mermaid` 12.3.0 の追加 1 行**
      (+ `version` の更新)。`electron-updater` 6.8.11 / `qrcode` 1.5.4 /
      `ws` 8.22.1 と `electron` 44.10.1 は据え置き (Chromium 側の更新なし)。
      `desktopName: dev.conduit` は不変。`scripts` に install / postinstall /
      動的 fetch の新規追加なし
- [x] AppImage のサイズが 134626700 -> 180865212 bytes (+約 46 MiB) に増えた。
      原因は `dependencies` に入った `mermaid` 12.3.0 と Markdown 描画系で、
      `MermaidDiagram.tsx` が `import('mermaid')` を初回描画まで遅延させている
      (純 JS。native module / install script ではない)。**`depends` の変更は不要**
- [x] `src/shared/updates.ts` の `updatesOff()` は不変
      (`platform === 'linux' && !appImage` -> `'linux-package'`)。wrapper が
      `APPIMAGE` を立てない設計は 1.1.11 でも有効
- [x] 新規 `src/renderer/src/components/MermaidDiagram.tsx` は Mermaid を
      `securityLevel: 'strict'` で初期化し、SVG を `dangerouslySetInnerHTML` で
      差し込む。upstream が明示的に選んだ設定で、renderer 側の表示だけ
- [x] `src/main/wallpaper.ts` は bot ごとの背景画像に拡張されたが、
      `wallpaperRequestFile()` が `conduit-file://background/` の host と
      `wallpaper.png` / `bot-<整数>.png` の形だけを通す。`userData/background/`
      配下に閉じている
- [x] **注意して見た点**: `src/main/browserSignins.ts` (+185/-21) がユーザー自身の
      Chrome / Edge / Brave / Chromium を「プロファイルのコピー上で hidden 起動」し、
      cookie を DevTools の pipe 経由で読む。1.1.11 で新規に入った権限の広い処理:
  - 起動はユーザーが明示的に頼んだときだけ (Settings > Browser > この computer)
  - Conduit 自身は cookie を復号しない。読み取りは `--remote-debugging-pipe` で
    Conduit が起動したプロセスとの pipe のみ (TCP port は開かない)
  - コピーした profile は cookie store だけを持ち、読み終わり次第削除する
  - ブラウザ本体は PATH などから見つけるのみで package 側の依存ではない
    (`depends` / `optdepends` の追加は不要)
  - package 時・build 時に走る処理ではない
- [x] macOS 専用の `appBoundSignins` は Linux では常に false 側で、Linux の分岐に
      影響しない
- [x] `prepare()` / `package()` / `depends` / `optdepends` / `options` は 1.1.8 から
      1 行も変えていない (PKGBUILD の差分は `pkgver` / `pkgrel` / AppImage sha256 の
      3 行のみ)
- [x] `makepkg --verifysource` が rc=0 で成功 (2026-12-06)
- [ ] **未実施**: 1.1.11 の payload 展開と `DT_NEEDED` の再取得 (squashfs を
      展開するツールが無い)

## これ以前の履歴 (1.1.8 まで)

1.1.8 / 1.1.7 / 1.1.5 / 1.1.4 / 1.1.3 の各 bump も同じ手順で確認している
(source URL が upstream 公式 repo の Release asset であること、release API の
asset digest と実測 sha256 の一致、`latest-linux.yml` の version / size の一致、
tag commit の GPG verification、`electron-builder.yml` の未変更、`package.json` の
依存差分、`makepkg --verifysource` の rc=0)。1.1.8 の時点で:

- `electron-builder.yml` は 1.1.7 と byte 同一 (`a279fd2c...`):
  `linux:` 節 (`target: [AppImage]` / `artifactName: Conduit-linux-${arch}.${ext}` /
  `category: Utility` / `syncDesktopName: true`)、`appId: dev.conduit.desktop`、
  `asarUnpack: []`、`extraResources` filter (`['tray*.png', 'app-icon-*.png']`)、
  `afterPack`
- `build/` 配下 (icon の元 file) も 1.1.8 と同一 blob -> icon path は有効なまま
- 1.1.8 の AppImage は 134626700 bytes、`sha256:3ac648f9...`。1.1.7 -> 1.1.8 の
  差分は 49 commit / 156 file

1.1.3 (初回 add) の要点: AUR 不在、release asset digest と独立実測の sha256 が
一致、tag commit は GPG verified。AppImage を展開して `/opt` + wrapper、
`APPIMAGE` を立てず self-update を止める。`chrome-sandbox` は setuid にしない。
`depends` は `DT_NEEDED` と dlopen (`libsecret-1.so.0`) から決定。
1.1.3 の build fix で、source の download cache が `git status` を汚して
post-build gate が publish を拒否したため、`LICENSE` を
`hermes-conduit-desktop-bin-LICENSE.txt` に rename し (`.gitignore` の
`pkgs/*/*.txt` で無視)、`.gitignore` に `pkgs/*/*.AppImage` を追加した
(成果物の中身は変わらない)。

各版の詳しい checklist と、1.1.12 以前の review 表は git 履歴を参照:
`git log -p -- pkgs/hermes-conduit-desktop-bin/REVIEW.md`

## install 検証で見る点 (1.1.13)

- desktop entry 名 (`dev.conduit.desktop`) と `StartupWMClass=dev.conduit` が
  1.1.13 でも一致し、Wayland の app_id / X11 の WM_CLASS が正しく解決されること
- 展開した `/opt/conduit-desktop` から起動し、`APPIMAGE` が立っていないため
  Settings > App > Updates が「この copy は自分で更新しない (linux-package)」と
  表示されること (self-update が走らないこと)
- **1.1.13 で新しく増えた機能は既定で無効**であることを確認する:
  - Control from Hermes: 触っていなければ `userData/cua-driver/` が作られず、
    trycua への download が走らないこと。on にした場合だけ、pin された
    0.52.0 の linux-x86_64 tarball を取得し sha256 を検査して展開すること
  - Hermes Desktop plugin: Settings で 1 つも on にしていなければ blob の
    module が読まれないこと。on にしたときにスタイル (tailwindcss) が当たるか
    は未確認なので、1 つ on にして表示を一度見る
- 1.1.11 の `browserSignins` は権限の広い処理 (ユーザーのブラウザの cookie を
  ブラウザ自身に復号させて読む) なので、勝手には走らないことを確認する。
  ブラウザは PATH 等から探すだけで package 側の依存ではない
- `dependencies` に `tailwindcss` / `radix-ui` / `react-query` などが増え、
  AppImage が 4.2 MiB 増えた。install 検証でディスク使用量と、Mermaid 図を含む
  返答の描画 (```mermaid ブロック) を一度確認する。`MermaidDiagram.tsx` は
  `securityLevel: 'strict'` 固定だが `dangerouslySetInnerHTML` を使うので、
  レンダリングの確認は省略しない
- 資格情報は `~/.config/Conduit/connection.json` に safeStorage の暗号文で入り、
  鍵は Secret Service (この環境では `pass-secret-broker`) が持つ。package 側で
  平文を扱うことはない

## 結論

**approve** — build host で `makepkg -s --sign --key 483D...` 可。
upstream の AppImage を展開して `/opt` に置き、wrapper から起動する。
self-update は upstream 側で無効になり、更新は `nvchecker` -> pkgver bump で行う。

1.1.13 は `electron-builder.yml` が byte 同一、`electron` の version /
`desktopName` / `updatesOff()` 判定がいずれも 1.1.12 と同一、`asarUnpack: []` の
まま、native 依存の追加が無いため、**pkgver と checksum の更新のみで足りる**
(`depends` の変更は不要)。`electron.vite.config.mts` の変更は renderer の alias
追加だけで、同梱物の構成は変わらない。

1.1.13 で増えた権限の広い処理は 2 つあり、いずれも**既定 off / ユーザーの明示操作
でのみ動く**ことを確認した (記録として残す):

1. `pcDriver` の Linux artifact 追加 = 実行時の動的 fetch (固定 URL + sha256 pin、
   宛先は `userData`)。pin は実測で一致を確認済み
2. Hermes Desktop plugin の実行 = dashboard から読んだ JS を blob module として
   import する。**sandbox ではなく**、on にした plugin は window と同じ権限を持つ。
   そのため renderer の CSP が `script-src` に `blob:` を許す形へ緩和された

どちらも `/opt` 配置・desktop entry・`chrome-sandbox` の方針には影響しないので、
package としては approve とする。plugin を on にした場合のスタイル適用だけは
install 検証で実物を見る。

## 更新履歴

- 2026-12-10 / 1.1.13-1 — Issue #911。pkgver と AppImage sha256 のみ更新。
  upstream 差分 85 commit / 300 file を確認。新規の Linux cua-driver fetch と
  plugin 実行基盤を記録 (いずれも既定 off)。`depends` は据え置き
- 2026-12-08 / 1.1.12-1 — Issue #900。pkgver と sha256 のみ更新。差分 49 commit /
  132 file。dashboard window と Wayland hotkey fallback
- 1.1.11 / 1.1.8 / 1.1.7 / 1.1.5 / 1.1.4 / 1.1.3 以前の詳細は上の
  「検証結果 (履歴)」「これ以前の履歴」と git 履歴を参照
