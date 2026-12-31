# エージェント向けの手順

## PRを出す前に

PRを作る前に、次の順で1回ずつ行います。

1. `code-review` スキルを1回実行し、指摘を修正します。
2. 修正が済んだら、`simplify` スキルを1回実行します。
3. そのあとでPRを作ります。

## Pythonのコードは、Goのパッケージに埋め込まない

FastAPIとGoをつなぐPythonのコードは `build/fastapigo_guest.py` に書き、`build/build.sh` でGoに変換します。

- `.py` のファイルを `//go:embed` で取り込んだり、文字列として持って起動時に実行したりしません。
- `build/fastapigo_guest.py` を変えたら、`internal/parts`、`internal/link`、`internal/pylib/python.zip` を作り直して一緒にコミットします。
  4コア・16GBで約90分かかります。作り直しを避けるための近道は取りません。
- 理由は [docs/adr/20261231060000-exception-handlers.md](docs/adr/20261231060000-exception-handlers.md) にあります。

## そのほかの決まりの場所

- 使い方と公開APIの決まり: `README.md`
- 設計の理由: `docs/adr`
