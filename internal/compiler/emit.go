package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

const defaultIncludePath = `game:GetService("ReplicatedStorage"):WaitForChild("include"):WaitForChild("RuntimeLib")`

type emitter struct {
	fset         *token.FileSet
	file         *ast.File
	opts         Options
	buf          strings.Builder
	indent       int
	needsRuntime bool

	imports map[string]string

	structTypes map[string][]structField

	structMethods map[string]map[string]bool

	exported []string

	deferStackVar string

	namedReturns []string

	iotaCounter int
}

type structField struct {
	name string
	typ  ast.Expr
}

func newEmitter(fset *token.FileSet, file *ast.File, opts Options) *emitter {
	return &emitter{
		fset:          fset,
		file:          file,
		opts:          opts,
		imports:       make(map[string]string),
		structTypes:   make(map[string][]structField),
		structMethods: make(map[string]map[string]bool),
	}
}

func (e *emitter) emitFile() string {

	for _, imp := range e.file.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		alias := ""
		if imp.Name != nil {
			alias = imp.Name.Name
		} else {
			parts := strings.Split(path, "/")
			alias = parts[len(parts)-1]
		}
		if alias != "_" && alias != "." {
			e.imports[alias] = path
		}
	}

	for _, decl := range e.file.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			if d.Tok == token.TYPE {
				for _, spec := range d.Specs {
					ts := spec.(*ast.TypeSpec)
					if st, ok := ts.Type.(*ast.StructType); ok {
						e.structTypes[ts.Name.Name] = collectStructFields(st)
						if ts.Name.IsExported() {
							e.exported = append(e.exported, ts.Name.Name)
						}
					}
				}
			} else if d.Tok == token.VAR || d.Tok == token.CONST {
				for _, spec := range d.Specs {
					vs := spec.(*ast.ValueSpec)
					for _, name := range vs.Names {
						if name.IsExported() {
							e.exported = append(e.exported, name.Name)
						}
					}
				}
			}
		case *ast.FuncDecl:
			if d.Recv != nil && len(d.Recv.List) > 0 {
				recvName := receiverTypeName(d.Recv.List[0].Type)
				if recvName != "" {
					if e.structMethods[recvName] == nil {
						e.structMethods[recvName] = make(map[string]bool)
					}
					e.structMethods[recvName][d.Name.Name] = true
				}
			} else if d.Name.IsExported() && d.Name.Name != "main" {
				e.exported = append(e.exported, d.Name.Name)
			}
		}
	}

	e.buf.Reset()
	hasMain := false
	for _, decl := range e.file.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			if d.Tok != token.IMPORT {
				e.emitGenDecl(d)
			}
		case *ast.FuncDecl:
			if d.Recv == nil && d.Name.Name == "main" {
				hasMain = true
			}
			e.emitFuncDecl(d)
		}
	}

	if hasMain && e.opts.IsScript {
		e.writeln("")
		e.writeln("main()")
	}

	if !e.opts.IsScript && len(e.exported) > 0 {
		e.writeln("")
		e.writeln("return {")
		e.indent++
		seen := make(map[string]bool)
		for _, name := range e.exported {
			if seen[name] {
				continue
			}
			seen[name] = true
			id := safeIdent(name)
			e.writeln(fmt.Sprintf("%s = %s,", name, id))
		}
		e.indent--
		e.writeln("}")
	}

	body := e.buf.String()

	var out strings.Builder
	out.WriteString("-- Compiled with roblox-go (rbxgoc)\n")
	if e.needsRuntime {
		incPath := e.opts.IncludePath
		if incPath == "" {
			incPath = defaultIncludePath
		}
		out.WriteString("local RuntimeLib = require(" + incPath + ")\n")
	}

	for _, imp := range e.file.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil || isBuiltinImport(path) {
			continue
		}
		alias := ""
		if imp.Name != nil {
			alias = imp.Name.Name
		} else {
			parts := strings.Split(path, "/")
			alias = parts[len(parts)-1]
		}
		if alias == "_" || alias == "." {
			continue
		}
		if e.opts.Rojo != nil {
			if resolved, ok := e.opts.Rojo.ResolveImport(path); ok {
				out.WriteString(fmt.Sprintf("local %s = require(%s)\n", safeIdent(alias), resolved))
				continue
			}
		}
		parts := strings.Split(path, "/")
		modName := parts[len(parts)-1]
		out.WriteString(fmt.Sprintf("local %s = require(script.Parent:WaitForChild(%s))\n", safeIdent(alias), escapeLuaString(modName)))
	}

	out.WriteString("\n")
	out.WriteString(strings.TrimLeft(body, "\n"))
	return out.String()
}

func collectStructFields(st *ast.StructType) []structField {
	var fields []structField
	if st.Fields == nil {
		return fields
	}
	for _, f := range st.Fields.List {
		if len(f.Names) == 0 {
			continue
		}
		for _, n := range f.Names {
			fields = append(fields, structField{name: n.Name, typ: f.Type})
		}
	}
	return fields
}

func receiverTypeName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		if id, ok := t.X.(*ast.Ident); ok {
			return id.Name
		}
	}
	return ""
}

