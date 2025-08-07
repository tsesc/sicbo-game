# Entity Relationship Diagram (ERD)
## 骰寶遊戲資料庫設計

### 1. 資料庫概述 (Database Overview)

**資料庫系統**: PostgreSQL 15+  
**ORM工具**: Ent Framework  
**用途**: 儲存骰寶遊戲的所有賽局資料、投注記錄、用戶資訊和系統設定

### 2. 實體關係圖 (Entity Relationship Diagram)

```mermaid
erDiagram
    PLAYER ||--o{ GAME_SESSION : plays
    GAME_SESSION ||--o{ BET : contains
    GAME_SESSION ||--|| DICE_RESULT : has
    BET ||--|| BET_TYPE : references
    GAME_SESSION ||--o{ TRANSACTION : generates
    
    PLAYER {
        uuid id PK
        string username UK
        decimal balance
        string status
        timestamp created_at
        timestamp updated_at
        timestamp last_login_at
    }
    
    GAME_SESSION {
        uuid id PK
        uuid player_id FK
        string status
        decimal total_bet_amount
        decimal total_payout
        timestamp started_at
        timestamp ended_at
        timestamp created_at
    }
    
    DICE_RESULT {
        uuid id PK
        uuid game_session_id FK
        int dice1
        int dice2
        int dice3
        int total
        string combination_type
        timestamp created_at
    }
    
    BET {
        uuid id PK
        uuid game_session_id FK
        uuid bet_type_id FK
        string bet_value
        decimal amount
        decimal odds
        decimal payout
        boolean is_win
        timestamp created_at
    }
    
    BET_TYPE {
        uuid id PK
        string code UK
        string name
        string category
        decimal min_odds
        decimal max_odds
        string description
        boolean is_active
        timestamp created_at
    }
    
    TRANSACTION {
        uuid id PK
        uuid player_id FK
        uuid game_session_id FK
        string transaction_type
        decimal amount
        decimal balance_before
        decimal balance_after
        string description
        timestamp created_at
    }
    
    GAME_STATISTICS {
        uuid id PK
        date stat_date UK
        int total_games
        int total_bets
        decimal total_wagered
        decimal total_payout
        json hot_numbers
        json cold_numbers
        timestamp created_at
        timestamp updated_at
    }
```

### 3. 資料表詳細設計 (Table Specifications)

#### 3.1 PLAYER (玩家)

| 欄位名稱 | 資料類型 | 約束 | 說明 |
|----------|----------|------|------|
| id | UUID | PRIMARY KEY | 玩家唯一識別碼 |
| username | VARCHAR(50) | UNIQUE, NOT NULL | 玩家帳號 |
| balance | DECIMAL(15,2) | NOT NULL, DEFAULT 10000.00 | 玩家餘額 |
| status | VARCHAR(20) | NOT NULL, DEFAULT 'active' | 狀態: active, suspended, deleted |
| created_at | TIMESTAMP | NOT NULL | 建立時間 |
| updated_at | TIMESTAMP | NOT NULL | 更新時間 |
| last_login_at | TIMESTAMP | NULL | 最後登入時間 |

**索引**:
- `idx_player_username` ON (username)
- `idx_player_status` ON (status)
- `idx_player_created_at` ON (created_at)

#### 3.2 GAME_SESSION (遊戲場次)

| 欄位名稱 | 資料類型 | 約束 | 說明 |
|----------|----------|------|------|
| id | UUID | PRIMARY KEY | 場次唯一識別碼 |
| player_id | UUID | FOREIGN KEY | 關聯玩家ID |
| status | VARCHAR(20) | NOT NULL | 狀態: betting, rolling, finished, cancelled |
| total_bet_amount | DECIMAL(15,2) | DEFAULT 0 | 總投注金額 |
| total_payout | DECIMAL(15,2) | DEFAULT 0 | 總派彩金額 |
| started_at | TIMESTAMP | NOT NULL | 開始時間 |
| ended_at | TIMESTAMP | NULL | 結束時間 |
| created_at | TIMESTAMP | NOT NULL | 建立時間 |

**索引**:
- `idx_game_session_player_id` ON (player_id)
- `idx_game_session_status` ON (status)
- `idx_game_session_started_at` ON (started_at)

#### 3.3 DICE_RESULT (骰子結果)

| 欄位名稱 | 資料類型 | 約束 | 說明 |
|----------|----------|------|------|
| id | UUID | PRIMARY KEY | 結果唯一識別碼 |
| game_session_id | UUID | FOREIGN KEY, UNIQUE | 關聯場次ID |
| dice1 | INT | NOT NULL, CHECK (1-6) | 第一顆骰子點數 |
| dice2 | INT | NOT NULL, CHECK (1-6) | 第二顆骰子點數 |
| dice3 | INT | NOT NULL, CHECK (1-6) | 第三顆骰子點數 |
| total | INT | NOT NULL, CHECK (3-18) | 總點數 |
| combination_type | VARCHAR(50) | NOT NULL | 組合類型: big, small, triple等 |
| created_at | TIMESTAMP | NOT NULL | 建立時間 |

