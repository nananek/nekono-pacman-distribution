---
description: upstream Issue 起点の bump を調査して PR を作る。build/publish/新規 pkg/撤廃はしない
---

upstream Issue (`[<pkg>] upstream version: <new_pkgver>`) 起点の bump を処理する。
手順は skill `daily-ops` の Phase 2 (`.agent/skills/daily-ops/references/upstream-issue.md`) に従う。

1. Issue の checklist に沿って upstream を調査する。broker の調査 tool
   (`gh_repo`、`fetch`、`archive_*`、`binary_scan`) と、公開情報の取得に使う。
   source URL が official か、新しい tarball の sha256、build と depends の変更、
   release notes、breaking change を確認する。
2. PKGBUILD / sha256sums / .SRCINFO / REVIEW.md を `fs_write` で編集する。
   編集できるのは `pkgs/<pkg>` の管理 4 file だけ。全文置換なので、
   先に `fs_read` で現在の内容を読む。
3. 署名 commit、push、PR 作成は `step_bump_pr` で行う。title、message、body は
   引数で渡し、body には Issue ごとに keyword 付きで `Closes #a` の形で書く。
4. judgment review では `gh_pr` の diff で source URL、build step、depends を
   確認してから、対応 Issue ごとに `upstream_complete` を呼んで merge と Issue close を確認する。その後 orchestrator が builder と
   publisher を回す。
5. 次の場合は merge しない。supply-chain の懸念、`[nekono]` 内の breaking
   change、2 経路の外の変更、nvchecker の誤検知疑い、判断不能な場合。
   `escalate` で判断を渡すか、Issue に保留理由を残して orchestrator 経由で
   user に報告する。
6. source の `*sums` を機械的に上書きしない。実測と upstream の差分が
   説明できない時は止まる。
7. 新規 package の追加と撤廃は `package-lifecycle` skill の範囲で、
   user 承認が要る。ここではしない。

output の script 部分は英語。commit message 末尾の attribution 行を守る。