func (e *emitter) emitGenDecl(d *ast.GenDecl) {
	switch d.Tok {
	case token.TYPE:
		for _, spec := range d.Specs {
			ts := spec.(*ast.TypeSpec)
			if st, ok := ts.Type.(*ast.StructType); ok {
				e.emitStructDef(ts.Name.Name, st)
			}
		}
	case token.VAR:
		for _, spec := range d.Specs {
			vs := spec.(*ast.ValueSpec)
			for i, name := range vs.Names {
				if name.Name == "_" {
					continue
				}
				var val string
				if i < len(vs.Values) {
					val = e.emitExpr(vs.Values[i])
				} else {
					val = e.zeroValue(vs.Type)
				}
				e.writeln(fmt.Sprintf("local %s = %s", safeIdent(name.Name), val))
			}
		}
	case token.CONST:
		e.iotaCounter = 0
		var lastVals []ast.Expr
		for _, spec := range d.Specs {
			vs := spec.(*ast.ValueSpec)
			if len(vs.Values) > 0 {
				lastVals = vs.Values
			}
			for i, name := range vs.Names {
				if name.Name == "_" {
					continue
				}
				var val string
				if i < len(lastVals) {
					val = e.emitExpr(lastVals[i])
				} else {
					val = strconv.Itoa(e.iotaCounter)
				}
				e.writeln(fmt.Sprintf("local %s = %s", safeIdent(name.Name), val))
			}
			e.iotaCounter++
		}
	}
	e.writeln("")
}

func (e *emitter) emitStructDef(name string, st *ast.StructType) {
	id := safeIdent(name)
	e.writeln(fmt.Sprintf("local %s = {}", id))
	e.writeln(fmt.Sprintf("%s.__index = %s", id, id))
	e.writeln(fmt.Sprintf("function %s.new(props)", id))
	e.indent++
	e.writeln("local self = setmetatable({}, " + id + ")")
	e.writeln("props = props or {}")
	for _, f := range collectStructFields(st) {
		def := e.zeroValue(f.typ)
		e.writeln(fmt.Sprintf("self.%s = if props.%s ~= nil then props.%s else %s", f.name, f.name, f.name, def))
	}
	e.writeln("return self")
	e.indent--
	e.writeln("end")
	e.writeln("")
}

func (e *emitter) emitFuncDecl(d *ast.FuncDecl) {
	var params []string
	var recvName, recvType string

	if d.Recv != nil && len(d.Recv.List) > 0 {
		recvType = receiverTypeName(d.Recv.List[0].Type)
		if len(d.Recv.List[0].Names) > 0 {
			recvName = d.Recv.List[0].Names[0].Name
		}
	}

	if d.Type.Params != nil {
		for _, field := range d.Type.Params.List {
			_, isVariadic := field.Type.(*ast.Ellipsis)
			if len(field.Names) == 0 {
				if isVariadic {
					params = append(params, "...")
				} else {
					params = append(params, "_")
				}
				continue
			}
			for _, n := range field.Names {
				if isVariadic {
					params = append(params, "...")
				} else {
					params = append(params, safeIdent(n.Name))
				}
			}
		}
	}

	if recvType != "" {
		e.writeln(fmt.Sprintf("function %s:%s(%s)", safeIdent(recvType), d.Name.Name, strings.Join(params, ", ")))
	} else {
		e.writeln(fmt.Sprintf("local function %s(%s)", safeIdent(d.Name.Name), strings.Join(params, ", ")))
	}

	e.indent++
	if recvName != "" && recvName != "_" && recvName != "self" {
		e.writeln(fmt.Sprintf("local %s = self", safeIdent(recvName)))
	}

	prevNamed := e.namedReturns
	e.namedReturns = nil
	if d.Type.Results != nil {
		for _, field := range d.Type.Results.List {
			for _, n := range field.Names {
				if n.Name == "_" {
					continue
				}
				id := safeIdent(n.Name)
				e.namedReturns = append(e.namedReturns, id)
				e.writeln(fmt.Sprintf("local %s = %s", id, e.zeroValue(field.Type)))
			}
		}
	}

	prevDefer := e.deferStackVar
	usesRecover := d.Body != nil && hasRecoverCall(d.Body)
	if d.Body != nil && (hasDeferStmt(d.Body) || usesRecover) {
		e.deferStackVar = "__defers"
		e.needsRuntime = true
		e.writeln("local __defers = {}")
		if usesRecover {
			e.writeln("local __recovered = nil")
		}
	} else {
		e.deferStackVar = ""
	}

	if d.Body != nil {
		if usesRecover {
			e.writeln("local __ok, __err = pcall(function()")
			e.indent++
			for _, stmt := range d.Body.List {
				e.emitStmt(stmt)
			}
			e.indent--
			e.writeln("end)")
			e.writeln("if not __ok then __recovered = __err end")
			e.writeln("RuntimeLib.deferRun(" + e.deferStackVar + ")")
			if len(e.namedReturns) > 0 {
				e.writeln("return " + strings.Join(e.namedReturns, ", "))
			} else if d.Type.Results != nil && len(d.Type.Results.List) > 0 {
				e.writeln("if __ok then return __err end")
			}
		} else {
			for _, stmt := range d.Body.List {
				e.emitStmt(stmt)
			}
			if e.deferStackVar != "" {
				e.writeln("RuntimeLib.deferRun(" + e.deferStackVar + ")")
			}
		}
	}

	e.deferStackVar = prevDefer
	e.namedReturns = prevNamed
	e.indent--
	e.writeln("end")
	e.writeln("")
}

func hasDeferStmt(node ast.Node) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if n == nil || found {
			return false
		}
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		if _, ok := n.(*ast.DeferStmt); ok {
			found = true
			return false
		}
		return true
	})
	return found
}

