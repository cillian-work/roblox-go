package rbx

type Instance struct {
	Name       string
	ClassName  string
	Parent     *Instance
	Archivable bool

	ChildAdded      *RBXScriptSignal
	ChildRemoved    *RBXScriptSignal
	DescendantAdded *RBXScriptSignal
	Destroying      *RBXScriptSignal
	Changed         *RBXScriptSignal
	AncestryChanged *RBXScriptSignal
}

func (i *Instance) FindFirstChild(name string, recursive ...bool) *Instance              { return nil }
func (i *Instance) FindFirstChildOfClass(className string) *Instance                     { return nil }
func (i *Instance) FindFirstChildWhichIsA(className string, recursive ...bool) *Instance { return nil }
func (i *Instance) FindFirstAncestor(name string) *Instance                              { return nil }
func (i *Instance) FindFirstAncestorOfClass(className string) *Instance                  { return nil }
func (i *Instance) WaitForChild(name string, timeOut ...float64) *Instance               { return nil }
func (i *Instance) Clone() *Instance                                                     { return nil }
func (i *Instance) Destroy()                                                             {}
func (i *Instance) ClearAllChildren()                                                    {}
func (i *Instance) IsA(className string) bool                                            { return false }
func (i *Instance) IsDescendantOf(ancestor *Instance) bool                               { return false }
func (i *Instance) IsAncestorOf(descendant *Instance) bool                               { return false }
func (i *Instance) GetChildren() []*Instance                                             { return nil }
func (i *Instance) GetDescendants() []*Instance                                          { return nil }
func (i *Instance) GetAttribute(name string) any                                         { return nil }
func (i *Instance) SetAttribute(name string, value any)                                  {}
func (i *Instance) GetAttributes() map[string]any                                        { return nil }
func (i *Instance) GetAttributeChangedSignal(name string) *RBXScriptSignal               { return nil }
func (i *Instance) GetPropertyChangedSignal(prop string) *RBXScriptSignal                { return nil }
func (i *Instance) GetFullName() string                                                  { return "" }
func (i *Instance) AddTag(tag string)                                                    {}
func (i *Instance) RemoveTag(tag string)                                                 {}
func (i *Instance) HasTag(tag string) bool                                               { return false }
func (i *Instance) GetTags() []string                                                    { return nil }

type DataModel struct {
	Instance
	PlaceId         int64
	GameId          int64
	JobId           string
	PlaceVersion    int
	CreatorId       int64
	PrivateServerId string
}

func (d *DataModel) GetService(name string) *Instance { return nil }
func (d *DataModel) IsLoaded() bool                   { return false }
func (d *DataModel) BindToClose(fn func())            {}

type BasePart struct {
	Instance
	Position                Vector3
	Orientation             Vector3
	Rotation                Vector3
	CFrame                  CFrame
	Size                    Vector3
	Color                   Color3
	BrickColor              BrickColor
	Material                EnumItem
	Transparency            float64
	Reflectance             float64
	Anchored                bool
	CanCollide              bool
	CanTouch                bool
	CanQuery                bool
	CastShadow              bool
	Massless                bool
	Locked                  bool
	AssemblyLinearVelocity  Vector3
	AssemblyAngularVelocity Vector3
	CollisionGroup          string

	Touched    *RBXScriptSignal
	TouchEnded *RBXScriptSignal
}

func (p *BasePart) ApplyImpulse(impulse Vector3)        {}
func (p *BasePart) ApplyAngularImpulse(impulse Vector3) {}
func (p *BasePart) GetTouchingParts() []*BasePart       { return nil }
func (p *BasePart) GetMass() float64                    { return 0 }
func (p *BasePart) SetNetworkOwner(player *Player)      {}
func (p *BasePart) GetNetworkOwner() *Player            { return nil }

type Part struct {
	BasePart
	Shape EnumItem
}

type MeshPart struct {
	BasePart
	MeshId    string
	TextureID string
}

type Model struct {
	Instance
	PrimaryPart *BasePart
}

func (m *Model) PivotTo(targetCFrame CFrame)       {}
func (m *Model) GetPivot() CFrame                  { return CFrame{} }
func (m *Model) SetPrimaryPartCFrame(cf CFrame)    {}
func (m *Model) GetPrimaryPartCFrame() CFrame      { return CFrame{} }
func (m *Model) MoveTo(position Vector3)           {}
func (m *Model) GetBoundingBox() (CFrame, Vector3) { return CFrame{}, Vector3{} }
func (m *Model) GetExtentsSize() Vector3           { return Vector3{} }
func (m *Model) ScaleTo(scale float64)             {}
func (m *Model) GetScale() float64                 { return 1 }

