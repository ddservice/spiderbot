package database

// DayBucketExpr returns a SQL expression that truncates a timestamp column to
// a YYYY-MM-DD string. SQLite and PostgreSQL use different functions.
func DayBucketExpr(column string) string {
	if isSQLite {
		return "strftime('%Y-%m-%d', " + column + ")"
	}
	return "to_char(" + column + ", 'YYYY-MM-DD')"
}
