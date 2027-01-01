package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/cillian-work/roblox-go/internal/compiler"
)

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
}

type rpcNotification struct {
	JSONRPC string `json:"jsonrpc"`
	Method  string `json:"method"`
	Params  any    `json:"params"`
}

var luauHoverMap = map[string]string{
	"GetService":              "`game:GetService(name)`",
	"NewInstance":             "`Instance.new(className)`",
	"Wait":                    "`task.wait(seconds)`",
	"Spawn":                   "`task.spawn(fn, ...)`",
	"Defer":                   "`task.defer(fn, ...)`",
	"Delay":                   "`task.delay(seconds, fn, ...)`",
	"Cancel":                  "`task.cancel(thread)`",
	"ContentFromObject":       "`Content.fromObject(obj)`",
	"PCall":                   "`pcall(fn, ...)`",
	"XPCall":                  "`xpcall(fn, handler, ...)`",
	"Players":                 "`game:GetService(\"Players\")`",
	"RunService":              "`game:GetService(\"RunService\")`",
	"TweenService":            "`game:GetService(\"TweenService\")`",
	"UserInputService":        "`game:GetService(\"UserInputService\")`",
	"HttpService":             "`game:GetService(\"HttpService\")`",
	"DataStoreService":        "`game:GetService(\"DataStoreService\")`",
	"CollectionService":       "`game:GetService(\"CollectionService\")`",
	"MarketplaceService":      "`game:GetService(\"MarketplaceService\")`",
	"AssetService":            "`game:GetService(\"AssetService\")`",
	"ReplicatedStorage":       "`game:GetService(\"ReplicatedStorage\")`",
	"ServerStorage":           "`game:GetService(\"ServerStorage\")`",
	"ServerScriptService":     "`game:GetService(\"ServerScriptService\")`",
	"Lighting":                "`game:GetService(\"Lighting\")`",
	"SoundService":            "`game:GetService(\"SoundService\")`",
	"Workspace":               "`workspace`",
	"Game":                    "`game`",
	"Script":                  "`script`",
	"NewVector3":              "`Vector3.new(x, y, z)`",
	"NewVector2":              "`Vector2.new(x, y)`",
	"NewCFrame":               "`CFrame.new(...)`",
	"CFrameAngles":            "`CFrame.Angles(rx, ry, rz)`",
	"CFrameLookAt":            "`CFrame.lookAt(at, lookAt)`",
	"NewColor3":               "`Color3.new(r, g, b)`",
	"Color3RGB":               "`Color3.fromRGB(r, g, b)`",
	"Color3HSV":               "`Color3.fromHSV(h, s, v)`",
	"NewUDim":                 "`UDim.new(scale, offset)`",
	"NewUDim2":                "`UDim2.new(xs, xo, ys, yo)`",
	"NewTweenInfo":            "`TweenInfo.new(...)`",
	"NewRaycastParams":        "`RaycastParams.new()`",
	"NewOverlapParams":        "`OverlapParams.new()`",
	"NewEvent":                "`RuntimeLib.violet.event(name)` (typed RemoteEvent)",
	"NewUnreliableEvent":      "`RuntimeLib.violet.unreliableEvent(name)` (typed UnreliableRemoteEvent)",
	"NewFunction":             "`RuntimeLib.violet.func(name)` (typed RemoteFunction)",
	"NewStore":                "`RuntimeLib.violet.store(initial)` (reactive state store)",
	"RegisterService":         "`RuntimeLib.violet.registerService(name, svc)`",
	"RegisterServiceWithDeps": "`RuntimeLib.violet.registerServiceWithDeps(name, svc, deps...)`",
	"RegisterController":      "`RuntimeLib.violet.registerController(name, ctrl)`",
	"RegisterComponent":       "`RuntimeLib.violet.registerComponent(tag, ctor)`",
	"Start":                   "`RuntimeLib.violet.start()`",
}

type localSymbol struct {
	name   string
	pkg    string
	file   string
	detail string
}