func hasRecoverCall(node ast.Node) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if n == nil || found {
			return false
		}
		if call, ok := n.(*ast.CallExpr); ok {
			if id, ok := call.Fun.(*ast.Ident); ok && id.Name == "recover" && len(call.Args) == 0 {
				found = true
				return false
			}
		}
		return true
	})
	return found
}

func (e *emitter) emitStmt(stmt ast.Stmt) {
	if e.opts.Debug && e.fset != nil && stmt.Pos().IsValid() {
		pos := e.fset.Position(stmt.Pos())
		if pos.Line > 0 {
			e.writeln(fmt.Sprintf("-- %s:%d", pos.Filename, pos.Line))
		}
	}
	switch s := stmt.(type) {
	case *ast.EmptyStmt:

	case *ast.ExprStmt:
		e.writeln(e.emitExpr(s.X))
	case *ast.DeclStmt:
		if gd, ok := s.Decl.(*ast.GenDecl); ok {
			e.emitGenDecl(gd)
		}
	case *ast.AssignStmt:
		e.emitAssignStmt(s)
	case *ast.IncDecStmt:
		x := e.emitExpr(s.X)
		if s.Tok == token.INC {
			e.writeln(fmt.Sprintf("%s += 1", x))
		} else {
			e.writeln(fmt.Sprintf("%s -= 1", x))
		}
	case *ast.SendStmt:
		e.writeln(fmt.Sprintf("%s:send(%s)", e.emitExpr(s.Chan), e.emitExpr(s.Value)))
	case *ast.ReturnStmt:
		if len(s.Results) == 0 {
			if e.deferStackVar != "" {
				e.writeln("RuntimeLib.deferRun(" + e.deferStackVar + ")")
			}
			if len(e.namedReturns) > 0 {
				e.writeln("return " + strings.Join(e.namedReturns, ", "))
			} else {
				e.writeln("return")
			}
		} else {
			vals := make([]string, len(s.Results))
			for i, r := range s.Results {
				vals[i] = e.emitExpr(r)
			}
			if e.deferStackVar != "" {

				tmpVars := make([]string, len(vals))
				for i := range vals {
					tmpVars[i] = fmt.Sprintf("__ret%d", i+1)
				}
				e.writeln(fmt.Sprintf("local %s = %s", strings.Join(tmpVars, ", "), strings.Join(vals, ", ")))
				e.writeln("RuntimeLib.deferRun(" + e.deferStackVar + ")")
				e.writeln("return " + strings.Join(tmpVars, ", "))
			} else {
				e.writeln("return " + strings.Join(vals, ", "))
			}
		}
	case *ast.IfStmt:
		e.emitIfStmt(s, false)
	case *ast.ForStmt:
		e.emitForStmt(s)
	case *ast.RangeStmt:
		e.emitRangeStmt(s)
	case *ast.SwitchStmt:
		e.emitSwitchStmt(s)
	case *ast.TypeSwitchStmt:
		e.emitTypeSwitchStmt(s)
	case *ast.SelectStmt:
		e.emitSelectStmt(s)
	case *ast.BranchStmt:
		switch s.Tok {
		case token.BREAK:
			e.writeln("break")
		case token.CONTINUE:
			e.writeln("continue")
		}
	case *ast.BlockStmt:
		e.writeln("do")
		e.indent++
		for _, inner := range s.List {
			e.emitStmt(inner)
		}
		e.indent--
		e.writeln("end")
	case *ast.GoStmt:
		if fn, ok := s.Call.Fun.(*ast.FuncLit); ok && len(s.Call.Args) == 0 {
			e.writeln("task.spawn(" + e.emitFuncLit(fn) + ")")
			return
		}
		call := e.emitExpr(s.Call)
		e.writeln("task.spawn(function()")
		e.indent++
		e.writeln(call)
		e.indent--
		e.writeln("end)")
	case *ast.DeferStmt:
		call := e.emitExpr(s.Call)
		stack := e.deferStackVar
		if stack == "" {
			stack = "__defers"
		}
		e.writeln(fmt.Sprintf("table.insert(%s, function()", stack))
		e.indent++
		e.writeln(call)
		e.indent--
		e.writeln("end)")
	default:
		e.writeln(fmt.Sprintf("-- [unsupported stmt: %T]", stmt))
	}
}

