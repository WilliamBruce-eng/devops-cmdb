package jdbc

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"cmdb/api/governance/jobrunner/collect/config"

	_ "github.com/go-sql-driver/mysql" // register the MySQL driver
	_ "github.com/godror/godror"       // register the Oracle driver
	_ "github.com/lib/pq"              // register the PostgreSQL driver
	// _ "github.com/denisenkom/go-mssqldb" // register the MS-SQL driver
	// _ "github.com/kshvakov/clickhouse"   // register the ClickHouse driver
)

// Query wraps a sql.Stmt and all the metrics populated from it. It helps extract keys and values from result rows.
type Query struct {
	query string
	conn  *sql.DB
	stmt  *sql.Stmt
}

// Collect is takes a context to run in and a database to run on.
func Collect(cfg *config.Collector, args map[string]string, ip string, port int, dbname string,
	account config.Account, kv map[string]config.FieldConfig, dm map[string]interface{}) (interface{}, error) {
	ctx := context.Background()
	conn, err := openDB(ctx, cfg.Driver, ip, port, dbname, account)
	if err != nil {
		return nil, errors.New(fmt.Sprintf("创建数据库连接失败(%s:%d/%s)：%s", ip, port, dbname, err.Error()))
	}
	defer conn.Close()

	// SQL参数替换
	content := cfg.Config.Content
	for k, v := range args {
		content = strings.ReplaceAll(content, fmt.Sprintf("${%s}", k), v)
	}

	// 去掉sql末尾的分号（oci8不支持分号）：先删除前后空格
	content = strings.Trim(content, " ")
	var q = &Query{
		query: strings.TrimRight(content, ";"), // 删除右端分号(若有)
		conn:  conn,
	}

	rows, err := q.run(ctx)
	if err != nil {
		return nil, errors.New(fmt.Sprintf("执行SQL出错：(%s:%d/%s)：%s", ip, port, dbname, err.Error()))
	}
	defer rows.Close()

	if cfg.Output.Type == "array" { // 数组
		var rss = make([]map[string]interface{}, 0)
		for rows.Next() {
			row, err := q.scanRow(rows)
			if err == nil {
				if kv == nil {
					rss = append(rss, row)
				} else {
					var rs = make(map[string]interface{})

					for k, v := range kv {
						// 默认值赋值
						for defK, defV := range dm {
							if k == defK {
								rs[k] = defV
							}
						}
						// 采集值处理
						config.ValueFormatter(row, k, v, rs)
					}

					rss = append(rss, rs)
				}
			}
		}

		return rss, nil

	} else { // 对象
		var rs = make(map[string]interface{})
		// 获取一行数据
		rows.Next()
		row, err := q.scanRow(rows)
		if err == nil {
			if kv == nil {
				rs = row
			} else {
				for k, v := range kv {
					// 默认值赋值
					for defK, defV := range dm {
						if k == defK {
							rs[k] = defV
						}
					}
					// 采集值处理
					config.ValueFormatter(row, k, v, rs)
				}
			}
		}

		return rs, err
	}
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
func openDB(ctx context.Context, driver, ip string, port int, dbname string, account config.Account) (*sql.DB, error) {
	// Adjust DSN, where necessary.
	var dsn string
	switch driver {
	case "oci8":
		dsn = fmt.Sprintf("%s/%s@%s:%d/%s", account.Username, account.Password, ip, port, dbname)
	case "mysql":
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", account.Username, account.Password, ip, port, dbname)
	case "postgres":
		dsn = fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable", account.Username, account.Password, ip, port, dbname)
	default:
		return nil, errors.New("Database driver must be 'oci8(Oracle)', 'mysql(MySQL)', 'postgres(PostgreSQL)'")
	}

	// Open the DB handle in a separate goroutine so we can terminate early if the context closes.
	var (
		conn *sql.DB
		err  error
		ch   = make(chan error)
	)
	go func() {
		if driver == "oci8" {
			driver = "godror"
		}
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
