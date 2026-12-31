package rbx

type Vector3 struct {
	X         float64
	Y         float64
	Z         float64
	Magnitude float64
	Unit      *Vector3
}

func (v Vector3) Dot(other Vector3) float64                    { return 0 }
func (v Vector3) Cross(other Vector3) Vector3                  { return Vector3{} }
func (v Vector3) Lerp(goal Vector3, alpha float64) Vector3     { return Vector3{} }
func (v Vector3) Abs() Vector3                                 { return Vector3{} }
func (v Vector3) Floor() Vector3                               { return Vector3{} }
func (v Vector3) Ceil() Vector3                                { return Vector3{} }
func (v Vector3) Sign() Vector3                                { return Vector3{} }
func (v Vector3) FuzzyEq(other Vector3, eps ...float64) bool   { return false }
func (v Vector3) Angle(other Vector3, axis ...Vector3) float64 { return 0 }

var (
	Vector3Zero  Vector3
	Vector3One   Vector3
	Vector3XAxis Vector3
	Vector3YAxis Vector3
	Vector3ZAxis Vector3
)

func NewVector3(x, y, z float64) Vector3 { return Vector3{X: x, Y: y, Z: z} }

type Vector2 struct {
	X         float64
	Y         float64
	Magnitude float64
	Unit      *Vector2
}

func (v Vector2) Dot(other Vector2) float64                { return 0 }
func (v Vector2) Cross(other Vector2) float64              { return 0 }
func (v Vector2) Lerp(goal Vector2, alpha float64) Vector2 { return Vector2{} }
func (v Vector2) Abs() Vector2                             { return Vector2{} }
func (v Vector2) Floor() Vector2                           { return Vector2{} }
func (v Vector2) Ceil() Vector2                            { return Vector2{} }

var (
	Vector2Zero  Vector2
	Vector2One   Vector2
	Vector2XAxis Vector2
	Vector2YAxis Vector2
)

func NewVector2(x, y float64) Vector2 { return Vector2{X: x, Y: y} }

type CFrame struct {
	Position    Vector3
	Rotation    *CFrame
	X           float64
	Y           float64
	Z           float64
	LookVector  Vector3
	RightVector Vector3
	UpVector    Vector3
	XVector     Vector3
	YVector     Vector3
	ZVector     Vector3
}

func (c CFrame) Inverse() CFrame                               { return CFrame{} }
func (c CFrame) Lerp(goal CFrame, alpha float64) CFrame        { return CFrame{} }
func (c CFrame) PointToWorldSpace(v Vector3) Vector3           { return Vector3{} }
func (c CFrame) PointToObjectSpace(v Vector3) Vector3          { return Vector3{} }
func (c CFrame) VectorToWorldSpace(v Vector3) Vector3          { return Vector3{} }
func (c CFrame) VectorToObjectSpace(v Vector3) Vector3         { return Vector3{} }
func (c CFrame) ToWorldSpace(cf CFrame) CFrame                 { return CFrame{} }
func (c CFrame) ToObjectSpace(cf CFrame) CFrame                { return CFrame{} }
func (c CFrame) ToEulerAnglesXYZ() (float64, float64, float64) { return 0, 0, 0 }
func (c CFrame) ToOrientation() (float64, float64, float64)    { return 0, 0, 0 }

var CFrameIdentity CFrame

func NewCFrame(args ...any) CFrame                          { return CFrame{} }
func CFrameAngles(rx, ry, rz float64) CFrame                { return CFrame{} }
func CFrameLookAt(at, lookAt Vector3, up ...Vector3) CFrame { return CFrame{} }
func CFrameFromEulerAnglesXYZ(rx, ry, rz float64) CFrame    { return CFrame{} }
func CFrameFromAxisAngle(v Vector3, r float64) CFrame       { return CFrame{} }

type Color3 struct {
	R float64
	G float64
	B float64
}

func (c Color3) Lerp(goal Color3, alpha float64) Color3 { return Color3{} }
func (c Color3) ToHSV() (float64, float64, float64)     { return 0, 0, 0 }
func (c Color3) ToHex() string                          { return "" }

func NewColor3(r, g, b float64) Color3 { return Color3{R: r, G: g, B: b} }
func Color3RGB(r, g, b float64) Color3 { return Color3{} }
func Color3HSV(h, s, v float64) Color3 { return Color3{} }
func Color3Hex(hex string) Color3      { return Color3{} }