func (e *emitter) emitAssignStmt(s *ast.AssignStmt) {
	if s.Tok == token.DEFINE || s.Tok == token.ASSIGN {
		lhs := make([]string, len(s.Lhs))
		for i, expr := range s.Lhs {
			lhs[i] = e.emitExpr(expr)
		}
		rhs := make([]string, len(s.Rhs))
		for i, expr := range s.Rhs {
			rhs[i] = e.emitExpr(expr)
		}
		prefix := ""
		if s.Tok == token.DEFINE {
			prefix = "local "
		}
		e.writeln(fmt.Sprintf("%s%s = %s", prefix, strings.Join(lhs, ", "), strings.Join(rhs, ", ")))
		return
	}

	lhs := e.emitExpr(s.Lhs[0])
	rhs := e.emitExpr(s.Rhs[0])
	switch s.Tok {
	case token.ADD_ASSIGN:
		if e.isStringExpr(s.Lhs[0]) || e.isStringExpr(s.Rhs[0]) {
			e.writeln(fmt.Sprintf("%s ..= %s", lhs, rhs))
		} else {
			e.writeln(fmt.Sprintf("%s += %s", lhs, rhs))
		}
	case token.SUB_ASSIGN:
		e.writeln(fmt.Sprintf("%s -= %s", lhs, rhs))
	case token.MUL_ASSIGN:
		e.writeln(fmt.Sprintf("%s *= %s", lhs, rhs))
	case token.QUO_ASSIGN:
		e.writeln(fmt.Sprintf("%s /= %s", lhs, rhs))
	case token.REM_ASSIGN:
		e.writeln(fmt.Sprintf("%s %%= %s", lhs, rhs))
	case token.AND_ASSIGN:
		e.writeln(fmt.Sprintf("%s = bit32.band(%s, %s)", lhs, lhs, rhs))
	case token.OR_ASSIGN:
		e.writeln(fmt.Sprintf("%s = bit32.bor(%s, %s)", lhs, lhs, rhs))
	case token.XOR_ASSIGN:
		e.writeln(fmt.Sprintf("%s = bit32.bxor(%s, %s)", lhs, lhs, rhs))
	case token.SHL_ASSIGN:
		e.writeln(fmt.Sprintf("%s = bit32.lshift(%s, %s)", lhs, lhs, rhs))
	case token.SHR_ASSIGN:
		e.writeln(fmt.Sprintf("%s = bit32.rshift(%s, %s)", lhs, lhs, rhs))
	default:
		e.writeln(fmt.Sprintf("%s = %s %s %s", lhs, lhs, s.Tok.String(), rhs))
	}
}

func (e *emitter) emitIfStmt(s *ast.IfStmt, isElseIf bool) {
	wrapped := false
	if s.Init != nil && !isElseIf {
		e.writeln("do")
		e.indent++
		e.emitStmt(s.Init)
		wrapped = true
	}

	cond := e.emitExpr(s.Cond)
	if isElseIf {
		e.writeln(fmt.Sprintf("elseif %s then", cond))
	} else {
		e.writeln(fmt.Sprintf("if %s then", cond))
	}
	e.indent++
	for _, st := range s.Body.List {
		e.emitStmt(st)
	}
	e.indent--

	if s.Else != nil {
		switch el := s.Else.(type) {
		case *ast.IfStmt:
			e.emitIfStmt(el, true)
		case *ast.BlockStmt:
			e.writeln("else")
			e.indent++
			for _, st := range el.List {
				e.emitStmt(st)
			}
			e.indent--
			e.writeln("end")
		}
	} else {
		e.writeln("end")
	}

	if wrapped {
		e.indent--
		e.writeln("end")
	}
}

func (e *emitter) emitForStmt(s *ast.ForStmt) {
	if s.Init == nil && s.Cond == nil && s.Post == nil {
		e.writeln("while true do")
		e.indent++
		for _, st := range s.Body.List {
			e.emitStmt(st)
		}
		e.indent--
		e.writeln("end")
		return
	}

	if s.Init == nil && s.Post == nil {
		e.writeln(fmt.Sprintf("while %s do", e.emitExpr(s.Cond)))
		e.indent++
		for _, st := range s.Body.List {
			e.emitStmt(st)
		}
		e.indent--
		e.writeln("end")
		return
	}

	e.writeln("do")
	e.indent++
	if s.Init != nil {
		e.emitStmt(s.Init)
	}
	cond := "true"
	if s.Cond != nil {
		cond = e.emitExpr(s.Cond)
	}
	e.writeln(fmt.Sprintf("while %s do", cond))
	e.indent++
	for _, st := range s.Body.List {
		e.emitStmt(st)
	}
	if s.Post != nil {
		e.emitStmt(s.Post)
	}
	e.indent--
	e.writeln("end")
	e.indent--
	e.writeln("end")
}

func (e *emitter) emitRangeStmt(s *ast.RangeStmt) {
	key := "_"
	if s.Key != nil {
		key = e.emitExpr(s.Key)
	}
	val := ""
	if s.Value != nil {
		val = e.emitExpr(s.Value)
	}
	x := e.emitExpr(s.X)

	if e.isIntExpr(s.X) {
		e.writeln(fmt.Sprintf("for %s = 0, (%s) - 1 do", key, x))
		e.indent++
		for _, st := range s.Body.List {
			e.emitStmt(st)
		}
		e.indent--
		e.writeln("end")
		return
	}

	if e.isStringExpr(s.X) {
		e.needsRuntime = true
		if val != "" {
			e.writeln(fmt.Sprintf("for %s, %s in RuntimeLib.rangeString(%s) do", key, val, x))
		} else {
			e.writeln(fmt.Sprintf("for %s in RuntimeLib.rangeString(%s) do", key, x))
		}
		e.indent++
		for _, st := range s.Body.List {
			e.emitStmt(st)
		}
		e.indent--
		e.writeln("end")
		return
	}

	if e.isMapExpr(s.X) {
		if val != "" {
			e.writeln(fmt.Sprintf("for %s, %s in pairs(%s) do", key, val, x))
		} else {
			e.writeln(fmt.Sprintf("for %s in pairs(%s) do", key, x))
		}
	} else {
		e.needsRuntime = true
		if val != "" {
			e.writeln(fmt.Sprintf("for %s, %s in RuntimeLib.rangeSlice(%s) do", key, val, x))
		} else {
			e.writeln(fmt.Sprintf("for %s in RuntimeLib.rangeSlice(%s) do", key, x))
		}
	}
	e.indent++
	for _, st := range s.Body.List {
		e.emitStmt(st)
	}
	e.indent--
	e.writeln("end")
}

