package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

type apiDump struct {
	Version int        `json:"Version"`
	Classes []apiClass `json:"Classes"`
	Enums   []apiEnum  `json:"Enums"`
}

type apiClass struct {
	Name       string      `json:"Name"`
	Superclass string      `json:"Superclass"`
	MemoryCat  string      `json:"MemoryCategory"`
	Members    []apiMember `json:"Members"`
	Tags       []any       `json:"Tags"`
}

type apiMember struct {
	MemberType string     `json:"MemberType"`
	Name       string     `json:"Name"`
	Category   string     `json:"Category"`
	ValueType  *apiType   `json:"ValueType"`
	Parameters []apiParam `json:"Parameters"`
	ReturnType any        `json:"ReturnType"`
	Tags       []any      `json:"Tags"`
}

type apiParam struct {
	Name    string  `json:"Name"`
	Type    apiType `json:"Type"`
	Default *string `json:"Default"`
}

type apiType struct {
	Category string `json:"Category"`
	Name     string `json:"Name"`
}

type apiEnum struct {
	Name  string        `json:"Name"`
	Items []apiEnumItem `json:"Items"`
	Tags  []any         `json:"Tags"`
}

type apiEnumItem struct {
	Name  string `json:"Name"`
	Value int    `json:"Value"`
	Tags  []any  `json:"Tags"`
}

var goKeywords = map[string]bool{
	"break": true, "case": true, "chan": true, "const": true, "continue": true,
	"default": true, "defer": true, "else": true, "fallthrough": true, "for": true,
	"func": true, "go": true, "goto": true, "if": true, "import": true,
	"interface": true, "map": true, "package": true, "range": true, "return": true,
	"select": true, "struct": true, "switch": true, "type": true, "var": true,
	"error": true, "string": true, "int": true, "int64": true, "float64": true,
	"bool": true, "any": true, "nil": true, "true": true, "false": true,
	"len": true, "cap": true, "new": true, "make": true, "copy": true,
	"close": true, "delete": true, "append": true, "min": true, "max": true,
	"clear": true, "byte": true, "rune": true,
}

func main() {
	dumpPath := flag.String("dump", "api-dump.json", "path to Roblox Full-API-Dump.json")
	pkgOut := flag.String("pkg", filepath.Join("pkg", "rbxapi"), "output directory for generated Go package")
	methodsOut := flag.String("methods", filepath.Join("internal", "compiler", "roblox_methods_gen.go"), "output file for compiler method map")
	flag.Parse()

	raw, err := os.ReadFile(*dumpPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read %s: %v\n", *dumpPath, err)
		os.Exit(1)
	}

	var dump apiDump
	if err := json.Unmarshal(raw, &dump); err != nil {
		fmt.Fprintf(os.Stderr, "parse %s: %v\n", *dumpPath, err)
		os.Exit(1)
	}

	if err := os.MkdirAll(*pkgOut, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "mkdir %s: %v\n", *pkgOut, err)
		os.Exit(1)
	}

	sort.Slice(dump.Classes, func(i, j int) bool { return dump.Classes[i].Name < dump.Classes[j].Name })
	sort.Slice(dump.Enums, func(i, j int) bool { return dump.Enums[i].Name < dump.Enums[j].Name })

	classSet := make(map[string]*apiClass, len(dump.Classes))
	for i := range dump.Classes {
		c := &dump.Classes[i]
		classSet[c.Name] = c
	}
	enumSet := make(map[string]bool, len(dump.Enums))
	for _, en := range dump.Enums {
		enumSet[en.Name] = true
	}

	extraTypes := make(map[string]bool)
	allMethods := make(map[string]bool)

	if err := writeEnums(filepath.Join(*pkgOut, "enums_gen.go"), dump.Enums); err != nil {
		panic(err)
	}
	if err := writeClasses(filepath.Join(*pkgOut, "classes_gen.go"), dump.Classes, classSet, enumSet, extraTypes, allMethods); err != nil {
		panic(err)
	}
	if err := writeDatatypes(filepath.Join(*pkgOut, "datatypes_gen.go"), extraTypes); err != nil {
		panic(err)
	}
	if err := writeCompilerMethods(*methodsOut, allMethods); err != nil {
		panic(err)
	}

	fmt.Printf("generated %d classes, %d enums, %d datatypes, and %d colon methods into %s\n",
		len(dump.Classes), len(dump.Enums), len(extraTypes), len(allMethods), *pkgOut)
}

func safeParamName(name string, idx int) string {
	cleaned := cleanIdent(name)
	if cleaned == "" {
		return fmt.Sprintf("arg%d", idx)
	}

	r := []rune(cleaned)
	r[0] = unicode.ToLower(r[0])
	s := string(r)
	if goKeywords[s] {
		return s + "_"
	}
	return s
}

