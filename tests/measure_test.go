package dataimport_test

import (
	"fmt"
	"testing"
	"webtyp.com/dataimport"
	"webtyp.com/orm"
	"webtyp.com/storage/conformance"
)

// Rows inserted by one step are uncommitted, so the database sees the table as empty until it measures
// it. The next step must find the table already measured (SQLite keeps the measurement in sqlite_stat1).
func TestEachStepEndsWithTablesMeasuredForFastQueries(t *testing.T) {
	db := setupDB(t)
	var measuredWhenSecondStepStarts int
	plan := dataimport.Plan[*orm.DB]{
		Tables: []dataimport.SourceTable{{Name: "legacy_widget", IDColumn: "id"}},
		Build:  func(tx *orm.DB) (*orm.DB, error) { return tx, nil },
		Steps: []dataimport.Step[*orm.DB]{
			{
				Name: "fill",
				Run: func(s dataimport.Session[*orm.DB]) error {
					for i := 0; i < 2000; i++ {
						w := &conformance.Widget{Id: fmt.Sprintf("w%d", i), Name: "n"}
						if err := s.Modules.Create(w); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "read",
				After: []string{"fill"},
				Run: func(s dataimport.Session[*orm.DB]) error {
					return s.Modules.RawConn().QueryRow("SELECT COUNT(*) FROM sqlite_stat1").Scan(&measuredWhenSecondStepStarts)
				},
			},
		},
	}
	// Rehearse: the whole import rolls back, so the schema stays untouched.
	if _, err := dataimport.Run(db, &memSnapshot{}, nil, plan, []string{"read"}, dataimport.Rehearse); err != nil {
		t.Fatal(err)
	}
	if measuredWhenSecondStepStarts == 0 {
		t.Fatal("the tables were not measured when the first step ended: the next step would search with the plan of an empty table")
	}
}
