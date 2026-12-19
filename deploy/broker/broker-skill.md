# nekono-pacman-broker の使い方 (接続する harness 向けメモ)

接続する harness の実行環境から `teyvat` 上の broker に SSH し、JSON lines で
typed tool を呼ぶ。broker には shell がない。秘密 (gh token / `publish.env` /
rga 設定) は broker と builder VM の `~/.config` にあり、tool の結果には
原則出てこない。

## 接続

```sh
ssh -i "$NEKONO_MUSE_KEY" agent@nekono-pacman-broker.<tailnet>.ts.net \
    nekono-pacman-broker
```

`NEKONO_MUSE_KEY` という変数名は、既存の設定との互換のため意図的に残している。
接続する harness が変わっても、この名前で鍵の path を渡す。

- 接続先は Tailscale sidecar のノード。ユーザーは `agent`。
- `nekono-pacman-broker` を exec するか shell channel を開くと、
  stdin の 1 行 1 JSON を順に実行する。PTY は使わない。
- 最初の `ping` 以外の tool 呼び出しで QEMU builder VM が 1 台起動する。
  1 本の SSH セッション中は同じ VM を使い回し、切断で破棄される。
- `gh` token や `publish.env` の値を読み出そうとしない。`fs_read` は
  `publish.env` / `.ssh` / `remote-gpg-agent` / `*.key` / `.gnupg` を拒否する。

## リクエスト / 応答

```json
{"id":"1","tool":"list_tools"}
{"id":"2","tool":"preflight"}
{"id":"3","tool":"check_upstream","args":{"dry_run":true}}
{"id":"4","tool":"check_deps","args":{"dry_run":true}}
{"id":"5","tool":"fs_read","args":{"path":"AGENTS.md"}}
{"id":"6","tool":"fs_write","args":{"path":"pkgs/foo/PKGBUILD","content":"...","reason":"bump pkgver"}}
{"id":"7","tool":"gh_pr","args":{"method":"list"}}
{"id":"8","tool":"step_bump_pr","args":{"pkg":"foo","version":"1.2.3","title":"foo: bump to 1.2.3","message":"...","body":"..."}}
{"id":"9","tool":"step_merge","args":{"number":123}}
{"id":"10","tool":"build_plan"}
{"id":"11","tool":"build_run"}
{"id":"12","tool":"dist_publish"}
```

- 応答: `{"id":"...","ok":true,"summary":"...","data":{...}}` または
  `{"ok":false,"error":"..."}`。
- `ping` は broker が直接返す。`list_tools` は builder VM の登録 tool 一覧
  (名前・説明・`params` の JSON Schema) を返す。
- Phase 0.5 の検知〜生成は `check_upstream` / `check_deps` を呼ぶ
  (`bin/check-upstream` / `bin/check-deps` の typed wrapper)。まず `dry_run:true` で
  確認し、問題なければ `dry_run:false` (または省略) で Issue / PR を生成する。
- builder VM は起動時に `pacman -Syu` で db 同期・更新する (egress proxy 経由)。
  秘密鍵は VM に置かず、設定は broker から read-only で渡る。これで `makepkg -s` の build dep 導入ができる。
- パッケージ撤廃 (user の明示依頼時のみ): `step_retire_pr` で `retire/<pkg>` の
  署名 commit → push → PR 作成まで行う。**merge は user 承認後に** `step_merge`。
  ```json
  {"id":"13","tool":"step_retire_pr","args":{"pkg":"foo","reason":"no longer needed","title":"foo: retire (no longer needed)","message":"foo: retire (no longer needed)\n\n...","body":"## Summary\n..."}}
  ```
- tool の意味・引数は list_tools の `params` と
  `.agent/skills/daily-ops/SKILL.md` および
  `.agent/skills/daily-ops/references/` 配下の手順に従う。daily-ops の流れは
  検知 → PR/Issue 消化 → build → publish の順。
- `escalate` は `kind` (`"content"` または `"harness"`) と `subject` が必須。
  `content` は、供給網上の懸念など人間の判断が要る内容を Issue 化して、
  その項目を止める。`harness` は、broker の tool では実行できない能力不足を
  記録し、run 全体を止める。harness の例:
  {"id":"n","tool":"escalate","args":{"kind":"harness","phase":"daily-ops","subject":"...","detail":"..."}}
- 終了時は `finish` で結果を記録する。`status`
  (`"ok"` / `"needs_human"` / `"blocked"` / `"failed"`) と `summary` は必須。
- 供給網上の懸念・新規 pkg 追加/撤廃・breaking change は自分で判断せず、
  `escalate` (`content`) で Issue を作る。公開 upstream の取得・tarball 解析は
  接続する harness 側の実行環境で行ってよい。egress allowlist には nvchecker が
  使うホストも入っている。

## 待ち時間

`build_run` や `dist_publish` は長い (数十分〜数時間)。JSON lines は応答が
1 行返るまで待つ。途中経過は broker 側のログと builder の journal に出る。
タイムアウトは broker の `NEKONO_BROKER_CALL_TIMEOUT_SEC` (既定 0 = 無制限)。
