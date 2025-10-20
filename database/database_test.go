package database

import (
	"testing"
)

var db *DB = NewDB(true)

func TestNewDBAndClose(t *testing.T) {
	newDB := NewDB(true)
	totalOpenConnection := newDB.conn.Stats().OpenConnections

	if totalOpenConnection != 1 {
		t.Errorf("Total connect should be 1 but is: %d", totalOpenConnection)
	}

	err := newDB.Close()

	if err != nil {
		t.Errorf("Close: %v", err)
	}

	totalOpenConnection = newDB.conn.Stats().OpenConnections

	if totalOpenConnection != 0 {
		t.Errorf("Total connect should be 0 but is: %d", totalOpenConnection)
	}

}
