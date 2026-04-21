package httpx

import (
	"encoding/json"
	"fmt"
	"github.com/go-resty/resty/v2"
	"github.com/pkg/errors"
	"io/ioutil"
	"net/http"
)

// GetJSON fetches a page and parses it as JSON. The parsed result will be
// stored into the `v`. The variable `v` must be a pointer to a type that can be
// unmarshalled from JSON.
//
// Example:
//
//	client := &http.Client{}
//	var resp struct { IP string }
//	if err := util.GetJSON(client, "http://api.ipify.org/?format=json", &resp); err != nil {
//		return errors.Trace(err)
//	}
//	fmt.Println(resp.IP)
func GetJSON(client *http.Client, url string, v interface{}) error {
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			return err
		}
		return errors.Errorf("get %s http status code != 200, message %s", url, string(body))
	}

	return json.NewDecoder(resp.Body).Decode(v)
}

func Get(url string, headers map[string]string, params map[string]string, v interface{}) error {
	resp, err := resty.New().R().SetQueryParams(params).SetHeaders(headers).Get(url)

	fmt.Println(resp)

	return err
}