**索引**:
- `idx_dice_result_game_session_id` ON (game_session_id)
- `idx_dice_result_total` ON (total)
- `idx_dice_result_combination_type` ON (combination_type)

#### 3.4 BET (投注記錄)

| 欄位名稱 | 資料類型 | 約束 | 說明 |
|----------|----------|------|------|
| id | UUID | PRIMARY KEY | 投注唯一識別碼 |
| game_session_id | UUID | FOREIGN KEY | 關聯場次ID |
| bet_type_id | UUID | FOREIGN KEY | 關聯投注類型ID |
| bet_value | VARCHAR(50) | NOT NULL | 投注內容 (如: "4", "big", "1-2") |
| amount | DECIMAL(15,2) | NOT NULL, CHECK > 0 | 投注金額 |
| odds | DECIMAL(5,2) | NOT NULL | 賠率 |
| payout | DECIMAL(15,2) | DEFAULT 0 | 派彩金額 |
| is_win | BOOLEAN | DEFAULT NULL | 是否中獎 |
| created_at | TIMESTAMP | NOT NULL | 投注時間 |

**索引**:
- `idx_bet_game_session_id` ON (game_session_id)
- `idx_bet_bet_type_id` ON (bet_type_id)
- `idx_bet_is_win` ON (is_win)
- `idx_bet_created_at` ON (created_at)

#### 3.5 BET_TYPE (投注類型)

| 欄位名稱 | 資料類型 | 約束 | 說明 |
|----------|----------|------|------|
| id | UUID | PRIMARY KEY | 類型唯一識別碼 |
| code | VARCHAR(30) | UNIQUE, NOT NULL | 類型代碼 |
| name | VARCHAR(100) | NOT NULL | 類型名稱 |
| category | VARCHAR(50) | NOT NULL | 分類: size, number, combination等 |
| min_odds | DECIMAL(5,2) | NOT NULL | 最小賠率 |
| max_odds | DECIMAL(5,2) | NOT NULL | 最大賠率 |
| description | TEXT | NULL | 說明 |
| is_active | BOOLEAN | DEFAULT true | 是否啟用 |
| created_at | TIMESTAMP | NOT NULL | 建立時間 |

**預設資料**:
```sql
-- 大小
('BIG', '大', 'size', 1.0, 1.0)
('SMALL', '小', 'size', 1.0, 1.0)

-- 單雙
('ODD', '單', 'parity', 1.0, 1.0)
('EVEN', '雙', 'parity', 1.0, 1.0)

-- 點數總和
('SUM_4', '總和4', 'sum', 60.0, 60.0)
('SUM_5', '總和5', 'sum', 30.0, 30.0)
-- ... 其他點數

-- 單骰
('SINGLE_1', '單骰1', 'single', 1.0, 3.0)
-- ... 其他單骰

-- 雙骰
('DOUBLE_1', '雙骰1', 'double', 10.0, 10.0)
-- ... 其他雙骰

-- 三骰
('TRIPLE_1', '圍骰1', 'triple', 180.0, 180.0)
-- ... 其他圍骰

-- 任意圍骰
('ANY_TRIPLE', '任意圍骰', 'triple', 30.0, 30.0)

-- 組合
('COMBO_1_2', '組合1-2', 'combination', 6.0, 6.0)
-- ... 其他組合
```

#### 3.6 TRANSACTION (交易記錄)

| 欄位名稱 | 資料類型 | 約束 | 說明 |
|----------|----------|------|------|
| id | UUID | PRIMARY KEY | 交易唯一識別碼 |
| player_id | UUID | FOREIGN KEY | 關聯玩家ID |
| game_session_id | UUID | FOREIGN KEY, NULL | 關聯場次ID |
| transaction_type | VARCHAR(30) | NOT NULL | 類型: bet, payout, deposit, withdraw |
| amount | DECIMAL(15,2) | NOT NULL | 交易金額 |
| balance_before | DECIMAL(15,2) | NOT NULL | 交易前餘額 |
| balance_after | DECIMAL(15,2) | NOT NULL | 交易後餘額 |
| description | TEXT | NULL | 交易說明 |
| created_at | TIMESTAMP | NOT NULL | 交易時間 |

**索引**:
- `idx_transaction_player_id` ON (player_id)
- `idx_transaction_game_session_id` ON (game_session_id)
- `idx_transaction_type` ON (transaction_type)
- `idx_transaction_created_at` ON (created_at)

#### 3.7 GAME_STATISTICS (遊戲統計)

| 欄位名稱 | 資料類型 | 約束 | 說明 |
|----------|----------|------|------|
| id | UUID | PRIMARY KEY | 統計唯一識別碼 |
| stat_date | DATE | UNIQUE, NOT NULL | 統計日期 |
| total_games | INT | DEFAULT 0 | 總場次數 |
| total_bets | INT | DEFAULT 0 | 總投注數 |
| total_wagered | DECIMAL(15,2) | DEFAULT 0 | 總投注金額 |
| total_payout | DECIMAL(15,2) | DEFAULT 0 | 總派彩金額 |
| hot_numbers | JSONB | NULL | 熱門號碼統計 |
| cold_numbers | JSONB | NULL | 冷門號碼統計 |
| created_at | TIMESTAMP | NOT NULL | 建立時間 |
| updated_at | TIMESTAMP | NOT NULL | 更新時間 |

