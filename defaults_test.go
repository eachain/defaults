package defaults

import (
	"encoding/json"
	"testing"
	"time"
	"unsafe"
)

func TestParseFuncNotFound(t *testing.T) {
	type X struct {
		C chan int `default:"c"`
	}
	_, err := New[X]()
	if err == nil {
		t.Fatalf("type chan should not support")
	}
}

type recursiveA struct {
	B *recursiveB
}

type recursiveB struct {
	A *recursiveA
}

func TestRecursive(t *testing.T) {
	type X struct {
		X *X
	}
	_, err := New[X]()
	if err == nil {
		t.Fatalf("recursive type definition should not support")
	}

	_, err = New[recursiveA]()
	if err == nil {
		t.Fatalf("recursive type definition should not support")
	}
}

func TestFillBasic(t *testing.T) {
	type Bool struct {
		A bool  `default:"false"`
		B bool  `default:"true"`
		C *bool `default:"false"`
		D *bool `default:"true"`
	}
	if b, err := Fill[Bool](); err != nil {
		t.Fatalf("fill bool: %v", err)
	} else if b.A != false {
		t.Fatalf("bool.a: %v", b.A)
	} else if b.B != true {
		t.Fatalf("bool.b: %v", b.B)
	} else if b.C == nil || *b.C != false {
		t.Fatalf("bool.c: %v", b.C)
	} else if b.D == nil || *b.D != true {
		t.Fatalf("bool.b: %v", b.D)
	}

	type Number struct {
		I    int        `default:"-123"`
		I8   int8       `default:"-123"`
		I16  int16      `default:"-123"`
		I32  int32      `default:"-123"`
		I64  int64      `default:"-123"`
		U    uint       `default:"123"`
		U8   uint8      `default:"123"`
		U16  uint16     `default:"123"`
		U32  uint32     `default:"123"`
		U64  uint64     `default:"123"`
		UPtr uintptr    `default:"123"`
		F32  float32    `default:"-1.23"`
		F64  float64    `default:"1.23"`
		C64  complex64  `default:"-1+23i"`
		C128 complex128 `default:"1+23i"`
	}
	if n, err := Fill[*Number](); err != nil {
		t.Fatalf("fill number: %v", err)
	} else if n.I != -123 {
		t.Fatalf("number.i: %v", n.I)
	} else if n.I8 != -123 {
		t.Fatalf("number.i8: %v", n.I8)
	} else if n.I16 != -123 {
		t.Fatalf("number.i16: %v", n.I16)
	} else if n.I32 != -123 {
		t.Fatalf("number.i32: %v", n.I32)
	} else if n.I64 != -123 {
		t.Fatalf("number.i64: %v", n.I64)
	} else if n.U != 123 {
		t.Fatalf("number.u: %v", n.U)
	} else if n.U8 != 123 {
		t.Fatalf("number.u8: %v", n.U8)
	} else if n.U16 != 123 {
		t.Fatalf("number.u16: %v", n.U16)
	} else if n.U32 != 123 {
		t.Fatalf("number.u32: %v", n.U32)
	} else if n.U64 != 123 {
		t.Fatalf("number.u64: %v", n.U64)
	} else if n.UPtr != 123 {
		t.Fatalf("number.uptr: %v", n.UPtr)
	} else if n.F32 != -1.23 {
		t.Fatalf("number.f32: %v", n.F32)
	} else if n.F64 != 1.23 {
		t.Fatalf("number.f64: %v", n.F64)
	} else if n.C64 != -1+23i {
		t.Fatalf("number.c64: %v", n.C64)
	} else if n.C128 != 1+23i {
		t.Fatalf("number.c128: %v", n.C128)
	}

	type String struct {
		S   string          `default:"abc"`
		BS  []byte          `default:"abc"`
		Raw json.RawMessage `default:"abc"`
	}
	if s, err := Fill[String](); err != nil {
		t.Fatalf("fill string: %v", err)
	} else if s.S != "abc" {
		t.Fatalf("string.s: %v", s.S)
	} else if string(s.BS) != "abc" {
		t.Fatalf("string.bs: %s", s.BS)
	} else if string(s.Raw) != "abc" {
		t.Fatalf("string.raw: %s", s.Raw)
	}

	type Time struct {
		Time time.Time     `default:"01:02:03"`
		Dur  time.Duration `default:"1m23s"`
	}
	if tm, err := Fill[Time](WithParseFunc(ParseTime("15:04:05"))); err != nil {
		t.Fatalf("fill time: %v", err)
	} else if tm.Time.Format("15:04:05") != "01:02:03" {
		t.Fatalf("time.time: %v", tm.Time)
	} else if tm.Dur != time.Minute+23*time.Second {
		t.Fatalf("time.dur: %v", tm.Dur)
	}
}

