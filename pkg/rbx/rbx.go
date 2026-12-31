package rbx

type Any = any

type Thread struct{}

type RBXScriptConnection struct {
	Connected bool
}

func (c *RBXScriptConnection) Disconnect() {}

type RBXScriptSignal struct{}

func (s *RBXScriptSignal) Connect(fn any) *RBXScriptConnection         { return nil }
func (s *RBXScriptSignal) ConnectParallel(fn any) *RBXScriptConnection { return nil }
func (s *RBXScriptSignal) Once(fn any) *RBXScriptConnection            { return nil }
func (s *RBXScriptSignal) Wait() any                                   { return nil }

type EnumItem struct {
	Name  string
	Value int
}

var (
	Game      *DataModel
	Workspace *WorkspaceService
	Script    *Instance
)

func GetService(name string) *Instance { return nil }

func NewInstance(className string) *Instance { return nil }

func Print(args ...any) {}

func Warn(args ...any) {}

func Error(message any, level ...int) {}

func Assert(v any, message ...string) any { return v }

func Tick() float64 { return 0 }

func Time() float64 { return 0 }

func ElapsedTime() float64 { return 0 }

func Clock() float64 { return 0 }

func TypeOf(v any) string { return "" }

func ToString(v any) string { return "" }

func ToNumber(v any) float64 { return 0 }

func PCall(fn any, args ...any) (bool, any) { return true, nil }

func XPCall(fn any, handler any, args ...any) (bool, any) { return true, nil }

func Require(module any) any { return nil }

func ContentFromObject(obj any) any { return nil }

func Wait(seconds ...float64) float64 { return 0 }

func Spawn(fn any, args ...any) *Thread { return nil }

func Defer(fn any, args ...any) *Thread { return nil }

func Delay(seconds float64, fn any, args ...any) *Thread { return nil }

func Cancel(thread *Thread) {}

func Synchronize() {}

func Desynchronize() {}

func Players() *PlayersService                            { return nil }
func ReplicatedStorage() *Instance                        { return nil }
func ServerStorage() *Instance                            { return nil }
func ServerScriptService() *Instance                      { return nil }
func StarterGui() *Instance                               { return nil }
func StarterPack() *Instance                              { return nil }
func StarterPlayer() *Instance                            { return nil }
func RunService() *RunServiceType                         { return nil }
func UserInputService() *UserInputServiceType             { return nil }
func TweenService() *TweenServiceType                     { return nil }
func HttpService() *HttpServiceType                       { return nil }
func DataStoreService() *DataStoreServiceType             { return nil }
func CollectionService() *CollectionServiceType           { return nil }
func MarketplaceService() *MarketplaceServiceType         { return nil }
func Lighting() *LightingService                          { return nil }
func SoundService() *SoundServiceType                     { return nil }
func Debris() *DebrisService                              { return nil }
func Teams() *TeamsService                                { return nil }
func TeleportService() *TeleportServiceType               { return nil }
func MessagingService() *MessagingServiceType             { return nil }
func ContextActionService() *ContextActionServiceType     { return nil }
func TextService() *TextServiceType                       { return nil }
func PathfindingService() *PathfindingServiceType         { return nil }
func PhysicsService() *PhysicsServiceType                 { return nil }
func BadgeService() *BadgeServiceType                     { return nil }
func GroupService() *GroupServiceType                     { return nil }
func GuiService() *GuiServiceType                         { return nil }
func ProximityPromptService() *ProximityPromptServiceType { return nil }
func AssetService() *AssetServiceType                     { return nil }
