package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func assertContains(t *testing.T, code, substr string) {
	t.Helper()
	if !strings.Contains(code, substr) {
		t.Errorf("expected output to contain %q\ngot:\n%s", substr, code)
	}
}

func TestStructAndMethod(t *testing.T) {
	src := `package game

type Player struct {
	Name  string
	Score int
}

func (p *Player) Add(points int) int {
	p.Score += points
	return p.Score
}

func MakePlayer(name string) *Player {
	return &Player{Name: name, Score: 0}
}
`
	res, err := CompileSource("player.go", src, Options{})
	if err != nil {
		t.Fatalf("CompileSource failed: %v", err)
	}

	assertContains(t, res.Code, "local Player = {}")
	assertContains(t, res.Code, "Player.__index = Player")
	assertContains(t, res.Code, "function Player.new(props)")
	assertContains(t, res.Code, "function Player:Add(points)")
	assertContains(t, res.Code, "p.Score += points")
	assertContains(t, res.Code, "return Player.new({ Name = name, Score = 0 })")
	assertContains(t, res.Code, "return {")
	assertContains(t, res.Code, "MakePlayer = MakePlayer,")
}

func TestRbxBindingsAndGoStmt(t *testing.T) {
	src := `package main

import (
	"fmt"
	"github.com/cillian-work/roblox-go/pkg/rbx"
)

func helper() {
	rbx.Wait(1)
}

func main() {
	players := rbx.GetService("Players")
	part := rbx.NewInstance("Part")
	part.Parent = rbx.Workspace
	fmt.Println(players.Name)
	pos := rbx.NewVector3(1, 2, 3)
	col := rbx.Color3RGB(255, 0, 128)
	_ = pos
	_ = col
	go helper()
}
`
	res, err := CompileSource("main.server.go", src, Options{})
	if err != nil {
		t.Fatalf("CompileSource failed: %v", err)
	}

	assertContains(t, res.Code, `game:GetService("Players")`)
	assertContains(t, res.Code, `Instance.new("Part")`)
	assertContains(t, res.Code, "part.Parent = workspace")
	assertContains(t, res.Code, "Vector3.new(1, 2, 3)")
	assertContains(t, res.Code, "Color3.fromRGB(255, 0, 128)")
	assertContains(t, res.Code, "task.spawn(function()")
	assertContains(t, res.Code, "task.wait(1)")
	assertContains(t, res.Code, "main()")
	if strings.Contains(res.Code, "return {") {
		t.Errorf("server script should not return module table:\n%s", res.Code)
	}
}

func TestControlFlowAndOperators(t *testing.T) {
	src := `package test

func check(a, b int, s string) string {
	if a != b && !(a > 10 || b < 0) {
		return "ok: " + s
	} else if a == b {
		return "eq"
	} else {
		return "other"
	}
}

func loop(items []int, m map[string]int) int {
	total := 0
	for i := 0; i < len(items); i++ {
		total += items[i]
	}
	for _, v := range items {
		total += v
	}
	for _, v := range m {
		total += v
	}
	return total
}

func switchTest(x int) string {
	switch x {
	case 1, 2:
		return "small"
	default:
		return "big"
	}
}
`
	res, err := CompileSource("control.go", src, Options{})
	if err != nil {
		t.Fatalf("CompileSource failed: %v", err)
	}

	if !res.NeedsLib {
		t.Errorf("expected NeedsLib to be true when using len()")
	}
	assertContains(t, res.Code, "a ~= b and not (a > 10 or b < 0)")
	assertContains(t, res.Code, `"ok: " .. s`)
	assertContains(t, res.Code, "RuntimeLib.len(items)")
	assertContains(t, res.Code, "items[(i) + 1]")
	assertContains(t, res.Code, "for _, v in RuntimeLib.rangeSlice(items) do")
	assertContains(t, res.Code, "for _, v in pairs(m) do")
	assertContains(t, res.Code, "local __switch = x")
	assertContains(t, res.Code, "if __switch == 1 or __switch == 2 then")
}

