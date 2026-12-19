# 新規 package の追加

broker 経由では管理4ファイル (`PKGBUILD` / `REVIEW.md` / `.SRCINFO` / `.deps.lock`) しか
書けず、README、`nvchecker.toml`、`.gitignore`、`AGENTS.md` の編集と補助ファイルの
配置はできない。調査は接続する harness 側の実行環境で行い、管理4ファイルは
`fs_write` で作る。
残りの配線は手動経路で行い、Deploy key で直接 push するのは user の明示指示が
ある場合だけ。broker だけで進めようとして配線を省かない。

## Step 0: 追加してよいか

- user が名指しで依頼した package か。
- Arch 公式 (core / extra / multilib) に既にあれば入れる意味が薄い。
  接続する harness 側で公式 repo の有無を確認する。既に `[nekono]` にあるものは
  `pkgs/` の一覧で分かる。
- 命名は AUR の package 名をそのまま使う。`<name>` と `<name>-bin` は基本どちらか片方。
  `-git` (rolling) は避け、upstream の tag を pin する。自家 fork は
  `<name>-nekono` の前例がある。
- prebuilt binary を配るか、from-source かといった性質が依頼文で決まっていなければ聞く。

## Step 1: AUR の内容を取得する

接続する harness 側の実行環境で AUR の PKGBUILD 一式を取得し、maintainer の
履歴を確認する。
maintainer が最近交代している、orphan からの再取得、直近で source URL の domain が
変わった、といった点は supply-chain の警戒信号として REVIEW.md に記録し、user に報告する。
fork 元の AUR commit を控える。

## Step 2: review

`AGENTS.md`「Review 手順」の全項目を確認する。AUR の値を鵜呑みにしない。

- [ ] `source` の URL が upstream の official path で、typosquat や domain spoof が無い。
      upstream の公式 release ページと照合した。
- [ ] sha256 (または sha512) で pin されている。`SKIP` は不可。値は自分で取得して
      実測し、upstream 公開 checksum があれば照合した。
- [ ] `prepare()` / `build()` / `package()` に curl / wget / exec / eval /
      pipe-to-shell / 動的 fetch が無い。
- [ ] `depends` / `makedepends` が妥当。prebuilt binary なら `binary_scan` の
      NEEDED で実際の依存を確認した。
