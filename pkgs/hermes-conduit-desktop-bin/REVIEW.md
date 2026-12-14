# hermes-conduit-desktop-bin review

## 状態

**review 済み、approve** (2026-12-14 / 1.2.0-1)

起動元の Issue は #928 (`1.1.13` -> `1.2.0`)。1.2.0 は `v1.1.13...v1.2.0` の
compare で範囲全体 (190 commit / 300 file) を確認している。

**PR #880 (1.1.5 -> 1.1.6) は close 済み。** 1.1.6 の内容は 1.1.7 / 1.1.8 /
1.1.11 / 1.1.12 / 1.1.13 / 1.2.0 がすべて含んでおり、1.1.11 の merge で
supersede された (現在 open な PR は無い)。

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
  - release: `v1.2.0` (published 2026-12-14T01:23:31Z、asset の uploader は
    `github-actions[bot]`。GitHub の "latest" が指す release でもある)
  - tag commit: `2d8e71d5a220bf55964e89c3d44a8b9b7b20ae99`
    ("Version 1.2.0 (#1774)")。tag 解決は annotated tag 経由でこの commit を指す
    - GitHub の verification は `verified: true` / `reason: valid`。
      payload の author は `Eric <github@milim.dev>`、committer は `GitHub
      <noreply@github.com>` (= web UI / CI 経由の署名済み commit)
- source:
  - `https://github.com/kaishi00/hermes-conduit-desktop/releases/download/v1.2.0/Conduit-linux-x86_64.AppImage`
  - `https://raw.githubusercontent.com/kaishi00/hermes-conduit-desktop/v1.2.0/LICENSE`
- sha256:
  - AppImage: `0c4159afefed098af481cc75174b599a16f5bac4b2f8a6b0574c5c5558f5e868`
    (186407664 bytes)
  - LICENSE: `48a9a6ace29d1d33ff99e09054c24ab5bf6cabf6cab4828df1d85333012edf94`
    (1061 bytes。1.1.3 / 1.1.5 / 1.1.7 / 1.1.8 / 1.1.11 / 1.1.12 / 1.1.13 と
    同一。LICENSE の中身は変わっていない)

## 検証結果 (1.2.0)

- [x] source URL は upstream 公式 repo (`kaishi00/hermes-conduit-desktop`) の
      GitHub Release asset。domain / owner の変更なし。typosquat / mirror spoof なし
- [x] AppImage の sha256 が release API の asset digest と一致
      (`sha256:0c4159af...`)。`fetch` で取得した生バイトの独立実測
      (186407664 bytes) および `makepkg --verifysource` (2026-12-14、rc=0、
      stale cache の reuse hint 無し、両 file とも新規ダウンロード) の両方で一致
- [x] release の `latest-linux.yml` の version (`1.2.0`) と size (186407664) が
      asset と一致し、`path` / files の url も `Conduit-linux-x86_64.AppImage`
      のまま (x86_64 側の artifactName は不変)
- [x] linux-arm64 の AppImage asset (`Conduit-linux-arm64.AppImage`、
      187596841 bytes、`sha256:a380e74d...`) も引き続き同梱されている。この package は
      `arch=('x86_64')` のままで、source も x86_64 asset を指すので影響なし
      (`[nekono]` は `repo/x86_64/` のみ配信する方針)
- [x] asset の uploader は `github-actions[bot]`。release は CI workflow が tag から
      作る draft を人間が publish する運用 (`electron-builder.yml` の
      `releaseType: draft`)。tag commit は GPG verified
- [x] pre-release ではない (GitHub の latest release が `v1.2.0`)。beta ではなく
      通常 release なので nvchecker の誤検知ではない
- [x] LICENSE は tag `v1.2.0` の `LICENSE`。sha256 で pin (1.1.13 と同一 digest =
      ファイル内容に変更なし)