func (e *emitter) emitSwitchStmt(s *ast.SwitchStmt) {
	wrapped := false
	if s.Init != nil {
		e.writeln("do")
		e.indent++
		e.emitStmt(s.Init)
		wrapped = true
	}

	tagVar := ""
	if s.Tag != nil {
		tagVar = "__switch"
		if !wrapped {
			e.writeln("do")
			e.indent++
			wrapped = true
		}
		e.writeln(fmt.Sprintf("local %s = %s", tagVar, e.emitExpr(s.Tag)))
	}

	var defaultClause *ast.CaseClause
	first := true
	for _, st := range s.Body.List {
		cc, ok := st.(*ast.CaseClause)
		if !ok {
			continue
		}
		if len(cc.List) == 0 {
			defaultClause = cc
			continue
		}
		conds := make([]string, len(cc.List))
		for i, expr := range cc.List {
			if tagVar != "" {
				conds[i] = fmt.Sprintf("%s == %s", tagVar, e.emitExpr(expr))
			} else {
				conds[i] = e.emitExpr(expr)
			}
		}
		kw := "elseif"
		if first {
			kw = "if"
			first = false
		}
		e.writeln(fmt.Sprintf("%s %s then", kw, strings.Join(conds, " or ")))
		e.indent++
		for _, bodyStmt := range cc.Body {
			e.emitStmt(bodyStmt)
		}
		e.indent--
	}

	if defaultClause != nil {
		if first {
			for _, bodyStmt := range defaultClause.Body {
				e.emitStmt(bodyStmt)
			}
		} else {
			e.writeln("else")
			e.indent++
			for _, bodyStmt := range defaultClause.Body {
				e.emitStmt(bodyStmt)
			}
			e.indent--
			e.writeln("end")
		}
	} else if !first {
		e.writeln("end")
	}

	if wrapped {
		e.indent--
		e.writeln("end")
	}
}

func (e *emitter) emitSelectStmt(s *ast.SelectStmt) {
	e.needsRuntime = true
	e.writeln("RuntimeLib.select({")
	e.indent++
	var defaultBody []ast.Stmt
	for _, st := range s.Body.List {
		cc, ok := st.(*ast.CommClause)
		if !ok {
			continue
		}
		if cc.Comm == nil {
			defaultBody = cc.Body
			continue
		}
		switch comm := cc.Comm.(type) {
		case *ast.SendStmt:
			ch := e.emitExpr(comm.Chan)
			val := e.emitExpr(comm.Value)
			e.writeln(fmt.Sprintf("{ kind = \"send\", ch = %s, value = %s, fn = function()", ch, val))
			e.indent++
			for _, bs := range cc.Body {
				e.emitStmt(bs)
			}
			e.indent--
			e.writeln("end },")
		case *ast.AssignStmt:
			lhs := e.emitExpr(comm.Lhs[0])
			var ch string
			if u, ok := comm.Rhs[0].(*ast.UnaryExpr); ok && u.Op == token.ARROW {
				ch = e.emitExpr(u.X)
			} else {
				ch = e.emitExpr(comm.Rhs[0])
			}
			param := lhs
			if len(comm.Lhs) >= 2 {
				param = lhs + ", " + e.emitExpr(comm.Lhs[1])
			}
			e.writeln(fmt.Sprintf("{ kind = \"recv\", ch = %s, fn = function(%s)", ch, param))
			e.indent++
			for _, bs := range cc.Body {
				e.emitStmt(bs)
			}
			e.indent--
			e.writeln("end },")
		case *ast.ExprStmt:
			if u, ok := comm.X.(*ast.UnaryExpr); ok && u.Op == token.ARROW {
				ch := e.emitExpr(u.X)
				e.writeln(fmt.Sprintf("{ kind = \"recv\", ch = %s, fn = function()", ch))
				e.indent++
				for _, bs := range cc.Body {
					e.emitStmt(bs)
				}
				e.indent--
				e.writeln("end },")
			}
		}
	}
	e.indent--
	if defaultBody != nil {
		e.writeln("}, function()")
		e.indent++
		for _, bs := range defaultBody {
			e.emitStmt(bs)
		}
		e.indent--
		e.writeln("end)")
	} else {
		e.writeln("}, nil)")
	}
}

func (e *emitter) emitTypeSwitchStmt(s *ast.TypeSwitchStmt) {
	e.writeln("do")
	e.indent++
	if s.Init != nil {
		e.emitStmt(s.Init)
	}

	var valVar string
	var targetExpr ast.Expr
	switch assign := s.Assign.(type) {
	case *ast.AssignStmt:
		if id, ok := assign.Lhs[0].(*ast.Ident); ok {
			valVar = safeIdent(id.Name)
		}
		if ta, ok := assign.Rhs[0].(*ast.TypeAssertExpr); ok {
			targetExpr = ta.X
		}
	case *ast.ExprStmt:
		if ta, ok := assign.X.(*ast.TypeAssertExpr); ok {
			targetExpr = ta.X
		}
	}

	tagVar := "__typeVal"
	e.writeln(fmt.Sprintf("local %s = %s", tagVar, e.emitExpr(targetExpr)))
	if valVar != "" && valVar != "_" {
		e.writeln(fmt.Sprintf("local %s = %s", valVar, tagVar))
	}

	var defaultClause *ast.CaseClause
	first := true
	for _, st := range s.Body.List {
		cc, ok := st.(*ast.CaseClause)
		if !ok {
			continue
		}
		if len(cc.List) == 0 {
			defaultClause = cc
			continue
		}
		conds := make([]string, len(cc.List))
		for i, texpr := range cc.List {
			conds[i] = e.emitTypeCheck(tagVar, texpr)
		}
		kw := "elseif"
		if first {
			kw = "if"
			first = false
		}
		e.writeln(fmt.Sprintf("%s %s then", kw, strings.Join(conds, " or ")))
		e.indent++
		for _, bodyStmt := range cc.Body {
			e.emitStmt(bodyStmt)
		}
		e.indent--
	}

	if defaultClause != nil {
		if first {
			for _, bodyStmt := range defaultClause.Body {
				e.emitStmt(bodyStmt)
			}
		} else {
			e.writeln("else")
			e.indent++
			for _, bodyStmt := range defaultClause.Body {
				e.emitStmt(bodyStmt)
			}
			e.indent--
			e.writeln("end")
		}
	} else if !first {
		e.writeln("end")
	}

	e.indent--
	e.writeln("end")
}

