# hermes-conduit-desktop-bin review

## 状態

**review 済み、approve** (2026-12-17 / 1.2.1-1)

起動元の Issue は #934 (`1.2.0` -> `1.2.1`)。1.2.1 は `v1.2.0...v1.2.1` の
compare で範囲全体 (156 commit / 279 file) を確認している。

**open な PR は無い** (1.2.0 の PR は merge 済み)。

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
  - release: `v1.2.1` (published 2026-12-16T15:41:50Z、asset の uploader は
    `github-actions[bot]`。GitHub の "latest" が指す release でもある)
  - tag commit: `1c8775eff323882c7287653e2dfe170a86609c37`
    ("Version 1.2.1 (#1970)")。lightweight tag (ref が直接 commit を指す)
    - GitHub の verification は `verified: true` / `reason: valid`。
      payload の author は `Eric <github@milim.dev>`、committer は `GitHub
      <noreply@github.com>` (= web UI / CI 経由の署名済み commit)
- source:
  - `https://github.com/kaishi00/hermes-conduit-desktop/releases/download/v1.2.1/Conduit-linux-x86_64.AppImage`
  - `https://raw.githubusercontent.com/kaishi00/hermes-conduit-desktop/v1.2.1/LICENSE`
- sha256:
  - AppImage: `c0a17094aad512d51f091584d7ac7b43865e27c7d39963f46de39d3f58b288bf`
    (186612895 bytes)
  - LICENSE: `a79909e43affaf08d52a35ea44dfb52ee23fff5281eb241d2c97fca23bc5b91b`
    (1071 bytes。**1.2.0 の `48a9a6ac...` (1061 bytes) から変わった**)

## 検証結果 (1.2.1)

- [x] source URL は upstream 公式 repo (`kaishi00/hermes-conduit-desktop`) の
      GitHub Release asset。domain / owner の変更なし。typosquat / mirror spoof なし
- [x] AppImage の sha256 が release API の asset digest と一致
      (`sha256:c0a17094...`)。`fetch` で取得した生バイトの独立実測
      (186612895 bytes) および `makepkg --verifysource` (2026-12-17、rc=0、
      stale cache の reuse hint 無し、両 file とも新規ダウンロード) の両方で一致
- [x] release の `latest-linux.yml` の version (`1.2.1`) と size (186612895) が
      asset と一致し、`path` / files の url も `Conduit-linux-x86_64.AppImage`
      のまま (x86_64 側の artifactName は不変)
- [x] linux-arm64 の AppImage asset (`Conduit-linux-arm64.AppImage`、
      187802079 bytes、`sha256:dac94391...`) も引き続き同梱されている。この package は
      `arch=('x86_64')` のままで、source も x86_64 asset を指すので影響なし
      (`[nekono]` は `repo/x86_64/` のみ配信する方針)
- [x] asset の uploader は `github-actions[bot]`。release は CI workflow が tag から
      作る draft を人間が publish する運用 (`electron-builder.yml` の
      `releaseType: draft`、`.github/workflows/release.yml` も 1.2.0 から未変更)。
      tag commit は GPG verified
- [x] pre-release ではない (GitHub の latest release が `v1.2.1`)。beta ではなく
      通常 release なので nvchecker の誤検知ではない
- [x] **LICENSE の差分を確認** (+1/-1):
      `Copyright (c) 2026 Eric` -> `Copyright (c) 2026 Hermes Conduit`。
      MIT の本文 (許諾・条件・免責) は 1 行も変わっていない。権利者表記が
      個人名から product 名 (`Hermes Conduit`) に変わっただけで、license は MIT のまま。
      tag `v1.2.1` の `LICENSE` をそのまま source にして sha256 で pin した
- [x] `electron-builder.yml` の差分は **1 行のみ** (+1/-1):
      `copyright: Copyright © 2026 kaishi00` -> `Copyright © 2026 Hermes Conduit`。
      `linux:` 節 (`target: [AppImage]` / `artifactName: Conduit-linux-${arch}.${ext}` /
      `category: Utility` / `syncDesktopName: true`)、`appId: dev.conduit.desktop`、
      `asarUnpack: []`、`afterPack`、`protocols` (schemes: `conduit`)、
      `files: [out/**, package.json]`、`extraResources` の filter、
      `publish` (owner/repo/releaseType) はいずれも不変
      (1.2.0 = `62c753e8...`、1.2.1 = `e33528aa...`)
