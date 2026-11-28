package usecases

import (
	"database/sql"
	"testing"
	"time"

	"github.com/duckdb/duckdb-go/v2"
	"github.com/stretchr/testify/require"
)

func TestDecisionOutcomePerDayColumnsCountsEachDecisionOnItsLocalDay(t *testing.T) {
	connector, err := duckdb.NewConnector("", nil)
	require.NoError(t, err)
	db := sql.OpenDB(connector)
	defer db.Close()

	_, err = db.Exec(`create table decisions as select * from (values
		(timestamptz '2026-03-10 03:00:00+00', 'approve'),
		(timestamptz '2026-03-10 07:00:00+00', 'decline')) t(created_at, outcome)`)
	require.NoError(t, err)

	for _, tc := range []struct {
		zone string
		days map[string]string
	}{
		// West of UTC: a negative offset, which DuckDB must still read.
		{zone: "America/Chicago", days: map[string]string{"approve": "2026-03-09", "decline": "2026-03-10"}},
		{zone: "UTC", days: map[string]string{"approve": "2026-03-10", "decline": "2026-03-10"}},
		{zone: "Asia/Tokyo", days: map[string]string{"approve": "2026-03-10", "decline": "2026-03-10"}},
	} {
		t.Run(tc.zone, func(t *testing.T) {
			location, err := time.LoadLocation(tc.zone)
			require.NoError(t, err)
			_, offset := time.Date(2026, 3, 10, 12, 0, 0, 0, location).Zone()

			rows, err := db.Query("select date::varchar, outcome from (select " +
				decisionOutcomePerDayColumns(offset) + " from decisions group by date, outcome)")
			require.NoError(t, err)
			defer rows.Close()

			days := map[string]string{}
			for rows.Next() {
				var day, outcome string
				require.NoError(t, rows.Scan(&day, &outcome))
				days[outcome] = day
			}
			require.NoError(t, rows.Err())
			require.Equal(t, tc.days, days)
		})
	}
}
