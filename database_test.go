package learngolangdatabase

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestOpenConnectToDatabase(t *testing.T) {
	db, err := sql.Open("mysql", "root:root@tcp(127.0.0.1:3306)/learn_golang_database")
	if err != nil {
		panic(err)
	} 
	defer db.Close()
}
	