- [x] 差分は 190 commit / 300 file (v1.1.13 -> v1.2.0 の compare API)。
      **今回は `electron-builder.yml` が変更されている** (+2/-1)。1.1.12 / 1.1.13 では
      未変更だったので、今回は中身を実 file で確認した
      (1.2.0 = `62c753e899be0b74f745de4288141491aa0345c7d3ff407854052c44927057b4`、
      1.1.13 = `a279fd2ce1bb6cc5c21a8ff41893e3ea282cf2d2428cdc8dea9cba9475dd4aad`)
  - 差分は `extraResources` の `filter` に `'studio-mcp.js'`, `'studio-mcp.cmd'` を
    足した 1 行のみ (`['tray*.png', 'app-icon-*.png']` ->
    `['tray*.png', 'app-icon-*.png', 'studio-mcp.js', 'studio-mcp.cmd']`)。
    同梱される `resources/` に text file が 2 本増えるだけで、**`/opt` の配置・
    desktop entry 名・icon path には影響しない** (`package()` は appdir 全体を
    `cp -a` しているので、追加 file も自動的に同梱される)
  - `linux:` 節 (`target: [AppImage]` / `artifactName: Conduit-linux-${arch}.${ext}` /
    `category: Utility` / `syncDesktopName: true`)、`appId: dev.conduit.desktop`、
    `asarUnpack: []`、`afterPack`、`protocols` (schemes: `conduit`)、
    `files: [out/**, package.json]` はいずれも不変
  - `package()` が使う icon path (`usr/share/icons/hicolor/1024x1024/apps/
    conduit-desktop.png`) と desktop entry 名 (`dev.conduit.desktop`) は有効なまま。
    icon の元 file `build/icon.png` も 1.1.13 と byte 同一
    (`e89eca0d2a966fb9caad56f47aa34e0eecb835edfabb7a2a47073b3aeb5fbf7e`、
    818228 bytes。1024x1024 RGBA)
- [x] `electron.vite.config.mts` も変更あり (+8/-2)。
      1.1.13 = `2a6a2e47defa2492b02acd0aafdcfa63d3792445d8b838d0a46f9058e0734edd`、
      1.2.0 = `16861ccf5df2525e417a24359a9fa5b69f1b90174a8afcc7dd3bee24ec629e74`。
      差分は Studio 用の entry 2 本の追加:
  - preload の `rollupOptions.input` に `studio: src/preload/studio.ts`
    (既存の `index` / `wake` / `googleSignIn` / `benchPage` は不変)
  - renderer の `rollupOptions.input` を object に展開し `studio:
    src/renderer/studio.html` を追加 (既存の `index` / `wake` は不変)
  - `isolatedEntries: true` / `externalizeDeps: true` / renderer の出力先 `out/` も
    不変 -> 追加されるのは `out/` 配下の preload chunk と renderer の page で、
    いずれも `app.asar` の中 (`files: [out/**, package.json]`、`asarUnpack: []`)。
    **`/opt/conduit-desktop` の直下構造 (conduit-desktop 実行 file /
    chrome-sandbox / resources) は変わらない**
- [x] `package.json` の差分は **`version` の 1 行のみ**。v1.1.13 と v1.2.0 の全文を
      取得して比較 (sha256 `125ac5e7...` / `0a2ffb72...`、差分は version だけ):
  - `dependencies` は **完全に同一** (`@tanstack/react-query` 5.108.7 /
    `@vscode/codicons` 0.0.46-24 / `class-variance-authority` 0.7.1 / `clsx` 2.1.1 /
    `electron-updater` 6.8.11 / `mermaid` 12.3.0 / `nanostores` 1.5.5 / `qrcode` 1.5.4 /
    `radix-ui` 1.7.0 / `tailwind-merge` 3.7.0 / `tailwindcss` 4.3.3 / `ws` 8.22.1)。
    **1.2.0 では依存の追加・削除がゼロ**
  - `devDependencies` も完全に同一 (`electron` 44.10.1 / `electron-builder` 26.18.1 /
    `electron-vite` 6.0.0 / `vite` 8.3.5 / `typescript` 6.0.3 / `react` 19.3.1 /
    `pdfjs-dist` 6.5.438 / `playwright` 1.63.0 など)。出荷物には入らない
    (`asarUnpack: []` のまま)
  - **Chromium 側の更新なし** (`electron` 44.10.1 据え置き)
  - `desktopName: dev.conduit` は不変 -> `StartupWMClass` と `conduit://` handler は
    そのまま有効
  - `scripts` は完全に同一で、install / postinstall / prepare / 動的 fetch の
    新規追加なし。既存の `install:linux-desktop` は手動実行の開発用 script で、
    package 時には走らない
- [x] AppImage のサイズは 185297244 -> 186407664 bytes (+1,110,420 bytes ≈ 1.06 MiB)。
      依存の追加がゼロであることと合わせ、変化は `app.asar` (アプリ本体の JS/CSS) と
      `resources/` の text file 2 本に閉じていると判断できる。**native binary の
      追加ではないので `depends` の変更は不要**
- [x] `src/shared/updates.ts` は compare のファイル一覧に現れない = 未変更
      (v1.2.0 の実 file も sha256 `838a0d83...` で 1.1.13 と同一)。`updatesOff()` の
      `platform === 'linux' && !appImage` -> `'linux-package'` はそのままなので、
      wrapper が `APPIMAGE` を立てない設計は 1.2.0 でも有効
      (`src/main/updates.ts` も compare の一覧に現れない = 未変更。
      `appImage: Boolean(process.env.APPIMAGE)` を渡す形のまま)
