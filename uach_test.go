package uach

import (
	"net/http"
	"testing"
)

func TestParse(t *testing.T) {
	// 模拟真实的 Chrome 149 请求头
	headers := http.Header{}
	headers.Set("Sec-Ch-Ua", `"Google Chrome";v="149", "Chromium";v="149", "Not)A;Brand";v="24"`)
	headers.Set("Sec-Ch-Ua-Mobile", "?0")
	headers.Set("Sec-Ch-Ua-Platform", `"macOS"`)

	ch, err := Parse(headers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// 验证 Brands
	if len(ch.Brands) != 3 {
		t.Errorf("expected 3 brands, got %d", len(ch.Brands))
	}
	if ch.Brands[0].Name != "Google Chrome" || ch.Brands[0].Version != "149" {
		t.Errorf("brand 0 mismatch: %+v", ch.Brands[0])
	}
	if ch.Brands[2].Name != "Not)A;Brand" || ch.Brands[2].Version != "24" {
		t.Errorf("brand 2 mismatch: %+v", ch.Brands[2])
	}

	// 验证 Mobile
	if ch.Mobile {
		t.Errorf("expected Mobile to be false, got true")
	}

	// 验证 Platform
	if ch.Platform != "macOS" {
		t.Errorf("expected platform macOS, got %q", ch.Platform)
	}

	// 验证高熵字段没有被请求时为零值
	if ch.Model != "" || ch.Arch != "" {
		t.Errorf("expected unrequested high entropy fields to be empty, got model=%q arch=%q", ch.Model, ch.Arch)
	}
}

func TestParseHighEntropy(t *testing.T) {
	headers := http.Header{}
	headers.Set("Sec-Ch-Ua", `"Google Chrome";v="149", "Chromium";v="149"`)
	headers.Set("Sec-Ch-Ua-Mobile", "?1")
	headers.Set("Sec-Ch-Ua-Platform", `"Android"`)
	headers.Set("Sec-Ch-Ua-Platform-Version", `"13.0.0"`)
	headers.Set("Sec-Ch-Ua-Arch", `"arm"`)
	headers.Set("Sec-Ch-Ua-Bitness", `"64"`)
	headers.Set("Sec-Ch-Ua-Model", `"Pixel 7"`)
	headers.Set("Sec-Ch-Ua-Full-Version-List", `"Google Chrome";v="149.0.6666.88"`)

	ch, err := Parse(headers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !ch.Mobile {
		t.Errorf("expected Mobile to be true")
	}
	if ch.Platform != "Android" || ch.PlatformVersion != "13.0.0" {
		t.Errorf("platform mismatch: %s %s", ch.Platform, ch.PlatformVersion)
	}
	if ch.Arch != "arm" || ch.Bitness != "64" || ch.Model != "Pixel 7" {
		t.Errorf("high entropy fields mismatch: arch=%q bitness=%q model=%q", ch.Arch, ch.Bitness, ch.Model)
	}
	if len(ch.FullVersionList) != 1 || ch.FullVersionList[0].Version != "149.0.6666.88" {
		t.Errorf("FullVersionList mismatch: %+v", ch.FullVersionList)
	}
}

func TestParseEmpty(t *testing.T) {
	// 空请求头（模拟不支持 Client Hints 的旧浏览器或 Firefox）
	ch, err := Parse(http.Header{})
	if err != nil {
		t.Fatalf("unexpected error on empty headers: %v", err)
	}
	if len(ch.Brands) != 0 || ch.Mobile != false || ch.Platform != "" {
		t.Errorf("expected empty structs for empty headers, got: %+v", ch)
	}
}

func TestParseError(t *testing.T) {
	// 畸形的 Sec-Ch-Ua-Mobile 头部（SFV 格式损坏，如缺少问号）
	headers := http.Header{}
	headers.Set("Sec-Ch-Ua-Mobile", "true") // 应为 ?1

	_, err := Parse(headers)
	if err == nil {
		t.Fatalf("expected error on malformed header, got nil")
	}
}

func BenchmarkParse(b *testing.B) {
	// 仿真包含完整高低熵字段的真实请求
	headers := http.Header{}
	headers.Set("Sec-Ch-Ua", `"Google Chrome";v="149", "Chromium";v="149", "Not)A;Brand";v="24"`)
	headers.Set("Sec-Ch-Ua-Mobile", "?0")
	headers.Set("Sec-Ch-Ua-Platform", `"macOS"`)
	headers.Set("Sec-Ch-Ua-Platform-Version", `"10.15.7"`)
	headers.Set("Sec-Ch-Ua-Arch", `"x86"`)
	headers.Set("Sec-Ch-Ua-Bitness", `"64"`)
	headers.Set("Sec-Ch-Ua-Model", `"Pixel 7"`)
	headers.Set("Sec-Ch-Ua-Full-Version-List", `"Google Chrome";v="149.0.6666.88"`)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = Parse(headers)
	}
}
