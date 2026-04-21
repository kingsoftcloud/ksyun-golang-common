package sqlUtils

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
)

// tableName表的名字，itemList你定义的数组类型的结构体，[]*Demo
func BuildBatchUpdateSQLArray(tableName string, dataList interface{}, updateFieldMap map[string]bool) ([]string, error) {

	fieldValue := reflect.ValueOf(dataList)
	fieldType := reflect.TypeOf(dataList).Elem().Elem()
	sliceLength := fieldValue.Len()
	fieldNum := fieldType.NumField()

	// 检验结构体标签是否为空和重复
	verifyTagDuplicate := make(map[string]string)
	for i := 0; i < fieldNum; i++ {
		fieldTag := fieldType.Field(i).Tag.Get("gorm")

		fieldName := GetFieldName(fieldTag)
		if len(strings.TrimSpace(fieldName)) == 0 {
			return nil, errors.New("the structure attribute should have tag")
		}

		/*if !strings.HasPrefix(fieldName, "id;") {
			return nil, errors.New("the structure attribute should have primary_key")
		}*/

		_, ok := verifyTagDuplicate[fieldName]
		if !ok {
			verifyTagDuplicate[fieldName] = fieldName
		} else {
			return nil, errors.New("the structure attribute tag is not allow duplication and fieldName" + fieldName)
		}

	}

	var IDList []string
	updateMap := make(map[string][]string)
	for i := 0; i < sliceLength; i++ {
		// 得到某一个具体的结构体的

		structValue := fieldValue.Index(i).Elem()
		for j := 0; j < fieldNum; j++ {
			elem := structValue.Field(j)
			gormTag := fieldType.Field(j).Tag.Get("gorm")
			fieldTag := GetFieldName(gormTag)
			if _, ok := updateFieldMap[fieldTag]; !ok {
				continue
			}
			var temp string
			switch elem.Kind() {
			case reflect.Int64:
				temp = strconv.FormatInt(elem.Int(), 10)
			case reflect.Int:
				temp = strconv.FormatInt(elem.Int(), 10)
			case reflect.Int8:
				temp = strconv.FormatInt(elem.Int(), 10)
			case reflect.Int16:
				temp = strconv.FormatInt(elem.Int(), 10)
			case reflect.String:
				if strings.Contains(elem.String(), "'") {
					temp = fmt.Sprintf("'%v'", strings.ReplaceAll(elem.String(), "'", "\\'"))
				} else {
					temp = fmt.Sprintf("'%v'", elem.String())
				}
			case reflect.Float64:
				temp = strconv.FormatFloat(elem.Float(), 'f', -1, 64)
			case reflect.Bool:
				temp = strconv.FormatBool(elem.Bool())
			default:
				continue
				//return nil, errors.New("type conversion error, param is :" + fieldType.Field(j).Tag.Get("json"))
			}

			if strings.EqualFold(fieldTag, "id") {
				id, err := strconv.ParseInt(temp, 10, 64)
				if err != nil {
					return nil, err
				}
				// id 的合法性校验
				if id < 1 {
					return nil, errors.New("this structure should have a primary key and gt 0")
				}
				IDList = append(IDList, temp)
				continue
			}

			valueList := append(updateMap[fieldTag], temp)
			updateMap[fieldTag] = valueList
		}
	}

	length := len(IDList)
	size := 200
	SQLQuantity := getSQLQuantity(length, size)
	var SQLArray []string
	k := 0

	for i := 0; i < SQLQuantity; i++ {
		count := 0

		var record bytes.Buffer
		record.WriteString("UPDATE " + tableName + " SET ")

		for fieldName, fieldValueList := range updateMap {
			record.WriteString(fieldName)
			record.WriteString(" = CASE " + "id")

			for j := k; j < len(IDList) && j < len(fieldValueList) && j < size+k; j++ {
				record.WriteString(" WHEN " + IDList[j] + " THEN " + fieldValueList[j])
			}
			count++
			if count < len(updateMap) {
				record.WriteString(" END, ")
			}
		}

		record.WriteString(" END WHERE ")
		record.WriteString("id" + " IN (")
		min := size + k
		if len(IDList) < min {
			min = len(IDList)
		}
		record.WriteString(strings.Join(IDList[k:min], ","))
		record.WriteString(");")

		k += size
		SQLArray = append(SQLArray, record.String())
	}

	return SQLArray, nil
}

func getSQLQuantity(length, size int) int {
	SQLQuantity := int(math.Ceil(float64(length) / float64(size)))
	return SQLQuantity
}

func GetFieldName(fieldTag string) string {
	fieldTagArr := strings.Split(fieldTag, ":")
	if len(fieldTagArr) == 0 {
		return ""
	}

	fieldName := fieldTagArr[len(fieldTagArr)-1]

	return fieldName
}
