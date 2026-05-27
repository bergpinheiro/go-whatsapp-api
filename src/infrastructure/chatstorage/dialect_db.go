package chatstorage

import "database/sql"

type dialectDB struct {
	underlying *sql.DB
	dialect    string
}

func newDialectDB(db *sql.DB, dialect string) *dialectDB {
	if dialect == "" {
		dialect = "sqlite"
	}
	return &dialectDB{underlying: db, dialect: dialect}
}

func (d *dialectDB) Exec(query string, args ...any) (sql.Result, error) {
	return d.underlying.Exec(bindQuery(d.dialect, query), args...)
}

func (d *dialectDB) Query(query string, args ...any) (*sql.Rows, error) {
	return d.underlying.Query(bindQuery(d.dialect, query), args...)
}

func (d *dialectDB) QueryRow(query string, args ...any) *sql.Row {
	return d.underlying.QueryRow(bindQuery(d.dialect, query), args...)
}

func (d *dialectDB) Begin() (*dialectTx, error) {
	tx, err := d.underlying.Begin()
	if err != nil {
		return nil, err
	}
	return &dialectTx{tx: tx, dialect: d.dialect}, nil
}

type dialectTx struct {
	tx      *sql.Tx
	dialect string
}

func (t *dialectTx) Exec(query string, args ...any) (sql.Result, error) {
	return t.tx.Exec(bindQuery(t.dialect, query), args...)
}

func (t *dialectTx) Prepare(query string) (*sql.Stmt, error) {
	return t.tx.Prepare(bindQuery(t.dialect, query))
}

func (t *dialectTx) Query(query string, args ...any) (*sql.Rows, error) {
	return t.tx.Query(bindQuery(t.dialect, query), args...)
}

func (t *dialectTx) Commit() error {
	return t.tx.Commit()
}

func (t *dialectTx) Rollback() error {
	return t.tx.Rollback()
}