func TestDecodeIface(t *testing.T) {
	type I struct {
		X any `json:"x"`
	}
	i, err := Decode[I](func(i any) error {
		return json.Unmarshal([]byte(`{"x":"hello"}`), i)
	})
	if err != nil {
		t.Fatalf("decode iface: %v", err)
	}
	if i.X != "hello" {
		t.Fatalf("i.x: %T %v", i.X, i.X)
	}
}

func TestParseJSON(t *testing.T) {
	type T struct {
		A int `default:"6"`
	}
	type J struct {
		T T `default:"{\"A\":7}"`
		S string
		R T
	}
	j, err := Fill[J](WithParseFunc(ParseJSON[T]()))
	if err != nil {
		t.Fatalf("fill json: %v", err)
	}
	if j.T.A != 7 {
		t.Fatalf("j.T.A: %v", j.T.A)
	}
	if j.S != "" {
		t.Fatalf("j.S: %v", j.S)
	}
	if j.R.A != 6 {
		t.Fatalf("j.R.A: %v", j.R.A)
	}

	type JE struct {
		T T `default:"{\"A\":\"hello\"}"` // cannot set string to int
	}
	je, err := Fill[JE](WithParseFunc(ParseJSON[T]()))
	if err == nil {
		t.Fatalf("fill json with error type: get nil error: %+v", je)
	}

	type P struct {
		T T `default:"{\"A\":7}"`
	}
	p, err := Fill[P](WithParseFunc(ParseJSON[*T]()))
	if err != nil {
		t.Fatalf("fill json with pointer type: %v", err)
	}
	if p.T.A != 7 {
		t.Fatalf("p.T.A: %v", p.T.A)
	}
}

func TestNilMap(t *testing.T) {
	type T struct {
		A int `default:"6"`
	}
	type M struct {
		T map[string]T `default:"{\"key\":{\"A\":7}}"`
	}
	m, err := Decode[M](func(m any) error {
		return json.Unmarshal([]byte(`{"T": null}`), m)
	}, WithParseFunc(ParseJSON[map[string]T]()))
	if err != nil {
		t.Fatalf("fill nil map: %v", err)
	}
	if m.T["key"].A != 7 {
		t.Fatalf("m.T.A: %v", m.T["key"].A)
	}
}