func TestDeferAndKeywords(t *testing.T) {
	src := `package test

func cleanup() {
	print("bye")
}

func run(local int, end bool) int {
	defer cleanup()
	if end {
		return local
	}
	return 0
}
`
	res, err := CompileSource("defer.go", src, Options{})
	if err != nil {
		t.Fatalf("CompileSource failed: %v", err)
	}

	if !res.NeedsLib {
		t.Errorf("expected NeedsLib to be true for defer")
	}
	assertContains(t, res.Code, "local function run(local_, end_)")
	assertContains(t, res.Code, "local __defers = {}")
	assertContains(t, res.Code, "table.insert(__defers, function()")
	assertContains(t, res.Code, "RuntimeLib.deferRun(__defers)")
}

func TestSlicesMapsAndStrings(t *testing.T) {
	src := `package test

import "strings"

func demo() {
	nums := []int{1, 2, 3}
	nums = append(nums, 4)
	sub := nums[1:3]
	_ = sub
	m := map[string]int{"hp": 100}
	delete(m, "hp")
	_ = strings.ToUpper("hi")
	_ = strings.Contains("hello", "ell")
}
`
	res, err := CompileSource("collections.go", src, Options{})
	if err != nil {
		t.Fatalf("CompileSource failed: %v", err)
	}

	assertContains(t, res.Code, "local nums = { 1, 2, 3 }")
	assertContains(t, res.Code, "RuntimeLib.append(nums, 4)")
	assertContains(t, res.Code, "RuntimeLib.slice(nums, 1, 3)")
	assertContains(t, res.Code, `local m = { ["hp"] = 100 }`)
	assertContains(t, res.Code, `m["hp"] = nil`)
	assertContains(t, res.Code, `string.upper("hi")`)
	assertContains(t, res.Code, `RuntimeLib.strContains("hello", "ell")`)
}

func TestBuildProject(t *testing.T) {
	tmp := t.TempDir()
	if err := InitProject(tmp); err != nil {
		t.Fatalf("InitProject failed: %v", err)
	}

	outDir := filepath.Join(tmp, "out")
	summary, err := BuildProject(BuildOptions{
		SrcDir: filepath.Join(tmp, "src"),
		OutDir: outDir,
	})
	if err != nil {
		t.Fatalf("BuildProject failed: %v", err)
	}
	if summary.FilesCompiled != 3 {
		t.Errorf("expected 3 compiled files, got %d", summary.FilesCompiled)
	}

	for _, rel := range []string{
		filepath.Join("server", "main.server.luau"),
		filepath.Join("client", "main.client.luau"),
		filepath.Join("shared", "greet.luau"),
	} {
		p := filepath.Join(outDir, rel)
		if _, err := os.Stat(p); err != nil {
			t.Errorf("expected output file %s to exist: %v", p, err)
		}
	}
}

func TestBitwiseChannelsAndRanges(t *testing.T) {
	src := `package test

func bitOps(a, b int) int {
	c := a & b
	d := a | b
	e := a ^ b
	f := a << 2
	g := b >> 1
	h := a &^ b
	k := ^a
	return c + d + e + f + g + h + k
}

func chanDemo() int {
	ch := make(chan int, 2)
	ch <- 42
	v := <-ch
	close(ch)
	return v
}

func rangeDemo() {
	for i := range 5 {
		print(i)
	}
	for i, r := range "abc" {
		print(i, r)
	}
}
`
	res, err := CompileSource("advanced.go", src, Options{})
	if err != nil {
		t.Fatalf("CompileSource failed: %v", err)
	}

	assertContains(t, res.Code, "bit32.band(a, b)")
	assertContains(t, res.Code, "bit32.bor(a, b)")
	assertContains(t, res.Code, "bit32.bxor(a, b)")
	assertContains(t, res.Code, "bit32.lshift(a, 2)")
	assertContains(t, res.Code, "bit32.rshift(b, 1)")
	assertContains(t, res.Code, "bit32.band(a, bit32.bnot(b))")
	assertContains(t, res.Code, "bit32.bnot(a)")
	assertContains(t, res.Code, "RuntimeLib.makeChannel(2)")
	assertContains(t, res.Code, "ch:send(42)")
	assertContains(t, res.Code, "ch:recv()")
	assertContains(t, res.Code, "ch:close()")
	assertContains(t, res.Code, "for i = 0, (5) - 1 do")
	assertContains(t, res.Code, `RuntimeLib.rangeString("abc")`)
}

