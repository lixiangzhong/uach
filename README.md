# uach

[![Go Reference](https://pkg.go.dev/badge/github.com/lixiangzhong/uach.svg)](https://pkg.go.dev/github.com/lixiangzhong/uach)
[![Go Report Card](https://goreportcard.com/badge/github.com/lixiangzhong/uach)](https://goreportcard.com/report/github.com/lixiangzhong/uach)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

`uach` 是一个极简、优雅且符合 Go 最佳实践的 **User-Agent Client Hints (UA-CH)** 解析库。它基于结构化 HTTP 头部标准（RFC 8941），底层依托 `dunglas/httpsfv` 规范解析器，以**声明式（Reflect Tag Driven）**架构实现了对浏览器 Client Hints 的无感解析。

---

## 🌟 核心特点

1.  **零冗余的声明式 API**：通过结构体字段上的 `ch` 标签直接与 HTTP 头部名称绑定。不需要为每个头部手写繁琐的 `Get` 和反序列化逻辑。
2.  **极佳的向后扩展性**：未来如果 HTTP 规范增加或修改了某个 Client Hint 头部，你只需要在 `ClientHints` 结构体中加减一行声明并打上 Tag，**解析的核心逻辑一行都不需要改动**。
3.  **RFC 规范级健壮解析**：底层基于 [dunglas/httpsfv](https://github.com/dunglas/httpsfv) 严格遵循 HTTP Structured Field Values 规范，并安全处理了 `httpsfv.Token` 到 Go `string` 的类型转换，避免了简易 `strings.Split` 无法处理的边缘情况。
4.  **良好的容错与降级**：
    *   **零值包容性**：如果浏览器未发送某些高熵字段（默认不发送），解析器会保持其为 Go 零值并成功通过，不报异常。
    *   **旧版本兼容**：如果请求中完全缺失 Client Hints（例如 Firefox 或 Safari），解析将安全返回包含零值属性的结构体，便于你轻松降级为传统 `User-Agent` 字符串解析。

---

## 🛠️ 安装

```bash
go get github.com/lixiangzhong/uach
```

---

## 🚀 快速开始

在你的 HTTP 处理函数中，只需一行代码即可将请求头解析为强类型的结构体：

```go
package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/lixiangzhong/uach"
)

func handler(w http.ResponseWriter, r *http.Request) {
	// 如果需要收集高熵字段（如系统具体版本、CPU架构、机型等），
	// 需在之前的响应中向客户端下发 Accept-CH 头部申请：
	uach.SetAcceptCH(w)

	// 1. 一键解析客户端传来的 Client Hints
	hints, err := uach.ParseRequest(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("解析错误: %v", err), http.StatusBadRequest)
		return
	}

	// 2. 像操作普通结构体一样读取值
	fmt.Printf("浏览器主品牌: %s, 主版本: %s\n", hints.Brands[0].Name, hints.Brands[0].Version)
	fmt.Printf("操作系统平台: %s\n", hints.Platform)
	fmt.Printf("是否是移动端: %t\n", hints.Mobile)

	// 3. 返回结构化 JSON 数据
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(hints)
}

func main() {
	http.HandleFunc("/", handler)
	http.ListenAndServe(":8080", nil)
}
```

---

## 📋 字段映射说明

`uach.ClientHints` 结构体目前自动支持以下标准的 UA-CH 字段映射：

| 结构体字段 | ch Tag (HTTP 请求头) | 数据类型 | 描述 |
| :--- | :--- | :--- | :--- |
| **`Brands`** | `Sec-Ch-Ua` | `[]Brand` | 浏览器品牌与主版本列表（低熵，默认发送） |
| **`Mobile`** | `Sec-Ch-Ua-Mobile` | `bool` | 是否是移动端设备（低熵，默认发送） |
| **`Platform`** | `Sec-Ch-Ua-Platform` | `string` | 操作系统平台名称（低熵，默认发送） |
| **`PlatformVersion`** | `Sec-Ch-Ua-Platform-Version` | `string` | 操作系统平台的具体版本（高熵，需申请） |
| **`Arch`** | `Sec-Ch-Ua-Arch` | `string` | 客户端的 CPU 架构，如 `arm` 或 `x86`（高熵，需申请） |
| **`Bitness`** | `Sec-Ch-Ua-Bitness` | `string` | 架构的位数，如 `64`（高熵，需申请） |
| **`Model`** | `Sec-Ch-Ua-Model` | `string` | 具体的设备型号，如 `Pixel 7`（高熵，需申请） |
| **`FullVersionList`** | `Sec-Ch-Ua-Full-Version-List` | `[]Brand` | 包含精确版本号的完整品牌列表（高熵，需申请） |

---

## ⚡ 性能表现 (Benchmark)

我们在真实物理环境下（Intel Core i5, macOS），对包含全部 8 个高低熵字段的完整请求进行了压力测试：

```bash
go test -bench=. -benchmem
```

测试结果表现如下：

```text
goos: darwin
goarch: amd64
pkg: github.com/lixiangzhong/uach
cpu: Intel(R) Core(TM) i5-1038NG7 CPU @ 2.00GHz
BenchmarkParse-8   	  199167	      5708 ns/op	    2936 B/op	      71 allocs/op
```

*   **极速解析**：单次解析耗时约 **5.7 微秒**（5708 纳秒），单核吞吐量在 **17.5 万次/秒 (QPS)** 以上。
*   **低内存开销**：单次完整解析（8 个字段全面提取，包含多个品牌的 List 与 Token 转换）仅产生约 **2.8 KB** 的堆内存分配。
*   由于应用了**元数据预编译缓存**（在包加载时自动完成反射 Tag 解析），消除了运行时的反射 Tag 读取开销，解析瓶颈仅受限于底层标准的 `httpsfv` 结构化头部语法解码，性能极其优异。

---

## 📄 开源协议

本项目采用 [MIT 协议](LICENSE) 开源。