func TestArray(t *testing.T) {
	type T struct {
		A int `default:"6"`
	}
	type A struct {
		A [1]int            `default:""`
		B [1]any            `default:""`
		C [1][1]int         `default:""`
		D [1]map[string]int `default:""`
		E [1]*int           `default:""`
		F [1][]int          `default:""`
		G [1]T              `default:""`
		H [1]*T             `default:""`
	}
	var e int = 4
	opts := []Option{
		WithParseFunc(func(string) ([1]int, error) { return [1]int{1}, nil }),
		WithParseFunc(func(string) ([1]any, error) { return [1]any{"hello"}, nil }),
		WithParseFunc(func(string) ([1][1]int, error) { return [1][1]int{{2}}, nil }),
		WithParseFunc(func(string) ([1]map[string]int, error) { return [1]map[string]int{{"x": 3}}, nil }),
		WithParseFunc(func(string) ([1]*int, error) { return [1]*int{&e}, nil }),
		WithParseFunc(func(string) ([1][]int, error) { return [1][]int{{5}}, nil }),
		WithParseFunc(func(string) ([1]T, error) { return [1]T{{6}}, nil }),
		WithParseFunc(func(string) ([1]*T, error) { return [1]*T{{7}}, nil }),
	}
	check := func(a A) {
		if a.A[0] != 1 {
			t.Fatalf("a.A: %v", a.A[0])
		} else if a.B[0] != "hello" {
			t.Fatalf("a.B: %v", a.B[0])
		} else if a.C[0][0] != 2 {
			t.Fatalf("a.C: %v", a.C[0][0])
		} else if a.D[0]["x"] != 3 {
			t.Fatalf("a.D: %v", a.D[0])
		} else if a.E[0] == nil {
			t.Fatalf("a.E: nil")
		} else if *a.E[0] != 4 {
			t.Fatalf("a.E: %v", *a.E[0])
		} else if len(a.F[0]) != 1 {
			t.Fatalf("a.F: %v", a.F[0])
		} else if a.F[0][0] != 5 {
			t.Fatalf("a.F: %v", a.F[0][0])
		} else if a.G[0].A != 6 {
			t.Fatalf("a.G: %v", a.G[0].A)
		} else if a.H[0] == nil {
			t.Fatalf("a.H: nil")
		} else if a.H[0].A != 7 {
			t.Fatalf("a.H: %v", a.H[0].A)
		}
	}

	a, err := Fill[A](opts...)
	if err != nil {
		t.Fatalf("fill array: %v", err)
	}
	check(a)

	js := `{"A":[1], "B":["hello"], "C":[[2]], "D":[{"x":3}], "E":[4], "F":[[5]], "G":[{"A":6}], "H":[{"A":7}]}`
	a, err = Decode[A](func(a any) error {
		return json.Unmarshal([]byte(js), a)
	}, opts...)
	if err != nil {
		t.Fatalf("decode array: %v", err)
	}
	check(a)

	type AA struct {
		A [1]int
		B [1]any
		C [1][1]int
		D [1]map[string]int
		E [1]*int
		F [1][]int
		G [1]T
		H [1]*T
	}
	aa, err := Decode[AA](func(a any) error {
		return json.Unmarshal([]byte(js), a)
	}, opts...)
	if err != nil {
		t.Fatalf("decode array: %v", err)
	}
	check(A(aa))

	type TT struct {
		A int
	}
	type AAA struct {
		A [1]int
		B [1]any
		C [1][1]int
		D [1]map[string]int
		E [1]*int
		F [1][]int
		G [1]TT
		H [1]*TT
	}
	aaa, err := Decode[AAA](func(a any) error {
		return json.Unmarshal([]byte(js), a)
	}, opts...)
	if err != nil {
		t.Fatalf("decode array: %v", err)
	}
	a = A{}
	unsafeCopy(unsafe.Pointer(&a), unsafe.Pointer(&aaa), int(unsafe.Sizeof(a)))
	check(a)

	type B struct {
		A [1]T
	}
	b, err := Fill[B]()
	if err != nil {
		t.Fatalf("fill array: %v", err)
	}
	if b.A[0].A != 6 {
		t.Fatalf("b.A.A: %v", b.A[0].A)
	}
}

