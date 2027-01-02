---
name: require-rebuilt-parts
description: internal/partsを作り直したPRがmainに入ったあと、go.modのrequireにある部品の版を書き直すPRが自動でできたことを確かめる。「部品を作り直した」「requireの版」「外からgo getすると古い部品になる」「build/build.shを回した」といった場面で使う。internal/partsを変えるPRを出すとき、マージされたときにも使う。
---

# require-rebuilt-parts

`go.mod` の `require` にある部品(`internal/parts/c0`〜`c3`・`h`・`p`)の版は、作り直した部品が入ったmainのコミットを指す。
書き直すPRは、ワークフロー `Require rebuilt parts`(`.github/workflows/require-parts.yml`)が作る。手では出さない。

## なぜ必要か

- リポジトリの中では `replace` が効き、`internal/parts` のフォルダがそのまま使われる。
- 外から `go get` した人には `replace` が読まれず、`require` の版の部品が渡る。
- 版は「部品が入ったmainのコミット」を指すので、部品を作り直したPRの中では書けない。

書き直すまで、外からの利用では、新しいGoのコードと古い部品の組み合わせになる。手元のテストとCIは `replace` を使うので、このずれには気づけない。#31 では、バリデーターを書いてもエラーにならず、検証されないまま通った。

## 仕組み

`internal/parts` を変えるコミットがmainに入ると、ワークフローが `require` の6行を、部品を最後に変えたmainのコミットの版に書き直し、ブランチ `require-parts` から「作り直した部品の版をrequireに書く」というPRを作る。

このPRではCIが動かない。変わるのは `require` の版だけで、CIは `replace` でフォルダの部品を使うので、利用者が必須のチェックを迂回してマージする。

## 部品を作り直すPRを出すとき

- PRの中では `require` を書き直さない。
- PRの説明と利用者への報告に、次の2つを目立つ場所に書く。
  - マージ後に、`require` を書き直すPRが自動でできること。それもマージが要ること
  - それまで、外からの利用で何が起きるか(例:「新しい機能が黙って効かない」)

## マージされたあと

聞かれるのを待たずに、次を確かめる。

1. ワークフローが成功し、`require` を書き直すPRができたこと。下の2と3を確かめてから、利用者にマージを頼む。マージされるまで、外からの利用でずれが続くことも伝える。

2. PRのブランチの `require` が、部品を最後に変えたコミットを指していること。

   ```sh
   git fetch origin main require-parts
   git log -1 --first-parent --abbrev=12 --format=%h origin/main -- internal/parts
   git show origin/require-parts:go.mod | grep parts/c1
   ```

   版の末尾の12文字が、上のコミットと同じになる。履歴が途中までの取得では違うコミットが出るので、先に `git fetch --unshallow` する。

3. 外から使って、作り直しで変わった動作が出ること。リポジトリの外のモジュールで行う。中で行うと `replace` が効いてしまう。

   ```sh
   export GOPROXY=direct GONOSUMDB='*' GOFLAGS=-mod=mod
   go mod init outside
   go get github.com/rin2yh/go-fastapi-wasm2go@require-parts
   grep parts/c1 go.mod
   go run .
   ```

   - 確かめる動作は、作り直しの理由になった機能にする。HTTPで呼ぶなら `httptest.NewServer(app)` で足りる。
   - 初回は部品の取得に数分かかる。

## ワークフローが失敗したとき

- PRの作成が拒まれたときは、リポジトリの設定「Allow GitHub Actions to create and approve pull requests」を利用者に確かめてもらう。
- 直したら、Actionsの画面からワークフローを手動で動かし直してもらう。
