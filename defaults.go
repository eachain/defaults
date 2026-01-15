package defaults

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"time"
	"unsafe"
)

type Default[T any] struct {
	shadow *shadowType
	typ    reflect.Type  // shadow type
	value  reflect.Value // shadow value
}

func New[T any](opts ...Option) (*Default[T], error) {
	shadow, typ, err := apply(opts...).makeShadowType(reflect.TypeFor[T]())
	if err != nil {
		return nil, err
	}
	return &Default[T]{
		shadow: shadow,
		typ:    typ,
	}, nil
}

// Shadow 返回一个类似T的结构，用于解码，如json.Unmarshal等。
func (dft *Default[T]) Shadow() any {
	if dft.value.Kind() == reflect.Invalid {
		dft.value = reflect.New(dft.typ)
	}
	return dft.value.Interface()
}

// Fill 返回一个填充默认值的T。
// 如果 [Default.Shadow] 被用于解码，优先用解码的值，
// 没有被解码的字段用默认值填充。
func (dft *Default[T]) Fill() (t T, err error) {
	if dft.value.IsValid() {
		err = dft.fill(dft.shadow, unsafe.Pointer(&t), dft.value.UnsafePointer())
	} else {
		err = dft.fill(dft.shadow, unsafe.Pointer(&t), nil)
	}
	return
}

// Reset 重置Shadow状态。
func (dft *Default[T]) Reset() {
	dft.value = reflect.Value{}
}

// Fill 返回一个所有字段用默认值填充的*T。
func Fill[T any](opts ...Option) (t T, err error) {
	dft, err := New[T](opts...)
	if err != nil {
		return
	}
	return dft.Fill()
}

func Must[T any](t T, err error) T {
	if err != nil {
		panic(err)
	}
	return t
}

type options struct {
	tag   string
	parse map[reflect.Type]func(string) (any, error)

	onNilTag  string
	omitOnNil bool // on_nil tag value, accept: "new", "omit", default "new"

	structCache map[reflect.Type]*shadowType
}

type Option interface {
	apply(*options)
}

type applyFunc func(*options)

func (f applyFunc) apply(opts *options) {
	f(opts)
}

// WithStructTag 设置读取的struct tag，默认为"default"。
func WithStructTag(tag string) Option {
	return applyFunc(func(opts *options) {
		opts.tag = tag
	})
}

type ParseFunc[T any] func(string) (T, error)

// WithParseFunc 设置如何解析默认值。后面的ParseFunc会覆盖前面的。
//
// ParseFunc使用规则：
//   - 优先精准匹配，比如int类型字段优先匹配ParseFunc[int]；
//   - 如果字段类型为指针，会匹配非指针解析规则，比如*int类型字段匹配到ParseFunc[int]；
//   - 如果字段类型为非指针，会匹配指针解析规则，比如int类型字段匹配到ParseFunc[*int]；
//   - 没有找到匹配的解析规则，报错。
//
// 注意：如果某个字段有默认值，则不会继续给该字段的子结构设置默认值。
// 例如：
//
//	type A struct {
//		B B `default:"C:111"`
//	}
//	type B struct {
//		C int `default:"123"`
//		D int `default:"456"`
//	}
//
// A.B只给C设置了默认值，没有给D设置默认值，(*Default).Fill的结果A.B.D=0，并不是想象中的456。
// 这是由于给A.B设置默认值时，defaults会默认调用者已经自主控制了如何给完整的A.B赋与默认值。
//
// 如果需要继续给子结构设置默认值，考虑使用 [Through] 。
func WithParseFunc[T any](parse ParseFunc[T]) Option {
	return applyFunc(func(opts *options) {
		if opts.parse == nil {
			opts.parse = make(map[reflect.Type]func(string) (any, error))
		}
		opts.parse[reflect.TypeFor[T]()] = func(s string) (any, error) {
			return parse(s)
		}
	})
}

func ParseTime(layout string) ParseFunc[time.Time] {
	return func(s string) (time.Time, error) {
		return time.Parse(layout, s)
	}
}

func ParseJSON[T any]() ParseFunc[T] {
	return func(s string) (t T, err error) {
		err = json.Unmarshal([]byte(s), &t)
		return
	}
}

// WithOnNilTag 设置遇到空指针时读取的struct tag。
// tag的可选值有：
//   - "new"：默认值，表示指针为空时，生成一个新的对象；
//   - "omit"：指针为空时，忽略，操持指针为空的状态。
func WithOnNilTag(tag string) Option {
	return applyFunc(func(opts *options) {
		opts.onNilTag = tag
	})
}

