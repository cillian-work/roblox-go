package rbx

type InputObject struct {
	Instance
	KeyCode        EnumItem
	UserInputType  EnumItem
	UserInputState EnumItem
	Position       Vector3
	Delta          Vector3
}

type WorkspaceService struct {
	Model
	Gravity             float64
	CurrentCamera       *Camera
	Terrain             *Instance
	DistributedGameTime float64
}

func (w *WorkspaceService) Raycast(origin, direction Vector3, params ...*RaycastParams) *RaycastResult {
	return nil
}
func (w *WorkspaceService) GetPartBoundsInBox(cf CFrame, size Vector3, params ...*OverlapParams) []*BasePart {
	return nil
}
func (w *WorkspaceService) GetPartBoundsInRadius(pos Vector3, radius float64, params ...*OverlapParams) []*BasePart {
	return nil
}
func (w *WorkspaceService) GetPartsInPart(part *BasePart, params ...*OverlapParams) []*BasePart {
	return nil
}
func (w *WorkspaceService) GetServerTimeNow() float64 { return 0 }

type PlayersService struct {
	Instance
	LocalPlayer        *Player
	MaxPlayers         int
	CharacterAutoLoads bool

	PlayerAdded    *RBXScriptSignal
	PlayerRemoving *RBXScriptSignal
}

func (p *PlayersService) GetPlayers() []*Player                      { return nil }
func (p *PlayersService) GetPlayerByUserId(userId int64) *Player     { return nil }
func (p *PlayersService) GetPlayerFromCharacter(char *Model) *Player { return nil }
func (p *PlayersService) GetUserIdFromNameAsync(name string) int64   { return 0 }
func (p *PlayersService) GetNameFromUserIdAsync(id int64) string     { return "" }

type RunServiceType struct {
	Instance
	Heartbeat      *RBXScriptSignal
	RenderStepped  *RBXScriptSignal
	Stepped        *RBXScriptSignal
	PreRender      *RBXScriptSignal
	PreAnimation   *RBXScriptSignal
	PreSimulation  *RBXScriptSignal
	PostSimulation *RBXScriptSignal
}

func (r *RunServiceType) IsServer() bool                                                  { return false }
func (r *RunServiceType) IsClient() bool                                                  { return false }
func (r *RunServiceType) IsStudio() bool                                                  { return false }
func (r *RunServiceType) IsRunning() bool                                                 { return false }
func (r *RunServiceType) BindToRenderStep(name string, priority int, fn func(dt float64)) {}
func (r *RunServiceType) UnbindFromRenderStep(name string)                                {}

type UserInputServiceType struct {
	Instance
	MouseEnabled    bool
	KeyboardEnabled bool
	TouchEnabled    bool
	GamepadEnabled  bool
	InputBegan      *RBXScriptSignal
	InputEnded      *RBXScriptSignal
	InputChanged    *RBXScriptSignal
	JumpRequest     *RBXScriptSignal
}

func (u *UserInputServiceType) IsKeyDown(keyCode EnumItem) bool { return false }
func (u *UserInputServiceType) GetMouseLocation() Vector2       { return Vector2{} }
func (u *UserInputServiceType) GetFocusedTextBox() *TextBox     { return nil }

type TweenServiceType struct{ Instance }

func (t *TweenServiceType) Create(obj *Instance, info TweenInfo, goals map[string]any) *Tween {
	return nil
}
func (t *TweenServiceType) GetValue(alpha float64, style, dir EnumItem) float64 { return 0 }

type HttpServiceType struct {
	Instance
	HttpEnabled bool
}

func (h *HttpServiceType) JSONEncode(input any) string                        { return "" }
func (h *HttpServiceType) JSONDecode(input string) any                        { return nil }
func (h *HttpServiceType) GenerateGUID(wrapInCurlyBraces ...bool) string      { return "" }
func (h *HttpServiceType) UrlEncode(input string) string                      { return "" }
func (h *HttpServiceType) GetAsync(url string, nocache ...bool) string        { return "" }
func (h *HttpServiceType) PostAsync(url, data string, args ...any) string     { return "" }
func (h *HttpServiceType) RequestAsync(options map[string]any) map[string]any { return nil }

type DataStoreServiceType struct{ Instance }

func (d *DataStoreServiceType) GetDataStore(name string, scope ...string) *DataStore { return nil }
func (d *DataStoreServiceType) GetOrderedDataStore(name string, scope ...string) *OrderedDataStore {
	return nil
}
func (d *DataStoreServiceType) GetGlobalDataStore() *GlobalDataStore { return nil }

