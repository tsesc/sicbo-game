# 快速啟動指南

## 使用 Docker Compose 運行完整應用

### 方法 1：生產環境（推薦）

```bash
# 1. 構建並啟動所有服務
docker-compose up -d --build

# 2. 查看服務狀態
docker-compose ps

# 3. 查看日志
docker-compose logs -f

# 4. 停止服務
docker-compose down
```

服務地址：
- 前端：http://localhost
- 後端 API：http://localhost:8080
- 資料庫：localhost:5432

### 方法 2：使用便捷腳本

```bash
# 構建生產鏡像
./docker-scripts.sh prod-build

# 啟動生產環境
./docker-scripts.sh prod-start

# 查看健康狀態
./docker-scripts.sh health

# 查看日志
./docker-scripts.sh prod-logs

# 停止服務
./docker-scripts.sh prod-stop
```

### 方法 3：開發環境（僅資料庫）

如果您想本地運行前後端：

```bash
# 1. 啟動開發資料庫
./docker-scripts.sh dev-start

# 2. 運行後端（新終端）
cd backend
go run cmd/server/main.go

# 3. 運行前端（新終端）
cd frontend
npm run dev
```

## 故障排除

### 常見問題

1. **端口佔用**
```bash
# 檢查端口使用
lsof -i :80
lsof -i :8080
lsof -i :5432

# 停止佔用端口的進程
sudo kill -9 <PID>
```

2. **Docker 權限問題**
```bash
# 清理 Docker
docker system prune -f
docker-compose down -v
```

3. **重新構建鏡像**
```bash
docker-compose build --no-cache
docker-compose up -d
```

4. **查看詳細日志**
```bash
# 查看特定服務日志
docker-compose logs backend
docker-compose logs frontend
docker-compose logs postgres

# 實時查看日志
docker-compose logs -f backend
```

### 資料庫連線問題

如果後端無法連接資料庫：

```bash
# 檢查資料庫是否啟動
docker-compose ps postgres

# 測試資料庫連線
docker exec -it sicbo-postgres psql -U sicbo_user -d sicbo

# 重新啟動資料庫
docker-compose restart postgres
```

### 前端構建問題

如果前端構建失敗：

```bash
# 清理 node_modules
cd frontend
rm -rf node_modules package-lock.json
npm install

# 或重新構建 Docker 鏡像
docker-compose build --no-cache frontend
```

## 健康檢查

檢查各服務是否正常運行：

```bash
# 檢查後端 API
curl http://localhost:8080/api/v1/health

# 檢查前端
curl http://localhost

# 檢查資料庫
docker exec sicbo-postgres pg_isready -U sicbo_user
```

## 資料持久化

資料庫資料會保存在 Docker volume 中：

```bash
# 備份資料庫
docker exec sicbo-postgres pg_dump -U sicbo_user sicbo > backup.sql

# 恢復資料庫
docker exec -i sicbo-postgres psql -U sicbo_user sicbo < backup.sql

# 查看 volumes
docker volume ls
```

## 性能調優

### 生產環境建議

```bash
# 設置環境變數
export COMPOSE_PROJECT_NAME=sicbo-prod
export GIN_MODE=release

# 使用生產配置啟動
docker-compose -f docker-compose.yml up -d
```

### 資源限制

編輯 `docker-compose.yml` 添加資源限制：

```yaml
services:
  backend:
    deploy:
      resources:
        limits:
          memory: 512M
          cpus: '0.5'
        reservations:
          memory: 256M
          cpus: '0.25'
```