func TestMap(t *testing.T) {
	type T struct {
		A int `default:"6"`
	}
	type M struct {
		A map[string]int            `default:""`
		B map[string]any            `default:""`
		C map[string][1]int         `default:""`
		D map[string]map[string]int `default:""`
		E map[string]*int           `default:""`
		F map[string][]int          `default:""`
		G map[string]T              `default:""`
		H map[string]*T             `default:""`
	}
	var e int = 4
	opts := []Option{
		WithParseFunc(func(string) (map[string]int, error) { return map[string]int{"key": 1}, nil }),
		WithParseFunc(func(string) (map[string]any, error) { return map[string]any{"key": "hello"}, nil }),
		WithParseFunc(func(string) (map[string][1]int, error) { return map[string][1]int{"key": {2}}, nil }),
		WithParseFunc(func(string) (map[string]map[string]int, error) {
			return map[string]map[string]int{"key": {"x": 3}}, nil
		}),
		WithParseFunc(func(string) (map[string]*int, error) { return map[string]*int{"key": &e}, nil }),
		WithParseFunc(func(string) (map[string][]int, error) { return map[string][]int{"key": {5}}, nil }),
		WithParseFunc(func(string) (map[string]T, error) { return map[string]T{"key": {6}}, nil }),
		WithParseFunc(func(string) (map[string]*T, error) { return map[string]*T{"key": {7}}, nil }),
	}
	check := func(m M) {
		if m.A["key"] != 1 {
			t.Fatalf("m.A: %v", m.A["key"])
		} else if m.B["key"] != "hello" {
			t.Fatalf("m.B: %v", m.B["key"])
		} else if m.C["key"][0] != 2 {
			t.Fatalf("m.C: %v", m.C["key"][0])
		} else if m.D["key"]["x"] != 3 {
			t.Fatalf("m.D: %v", m.D["key"])
		} else if m.E["key"] == nil {
			t.Fatalf("m.E: nil")
		} else if *m.E["key"] != 4 {
			t.Fatalf("m.E: %v", *m.E["key"])
		} else if len(m.F["key"]) != 1 {
			t.Fatalf("m.F: %v", m.F["key"])
		} else if m.F["key"][0] != 5 {
			t.Fatalf("m.F: %v", m.F["key"][0])
		} else if m.G["key"].A != 6 {
			t.Fatalf("m.G: %v", m.G["key"].A)
		} else if m.H["key"] == nil {
			t.Fatalf("m.H is nil")
		} else if m.H["key"].A != 7 {
			t.Fatalf("m.H: %v", m.H["key"].A)
		}
	}

	m, err := Fill[M](opts...)
	if err != nil {
		t.Fatalf("fill map: %v", err)
	}
	check(m)

	js := `{"A":{"key":1}, "B":{"key":"hello"}, "C":{"key":[2]}, "D":{"key":{"x":3}}, "E":{"key":4}, "F":{"key":[5]}, "G":{"key":{"A":6}}, "H":{"key":{"A":7}}}`
	m, err = Decode[M](func(a any) error {
		return json.Unmarshal([]byte(js), a)
	}, opts...)
	if err != nil {
		t.Fatalf("decode map: %v", err)
	}
	check(m)

	type TT struct {
		A int
	}
	type MM struct {
		A map[string]int
		B map[string]any
		C map[string][1]int
		D map[string]map[string]int
		E map[string]*int
		F map[string][]int
		G map[string]T
		H map[string]*T
	}
	mm, err := Decode[MM](func(a any) error {
		return json.Unmarshal([]byte(js), a)
	}, opts...)
	if err != nil {
		t.Fatalf("decode map: %v", err)
	}
	m = M{}
	unsafeCopy(unsafe.Pointer(&m), unsafe.Pointer(&mm), int(unsafe.Sizeof(m)))
	check(m)
}

func TestPointer(t *testing.T) {
	type T struct {
		A int `default:"6"`
	}
	type P struct {
		A *int            `default:""`
		B *any            `default:""`
		C *[1]int         `default:""`
		D *map[string]int `default:""`
		E **int           `default:""`
		F *[]int          `default:""`
		G *T              `default:""`
		H **T             `default:""`
	}
	opts := []Option{
		WithParseFunc(func(string) (*int, error) {
			i := 1
			return &i, nil
		}),
		WithParseFunc(func(string) (*any, error) {
			var a any = "hello"
			return &a, nil
		}),
		WithParseFunc(func(string) (*[1]int, error) {
			a := [1]int{2}
			return &a, nil
		}),
		WithParseFunc(func(string) (*map[string]int, error) {
			m := map[string]int{"x": 3}
			return &m, nil
		}),
		WithParseFunc(func(string) (**int, error) {
			var e int = 4
			var p *int = &e
			return &p, nil
		}),
		WithParseFunc(func(string) (*[]int, error) {
			s := []int{5}
			return &s, nil
		}),
		WithParseFunc(func(string) (*T, error) { return &T{6}, nil }),
		WithParseFunc(func(string) (**T, error) { t := &T{7}; return &t, nil }),
	}
	check := func(p P) {
		if *p.A != 1 {
			t.Fatalf("p.A: %v", *p.A)
		} else if *p.B != "hello" {
			t.Fatalf("p.B: %v", *p.B)
		} else if (*p.C)[0] != 2 {
			t.Fatalf("p.C: %v", (*p.C)[0])
		} else if (*p.D)["x"] != 3 {
			t.Fatalf("p.D: %v", (*p.D))
		} else if p.E == nil {
			t.Fatalf("p.E: nil")
		} else if **p.E != 4 {
			t.Fatalf("p.E: %v", **p.E)
		} else if len(*p.F) != 1 {
			t.Fatalf("p.F: %v", *p.F)
		} else if (*p.F)[0] != 5 {
			t.Fatalf("p.F: %v", (*p.F)[0])
		} else if p.G.A != 6 {
			t.Fatalf("p.G: %v", p.G.A)
		} else if p.H == nil || *p.H == nil {
			t.Fatalf("p.H: nil")
		} else if (*p.H).A != 7 {
			t.Fatalf("p.H: %v", (*p.H).A)
		}
	}

	p, err := Fill[P](opts...)
	if err != nil {
		t.Fatalf("fill pointer: %v", err)
	}
	check(p)

	js := `{"A":1, "B":"hello", "C":[2], "D":{"x":3}, "E":4, "F":[5], "G":{"A":6}, "H":{"A":7}}`
	p, err = Decode[P](func(a any) error {
		return json.Unmarshal([]byte(js), a)
	}, opts...)
	if err != nil {
		t.Fatalf("decode pointer: %v", err)
	}
	check(p)

	type TT struct {
		A int
	}
	type PP struct {
		A *int
		B *any
		C *[1]int
		D *map[string]int
		E **int
		F *[]int
		G *TT
		H **TT
	}
	pp, err := Decode[PP](func(a any) error {
		return json.Unmarshal([]byte(js), a)
	})
	if err != nil {
		t.Fatalf("decode pointer: %v", err)
	}
	p = P{}
	unsafeCopy(unsafe.Pointer(&p), unsafe.Pointer(&pp), int(unsafe.Sizeof(p)))
	check(p)
}

