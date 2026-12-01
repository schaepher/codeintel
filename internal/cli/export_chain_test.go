package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/schaepher/codeintel/internal/action"
	"github.com/schaepher/codeintel/internal/domain"
	"github.com/schaepher/codeintel/internal/infrastructure/sqlite"
)

// seedChainExportCLI 建最小仓库 + A→B→C 调用链（export chain 端到端）。
func seedChainExportCLI(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"),
		[]byte("module example.com/m\n\ngo 1.21\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	db, err := sqlite.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := sqlite.NewRepo(db)
	nodes := []*domain.CodeEntity{
		{ID: "symbol:go:example.com/m/pkg/a:A", Kind: domain.KindFunction, Name: "A", FilePath: "pkg/a/a.go", LineStart: 3},
		{ID: "symbol:go:example.com/m/pkg/b:B", Kind: domain.KindFunction, Name: "B", FilePath: "pkg/b/b.go", LineStart: 7},
		{ID: "symbol:go:example.com/m/pkg/c:C", Kind: domain.KindFunction, Name: "C", FilePath: "pkg/c/c.go", LineStart: 11},
	}
	facts := []*domain.Fact{
		{SourceID: nodes[0].ID, TargetID: nodes[1].ID, Kind: domain.FactCalls,
			ToolSource: domain.ToolCodeGraph, Confidence: 0.8},
		{SourceID: nodes[1].ID, TargetID: nodes[2].ID, Kind: domain.FactCalls,
			ToolSource: domain.ToolCodeGraph, Confidence: 0.8},
	}
	if _, err := r.SaveBatchStats(nodes, facts, nil); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	return dir
}

func chainExportArgs(dir, out string) []string {
	args := []string{
		"chain",
		"--from", "symbol:go:example.com/m/pkg/a:A",
		"--to", "symbol:go:example.com/m/pkg/c:C",
		"--repo", dir,
	}
	if out != "" {
		args = append(args, "--out", out)
	}
	return args
}

// TestExportChainWritesHTML：--out 写出完整 HTML，数据 JSON 已注入。
func TestExportChainWritesHTML(t *testing.T) {
	dir := seedChainExportCLI(t)
	out := filepath.Join(t.TempDir(), "chain.html")
	if code := cmdExport(chainExportArgs(dir, out)); code != 0 {
		t.Fatalf("export chain exit = %d, want 0", code)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	html := string(b)
	for _, want := range []string{
		"<!DOCTYPE html>", "const CHAIN_DATA", `"chain"`,
		"symbol:go:example.com/m/pkg/a:A",
		"symbol:go:example.com/m/pkg/c:C",
		`"kind": "calls"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("HTML 缺少 %q", want)
		}
	}
	if strings.Contains(html, "__CHAIN_DATA__") {
		t.Error("HTML 仍包含未替换的 __CHAIN_DATA__ 占位符")
	}
}

// TestExportChainStdout：省略 --out 时 HTML 直接写 stdout（可管道）。
func TestExportChainStdout(t *testing.T) {
	dir := seedChainExportCLI(t)
	var code int
	out := captureStdout(func() { code = cmdExport(chainExportArgs(dir, "")) })
	if code != 0 {
		t.Fatalf("export chain exit = %d, want 0", code)
	}
	if !strings.HasPrefix(out, "<!DOCTYPE html>") {
		t.Fatalf("stdout 不是 HTML: %.80q", out)
	}
	if !strings.Contains(out, "const CHAIN_DATA") {
		t.Error("stdout HTML 缺少数据")
	}
}

// TestExportChainRejectsBadArgs：缺参数/非法扩展名/未知选项在开库前拒绝。
func TestExportChainRejectsBadArgs(t *testing.T) {
	dir := seedChainExportCLI(t)
	cases := [][]string{
		{"chain", "--from", "a", "--repo", dir},
		{"chain", "--to", "b", "--repo", dir},
		{"chain", "--from", "a", "--to", "b", "--out", filepath.Join(t.TempDir(), "x.txt"), "--repo", dir},
		{"chain", "--from", "a", "--to", "b", "--max-depth", "0", "--repo", dir},
		{"chain", "--from", "a", "--to", "b", "--bogus", "--repo", dir},
		{"chain", "--from", "--to", "b", "--repo", dir},
	}
	for _, args := range cases {
		if code := cmdExport(args); code != 2 {
			t.Errorf("cmdExport(%v) exit = %d, want 2", args, code)
		}
	}
}

// TestExportChainNoPathWritesNothing：不可达返回 1，不写空/假 HTML。
func TestExportChainNoPathWritesNothing(t *testing.T) {
	dir := seedChainExportCLI(t)
	out := filepath.Join(t.TempDir(), "nope.html")
	args := chainExportArgs(dir, out)
	args = append(args, "--max-depth", "1")
	if code := cmdExport(args); code != 1 {
		t.Fatalf("不可达 exit = %d, want 1", code)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("不可达不应写文件: %v", err)
	}
}

// TestRenderChainHTMLEscapesScript：符号名中的 </script> 不得提前闭合脚本。
func TestRenderChainHTMLEscapesScript(t *testing.T) {
	data := &action.ChainExport{
		Title: "t", Subtitle: "1 个函数", Source: "test",
		Chain: []action.ChainExportNode{{
			ID: "symbol:go:example.com/m/pkg/a:A", Name: "</script><script>alert(1)</script>",
			Package: "example.com/m/pkg/a", Step: 0,
		}},
	}
	html, err := renderChainHTML(data)
	if err != nil {
		t.Fatal(err)
	}
	s := string(html)
	if strings.Contains(s, "</script><script>alert(1)</script>") {
		t.Error("符号名中的 </script> 未转义")
	}
	if !strings.Contains(s, `\u003c/script\u003e`) {
		t.Error("JSON 未按 HTML 安全方式转义 <")
	}
}

// TestExportChainEqualsFlags：--x=y 形态与 .htm 扩展名同样可用。
func TestExportChainEqualsFlags(t *testing.T) {
	dir := seedChainExportCLI(t)
	out := filepath.Join(t.TempDir(), "chain.htm")
	code := cmdExport([]string{
		"chain",
		"--from=symbol:go:example.com/m/pkg/a:A",
		"--to=symbol:go:example.com/m/pkg/c:C",
		"--max-depth=2",
		"--out=" + out,
		"--repo=" + dir,
	})
	if code != 0 {
		t.Fatalf("export chain exit = %d, want 0", code)
	}
	b, err := os.ReadFile(out)
	if err != nil || !strings.Contains(string(b), "const CHAIN_DATA") {
		t.Fatalf("输出 = %v, err %v", len(b), err)
	}
}
