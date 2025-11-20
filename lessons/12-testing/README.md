# レッスン12: テスティング

## 概要
Goのテスティングフレームワークについて学びます。ユニットテスト、テーブル駆動テスト、ベンチマーク、カバレッジを理解します。

## メリット

### 1. 標準ライブラリに統合
- 外部ツール不要
- シンプルなAPI
- `go test`コマンド

### 2. テーブル駆動テスト
- 複数のテストケースを簡潔に記述
- 読みやすい
- 保守しやすい

### 3. ベンチマークのサポート
- パフォーマンス測定が容易
- 回帰テストに有用

## 技術的原理

### テストファイルの命名規則
- `*_test.go`
- テスト関数: `func TestXxx(*testing.T)`
- ベンチマーク: `func BenchmarkXxx(*testing.B)`

### テーブル駆動テスト
```go
tests := []struct{
    name string
    input int
    want int
}{
    {"case1", 1, 2},
    {"case2", 2, 4},
}

for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
        // テストロジック
    })
}
```

## 実装例

実装例は`example_test.go`を参照してください。

## 次のステップ

[レッスン13: HTTP/Webサーバー](../13-http-web/README.md)に進みましょう。