func TestNamedReturnsTypeSwitchAndStdlib(t *testing.T) {
	src := `package test

import (
	"encoding/json"
	"github.com/cillian-work/roblox-go/pkg/rbx"
	"maps"
	"slices"
	"strconv"
	"time"
)

func compute(x int) (res int, ok bool) {
	res = x * 2
	ok = true
	return
}

func inspect(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case int:
		return strconv.Itoa(x)
	case *rbx.BasePart:
		return "part"
	default:
		return "unknown"
	}
}

func servicesAndStdlib() {
	ps := rbx.Players()
	_ = ps
	_ = rbx.Enum.KeyCode.Space
	_ = rbx.Vector3Zero
	_ = rbx.CFrameIdentity
	_ = rbx.NewTweenInfo(1)
	_ = rbx.NewRaycastParams()
	time.Sleep(1 * time.Second)
	_, _ = json.Marshal(map[string]int{"a": 1})
	_ = slices.Contains([]int{1, 2}, 2)
	maps.Clear(map[string]int{})
}
`
	res, err := CompileSource("stdlib.go", src, Options{})
	if err != nil {
		t.Fatalf("CompileSource failed: %v", err)
	}

	assertContains(t, res.Code, "local res = 0")
	assertContains(t, res.Code, "local ok = false")
	assertContains(t, res.Code, "return res, ok")
	assertContains(t, res.Code, `typeof(__typeVal) == "string"`)
	assertContains(t, res.Code, `typeof(__typeVal) == "number"`)
	assertContains(t, res.Code, `RuntimeLib.instanceof(__typeVal, "BasePart")`)
	assertContains(t, res.Code, `game:GetService("Players")`)
	assertContains(t, res.Code, "Enum.KeyCode.Space")
	assertContains(t, res.Code, "Vector3.zero")
	assertContains(t, res.Code, "CFrame.identity")
	assertContains(t, res.Code, "TweenInfo.new(1)")
	assertContains(t, res.Code, "RaycastParams.new()")
	assertContains(t, res.Code, "task.wait(1 * 1)")
	assertContains(t, res.Code, "RuntimeLib.jsonEncode(")
	assertContains(t, res.Code, "table.find(")
	assertContains(t, res.Code, "table.clear(")
}

