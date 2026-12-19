package fields

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/go-go-golems/glazed/pkg/helpers/cast"
	"github.com/pkg/errors"
)

// RenderValue renders the given value to string so that it can be parsed as a cobra command line flag.
// A stringArray or keyValue value with several items cannot be passed as one flag value
// (each occurrence is one item); use RenderValues to get one string per occurrence.
// TODO(manuel, 2023-09-09) Refactor rendering of values to strings that can be parsed.
// This is only applicable to parsing using cobra, but really we now have many more ways of parsing
// a flag out of a string, among which GET query and FORM input fields.
func RenderValue(type_ Type, value interface{}) (string, error) {
	switch type_ {
	case TypeString,
		TypeStringFromFile,
		TypeStringFromFiles,
		TypeChoice:
		s, ok := value.(string)
		if !ok {
			return "", errors.Errorf("expected string, got %T", value)
		}
		return s, nil

	case TypeSecret:
		s, ok := value.(string)
		if !ok {
			return "", errors.Errorf("expected string, got %T", value)
		}

		return redactStringValue(s), nil

	case TypeObjectListFromFiles,
		TypeObjectListFromFile,
		TypeObjectFromFile:
		return fmt.Sprintf("%v", value), nil

	case TypeFile:
		f, ok := value.(*FileData)
		if !ok {
			return "", errors.Errorf("expected *FileData, got %T", value)
		}
		return f.AbsolutePath, nil

	case TypeFileList:
		l, ok := cast.CastList2[*FileData, interface{}](value)
		if !ok {
			return "", errors.Errorf("expected []*FileData, got %T", value)
		}
		s := []string{}
		for _, f := range l {
			s = append(s, f.AbsolutePath)
		}
		return strings.Join(s, ","), nil

	case TypeDate:
		switch v := value.(type) {
		case string:
			return v, nil
		case time.Time:
			return v.Format(time.RFC3339), nil
		default:
			return "", errors.Errorf("expected string or time.Time, got %T", value)
		}

	case TypeKeyValue:
		m, ok := cast.CastInterfaceToStringMap[string, interface{}](value)
		if !ok {
			return "", errors.Errorf("expected map[string]string, got %T", value)
		}
		s := []string{}
		for k, v := range m {
			s = append(s, k+":"+v)
		}
		return strings.Join(s, ","), nil

	case TypeInteger:
		v, ok := cast.CastNumberInterfaceToInt[int64](value)
		if !ok {
			return "", errors.Errorf("expected int, got %T", value)
		}
		return fmt.Sprintf("%d", v), nil

	case TypeFloat:
		v, ok := cast.CastNumberInterfaceToFloat[float64](value)
		if !ok {
			return "", errors.Errorf("expected float, got %T", v)
		}
		return fmt.Sprintf("%f", v), nil

	case TypeBool:
		v, ok := value.(bool)
		if !ok {
			return "", errors.Errorf("expected bool, got %T", value)
		}
		if v {
			return "true", nil
		}
		return "false", nil

	case TypeStringListFromFiles,
		TypeStringListFromFile,
		TypeStringList,
		TypeStringArray,
		TypeChoiceList:
		l, err := cast.CastListToStringList(value)
		if err != nil {
			return "", errors.Errorf("expected []string, got %T", value)
		}
		return strings.Join(l, ","), nil

	case TypeIntegerList:
		l, ok := cast.CastListToIntList2[int64](value)
		if !ok {
			return "", errors.Errorf("expected []interface{}, got %T", value)
		}
		s := []string{}
		for _, i := range l {
			s = append(s, fmt.Sprintf("%d", i))
		}
		return strings.Join(s, ","), nil

	case TypeFloatList:
		l, ok := cast.CastListToFloatList2[float64](value)
		if !ok {
			return "", errors.Errorf("expected []interface{}, got %T", value)
		}
		s := []string{}
		for _, i := range l {
			s = append(s, fmt.Sprintf("%f", i))
		}
		return strings.Join(s, ","), nil
	}

	return "", errors.Errorf("unknown type %s", type_)
}

// RenderValues renders a value as the strings that reproduce it on a cobra command line,
// one per flag occurrence: one per item for stringArray, one key=value per pair for
// keyValue (sorted by key), and the single RenderValue string for every other type.
func RenderValues(type_ Type, value interface{}) ([]string, error) {
	//exhaustive:ignore
	switch type_ {
	case TypeStringArray:
		l, err := cast.CastListToStringList(value)
		if err != nil {
			return nil, errors.Errorf("expected []string, got %T", value)
		}
		return l, nil

	case TypeKeyValue:
		m, ok := cast.CastInterfaceToStringMap[string, interface{}](value)
		if !ok {
			return nil, errors.Errorf("expected map[string]string, got %T", value)
		}
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		ret := make([]string, 0, len(keys))
		for _, k := range keys {
			// key=value: the pair splits at its first "=", so a value may contain "=" and ":"
			ret = append(ret, k+"="+m[k])
		}
		return ret, nil

	default:
		s, err := RenderValue(type_, value)
		if err != nil {
			return nil, err
		}
		return []string{s}, nil
	}
}
