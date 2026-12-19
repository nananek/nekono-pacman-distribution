# package の撤廃 (retire)

`pkgs/<name>/` を消すだけでは、db と `repo/x86_64/` の `.pkg.tar.zst`、配信側の
ファイルが残る。build が撤廃を検出して db から外し、古いファイルを消す。
publish の pass 1 が配信側の削除を行う。手順はその3段。

user が名指しで撤廃を依頼した pkg だけを対象にする。

## Step 0: 影響調査 (消す前に)

- `[nekono]` 内の他 pkg が depends / makedepends / optdepends で依存していないか、
  `fs_read` で各 pkg の `.SRCINFO` を確認する。provides / replaces / conflicts で
  名前が絡んでいないかも PKGBUILD で見る。
- 他の pkg が依存しているなら、そのまま消さない。依存元も同時に撤廃するか、
  依存を外す改修が要るので user に確認する。
- Arch 公式に昇格した pkg は、client で `[nekono]` と公式のどちらが優先されるか、
  撤廃後に version が下がる可能性がないかを user に伝える。
- `AGENTS.md` の「個別事情」表に該当行があれば、それも消す対象。

## Step 1: PR を作る

`step_retire_pr` が、依存元チェック、`pkgs/<name>/` の削除、README /
`nvchecker.toml` / `.gitignore` / `AGENTS.md` の該当箇所の削除、署名 commit、
push、PR 作成までをまとめて行う。title、message、body には撤廃理由、Step 0 の
調査結果、client への影響、merge 後に build と publish が必要であることを書き、
末尾に `Assisted-by: <harness> (<model>)` を付ける。

依存 chain を撤廃する場合は、依存元から依存先の順に1 pkg 1 commit で並べる。
PR を出したら user に報告して承認を待つ。自分で merge しない。

手動経路で行う場合も、消す範囲は同じ。README の「配布パッケージ」から該当行、
`nvchecker.toml` の section と直前のコメント、`.gitignore` の個別 pattern、
`AGENTS.md` 表の該当行を消す。

## Step 2: 承認 → merge → build

承認が出たら `step_merge` する。次に `build_plan` で撤廃対象として
その pkg が出ることを確認する。出なければ db に元々無い、つまり反映済み。
`build_run` を実行すると、撤廃は build 対象の有無と独立に処理され、db から
外れて `.pkg.tar.zst` と `.sig` が消える。署名が要るので
`.agent/skills/daily-ops/references/signing.md` の前提を通す。

検証は `signing_verify` と `build_plan` で行い、db の署名と、残りが無いことを
確認する。`signing_verify` の `sig_paths` には、検証する `.sig` の path を
渡す (撤廃後の db なら `["repo/x86_64/nekono.db.tar.gz.sig"]`)。
同じ run で build した pkg がある場合は、`build_verify` の `pkgs` に
`[{"pkg": "<name>", "version": "<version>"}]` の形で渡して確認する。
`pkgs` は空では呼べないので、撤廃だけで build した pkg が無いときは
`build_verify` を呼ばない。

## Step 3: publish

`.agent/skills/daily-ops/references/publish.md` に従う。`dist_publish` の
pass 1 が配信側の該当ファイルを削除し、pass 2 が db と sig を更新する。
`dist_verify` の `files` には `nekono.db.tar.gz` と `nekono.db.tar.gz.sig`
など、配信側と照合する `repo/x86_64/` のファイル名を渡し、MATCH を確認する。
`retired` には `dist_publish` の結果の `deleted_files` を渡し、配信側で
404 になることを確認する。

## Step 4: user に依頼 (最終報告に書く)

- client で、まだ install されていれば `sudo pacman -Rns <name>` の後に
  `sudo pacman -Sy`。撤廃しても install 済みの pkg は自動では消えず、
  repo に無い foreign になるだけ。公式に昇格した pkg なら、次回の更新で
  公式版に切り替わる。
- ansible-nekonodesk の対象リストから該当行を消す PR。別 repo なので、
  実際のファイルパスは ansible 側で確認するよう添える。
