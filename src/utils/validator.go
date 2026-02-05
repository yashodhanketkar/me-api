package utils

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
)

func Validator(v any) error {
	val := reflect.ValueOf(v)

	if val.Kind() == reflect.Pointer {
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		return errors.New("not a struct")
	}

	typ := val.Type()

	for i := range val.NumField() {
		field := val.Field(i)
		fieldType := typ.Field(i)

		tag := fieldType.Tag.Get("validate")
		if tag == "" {
			continue
		}

		rules := strings.SplitSeq(tag, ",")

		for rule := range rules {
			switch rule {
			case "required":
				if isZero(field) {
					return fmt.Errorf("field %s is required", fieldType.Name)
				}
			}
		}
	}

	return nil
}

func isZero(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String:
		return v.Len() == 0

	case reflect.Slice, reflect.Array, reflect.Map:
		return v.Len() == 0

	case reflect.Int, reflect.Int32, reflect.Int64:
		return v.Int() == 0

	case reflect.Float32, reflect.Float64:
		return v.Float() == 0

	case reflect.Bool:
		return !v.Bool()

	case reflect.Struct:
		return reflect.DeepEqual(
			v.Interface(),
			reflect.Zero(v.Type()).Interface(),
		)

	default:
		return false
	}
}
