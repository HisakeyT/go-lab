MD5・SHA-1・SHA-2・SHA-3は何が違うのか

# はじめに

前回は、ハッシュ関数の「安全」を整理しました。今回は、実際に使うハッシュ関数にはどんな種類があり、何が違うのかを調べてみました。

AIの説明を手がかりに、MD5・SHA-1・SHA-2・SHA-3の違いを公式資料で確認し、この記事にまとめます。文章の整理にもAIを使い、サンプルコードの実行結果も載せています。

# この記事でわかること

- MD5・SHA-1・SHA-2・SHA-3の違い
- 各方式が入力を処理して、ハッシュ値を作る流れ
- セキュリティ用途には推奨されない方式があること

# 各方式は何が違うのか

[NISTの一覧](https://csrc.nist.gov/projects/hash-functions)を確認すると、SHA-2とSHA-3は、それぞれ複数のハッシュ関数をまとめた名前でした。

| 分類 | 方式の例 | 出力 |
| --- | --- | --- |
| MD5 | MD5 | 128ビット（16バイト） |
| SHA-1 | SHA-1 | 160ビット（20バイト） |
| SHA-2 | SHA-256、SHA-512 | それぞれ256・512ビット（32・64バイト） |
| SHA-3 | SHA3-256、SHA3-512 | それぞれ256・512ビット（32・64バイト） |

第1回で使ったSHA-256も、SHA-2の仲間でした。ただ、SHA-256の「256」が出力のビット数なら、SHA-2の「2」は何を表しているのでしょうか。この疑問には、後半で戻ってきます。

# 入力からハッシュ値ができるまで

## MD5・SHA-1・SHA-2は、区切った入力で中間値を更新する

AIに説明してもらった処理の流れを、[MD5の仕様](https://www.rfc-editor.org/rfc/rfc1321)や[SHA-1・SHA-2の仕様](https://csrc.nist.gov/pubs/fips/180-4/upd1/final)で確認しました。大まかには「入力を一定の長さに区切り、順番に中間値を更新していく」という流れでした。区切った一つ分をブロックと呼びます。

まず、入力の末尾に決められたビット列と元の入力の長さを加え、全体の長さをブロックサイズの倍数にします。これがパディングです。その後、決められた初期値から始めて、各ブロックを使って中間値を更新し、最後にハッシュ値を得ます。

```text
初期値 → ブロック1で更新 → ブロック2で更新 → … → ハッシュ値
```

流れは似ていますが、中間値を更新する計算は違います。資料に出てくる処理を、簡単に並べてみました。

| 方式 | 入力を区切る単位 | 中間値を更新する計算の特徴 |
| --- | --- | --- |
| MD5 | 512ビット（64バイト） | 32ビット単位の足し算、論理演算、ビットの回転を組み合わせる |
| SHA-1 | 512ビット（64バイト） | 入力から計算用の値を展開し、32ビット単位の演算を繰り返す |
| SHA-2 | SHA-256は512ビット、SHA-512は1024ビット | SHA-256は32ビット、SHA-512は64ビット単位で、足し算・論理演算・回転・シフトなどを組み合わせる |

論理演算は、ビットごとのANDやXORなどです。回転は、端から出たビットを反対側へ戻す操作です。演算の組み合わせや定数、繰り返し方は方式ごとに決まっています。

## SHA-3は、内部に取り込んでから出力を取り出す

SHA-3については、[Keccak開発チームの解説](https://keccak.team/sponge_duplex.html)を参考にしました。SHA-3はKeccakをもとにした「スポンジ構造」を使い、入力を吸収する段階と、出力を絞り出す段階に分かれています。

内部状態とは、計算中に保持するビット列のことです。パディングした入力をブロックごとに内部状態の一部へXORで取り込み、そのたびに内部状態全体を変換します。すべて取り込んだ後、内部状態の一部から必要な長さの出力を取り出します。

```text
入力を取り込む → 内部状態を変換する（ブロックごとに繰り返す）
              → 必要な長さの出力を取り出す
```

SHA-3では、この内部状態全体を変換する処理が計算の中心です。同じ256ビットを出力するSHA-256とSHA3-256でも、計算の組み立て方が違うことが分かりました。

# Goで五つの方式を比べる

資料で調べた違いを、今度は出力でも確認してみます。内部の計算は標準ライブラリに任せ、同じ`hello`からどんな値ができるかを比べます。MD5とSHA-1は、今回は出力を観察するために使います。

コードは[`cmd/hashes/main.go`](cmd/hashes/main.go)です。リポジトリのルートで実行します。

```sh
go run ./security/cryptography/hash/comparison/cmd/hashes
```

```go
package main

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha3"
	"crypto/sha512"
	"fmt"
	"hash"
)

func main() {
	input := []byte("hello")
	algorithms := []struct {
		name string
		h    hash.Hash
	}{
		{"MD5", md5.New()},
		{"SHA-1", sha1.New()},
		{"SHA-256", sha256.New()},
		{"SHA-512", sha512.New()},
		{"SHA3-256", sha3.New256()},
	}

	for _, algorithm := range algorithms {
		algorithm.h.Write(input)
		sum := algorithm.h.Sum(nil)
		fmt.Printf("%s (%d bytes): %x\n\n", algorithm.name, len(sum), sum)
	}
}
```

`Write`で入力を渡し、`Sum(nil)`でハッシュ値を取り出します。どの方式も`hash.Hash`という共通のインターフェースで扱えるため、同じ処理で比較できます。

実行結果は次のとおりです。

```text
MD5 (16 bytes): 5d41402abc4b2a76b9719d911017c592

SHA-1 (20 bytes): aaf4c61ddcc5e8a2dabede0f3b482cd9aea9434d

SHA-256 (32 bytes): 2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824

SHA-512 (64 bytes): 9b71d224bd62f3785d96d46ad3ea3d73319bfbc2890caadae2dff72519673ca72323c3d99ba5c11d7c7acc6e14b8c5da0c4663475c2e5c3adef46f73bcdec043

SHA3-256 (32 bytes): 3338be694f50c5f338814986cdf0686453a888b84f424d792af4b9202398f392
```

MD5は16バイト、SHA-1は20バイト、SHA-512は64バイトでした。SHA-256とSHA3-256はどちらも32バイトですが、値は違います。出力の長さだけでは、方式を区別できません。ここで確認したのは入出力の違いで、安全性を検証したわけではありません。

## 指定された方式に合わせて照合する

SHA-256とSHA3-256は同じ長さの値を返しますが、計算方法が異なります。ファイルの配布元がSHA-256を指定しているなら、照合にもSHA-256を使います。

同じ入力で、方式を変えたときの比較結果を確認します。コードは[`cmd/equality/main.go`](cmd/equality/main.go)です。

```sh
go run ./security/cryptography/hash/comparison/cmd/equality
```

```go
package main

import (
	"crypto/sha256"
	"crypto/sha3"
	"fmt"
)

func main() {
	input := []byte("hello")
	sha2Sum := sha256.Sum256(input)
	sha3Sum := sha3.Sum256(input)

	fmt.Println("same algorithm:", sha2Sum == sha256.Sum256(input))
	fmt.Println("different algorithms:", sha2Sum == sha3Sum)
}
```

```text
same algorithm: true
different algorithms: false
```

同じ入力・同じ方式なら一致しますが、今回のSHA-256とSHA3-256は一致しません。照合では、入力だけでなく方式もそろえる必要があります。

# セキュリティ用途に推奨されない方式もある

## MD5・SHA-1は、なぜ新しく選ばない？

「セキュリティ用途には使わない」とだけ聞いても理由がつかめないので、問題がどのように実証されたのか、研究者による事例を調べてみました。

### MD5：異なる内容の証明書で、同じ署名が通ってしまう

[Microsoftの2008年12月30日の勧告](https://learn.microsoft.com/en-us/security-updates/securityadvisories/2008/961509)では、MD5を使って署名したデジタル証明書への攻撃が実証されたと報告されています。内容の異なる証明書に、元の証明書と同じデジタル署名を使えることが示されました。

証明書は、Webサイトなどの身元を確認するために使います。内容が違うのに同じ署名で検証を通せてしまうと、署名によって内容を保証できなくなります。Microsoftは、この勧告でMD5による証明書への署名をやめるよう求めています。

### SHA-1：異なるPDFなのに、同じハッシュ値になる

[GoogleとCWIによる2017年2月23日の発表](https://security.googleblog.com/2017/02/announcing-first-sha1-collision.html)では、内容の異なる二つのPDFが、同じSHA-1のハッシュ値になることが示されました。

前回の「衝突」が、実際のファイルでも示された例です。この二つのPDFは、SHA-1の値だけを比較しても違いを判別できません。発表では、SHA-256などへの移行も呼びかけられています。

### そのため、新しくセキュリティ用途には選ばない

こうした事例を読むと、非推奨なのは単に古い方式だからではなく、衝突困難性を頼りにする使い方で、問題が実証されているためだと分かります。現在のGoの[MD5](https://pkg.go.dev/crypto/md5)と[SHA-1](https://pkg.go.dev/crypto/sha1)のドキュメントでも、セキュリティ用途に使わないよう明記されています。

なお、この二つの事例は「どんな既存ファイルでも同じ値の別ファイルに変えられる」「ハッシュ値から元のデータに戻せる」という意味ではありません。今回問題になっているのは、前回整理した三つの性質のうち、衝突困難性です。

## SHA-2・SHA-3への移行

### 最初に気になった「2」「3」は何だったのか

ここで、最初に気になった「SHA-256の256はビット数なのに、SHA-2の2は何なのか」に戻ります。調べてみると、「2」「3」は方式の系列を区別する番号でした。SHA自体は「Secure Hash Algorithm」の略です。

SHA-2にはSHA-256やSHA-512、SHA-3にはSHA3-256やSHA3-512があります。SHA3-256なら、「SHA-3という系列の、256ビットを出力する方式」と読めます。

### 番号だけでなく、構造も違っていた

SHA-2とSHA-3では、計算の構造も異なります。

| 系列 | 計算の構造 |
| --- | --- |
| SHA-2 | 前の中間値と次の入力ブロックから、新しい中間値を計算することを繰り返す |
| SHA-3 | スポンジ構造。入力を内部状態に取り込んで全体を変換し、取り込み終えた後に出力を取り出す |

どちらも入力をブロックに分けますが、その後の計算の組み立て方が違います。SHA-3はSHA-2の出力を長くしたものではなく、別の構造を持つ系列でした。[NISTの開発経緯](https://csrc.nist.gov/projects/hash-functions/sha-3-project)では、公開コンペティションでKeccakが選ばれ、SHA-3として標準化されたと説明されています。

### SHA-1からはSHA-2・SHA-3へ

では、今は何を使えばよいのでしょうか。

[NISTの移行に関する発表](https://www.nist.gov/news-events/news/2022/12/nist-retires-sha-1-cryptographic-algorithm)では、SHA-1からSHA-2またはSHA-3へ移行するよう案内されています。NISTは、暗号学的な保護に使うSHA-1からの移行期限を2030年12月31日としています。

これは、その期限までSHA-1を新しく選んでよいという意味ではありません。NISTの基準では、SHA-1を使った電子署名の生成はすでに認められていません。

一方、[NISTの方針](https://csrc.nist.gov/projects/hash-functions/nist-policy-on-hash-functions)では、SHA-2を使っている仕組みをSHA-3へ移行する必要はないとされています。移行先は「新しいSHA-3だけ」ではなく、SHA-2も選択肢です。

実際に使うときは、SHA-256やSHA3-256のような具体的な方式を、利用する規格やライブラリの推奨に合わせて選びます。ファイルの配布元がSHA-256を指定しているなら`sha256.Sum256`、APIがSHA3-256を指定しているなら`sha3.Sum256`を使います。

# まとめ

今回調べて、各方式は出力の長さだけでなく、計算方法も異なることが分かりました。MD5・SHA-1・SHA-2はブロックごとに中間値を更新し、SHA-3はスポンジ構造で入力を取り込んで出力を取り出します。

Goでも、同じ32バイトを返すSHA-256とSHA3-256で、値が異なることを確認できました。

また、MD5・SHA-1のように、セキュリティ用途には推奨されない方式があることも初めて知りました。

今後、使用する機会があるときは、今回調べたことを思い出して、方式の選択や照合の方法に注意したいです。

# 参考リンク

- [NIST：ハッシュ関数の概要・仕様・移行方針](https://csrc.nist.gov/projects/hash-functions)
- [Microsoft：MD5を使った証明書への攻撃の実証（2008年）](https://learn.microsoft.com/en-us/security-updates/securityadvisories/2008/961509)
- [Google：SHA-1の衝突の実証（2017年）](https://security.googleblog.com/2017/02/announcing-first-sha1-collision.html)
- [RFC 1321：MD5](https://www.rfc-editor.org/rfc/rfc1321)
- [RFC 3174：SHA-1](https://www.rfc-editor.org/rfc/rfc3174)
- [Keccak開発チーム：スポンジ構造](https://keccak.team/sponge_duplex.html)
- [crypto：MD5・SHA-1・SHA-2・SHA-3などのパッケージ一覧](https://pkg.go.dev/crypto#section-directories)

# 前回の記事

[ハッシュ関数は何が「安全」なのか、少し整理してみる](../safety/BLOG.md)
