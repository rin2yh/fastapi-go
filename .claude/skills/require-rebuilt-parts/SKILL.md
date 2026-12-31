---
name: require-rebuilt-parts
description: internal/partsを作り直したPRがmainに入ったあと、go.modのrequireにある部品の版が書き直されたことを確かめる。「部品を作り直した」「requireの版」「外からgo getすると古い部品になる」「build/build.shを回した」といった場面で使う。internal/partsを変えるPRを出すとき、マージされたときにも使う。
---

# require-rebuilt-parts

`go.mod` の `require` にある部品(`internal/parts/c0`〜`c3`・`h`・`p`)の版は、作り直した部品が入ったmainのコミットを指す。
書き直しは、ワークフロー `Require rebuilt parts`(`.github/workflows/require-parts.yml`)が行う。別のPRは出さない。

## なぜ必要か

- リポジトリの中では `replace` が効き、`internal/parts` のフォルダがそのまま使われる。
- 外から `go get` した人には `replace` が読まれず、`require` の版の部品が渡る。
- 版は「部品が入ったmainのコミット」を指すので、部品を作り直したPRの中では書けない。

書き直すまで、外からの利用では、新しいGoのコードと古い部品の組み合わせになる。手元のテストとCIは `replace` を使うので、このずれには気づけない。#31 では、バリデーターを書いてもエラーにならず、検証されないまま通った。

## 仕組み

- `internal/parts` を変えるコミットがmainに入ると、ワークフローが `build/require.sh` を動かす。
- `build/require.sh` は、部品を最後に変えたコミットの版を `require` の6行すべてに書く。`replace` の行は触らない。
- 変わっていれば、ワークフローが `Require the rebuilt parts` という題でmainにコミットする。

## 部品を作り直すPRを出すとき

- PRの中では `require` を書き直さない。
- PRの説明に、マージ後にワークフローが `require` を書き直すことを1行書く。

## マージされたあと

聞かれるのを待たずに、次を確かめる。

1. ワークフローが成功し、mainに `Require the rebuilt parts` のコミットが入ったこと。

   ```sh
   git fetch origin main
   git checkout --detach origin/main
   build/require.sh && git diff --exit-code go.mod
   ```

   差分が出なければ、`require` は部品を最後に変えたコミットを指している。

2. 外から使って、作り直しで変わった動作が出ること。リポジトリの外のモジュールで行う。中で行うと `replace` が効いてしまう。

   ```sh
   export GOPROXY=direct GONOSUMDB='*' GOFLAGS=-mod=mod
   go mod init outside
   go get github.com/rin2yh/go-fastapi-wasm2go@main
   grep parts/c1 go.mod
   go run .
   ```

   - 確かめる動作は、作り直しの理由になった機能にする。HTTPで呼ぶなら `httptest.NewServer(app)` で足りる。
   - 初回は部品の取得に数分かかる。

## ワークフローが失敗したとき

- プッシュが拒まれたときは、デプロイキー、環境 `require-parts` のシークレット、mainのルールセットの迂回リスト(Deploy keys)を利用者に確かめてもらう。
- 直るまでの間は、利用者に、外からの利用でずれが続くことを伝える。
- 手で書き直すときは、mainの最新から切ったブランチで `build/require.sh origin/main` を動かし、`go vet .` を通してPRにする。履歴が途中までの取得では動かないので、先に `git fetch --unshallow` する。
