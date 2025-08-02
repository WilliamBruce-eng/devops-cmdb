package governance

import (
	"encoding/json"
	"time"

	"Micro/model"

	"github.com/go-playground/validator"
)

// 采集器
type Collector struct {
	ID          int             `json:"id" gorm:"primary_key;not null"`
	Name        string          `json:"name" gorm:"type:varchar(50);not null;default:'';unique" binding:"required"` // 名称
	Description string          `json:"description" gorm:"type:varchar(500);not null;default:''"`                   // 描述
	Way         json.RawMessage `json:"way" gorm:"type:jsonb;not null;default:'[]'" binding:"required"`             // 采集方式：inbuilt、command、script、jdbc、snmp
	Config      json.RawMessage `json:"config" gorm:"type:jsonb;not null;default:'{}'"`                             // 采集配置
	Input       json.RawMessage `json:"input" gorm:"type:jsonb;not null;default:'{}'"`                              // 采集器输入参数
	Output      json.RawMessage `json:"output" gorm:"type:jsonb;not null;default:'{}'"`                             // 输出格式
	Fields      json.RawMessage `json:"fields" gorm:"type:jsonb;not null;default:'[]'" binding:"required"`          // 字段说明
	Value       json.RawMessage `json:"value" gorm:"type:jsonb;not null;default:'{}'"`                              // 示例数据

	model.BaseModel
}

// 采集策略
type CollectStrategy struct {
	ID      int    `json:"id" gorm:"primary_key;not null"`
	ModelId int    `json:"model_id" gorm:"type:integer;not null;default:0" binding:"required"`   // 资源模型ID
	EntryId int    `json:"entry_id" gorm:"type:integer;not null;default:0"`                      // 定时任务ID
	Cron    string `json:"cron" gorm:"type:varchar(500);not null;default:''" binding:"required"` // 采集周期
	Enable  bool   `json:"enable" gorm:"type:boolean;not null;default:true"`                     // 启用停用

	model.BaseModel
}

// 采集设置
type CollectSetting struct {
	ID        int       `json:"id" gorm:"primary_key;not null"`
	Retention int       `json:"retention" gorm:"type:integer;not null;default:30" binding:"required"`                         // 保留时间（单位：day）
	CleanTime time.Time `json:"clean_time" gorm:"type:timestamp without time zone;not null;default:now()" binding:"required"` // 数据清理时间

	model.BaseModel
}

// 采集任务
type CollectTask struct {
	ID            int       `json:"id" gorm:"primary_key;not null"`
	Type          string    `json:"type" gorm:"type:varchar(10);not null;default:'cron'"`                      // 任务类型：cron定时任务、manual手动执行
	StrategyId    int       `json:"strategy_id" gorm:"type:integer;not null;default:0"`                        // 采集策略ID
	EntryId       int       `json:"entry_id" gorm:"type:integer;not null;default:0"`                           // 定时任务EntryId
	CollectorId   int       `json:"collector_id" gorm:"type:integer;not null;default:0"`                       // 采集器ID
	CollectorName string    `json:"collector_name" gorm:"type:varchar(100);not null;default:''"`               // 采集器名称
	ModelId       int       `json:"model_id" gorm:"type:integer;not null;default:0"`                           // 资源模型ID
	ModelName     string    `json:"model_name" gorm:"type:varchar(20);not null;default:''"`                    // 采集对象（资源模型名称）
	Total         int       `json:"total" gorm:"type:integer;not null;default:0"`                              // 总数
	Succeeded     int       `json:"succeeded" gorm:"type:integer;not null;default:0"`                          // 成功数
	Failed        int       `json:"failed" gorm:"type:integer;not null;default:0"`                             // 失败数
	StartedAt     time.Time `json:"started_at" gorm:"type:timestamp without time zone;not null;default:now()"` // 采集时间
	Duration      int       `json:"duration" gorm:"type:integer;not null;default:0"`                           // 采集时长
	State         string    `json:"state" gorm:"type:varchar(20);not null;default:'collecting'"`               // 状态：collecting(采集中),finished(完成),abnormal(异常),compared(已比对)
	CreatedBy     string    `json:"created_by" gorm:"type:varchar(50);not null;default:'cron'"`                // 任务发起人
}

