# vurn

配列を1行で気軽に処理する小さな言語です。ループも `if` も型宣言もありません。

```sh
$ echo '3 -1 4' | vurn 'in ints ?(>0) !+ -> out'
7
```

```
# FizzBuzz
n = 1..100
(n %% 3: "Fizz") + (n %% 5: "Buzz") | n -> out
```

## インストール

Go 1.22以上が必要です。

```sh
go install github.com/rimsky-yamatov/vurn@latest
```

ソースから:

```sh
git clone https://github.com/rimsky-yamatov/vurn.git
cd vurn
make build
```

## 使い方

```sh
vurn                        # REPL
vurn examples/life.vurn     # ファイルを実行
vurn 'in lines ?has("ERROR") -> out' < log.txt
```

| 書き方 | 意味 |
|---|---|
| `x !+` `x !max` | 潰す(集約) |
| `x >>+` | 流す(累積) |
| `x ~(a>b: b a)` | 落ち着くまで揺する(この形はソート) |
| `x ?(>0)` | 絞る |
| `c: v` / `a \| b` | 条件付きの値 / 空を埋める |
| `x[-1]` `x[+1]` | 隣の要素 |
| `g !+[3x3]` | 近傍の和 |
| `x !mean[3 valid]` | 移動平均 |
| `x &f` | fを並列に適用 |
| `a{i k} * b{k j} !+{k}` | 行列積 |
| `-> out` `in ints` | 入出力 |

グループ集計、CSV、文字列操作も使えます。

```
t = in csv
sumby(int(t[1..2, 1]), t[1..2, 0]) -> out
```

```
seq(10, 1, -1) -> out every 1   # 1秒ごとのカウントダウン
```

REPLでは `:vars` `:funcs` `:builtins` `:quit` が使えます。

## ドキュメント

- [チュートリアル](docs/tutorial.md)
- [言語仕様](docs/spec.md)
- [サンプル](examples/)

## 現状

ツリーを直接評価するインタプリタです。大きな配列の演算と `&f` は複数スレッドで実行します。ループ融合は未実装です。

## 開発

```sh
make test
```