type Folder struct{ Instance }
type Configuration struct{ Instance }
type BaseScript struct {
	Instance
	Disabled bool
	Enabled  bool
}
type ScriptInstance struct{ BaseScript }
type LocalScript struct{ BaseScript }
type ModuleScript struct{ Instance }

type Humanoid struct {
	Instance
	Health        float64
	MaxHealth     float64
	WalkSpeed     float64
	JumpPower     float64
	JumpHeight    float64
	UseJumpPower  bool
	HipHeight     float64
	AutoRotate    bool
	Sit           bool
	Jump          bool
	MoveDirection Vector3
	RootPart      *BasePart
	DisplayName   string

	Died          *RBXScriptSignal
	HealthChanged *RBXScriptSignal
	StateChanged  *RBXScriptSignal
	Running       *RBXScriptSignal
	Jumping       *RBXScriptSignal
}

func (h *Humanoid) TakeDamage(amount float64)             {}
func (h *Humanoid) MoveTo(pos Vector3, part ...*BasePart) {}
func (h *Humanoid) Move(dir Vector3, relative ...bool)    {}
func (h *Humanoid) ChangeState(state EnumItem)            {}
func (h *Humanoid) GetState() EnumItem                    { return EnumItem{} }
func (h *Humanoid) EquipTool(tool *Tool)                  {}
func (h *Humanoid) UnequipTools()                         {}

type Animator struct{ Instance }

func (a *Animator) LoadAnimation(anim *Animation) *AnimationTrack { return nil }
func (a *Animator) GetPlayingAnimationTracks() []*AnimationTrack  { return nil }

type Animation struct {
	Instance
	AnimationId string
}

type AnimationTrack struct {
	Instance
	IsPlaying     bool
	Length        float64
	Speed         float64
	Looped        bool
	WeightCurrent float64
	Stopped       *RBXScriptSignal
	Ended         *RBXScriptSignal
}

func (t *AnimationTrack) Play(fadeTime ...float64)  {}
func (t *AnimationTrack) Stop(fadeTime ...float64)  {}
func (t *AnimationTrack) AdjustSpeed(speed float64) {}

type Player struct {
	Instance
	UserId         int64
	DisplayName    string
	AccountAge     int
	Character      *Model
	Team           *Team
	TeamColor      BrickColor
	Neutral        bool
	MembershipType EnumItem

	CharacterAdded    *RBXScriptSignal
	CharacterRemoving *RBXScriptSignal
	Chatted           *RBXScriptSignal
}

func (p *Player) Kick(message ...string)                      {}
func (p *Player) LoadCharacter()                              {}
func (p *Player) DistanceFromCharacter(point Vector3) float64 { return 0 }
func (p *Player) IsFriendsWith(userId int64) bool             { return false }
func (p *Player) GetRankInGroup(groupId int64) int            { return 0 }
func (p *Player) GetRoleInGroup(groupId int64) string         { return "" }

type Team struct {
	Instance
	TeamColor      BrickColor
	AutoAssignable bool
}

func (t *Team) GetPlayers() []*Player { return nil }

type Tool struct {
	Instance
	ToolTip        string
	CanBeDropped   bool
	RequiresHandle bool
	Equipped       *RBXScriptSignal
	Unequipped     *RBXScriptSignal
	Activated      *RBXScriptSignal
}

type Camera struct {
	Instance
	CFrame        CFrame
	Focus         CFrame
	FieldOfView   float64
	CameraType    EnumItem
	CameraSubject *Instance
	ViewportSize  Vector2
}

func (c *Camera) ScreenPointToRay(x, y float64, depth ...float64) Ray   { return Ray{} }
func (c *Camera) ViewportPointToRay(x, y float64, depth ...float64) Ray { return Ray{} }
func (c *Camera) WorldToScreenPoint(pos Vector3) (Vector3, bool)        { return Vector3{}, false }
func (c *Camera) WorldToViewportPoint(pos Vector3) (Vector3, bool)      { return Vector3{}, false }

type Sound struct {
	Instance
	SoundId       string
	Volume        float64
	PlaybackSpeed float64
	Looped        bool
	IsPlaying     bool
	IsLoaded      bool
	TimeLength    float64
	TimePosition  float64
	Ended         *RBXScriptSignal
}

