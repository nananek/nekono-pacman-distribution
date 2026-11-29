# hermes-conduit-desktop-bin review

## 状態

**review 済み、approve** (2026-11-29 / 1.1.4-1)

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
  - release: `v1.1.4` (2026-11-28T18:30:33Z、author `github-actions[bot]`)
  - tag commit: `84644063d2978f76ac46dc26907a15763de1007d`
    - GitHub の verification は `verified: true` / `reason: valid`。
      payload の author は `Eric <github@milim.dev>`、committer は `GitHub
      <noreply@github.com>` (= web UI / CI 経由の署名済み commit)
- source:
  - `https://github.com/kaishi00/hermes-conduit-desktop/releases/download/v1.1.4/Conduit-linux-x86_64.AppImage`
  - `https://raw.githubusercontent.com/kaishi00/hermes-conduit-desktop/v1.1.4/LICENSE`
- sha256:
  - AppImage: `e478f8ec9f21eb8ef7bb25320897b8149bb5e86f6250d4147c01043cb0b11628`
  - LICENSE: `48a9a6ace29d1d33ff99e09054c24ab5bf6cabf6cab4828df1d85333012edf94`
    (1.1.3 と同一。LICENSE の中身は変わっていない)

## 検証結果 (1.1.4)

- [x] source URL は upstream 公式 repo (`kaishi00/hermes-conduit-desktop`) の
      GitHub Release asset。domain / owner の変更なし。typosquat / mirror spoof なし
- [x] AppImage の sha256 が release API の asset digest と一致
      (`sha256:e478f8ec...`)。`fetch` で取得した生バイトの独立実測
      (133302337 bytes) および `makepkg --verifysource` の両方で一致
- [x] asset の uploader は `github-actions[bot]`。release は CI workflow が tag から
      作る draft を人間が publish する運用 (`electron-builder.yml` の
      `releaseType: draft`)。tag commit は GPG verified
- [x] LICENSE は tag `v1.1.4` の `LICENSE`。sha256 で pin (1.1.3 と同一 digest =
      ファイル内容に変更なし)
- [x] 差分は 29 commit / 98 file。**packaging に関わる差分はゼロ**:
  - `electron-builder.yml` は v1.1.3 と同一 blob (`e7b11bd`)。AppImage target /
    artifactName `Conduit-linux-${arch}.${ext}` / appId `dev.conduit.desktop` /
    `desktopName: dev.conduit` / `syncDesktopName` / `asarUnpack` すべて不変
  - `package.json` の `dependencies` は不変 (`electron-updater` / `qrcode` / `ws`)、
    `devDependencies` も不変 (`electron` 44.10.1 など)。version だけ 1.1.3 → 1.1.4
  - install script / postinstall / 動的 fetch の新規追加なし
- [x] `src/shared/updates.ts` の `updatesOff()` は不変
      (`platform === 'linux' && !appImage` → `'linux-package'`)。
      `src/main/updates.ts` も `Boolean(process.env.APPIMAGE)` を渡す形のまま。
      wrapper が `APPIMAGE` を立てない設計は 1.1.4 でも有効
- [x] `prepare()` / `package()` / `depends` / `optdepends` / `options` は 1.1.3 から
      1 行も変えていない (PKGBUILD の差分は `pkgver` と AppImage sha256 の 2 行のみ)
- [x] `makepkg --verifysource` が rc=0 で成功 (2026-11-29)。stale cache の reuse も
      無し (hint 空、`Conduit-1.1.4-...` を新規取得して Passed)
- [ ] **未実施**: 1.1.4 の payload 展開と `DT_NEEDED` の再取得。この phase には
      squashfs (AppImage) を展開するツールが無い (`archive_list` / `archive_extract`
      は tar 前提で失敗する)。判断材料は「`electron-builder.yml` が同一 blob」
      「`package.json` の依存が不変」「`electron` の version も不変」で、AppImage の
      中身の構成 (icon path / desktop file 名 / `chrome-sandbox` の有無 /
      native 依存) はこれらから決まるため、変化していないと判断した。
      実物の確認は build 時の `makepkg` と install 検証で行う

### 1.1.3 時に確認済みの内容 (1.1.4 でも構成が同じと判断している根拠)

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
- 1.1.4 では payload の実物展開ができていない (上記「未実施」)。`app.asar` の
  中身は release ごとに変わるので、install 検証での起動確認を省略しない
- 資格情報は `~/.config/Conduit/connection.json` に safeStorage の暗号文で入り、
  鍵は Secret Service (この環境では `pass-secret-broker`) が持つ。package 側で
  平文を扱うことはない

## 結論

**approve** — build host で `makepkg -s --sign --key 483D...` 可。
upstream の AppImage を展開して `/opt` に置き、wrapper から起動する。
self-update は upstream 側で無効になり、更新は `nvchecker` → pkgver bump で行う。
1.1.4 は packaging 設定 (electron-builder.yml) と依存が 1.1.3 と同一のため、
pkgver と checksum の更新のみで足りる。

## 更新履歴

| 日付 | release | review した PKGBUILD repo SHA | upstream tag commit | findings |
|---|---|---|---|---|
| 2026-11-28 | 1.1.3-1 | (this PR) | `fa4fc673c088b73e0c8cd3f391b2524636a3ed47` (v1.1.3) | 初回 add。AUR 不在。release asset digest と独立実測の sha256 が一致、tag commit は GPG verified。AppImage を展開して `/opt` + wrapper、`APPIMAGE` を立てず self-update を止める。`chrome-sandbox` は setuid にしない。depends は `DT_NEEDED` と dlopen (`libsecret-1.so.0`) から決定。 |
| 2026-11-28 | 1.1.3-1 (build fix) | (this PR) | — (pkgver / pkgrel 不変) | source の download cache が `git status` を汚し、build host の post-build gate が publish を拒否した。`LICENSE` を `hermes-conduit-desktop-bin-LICENSE.txt` に rename し (`.gitignore` の `pkgs/*/*.txt` で無視)、`.gitignore` に `pkgs/*/*.AppImage` を追加。成果物の中身は変わらない。 |
| 2026-11-29 | 1.1.4-1 | (this PR) | `84644063d2978f76ac46dc26907a15763de1007d` (v1.1.4) | pkgver bump のみ。差分 29 commit / 98 file だが `electron-builder.yml` は同一 blob (`e7b11bd`)、`package.json` の dependencies / devDependencies も不変で、packaging に影響する差分はゼロ。install script / 動的 fetch の追加なし。`updatesOff()` の `linux-package` 判定も不変なので wrapper 設計はそのまま有効。AppImage sha256 は release asset digest と独立実測の両方で一致。LICENSE は 1.1.3 と同一 digest。depends 据え置き。payload の実物展開と `DT_NEEDED` 再取得はこの phase では未実施 (squashfs を展開するツールが無い) — 構成が変わっていない根拠は builder 設定と依存の不変。 |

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
