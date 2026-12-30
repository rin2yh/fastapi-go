---
name: wasm2go-port
description: 既存のライブラリや言語処理系(Python、Rust、C/C++など)をwasmにし、goccy/wasm2goでGoパッケージへ変換するときに使う。「〜をGoで動かしたい」「〜-goを作りたい」「wasm2goで移植」「wasm2goの変換が止まる」といった依頼が対象。
---

# wasm2go-port

本物のライブラリをwasmにし、goccy/wasm2goでGoパッケージへ変換する。範囲は、変換後のパッケージがビルドでき、Goから呼べることを確かめるまで。利用者向けのGo APIの設計は、その後の別の作業として扱う。

実例は https://github.com/rin2yh/go-fastapi-wasm2go の `build/`(CPython + pydantic-core + FastAPI)。特に `build.sh` は、材料の取得から変換までを通しで行う。読める場合は、手を動かす前に読む。

## 進め方の原則

変換は1回に何分もかかり、メモリも数GB使う。go-fastapi-wasm2goでは約1.25万関数のwasmで8分強、約4.3GBだった。だから、**wasmの段階で直せる問題はすべて直してから変換する**。

始める前に次を確かめる。会話から分かるものは聞き直さない。

- **利用者が書く言語**。「PythonのアプリをGoに載せる」のか、「Goでアプリを書き、中で本物が動く」のかで、ホスト関数の形が変わる。go-fastapi-wasm2goではここを取り違えて手戻りした。
- **本物を使うこと**。似たものを自作する案に置き換えない。
- **動かす場所**。サーバーか、ブラウザか。

## 1. 先行例と材料を調べる

1. 同じ対象をGoやWASIで動かしている例を検索する。静的リンクの手順や必要なパッチが見つかることが多い。
   - CPython: goccy/go-python、goccy/python-wasm、ClayGendron/wasi-python、ChrisRx/pywasi
   - その他の処理系: goccy/go-spidermonkey、goccy/go-perl
2. goccy/wasm2goのREADMEと `docs/`(`cli.md`、`wasi.md`、`large-modules.md`、`memory-sharing.md`)を読む。更新が速いので、以下の記述と食い違えば現在の資料を優先する。
3. ncruces/wasm2goは別のツール。小さなCライブラリ向けで、単一ファイルを出力する。
4. 既製のwasmがあれば、まずそれで対象が動くかを確かめる。不要なものまで入っていて大きい場合は、必要な部分だけで自前ビルドする。go-fastapi-wasm2goでは111MB・約10万関数が12.4MB・約1.25万関数になった。

材料は版とSHA-256を固定する。取得が拒否された場合は、許可されている公式の配布元で同じものを探し、なければ利用者に伝える。

## 2. wasmを作る

対象は `wasm32-wasip1`、形式はリアクター(`-mexec-model=reactor`)。コンパイラはwasi-sdkを使う。

### 守ること

- **例外処理の命令を出さない。** goccy/wasm2goが読める例外処理は旧形式だった(2026年12月時点)。Rustは `panic=abort` にし、標準ライブラリも作り直す。
- **1つに静的リンクする。** 動的リンクを前提にしない。
- **ネイティブ拡張は組み込みとして登録する。** CPythonなら `PyImport_AppendInittab` にドット区切りの完全名を渡す。
- **橋渡しのCは小さく保つ。** 初期化、メモリ確保、実行、ホスト関数の受け渡しだけにし、残りは対象の言語かGoに置く。
- **デバッグ情報を落とす。** 変換前に `llvm-strip --strip-debug` をかける。

### Rustのライブラリ

- `crate-type = ["staticlib"]` のまとめ用クレートを作り、対象を依存に入れる。対象が `cdylib` も作る設定なら `rlib` だけにする。残すと、使わない動的ライブラリのリンクで止まる。
- `RUSTC_BOOTSTRAP=1 cargo build --release --target wasm32-wasip1 -Zbuild-std=std,panic_abort`。標準ライブラリのソースは `$(rustc --print sysroot)/lib/rustlib/src/rust/library` に置く。`rustup` で取れなければ、rust-lang/rustの同じ版のタグから取る。
- できた `.a` からクレート自身のオブジェクトだけを取り出してリンクする。`compiler_builtins` を入れると、wasi-libcの数学関数が置き換わる。
- PyO3を使うものは `PYO3_CONFIG_FILE` で、32ビット、静的、対象のPythonの版を指定する。

### CPythonを含む場合

- `python3 Platforms/WASI build` でビルドする。追加モジュールは `Modules/Setup.local` に書き、`make` し直す。
- リンクは `make -n python.wasm` が表示するコマンドを使い、`Programs/python.o` だけを自前のmainに差し替える。
- zlibは `-DHAVE_UNISTD_H` をつけてビルドする。つけないと `off_t` の幅が食い違い、`function signature mismatch` の警告が出る。この警告は実行時の停止につながるので、残さない。
- 標準ライブラリとパッケージは、バイトコードにして無圧縮のzip1つにまとめる。`.dist-info` も入れる(`importlib.metadata` が読む)。バイトコードを作るPythonは、同じ版にそろえる。
- スレッドとソケットは使えない。`_ssl` がなければ、`ssl` は型名だけの代替モジュールにする。anyioは `_interpreters` と `_interpqueues` も読み込む。スレッドで動かす処理は、その場で実行するように差し替える。