func TestSlice(t *testing.T) {
	type T struct {
		A int `default:"6"`
	}
	type S struct {
		A []int            `default:""`
		B []any            `default:""`
		C [][1]int         `default:""`
		D []map[string]int `default:""`
		E []*int           `default:""`
		F [][]int          `default:""`
		G []T              `default:""`
		H []*T             `default:""`
	}
	var e int = 4
	opts := []Option{
		WithParseFunc(func(string) ([]int, error) { return []int{1}, nil }),
		WithParseFunc(func(string) ([]any, error) { return []any{"hello"}, nil }),
		WithParseFunc(func(string) ([][1]int, error) { return [][1]int{{2}}, nil }),
		WithParseFunc(func(string) ([]map[string]int, error) { return []map[string]int{{"x": 3}}, nil }),
		WithParseFunc(func(string) ([]*int, error) { return []*int{&e}, nil }),
		WithParseFunc(func(string) ([][]int, error) { return [][]int{{5}}, nil }),
		WithParseFunc(func(string) ([]T, error) { return []T{{6}}, nil }),
		WithParseFunc(func(string) ([]*T, error) { return []*T{{7}}, nil }),
	}
	check := func(s S) {
		if s.A[0] != 1 {
			t.Fatalf("s.A: %v", s.A[0])
		} else if s.B[0] != "hello" {
			t.Fatalf("s.B: %v", s.B[0])
		} else if s.C[0][0] != 2 {
			t.Fatalf("s.C: %v", s.C[0][0])
		} else if s.D[0]["x"] != 3 {
			t.Fatalf("s.D: %v", s.D[0])
		} else if s.E[0] == nil {
			t.Fatalf("s.E: nil")
		} else if *s.E[0] != 4 {
			t.Fatalf("s.E: %v", *s.E[0])
		} else if len(s.F[0]) != 1 {
			t.Fatalf("s.F: %v", s.F[0])
		} else if s.F[0][0] != 5 {
			t.Fatalf("s.F: %v", s.F[0][0])
		} else if s.G[0].A != 6 {
			t.Fatalf("s.G: %v", s.G[0].A)
		} else if s.H[0] == nil {
			t.Fatalf("s.H: nil")
		} else if s.H[0].A != 7 {
			t.Fatalf("s.H: %v", s.H[0].A)
		}
	}

	s, err := Fill[S](opts...)
	if err != nil {
		t.Fatalf("fill slice: %v", err)
	}
	check(s)

	js := `{"A":[1], "B":["hello"], "C":[[2]], "D":[{"x":3}], "E":[4], "F":[[5]], "G":[{"A":6}], "H":[{"A":7}]}`
	s, err = Decode[S](func(a any) error {
		return json.Unmarshal([]byte(js), a)
	}, opts...)
	if err != nil {
		t.Fatalf("decode slice: %v", err)
	}
	check(s)

	type TT struct {
		A int
	}
	type SS struct {
		A []int
		B []any
		C [][1]int
		D []map[string]int
		E []*int
		F [][]int
		G []TT
		H []*TT
	}
	ss, err := Decode[SS](func(a any) error {
		return json.Unmarshal([]byte(js), a)
	}, opts...)
	if err != nil {
		t.Fatalf("decode slice: %v", err)
	}
	s = S{}
	unsafeCopy(unsafe.Pointer(&s), unsafe.Pointer(&ss), int(unsafe.Sizeof(s)))
	check(s)
}

