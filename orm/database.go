package orm

import (
	"fmt"
	"strings"

	"Micro/plugin/logger"
	"cmdb/model"
	"cmdb/model/governance"
	"cmdb/model/resource"

	"github.com/codegangsta/cli"
	"github.com/gin-gonic/gin"
	"github.com/jinzhu/gorm"
	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
)

var (
	DB *gorm.DB
	// 需要建表的model（会自动创建触发器记录操作历史）
	ModelWithHistory = []interface{}{
		&model.NetCidr{}, &model.NetSubnet{},
		&model.Config{}, &model.Dict{}, &model.Account{}, &model.Validator{}, &resource.Public{},
		&resource.Model{}, &resource.ModelConfig{}, &resource.ModelRelation{}, &resource.Instance{}, &resource.InstanceRelation{},
		&resource.TreeLevel{}, &governance.Collector{}, &governance.CollectStrategy{},
		&governance.CollectSetting{}, &governance.QualitySetting{}, &governance.ScanTask{}, &governance.ImportResult{},
		&model.BillTree{}, &model.BillRule{}, &model.Acm{}, &model.WebBuild{}, &model.VaultPolicy{}, &model.VaultCustomerAccount{},
		&model.VaultDatabaseConnection{}, &model.VaultDatabaseRole{}, &model.VaultDatabaseAccount{},
	}
	// 需要建表的model（不需记录操作历史）
	ModelNoHistory = []interface{}{
		&model.History{}, &governance.CollectTask{}, &governance.CollectResult{}, &governance.CollectMediate{},
		&governance.CompareInstanceResult{}, &governance.CompareRelationResult{}, &governance.CompareHistory{},
		&governance.QualityResult{}, &governance.ScanResult{}, &model.NetIp{}, &model.NetIpUsage{},
		&model.BillProduct{}, &model.BillInstance{}, &model.BillUnit{}, &model.BillSetting{},
		&model.BillUnitMonth{}, &model.BillUnitDay{}, &model.JmsSync{},
		&model.VaultPersonalSecret{}, &model.VaultCustomerToken{},
	}
)

// setupDatabase initialize the database tables.
func setupDatabase(db *gorm.DB) {
	db.Exec("CREATE extension IF NOT EXISTS hstore")
	db.AutoMigrate(ModelNoHistory...)
	db.AutoMigrate(ModelWithHistory...)
}

// cleanDatabase tear downs the database tables.
func cleanDatabase(db *gorm.DB) {
	db.DropTableIfExists(ModelNoHistory...)
	db.DropTableIfExists(ModelWithHistory...)
}

// setupTrigger initialize the trigger of record change to the database tables.
func setupTrigger(db *gorm.DB) {
	// 创建记录操作历史的触发器func_trace_dml
	var sql = `
CREATE OR REPLACE FUNCTION func_trace_dml()
  RETURNS trigger
  LANGUAGE plpgsql
  STRICT
AS $function$
DECLARE
v_tg_op text;
v_new_rec hstore;
v_old_rec hstore;
v_operated_by text;
v_request_id text;
v_client_addr inet := inet_client_addr();
v_client_port int := inet_client_port();
BEGIN
  CASE TG_OP
  WHEN 'DELETE' THEN
    v_old_rec := hstore(OLD.*);
    v_operated_by := OLD.deleted_by;
    v_request_id := OLD.request_id;
    INSERT INTO cmdb_histories(table_name, operate, old, operated_by, client_addr, client_port, request_id)
      VALUES(TG_TABLE_NAME, TG_OP, v_old_rec, v_operated_by, v_client_addr, v_client_port, v_request_id);
  WHEN 'INSERT' THEN
    v_new_rec := hstore(NEW.*);
    v_operated_by := NEW.created_by;
    v_request_id := NEW.request_id;
    INSERT INTO cmdb_histories(table_name, operate, new, operated_by, client_addr, client_port, request_id)
      VALUES(TG_TABLE_NAME, TG_OP, v_new_rec, v_operated_by, v_client_addr, v_client_port, v_request_id);
  WHEN 'UPDATE' THEN
    IF (NEW.updated_at = OLD.updated_at) THEN
      RETURN NULL;
    END IF;
    v_old_rec := hstore(OLD.*);
    v_new_rec := hstore(NEW.*);
    v_operated_by := NEW.updated_by;
    v_request_id := NEW.request_id;
    INSERT INTO cmdb_histories(table_name, operate, old, new, operated_by, client_addr, client_port, request_id)
      VALUES(TG_TABLE_NAME, TG_OP, v_old_rec, v_new_rec, v_operated_by, v_client_addr, v_client_port, v_request_id);
  ELSE
    RETURN NULL;
  END CASE;
  RETURN NULL;
END;
$function$;
`
	db.Exec(sql)
	// 给需要记录操作历史的表创建触发器
	for _, value := range ModelWithHistory {
		tableName := db.NewScope(value).TableName()
		db.Exec(fmt.Sprintf("DROP TRIGGER IF EXISTS tri_dml_history ON %s", tableName))
		db.Exec(fmt.Sprintf("CREATE TRIGGER tri_dml_history AFTER DELETE or INSERT or UPDATE ON %s FOR EACH ROW EXECUTE PROCEDURE func_trace_dml()", tableName))
	}
}

// resetDatabase resets the database tables.
func resetDatabase(db *gorm.DB) {
	// cleanDatabase(db)
	setupDatabase(db)
	setupTrigger(db)
}

// open a new database connection and returns a store.
func open(driver, config string, serviceName string) (db *gorm.DB) {
	db, err := gorm.Open(driver, config)
	if err != nil {
		logger.Fatalf("Database connection failed.", logrus.Fields{
			"err": err,
		})
		panic(err)
	}
	db.DB().SetMaxIdleConns(10)
	db.DB().SetMaxOpenConns(50)

	// 设置默认表名前缀
	gorm.DefaultTableNameHandler = func(db *gorm.DB, defaultTableName string) string {
		/* if defaultTableName == "errors" {
			return "zeus_" + defaultTableName
		} */
		return strings.ToLower(serviceName) + "_" + defaultTableName
	}

	resetDatabase(db)
	return
}

// Database is a middleware function that initializes the datastore and attaches to
// the context of every request context.
func Database(cli *cli.Context) gin.HandlerFunc {
	DB = open(
		cli.String("database-driver"),
		fmt.Sprintf("host=%s port=%s user=%s dbname=%s sslmode=%s password=%s",
			cli.String("database-host"),
			cli.String("database-port"),
			cli.String("database-user"),
			cli.String("database-name"),
			cli.String("database-sslmode"),
			cli.String("database-password")),
		cli.String("name"),
	)
	return func(c *gin.Context) {
		c.Next()
	}
}
