---
title: vurn
---

vurnは、配列を1行で処理するための小さな言語です。

```
data = in ints
data ?(>0) *2 >>+ !max -> out
```

- ループを書かず、配列全体に式を適用します。
- `!` で潰し、`>>` で流し、`~` で揺すります。
- `&` でコアを並列に使います。
- 型宣言は要りません。

## はじめる

```sh
go install github.com/rimsky-yamatov/vurn@latest
vurn
```

- [チュートリアル](tutorial.html)
- [言語仕様](spec.html)
- [GitHub](https://github.com/rimsky-yamatov/vurn)