// 采集结果
type CollectResult struct {
	ID                 int             `json:"id" gorm:"primary_key;not null"`
	TaskId             int             `json:"task_id" gorm:"type:integer;not null;default:0"`                            // 任务ID
	CollectorId        int             `json:"collector_id" gorm:"type:integer;not null;default:0"`                       // 采集器ID
	ModelId            int             `json:"model_id" gorm:"type:integer;not null;default:0"`                           // 资源模型ID
	InstanceId         int             `json:"instance_id" gorm:"type:integer;not null;default:0"`                        // 实例ID
	RelationModelId    int             `json:"relation_model_id" gorm:"type:integer;not null;default:0"`                  // 关联资源模型ID
	RelationInstanceId int             `json:"relation_instance_id" gorm:"type:integer;not null;default:0"`               // 关联实例ID
	Objective          json.RawMessage `json:"objective" gorm:"type:jsonb;not null;default:'{}'"`                         // 采集目标
	Type               string          `json:"type" gorm:"type:varchar(10);not null;default:'object'"`                    // 数据格式：object、array
	Data               json.RawMessage `json:"data" gorm:"type:jsonb;not null;default:'{}'"`                              // 采集到的数据
	Message            string          `json:"message" gorm:"type:text;not null;default:''"`                              // 报错信息
	StartedAt          time.Time       `json:"started_at" gorm:"type:timestamp without time zone;not null;default:now()"` // 采集时间
	Duration           int             `json:"duration" gorm:"type:integer;not null;default:0"`                           // 采集时长
	State              string          `json:"state" gorm:"type:varchar(10);not null;default:'succeeded'"`                // 状态：succeeded,failed

	CollectorName string `json:"collector_name" gorm:"-"` // 采集器名称
}

// 调和数据
type CollectMediate struct {
	ID         int             `json:"id" gorm:"primary_key;not null"`
	TaskId     int             `json:"task_id" gorm:"type:integer;not null;default:0"`                             // 任务ID
	ModelId    int             `json:"model_id" gorm:"type:integer;not null;default:0"`                            // 资源模型ID
	InstanceId int             `json:"instance_id" gorm:"type:integer;not null;default:0"`                         // 实例ID
	Data       json.RawMessage `json:"data" gorm:"type:jsonb;not null;default:'[]'"`                               // 比对后调和的数据及状态：{key:'',new:'',old:'',type:'',status:''}
	State      string          `json:"state" gorm:"type:varchar(10);not null;default:'pending'"`                   // 调和状态
	Message    string          `json:"message" gorm:"type:varchar(500);not null;default:''"`                       // 错误信息
	MediatedAt time.Time       `json:"mediated_at" gorm:"type:timestamp without time zone;not null;default:now()"` // 调和时间
}

