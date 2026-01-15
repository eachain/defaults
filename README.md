# defaults

defaults 是一个给结构体字段填充默认值的库。常用于项目中解析配置设置默认值选项。

## 示例

```go
package main

import (
	"encoding/json"
	"flag"
	"os"

	"github.com/eachain/defaults"
)

type Address struct {
	Network string `json:"network" default:"tcp4"`
	Host    string `json:"host" default:"127.0.0.1"`
	Port    int    `json:"port" default:"1234"`
}

type Log struct {
	File  string `json:"file" default:"app.log"`
	Level string `json:"level" default:"info"`
}

type Config struct {
	Listen Address `json:"listen"`
	Log    Log     `json:"log"`
	Limit  int     `json:"limit" default:"1000"`
}

func main() {
	configFile := flag.String("c", "app.json", "config file in json format")
	flag.Parse()
	// defaults会将json中没有定义的值填充为默认值
	cfg, err := defaults.Decode[*Config](func(cfg any) error {
		file, err := os.Open(*configFile)
		if err != nil {
			return err
		}
		defer file.Close()
		return json.NewDecoder(file).Decode(cfg)
	})
	if err != nil {
		panic(err)
	}
	_ = cfg // use your config now
}
```

除 json 外，其它格式的配置文件也是相同用法。

## 原理

defaults 将结构体中的基础类型（如 int/string/bool/...）转为了指针，在（json/toml/yaml/...）解码完成后，空指针表示该字段未被赋值，从而推导出该字段需赋默认值。例如：

```go
type T struct {
	A int `json:"a" default:"123"`
}
// defaults将`T`转为了以下结构（defaults中Shadow的含义）：
type struct {
	A *int `json:"a" default:"123"`
}
```

解码完成后，defaults 将数据从 Shadow 中拷回原结构 T 中，并在未赋值字段中写入默认值。

## 设计缺陷

### 指针类型

defaults 无法区分指针为空时属于哪种情况。

如果发现一个指针为`nil`，有两种情况：

- 零值：指针的零值为`nil`；
- 解码过程中赋值：比如 json 中的`null`可以将指针置为`nil`。

在解析配置文件这一细分场景中，大多数时候指针不应该为空，因此 defaults 遇到空指针时默认 new 了一个对象，保证指针不为空。（可通过`defaults.WithNewPointerOnNil(false)`保持空指针，或在需要保持空指针的字段设置 struct tag：`on_nil:"omit"`。）

### 递归定义

defaults 不支持递归定义的结构体，如下：

```go
type T struct {
	T *T
}
```

或：

```go
type T struct {
	S *S
}

type S struct {
	T *T
}
```

同样，在解析配置文件这一细分场景中，大多数时候不应该出现递归定义的配置内容。

## 支持的类型

- bool
- int：包括 int/int8/int16/int32/int64
- uint：包括 uint/uint8/uint16/uint32/uint64/uintptr
- float：包括 float32/float64
- complex：包括 complex64/complex128
- string：包括 string/[]byte/json.RawMessage
- time.Time：默认格式为 time.RFC3339Nano，可通过`WithParseFunc(ParseTime(time.RFC3339))`方式更改
- time.Duration

## ParseFunc 设计

defaults 未采取设计接口的方式来实现解析默认值，相较于接口，ParseFunc 的设计优势有：

- 可扩展：可以给任意类型扩展出解析方法，如果用接口实现，基础类型和某些结构如`url.URL`未必实现了该接口，只能用写死解析方法，而 ParseFunc 的设计将所有情况统一了，调用方可任意更改任何类型的解析方式；
- 减少命名空间污染：对于配置结构，解析只是一次性的，不需要对外提供解析的方法，外界不关心如何解析，也不想看到无关方法；
- 在结构外定义默认值：ParseFunc 可以定义为闭包，在 ParseFunc 外部定义默认值，避免在 struct tag 中写长长的一串。如果用接口，会出现方法实现可能依赖全局变量的情况，这是一种非常不好的代码组织形式，应极力避免。

示例：

