package fileworker

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time_app/infra/logger"
	"time_app/internal/domain/model"
	"time_app/internal/utils"

	jsoniter "github.com/json-iterator/go"
	"go.uber.org/zap"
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

// 140ms 1.24s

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

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)

	currentObject := bytes.NewBuffer(make([]byte, 0, 2*1024))
	inObject := false

	batchSize := 100_000
	insertList := make([]T, batchSize)
	indx := 0

	genericPool := sync.Pool{
		New: func() interface{} { return new(T) },
	}

	var json = jsoniter.ConfigCompatibleWithStandardLibrary

	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case strings.Contains(line, "]") || strings.Contains(line, "["):
			continue
		case strings.Contains(line, "{"):
			if !inObject {
				inObject = true
				currentObject.Reset()
			}
			currentObject.WriteString(line)
		case strings.Contains(line, "}"):
			if inObject {

				currentObject.WriteString("}")
				item := genericPool.Get().(*T)
				err := json.Unmarshal(currentObject.Bytes(), item)
				if err != nil {
					logger.LoggerInstance.Error("Unmarshal error", zap.Error(err))
				}
				insertList[indx] = *item
				indx++
				if indx == batchSize {
					ch <- insertList[:indx]
					insertList = make([]T, batchSize)
					indx = 0
				}
				*item = *new(T)
				genericPool.Put(item)

				inObject = false
				currentObject.Reset()
			}
		default:
			if inObject {
				currentObject.WriteString(line)
			}

		}

	}

	if indx > 0 {
		ch <- insertList[:indx]
	}
}

// func toModel[T any](rawObject string) T {
// 	var res T
// 	ptr := reflect.New(reflect.TypeOf(res)).Interface().(*T)
// 	objValue := reflect.ValueOf(ptr).Elem()
// 	objType := objValue.Type()

// 	rawObject = strings.Trim(rawObject, "{}")

// 	for _, i := range strings.Split(rawObject, ",") {
// 		k, v, ok := strings.Cut(i, ":")
// 		if !ok {
// 			logger.LoggerInstance.Error("Separate : not found")
// 			continue
// 		}
// 		k = strings.TrimSpace(k)
// 		k = strings.Trim(k, `"`)
// 		v = strings.TrimSpace(v)
// 		v = strings.Trim(v, `"`)

// 		var field reflect.StructField
// 		found := false
// 		for i := 0; i < objType.NumField(); i++ {
// 			field = objType.Field(i)
// 			if bsonTag := field.Tag.Get("bson"); bsonTag == k {
// 				found = true
// 				break
// 			}
// 		}

// 		if found {
// 			fieldValue := objValue.FieldByName(field.Name)
// 			if fieldValue.IsValid() && fieldValue.CanSet() {
// 				switch fieldValue.Kind() {
// 				case reflect.String:
// 					fieldValue.SetString(v)
// 				case reflect.Int64:
// 					if intValue, err := strconv.ParseInt(v, 10, 64); err == nil {
// 						fieldValue.SetInt(intValue)
// 					}
// 				case reflect.Bool:
// 					if boolValue, err := strconv.ParseBool(v); err == nil {
// 						fieldValue.SetBool(boolValue)
// 					}
// 				case reflect.Ptr:
// 					if fieldValue.Type().Elem().Kind() == reflect.Int64 {
// 						if v == "null" {
// 							fieldValue.Set(reflect.Zero(fieldValue.Type()))
// 						} else {
// 							if intValue, err := strconv.ParseInt(v, 10, 64); err == nil {
// 								ptr := new(int64)
// 								*ptr = intValue
// 								fieldValue.Set(reflect.ValueOf(ptr))
// 							}
// 						}
// 					}
// 				}
// 			}
// 		}
// 	}

// 	return *ptr
// }
