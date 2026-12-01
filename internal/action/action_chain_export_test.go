package action

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/schaepher/codeintel/internal/domain"
	"github.com/schaepher/codeintel/internal/infrastructure/sqlite"
)

// seedChainExport 建一个三节点调用链：
//
//	pkg/a:A -> pkg/b:B -> pkg/c:C（calls）
//	pkg/a:A -> pkg/c:C（data_flows_to，用于验证边集选择）
func seedChainExport(t *testing.T) *Actions {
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
	t.Cleanup(func() { db.Close() })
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
		{SourceID: nodes[0].ID, TargetID: nodes[2].ID, Kind: domain.FactDataFlowsTo,
			ToolSource: domain.ToolSSA, Confidence: 1.0},
	}
	if _, err := r.SaveBatchStats(nodes, facts, nil); err != nil {
		t.Fatal(err)
	}
	return New(r)
}

// TestExportChainCalls：链数据、包依赖、文件/行号、标题/副标题。
func TestExportChainCalls(t *testing.T) {
	acts := seedChainExport(t)
	out, err := acts.ExportChain(ChainExportRequest{
		From:     "symbol:go:example.com/m/pkg/a:A",
		To:       "symbol:go:example.com/m/pkg/c:C",
		MaxDepth: 10, ViaCalls: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Chain) != 3 {
		t.Fatalf("链长 = %d, want 3: %+v", len(out.Chain), out.Chain)
	}
	if out.Chain[0].Name != "A" || out.Chain[2].Name != "C" {
		t.Fatalf("节点名 = %q..%q", out.Chain[0].Name, out.Chain[2].Name)
	}
	if out.Chain[1].File != "pkg/b/b.go" || out.Chain[1].Line != 7 {
		t.Errorf("B 文件/行号 = %q:%d, want pkg/b/b.go:7", out.Chain[1].File, out.Chain[1].Line)
	}
	if out.Chain[0].Package != "example.com/m/pkg/a" {
		t.Errorf("A 包 = %q", out.Chain[0].Package)
	}
	if out.Chain[1].Edge == nil || out.Chain[1].Edge.Kind != "calls" {
		t.Errorf("B 入边 = %+v, want calls", out.Chain[1].Edge)
	}
	if len(out.PackageDeps) != 2 {
		t.Errorf("包依赖 = %+v, want 2 条（a→b、b→c）", out.PackageDeps)
	}
	if !strings.Contains(out.Title, "A") || !strings.Contains(out.Title, "C") {
		t.Errorf("标题 = %q", out.Title)
	}
	if out.Subtitle != "2 跳 · 3 个函数 · 3 个包 · 2 条 calls" {
		t.Errorf("副标题 = %q", out.Subtitle)
	}
}

// TestExportChainEdgeSet：ViaCalls=false 走数据流边集（A→C 直达）。
func TestExportChainEdgeSet(t *testing.T) {
	acts := seedChainExport(t)
	callOut, err := acts.ExportChain(ChainExportRequest{
		From: "symbol:go:example.com/m/pkg/a:A", To: "symbol:go:example.com/m/pkg/c:C",
		MaxDepth: 10, ViaCalls: true,
	})
	if err != nil || len(callOut.Chain) != 3 {
		t.Fatalf("calls 链 = %+v, err %v", callOut, err)
	}
	flowOut, err := acts.ExportChain(ChainExportRequest{
		From: "symbol:go:example.com/m/pkg/a:A", To: "symbol:go:example.com/m/pkg/c:C",
		MaxDepth: 10, ViaCalls: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(flowOut.Chain) != 2 || flowOut.Chain[1].Edge == nil ||
		flowOut.Chain[1].Edge.Kind != "data_flows_to" {
		t.Fatalf("数据流链 = %+v", flowOut.Chain)
	}
}

// TestExportChainNoPath：不可达必须报错（不写只有端点的假链）。
func TestExportChainNoPath(t *testing.T) {
	acts := seedChainExport(t)
	if _, err := acts.ExportChain(ChainExportRequest{
		From: "symbol:go:example.com/m/pkg/a:A", To: "symbol:go:example.com/m/pkg/c:C",
		MaxDepth: 1, ViaCalls: true,
	}); err == nil || !strings.Contains(err.Error(), "无路径") {
		t.Fatalf("深度不足 err = %v, want 无路径", err)
	}
}

// TestExportChainSingleNode：A→A 允许（1 个节点、0 跳），便于导出单函数视图。
func TestExportChainSingleNode(t *testing.T) {
	acts := seedChainExport(t)
	out, err := acts.ExportChain(ChainExportRequest{
		From: "symbol:go:example.com/m/pkg/a:A", To: "symbol:go:example.com/m/pkg/a:A",
		MaxDepth: 10, ViaCalls: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Chain) != 1 || len(out.PackageDeps) != 0 {
		t.Fatalf("单节点导出 = %+v", out)
	}
	if out.Subtitle != "0 跳 · 1 个函数 · 1 个包" {
		t.Errorf("单节点副标题 = %q", out.Subtitle)
	}
}
