# 署名 (remote-gpg-agent / rga) の前提と罠

署名が要る操作は、`check_deps` の署名済み commit、`step_*` の署名 commit、
`build_run` の package と repo db の署名。いずれも tool の内部で起き、
直接署名する tool はない。

## 構成

- 署名鍵は remote-gpg-agent の鍵で、fingerprint は
  `2641FA2BFF801BBA75E8633AEF7566A07D865C0F`。
- 署名は remote-gpg-agent 経由で本人が承認する。秘密鍵はビルドする側にも
  配信ホストにも置かない。
- rga のクライアント設定などの秘密情報は builder VM へ read-only で mount され、
  tool の結果には出てこない。読み出そうとしない。
- build では makepkg の署名を使わず、build 後に artifact を並列に署名する。
  承認回数は1 package = 1回で、承認要求は最大4件まで同時に出る。

## readiness check (署名系の操作の前に)

`signing_probe` を実行する。届いていない場合は、署名が要る phase を進めず、
`escalate` (`harness`) または `finish` (`needs_human`) で user に渡す。
broker からは rga の設定や承認端末の状態を確認できないため、切り分けは
user 側の作業になる。渡すときは、下記の人間側チェックリストを添える。

## 禁止

- 秘密情報を読み出そうとしない。mount された設定を別の場所へコピーしない。
- 承認が返る前に次の署名系操作を重ねない。承認待ちで止まる前提で進める。
- 署名を省いて commit、build、publish を進めない。

## 復旧手順 (署名が失敗した)

1. `signing_probe` を再実行して、届くかどうかを確認する。
2. 届いていなければ `escalate` (`harness`) で user に渡し、人間側で次を確認して
   もらう。署名は remote-gpg-agent 経由で本人が承認する形で、秘密鍵はビルドする
   側にも配信ホストにも置かない。この前提で有効な確認だけを挙げる。
   - `rga ping` が `{"mode":"client","ok":true}` を返すか
   - `rga keys` に署名鍵 (fingerprint
     `2641FA2BFF801BBA75E8633AEF7566A07D865C0F`) が見えるか。空なら鍵が
     用意されていない
   - TLS や証明書のエラーなら、rga のクライアント設定にある証明書の有効期限が
     切れていないか
   - 承認待ちが残っていないか。承認端末で承認待ちの一覧を開き、残っていれば
     承認するか拒否する。通知が来ていなくても、承認画面には出ていることがある
3. 直ったら元の tool を再実行する。`build_run` は冪等で、未署名の同 version の
   pkg は作り直される。

## 承認の運用

- 1 package = 1承認。承認要求は最大4件まで同時に出るので、まとめて承認してよい。
- 署名が拒否された場合、その操作は失敗で止まる。build 済みの pkg は
  `repo/x86_64/` に残るので、原因を直して再実行する。
- 署名の検証は `signing_verify` に `sig_paths` 引数で `.sig` の path 一覧を
  渡して行う。