// 实例数据比对结果（待调和数据）
type CompareInstanceResult struct {
	ID                 int             `json:"id" gorm:"primary_key;not null"`
	MD5                string          `json:"md5" gorm:"type:varchar(50);not null;default:'';unique"`                     // 比对数据MD5值，用于判断是否重复
	CollectorId        int             `json:"collector_id" gorm:"type:integer;not null;default:-1"`                       // 采集器ID
	ModelId            int             `json:"model_id" gorm:"type:integer;not null;default:-1"`                           // 资源模型ID
	InstanceId         int             `json:"instance_id" gorm:"type:integer;not null;default:-1"`                        // 实例ID
	RelationModelId    int             `json:"relation_model_id" gorm:"type:integer;not null;default:-1"`                  // 关联资源模型ID
	RelationInstanceId int             `json:"relation_instance_id" gorm:"type:integer;not null;default:-1"`               // 关联资源实例ID
	Data               json.RawMessage `json:"data" gorm:"type:jsonb;not null;default:'{}'"`                               // 比对后待调和的数据：{key:{old:'',new:'',task_id:'',collect_at:'',mode:''}}; mode调和方案：new采用采集值、old采用原始值
	Type               string          `json:"type" gorm:"type:varchar(10);not null;default:'update'"`                     // 类型：create新增、update变更、delete待删除
	Mode               string          `json:"mode" gorm:"type:varchar(10);not null;default:''"`                           // 调和方案（type为delete时使用）：delete删除实例、update变更状态
	MediatedBy         string          `json:"mediated_by" gorm:"type:varchar(100);not null;default:''"`                   // 调和人
	MediatedAt         time.Time       `json:"mediated_at" gorm:"type:timestamp without time zone;not null;default:now()"` // 调和时间

	InstanceName         interface{} `json:"instance_name" gorm:"-"`          // 实例名
	RelationModelName    interface{} `json:"relation_model_name" gorm:"-"`    // 关联资源模型名
	RelationInstanceName interface{} `json:"relation_instance_name" gorm:"-"` // 关联资源实例名
}

// 关联关系比对结果（待调和数据）
type CompareRelationResult struct {
	ID               int       `json:"id" gorm:"primary_key;not null"`
	RelationId       int       `json:"relation_id" gorm:"type:integer;not null;default:0;unique_index:uni_r_s_t_i" binding:"required"`        // cmdb_model_relations.id
	SourceModelId    int       `json:"source_model_id" gorm:"type:integer;not null;default:0" binding:"required"`                             // 源模型ID
	SourceInstanceId int       `json:"source_instance_id" gorm:"type:integer;not null;default:0;unique_index:uni_r_s_t_i" binding:"required"` // 源实例ID
	TargetModelId    int       `json:"target_model_id" gorm:"type:integer;not null;default:0" binding:"required"`                             // 目标模型ID
	TargetInstanceId int       `json:"target_instance_id" gorm:"type:integer;not null;default:0;unique_index:uni_r_s_t_i" binding:"required"` // 目标实例ID
	Index            int       `json:"index" gorm:"type:integer;not null;default:0;unique_index:uni_r_s_t_i"`                                 // 关联规则Index
	ExistedId        int       `json:"existed_id" gorm:"type:integer;not null;default:0"`                                                     // 关联关系ID（已建立关联的）
	Mode             bool      `json:"mode" gorm:"type:boolean;not null;default:false"`                                                       // 调和方案：true调和（解除或建立关联）,false不调和
	ComparedDate     time.Time `json:"compared_date" gorm:"type:date;not null;default:current_date"`                                          // 比对日期（用于按天统计展示）

	SourceInstanceName interface{}            `json:"source_instance_name" gorm:"-"` // 源实例名
	TargetInstanceName interface{}            `json:"target_instance_name" gorm:"-"` // 目标实例名
	SourceInstanceData map[string]interface{} `json:"source_instance_data" gorm:"-"` // 源实例数据
	TargetInstanceData map[string]interface{} `json:"target_instance_data" gorm:"-"` // 目标实例数据
}

// 数据比对统计历史
type CompareHistory struct {
	ID           int       `json:"id" gorm:"primary_key;not null"`
	ModelId      int       `json:"model_id" gorm:"type:integer;not null;default:0"`              // 资源模型ID
	T            int       `json:"T" gorm:"type:integer;not null;default:0"`                     // 待调和总数
	C            int       `json:"C" gorm:"type:integer;not null;default:0"`                     // 新增数量
	U            int       `json:"U" gorm:"type:integer;not null;default:0"`                     // 修改数量
	D            int       `json:"D" gorm:"type:integer;not null;default:0"`                     // 删除数量
	ComparedDate time.Time `json:"compared_date" gorm:"type:date;not null;default:current_date"` // 比对日期（用于按天统计展示）
}

// Validate the fields.
func (m *Collector) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

func (m *CollectStrategy) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}
