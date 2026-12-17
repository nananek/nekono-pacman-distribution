# Muse 側スキル用メモ: nekono-pacman-broker の使い方

Muse / ChatGPT の cloud VM から `teyvat` 上の broker に SSH し、JSON lines で
typed tool を呼ぶ。broker には shell がない。秘密 (gh token / `publish.env` /
rga 設定) は broker と builder VM の `~/.config` にあり、tool の結果には
原則出てこない。

## 接続

```sh
ssh -i "$NEKONO_MUSE_KEY" agent@nekono-pacman-broker.<tailnet>.ts.net \
    nekono-pacman-broker
```

- 接続先は Tailscale sidecar のノード。ユーザーは `agent`。
- `nekono-pacman-broker` を exec するか shell channel を開くと、
  stdin の 1 行 1 JSON を順に実行する。PTY は使わない。
- 最初の `ping` 以外の tool 呼び出しで QEMU builder VM が 1 台起動する。
  1 本の SSH セッション中は同じ VM を使い回し、切断で破棄される。
- `gh` token や `publish.env` の値を読み出そうとしない。`fs_read` は
  `publish.env` / `.ssh` / `remote-gpg-agent` / `*.key` を拒否する。

## リクエスト / 応答

```json
{"id":"1","tool":"list_tools"}
{"id":"2","tool":"preflight"}
{"id":"3","tool":"fs_read","args":{"path":"CLAUDE.md"}}
{"id":"4","tool":"fs_write","args":{"path":"pkgs/foo/PKGBUILD","content":"...","reason":"bump pkgver"}}
{"id":"5","tool":"gh_pr","args":{"method":"list"}}
{"id":"6","tool":"step_bump_pr","args":{"pkg":"foo","version":"1.2.3","title":"foo: bump to 1.2.3","message":"...","body":"..."}}
{"id":"7","tool":"step_merge","args":{"number":123}}
{"id":"8","tool":"build_plan"}
{"id":"9","tool":"build_run"}
{"id":"10","tool":"dist_publish"}
```

- 応答: `{"id":"...","ok":true,"summary":"...","data":{...}}` または
  `{"ok":false,"error":"..."}`。
- `ping` は broker が直接返す。`list_tools` は builder VM の登録 tool 一覧
  (名前と説明) を返す。
- tool の意味・引数は既存 `internal/tool` と `.claude/skills/daily-ops/` に
  従う。daily-ops の流れは `bin/check-upstream` / `bin/check-deps` 相当の
  検知→ PR/Issue 消化 → build → publish の順。
- 供給網上の懸念・新規 pkg 追加/撤廃・breaking change は自分で判断せず
  `escalate` で Issue を作る。公開 upstream の取得・tarball 解析は Muse 側の
  VM で行ってよい。egress allowlist には nvchecker が使うホストも入っている。

## 待ち時間

`build_run` や `dist_publish` は長い (数十分〜数時間)。JSON lines は応答が
1 行返るまで待つ。途中経過は broker 側のログと builder の journal に出る。
タイムアウトは broker の `NEKONO_BROKER_CALL_TIMEOUT_SEC` (既定 0 = 無制限)。
