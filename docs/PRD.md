# Product Requirements Document (PRD)
## 骰寶網頁單人遊戲 (Sic Bo Single Player Web Game)

### 1. 產品概述 (Product Overview)

#### 1.1 產品名稱
骰寶網頁單人遊戲 (Sic Bo Web Game)

#### 1.2 產品描述
開發一款基於網頁的單人骰寶遊戲，提供用戶完整的骰寶投注體驗。使用現代化的技術堆疊，確保系統的可維護性、可擴展性和良好的用戶體驗。

#### 1.3 目標用戶
- 喜愛骰寶遊戲的個人玩家
- 希望在網頁環境中體驗傳統骰寶遊戲的用戶

### 2. 技術架構 (Technical Architecture)

#### 2.1 後端技術
- **程式語言**: Go (最新穩定版本)
- **Web框架**: Gin
- **ORM/資料庫管理**: Ent (用於管理資料庫遷移)
- **測試**: 所有功能實作單元測試

#### 2.2 前端技術
- **框架**: Vue.js 3
- **功能**: 投注介面、遊戲互動、結果顯示

#### 2.3 資料庫
- **類型**: PostgreSQL
- **用途**: 儲存賽局紀錄、用戶資料、投注歷史

#### 2.4 部署
- **容器化**: Docker
- **編排工具**: Docker Compose

### 3. 功能需求 (Functional Requirements)

#### 3.1 核心遊戲功能
- **骰子投擲**: 系統自動隨機生成三個骰子的點數 (1-6)
- **投注選項**: 
  - 大小 (Big/Small)
  - 單雙 (Odd/Even)
  - 點數總和 (4-17)
  - 單一點數 (Single Dice)
  - 雙骰 (Double)
  - 三骰 (Triple)
  - 任意三骰 (Any Triple)
  - 組合投注 (Combination)

#### 3.2 用戶介面功能
- **投注介面**: 
  - 清晰的投注區域劃分
  - 即時顯示投注金額
  - 一鍵清除投注
  - 確認投注按鈕
  
- **遊戲結果顯示**:
  - 骰子動畫效果
  - 中獎區域高亮顯示
  - 派彩金額顯示
  - 輸贏結果通知

#### 3.3 賽局管理
- **賽局記錄**:
  - 每局唯一識別碼
  - 投注時間戳記
  - 投注詳情
  - 骰子結果
  - 派彩計算
  - 輸贏結果

- **歷史記錄查詢**:
  - 查看最近N局記錄
  - 按日期範圍查詢
  - 統計資訊顯示

### 4. 非功能需求 (Non-Functional Requirements)

#### 4.1 性能需求
- 頁面載入時間 < 3秒
- API響應時間 < 200ms
- 支援並發用戶數: 100+

#### 4.2 可維護性
- 使用最易於維護的架構設計
- 清晰的程式碼結構和命名規範
- 完整的函數註解說明
- 詳細的Markdown文檔

#### 4.3 測試覆蓋
- 後端單元測試覆蓋率 > 80%
- 關鍵業務邏輯測試覆蓋率 100%
- API整合測試

### 5. 專案結構 (Project Structure)

```
scibo-demo/
│
├── backend/                 # 後端應用程式
│   ├── cmd/                # 應用程式入口
│   ├── internal/           # 內部套件
│   │   ├── api/           # API處理器
│   │   ├── models/        # 資料模型
│   │   ├── services/      # 業務邏輯
│   │   └── utils/         # 工具函數
│   ├── ent/               # Ent schema定義
│   ├── tests/             # 測試檔案
│   ├── go.mod
│   └── go.sum
│
├── frontend/               # 前端應用程式
│   ├── src/
│   │   ├── components/    # Vue元件
│   │   ├── views/        # 頁面視圖
│   │   ├── store/        # 狀態管理
│   │   ├── api/          # API呼叫
│   │   └── assets/       # 靜態資源
│   ├── public/
│   └── package.json
│
├── devops/                # 部署相關檔案
│   ├── docker/
│   │   ├── backend.Dockerfile
│   │   └── frontend.Dockerfile
│   └── docker-compose.yml
│
└── docs/                  # 文檔
    ├── PRD.md
    ├── ERD.md
    ├── API.md
    └── DEPLOYMENT.md
```

### 6. API規格 (API Specification)

#### 6.1 遊戲相關API

| 端點 | 方法 | 描述 | 請求參數 | 回應 |
|------|------|------|----------|------|
| `/api/game/new` | POST | 開始新賽局 | - | 賽局ID, 初始狀態 |
| `/api/game/bet` | POST | 下注 | 賽局ID, 投注類型, 金額 | 投注確認 |
| `/api/game/roll` | POST | 擲骰子 | 賽局ID | 骰子結果, 派彩結果 |
| `/api/game/history` | GET | 查詢歷史 | 分頁參數 | 歷史記錄列表 |

### 7. 資料模型 (Data Models)

#### 7.1 Game (賽局)
- `id`: UUID - 賽局唯一識別碼
- `created_at`: Timestamp - 建立時間
- `status`: Enum - 賽局狀態 (waiting, betting, rolling, finished)
- `result`: JSON - 骰子結果

#### 7.2 Bet (投注)
- `id`: UUID - 投注唯一識別碼
- `game_id`: UUID - 關聯賽局ID
- `bet_type`: String - 投注類型
- `bet_value`: String - 投注內容
- `amount`: Decimal - 投注金額
- `payout`: Decimal - 派彩金額
- `created_at`: Timestamp - 投注時間

### 8. 開發階段 (Development Phases)

#### Phase 1: 基礎設施 (第1-2週)
- 建立專案結構
- 設定Docker環境
- 資料庫設計與Ent配置
- 基礎API框架

#### Phase 2: 後端開發 (第3-4週)
- 實作遊戲邏輯
- API開發
- 單元測試撰寫
- 資料庫操作

#### Phase 3: 前端開發 (第5-6週)
- Vue專案設定
- 投注介面開發
- 遊戲互動實作
- API整合

#### Phase 4: 整合測試 (第7週)
- 前後端整合
- Docker Compose配置
- 效能優化
- Bug修復

#### Phase 5: 文檔與部署 (第8週)
- 完善文檔
- 部署指南
- 維護手冊

### 9. 成功指標 (Success Metrics)

- 遊戲功能完整性: 100%實現所有投注類型
- 程式碼品質: 測試覆蓋率達標
- 系統穩定性: 無重大Bug
- 文檔完整性: 所有模組都有對應文檔
- 部署便利性: 一鍵Docker Compose啟動

### 10. 風險與挑戰 (Risks and Challenges)

| 風險 | 影響 | 緩解策略 |
|------|------|----------|
| 隨機數生成公平性 | 高 | 使用加密安全的隨機數生成器 |
| 並發處理 | 中 | 使用Go的並發特性，適當的鎖機制 |
| 資料一致性 | 高 | 使用資料庫事務，確保ACID特性 |
| 前端效能 | 中 | Vue3的Composition API，虛擬DOM優化 |

### 11. 維護計劃 (Maintenance Plan)

- **日常維護**:
  - 監控系統日誌
  - 資料庫備份
  - 效能監控

- **定期更新**:
  - 依賴套件更新
  - 安全補丁
  - 功能優化

- **文檔維護**:
  - API文檔更新
  - 部署指南更新
  - 故障排除指南