type CollectionServiceType struct{ Instance }

func (c *CollectionServiceType) AddTag(inst *Instance, tag string)                    {}
func (c *CollectionServiceType) RemoveTag(inst *Instance, tag string)                 {}
func (c *CollectionServiceType) HasTag(inst *Instance, tag string) bool               { return false }
func (c *CollectionServiceType) GetTagged(tag string) []*Instance                     { return nil }
func (c *CollectionServiceType) GetTags(inst *Instance) []string                      { return nil }
func (c *CollectionServiceType) GetInstanceAddedSignal(tag string) *RBXScriptSignal   { return nil }
func (c *CollectionServiceType) GetInstanceRemovedSignal(tag string) *RBXScriptSignal { return nil }

type MarketplaceServiceType struct {
	Instance
	ProcessReceipt                 any
	PromptGamePassPurchaseFinished *RBXScriptSignal
	PromptProductPurchaseFinished  *RBXScriptSignal
}

func (m *MarketplaceServiceType) UserOwnsGamePassAsync(userId, passId int64) bool       { return false }
func (m *MarketplaceServiceType) PromptGamePassPurchase(player *Player, passId int64)   {}
func (m *MarketplaceServiceType) PromptProductPurchase(player *Player, productId int64) {}
func (m *MarketplaceServiceType) GetProductInfo(assetId int64, infoType ...EnumItem) map[string]any {
	return nil
}

type LightingService struct {
	Instance
	Ambient        Color3
	Brightness     float64
	ClockTime      float64
	TimeOfDay      string
	FogColor       Color3
	FogStart       float64
	FogEnd         float64
	GlobalShadows  bool
	OutdoorAmbient Color3
}

type SoundServiceType struct{ Instance }

func (s *SoundServiceType) PlayLocalSound(sound *Sound) {}

type DebrisService struct{ Instance }

func (d *DebrisService) AddItem(item *Instance, lifetime ...float64) {}

type TeamsService struct{ Instance }

func (t *TeamsService) GetTeams() []*Team { return nil }

type TeleportServiceType struct{ Instance }

func (t *TeleportServiceType) Teleport(placeId int64, player ...*Player) {}
func (t *TeleportServiceType) TeleportAsync(placeId int64, players []*Player, opts ...any) any {
	return nil
}

type MessagingServiceType struct{ Instance }

func (m *MessagingServiceType) PublishAsync(topic string, message any) {}
func (m *MessagingServiceType) SubscribeAsync(topic string, callback func(any)) *RBXScriptConnection {
	return nil
}

type ContextActionServiceType struct{ Instance }

func (c *ContextActionServiceType) BindAction(name string, fn any, touch bool, inputs ...EnumItem) {}
func (c *ContextActionServiceType) UnbindAction(name string)                                       {}

type TextServiceType struct{ Instance }

func (t *TextServiceType) FilterStringAsync(str string, fromUserId int64) any { return nil }
func (t *TextServiceType) GetTextSize(str string, size float64, font EnumItem, frameSize Vector2) Vector2 {
	return Vector2{}
}

type PathfindingServiceType struct{ Instance }

func (p *PathfindingServiceType) CreatePath(agentParams ...map[string]any) any { return nil }

type PhysicsServiceType struct{ Instance }

func (p *PhysicsServiceType) RegisterCollisionGroup(name string)                         {}
func (p *PhysicsServiceType) CollisionGroupSetCollidable(g1, g2 string, collidable bool) {}

type BadgeServiceType struct{ Instance }

func (b *BadgeServiceType) AwardBadge(userId, badgeId int64) bool        { return false }
func (b *BadgeServiceType) UserHasBadgeAsync(userId, badgeId int64) bool { return false }

type GroupServiceType struct{ Instance }

func (g *GroupServiceType) GetGroupInfoAsync(groupId int64) map[string]any { return nil }

type GuiServiceType struct {
	Instance
	SelectedObject *GuiObject
}

func (g *GuiServiceType) GetGuiInset() (Vector2, Vector2) { return Vector2{}, Vector2{} }

type ProximityPromptServiceType struct {
	Instance
	PromptTriggered *RBXScriptSignal
}

type AssetServiceType struct{ Instance }

func (a *AssetServiceType) CreateEditableMesh(opts map[string]any) any  { return nil }
func (a *AssetServiceType) CreateEditableImage(opts map[string]any) any { return nil }
func (a *AssetServiceType) CreateMeshPartAsync(content any, opts map[string]any) *MeshPart {
	return nil
}
