# Phase 2: upstream Issue → 調査 → bump PR

Issue は Phase 0.5 の `check_upstream` が機械的に立てる。title は
`[<pkg>] upstream version: <new_pkgver>` で、本文は現 PKGBUILD の `source=` 引用と
確認項目だけ。verdict も supply-chain 監査も付いていない。調査と判断はここで行う。

## Step 0: 列挙とグルーピング

`gh_issue` の list を `filter: upstream` で実行する。

着手前に、次の3点を確認する。どれかに当たれば、新しい bump PR は作らない。

1. 同じ branch の open PR があるか。`gh_pr` の list を `filter: all` で実行し、
   head が `pkg/<pkg>-<version>` の open PR があれば、それは前回の残りである。
   新しく作らず、その PR を Step 5 の judgment review にかけて merge する。
   `gh_pr` の checkout は `pkg/*` には使えないので、diff で見る。
2. master の pkgver。`fs_read` で `pkgs/<pkg>/PKGBUILD` を読み、master の
   `pkgver` が Issue の版と同じか、それより新しいかを見る。同じか新しければ、
   その Issue は merge 済みか、後続の版に superseded されている。根拠を
   `gh_issue` の comment に書いて close し、着手しない。版の前後が判定できない
   場合は close せず、user に確認する。
3. 同じ pkg の superseded Issue。古い版の Issue が複数残っていたら、下記のとおり
   最新版に集約し、古い Issue も同じ PR の `Closes` で閉じる。

- 同じ pkg の Issue が複数あるときは、調査時点の最新版に集約して1 PR にする。
  最新版が実在し、取り下げや pre-release でないことを確認してから。
  Issue title の version より新しい版を使ってよいが、PR に明記する。
- PR 本文の close 構文は Issue ごとに keyword を付ける。
  `Closes #a, closes #b, closes #c` と書く。`Closes #a, #b, #c` だと
  最初の1件しか自動 close しない。merge 後は `gh_issue` の view で
  全件 closed を確認する。
- 冪等性 key は title。close 済みの同 title は再検知されない。

## Step 1: その pkg の過去のやり方を読む

`fs_read` で `pkgs/<pkg>/REVIEW.md` を読む。ここが pkg 別知識の置き場で、
「更新履歴」と bump 手順に相当する節から、前回と同じ検証方法を取る。
「AUR との意図的 diff」が書かれていたら維持する。AUR の PKGBUILD を
そのままコピーしない。

## Step 2: 調査

公開 upstream の調査は、接続する harness 側の VM で行ってよい。broker の調査 tool も使える。
`gh_repo` (release_view / compare / api_get)、`fetch` (許可された取得先から
sha256 と保存)、`archive_list` / `archive_extract` / `archive_diff`、
`binary_scan` (ELF の NEEDED と最大 GLIBC、非 ELF ファイルの URL) が使える。

1. 公式 release / tag と source URL。PKGBUILD の source の origin
   (domain / owner / repo) が従来と同じ upstream か。typosquat、domain spoof、
   repo transfer が無いか。release author / publisher が従来と同じか。
2. sha256 を自分で実測する。`fetch` の sha256 や、接続する harness 側での実測を使い、
   upstream が公開する checksum と照合する。Issue や AUR の値を鵜呑みにしない。
   `SKIP` は不可。arch 別 sums は全 arch を確認する。
3. 旧新の差分。`build()` / `package()` / `prepare()` / install script に効く
   ファイルを旧新 tarball で比べる。依存の追加・変更も見る。
4. release notes。breaking change、security fix、packaging や install 経路の変更。
5. depends の妥当性。prebuilt binary は実行せず、`binary_scan` で NEEDED と
   最大 GLIBC を見る。複数の `.so` を含む bundle は NEEDED の和集合を旧新で比べる。
   URL の集合も旧新で比べるが、`binary_scan` が URL を拾うのは非 ELF ファイル
   (script や設定ファイルなど) だけで、ELF 本体からは拾わない。ELF の URL が
   変わっていないとは、この結果からは言えない。native lib の内容が変わって
   いたら、upstream の toolchain や依存の更新で説明がつくかを確認する
   (`gh_repo` の compare で `.fvmrc`、lockfile、manifest の変化を見る)。
   説明がつかない変化は block として扱う。lockfile の差分では、新規 package /
   crate の追加、git 依存の owner・URL の変更、registry 外 source の増減に
   注目する。
