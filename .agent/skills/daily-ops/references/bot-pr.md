# Phase 1: bot PR (`deps/<pkg>-pkgrel-<N>`) の処理

## 何の PR か

`check_deps` (Phase 0.5) が立てる機械 PR。通常は署名済み・3点反映済みの完成 PR で、
手動 `workflow_dispatch` の fallback workflow が出したものだけ unsigned のことがある。

- branch `deps/<pkg>-pkgrel-<N>`、title `<pkg>: pkgrel bump to <N> (deps changed)`。
- 中身は `PKGBUILD` の `pkgrel` +1、`.deps.lock` 更新、`.SRCINFO` 同期、
  `REVIEW.md` 履歴1行。本文の「Dep changes」に変わった依存が列挙される。
- unsigned の commit は merge 前に `step_bot_pr` で署名し直す。

## 列挙

`gh_pr` の list を `filter: deps` で実行する。`deps/` 以外の open PR はこの phase の
対象外で、触らず最終報告に載せる。

## Step 1: 個別事情テーブルを確認

`fs_read` で `AGENTS.md` の「PR review 時の個別事情」表を読む。表にある pkg
(現状 `docker-rootless-extras`) は pkgver が depends と sync しているので
pkgrel bump は不正解。`gh_pr` の close に理由を comment して閉じ、次の PR へ進む。
対応する upstream Issue が無ければ `check_upstream` を実行するか、最終報告で user に伝える。

同じ pkg に upstream bump (Phase 2) が同時に絡むなら、bump 側で `.deps.lock` も
最新化して含め、bot PR は理由を comment して close するのが素直。迷ったら user に確認する。

## Step 2: 3点の検証 — 欠けていれば修正

まず `gh_pr` の view と diff で中身を読む。修正が要る場合は `gh_pr` の checkout で
branch を取る (checkout できるのは `deps/*` 等で、`pkg/*` ブランチは拒否される)。
検証は `pkg_3points` で行う。`.SRCINFO` と PKGBUILD の一致、`.deps.lock` の
`# MISSING` 行、`REVIEW.md` が現在の pkgrel に触れているかを確認する。

修正は `fs_read` で全文を読んでから `fs_write` で全文を書き戻す。

### (a) `REVIEW.md` の「更新履歴」に1行追記

既存の形式と並び順に合わせる。決め打ちせず、既存の日付の並びを見て同じ向きに足す。
表形式なら5列で、日付、release (`<pkgver>-<新 pkgrel>`)、`(this PR)`、
`— (pkgrel bump のみ)`、findings (PR 本文の「Dep changes」を転記) とする。
`sane-nekono` のように「更新履歴」節自体が無い REVIEW.md では、既存の節構成に
合わせて履歴の置き場を作るか、既存の記録形式に沿って1行足す。

### (b) `.SRCINFO` を PKGBUILD に揃える

`pkg_srcinfo` の出力をそのまま `.SRCINFO` に書き戻す。差分が pkgrel 以外にも
広がる場合は、内容を見て判断する。

### (c) `.deps.lock` の `# MISSING ...` 行を復元

bot は header と更新後の `name=version` だけで lock を書き直すため、AUR-only /
virtual provide / `[nekono]` 内 pkg を示す `# MISSING ...` 行が消えることがある。
`repo_diff` で差分を見て、消えた `# MISSING` 行を手作業で戻し、変わった version 行
だけが差分になるようにする。

過去版の `.deps.lock` 本文そのものを取得する tool はない。差分から復元できない
場合は能力不足として `escalate` (`harness`) で渡し、その PR は merge しない。

## Step 3: 署名して merge

完成 PR で修正が無ければ、judgment review の後にそのまま `step_merge` する。
unsigned、または修正した場合は、先に `step_bot_pr` で署名し直す。
`step_bot_pr` は管理4ファイルだけを stage し、署名して force-push する。
pre-push gate もここで走る。gate が止めたら内容を読んで直し、再実行する。

judgment review は `gh_pr` の diff を自分で読んで行う。gate の通過は承認ではない。
merge 後は `repo_log` で署名付き commit が入ったことを確認する。待つべき CI は無い。

## 全 PR 処理後の sanity check (任意だが推奨)

対象になった pkg ごとに `pkg_3points` を実行し、3点の食い違いが残っていないか見る。
担当外の pkg で食い違いが出たら、勝手に直さず報告と修正 PR の提案にとどめる。
