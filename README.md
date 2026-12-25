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
