---
name: package-lifecycle
description: nekono-pacman-distribution の package を新規追加する手順 (AUR から fork → review → PKGBUILD / .SRCINFO / REVIEW.md / .deps.lock / nvchecker.toml / README 整備 → PR) と、撤廃 (retire) して repo db・配信・client から外す手順。撤廃済み pkg の復活も含む。「package 追加して」「AUR から fork して」「○○ を [nekono] に入れたい」「○○ を外したい/撤廃/retire」で使う。日次の bump・bot PR・build・publish は daily-ops skill。
---

# package-lifecycle — package の追加 / 撤廃 / 復活

`[nekono]` に載せる package 集合そのものを変える作業。日次の bump (`daily-ops`) と違い、
自律 merge の事前承認の対象外。

## 承認境界 (最重要)

- どの package を追加・撤廃するかは user が決める。user の依頼なしに追加・撤廃しない。
  提案は報告に書くだけにする。
- PR は作ってよいが、review が通っても pre-push gate が通っても、user の明示承認を
  得るまで merge しない。事前承認されている自律 merge は bot の pkgrel bump PR と
  upstream Issue 起点の bump だけで、新規 pkg と撤廃は含まれない。
  gate は機械チェックにすぎず、判断系 review の代わりにならない。
  自分で書いた PR を自分で承認しない。
- 承認後の merge、build、publish は `daily-ops` の Phase 3 / 4
  (`.agent/skills/daily-ops/references/build.md`、
  `.agent/skills/daily-ops/references/publish.md`)。

## 実行経路

broker 経由では、編集できるのは `fs_write` で `pkgs/<pkg>/` の管理4ファイル
(`PKGBUILD` / `REVIEW.md` / `.SRCINFO` / `.deps.lock`) だけ。撤廃は
`step_retire_pr` があるが、新規追加で要る README、`nvchecker.toml`、
`.gitignore`、`AGENTS.md` の編集と、補助ファイル (`LICENSE`、`*.install` 等) の
配置は broker ではできない。

そのため新規追加は、調査と管理4ファイルの作成を broker と接続する harness 側の
実行環境で行い、残りの配線は手動経路で行う。手動経路で Deploy key を使って直接 push するのは、
user の明示指示がある場合だけ。broker だけで完結できない作業は、迂回せず
`escalate` (`harness`) で能力不足として渡す。

## どの手順か

| 依頼 | 手順 |
|---|---|
| 新規追加 (AUR 由来、または自家 pkg) | `.agent/skills/package-lifecycle/references/add-package.md` |
| 撤廃 (retire) | `.agent/skills/package-lifecycle/references/retire-package.md` |
| 撤廃済みの復活 | `.agent/skills/package-lifecycle/references/add-package.md` の末尾「復活」 |

## 共通ルール

- 全 commit は署名付き。署名の前提は `.agent/skills/daily-ops/references/signing.md`。
  `--no-verify` 相当の迂回はしない。
- 1 package = 1 commit。複数 package を1 commit に混ぜない。依存 chain を撤廃する等で
  1 PR に複数 commit を束ねるのは可。
- branch 名の前例は、追加が `pkg/<name>-<pkgver>`、撤廃が `retire/<name>`。
  master への直 push はしない。
- commit message と PR 本文の末尾に `Assisted-by: <harness> (<model>)` を付ける。
- 規約の詳細 (命名、AUR fork の作法、review 項目、落とし穴 #1–7) は `AGENTS.md`。
  ここは実行順。
- ansible-nekonodesk (client の `pacman -S` 対象リスト) は別 repo で、この checkout には
  無い。変更が要る場合は最終報告で user に具体的に依頼する。勝手に探して触らない。
  実際のファイルパスは ansible 側で確認するよう添える。
- 終了時は `finish` で結果を記録する。`status` と `summary` は必須。
  判断を人へ渡すときは `escalate` を使う。`content` は Issue 化してその項目を
  止め、`harness` は能力不足として run 全体を止める。
