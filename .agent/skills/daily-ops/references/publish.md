# Phase 4: publish (`dist_publish`) と配信検証

`dist_publish` は署名済みの `repo/x86_64/` を配信ホスト `nekono-dist0` の
dufs WebDAV (`:8080`) へ送る。配信ホストは署名鍵を持たず、client は
`SigLevel=Required` で Nekono GPG を検証する。build 成功を `build_verify` で
確認できた後は、確認なしで続けて実行してよい。

## 前提チェック

`preflight` の publish 状態と build_host 状態を見る。認証情報は builder VM 側に
あり、tool の結果には出てこない。読み出そうとしない。publish 状態が `unknown` の
場合は理由を確かめるまで実行しない。

## 実行

`dist_publish` を実行し、応答が1行返るまで待つ。結果は `ok`、`pass`、
`copied_new` (新規に送った件数)、`deleted` (削除した件数)、`deleted_files`
(削除したファイル名の一覧)、`error`、`rc` で返る。想定どおりの追加と削除に
なっているかを見る。`deleted_files` は控えておく。次の `dist_verify` の
`retired` に渡すのが、撤廃分の 404 を確認する唯一の経路である。

publish は2 pass で行われる。dufs WebDAV は mtime を保存できず、size だけの比較に
なる。`*.sig` は常に同じ size なので、1 pass だけだと古い sig が新しい db の上に
残り、client の署名検証が落ちる事故が実際にあった。そのため pass 1 で pkg の
追加と撤廃の削除を行い、pass 2 で db と sig を強制更新する。この順序により、
db が参照する pkg がまだ無い状態も client には見えない。

## 配信検証

`dist_verify` で、client が匿名 GET で取得する物が手元と一致するか確認する。
`files` 引数には `nekono.db.tar.gz` とその `.sig` の両方、今回 build した pkg の
`.pkg.tar.zst` と `.sig` のファイル名を含める。結果はファイルごとに
MATCH (一致)、MISMATCH (不一致、または取得失敗)、LOCAL_MISSING (手元に無い)
のいずれかで返る。db と sig の両方が MATCH であることを必ず確認する
(sig の stale が過去の事故)。

撤廃分は、`dist_publish` の `deleted_files` をそのまま `retired` 引数に渡す。
結果は GONE (配信側で 404) か STILL_PUBLISHED (まだ配信されている) で返る。
`deleted_files` が空なら `retired` も空でよい。成功と言えるのは、`files` が
すべて MATCH で、`retired` がすべて GONE のときだけである。検証結果が自分の
結論より優先する。

## 「build 済みだが未 publish」かもしれない時

先に `dist_verify` で db と sig を照合する。両方 MATCH なら配信は最新で publish は
不要。MISMATCH なら前回の build 後に publish されていないので、そのまま publish する。

## その先 (user に依頼する範囲)

client での `sudo pacman -Sy && pacman -Si <pkg>` による新 version の解決確認は
sudo を伴うので user に依頼する。自分では実行しない。
