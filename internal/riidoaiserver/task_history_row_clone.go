package riidoaiserver

import "reflect"

// History row structs have immutable unexported fields (display strings and
// time.Time internals). Preserve them exactly while owning all exported mutable
// fields. JSON roundtrips would lose ignored fields and normalize display data.
func cloneHistoryValue(v reflect.Value) reflect.Value {
	out := reflect.New(v.Type()).Elem()
	out.Set(v)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			child := cloneHistoryValue(v.Elem())
			if v.Kind() == reflect.Pointer {
				out = reflect.New(v.Type().Elem())
				out.Elem().Set(child)
			} else {
				out.Set(child)
			}
		}
	case reflect.Slice:
		if !v.IsNil() {
			out = reflect.MakeSlice(v.Type(), v.Len(), v.Len())
			for i := range v.Len() {
				out.Index(i).Set(cloneHistoryValue(v.Index(i)))
			}
		}
	case reflect.Map:
		if !v.IsNil() {
			out = reflect.MakeMapWithSize(v.Type(), v.Len())
			for iter := v.MapRange(); iter.Next(); {
				out.SetMapIndex(iter.Key(), cloneHistoryValue(iter.Value()))
			}
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if out.Field(i).CanSet() {
				out.Field(i).Set(cloneHistoryValue(v.Field(i)))
			}
		}
	case reflect.Array:
		for i := range v.Len() {
			out.Index(i).Set(cloneHistoryValue(v.Index(i)))
		}
	default:
		// Scalars, strings and immutable handles are copied by Set above.
	}
	return out
}