- [x] `electron.vite.config.mts` は **1.2.0 から未変更** (sha256 `16861ccf...` が同一)。
      preload の 5 entry / renderer の 3 entry / `isolatedEntries: true` /
      `externalizeDeps: true` はそのまま -> `out/` 配下の構成も不変で、
      `/opt/conduit-desktop` の直下構造 (conduit-desktop 実行 file /
      chrome-sandbox / resources) は変わらない
- [x] `package.json` の差分は 3 行 (+3/-2):
  - `"version": "1.2.0"` -> `"1.2.1"`
  - `"author": "kaishi00"` -> `"author": "Hermes Conduit"`
  - `scripts` に `"build:host": "vite build -c vite.host.config.mts"` を追加
  - **`dependencies` は 1.2.0 と完全に同一** (`@tanstack/react-query` 5.108.7 /
    `@vscode/codicons` 0.0.46-24 / `class-variance-authority` 0.7.1 / `clsx` 2.1.1 /
    `electron-updater` 6.8.11 / `mermaid` 12.3.0 / `nanostores` 1.5.5 / `qrcode` 1.5.4 /
    `radix-ui` 1.7.0 / `tailwind-merge` 3.7.0 / `tailwindcss` 4.3.3 / `ws` 8.22.1)。
    **1.2.1 では依存の追加・削除がゼロ**
  - `devDependencies` も完全に同一 (`electron` 44.10.1 / `electron-builder` 26.18.1 /
    `electron-vite` 6.0.0 / `vite` 8.3.5 / `typescript` 6.0.3 / `react` 19.3.1 /
    `pdfjs-dist` 6.5.438 / `playwright` 1.63.0 など)。出荷物には入らない
    (`asarUnpack: []` のまま)
  - **Chromium 側の更新なし** (`electron` 44.10.1 据え置き)
  - `desktopName: dev.conduit` は不変 -> `StartupWMClass` と `conduit://` handler は
    そのまま有効
  - `scripts` の既存 entry (`package` / `package:linux` / `install:linux-desktop` など)
    は不変。install / postinstall / prepare / 動的 fetch の新規追加なし。
    追加された `build:host` は開発・CI 用で、`pnpm package`
    (`npm run build && electron-builder --publish never`) からは呼ばれない
- [x] AppImage のサイズは 186407664 -> 186612895 bytes (+205,231 bytes ≈ 200 KiB)。
      依存の追加がゼロであることと合わせ、変化は `app.asar` (アプリ本体の JS/CSS)
      に閉じていると判断できる。**native binary の追加ではないので `depends` の
      変更は不要**
- [x] `src/renderer/index.html` の CSP は **1.2.0 から未変更**
      (compare のファイル一覧に現れない。実 file も 1.2.0 と同じ内容で、
      `script-src 'self' blob:` / `connect-src 'self'` / `default-src 'self'` /
      `media-src ... http://127.0.0.1:*` のまま)。外部 origin への緩和は増えていない
- [x] `src/main/pcDriver.ts` は **1.2.0 と byte 同一** (sha256 `6bc5ffb7...`)。
      `DRIVER_VERSION` は `0.52.0` のまま、`ARTIFACTS` の sha256 pin
      (linux-x64 = `55c99ec4...`) も不変。取得先は
      `https://github.com/trycua/cua/releases/download/cua-driver-rs-v0.52.0/` の
      固定 asset で、取得バイトの sha256 を照合してから展開する。宛先は
      `userData/cua-driver/<version>/` で `/opt` や `/usr` には置かない
- [x] `resources/studio-mcp.js` は **1.2.0 と byte 同一** (sha256 `2a668b5a...`)。
      Linux での起動は `process.execPath` (= `/opt/conduit-desktop/conduit-desktop`)
      を `ELECTRON_RUN_AS_NODE=1` で起動する形のまま
      (`src/main/studio/bridgeLaunch.ts`、これも compare の一覧に現れない = 未変更)。
      wrapper (`/usr/bin/conduit-desktop`) を経由しないので `APPIMAGE` は立たない
