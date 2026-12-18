# nekono-pacman-distribution

自作 pacman repo。AUR で配布されている package のうち、self-host したい
ものだけを Claude review + Nekono GPG 署名で固めて Tailscale 経由で配信
する。クライアント (ayaka 等 Arch 機) は `/etc/pacman.conf` の `[nekono]`
セクション経由で `pacman -S` できる。詳細は README.md。

## 規約

### Package 命名

- AUR の package 名をそのまま使う (`vesktop-bin`, `moonlight-qt`, etc.)
- AUR にある `<name>` と `<name>-bin` の両方を抱える必要があれば両方
  入れる。基本は片方だけ採用。
- `<name>-git` (rolling) は避ける。upstream の tag 切れたバージョンを
  pin して再現性を確保。

### PKGBUILD のソース

- AUR から fork:
  ```sh
  cd pkgs && git clone https://aur.archlinux.org/<name>.git <name>
  rm -rf <name>/.git                 # AUR との直接連動を切る
  ```
- `.SRCINFO` も含める (将来 AUR との diff 取りやすい)
- Claude review 通過後に commit

### Review 手順 (1 package = 1 commit)

1. AUR から `pkgs/<name>/PKGBUILD` を fork
2. `/security-review` skill で以下を確認:
   - `source` URL が upstream の official path (typosquat / domain spoof
     無し)
   - `sha256sums` (or `sha512sums`) で tarball が pin されているか
   - `build()` / `package()` step に怪しい curl / wget / exec / shell
     injection 無し
   - `depends` / `makedepends` が想定通り
   - `prepare()` の patch (もしあれば) が中身合理的
3. 結果を `pkgs/<name>/REVIEW.md` に記録:
   - review 日付
   - review した PKGBUILD の本 repo 内 SHA
   - upstream source の commit / release tag (検証して特定したもの)
   - findings: 受入 / 改変要 / 却下
4. 受入 or 改変版を commit (Nekono GPG `-S` 署名必須)

### Pre-push review gate (旧 claude-review.yml の代替)

PR の supply-chain review はかつて GitHub Actions の `claude-review.yml` が
回していたが、**遅すぎ・verdict が check の緑/赤に出ない (verdict は post
された comment 側) 等の理由で廃止**し、**push 前のローカル gate** に移行した。

- 実体: `.githooks/pre-push` → `bin/prepush-review`。有効化は
  `git config core.hooksPath .githooks` (新規 clone / build host では 1 度
  この config を実行すること)。
- `bin/prepush-review` は **決定的に検出できる supply-chain 地雷だけ**を弾く
  (= push 中止): ① secret 混入 ② PKGBUILD の SKIP checksum 新規導入
  ③ build 関数への curl/wget/pipe-to-shell/eval/`pip install` (--no-index 無し)
  追加 ④ `source=`/`*sums`/`pkgver` を変えたのに REVIEW.md 未更新。
- 「source URL が本当に upstream official か」「build step が合理的か」 等の
  **判断系 review は従来どおり人間 (Claude) が PR 処理時に実施**する。script は
  その前段の機械 gate であり、**通過 ≠ 承認**。
- 緊急 override: `git push --no-verify`。

### PKGBUILD でよく踏む落とし穴 (review で繰り返し指摘される項目)

過去 PR の build 失敗 / review 指摘から得た学習。 同種 PKGBUILD
を fork する時は最初から下記を踏まえる:

#### 1. `pip install` を build/package() 内で動的取得しない (supply-chain)

- AUR には `pip install foo bar` (= sha 検証なし) でビルド時 PyPI 取得する
  PKGBUILD がある (= voicevox-engine 等)。 [nekono] は **不可**
- 対処: PyPI distfile (sdist / wheel) を **source[] に vendor + sha256 pin**
  → `pip install --no-index --no-deps --no-build-isolation --target ...` で
  オフライン install
