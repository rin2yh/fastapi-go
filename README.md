# fastapi-go

本物のFastAPIをGoから使うためのライブラリです。FastAPI・pydantic・CPythonを1つのwasmに固め、
[goccy/wasm2go](https://github.com/goccy/wasm2go) でGoのパッケージに変換しています。cgoもPythonもwasmランタイムも使いません。

非公式のプロジェクトです。FastAPIの開発者とは関係ありません。

ルーティング、検証、依存性の解決、OpenAPI、`/docs` はFastAPI自身が行います。ハンドラー、依存性、モデルはGoで書きます。

```go
type Item struct {
	Name  string  `json:"name" min_length:"1"`
	Price float64 `json:"price" gt:"0"`
}

type CreateItem struct {
	Item Item `body:"item"`
	User User `depends:"current_user"`
}

app := fastapi.New(fastapi.Title("shop"))
app.Depends("current_user", currentUser)
app.Post("/items", func(ctx context.Context, in CreateItem) (Item, error) {
	return in.Item, nil
}, fastapi.Status(201))
http.ListenAndServe(":8000", app)
```

Go 1.27以降が必要です。動く例は `go run ./examples/shop` で起動し、http://localhost:8000/docs で確認できます。

## 対応表

| FastAPI | fastapi-go |
|---|---|
| `Path` `Query` `Header` `Cookie` `Body` `Form` | 入力構造体のタグ `path` `query` `header` `cookie` `body` `form` |
| `Depends` | `app.Depends(name, fn)` と、タグ `depends:"name"` または `fastapi.Require("name")` |
| `fastapi.security` | `app.Security(name, scheme)` とタグ `security:"name"` |
| pydanticの `BaseModel` | `json` タグつきの構造体 |
| `Field(gt=..., min_length=...)` | タグ `gt` `ge` `lt` `le` `multiple_of` `min_length` `max_length` `pattern` `enum` `default` `title` `description` `examples` `deprecated` |
| 省略できる項目 | ポインタ、`default`、`omitempty` / `omitzero` |
| `APIRouter` | `app.Group(prefix, opts...)` |
| `HTTPException` | `*fastapi.HTTPError` を返す |
| `Response` | `fastapi.Response` を返す |
| `FastAPI(...)` とルートのその他の引数 | `fastapi.Arg(name, value)`、`fastapi.RouteArg(name, value)` |
| `CORSMiddleware` `GZipMiddleware` | `app.CORS(args)`、`app.GZip(args)` |

`time.Time` はタイムゾーンつきの日時だけを受け付けます。

## しくみ

- `internal/guest` は変換後のGoコード、`internal/pylib/python.zip` は標準ライブラリとFastAPIのバイトコードです。
- FastAPIはインポート済みの状態でwasmに焼き込まれています。
- 1つのワーカーが1つのインタプリタを持ちます。状態はGo側にあるので、どのワーカーでもリクエストを処理できます。数は `app.Workers` で変えられ、既定は `GOMAXPROCS` です。
- イベントループの待ち時間はGoが受け持ち、ハンドラーはgoroutineで動きます。1つのワーカーでも、待っているハンドラーは並行に進みます。

## 未対応

- WebSocket、ストリーミング応答、ファイルのアップロード（`UploadFile`）、独自のミドルウェア
- 文字列のハッシュの種は、wasmを作ったときの値に固定されます。同じ種を共有するため、公開環境ではハッシュ衝突攻撃への耐性が通常のPythonより下がります。

## wasmの作り直し

`build/build.sh` が、固定した版の材料から `fastapi.wasm` を作り、`internal/guest` へ変換します。wasm2goには、
未対応の形のジャンプテーブルを含む関数をGoの本体のまま残す3行の修正（`build/wasm2go-jumptable.patch`）を当てています。

材料の版を変えたときは、`THIRD_PARTY_LICENSES.txt` も更新してください。

## FastAPI公式テスト

FastAPI自身のテストを、変換後のインタプリタの上で動かせます。手順は [conformance/README.md](conformance/README.md)、
結果と通らない理由は [conformance/RESULTS.md](conformance/RESULTS.md) にあります。

## ライセンス

このリポジトリのコードは[MIT License](LICENSE)です。

変換後のコードと `python.zip` には、CPython、pydantic-core、pydantic、FastAPIなどが含まれます。
それぞれのライセンスは [THIRD_PARTY_LICENSES.txt](THIRD_PARTY_LICENSES.txt) にまとめています。
