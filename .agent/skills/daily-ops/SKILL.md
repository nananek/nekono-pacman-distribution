---
name: daily-ops
description: nekono-pacman-distribution の日次運用を、broker の typed tool で最初から最後まで実行する runbook。検知〜生成 (check_upstream / check_deps) → bot PR / upstream Issue の消化 → merge → build_run (Nekono GPG 署名) → dist_publish → 配信検証。「PR/Issue 消化して」「bot PR 片付けて」「upstream 更新を bump して」「build して publish して」「朝 routine」「配信まで反映して」で使う。package の新規追加・撤廃は package-lifecycle skill。
---

# daily-ops — Issue/PR 消化 → build → publish

自作 pacman repo `[nekono]` の日次運用 runbook。規約の理由は `AGENTS.md`、ここは手順。

## 実行環境

- 接続する harness が Tailscale 越しの broker 経由で実行する。broker に shell は
  なく、JSON lines の typed tool だけを受け付ける。tool の一覧と引数の正は `list_tools` で、最初に確認する。
- 作業はセッションごとに起動する QEMU builder VM の `/work` で行い、切断で VM は破棄される。
  ただし `/work` は bind mount なので、作業ツリーの汚れと `repo/` の成果物は残る。
  「セッションを切れば消える」と考えない。
- 編集できるのは `fs_write` で `pkgs/<pkg>/` の管理4ファイル
  (`PKGBUILD` / `REVIEW.md` / `.SRCINFO` / `.deps.lock`) だけ。全文置換なので、先に
  `fs_read` で全文を読む。
- build と publish は clean な master (HEAD が origin/master と一致) でしか実行できない。
  未コミットの編集が残っていたら、PR にするか退避してから進む。
- 長時間かかる tool (`build_run` / `dist_publish`) は応答が1行返るまで待つ。
  途中経過を覗く手段はない。
- 終了時は必ず `finish` で結果を記録する。判断を人へ渡すときは `escalate` を使う
  (契約は下記「escalate / finish の契約」)。

## 使い分け

| やりたいこと | 使うもの |
|---|---|
| Issue/PR 消化、bump、build、publish | この skill |
| build だけ / publish だけ | Phase 3 / 4 の references だけ読めばよい |
| package の新規追加・撤廃・復活 | `package-lifecycle` skill (user 承認が要る) |

## Phase 一覧

| Phase | 内容 | 詳細 |
|---|---|---|
| 0 | `preflight` と `signing_probe` | 下記 |
| 0.5 | 今日分の検知〜生成 (`check_upstream` / `check_deps`) | 下記 |
| 1 | bot PR `deps/<pkg>-pkgrel-<N>` → 検証 (不足あれば3点修正 + 署名) → merge | `.agent/skills/daily-ops/references/bot-pr.md` |
| 2 | upstream Issue → 自分で調査 → bump PR → merge | `.agent/skills/daily-ops/references/upstream-issue.md` |
| 3 | `build_plan` → `build_run` (署名付き build + repo db 更新) → `build_verify` | `.agent/skills/daily-ops/references/build.md` |
| 4 | `dist_publish` → `dist_verify` で配信側と照合 | `.agent/skills/daily-ops/references/publish.md` |
| 5 | 最終報告と `finish` | 下記 |

署名は commit にも build にも要る。Phase 0.5 の前に
`.agent/skills/daily-ops/references/signing.md` の
readiness check を通すこと (`check_deps` は署名済み commit を作る)。

Phase 3 は build 予定があるときだけだが、Phase 4 は `preflight` の publish 状態で判断する。
撤廃や repo-add の後は build 予定0件のまま db だけ進むことがある。publish が `pending` なら
build を省いてでも `dist_publish` を実行する。`ok` (配信側と MATCH) なら publish は不要。
`unknown` なら理由を確かめるまで publish しない。

## Phase 0: preflight

`list_tools`、`preflight`、`signing_probe`、`repo_state` を実行する。

- `repo_state` の dirty が空でない、または branch が master でない場合は、前回の残りとして
  内容を `repo_diff` で確認する。自分の作業でない汚れは消さず、報告して止まる。
- open な bot PR と upstream Issue の件数を控え、Phase 1 / 2 の対象にする。

判定は次の表に従う。止まる条件と、進めてよい条件を取り違えない。

| 状態 | 判定 |
|---|---|
| `signing_ok` が false | 止まる。署名が無いと修正 commit も build も成立しない。`finish` (`blocked`) か `escalate` (`harness`) で user に渡す |
| `gh_ok` が false | 止まる。PR / Issue が読めず Phase 1 / 2 が成立しない。`finish` (`blocked`) で user に渡す |
| `build_host` が false | 止まる理由ではない。Phase 2 の merge まで進め、build と publish は実行せず、最終報告に明記して user に渡す |
| `hooks_ok` が false | pre-push gate が無効。user に有効化コマンド `git config core.hooksPath .githooks` を提示して依頼する (broker 経由では実行できない) |
| `publish` が `pending` | build 予定が0件でも publish が要ることを控える |

## Phase 0.5: 今日分の検知〜生成

GitHub Actions の cron は schedule 遅延のため使わず、検知はここで行う。
workflow は手動 `workflow_dispatch` の fallback として残る。

前提として、`check_deps` は clean な master (作業ツリーが汚れておらず、HEAD が
origin/master と一致) でしか実行できない。`build_plan` も同じ前提で、clean な
master でないと拒否される。Phase 0 で dirty や branch のずれが残っていたら、
先にそちらを片付けてから検知に進む。

