package fileworker

import (
	"bufio"
	"fmt"
	jsoniter "github.com/json-iterator/go"
	"go.uber.org/zap"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time_app/infra/logger"
	"time_app/internal/domain/model"
	"time_app/internal/utils"
)

type modelType interface {
	model.Interval | model.Category | model.User
}

type FileWorkerImpl[T modelType] struct{}

type FileWorker[T modelType] interface {
	Read(ch chan []interface{}, fileName string, filePath string)
	GetFilePath(filename string)
}

func (fw *FileWorkerImpl[T]) GetFilePath(filename string) (string, error) {
	rootDir := utils.GetRootDir()
	var foundPath string

	err := filepath.WalkDir(rootDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Name() == filename {
			foundPath = path
			return filepath.SkipDir
		}
		return nil
	})

	if err != nil {
		return "", err
	}
	if foundPath == "" {
		return "", fmt.Errorf("файл '%s' не найден", filename)
	}
	return foundPath, nil
}

// Read file
func (fw *FileWorkerImpl[T]) Read(ch chan []T, filePath string) {
	file, err := os.Open(filePath)
	if err != nil {
		logger.LoggerInstance.Error("Opening file error",
			zap.Error(err),
			zap.String("File path", filePath),
		)
	}
	defer file.Close()

	reader := bufio.NewReader(file)
	var currentObject strings.Builder
	inObject := false

	batchSize := 100_000
	insertList := make([]T, 0, batchSize)
	if len(insertList) == batchSize {
		ch <- insertList
	}

	var json = jsoniter.ConfigCompatibleWithStandardLibrary

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}

		for _, char := range line {
			switch char {
			case '{':
				if !inObject {
					inObject = true
					currentObject.Reset()
				}
				currentObject.WriteRune(char)
			case '}':
				if inObject {
					currentObject.WriteRune(char)
					// strct := toModel[T](currentObject.String())
					var item T
					err := json.Unmarshal([]byte(currentObject.String()), &item)
					if err != nil {
						logger.LoggerInstance.Error("Unmarshal error", zap.Error(err))
					}
					insertList = append(insertList, item)
					inObject = false
				}
			default:
				if inObject {
					currentObject.WriteRune(char)
				}

			}

		}

	}

}

func toModel[T any](rawObject string) T {
	var res T
	ptr := reflect.New(reflect.TypeOf(res)).Interface().(*T)
	objValue := reflect.ValueOf(ptr).Elem()
	objType := objValue.Type()

	rawObject = strings.Trim(rawObject, "{}")

	for _, i := range strings.Split(rawObject, ",") {
		k, v, ok := strings.Cut(i, ":")
		if !ok {
			logger.LoggerInstance.Error("Separate : not found")
			continue
		}
		k = strings.TrimSpace(k)
		k = strings.Trim(k, `"`)
		v = strings.TrimSpace(v)
		v = strings.Trim(v, `"`)

		var field reflect.StructField
		found := false
		for i := 0; i < objType.NumField(); i++ {
			field = objType.Field(i)
			if bsonTag := field.Tag.Get("bson"); bsonTag == k {
				found = true
				break
			}
		}

		if found {
			fieldValue := objValue.FieldByName(field.Name)
			if fieldValue.IsValid() && fieldValue.CanSet() {
				switch fieldValue.Kind() {
				case reflect.String:
					fieldValue.SetString(v)
				case reflect.Int64:
					if intValue, err := strconv.ParseInt(v, 10, 64); err == nil {
						fieldValue.SetInt(intValue)
					}
				case reflect.Bool:
					if boolValue, err := strconv.ParseBool(v); err == nil {
						fieldValue.SetBool(boolValue)
					}
				case reflect.Ptr:
					if fieldValue.Type().Elem().Kind() == reflect.Int64 {
						if v == "null" {
							fieldValue.Set(reflect.Zero(fieldValue.Type()))
						} else {
							if intValue, err := strconv.ParseInt(v, 10, 64); err == nil {
								ptr := new(int64)
								*ptr = intValue
								fieldValue.Set(reflect.ValueOf(ptr))
							}
						}
					}
				}
			}
		}
	}

	return *ptr
}
