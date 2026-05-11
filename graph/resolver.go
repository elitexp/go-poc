package graph

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"github.com/99designs/gqlgen/graphql"

	"goravel/app/facades"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

type Resolver struct{}

func HasManyDirective(ctx context.Context, obj any, next graphql.Resolver, table string, foreignKey string, localKey string) (any, error) {
	if obj == nil {
		return next(ctx)
	}

	fieldName := fieldNameFromContext(ctx)
	if fieldName != "" {
		if preloaded, ok := findFieldValue(obj, fieldName); ok {
			if preloaded.Kind() == reflect.Slice && !preloaded.IsNil() {
				return preloaded.Interface(), nil
			}
			if preloaded.Kind() == reflect.Pointer && !preloaded.IsNil() {
				return preloaded.Interface(), nil
			}
			if preloaded.Kind() != reflect.Slice && preloaded.Kind() != reflect.Pointer {
				return preloaded.Interface(), nil
			}
		}
	}

	value := resolveFieldValue(obj, localKey)
	if value == nil {
		if empty := emptySliceForField(obj, fieldName); empty != nil {
			return empty, nil
		}
		return []map[string]any{}, nil
	}

	if dest, ok := newSliceForField(obj, fieldName); ok {
		if err := facades.Orm().Query().Table(table).Where(foreignKey, value).Get(dest.Interface()); err != nil {
			return nil, fmt.Errorf("failed to load %s for %s: %w", table, localKey, err)
		}
		return dest.Elem().Interface(), nil
	}

	var records []map[string]any
	if err := facades.Orm().Query().Table(table).Where(foreignKey, value).Get(&records); err != nil {
		return nil, fmt.Errorf("failed to load %s for %s: %w", table, localKey, err)
	}

	return records, nil
}

func BelongsToDirective(ctx context.Context, obj any, next graphql.Resolver, table string, foreignKey string, ownerKey string) (any, error) {
	if obj == nil {
		return next(ctx)
	}

	fieldName := fieldNameFromContext(ctx)
	if fieldName != "" {
		if preloaded, ok := findFieldValue(obj, fieldName); ok {
			if preloaded.Kind() == reflect.Pointer && !preloaded.IsNil() {
				return preloaded.Interface(), nil
			}
			if preloaded.Kind() != reflect.Pointer && preloaded.IsValid() && preloaded.CanInterface() {
				return preloaded.Interface(), nil
			}
		}
	}

	foreignValue := resolveFieldValue(obj, foreignKey)
	if foreignValue == nil {
		return nil, nil
	}

	if dest, ok := newPointerForField(obj, fieldName); ok {
		if err := facades.Orm().Query().Table(table).Where(ownerKey, foreignValue).First(dest.Interface()); err != nil {
			return nil, fmt.Errorf("failed to load %s for %s: %w", table, foreignKey, err)
		}
		if fieldKind := fieldKindFor(obj, fieldName); fieldKind == reflect.Struct {
			return dest.Elem().Interface(), nil
		}
		return dest.Interface(), nil
	}

	result := map[string]any{}
	if err := facades.Orm().Query().Table(table).Where(ownerKey, foreignValue).First(&result); err != nil {
		return nil, fmt.Errorf("failed to load %s for %s: %w", table, foreignKey, err)
	}

	return result, nil
}

func resolveFieldValue(obj any, field string) any {
	if fieldValue, ok := findFieldValue(obj, field); ok {
		return fieldValue.Interface()
	}
	return nil
}

func findFieldValue(obj any, field string) (reflect.Value, bool) {
	if obj == nil || field == "" {
		return reflect.Value{}, false
	}

	value := reflect.ValueOf(obj)
	if value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return reflect.Value{}, false
		}
		value = value.Elem()
	}

	if value.Kind() != reflect.Struct {
		return reflect.Value{}, false
	}

	for i := 0; i < value.NumField(); i++ {
		fieldType := value.Type().Field(i)
		if !fieldType.IsExported() {
			continue
		}
		if !matchesField(fieldType, field) {
			continue
		}
		return value.Field(i), true
	}

	return reflect.Value{}, false
}

func newSliceForField(obj any, field string) (reflect.Value, bool) {
	fieldValue, ok := findFieldValue(obj, field)
	if !ok || fieldValue.Kind() != reflect.Slice {
		return reflect.Value{}, false
	}

	return reflect.New(fieldValue.Type()), true
}

func emptySliceForField(obj any, field string) any {
	fieldValue, ok := findFieldValue(obj, field)
	if !ok || fieldValue.Kind() != reflect.Slice {
		return nil
	}

	return reflect.MakeSlice(fieldValue.Type(), 0, 0).Interface()
}

func newPointerForField(obj any, field string) (reflect.Value, bool) {
	fieldValue, ok := findFieldValue(obj, field)
	if !ok {
		return reflect.Value{}, false
	}

	if fieldValue.Kind() == reflect.Pointer {
		return reflect.New(fieldValue.Type().Elem()), true
	}
	if fieldValue.Kind() == reflect.Struct {
		return reflect.New(fieldValue.Type()), true
	}

	return reflect.Value{}, false
}

func fieldKindFor(obj any, field string) reflect.Kind {
	fieldValue, ok := findFieldValue(obj, field)
	if !ok {
		return reflect.Invalid
	}
	return fieldValue.Kind()
}

func fieldNameFromContext(ctx context.Context) string {
	field := graphql.GetFieldContext(ctx)
	if field == nil || field.Field.Field == nil {
		return ""
	}
	return field.Field.Name
}

func matchesField(field reflect.StructField, name string) bool {
	if field.Name == name {
		return true
	}

	jsonTag := field.Tag.Get("json")
	jsonTag = strings.Split(jsonTag, ",")[0]
	if jsonTag != "" && jsonTag != "-" && jsonTag == name {
		return true
	}

	gormTag := field.Tag.Get("gorm")
	if gormTag == "" {
		return false
	}

	for _, part := range strings.Split(gormTag, ";") {
		key, value, ok := strings.Cut(part, ":")
		if ok && key == "column" && value == name {
			return true
		}
	}

	return false
}