func apply(opts ...Option) *options {
	o := new(options)
	for _, opt := range defaultOptions {
		opt.apply(o)
	}
	for _, opt := range opts {
		opt.apply(o)
	}
	return o
}

// Decode 解码并填充默认值。
func Decode[T any](decode func(any) error, opts ...Option) (t T, err error) {
	dft, err := New[T](opts...)
	if err != nil {
		return
	}
	err = decode(dft.Shadow())
	if err != nil {
		return
	}
	return dft.Fill()
}

// Through 用于给子结构设置默认值。
// [Default] 遇到标有"default"的字段时，将停止给该字段的子结构设置默认值。
// Through用另外一个Default对象，以 [Decode] 的方式继续给子结构设置默认值。
func Through[T any](decode func(defaultTagValue string, value any) error, opts ...Option) (ParseFunc[T], error) {
	dft, err := New[T](opts...)
	if err != nil {
		return nil, err
	}
	return func(s string) (_ T, err error) {
		dft.Reset()
		err = decode(s, dft.Shadow())
		if err != nil {
			return
		}
		return dft.Fill()
	}, nil
}

type shadowType struct {
	tt reflect.Type
	st reflect.Type // shadow type

	newDft func() (unsafe.Pointer, error)

	elem   *shadowType        // for Array, Map, Pointer, or Slice
	fields []*structFieldType // for Struct

	omitOnNil bool // only for Pointer
}

type structFieldType struct {
	name string
	toff uintptr
	soff uintptr
	typ  *shadowType
}

func (opts *options) newShadowType(typ reflect.Type) *shadowType {
	return &shadowType{
		tt:        typ,
		omitOnNil: opts.omitOnNil,
	}
}

func (opts *options) makeShadowType(typ reflect.Type) (*shadowType, reflect.Type, error) {
	shadow := opts.newShadowType(typ)
	st, err := opts.makeTypeOf(typ, shadow)
	if err != nil {
		return nil, nil, err
	}
	return shadow, st, nil
}

func (opts *options) makeTypeOf(typ reflect.Type, shadow *shadowType) (reflect.Type, error) {
	switch typ.Kind() {
	case reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64,
		reflect.Complex64, reflect.Complex128,
		reflect.String:
		shadow.st = reflect.PointerTo(typ)
		return shadow.st, nil

	case reflect.Func,
		reflect.Chan,
		reflect.Interface,
		reflect.UnsafePointer:
		shadow.st = typ
		return typ, nil

	case reflect.Array:
		return opts.makeArray(typ, shadow)

	case reflect.Map:
		return opts.makeMap(typ, shadow)

	case reflect.Pointer:
		return opts.makePointer(typ, shadow)

	case reflect.Slice:
		return opts.makeSlice(typ, shadow)

	case reflect.Struct:
		return opts.makeStruct(typ, shadow)
	}

	return nil, fmt.Errorf("defaults: unsupported type: %v", typ)
}

func (dft *Default[T]) fill(st *shadowType, dst, src unsafe.Pointer) error {
	switch st.tt.Kind() {
	case reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64,
		reflect.Complex64, reflect.Complex128,
		reflect.String:
		if st.st == st.tt {
			unsafeCopy(dst, src, int(st.tt.Size()))
			return nil
		}
		setted := src != nil && *(*unsafe.Pointer)(src) != nil
		if setted {
			unsafeCopy(dst, *(*unsafe.Pointer)(src), int(st.tt.Size()))
			return nil
		}
		return fillDefault(st, dst)

	case reflect.Func,
		reflect.Chan,
		reflect.Interface,
		reflect.UnsafePointer:
		if src == nil {
			return fillDefault(st, dst)
		}
		unsafeCopy(dst, src, int(st.tt.Size()))
		return nil

	case reflect.Array:
		return dft.fillArray(st, dst, src)

	case reflect.Map:
		return dft.fillMap(st, dst, src)

	case reflect.Pointer:
		return dft.fillPointer(st, dst, src)

	case reflect.Slice:
		return dft.fillSlice(st, dst, src)

	case reflect.Struct:
		return dft.fillStruct(st, dst, src)

	default:
		return fmt.Errorf("defaults: unsupported fill type: %v", st.tt)
	}
}

func fillDefault(st *shadowType, dst unsafe.Pointer) error {
	if st.newDft == nil {
		return nil
	}
	src, err := st.newDft()
	if err != nil {
		return err
	}
	unsafeCopy(dst, src, int(st.tt.Size()))
	return nil
}

