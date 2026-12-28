# go-lab

Goとミドルウェア内部の仕組みを学ぶためのプロジェクトです。標準ライブラリ中心で段階的に実装し、本番利用は想定しません。

## 必要な環境

- Go 1.27.0以降（`go.mod` に指定）
- Make（任意。各ターゲットに対応するGoコマンドを直接実行しても構いません）
- DockerとDocker Compose（コンテナ起動を行う場合のみ）

## ローカル起動

```sh
make run
# Makeを使わない場合: go run ./cmd/go-lab
```

別のターミナルから確認します。

```sh
curl http://localhost:8080/healthz
# ok
```

Ctrl+Cで停止します。8080番ポートを使用するため、同じポートを使う他のサーバーは停止してください。

## Docker Composeで起動

```sh
docker compose up --build -d
curl http://localhost:8080/healthz
docker compose down
```

Goのビルド環境を含むステージで静的バイナリを作り、`scratch` イメージへコピーします。実行イメージにはGoツールチェーンやシェルを含めず、非rootユーザーで実行します。ホスト側は `127.0.0.1:8080` に公開します。

## 開発・検証

```sh
make test   # go test ./...
make lint   # go vet ./... と gofmtの整形チェック
make fmt    # Goファイルを整形
make build  # bin/go-lab を生成
```

GitHub Actionsはpushとpull requestでテスト・Lint・ビルドを実行します。外部依存がないため `go.sum` はありません。CIの依存キャッシュも無効にしています。

## 構成と仕組み

暗号技術の学習用サンプルは[`security/cryptography/hash`](security/cryptography/hash/README.md)にあります。各フォルダを個別に実行して、ハッシュ関数の入出力を確認できます。

- `go.mod`: リポジトリ全体を単一のGoモジュールとして管理します。内部パッケージもこのモジュールパスで参照します。
- `cmd/go-lab`: HTTPサーバーのエントリーポイントです。8080番で待ち受け、リクエストヘッダーの読み込みを5秒に制限します。
- `internal/server`: `http.ServeMux` にルートを登録します。`GET /healthz` は200と `ok` を返し、不明なパスは404、未対応メソッドは405になります。Goのルーティング仕様によりHEADも受け付けます。
- `internal/server/handler_test.go`: `httptest` でポートを開かずにルーティング・レスポンスを検証します。
- `.github/workflows/ci.yml`: `go.mod` のGoバージョンで開発時と同じ検証コマンドを実行します。

現段階の `/healthz` はプロセスの応答確認のみで、外部サービスの正常性は確認しません。TLS、認証、永続化、グレースフルシャットダウンは未実装です。Dockerのビルドにはベースイメージ取得のためネットワーク接続が必要です。