func TestStruct(t *testing.T) {
	type T struct {
		A int
	}
	type S struct {
		A int            `default:""`
		B any            `default:""`
		C [1]int         `default:""`
		D map[string]int `default:""`
		E *int           `default:""`
		F []int          `default:""`
		G T              `default:""`
		H *T             `default:""`
	}
	opts := []Option{
		WithParseFunc(func(string) (int, error) { return 1, nil }),
		WithParseFunc(func(string) (any, error) { return "hello", nil }),
		WithParseFunc(func(string) ([1]int, error) { return [1]int{2}, nil }),
		WithParseFunc(func(string) (map[string]int, error) { return map[string]int{"x": 3}, nil }),
		WithParseFunc(func(string) (*int, error) {
			var e int = 4
			return &e, nil
		}),
		WithParseFunc(func(string) ([]int, error) { return []int{5}, nil }),
		WithParseFunc(func(string) (T, error) { return T{6}, nil }),
		WithParseFunc(func(string) (*T, error) { return &T{7}, nil }),
	}
	check := func(s S) {
		if s.A != 1 {
			t.Fatalf("s.A: %v", s.A)
		} else if s.B != "hello" {
			t.Fatalf("s.B: %v", s.B)
		} else if s.C[0] != 2 {
			t.Fatalf("s.C: %v", s.C[0])
		} else if (s.D)["x"] != 3 {
			t.Fatalf("s.D: %v", s.D)
		} else if s.E == nil {
			t.Fatalf("s.E: nil")
		} else if *s.E != 4 {
			t.Fatalf("s.E: %v", *s.E)
		} else if len(s.F) != 1 {
			t.Fatalf("s.F: %v", s.F)
		} else if s.F[0] != 5 {
			t.Fatalf("s.F: %v", s.F[0])
		} else if s.G.A != 6 {
			t.Fatalf("s.G: %v", s.G.A)
		} else if s.H == nil {
			t.Fatalf("s.H: nil")
		} else if s.H.A != 7 {
			t.Fatalf("s.H: %v", s.H.A)
		}
	}

	s, err := Fill[S](opts...)
	if err != nil {
		t.Fatalf("fill struct: %v", err)
	}
	check(s)

	js := `{"A":1, "B":"hello", "C":[2], "D":{"x":3}, "E":4, "F":[5], "G":{"A":6}, "H":{"A":7}}`
	s, err = Decode[S](func(a any) error {
		return json.Unmarshal([]byte(js), a)
	}, opts...)
	if err != nil {
		t.Fatalf("decode struct: %v", err)
	}
	check(s)

	type SS struct {
		A int
		B any
		C [1]int
		D map[string]int
		E *int
		F []int
		G T
		H *T
	}
	ss, err := Decode[SS](func(a any) error {
		return json.Unmarshal([]byte(js), a)
	}, opts...)
	if err != nil {
		t.Fatalf("decode struct: %v", err)
	}
	check(S(ss))
}

func TestOmitNilPointer(t *testing.T) {
	type T struct {
		X int
	}
	type P struct {
		A *T `default:"" on_nil:"new"`
		B *T `default:"" on_nil:"omit"`
		C *T `default:""`
		D *T `on_nil:"omit"` // only the pointer field with `on_nil:"omit"` and without `default:""` will be nil
	}
	parseT := func(string) (*T, error) { return &T{1}, nil }
	p := Must(Fill[P](WithParseFunc(parseT)))
	if p.A == nil {
		t.Fatalf("p.A should not be nil")
	}
	if p.A.X != 1 {
		t.Fatalf("p.A.X: %v", p.A.X)
	}
	if p.B == nil {
		t.Fatalf("p.B should not be nil")
	}
	if p.B.X != 1 {
		t.Fatalf("p.B.X: %v", p.B.X)
	}
	if p.C == nil {
		t.Fatalf("p.C should not be nil")
	}
	if p.C.X != 1 {
		t.Fatalf("p.C.X: %v", p.C.X)
	}
	if p.D != nil {
		t.Fatalf("p.D should be nil")
	}
}