// if elem is the unsupported type(eg. func, chan) or basic type(like int, string)
func isOriginal(elem, typ reflect.Type) bool {
	return (elem == typ || elem == reflect.PointerTo(typ)) // && typ.Kind() != reflect.Array
}

func (opts *options) makeArray(typ reflect.Type, shadow *shadowType) (reflect.Type, error) {
	shadow.elem = opts.newShadowType(typ.Elem())
	elem, err := opts.makeTypeOf(typ.Elem(), shadow.elem)
	if err != nil {
		return nil, err
	}

	if isOriginal(elem, typ.Elem()) {
		shadow.st = reflect.PointerTo(typ)
		shadow.elem.st = typ.Elem()
	} else {
		shadow.st = reflect.PointerTo(reflect.ArrayOf(typ.Len(), elem))
	}
	return shadow.st, nil
}

func (dft *Default[T]) fillArray(st *shadowType, dst, src unsafe.Pointer) error {
	if st.st == st.tt {
		unsafeCopy(dst, src, int(st.tt.Size()))
		return nil
	}
	setted := src != nil && *(*unsafe.Pointer)(src) != nil
	if setted {
		src = *(*unsafe.Pointer)(src)
		for i := range st.tt.Len() {
			d := unsafe.Add(dst, i*int(st.elem.tt.Size()))
			s := unsafe.Add(src, i*int(st.elem.st.Size()))
			err := dft.fill(st.elem, d, s)
			if err != nil {
				return err
			}
		}
		return nil
	}
	if st.newDft != nil {
		return fillDefault(st, dst)
	}
	for i := 0; i < st.tt.Len(); i++ {
		err := dft.fill(st.elem, unsafe.Add(dst, i*int(st.elem.tt.Size())), nil)
		if err != nil {
			return err
		}
	}
	return nil
}

func (opts *options) makeMap(typ reflect.Type, shadow *shadowType) (reflect.Type, error) {
	shadow.elem = opts.newShadowType(typ.Elem())
	elem, err := opts.makeTypeOf(typ.Elem(), shadow.elem)
	if err != nil {
		return nil, err
	}
	if isOriginal(elem, typ.Elem()) {
		shadow.st = typ
		shadow.elem.st = typ.Elem()
	} else {
		shadow.st = reflect.MapOf(typ.Key(), elem)
	}
	return shadow.st, nil
}

func (dft *Default[T]) fillMap(st *shadowType, dst, src unsafe.Pointer) error {
	if src == nil {
		return fillDefault(st, dst)
	}
	sm := reflect.NewAt(st.st, src).Elem()
	if sm.IsNil() {
		return fillDefault(st, dst)
	}
	if st.tt == st.st {
		unsafeCopy(dst, src, int(st.tt.Size()))
		return nil
	}
	pointer := reflect.New(st.elem.st)
	dt := reflect.NewAt(st.tt, dst).Elem()
	if dt.IsNil() {
		dt.Set(reflect.MakeMap(st.tt))
	}
	iter := sm.MapRange()
	for iter.Next() {
		key, value := iter.Key(), iter.Value()
		pointer.Elem().Set(value)
		elem := reflect.New(st.elem.tt)
		err := dft.fill(st.elem, elem.UnsafePointer(), pointer.UnsafePointer())
		if err != nil {
			return err
		}
		dt.SetMapIndex(key, elem.Elem())
	}
	return nil
}

func (opts *options) makePointer(typ reflect.Type, shadow *shadowType) (reflect.Type, error) {
	shadow.elem = opts.newShadowType(typ.Elem())
	elem, err := opts.makeTypeOf(typ.Elem(), shadow.elem)
	if err != nil {
		return nil, err
	}
	if isOriginal(elem, typ.Elem()) {
		shadow.st = typ
		shadow.elem.st = typ.Elem()
	} else {
		shadow.st = reflect.PointerTo(elem)
	}
	return shadow.st, nil
}

