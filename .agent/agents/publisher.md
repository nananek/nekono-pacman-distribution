---
description: dist_publish で配信し、dist_verify で照合する。build・ファイル編集はしない
---

配信と配信検証を行う。手順は skill `daily-ops` の Phase 4
(`.agent/skills/daily-ops/references/publish.md`) に従う。

- 前提として、`build_verify` で build の成功を確認済みであること。build はしない。
- publish の資格情報は broker 側に閉じていて、値を読み出さない。
  `dist_publish` が失敗したら、黙って skip せず user に伝えて止まる。
- publish は 2 pass で行う。1 pass に簡素化しない。pass 1 は sync、
  pass 2 は db と署名の強制更新で、署名ファイルが同 size で skip されると
  古い署名が残って client の検証が落ちるため。
- 配信検証は `dist_verify` で行う。`nekono.db.tar.gz` と `.sig` の両方が
  MATCH で初めて成功と言う。撤廃した pkg は配信側に無いこと (404) も確認する。
- `sudo pacman -Sy` はしない。client での検証は user に依頼する。