type BrickColor struct {
	Name   string
	Number int
	Color  Color3
}

func NewBrickColor(val any) BrickColor { return BrickColor{} }
func BrickColorRandom() BrickColor     { return BrickColor{} }

type UDim struct {
	Scale  float64
	Offset float64
}

func NewUDim(scale, offset float64) UDim { return UDim{Scale: scale, Offset: offset} }

type UDim2 struct {
	X      UDim
	Y      UDim
	Width  UDim
	Height UDim
}

func (u UDim2) Lerp(goal UDim2, alpha float64) UDim2 { return UDim2{} }

func NewUDim2(xScale, xOffset, yScale, yOffset float64) UDim2 { return UDim2{} }
func UDim2FromScale(xScale, yScale float64) UDim2             { return UDim2{} }
func UDim2FromOffset(xOffset, yOffset float64) UDim2          { return UDim2{} }

type Rect struct {
	Min    Vector2
	Max    Vector2
	Width  float64
	Height float64
}

func NewRect(minX, minY, maxX, maxY float64) Rect { return Rect{} }

type Ray struct {
	Origin    Vector3
	Direction Vector3
	Unit      *Ray
}

func (r Ray) ClosestPoint(point Vector3) Vector3 { return Vector3{} }
func (r Ray) Distance(point Vector3) float64     { return 0 }

func NewRay(origin, direction Vector3) Ray { return Ray{Origin: origin, Direction: direction} }

type Region3 struct {
	CFrame CFrame
	Size   Vector3
}

func NewRegion3(min, max Vector3) Region3 { return Region3{} }

type NumberRange struct {
	Min float64
	Max float64
}

func NewNumberRange(min float64, max ...float64) NumberRange { return NumberRange{} }

type NumberSequence struct{}

func NewNumberSequence(val any) NumberSequence { return NumberSequence{} }

type ColorSequence struct{}

func NewColorSequence(val any) ColorSequence { return ColorSequence{} }

type TweenInfo struct {
	Time            float64
	EasingStyle     EnumItem
	EasingDirection EnumItem
	RepeatCount     int
	Reverses        bool
	DelayTime       float64
}

func NewTweenInfo(args ...any) TweenInfo { return TweenInfo{} }

type RaycastParams struct {
	FilterDescendantsInstances []*Instance
	FilterType                 EnumItem
	IgnoreWater                bool
	CollisionGroup             string
	RespectCanCollide          bool
}

func (r *RaycastParams) AddToFilter(instances any) {}
func NewRaycastParams() *RaycastParams             { return &RaycastParams{} }

type OverlapParams struct {
	FilterDescendantsInstances []*Instance
	FilterType                 EnumItem
	MaxParts                   int
	CollisionGroup             string
	RespectCanCollide          bool
}

func (o *OverlapParams) AddToFilter(instances any) {}
func NewOverlapParams() *OverlapParams             { return &OverlapParams{} }

type RaycastResult struct {
	Distance float64
	Instance *BasePart
	Material EnumItem
	Normal   Vector3
	Position Vector3
}

type Random struct{}

func (r *Random) NextNumber(args ...float64) float64 { return 0 }
func (r *Random) NextInteger(min, max int) int       { return 0 }
func (r *Random) NextUnitVector() Vector3            { return Vector3{} }
func (r *Random) Clone() *Random                     { return nil }
func NewRandom(seed ...float64) *Random              { return &Random{} }

type DateTime struct {
	UnixTimestamp       int64
	UnixTimestampMillis int64
}

func (d *DateTime) FormatUniversalTime(format, locale string) string { return "" }
func (d *DateTime) FormatLocalTime(format, locale string) string     { return "" }
func (d *DateTime) ToIsoDate() string                                { return "" }
func DateTimeNow() *DateTime                                         { return &DateTime{} }
func DateTimeFromUnixTimestamp(ts int64) *DateTime                   { return &DateTime{} }
func DateTimeFromUnixTimestampMillis(ts int64) *DateTime             { return &DateTime{} }
func DateTimeFromIsoDate(iso string) *DateTime                       { return &DateTime{} }

type PhysicalProperties struct {
	Density          float64
	Friction         float64
	Elasticity       float64
	FrictionWeight   float64
	ElasticityWeight float64
}

func NewPhysicalProperties(args ...float64) PhysicalProperties { return PhysicalProperties{} }