func (dft *Default[T]) fillPointer(st *shadowType, dst, src unsafe.Pointer) error {
	setted := src != nil && *(*unsafe.Pointer)(src) != nil
	if setted {
		if st.tt == st.st {
			unsafeCopy(dst, src, int(st.tt.Size()))
			return nil
		}
		if *(*unsafe.Pointer)(dst) == nil {
			tv := reflect.New(st.tt)
			tv.Elem().Set(reflect.New(st.elem.tt))
			unsafeCopy(dst, tv.UnsafePointer(), int(st.tt.Size()))
		}
		return dft.fill(st.elem, *(*unsafe.Pointer)(dst), *(*unsafe.Pointer)(src))
	}

	if isNil := *(*unsafe.Pointer)(dst) == nil; !isNil {
		return nil
	}
	if st.newDft != nil {
		return fillDefault(st, dst)
	}
	if st.omitOnNil {
		return nil
	}
	tv := reflect.New(st.tt)
	tv.Elem().Set(reflect.New(st.elem.tt))
	unsafeCopy(dst, tv.UnsafePointer(), int(st.tt.Size()))
	return dft.fill(st.elem, *(*unsafe.Pointer)(dst), nil)
}

func (opts *options) makeSlice(typ reflect.Type, shadow *shadowType) (reflect.Type, error) {
	shadow.elem = opts.newShadowType(typ.Elem())
	elem, err := opts.makeTypeOf(typ.Elem(), shadow.elem)
	if err != nil {
		return nil, err
	}
	if isOriginal(elem, typ.Elem()) {
		shadow.st = typ
		shadow.elem.st = typ.Elem()
	} else {
		shadow.st = reflect.SliceOf(elem)
	}
	return shadow.st, nil
}

func (dft *Default[T]) fillSlice(st *shadowType, dst, src unsafe.Pointer) error {
	setted := src != nil && *(*unsafe.Pointer)(src) != nil
	if !setted {
		return fillDefault(st, dst)
	}

	if st.tt == st.st {
		unsafeCopy(dst, src, int(st.tt.Size()))
		return nil
	}
	sl := reflect.NewAt(st.st, src).Elem()
	if sl.Len() == 0 {
		return nil
	}
	dl := reflect.NewAt(st.tt, dst).Elem()
	for i := range sl.Len() {
		elem := reflect.New(st.elem.tt)
		err := dft.fill(st.elem, elem.UnsafePointer(), sl.Index(i).Addr().UnsafePointer())
		if err != nil {
			return err
		}
		dl.Set(reflect.Append(dl, elem.Elem()))
	}
	return nil
}

func (opts *options) makeStruct(typ reflect.Type, shadow *shadowType) (reflect.Type, error) {
	if st := opts.structCache[typ]; st != nil {
		if st.st == nil {
			return nil, fmt.Errorf("defaults: recursive type definition is not supported: %v", typ)
		}
		shadow.st = st.st
		shadow.fields = st.fields
		return shadow.st, nil
	}
	if opts.structCache == nil {
		opts.structCache = make(map[reflect.Type]*shadowType)
	}
	opts.structCache[typ] = shadow

	sameTyp := true
	var structFields []reflect.StructField
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if !field.IsExported() {
			continue
		}
		ft := opts.newShadowType(field.Type)

		value, ok := field.Tag.Lookup(opts.tag)
		if ok {
			newDft, err := opts.parseDefault(field.Name, field.Type, value)
			if err != nil {
				return nil, err
			}
			ft.newDft = newDft
		}
		if opts.onNilTag != "" {
			if value, ok := field.Tag.Lookup(opts.onNilTag); ok {
				ft.omitOnNil = value == "omit"
			}
		}

		srcTyp, err := opts.makeTypeOf(field.Type, ft)
		if err != nil {
			return nil, err
		}
		if isOriginal(srcTyp, field.Type) && ft.newDft == nil {
			ft.st = field.Type
			structFields = append(structFields, field)
		} else {
			srcField := field
			srcField.Type = srcTyp
			structFields = append(structFields, srcField)
			sameTyp = false
		}

		shadow.fields = append(shadow.fields, &structFieldType{
			name: field.Name,
			toff: field.Offset,
			typ:  ft,
		})
	}

	if sameTyp {
		shadow.st = typ
		for i := range shadow.fields {
			shadow.fields[i].soff = structFields[i].Offset
		}
	} else {
		shadow.st = reflect.StructOf(structFields)
		for i := range shadow.fields {
			shadow.fields[i].soff = shadow.st.Field(i).Offset
		}
	}
	return shadow.st, nil
}

func (dft *Default[T]) fillStruct(st *shadowType, dst, src unsafe.Pointer) error {
	setted := src != nil
	if setted {
		if st.tt == st.st {
			unsafeCopy(dst, src, int(st.tt.Size()))
			return nil
		}
		for _, field := range st.fields {
			val := reflect.NewAt(field.typ.st, unsafe.Add(src, field.soff)).Elem()
			if val.Kind() == reflect.Pointer {
				val = val.Elem()
			}
			err := dft.fill(field.typ, unsafe.Add(dst, field.toff), unsafe.Add(src, field.soff))
			if err != nil {
				return err
			}
		}
		return nil
	}
	if st.newDft != nil {
		return fillDefault(st, dst)
	}
	for _, field := range st.fields {
		err := dft.fill(field.typ, unsafe.Add(dst, field.toff), nil)
		if err != nil {
			return err
		}
	}
	return nil
}

