package example

import (
	"context"
	"database/sql"
	driver "database/sql/driver"
	"errors"
	"testing"

	gomock "github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNullGreekGodValue(t *testing.T) {
	// The custom string "20" must reach the driver as the mapped int64.
	value, err := NewNullGreekGodCustom(GreekGodCustomAthena).Value()
	require.NoError(t, err)
	assert.Equal(t, int64(20), value)

	unknown := NullGreekGod{GreekGod: "unknown", Valid: true}
	value, err = unknown.Value()
	assert.ErrorIs(t, err, ErrInvalidGreekGod)
	assert.Nil(t, value)
}

func TestExampleSQLStrIntOnly(t *testing.T) {
	tests := map[string]struct {
		setupMock func(t testing.TB, mocks *MockSQL)
		tester    func(t testing.TB, db *sql.DB)
	}{
		"NonNullable select nil": {
			setupMock: func(t testing.TB, mocks *MockSQL) {
				gomock.InOrder(
					// Select In Work
					mocks.Conn.EXPECT().Prepare("SELECT god FROM job WHERE id = ?").Return(mocks.Stmt, nil),
					mocks.Stmt.EXPECT().NumInput().Return(1),
					mocks.Stmt.EXPECT().Query(gomock.Any()).Return(mocks.Rows, nil),
					mocks.Rows.EXPECT().Columns().Return([]string{`god`}),
					mocks.Rows.EXPECT().Next(gomock.Any()).SetArg(0, []driver.Value{nil}).Return(nil),
					mocks.Rows.EXPECT().Close().Return(nil),
					mocks.Stmt.EXPECT().Close().Return(nil),
				)
			},
			tester: func(t testing.TB, conn *sql.DB) {
				// Get inWork god
				god, err := getGreekGod(t.Context(), conn)
				require.NoError(t, err, "failed getting project god")
				require.Equal(t, GreekGod(""), god)
			},
		},
		"Nullable Select Null": {
			setupMock: func(t testing.TB, mocks *MockSQL) {
				gomock.InOrder(
					// Select In Work
					mocks.Conn.EXPECT().Prepare("SELECT god FROM job WHERE id = ?").Return(mocks.Stmt, nil),
					mocks.Stmt.EXPECT().NumInput().Return(1),
					mocks.Stmt.EXPECT().Query(gomock.Any()).Return(mocks.Rows, nil),
					mocks.Rows.EXPECT().Columns().Return([]string{`god`}),
					mocks.Rows.EXPECT().Next(gomock.Any()).SetArg(0, []driver.Value{nil}).Return(nil),
					mocks.Rows.EXPECT().Close().Return(nil),
					mocks.Stmt.EXPECT().Close().Return(nil),
				)
			},
			tester: func(t testing.TB, conn *sql.DB) {
				// Get inWork god
				god, err := getNullGreekGod(t.Context(), conn)
				require.NoError(t, err, "failed getting project god")
				require.False(t, god.Valid)
			},
		},
		"Select a string": {
			setupMock: func(t testing.TB, mocks *MockSQL) {
				gomock.InOrder(
					// Select In Work
					mocks.Conn.EXPECT().Prepare("SELECT god FROM job WHERE id = ?").Return(mocks.Stmt, nil),
					mocks.Stmt.EXPECT().NumInput().Return(1),
					mocks.Stmt.EXPECT().Query(gomock.Any()).Return(mocks.Rows, nil),
					mocks.Rows.EXPECT().Columns().Return([]string{`god`}),
					mocks.Rows.EXPECT().Next(gomock.Any()).SetArg(0, []driver.Value{GreekGodAthena.String()}).Return(nil),
					mocks.Rows.EXPECT().Close().Return(nil),
					mocks.Stmt.EXPECT().Close().Return(nil),
				)
			},
			tester: func(t testing.TB, conn *sql.DB) {
				// Get inWork god
				god, err := getGreekGod(t.Context(), conn)
				require.NoError(t, err, "failed getting project god")
				require.Equal(t, GreekGodAthena, god)
			},
		},
		"Nullable select an int": {
			setupMock: func(t testing.TB, mocks *MockSQL) {
				gomock.InOrder(
					// Select In Work
					mocks.Conn.EXPECT().Prepare("SELECT god FROM job WHERE id = ?").Return(mocks.Stmt, nil),
					mocks.Stmt.EXPECT().NumInput().Return(1),
					mocks.Stmt.EXPECT().Query(gomock.Any()).Return(mocks.Rows, nil),
					mocks.Rows.EXPECT().Columns().Return([]string{`god`}),
					mocks.Rows.EXPECT().Next(gomock.Any()).SetArg(0, []driver.Value{int(2)}).Return(nil),
					mocks.Rows.EXPECT().Close().Return(nil),
					mocks.Stmt.EXPECT().Close().Return(nil),
				)
			},
			tester: func(t testing.TB, conn *sql.DB) {
				// Get inWork god
				god, err := getNullGreekGod(t.Context(), conn)
				require.NoError(t, err, "failed getting project god")
				require.True(t, god.Valid)
				require.Equal(t, GreekGodApollo, god.GreekGod)
			},
		},
		"Nullable select an int64": {
			setupMock: func(t testing.TB, mocks *MockSQL) {
				gomock.InOrder(
					// Select In Work
					mocks.Conn.EXPECT().Prepare("SELECT god FROM job WHERE id = ?").Return(mocks.Stmt, nil),
					mocks.Stmt.EXPECT().NumInput().Return(1),
					mocks.Stmt.EXPECT().Query(gomock.Any()).Return(mocks.Rows, nil),
					mocks.Rows.EXPECT().Columns().Return([]string{`god`}),
					mocks.Rows.EXPECT().Next(gomock.Any()).SetArg(0, []driver.Value{int64(2)}).Return(nil),
					mocks.Rows.EXPECT().Close().Return(nil),
					mocks.Stmt.EXPECT().Close().Return(nil),
				)
			},
			tester: func(t testing.TB, conn *sql.DB) {
				// Get inWork god
				god, err := getNullGreekGod(t.Context(), conn)
				require.NoError(t, err, "failed getting project god")
				require.True(t, god.Valid)
				require.Equal(t, GreekGodApollo, god.GreekGod)
			},
		},
		"Nullable select an uint": {
			setupMock: func(t testing.TB, mocks *MockSQL) {
				gomock.InOrder(
					// Select In Work
					mocks.Conn.EXPECT().Prepare("SELECT god FROM job WHERE id = ?").Return(mocks.Stmt, nil),
					mocks.Stmt.EXPECT().NumInput().Return(1),
					mocks.Stmt.EXPECT().Query(gomock.Any()).Return(mocks.Rows, nil),
					mocks.Rows.EXPECT().Columns().Return([]string{`god`}),
					mocks.Rows.EXPECT().Next(gomock.Any()).SetArg(0, []driver.Value{uint(2)}).Return(nil),
					mocks.Rows.EXPECT().Close().Return(nil),
					mocks.Stmt.EXPECT().Close().Return(nil),
				)
			},
			tester: func(t testing.TB, conn *sql.DB) {
				// Get inWork god
				god, err := getNullGreekGod(t.Context(), conn)
				require.NoError(t, err, "failed getting project god")
				require.True(t, god.Valid)
				require.Equal(t, GreekGodApollo, god.GreekGod)
			},
		},
		"Nullable select an uint64": {
			setupMock: func(t testing.TB, mocks *MockSQL) {
				gomock.InOrder(
					// Select In Work
					mocks.Conn.EXPECT().Prepare("SELECT god FROM job WHERE id = ?").Return(mocks.Stmt, nil),
					mocks.Stmt.EXPECT().NumInput().Return(1),
					mocks.Stmt.EXPECT().Query(gomock.Any()).Return(mocks.Rows, nil),
					mocks.Rows.EXPECT().Columns().Return([]string{`god`}),
					mocks.Rows.EXPECT().Next(gomock.Any()).SetArg(0, []driver.Value{uint64(2)}).Return(nil),
					mocks.Rows.EXPECT().Close().Return(nil),
					mocks.Stmt.EXPECT().Close().Return(nil),
				)
			},
			tester: func(t testing.TB, conn *sql.DB) {
				// Get inWork god
				god, err := getNullGreekGod(t.Context(), conn)
				require.NoError(t, err, "failed getting project god")
				require.True(t, god.Valid)
				require.Equal(t, GreekGodApollo, god.GreekGod)
			},
		},
		"Nullable select an *uint64": {
			setupMock: func(t testing.TB, mocks *MockSQL) {
				val := uint64(2)
				gomock.InOrder(
					// Select In Work
					mocks.Conn.EXPECT().Prepare("SELECT god FROM job WHERE id = ?").Return(mocks.Stmt, nil),
					mocks.Stmt.EXPECT().NumInput().Return(1),
					mocks.Stmt.EXPECT().Query(gomock.Any()).Return(mocks.Rows, nil),
					mocks.Rows.EXPECT().Columns().Return([]string{`god`}),
					mocks.Rows.EXPECT().Next(gomock.Any()).SetArg(0, []driver.Value{&val}).Return(nil),
					mocks.Rows.EXPECT().Close().Return(nil),
					mocks.Stmt.EXPECT().Close().Return(nil),
				)
			},
			tester: func(t testing.TB, conn *sql.DB) {
				// Get inWork god
				god, err := getNullGreekGod(t.Context(), conn)
				require.NoError(t, err, "failed getting project god")
				require.True(t, god.Valid)
				require.Equal(t, GreekGodApollo, god.GreekGod)
			},
		},
		"Nullable select an *int64": {
			setupMock: func(t testing.TB, mocks *MockSQL) {
				val := int64(2)
				gomock.InOrder(
					// Select In Work
					mocks.Conn.EXPECT().Prepare("SELECT god FROM job WHERE id = ?").Return(mocks.Stmt, nil),
					mocks.Stmt.EXPECT().NumInput().Return(1),
					mocks.Stmt.EXPECT().Query(gomock.Any()).Return(mocks.Rows, nil),
					mocks.Rows.EXPECT().Columns().Return([]string{`god`}),
					mocks.Rows.EXPECT().Next(gomock.Any()).SetArg(0, []driver.Value{&val}).Return(nil),
					mocks.Rows.EXPECT().Close().Return(nil),
					mocks.Stmt.EXPECT().Close().Return(nil),
				)
			},
			tester: func(t testing.TB, conn *sql.DB) {
				// Get inWork god
				god, err := getNullGreekGod(t.Context(), conn)
				require.NoError(t, err, "failed getting project god")
				require.True(t, god.Valid)
				require.Equal(t, GreekGodApollo, god.GreekGod)
			},
		},
		"Nullable select an *uint": {
			setupMock: func(t testing.TB, mocks *MockSQL) {
				val := uint(2)
				gomock.InOrder(
					// Select In Work
					mocks.Conn.EXPECT().Prepare("SELECT god FROM job WHERE id = ?").Return(mocks.Stmt, nil),
					mocks.Stmt.EXPECT().NumInput().Return(1),
					mocks.Stmt.EXPECT().Query(gomock.Any()).Return(mocks.Rows, nil),
					mocks.Rows.EXPECT().Columns().Return([]string{`god`}),
					mocks.Rows.EXPECT().Next(gomock.Any()).SetArg(0, []driver.Value{&val}).Return(nil),
					mocks.Rows.EXPECT().Close().Return(nil),
					mocks.Stmt.EXPECT().Close().Return(nil),
				)
			},
			tester: func(t testing.TB, conn *sql.DB) {
				// Get inWork god
				god, err := getNullGreekGod(t.Context(), conn)
				require.NoError(t, err, "failed getting project god")
				require.True(t, god.Valid)
				require.Equal(t, GreekGodApollo, god.GreekGod)
			},
		},
		"standard update": {
			setupMock: func(t testing.TB, mocks *MockSQL) {
				gomock.InOrder(
					// Update value
					mocks.Conn.EXPECT().Prepare("Update job SET god = ? WHERE id = ?").Return(mocks.Stmt, nil),
					mocks.Stmt.EXPECT().NumInput().Return(2),
					mocks.Stmt.EXPECT().Exec(MatchesValues(sqlIntGreekGodValue[GreekGodAres], hardcodedProjectID)).Return(mocks.Result, nil),
					mocks.Stmt.EXPECT().Close().Return(nil),
				)
			},
			tester: func(t testing.TB, conn *sql.DB) {
				// Get inWork god
				err := setGreekGod(t.Context(), conn, GreekGodAres)
				require.NoError(t, err, "failed updating project god")
			},
		},
		"nullable update": {
			setupMock: func(t testing.TB, mocks *MockSQL) {
				gomock.InOrder(
					// Update value
					mocks.Conn.EXPECT().Prepare("Update job SET god = ? WHERE id = ?").Return(mocks.Stmt, nil),
					mocks.Stmt.EXPECT().NumInput().Return(2),
					mocks.Stmt.EXPECT().Exec(MatchesValues(int64(21), hardcodedProjectID)).Return(mocks.Result, nil),
					mocks.Stmt.EXPECT().Close().Return(nil),
				)
			},
			tester: func(t testing.TB, conn *sql.DB) {
				// Get inWork god
				err := setGreekGod(t.Context(), conn, NewNullGreekGod(GreekGodAres))
				require.NoError(t, err, "failed updating project god")
			},
		},
		"nullable invalid update": {
			setupMock: func(t testing.TB, mocks *MockSQL) {
				gomock.InOrder(
					// Update value
					mocks.Conn.EXPECT().Prepare("Update job SET god = ? WHERE id = ?").Return(mocks.Stmt, nil),
					mocks.Stmt.EXPECT().NumInput().Return(2),
					mocks.Stmt.EXPECT().Exec(MatchesValues(nil, hardcodedProjectID)).Return(mocks.Result, nil),
					mocks.Stmt.EXPECT().Close().Return(nil),
				)
			},
			tester: func(t testing.TB, conn *sql.DB) {
				// Get inWork god
				err := setGreekGod(t.Context(), conn, NullGreekGod{})
				require.NoError(t, err, "failed updating project god")
			},
		},
	}

	driverctrl := gomock.NewController(t)
	driver := NewMockDriver(driverctrl)
	defer func() {
		driverctrl.Finish()
	}()

	driverName := registerMockDriver(t, driver)
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			require.NotNil(t, tc.setupMock)
			require.NotNil(t, tc.tester)

			mocks, finish := WithMockSQL(t)
			defer finish()

			driver.EXPECT().Open(dataSourceName).Return(mocks.Conn, nil)

			conn, err := sql.Open(driverName, dataSourceName)
			require.NoError(t, err, "failed opening mock db")

			tc.setupMock(t, mocks)

			tc.tester(t, conn)
		})
	}
}

