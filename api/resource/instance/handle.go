package instance

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/v"
	"cmdb/model/governance"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

// 处理实例异常数据
// modelId:key:autoMediate -> key
func HandleInstanceMeta(c *gin.Context) {
	var ml []resource.Instance
	if err := orm.DB.Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	for _, m := range ml {
		var meta map[string]interface{}
		if err := json.Unmarshal(m.Meta, &meta); err != nil {
			logger.Error("解析meta出错：" + err.Error())
			continue
		}

		hasInvalidKey := false
		for k, v := range meta {
			keys := strings.Split(k, ":")
			if len(keys) == 3 {
				hasInvalidKey = true
				meta[keys[1]] = v
				delete(meta, k)
			}
		}
		if hasInvalidKey {
			m.Meta, _ = json.Marshal(meta)
			if err := orm.DB.Save(m).Error; err != nil {
				logger.Error("更新meta出错：" + err.Error())
			}
		}
	}

	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    20000,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 处理不规范格式IP地址
// 将string类型转为[]string
func HandleInstanceIp(c *gin.Context) {
	var rml []resource.Model
	if err := orm.DB.Find(&rml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var ids []int
	var keys = make(map[string]bool)
	for _, rm := range rml {
		var attr struct {
			FormDesc map[string]struct {
				Name string `json:"name"`
			} `json:"formDesc"`
		}
		if err := json.Unmarshal(rm.Attribute, &attr); err != nil {
			logger.Debug("资源模型attribute数据解析失败：" + err.Error())
			continue
		}
		for k, v := range attr.FormDesc {
			if v.Name == "IP地址" {
				ids = append(ids, rm.ID)
				key := fmt.Sprintf("%d:%s", rm.ID, k)
				keys[key] = true
			}
		}
	}

	var ril []resource.Instance
	if err := orm.DB.Where("model_id in (?)", ids).Find(&ril).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	for _, ri := range ril {
		var meta map[string]interface{}
		if err := json.Unmarshal(ri.Meta, &meta); err != nil {
			logger.Debug("实例meta数据解析失败：" + err.Error())
			continue
		}

		hasStringIP := false
		for k, v := range meta {
			key := fmt.Sprintf("%d:%s", ri.ModelId, k)
			if _, ok := keys[key]; ok {
				if v == nil || v == "" {
					hasStringIP = true
					meta[k] = []string{}
				} else {
					switch vv := v.(type) {
					case string:
						hasStringIP = true
						meta[k] = []string{vv}
					case []interface{}: // fix: [""],["null"]值处理
						var ips = []string{}
						for _, ip := range vv {
							if ip.(string) == "" || ip.(string) == "null" {
								hasStringIP = true
							} else {
								ips = append(ips, ip.(string))
							}
						}
						meta[k] = ips
					}
				}
			}
		}
		if hasStringIP {
			ri.Meta, _ = json.Marshal(meta)
			ri.BaseModel.Bind(c, "u")
			if err := orm.DB.Save(ri).Error; err != nil {
				logger.Error("更新meta出错：" + err.Error())
			}
		}
	}

	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    20000,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 关联规则
type relationRule struct {
	Left struct {
		Key          []interface{} `json:"key"`
		HasFormat    bool          `json:"hasFormat"`
		FormatConfig struct {
			Type   string   `json:"type"`
			Trim   string   `json:"trim"`
			Old    []string `json:"old"`
			New    string   `json:"new"`
			Regexp string   `json:"regexp"`
		} `json:"formatConfig"`
	} `json:"left"`
	Expr  string `json:"expr"`
	Right struct {
		Key          []interface{} `json:"key"`
		HasFormat    bool          `json:"hasFormat"`
		FormatConfig struct {
			Type   string   `json:"type"`
			Trim   string   `json:"trim"`
			Old    []string `json:"old"`
			New    string   `json:"new"`
			Regexp string   `json:"regexp"`
		} `json:"formatConfig"`
	} `json:"right"`
}

// 根据关联规则建立实例间关系
func HandleInstanceRelations(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 获取模型关联数据
	var r resource.ModelRelation
	if err := orm.DB.Where(&resource.ModelRelation{ID: id}).First(&r).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 关联规则
	var rules [][]relationRule
	json.Unmarshal(r.Rules, &rules)

	// 获取资源模型数据
	_, _, srm, err := GetModelInfoById(r.Source, "key")
	if err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	_, _, trm, err := GetModelInfoById(r.Target, "key")
	if err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取实例列表
	var sl []resource.Instance
	if err := orm.DB.Where(&resource.Instance{ModelId: r.Source}).Find(&sl).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var tl []resource.Instance
	if err := orm.DB.Where(&resource.Instance{ModelId: r.Target}).Find(&tl).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	leftRules := make(map[int][]map[interface{}][]int)
	rightRules := make(map[int][]map[interface{}][]int)
	for index := range rules {
		leftRules[index] = make([]map[interface{}][]int, 0)
		rightRules[index] = make([]map[interface{}][]int, 0)
	}

	for _, m := range sl {
		m.FormatMeta(orm.DB, "key", srm)
		formatValue(leftRules, rightRules, rules, m.ModelId, m.ID, m.Data)
	}

	for _, m := range tl {
		m.FormatMeta(orm.DB, "key", trm)
		formatValue(leftRules, rightRules, rules, m.ModelId, m.ID, m.Data)
	}

	// 删除已有待调和的关联记录
	if err := orm.DB.Delete(&governance.CompareRelationResult{}, &governance.CompareRelationResult{RelationId: id}).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	for index, rule := range rules {
		relations := make([][]string, len(rule))
		for index2, item := range rule {
			lmid := int(item.Left.Key[0].(float64))
			for lv, lids := range leftRules[index][index2] {
				switch item.Expr {
				case "equal":
					if rids, ok := rightRules[index][index2][lv]; ok {
						relations[index2] = append(relations[index2], combRelation(lids, rids, lmid, r.Source, r.Target)...)
					}

				case "contain":
					for rv, rids := range rightRules[index][index2] {
						switch lvv := lv.(type) {
						case string:
							switch rvv := rv.(type) {
							case string:
								if strings.Contains(lvv, rvv) {
									relations[index2] = append(relations[index2], combRelation(lids, rids, lmid, r.Source, r.Target)...)
								}
							default:
								continue
							}
						default:
							continue
						}
					}

				case "in":
					for rv, rids := range rightRules[index][index2] {
						switch lv.(type) {
						case string, int, int64, float64:
							switch rvv := rv.(type) {
							case string:
								var arr []interface{}
								if err := json.Unmarshal([]byte(rvv), &arr); err != nil {
									continue
								}
								for _, vv := range arr {
									if vv == lv {
										relations[index2] = append(relations[index2], combRelation(lids, rids, lmid, r.Source, r.Target)...)
										break
									}
								}
							default:
								continue
							}
						default:
							continue
						}
					}
				}
			}
		}
		storeRelation(relations, id, index)
	}

	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    20000,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 根据Excel建立实例间关系
func UploadInstanceRelations(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var body struct {
		Data     []map[string]interface{} `json:"data"`
		Mappings []struct {
			Column    string        `json:"column"`
			HasFormat bool          `json:"hasFormat"`
			Delimiter string        `json:"delimiter"`
			Model     []interface{} `json:"model"`
		} `json:"mappings"`
	}
	if err := c.Bind(&body); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 获取模型关联数据
	var r resource.ModelRelation
	if err := orm.DB.Where(&resource.ModelRelation{ID: id}).First(&r).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取资源模型数据
	_, _, srm, err := GetModelInfoById(r.Source, "key")
	if err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	_, _, trm, err := GetModelInfoById(r.Target, "key")
	if err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取实例列表
	var sKeys []map[string]interface{}
	var tKeys []map[string]interface{}
	for _, mapping := range body.Mappings {
		id := int(mapping.Model[0].(float64))
		m := make(map[string]interface{})
		m["column"] = mapping.Column
		m["key"] = mapping.Model[1].(string)
		m["hasFormat"] = mapping.HasFormat
		m["delimiter"] = mapping.Delimiter
		if id == srm.ID {
			sKeys = append(sKeys, m)
		} else {
			tKeys = append(tKeys, m)
		}
	}

	var results []map[string]interface{}
	for _, row := range body.Data {
		result := make(map[string]interface{})
		var sWheres = []string{fmt.Sprintf("model_id = %d", srm.ID)}
		for _, key := range sKeys {
			result[key["column"].(string)] = row[key["column"].(string)]
			if key["hasFormat"].(bool) {
				// 多值处理
				var vl []string
				if row[key["column"].(string)] != nil {
					vl = strings.Split(row[key["column"].(string)].(string), key["delimiter"].(string))
				} else {
					vl = append(vl, "多值为空，不匹配")
				}
				sWheres = append(sWheres, fmt.Sprintf("meta->>'%s' IN ('%v')", key["key"], strings.Join(vl, "','")))
			} else {
				sWheres = append(sWheres, fmt.Sprintf("meta->>'%s' = '%v'", key["key"], row[key["column"].(string)]))
			}
		}
		var sInsl []resource.Instance
		if err := orm.DB.Where(strings.Join(sWheres, " AND ")).Find(&sInsl).Error; err != nil {
			logger.Error(err)
			continue
		}

		var tWheres = []string{fmt.Sprintf("model_id = %d", trm.ID)}
		for _, key := range tKeys {
			result[key["column"].(string)] = row[key["column"].(string)]
			if key["hasFormat"].(bool) {
				// 多值处理
				var vl []string
				if row[key["column"].(string)] != nil {
					vl = strings.Split(row[key["column"].(string)].(string), key["delimiter"].(string))
				} else {
					vl = append(vl, "多值为空，不匹配")
				}
				tWheres = append(tWheres, fmt.Sprintf("meta->>'%s' IN ('%v')", key["key"], strings.Join(vl, "','")))
			} else {
				tWheres = append(tWheres, fmt.Sprintf("meta->>'%s' = '%v'", key["key"], row[key["column"].(string)]))
			}
		}
		var tInsl []resource.Instance
		if err := orm.DB.Where(strings.Join(tWheres, " AND ")).Find(&tInsl).Error; err != nil {
			logger.Error(err)
			continue
		}

		var svv []map[string]interface{}
		for _, ins := range sInsl {
			ins.FormatMeta(orm.DB, "key", srm)
			data, _ := json.Marshal(ins)
			v := make(map[string]interface{})
			json.Unmarshal(data, &v)
			if len(tInsl) > 0 {
				v["checked"] = true
			} else {
				v["checked"] = false
			}
			svv = append(svv, v)
		}
		result[fmt.Sprintf("【%s】匹配结果", srm.Name)] = svv

		var tvv []map[string]interface{}
		for _, ins := range tInsl {
			ins.FormatMeta(orm.DB, "key", trm)
			data, _ := json.Marshal(ins)
			v := make(map[string]interface{})
			json.Unmarshal(data, &v)
			if len(sInsl) > 0 {
				v["checked"] = true
			} else {
				v["checked"] = false
			}
			tvv = append(tvv, v)
		}
		result[fmt.Sprintf("【%s】匹配结果", trm.Name)] = tvv

		results = append(results, result)
	}

	// 模型数据
	model := make(map[int]resource.Model)
	model[srm.ID] = srm
	model[trm.ID] = trm

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Items interface{} `json:"items"`
			Model interface{} `json:"model"`
		}{
			Items: results,
			Model: model,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func ImportInstanceRelations(c *gin.Context) {
	var body struct {
		RelationId int     `json:"relation_id"`
		Items      [][]int `json:"items"`
	}
	if err := c.Bind(&body); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	for _, row := range body.Items {
		var m = resource.InstanceRelation{
			Relation: body.RelationId,
			Source:   row[0],
			Target:   row[1],
			Origin:   2, // 人为认定
		}
		if err := orm.DB.Create(&m).Error; err != nil {
			if err.Error() != `pq: duplicate key value violates unique constraint "uni_i_r_s_t"` {
				logger.Error(err)
			}
		}
	}

	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    20000,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func formatValue(leftRules, rightRules map[int][]map[interface{}][]int, rules [][]relationRule, modelId, instanceId int, data map[string]interface{}) {
	for index, rule := range rules {
		for index2, item := range rule {
			lmid := int(item.Left.Key[0].(float64))
			rmid := int(item.Right.Key[0].(float64))

			var fv interface{}
			if modelId == lmid {
				lkey := item.Left.Key[1].(string)

				switch data[lkey].(type) {
				case []interface{}:
					b, err := json.Marshal(data[lkey])
					if err != nil {
						continue
					}
					fv = string(b)

				default:
					value := fmt.Sprintf("%v", data[lkey])
					if item.Left.HasFormat { // 格式化
						switch item.Left.FormatConfig.Type {
						case "trimPrefix":
							fv = strings.TrimPrefix(value, item.Left.FormatConfig.Trim)

						case "trimSuffix":
							fv = strings.TrimSuffix(value, item.Left.FormatConfig.Trim)

						case "replace":
							old := item.Left.FormatConfig.Old
							new := item.Left.FormatConfig.New
							for _, o := range old {
								value = strings.Replace(value, o, new, 1)
							}
							fv = value

						case "regexp":
							reg := regexp.MustCompile(item.Left.FormatConfig.Regexp)
							fv = reg.FindString(value)

						default:
							fv = value
						}
					} else {
						fv = value
					}
				}

				if len(leftRules[index]) > index2 {
					if _, ok := leftRules[index][index2][fv]; ok {
						leftRules[index][index2][fv] = append(leftRules[index][index2][fv], instanceId)
					} else {
						leftRules[index][index2][fv] = []int{instanceId}
					}
				} else {
					v := make(map[interface{}][]int)
					v[fv] = []int{instanceId}
					leftRules[index] = append(leftRules[index], v)
				}

			} else if modelId == rmid {
				rkey := item.Right.Key[1].(string)

				switch data[rkey].(type) {
				case []interface{}:
					b, err := json.Marshal(data[rkey])
					if err != nil {
						continue
					}
					fv = string(b)

				default:
					value := fmt.Sprintf("%v", data[rkey])
					if item.Right.HasFormat { // 格式化
						switch item.Right.FormatConfig.Type {
						case "trimPrefix":
							fv = strings.TrimPrefix(value, item.Right.FormatConfig.Trim)

						case "trimSuffix":
							fv = strings.TrimSuffix(value, item.Right.FormatConfig.Trim)

						case "replace":
							old := item.Right.FormatConfig.Old
							new := item.Right.FormatConfig.New
							for _, o := range old {
								value = strings.Replace(value, o, new, 1)
							}
							fv = value

						case "regexp":
							reg := regexp.MustCompile(item.Right.FormatConfig.Regexp)
							fv = reg.FindString(value)

						default:
							fv = value
						}
					} else {
						fv = value
					}
				}

				if len(rightRules[index]) > index2 {
					if _, ok := rightRules[index][index2][fv]; ok {
						rightRules[index][index2][fv] = append(rightRules[index][index2][fv], instanceId)
					} else {
						rightRules[index][index2][fv] = []int{instanceId}
					}
				} else {
					v := make(map[interface{}][]int)
					v[fv] = []int{instanceId}
					rightRules[index] = append(rightRules[index], v)
				}
			}
		}
	}
}

func combRelation(lids, rids []int, lmid, sourceMid, targetMid int) (res []string) {
	for _, lid := range lids {
		for _, rid := range rids {
			if lmid == sourceMid {
				res = append(res, fmt.Sprintf("%d:%d:%d:%d", sourceMid, lid, targetMid, rid))
			} else if lmid == targetMid {
				res = append(res, fmt.Sprintf("%d:%d:%d:%d", sourceMid, rid, targetMid, lid))
			}
		}
	}

	return
}

func storeRelation(relations [][]string, relationId, index int) {
	count := len(relations)
	relationCount := make(map[string]int)
	for _, items := range relations {
		for _, item := range items {
			relationCount[item] += 1
		}
	}

	for k, v := range relationCount {
		if v == count {
			ids := strings.Split(k, ":") // sourceModelId:sourceInstanceId:targetModelId:targetInstanceId
			sourceModelId, _ := strconv.Atoi(ids[0])
			sourceInstanceId, _ := strconv.Atoi(ids[1])
			targetModelId, _ := strconv.Atoi(ids[2])
			targetInstanceId, _ := strconv.Atoi(ids[3])

			var crr = governance.CompareRelationResult{
				RelationId:       relationId,
				Index:            index,
				SourceModelId:    sourceModelId,
				SourceInstanceId: sourceInstanceId,
				TargetModelId:    targetModelId,
				TargetInstanceId: targetInstanceId,
			}
			// 判断关联关系是否已存在
			var ir resource.InstanceRelation
			if !orm.DB.Where(&resource.InstanceRelation{
				Relation: relationId,
				Source:   sourceInstanceId,
				Target:   targetInstanceId,
			}).First(&ir).RecordNotFound() {
				crr.ExistedId = ir.ID
			}
			if err := orm.DB.Create(&crr).Error; err != nil {
				logger.Error(err)
			}
		}
	}
}

// 申请人处理
func HandleProposer(c *gin.Context) {
	ukv := map[string]string{
		"方笑":     "fxo(方笑)",
		"张利娜":    "zlna(张利娜)",
		"薛常富":    "xuecf(薛常富)",
		"丁明":     "dmg(丁明)",
		"沈琦欢":    "sqh(沈琦欢)",
		"杨青":     "5073(杨青)",
		"傅金伟":    "fujw(傅金伟)",
		"余雷":     "yli(余雷)",
		"李建飞":    "lijf(李建飞)",
		"李欢":     "lhu(李欢)",
		"曹帅":     "cshuai(曹帅)",
		"程存超":    "chcch(程存超)",
		"章辉":     "zhui(章辉)",
		"谢国雷":    "xgl(谢国雷)",
		"陈欢天":    "chenht(陈欢天)",
		"潘永灵":    "pyl(潘永灵)",
		"石权":     "squan(石权)",
		"欧阳娜":    "oyn(欧阳娜)",
		"付成信":    "fcx(付成信)",
		"陈瑜好":    "chenyuh(陈瑜好)",
		"李龙标":    "llb(李龙标)",
		"徐煌":     "xhg(徐煌)",
		"葛州贵":    "gzg(葛州贵)",
		"李朋朋":    "lpp(李朋朋)",
		"何石山":    "hess(何石山)",
		"毛明杰":    "maomj(毛明杰)",
		"王慕泼":    "wmp(王慕泼)",
		"方邹平":    "fangzp(方邹平)",
		"周世杰":    "zhousj(周世杰)",
		"高天宇":    "gaoty(高天宇)",
		"季怀奇":    "jihq(季怀奇)",
		"章熠青":    "zhangyiq(章熠青)",
		"缴明洋":    "jiaomy(缴明洋)",
		"胡雪峰":    "huxf(胡雪峰)",
		"任秀娟":    "renxj(任秀娟)",
		"霍瑞强":    "hrq(霍瑞强)",
		"赵青青":    "zqq(赵青青)",
		"钟焕超":    "zhc(钟焕超)",
		"周源":     "zhouyk(周源)",
		"林晨":     "linc(林晨)",
		"李璐":     "lilk(李璐)",
		"陈晓":     "cxo(陈晓)",
		"顾艳芳":    "guyf(顾艳芳)",
		"姚欣华":    "yaoxh(姚欣华)",
		"何小昆":    "hxk(何小昆)",
		"宋赟":     "songy(宋赟)",
		"张雅瑜":    "zyay(张雅瑜)",
		"潘慧":     "phi(潘慧)",
		"林福桥":    "lfq(林福桥)",
		"李文乐":    "liwl(李文乐)",
		"阎洁":     "yanjie(阎洁)",
		"王生华":    "wangsh(王生华)",
		"张剑":     "zhjn(张剑)",
		"杨国恒":    "yanggh(杨国恒)",
		"陈磊":     "chenl(陈磊)",
		"夏柱山":    "xzs(夏柱山)",
		"丁炜":     "dingw(丁炜)",
		"田鑫":     "tianxin(田鑫)",
		"周云":     "zhouy(周云)",
		"钟敏":     "zhmin(钟敏)",
		"杨大勇":    "yangdy(杨大勇)",
		"卢忠兴":    "luzx(卢忠兴)",
		"万子云":    "wanzy(万子云)",
		"宋会讲":    "shj(宋会讲)",
		"周双全":    "zhousq(周双全)",
		"李小河":    "lxh(李小河)",
		"王朋":     "wangp(王朋)",
		"李晶":     "lijd(李晶)",
		"康志山":    "kangzs(康志山)",
		"王伟":     "wangww(王伟)",
		"陈舒麒":    "cshuq(陈舒麒)",
		"王凯":     "wangkz(王凯)",
		"刘帅锋":    "lsf(刘帅锋)",
		"吴冰":     "wub(吴冰)",
		"金澄":     "jinc(金澄)",
		"金一科":    "jyk(金一科)",
		"成欣伟":    "chengxw(成欣伟)",
		"张谦":     "zhangqian(张谦)",
		"王旭毅":    "wxuy(王旭毅)",
		"曾林":     "zenglin(曾林)",
		"王雄飞":    "wangxf(王雄飞)",
		"沈国忠":    "shengz(沈国忠)",
		"郑峰":     "zhengfeng(郑峰)",
		"姜春生":    "jcs(姜春生)",
		"陈贤华":    "chenxh(陈贤华)",
		"赵在林":    "zhaozl(赵在林)",
		"赵宇亮":    "zyliang(赵宇亮)",
		"常中州":    "changzz(常中州)",
		"许声志":    "xusz(许声志)",
		"马海琴":    "mahq(马海琴)",
		"孟磊":     "mengl(孟磊)",
		"黄磊":     "huanglei(黄磊)",
		"郭伟丽":    "guowl(郭伟丽)",
		"王魏":     "wangwd(王魏)",
		"万一":     "wanyi(万一)",
		"陈强":     "chenqiang(陈强)",
		"李承腾":    "lict(李承腾)",
		"朱付贵":    "zhufg(朱付贵)",
		"杨阳":     "yyang(杨阳)",
		"吕勇":     "lyg(吕勇)",
		"高晓伟":    "gxw(高晓伟)",
		"黄岭林":    "hlingl(黄岭林)",
		"刘洋":     "liuyg(刘洋)",
		"曾召宏":    "zzhaoh(曾召宏)",
		"王健":     "wangjw(王健)",
		"伍志航":    "wzhang(伍志航)",
		"朱华童":    "zhuat(朱华童)",
		"胡文君":    "huwj(胡文君)",
		"张佳峰":    "zjiaf(张佳峰)",
		"俞晓卿":    "yxq(俞晓卿)",
		"汪棋良":    "wangql(汪棋良)",
		"朱志平":    "zzp(朱志平)",
		"孟斌强":    "mbq(孟斌强)",
		"薛晨":     "xchen(薛晨)",
		"孙琦":     "sqi(孙琦)",
		"李文富":    "lwf(李文富)",
		"陈中茂":    "czm(陈中茂)",
		"潘晓峰":    "panxf(潘晓峰)",
		"陈献玉":    "cxy(陈献玉)",
		"杨虎":     "yanghu(杨虎)",
		"马杭辉":    "mhh(马杭辉)",
		"范天凯":    "ftk(范天凯)",
		"吴清江":    "wuqj(吴清江)",
		"苏辉":     "shi(苏辉)",
		"梁嘉楠":    "liangjn(梁嘉楠)",
		"邱磊":     "qli(邱磊)",
		"李博":     "liboo(李博)",
		"蒋兰兰":    "jiangll(蒋兰兰)",
		"沈佳":     "sja(沈佳)",
		"郎春波":    "langcb(郎春波)",
		"陈秉强":    "cbq(陈秉强)",
		"薛宏涛":    "xht(薛宏涛)",
		"苏志鹤":    "szh(苏志鹤)",
		"姜小金":    "jiangxj(姜小金)",
		"李增辉":    "lizh(李增辉)",
		"郑成敏":    "zhengcm(郑成敏)",
		"戴宁":     "dain(戴宁)",
		"应林琴":    "ylq(应林琴)",
		"安宏坤":    "ahk(安宏坤)",
		"陈治中":    "chenzz(陈治中)",
		"许松":     "xus(许松)",
		"胡峻铭":    "hjunm(胡峻铭)",
		"张晓红":    "zhangxh(张晓红)",
		"钱晓雷":    "qxl(钱晓雷)",
		"李鑫":     "lixin(李鑫)",
		"王洪涛":    "wanght(王洪涛)",
		"刘志娟":    "lzjuan(刘志娟)",
		"张凯":     "5610(张凯)",
		"林海涛":    "linht(林海涛)",
		"范绍浪":    "fansl(范绍浪)",
		"虞文龙":    "ywlong(虞文龙)",
		"周金冬":    "zhoujd(周金冬)",
		"史传宝":    "scb(史传宝)",
		"贾继战":    "jiajz(贾继战)",
		"刘海龙":    "lhl(刘海龙)",
		"周雷波":    "zhoulb(周雷波)",
		"黄晓慧":    "huangxh(黄晓慧)",
		"谢聪利":    "xiecl(谢聪利)",
		"虞佳祺":    "yujq(虞佳祺)",
		"何敏":     "hem(何敏)",
		"屈小波":    "quxb(屈小波)",
		"方啟帆":    "fqf(方啟帆)",
		"郑葵葵":    "zkk(郑葵葵)",
		"向鹏":     "xiangp(向鹏)",
		"王鋆昌":    "wyc(王鋆昌)",
		"李双陆":    "lisl(李双陆)",
		"邱剑锋":    "qiujf(邱剑锋)",
		"张秀敏":    "zxium(张秀敏)",
		"柴观新":    "cgx(柴观新)",
		"凌利虎":    "linglh(凌利虎)",
		"宋献":     "sxn(宋献)",
		"吴传凯":    "wck(吴传凯)",
		"朱晨剑":    "zhucj(朱晨剑)",
		"康杰":     "kje(康杰)",
		"卢先斌":    "luxb(卢先斌)",
		"张平":     "zpg(张平)",
		"赵亚楠":    "zhaoynan(赵亚楠)",
		"李琼琼":    "lqiongq(李琼琼)",
		"刘洪初":    "liuhc(刘洪初)",
		"易小强":    "yixq(易小强)",
		"赵美丹":    "zhaomd(赵美丹)",
		"江海洋":    "jhy(江海洋)",
		"江和慧":    "jhh(江和慧)",
		"江玉浩":    "jyuh(江玉浩)",
		"朱金磊":    "zjinl(朱金磊)",
		"陈丰":     "cfg(陈丰)",
		"贾洁玲":    "jiajl(贾洁玲)",
		"张盛哲":    "zhangsz(张盛哲)",
		"陈国鹏":    "cgp(陈国鹏)",
		"付银海":    "fuyh(付银海)",
		"单志侠":    "szx(单志侠)",
		"钱文杰":    "qwj(钱文杰)",
		"舒佳辉":    "shujh(舒佳辉)",
		"尧聪文":    "yaocw(尧聪文)",
		"林徐青":    "lxq(林徐青)",
		"李腾飞":    "litf(李腾飞)",
		"朱森":     "zhusen(朱森)",
		"李金镨":    "ljinp(李金镨)",
		"黄丽庆":    "hlq(黄丽庆)",
		"陈瑶":     "chenyao(陈瑶)",
		"李锋":     "lif(李锋)",
		"姚训":     "yaox(姚训)",
		"王慢慢":    "wmm(王慢慢)",
		"王瑞":     "wrg(王瑞)",
		"缪春德":    "mcd(缪春德)",
		"赵萍萍":    "zhaopp(赵萍萍)",
		"段璐恒":    "duanlh01(段璐恒)",
		"杨文":     "yangwen(杨文)",
		"赵欢":     "zhaoh(赵欢)",
		"周立峰":    "zlf(周立峰)",
		"许烈锋":    "xulf(许烈锋)",
		"马跃":     "mayue(马跃)",
		"权隆盛":    "quanls(权隆盛)",
		"杨国林":    "yanggl(杨国林)",
		"杨汉佳":    "yanghj(杨汉佳)",
		"王美美":    "wangmm(王美美)",
		"杨康":     "yangk(杨康)",
		"杨健":     "yjian(杨健)",
		"陈伟章":    "cwz(陈伟章)",
		"孙万晓":    "swx(孙万晓)",
		"王佳莹":    "wjiay(王佳莹)",
		"朱细媄":    "zxm(朱细媄)",
		"姚国泉":    "yaogq(姚国泉)",
		"徐光明":    "xgm(徐光明)",
		"向靖":     "xiangjing(向靖)",
		"吴海明":    "wuhm(吴海明)",
		"方迪娜":    "fangdn(方迪娜)",
		"侯杰":     "houj(侯杰)",
		"吴荣波":    "wrb(吴荣波)",
		"王雁":     "wyan(王雁)",
		"杨海波":    "yhb(杨海波)",
		"吕康州":    "lkz(吕康州)",
		"俞俊武":    "yujunw(俞俊武)",
		"刘洋6946": "liuyx(刘洋6946)",
		"沈仲侃":    "szk(沈仲侃)",
		"王杰":     "wjie(王杰)",
		"马同飞":    "matf(马同飞)",
		"完颜振江":   "wyzj(完颜振江)",
		"缪克扬":    "miaoky(缪克扬)",
		"张凯1828": "zhangkai(张凯1828)",
		"王伟乾":    "wwq(王伟乾)",
		"陈师东":    "chensd(陈师东)",
		"杨大威":    "yangdw(杨大威)",
		"林俊杰":    "ljunj(林俊杰)",
		"廖振勇":    "liaozy(廖振勇)",
		"孙彪":     "sbiao(孙彪)",
		"史存威":    "scw(史存威)",
		"徐彬才":    "xbc(徐彬才)",
		"张岩":     "zhyan(张岩)",
		"孙健临":    "sunjl(孙健临)",
		"张金亚":    "zjiny(张金亚)",
		"张福炎":    "zhangfuy(张福炎)",
		"刘志鑫":    "liuzhix(刘志鑫)",
		"曹荣荣":    "crr(曹荣荣)",
		"郭丹":     "guod(郭丹)",
		"杨建新":    "yjxin(杨建新)",
		"任义":     "renyi(任义)",
		"薛中良":    "xuezhl(薛中良)",
		"国少全":    "guosq(国少全)",
		"张兴":     "zhangxing(张兴)",
		"廖柏林":    "liaobl(廖柏林)",
		"杜伟":     "dwi(杜伟)",
		"杨袁伟":    "yangyw(杨袁伟)",
		"龚健健":    "gongjj(龚健健)",
		"孙斌尧":    "sby(孙斌尧)",
		"王瑞5949": "wrui(王瑞5949)",
		"傅亮亮":    "full(傅亮亮)",
		"毕小朋":    "bixp(毕小朋)",
		"史源源":    "shiyy(史源源)",
		"郦文敏":    "lwm(郦文敏)",
		"张光木":    "zgm(张光木)",
		"晏日成":    "yrc(晏日成)",
		"侯冬玲":    "houdl(侯冬玲)",
		"徐步丰":    "xbf(徐步丰)",
		"吴冬艳":    "wudy(吴冬艳)",
		"余飞熊":    "yfx(余飞熊)",
		"王乐静":    "wlej(王乐静)",
		"王志宏":    "wzh(王志宏)",
		"计春龙":    "jcl(计春龙)",
		"鲁磊磊":    "lull(鲁磊磊)",
		"钱姝蓉":    "qiansr(钱姝蓉)",
		"俞舒":     "ysu(俞舒)",
		"吴佳妮":    "wujn(吴佳妮)",
		"刘剑文":    "liujw(刘剑文)",
		"李异栋":    "liyd(李异栋)",
		"徐鹏":     "xupeng(徐鹏)",
		"闻人锡超":   "wrxc(闻人锡超)",
		"郑维雄":    "zwx(郑维雄)",
		"王维":     "wgw(王维)",
		"蒋坡良":    "jpl(蒋坡良)",
		"吴浙扬":    "wuzy(吴浙扬)",
		"王伟1982": "wangwei(王伟1982)",
		"李明":     "lim(李明)",
		"沈懿忱":    "syc(沈懿忱)",
		"吴云鹏":    "wuyp(吴云鹏)",
		"黄乐昕":    "huanglx(黄乐昕)",
		"杨文佳":    "yangwenj(杨文佳)",
		"王芳":     "wangf(王芳)",
		"张勇":     "zhangyong(张勇)",
		"王乾坤":    "wqk(王乾坤)",
		"林小艺":    "linxy(林小艺)",
		"王科誉":    "wky(王科誉)",
		"陈文浩":    "chenwh(陈文浩)",
		"吴勇":     "wyong(吴勇)",
		"沈奇超":    "sqc(沈奇超)",
		"吴华亮":    "whual(吴华亮)",
		"邢婷":     "xingting(邢婷)",
		"刘子星":    "liuzx(刘子星)",
		"李伟俊":    "lwj(李伟俊)",
		"鲁友炳":    "luyb(鲁友炳)",
		"邹清华":    "zouqh(邹清华)",
		"苏尚攀":    "susp(苏尚攀)",
		"赵震":     "zhaoz(赵震)",
		"邬洪阳":    "whongy(邬洪阳)",
		"王伟1980": "wwi(王伟1980)",
		"王丹":     "wd7194(王丹)",
		"李晓峰":    "lixf(李晓峰)",
		"陈飞":     "chenf(陈飞)",
	}

	var ml []resource.Instance
	if err := orm.DB.Where(&resource.Instance{ModelId: 24}).Where("meta->>'key_1618968979321' != ''").Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var errUsers []string
	var existUser = make(map[string]bool)
	for _, m := range ml {
		var data map[string]interface{}
		json.Unmarshal(m.Meta, &data)
		proposer := data["key_1618968979321"].(string)
		proposer = strings.ReplaceAll(proposer, "\\", "|")
		proposer = strings.ReplaceAll(proposer, "->", "|")
		proposer = strings.ReplaceAll(proposer, "/", "|")
		proposer = strings.ReplaceAll(proposer, "、", "|")
		proposer = strings.ReplaceAll(proposer, "，", "|")
		proposer = strings.ReplaceAll(proposer, ",", "|")
		proposer = strings.ReplaceAll(proposer, "或DBA", "")
		proposer = strings.ReplaceAll(proposer, "林海淘", "林海涛")
		proposer = strings.ReplaceAll(proposer, "吴浙杨", "吴浙扬")
		proposer = strings.ReplaceAll(proposer, "缪克杨", "缪克扬")
		proposer = strings.ReplaceAll(proposer, "朱细镁", "朱细媄")
		proposers := strings.Split(proposer, "|")
		var pl []string
		for _, pp := range proposers {
			pp = strings.TrimSpace(pp)
			if value, ok := ukv[pp]; ok {
				if value == "" {
					if _, ok1 := existUser[pp]; !ok1 {
						errUsers = append(errUsers, pp)
						existUser[pp] = true
					}
				} else {
					pl = append(pl, ukv[pp])
				}
			} else if _, ok1 := existUser[pp]; !ok1 {
				errUsers = append(errUsers, pp)
				existUser[pp] = true
			}
		}

		data["key_1636610595977"] = pl
		m.Meta, _ = json.Marshal(data)
		if err := orm.DB.Save(m).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    strings.Join(errUsers, ","),
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}
