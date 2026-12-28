package wire

import (
	"encoding/binary"
	"fmt"
	"reflect"
	"time"
)

// The body of a message is the fields of one struct in their order, without names or types: numbers with variable length,
// text and lists with their length plus one before them, where 0 is nil. The receiver alone says what it reads, so nothing
// in a message chooses a type.

var timeType = reflect.TypeFor[time.Time]()

func appendValue(b []byte, v any) []byte { return appendReflect(b, reflect.ValueOf(v)) }

func appendReflect(b []byte, v reflect.Value) []byte {
	if v.Type() == timeType {
		t := v.Interface().(time.Time)
		return binary.AppendVarint(binary.AppendVarint(b, t.Unix()), int64(t.Nanosecond()))
	}
	switch v.Kind() {
	case reflect.Bool:
		if v.Bool() {
			return append(b, 1)
		}
		return append(b, 0)
	case reflect.Int, reflect.Int64:
		return binary.AppendVarint(b, v.Int())
	case reflect.Uint8, reflect.Uint32, reflect.Uint64:
		return binary.AppendUvarint(b, v.Uint())
	case reflect.String:
		return append(binary.AppendUvarint(b, uint64(v.Len())+1), v.String()...)
	case reflect.Slice:
		if v.IsNil() {
			return append(b, 0)
		}
		b = binary.AppendUvarint(b, uint64(v.Len())+1)
		if v.Type().Elem().Kind() == reflect.Uint8 {
			return append(b, v.Bytes()...)
		}
		for i := range v.Len() {
			b = appendReflect(b, v.Index(i))
		}
		return b
	case reflect.Struct:
		for i := range v.NumField() {
			b = appendReflect(b, v.Field(i))
		}
		return b
	}
	panic("wire: no form for " + v.Type().String())
}

// read fills the struct that to points to with the whole of body.
func read(body []byte, to any) error {
	r := reader{left: body}
	r.value(reflect.ValueOf(to).Elem())
	if r.bad || len(r.left) > 0 {
		return fmt.Errorf("%w: no %s", ErrMessage, reflect.TypeOf(to).Elem().Name())
	}
	return nil
}

// reader takes values from the front of left. After bad is set it gives only zeros.
type reader struct {
	left []byte
	bad  bool
}

func (r *reader) value(v reflect.Value) {
	if r.bad {
		return
	}
	if v.Type() == timeType {
		r.time(v)
		return
	}
	switch v.Kind() {
	case reflect.Bool, reflect.Int, reflect.Int64, reflect.Uint8, reflect.Uint32, reflect.Uint64:
		r.number(v)
	case reflect.String:
		v.SetString(string(r.bytes()))
	case reflect.Slice:
		r.slice(v)
	case reflect.Struct:
		for i := range v.NumField() {
			r.value(v.Field(i))
		}
	default:
		panic("wire: no form for " + v.Type().String())
	}
}

func (r *reader) time(v reflect.Value) {
	seconds, nanos := r.int(), r.int()
	r.bad = r.bad || nanos < 0 || nanos >= int64(time.Second)
	if t := time.Unix(seconds, nanos); !r.bad && !t.IsZero() {
		v.Set(reflect.ValueOf(t))
	}
}

// number takes no value that does not fit into v.
func (r *reader) number(v reflect.Value) {
	switch {
	case v.Kind() == reflect.Bool:
		n := r.uint()
		r.bad = r.bad || n > 1
		v.SetBool(n == 1)
	case v.CanInt():
		n := r.int()
		if r.bad = r.bad || v.OverflowInt(n); !r.bad {
			v.SetInt(n)
		}
	default:
		n := r.uint()
		if r.bad = r.bad || v.OverflowUint(n); !r.bad {
			v.SetUint(n)
		}
	}
}

func (r *reader) slice(v reflect.Value) {
	if v.Type().Elem().Kind() == reflect.Uint8 {
		if b := r.bytes(); b != nil {
			v.SetBytes(b)
		}
		return
	}
	n := r.uint()
	if n == 0 {
		return
	}
	// Every element takes at least one byte, so the length of the message bounds the list.
	if n--; n > uint64(len(r.left)) {
		r.bad = true
		return
	}
	v.Set(reflect.MakeSlice(v.Type(), 0, 0))
	for range n {
		element := reflect.New(v.Type().Elem()).Elem()
		if r.value(element); r.bad {
			return
		}
		v.Set(reflect.Append(v, element))
	}
}

// bytes returns a part of the message itself, or nil.
func (r *reader) bytes() []byte {
	n := r.uint()
	if n == 0 {
		return nil
	}
	if n--; n > uint64(len(r.left)) {
		r.bad = true
		return nil
	}
	b := r.left[:n:n]
	r.left = r.left[n:]
	return b
}

func (r *reader) uint() uint64 {
	n, size := binary.Uvarint(r.left)
	return advance(r, n, size)
}

func (r *reader) int() int64 {
	n, size := binary.Varint(r.left)
	return advance(r, n, size)
}

func advance[T int64 | uint64](r *reader, n T, size int) T {
	if size <= 0 || r.bad {
		r.bad = true
		return 0
	}
	r.left = r.left[size:]
	return n
}