- [ ] `prepare()` の patch の中身が合理的。
- [ ] `*.install` の hook の中身を確認した。
- [ ] secret の混入が無い。
- [ ] 落とし穴 (`AGENTS.md` #1–7) を確認した。`pip install` の動的取得、
      prebuilt bundle の Python ABI 不一致、multi-volume 7z、環境依存の source 分岐
      (禁止。variant pkg を別 pkgname にする)、prepare 専用 tool は makedepends のみ、
      自前 file の sha256 pin、`direct_url.json` 削除、prebuilt `.so` 同梱なら
      `options=(!strip !debug)`、自前 tarball の `--mtime` に固定 UTC 日付を書かない。
- [ ] `arch` は配信対象の x86_64 で build できる形にする。`arch=('any')` は可で、
      他 arch の併記が既存 pkg にあるように、併記自体は残してよい。
      `pkgver` は literal で書く。変数展開を含むと upstream 検知が比較できず、
      Issue が立たなくなる。

懸念があればここで止まって user に報告する。改変が必要な箇所 (AUR との意図的 diff) は
PKGBUILD にコメントで理由を残し、REVIEW.md の「依存方針」等に「なぜ AUR と違うか」を書く。

## Step 3: 管理4ファイルを作る

| file | 作り方 |
|---|---|
| `PKGBUILD` | AUR fork に必要な改変を加えたもの |
| `.SRCINFO` | PKGBUILD と同期させる。build の cross-dep と split pkg の pkgname はここから読まれる |
| `REVIEW.md` | 下記 |
| `.deps.lock` | 下記 |

`LICENSE`、`*.install`、自前 service / sysusers 等の補助ファイルは `fs_write` では
置けない。手動経路で配置する。AUR から持ってきた補助ファイルは、AUR の取得物と
byte 単位で一致することを確認する。意図的に変える場合は、その理由を PKGBUILD の
コメントと REVIEW.md に残す。自前 file は sha256 を `sha256sums` に pin する。
補助ファイルが要る pkg は、broker 経路だけでは追加を完了できない。

### REVIEW.md

似た性質の既存 pkg の REVIEW.md を雛形にする。prebuilt binary は `localsend-bin` /
`electron37-bin` / `voicevox-bin`、C の from-source は `pam_pkcs11` / `sane-nekono`、
自家 pkg は `purrmit` / `pass-secret-broker` が現行の例。

節は、状態 (review 済み / approve の日付)、用途、Source (AUR URL と commit、
maintainer、upstream URL、tag commit)、検証結果 (Step 2 の確認と実測した sha256)、
依存方針 (AUR との意図的 diff と理由)、更新履歴とする。更新履歴は表形式で、
初回行の SHA 欄には `(this PR)` と書く。将来の bump で何をどう検証するかも書いておく。

### `.deps.lock` の初期化

これが無い、または空だと `bin/check-deps` はその pkg を監視しない。
`.SRCINFO` の depends と makedepends の pkgname (version 制約を除く) について、
Arch 公式 repo にあるものだけ `name=version` を書き、それ以外は
`# MISSING <name>  -- <理由>` 行にする。header には、監視主体が `bin/check-deps`
であることと、元が `.SRCINFO` であることを書く。

`pacman -Si` が使える手動経路の環境では、次の形で初期化する。build host の
`pacman.conf` には `[nekono]` があり、`pacman -Si` が `[nekono]` 内の pkg も
解決してしまう。そのため Repository は core / extra / multilib に限る。
version は `Version` 行を丸ごと取り、epoch の `:` で切らない。

```sh
lock_line() { local dep=$1 out repo ver
  out=$(LC_ALL=C pacman -Si "$dep" 2>/dev/null) || { echo "# MISSING $dep  -- not found by pacman -Si (virtual provide / AUR-only)"; return; }
  repo=$(sed -n 's/^Repository *: *//p' <<<"$out" | head -1); ver=$(sed -n 's/^Version *: *//p' <<<"$out" | head -1)   # epoch の ':' を切らない
  case "$repo" in core|extra|multilib) echo "$dep=$ver";; *) echo "# MISSING $dep  -- repo=$repo (not Arch official)";; esac; }
{
  echo "# Snapshot of Arch official repo versions for depends + makedepends of <name>."
  echo "# Auto-generated and updated by bin/check-deps (daily-ops)."
  echo "# Source: pkgs/<name>/.SRCINFO (depends + makedepends entries)."
  echo "# Format: 1 line per package: <name>=<full-version>"
  echo
  awk '/^[[:space:]]*(depends|makedepends) = /{sub(/^[[:space:]]*(depends|makedepends) = /,""); sub(/[<>=].*$/,""); print}' pkgs/<name>/.SRCINFO \
    | sort -u | while read -r d; do lock_line "$d"; done
} > pkgs/<name>/.deps.lock
```

出力を目で確認する。epoch 付き version が `avahi=1:0.9rc5-1` のように丸ごと
入っていること。`# MISSING` 行は、監視対象外の理由を残す情報用コメントである。
理由は実態に合わせて書き換える (前例:
`# MISSING libigloo  -- nekono repo package (not in Arch official repos)`)。

公式 repo の現行 version が確認できない依存は、推測で version を書かない。
確認できない理由を添えて止まるか、`# MISSING` の理由が実態に合う場合だけそう書く。

## Step 4: repo への配線 (手動経路)

次は broker では編集できない。手動経路で行うか、能力不足として
`escalate` (`harness`) で渡す。

- `nvchecker.toml` に `[<name>]` section を追加する。section 名は `pkgs/` の
  ディレクトリ名と一致させる。
  - source の種別は、upstream の形に合わせて選ぶ。GitHub / GitLab の release を
    見るなら `source = "github"` 等に `use_latest_release = true` を付け、tag から
    prefix を除く場合は `prefix = "v"` 等を書く。release を切らない repo は
    `use_max_tag = true`、npm は `source = "npm"`、ページから拾うものは
    `source = "regex"`、scraper が要るものは `source = "cmd"` を使う。
  - `source = "jq"` は使わない。CI (`upstream-version-issue.yml`) には
    `python-jq` 等の追加 module が無く、失敗する (antigravity-cli で踏んだ)。
  - nvchecker が返す文字列が PKGBUILD の `pkgver` と完全一致するようにする。
    検出は文字列比較なので、`_` / `-` 等の差は `from_pattern` / `to_pattern` で
    揃える。URL / regex を `curl` 等で試して抽出結果が `pkgver` と一致することを
    手で確認し、その根拠を section のコメントに書く。`check_upstream` の
    dry-run で確認できる段階では、その結果でも一致を見る。
  - section を持たない pkg は upstream 更新が自動検知されない。自家 fork
    (`*-nekono`) には section を持たない前例がある。`sane-nekono` のように
    手動追従する場合は、その旨を REVIEW.md と最終報告に明記する。
- `README.md` の「配布パッケージ」に、該当カテゴリの表へ1行足す。
  列は「パッケージ / 作り方 / 役割」。
- `.gitignore` に、download した source が既存 pattern に拾われない形式なら
  pkg 個別 pattern を追加する。
- `AGENTS.md` の「PR review 時の個別事情」表に、pkgver が depends のどれかの
  version と sync する構造なら必ず追記する。書かないと、将来 bot の pkgrel bump PR を
  merge して旧 pkgver のまま rebuild される事故になる。

## Step 5: build 前に検証

経路によって、merge 前にできる検証が違う。どちらの経路でも
`bin/build-all <name>` は merge 前に実行しない。署名して `repo/x86_64/` の
db に登録してしまい、未承認の pkg が次の publish で配信され得るためである。

### broker 経路

`fs_write` で書けるのは `pkgs/<pkg>/` の管理4ファイル
(`PKGBUILD` / `REVIEW.md` / `.SRCINFO` / `.deps.lock`) だけで、README や
`nvchecker.toml` は触れない。検証は `pkg_verifysource` に `pkg` を渡して
sha256 を確認するところまでで、test build の tool は broker に無い。
build の成否は merge 後の `build_run` で初めて分かる。その前提を PR 本文と
最終報告に書く。

### 手動経路

手動経路では、merge 前に署名なしの test build まで行う。これは
`bin/build-all` とは別で、成果物を `repo/` に入れず、署名も db 登録もしない。

```sh
( cd pkgs/<name> && makepkg --verifysource )              # sha256 検証
( cd pkgs/<name> && makepkg -sfc --noconfirm )            # 署名なしの test build。-s は makedepends を sudo で入れる
rm -f pkgs/<name>/*.pkg.tar.zst                           # 成果物は repo/ に入れない (署名・db 登録は merge 後に build-all が行う)
git status --short                                        # stray file が add 対象に混ざっていないこと
```

sudo で止まったら user に伝える。手動経路で Deploy key を使って直接 push
するのは、user の明示指示がある場合だけである。

## Step 6: PR → 承認待ち

管理4ファイルだけなら `step_bump_pr` で PR を作れるが、Step 4 の配線が入らない
不完全な PR になる。配線まで含めた PR は手動経路で作る。

- commit message は `<name>: add new package` を1行目にし、何の pkg か、AUR の
  commit と pkgver、source URL と sha256 の独立実測、改変点と理由、depends の根拠、
  nvchecker の設定と pkgver との一致確認を書く。末尾に
  `Assisted-by: <harness> (<model>)` を付ける。
- PR 本文には概要、review 結果、AUR との diff、懸念、Test plan と、
  「user 承認待ち。merge 前に build・publish はしない」を書く。

PR を出したら user に review 結果を要約して報告し、承認を待つ。承認が出たら
`step_merge` または手動経路で merge し、`daily-ops` Phase 3 / 4
(`.agent/skills/daily-ops/references/build.md`、
`.agent/skills/daily-ops/references/publish.md`) で build と publish を行う。
最終報告では、ansible-nekonodesk の対象リストへの追加と、
client での `sudo pacman -Sy && sudo pacman -S <name>` を user に依頼する。

## 復活 (撤廃済み pkg を戻す)

過去版のファイル本文を取得する tool は broker に無いため、復元は手動経路で行う。

- 撤廃 commit の直前の状態を復元し、README の行、`nvchecker.toml` の section、
  `.gitignore` の pattern、`AGENTS.md` 表の行も戻す。
- 昔の REVIEW.md を信用せず、現在の AUR と upstream で Step 2 をやり直す。
  現在の upstream 版へ bump し、`.deps.lock` を Step 3 の手順で作り直す。
  REVIEW.md に復活の旨と経緯を書く。
- あとは Step 4 以降と同じ。commit は `<name>: revive at <ver> (re-add after retirement)`。