## 3. ホストとの境界を決める

asyncのある対象では、次の形がうまくいった。

- 1つのgoroutineが1つのインスタンスを所有し、モジュールに触るのはそのgoroutineだけにする。
- ゲストのイベントループの待ち時間を、ホスト関数 `poll(timeout)` にする。待つのはGoの役目になり、1インスタンスでも処理が並行に進む。`asyncio.run` が必要とするsocketpairも要らなくなる。
- ホスト関数は `poll`、`read`、`send` の3つで足りる。やり取りは、種類、ID、JSON、生データからなるフレームにする。
- ゲストからGoの関数を呼ぶ処理は、フレームを送って結果のフレームを待つ形にする。

## 4. 初期化済みの状態を焼き込む

起動の重い対象は、初期化と主要なインポートまで済ませた状態を `wasmtime wizer` で保存する。

```sh
wasmtime wizer -W unknown-imports-trap=y -S cli=y,inherit-stdin=n,inherit-stdout=y,inherit-stderr=y \
  --init-func <初期化の関数> --dir <root>::/ -o app.wasm guest.wasm
```

- 読み込むファイルの位置も記録されるので、実行時には同じ内容を同じパスに置く。
- **乱数の種とハッシュの種も固定される。** 乱数は起動時に種を入れ直す。文字列ハッシュの種が固定されると、公開環境ではハッシュ衝突攻撃に弱くなる。対処できなければ、利用者に必ず伝える。
- 代わりに、プロセス起動時に1回初期化し、wasm2goの `NewSharedSnapshot` で複製する方法もある。

## 5. 変換の前に動かす

wasmtimeのPythonパッケージでホスト関数の代役を書き、本番と同じフレームで一通り動かす。正常系、エラー、並行処理、ホスト関数の呼び出しを確かめる。ここなら数秒で試し直せる。

続けて規模と、残っているインポートを確かめる。

```sh
wasm2go -dump -i app.wasm
```

## 6. 変換する

```sh
GOGC=30 GOMEMLIMIT=4500MiB wasm2go -i app.wasm -out-dir internal/guest -pkg guest -import <モジュール>/internal/guest
```

- 上は関数の本体が1MiBを超えるときの形。**1MiB以下のときは `-out-dir` の代わりに `-o internal/guest/guest.go` を使う。** 小さなモジュールに `-out-dir` を渡すと、コードは標準出力に出るだけでファイルは作られず、終了コードは0になる。
- `-o` でも、同じディレクトリに `.s` や補助の `.go` が数十個できる。専用のディレクトリを用意する。
- 出力先は空にしてから始める。古いファイルは自動では消えない。
- 裏で実行してログへ書き、終了コードを確かめる。最後の集計が表示されてからファイルが書き出されるまでに間がある。**プロセスの終了を待ってから**次へ進む。
- 強制終了(137)はメモリ不足。上の制限を下げ、可能ならスワップを足す。

### 途中で止まったとき

- `jump-table ... not followed by indirect JMP` または `indexed load`: 関数をアセンブリに直す処理が、Goコンパイラの出力した形に未対応。まず最新のwasm2goで試す。直らなければ、`internal/gcasm` のamd64側とarm64側の該当エラーを `errUnsupportedJumpTable` で包む。その関数だけがGoの本体のまま残る。go-fastapi-wasm2goの `build/wasm2go-jumptable.patch` が実例。**両方を同時に直す。** 片方だけだと、もう片方で最初からやり直しになる。
- その他のアセンブリ化の失敗: 同じように、関数単位でGoの本体へ戻す仕組みがないかを探す。最後の手段は `-pure`(すべてGoの本体)。
- wasm2goに手を入れたら、関係するテストを通し、差分をパッチとしてリポジトリに残す。元のリポジトリへのIssueやPRは、利用者に頼まれたときだけ出す。

## 7. 生成物を確かめる

- 複数パッケージの出力では、`Module`、`HostImports`、WASIの設定は `base` パッケージにあり、エクスポートは `guest.FgExec(m, p)` のような関数になる。`-o` の出力では `m.FgExec(p)` のようなメソッドになる。
- `_initialize` がエクスポートに残っているときは、`New` の直後に `Initialize` を1回呼ぶ。wizerで焼き込んだwasmでは、エクスポートから消えるので不要。有無は `-dump` で分かる。
- wasmtimeで得た出力を期待値として保存し、Go版の出力と1バイト単位で比べる。
- ホストのファイルを見せる必要がなければ、`base.NewMemFS()` にzipを置いて渡す。
- 次を実行する。
  - `go vet`、`go test`、`go test -race`
  - `-count=30` ほどの繰り返し(JSONのキー順など、毎回変わる要素が見つかる)
  - 空の `GOCACHE` でのビルド時間、バイナリの大きさ、起動時間、メモリ
  - `GOOS=darwin GOARCH=arm64` などのクロスビルド
- 手順を1本のスクリプトにまとめ、別のディレクトリで最初から実行して、同じテストが通ることを確かめる。

## 8. 報告する

次を分けて伝える。動いた範囲を「移植完了」と言い換えない。

- 実際に動かして確かめたこと
- 実装したが、テストはこれからのこと
- 未対応のこと
- 実測値と、測った環境
- wasm2goなどに加えた修正
- 種の固定など、公開環境で問題になる点
- 同梱した成果物のライセンス