func cleanIdent(name string) string {
	var b strings.Builder
	for i, r := range name {
		if unicode.IsLetter(r) || r == '_' || (i > 0 && unicode.IsDigit(r)) {
			b.WriteRune(r)
		} else if r == ' ' || r == '-' || r == '/' {
			b.WriteByte('_')
		}
	}
	s := b.String()
	if s == "" {
		return ""
	}
	if unicode.IsDigit(rune(s[0])) {
		s = "N" + s
	}
	return s
}

func exportIdent(name string) string {
	s := cleanIdent(name)
	if s == "" {
		return "Unnamed"
	}
	r := []rune(s)
	r[0] = unicode.ToUpper(r[0])
	out := string(r)
	if goKeywords[out] {
		return out + "_"
	}
	return out
}

func hasTag(tags []any, target string) bool {
	for _, t := range tags {
		if s, ok := t.(string); ok && s == target {
			return true
		}
	}
	return false
}

func mapAPIType(t apiType, classSet map[string]*apiClass, enumSet map[string]bool, extraTypes map[string]bool) string {
	if t.Name == "" {
		return "any"
	}

	name := strings.TrimSuffix(t.Name, "?")
	switch t.Category {
	case "Primitive":
		switch name {
		case "string", "Content", "ContentId":
			return "string"
		case "bool":
			return "bool"
		case "int":
			return "int"
		case "int64":
			return "int64"
		case "float", "double":
			return "float64"
		default:
			return "any"
		}
	case "Class":
		if _, ok := classSet[name]; ok {
			return "*" + exportIdent(name)
		}
		return "*Instance"
	case "Enum":
		if enumSet[name] {
			return "Enum" + exportIdent(name)
		}
		return "EnumItem"
	case "DataType":
		switch name {
		case "void", "null":
			return ""
		case "Tuple", "Variant", "Function", "QDir", "QFont":
			return "any"
		case "Array", "Objects", "Instances":
			if name == "Objects" || name == "Instances" {
				return "[]*Instance"
			}
			return "[]any"
		case "Dictionary", "Map":
			return "map[string]any"
		case "BinaryString", "ProtectedString", "Content", "ContentId", "UniqueId":
			return "string"
		case "RBXScriptSignal":
			return "*RBXScriptSignal"
		case "RBXScriptConnection":
			return "*RBXScriptConnection"
		case "Color3", "Vector3", "Vector2", "CFrame", "BrickColor", "UDim", "UDim2",
			"Rect", "Ray", "Region3", "NumberRange", "NumberSequence", "ColorSequence",
			"TweenInfo", "RaycastParams", "OverlapParams", "RaycastResult", "Random",
			"DateTime", "PhysicalProperties":
			extraTypes[name] = true
			return name
		default:
			id := exportIdent(name)
			extraTypes[id] = true
			return id
		}
	case "Group":
		switch name {
		case "Tuple", "Variant":
			return "any"
		case "Array":
			return "[]any"
		case "Dictionary", "Map":
			return "map[string]any"
		default:
			return "any"
		}
	default:
		return "any"
	}
}

func mapReturnTypes(ret any, classSet map[string]*apiClass, enumSet map[string]bool, extraTypes map[string]bool) []string {
	if ret == nil {
		return nil
	}
	switch v := ret.(type) {
	case map[string]any:
		cat, _ := v["Category"].(string)
		name, _ := v["Name"].(string)
		mapped := mapAPIType(apiType{Category: cat, Name: name}, classSet, enumSet, extraTypes)
		if mapped == "" {
			return nil
		}
		return []string{mapped}
	case []any:
		var out []string
		for _, item := range v {
			if m, ok := item.(map[string]any); ok {
				cat, _ := m["Category"].(string)
				name, _ := m["Name"].(string)
				mapped := mapAPIType(apiType{Category: cat, Name: name}, classSet, enumSet, extraTypes)
				if mapped == "" {
					mapped = "any"
				}
				out = append(out, mapped)
			}
		}
		return out
	default:
		return nil
	}
}

