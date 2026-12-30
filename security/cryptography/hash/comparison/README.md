# ハッシュ方式の比較

[BLOG.md](BLOG.md)に掲載したサンプルです。標準ライブラリのみを使い、依存関係はルートの`go.mod`で管理します。

| コード | 確認すること |
| --- | --- |
| [cmd/hashes/main.go](cmd/hashes/main.go) | 同じ`hello`に対するMD5・SHA-1・SHA-256・SHA-512・SHA3-256の出力とバイト数 |
| [cmd/equality/main.go](cmd/equality/main.go) | 同じ入力を同じ方式で比較すると`true`、今回のSHA-256とSHA3-256の比較は`false` |

## 実行方法

リポジトリのルートから実行します。

```sh
go run ./security/cryptography/hash/comparison/cmd/hashes
go run ./security/cryptography/hash/comparison/cmd/equality
```

`hashes`の出力は、順に16・20・32・64・32バイトです。完全な実行結果は記事に掲載しています。

MD5・SHA-1は出力を観察するために使っています。新しくセキュリティ用途に選ぶことは推奨しません。このサンプルは入出力の確認であり、安全性の検証ではありません。

## 検証

```sh
make test
make lint
```