type docState struct {
	root    string
	docs    map[string]string
	symbols map[string]localSymbol
}

func (s *docState) scanWorkspace() {
	s.symbols = make(map[string]localSymbol)
	if s.root == "" {
		return
	}
	fset := token.NewFileSet()
	_ = filepath.WalkDir(s.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "out" || d.Name() == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return nil
		}
		pkg := file.Name.Name
		base := strings.TrimSuffix(d.Name(), ".go")
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.IsExported() {
				var params []string
				if fn.Type.Params != nil {
					for _, fl := range fn.Type.Params.List {
						for _, n := range fl.Names {
							params = append(params, fmt.Sprintf("%s %s", n.Name, exprString(fl.Type)))
						}
					}
				}
				sig := fmt.Sprintf("func %s.%s(%s)", pkg, fn.Name.Name, strings.Join(params, ", "))
				if fn.Type.Results != nil && len(fn.Type.Results.List) > 0 {
					var rets []string
					for _, fl := range fn.Type.Results.List {
						rets = append(rets, exprString(fl.Type))
					}
					sig += " " + strings.Join(rets, ", ")
				}
				s.symbols[fn.Name.Name] = localSymbol{
					name:   fn.Name.Name,
					pkg:    base,
					file:   path,
					detail: sig,
				}
			}
		}
		return nil
	})
}

func exprString(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return "*" + exprString(t.X)
	case *ast.ArrayType:
		return "[]" + exprString(t.Elt)
	case *ast.MapType:
		return "map[" + exprString(t.Key) + "]" + exprString(t.Value)
	case *ast.SelectorExpr:
		return exprString(t.X) + "." + t.Sel.Name
	default:
		return "any"
	}
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	state := &docState{
		docs:    make(map[string]string),
		symbols: make(map[string]localSymbol),
	}

	for {
		body, err := readMessage(reader)
		if err != nil {
			if err == io.EOF {
				return
			}
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal(body, &req); err != nil {
			continue
		}
		handleRequest(writer, state, req)
	}
}

func readMessage(r *bufio.Reader) ([]byte, error) {
	contentLen := 0
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		line = strings.TrimSpace(line)
		if line == "" {
			break
		}
		if strings.HasPrefix(strings.ToLower(line), "content-length:") {
			raw := strings.TrimSpace(line[len("content-length:"):])
			n, err := strconv.Atoi(raw)
			if err == nil {
				contentLen = n
			}
		}
	}
	if contentLen <= 0 {
		return nil, fmt.Errorf("empty message")
	}
	buf := make([]byte, contentLen)
	_, err := io.ReadFull(r, buf)
	return buf, err
}

func writeMessage(w *bufio.Writer, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		return
	}
	_, _ = fmt.Fprintf(w, "Content-Length: %d\r\n\r\n", len(data))
	_, _ = w.Write(data)
	_ = w.Flush()
}