func writeEnums(path string, enums []apiEnum) error {
	var buf bytes.Buffer
	buf.WriteString("// Code generated by cmd/rbxgen from Roblox Full-API-Dump.json. DO NOT EDIT.\n\n")
	buf.WriteString("package rbxapi\n\n")
	buf.WriteString("// EnumItem represents a single Roblox Enum item.\n")
	buf.WriteString("type EnumItem struct {\n\tName  string\n\tValue int\n}\n\n")

	for _, en := range enums {
		typeName := "Enum" + exportIdent(en.Name)
		buf.WriteString(fmt.Sprintf("// %s represents Roblox Enum.%s.\n", typeName, en.Name))
		buf.WriteString(fmt.Sprintf("type %s EnumItem\n\n", typeName))
	}

	buf.WriteString("// Enum exposes every Roblox Enum namespace and item.\n")
	buf.WriteString("var Enum = struct {\n")
	for _, en := range enums {
		typeName := "Enum" + exportIdent(en.Name)
		buf.WriteString(fmt.Sprintf("\t%s struct {\n", exportIdent(en.Name)))
		seen := make(map[string]bool)
		for _, it := range en.Items {
			id := exportIdent(it.Name)
			if seen[id] {
				continue
			}
			seen[id] = true
			buf.WriteString(fmt.Sprintf("\t\t%s %s\n", id, typeName))
		}
		buf.WriteString("\t}\n")
	}
	buf.WriteString("}{}\n")

	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func writeClasses(path string, classes []apiClass, classSet map[string]*apiClass, enumSet map[string]bool, extraTypes map[string]bool, allMethods map[string]bool) error {
	var buf bytes.Buffer
	buf.WriteString("// Code generated by cmd/rbxgen from Roblox Full-API-Dump.json. DO NOT EDIT.\n\n")
	buf.WriteString("package rbxapi\n\n")

	usedNames := make(map[string]map[string]bool, len(classes))
	for _, c := range classes {
		used := make(map[string]bool)
		if c.Superclass != "" && c.Superclass != "<<<ROOT>>>" {
			if _, ok := classSet[c.Superclass]; ok {
				used[exportIdent(c.Superclass)] = true
			}
		}
		usedNames[c.Name] = used
	}

	for _, c := range classes {
		className := exportIdent(c.Name)
		used := usedNames[c.Name]
		if hasTag(c.Tags, "Deprecated") {
			buf.WriteString(fmt.Sprintf("// %s (Deprecated) represents Roblox class %s.\n", className, c.Name))
		} else {
			buf.WriteString(fmt.Sprintf("// %s represents Roblox class %s.\n", className, c.Name))
		}
		buf.WriteString(fmt.Sprintf("type %s struct {\n", className))
		if c.Superclass != "" && c.Superclass != "<<<ROOT>>>" {
			if _, ok := classSet[c.Superclass]; ok {
				buf.WriteString(fmt.Sprintf("\t%s\n", exportIdent(c.Superclass)))
			}
		}

		for _, m := range c.Members {
			if m.MemberType != "Property" {
				continue
			}
			id := exportIdent(m.Name)
			if used[id] || id == className {
				continue
			}
			used[id] = true
			goType := "any"
			if m.ValueType != nil {
				goType = mapAPIType(*m.ValueType, classSet, enumSet, extraTypes)
				if goType == "" {
					goType = "any"
				}
			}
			comment := ""
			if hasTag(m.Tags, "Deprecated") {
				comment = " // Deprecated"
			}
			buf.WriteString(fmt.Sprintf("\t%s %s%s\n", id, goType, comment))
		}

		for _, m := range c.Members {
			if m.MemberType != "Event" {
				continue
			}
			id := exportIdent(m.Name)
			if used[id] || id == className {
				continue
			}
			used[id] = true
			var paramDoc []string
			for i, p := range m.Parameters {
				pt := mapAPIType(p.Type, classSet, enumSet, extraTypes)
				paramDoc = append(paramDoc, fmt.Sprintf("%s %s", safeParamName(p.Name, i), pt))
			}
			dep := ""
			if hasTag(m.Tags, "Deprecated") {
				dep = "Deprecated. "
			}
			buf.WriteString(fmt.Sprintf("\t%s *RBXScriptSignal // %sEvent(%s)\n", id, dep, strings.Join(paramDoc, ", ")))
		}

		for _, m := range c.Members {
			if m.MemberType != "Callback" {
				continue
			}
			id := exportIdent(m.Name)
			if used[id] || id == className {
				continue
			}
			used[id] = true
			var params []string
			for i, p := range m.Parameters {
				pt := mapAPIType(p.Type, classSet, enumSet, extraTypes)
				if pt == "" {
					pt = "any"
				}
				params = append(params, fmt.Sprintf("%s %s", safeParamName(p.Name, i), pt))
			}
			rets := mapReturnTypes(m.ReturnType, classSet, enumSet, extraTypes)
			retSig := formatReturnSig(rets)
			buf.WriteString(fmt.Sprintf("\t%s func(%s)%s\n", id, strings.Join(params, ", "), retSig))
		}

		buf.WriteString("}\n\n")
	}

	hasAncestorField := func(c *apiClass, fieldName string) bool {
		visited := make(map[string]bool)
		curr := c
		for curr != nil {
			if visited[curr.Name] {
				break
			}
			visited[curr.Name] = true
			if usedNames[curr.Name][fieldName] {
				return true
			}
			if curr.Superclass == "" || curr.Superclass == "<<<ROOT>>>" {
				break
			}
			curr = classSet[curr.Superclass]
		}
		return false
	}

	for _, c := range classes {
		className := exportIdent(c.Name)
		seenMethod := make(map[string]bool)
		for _, m := range c.Members {
			if m.MemberType != "Function" {
				continue
			}
			allMethods[m.Name] = true
			id := exportIdent(m.Name)
			if id == className || seenMethod[id] || hasAncestorField(&c, id) {
				continue
			}
			seenMethod[id] = true

			var params []string
			seenParam := make(map[string]bool)
			for i, p := range m.Parameters {
				pn := safeParamName(p.Name, i)
				if seenParam[pn] {
					pn = fmt.Sprintf("%s%d", pn, i)
				}
				seenParam[pn] = true
				pt := mapAPIType(p.Type, classSet, enumSet, extraTypes)
				if pt == "" {
					pt = "any"
				}
				params = append(params, fmt.Sprintf("%s %s", pn, pt))
			}
			rets := mapReturnTypes(m.ReturnType, classSet, enumSet, extraTypes)
			retSig := formatReturnSig(rets)
			if hasTag(m.Tags, "Deprecated") {
				buf.WriteString(fmt.Sprintf("// %s is deprecated in Roblox.\n", id))
			}
			buf.WriteString(fmt.Sprintf("func (self *%s) %s(%s)%s {\n", className, id, strings.Join(params, ", "), retSig))
			if len(rets) > 0 {
				zeros := make([]string, len(rets))
				for i, rt := range rets {
					zeros[i] = zeroExpr(rt)
				}
				buf.WriteString("\treturn " + strings.Join(zeros, ", ") + "\n")
			}
			buf.WriteString("}\n")
		}
	}

	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func formatReturnSig(rets []string) string {
	if len(rets) == 0 {
		return ""
	}
	if len(rets) == 1 {
		return " " + rets[0]
	}
	return " (" + strings.Join(rets, ", ") + ")"
}

func zeroExpr(goType string) string {
	switch goType {
	case "string":
		return `""`
	case "bool":
		return "false"
	case "int", "int64", "float64":
		return "0"
	default:
		if strings.HasPrefix(goType, "*") || strings.HasPrefix(goType, "[]") || strings.HasPrefix(goType, "map[") || goType == "any" {
			return "nil"
		}
		return goType + "{}"
	}
}

func writeDatatypes(path string, extraTypes map[string]bool) error {
	var buf bytes.Buffer
	buf.WriteString("// Code generated by cmd/rbxgen from Roblox Full-API-Dump.json. DO NOT EDIT.\n\n")
	buf.WriteString("package rbxapi\n\n")
	buf.WriteString("import \"github.com/cillian-work/roblox-go/pkg/rbx\"\n\n")

	buf.WriteString("type RBXScriptSignal = rbx.RBXScriptSignal\n")
	buf.WriteString("type RBXScriptConnection = rbx.RBXScriptConnection\n\n")

	aliasedToRbx := map[string]bool{
		"Color3": true, "Vector3": true, "Vector2": true, "CFrame": true,
		"BrickColor": true, "UDim": true, "UDim2": true, "Rect": true,
		"Ray": true, "Region3": true, "NumberRange": true, "NumberSequence": true,
		"ColorSequence": true, "TweenInfo": true, "RaycastParams": true,
		"OverlapParams": true, "RaycastResult": true, "Random": true,
		"DateTime": true, "PhysicalProperties": true,
	}

	var names []string
	for n := range extraTypes {
		names = append(names, n)
	}
	sort.Strings(names)

	for _, n := range names {
		if aliasedToRbx[n] {
			buf.WriteString(fmt.Sprintf("type %s = rbx.%s\n", n, n))
		} else {
			buf.WriteString(fmt.Sprintf("type %s struct{}\n", n))
		}
	}

	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func writeCompilerMethods(path string, allMethods map[string]bool) error {
	var buf bytes.Buffer
	buf.WriteString("// Code generated by cmd/rbxgen from Roblox Full-API-Dump.json. DO NOT EDIT.\n\n")
	buf.WriteString("package compiler\n\n")
	buf.WriteString("// generatedRobloxMethods contains every Roblox Instance method from Full-API-Dump.json.\n")
	buf.WriteString("var generatedRobloxMethods = map[string]bool{\n")

	names := make([]string, 0, len(allMethods))
	for n := range allMethods {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		buf.WriteString(fmt.Sprintf("\t%q: true,\n", n))
	}
	buf.WriteString("}\n")
	return os.WriteFile(path, buf.Bytes(), 0o644)
}
