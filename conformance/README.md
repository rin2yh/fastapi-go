# FastAPI公式テストとの突き合わせ

FastAPI 0.170.1の公式テスト(`tests` と `scripts/tests`)を、変換後のインタプリタの中のpytestで動かします。
確かめるのはFastAPI本体の動作です。GoのAPIはリポジトリ直下のテストで確かめます。

結果と、失敗・対象外の理由の一覧は [RESULTS.md](RESULTS.md) にあります。

## 手順

Linux x86-64、Go、git、curlが必要です。

```sh
conformance/setup.sh   # テストと依存パッケージを conformance/work に用意する。最初の1回だけ
go run ./conformance   # 全件を動かし、RESULTS.mdを書き直す。4コアで約4分
```

一部だけ動かすときは、ファイルを渡します。RESULTS.mdは元のままです。

```sh
go run ./conformance tests/test_application.py
```

失敗と対象外のテストの出力は `conformance/work/failures.txt` に残ります。

## 結果の分け方

- **失敗**: FastAPIの結果が通常のPythonと違うもの。Cythonで変換した関数が通常のPython関数と違って見えることによるものも、ここに入ります
- **対象外**: スレッド、ソケット、子プロセスなどWASIにない機能や、焼き込んでいない拡張を、テストか例が必要とするもの
- **スキップ**: 公式テスト自身が、環境を見て飛ばしたもの

理由は [known.tsv](known.tsv) に手で書いています。理由のない失敗があるとき、または理由を書いたテストが通るようになったときは、
終了コードが1になります。通常のPythonで集めた全件と照合するので、読み込めなかったファイルのテストも数に入ります。

`known.tsv` のパターンが、成功しているテストまで含むときも終了コードは1です。そのテストが壊れたときに気づけるようにするためです。

## しくみ

- FastAPI、pydantic、Starletteなどは、`internal/parts` の変換後のコードと `internal/pylib/python.zip` をそのまま使います。
  pytestなど、テストだけが使うパッケージは `requirements.txt` の版を `site.zip` にまとめて足します。
- `TestClient` は、別のスレッドのイベントループでアプリを動かします。`guest.py` は、結果を待つ側がそのループを進める形に
  置き換えます。同期の関数は、本番の `build/fastapigo_guest.py` と同じように、その場で実行されます。
- テストのパッケージが読み込み時に求める `os.getuid` と `ssl` の定数、OpenTelemetry SDKのスレッドプールとctypesも補っています。
- テストファイルごとに新しいインタプリタを使います。途中で止まったときは、そのテストを失敗とし、残りを続けます。
- テストはファイルを書き込むので、同時に動くインタプリタは、それぞれ自分のファイルシステムを持ちます。
- 1つのテストは、準備・本体・後片付けの3回結果を報告します。成功以外の最初の結果を採り、後片付けの報告まで届いて初めて成功とします。
- 時間内に終わらないテストは失敗とします。goroutineは外から止められないので、そのまま残して次へ進みます。

`build/build.sh` の版を変えたときは、`setup.sh` と `requirements.txt` も合わせてください。
