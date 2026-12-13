# qview review

## 状態

**review 済み、approve** (2026-05-15)

AUR の `qview` PKGBUILD (pkgver=7.1, pkgrel=2) を fork。改変なし、そのまま採用。

## Source

- AUR: https://aur.archlinux.org/packages/qview
- Upstream: https://github.com/jurplel/qView (= PKGBUILD maintainer `jurplel` 本人の repo)
- Homepage: https://interversehq.com/qview/

## 検証結果

- [x] `source` URL = `github.com/jurplel/qView/archive/refs/tags/7.1.tar.gz`
  - upstream 公式 repo (jurplel が author、2018 から運用)、typosquatting なし
- [x] `sha256sums` が upstream tarball と一致
  - 実測: `89189b508b60526af09a15bc7b467eecb7f3d074f5dd21d251afe23406b24e8a`
  - PKGBUILD 値: `89189b508b60526af09a15bc7b467eecb7f3d074f5dd21d251afe23406b24e8a`
  - 一致
- [x] Tag `7.1` の git commit (`0ec246b78c310d5c842836a91566db24037c75c2`) は
      **GPG verified** (= author `jurplel` / Benjamin O が署名)、tampering なし
- [x] `makedepends`: `qt6-tools` (qmake6 のため、妥当)
- [x] `depends`: `qt6-base`, `hicolor-icon-theme` (= Qt6 GUI + icon theme、標準)
- [x] `optdepends`: `qt6-imageformats`, `kimageformats`, `qt6-svg` (= 追加 image format support、optional)
- [x] `build()`: `qmake6 PREFIX=/usr && make` — 標準パターン、network fetch / eval / 怪しい構造なし
- [x] `package()`: `make INSTALL_ROOT="$pkgdir/" install` — 標準
- [x] license `GPL3` — upstream GPL-3.0 と一致

## 結論

**approve** — そのまま build host で `makepkg -s --sign --key 483D...` 可。
upstream の release pipeline と PKGBUILD maintainer の identity が一致しており、
supply chain として強い。

## 更新方針

upstream の新 tag が出たら:
1. AUR で pkgver / pkgrel / sha256sums の値を確認
2. このディレクトリの PKGBUILD を差し替え
3. sha256 を独立に再計算 (= AUR の値を盲信せず `curl -fsSL <url> | sha256sum` で照合)
4. tag commit が GPG verified か gh api で確認
5. REVIEW.md に確認日 + 結論 update

## 更新履歴

| 日付 | release | review した PKGBUILD repo SHA | upstream tag commit | findings |
|---|---|---|---|---|
| 2026-05-15 | 7.1-2 | `f09fb22` | upstream tag `7.1` | 初回 add、 AUR fork (pkgver=7.1, pkgrel=2)、 改変なし |
| 2026-06-15 | 7.1-3 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): qt6-tools 6.11.1-1 → 6.11.1-3 |
| 2026-07-31 | 7.1-4 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): qt6-tools 6.11.1-3 → 6.11.1-4 |
| 2026-08-21 | 7.1-5 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): qt6-base 6.11.1-1 → 6.11.2-2、qt6-tools 6.11.1-4 → 6.11.2-1 |
| 2026-08-30 | 7.1-6 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): qt6-base 6.11.2-2 → 6.11.2-3 |
| 2026-10-03 | 7.1-7 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): qt6-tools 6.11.2-1 → 6.11.2-2 |
| 2026-10-08 | 7.1-8 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): qt6-base 6.11.2-3 → 6.12.0-2, qt6-tools 6.11.2-2 → 6.12.0-1 |
| 2026-10-15 | 7.1-9 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): qt6-base 6.12.0-2 → 6.12.0-3 |
| 2026-11-11 | 7.1-10 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): qt6-base 6.12.0-3 → 6.12.0-4 |
| 2026-11-12 | 7.1-11 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): qt6-base 6.12.0-4 → 6.12.0-5 |
| 2026-11-25 | 7.1-12 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): qt6-base 6.12.0-5 → 6.12.1-1, qt6-tools 6.12.0-1 → 6.12.1-1 |
| 2026-12-13 | 7.1-13 | (this PR) | — (pkgrel bump のみ) | `pkgrel` +1 (deps changed): qt6-base 6.12.1-1 → 6.12.1-2 |
