# go-fastapi-wasm2go

本物のFastAPIをGoから使うためのライブラリです。CPython、pydantic-core、そしてFastAPI・Starlette・pydanticなどのPythonモジュールを
それぞれwasmにし、[goccy/wasm2go](https://github.com/goccy/wasm2go) でGoのパッケージに変換しています。
PythonモジュールはCythonでCに直してからwasmにしています。cgoもPythonもwasmランタイムも使いません。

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

独自の検証もGoで書きます。

```go
type Booking struct {
	Name  string    `json:"name" validate:"trimmed"`
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

func (b *Booking) Validate() error {
	if !b.End.After(b.Start) {
		return &fastapi.ValidationError{Loc: []any{"end"}, Msg: "endはstartより後にしてください"}
	}
	return nil
}

app.Validator("trimmed", func(s string) (string, error) { return strings.TrimSpace(s), nil })
```

Go 1.27以降が必要です。動く例は `go run ./examples/shop` で起動し、http://localhost:8000/docs で確認できます。
エラーの応答を差し替える例は `go run ./examples/errors` です。

## 対応表

| FastAPI | go-fastapi-wasm2go |
|---|---|
| `Path` `Query` `Header` `Cookie` `Body` `Form` | 入力構造体のタグ `path` `query` `header` `cookie` `body` `form` |
| `Depends` | `app.Depends(name, fn)` と、タグ `depends:"name"` または `fastapi.Require("name")` |
| `yield` つきの依存性 | `app.DependsCleanup(name, fn)` |
| `fastapi.security` | `app.Security(name, scheme)` とタグ `security:"name"` |
| pydanticの `BaseModel` | `json` タグつきの構造体 |
| `Field(gt=..., min_length=...)` | タグ `gt` `ge` `lt` `le` `multiple_of` `min_length` `max_length` `pattern` `enum` `default` `title` `description` `examples` `deprecated` |
| `AfterValidator`、`@field_validator` | `app.Validator(name, fn)` とタグ `validate:"name"` |
| `@model_validator(mode="after")` | 構造体のメソッド `Validate() error` |
| 省略できる項目 | ポインタ、`default`、`omitempty` / `omitzero` |
| `APIRouter` | `app.Group(prefix, opts...)` |
| `HTTPException` | `*fastapi.HTTPError` を返す |
| `exception_handler` | `app.ExceptionHandler(fn)` |
| `RequestValidationError` | `*fastapi.RequestValidationError` |
| `JSONResponse` | `fastapi.JSONResponse(status, v)` |
| `Response` | `fastapi.Response` を返す |
| `FastAPI(...)` とルートのその他の引数 | `fastapi.Arg(name, value)`、`fastapi.RouteArg(name, value)` |
| `@app.middleware("http")` | `app.Middleware(fn)` |
| `CORSMiddleware` `GZipMiddleware` | `app.CORS(args)`、`app.GZip(args)` |
| `TrustedHostMiddleware` `HTTPSRedirectMiddleware` | `app.TrustedHost(args)`、`app.HTTPSRedirect()` |

`time.Time` はタイムゾーンつきの日時だけを受け付けます。

## ミドルウェア

```go
app.Middleware(func(ctx context.Context, next fastapi.Next) (*fastapi.Response, error) {
	if fastapi.Request(ctx).Header.Get("X-Api-Key") == "" {
		return &fastapi.Response{Status: 401, Body: []byte("missing key")}, nil
	}
	start := time.Now()
	res, err := next(ctx)
	if err != nil {
		return nil, err
	}
	res.Header.Set("X-Process-Time", time.Since(start).String())
	return res, nil
})
```

- **実行順**: FastAPIと同じです。`app.CORS` なども含めて、後に登録したものほど外側で動きます。
- **`next`**: 渡した `ctx` は、内側のハンドラー、依存性、ミドルウェアに届きます。呼べるのは1回です。
- **`next` が返す応答**: `Body` は `nil` です。本文はFastAPIが持ち、そのまま送ります。`Status` と `Header` は書き換えられます。
  `Body` に値を入れると本文が差し替わり、元の本文の `Content-Encoding` は外れます。
- **`next` が返すエラー**: ハンドラーや依存性が返したエラーです。`*fastapi.HTTPError` はすでに応答になっているので、エラーにはなりません。
- **ミドルウェアが返すエラー**: 500になります。`*fastapi.HTTPError` も同じです(FastAPIでも、例外ハンドラーはミドルウェアの内側で動きます)。
  拒否するときは `Response` を返してください。
- **`app.HTTPSRedirect()`**: TLSなしで届いたリクエストをすべてリダイレクトします。TLSを手前のプロキシが受け持つ構成では、リダイレクトもプロキシに任せてください。

動く例は `go run ./examples/middleware` で起動できます。リクエストIDの付与、APIキーの確認、処理時間の計測を、`app.GZip` と `app.TrustedHost` に重ねています。

Starletteに付属するその他のミドルウェアは、次のように扱います。

| ミドルウェア | 扱い |
|---|---|
| `RequestBodyLimitMiddleware` | FastAPIの引数を使います: `fastapi.Arg("max_body_size", n)` |
| `SessionMiddleware` `AuthenticationMiddleware` | 値を読むのがPythonのコードなので、対象外です。`app.Middleware` か `app.Depends` で書けます |
| `WSGIMiddleware` `OpenTelemetryMiddleware` | Pythonのアプリや設定が前提なので、対象外です。`App` は `http.Handler` なので、Goのもので包めます |

## 後片付けつきの依存性

FastAPIの `yield` つきの依存性にあたります。値と一緒に、応答のあとで実行する関数を返します。

```go
app.DependsCleanup("timer", func(ctx context.Context, _ fastapi.None) (fastapi.None, func(error), error) {
	start := time.Now()
	return fastapi.None{}, func(err error) {
		slog.Info("done", "path", fastapi.Request(ctx).URL.Path, "took", time.Since(start), "err", err)
	}, nil
})
app.Get("/items", listItems, fastapi.Require("timer"))
```

細かい決まりは、次の「APIの決まり」の `app.DependsCleanup` にあります。

## APIの決まり

- **`App`**: `http.Handler` です。`app.Start()` が全ワーカーでアプリを組み立てます。呼ばなければ、最初のリクエストのときに行います。
  `app.Close()` は処理中のリクエストを取り消し、すべてのワーカーの終了を待ちます。
- **`fastapi.None`**: 入力のないハンドラーの入力型、または値を返さないハンドラーの出力型です。
- **ルートの登録**: FastAPIに対応するものがない型を入力や出力に使うと、登録時にpanicします。
- **`app.Depends`**: 使うルートより先に登録します。1つのリクエストにつき1回だけ実行されます。
- **`app.DependsCleanup`**: 後片付けつきの依存性です。関数は、値、後片付けの関数 `func(err error)`、エラーを返します。使い方は `app.Depends` と同じです。
  - 後片付けは、応答を送り終えたあとに1回だけ実行されます。クライアントが切断したときも実行されます。
  - 順番はFastAPIと同じで、あとに実行された依存性のものが先です。
  - `err` は、ハンドラーやほかの依存性が返したエラーです。`errors.As` で元の型を取り出せます。成功したときは `nil` です。
    FastAPIが出した `HTTPException` は `*fastapi.HTTPError`、422は `*fastapi.RequestValidationError` です。
  - 依存性がエラーを返したときは、その依存性の後片付けは実行されません。後片付けが要らないときは `nil` を返せます。
  - `ServeHTTP` は後片付けが済むまで戻りません。リクエストの `ctx` は、切断のときを除いて、後片付けの間も取り消されません。
    ミドルウェアが `next` に渡した `ctx` を自分で取り消すと、その内側の依存性の後片付けでは、取り消されたあとの `ctx` になります。
  - 値を返せなかったとき(JSONにできない値など)と、依存性が終わる前にリクエストが終わったときは、その場で後片付けを実行します。
  - 後片付けがpanicしても、応答は変わりません。ほかの後片付けは実行されます。
  - 値はJSONにしてハンドラーへ渡ります。接続のようにJSONにできないものは、値にできません。
- **`app.Validator`**: 項目の値を確かめる `func(T) (T, error)` を登録します。使うモデルやルートより先に登録します。
  - `T` は項目の型です。ポインタの項目には、指す先の型の関数も使えます。そのとき `null` では呼ばれません。
  - 返した値が、検証後の値になります。
  - タグにはカンマで区切って複数書けます。左から順に実行します。`query` などのパラメータにも使えます。
- **`Validate() error`**: モデルの構造体がこのメソッドを持つと、すべての項目の検証のあとに呼ばれます。
  複数の項目にまたがる検証はここに書きます。メソッドの中で値を書き換えても、検証後の値には反映されません。
- **バリデーターのエラー**: 422の `detail` に入ります。
  - ふつうの `error` は `type` が `value_error` になり、`loc` はその項目(`Validate` ではモデル)を指します。
  - `*fastapi.ValidationError` を返すと、`Type` と、そこからの相対位置 `Loc` を指定できます。`Loc` の名前は `json` タグの名前です。
  - `errors.Join` でまとめると、それぞれが `detail` の1件になります。
- **バリデーターの実行**: pydanticの検証の途中で、そのワーカーのインタプリタを止めて実行します。待ち時間のある処理は書かないでください。
  レスポンスモデルの検証でも呼ばれます。
- **`fastapi.Require`**: 依存性を実行しますが、その値はハンドラーに渡しません。
- **`fastapi.Arg` `fastapi.RouteArg`**: 値はJSONで表せるものに限ります。`app.CORS`、`app.GZip`、`app.TrustedHost` の引数は、Starletteのミドルウェアのキーワード引数です。
- **`fastapi.Response`**: レスポンスモデルを通さず、そのまま送ります。
- **`security` タグの型**: `HTTPBearer` は `fastapi.HTTPCredentials`、`HTTPBasic` は `fastapi.BasicCredentials`、ほかは文字列です。
- **`fastapi.Request(ctx)`**: 処理中の `*http.Request` を返します。ボディはFastAPIが読むので、ハンドラーでは読まないでください。
- **ハンドラーの関数名**: `createItem` は `create_item` としてFastAPIに渡り、OpenAPIの要約とoperation IDになります。
- **Goの型に収まらない値**: 64ビットを超える整数のように、pydanticが受け付けてもGoの型に入らない値は422になります。
- **`app.ExceptionHandler`**: 関数の引数のエラー型で、対象が決まります。同じ型は1回だけ登録できます。登録はアプリを起動する前に済ませます。起動のあとに登録するとpanicします。
  - `*fastapi.RequestValidationError`: 422の応答を差し替えます。
  - `*fastapi.HTTPError`: すべての `HTTPException` の応答を差し替えます。Goの関数が返したものも、ルートがないときの404のようにFastAPIが出したものも対象です。
  - そのほかの型: ハンドラーと依存性が返したエラーを、`errors.As` と同じ方法で照らし合わせます。
    具体的な型、`*fastapi.HTTPError`、インターフェースの順に探し、同じ種類の中では登録した順です。
  - 登録した関数が `*fastapi.HTTPError` を返すと、FastAPIの既定の応答になります。ほかのエラーを返すと500です。

## しくみ

- 変換後のGoコードは `internal/parts` にあり、部品ごとに別のGoモジュールです。
  - `h`: CPython
  - `p`: pydantic-core
  - `c0`〜`c3`: `build/convert.txt` に挙げたPythonモジュール(FastAPI、Starlette、pydantic、anyio、標準ライブラリなど340個)
- 部品は1つのメモリを共有します。`internal/link` が部品どうしの呼び出しをつなぎ、`internal/py` がインタプリタを起動します。
  どちらも手書きではなく、`internal/link` はビルド時に生成されます。
- FastAPI、Starlette、pydantic、anyioのモジュールは、変換できるものをすべて変換しています。`build/convert.txt` にないモジュール
  (Cythonが変換できないもの、呼び出し元のフレームを調べるもの、標準ライブラリの一部など)は、
  `internal/pylib/python.zip` のバイトコードをCPythonが実行します。
- FastAPIの公式テストを変換後のインタプリタで動かす仕組みが `conformance` にあります。結果と、失敗・対象外の理由は
  [conformance/RESULTS.md](conformance/RESULTS.md) にまとめています。
- プロセスで最初にアプリを起動するとき、FastAPIをインポートしたインタプリタを1つ作り、そのメモリを保存します(約1秒)。
  以後のワーカーは保存したメモリから始まります。
  文字列のハッシュの種は、プロセスごとに決まり、そのプロセスのワーカーすべてが同じ種を使います。
- 1つのワーカーが1つのインタプリタを持ちます。状態はGo側にあるので、どのワーカーでもリクエストを処理できます。数は `app.Workers` で変えられ、既定は `GOMAXPROCS` です。
- イベントループの待ち時間はGoが受け持ち、ハンドラーはgoroutineで動きます。1つのワーカーでも、待っているハンドラーは並行に進みます。

## 未対応

- WebSocket、ストリーミング応答、ファイルのアップロード（`UploadFile`）

## wasmの作り直し

`build/build.sh` が、固定した版の材料から部品ごとのwasmを作り、`internal/parts` へ変換して、`internal/link` を生成します。
4コア・16GBのLinuxで約90分かかります。wasm2goには2つの修正を当てています。

- `build/wasm2go-jumptable.patch`: 未対応の形のジャンプテーブルを含む関数を、Goの本体のまま残します。
- `build/wasm2go-parts.patch`: 取り込んだ変数と関数表を持つwasm(部品)を変換できるようにし、部品をつなぐコードを生成するツールを足します。

Cythonにも修正を1つ当てています(`build/cython-coroutine.patch`)。変換したコルーチンとジェネレーターに、Python 3.15が状態を調べるのに使う
属性(`cr_state` など)を足し、一度も読まれなかった非同期ジェネレーターで警告を出さないようにします。どちらも通常のPythonと同じ動作です。

変換するPythonモジュールを変えるときは `build/convert.txt` を編集します。

リポジトリの中では、`go.mod` の `replace` によって `internal/parts` のフォルダがそのまま使われます。外から `go get` したときは
`replace` は読まれず、`go.mod` の `require` に書いた版の部品が使われます。部品を作り直してmainに入れたあとは、
`require` の版をそのコミットのものに書き直してください。

材料の版を変えたときは、`THIRD_PARTY_LICENSES.txt` も更新してください。

## ライセンス

このリポジトリのコードは[MIT License](LICENSE)です。

変換後のコードと `python.zip` には、CPython、pydantic-core、pydantic、FastAPI、Cythonの補助コードなどが含まれます。
それぞれのライセンスは [THIRD_PARTY_LICENSES.txt](THIRD_PARTY_LICENSES.txt) にまとめています。