func getGreekGod(ctx context.Context, db *sql.DB) (state GreekGod, err error) {
	err = db.QueryRowContext(ctx, `SELECT god FROM job WHERE id = ?`, hardcodedProjectID).Scan(&state)
	return
}

func getNullGreekGod(ctx context.Context, db *sql.DB) (state NullGreekGod, err error) {
	err = db.QueryRowContext(ctx, `SELECT god FROM job WHERE id = ?`, hardcodedProjectID).Scan(&state)
	return
}

func setGreekGod(ctx context.Context, db *sql.DB, state any) error {
	_, err := db.ExecContext(ctx, `Update job SET god = ? WHERE id = ?`, state, hardcodedProjectID)
	return err
}

func TestSQLStrIntExtras(t *testing.T) {
	assert.Equal(t, sqlIntGreekGodMap[20], GreekGod("athena"), "String value is not correct")

	_, err := ParseGreekGod(`NotAStatus`)
	assert.Error(t, err, "Should have had an error parsing a non god")
	assert.True(t, errors.Is(err, ErrInvalidGreekGod))

	var (
		intVal          = 20
		strVal          = "athena"
		enumVal         = GreekGodAthena
		nullInt         *int
		nullInt64       *int64
		nullUint        *uint
		nullUint64      *uint64
		nullString      *string
		nullGreekGod    *GreekGod
		customStrVal    = "20"
		customEnumVal   = GreekGodCustomAthena
		nullCustomGreek *GreekGodCustom
	)

	tests := map[string]struct {
		input  any
		result NullGreekGod
	}{
		"nil": {},
		"val": {
			input:  GreekGodApollo,
			result: NullGreekGod{GreekGod: GreekGodApollo, Valid: true},
		},
		"ptr": {
			input:  &enumVal,
			result: NullGreekGod{GreekGod: GreekGodAthena, Valid: true},
		},
		"string": {
			input:  strVal,
			result: NullGreekGod{GreekGod: GreekGodAthena, Valid: true},
		},
		"*string": {
			input:  &strVal,
			result: NullGreekGod{GreekGod: GreekGodAthena, Valid: true},
		},
		"invalid string": {
			input: "random value",
		},
		"[]byte": {
			input:  []byte(GreekGodApollo.String()),
			result: NullGreekGod{GreekGod: GreekGodApollo, Valid: true},
		},
		"int": {
			input:  intVal,
			result: NullGreekGod{GreekGod: GreekGodAthena, Valid: true},
		},
		"*int": {
			input:  &intVal,
			result: NullGreekGod{GreekGod: GreekGodAthena, Valid: true},
		},
		"invalid int": {
			input: 3,
		},
		"nullInt": {
			input: nullInt,
		},
		"nullInt64": {
			input: nullInt64,
		},
		"nullUint": {
			input: nullUint,
		},
		"nullUint64": {
			input: nullUint64,
		},
		"nullString": {
			input: nullString,
		},
		"nullGreekGod": {
			input: nullGreekGod,
		},
		"int as []byte": { // --sqlnullint reads a numeric []byte as the int value.
			input:  []byte("20"),
			result: NullGreekGod{GreekGod: GreekGodAthena, Valid: true},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			god := NewNullGreekGod(tc.input)
			assert.Equal(t, tc.result, god)
		})
	}

	customTests := map[string]struct {
		input  any
		result NullGreekGodCustom
	}{
		"nil": {},
		"ptr": {
			input:  &customEnumVal,
			result: NullGreekGodCustom{GreekGodCustom: GreekGodCustomAthena, Valid: true},
		},
		"string": {
			input:  customStrVal,
			result: NullGreekGodCustom{GreekGodCustom: GreekGodCustomAthena, Valid: true},
		},
		"int": {
			input:  intVal,
			result: NullGreekGodCustom{GreekGodCustom: GreekGodCustomAthena, Valid: true},
		},
		"[]byte": {
			input:  []byte(GreekGodCustomApollo.String()),
			result: NullGreekGodCustom{GreekGodCustom: GreekGodCustomApollo, Valid: true},
		},
		"invalid string": {
			input: "athena",
		},
		"nullGreekGodCustom": {
			input: nullCustomGreek,
		},
	}

	for name, tc := range customTests {
		t.Run("custom "+name, func(t *testing.T) {
			god := NewNullGreekGodCustom(tc.input)
			assert.Equal(t, tc.result, god)
		})
	}
}
