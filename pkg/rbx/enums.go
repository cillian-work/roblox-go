package rbx

var Enum = struct {
	KeyCode struct {
		A, B, C, D, E, F, G, H, I, J, K, L, M, N, O, P, Q, R, S, T, U, V, W, X, Y, Z EnumItem
		Zero, One, Two, Three, Four, Five, Six, Seven, Eight, Nine                   EnumItem
		Space, Return, Escape, Tab, Backspace, Delete, LeftShift, RightShift         EnumItem
		LeftControl, RightControl, LeftAlt, RightAlt                                 EnumItem
		Up, Down, Left, Right                                                        EnumItem
		F1, F2, F3, F4, F5, F6, F7, F8, F9, F10, F11, F12                            EnumItem
	}
	UserInputType struct {
		MouseButton1, MouseButton2, MouseButton3, MouseWheel, MouseMovement EnumItem
		Keyboard, Touch, Focus, TextInput, Gamepad1, Gamepad2               EnumItem
	}
	UserInputState struct {
		Begin, Change, End, Cancel, None EnumItem
	}
	Material struct {
		Plastic, SmoothPlastic, Wood, WoodPlanks, Marble, Slate, Concrete, Granite  EnumItem
		Brick, Pebble, Cobblestone, CorrodedMetal, DiamondPlate, Foil, Metal, Grass EnumItem
		LeafyGrass, Sand, Fabric, Ice, Neon, Glass, ForceField, Water, Air          EnumItem
	}
	PartType struct {
		Ball, Block, Cylinder, Wedge, CornerWedge EnumItem
	}
	EasingStyle struct {
		Linear, Sine, Back, Quad, Quart, Quint, Bounce, Elastic, Exponential, Circular, Cubic EnumItem
	}
	EasingDirection struct {
		In, Out, InOut EnumItem
	}
	Font struct {
		Legacy, Arial, ArialBold, SourceSans, SourceSansBold, SourceSansLight, SourceSansSemibold     EnumItem
		Gotham, GothamMedium, GothamBold, GothamBlack, FredokaOne, Code, BuilderSans, BuilderSansBold EnumItem
	}
	NormalId struct {
		Top, Bottom, Back, Front, Right, Left EnumItem
	}
	Axis struct {
		X, Y, Z EnumItem
	}
	HumanoidStateType struct {
		FallingDown, Running, RunningNoPhysics, Climbing, StrafeNoPhysics, Ragdoll                   EnumItem
		GettingUp, Jumping, Landed, Flying, Freefall, Seated, PlatformStanding, Dead, Swimming, None EnumItem
	}
	CameraType struct {
		Fixed, Attach, Watch, Track, Follow, Custom, Scriptable, Orbital EnumItem
	}
	ScaleType struct {
		Stretch, Slice, Tile, Fit, Crop EnumItem
	}
	SortOrder struct {
		Name, Custom, LayoutOrder EnumItem
	}
	FillDirection struct {
		Horizontal, Vertical EnumItem
	}
	HorizontalAlignment struct {
		Center, Left, Right EnumItem
	}
	VerticalAlignment struct {
		Center, Top, Bottom EnumItem
	}
	RaycastFilterType struct {
		Exclude, Include, Blacklist, Whitelist EnumItem
	}
	ProductPurchaseDecision struct {
		NotProcessedYet, PurchaseGranted EnumItem
	}
	RenderPriority struct {
		First, Input, Camera, Character, Last EnumItem
	}
	ZIndexBehavior struct {
		Global, Sibling EnumItem
	}
	TextXAlignment struct {
		Left, Right, Center EnumItem
	}
	TextYAlignment struct {
		Top, Center, Bottom EnumItem
	}
	AutomaticSize struct {
		None, X, Y, XY EnumItem
	}
	ApplyStrokeMode struct {
		Contextual, Border EnumItem
	}
	LineJoinMode struct {
		Round, Bevel, Miter EnumItem
	}
}{}