- [x] `src/main/updates.ts` / `src/shared/updates.ts` は compare のファイル一覧に
      現れない = 未変更。`updatesOff()` の `platform === 'linux' && !appImage` ->
      `'linux-package'` はそのままなので、wrapper が `APPIMAGE` を立てない設計は
      1.2.1 でも有効
- [x] `build/icon.png` は 1.2.0 と byte 同一 (sha256 `e89eca0d...`、818228 bytes、
      1024x1024 RGBA)。`package()` が使う icon path
      (`usr/share/icons/hicolor/1024x1024/apps/conduit-desktop.png`) と
      desktop entry 名 (`dev.conduit.desktop`) は有効なまま
- [x] **今回の新規コード (1.2.0 からの追加) を確認**。156 commit / 279 file のうち、
      目立つ新規 module は次の 4 群:
  - **`src/host/**` (host engine) と `vite.host.config.mts` / `scripts/host-engine-smoke.mjs`**:
    Studio の engine を Hermes host 側の Node で動かすための bundle。
    `vite.host.config.mts` の出力先は `out/host/studio-engine.mjs` で、
    **`pnpm build:host` を実行したときだけ生成される**。`pnpm package` は
    `pnpm build` (= `electron-vite build`) しか呼ばないので、release workflow が
    作る AppImage には入らない。`electron-builder.yml` の `files: [out/**]` は
    そのままだが、`out/host` が無ければ何も増えない。**この package の
    `/opt` 配置には影響しない** (ビルド時に `build:host` を走らせる運用は無い)
  - **`src/main/studio/mirror.ts` / `hostFilms.ts` / `move.ts` / `acts.ts` / `films.ts`**:
    Studio の film を「本人の Hermes host」へミラー / 往復させる経路。
    宛先は既存の接続 (`link`, dashboard) 上の
    `/api/plugins/conduit_push` で、**外部サービスではない**
    (module 冒頭のコメントに「never on a service outside their machines」と明記)。
    送る内容は film の record と phone 再生用の proxy で、`forRemote()` が
    ローカル絶対 path / loopback URL を落としてから送る。ユーザー操作が起点
  - **`src/main/sharedBrowserFiles.ts`**: bot が shared browser の page に
    「自分の file を upload する」ための経路。host 上のファイルを dashboard の
    file route 経由で **Conduit のデータ folder 配下にコピーし**、Chromium の
    DevTools protocol (`DOM.setFileInputFiles` / `Page.setFileIntercept...`) で
    file field に流し込む。1 回 10 file / 200 MiB 上限、24 時間で sweep、
    app 終了時に全消し。**権限は広いが、bot が選んだ host file を bot の操作で
    上げるだけで、ユーザー操作なしには走らない**。package 側の配置・depends には
    影響なし
  - **`src/main/petWindows.ts` / `src/shared/petWindows.ts`** (renderer 側は
    `FloatingPet.tsx` / `usePetRoam.ts` / `state/pets*.ts` など多数):
    bot ごとの pet を frameless の常時最前面 window に pop out する機能。
    Linux では `transparent: process.platform !== 'linux'` で透過を切り
    (既存の Quick Ask と同じ扱い)、`contextIsolation: true` / `sandbox: true` /
    `nodeIntegration: false`。window 位置は `userData/pet-windows.json` に保存。
    **`/opt` 配置・desktop entry・sandbox 方針への影響なし**
- [x] `src/main/oidc.ts` の差分 (+26/-2) を確認: refresh が **通信路上で
      失われた** 場合 (`error.lost`) に限り、1 秒待って 1 回だけ再送する
      (`refreshOidc` / `retryDelayMs = 1000`)。Hermes が既に grant を rotate した
      場合に IdP の短い grace で拾い直すため。Hermes が返した拒否 (400/401) は
      再送しない。認証情報の送り先・`nativeEndpoint` の検証 (HTTPS 必須 /
      redirect を追わない / userinfo 禁止) は不変。**supply-chain 上の懸念なし**