func (e *emitter) emitTypeCheck(valVar string, texpr ast.Expr) string {
	switch t := texpr.(type) {
	case *ast.Ident:
		switch t.Name {
		case "string":
			return fmt.Sprintf(`typeof(%s) == "string"`, valVar)
		case "bool":
			return fmt.Sprintf(`typeof(%s) == "boolean"`, valVar)
		case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "float32", "float64":
			return fmt.Sprintf(`typeof(%s) == "number"`, valVar)
		case "nil":
			return fmt.Sprintf(`%s == nil`, valVar)
		default:
			e.needsRuntime = true
			return fmt.Sprintf("RuntimeLib.instanceof(%s, %s)", valVar, safeIdent(t.Name))
		}
	case *ast.StarExpr:
		return e.emitTypeCheck(valVar, t.X)
	case *ast.SelectorExpr:
		e.needsRuntime = true
		return fmt.Sprintf(`RuntimeLib.instanceof(%s, %q)`, valVar, t.Sel.Name)
	default:
		return "false"
	}
}

func (e *emitter) emitExpr(expr ast.Expr) string {
	switch x := expr.(type) {
	case *ast.Ident:
		switch x.Name {
		case "nil":
			return "nil"
		case "true":
			return "true"
		case "false":
			return "false"
		case "iota":
			return strconv.Itoa(e.iotaCounter)
		default:
			return safeIdent(x.Name)
		}
	case *ast.BasicLit:
		switch x.Kind {
		case token.STRING:
			unq, err := strconv.Unquote(x.Value)
			if err != nil {
				return x.Value
			}
			return escapeLuaString(unq)
		case token.CHAR:
			return x.Value
		default:
			return x.Value
		}
	case *ast.ParenExpr:
		return "(" + e.emitExpr(x.X) + ")"
	case *ast.UnaryExpr:
		switch x.Op {
		case token.NOT:
			return "not " + e.emitExpr(x.X)
		case token.SUB:
			return "-" + e.emitExpr(x.X)
		case token.XOR:
			return "bit32.bnot(" + e.emitExpr(x.X) + ")"
		case token.ARROW:
			return e.emitExpr(x.X) + ":recv()"
		case token.AND:
			return e.emitExpr(x.X)
		default:
			return x.Op.String() + e.emitExpr(x.X)
		}
	case *ast.StarExpr:
		return e.emitExpr(x.X)
	case *ast.BinaryExpr:
		return e.emitBinaryExpr(x)
	case *ast.SelectorExpr:
		if pkg, ok := x.X.(*ast.Ident); ok {
			if mapped, found := e.mapPackageSelector(pkg.Name, x.Sel.Name); found {
				return mapped
			}
		}
		if isEmbeddedRbxField(x.Sel.Name) {
			return e.emitExpr(x.X)
		}
		return e.emitExpr(x.X) + "." + x.Sel.Name
	case *ast.CallExpr:
		return e.emitCallExpr(x)
	case *ast.CompositeLit:
		return e.emitCompositeLit(x)
	case *ast.IndexExpr:
		if e.isMapExpr(x.X) {
			return fmt.Sprintf("%s[%s]", e.emitExpr(x.X), e.emitExpr(x.Index))
		}
		return fmt.Sprintf("%s[(%s) + 1]", e.emitExpr(x.X), e.emitExpr(x.Index))
	case *ast.SliceExpr:
		e.needsRuntime = true
		low := "0"
		if x.Low != nil {
			low = e.emitExpr(x.Low)
		}
		high := "nil"
		if x.High != nil {
			high = e.emitExpr(x.High)
		}
		return fmt.Sprintf("RuntimeLib.slice(%s, %s, %s)", e.emitExpr(x.X), low, high)
	case *ast.FuncLit:
		return e.emitFuncLit(x)
	case *ast.TypeAssertExpr:
		return e.emitExpr(x.X)
	default:
		return fmt.Sprintf("nil --[[unsupported expr: %T]]", expr)
	}
}

