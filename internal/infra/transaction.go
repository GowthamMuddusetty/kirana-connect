package infra

import (
	"database/sql"
	"fmt"
	"runtime/debug"

	"github.com/GowthamMuddusetty/kirana-connect/internal/database"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/logger"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/utils"
	"github.com/gin-gonic/gin"
)

// BeginTransaction starts a new SQL transaction scoped to the request context.
func BeginTransaction(ctx *gin.Context) (*sql.Tx, error) {
	tx, err := database.GetClient().BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	return tx, nil
}

// HandleTransaction commits or rolls back the transaction based on expected HTTP status.
func HandleTransaction(actualStatus, expectedStatus int, tx *sql.Tx) error {
	if actualStatus == expectedStatus {
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("failed to commit transaction: %w", err)
		}
	} else {
		if err := tx.Rollback(); err != nil {
			return fmt.Errorf("failed to rollback transaction: %w", err)
		}
	}
	return nil
}

// Recover handles panics, logs stack trace, and ensures rollback.
func Recover(ctx *gin.Context, tx *sql.Tx) {
	if r := recover(); r != nil {
		logger.Logger.Errorf("Recovered from panic: %v", r)
		logger.Logger.Errorf("Stack Trace:\n%s", string(debug.Stack()))

		// Always rollback when a panic occurs
		_ = tx.Rollback()

		ctx.JSON(500, gin.H{
			"error": utils.HTTPResponse{
				Msg:        "Internal Server Error",
				Status:     500,
				Data:       nil,
				TotalCount: 0,
			},
		})
	}
}
