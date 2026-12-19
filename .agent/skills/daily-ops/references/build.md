# Phase 3: build (`build_plan` → `build_run` → `build_verify`)

前提は clean な master であること。`repo_state` で branch と dirty を確認し、
master が遅れていれば `repo_pull` で取り込む。未コミットの編集が残っていると
`build_run` は拒否される。

## 1. 計画を見る

`build_plan` を実行する。返るのは構造化された計画で、`pending` (build 対象の
pkg と版)、`skipped` (build 済み)、`cascade` (cascade-warn の pkg)、`retire`
(撤廃される pkg 名) が分かる。

- build 対象が無くても、撤廃や未 publish の db 更新が残ることがある。
  Phase 4 に進むかどうかは `preflight` の publish 状態で判断する。
- `retire` は pkg 名の一覧で、ファイル名ではない。配信側から消えたことの確認は、
  Phase 4 で `dist_publish` の `deleted_files` を `dist_verify` の `retired` に
  渡して行う (`.agent/skills/daily-ops/references/publish.md`)。

## 2. 実行前チェック

- `signing_probe` で署名 readiness を確認する
  (`.agent/skills/daily-ops/references/signing.md`)。
  署名は1 package = 1回、本人の承認が要る。承認要求は最大4件まで同時に出る。
- `disk_free` で空き容量を見る。free が 10 GiB 未満なら build を始めず、
  `finish` (`needs_human`) で止めて free と total を報告する。ENOSPC で
  artifact が 0600 のまま残り、client が 403 になった前例がある。

## 3. 実行

`build_run` を実行し、応答が1行返るまで待つ。途中経過を覗く手段はない。
結果は `pending`、`skipped`、`cascade`、`retire`、`built`、`error`、`rc` の
構造化された値で返る。失敗時は `error` と `rc`、`log_tail` を読む。

## 4. 完了検証

応答だけで成功と言わない。`build_verify` に `pkgs` 引数で build した pkg と版の
一覧 (`pkgs: [{pkg, version}, ...]`) を渡し、`.pkg.tar.zst` と `.sig` の存在と
署名、db に新 version が載っていること、残りが無いことを確認する。署名そのものは
`signing_verify` に `sig_paths` 引数で `.sig` の path 一覧を渡しても確認できる。
検証結果が自分の結論より優先する。

全部通って初めて「build 成功」と報告し、Phase 4 へ進む。

## 5. 失敗時

| 症状 | 対応 |
|---|---|
| 署名に失敗 | `.agent/skills/daily-ops/references/signing.md` の復旧手順。直ったら `build_run` を再実行する (冪等) |
| checksum / PGP 検証失敗 | upstream が tarball を差し替えた可能性。sums を機械的に上書きせず、supply-chain 案件として `escalate` (`content`) で user に渡す |
| makedepends 不足 / upstream の API 変更 | `AGENTS.md`「PKGBUILD でよく踏む落とし穴」#1–7 を確認し、`pkg_verifysource` で切り分ける。修正するなら fix PR を出し、`REVIEW.md` 更新履歴に `X.Y.Z (build fix)` と書く。needs-attention の範囲を超えるなら停止 |
| 1 pkg だけ落ちる | 単体 build の tool はないため、他 pkg だけ進めることはできない。落ちた pkg を直すか、能力不足として `escalate` (`harness`) で渡す |
| CPU だけ食って object が出来ない | 自前 tarball の `--mtime` が未来になっている qmake / autotools の再生成ループ。`AGENTS.md` #7 |
| 依存導入で止まる | broker では対話に応答できない。`escalate` (`harness`) で渡す |
| `error` に `expected package file missing` | 欠けているのが debug package なら正常。それ以外は build の異常として、`log_tail` の直前を読んで切り分ける |

## 6. cascade-warn の扱い

cascade-warn の pkg は、上流 `[nekono]` pkg の rebuild に合わせた pkgrel +1 と
rebuild が要る。自動では PR を作らず、最終報告で user に提示するまでが
この phase の仕事である。user から依頼があった場合だけ、pkg ごとに1本ずつ
対応する。管理4ファイルを `fs_write` で直し (`PKGBUILD` の `pkgrel` +1、
`.SRCINFO` の同期、`REVIEW.md` の履歴1行)、`step_bump_pr` に `pkg`、
`version` (現在の pkgver)、`title`、`message`、`body` を渡して PR を作り、
judgment review の後に `step_merge` する。着手前に、同じ
`pkg/<pkg>-<version>` の open PR が無いことを `gh_pr` の list で確認する。
