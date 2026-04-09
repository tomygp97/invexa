package mysql

import (
	"errors"

	"github.com/go-sql-driver/mysql"
)

func IsDuplicateEntry(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}
