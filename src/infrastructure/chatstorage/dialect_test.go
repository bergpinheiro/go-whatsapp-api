package chatstorage

import "testing"

func TestBindQueryPostgres(t *testing.T) {
	got := bindQuery("postgres", "SELECT * FROM messages WHERE id = ? AND device_id = ?")
	want := "SELECT * FROM messages WHERE id = $1 AND device_id = $2"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestBindQuerySQLitePassthrough(t *testing.T) {
	q := "SELECT 1 WHERE id = ?"
	if bindQuery("sqlite", q) != q {
		t.Fatal("sqlite should pass query unchanged")
	}
}
