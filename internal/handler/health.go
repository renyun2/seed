package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/example/gin-boilerplate/pkg/response"
)

// HealthHandler 提供 Kubernetes / 负载均衡器探针接口。
type HealthHandler struct{}

func NewHealthHandler() *HealthHandler { return &HealthHandler{} }

// Liveness 存活探针：只要进程在运行就返回 200。
// k8s liveness probe 用此接口判断是否需要重启 Pod。
func (h *HealthHandler) Liveness(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// Readiness 就绪探针：检查所有关键依赖是否可用。
// k8s readiness probe 用此接口判断是否将 Pod 加入负载均衡。
// TODO: 加入 DB ping、Redis ping 等真实依赖检查
func (h *HealthHandler) Readiness(c *gin.Context) {
	response.Success(c, gin.H{"status": "ready"})
}