func (s *Sound) Play()   {}
func (s *Sound) Stop()   {}
func (s *Sound) Pause()  {}
func (s *Sound) Resume() {}

type RemoteEvent struct {
	Instance
	OnServerEvent *RBXScriptSignal
	OnClientEvent *RBXScriptSignal
}

func (r *RemoteEvent) FireServer(args ...any)                 {}
func (r *RemoteEvent) FireClient(player *Player, args ...any) {}
func (r *RemoteEvent) FireAllClients(args ...any)             {}

type UnreliableRemoteEvent struct {
	Instance
	OnServerEvent *RBXScriptSignal
	OnClientEvent *RBXScriptSignal
}

func (r *UnreliableRemoteEvent) FireServer(args ...any)                 {}
func (r *UnreliableRemoteEvent) FireClient(player *Player, args ...any) {}
func (r *UnreliableRemoteEvent) FireAllClients(args ...any)             {}

type RemoteFunction struct {
	Instance
	OnServerInvoke any
	OnClientInvoke any
}

func (r *RemoteFunction) InvokeServer(args ...any) any                 { return nil }
func (r *RemoteFunction) InvokeClient(player *Player, args ...any) any { return nil }

type BindableEvent struct {
	Instance
	Event *RBXScriptSignal
}

func (b *BindableEvent) Fire(args ...any) {}

type BindableFunction struct {
	Instance
	OnInvoke any
}

func (b *BindableFunction) Invoke(args ...any) any { return nil }

type ValueBase struct {
	Instance
	Changed *RBXScriptSignal
}
type IntValue struct {
	ValueBase
	Value int64
}
type NumberValue struct {
	ValueBase
	Value float64
}
type StringValue struct {
	ValueBase
	Value string
}
type BoolValue struct {
	ValueBase
	Value bool
}
type ObjectValue struct {
	ValueBase
	Value *Instance
}
type Vector3Value struct {
	ValueBase
	Value Vector3
}
type Color3Value struct {
	ValueBase
	Value Color3
}
type CFrameValue struct {
	ValueBase
	Value CFrame
}

type ProximityPrompt struct {
	Instance
	ActionText            string
	ObjectText            string
	HoldDuration          float64
	MaxActivationDistance float64
	KeyboardKeyCode       EnumItem
	Enabled               bool
	Triggered             *RBXScriptSignal
}

type ClickDetector struct {
	Instance
	MaxActivationDistance float64
	MouseClick            *RBXScriptSignal
}

type PointLight struct {
	Instance
	Brightness float64
	Color      Color3
	Range      float64
	Enabled    bool
	Shadows    bool
}
type SpotLight struct {
	Instance
	Brightness float64
	Color      Color3
	Range      float64
	Angle      float64
	Enabled    bool
	Shadows    bool
}
type SurfaceLight struct {
	Instance
	Brightness float64
	Color      Color3
	Range      float64
	Angle      float64
	Enabled    bool
	Shadows    bool
}
type Attachment struct {
	Instance
	Position      Vector3
	CFrame        CFrame
	WorldPosition Vector3
	WorldCFrame   CFrame
}
type WeldConstraint struct {
	Instance
	Part0   *BasePart
	Part1   *BasePart
	Enabled bool
}
type Motor6D struct {
	Instance
	Part0     *BasePart
	Part1     *BasePart
	C0        CFrame
	C1        CFrame
	Transform CFrame
	Enabled   bool
}
type ParticleEmitter struct {
	Instance
	Enabled bool
	Rate    float64
	Texture string
	Color   ColorSequence
	Size    NumberSequence
}

func (p *ParticleEmitter) Emit(count int) {}

type Beam struct {
	Instance
	Attachment0 *Attachment
	Attachment1 *Attachment
	Enabled     bool
	Texture     string
}
type Trail struct {
	Instance
	Attachment0 *Attachment
	Attachment1 *Attachment
	Enabled     bool
	Lifetime    float64
}

type GuiObject struct {
	Instance
	Position               UDim2
	Size                   UDim2
	AnchorPoint            Vector2
	BackgroundColor3       Color3
	BackgroundTransparency float64
	BorderSizePixel        int
	LayoutOrder            int
	Rotation               float64
	Visible                bool
	ZIndex                 int
	ClipsDescendants       bool
	Active                 bool
	AutomaticSize          EnumItem
	AbsolutePosition       Vector2
	AbsoluteSize           Vector2

	MouseEnter *RBXScriptSignal
	MouseLeave *RBXScriptSignal
	InputBegan *RBXScriptSignal
	InputEnded *RBXScriptSignal
}

