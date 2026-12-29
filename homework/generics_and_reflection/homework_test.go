package main

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// go test -v homework_test.go

type Person struct {
	Name    string `properties:"name"`
	Address string `properties:"address,omitempty"`
	Age     int    `properties:"age"`
	Married bool   `properties:"married"`
}

func SkipValue(parts []string, reflectVal reflect.Value) bool {
	return len(parts) > 1 && parts[1] == "omitempty" && reflectVal.IsZero()
}

func Serialize(person Person) string {
	// need to implement

	tag := reflect.TypeOf(person)
	val := reflect.ValueOf(person)
	lengthStruct := tag.NumField()
	var result []string
	for idx := 0; idx < lengthStruct; idx++ {
		tagProperty := tag.Field(idx).Tag.Get("properties")
		valueProperty := val.Field(idx)
		parts := strings.Split(tagProperty, ",")
		if SkipValue(parts, valueProperty) {
			continue
		}
		line := parts[0] + "=" + fmt.Sprint(valueProperty.Interface())
		result = append(result, line)

	}
	return strings.Join(result, "\n")
}

func TestSerialization(t *testing.T) {
	tests := map[string]struct {
		person Person
		result string
	}{
		"test case with empty fields": {
			result: "name=\nage=0\nmarried=false",
		},
		"test case with fields": {
			person: Person{
				Name:    "John Doe",
				Age:     30,
				Married: true,
			},
			result: "name=John Doe\nage=30\nmarried=true",
		},
		"test case with omitempty field": {
			person: Person{
				Name:    "John Doe",
				Age:     30,
				Married: true,
				Address: "Paris",
			},
			result: "name=John Doe\naddress=Paris\nage=30\nmarried=true",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			result := Serialize(test.person)
			assert.Equal(t, test.result, result)
		})
	}
}
