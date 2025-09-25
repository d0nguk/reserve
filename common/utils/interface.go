package utils

import (
	"encoding/json"
	Schemas "reserve_backend/common/structs/schemas"
)

func ConvertStructToInterface[T Schemas.ALL_SCHEMA](obj T) (map[string]interface{}, error) {
	var interfaceItem map[string]interface{}
	marshalObj, _ := json.Marshal(obj)
	unmarshalErr := json.Unmarshal(marshalObj, &interfaceItem)

	return interfaceItem, unmarshalErr
}

func ConvertStructToInterfaceSlice[T Schemas.ALL_SCHEMA](s []T) ([]map[string]interface{}, error) {
	var interfaceItemSlice []map[string]interface{}

	for _, obj := range s {
		var interfaceItem map[string]interface{}
		marshalObj, _ := json.Marshal(obj)
		unmarshalErr := json.Unmarshal(marshalObj, &interfaceItem)
		if unmarshalErr != nil {
			return nil, unmarshalErr
		}
		interfaceItemSlice = append(interfaceItemSlice, interfaceItem)
	}

	return interfaceItemSlice, nil
}

func ConvertInterfaceToStruct[T Schemas.ALL_SCHEMA](obj map[string]interface{}) (T, error) {
	var document T
	marshalObj, _ := json.Marshal(obj)
	unmarshalErr := json.Unmarshal(marshalObj, &document)

	return document, unmarshalErr
}

func ConvertInterfaceToStructSlice[T Schemas.ALL_SCHEMA](s []map[string]interface{}) ([]T, error) {
	var documentSlice []T

	for _, obj := range s {
		var document T
		marshalObj, _ := json.Marshal(obj)
		unmarshalErr := json.Unmarshal(marshalObj, &document)
		if unmarshalErr != nil {
			return nil, unmarshalErr
		}
		documentSlice = append(documentSlice, document)
	}

	return documentSlice, nil
}