func (e *emitter) emitBinaryExpr(x *ast.BinaryExpr) string {
	left := e.emitExpr(x.X)
	right := e.emitExpr(x.Y)

	switch x.Op {
	case token.ADD:
		if e.isStringExpr(x.X) || e.isStringExpr(x.Y) {
			return fmt.Sprintf("%s .. %s", left, right)
		}
		return fmt.Sprintf("%s + %s", left, right)
	case token.QUO:
		if e.isIntExpr(x.X) && e.isIntExpr(x.Y) {
			return fmt.Sprintf("%s // %s", left, right)
		}
		return fmt.Sprintf("%s / %s", left, right)
	case token.NEQ:
		return fmt.Sprintf("%s ~= %s", left, right)
	case token.LAND:
		return fmt.Sprintf("%s and %s", left, right)
	case token.LOR:
		return fmt.Sprintf("%s or %s", left, right)
	case token.AND:
		return fmt.Sprintf("bit32.band(%s, %s)", left, right)
	case token.OR:
		return fmt.Sprintf("bit32.bor(%s, %s)", left, right)
	case token.XOR:
		return fmt.Sprintf("bit32.bxor(%s, %s)", left, right)
	case token.SHL:
		return fmt.Sprintf("bit32.lshift(%s, %s)", left, right)
	case token.SHR:
		return fmt.Sprintf("bit32.rshift(%s, %s)", left, right)
	case token.AND_NOT:
		return fmt.Sprintf("bit32.band(%s, bit32.bnot(%s))", left, right)
	default:
		return fmt.Sprintf("%s %s %s", left, x.Op.String(), right)
	}
}

func (e *emitter) emitCallExpr(c *ast.CallExpr) string {
	args := make([]string, len(c.Args))
	for i, a := range c.Args {
		args[i] = e.emitExpr(a)
	}
	argStr := strings.Join(args, ", ")

	if id, ok := c.Fun.(*ast.Ident); ok {
		switch id.Name {
		case "recover":
			if len(args) == 0 {
				return "__recovered"
			}
		case "print", "println":
			return fmt.Sprintf("print(%s)", argStr)
		case "len":
			e.needsRuntime = true
			return fmt.Sprintf("RuntimeLib.len(%s)", argStr)
		case "append":
			e.needsRuntime = true
			return fmt.Sprintf("RuntimeLib.append(%s)", argStr)
		case "copy":
			e.needsRuntime = true
			return fmt.Sprintf("RuntimeLib.copy(%s)", argStr)
		case "delete":
			if len(args) == 2 {
				return fmt.Sprintf("%s[%s] = nil", args[0], args[1])
			}
		case "clear":
			return fmt.Sprintf("table.clear(%s)", argStr)
		case "close":
			if len(args) == 1 {
				return fmt.Sprintf("%s:close()", args[0])
			}
		case "min":
			return fmt.Sprintf("math.min(%s)", argStr)
		case "max":
			return fmt.Sprintf("math.max(%s)", argStr)
		case "panic":
			return fmt.Sprintf("error(%s)", argStr)
		case "make":
			if len(c.Args) > 0 {
				switch c.Args[0].(type) {
				case *ast.MapType:
					return "{}"
				case *ast.ChanType:
					e.needsRuntime = true
					if len(args) >= 2 {
						return fmt.Sprintf("RuntimeLib.makeChannel(%s)", args[1])
					}
					return "RuntimeLib.makeChannel(0)"
				case *ast.ArrayType:
					if len(args) >= 2 {
						e.needsRuntime = true
						return fmt.Sprintf("RuntimeLib.makeSlice(%s)", args[1])
					}
					return "{}"
				}
			}
			return "{}"
		case "new":
			if len(c.Args) == 1 {
				if t, ok := c.Args[0].(*ast.Ident); ok {
					if _, isStruct := e.structTypes[t.Name]; isStruct {
						return fmt.Sprintf("%s.new()", safeIdent(t.Name))
					}
				}
			}
			return "{}"
		case "string":
			return fmt.Sprintf("tostring(%s)", argStr)
		case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "float32", "float64", "any", "bool":
			return fmt.Sprintf("(%s)", argStr)
		}
	}

	funExpr := c.Fun
	switch g := funExpr.(type) {
	case *ast.IndexExpr:
		funExpr = g.X
	case *ast.IndexListExpr:
		funExpr = g.X
	}

	if sel, ok := funExpr.(*ast.SelectorExpr); ok {
		if pkg, isIdent := sel.X.(*ast.Ident); isIdent {
			if mapped, found := e.mapPackageCall(pkg.Name, sel.Sel.Name, args); found {
				return mapped
			}
		}
		if e.shouldUseColon(sel) {
			return fmt.Sprintf("%s:%s(%s)", e.emitExpr(sel.X), sel.Sel.Name, argStr)
		}
	}

	if fn, ok := c.Fun.(*ast.FuncLit); ok {
		return fmt.Sprintf("(%s)(%s)", e.emitFuncLit(fn), argStr)
	}
	return fmt.Sprintf("%s(%s)", e.emitExpr(c.Fun), argStr)
}

func (e *emitter) shouldUseColon(sel *ast.SelectorExpr) bool {
	if robloxColonMethods[sel.Sel.Name] || generatedRobloxMethods[sel.Sel.Name] {
		return true
	}
	if e.opts.TypeInfo != nil {
		if tv, ok := e.opts.TypeInfo.Types[sel.X]; ok && tv.Type != nil {
			t := tv.Type
			if ptr, isPtr := t.(*types.Pointer); isPtr {
				t = ptr.Elem()
			}
			if named, isNamed := t.(*types.Named); isNamed {
				name := named.Obj().Name()
				if methods, exists := e.structMethods[name]; exists && methods[sel.Sel.Name] {
					return true
				}
			}
		}
	}
	return false
}