func (g *GuiObject) TweenPosition(endPos UDim2, args ...any) bool { return false }
func (g *GuiObject) TweenSize(endSize UDim2, args ...any) bool    { return false }

type ScreenGui struct {
	Instance
	Enabled        bool
	ResetOnSpawn   bool
	IgnoreGuiInset bool
	DisplayOrder   int
	ZIndexBehavior EnumItem
}

type BillboardGui struct {
	Instance
	Adornee     *Instance
	Size        UDim2
	StudsOffset Vector3
	AlwaysOnTop bool
	Enabled     bool
}

type SurfaceGui struct {
	Instance
	Adornee *Instance
	Face    EnumItem
	Enabled bool
}

type Frame struct{ GuiObject }
type ScrollingFrame struct {
	GuiObject
	CanvasSize          UDim2
	CanvasPosition      Vector2
	ScrollBarThickness  int
	AutomaticCanvasSize EnumItem
}
type TextLabel struct {
	GuiObject
	Text             string
	TextColor3       Color3
	TextSize         float64
	TextScaled       bool
	TextWrapped      bool
	TextTransparency float64
	Font             EnumItem
	TextXAlignment   EnumItem
	TextYAlignment   EnumItem
	RichText         bool
}
type TextButton struct {
	TextLabel
	Activated         *RBXScriptSignal
	MouseButton1Click *RBXScriptSignal
	MouseButton1Down  *RBXScriptSignal
	MouseButton1Up    *RBXScriptSignal
}
type TextBox struct {
	TextLabel
	PlaceholderText  string
	ClearTextOnFocus bool
	MultiLine        bool
	FocusLost        *RBXScriptSignal
	Focused          *RBXScriptSignal
}
type ImageLabel struct {
	GuiObject
	Image             string
	ImageColor3       Color3
	ImageTransparency float64
	ScaleType         EnumItem
}
type ImageButton struct {
	ImageLabel
	Activated         *RBXScriptSignal
	MouseButton1Click *RBXScriptSignal
}
type ViewportFrame struct {
	GuiObject
	CurrentCamera *Camera
}
type UIListLayout struct {
	Instance
	FillDirection       EnumItem
	HorizontalAlignment EnumItem
	VerticalAlignment   EnumItem
	SortOrder           EnumItem
	Padding             UDim
}
type UIGridLayout struct {
	Instance
	CellSize      UDim2
	CellPadding   UDim2
	FillDirection EnumItem
	SortOrder     EnumItem
}
type UIPadding struct {
	Instance
	PaddingTop    UDim
	PaddingBottom UDim
	PaddingLeft   UDim
	PaddingRight  UDim
}
type UICorner struct {
	Instance
	CornerRadius UDim
}
type UIStroke struct {
	Instance
	Color           Color3
	Thickness       float64
	Transparency    float64
	ApplyStrokeMode EnumItem
	LineJoinMode    EnumItem
}
type UIGradient struct {
	Instance
	Color        ColorSequence
	Transparency NumberSequence
	Rotation     float64
	Enabled      bool
}
type UIAspectRatioConstraint struct {
	Instance
	AspectRatio float64
}

type Tween struct {
	Instance
	PlaybackState EnumItem
	TweenInfo     TweenInfo
	Completed     *RBXScriptSignal
}

func (t *Tween) Play()   {}
func (t *Tween) Pause()  {}
func (t *Tween) Cancel() {}

type GlobalDataStore struct{ Instance }

func (d *GlobalDataStore) GetAsync(key string) (any, any)                      { return nil, nil }
func (d *GlobalDataStore) SetAsync(key string, value any, userIds ...any) any  { return nil }
func (d *GlobalDataStore) UpdateAsync(key string, transform func(any) any) any { return nil }
func (d *GlobalDataStore) RemoveAsync(key string) any                          { return nil }
func (d *GlobalDataStore) IncrementAsync(key string, delta ...int) int         { return 0 }

type DataStore struct{ GlobalDataStore }
type OrderedDataStore struct{ GlobalDataStore }

func (o *OrderedDataStore) GetSortedAsync(ascending bool, pageSize int, args ...any) any { return nil }
