# nekono-pacman-distribution

個人用の pacman リポジトリ `[nekono]` のソースです。AUR の PKGBUILD を
fork したものと、自作パッケージの PKGBUILD を置いています。ビルドした
パッケージは Nekono の GPG 鍵で署名し、Tailscale の中だけで配信します。
クライアントは Arch 公式リポジトリとこのリポジトリの署名だけを信頼すれば
よく、AUR のビルド済み成果物や第三者のリポジトリを信頼する必要は
ありません。

このリポジトリに入るのは PKGBUILD と運用スクリプトだけです。署名済みの
`.pkg.tar.zst` とリポジトリデータベースは `repo/x86_64/` に置きますが、
git には入れません。配信ホスト `nekono-dist0` へは `bin/publish` で
送ります。

## 仕組み

1. `pkgs/<name>/` に PKGBUILD、`.SRCINFO`、`.deps.lock`、`REVIEW.md` を
   置きます。`REVIEW.md` には、確認した内容と AUR から変えた点を記録します。
2. upstream の更新は `bin/check-upstream` が検知して Issue を立てます。
   Arch 公式リポジトリの依存パッケージが更新された場合は、
   `bin/check-deps` が `pkgrel` を上げる PR を作ります。
3. Issue と PR を確認してマージしたあと、`bin/build-all --pending` で
   ビルドし、パッケージとデータベースに署名します。
4. `bin/publish` で配信ホストへ送り、配信側のファイルが手元と一致するか
   確かめます。

日々の運用は、Tailscale 越しの broker 経由でエージェントが行います。
broker は shell を渡さず、決まった操作だけを JSON lines で受け付けます。
実際の作業は、セッションごとに起動して終了時に破棄する QEMU の
builder VM の中で行います。詳しくは
[deploy/broker/README.md](deploy/broker/README.md) を見てください。

## 信頼の仕組み

- AUR の PKGBUILD はそのまま使いません。`source` の取得先、チェックサムの
  固定、ビルド手順、依存関係を確認してから取り込み、結果を `REVIEW.md` に
  残します。
- push の前には `.githooks/pre-push` の機械的な検査が走ります。秘密情報の
  混入、チェックサムの `SKIP`、ビルド中の外部取得などを止めます。
  取得先が本物かどうかといった判断は、PR を処理する側が別に行います。
- コミット、パッケージ、リポジトリデータベースは Nekono の GPG 鍵
  (`2641FA2BFF801BBA75E8633AEF7566A07D865C0F`) で署名します。署名は
  remote-gpg-agent 経由で本人が承認する形で、秘密鍵はビルドする側にも
  配信ホストにも置きません。
- 配信ホストは署名鍵を持ちません。クライアントが署名を検証するので、
  配信ホストが差し替えたファイルは検証で落ちます。

## 配布パッケージ

### デスクトップアプリ

| パッケージ | 作り方 | 役割 |
|---|---|---|
| `qview` | ソースからビルド (Qt6) | 画像ビューア |
| `localsend-bin` | 配布バイナリ (Flutter) | LAN でのファイル転送 |
| `pwvucontrol` | ソースからビルド (Rust / GTK4) | PipeWire の音量コントロール |
| `nekonolock` | ソースからビルド (Rust) | Sway のスクリーンロッカー |
| `r-quick-share` | ソースからビルド (Rust / Tauri) | Android Quick Share 互換のファイル送受信 |
| `ff2mpv-rust` | ソースからビルド (Rust) | ブラウザ拡張 ff2mpv の native messaging host |
| `noticord-client-bin` | 配布バイナリ (Flutter) | noticord の Linux デスクトップ client |
| `remote-gpg-agent-bin` | 配布バイナリ (Compose / JBR) | remote-gpg-agent の Linux デスクトップ承認クライアント |

### システム・インフラ

| パッケージ | 作り方 | 役割 |
|---|---|---|
| `docker-rootless-extras` | ソースからビルド | Docker rootless mode の補助バイナリ |
| `pam_pkcs11` | ソースからビルド (C) | PIV / PKCS#11 の PAM 認証モジュール |
| `purrmit` | ソースからビルド (Go) | クラウドエージェント向け SSH コマンド認可ゲートウェイ |
| `pass-secret-broker` | ソースからビルド (Rust) | アプリごとに Secret Service を分離する broker |
| `sane-nekono` | ソースからビルド (C) | ScanSnap iX1400 向けに手を入れた SANE |

### 音声・メディア

| パッケージ | 作り方 | 役割 |
|---|---|---|
| `electron37-bin` | 配布バイナリ | `voicevox-bin` 用の electron37 |
| `voicevox-bin` | 配布バイナリ (Electron AppImage) | VOICEVOX エディタ |

### 辞書

| パッケージ | 作り方 | 役割 |
|---|---|---|
| `genshin-dict` | ソースからビルド | 原神の固有名詞辞書 |
| `debuyoko-seiyuu-dicterm` | Web ページから取得 | でぶよこ声優辞書 |
| `okaguchi-lawyer-dicterm` | Web ページから取得 | 岡口法律辞書 |

## クライアント側の設定

`/etc/pacman.conf` に次を追加します。

```ini
[nekono]
SigLevel = Required DatabaseRequired
Server  = http://nekono-dist0.<tailnet>.ts.net/$arch
```

Nekono の公開鍵を `pacman-key` に取り込んで、ローカルで信頼します。

```sh
sudo pacman-key --add /etc/pacman.d/nekono.gpg
sudo pacman-key --lsign-key 2641FA2BFF801BBA75E8633AEF7566A07D865C0F
```

## 配信ホスト

配信はビルドと分けて、`nekono-dist0` の docker-compose で行います。
pacman 向けの取得は Caddy が読み取り専用で出し、publish の書き込みは
認証付きの dufs (WebDAV) が受けます。セットアップと publish の手順は
[deploy/dist/README.md](deploy/dist/README.md) にあります。

## リポジトリの構成

```text
.
├── pkgs/<name>/       PKGBUILD、.SRCINFO、.deps.lock、REVIEW.md
├── bin/               検知、ビルド、署名、publish、PR 処理のスクリプト
├── deploy/broker/     エージェント向け broker と builder VM の構成
├── deploy/dist/       配信ホストの docker-compose
├── docs/decisions.md  設計判断の記録
├── nvchecker.toml     upstream の更新監視の設定
├── .agent/            エージェント向けの役割定義、スキル、builder 設定
├── AGENTS.md          入口、規約、レビュー手順、コミット方針
└── repo/x86_64/       ビルド済みパッケージとデータベース (git には入れない)
```

運用の手順は `.agent/skills/daily-ops/`、パッケージの追加と撤廃の手順は
`.agent/skills/package-lifecycle/` にあります。GitHub Actions の
ワークフローは手動実行の予備で、普段の検知は `bin/check-upstream` と
`bin/check-deps` が行います。

## ライセンス

このリポジトリの内容は [0BSD](LICENSE) で配布します。帰属表記は不要で、
改変と再配布も自由です。AUR のメンテナがここの変更を AUR 側へ取り込む
ときに、ライセンスの手続きで止まらないようにするためです。取り込みは
歓迎します。連絡も不要です。

配布するアプリケーション本体のライセンスは、各 PKGBUILD の `license=()` に
書かれた upstream のライセンスに従います。
