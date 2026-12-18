package custompages

import (
	"strings"
	"testing"
)

func TestRenderEscapesPlaceholderValues(t *testing.T) {
	output := Render("forbidden", PageConfig{
		HTML: `<h1>{{title}}</h1><p>{{message}}</p><code>{{code}}</code>`,
	}, PageContext{
		Status:  403,
		Title:   `<script>alert(1)</script>`,
		Code:    `a"b`,
		Message: `<b>denied</b>`,
	})
	if strings.Contains(output, "<script>alert(1)</script>") || strings.Contains(output, `<b>denied</b>`) {
		t.Fatalf("placeholder values were not escaped: %s", output)
	}
	if !strings.Contains(output, "&lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Fatalf("expected escaped title: %s", output)
	}
}

func TestBuiltinTemplateContainsStatusAndTitle(t *testing.T) {
	output := Render("not_found", PageConfig{Title: "自定义标题"}, PageContext{
		Status:  404,
		Path:    "/missing",
		Message: "页面不存在",
	})
	for _, expected := range []string{"404", "自定义标题", "页面不存在", "/missing", "prefers-color-scheme"} {
		if !strings.Contains(output, expected) {
			t.Fatalf("builtin output missing %q", expected)
		}
	}
}