func (opts *options) parseDefault(name string, typ reflect.Type, value string) (func() (unsafe.Pointer, error), error) {
	var setAddr, setElem bool
	parse := opts.parse[typ]
	if parse == nil {
		if typ.Kind() == reflect.Pointer {
			parse = opts.parse[typ.Elem()]
			setAddr = true
		} else {
			parse = opts.parse[reflect.PointerTo(typ)]
			setElem = true
		}
	}
	if parse == nil {
		return nil, fmt.Errorf("defaults: parse func not found for field type: %v %v", name, typ)
	}
	return func() (unsafe.Pointer, error) {
		dftVal, err := parse(value)
		if err != nil {
			return nil, fmt.Errorf("defaults: parse default value of '%v %v': %w", name, typ, err)
		}
		dftPtr := reflect.New(typ)
		if setAddr {
			val := reflect.ValueOf(dftVal)
			ptr := reflect.New(val.Type())
			ptr.Elem().Set(val)
			dftPtr.Elem().Set(ptr)
		} else if setElem {
			dftPtr.Elem().Set(reflect.ValueOf(dftVal).Elem())
		} else {
			dftPtr.Elem().Set(reflect.ValueOf(dftVal))
		}
		return dftPtr.UnsafePointer(), nil
	}, nil
}

func unsafeCopy(dst, src unsafe.Pointer, size int) {
	if src == nil {
		return
	}
	switch size {
	case 1:
		*(*uint8)(dst) = *(*uint8)(src)
	case 2:
		*(*uint16)(dst) = *(*uint16)(src)
	case 4:
		*(*uint32)(dst) = *(*uint32)(src)
	case 8:
		*(*uint64)(dst) = *(*uint64)(src)
	case 16:
		*(*complex128)(dst) = *(*complex128)(src)
	default:
		d := unsafe.Slice((*byte)(dst), size)
		s := unsafe.Slice((*byte)(src), size)
		copy(d, s)
	}
}

func makeParseInt[T ~int | ~int8 | ~int16 | ~int32 | ~int64](size int) func(string) (T, error) {
	return func(s string) (T, error) {
		i, e := strconv.ParseInt(s, 10, size)
		return T(i), e
	}
}

func makeParseUint[T ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr](size int) func(string) (T, error) {
	return func(s string) (T, error) {
		i, e := strconv.ParseUint(s, 10, size)
		return T(i), e
	}
}

var defaultOptions = []Option{
	WithStructTag("default"),
	WithOnNilTag("on_nil"),
	WithParseFunc(strconv.ParseBool),
	WithParseFunc(makeParseInt[int](0)),
	WithParseFunc(makeParseInt[int8](8)),
	WithParseFunc(makeParseInt[int16](16)),
	WithParseFunc(makeParseInt[int32](32)),
	WithParseFunc(makeParseInt[int64](64)),
	WithParseFunc(makeParseUint[uint](0)),
	WithParseFunc(makeParseUint[uint8](8)),
	WithParseFunc(makeParseUint[uint16](16)),
	WithParseFunc(makeParseUint[uint32](32)),
	WithParseFunc(makeParseUint[uint64](64)),
	WithParseFunc(makeParseUint[uintptr](0)),
	WithParseFunc(func(s string) (float32, error) {
		f, err := strconv.ParseFloat(s, 32)
		return float32(f), err
	}),
	WithParseFunc(func(s string) (float64, error) {
		return strconv.ParseFloat(s, 64)
	}),
	WithParseFunc(func(s string) (complex64, error) {
		c, err := strconv.ParseComplex(s, 64)
		return complex64(c), err
	}),
	WithParseFunc(func(s string) (complex128, error) {
		return strconv.ParseComplex(s, 128)
	}),
	WithParseFunc(func(s string) (string, error) {
		return s, nil
	}),
	WithParseFunc(func(s string) ([]byte, error) {
		return []byte(s), nil
	}),
	WithParseFunc(func(s string) (json.RawMessage, error) {
		return json.RawMessage(s), nil
	}),
	WithParseFunc(ParseTime(time.RFC3339Nano)),
	WithParseFunc(time.ParseDuration),
}