- [x] `src/renderer/index.html` の CSP が 1 行だけ変更 (+1/-1):
      `media-src` に `http://127.0.0.1:*` が加わった
      (1.1.13 = `... media-src 'self' data: blob: conduit-file:; ...`、
      1.2.0 = `... media-src 'self' data: blob: conduit-file: http://127.0.0.1:*; ...`)。
      Studio の local server が配る video/audio を `<video>`/`<audio>` で再生するため。
      **`script-src` (`'self' blob:`) / `connect-src` (`'self'`) / `default-src`
      (`'self'`) はいずれも不変**で、外部 origin への読み込みは増えていない
      (loopback だけの緩和)
- [x] **注意して見た点 (1) — Conduit Studio が丸ごと新規に入った** (main 側に
      `src/main/studio/**` 約 40 module、`src/main/thisComputer*.ts`、
      `src/preload/studio.ts`、`src/renderer/src/studio/**`)。packaging と
      supply-chain への影響だけ整理する:
  - **外部 binary を同梱しない。FFmpeg は同梱せず、PATH から探す**
    (`src/main/studio/index.ts` の `findTools()` / `candidates()`)。Linux では
    `PATH` の各 dir に加えて `/usr/bin` / `/usr/local/bin` / `/opt/homebrew/bin`
    を見て、`ffmpeg -version` と `ffprobe -version` が動くものだけ採用する。
    見つからない場合の文言は「Install it with your package manager」。upstream の
    README も Studio の節で「Renders need FFmpeg on the computer(`winget install
    Gyan.FFmpeg`、`brew install ffmpeg`、or your package manager)」と明記している。
    -> **アプリ本体は FFmpeg 無しでも起動・動作する** (Studio の render だけが
    できない) ので `depends` ではなく **optdepends に `ffmpeg` を追加**した
  - `resources/studio-mcp.js` / `studio-mcp.cmd` は追加された MCP bridge。
    Linux では `bridgeEntry()` が `process.execPath` (= `/opt/conduit-desktop/
    conduit-desktop`) を `ELECTRON_RUN_AS_NODE=1` で起動する形なので、wrapper
    (`/usr/bin/conduit-desktop`) を経由しない。`APPIMAGE` は立たないため
    electron-updater の懸念は無い (`src/main/studio/bridgeLaunch.ts`)
  - Studio の local server は module の冒頭コメントで「127.0.0.1 only, behind a
    key written to a file only this user can read (endpoint.json)」と書かれている。
    `POST /mcp` は `x-studio-agent` header で agent を識別する
  - render に使う外部 agent (Codex / Claude Code) は PATH から探すだけ
    (`MIN_CODEX` 0.160.0)。インストールも自動更新もしない。ユーザーが
    「Bring in an agent」を押したときだけ起動する。package 依存ではない
  - Studio 自体は Settings で切れる (README: 「if you don't make videos, turn it
    off in Settings」)。既定で勝手に render は走らない
  - **`/opt` 配置・desktop entry・sandbox 設定への影響は無い** (`chrome-sandbox`
    を setuid にしない方針も不変。Studio の window は
    `contextIsolation: true` / `sandbox: true` / `nodeIntegration: false`)
- [x] **注意して見た点 (2) — "Run on this computer" で bash script を実行する**
      (新規 `src/main/thisComputer.ts` / `thisComputerExec.ts`)。権限が広いので記録:
  - 既定は off。Settings で明示的に on にし、さらに dashboard ごと・bot ごとに
    tick した相手だけ。各 chat が最初に Allow Once / Allow in This Chat /
    Don't Allow を聞き、grant は 12 時間で失効する。Stop / off / untick で
    grant を取り消し、走っている command も止める
  - 実行に使う shell は `/bin/bash` / `/usr/bin/bash` / `/opt/homebrew/bin/bash`
    の順に探し、`bash -c` (`-lc`) で起動する。**Arch base に `bash` があるので
    `depends` の追加は不要**(Windows の Git Bash 要件は Linux には無関係)
  - package 時 / build 時には一切走らない。ユーザーが明示的に許可したときだけ
