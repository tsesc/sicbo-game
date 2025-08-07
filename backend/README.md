# Sic Bo Game Backend

骰寶遊戲後端服務，使用 Go + Gin + Ent + PostgreSQL 開發。

## 技術架構

- **語言**: Go 1.21+
- **Web框架**: Gin
- **ORM**: Ent Framework
- **資料庫**: PostgreSQL 15+
- **API格式**: RESTful JSON

## 目錄結構

```
backend/
├── cmd/server/         # 主程式入口
├── ent/               # Ent ORM schemas 和產生的程式碼
│   └── schema/        # 資料庫 schema 定義
├── internal/          # 內部套件
│   ├── api/          # API 路由和處理器
│   │   ├── handlers/ # HTTP 請求處理器
│   │   └── middleware/ # 中間件
│   ├── config/       # 配置管理
│   ├── database/     # 資料庫連線和初始化
│   └── services/     # 業務邏輯層
├── tests/            # 測試檔案
├── Makefile          # 常用指令
├── go.mod            # Go 模組定義
└── go.sum            # Go 模組鎖定檔
```

## 環境設定

1. 複製環境變數範例檔：
```bash
cp .env.example .env
```

2. 編輯 `.env` 檔案設定資料庫連線：
```
SERVER_PORT=8080
DATABASE_URL=postgres://postgres:postgres@localhost:5432/sicbo?sslmode=disable
ENVIRONMENT=development
```

## 安裝與執行

### 前置需求

- Go 1.21 或更高版本
- PostgreSQL 15 或更高版本
- Make (選用)

### 安裝依賴

```bash
go mod download
```

### 資料庫設定

1. 建立 PostgreSQL 資料庫：
```sql
CREATE DATABASE sicbo;
```

2. 資料庫遷移會在服務啟動時自動執行

### 執行服務

使用 Make：
```bash
make run
```

或直接使用 Go：
```bash
go run cmd/server/main.go
```

服務預設會在 http://localhost:8080 啟動

## API 端點

### 健康檢查
- `GET /api/v1/health` - 服務健康狀態

### 遊戲相關

#### 建立新遊戲
- `POST /api/v1/game/new`
- Request:
```json
{
  "player_username": "player123"
}
```
- Response:
```json
{
  "game_id": "uuid",
  "player_id": "uuid",
  "status": "betting",
  "balance": 10000
}
```

#### 下注
- `POST /api/v1/game/bet`
- Request:
```json
{
  "game_id": "uuid",
  "bet_type_code": "BIG",
  "bet_value": "big",
  "amount": 100
}
```
- Response:
```json
{
  "bet_id": "uuid",
  "game_id": "uuid",
  "bet_type": "BIG",
  "amount": 100,
  "odds": 1.0
}
```

#### 擲骰子
- `POST /api/v1/game/roll`
- Request:
```json
{
  "game_id": "uuid"
}
```
- Response:
```json
{
  "dice1": 3,
  "dice2": 4,
  "dice3": 5,
  "total": 12,
  "wins": [
    {
      "bet_id": "uuid",
      "bet_type": "大",
      "amount": 100,
      "payout": 100
    }
  ],
  "total_payout": 100
}
```

#### 查詢遊戲歷史
- `GET /api/v1/game/history?username=player123&limit=10`
- Response:
```json
{
  "history": [
    {
      "game_id": "uuid",
      "status": "finished",
      "total_bet": 100,
      "total_payout": 100,
      "created_at": "2024-01-01 12:00:00",
      "bets": [...]
    }
  ],
  "count": 1
}
```

## 投注類型

系統支援以下投注類型：

### 大小 (Size)
- `BIG` - 大 (11-17點，不包括圍骰)
- `SMALL` - 小 (4-10點，不包括圍骰)

### 單雙 (Parity)
- `ODD` - 單數
- `EVEN` - 雙數

### 點數總和 (Sum)
- `SUM_4` 到 `SUM_17` - 特定點數總和

### 單骰 (Single)
- `SINGLE_1` 到 `SINGLE_6` - 至少一骰為特定點數

### 雙骰 (Double)
- `DOUBLE_1` 到 `DOUBLE_6` - 至少兩骰為特定點數

### 圍骰 (Triple)
- `TRIPLE_1` 到 `TRIPLE_6` - 三骰皆為特定點數
- `ANY_TRIPLE` - 任意圍骰

### 組合 (Combination)
- `COMBO_1_2` 到 `COMBO_5_6` - 兩骰分別為特定點數

## 開發指令

```bash
# 執行服務
make run

# 建立執行檔
make build

# 執行測試
make test

# 產生 Ent 程式碼
make generate

# 清理建置檔案
make clean
```

## 測試

執行所有測試：
```bash
go test ./...
```

執行特定套件測試：
```bash
go test ./internal/services
go test ./internal/api/handlers
```

產生測試覆蓋率報告：
```bash
go test -cover ./...
```

## 資料庫 Schema

詳細的資料庫設計請參考 [ERD.md](../docs/ERD.md)

## 注意事項

1. 首次啟動時會自動建立資料表和初始化投注類型資料
2. 每個玩家預設初始餘額為 10,000
3. 單次投注金額限制：10 - 10,000
4. 使用加密安全的隨機數生成器確保遊戲公平性

## 故障排除

### 資料庫連線失敗
- 確認 PostgreSQL 服務已啟動
- 檢查 `.env` 中的 `DATABASE_URL` 設定
- 確認資料庫存在且有正確的權限

### Port 已被佔用
- 修改 `.env` 中的 `SERVER_PORT` 設定
- 或停止佔用該 port 的服務

### 依賴安裝失敗
- 確認 Go 版本 >= 1.21
- 執行 `go mod tidy` 更新依賴
- 清理模組快取：`go clean -modcache`