func handleRequest(w *bufio.Writer, state *docState, req rpcRequest) {
	switch req.Method {
	case "initialize":
		var initP struct {
			RootURI string `json:"rootUri"`
		}
		if json.Unmarshal(req.Params, &initP) == nil && initP.RootURI != "" {
			state.root = uriToPath(initP.RootURI)
			state.scanWorkspace()
		}
		writeMessage(w, rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"capabilities": map[string]any{
					"textDocumentSync": 1,
					"hoverProvider":    true,
					"completionProvider": map[string]any{
						"triggerCharacters": []string{"."},
					},
				},
				"serverInfo": map[string]string{
					"name":    "rbxgo-lsp",
					"version": "1.0.0",
				},
			},
		})
	case "shutdown":
		writeMessage(w, rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: nil})
	case "exit":
		os.Exit(0)
	case "textDocument/didOpen":
		var p struct {
			TextDocument struct {
				URI  string `json:"uri"`
				Text string `json:"text"`
			} `json:"textDocument"`
		}
		if json.Unmarshal(req.Params, &p) == nil {
			state.docs[p.TextDocument.URI] = p.TextDocument.Text
			publishDiagnostics(w, p.TextDocument.URI, p.TextDocument.Text)
		}
	case "textDocument/didChange":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
			ContentChanges []struct {
				Text string `json:"text"`
			} `json:"contentChanges"`
		}
		if json.Unmarshal(req.Params, &p) == nil && len(p.ContentChanges) > 0 {
			text := p.ContentChanges[len(p.ContentChanges)-1].Text
			state.docs[p.TextDocument.URI] = text
			publishDiagnostics(w, p.TextDocument.URI, text)
		}
	case "textDocument/didClose":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
		}
		if json.Unmarshal(req.Params, &p) == nil {
			delete(state.docs, p.TextDocument.URI)
		}
	case "textDocument/hover":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
			Position struct {
				Line      int `json:"line"`
				Character int `json:"character"`
			} `json:"position"`
		}
		if json.Unmarshal(req.Params, &p) != nil {
			writeMessage(w, rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: nil})
			return
		}
		text := state.docs[p.TextDocument.URI]
		word := wordAt(text, p.Position.Line, p.Position.Character)
		if info, ok := luauHoverMap[word]; ok {
			writeMessage(w, rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result: map[string]any{
					"contents": map[string]string{
						"kind":  "markdown",
						"value": fmt.Sprintf("**roblox-go (`rbxgoc`)**\n\nCompiles to Luau: %s", info),
					},
				},
			})
			return
		}
		if sym, ok := state.symbols[word]; ok {
			writeMessage(w, rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result: map[string]any{
					"contents": map[string]string{
						"kind":  "markdown",
						"value": fmt.Sprintf("**Local package (`%s`)**\n\n```go\n%s\n```\n\nDefined in `%s`", sym.pkg, sym.detail, filepath.Base(sym.file)),
					},
				},
			})
			return
		}
		writeMessage(w, rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: nil})
	case "textDocument/completion":
		state.scanWorkspace()
		var items []map[string]any
		for name, detail := range luauHoverMap {
			items = append(items, map[string]any{
				"label":  name,
				"kind":   3,
				"detail": "Luau: " + strings.Trim(detail, "`"),
			})
		}
		for _, sym := range state.symbols {
			items = append(items, map[string]any{
				"label":  sym.name,
				"kind":   3,
				"detail": sym.detail,
			})
		}
		writeMessage(w, rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"isIncomplete": false, "items": items},
		})
	}
}

func publishDiagnostics(w *bufio.Writer, uri, text string) {
	path := uriToPath(uri)
	var diags []map[string]any
	if strings.HasSuffix(path, ".go") {
		if _, err := compiler.CompileSource(path, text, compiler.Options{}); err != nil {
			diags = append(diags, map[string]any{
				"range": map[string]any{
					"start": map[string]int{"line": 0, "character": 0},
					"end":   map[string]int{"line": 0, "character": 1},
				},
				"severity": 1,
				"source":   "rbxgo-lsp",
				"message":  err.Error(),
			})
		}
	}
	writeMessage(w, rpcNotification{
		JSONRPC: "2.0",
		Method:  "textDocument/publishDiagnostics",
		Params: map[string]any{
			"uri":         uri,
			"diagnostics": diags,
		},
	})
}

func uriToPath(uri string) string {
	u, err := url.Parse(uri)
	if err != nil {
		return uri
	}
	p := u.Path
	if len(p) >= 3 && p[0] == '/' && p[2] == ':' {
		p = p[1:]
	}
	return filepath.FromSlash(p)
}

func wordAt(text string, line, col int) string {
	lines := strings.Split(text, "\n")
	if line < 0 || line >= len(lines) {
		return ""
	}
	l := lines[line]
	if col > len(l) {
		col = len(l)
	}
	isWord := func(b byte) bool {
		return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
	}
	start := col
	for start > 0 && isWord(l[start-1]) {
		start--
	}
	end := col
	for end < len(l) && isWord(l[end]) {
		end++
	}
	return l[start:end]
}