- [x] **注意して見た点 (3) — 新しい実行時の書き込み先**: Studio は
      `~/.conduit/studio-endpoint.json` を $HOME 直下の dot-dir に書く
      (`src/main/studio/index.ts` の `homeEndpointFile()`。Windows の Claude
      desktop が AppData を私物化する問題への回避策と明記されている)。
      XDG 的には `$XDG_STATE_HOME` 配下が望ましいが、これは app 自身のデータで
      pacman 管理外。**package 側の対応は不要**。ファイル permission は
      `writeFileSync` の既定 (umask 依存、通常 0644) で書かれる経路が見えており、
      コメントの "only this user can read" とは厳密には一致しない可能性があるが、
      **書き込み箇所そのものは未確認** (該当 module が大きく、該当行まで読めて
      いない)。install 検証で `ls -l ~/.conduit/` を見る
- [x] **注意して見た点 (4) — cua-driver の動的 fetch は据え置き**:
      `src/main/pcDriver.ts` の `DRIVER_VERSION` は `0.52.0` のまま、
      `ARTIFACTS` の sha256 pin (linux-x64 =
      `55c99ec4177170b1a440a5efd41e55bacae1e9fe257c96dcd9e5b81ef9085036`) も
      1.1.13 と同一。取得先は
      `https://github.com/trycua/cua/releases/download/cua-driver-rs-v0.52.0/` の
      固定 asset で、取得バイトの sha256 を照合してから展開する。宛先は
      `userData/cua-driver/<version>/` で `/opt` や `/usr` には置かない
- [x] `src/renderer/**` の変更 (App.tsx +230/-49、components / state / studio の
      大量追加) はすべて `out/` に bundle される renderer 側で、packaging には
      影響しない
- [x] `src/shared/strings.json` は compare の一覧に現れない (文言の変更なし。
      今回の i18n 追加は renderer 側の module 側で行われている)
- [x] `prepare()` / `package()` / `depends` / `options` は 1.1.13 から 1 行も
      変えていない。PKGBUILD の差分は `pkgver`、AppImage sha256、
      `optdepends` への `ffmpeg` 追加の 3 点のみ
- [x] `.deps.lock` は据え置き (`ffmpeg` は optdepends なので lock の対象外。
      lock は depends + makedepends のみを snapshot する)
- [x] `makepkg --verifysource` が rc=0 で成功 (2026-12-14)。
      `Conduit-1.2.0-...AppImage` / LICENSE とも新規取得して Passed
- [ ] **未実施 (1.1.12 から継続)**: 1.2.0 の payload 展開と `DT_NEEDED` の再取得。
      この phase には squashfs (AppImage) を展開するツールが無い
      (`archive_list` / `archive_extract` / `binary_scan` はいずれも tar 前提で
      "This does not look like a tar archive" で失敗する)。判断材料は
      「`electron-builder.yml` の `linux:` 節と `asarUnpack` が不変」
      「`electron` の version が不変」「`package.json` の dependencies が完全一致」
      「サイズ増が 1.06 MiB だけ」「新規 extraResources は text file 2 本」で、
      AppImage の中身の構成 (icon path / desktop file 名 / `chrome-sandbox` の
      有無 / native 依存) はこれらから決まるため、変化していないと判断した。
      実物の確認は build 時の `makepkg` と install 検証で行う
- [ ] **残る不確実性 (実物で未確認)**: Studio の render が PATH 上の FFmpeg を
      実際に拾って動くか。`findTools()` の探索順は `/opt/homebrew/bin` ->
      `/usr/local/bin` -> `/usr/bin` を PATH の後ろに足す形なので Arch では
      `/usr/bin/ffmpeg` が当たるはずだが、squashfs を展開できないため実物では
      未確認。**packaging には影響しない**が、install 検証で `ffmpeg` を入れて
      Studio の render を 1 本走らせて見る

## 検証結果 (1.1.13、履歴)

1.1.13 の詳細な checklist (85 commit / 300 file の全数確認、`pcDriver.ts` の
linux artifact 追加、Hermes Desktop plugin 実行の評価、`tailwindcss` の
`@tailwindcss/oxide` に関する未確認事項など) は当時の REVIEW.md に記載がある。
**この file は 1.2.0 の review で書き直したため、1.1.13 以前の節は
git history に残っている** (`git log -- pkgs/hermes-conduit-desktop-bin/REVIEW.md`
で 1.1.13 時点の版を参照)。要点だけ残す:

- 1.1.13: `cce230f379e1b0921178c945cb471356e7b9f2c02c94cbf04609f22eef993dcf`
  (185297244 bytes)。tag commit `7129354b34b42d04390d4ab34e2f724b00633d67`。
  `depends` 変更なし。`pcDriver.ts` で Control from Hermes が Linux 対応になり、
  pin 済み cua-driver を `userData` 配下に download する経路が入った (1.2.0 でも
  同じ version / pin のまま)
- 1.1.12: `d95d4be4...` (180930987 bytes)。linux-arm64 asset が増えた
- 1.1.11 以前: `git log` を参照
