# Flip Clock - Hot Reload

## 使い方

### 通常モード
```bash
.\flip-clock.exe
```

### ホットリロードモード
```bash
.\watcher.exe
```

## ホットリロード機能

- `main.go` または `go.mod` の変更を自動検出
- 変更を検出すると自動でビルド＆再起動
- 0.5 秒のデバウンス処理で複数ビルドを防止

## 開発ワークフロー

1. `.\watcher.exe` を起動
2. `main.go` を編集して保存
3. 自動的にリロードされる
4. Ctrl+C で停止