1. `check_upstream` を `dry_run: true` で実行し、更新の有無を見る。
2. `check_deps` を `dry_run: true` で実行し、依存 version の差分を見る。
3. 問題なければ両方を `dry_run: false` で実行する。upstream 更新は Issue が立ち、
   依存差分は pkgrel bump の署名済み完成 PR が立つ。

どちらも冪等で、既存 Issue (title が fingerprint) と既存 branch・PR は skip される。
生成物は Phase 1 / 2 がそのまま消化する。ここで失敗が出ても、取れた分の Issue / PR は
有効で、失敗は最終報告に載せる。

## 自律の境界 (最重要)

確認なしで進めてよいのは、事前承認されている範囲だけ。

0. 今日分の検知〜生成 (Phase 0.5)。冪等で機械的な処理。
1. bot PR (`deps/*-pkgrel-*`) の pkgrel bump。検証し、不足があれば3点を直して merge する。
2. upstream Issue 起点の bump。調査結果が safe-to-bump / needs-attention の範囲
   (既存 pkg を今まで通り build 可能に保つ範囲: 版・sha256・URL の更新、depends 追加、
   patch の追従、build 手順の微修正) のもの。
3. 1・2 の結果の build と publish。build 成功を `build_verify` で確認できた後は
   publish も確認なしでよい。

次に当たったら止まって user に報告する。PR は出してよいが merge せず、Issue は open のまま
`gh_issue` の comment か `escalate` (`content`) で保留理由を残す。

- supply-chain 上の懸念: source URL の domain / owner 変更、upstream checksum と実測の
  不一致 (tarball 差し替え疑い)、新規 install script / postinstall / 動的 fetch、
  AUR-only 依存の新規要求、release の取り下げや maintainer 交代直後の異常な差分。
- `[nekono]` 内の他 pkg と互換が壊れる breaking change。
- 上記2経路の外の変更: 新規 package の追加、撤廃、`bin/` `.github/` `.githooks/` の変更、
  source origin の変更、install hook の新設、機能の削除や大幅変更。
  自作 PR は gate を通っても、review しても自己承認しない。
- nvchecker の誤検知が疑われる Issue。close する前に内容を示して確認する。
- broker の tool では実行できない作業。迂回せず `escalate` (`harness`) で能力不足として渡す。
- 自分では判断がつかないもの。

## 守ること

- 全 commit は署名付き。署名は `check_deps` / `step_*` / `build_run` の内部で起きる。
  `--no-verify` 相当の迂回はしない。
- `git add -A` / `git add .` は使わない。`pkgs/<pkg>/` に makepkg の download
  cache が落ちるため、stage する path は明示する (broker 経由では `step_*` が
  管理4ファイルだけを stage する)。
- 1 PKGBUILD update = 1 commit。複数 package を1 commit に混ぜない。
- 秘密情報 (gh token、publish の認証情報、rga 設定) は builder VM へ read-only で
  mount され、tool の結果には出てこない。読み出そうとしない。
- 署名は1 package = 1回、本人の承認が要る。承認待ちで止まる前提で進める
  (`.agent/skills/daily-ops/references/signing.md`)。
- 成功の判定は tool の構造化された結果と検証 tool で行う。応答が返ったことだけで
  成功と言わない。
- script 由来の出力と commit message の定型部分は英語 (ASCII)。
  コメント、REVIEW.md、PR 本文は日本語でよい。
- commit message と PR 本文の末尾に `Assisted-by: <harness> (<model>)` を付ける。
  実際に作業した harness とモデル名を書く。

## escalate / finish の契約

- `escalate` (`content`) は、upstream や supply-chain など世の中の判断を人へ渡す。
  repo に Issue が1本だけ立ち、`phase`、`pkg`、`subject` から作る fingerprint で
  重複が抑止される。同じ fingerprint の Issue が open でも closed でも既にあれば
  新しく作らず、その Issue を再利用する。`source_issue` を渡せば、元の Issue に
  保留理由がコメントされる。subject の言い回しを変えると fingerprint も変わるので、
  同じ案件では同じ subject を使う。
- `escalate` (`harness`) は、tool の集合で必要な操作が表現できない場合に使う。
  Issue は立てない。能力不足として記録され、run 全体が止まる。repo の Issue
  tracker は harness の不具合報告の場所ではない。
- `finish` の `status` は `ok`、`needs_human`、`blocked`、`failed` のいずれか。
  失敗やスキップを隠さず、`summary` と `findings`、`artifacts` に残す。
- build の成否と配信の一致は、自分の結論ではなく検証 tool が決める。
  `build_verify` / `dist_verify` の結果と自分の見立てが食い違ったら、検証結果を
  優先し、成功とは報告しない。

## Phase 5: 最終報告

user には表で返し、未完と保留を省略しない。あわせて `finish` に同じ内容を記録する。

| 項目 | 内容 |
|---|---|
| 検知〜生成 (Phase 0.5) | 立った Issue / deps PR の番号 (dry-run 時はその内容) |
| merge 済み | PR 番号 / pkg / 版 (bot PR は pkgrel) |
| 保留・停止 | Issue / PR 番号と理由 (block、誤検知疑い、承認待ち、能力不足) |
| build | 対象 pkg と版、cascade-warn があればその pkg |
| publish | 実行有無、`dist_verify` の結果 (MATCH / MISMATCH / LOCAL_MISSING、撤廃分は GONE / STILL_PUBLISHED) |
| user にお願い | client で `sudo pacman -Sy && pacman -Si <pkg>` して新 version が見えるか。ansible-nekonodesk 側の変更があれば |

失敗・スキップした step はそのまま書く。
