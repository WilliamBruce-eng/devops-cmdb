package vault

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql" // register the MySQL driver
	_ "github.com/godror/godror"       // register the Oracle driver
	_ "github.com/lib/pq"              // register the PostgreSQL driver
	// _ "github.com/denisenkom/go-mssqldb" // register the MS-SQL driver
	// _ "github.com/kshvakov/clickhouse"   // register the ClickHouse driver
)

// 当前用户
func getCurrentUser(c *gin.Context) string {
	return fmt.Sprintf("%s(%s)", c.GetString("username"), c.GetString("nickname"))
}

// DbAccount
type DbAccount struct {
	Type     string `json:"type" binding:"required"`     // 数据库类型
	DbName   string `json:"db_name" binding:"required"`  // 数据库名称
	Host     string `json:"host" binding:"required"`     // 数据库地址
	Port     int    `json:"port" binding:"required"`     // 数据库端口
	Username string `json:"username" binding:"required"` // 用户名
	Password string `json:"password" binding:"required"` // 密码
}

// Query wraps a sql.Stmt and all the metrics populated from it. It helps extract keys and values from result rows.
type Query struct {
	query string
	conn  *sql.DB
	stmt  *sql.Stmt
}

// Connect is takes a context to run in and a database to run on.
func (dac *DbAccount) Connect() (interface{}, error) {
	ctx := context.Background()
	conn, err := openDB(ctx, dac)
	if err != nil {
		return nil, errors.New(fmt.Sprintf("创建数据库连接失败(%s:%d/%s)：%s", dac.Host, dac.Port, dac.DbName, err.Error()))
	}
	defer conn.Close()

	var q = &Query{
		query: "SELECT 1",
		conn:  conn,
	}

	rows, err := q.run(ctx)
	if err != nil {
		return nil, errors.New(fmt.Sprintf("执行SQL出错：(%s:%d/%s)：%s", dac.Host, dac.Port, dac.DbName, err.Error()))
	}
	defer rows.Close()

	// 获取一行数据
	rows.Next()
	row, err := q.scanRow(rows)

	return row, err
}

// run executes the query on the provided database, in the provided context.
func (q *Query) run(ctx context.Context) (*sql.Rows, error) {
	if q.stmt == nil {
		stmt, err := q.conn.PrepareContext(ctx, q.query)
		if err != nil {
			return nil, errors.New("Prepare query failed: " + err.Error())
		}
		q.stmt = stmt
	}
	rows, err := q.stmt.QueryContext(ctx)

	return rows, err
}

func (q *Query) scanRow(rows *sql.Rows) (map[string]interface{}, error) {
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	var values = make([]interface{}, len(columns))
	var desc = make([]interface{}, len(columns))
	for i := range values {
		desc[i] = &values[i]
	}
	if err = rows.Scan(desc...); err != nil {
		return nil, err
	}

	var result = make(map[string]interface{})
	for i, v := range columns {
		if value, ok := values[i].([]byte); ok {
			result[v] = string(value)
		} else {
			result[v] = values[i]
		}
	}

	return result, nil
}

// openConnection extracts the driver name from the DSN (expected as the URI scheme), adjusts it where necessary (e.g.
// some driver supported DSN formats don't include a scheme), opens a DB handle ensuring early termination if the
// context is closed (this is actually prevented by `database/sql` implementation), sets connection limits and returns
// the handle.
//
// Below is the list of supported databases (with built in drivers) and their DSN formats. Unfortunately there is no
// dynamic way of loading a third party driver library (as e.g. with Java classpaths), so any driver additions require
// a binary rebuild.
//
// MySQL
//
// Using the https://github.com/go-sql-driver/mysql driver, DSN format (passed to the driver stripped of the `mysql://`
// prefix):
//   mysql://username:password@protocol(host:port)/dbname?param=value
//
// PostgreSQL
//
// Using the https://godoc.org/github.com/lib/pq driver, DSN format (passed through to the driver unchanged):
//   postgres://username:password@host:port/dbname?param=value
//
// MS SQL Server
//
// Using the https://github.com/denisenkom/go-mssqldb driver, DSN format (passed through to the driver unchanged):
//   sqlserver://username:password@host:port/instance?param=value
//
// Clickhouse
//
// Using the https://github.com/kshvakov/clickhouse driver, DSN format (passed to the driver with the`clickhouse://`
// prefix replaced with `tcp://`):
//   clickhouse://host:port?username=username&password=password&database=dbname&param=value
func openDB(ctx context.Context, dac *DbAccount) (*sql.DB, error) {
	// Adjust DSN, where necessary.
	var driver string
	var dsn string
	switch strings.ToLower(dac.Type) {
	case "mysql":
		driver = "mysql"
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", dac.Username, dac.Password, dac.Host, dac.Port, dac.DbName)
	case "postgresql":
		driver = "postgres"
		dsn = fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable", dac.Username, dac.Password, dac.Host, dac.Port, dac.DbName)
	case "oracle":
		driver = "godror"
		dsn = fmt.Sprintf("%s/%s@%s:%d/%s", dac.Username, dac.Password, dac.Host, dac.Port, dac.DbName)
	default:
		return nil, errors.New("Database type must be postgresql, mysql, oracle")
	}

	// Open the DB handle in a separate goroutine so we can terminate early if the context closes.
	var (
		conn *sql.DB
		err  error
		ch   = make(chan error)
	)
	go func() {
		conn, err = sql.Open(driver, dsn)
		close(ch)
	}()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-ch:
		if err != nil {
			return nil, err
		}
	}

	return conn, nil
}