6. AUR の最新 PKGBUILD との diff。接続する harness 側で取得して比べ、取り込むべき変更か、
   本 repo の意図的 diff かを切り分ける。
7. `AGENTS.md`「PKGBUILD でよく踏む落とし穴」#1–7 に触れる変更でないか。

## Step 3: verdict

| 調査結果 | 動作 |
|---|---|
| pkgver と sha256 の機械的更新のみ (safe-to-bump) | Step 4–5 へ |
| build / depends の手当が要る (needs-attention)。既存 pkg を今まで通り build 可能に保つ範囲 | PKGBUILD を適切に改修して Step 4–5 へ |
| supply-chain 上の懸念 / breaking change (block) | 何も merge せず、調査結果を user に要約して報告。Issue は open のまま `gh_issue` の comment か `escalate` (`content`) で保留理由を残す |
| 誤検知疑い | 根拠を user に示して確認してから close |

needs-attention の範囲を超える改修 (新規 pkg 追加、source origin 変更、
install hook 新設) は PR を出して user 承認を待つ。

## Step 4: PKGBUILD 等の更新

master のまま編集する。branch 作成、commit、push、PR 作成は Step 5 の
`step_bump_pr` が行う。編集は `fs_read` で全文を読んでから `fs_write` で
全文を書き戻す。書けるのは管理4ファイルだけ。

- `pkgver` は新版、`pkgrel` は1にリセットする。sha256sums を更新する。
  URL に version が埋まっていなければ URL も更新する。
- `.SRCINFO` は `pkg_srcinfo` の出力を書き戻す。`repo_diff` で、差分が
  pkgver / source / sha256 と意図した変更だけであることを確認する。
- `.deps.lock` は depends / makedepends を変えた時だけ更新し、
  `# MISSING ...` 行は維持する。Arch 公式 repo の現行 version を引く tool は
  ないため、新しい依存の version が確認できない場合は `check_deps` の dry-run で
  代替できるか試し、できなければ能力不足として `escalate` (`harness`) で渡す。
- `REVIEW.md` を更新する。冒頭「状態」の日付と版、「検証結果」の実測値、
  「更新履歴」の1行 (日付 / release / `(this PR)` / upstream tag commit / findings)。
  build fix なら `X.Y.Z (build fix)` と書く。AUR との意図的 diff があれば
  「なぜ違うか」を書く。
- `pkg_verifysource` で sha256 を検証する。

broker で実行できないことが2つある。`.gitignore` への download cache pattern の
追加と、古い download cache の削除である。どちらも管理4ファイルの外で、
削除 tool もない。`pkg_verifysource` が stale cache の可能性を示したら、
pin を cache の値に合わせず、能力不足として `escalate` (`harness`) で渡す。

## Step 5: commit / PR / merge

`step_bump_pr` に pkg、version、title、message、body を引数で渡す。
branch 作成、署名 commit、push、PR 作成までをまとめて行い、master に戻る。
stage されるのは管理4ファイルだけ。

- message は `<pkg>: bump to <new_pkgver>` を1行目にし、何を独立に確認したか、
  AUR との diff があればその1行、末尾に
  `Assisted-by: <harness> (<model>)` を書く。
- body には Issue ごとの `Closes` 行、調査結果、AUR との diff、Test plan を書く。
  security fix なら title に ` (security fix)` を付ける。
- merge の前に judgment review を行う。`gh_pr` の diff を自分で読み、source URL が
  upstream official か、build 関数に怪しい step が無いか、depends が整合するかを
  確認する。diff は大きいと切り捨てられるので、切り捨てられた部分は
  `repo_diff` や `fs_read` で補う。
- 問題なければ、対応 Issue ごとに `upstream_complete` (`issue` に Issue 番号) を
  必ず呼ぶ。Issue が指す `pkg/<pkg>-<version>` の PR だけを merge し、master が
  既にその版以上なら Issue を閉じる。`action` が `merged` / `closed` /
  `closed-by-harness` なら完了、`conflict` / `unfinished` / `unparsed` /
  `merge-failed` なら理由を残して保留として報告する。
- そのうえで `gh_issue` の view で対応 Issue が全件 closed であることを
  確認してから Phase 3 へ進む。
- 完了は、対応 Issue が全件 closed であることを確認した時点である。PR を作った
  だけで `finish` しない。merge できていない、または Issue が open のままなら、
  その理由を残して保留として報告する。
