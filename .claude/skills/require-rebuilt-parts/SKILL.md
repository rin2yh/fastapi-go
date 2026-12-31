---
name: require-rebuilt-parts
description: internal/partsを作り直したPRがmainに入ったあと、go.modのrequireにある部品の版を書き直す。「部品を作り直した」「requireの版」「外からgo getすると古い部品になる」「build/build.shを回した」といった場面で使う。internal/partsを変えるPRを出すとき、マージされたときにも使う。
---

# require-rebuilt-parts

`go.mod` の `require` にある部品(`internal/parts/c0`〜`c3`・`h`・`p`)の版を、作り直した部品が入ったコミットのものに書き直す。

## なぜ必要か

- リポジトリの中では `replace` が効き、`internal/parts` のフォルダがそのまま使われる。
- 外から `go get` した人には `replace` が読まれず、`require` の版の部品が渡る。
- 版は「部品が入ったmainのコミット」を指すので、部品を作り直したPRの中では書けない。**必ずマージ後にもう1つPRが要る。**

書き直すまで、外からの利用では、新しいGoのコードと古い部品の組み合わせになる。手元のテストとCIは `replace` を使うので、このずれには気づけない。#31 では、バリデーターを書いてもエラーにならず、検証されないまま通った。

## 部品を作り直すPRを出すとき

1. PRの説明と利用者への報告に、次の2つを目立つ場所に書く。作業の一覧の1行で済ませない。
   - マージ後に `require` の版を書き直すPRが要ること
   - それまで、外からの利用で何が起きるか(例:「新しい機能が黙って効かない」)
2. マージの通知が届いたら、聞かれるのを待たずに、以下の手順を始める。

## 手順

### 1. 部品が最後に変わったコミットを調べる

```sh
git fetch origin main
git log -1 --format=%H origin/main -- internal/parts
```

`require` がすでにこのコミットを指していれば、作業はない。

### 2. 版の文字列を得る

リポジトリの外の空のフォルダで行う。中で行うと `replace` が効いてしまう。

```sh
cd "$(mktemp -d)" && printf 'module x\n\ngo 1.27\n' > go.mod
GOPROXY=direct GONOSUMDB='*' go list -m -json \
  github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1@<コミット> | grep '"Version"'
```

`v0.0.0-20261231071503-36669f5a85dc` の形で返る。日時はコミットのUTCの時刻なので、手で組み立てない。

### 3. `go.mod` を書き直す

`require` の6行すべてを、同じ版にそろえる。変わったのが1つの部品だけでも、そろえる。`replace` の行は触らない。

そのあと `go vet .` を通し、mainの最新から切ったブランチにコミットしてプッシュする。コミットの題は `Require the rebuilt parts`。

### 4. 外から使って確かめる

リポジトリの外のモジュールから、作り直しで変わった動作を呼ぶ小さな `main.go` を書き、mainと、プッシュしたコミットの両方で動かす。

```sh
export GOPROXY=direct GONOSUMDB='*' GOFLAGS=-mod=mod
go mod init outside
for c in <mainのコミット> <プッシュしたコミット>; do
  sed -i '/go-fastapi-wasm2go/d' go.mod; rm -f go.sum
  go get github.com/rin2yh/go-fastapi-wasm2go@$c
  grep parts/c1 go.mod
  go run .
done
```

- mainでは古い動作、プッシュしたコミットでは新しい動作になることを見る。
- 初回は部品の取得に数分かかる。
- 確かめる動作は、作り直しの理由になった機能にする。HTTPで呼ぶなら `httptest.NewServer(app)` で足りる。

### 5. PRを出す

- 題は「作り直した部品の版をrequireに書く」。
- 説明に、いまのmainで外から使うと何が起きるかと、手順4の結果(版ごとの応答)を書く。
- 利用者には、マージされるまで外からの利用でずれが続くことを伝える。
