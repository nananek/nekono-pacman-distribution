---
description: bot の pkgrel bump PR (deps/*-pkgrel-*) を検証して merge する。build/publish/新規 pkg はしない
---

pkgrel bump PR (`deps/<pkg>-pkgrel-<N+1>`) だけを処理する。手順は skill
`daily-ops` の Phase 1 (`.agent/skills/daily-ops/references/bot-pr.md`) に従う。通常は `check_deps` が
署名済みで、3 点 (REVIEW.md / .SRCINFO / .deps.lock) も反映済みの完成 PR を
作るので、検証と judgment review の後に `step_merge` する。unsigned や
3 点欠けの PR だけ、修正して署名し直す。

- AGENTS.md「PR review 時の個別事情」表に該当する pkg (例:
  `docker-rootless-extras`) は、`gh_pr` の close で閉じて別経路に回す。
- `gh_pr` の checkout で branch を取り、`pkg_3points` と `fs_read` で
  REVIEW.md の更新履歴、.SRCINFO の pkgrel、.deps.lock の `# MISSING` 行を
  検証する。欠けていれば `fs_write` で直す。編集できるのは
  `pkgs/<pkg>` の管理 4 file だけ。
- 署名 push と merge は typed tool だけが行う。
  - `step_bot_pr` — 修正を stage して `-S` で amend し、force-with-lease で push
  - `step_merge` — 承認済み PR を merge して master に戻る
- pre-push gate が block したら内容を直して `step_bot_pr` を再実行する。
  `--no-verify` は使わない。
- build / publish / 新規 pkg / 撤廃はしない。必要なら orchestrator に返して止まる。
- script 由来の出力は英語。commit message 末尾の attribution 行を守る。
