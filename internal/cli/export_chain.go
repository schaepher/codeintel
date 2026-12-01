package cli

// `export chain`——把指定两端点之间的调用链导出为 3D 分层 HTML。
// 数据获取/编排在 action.ExportChain；本文件只做参数解析、模板注入与
// 文件写出（渲染留 cli，符合 R89 分层）。

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/schaepher/codeintel/internal/action"
	"github.com/schaepher/codeintel/internal/infrastructure/sqlite"
	"github.com/schaepher/codeintel/internal/logging"
	"go.uber.org/zap"
)

// chain3DTemplate 是页面骨架；`__CHAIN_DATA__` 是唯一数据占位符
// （JSON 直接注入 ES module，避免模板引擎与页面内 JS 花括号冲突）。
//
//go:embed chain3d_template.html
var chain3DTemplate string

const chainExportUsage = `用法:
  codeintel export chain --from <A> --to <B> [--max-depth N] [--out <file.html>] [--repo <path>]

说明:
  - 用 calls 边集查询 A→B 的最短调用链（同 query path --format calls）。
  - 导出为 3D 分层 HTML：包为层、函数为节点、调用/回调边着色。
  - --out 省略时 HTML 写 stdout；指定时必须是 .html/.htm 扩展名。
  - --max-depth 为 BFS 深度上限（默认 50，合法范围 1–1000）。
`

type chainExportFlags struct {
	from, to, out, repo string
	maxDepth            int
}

// cmdExportChain 实现 `codeintel export chain`。
func cmdExportChain(args []string) int {
	logger := zap.L()
	logger.Debug("enter cmdExportChain")
	defer logger.Debug("exit cmdExportChain")

	for _, a := range args {
		if a == "--help" || a == "-h" {
			fmt.Fprint(os.Stderr, chainExportUsage)
			return 0
		}
	}
	f, err := parseChainExportFlags(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n\n%s", err, chainExportUsage)
		return 2
	}
	if f.from == "" || f.to == "" {
		fmt.Fprintf(os.Stderr, "error: --from 与 --to 都是必需的\n\n%s", chainExportUsage)
		return 2
	}
	if f.out != "" && !isHTMLPath(f.out) {
		fmt.Fprintf(os.Stderr, "error: --out 必须是 .html/.htm 文件（得到 %q）\n", f.out)
		return 2
	}

	abs, _, err := resolveRepo(f.repo)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		if f.repo == "." {
			printRepoHint()
		}
		return 1
	}
	if err := logging.ToFile(abs); err != nil {
		fmt.Fprintf(os.Stderr, "warning: 日志切换失败: %v\n", err)
	}
	db, err := sqlite.Open(abs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	defer db.Close()
	acts := action.New(sqlite.NewRepo(db))

	chain, err := acts.ExportChain(action.ChainExportRequest{
		From: f.from, To: f.to, MaxDepth: f.maxDepth, ViaCalls: true,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	html, err := renderChainHTML(chain)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	if f.out == "" {
		fmt.Print(string(html))
		return 0
	}
	if err := os.WriteFile(f.out, html, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "error: 写入 %s: %v\n", f.out, err)
		return 1
	}
	fmt.Printf("已导出调用链 HTML（%d 跳，%d 个函数）到 %s\n",
		len(chain.Chain)-1, len(chain.Chain), f.out)
	return 0
}

// parseChainExportFlags 严格解析 export chain 参数：未知选项/缺值/
// 多余的裸参数都在开库前拒绝（不静默忽略）。
func parseChainExportFlags(args []string) (chainExportFlags, error) {
	f := chainExportFlags{repo: ".", maxDepth: 50}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--from" || strings.HasPrefix(a, "--from="):
			v, ni, err := chainFlagValue(args, i, "--from")
			if err != nil {
				return f, err
			}
			f.from, i = v, ni
		case a == "--to" || strings.HasPrefix(a, "--to="):
			v, ni, err := chainFlagValue(args, i, "--to")
			if err != nil {
				return f, err
			}
			f.to, i = v, ni
		case a == "--out" || strings.HasPrefix(a, "--out="):
			v, ni, err := chainFlagValue(args, i, "--out")
			if err != nil {
				return f, err
			}
			f.out, i = v, ni
		case a == "--repo" || strings.HasPrefix(a, "--repo="):
			v, ni, err := chainFlagValue(args, i, "--repo")
			if err != nil {
				return f, err
			}
			f.repo, i = v, ni
		case a == "--max-depth" || strings.HasPrefix(a, "--max-depth="):
			v, ni, err := chainFlagValue(args, i, "--max-depth")
			if err != nil {
				return f, err
			}
			n, err := strconv.Atoi(v)
			if err != nil || n <= 0 || n > 1000 {
				return f, fmt.Errorf("--max-depth 须为 1–1000 的整数（得到 %q）", v)
			}
			f.maxDepth, i = n, ni
		case strings.HasPrefix(a, "-"):
			return f, fmt.Errorf("未知选项 %q", a)
		default:
			return f, fmt.Errorf("多余的位置参数 %q（请用 --from/--to）", a)
		}
	}
	return f, nil
}

// chainFlagValue 取 `--x=v` 或 `--x v` 的值；缺少/空值/后接 flag 都拒绝。
func chainFlagValue(args []string, i int, name string) (string, int, error) {
	a := args[i]
	if strings.HasPrefix(a, name+"=") {
		v := strings.TrimPrefix(a, name+"=")
		if v == "" {
			return "", i, fmt.Errorf("%s 缺少值", name)
		}
		return v, i, nil
	}
	if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
		return "", i, fmt.Errorf("%s 缺少值", name)
	}
	return args[i+1], i + 1, nil
}

func isHTMLPath(path string) bool {
	p := strings.ToLower(strings.TrimSpace(path))
	return strings.HasSuffix(p, ".html") || strings.HasSuffix(p, ".htm")
}

// renderChainHTML 把链数据 JSON 注入页面骨架。
// encoding/json 会把 < > & 转成 \u003c 等，符号名里即使有 </script>
// 也不会提前闭合脚本标签。
func renderChainHTML(chain *action.ChainExport) ([]byte, error) {
	if chain == nil {
		return nil, fmt.Errorf("调用链数据为空")
	}
	data, err := json.MarshalIndent(chain, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("序列化调用链: %w", err)
	}
	if !strings.Contains(chain3DTemplate, "__CHAIN_DATA__") {
		return nil, fmt.Errorf("HTML 模板缺少 __CHAIN_DATA__ 占位符")
	}
	return []byte(strings.Replace(chain3DTemplate, "__CHAIN_DATA__", string(data), 1)), nil
}