- [x] `src/main/pcControl.ts` の差分 (+70/-14): Control from Hermes の
      「同じ bot の Stop を Run on this computer 側にも効かせる」ための
      `controlUsed` / `screenUses` の連携。off by default / bot ごとの許可 /
      chat ごとの ask / 12 時間 grant という枠組みは不変
- [x] `src/main/thisComputer.ts` の差分 (+87/-14): 同じく `cua-driver` を呼ぶ
      command を画面使用として扱い、Control 側の bar と Stop を共有する変更。
      既定 off・bot ごとの tick・chat ごとの ask は 1.2.0 のまま
- [x] `.github/workflows/ci.yml` の差分 (+6/-0) は `build:host` と
      node 20 での `scripts/host-engine-smoke.mjs` の実行を足しただけ。
      権限 (`contents: read`) / secret の扱いは不変。`release.yml` は未変更
- [x] `prepare()` / `package()` / `depends` / `options` / `optdepends` は
      1.2.0 から 1 行も変えていない。PKGBUILD の差分は `pkgver`、AppImage sha256、
      LICENSE sha256 の 3 点のみ
- [x] `.deps.lock` は据え置き (depends が変わっていないため snapshot も不変)
- [x] `makepkg --verifysource` が rc=0 で成功 (2026-12-17)。
      `Conduit-1.2.1-...AppImage` / LICENSE とも新規取得して Passed
- [ ] **未実施 (1.1.12 から継続)**: 1.2.1 の payload 展開と `DT_NEEDED` の再取得。
      この phase には squashfs (AppImage) を展開するツールが無い
      (`archive_list` / `archive_extract` / `binary_scan` はいずれも tar 前提で
      "This does not look like a tar archive" で失敗する)。判断材料は
      「`electron-builder.yml` の `linux:` 節と `asarUnpack` が不変」
      「`electron` の version が不変」「`package.json` の dependencies が完全一致」
      「サイズ増が 200 KiB だけ」「`electron.vite.config.mts` が byte 同一」で、
      AppImage の中身の構成 (icon path / desktop file 名 / `chrome-sandbox` の
      有無 / native 依存) はこれらから決まるため、変化していないと判断した。
      実物の確認は build 時の `makepkg` と install 検証で行う
- [ ] **残る不確実性 (実物で未確認)**: Studio の render が PATH 上の FFmpeg を
      実際に拾って動くか (1.2.0 から継続)。**packaging には影響しない**が、
      install 検証で `ffmpeg` を入れて Studio の render を 1 本走らせて見る
- [ ] **残る不確実性 (今回の新規)**: `sharedBrowserFiles.ts` が host から
      コピーした file を置く folder の実際の path と permission は module 単位でしか
      追えていない (呼び出し側 `src/main/index.ts` の `copyDown` の root を
      確認し切れていない)。**package の配置には影響しない** (userData 配下の
      想定)。install 検証で shared browser の upload を 1 回試して確認する

## 検証結果 (1.2.0、履歴)

1.2.0 の詳細な checklist (190 commit / 300 file の全数確認、ffmpeg の optdepends 追加、
Studio の新規同梱評価、`thisComputer` の bash 実行の評価など) は当時の
REVIEW.md に記載がある。**この file は 1.2.1 の review で書き直したため、
1.2.0 以前の節は git history に残っている**
(`git log -- pkgs/hermes-conduit-desktop-bin/REVIEW.md` で参照)。要点だけ残す:

- 1.2.0: `0c4159afefed098af481cc75174b599a16f5bac4b2f8a6b0574c5c5558f5e868`
  (186407664 bytes)。tag commit `2d8e71d5a220bf55964e89c3d44a8b9b7b20ae99`。
  `optdepends` に `ffmpeg` を追加。`depends` 変更なし
- 1.1.13: `cce230f3...` (185297244 bytes)。tag commit `7129354b...`。
  `depends` 変更なし。`pcDriver.ts` で Control from Hermes が Linux 対応になり、
  pin 済み cua-driver を `userData` 配下に download する経路が入った
  (1.2.1 でも同じ version / pin のまま)
- 1.1.12: `d95d4be4...` (180930987 bytes)。linux-arm64 asset が増えた
- 1.1.11 以前: `git log` を参照