func TestVioletFrameworkAndNetworking(t *testing.T) {
	src := `package main

import (
	"github.com/cillian-work/roblox-go/pkg/violet"
	"github.com/cillian-work/roblox-go/pkg/rbx"
)

type GameService struct{}

func (s *GameService) OnInit()  {}
func (s *GameService) OnStart() {}

func main() {
	ev := violet.NewEvent[int]("ScoreChanged")
	fn := violet.NewFunction[string, bool]("ClaimReward")
	ev.OnServer(func(player *rbx.Player, score int) {
		ev.Fire(player, score)
	})
	fn.OnServer(func(player *rbx.Player, code string) bool {
		return true
	})
	violet.RegisterService("GameService", &GameService{})
	violet.RegisterComponent("Coin", func(inst *rbx.Instance) any {
		return inst
	})
	_ = violet.Get[*GameService]("GameService")
	violet.Start()
}
`
	res, err := CompileSource("main.server.go", src, Options{})
	if err != nil {
		t.Fatalf("CompileSource failed: %v", err)
	}

	if !res.NeedsLib {
		t.Errorf("expected NeedsLib to be true for violet")
	}
	assertContains(t, res.Code, `RuntimeLib.violet.event("ScoreChanged")`)
	assertContains(t, res.Code, `RuntimeLib.violet.func("ClaimReward")`)
	assertContains(t, res.Code, "ev:OnServer(function(player, score)")
	assertContains(t, res.Code, "ev:Fire(player, score)")
	assertContains(t, res.Code, "fn:OnServer(function(player, code)")
	assertContains(t, res.Code, `RuntimeLib.violet.registerService("GameService", GameService.new())`)
	assertContains(t, res.Code, `RuntimeLib.violet.registerComponent("Coin", function(inst)`)
	assertContains(t, res.Code, `RuntimeLib.violet.get("GameService")`)
	assertContains(t, res.Code, "RuntimeLib.violet.start()")
}

func TestSelectRecoverRojoDebugAndNewStdlib(t *testing.T) {
	src := `package main

import (
	"log"
	"math/rand"
	"regexp"
	"unicode/utf8"

	"github.com/cillian-work/roblox-go/pkg/violet"
)

func safeRun() {
	defer func() {
		if r := recover(); r != nil {
			log.Println("recovered:", r)
		}
	}()
	panic("boom")
}

func deferOrder(x int) int {
	defer log.Println("after")
	return 5
}

func selectDemo(ch chan int) {
	select {
	case v := <-ch:
		log.Println(v)
	case ch <- 7:
		log.Println("sent")
	default:
		log.Println("idle")
	}
}

func stdlibAndVioletV4() {
	_ = rand.Intn(10)
	_ = utf8.RuneCountInString("hi")
	_, _ = regexp.MatchString("^a", "abc")

	u := violet.NewUnreliableEvent[int]("FX")
	u.RateLimit(0.25)
	st := violet.NewStore[int](0)
	st.Set(5)
	_ = st.Get()
	violet.RegisterServiceWithDeps("Combat", nil, "CoinService")
}
`
	rojo := &RojoProject{
		Paths: map[string]string{
			"shared": `game:GetService("ReplicatedStorage"):WaitForChild("Shared")`,
		},
	}
	res, err := CompileSource("v4.go", src, Options{Rojo: rojo, Debug: true})
	if err != nil {
		t.Fatalf("CompileSource failed: %v", err)
	}

	assertContains(t, res.Code, "-- v4.go:")
	assertContains(t, res.Code, "local __recovered = nil")
	assertContains(t, res.Code, "local __ok, __err = pcall(function()")
	assertContains(t, res.Code, "local r = __recovered")
	assertContains(t, res.Code, "local __ret1 = 5")
	assertContains(t, res.Code, "RuntimeLib.select({")
	assertContains(t, res.Code, `kind = "recv"`)
	assertContains(t, res.Code, `kind = "send"`)
	assertContains(t, res.Code, "math.random(0, (10) - 1)")
	assertContains(t, res.Code, `(utf8.len("hi") or 0)`)
	assertContains(t, res.Code, `(string.match("abc", "^a") ~= nil)`)
	assertContains(t, res.Code, `RuntimeLib.violet.unreliableEvent("FX")`)
	assertContains(t, res.Code, "u:RateLimit(0.25)")
	assertContains(t, res.Code, "RuntimeLib.violet.store(0)")
	assertContains(t, res.Code, `RuntimeLib.violet.registerServiceWithDeps("Combat", nil, "CoinService")`)

	resolved, ok := rojo.ResolveImport("mygame/src/shared/utils")
	if !ok || resolved != `game:GetService("ReplicatedStorage"):WaitForChild("Shared"):WaitForChild("utils")` {
		t.Errorf("unexpected Rojo resolve result: %q (ok=%v)", resolved, ok)
	}
}
