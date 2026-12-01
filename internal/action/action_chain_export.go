package action

// `export chain` 的数据编排：把 query path 的调用链转换成 3D 分层 HTML
// 所需的结构（链上节点 + 入边 + 包依赖）。渲染（HTML 模板注入）留 cli，
// 本文件只回答“链上有哪些节点/边、文件与行号是什么”。

import (
	"fmt"
	"sort"
	"strings"

	"github.com/schaepher/codeintel/internal/domain"
	"go.uber.org/zap"
)

// ChainExportRequest 指定一条调用链（两端锚点 + 深度预算）。
type ChainExportRequest struct {
	From     string // 起点（canonical ID 或名称，Path 内部解析）
	To       string // 终点
	MaxDepth int    // BFS 深度上限；<=0 时按 query path 默认 50
	ViaCalls bool   // true = calls 边集（调用链）；false = 数据流边集
}

// ChainExportEdge 到达节点的入边（HTML 用 kind 选线型）。
type ChainExportEdge struct {
	Kind       string  `json:"kind"`
	Line       int     `json:"line,omitempty"`
	Confidence float64 `json:"confidence,omitempty"`
}

// ChainExportNode 链上节点（step 从 0 开始）。
type ChainExportNode struct {
	ID      string           `json:"id"`
	Name    string           `json:"name"`
	Package string           `json:"package"`
	File    string           `json:"file,omitempty"`
	Line    int              `json:"line,omitempty"`
	Kind    string           `json:"kind,omitempty"`
	Step    int              `json:"step"`
	Edge    *ChainExportEdge `json:"edge,omitempty"`
}

// ChainPackageDep 相邻节点跨包时的依赖边（分层布局用）。
type ChainPackageDep struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// ChainExport 3D 调用链 HTML 的数据契约（JSON 直接注入模板）。
type ChainExport struct {
	Title       string            `json:"title"`
	Subtitle    string            `json:"subtitle"`
	Source      string            `json:"source"`
	Chain       []ChainExportNode `json:"chain"`
	PackageDeps []ChainPackageDep `json:"packageDeps,omitempty"`
}

// ExportChain 查询两端点间路径并整理成 HTML 数据。
// 与 `query path --format calls` 同一边集/深度语义；不可达返回错误
// （CLI 不写空 HTML），而不是返回一条只有端点的假链。
func (a *Actions) ExportChain(req ChainExportRequest) (*ChainExport, error) {
	logger := zap.L()
	logger.Info("enter (Actions).ExportChain",
		zap.String("from", req.From), zap.String("to", req.To),
		zap.Int("max_depth", req.MaxDepth), zap.Bool("via_calls", req.ViaCalls))
	defer logger.Info("exit (Actions).ExportChain")

	depth := req.MaxDepth
	if depth <= 0 {
		depth = 50
	}
	rows, err := a.Path(req.From, req.To, depth, req.ViaCalls)
	if err != nil {
		return nil, err
	}
	setName := "calls"
	if !req.ViaCalls {
		setName = "dataflow"
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("无路径：%s → %s（%s 边集、深度 %d 内不可达；可先用 query path 检查）",
			req.From, req.To, setName, depth)
	}

	// 批量取节点文件/行号：Path 行只带 ID/名称/种类/行号，文件路径
	// 在这层补（一次 IN 查询，避免逐节点点查）。
	ids := make([]domain.CanonicalID, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	entities, err := a.repo.GetSymbolsByIDs(ids)
	if err != nil {
		return nil, fmt.Errorf("读取链上符号: %w", err)
	}
	byID := make(map[domain.CanonicalID]*domain.CodeEntity, len(entities))
	for _, n := range entities {
		byID[n.ID] = n
	}

	out := &ChainExport{Chain: make([]ChainExportNode, 0, len(rows))}
	pkgSeen := map[string]bool{}
	for i, r := range rows {
		node := ChainExportNode{
			ID:      string(r.ID),
			Name:    r.Name,
			Package: pkgPathOf(string(r.ID)),
			File:    r.FilePath,
			Line:    r.Line,
			Kind:    string(r.Kind),
			Step:    i,
		}
		if ent := byID[r.ID]; ent != nil {
			if node.Name == "" {
				node.Name = ent.Name
			}
			if node.Kind == "" {
				node.Kind = string(ent.Kind)
			}
			if node.File == "" {
				node.File = ent.FilePath
			}
			if node.Line <= 0 {
				node.Line = ent.LineStart
			}
		}
		if i > 0 {
			node.Edge = &ChainExportEdge{Kind: chainEdgeKind(r.EdgeKinds)}
		}
		if node.Package != "" {
			pkgSeen[node.Package] = true
		}
		out.Chain = append(out.Chain, node)
	}
	out.PackageDeps = chainPackageDeps(out.Chain)
	out.Title = chainExportTitle(out.Chain)
	out.Subtitle = chainExportSubtitle(out.Chain, len(pkgSeen))
	out.Source = fmt.Sprintf("codeintel export chain --from %q --to %q --max-depth %d",
		req.From, req.To, depth)
	return out, nil
}

// chainEdgeKind 取路径行的边类型；GetPath 每跳只有一个 kind，
// 若上层传入逗号连接的类型，取第一段（不改变 BFS 语义）。
func chainEdgeKind(raw string) string {
	s := strings.TrimSpace(raw)
	if i := strings.IndexByte(s, ','); i >= 0 {
		s = strings.TrimSpace(s[:i])
	}
	if s == "" {
		return "calls"
	}
	return s
}

// chainPackageDeps 相邻节点跨包时记录依赖（去重、保持链上顺序）。
func chainPackageDeps(nodes []ChainExportNode) []ChainPackageDep {
	out := make([]ChainPackageDep, 0)
	seen := map[string]bool{}
	for i := 1; i < len(nodes); i++ {
		a, b := nodes[i-1].Package, nodes[i].Package
		if a == "" || b == "" || a == b {
			continue
		}
		key := a + "\x00" + b
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, ChainPackageDep{From: a, To: b})
	}
	return out
}

func chainDisplayName(n ChainExportNode) string {
	if n.Name != "" {
		return n.Name
	}
	if i := strings.LastIndex(n.ID, ":"); i >= 0 {
		return n.ID[i+1:]
	}
	return n.ID
}

func chainExportTitle(nodes []ChainExportNode) string {
	if len(nodes) == 0 {
		return "调用链"
	}
	from, to := chainDisplayName(nodes[0]), chainDisplayName(nodes[len(nodes)-1])
	if from == to {
		return "调用链 · " + from
	}
	return fmt.Sprintf("调用链 · %s → %s", from, to)
}

// chainExportSubtitle 生成“11 跳 · 12 个函数 · 7 个包 · 10 条 calls …”，
// 边类型按字典序输出，保证同一链多次导出文本稳定。
func chainExportSubtitle(nodes []ChainExportNode, pkgCount int) string {
	hops := len(nodes) - 1
	if hops < 0 {
		hops = 0
	}
	kinds := map[string]int{}
	for i := 1; i < len(nodes); i++ {
		k := "calls"
		if nodes[i].Edge != nil && nodes[i].Edge.Kind != "" {
			k = nodes[i].Edge.Kind
		}
		kinds[k]++
	}
	parts := []string{
		fmt.Sprintf("%d 跳", hops),
		fmt.Sprintf("%d 个函数", len(nodes)),
		fmt.Sprintf("%d 个包", pkgCount),
	}
	keys := make([]string, 0, len(kinds))
	for k := range kinds {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%d 条 %s", kinds[k], k))
	}
	return strings.Join(parts, " · ")
}