func (e *emitter) emitCompositeLit(lit *ast.CompositeLit) string {
	if id, ok := lit.Type.(*ast.Ident); ok {
		if _, isStruct := e.structTypes[id.Name]; isStruct {
			var parts []string
			for _, elt := range lit.Elts {
				if kv, ok := elt.(*ast.KeyValueExpr); ok {
					parts = append(parts, fmt.Sprintf("%s = %s", e.emitExpr(kv.Key), e.emitExpr(kv.Value)))
				}
			}
			if len(parts) == 0 {
				return fmt.Sprintf("%s.new()", safeIdent(id.Name))
			}
			return fmt.Sprintf("%s.new({ %s })", safeIdent(id.Name), strings.Join(parts, ", "))
		}
	}

	if _, ok := lit.Type.(*ast.MapType); ok {
		var parts []string
		for _, elt := range lit.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				parts = append(parts, fmt.Sprintf("[%s] = %s", e.emitExpr(kv.Key), e.emitExpr(kv.Value)))
			}
		}
		if len(parts) == 0 {
			return "{}"
		}
		return "{ " + strings.Join(parts, ", ") + " }"
	}

	var parts []string
	for _, elt := range lit.Elts {
		parts = append(parts, e.emitExpr(elt))
	}
	if len(parts) == 0 {
		return "{}"
	}
	return "{ " + strings.Join(parts, ", ") + " }"
}

func (e *emitter) emitFuncLit(fn *ast.FuncLit) string {
	var params []string
	if fn.Type.Params != nil {
		for _, field := range fn.Type.Params.List {
			if len(field.Names) == 0 {
				params = append(params, "_")
				continue
			}
			for _, n := range field.Names {
				params = append(params, safeIdent(n.Name))
			}
		}
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf("function(%s)\n", strings.Join(params, ", ")))
	savedBuf := e.buf
	savedIndent := e.indent
	savedDefer := e.deferStackVar
	savedNamed := e.namedReturns

	e.buf = strings.Builder{}
	e.indent = savedIndent + 1
	e.namedReturns = nil
	if fn.Body != nil && hasDeferStmt(fn.Body) {
		e.deferStackVar = "__defers"
		e.needsRuntime = true
		e.writeln("local __defers = {}")
	} else {
		e.deferStackVar = ""
	}
	if fn.Body != nil {
		for _, st := range fn.Body.List {
			e.emitStmt(st)
		}
		if e.deferStackVar != "" {
			e.writeln("RuntimeLib.deferRun(" + e.deferStackVar + ")")
		}
	}
	bodyStr := e.buf.String()

	e.buf = savedBuf
	e.indent = savedIndent
	e.deferStackVar = savedDefer
	e.namedReturns = savedNamed

	b.WriteString(bodyStr)
	b.WriteString(strings.Repeat("\t", e.indent))
	b.WriteString("end")
	return b.String()
}

func (e *emitter) zeroValue(t ast.Expr) string {
	if t == nil {
		return "nil"
	}
	switch x := t.(type) {
	case *ast.Ident:
		switch x.Name {
		case "string":
			return `""`
		case "bool":
			return "false"
		case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "float32", "float64", "byte", "rune":
			return "0"
		default:
			if _, ok := e.structTypes[x.Name]; ok {
				return fmt.Sprintf("%s.new()", safeIdent(x.Name))
			}
			return "nil"
		}
	case *ast.ArrayType, *ast.MapType:
		return "{}"
	default:
		return "nil"
	}
}

func (e *emitter) isStringExpr(expr ast.Expr) bool {
	if lit, ok := expr.(*ast.BasicLit); ok {
		return lit.Kind == token.STRING
	}
	if e.opts.TypeInfo != nil {
		if tv, ok := e.opts.TypeInfo.Types[expr]; ok {
			if tv.Value != nil && tv.Value.Kind() == constant.String {
				return true
			}
			if tv.Type != nil {
				if basic, ok := tv.Type.Underlying().(*types.Basic); ok {
					return basic.Info()&types.IsString != 0
				}
			}
		}
	}
	return false
}

func (e *emitter) isIntExpr(expr ast.Expr) bool {
	if lit, ok := expr.(*ast.BasicLit); ok {
		return lit.Kind == token.INT
	}
	if e.opts.TypeInfo != nil {
		if tv, ok := e.opts.TypeInfo.Types[expr]; ok {
			if tv.Value != nil && tv.Value.Kind() == constant.Int {
				return true
			}
			if tv.Type != nil {
				if basic, ok := tv.Type.Underlying().(*types.Basic); ok {
					return basic.Info()&types.IsInteger != 0
				}
			}
		}
	}
	return false
}

func isEmbeddedRbxField(name string) bool {
	switch name {
	case "Instance", "BasePart", "Model", "BaseScript", "GuiObject", "TextLabel", "ImageLabel", "ValueBase", "GlobalDataStore":
		return true
	}
	return false
}

func (e *emitter) isMapExpr(expr ast.Expr) bool {
	if e.opts.TypeInfo != nil {
		if tv, ok := e.opts.TypeInfo.Types[expr]; ok && tv.Type != nil {
			_, ok := tv.Type.Underlying().(*types.Map)
			return ok
		}
	}
	if lit, ok := expr.(*ast.CompositeLit); ok {
		_, isMap := lit.Type.(*ast.MapType)
		return isMap
	}
	return false
}

func (e *emitter) writeln(line string) {
	if line == "" {
		e.buf.WriteByte('\n')
		return
	}
	e.buf.WriteString(strings.Repeat("\t", e.indent))
	e.buf.WriteString(line)
	e.buf.WriteByte('\n')
}
