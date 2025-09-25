package utils

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
)

func Post(url string, body map[string]interface{}) (map[string]interface{}, error) {
	parsedBytes, _ := json.Marshal(body)
	emailBuff := bytes.NewBuffer(parsedBytes)

	res, err := http.Post(url, "application/json", emailBuff)
	if err != nil {
		return map[string]interface{}{}, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return map[string]interface{}{}, err
	}

	var ret map[string]interface{} = map[string]interface{}{}
	err = json.Unmarshal(data, &ret)
	if err != nil {
		return map[string]interface{}{
			"res": string(data),
		}, err
	}

	return ret, nil
}

func Get(url string) (map[string]interface{}, error) {
	res, err := http.Get(url)
	if err != nil {
		return map[string]interface{}{}, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return map[string]interface{}{}, err
	}

	var ret map[string]interface{} = map[string]interface{}{}
	err = json.Unmarshal(data, &ret)
	if err != nil {
		return map[string]interface{}{}, err
	}

	return ret, nil
}
