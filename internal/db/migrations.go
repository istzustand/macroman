package db



func migrateMacros() string {
	return `CREATE IF NOT EXISTS TABLE macros (
	id SERIAL PRIMARY KEY,
`
}

