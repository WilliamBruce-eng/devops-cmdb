package stats

import (
	"cmdb/orm"
)

/* 实例按分类统计 */
func statByClassId(id int) (interface{}, error) {
	var ml []struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Icon  string `json:"icon"`
		Total int    `json:"total"`
	}
	var sql = `select m1.id,m1.name,m1.icon,SUM(CASE WHEN i.id is null THEN 0 ELSE 1 END) as total,m1.sort 
		from cmdb_models m1 left join cmdb_models m2 on m1.parent_id = m2.id 
		left join cmdb_instances i on i.model_id = m1.id 
		where m2.id = ? group by m1.id order by m1.sort`
	if err := orm.DB.Raw(sql, id).Scan(&ml).Error; err != nil {
		return nil, err
	}

	return ml, nil
}
