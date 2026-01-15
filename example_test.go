package defaults_test

import (
	"encoding/json"
	"fmt"

	"github.com/eachain/defaults"
)

func ExampleDefault_Shadow() {
	type T struct {
		A int `json:"a" default:"1"`
		B int `json:"b" default:"2"`
	}
	dft := defaults.Must(defaults.New[T]())
	err := json.Unmarshal([]byte(`{"a":3}`), dft.Shadow())
	if err != nil {
		panic(err)
	}
	t1 := defaults.Must(dft.Fill())
	fmt.Printf("t1.A=%d, t1.B=%d\n", t1.A, t1.B)

	dft.Reset() // Reset after every Shadow&Fill
	err = json.Unmarshal([]byte(`{"b":4}`), dft.Shadow())
	if err != nil {
		panic(err)
	}
	t2 := defaults.Must(dft.Fill())
	fmt.Printf("t2.A=%d, t2.B=%d\n", t2.A, t2.B)

	// dft.Reset() // if not Reset, the b=4 will keep on
	err = json.Unmarshal([]byte(`{"a":3}`), dft.Shadow())
	if err != nil {
		panic(err)
	}
	t3 := defaults.Must(dft.Fill())
	fmt.Printf("t3.A=%d, t3.B=%d\n", t3.A, t3.B)

	// Output:
	// t1.A=3, t1.B=2
	// t2.A=1, t2.B=4
	// t3.A=3, t3.B=4
}

func ExampleDecode() {
	type T struct {
		A int `json:"a" default:"1"`
		B int `json:"b" default:"2"`
	}
	data := `{"a": 3}`
	t := defaults.Must(defaults.Decode[T](func(t any) error {
		return json.Unmarshal([]byte(data), t)
	}))
	fmt.Printf("t.A=%d, t.B=%d\n", t.A, t.B)

	// Output:
	// t.A=3, t.B=2
}

func ExampleThrough() {
	type Y struct {
		A int `default:"1"`
		B int `default:"2"`
	}
	type X struct {
		Y Y `default:""` // set an empty tag to use ParseFunc
	}
	defaultYOfX := `{"a": 3}` // the real default value of X.Y

	x := defaults.Must(defaults.Fill[X](defaults.WithParseFunc(func(string) (y Y, err error) {
		err = json.Unmarshal([]byte(defaultYOfX), &y)
		return
	})))
	fmt.Printf("case1: x.Y.A=%d, x.Y.B=%d\n", x.Y.A, x.Y.B)

	x = defaults.Must(defaults.Fill[X](defaults.WithParseFunc(defaults.Must(defaults.Through[Y](func(_ string, y any) error {
		return json.Unmarshal([]byte(defaultYOfX), y)
	})))))
	fmt.Printf("case2: x.Y.A=%d, x.Y.B=%d (Through)\n", x.Y.A, x.Y.B)

	// Output:
	// case1: x.Y.A=3, x.Y.B=0
	// case2: x.Y.A=3, x.Y.B=2 (Through)
}

func ExampleWithOnNilTag() {
	type T struct {
		A int `default:"123"`
	}
	type X struct {
		A *T // default "on_nil" tag value is "new"
		B *T `on_nil:"new"`
		C *T `on_nil:"omit"` // only the pointer field with `on_nil:"omit"` and without `default:""` will be nil
		D *T `default:"" on_nil:"omit"`
	}

	opts := []defaults.Option{
		defaults.WithParseFunc(func(string) (*T, error) {
			return new(T), nil
		}),
		defaults.WithOnNilTag("on_nil"),
	}

	x := defaults.Must(defaults.Fill[X](opts...))
	fmt.Printf("is nil: A(%v), B(%v), C(%v), D(%v)\n",
		x.A == nil, x.B == nil, x.C == nil, x.D == nil)

	// Output:
	// is nil: A(false), B(false), C(true), D(false)
}

func ExampleWithStructTag() {
	type T struct {
		A int `dft:"123"`
	}
	t := defaults.Must(defaults.Fill[*T](defaults.WithStructTag("dft")))
	fmt.Printf("t.A = %v\n", t.A)

	// Output:
	// t.A = 123
}
