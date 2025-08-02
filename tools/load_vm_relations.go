package tools

import (
	"cmdb/model/resource"
	"cmdb/orm"
	"encoding/json"
	"fmt"

	"github.com/360EntSecGroup-Skylar/excelize"
	"github.com/gin-gonic/gin"
)

var (
	RelationId = 77 // 虚拟机与物理机关联关系ID，虚拟机 -> 物理机
)

func LoadVmRelations(c *gin.Context) {
	f, err := excelize.OpenFile("vm_relation.xlsx")
	if err != nil {
		println(err.Error())
		return
	}

	// 物理机信息
	type data struct {
		ID   int    `json:"id"`
		Meta []byte `json:"meta"`
	}

	var serverInfo = make(map[string]data)

	// 获取 Sheet 上所有单元格
	rows, err := f.GetRows("Sheet")
	for index, row := range rows {
		if index == 0 {
			continue
		}

		// 获取虚拟机
		var vm resource.Instance
		if err := orm.DB.Where("meta->>'key_1618470408285' = ?", row[0]).First(&vm).Error; err == nil {
			// 获取物理机信息
			var s resource.Instance
			serverIp := row[3]
			if value, ok := serverInfo[serverIp]; !ok {
				if err := orm.DB.Where("meta->>'key_1618817184877' = ?", row[3]).First(&s).Error; err != nil {
					println(fmt.Sprintf("获取物理机信息(%v)失败：", row), err.Error())
					continue
				}
				var meta map[string]interface{}
				json.Unmarshal(s.Meta, &meta)
				// 所属集群
				meta["key_1623726878152"] = row[2]
				// 虚拟化环境
				meta["key_1623035727866"] = row[4]
				s.Meta, _ = json.Marshal(meta)

				// 更新物理机信息
				if err := orm.DB.Save(&s).Error; err != nil {
					println(fmt.Sprintf("更新物理机信息(%v)失败：", row), err.Error())
					continue
				}

				// 记录
				serverInfo[serverIp] = data{
					ID:   s.ID,
					Meta: s.Meta,
				}
				fmt.Println(s.ID, meta)
			} else {
				s.ID = value.ID
				s.Meta = value.Meta
			}

			// 创建关联关系
			if err := orm.DB.Create(&resource.InstanceRelation{Relation: RelationId, Source: vm.ID, Target: s.ID}).Error; err != nil {
				println(fmt.Sprintf("创建关联关系(%v)失败：", row), err.Error())
			}
		}
	}
}
