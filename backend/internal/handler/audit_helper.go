package handler

import (
	"backend/internal/audit"
	"backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

// currentAuditActor mengambil pelaku dari konteks autentikasi. Nilai ID bisa
// nil kalau request tidak melewati middleware (misalnya unit test).
func currentAuditActor(c *gin.Context) (*int64, string) {
	var actorID *int64
	if raw, exists := c.Get(middleware.ContextUserID); exists {
		if id, ok := raw.(int64); ok {
			actorID = &id
		}
	}

	role, _ := c.Get(middleware.ContextUserRole)
	roleString, _ := role.(string)
	return actorID, roleString
}

// recordAudit mencatat aksi admin tanpa pernah menggagalkan request.
func recordAudit(c *gin.Context, writer audit.Writer, action, targetType string, targetID *int64, detail map[string]any) {
	actorID, actorRole := currentAuditActor(c)
	audit.Record(writer, audit.Entry{
		ActorUserID: actorID,
		ActorRole:   actorRole,
		Action:      action,
		TargetType:  targetType,
		TargetID:    targetID,
		Detail:      detail,
	})
}