- `--no-build-isolation` を入れないと、 PEP 517 が isolated venv に
  `setuptools>=64` 等を fetch しようとして `--no-index` と衝突して fail
  (= 実例: voicevox-engine-cuda PR #43)
- makedepends に build dep を明示的に列挙 (= `python-setuptools` `python-wheel`
  `python-build` `cython` `gcc` 等)。 sdist が C extension を含むなら gcc / make /
  autoconf / automake も
- Arch 公式 repo に無い Python module (= AUR-only。 例: `python-pyworld` 等) は
  vendor 投入する (= AUR helper 前提を取らない方針)

#### 2. prebuilt bundle 同梱の Python モジュールと system Python ABI 不一致

- upstream の prebuilt bundle (`*.7z`、 `*.AppImage` 等) に `libpythonX.Y.so`
  + 同 X.Y で build した site-packages が同梱されている場合あり (= voicevox-engine の NVIDIA bundle は Python 3.11 build を抱えている)
- Arch の system Python は rolling、 bundle と minor version が違うと
  extension module (`*.so`) の import で ABI 不一致
- 対処: bundle move 後、 PyPI vendor を pip install --target する **前に**
  bundle 由来の Python module dir + `*.dist-info` を `rm -rf` で除去
- `pip install --target` は既存 dir に対し **warn + skip** (= 何もしない)。
  上書きしたいなら事前削除 or `--upgrade` フラグ必須
- 実例: voicevox-engine-cuda PR #46

#### 3. multi-volume 7z (`.7z.001` + `.7z.002`) と 7zip 26.01 の挙動差異

- 古い 7z は `7z x archive.7z.001` で split merge + nested .7z 再帰展開を
  1-step で行ったが、 **7zip 26.01 は split を merge して中間 .7z を出すだけ**
  だったり、 出力 filename が予測不能だったりする (= voicevox-bin PR #44 / #45)
- 確実な方法:
  ```sh
  cat foo.7z.001 foo.7z.002 > _merged.7z
  7z -y x _merged.7z
  rm _merged.7z
  ```
- 出力 filename も bash glob で対応:
  ```sh
  _arr=( PATTERN* ); _file="${_arr[0]}"
  [[ -f "$_file" ]] || { echo "[FATAL] not found"; ls -la >&2; exit 1; }
  ```
- makedepends に `7zip` (= `7z` binary)。 libarchive (`bsdtar`) は
  multi-volume 7z を扱えない

#### 4. 環境依存で source[] を分岐させる PKGBUILD は禁止 (非決定 build)

- `if [ -c /dev/nvidia0 ]; then source=(...NVIDIA AppImage...)` のように
  build host の GPU 有無で source を動的切替する PKGBUILD は禁止 (= sha256
  pin が片方しか定義されない supply-chain 欠陥)
- 必要なら **variant pkg を別 pkgname で分ける** (= `<name>-cuda` 等)。
  `provides=<name>` / `conflicts=<name>` で AUR ベース pkg を満たす
- 実例: voicevox-engine-cuda (PR #39)、 voicevox-bin (PR #40 で if 削除)

#### 5. 細かい lint (review で頻繁に指摘される項目)

- **prepare-only tool は makedepends のみ**、 depends に重複させない (= 例:
  `7zip` を AppImage 展開のために `prepare()` で使うだけなら makedepends 専用)
- **`sed -i.bak`** で生成される `*.bak` ファイルを `rm -f` で後片付け (=
  srcdir 残骸の review 指摘回避)
- **自前 file (service unit / sysusers.d / tmpfiles.d 等) の sha256** を
  source[] と sha256sums に必ず pin。 ファイル内容変更時は再計算を忘れない
- **REVIEW.md 更新履歴 section に当該 release の 1 行を必ず追記** (= PR で
  PKGBUILD 触ったら追記、 build fix 系も "X.Y.Z (build fix)" 行を入れる)。
  `source=`/`*sums`/`pkgver` を変えた場合は pre-push gate (`bin/prepush-review`)
  が REVIEW.md 未更新を block する
- **AUR との意図的 diff** は REVIEW.md 「依存方針」 等の section に
  「なぜ AUR と違うのか」 を記載。 そうしないと bump の度に同じ指摘が再発する

#### 6. `pip install --target` 後の cleanup と prebuilt .so 同梱 pkg の options

- **PEP 610 の `direct_url.json` を削除**: `pip install --target ... <local-file>`
  は dist-info 配下に `direct_url.json` を生成し、 そこに $srcdir 配下の
  絶対 path を埋め込む。 published .pkg.tar.zst に build host path がリーク
  + makepkg lint が「パッケージは $srcdir へのリファレンスを含んでいます」 警告を出す
  → pip install 後に `rm -f "$pkgdir"/.../<target>/*.dist-info/direct_url.json`
- **`options=(!strip !debug)` を入れる**: bundle 同梱の prebuilt `.so` (= CUDA /
  cuDNN / onnxruntime 系) は upstream で既に strip 済み + debug symbol 無し。
  指定しないと makepkg の debug pkg 生成 + gdb-add-index 試行が大量に warning
  を吐く (= `gdb-add-index: No index was created for ...`)。 voicevox-bin /
  voicevox-engine-cuda はこの指定あり
- 実例: voicevox-engine-cuda (PR #48)

#### 7. 自前生成 tarball の `--mtime` に固定日付を書かない (build が無限ループする)

- fork を package 化する等で submodule 込みの source tarball を自分で作る場合、
  再現性のため `tar --mtime` を固定したくなるが、**UTC 固定値を書くと JST では
  最大 9 時間未来**になる。 build host の時計より未来の mtime を持つファイルが
  混ざると:
  - qmake (`Makefile: *.pro`) や autotools (`configure: configure.ac`) の
    **再生成ルールが毎回発火** し、 generator ↔ make が終わらないループに入る
  - `make` が CPU を食い続けるだけで object が 1 つも生成されない
    (= hang に見えるが実際はループ)
- 対処: **pin した commit の author date** を使う。 定義上必ず過去で、
  同じ commit からは同じ値が得られる (= バイト単位で再現する tarball になる)
  ```sh
  _epoch=$(git log -1 --format=%ct <commit>)
  tar --sort=name --owner=0 --group=0 --numeric-owner --mtime="@${_epoch}" \
      -czf <name>-<pkgver>.tar.gz <name>-<pkgver>
  ```
- 実例: moonlight-qt-nekono (PR #625)。 `--mtime='2026-09-15 00:00:00Z'` が
  JST 09:00 になり、 qmake の config test で 20 分以上ループした

### Commit policy

- commit は **必ず `-S` 署名** (Nekono GPG)。verify-commit で trust chain
  が切れない状態を保つ。
- 1 PKGBUILD update = 1 commit。複数 package を 1 commit に混ぜない (review
  履歴を package 単位で追えるように)。
- 大規模な `build-all` 変更等は別 commit (PKGBUILD 系と切り分け)。

### Task name は ASCII で

ansible-nekonodesk と同じ理由 (TTY 文字化け防止)。bin/ script の echo / log
出力は英語で書く。コメント・README は日本語 OK。

### Secret は commit しない

GPG 秘密鍵 / Tailscale 認証 / build host hostname の機微なものは commit
しない。`bin/serve` の Server URL 等は環境変数 or build host 側設定で
注入する。

### Build artifact は repo/ で gitignore

`pkgs/<name>/src/` / `pkgs/<name>/pkg/` / `pkgs/<name>/*.pkg.tar.zst` 等の
makepkg 中間 / 成果物は `.gitignore` で除外。`repo/` 配下も同様。
GitHub には PKGBUILD と build 用スクリプトのみ載る。

## 自動化 (daily-ops のローカル検知 / GitHub Actions は fallback)

日々の検知〜生成 (各 pkg の upstream 更新チェックと依存 version 変化の pkgrel bump) は
**daily-ops の Phase 0.5 として build host 上でローカル実行**する (`bin/check-upstream` /
`bin/check-deps`)。旧来の GitHub Actions cron は、GitHub の schedule 遅延 (実測 +2〜7h、
中央値 +5h) で daily trigger の体を成さないため撤去し、`.github/workflows/` の 2 本は
**手動 `workflow_dispatch` の fallback** に降格した (2026-10-15 refactor)。

### `upstream-version-issue.yml` (workflow_dispatch fallback; 通常は bin/check-upstream)

**何をする**: 各 pkg の **upstream の新 version** を検知 → **決定的な
(AI 判定を挟まない) GitHub Issue を立てる** (PR ではない)。

旧実装は Claude code action が事前調査 + verdict (safe-to-bump /
needs-attention / block) を Issue に付与していたが、**pre-push review
gate (旧 `claude-review.yml` 廃止と同じ理由: Actions 上の AI 判定を repo
の信頼境界に置きたくない、遅い) に倣い廃止**。 現在は
`.github/scripts/create_upstream_issue.py` が機械的に Issue を立てるだけで、
supply-chain 監査 / build script diff / depends 差分確認は行わない。

1. `nvchecker.toml` を元に upstream の latest version を fetch
2. PKGBUILD の現 `pkgver` と比較 → 差分のある pkg list を出す
   (`.github/scripts/detect_upstream_updates.py`)
3. 各 pkg について matrix job:
   - 冪等性 check: Issue title `[<pkg>] upstream version: <new_pkgver>`
     を fingerprint に `gh issue list --state all` で重複 search、あれば skip
   - `.github/scripts/create_upstream_issue.py` が現 PKGBUILD の `source=`
     行を引用し、human review checklist (upstream source 確認 / sha256
     実測 / build 差分確認 / REVIEW.md 更新 等) を書いた Issue 本文を
     `gh issue create` で投稿
4. **PKGBUILD は触らない**。upstream 調査 (build script diff / dependency
   変更 / release notes / supply-chain 監査) は **Issue 処理時に人間
   (または Claude CLI セッション) が都度実施**する。 その後 PR を立てると、
   push 時の pre-push gate (`bin/prepush-review`) が機械チェックし、PR
   処理時に人間が judgment review する (= 2 段審査)。

**新規 pkg を足したら**: ルート `nvchecker.toml` に section 追加が必要。
ファイルの head コメント参照。

### `dep-version-pr.yml` (workflow_dispatch fallback; 通常は bin/check-deps)

**何をする**: 各 pkg の **依存パッケージ (Arch 公式 repo) の version 変化**
を検知 → **`pkgrel` を +1** + `.deps.lock` 更新 → **PR を出す** (機械的処理、
ABI 変化に伴う rebuild 指示)。

1. `pkgs/<pkg>/.deps.lock` (= 前回の `pacman -Si` snapshot) と現在の
   `pacman -Si` 出力を比較
2. 差分のある pkg について:
   - PKGBUILD の `pkgrel` を +1
   - `.deps.lock` を新値で書き直す
   - branch `deps/<pkg>-pkgrel-<N+1>` を切って commit + push
   - 冪等性 check: `gh pr list --head <branch> --state all` で重複 PR
     を search、あれば skip
   - `gh pr create --base master`
3. **bot commit は unsigned**。merge 前に人間が build host で local に
   pull → 当該 branch を checkout → `git commit --amend -S --no-edit` で
   sign し直して force-push → merge (CLAUDE.md「commit は必ず -S 署名」
   の整合性確保)。

**新規 pkg を足したら**: `pkgs/<pkg>/.deps.lock` を手動で初期化 (ローカル
Arch host で .SRCINFO の depends + makedepends について `pacman -Si <dep>`
の Version 行を集める)。詳細は script `.github/scripts/dep_version_check.py`
の冒頭 docstring 参照。

### 共通の前提

- 通常のローカル検知 (`bin/check-*`) は build host 上の `nvchecker` / `fakeroot` /
  `gh` を使う (preflight が warning で確認)。fallback workflow は
  `container: archlinux:latest` で動かす
- `.deps.lock` の `# MISSING ...` 行は「Arch 公式 repo に無い (virtual
  provides / AUR-only) ので監視対象外」を意味、検知 script はこれを skip
  (ローカル生成 commit は行を保ったまま version 行だけ更新する)
- secrets: ローカル検知は `gh auth` の token を使う (nvchecker の keyfile は一時
  ファイルに書き、repo には置かない)。fallback workflow は `GITHUB_TOKEN` (default
  付与)。両者とも Actions 上で AI (Claude code action) を起動しないため
  `CLAUDE_CODE_OAUTH_TOKEN` は不要 (repo secret として残っていれば削除可)。

### PR review 時の個別事情 (人間判断要)

pkgrel bump の検知 (`bin/check-deps` / 旧 `dep-version-pr`) は機械的に **「depends.X の version が変わった → pkgrel
+1 で rebuild」** を仮定する。しかし PKGBUILD によっては「depends の
特定 pkg と pkgver が sync しているので、本当は pkgver も上げる必要
がある」というケースがある。bot ロジック側に特例を入れず、PR review
時に人間がここの一覧と照らし合わせて読み替える運用とする。

| pkg | sync 対象 dep | 来た PR をどう処理するか |
|---|---|---|
| `docker-rootless-extras` | `docker` | source URL が `docker-v${pkgver}` で moby/moby tag に pinned。`depends.docker` が動いたら本来 `pkgver` も同 version に上げて sha256sums 再計算が必要。来た pkgrel bump PR は **close**、`bin/check-upstream` が moby/moby の release を nvchecker で拾って Issue を立てる経路で対応する。Issue が無ければ `bin/check-upstream` を再実行 (fallback: `workflow_dispatch`)。 |

新規 pkg を足すとき、`pkgver` が depends のどれかと version sync する
構造なら **必ずこの表に追記** すること。書かないと将来「来た pkgrel
bump PR をうっかり merge → 旧 pkgver のまま rebuild されて配布パッケージ
が更新されない」事故を踏む。

## Claude への委任フロー (全自動)

「PR 消化して」「Issue 確認して」と言われたら、以下のフローを **ユーザ確認
なしで自律実行** する。途中で判断に迷う場合 (block verdict、PKGBUILD 大改修
が必要な場合等) のみ報告して止まる。

> **機械操作は `bin/` の entrypoint 経由**: 検知〜生成は `bin/check-upstream` /
> `bin/check-deps`、署名 commit / push / PR 作成 / merge は `bin/step-bot-pr` /
> `bin/step-upstream-pr` / `bin/step-merge` の entrypoint で行う。
> OpenCode の agent permission で raw な `git commit` / `git push` / `gh pr create` /
> `gh pr merge` は deny されている (`.opencode/agents/*.md`)。read-only の状態表示は
> `bin/preflight`。daily-ops の run は非対話 (ask ゼロ) 前提 (`question` は orchestrator で
> deny)。手順の正は下記 skill 側。

> **実行手順の詳細は skill にある** (repo 初見・記憶なしの agent はまずこれを読む):
> `.claude/skills/daily-ops/` (Issue/PR 消化 → build → publish → 配信検証) /
> `.claude/skills/package-lifecycle/` (package の追加・撤廃・復活。こちらは user 承認が要る)。
> 以下は方針・判断表で、コマンド単位の手順・落とし穴は skill 側が正。

### bot PR (pkgrel bump) の全自動フロー

PR は daily-ops Phase 0.5 (`bin/check-deps`) が**署名済み・3 点反映済み**で生成する
(fallback: workflow_dispatch の unsigned PR)。

```
gh pr list --state open  →  deps/<pkg>-pkgrel-<N> の PR を列挙
```

各 PR に対して順番に:

1. **個別事情テーブル確認** (後述「PR review 時の個別事情」)。該当する pkg
   (= `docker-rootless-extras` 等) なら `gh pr close <N>` して次へ。

2. **3 点 (REVIEW.md / .SRCINFO / .deps.lock) を検証** — ローカル生成 PR は反映済み
   (不足があれば skill `daily-ops` Phase 1 の手順で修正。pre-push gate は pkgrel 変更 +
   3 点未反映を block する):
   - `pkgs/<pkg>/REVIEW.md` の「更新履歴」テーブルに 5 列行があること
     (`| 日付 | release | SHA | — (pkgrel bump のみ) | findings |`)
   - `pkgs/<pkg>/.SRCINFO` の `pkgrel` が PKGBUILD と一致すること
   - `pkgs/<pkg>/.deps.lock` の `# MISSING ...` 行が残っていること

3. 署名 push は `bin/step-bot-pr <N>` (修正を stage → `-S` で amend →
   `--force-with-lease` push。push 時に pre-push gate = `bin/prepush-review` が走る)。
   完成 PR で修正が無ければこの step は不要。

4. **待つべき CI は無い**。judgment review の後 `bin/step-merge <N>`
   (中で `gh pr merge --merge --delete-branch`)

5. 全 PR 処理後、build host で実行するコマンドをユーザに提示:
   ```sh
   git pull --ff-only && bin/build-all --pending
   ```

### upstream Issue (upstream 更新) の全自動フロー

Issue は daily-ops Phase 0.5 (`bin/check-upstream`) が立てる (fallback: workflow_dispatch)。

```
gh issue list --state open  →  [<pkg>] upstream version: <new_pkgver> の Issue を列挙
```

Issue 本文は `.github/scripts/create_upstream_issue.py` が機械的に生成した
もので、verdict も supply-chain 監査結果も付いていない (現 PKGBUILD の
`source=` 行の引用 + human review checklist のみ)。**Issue に書かれた
checklist に沿った調査を Claude 自身がこのセッション内で行い**、その結果
で以下のように分岐する:

1. upstream の公式 release/tag ページを確認 (source URL が typosquat /
   domain spoof されていないか)
2. 新 source の sha256 を実測して pin 候補を得る
3. 新旧 upstream tarball の `build()`/`package()`/`prepare()` に影響する
   ファイル (Makefile / Cargo.toml / pyproject.toml 等) の diff、
   dependency 変更、release notes ( breaking change / security fix ) を確認
4. 上記から自分で verdict 相当の判断をする:

| 調査結果 | Claude の動作 |
|---|---|
| pkgver + sha256sums の機械的更新のみで良い (safe-to-bump 相当) | PKGBUILD/sha256/.SRCINFO/REVIEW.md を更新 → `git commit -S` → `gh pr create` (push 時に pre-push gate 通過) → `gh pr merge` → ユーザに `bin/build-all <pkg>` を提示 |
| build/depends の手当が必要 (needs-attention 相当) | 調査結果を踏まえ PKGBUILD を適切に改修 → あとは上と同じ |
| supply-chain 上の懸念あり、または breaking change で依存 pkg (= [nekono] 内の他 pkg) との互換性が壊れる (block 相当) | ユーザに調査結果を要約して報告し、判断を仰ぐ。自動では何もしない (Issue は open のまま、コメントで保留理由を記録) |
| 誤検知疑い (nvchecker の誤検知等) | 内容を示しユーザに確認してから close |

### build host 作業

`bin/build-all` / `bin/update-repo` / `bin/publish` は build host 上での実行が必要 (署名用 rga・
`~/.config/nekono-pacman/publish.env`・rclone)。build host は 2026-07-14 に nekono-pacman0 から
**Claude Code が動いているこのマシン**へ移った。build host 上なら Claude が merge 後に
`bin/build-all --pending` → `bin/publish` → 配信検証まで直接実行する (手順・判定・失敗時の復旧は
`.claude/skills/daily-ops/`)。build host でない環境では、従来どおり merge 後に実行コマンドを提示するのみ:

```sh
cd ~/nekono-pacman-distribution
git pull --ff-only
bin/build-all --pending
```

---

## デイリー運用 (検知〜生成 → Issue / PR 消化)

daily-ops (skill) の Phase 0.5 が `bin/check-upstream` / `bin/check-deps` で
新規 Issue / PR をローカル生成する (旧 cron workflow は schedule 遅延のため撤去済み。
fallback は workflow_dispatch)。Claude に「PR 消化して」と伝えれば上記の全自動フローで処理する。

### Issues タブ (upstream 更新検知 経由)

新規 Issue title は `[<pkg>] upstream version: <new_pkgver>`。本文は
`create_upstream_issue.py` が機械生成した human review checklist のみ
(verdict や supply-chain 監査結果は含まれない。Actions 上の AI 事前調査は
廃止済み、上記「自動化 (GitHub Actions)」section 参照)。Issue 処理時に
**Claude がこの checklist に沿って自分で調査**し、判断する:

| 調査結果 | 対応 |
|---|---|
| pkgver + sha256sums の機械的更新のみで良い | PKGBUILD の pkgver / sha256sums を更新 → `.SRCINFO` 同期 → `git commit -S` → PR open (push 時に pre-push gate 通過) → judgment review して merge → `bin/build-all <pkg>` → Issue close。 |
| build script / depends 変化あり | Claude が build script diff / dependency 変化を調査した上で PKGBUILD を改修。あとは上と同じ流れ。 |
| supply-chain 上の懸念、または [nekono] 内の依存 pkg との breaking change | Claude がユーザに報告して止まる。 |

疑義がある場合 (例: nvchecker の誤検知で立った Issue) は、内容を読んで
close する。冪等性 key は title なので、close されていても同 title の
再検知は skip される (= 二重立て防止)。

### Pull Requests タブ

#### bot 自動 PR (`bin/check-deps` 経由)

branch 名 `deps/<pkg>-pkgrel-<N+1>`、title `<pkg>: pkgrel bump to <N+1>
(deps changed)`。

1. **「PR review 時の個別事情」 表 (上記) で該当 pkg を確認**。該当する
   なら `gh pr close <N>` して別経路 (upstream 更新 Issue) で対応。
2. 3 点チェック事前修正 (REVIEW.md / .SRCINFO / .deps.lock)。
3. `git commit --amend -S --no-edit` + `git push --force-with-lease`
   (push 時に pre-push gate が走る)。
4. push が通れば CI 待ちは無い。`gh pr merge <N> --merge --delete-branch`。

#### 手動 bump PR (= upstream 更新 Issue 由来の PR)

`pkgs/<pkg>` ディレクトリの PKGBUILD / .SRCINFO / .deps.lock を更新して
立てる PR。CLAUDE.md 規約「1 PKGBUILD update = 1 commit」「`-S` 署名」を
守る。

merge 前のチェックリスト:

- [ ] push 時の pre-push gate (`bin/prepush-review`) が通っていること
      (block されたら内容を直してから push。 override は緊急時の
      `git push --no-verify` のみ)
- [ ] **judgment review** (機械 gate の通過 ≠ 承認): diff を読んで source URL
      が upstream official か / build 関数に怪しい step が無いか / depends が
      整合するかを自分で確認
- [ ] `REVIEW.md` の「更新履歴」 section に当該 release の 1 行を追記済み
      (review 日付、PKGBUILD repo SHA、upstream tag commit SHA、findings)
- [ ] AUR との意図的 diff (例: `slirp4netns` を depends に維持) があれば
      REVIEW.md の「依存方針」 section に理由を書く
- [ ] build host で `makepkg --verifysource` で sha256 検証、build 出力に
      新規 install path / 警告がないか目視確認
- [ ] PR title / body で `Closes #N` を入れ、merge で対応 Issue が auto
      close されること

### 朝 routine (推奨)

毎朝 1 度、Claude に「PR/Issue 消化して」と伝える (非対話の `opencode run` +
systemd timer でも可。ask ゼロで完走する設計)。Claude が全自動で検知〜生成 →
Issues/PRs の処理を行う。終了後、build host で:

```sh
cd ~/nekono-pacman-distribution
git pull --ff-only
bin/build-all --pending   # 末尾で repo-add まで完了。"nothing to build" が出れば消化完了
```

`bin/build-all` 完了後、 build host 自身を含む client 側で
`sudo pacman -Sy && pacman -Si <pkg>` で新 version が解決できれば配信反映済み
(= nginx は Tailscale 越し file 配信のみ、 reload 不要)。

## Package の退役 (retirement)

不要になった package を [nekono] から外す手順。 `pkgs/<name>/` を消すだけでは
**db と repo/x86_64/ の `.pkg.tar.zst` が残る** ので、別途 `repo-remove` +
`bin/prune` が必要。 `bin/build-all` が両方を自動でやるように整えてある。
broker / typed tool 経由では `step_retire_pr` (`bin/step-retire-pr <pkg>`) が
repo 側の機械作業 (削除・README/nvchecker/.gitignore/CLAUDE.md 整理・署名 commit・
push・PR 作成) をまとめて行う (merge は user 承認後)。

1. ローカル (この repo, master):
   ```sh
   git rm -r pkgs/<pkg>/
   # README.md「配布パッケージ一覧」 から該当行を削除
   # nvchecker.toml の [<pkg>] section を削除
   git commit -S -m "<pkg>: retire (<reason>)"
   git push
   ```
2. Build host:
   ```sh
   cd ~/nekono-pacman-distribution
   git pull --ff-only
   bin/build-all --pending
   # build-all は pkgs/ に PKGBUILD が無く db に entry が残っている pkg を
   # 検出し、 repo-remove --sign で db から外したあと bin/prune を呼んで
   # `.pkg.tar.zst{,.sig}` も削除する。 retirement は --pending / 個別 pkg
   # 指定とは独立に常に走る。
   ```
3. Client 側 (ayaka 等):
   ```sh
   sudo pacman -Rns <pkg>     # まだ install されていれば
   sudo pacman -Sy            # repo db refresh
   ```
4. ansible-nekonodesk: `roles/os_packages/vars/Archlinux.yml` の
   "Self-hosted (nekono repo)" block から該当行を消す PR を別途出す
   (= 次回 ansible run で client から消える)。

## ansible-nekonodesk との分担

| 領域 | 置き場所 |
|---|---|
| PKGBUILD / build script / signing pipeline | nekono-pacman-distribution (この repo) |
| build host 自体のセットアップ (apt 系・rga クライアント・nginx 設定) | ansible-nekonodesk の Arch path 経由で別 host として管理 |
| client 側 `/etc/pacman.conf` の `[nekono]` 設定 + pacman-key 信頼 | ansible-nekonodesk の `pacman_nekono_repo` role (新規) |
| self-hosted apps の install (`pacman -S vesktop-bin` 等) | ansible-nekonodesk の `apt_packages/vars/Archlinux.yml` の "Self-hosted (nekono repo)" block |

## トラブル時の参照ルール

| 症状 | 疑う場所 |
|---|---|
| `pacman -Sy` で `[nekono]` の signature 検証失敗 | (1) nekono.db.tar.gz.sig が無い (= bin/update-repo が `--sign` 付きで走っていない) (2) client 側 pacman-key の Nekono key trust が切れている (3) build host で署名した GPG key と client が信頼している key の fingerprint 不一致 |
| `[nekono]` repo にアクセスできない (404 / 接続不可) | (1) build host の nginx が落ちている (2) Tailscale が切れている (3) pacman.conf の Server URL が古い (4) repo/x86_64/ にファイルが無い |
| `makepkg` で signature 検証失敗 | upstream の release tarball が差し替わった可能性 → PKGBUILD の sha256sums を再 review して更新、または PKGBUILD のバージョンを bump |
| Claude review 後の PKGBUILD が build host で fail | makedepends 不足 / upstream の API change / 等。build host で `makepkg --verifysource` だけ走らせて切り分け |
