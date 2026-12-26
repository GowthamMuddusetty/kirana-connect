package grocerylist

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/GowthamMuddusetty/kirana-connect/internal/infra"
	"github.com/stretchr/testify/require"

	"github.com/GowthamMuddusetty/kirana-connect/internal/apperrors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Keep transaction identity, but prevent testify from formatting live sql.Tx
// fields while database/sql finishes its background cleanup.
type txArg struct{ tx *sql.Tx }

func (txArg) String() string { return "SQL transaction" }

// MockGroceryRepository implements grocerylist.RepositoryInterface
type MockGroceryRepository struct {
	mock.Mock
}

func (m *MockGroceryRepository) Create(ctx context.Context, item dto.CreateGroceryRequest, userID string, tx *sql.Tx) (models.GroceryItem, error) {
	args := m.Called(ctx, item, userID, txArg{tx})
	return args.Get(0).(models.GroceryItem), args.Error(1)
}

func (m *MockGroceryRepository) List(ctx context.Context, userID string) ([]models.GroceryItem, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]models.GroceryItem), args.Error(1)
}

func (m *MockGroceryRepository) GetByID(ctx context.Context, id string, userID string) (models.GroceryItem, error) {
	args := m.Called(ctx, id, userID)
	return args.Get(0).(models.GroceryItem), args.Error(1)
}

func (m *MockGroceryRepository) Update(ctx context.Context, id string, userID string, req dto.UpdateGroceryRequest, tx *sql.Tx) error {
	args := m.Called(ctx, id, userID, req, txArg{tx})
	return args.Error(0)
}

func (m *MockGroceryRepository) RemoveGroceryItem(ctx context.Context, id string, userID string, tx *sql.Tx) error {
	args := m.Called(ctx, id, userID, txArg{tx})
	return args.Error(0)
}

func newGroceryTestService(t *testing.T) (*GroceryListService, *MockGroceryRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, md, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	repo := new(MockGroceryRepository)
	t.Cleanup(func() { repo.AssertExpectations(t); assert.NoError(t, md.ExpectationsWereMet()) })
	return &GroceryListService{GroceryRepo: repo, txManager: infra.NewTransactionManager(db)}, repo, md
}
func TestCreateGroceryItem(t *testing.T) {
	payload := dto.CreateGroceryRequest{ItemName: "Milk", Quantity: 2, Category: "Dairy", Price: 50}
	userID := "user-uuid-123"
	for _, tc := range []string{"success", "begin failure", "repository failure", "commit failure"} {
		t.Run(tc, func(t *testing.T) {
			service, repo, md := newGroceryTestService(t)
			failure := fmt.Errorf("database %s", tc)
			if tc == "begin failure" {
				md.ExpectBegin().WillReturnError(failure)
			} else {
				md.ExpectBegin()
				var repoErr error
				if tc == "repository failure" {
					repoErr = failure
				}
				repo.On("Create", mock.Anything, payload, userID, mock.IsType(txArg{})).Return(models.GroceryItem{ItemName: "Milk", UserID: userID}, repoErr).Once()
				switch tc {
				case "repository failure":
					md.ExpectRollback()
				case "commit failure":
					md.ExpectCommit().WillReturnError(failure)
				default:
					md.ExpectCommit()
				}
			}
			err := service.CreateGroceryItem(context.Background(), payload, userID)
			if tc == "success" {
				require.NoError(t, err)
			} else {
				require.ErrorIs(t, err, failure)
			}
			if tc == "begin failure" {
				repo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
			}
		})
	}
}
func TestGetGroceryItemByID_Success(t *testing.T) {
	service, repo, _ := newGroceryTestService(t)
	item := models.GroceryItem{ID: "grocery-uuid", ItemName: "Milk", UserID: "user-uuid"}
	repo.On("GetByID", mock.Anything, item.ID, item.UserID).Return(item, nil).Once()
	got, err := service.GetGroceryItemByID(context.Background(), item.ID, item.UserID)
	require.NoError(t, err)
	assert.Equal(t, item, got)
}
func TestListGroceryItems_UsesAuthenticatedUser(t *testing.T) {
	service, repo, _ := newGroceryTestService(t)
	userID := "user-uuid"
	items := []models.GroceryItem{{ID: "grocery-uuid", UserID: userID, ItemName: "Milk"}}
	repo.On("List", mock.Anything, userID).Return(items, nil).Once()
	got, err := service.ListGroceryItems(context.Background(), userID)
	require.NoError(t, err)
	assert.Equal(t, items, got)
}
func TestGroceryNotFoundErrors(t *testing.T) {
	for _, op := range []string{"Get", "Update", "Remove"} {
		t.Run(op, func(t *testing.T) {
			service, repo, md := newGroceryTestService(t)
			ctx := context.Background()
			id, userID := "grocery-uuid", "user-uuid"
			failure := fmt.Errorf("repository %s: %w", op, apperrors.ErrGroceryItemNotFound)
			var err error
			switch op {
			case "Get":
				repo.On("GetByID", mock.Anything, id, userID).Return(models.GroceryItem{}, failure).Once()
				_, err = service.GetGroceryItemByID(ctx, id, userID)
			case "Update":
				req := dto.UpdateGroceryRequest{Price: new(int)}
				md.ExpectBegin()
				repo.On("Update", ctx, id, userID, req, mock.IsType(txArg{})).Return(failure).Once()
				md.ExpectRollback()
				err = service.UpdateGroceryItem(ctx, id, userID, req)
			case "Remove":
				md.ExpectBegin()
				repo.On("RemoveGroceryItem", ctx, id, userID, mock.IsType(txArg{})).Return(failure).Once()
				md.ExpectRollback()
				err = service.RemoveGroceryItem(ctx, id, userID)
			}
			require.ErrorIs(t, err, apperrors.ErrGroceryItemNotFound)
		})
	}
}
func TestGroceryWrites(t *testing.T) {
	for _, op := range []string{"Update", "Remove"} {
		for _, scenario := range []string{"success", "begin failure", "repository failure", "commit failure"} {
			t.Run(op+"/"+scenario, func(t *testing.T) {
				service, repo, md := newGroceryTestService(t)
				ctx := context.Background()
				id, userID := "grocery-uuid", "user-uuid"
				req := dto.UpdateGroceryRequest{Price: new(int)}
				failure := fmt.Errorf("database %s", scenario)
				if scenario == "begin failure" {
					md.ExpectBegin().WillReturnError(failure)
				} else {
					md.ExpectBegin()
					var repoErr error
					if scenario == "repository failure" {
						repoErr = failure
					}
					if op == "Update" {
						repo.On("Update", ctx, id, userID, req, mock.IsType(txArg{})).Return(repoErr).Once()
					} else {
						repo.On("RemoveGroceryItem", ctx, id, userID, mock.IsType(txArg{})).Return(repoErr).Once()
					}
					switch scenario {
					case "repository failure":
						md.ExpectRollback()
					case "commit failure":
						md.ExpectCommit().WillReturnError(failure)
					default:
						md.ExpectCommit()
					}
				}
				var err error
				if op == "Update" {
					err = service.UpdateGroceryItem(ctx, id, userID, req)
				} else {
					err = service.RemoveGroceryItem(ctx, id, userID)
				}
				if scenario == "success" {
					require.NoError(t, err)
				} else {
					require.ErrorIs(t, err, failure)
				}
			})
		}
	}
}