```go

type Listen struct {
	Network string `json:"network" default:"tcp4"`
	Address string `json:"address"`
}

type Config1 struct {
	Outer Listen `json:"outer" default:"{\"address\":\"0.0.0.0:8000\"}"`
	Inner Listen `json:"inner" default:"{\"address\":\"127.0.0.1:9000\"}"`
}

type Config2 struct {
	Outer Listen `json:"outer" default:"outer"` // 只做个标记，在Through中根据标记区分不同默认值
	Inner Listen `json:"inner" default:"inner"` // 避免在tag中写一长串json
}

t1 := defaults.Must(defaults.Through[Listen](func(tagValue string, value any) error {
	return json.Unmarshal([]byte(tagValue), value)
}))
c1 := defaults.Must(defaults.Fill[Config1](defaults.WithParseFunc(t1)))
c1JSON, _ := json.Marshal(c1)

t2 := defaults.Must(defaults.Through[Listen](func(tagValue string, value any) error {
	var data string
	switch tagValue { // 以不同tag value区分要解析的值
	case "outer":
		data = `{"address":"0.0.0.0:8000"}`
	case "inner":
		data = `{"address":"0.0.0.0:9000"}`
	}
	return json.Unmarshal([]byte(data), value)
}))
c2 := defaults.Must(defaults.Fill[Config2](defaults.WithParseFunc(t2)))
c2JSON, _ := json.Marshal(c2)

fmt.Printf("c1: %s\n", c1JSON)
fmt.Printf("c2: %s\n", c2JSON)

// Output:
// c1: {"outer":{"network":"tcp4","address":"0.0.0.0:8000"},"inner":{"network":"tcp4","address":"127.0.0.1:9000"}}
// c2: {"outer":{"network":"tcp4","address":"0.0.0.0:8000"},"inner":{"network":"tcp4","address":"0.0.0.0:9000"}}
```

## 类型扩展

`WithParseFunc`选项可以将任何类型加入支持列表。如：

```go
type T struct {
	Value string
}

type S struct {
	T T `default:"abc"`
}

parseT := func(defaultTagValue string) (T, error) {
	return T{defaultTagValue}, nil
}
s := defaults.Must(defaults.Fill[S](defaults.WithParseFunc(parseT)))
fmt.Println(s.T.Value)
// Output:
// abc
```

## 解析默认值

ParseFunc 使用规则：

- 优先精准匹配，比如 int 类型字段优先匹配`ParseFunc[int]`；
- 如果字段类型为指针，会匹配非指针解析规则，比如\*int 类型字段匹配到`ParseFunc[int]`；
- 如果字段类型为非指针，会匹配指针解析规则，比如 int 类型字段匹配到`ParseFunc[*int]`；
- 没有找到匹配的解析规则，报错。

## 子结构默认值设置

`defaults.Default`遇到标有"default"的字段时，将停止给该字段的子结构设置默认值。这种情况下，如果需要继续给子结构设置默认值，可得用`defaults.Through`，它用另外一个`defaults.Default`对象，以`defaults.Decode`的方式继续给子结构设置默认值。

## default 和 on_nil 同时出现

当"default"和"on_nil"同时出现时，优先判定"default"。即如果有"default"出现，"on_nil"的设定无效。

## Decode 与 Fill 先后顺序

`defaults.Decode`采取了先`Decode`后`Fill`的顺序，但在实际应用中，先`Fill`再`Decode`也是一种不错的思路：一切以配置文件为准。需要注意的一点是，如果配置定义中出现了 slice、map 时，先`Fill`再`Decode`是行不通的：

```go
type Elem struct {
	A int `json:"a" default:"1"`
	B int `json:"b" default:"2"`
}

type Config struct {
	Slice   []Elem          `json:"slice"`
	Map     map[string]Elem `json:"map"`
	Pointer *Elem           `json:"pointer"`
}

data := `{"slice":[{"a":3}], "map":{"key":{"a":4}}, "pointer":{"a":5}}`

// case1: 先Decode后Fill
dft := defaults.Must(defaults.New[Config]())
err := json.Unmarshal([]byte(data), dft.Shadow())
if err != nil {
	panic(err)
}
c1 := defaults.Must(dft.Fill())
c1JSON, _ := json.Marshal(c1)
fmt.Printf("c1: %s\n", c1JSON)

// case2: 先Fill后Decode
c2 := defaults.Must(defaults.Fill[Config]())
err = json.Unmarshal([]byte(data), &c2)
if err != nil {
	panic(err)
}
c2JSON, _ := json.Marshal(c2)
fmt.Printf("c2: %s\n", c2JSON)

// Output:
// c1: {"slice":[{"a":3,"b":2}],"map":{"key":{"a":4,"b":2}},"pointer":{"a":5,"b":2}}
// c2: {"slice":[{"a":3,"b":0}],"map":{"key":{"a":4,"b":0}},"pointer":{"a":5,"b":2}}
```

可以看到，slice 和 map 结构中的 b 字段都没有被设置为默认值。pointer.b 需要看具体反序列化的实现细节。

## 复用

`defaults.Default`是可复用的，如果在需要反复设定默认值的场景中，复用`defaults.Default`可避免反复解析结构体。

## 不安全警告

defaults 在实现中大量应用了`reflect`和`unsafe.Pointer`，如果有测不到的情况，可能会出现内存错误。
