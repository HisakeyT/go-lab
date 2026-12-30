# ハッシュ関数は何をしているのか

第1回の記事に対応する、SHA-256の入出力を確認するサンプルです。
標準ライブラリのみを使い、依存関係はルートの`go.mod`で管理します。

## フォルダ構成

| フォルダ | 確認すること |
| --- | --- |
| `basic` | `hello`のSHA-256、32バイトの出力と64文字の16進数表示 |
| `inputs` | 同じ入力、大文字への変更、100バイトの入力、空入力の結果 |
| `equality` | ハッシュ値による比較。同じ内容と変更された内容の違い |
| `comparison` | MD5・SHA-1・SHA-256・SHA-512・SHA3-256の出力比較と、方式を変えた照合。実行方法は[README](comparison/README.md)を参照 |

## 実行方法

リポジトリのルートから実行します。

```sh
go run ./security/cryptography/hash/basic
go run ./security/cryptography/hash/inputs
go run ./security/cryptography/hash/equality
```

`basic`では、`hello`のハッシュ値が次のように表示されます。

```text
input: "hello"
hash: 2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824
hash size: 32 bytes
hex size: 64 characters
```

`inputs`では、入力が0・5・100バイトでも出力は32バイトです。
同じ`hello`の結果は一致し、`Hello`では異なる値になります。
`equality`では、同じ内容の比較が`true`、変更された内容の比較が`false`になります。

## 読み取るときの注意

ハッシュ化は、復号して元に戻すための暗号化ではありません。
ハッシュ値が異なれば入力も異なりますが、ハッシュ値の一致だけで
入力が必ず同じとは断定できません。また、比較対象のハッシュ値を
信頼できる方法で入手しなければ、配布元の正しさは確認できません。

`comparison`は方式の出力を観察するためのもので、MD5やSHA-1の安全性を推奨するものではありません。
これらの短い実例は暗号学的な安全性の証明ではありません。

## 検証

```sh
make test
make lint
```

`equality`のテストでは、同じ内容、大文字の違い、末尾の改行、空入力を確認します。

## 参考

- [Go公式ドキュメント：crypto/sha256](https://pkg.go.dev/crypto/sha256)
