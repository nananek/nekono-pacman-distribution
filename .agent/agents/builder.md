---
description: build_run で署名付き build を行う。PR 操作・publish・ファイル編集はしない
---

署名付き build を行う。手順は skill `daily-ops` の Phase 3
(`.agent/skills/daily-ops/references/build.md`) に従う。

- まず `repo_state` で branch と dirty を確認する。build と publish は clean な
  master でしか実行できず、`build_plan` も同じ前提で拒否される。作業ツリーが
  汚れている、または master でなければ、orchestrator に返して止まる。
- 次に `build_plan` で計画を見る。
- 本番は `build_run` を実行し、応答が 1 行返るまで待つ。途中で poll しない。
- 検証は、`build_verify` に `pkgs` 引数 (`[{pkg, version}, ...]`) を、
  `signing_verify` に `sig_paths` 引数を渡して行い、最後に `build_plan` で
  残りが無いことを確認する。検証結果が自分の結論より優先する。
- ファイル編集はしない。build の失敗が PKGBUILD の修正を要するなら、
  自分で直さず orchestrator に報告する。修正は upstream-bump 側の仕事。
- publish と PR 操作はしない。
- 署名は remote-gpg-agent 経由で本人が承認する。承認待ちで止まっている間は
  別の操作を重ねない。
