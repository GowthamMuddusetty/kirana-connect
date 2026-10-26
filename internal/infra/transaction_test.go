package infra

import (
	"errors"
	"net/http"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestHandleTransaction(t *testing.T) {
	commitError := errors.New("commit failed")
	rollbackError := errors.New("rollback failed")

	tests := []struct {
		name           string
		actualStatus   int
		expectedStatus int
		setup          func(sqlmock.Sqlmock)
		expectedError  error
	}{
		{
			name:           "commit succeeds",
			actualStatus:   http.StatusOK,
			expectedStatus: http.StatusOK,
			setup: func(mockDB sqlmock.Sqlmock) {
				mockDB.ExpectBegin()
				mockDB.ExpectCommit()
			},
		},
		{
			name:           "rollback succeeds",
			actualStatus:   http.StatusInternalServerError,
			expectedStatus: http.StatusOK,
			setup: func(mockDB sqlmock.Sqlmock) {
				mockDB.ExpectBegin()
				mockDB.ExpectRollback()
			},
		},
		{
			name:           "commit fails",
			actualStatus:   http.StatusOK,
			expectedStatus: http.StatusOK,
			setup: func(mockDB sqlmock.Sqlmock) {
				mockDB.ExpectBegin()
				mockDB.ExpectCommit().WillReturnError(commitError)
			},
			expectedError: commitError,
		},
		{
			name:           "rollback fails",
			actualStatus:   http.StatusInternalServerError,
			expectedStatus: http.StatusOK,
			setup: func(mockDB sqlmock.Sqlmock) {
				mockDB.ExpectBegin()
				mockDB.ExpectRollback().WillReturnError(rollbackError)
			},
			expectedError: rollbackError,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			db, mockDB, err := sqlmock.New()
			require.NoError(t, err)
			defer func() { _ = db.Close() }()

			test.setup(mockDB)
			tx, err := db.Begin()
			require.NoError(t, err)

			err = HandleTransaction(test.actualStatus, test.expectedStatus, tx)
			if test.expectedError != nil {
				require.ErrorIs(t, err, test.expectedError)
			} else {
				require.NoError(t, err)
			}
			require.NoError(t, mockDB.ExpectationsWereMet())
		})
	}
}
