# ワーカーを止めるのは `pool.keep` だけにする

## 背景

`pool.close` と `pool.keep` の両方がワーカーの `stop` を閉じていました。再起動と `Close` が重なると、`close of closed channel` でpanicするか、
再起動したワーカーが残ったまま `Close` が戻ることがありました。

## 決定

起動を終えたワーカーを止めるのは、そのワーカーを受け持つ `pool.keep` だけにします。`pool.close` は `done` を閉じ、すべての `pool.keep` の終了を待ちます。

## 結果

`stop` を閉じるのは1回だけになり、`Close` が戻った時点で、すべてのワーカーが終わっています。
