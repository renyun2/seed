package database

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	_ "github.com/go-sql-driver/mysql" // Doris 兼容 MySQL 协议，复用同一驱动
	"go.uber.org/zap"

	"github.com/example/gin-boilerplate/config"
	"github.com/example/gin-boilerplate/pkg/logger"
)

// DorisClient 封装两种访问方式：
//  1. MySQL 协议（database/sql）：用于常规 SELECT / DDL / INSERT
//  2. HTTP Stream Load API：用于高吞吐量批量导入
type DorisClient struct {
	db         *sql.DB
	cfg        *config.DorisConfig
	httpClient *http.Client
}

var dorisClient *DorisClient

// InitDoris 通过 Doris FE 的 MySQL 兼容端口（默认 9030）建立连接，
// 同时初始化 HTTP 客户端用于 Stream Load。
func InitDoris(cfg *config.DorisConfig) (*DorisClient, error) {
	db, err := sql.Open("mysql", cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("打开 Doris 连接失败: %w", err)
	}

	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("Doris Ping 失败: %w", err)
	}

	client := &DorisClient{
		db:  db,
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: 60 * time.Second, // Stream Load 单次超时时间
		},
	}

	logger.Info("Doris 连接成功",
		zap.String("host", cfg.Host),
		zap.Int("port", cfg.Port),
		zap.String("数据库", cfg.Database),
	)
	dorisClient = client
	return client, nil
}

// GetDoris 返回全局 DorisClient 实例。
func GetDoris() *DorisClient {
	return dorisClient
}

// DB 返回底层 *sql.DB，用于直接执行 SQL。
func (c *DorisClient) DB() *sql.DB {
	return c.db
}

// Query 执行 SELECT 查询，返回结果集。
func (c *DorisClient) Query(query string, args ...any) (*sql.Rows, error) {
	return c.db.Query(query, args...)
}

// Exec 执行 INSERT / UPDATE / DELETE / DDL 等非查询语句。
func (c *DorisClient) Exec(query string, args ...any) (sql.Result, error) {
	return c.db.Exec(query, args...)
}

// StreamLoadRequest 描述一次 Stream Load 请求的参数。
type StreamLoadRequest struct {
	// 目标数据库，为空时使用配置中的默认数据库
	Database string
	// 目标表名
	Table string
	// 数据格式：csv | json，默认 csv
	Format string
	// CSV 列映射，例如 "col1,col2,col3"
	Columns string
	// JSON 路径映射，例如 `["$.field1","$.field2"]`
	JSONPaths string
	// 是否去除 JSON 最外层数组，适用于 JSON 数组格式
	StripOuterArray bool
	// 导入任务标签，为空时由 Doris 自动生成（用于幂等去重）
	Label string
	// 实际数据内容（CSV 行或 JSON 数组）
	Data []byte
}

// StreamLoadResponse 是 Doris Stream Load 返回的 JSON 结构。
type StreamLoadResponse struct {
	TxnID                  int64  `json:"TxnId"`
	Label                  string `json:"Label"`
	Status                 string `json:"Status"`
	ExistingJobStatus      string `json:"ExistingJobStatus"`
	Message                string `json:"Message"`
	NumberTotalRows        int64  `json:"NumberTotalRows"`
	NumberLoadedRows       int64  `json:"NumberLoadedRows"`
	NumberFilteredRows     int64  `json:"NumberFilteredRows"`
	NumberUnselectedRows   int64  `json:"NumberUnselectedRows"`
	LoadBytes              int64  `json:"LoadBytes"`
	LoadTimeMs             int64  `json:"LoadTimeMs"`
	BeginTxnTimeMs         int64  `json:"BeginTxnTimeMs"`
	StreamLoadPutTimeMs    int64  `json:"StreamLoadPutTimeMs"`
	ReadDataTimeMs         int64  `json:"ReadDataTimeMs"`
	WriteDataTimeMs        int64  `json:"WriteDataTimeMs"`
	CommitAndPublishTimeMs int64  `json:"CommitAndPublishTimeMs"`
	ErrorURL               string `json:"ErrorURL"`
}

// StreamLoad 使用 Doris HTTP Stream Load API 进行批量数据导入。
// 适合大批量数据的实时写入，吞吐量远高于普通 INSERT。
// 参考文档：https://doris.apache.org/docs/data-operate/import/stream-load-manual
func (c *DorisClient) StreamLoad(req *StreamLoadRequest) (*StreamLoadResponse, error) {
	database := req.Database
	if database == "" {
		database = c.cfg.Database
	}
	format := req.Format
	if format == "" {
		format = "csv"
	}

	url := fmt.Sprintf("http://%s:%d/api/%s/%s/_stream_load",
		c.cfg.Host, c.cfg.HTTPPort, database, req.Table)

	httpReq, err := http.NewRequest(http.MethodPut, url, bytes.NewReader(req.Data))
	if err != nil {
		return nil, fmt.Errorf("构建 Stream Load 请求失败: %w", err)
	}

	httpReq.SetBasicAuth(c.cfg.User, c.cfg.Password)
	httpReq.Header.Set("Content-Type", "text/plain; charset=utf-8")
	httpReq.Header.Set("format", format)
	httpReq.Header.Set("Expect", "100-continue") // 先发 Header，等 Doris 确认再发 Body

	if req.Label != "" {
		httpReq.Header.Set("label", req.Label)
	}
	if req.Columns != "" {
		httpReq.Header.Set("columns", req.Columns)
	}
	if req.JSONPaths != "" {
		httpReq.Header.Set("jsonpaths", req.JSONPaths)
	}
	if req.StripOuterArray {
		httpReq.Header.Set("strip_outer_array", "true")
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("Stream Load HTTP 请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取 Stream Load 响应失败: %w", err)
	}

	var result StreamLoadResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析 Stream Load 响应失败: %w（响应体: %s）", err, string(body))
	}

	// "Publish Timeout" 表示已写入但副本同步超时，数据不会丢失
	if result.Status != "Success" && result.Status != "Publish Timeout" {
		return &result, fmt.Errorf("Stream Load 失败: %s（原因: %s）", result.Status, result.Message)
	}

	logger.Info("Stream Load 完成",
		zap.String("表", req.Table),
		zap.Int64("写入行数", result.NumberLoadedRows),
		zap.Int64("过滤行数", result.NumberFilteredRows),
		zap.Int64("耗时ms", result.LoadTimeMs),
	)
	return &result, nil
}

// Close 关闭连接池，进程退出前调用。
func (c *DorisClient) Close() error {
	return c.db.Close()
}
