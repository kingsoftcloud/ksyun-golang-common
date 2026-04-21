package mapper

import (
	"encoding/json"
	"ezone.ksyun.com/ezone/ksyun-online/ksyun-golang-common/util"
	"fmt"
	"io/ioutil"
	"os"
	"path"
	"strings"
)

// / UnmarshalFromString unmarshals v from str.
func UnmarshalFromString(str string, v interface{}) error {
	decoder := json.NewDecoder(strings.NewReader(str))
	if err := unmarshalUseNumber(decoder, v); err != nil {
		return err
	}

	return nil
}

func unmarshalUseNumber(decoder *json.Decoder, v interface{}) error {
	//decoder.UseNumber()
	return decoder.Decode(v)
}

// marshals v into a string.
func ToJson(v interface{}) string {
	if v == nil {
		return ""
	}
	data, err := json.Marshal(v)
	if err != nil {
		return "encode occur error"
	}

	return util.StringUtils.BytesToString(data)
}

// json 反序列化
func FromJson(jsonString string, v interface{}) error {
	b := []byte(jsonString)
	return json.Unmarshal(b, v)
}

func LoadJsonFile(path string, jsonObject interface{}) error {
	buf, err := ioutil.ReadFile(path)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(buf, jsonObject); err != nil {
		return err
	}

	return nil
}

// DumpJson dumps json file.
func DumpJson(jsonObject interface{}, filePath string, perm os.FileMode) error {
	buf, err := json.MarshalIndent(jsonObject, "", "    ")
	if err != nil {
		return fmt.Errorf("marshal err %s", err)
	}

	// mkdir all dir
	dirPath := path.Dir(filePath)
	if err = os.MkdirAll(dirPath, 0755); err != nil {
		return fmt.Errorf("MkdirALl err %s", err.Error())
	}
	return ioutil.WriteFile(filePath, buf, perm)
}

// StructToMap Struct to map.
func StructToMap(structParam interface{}) ([]map[string]interface{}, error) {
	data, err := json.Marshal(structParam)
	if err != nil {
		return nil, fmt.Errorf("encode occur error %s", err)
	}
	newMap := make([]map[string]interface{}, 0)
	err = json.Unmarshal(data, &newMap)
	if err != nil {
		return nil, fmt.Errorf("unmarshal error %s", err)
	}
	return newMap, nil
}