**索引**:
- `idx_game_statistics_stat_date` ON (stat_date)

### 4. 關聯關係說明 (Relationships)

#### 4.1 一對多關係
- **PLAYER → GAME_SESSION**: 一個玩家可以有多個遊戲場次
- **GAME_SESSION → BET**: 一個場次可以有多個投注
- **BET_TYPE → BET**: 一個投注類型可以對應多個投注記錄
- **PLAYER → TRANSACTION**: 一個玩家可以有多個交易記錄
- **GAME_SESSION → TRANSACTION**: 一個場次可以產生多個交易

#### 4.2 一對一關係
- **GAME_SESSION ↔ DICE_RESULT**: 一個場次對應一個骰子結果

### 5. 資料庫約束與規則 (Constraints and Rules)

#### 5.1 業務規則約束
1. **投注金額限制**: 
   - 最小投注: 10
   - 最大投注: 10000
   - 單場最大總投注: 50000

2. **骰子點數約束**:
   - 每個骰子: 1-6
   - 總和: 3-18

3. **餘額約束**:
   - 玩家餘額不可為負數
   - 投注前檢查餘額充足

#### 5.2 資料完整性約束
1. **外鍵約束**: 所有外鍵關係使用 CASCADE DELETE 或 SET NULL
2. **唯一性約束**: username, bet_type.code, stat_date
3. **檢查約束**: 骰子點數範圍、金額正數檢查

### 6. 索引策略 (Indexing Strategy)

#### 6.1 主要索引
- 所有主鍵自動建立索引
- 所有外鍵建立索引以優化JOIN操作
- 常用查詢欄位建立索引

#### 6.2 複合索引
```sql
-- 用於查詢玩家特定時間範圍的遊戲記錄
CREATE INDEX idx_game_session_player_date 
ON game_session(player_id, started_at DESC);

-- 用於統計特定場次的投注情況
CREATE INDEX idx_bet_session_win 
ON bet(game_session_id, is_win);

-- 用於查詢玩家交易歷史
CREATE INDEX idx_transaction_player_date 
ON transaction(player_id, created_at DESC);
```

### 7. 資料遷移計劃 (Migration Plan)

#### 7.1 使用Ent自動遷移
```go
// 自動生成遷移SQL
// 1. 定義Schema
// 2. 執行 ent generate
// 3. 執行 migration

// Schema範例
package schema

import (
    "entgo.io/ent"
    "entgo.io/ent/schema/field"
    "entgo.io/ent/schema/edge"
)

type Player struct {
    ent.Schema
}

func (Player) Fields() []ent.Field {
    return []ent.Field{
        field.UUID("id", uuid.UUID{}).
            Default(uuid.New),
        field.String("username").
            Unique().
            NotEmpty(),
        field.Float("balance").
            Default(10000.00),
        field.Enum("status").
            Values("active", "suspended", "deleted").
            Default("active"),
        field.Time("created_at").
            Default(time.Now),
        field.Time("updated_at").
            Default(time.Now).
            UpdateDefault(time.Now),
    }
}

func (Player) Edges() []ent.Edge {
    return []ent.Edge{
        edge.To("game_sessions", GameSession.Type),
        edge.To("transactions", Transaction.Type),
    }
}
```

### 8. 效能優化建議 (Performance Optimization)

#### 8.1 查詢優化
- 使用預編譯語句(Prepared Statements)
- 批次插入投注記錄
- 使用連接池管理資料庫連線
- 適當使用快取(Redis)儲存熱門查詢

#### 8.2 分區策略
```sql
-- 按月分區交易記錄表
CREATE TABLE transaction_2024_01 PARTITION OF transaction
FOR VALUES FROM ('2024-01-01') TO ('2024-02-01');

-- 按月分區遊戲記錄表
CREATE TABLE game_session_2024_01 PARTITION OF game_session
FOR VALUES FROM ('2024-01-01') TO ('2024-02-01');
```

### 9. 備份與恢復策略 (Backup and Recovery)

#### 9.1 備份策略
- **全量備份**: 每日凌晨2:00
- **增量備份**: 每小時
- **交易日誌**: 實時備份

#### 9.2 恢復策略
- **RPO (Recovery Point Objective)**: 1小時
- **RTO (Recovery Time Objective)**: 2小時

### 10. 監控指標 (Monitoring Metrics)

#### 10.1 資料庫監控
- 連線數
- 查詢延遲
- 死鎖偵測
- 磁碟使用率
- 索引使用率

#### 10.2 業務監控
- 每小時遊戲場次數
- 每小時投注金額
- 玩家活躍度
- 異常投注模式偵測