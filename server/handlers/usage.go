package handlers

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"tokenmanager/database"
	"tokenmanager/models"

	"github.com/gin-gonic/gin"
)

// UsageHandler 用量记录和查询处理器
type UsageHandler struct {
	DB *database.DB
}

// LogUsage 记录一次 API 调用用量到数据库
// 每次代理请求完成后调用（含批量、流式、翻译、透传等各种路径）。
// 计费字段（cost_usd）已预留但尚未启用计算逻辑。
func LogUsage(db *database.DB, logEntry *models.UsageLog) {
	if db == nil || logEntry == nil {
		return
	}
	logEntry.CreatedAt = time.Now().Unix()

	_, err := db.Exec(
		`INSERT INTO usage_logs (request_id, user_id, provider_id, model, request_model,
		 input_tokens, output_tokens, cache_read_tokens, cache_creation_tokens,
		 input_cost_usd, output_cost_usd, cache_read_cost_usd, cache_creation_cost_usd,
		 total_cost_usd, latency_ms, is_streaming, status_code, error_message, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		logEntry.RequestID,
		logEntry.UserID,
		logEntry.ProviderID,
		logEntry.Model,
		logEntry.RequestModel,
		logEntry.InputTokens,
		logEntry.OutputTokens,
		logEntry.CacheReadTokens,
		logEntry.CacheCreationTokens,
		logEntry.InputCostUSD,
		logEntry.OutputCostUSD,
		logEntry.CacheReadCostUSD,
		logEntry.CacheCreationCostUSD,
		logEntry.TotalCostUSD,
		logEntry.LatencyMs,
		b2i(logEntry.IsStreaming),
		logEntry.StatusCode,
		logEntry.ErrorMessage,
		logEntry.CreatedAt,
	)
	if err != nil {
		log.Printf("[Usage] 记录失败: %v", err)
	}
}

// List 查询用量列表 GET /api/usage
// 支持分页、按时间/供应商/模型筛选。普通用户只看自己的记录。
func (h *UsageHandler) List(c *gin.Context) {
	var query models.UsageQuery
	c.ShouldBindQuery(&query)
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 || query.PageSize > 100 {
		query.PageSize = 20
	}

	role, _ := c.Get("role")
	userID, _ := c.Get("user_id")

	where := " WHERE 1=1"
	args := []interface{}{}
	if role != "admin" {
		where += " AND usage_logs.user_id = ?"
		args = append(args, userID)
	}
	if ts := parseUnixTimestamp(query.StartDate); ts > 0 {
		where += " AND created_at >= ?"
		args = append(args, ts)
	}
	if ts := parseUnixTimestamp(query.EndDate); ts > 0 {
		where += " AND created_at <= ?"
		args = append(args, ts)
	}
	if query.ProviderID != "" {
		where += " AND provider_id = ?"
		args = append(args, query.ProviderID)
	}
	if query.Model != "" {
		where += " AND model LIKE ?"
		args = append(args, "%"+query.Model+"%")
	}

	var total int64
	countSQL := "SELECT COUNT(*) FROM usage_logs" + where
	h.DB.QueryRow(countSQL, args...).Scan(&total)

	offset := (query.Page - 1) * query.PageSize
	dataSQL := `SELECT usage_logs.id, request_id, usage_logs.user_id, provider_id, COALESCE(p.name,''), model, request_model,
		input_tokens, output_tokens, cache_read_tokens, cache_creation_tokens,
		input_cost_usd, output_cost_usd, cache_read_cost_usd, cache_creation_cost_usd,
		total_cost_usd, latency_ms, is_streaming, status_code, error_message, usage_logs.created_at
		FROM usage_logs LEFT JOIN providers p ON usage_logs.provider_id = p.id` + where + ` ORDER BY usage_logs.created_at DESC LIMIT ? OFFSET ?`
	args = append(args, query.PageSize, offset)

	rows, err := h.DB.Query(dataSQL, args...)
	if err != nil {
		log.Printf("[Usage] 查询失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}
	defer rows.Close()

	logs := make([]models.UsageLog, 0)
	for rows.Next() {
		var l models.UsageLog
		var isStreaming int64
		if err := rows.Scan(
			&l.ID, &l.RequestID, &l.UserID, &l.ProviderID, &l.ProviderName, &l.Model, &l.RequestModel,
			&l.InputTokens, &l.OutputTokens, &l.CacheReadTokens, &l.CacheCreationTokens,
			&l.InputCostUSD, &l.OutputCostUSD, &l.CacheReadCostUSD, &l.CacheCreationCostUSD,
			&l.TotalCostUSD, &l.LatencyMs, &isStreaming, &l.StatusCode, &l.ErrorMessage, &l.CreatedAt,
		); err != nil {
			continue
		}
		l.IsStreaming = isStreaming == 1
		if l.CacheReadTokens > 0 && l.CacheReadTokens <= l.InputTokens {
			l.BillableInputTokens = l.InputTokens - l.CacheReadTokens
		} else {
			l.BillableInputTokens = l.InputTokens
		}
		logs = append(logs, l)
	}

	c.JSON(http.StatusOK, gin.H{
		"total":     total,
		"page":      query.Page,
		"page_size": query.PageSize,
		"data":      logs,
	})
}

// Stats 用量统计 GET /api/usage/stats
// 返回总请求数、总 Token 数、总费用。
func (h *UsageHandler) Stats(c *gin.Context) {
	role, _ := c.Get("role")
	userID, _ := c.Get("user_id")

	where := " WHERE 1=1"
	args := []interface{}{}
	if role != "admin" {
		where += " AND usage_logs.user_id = ?"
		args = append(args, userID)
	}
	if start := c.Query("start_date"); start != "" {
		if ts := parseUnixTimestamp(start); ts > 0 {
			where += " AND created_at >= ?"
			args = append(args, ts)
		}
	}
	if end := c.Query("end_date"); end != "" {
		if ts := parseUnixTimestamp(end); ts > 0 {
			where += " AND created_at <= ?"
			args = append(args, ts)
		}
	}

	var stats models.UsageStats
	row := h.DB.QueryRow(
		`SELECT COUNT(*),
		 COALESCE(SUM(CASE WHEN cache_read_tokens > 0 AND cache_read_tokens <= input_tokens THEN input_tokens - cache_read_tokens ELSE input_tokens END),0),
		 COALESCE(SUM(output_tokens),0),
		 COALESCE(SUM(CAST(total_cost_usd AS REAL)),0)
		 FROM usage_logs`+where,
		args...,
	)
	var cost float64
	row.Scan(&stats.TotalRequests, &stats.TotalInputTokens, &stats.TotalOutputTokens, &cost)
	stats.TotalCostUSD = strconv.FormatFloat(cost, 'f', 6, 64)

	c.JSON(http.StatusOK, stats)
}

// Daily 用量趋势 GET /api/usage/daily
// 支持按天/小时/周分组聚合，用于前端图表展示。
func (h *UsageHandler) Daily(c *gin.Context) {
	role, _ := c.Get("role")
	userID, _ := c.Get("user_id")

	groupBy := c.DefaultQuery("group_by", "day")
	var dateFmt string
	var limit int
	var days int
	switch groupBy {
	case "hour":
		dateFmt = `strftime('%Y-%m-%d %H:00', created_at, 'unixepoch', 'localtime')`
		limit = 72
		if daysStr := c.Query("days"); daysStr != "" {
			if d, err := strconv.Atoi(daysStr); err == nil && d >= 1 && d <= 7 {
				days = d
				limit = days * 24
			}
		}
	case "week":
		dateFmt = `strftime('%Y-W%W', created_at, 'unixepoch', 'localtime')`
		limit = 26
	default:
		dateFmt = `DATE(created_at, 'unixepoch', 'localtime')`
		limit = 30
	}

	where := " WHERE 1=1"
	args := []interface{}{}
	if role != "admin" {
		where += " AND usage_logs.user_id = ?"
		args = append(args, userID)
	}
	if start := c.Query("start_date"); start != "" {
		if ts := parseUnixTimestamp(start); ts > 0 {
			where += " AND created_at >= ?"
			args = append(args, ts)
		}
	}
	if end := c.Query("end_date"); end != "" {
		if ts := parseUnixTimestamp(end); ts > 0 {
			where += " AND created_at <= ?"
			args = append(args, ts)
		}
	}
	if pid := c.Query("provider_id"); pid != "" {
		where += " AND provider_id = ?"
		args = append(args, pid)
	}
	if model := c.Query("model"); model != "" {
		where += " AND model LIKE ?"
		args = append(args, "%"+model+"%")
	}

	args = append(args, limit)
	rows, err := h.DB.Query(
		`SELECT `+dateFmt+` as date,
		 COUNT(*),
		 COALESCE(SUM(CASE WHEN cache_read_tokens > 0 AND cache_read_tokens <= input_tokens THEN input_tokens - cache_read_tokens ELSE input_tokens END),0),
		 COALESCE(SUM(output_tokens),0),
		 COALESCE(SUM(CAST(total_cost_usd AS REAL)),0)
		 FROM usage_logs`+where+` GROUP BY date ORDER BY date DESC LIMIT ?`,
		args...,
	)
	if err != nil {
		c.JSON(500, gin.H{"error": "查询失败"})
		return
	}
	defer rows.Close()

	daily := make([]models.DailyUsage, 0)
	for rows.Next() {
		var d models.DailyUsage
		var cost float64
		if err := rows.Scan(&d.Date, &d.Requests, &d.InputTokens, &d.OutputTokens, &cost); err != nil {
			continue
		}
		d.CostUSD = strconv.FormatFloat(cost, 'f', 6, 64)
		daily = append(daily, d)
	}
	c.JSON(http.StatusOK, daily)
}


// parseUnixTimestamp 验证并转换日期参数字符串为 Unix 时间戳
// 只接受纯数字时间戳，非数字或空字符串返回 0 表示忽略该筛选条件。
func parseUnixTimestamp(s string) int64 {
	if s == "" {
		return 0
	}
	ts, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0
	}
	return ts
}
