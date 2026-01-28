package main

import (
	"encoding/json"
	"fmt"
	"reflect"
)

func main() {

	input := `{
		"name" : "Tolexo Online Pvt. Ltd",
		"age_in_years" : 8.5,
		"origin" : "Noida",
		"head_office" : "Noida, Uttar Pradesh",
		"address" : [
			{
				"street" : "91 Springboard",
				"landmark" : "Axis Bank",
				"city" : "Noida",
				"pincode" : 201301,
				"state" : "Uttar Pradesh"
			},
			{
				"street" : "91 Springboard",
				"landmark" : "Axis Bank",
				"city" : "Noida",
				"pincode" : 201301,
				"state" : "Uttar Pradesh"
			}
		],
		"sponsers" : {
			"name" : "One"
		},
		"revenue" : "19.8 million$",
		"no_of_employee" : 630,
		"str_text": ["one","two"],
		"int_text" : [1,3,4]
	}`

	var data map[string]interface{}
	err := json.Unmarshal([]byte(input), &data)
	if err != nil {
		panic(err)
	}

	res_value(data)
}

func res_value(value interface{}) {
	val := reflect.ValueOf(value)
	typ := reflect.TypeOf(value)

	switch val.Kind() {

	case reflect.Map:
		fmt.Println("Type:", typ, ", Value: MAP")
		for _, key := range val.MapKeys() {
			fmt.Println("Key:", key.Interface())
			res_value(val.MapIndex(key).Interface())
		}

	case reflect.Slice:
		fmt.Println("Type:", typ, ",Value:SLICE")
		for ind := 0; ind < val.Len(); ind++ {
			fmt.Println("Index:", ind)
			res_value(val.Index(ind).Interface())
		}

	default:
		fmt.Println("Type:", typ, ",Value:", value)
	}
}

