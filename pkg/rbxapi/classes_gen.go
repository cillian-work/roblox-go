package rbxapi

type Accessory struct {
	Accoutrement
	AccessoryType EnumAccessoryType
}

type AccessoryDescription struct {
	Instance
	AccessoryType EnumAccessoryType
	AssetId       int64
	IsLayered     bool
	Order         int
	Position      Vector3
	Puffiness     float64
	Rotation      Vector3
	Scale         Vector3
}

type AccountService struct {
	Instance
	MagicLoginEvent *RBXScriptSignal
}

type Accoutrement struct {
	Instance
	AttachmentForward        Vector3
	AttachmentPoint          CFrame
	AttachmentPos            Vector3
	AttachmentRight          Vector3
	AttachmentUp             Vector3
	BackendAccoutrementState int
}

type AchievementService struct {
	Instance
}

type ActivityHistoryEventService struct {
	Instance
	WriteActivityHistoryEventFromStudio *RBXScriptSignal
}

type Actor struct {
	Model
}

type AdGui struct {
	SurfaceGuiBase
	AdShape                             EnumAdShape
	EnableVideoAds                      bool
	FallbackImage                       string
	FallbackImageContent                string
	Status                              EnumAdUnitStatus
	AdEvent                             *RBXScriptSignal
	ReportIsSubscribedToVideoCompletion *RBXScriptSignal
	AdGuiStateChanged                   *RBXScriptSignal
	OnAdEvent                           func(eventInfo map[string]any) bool
}

type AdPlacement struct {
	Instance
	ActivationInstance *Instance
	AdFormat           EnumAdFormat
	PlacementId        int64
	RewardId           string
	RewardImageContent string
	RewardName         string
	Visible            bool
}

type AdPortal struct {
	Instance
	PortalInvalidReason string
	PortalVersion       int64
	Status              EnumAdUnitStatus
}

type AdService struct {
	Instance
	AdTeleportEnded                                    *RBXScriptSignal
	AdTeleportInitiated                                *RBXScriptSignal
	CampaignEligibilityResponseFailureSignalFromClient *RBXScriptSignal
	CampaignEligibilityResponseSuccessSignalFromClient *RBXScriptSignal
	GetCampaignEligibilitySignalFromServer             *RBXScriptSignal
	ReportImpressionSignal                             *RBXScriptSignal
	ReportTeleportSignal                               *RBXScriptSignal
	RewardedVideoAdEnded                               *RBXScriptSignal
	RewardedVideoAdStarted                             *RBXScriptSignal
	ServeAdResponseSignal                              *RBXScriptSignal
	ServeAdSignal                                      *RBXScriptSignal
	ShowDynamicEudsaDisclosure                         *RBXScriptSignal
	ShowReportAdPopup                                  *RBXScriptSignal
	VideoAdClosed                                      *RBXScriptSignal
	AdGuiRegisterUI                                    *RBXScriptSignal
	RewardedVideoAdPlayServerToClient                  *RBXScriptSignal
	RewardedVideoAdPlayServerToClientWithPlacement     *RBXScriptSignal
	RewardedVideoAdResultClientToServer                *RBXScriptSignal
	OnImmersiveBrandedAdDisclosureButtonActivated      func(data map[string]any) any
	OnRewardedVideoAdResult                            func(player *Player, result EnumShowAdResult, encryptedAdTrackingData string, encryptionMetadata string) any
	OnShowRewardedVideoAd                              func(player *Player, request map[string]any) any
	OnDemandVideoPlayInUI                              func(data map[string]any) *VideoFrame
}

type AdvancedDragger struct {
	Instance
}

type AirController struct {
	ControllerBase
	BalanceMaxTorque        float64
	BalanceSpeed            float64
	LinearImpulse           Vector3
	MaintainAngularMomentum bool
	MaintainLinearMomentum  bool
	MoveMaxForce            float64
	TurnMaxTorque           float64
	TurnSpeedFactor         float64
}

type AlignOrientation struct {
	Constraint
	AlignType             EnumAlignType
	CFrame                CFrame
	LookAtPosition        Vector3
	MaxAngularVelocity    float64
	MaxTorque             float64
	Mode                  EnumOrientationAlignmentMode
	PrimaryAxis           Vector3
	PrimaryAxisOnly       bool
	ReactionTorqueEnabled bool
	Responsiveness        float64
	RigidityEnabled       bool
	SecondaryAxis         Vector3
}

type AlignPosition struct {
	Constraint
	ApplyAtCenterOfMass  bool
	ForceLimitMode       EnumForceLimitMode
	ForceRelativeTo      EnumActuatorRelativeTo
	MaxAxesForce         Vector3
	MaxForce             float64
	MaxVelocity          float64
	Mode                 EnumPositionAlignmentMode
	Position             Vector3
	ReactionForceEnabled bool
	Responsiveness       float64
	RigidityEnabled      bool
}

type AnalyticsService struct {
	Instance
	ApiKey string
}

type AngularVelocity struct {
	Constraint
	MaxTorque             float64
	ReactionTorqueEnabled bool
	RelativeTo            EnumActuatorRelativeTo
}

type AnimatedImageService struct {
	Instance
}

type Animation struct {
	Instance
	AnimationContent string
	AnimationId      string
}

type AnimationBinding struct {
	Instance
	SlotName string
	Target   *Instance
}

type AnimationClip struct {
	Instance
	Guid             string
	GuidBinaryString string
	Length           float64
	Loop             bool
	Priority         EnumAnimationPriority
}

type AnimationClipProvider struct {
	Instance
}

type AnimationConstraint struct {
	Constraint
	AngularDamping  float64
	AngularStrength float64
	C0              CFrame
	C1              CFrame
	EnableSkinning  bool
	IsKinematic     bool
	LinearDamping   float64
	LinearStrength  float64
	MaxForce        float64
	MaxTorque       float64
	Part0           *BasePart
	Part1           *BasePart
	Transform       CFrame
}

type AnimationController struct {
	Instance
	AnimationPlayed *RBXScriptSignal
}

type AnimationFromVideoCreatorService struct {
	Instance
}

type AnimationFromVideoCreatorStudioService struct {
	Instance
}

type AnimationGraphDefinition struct {
	AnimationClip
}

type AnimationImportData struct {
	BaseImportData
	ForceNewVersion  bool
	VersionedAssetId int64
}

type AnimationNode struct {
	Object
}

type AnimationNodeDefinition struct {
	Instance
	InputPinData     string
	NodeId           string
	NodeType         EnumAnimationNodeType
	InputPinsChanged *RBXScriptSignal
}

type AnimationPlayer struct {
	Instance
	AnimationContent    string
	AutoPlay            bool
	CurrentFrame        int
	Enabled             bool
	IsActive            bool
	IsPlaying           bool
	Loop                bool
	Parameters          bool
	ParametersSerialize string
	Speed               float64
	TimePosition        float64
	Track               string
	Ended               *RBXScriptSignal
	Stopped             *RBXScriptSignal
}

type AnimationRigData struct {
	Instance
	Generic       string
	Label         string
	Name          string
	Parent        string
	PostTransform string
	PreTransform  string
	Transform     string
}

type AnimationStreamTrack struct {
	Instance
	Animation     *TrackerStreamAnimation
	FACSDataLod   EnumFACSDataLod
	IsPlaying     bool
	Priority      EnumAnimationPriority
	WeightCurrent float64
	WeightTarget  float64
	Stopped       *RBXScriptSignal
}

type AnimationTrack struct {
	Instance
	Animation        *Animation
	IsPlaying        bool
	Length           float64
	Looped           bool
	Priority         EnumAnimationPriority
	Speed            float64
	TimePosition     float64
	WeightCurrent    float64
	WeightTarget     float64
	DidLoop          *RBXScriptSignal
	Ended            *RBXScriptSignal
	KeyframeReached  *RBXScriptSignal
	ParameterChanged *RBXScriptSignal
	Stopped          *RBXScriptSignal
}

type AnimationValueNodeDefinition struct {
	Instance
	NodeId   string
	NodeType EnumAnimationValueNodeType
}

type AnimationValueOutputDefinition struct {
	Instance
}

type Animator struct {
	Instance
	AnimTrackMetadata0         AnimTrackMetadata
	AnimTrackMetadata1         AnimTrackMetadata
	AnimTrackMetadata10        AnimTrackMetadata
	AnimTrackMetadata11        AnimTrackMetadata
	AnimTrackMetadata12        AnimTrackMetadata
	AnimTrackMetadata13        AnimTrackMetadata
	AnimTrackMetadata14        AnimTrackMetadata
	AnimTrackMetadata15        AnimTrackMetadata
	AnimTrackMetadata2         AnimTrackMetadata
	AnimTrackMetadata3         AnimTrackMetadata
	AnimTrackMetadata4         AnimTrackMetadata
	AnimTrackMetadata5         AnimTrackMetadata
	AnimTrackMetadata6         AnimTrackMetadata
	AnimTrackMetadata7         AnimTrackMetadata
	AnimTrackMetadata8         AnimTrackMetadata
	AnimTrackMetadata9         AnimTrackMetadata
	AnimTrackPlayState0        AnimTrackPlayState
	AnimTrackPlayState1        AnimTrackPlayState
	AnimTrackPlayState10       AnimTrackPlayState
	AnimTrackPlayState11       AnimTrackPlayState
	AnimTrackPlayState12       AnimTrackPlayState
	AnimTrackPlayState13       AnimTrackPlayState
	AnimTrackPlayState14       AnimTrackPlayState
	AnimTrackPlayState15       AnimTrackPlayState
	AnimTrackPlayState2        AnimTrackPlayState
	AnimTrackPlayState3        AnimTrackPlayState
	AnimTrackPlayState4        AnimTrackPlayState
	AnimTrackPlayState5        AnimTrackPlayState
	AnimTrackPlayState6        AnimTrackPlayState
	AnimTrackPlayState7        AnimTrackPlayState
	AnimTrackPlayState8        AnimTrackPlayState
	AnimTrackPlayState9        AnimTrackPlayState
	AnimTrackWeight0           AnimTrackWeight
	AnimTrackWeight1           AnimTrackWeight
	AnimTrackWeight10          AnimTrackWeight
	AnimTrackWeight11          AnimTrackWeight
	AnimTrackWeight12          AnimTrackWeight
	AnimTrackWeight13          AnimTrackWeight
	AnimTrackWeight14          AnimTrackWeight
	AnimTrackWeight15          AnimTrackWeight
	AnimTrackWeight2           AnimTrackWeight
	AnimTrackWeight3           AnimTrackWeight
	AnimTrackWeight4           AnimTrackWeight
	AnimTrackWeight5           AnimTrackWeight
	AnimTrackWeight6           AnimTrackWeight
	AnimTrackWeight7           AnimTrackWeight
	AnimTrackWeight8           AnimTrackWeight
	AnimTrackWeight9           AnimTrackWeight
	AnimationId0               int64
	AnimationId1               int64
	AnimationId10              int64
	AnimationId11              int64
	AnimationId12              int64
	AnimationId13              int64
	AnimationId14              int64
	AnimationId15              int64
	AnimationId2               int64
	AnimationId3               int64
	AnimationId4               int64
	AnimationId5               int64
	AnimationId6               int64
	AnimationId7               int64
	AnimationId8               int64
	AnimationId9               int64
	EvaluationThrottled        bool
	FacsReplicationData        FacsReplicationData
	PreferLodEnabled           bool
	RootMotion                 CFrame
	RootMotionWeight           float64
	AnimationPlayed            *RBXScriptSignal
	AnimationPlayedCoreScript  *RBXScriptSignal
	AnimationStreamTrackPlayed *RBXScriptSignal
	OnCombinedUpdate           *RBXScriptSignal
	OnGraphParameterUpdate     *RBXScriptSignal
	OnStreamingUpdated2        *RBXScriptSignal
	StreamSyncRequest          *RBXScriptSignal
}

type Annotation struct {
	Instance
	AuthorColor3         Color3
	AuthorId             int64
	ChannelId            string
	Contents             string
	CreationTimeUnix     int64
	LastModifiedTimeUnix int64
	LoadingReplies       bool
	MessageId            string
	ReplyCount           int64
	Resolved             bool
	TaggedUsers          string
	RequestCompleted     *RBXScriptSignal
	RequestInitiated     *RBXScriptSignal
}

type AnnotationsService struct {
	Instance
	AnnotationsLoadingStatus      EnumAnnotationRequestStatus
	AnnotationsVisible            bool
	Hovered                       *Annotation
	Mode                          EnumAnnotationEditingMode
	ResolvedLoadingStatus         EnumAnnotationRequestStatus
	Selected                      *Annotation
	AnnotationAdded               *RBXScriptSignal
	AnnotationDeleted             *RBXScriptSignal
	AnnotationEdited              *RBXScriptSignal
	AnnotationResolved            *RBXScriptSignal
	ServerLoadAnnotationReplies   *RBXScriptSignal
	ServerLoadAnnotations         *RBXScriptSignal
	ServerLoadResolvedAnnotations *RBXScriptSignal
}

type AppAgeSignalsService struct {
	Instance
}

type AppHandle struct {
	Object
}

type AppLifecycleObserverService struct {
	Instance
	OnBecomeActive *RBXScriptSignal
	OnDetach       *RBXScriptSignal
	OnHide         *RBXScriptSignal
	OnResignActive *RBXScriptSignal
	OnStart        *RBXScriptSignal
	OnUnhide       *RBXScriptSignal
}

type AppRatingPromptService struct {
	Instance
	OnGameLeft *RBXScriptSignal
}

type AppStorageService struct {
	LocalStorageService
}

type AppUpdateService struct {
	Instance
}

type ArcHandles struct {
	HandlesBase
	Axes                            Axes
	MouseButton1DownConnectionCount int
	MouseButton1UpConnectionCount   int
	MouseDragConnectionCount        int
	MouseEnterConnectionCount       int
	MouseLeaveConnectionCount       int
	MouseButton1Down                *RBXScriptSignal
	MouseButton1Up                  *RBXScriptSignal
	MouseDrag                       *RBXScriptSignal
	MouseEnter                      *RBXScriptSignal
	MouseLeave                      *RBXScriptSignal
}

type AssetCounterService struct {
	Instance
}

type AssetDeliveryProxy struct {
	Instance
	Interface   string
	Port        int
	StartServer bool
}

type AssetImportService struct {
	Instance
	SingleFileChanged     *RBXScriptSignal
	StartSingleMeshImport *RBXScriptSignal
}

type AssetImportSession struct {
	ImportSession
}

type AssetManagerService struct {
	Instance
	AssetImportedSignal   *RBXScriptSignal
	ImportSessionFinished *RBXScriptSignal
	ImportSessionStarted  *RBXScriptSignal
}

type AssetPatchSettings struct {
	Instance
	ContentId  string
	OutputPath string
	PatchId    string
}

type AssetQualityService struct {
	Instance
}

type AssetService struct {
	Instance
	AllowInsertFreeAssets       bool
	AudioMetadataFailedResponse *RBXScriptSignal
	AudioMetadataRequest        *RBXScriptSignal
	AudioMetadataResponse       *RBXScriptSignal
	OpenPublishResultModal      *RBXScriptSignal
}

type AssetSoundEffect struct {
	CustomSoundEffect
}

type Atmosphere struct {
	Instance
	Color         Color3
	Decay         Color3
	Density       float64
	Glare         float64
	Haze          float64
	Offset        float64
	StartDistance float64
}

type AtmosphereSensor struct {
	SensorBase
	AirDensity           float64
	RelativeWindVelocity Vector3
}

type Attachment struct {
	Instance
	Axis               Vector3
	CFrame             CFrame
	Orientation        Vector3
	Position           Vector3
	Rotation           Vector3
	SecondaryAxis      Vector3
	Visible            bool
	WorldAxis          Vector3
	WorldCFrame        CFrame
	WorldOrientation   Vector3
	WorldPosition      Vector3
	WorldRotation      Vector3
	WorldSecondaryAxis Vector3
}

type AudioAnalyzer struct {
	Instance
	PeakLevel       float64
	RmsLevel        float64
	SpectrumEnabled bool
	WindowSize      EnumAudioWindowSize
	WiringChanged   *RBXScriptSignal
}

type AudioChannelMixer struct {
	Instance
	Layout        EnumAudioChannelLayout
	WiringChanged *RBXScriptSignal
}

type AudioChannelSplitter struct {
	Instance
	Layout        EnumAudioChannelLayout
	WiringChanged *RBXScriptSignal
}

type AudioChorus struct {
	Instance
	Bypass        bool
	Depth         float64
	Mix           float64
	Rate          float64
	WiringChanged *RBXScriptSignal
}

type AudioCompressor struct {
	Instance
	Attack        float64
	Bypass        bool
	Editor        bool
	MakeupGain    float64
	Ratio         float64
	Release       float64
	Threshold     float64
	WiringChanged *RBXScriptSignal
}

type AudioDeviceInput struct {
	Instance
	AccessList       string
	AccessType       EnumAccessModifierType
	Active           bool
	DictationEnabled bool
	EchoCancellation bool
	GainControl      bool
	IsReady          bool
	Muted            bool
	MutedByLocalUser bool
	NoiseSuppression bool
	Player           *Player
	Streaming        bool
	Volume           float64
	WiringChanged    *RBXScriptSignal
}

type AudioDeviceOutput struct {
	Instance
	Player        *Player
	WiringChanged *RBXScriptSignal
}

type AudioDistortion struct {
	Instance
	Bypass        bool
	Level         float64
	WiringChanged *RBXScriptSignal
}

type AudioEcho struct {
	Instance
	Bypass        bool
	DelayTime     float64
	DryLevel      float64
	Feedback      float64
	RampTime      float64
	WetLevel      float64
	WiringChanged *RBXScriptSignal
}

type AudioEmitter struct {
	Instance
	AcousticSimulationEnabled bool
	AngleAttenuation          string
	AudioInteractionGroup     string
	DiffractionEnabled        EnumSimulationMode
	DistanceAttenuation       string
	DistanceAttenuationBounds NumberRange
	DistanceAttenuationMode   EnumDistanceAttenuationMode
	OcclusionEnabled          EnumSimulationMode
	PositionInstance          *Instance
	PositionType              EnumEmitterPositionType
	ReverbEnabled             EnumSimulationMode
	SimulationFidelity        EnumAudioSimulationFidelity
	WiringChanged             *RBXScriptSignal
}

type AudioEqualizer struct {
	Instance
	Bypass        bool
	Editor        bool
	HighGain      float64
	LowGain       float64
	MidGain       float64
	MidRange      NumberRange
	WiringChanged *RBXScriptSignal
}

type AudioFader struct {
	Instance
	Bypass        bool
	Volume        float64
	WiringChanged *RBXScriptSignal
}

type AudioFilter struct {
	Instance
	Bypass        bool
	Editor        bool
	FilterType    EnumAudioFilterType
	Frequency     float64
	Gain          float64
	Q             float64
	WiringChanged *RBXScriptSignal
}

type AudioFlanger struct {
	Instance
	Bypass        bool
	Depth         float64
	Mix           float64
	Rate          float64
	WiringChanged *RBXScriptSignal
}

type AudioFocusService struct {
	Instance
	OnContextRegistered   *RBXScriptSignal
	OnContextUnregistered *RBXScriptSignal
	OnDeafenVoiceAudio    *RBXScriptSignal
	OnUndeafenVoiceAudio  *RBXScriptSignal
}

type AudioGate struct {
	Instance
	Attack        float64
	Bypass        bool
	Release       float64
	Threshold     NumberRange
	WiringChanged *RBXScriptSignal
}

type AudioLimiter struct {
	Instance
	Bypass        bool
	Editor        bool
	MaxLevel      float64
	Release       float64
	WiringChanged *RBXScriptSignal
}

type AudioListener struct {
	Instance
	AcousticSimulationEnabled bool
	AngleAttenuation          string
	AudioInteractionGroup     string
	DiffractionEnabled        EnumSimulationMode
	DistanceAttenuation       string
	OcclusionEnabled          EnumSimulationMode
	PositionInstance          *Instance
	PositionType              EnumListenerPositionType
	ReverbEnabled             EnumSimulationMode
	SimulationFidelity        EnumAudioSimulationFidelity
	WiringChanged             *RBXScriptSignal
}

type AudioPages struct {
	Pages
}

type AudioPitchShifter struct {
	Instance
	Bypass        bool
	Pitch         float64
	WindowSize    EnumAudioWindowSize
	WiringChanged *RBXScriptSignal
}

type AudioPlayer struct {
	Instance
	Asset               string
	AssetId             string
	AssetRepresentation EnumAssetRepresentation
	AudioContent        string
	AutoLoad            bool
	AutoPlay            bool
	IsPlaying           bool
	IsReady             bool
	LoopRegion          NumberRange
	Looping             bool
	PlaybackRegion      NumberRange
	PlaybackSpeed       float64
	TimeLength          float64
	TimePosition        float64
	Volume              float64
	Ended               *RBXScriptSignal
	Looped              *RBXScriptSignal
	WiringChanged       *RBXScriptSignal
}

type AudioRecorder struct {
	Instance
	IsRecording   bool
	Layout        EnumAudioChannelLayout
	TimeLength    float64
	WiringChanged *RBXScriptSignal
}

type AudioReverb struct {
	Instance
	Bypass             bool
	DecayRatio         float64
	DecayTime          float64
	Density            float64
	Diffusion          float64
	DryLevel           float64
	EarlyDelayTime     float64
	HighCutFrequency   float64
	LateDelayTime      float64
	LowShelfFrequency  float64
	LowShelfGain       float64
	ReferenceFrequency float64
	WetLevel           float64
	WiringChanged      *RBXScriptSignal
}

type AudioSearchParams struct {
	Instance
	Album         string
	Artist        string
	AudioSubType  EnumAudioSubType
	AudioSubtype  EnumAudioSubType
	MaxDuration   int
	MaxPageSize   int
	MinDuration   int
	SearchKeyword string
	SortType      EnumAudioSortType
	Tag           string
	Title         string
}

type AudioSpeechToText struct {
	Instance
	DictationEnabled      bool
	DisableVoiceDetection bool
	EnableVolumeCheck     bool
	Enabled               bool
	Locale                string
	Streaming             bool
	Text                  string
	UsageType             string
	VoiceDetected         bool
	VoiceDetectedOverride bool
	TranscriptionFinished *RBXScriptSignal
	WiringChanged         *RBXScriptSignal
}

type AudioStreamReader struct {
	Instance
	Layout        EnumAudioChannelLayout
	SampleFormat  EnumAudioSampleFormat
	SampleRate    int
	WindowSize    EnumAudioWindowSize
	WiringChanged *RBXScriptSignal
}

type AudioStreamWriter struct {
	Instance
	Layout        EnumAudioChannelLayout
	SampleFormat  EnumAudioSampleFormat
	SampleRate    int
	WindowSize    EnumAudioWindowSize
	WiringChanged *RBXScriptSignal
}

type AudioTextToSpeech struct {
	Instance
	AutoLocalize  bool
	IsLoaded      bool
	IsPlaying     bool
	Looping       bool
	Pitch         float64
	PlaybackSpeed float64
	Speed         float64
	Text          string
	TimeLength    float64
	TimePosition  float64
	VoiceId       string
	Volume        float64
	Ended         *RBXScriptSignal
	Looped        *RBXScriptSignal
	WiringChanged *RBXScriptSignal
}

type AudioTremolo struct {
	Instance
	Bypass        bool
	Depth         float64
	Duty          float64
	Frequency     float64
	Shape         float64
	Skew          float64
	Square        float64
	WiringChanged *RBXScriptSignal
}

type AudioWindSynthesizer struct {
	Instance
	Enabled          bool
	PositionInstance *Instance
	PositionType     EnumAudioPositionType
	Profile          EnumWindSoundProfile
	Volume           float64
	WiringChanged    *RBXScriptSignal
}

type AuroraScript struct {
	LuaSourceContainer
	AuroraScriptBindingsSerialize string
	EnableCulling                 bool
	EnableLOD                     bool
	LODCriticality                int
	Priority                      int
	Source                        string
	ChangedThisFrame              *RBXScriptSignal
	SynchronizeState              *RBXScriptSignal
}

type AuroraScriptObject struct {
	Instance
	BehaviorWeak      *AuroraScript
	BoundInstanceWeak *Instance
	FrameId           int
	LODLevel          int
	MaxFrequency      int
	PriorFrameInvoked int
}

type AuroraScriptService struct {
	Instance
}

type AuroraService struct {
	Instance
	BufferFullInputCount int
	HashRoundingPoint    float64
	IgnoreRotation       bool
	InputDropRate        float64
	LockStepIdOffset     bool
	OutOfOrderInputCount int
	RCCHeartbeatFPS      float64
	RollbackOffset       int
	TooOldInputCount     int
	FixedRateTick        *RBXScriptSignal
	Step                 *RBXScriptSignal
}

type AuthService struct {
	Instance
}

type AvatarAbilityRules struct {
	Instance
	CharacterControllerMode   EnumAvatarSettingsCharacterControllerMode
	EnableClimbing            bool
	EnableCrouching           bool
	EnableFallingDown         bool
	EnableGettingUp           bool
	EnableHolding             bool
	EnableJumping             bool
	EnableReaching            bool
	EnableRunning             bool
	EnableSitting             bool
	EnableSprinting           bool
	EnableSwimming            bool
	EnableTurning             bool
	HighFidelityMotionEnabled bool
}

type AvatarAccessoryRules struct {
	Instance
	AccessoryMode                    EnumAvatarSettingsAccessoryMode
	BackAccessoryOverride            int64
	BackAccessoryOverrideStorage     int64
	CustomAccessoryMode              EnumAvatarSettingsCustomAccessoryMode
	CustomBackAccessoryEnabled       bool
	CustomBackAccessoryId            int64
	CustomFaceAccessoryEnabled       bool
	CustomFaceAccessoryId            int64
	CustomFrontAccessoryEnabled      bool
	CustomFrontAccessoryId           int64
	CustomHairAccessoryEnabled       bool
	CustomHairAccessoryId            int64
	CustomHeadAccessoryEnabled       bool
	CustomHeadAccessoryId            int64
	CustomNeckAccessoryEnabled       bool
	CustomNeckAccessoryId            int64
	CustomShoulderAccessoryEnabled   bool
	CustomShoulderAccessoryId        int64
	CustomWaistAccessoryEnabled      bool
	CustomWaistAccessoryId           int64
	EnableEmissives                  bool
	EnableSound                      bool
	EnableSpawnEffects               bool
	EnableVFX                        bool
	FaceAccessoryOverride            int64
	FaceAccessoryOverrideStorage     int64
	FrontAccessoryOverride           int64
	FrontAccessoryOverrideStorage    int64
	HairAccessoryOverride            int64
	HairAccessoryOverrideStorage     int64
	HeadAccessoryOverride            int64
	HeadAccessoryOverrideStorage     int64
	LimitBounds                      Vector3
	LimitMethod                      EnumAvatarSettingsAccessoryLimitMethod
	NeckAccessoryOverride            int64
	NeckAccessoryOverrideStorage     int64
	ShoulderAccessoryOverride        int64
	ShoulderAccessoryOverrideStorage int64
	WaistAccessoryOverride           int64
	WaistAccessoryOverrideStorage    int64
}

type AvatarAnimationRules struct {
	Instance
	AnimationClipsMode               EnumAvatarSettingsAnimationClipsMode
	AnimationPacksMode               EnumAvatarSettingsAnimationPacksMode
	CheerEmoteOverride               int64
	ClimbAnimationOverride           int64
	ClimbAnimationOverrideStorage    int64
	CustomClimbAnimationEnabled      bool
	CustomClimbAnimationId           int64
	CustomFallAnimationEnabled       bool
	CustomFallAnimationId            int64
	CustomIdleAlt1AnimationEnabled   bool
	CustomIdleAlt1AnimationId        int64
	CustomIdleAlt2AnimationEnabled   bool
	CustomIdleAlt2AnimationId        int64
	CustomIdleAnimationEnabled       bool
	CustomIdleAnimationId            int64
	CustomJumpAnimationEnabled       bool
	CustomJumpAnimationId            int64
	CustomRunAnimationEnabled        bool
	CustomRunAnimationId             int64
	CustomSwimAnimationEnabled       bool
	CustomSwimAnimationId            int64
	CustomSwimIdleAnimationEnabled   bool
	CustomSwimIdleAnimationId        int64
	CustomWalkAnimationEnabled       bool
	CustomWalkAnimationId            int64
	Dance2EmoteOverride              int64
	Dance3EmoteOverride              int64
	DanceEmoteOverride               int64
	FallAnimationOverride            int64
	FallAnimationOverrideStorage     int64
	IdleAltAnimationOverride         int64
	IdleAltAnimationOverrideStorage  int64
	IdleAnimationOverride            int64
	IdleAnimationOverrideStorage     int64
	JumpAnimationOverride            int64
	JumpAnimationOverrideStorage     int64
	LaughEmoteOverride               int64
	MoodAnimationOverride            int64
	MoodAnimationOverrideStorage     int64
	PointEmoteOverride               int64
	RunAnimationOverride             int64
	RunAnimationOverrideStorage      int64
	SwimAnimationOverride            int64
	SwimAnimationOverrideStorage     int64
	SwimIdleAnimationOverride        int64
	SwimIdleAnimationOverrideStorage int64
	WalkAnimationOverride            int64
	WalkAnimationOverrideStorage     int64
	WaveEmoteOverride                int64
}

type AvatarBodyRules struct {
	Instance
	AppearanceMode          EnumAvatarSettingsAppearanceMode
	AvatarType              EnumGameAvatarType
	BuildMode               EnumAvatarSettingsBuildMode
	CustomBodyBundleId      int64
	CustomBodyType          EnumAvatarSettingsCustomBodyType
	CustomBodyTypeScale     NumberRange
	CustomBuildBodyType     NumberRange
	CustomBuildHead         NumberRange
	CustomBuildHeight       NumberRange
	CustomBuildProportions  NumberRange
	CustomBuildWidth        NumberRange
	CustomEyebrowEnabled    bool
	CustomEyebrowId         int64
	CustomEyelashEnabled    bool
	CustomEyelashId         int64
	CustomFaceEnabled       bool
	CustomFaceId            int64
	CustomHeadEnabled       bool
	CustomHeadId            int64
	CustomHeadScale         NumberRange
	CustomHeight            NumberRange
	CustomHeightScale       NumberRange
	CustomLeftArmEnabled    bool
	CustomLeftArmId         int64
	CustomLeftLegEnabled    bool
	CustomLeftLegId         int64
	CustomMoodEnabled       bool
	CustomMoodId            int64
	CustomProportionsScale  NumberRange
	CustomRightArmEnabled   bool
	CustomRightArmId        int64
	CustomRightLegEnabled   bool
	CustomRightLegId        int64
	CustomTorsoEnabled      bool
	CustomTorsoId           int64
	CustomWidthScale        NumberRange
	CustomWorldHeight       NumberRange
	HeadOverride            int64
	HeadOverrideStorage     int64
	KeepPlayerHead          bool
	LeftArmOverride         int64
	LeftArmOverrideStorage  int64
	LeftLegOverride         int64
	LeftLegOverrideStorage  int64
	RightArmOverride        int64
	RightArmOverrideStorage int64
	RightLegOverride        int64
	RightLegOverrideStorage int64
	ScaleMode               EnumAvatarSettingsScaleMode
	TorsoOverride           int64
	TorsoOverrideStorage    int64
}

type AvatarChatService struct {
	Instance
	ClientFeatures               int
	ClientFeaturesInitialized    bool
	ServerFeatures               int
	OnClientFeatures             *RBXScriptSignal
	PlayerClientFeaturesResolved *RBXScriptSignal
	RefreshClientFeatures        *RBXScriptSignal
}

type AvatarClothingRules struct {
	Instance
	ClassicPantsOverride                 int64
	ClassicPantsOverrideStorage          int64
	ClassicShirtOverride                 int64
	ClassicShirtOverrideStorage          int64
	ClassicTShirtOverride                int64
	ClassicTShirtOverrideStorage         int64
	ClothingMode                         EnumAvatarSettingsClothingMode
	CustomClassicPantsAccessoryEnabled   bool
	CustomClassicPantsAccessoryId        int64
	CustomClassicShirtsAccessoryEnabled  bool
	CustomClassicShirtsAccessoryId       int64
	CustomClassicTShirtsAccessoryEnabled bool
	CustomClassicTShirtsAccessoryId      int64
	CustomClothingMode                   EnumAvatarSettingsCustomClothingMode
	CustomDressSkirtAccessoryEnabled     bool
	CustomDressSkirtAccessoryId          int64
	CustomJacketAccessoryEnabled         bool
	CustomJacketAccessoryId              int64
	CustomLeftShoesAccessoryEnabled      bool
	CustomLeftShoesAccessoryId           int64
	CustomPantsAccessoryEnabled          bool
	CustomPantsAccessoryId               int64
	CustomRightShoesAccessoryEnabled     bool
	CustomRightShoesAccessoryId          int64
	CustomShirtAccessoryEnabled          bool
	CustomShirtAccessoryId               int64
	CustomShortsAccessoryEnabled         bool
	CustomShortsAccessoryId              int64
	CustomSweaterAccessoryEnabled        bool
	CustomSweaterAccessoryId             int64
	CustomTShirtAccessoryEnabled         bool
	CustomTShirtAccessoryId              int64
	DressSkirtAccessoryOverride          int64
	DressSkirtAccessoryOverrideStorage   int64
	JacketAccessoryOverride              int64
	JacketAccessoryOverrideStorage       int64
	LeftShoeAccessoryOverride            int64
	LeftShoeAccessoryOverrideStorage     int64
	LimitBounds                          Vector3
	PantsAccessoryOverride               int64
	PantsAccessoryOverrideStorage        int64
	RightShoeAccessoryOverride           int64
	RightShoeAccessoryOverrideStorage    int64
	ShirtAccessoryOverride               int64
	ShirtAccessoryOverrideStorage        int64
	ShortsAccessoryOverride              int64
	ShortsAccessoryOverrideStorage       int64
	SweaterAccessoryOverride             int64
	SweaterAccessoryOverrideStorage      int64
	TShirtAccessoryOverride              int64
	TShirtAccessoryOverrideStorage       int64
}

type AvatarCollisionRules struct {
	Instance
	BodyPartsCollidableOnDeath bool
	CollisionMode              EnumAvatarSettingsCollisionMode
	HitAndTouchDetectionMode   EnumAvatarSettingsHitAndTouchDetectionMode
	HitboxSize                 Vector3
	LegacyCollisionMode        EnumAvatarSettingsLegacyCollisionMode
	SingleColliderSize         Vector3
	TouchAndQueryDetectionMode EnumAvatarSettingsTouchAndQueryDetectionMode
}

type AvatarCreationService struct {
	Instance
	AvatarAssetModerationCompleted                *RBXScriptSignal
	AvatarModerationCompleted                     *RBXScriptSignal
	AvatarOutfitModerationCompleted               *RBXScriptSignal
	OpenSelfieConsent                             *RBXScriptSignal
	OpenSelfieQRCode                              *RBXScriptSignal
	ReplicateAvatarGenerationImageIdWithErrorType *RBXScriptSignal
	ReplicateAvatarModel                          *RBXScriptSignal
	ReplicateAvatarPreviewUrl                     *RBXScriptSignal
	RequestAvatarGenerationImage                  *RBXScriptSignal
	RequestAvatarModel                            *RBXScriptSignal
	RequestAvatarPreviewUrl                       *RBXScriptSignal
	UgcValidationFailure                          *RBXScriptSignal
	UgcValidationSuccess                          *RBXScriptSignal
}

type AvatarEditorService struct {
	Instance
	NotifyBustAvatarFetchCache                      *RBXScriptSignal
	OpenAllowInventoryReadAccess                    *RBXScriptSignal
	OpenPromptCreateOufit                           *RBXScriptSignal
	OpenPromptDeleteOutfit                          *RBXScriptSignal
	OpenPromptRenameOutfit                          *RBXScriptSignal
	OpenPromptSaveAvatar                            *RBXScriptSignal
	OpenPromptSetFavorite                           *RBXScriptSignal
	OpenPromptUpdateOutfit                          *RBXScriptSignal
	PromptAllowInventoryReadAccessCompleted         *RBXScriptSignal
	PromptApplyProfileConfigurationCompleted        *RBXScriptSignal
	PromptCreateOutfitCompleted                     *RBXScriptSignal
	PromptDeleteOutfitCompleted                     *RBXScriptSignal
	PromptRenameOutfitCompleted                     *RBXScriptSignal
	PromptSaveAvatarCompleted                       *RBXScriptSignal
	PromptSaveAvatarThumbnailCustomizationCompleted *RBXScriptSignal
	PromptSetFavoriteCompleted                      *RBXScriptSignal
	PromptUpdateOutfitCompleted                     *RBXScriptSignal
}

type AvatarEffectDescription struct {
	Instance
	AssetId    int64
	EffectType EnumAvatarEffectType
}

type AvatarImportService struct {
	Instance
}

type AvatarRules struct {
	Instance
	AvatarType EnumGameAvatarType
}

type AvatarSettings struct {
	Instance
	Loaded             bool
	RulesSchemaVersion int
	DiscardRequested   *RBXScriptSignal
	RefreshPluginState *RBXScriptSignal
}

type BackendReplicatedStorage struct {
	Instance
}

type BackendServerScriptService struct {
	Instance
}

type BackendServerStorage struct {
	Instance
}

type Backpack struct {
	Instance
}

type BackpackItem struct {
	Model
	TextureContent string
	TextureId      string
}

type BadgeService struct {
	Instance
	BadgeAwarded   *RBXScriptSignal
	OnBadgeAwarded *RBXScriptSignal
}

type BallSocketConstraint struct {
	Constraint
	EnableSkinning       bool
	LimitsEnabled        bool
	MaxFrictionTorque    float64
	MaxFrictionTorqueXml float64
	Radius               float64
	Restitution          float64
	TwistLimitsEnabled   bool
	TwistLowerAngle      float64
	TwistUpperAngle      float64
	UpperAngle           float64
}

type BanHistoryPages struct {
	Pages
}

type BaseCoreGuiConfiguration struct {
	Instance
	Enabled bool
}

type BaseImportData struct {
	Instance
	Id             string
	ImportName     string
	ShouldImport   bool
	StatusRemoved  *RBXScriptSignal
	StatusReported *RBXScriptSignal
}

type BasePart struct {
	PVInstance
	Anchored                  bool
	AssemblyAngularVelocity   Vector3
	AssemblyCenterOfMass      Vector3
	AssemblyLinearVelocity    Vector3
	AssemblyMass              float64
	AssemblyRootPart          *BasePart
	AudioCanCollide           bool
	BackParamA                float64
	BackParamB                float64
	BackSurface               EnumSurfaceType
	BackSurfaceInput          EnumInputType
	BottomParamA              float64
	BottomParamB              float64
	BottomSurface             EnumSurfaceType
	BottomSurfaceInput        EnumInputType
	BrickColor                BrickColor
	CFrame                    CFrame
	CanCollide                bool
	CanQuery                  bool
	CanTouch                  bool
	CastShadow                bool
	CenterOfMass              Vector3
	CollisionGroup            string
	CollisionGroupId          int
	CollisionGroupReplicate   string
	Color                     Color3
	Color3uint8               Color3uint8
	CurrentPhysicalProperties PhysicalProperties
	CustomPhysicalProperties  PhysicalProperties
	DraggingV1                bool
	Elasticity                float64
	EnableFluidForces         bool
	ExtentsCFrame             CFrame
	ExtentsSize               Vector3
	Friction                  float64
	FrontParamA               float64
	FrontParamB               float64
	FrontSurface              EnumSurfaceType
	FrontSurfaceInput         EnumInputType
	LeftParamA                float64
	LeftParamB                float64
	LeftSurface               EnumSurfaceType
	LeftSurfaceInput          EnumInputType
	LocalTransparencyModifier float64
	Locked                    bool
	Mass                      float64
	Massless                  bool
	Material                  EnumMaterial
	MaterialVariant           string
	MaterialVariantSerialized string
	NetworkIsSleeping         bool
	NetworkOwnerV3            SystemAddress
	NetworkOwnershipRule      EnumNetworkOwnership
	Orientation               Vector3
	PhysicsRepRootPart        *BasePart
	PhysicsRepRootRef         InstanceRef
	PivotOffset               CFrame
	Position                  Vector3
	ReceiveAge                float64
	Reflectance               float64
	ReplicationPV             ReplicationPV
	ResizeIncrement           int
	ResizeableFaces           Faces
	RightParamA               float64
	RightParamB               float64
	RightSurface              EnumSurfaceType
	RightSurfaceInput         EnumInputType
	RootPriority              int
	RotVelocity               Vector3
	Rotation                  Vector3
	Size                      Vector3
	SpecificGravity           float64
	TopParamA                 float64
	TopParamB                 float64
	TopSurface                EnumSurfaceType
	TopSurfaceInput           EnumInputType
	Transparency              float64
	Velocity                  Vector3
	LocalSimulationTouched    *RBXScriptSignal
	NetworkOwnerChanged       *RBXScriptSignal
	OutfitChanged             *RBXScriptSignal
	StoppedTouching           *RBXScriptSignal
	TouchEnded                *RBXScriptSignal
	Touched                   *RBXScriptSignal
}

type BasePlayerGui struct {
	Instance
}

type BaseRemoteEvent struct {
	Instance
}

type BaseScript struct {
	LuaSourceContainer
	Disabled     bool
	Enabled      bool
	LinkedSource string
	RunContext   EnumRunContext
}

type BaseWrap struct {
	Instance
	CageMeshContent          string
	CageMeshId               string
	CageOrigin               CFrame
	CageOriginWorld          CFrame
	HSRAssetId               string
	HSRContent               string
	HSRData                  SharedString
	HSRMeshIdData            SharedString
	ImportInProcess          bool
	ImportOrigin             CFrame
	ImportOriginWorld        CFrame
	TemporaryCageMeshContent string
	TemporaryCageMeshId      string
	VerticesModified         *RBXScriptSignal
}

type Beam struct {
	Instance
	Attachment0               *Attachment
	Attachment1               *Attachment
	Brightness                float64
	Color                     ColorSequence
	CurveSize0                float64
	CurveSize1                float64
	Enabled                   bool
	FaceCamera                bool
	LightEmission             float64
	LightInfluence            float64
	LocalTransparencyModifier float64
	Segments                  int
	Texture                   string
	TextureContent            string
	TextureLength             float64
	TextureMode               EnumTextureMode
	TextureSpeed              float64
	Transparency              NumberSequence
	Width0                    float64
	Width1                    float64
	ZOffset                   float64
}

type BevelMesh struct {
	DataModelMesh
	Bevel           float64
	Bevel_Roundness float64
	Bulge           float64
}

type BillboardGui struct {
	LayerCollector
	Active                  bool
	Adornee                 *Instance
	AlwaysOnTop             bool
	Brightness              float64
	ClipsDescendants        bool
	CurrentDistance         float64
	DistanceLowerLimit      float64
	DistanceStep            float64
	DistanceUpperLimit      float64
	ExtentsOffset           Vector3
	ExtentsOffsetWorldSpace Vector3
	LightInfluence          float64
	MaxDistance             float64
	PlayerToHideFrom        *Instance
	Size                    UDim2
	SizeOffset              Vector2
	StudsOffset             Vector3
	StudsOffsetWorldSpace   Vector3
}

type BinaryStringValue struct {
	ValueBase
	Value   string
	Changed *RBXScriptSignal
}

type BindableEvent struct {
	Instance
	Event *RBXScriptSignal
}

type BindableFunction struct {
	Instance
	OnInvoke func(arguments any) any
}

type BlockMesh struct {
	BevelMesh
}

type BloomEffect struct {
	PostEffect
	Intensity float64
	Size      float64
	Threshold float64
}

type BlurEffect struct {
	PostEffect
	Size float64
}

type BodyAngularVelocity struct {
	BodyMover
	AngularVelocity Vector3
	MaxTorque       Vector3
	P               float64
	Angularvelocity Vector3
}

type BodyColors struct {
	CharacterAppearance
	HeadColor      BrickColor
	HeadColor3     Color3
	LeftArmColor   BrickColor
	LeftArmColor3  Color3
	LeftLegColor   BrickColor
	LeftLegColor3  Color3
	RightArmColor  BrickColor
	RightArmColor3 Color3
	RightLegColor  BrickColor
	RightLegColor3 Color3
	TorsoColor     BrickColor
	TorsoColor3    Color3
}

type BodyForce struct {
	BodyMover
	Force Vector3
}

type BodyGyro struct {
	BodyMover
	CFrame    CFrame
	D         float64
	MaxTorque Vector3
	P         float64
	Cframe    CFrame
}

type BodyMover struct {
	Instance
}

type BodyPartDescription struct {
	Instance
	AssetId   int64
	BodyPart  EnumBodyPart
	Color     Color3
	HeadShape string
}

type BodyPosition struct {
	BodyMover
	D             float64
	MaxForce      Vector3
	P             float64
	Position      Vector3
	ReachedTarget *RBXScriptSignal
}

type BodyThrust struct {
	BodyMover
	Force    Vector3
	Location Vector3
}

type BodyVelocity struct {
	BodyMover
	MaxForce Vector3
	P        float64
	Velocity Vector3
}

type Bone struct {
	Attachment
	Transform              CFrame
	TransformedCFrame      CFrame
	TransformedWorldCFrame CFrame
}

type BoolValue struct {
	ValueBase
	Value   bool
	Changed *RBXScriptSignal
}

type BoxHandleAdornment struct {
	HandleAdornment
	DoubleSided bool
	Shading     EnumAdornShading
	Size        Vector3
}

type BranchService struct {
	Instance
	MergeIndex               string
	MergeProtocolVersion     int
	MergeSessionBlob         string
	BranchSaveCompleted      *RBXScriptSignal
	BranchSaveRequested      *RBXScriptSignal
	MergeCancelRequested     *RBXScriptSignal
	MergeCompleteRequested   *RBXScriptSignal
	MergeDetailsReplied      *RBXScriptSignal
	MergeDetailsRequested    *RBXScriptSignal
	MergeRequestCompleted    *RBXScriptSignal
	MergeResolutionRequested *RBXScriptSignal
	MergeSideCopyReplied     *RBXScriptSignal
	MergeSideCopyRequested   *RBXScriptSignal
	MergeStartRequested      *RBXScriptSignal
	MergeStateChanged        *RBXScriptSignal
	MergeStateCleared        *RBXScriptSignal
	MergeStatusChanged       *RBXScriptSignal
	MergeTraceReported       *RBXScriptSignal
}

type Breakpoint struct {
	Instance
	Condition         string
	ContinueExecution bool
	Enabled           bool
	Id                int
	Line              int
	LogMessage        string
	MetaBreakpointId  int
	RemoveOnHit       bool
	Script            string
	Valid             bool
	Verified          bool
}

type BrickColorValue struct {
	ValueBase
	Value   BrickColor
	Changed *RBXScriptSignal
}

type BrowserService struct {
	Instance
	AuthCookieCopiedToEngine  *RBXScriptSignal
	BrowserWindowClosed       *RBXScriptSignal
	BrowserWindowWillNavigate *RBXScriptSignal
	JavaScriptCallback        *RBXScriptSignal
}

type BubbleChatConfiguration struct {
	TextChatConfigurations
	AdorneeName            string
	BackgroundColor3       Color3
	BackgroundTransparency float64
	BubbleDuration         float64
	BubblesSpacing         float64
	Enabled                bool
	Font                   EnumFont
	FontFace               Font
	LocalPlayerStudsOffset Vector3
	MaxBubbles             float64
	MaxDistance            float64
	MinimizeDistance       float64
	TailVisible            bool
	TextColor3             Color3
	TextSize               int64
	VerticalStudsOffset    float64
}

type BubbleChatMessageProperties struct {
	TextChatMessageProperties
	BackgroundColor3       Color3
	BackgroundTransparency float64
	FontFace               Font
	TailVisible            bool
	TextColor3             Color3
	TextSize               int64
}

type BugReporterService struct {
	Instance
	BugReportRequested *RBXScriptSignal
}

type BuoyancySensor struct {
	SensorBase
	FullySubmerged  bool
	TouchingSurface bool
}

type CFrameValue struct {
	ValueBase
	Value   CFrame
	Changed *RBXScriptSignal
}

type CSGDictionaryService struct {
	FlyweightService
}

type CacheableContentProvider struct {
	Instance
}

type CallingService struct {
	Instance
	OnCallingRemoved     *RBXScriptSignal
	OnCallingStateChange *RBXScriptSignal
}

type CalloutService struct {
	Instance
}

type Camera struct {
	PVInstance
	CFrame                CFrame
	CameraSubject         *Instance
	CameraType            EnumCameraType
	CoordinateFrame       CFrame
	DiagonalFieldOfView   float64
	FieldOfView           float64
	FieldOfViewMode       EnumFieldOfViewMode
	Focus                 CFrame
	HeadLocked            bool
	HeadScale             float64
	MaxAxisFieldOfView    float64
	NearPlaneZ            float64
	OrthographicMode      EnumOrthographicMode
	OrthographicSize      float64
	ProjectionType        EnumProjectionType
	VRTiltAndRollEnabled  bool
	ViewStretch           float64
	ViewportSize          Vector2
	FirstPersonTransition *RBXScriptSignal
	InterpolationFinished *RBXScriptSignal
}

type CanvasGroup struct {
	GuiObject
	GroupColor3       Color3
	GroupTransparency float64
	ResolutionScale   float64
}

type Capture struct {
	Object
	CaptureTime      DateTime
	CaptureType      EnumCaptureType
	FilePathString   string
	LocalId          string
	SourcePlaceId    int64
	SourceUniverseId int64
}

type CaptureService struct {
	Instance
	CaptureBegan                        *RBXScriptSignal
	CaptureEnded                        *RBXScriptSignal
	CaptureObjectSavedInternal          *RBXScriptSignal
	CaptureSaved                        *RBXScriptSignal
	CaptureSavedInternal                *RBXScriptSignal
	OnCaptureAndMetadataSignatureResult *RBXScriptSignal
	OpenCapturePermissionsPrompt        *RBXScriptSignal
	OpenSaveCapturesPrompt              *RBXScriptSignal
	OpenShareCapturePrompt              *RBXScriptSignal
	RequestCaptureAndMetadataSignature  *RBXScriptSignal
	UserCaptureSaved                    *RBXScriptSignal
	UserVideoCaptureFailed              *RBXScriptSignal
	UserVideoCaptureStartFailed         *RBXScriptSignal
	VideoCaptureInProgress              *RBXScriptSignal
}

type CapturesPages struct {
	Pages
}

type CapturesViewConfiguration struct {
	BaseCoreGuiConfiguration
	Open bool
}

type CatalogPages struct {
	Pages
}

type ChangeHistoryService struct {
	Instance
	OnRecordingFinished *RBXScriptSignal
	OnRecordingStarted  *RBXScriptSignal
	OnRedo              *RBXScriptSignal
	OnUndo              *RBXScriptSignal
}

type ChangeHistoryStreamingService struct {
	Instance
	SendCreateInstanceFromStudio   *RBXScriptSignal
	SendDeleteInstanceFromStudio   *RBXScriptSignal
	SendReparentInstanceFromStudio *RBXScriptSignal
	SendTerrainChangeFromStudio    *RBXScriptSignal
}

type ChannelSelectorSoundEffect struct {
	CustomSoundEffect
	Channel int
}

type ChannelTabsConfiguration struct {
	TextChatConfigurations
	AbsolutePosition       Vector2
	AbsoluteSize           Vector2
	BackgroundColor3       Color3
	BackgroundTransparency float64
	Enabled                bool
	FontFace               Font
	HoverBackgroundColor3  Color3
	SelectedTabTextColor3  Color3
	TextColor3             Color3
	TextSize               int64
	TextStrokeColor3       Color3
	TextStrokeTransparency float64
}

type CharacterAppearance struct {
	Instance
}

type CharacterMesh struct {
	CharacterAppearance
	BaseTextureContent    string
	BaseTextureId         int64
	BodyPart              EnumBodyPart
	MeshContent           string
	MeshId                int64
	OverlayTextureContent string
	OverlayTextureId      int64
}

type Chat struct {
	Instance
	BubbleChatEnabled                               bool
	IsAutoMigrated                                  bool
	LoadDefaultChat                                 bool
	ModerationMode                                  string
	BubbleChatSettingsChanged                       *RBXScriptSignal
	Chatted                                         *RBXScriptSignal
	ClientToServerFilterMessageSignalV2             *RBXScriptSignal
	ClientToServerReportUnfilteredSignal            *RBXScriptSignal
	ModerationModeEnabledChanged                    *RBXScriptSignal
	PlayerChatAvailabilityStatusChanged             *RBXScriptSignal
	ReconcileCommunicationAccessCompleted           *RBXScriptSignal
	ReconcileCommunicationAccessSignal              *RBXScriptSignal
	ServerToClientUnderOver13FilteredResponseSignal *RBXScriptSignal
	TimeoutChatAttempt                              *RBXScriptSignal
}

type ChatInputBarConfiguration struct {
	TextChatConfigurations
	AbsolutePosition       Vector2
	AbsolutePositionWrite  Vector2
	AbsoluteSize           Vector2
	AbsoluteSizeWrite      Vector2
	AutocompleteEnabled    bool
	BackgroundColor3       Color3
	BackgroundTransparency float64
	Enabled                bool
	FontFace               Font
	IsFocused              bool
	IsFocusedWrite         bool
	KeyboardKeyCode        EnumKeyCode
	PlaceholderColor3      Color3
	TargetTextChannel      *TextChannel
	TextBox                *TextBox
	TextColor3             Color3
	TextSize               int64
	TextStrokeColor3       Color3
	TextStrokeTransparency float64
}

type ChatWindowConfiguration struct {
	TextChatConfigurations
	AbsolutePosition       Vector2
	AbsolutePositionWrite  Vector2
	AbsoluteSize           Vector2
	AbsoluteSizeWrite      Vector2
	BackgroundColor3       Color3
	BackgroundTransparency float64
	Enabled                bool
	FontFace               Font
	HeightScale            float64
	HorizontalAlignment    EnumHorizontalAlignment
	TextChannelDisplayMode EnumTextChannelDisplayMode
	TextColor3             Color3
	TextSize               int64
	TextStrokeColor3       Color3
	TextStrokeTransparency float64
	VerticalAlignment      EnumVerticalAlignment
	WidthScale             float64
}

type ChatWindowMessageProperties struct {
	TextChatMessageProperties
	FontFace               Font
	PrefixTextProperties   *ChatWindowMessageProperties
	TextColor3             Color3
	TextSize               int
	TextStrokeColor3       Color3
	TextStrokeTransparency float64
}

type ChorusSoundEffect struct {
	SoundEffect
	Depth float64
	Mix   float64
	Rate  float64
}

type ClickDetector struct {
	Instance
	CursorIcon            string
	CursorIconContent     string
	MaxActivationDistance float64
	MouseActionReplicated *RBXScriptSignal
	MouseClick            *RBXScriptSignal
	MouseHoverEnter       *RBXScriptSignal
	MouseHoverLeave       *RBXScriptSignal
	RightMouseClick       *RBXScriptSignal
}

type ClientReplicator struct {
	NetworkReplicator
	RCCProfilerDataComplete *RBXScriptSignal
	StatsReceived           *RBXScriptSignal
}

type ClientStorageService struct {
	Instance
}

type ClimbController struct {
	ControllerBase
	AccelerationTime float64
	BalanceMaxTorque float64
	BalanceSpeed     float64
	MoveMaxForce     float64
}

type Clothing struct {
	CharacterAppearance
	Color3         Color3
	Outfit1        string
	Outfit1Content string
	Outfit2        string
	Outfit2Content string
}

type CloudCRUDService struct {
	Instance
}

type CloudClientService struct {
	Instance
	IsCloudClient              bool
	IsRobloxRealityEnvironment bool
	RobloxRealityFilterEnabled bool
	SessionTimeLimit           float64
	ReservationExpired         *RBXScriptSignal
}

type CloudExecutionService struct {
	Instance
}

type CloudLocalizationTable struct {
	LocalizationTable
}

type Clouds struct {
	Instance
	Color   Color3
	Cover   float64
	Density float64
	Enabled bool
}

type ClusterPacketCache struct {
	Instance
}

type Collaborator struct {
	Instance
	CFrame              CFrame
	CollaboratorColor   int
	CollaboratorColor3  Color3
	CurDocGUID          string
	CurScriptLineNumber int
	IsIdle              bool
	Status              EnumCollaboratorStatus
	UserId              int64
	Username            string
}

type CollaboratorsService struct {
	Instance
	CollaboratorIdleUpdate                  *RBXScriptSignal
	CollaboratorInstanceCreatedSignal       *RBXScriptSignal
	CollaboratorInstanceDestroyedSignal     *RBXScriptSignal
	CollaboratorStatusUpdateRequestedSignal *RBXScriptSignal
	CollaboratorStatusUpdatedSignal         *RBXScriptSignal
	MultiGetCanCollaborateRetrieved         *RBXScriptSignal
	ServerMultiGetCanCollaborateRequested   *RBXScriptSignal
	ToggleSelectionHighlightsSignal         *RBXScriptSignal
}

type CollectionService struct {
	Instance
	ItemAdded   *RBXScriptSignal
	ItemRemoved *RBXScriptSignal
	TagAdded    *RBXScriptSignal
	TagRemoved  *RBXScriptSignal
}

type Color3Value struct {
	ValueBase
	Value   Color3
	Changed *RBXScriptSignal
}

type ColorCorrectionEffect struct {
	PostEffect
	Brightness        float64
	ColorLutContent   string
	ColorLutIntensity float64
	Contrast          float64
	Saturation        float64
	TintColor         Color3
}

type ColorGradingEffect struct {
	PostEffect
	TonemapperPreset EnumTonemapperPreset
}

type CommerceService struct {
	Instance
	BenefitStatusReceived                  *RBXScriptSignal
	FetchReceipt                           *RBXScriptSignal
	InExperienceBrowserRequested           *RBXScriptSignal
	PromptCommerceProductPurchaseFinished  *RBXScriptSignal
	PromptCommerceProductPurchaseRequested *RBXScriptSignal
	PurchaseBrowserClosed                  *RBXScriptSignal
}

type CompositeValueCurve struct {
	Instance
	CurveType EnumCompositeValueCurveType
}

type CompressorSoundEffect struct {
	SoundEffect
	Attack     float64
	GainMakeup float64
	Ratio      float64
	Release    float64
	SideChain  *Instance
	Threshold  float64
}

type ComputeFunctionEditingService struct {
	Instance
}

type ComputeFunctionService struct {
	Instance
	ComputeFunctionAdded   *RBXScriptSignal
	ComputeFunctionChanged *RBXScriptSignal
	ComputeFunctionRemoved *RBXScriptSignal
	FileMoved              *RBXScriptSignal
	FileRemoved            *RBXScriptSignal
}

type ConeHandleAdornment struct {
	HandleAdornment
	DoubleSided bool
	Height      float64
	Hollow      bool
	Radius      float64
	Shading     EnumAdornShading
}

type ConfigService struct {
	Instance
}

type ConfigSnapshot struct {
	Object
	Error           EnumConfigSnapshotErrorState
	Outdated        bool
	UpdateAvailable *RBXScriptSignal
}

type Configuration struct {
	Instance
}

type ConfigureServerService struct {
	Instance
}

type ConnectivityService struct {
	Instance
	NetworkStatus EnumNetworkStatus
}

type Constraint struct {
	Instance
	Active      bool
	Attachment0 *Attachment
	Attachment1 *Attachment
	Color       BrickColor
	Enabled     bool
	Visible     bool
}

type ContentProvider struct {
	Instance
	BaseUrl          string
	RequestQueueSize int
	AssetFetchFailed *RBXScriptSignal
}

type ContextActionService struct {
	Instance
	BoundActionAdded             *RBXScriptSignal
	BoundActionChanged           *RBXScriptSignal
	BoundActionRemoved           *RBXScriptSignal
	GetActionButtonEvent         *RBXScriptSignal
	InputContextsChanged         *RBXScriptSignal
	LocalToolEquipped            *RBXScriptSignal
	LocalToolUnequipped          *RBXScriptSignal
	OpenInputActionManagerSignal *RBXScriptSignal
}

type ControlState struct {
	Instance
	Owner          *Player
	StateSchema    string
	OnStateChanged *RBXScriptSignal
}

type Controller struct {
	Instance
	ButtonChanged *RBXScriptSignal
}

type ControllerBase struct {
	Instance
	Active                 bool
	BalanceRigidityEnabled bool
	MoveSpeedFactor        float64
}

type ControllerManager struct {
	Instance
	ActiveController *ControllerBase
	BaseMoveSpeed    float64
	BaseTurnSpeed    float64
	ClimbSensor      *ControllerSensor
	FacingDirection  Vector3
	GroundSensor     *ControllerSensor
	MovingDirection  Vector3
	RootPart         *BasePart
	UpDirection      Vector3
}

type ControllerPartSensor struct {
	ControllerSensor
	HitFrame           CFrame
	HitNormal          Vector3
	LadderSearchHeight float64
	LadderSearchOffset float64
	SearchDistance     float64
	SensedMaterial     EnumMaterial
	SensedPart         *BasePart
	SensorMode         EnumSensorMode
}

type ControllerSensor struct {
	SensorBase
}

type ControllerService struct {
	Instance
}

type CookiesService struct {
	Instance
}

type CoreGui struct {
	BasePlayerGui
	SelectionImageObject    *GuiObject
	Version                 int
	UserGuiRenderingChanged *RBXScriptSignal
}

type CoreGuiConfiguration struct {
	Instance
	CapturesViewConfiguration *CapturesViewConfiguration
	PlayerListConfiguration   *PlayerListConfiguration
	SelfViewConfiguration     *SelfViewConfiguration
}

type CorePackages struct {
	Instance
}

type CoreScript struct {
	BaseScript
}

type CoreScriptDebuggingManagerHelper struct {
	Instance
}

type CoreScriptSyncService struct {
	Instance
}

type CornerWedgePart struct {
	BasePart
}

type CreationDBService struct {
	Instance
}

type CreatorStoreService struct {
	Instance
}

type CrossDMCommandService struct {
	Instance
	PlaceSessionClosed *RBXScriptSignal
	PlaceSessionOpened *RBXScriptSignal
}

type CrossDMScriptChangeListener struct {
	Instance
	GuidLineContentsChanged *RBXScriptSignal
	GuidNameChanged         *RBXScriptSignal
}

type CurveAnimation struct {
	AnimationClip
}

type CustomEvent struct {
	Instance
	PersistedCurrentValue float64
	ReceiverConnected     *RBXScriptSignal
	ReceiverDisconnected  *RBXScriptSignal
}

type CustomEventReceiver struct {
	Instance
	Source             *Instance
	EventConnected     *RBXScriptSignal
	EventDisconnected  *RBXScriptSignal
	SourceValueChanged *RBXScriptSignal
}

type CustomFaceControls struct {
	FaceControls
	CustomControlNames string
}

type CustomLog struct {
	Instance
}

type CustomSoundEffect struct {
	SoundEffect
}

type CylinderHandleAdornment struct {
	HandleAdornment
	Angle       float64
	DoubleSided bool
	Height      float64
	InnerRadius float64
	Radius      float64
	Shading     EnumAdornShading
}

type CylinderMesh struct {
	BevelMesh
}

type CylindricalConstraint struct {
	SlidingBallConstraint
	AngularActuatorType                    EnumActuatorType
	AngularLimitsEnabled                   bool
	AngularResponsiveness                  float64
	AngularRestitution                     float64
	AngularSpeed                           float64
	AngularVelocity                        float64
	CurrentAngle                           float64
	InclinationAngle                       float64
	LowerAngle                             float64
	MotorMaxAngularAcceleration            float64
	MotorMaxTorque                         float64
	RotationAxisVisible                    bool
	ServoMaxTorque                         float64
	SoftlockAngularServoUponReachingTarget bool
	TargetAngle                            float64
	UpperAngle                             float64
	WorldRotationAxis                      Vector3
}

type DataModel struct {
	ServiceProvider
	CreatorId                    int64
	CreatorType                  EnumCreatorType
	Environment                  string
	ForceR15                     bool
	GameId                       int64
	GearGenreSetting             EnumGearGenreSetting
	Genre                        EnumGenre
	IsPioneerBuild               bool
	IsSFFlagsLoaded              bool
	JobId                        string
	MatchmakingType              EnumMatchmakingType
	PioneerSource                EnumPioneerSource
	PlaceId                      int64
	PlaceVersion                 int
	PrivateServerId              string
	PrivateServerOwnerId         int64
	ServerRegion                 string
	VIPServerId                  string
	VIPServerOwnerId             int64
	GameAvatarType               EnumGameAvatarType
	R15CollisionType             EnumR15CollisionType
	RunService                   *RunService
	Lighting                     *Instance
	Workspace                    *Workspace
	AllowedGearTypeChanged       *RBXScriptSignal
	ClientMemoryPressureChanged  *RBXScriptSignal
	GraphicsQualityChangeRequest *RBXScriptSignal
	ItemChanged                  *RBXScriptSignal
	Loaded                       *RBXScriptSignal
	ScreenshotReady              *RBXScriptSignal
	ScreenshotSavedToAlbum       *RBXScriptSignal
	ServerLifecycleChanged       *RBXScriptSignal
	ServerLowMemoryWarning       *RBXScriptSignal
	ServerRestartScheduled       *RBXScriptSignal
	UniverseMetadataLoaded       *RBXScriptSignal
	OnClose                      func() any
}

type DataModelChangeLogService struct {
	Instance
}

type DataModelDiff struct {
	Object
}

type DataModelMesh struct {
	Instance
	Offset      Vector3
	Scale       Vector3
	VertexColor Vector3
}

type DataModelSession struct {
	Instance
	CurrentDataModelType              EnumStudioDataModelType
	SessionId                         string
	CurrentDataModelTypeAboutToChange *RBXScriptSignal
	CurrentDataModelTypeChanged       *RBXScriptSignal
}

type DataStore struct {
	GlobalDataStore
}

type DataStoreGetOptions struct {
	Instance
	UseCache bool
}

type DataStoreIncrementOptions struct {
	Instance
}

type DataStoreInfo struct {
	Instance
	CreatedTime   int64
	DataStoreName string
	UpdatedTime   int64
}

type DataStoreKey struct {
	Instance
	KeyName string
}

type DataStoreKeyInfo struct {
	Instance
	CreatedTime int64
	UpdatedTime int64
	Version     string
}

type DataStoreKeyPages struct {
	Pages
	Cursor string
}

type DataStoreListingPages struct {
	Pages
	Cursor string
}

type DataStoreObjectVersionInfo struct {
	Instance
	CreatedTime int64
	IsDeleted   bool
	Version     string
}

type DataStoreOptions struct {
	Instance
	AllScopes bool
}

type DataStorePages struct {
	Pages
}

type DataStoreService struct {
	Instance
	AutomaticRetry     bool
	LegacyNamingScheme bool
}

type DataStoreSetOptions struct {
	Instance
}

type DataStoreVersionPages struct {
	Pages
}

type Debris struct {
	Instance
	MaxItems int
}

type DebugSettings struct {
	Instance
	DataModel                   int
	InstanceCount               int
	IsScriptStackTracingEnabled bool
	JobCount                    int
	PlayerCount                 int
	ReportSoundWarnings         bool
	RobloxVersion               string
	TickCountPreciseOverride    EnumTickCountSampleMethod
}

type DebuggablePluginWatcher struct {
	Instance
}

type DebuggerBreakpoint struct {
	Instance
	Condition                    string
	ContinueExecution            bool
	IsEnabled                    bool
	Line                         int
	LogExpression                string
	IsContextDependentBreakpoint bool
}

type DebuggerConnection struct {
	Instance
	ErrorMessage      string
	HasError          bool
	Id                int
	IsPaused          bool
	BreakpointAdded   *RBXScriptSignal
	BreakpointChanged *RBXScriptSignal
	BreakpointRemoved *RBXScriptSignal
	Paused            *RBXScriptSignal
	Resumed           *RBXScriptSignal
}

type DebuggerConnectionManager struct {
	Instance
	Timeout           float64
	ConnectionEnded   *RBXScriptSignal
	ConnectionStarted *RBXScriptSignal
	FocusChanged      *RBXScriptSignal
}

type DebuggerLuaResponse struct {
	Instance
	IsError   bool
	IsSuccess bool
	Message   string
	RequestId int
	Status    EnumDebuggerStatus
}

type DebuggerManager struct {
	Instance
	DebuggingEnabled bool
	DebuggerAdded    *RBXScriptSignal
	DebuggerRemoved  *RBXScriptSignal
}

type DebuggerUIService struct {
	Instance
	ExpressionAdded    *RBXScriptSignal
	ExpressionsCleared *RBXScriptSignal
}

type DebuggerVariable struct {
	Instance
	Name           string
	Populated      bool
	Type           string
	Value          string
	VariableId     int
	VariablesCount int
}

type DebuggerWatch struct {
	Instance
	Expression string
}

type Decal struct {
	FaceInstance
	AutoLocalize              bool
	Color3                    Color3
	ColorMap                  string
	ColorMapContent           string
	EmissiveMaskContent       string
	EmissiveStrength          float64
	EmissiveTint              Color3
	LocalTransparencyModifier float64
	LocalizedTextureContent   string
	MetalnessMap              string
	MetalnessMapContent       string
	NormalMap                 string
	NormalMapContent          string
	ResampleMode              EnumResamplerMode
	Rotation                  float64
	RoughnessMap              string
	RoughnessMapContent       string
	Shiny                     float64
	Specular                  float64
	Texture                   string
	TextureContent            string
	TexturePack               string
	TexturePackContent        string
	TexturePackMetadata       string
	Transparency              float64
	UVOffset                  Vector2
	UVScale                   Vector2
	ZIndex                    int
}

type DeferredAssetManagerService struct {
	Instance
	JoiningPlaceId                int64
	JoiningUniverseId             int64
	PregameLoadingScreenOnly      bool
	PrefetchDownloadStatusChanged *RBXScriptSignal
}

type DepthOfFieldEffect struct {
	PostEffect
	FarIntensity  float64
	FocusDistance float64
	InFocusRadius float64
	NearIntensity float64
}

type DesignFoundationsService struct {
	Instance
}

type DeviceDisplayService struct {
	Instance
}

type DeviceIdService struct {
	Instance
}

type Dialog struct {
	Instance
	BehaviorType         EnumDialogBehaviorType
	ConversationDistance float64
	GoodbyeChoiceActive  bool
	GoodbyeDialog        string
	InUse                bool
	InitialPrompt        string
	Purpose              EnumDialogPurpose
	Tone                 EnumDialogTone
	TriggerDistance      float64
	TriggerOffset        Vector3
	DialogChoiceSelected *RBXScriptSignal
}

type DialogChoice struct {
	Instance
	GoodbyeChoiceActive bool
	GoodbyeDialog       string
	ResponseDialog      string
	UserDialog          string
}

type DigitsRigDescription struct {
	Instance
	Index1                 *Instance
	Index1TposeAdjustment  CFrame
	Index2                 *Instance
	Index2TposeAdjustment  CFrame
	Index3                 *Instance
	Index3TposeAdjustment  CFrame
	IndexRange             Vector3
	IndexSize              float64
	Middle1                *Instance
	Middle1TposeAdjustment CFrame
	Middle2                *Instance
	Middle2TposeAdjustment CFrame
	Middle3                *Instance
	Middle3TposeAdjustment CFrame
	MiddleRange            Vector3
	MiddleSize             float64
	Pinky1                 *Instance
	Pinky1TposeAdjustment  CFrame
	Pinky2                 *Instance
	Pinky2TposeAdjustment  CFrame
	Pinky3                 *Instance
	Pinky3TposeAdjustment  CFrame
	PinkyRange             Vector3
	PinkySize              float64
	Ring1                  *Instance
	Ring1TposeAdjustment   CFrame
	Ring2                  *Instance
	Ring2TposeAdjustment   CFrame
	Ring3                  *Instance
	Ring3TposeAdjustment   CFrame
	RingRange              Vector3
	RingSize               float64
	Side                   EnumDigitsRigDescriptionSide
	Thumb1                 *Instance
	Thumb1TposeAdjustment  CFrame
	Thumb2                 *Instance
	Thumb2TposeAdjustment  CFrame
	Thumb3                 *Instance
	Thumb3TposeAdjustment  CFrame
	ThumbRange             Vector3
	ThumbSize              float64
}

type DisplayWakeLock struct {
	Instance
}

type DistortionSoundEffect struct {
	SoundEffect
	Level float64
}

type DockWidgetPluginGui struct {
	PluginGui
	HostWidgetWasRestored bool
}

type DoubleConstrainedValue struct {
	ValueBase
	ConstrainedValue float64
	MaxValue         float64
	MinValue         float64
	Value            float64
	Changed          *RBXScriptSignal
}

type DraftsService struct {
	Instance
	CommitStatusChanged *RBXScriptSignal
	DraftAdded          *RBXScriptSignal
	DraftRemoved        *RBXScriptSignal
	DraftStatusChanged  *RBXScriptSignal
	EditorsListChanged  *RBXScriptSignal
	UpdateStatusChanged *RBXScriptSignal
}

type DragDetector struct {
	ClickDetector
	ActivatedCursorIcon          string
	ActivatedCursorIconContent   string
	ApplyAtCenterOfMass          bool
	Axis                         Vector3
	DragFrame                    CFrame
	DragStyle                    EnumDragDetectorDragStyle
	Enabled                      bool
	GamepadModeSwitchKeyCode     EnumKeyCode
	KeyboardModeSwitchKeyCode    EnumKeyCode
	MaxDragAngle                 float64
	MaxDragTranslation           Vector3
	MaxForce                     float64
	MaxTorque                    float64
	MinDragAngle                 float64
	MinDragTranslation           Vector3
	Orientation                  Vector3
	PermissionPolicy             EnumDragDetectorPermissionPolicy
	PhysicalDragClickedPart      *Instance
	PhysicalDragHitPoint         Vector3
	PhysicalDragIsInVR           bool
	PhysicalDragTargetFrame      CFrame
	ReferenceInstance            *Instance
	ResponseStyle                EnumDragDetectorResponseStyle
	Responsiveness               float64
	RunLocally                   bool
	SecondaryAxis                Vector3
	TrackballRadialPullFactor    float64
	TrackballRollFactor          float64
	VRSwitchKeyCode              EnumKeyCode
	WorldAxis                    Vector3
	WorldSecondaryAxis           Vector3
	DragContinue                 *RBXScriptSignal
	DragContinueReplicate        *RBXScriptSignal
	DragEnd                      *RBXScriptSignal
	DragEndReplicate             *RBXScriptSignal
	DragStart                    *RBXScriptSignal
	DragStartReplicate           *RBXScriptSignal
	RestartPhysicalDragReplicate *RBXScriptSignal
}

type Dragger struct {
	Instance
}

type DraggerService struct {
	Instance
	AlignDraggedObjects    bool
	AngleSnapEnabled       bool
	AngleSnapIncrement     float64
	AnimateHover           bool
	CollisionsEnabled      bool
	DraggerCoordinateSpace EnumDraggerCoordinateSpace
	DraggerMovementMode    EnumDraggerMovementMode
	GeometrySnapColor      Color3
	HoverAnimateFrequency  float64
	HoverLineThickness     int
	HoverThickness         float64
	JointsEnabled          bool
	LinearSnapEnabled      bool
	LinearSnapIncrement    float64
	PartSnapEnabled        bool
	PivotSnapToGeometry    bool
	ShowHover              bool
	ShowPivotIndicator     bool
	UseBoundingBoxes       bool
}

type DynamicRotate struct {
	JointInstance
	BaseAngle float64
}

type EchoSoundEffect struct {
	SoundEffect
	Delay    float64
	DryLevel float64
	Feedback float64
	WetLevel float64
}

type EditableImage struct {
	Object
	ImageData        string
	ImageHolder      NetAssetRef
	IsReplicatedCopy bool
	Size             Vector2
}

type EditableMesh struct {
	Object
	EditableMeshDataHolder NetAssetRef
	FixedSize              bool
	IsReplicatedCopy       bool
	MeshData               SharedString
}

type EditableService struct {
	Instance
	EditableStatus EnumEditableStatus
}

type EditorSourceService struct {
	Instance
}

type EncodingService struct {
	Instance
}

type EqualizerSoundEffect struct {
	SoundEffect
	HighGain float64
	LowGain  float64
	MidGain  float64
}

type EulerRotationCurve struct {
	Instance
	RotationOrder EnumRotationOrder
}

type EventIngestService struct {
	Instance
}

type ExampleV2Service struct {
	Instance
	OnPolo *RBXScriptSignal
}

type ExecutedRemoteCommand struct {
	Object
	ReceivedUpdate *RBXScriptSignal
}

type ExperienceAuthService struct {
	Instance
	OpenAuthPrompt   *RBXScriptSignal
	ScopeCheckResult *RBXScriptSignal
}

type ExperienceInviteOptions struct {
	Instance
	InviteMessageId string
	InviteUser      int64
	LaunchData      string
	PromptMessage   string
}

type ExperienceNotificationService struct {
	Instance
	OptInPromptClosed    *RBXScriptSignal
	PromptOptInRequested *RBXScriptSignal
}

type ExperienceService struct {
	Instance
	OnCrossExperienceStarted *RBXScriptSignal
	OnCrossExperienceStopped *RBXScriptSignal
	OnNewJoinAttempt         *RBXScriptSignal
	PlaceJoinStateChanged    *RBXScriptSignal
	QueuePositionChanged     *RBXScriptSignal
}

type ExperienceStateCaptureService struct {
	Instance
	AnimatedImageLabelSelectionEnabled bool
	HiddenSelectionEnabled             bool
	IsInBackground                     bool
	IsInCaptureMode                    bool
	SelectionMode                      EnumExperienceStateCaptureSelectionMode
	ItemSelectedInCaptureMode          *RBXScriptSignal
}

type ExperienceStateRecordingService struct {
	Instance
	IsServerDataModelRecorderActive bool
	PlaybackStatusUpdated           *RBXScriptSignal
	ScreenContextReplaying          *RBXScriptSignal
}

type ExplorerFilter struct {
	Instance
}

type ExplorerFilterAutocompleter struct {
	Instance
	ReplaceRange           Vector2
	RequiresOutsideContext bool
}

type ExplorerServiceVisibilityService struct {
	Instance
}

type Explosion struct {
	Instance
	BlastPressure             float64
	BlastRadius               float64
	DestroyJointRadiusPercent float64
	ExplosionType             EnumExplosionType
	LocalTransparencyModifier float64
	Position                  Vector3
	TimeScale                 float64
	Visible                   bool
	Hit                       *RBXScriptSignal
}

type ExternalIdentityService struct {
	Instance
}

type FaceAnimatorService struct {
	Instance
	AudioAnimationEnabled  bool
	FaceTrackingStatusEnum EnumTrackerFaceTrackingStatus
	FlipHeadOrientation    bool
	VideoAnimationEnabled  bool
	TrackerError           *RBXScriptSignal
	TrackerPrompt          *RBXScriptSignal
}

type FaceControls struct {
	Instance
	ChinRaiser                  float64
	ChinRaiserUpperLip          float64
	Corrugator                  float64
	EyesLookDown                float64
	EyesLookLeft                float64
	EyesLookRight               float64
	EyesLookUp                  float64
	FlatPucker                  float64
	Funneler                    float64
	InternalOverrideFACSData    string
	JawDrop                     float64
	JawLeft                     float64
	JawRight                    float64
	LeftBrowLowerer             float64
	LeftCheekPuff               float64
	LeftCheekRaiser             float64
	LeftDimpler                 float64
	LeftEyeClosed               float64
	LeftEyeUpperLidRaiser       float64
	LeftInnerBrowRaiser         float64
	LeftLipCornerDown           float64
	LeftLipCornerPuller         float64
	LeftLipStretcher            float64
	LeftLowerLipDepressor       float64
	LeftNoseWrinkler            float64
	LeftOuterBrowRaiser         float64
	LeftUpperLipRaiser          float64
	LipPresser                  float64
	LipsTogether                float64
	LowerLipSuck                float64
	MouthLeft                   float64
	MouthRight                  float64
	Pucker                      float64
	RightBrowLowerer            float64
	RightCheekPuff              float64
	RightCheekRaiser            float64
	RightDimpler                float64
	RightEyeClosed              float64
	RightEyeUpperLidRaiser      float64
	RightInnerBrowRaiser        float64
	RightLipCornerDown          float64
	RightLipCornerPuller        float64
	RightLipStretcher           float64
	RightLowerLipDepressor      float64
	RightNoseWrinkler           float64
	RightOuterBrowRaiser        float64
	RightUpperLipRaiser         float64
	TongueDown                  float64
	TongueOut                   float64
	TongueUp                    float64
	UpperLipSuck                float64
	InternalFacsOverrideChanged *RBXScriptSignal
}

type FaceInstance struct {
	Instance
	Face EnumNormalId
}

type FacialAgeEstimationService struct {
	Instance
}

type FacialAnimationRecordingService struct {
	Instance
	BiometricDataConsent bool
}

type FacialAnimationStreamingServiceStats struct {
	Instance
}

type FacialAnimationStreamingServiceV2 struct {
	Instance
	ServiceState int
}

type FacialAnimationStreamingSubsessionStats struct {
	Instance
}

type FacsImportData struct {
	BaseImportData
}

type Feature struct {
	Instance
	FaceId    EnumNormalId
	InOut     EnumInOut
	LeftRight EnumLeftRight
	TopBottom EnumTopBottom
}

type FeatureMatchingService struct {
	Instance
}

type FeatureMatchingSession struct {
	Object
}

type FeatureMatchingTable struct {
	Instance
	Data       SharedString
	SchemaName string
}

type FeatureRestrictionManager struct {
	Instance
	FeatureTimeoutAttempt            *RBXScriptSignal
	FeatureTimeoutRestored           *RBXScriptSignal
	RefreshFeatureRestrictions       *RBXScriptSignal
	ShowFeatureInterventionDetails   *RBXScriptSignal
	ShowFeatureInterventionDetailsV2 *RBXScriptSignal
	TimeoutChatAttempt               *RBXScriptSignal
	UpdateClientFeatureTimeout       *RBXScriptSignal
}

type FeatureSearchParams struct {
	Object
	AnchorCostScale         float64
	AnchorIgnoresTagFilters bool
	AnchorRow               int
	MaxDistance             float64
	MaxResults              int
	NormalizationKey        int64
	ReturnChannelCosts      bool
	SelectionMode           EnumFeatureSelectionMode
	SelectionSeed           int64
	SelectionTemperature    float64
}

type File struct {
	Instance
	Size int64
}

type FileManagerService struct {
	Instance
}

type FileMesh struct {
	DataModelMesh
	MeshContent    string
	MeshId         string
	TextureContent string
	TextureId      string
}

type FilePickerService struct {
	Instance
}

type FileSyncReplicationService struct {
	Instance
	BroadcastPlayerSyncState *RBXScriptSignal
	UpdateSyncInstances      *RBXScriptSignal
}

type Fire struct {
	Instance
	Color                     Color3
	Enabled                   bool
	Heat                      float64
	LocalTransparencyModifier float64
	SecondaryColor            Color3
	Size                      float64
	TimeScale                 float64
	Heat_xml                  float64
	Size_xml                  float64
}

type Flag struct {
	Tool
	TeamColor BrickColor
}

type FlagStand struct {
	Part
	TeamColor    BrickColor
	FlagCaptured *RBXScriptSignal
}

type FlagStandService struct {
	Instance
}

type FlangeSoundEffect struct {
	SoundEffect
	Depth float64
	Mix   float64
	Rate  float64
}

type FloatCurve struct {
	Instance
	Length         int
	ValuesAndTimes string
}

type FloorWire struct {
	GuiBase3d
	CycleOffset          float64
	From                 *BasePart
	StudsBetweenTextures float64
	Texture              string
	TextureSize          Vector2
	To                   *BasePart
	Velocity             float64
	WireRadius           float64
}

type FluidForceSensor struct {
	SensorBase
	BuoyancyForce    Vector3
	BuoyancyTorque   Vector3
	CenterOfPressure Vector3
	Force            Vector3
	Torque           Vector3
}

type FlyweightService struct {
	Instance
}

type Folder struct {
	Instance
	ExplorerIconContent         string
	IconTint                    Color3
	ReplicatedGuiInsertionOrder int
}

type FollowRotationBoneBehavior struct {
	Instance
	CounterRotate bool
	Driver        *Instance
	Weight        float64
}

type FollowTwistBoneBehavior struct {
	Instance
	Axis          EnumAxis
	AxisMode      EnumFollowTwistBoneAxisMode
	CounterRotate bool
	Driver        *Instance
	EndBone       *Instance
	StartBone     *Instance
	Weight        float64
}

type ForceField struct {
	Instance
	Visible bool
}

type FormFactorPart struct {
	BasePart
	FormFactor    EnumFormFactor
	FormFactorRaw EnumFormFactor
}

type Frame struct {
	GuiObject
	Style EnumFrameStyle
}

type FriendPages struct {
	Pages
}

type FriendService struct {
	Instance
	FriendsUpdated                *RBXScriptSignal
	RemoteFriendEventSignal       *RBXScriptSignal
	RemoteFriendStatusBatchSignal *RBXScriptSignal
	RemoteFriendStatusSignal      *RBXScriptSignal
}

type FriendsCallingInstance struct {
	Instance
	CallId          string
	ConversationId  string
	EndReason       EnumFriendsCallingEndReason
	InitiatorUserId int64
	IsDeafened      bool
	Phase           EnumFriendsCallingPhase
	Volume          float64
}

type FriendsCallingParticipant struct {
	Instance
	Error        EnumFriendsCallingParticipantErrors
	IsLocalMuted bool
	IsSpeaking   bool
	LeaveReason  EnumFriendsCallingParticipantLeaveReason
	Status       EnumFriendsCallingParticipantStatus
	UserId       int64
	Volume       float64
}

type FriendsCallingService struct {
	Instance
}

type FunctionalTest struct {
	Instance
	AllowSleep                       bool
	Description                      string
	HasMigratedSettingsToTestService bool
	Is30FpsThrottleEnabled           bool
	PhysicsEnvironmentalThrottle     bool
	Timeout                          float64
}

type GameDownloaderService struct {
	Instance
	DownloadCompleted       *RBXScriptSignal
	DownloadProgressChanged *RBXScriptSignal
}

type GamePassService struct {
	Instance
}

type GameSettings struct {
	Instance
	VideoCaptureEnabled         bool
	VideoRecordingChangeRequest *RBXScriptSignal
}

type GamepadService struct {
	Instance
	GamepadCursorEnabled      bool
	GamepadThumbstick1Changed *RBXScriptSignal
}

type GeneratedFolder struct {
	Folder
}

type GenerationService struct {
	Instance
	ReplicateGeneration          *RBXScriptSignal
	RequestGenerationReplication *RBXScriptSignal
}

type GenericChallengeService struct {
	Instance
	ChallengeAbandonedEvent   *RBXScriptSignal
	ChallengeCompletedEvent   *RBXScriptSignal
	ChallengeInvalidatedEvent *RBXScriptSignal
	ChallengeLoadedEvent      *RBXScriptSignal
	ChallengeRequiredEvent    *RBXScriptSignal
}

type GenericSettings struct {
	ServiceProvider
}

type Geometry struct {
	Instance
}

type GeometryService struct {
	Instance
}

type GetTextBoundsParams struct {
	Instance
	Font     Font
	RichText bool
	Size     float64
	Text     string
	Width    float64
}

type GlobalDataStore struct {
	Instance
}

type GlobalSettings struct {
	GenericSettings
}

type Glue struct {
	JointInstance
	F0 Vector3
	F1 Vector3
	F2 Vector3
	F3 Vector3
}

type GongService struct {
	Instance
}

type GroundController struct {
	ControllerBase
	AccelerationLean float64
	AccelerationTime float64
	BalanceMaxTorque float64
	BalanceSpeed     float64
	DecelerationTime float64
	Friction         float64
	FrictionWeight   float64
	GroundOffset     float64
	StandForce       float64
	StandSpeed       float64
	TurnSpeedFactor  float64
}

type GroupImportData struct {
	BaseImportData
	Anchored           bool
	ImportAsModelAsset bool
	InsertInWorkspace  bool
}

type GroupService struct {
	Instance
	ShowJoinPrompt *RBXScriptSignal
}

type GuiBase struct {
	Instance
}

type GuiBase2d struct {
	GuiBase
	AbsolutePosition         Vector2
	AbsoluteRotation         float64
	AbsoluteSize             Vector2
	ActiveQueryNames         string
	AutoLocalize             bool
	ClippedRect              Rect
	IsNotOccluded            bool
	Localize                 bool
	RawRect2D                Rect
	ReplicatedInsertionOrder int
	RootLocalizationTable    *LocalizationTable
	SelectionBehaviorDown    EnumSelectionBehavior
	SelectionBehaviorLeft    EnumSelectionBehavior
	SelectionBehaviorRight   EnumSelectionBehavior
	SelectionBehaviorUp      EnumSelectionBehavior
	SelectionGroup           bool
	TotalGroupScale          float64
	SelectionChanged         *RBXScriptSignal
}

type GuiBase3d struct {
	GuiBase
	Color        BrickColor
	Color3       Color3
	Transparency float64
	Visible      bool
}

type GuiButton struct {
	GuiObject
	AutoButtonColor                  bool
	HoverHapticEffect                *HapticEffect
	Modal                            bool
	MouseButton1ClickConnectionCount int
	MouseButton1DownConnectionCount  int
	MouseButton1UpConnectionCount    int
	MouseButton2ClickConnectionCount int
	MouseButton2DownConnectionCount  int
	MouseButton2UpConnectionCount    int
	PressHapticEffect                *HapticEffect
	Selected                         bool
	Style                            EnumButtonStyle
	Activated                        *RBXScriptSignal
	MouseButton1Click                *RBXScriptSignal
	MouseButton1Down                 *RBXScriptSignal
	MouseButton1Up                   *RBXScriptSignal
	MouseButton2Click                *RBXScriptSignal
	MouseButton2Down                 *RBXScriptSignal
	MouseButton2Up                   *RBXScriptSignal
	SecondaryActivated               *RBXScriptSignal
}

type GuiLabel struct {
	GuiObject
}

type GuiMain struct {
	ScreenGui
}

type GuiObject struct {
	GuiBase2d
	Active                            bool
	AnchorPoint                       Vector2
	AutomaticSize                     EnumAutomaticSize
	BackgroundColor                   BrickColor
	BackgroundColor3                  Color3
	BackgroundTransparency            float64
	BorderColor                       BrickColor
	BorderColor3                      Color3
	BorderMode                        EnumBorderMode
	BorderSizePixel                   int
	ClipsDescendants                  bool
	DragBeginConnectionCount          int
	DragStoppedConnectionCount        int
	Draggable                         bool
	GuiState                          EnumGuiState
	InputSink                         EnumInputSink
	Interactable                      bool
	LayoutOrder                       int
	MouseEnterConnectionCount         int
	MouseLeaveConnectionCount         int
	MouseMovedConnectionCount         int
	MouseWheelBackwardConnectionCount int
	MouseWheelForwardConnectionCount  int
	NextSelectionDown                 *GuiObject
	NextSelectionLeft                 *GuiObject
	NextSelectionRight                *GuiObject
	NextSelectionUp                   *GuiObject
	Position                          UDim2
	Rotation                          float64
	Selectable                        bool
	SelectionImageObject              *GuiObject
	SelectionOrder                    int
	SelectionRect2D                   Rect
	Sink                              EnumInputSink
	Size                              UDim2
	SizeConstraint                    EnumSizeConstraint
	Transparency                      float64
	Visible                           bool
	ZIndex                            int
	DragBegin                         *RBXScriptSignal
	DragStopped                       *RBXScriptSignal
	InputBegan                        *RBXScriptSignal
	InputChanged                      *RBXScriptSignal
	InputEnded                        *RBXScriptSignal
	MouseEnter                        *RBXScriptSignal
	MouseLeave                        *RBXScriptSignal
	MouseMoved                        *RBXScriptSignal
	MouseWheelBackward                *RBXScriptSignal
	MouseWheelForward                 *RBXScriptSignal
	SelectionGained                   *RBXScriptSignal
	SelectionLost                     *RBXScriptSignal
	TouchLongPress                    *RBXScriptSignal
	TouchPan                          *RBXScriptSignal
	TouchPinch                        *RBXScriptSignal
	TouchRotate                       *RBXScriptSignal
	TouchSwipe                        *RBXScriptSignal
	TouchTap                          *RBXScriptSignal
}

type GuiService struct {
	Instance
	AutoSelectGuiEnabled                        bool
	CoreEffectFolder                            *Folder
	CoreGuiFolder                               *Folder
	CoreGuiNavigationEnabled                    bool
	CoreUISafeAreaInsetBottomRight              Vector2
	CoreUISafeAreaInsetTopLeft                  Vector2
	DisplayScalingMode                          EnumDisplayScalingMode
	FullscreenViewport                          Rect
	GuiNavigationEnabled                        bool
	HardwareSafeAreaInsetBottomRight            Vector2
	HardwareSafeAreaInsetTopLeft                Vector2
	IsModalDialog                               bool
	IsWindows                                   bool
	MenuIsOpen                                  bool
	PreferredTextSize                           EnumPreferredTextSize
	PreferredTransparency                       float64
	ReducedMotionEnabled                        bool
	ScreenContextRawScreenScale                 float64
	ScreenContextTopbarInset                    Rect
	SelectedCoreObject                          *GuiObject
	SelectedObject                              *GuiObject
	TopbarInset                                 Rect
	TouchControlsEnabled                        bool
	ViewportDisplaySize                         EnumDisplaySize
	ViewportSizeInMM                            Vector2
	BrowserWindowClosed                         *RBXScriptSignal
	CloseInspectMenuRequest                     *RBXScriptSignal
	CoreGuiRenderOverflowed                     *RBXScriptSignal
	EmotesMenuOpenChanged                       *RBXScriptSignal
	ErrorMessageChanged                         *RBXScriptSignal
	GuiVisibilityChangedSignal                  *RBXScriptSignal
	InspectMenuEnabledChangedSignal             *RBXScriptSignal
	InspectPlayerFromHumanoidDescriptionRequest *RBXScriptSignal
	InspectPlayerFromUserIdWithCtxRequest       *RBXScriptSignal
	KeyPressed                                  *RBXScriptSignal
	MenuClosed                                  *RBXScriptSignal
	MenuOpened                                  *RBXScriptSignal
	NativeClose                                 *RBXScriptSignal
	NetworkPausedEnabledChanged                 *RBXScriptSignal
	Open9SliceEditor                            *RBXScriptSignal
	OpenStyleEditor                             *RBXScriptSignal
	PurchasePromptShown                         *RBXScriptSignal
	SafeZoneOffsetsChanged                      *RBXScriptSignal
	ScrollStateChanged                          *RBXScriptSignal
	ShowLeaveConfirmation                       *RBXScriptSignal
	SpecialKeyPressed                           *RBXScriptSignal
	UiMessageChanged                            *RBXScriptSignal
	SendCoreUiNotification                      func(title string, text string) any
}

type GuidRegistryService struct {
	Instance
}

type HSRDataContentProvider struct {
	CacheableContentProvider
}

type HandleAdornment struct {
	PVAdornment
	AdornCullingMode   EnumAdornCullingMode
	AlwaysOnTop        bool
	CFrame             CFrame
	GizmoReference     *Instance
	SizeRelativeOffset Vector3
	ZIndex             int
	MouseButton1Down   *RBXScriptSignal
	MouseButton1Up     *RBXScriptSignal
	MouseEnter         *RBXScriptSignal
	MouseLeave         *RBXScriptSignal
}

type Handles struct {
	HandlesBase
	Faces                           Faces
	MouseButton1DownConnectionCount int
	MouseButton1UpConnectionCount   int
	MouseDragConnectionCount        int
	MouseEnterConnectionCount       int
	MouseLeaveConnectionCount       int
	Style                           EnumHandlesStyle
	MouseButton1Down                *RBXScriptSignal
	MouseButton1Up                  *RBXScriptSignal
	MouseDrag                       *RBXScriptSignal
	MouseEnter                      *RBXScriptSignal
	MouseLeave                      *RBXScriptSignal
}

type HandlesBase struct {
	PartAdornment
}

type HapticEffect struct {
	Instance
	Looped       bool
	Position     Vector3
	Radius       float64
	Type         EnumHapticEffectType
	WaveformData string
	Ended        *RBXScriptSignal
}

type HapticService struct {
	Instance
}

type HarmonyService struct {
	Instance
}

type Hat struct {
	Accoutrement
}

type HeapProfilerService struct {
	Instance
	OnNewData   *RBXScriptSignal
	RequestData *RBXScriptSignal
}

type HeatmapQueryService struct {
	Instance
}

type HeatmapService struct {
	Instance
}

type HeightmapImporterService struct {
	Instance
	ColormapHasUnknownPixels *RBXScriptSignal
	ProgressUpdate           *RBXScriptSignal
}

type HiddenPlayerService struct {
	Instance
	LocalHiddenPlayer *Player
}

type HiddenSurfaceRemovalAsset struct {
	Instance
	HSRData       string
	HSRMeshIdData string
}

type Highlight struct {
	Instance
	Adornee             *Instance
	DepthMode           EnumHighlightDepthMode
	Enabled             bool
	FillColor           Color3
	FillTransparency    float64
	LineThickness       int
	OutlineColor        Color3
	OutlineTransparency float64
	ReservedId          EnumReservedHighlightId
}

type HingeConstraint struct {
	Constraint
	ActuatorType                    EnumActuatorType
	AngularResponsiveness           float64
	AngularSpeed                    float64
	AngularVelocity                 float64
	CurrentAngle                    float64
	LimitsEnabled                   bool
	LowerAngle                      float64
	MotorMaxAcceleration            float64
	MotorMaxTorque                  float64
	Radius                          float64
	Restitution                     float64
	ServoMaxTorque                  float64
	SoftlockServoUponReachingTarget bool
	TargetAngle                     float64
	UpperAngle                      float64
}

type Hint struct {
	Message
}

type Hole struct {
	Feature
}

type Hopper struct {
	Instance
}

type HopperBin struct {
	BackpackItem
	Active             bool
	BinType            EnumBinType
	Command            string
	TextureName        string
	Deselected         *RBXScriptSignal
	ReplicatedSelected *RBXScriptSignal
	Selected           *RBXScriptSignal
}

type HttpRbxApiService struct {
	Instance
}

type HttpRequest struct {
	Instance
}

type HttpService struct {
	Instance
	HttpEnabled bool
}

type Humanoid struct {
	Instance
	AutoJumpEnabled                               bool
	AutoRotate                                    bool
	AutomaticScalingEnabled                       bool
	BodyPartsCollidableOnDeath                    bool
	BreakJointsOnDeath                            bool
	CameraMaxDistance                             float64
	CameraMinDistance                             float64
	CameraMode                                    EnumCameraMode
	CameraOffset                                  Vector3
	CollisionType                                 EnumHumanoidCollisionType
	DisplayDistanceType                           EnumHumanoidDisplayDistanceType
	DisplayName                                   string
	EvaluateStateMachine                          bool
	FinishedState                                 bool
	FloorMaterial                                 EnumMaterial
	Health                                        float64
	HealthDisplayDistance                         float64
	HealthDisplayType                             EnumHumanoidHealthDisplayType
	Health_XML                                    float64
	HipHeight                                     float64
	InternalAnimationHipHeight                    float64
	InternalAvatarRulesRootPartSize               Vector3
	InternalAvatarRulesRootPartSizeScalesWithBody bool
	InternalBodyScale                             Vector3
	InternalDisplayName                           string
	InternalHeadScale                             float64
	InternalOriginalHipHeight                     float64
	Jump                                          bool
	JumpHeight                                    float64
	JumpPower                                     float64
	JumpReplicate                                 bool
	LeftLeg                                       *BasePart
	MaxHealth                                     float64
	MaxSlopeAngle                                 float64
	MoveDirection                                 Vector3
	MoveDirectionInternal                         Vector3
	NameDisplayDistance                           float64
	NameOcclusion                                 EnumNameOcclusion
	NetworkHumanoidState                          EnumHumanoidStateType
	NoFloorTimerState                             float64
	OverrideDefaultCollisions                     bool
	PlatformStand                                 bool
	RequiresNeck                                  bool
	RigType                                       EnumHumanoidRigType
	RightLeg                                      *BasePart
	RootPart                                      *BasePart
	RotationType                                  EnumRotationType
	SeatPart                                      *BasePart
	Sit                                           bool
	Strafe                                        bool
	TargetPoint                                   Vector3
	TimerState                                    float64
	Torso                                         *BasePart
	UseJumpPower                                  bool
	UsesAvatarCollider                            bool
	WalkAngleError                                float64
	WalkDirection                                 Vector3
	WalkSpeed                                     float64
	WalkToPart                                    *BasePart
	WalkToPoint                                   Vector3
	AnimationPlayed                               *RBXScriptSignal
	ApplyDescriptionFinished                      *RBXScriptSignal
	Climbing                                      *RBXScriptSignal
	ClusterCompositionFinished                    *RBXScriptSignal
	CustomStatusAdded                             *RBXScriptSignal
	CustomStatusRemoved                           *RBXScriptSignal
	Died                                          *RBXScriptSignal
	EmoteTriggered                                *RBXScriptSignal
	FallingDown                                   *RBXScriptSignal
	FreeFalling                                   *RBXScriptSignal
	GettingUp                                     *RBXScriptSignal
	HealthChanged                                 *RBXScriptSignal
	Jumping                                       *RBXScriptSignal
	MoveToFinished                                *RBXScriptSignal
	PlatformStanding                              *RBXScriptSignal
	Ragdoll                                       *RBXScriptSignal
	Running                                       *RBXScriptSignal
	Seated                                        *RBXScriptSignal
	ServerApplyDescription                        *RBXScriptSignal
	ServerBreakJoints                             *RBXScriptSignal
	ServerEquipTool                               *RBXScriptSignal
	ServerResetCharacter                          *RBXScriptSignal
	StateChanged                                  *RBXScriptSignal
	StateEnabledChanged                           *RBXScriptSignal
	StatusAdded                                   *RBXScriptSignal
	StatusRemoved                                 *RBXScriptSignal
	Strafing                                      *RBXScriptSignal
	Swimming                                      *RBXScriptSignal
	Touched                                       *RBXScriptSignal
}

type HumanoidController struct {
	Controller
}

type HumanoidDescription struct {
	Instance
	AccessoryBlob              string
	BackAccessory              string
	BodyTypeScale              float64
	ClimbAnimation             int64
	DepthScale                 float64
	EmotesDataInternal         string
	EquippedEmotesDataInternal string
	Face                       int64
	FaceAccessory              string
	FallAnimation              int64
	FrontAccessory             string
	GraphicTShirt              int64
	HairAccessory              string
	HatAccessory               string
	Head                       int64
	HeadColor                  Color3
	HeadScale                  float64
	HeightScale                float64
	IdleAnimation              int64
	JumpAnimation              int64
	LeftArm                    int64
	LeftArmColor               Color3
	LeftLeg                    int64
	LeftLegColor               Color3
	MoodAnimation              int64
	NeckAccessory              string
	NumberEmotesLoaded         int
	Pants                      int64
	ProportionScale            float64
	ResetIncludesBodyParts     bool
	RightArm                   int64
	RightArmColor              Color3
	RightLeg                   int64
	RightLegColor              Color3
	RunAnimation               int64
	Shirt                      int64
	ShouldersAccessory         string
	StaticFacialAnimation      bool
	SwimAnimation              int64
	Torso                      int64
	TorsoColor                 Color3
	UseAvatarSettings          bool
	WaistAccessory             string
	WalkAnimation              int64
	WidthScale                 float64
	EmotesChanged              *RBXScriptSignal
	EquippedEmotesChanged      *RBXScriptSignal
}

type HumanoidRigDescription struct {
	Instance
	Chest                        *Instance
	ChestRangeMax                Vector3
	ChestRangeMin                Vector3
	ChestSize                    float64
	ChestTposeAdjustment         CFrame
	HeadBase                     *Instance
	HeadBaseRangeMax             Vector3
	HeadBaseRangeMin             Vector3
	HeadBaseSize                 float64
	HeadBaseTposeAdjustment      CFrame
	LeftAnkle                    *Instance
	LeftAnkleRangeMax            Vector3
	LeftAnkleRangeMin            Vector3
	LeftAnkleSize                float64
	LeftAnkleTposeAdjustment     CFrame
	LeftClavicle                 *Instance
	LeftClavicleRangeMax         Vector3
	LeftClavicleRangeMin         Vector3
	LeftClavicleSize             float64
	LeftClavicleTposeAdjustment  CFrame
	LeftElbow                    *Instance
	LeftElbowRangeMax            Vector3
	LeftElbowRangeMin            Vector3
	LeftElbowSize                float64
	LeftElbowTposeAdjustment     CFrame
	LeftHip                      *Instance
	LeftHipRangeMax              Vector3
	LeftHipRangeMin              Vector3
	LeftHipSize                  float64
	LeftHipTposeAdjustment       CFrame
	LeftKnee                     *Instance
	LeftKneeRangeMax             Vector3
	LeftKneeRangeMin             Vector3
	LeftKneeSize                 float64
	LeftKneeTposeAdjustment      CFrame
	LeftShoulder                 *Instance
	LeftShoulderRangeMax         Vector3
	LeftShoulderRangeMin         Vector3
	LeftShoulderSize             float64
	LeftShoulderTposeAdjustment  CFrame
	LeftToeBase                  *Instance
	LeftToeBaseRangeMax          Vector3
	LeftToeBaseRangeMin          Vector3
	LeftToeBaseSize              float64
	LeftToeBaseTposeAdjustment   CFrame
	LeftWrist                    *Instance
	LeftWristRangeMax            Vector3
	LeftWristRangeMin            Vector3
	LeftWristSize                float64
	LeftWristTposeAdjustment     CFrame
	Neck                         *Instance
	NeckRangeMax                 Vector3
	NeckRangeMin                 Vector3
	NeckSize                     float64
	NeckTposeAdjustment          CFrame
	OriginOffset                 CFrame
	RightAnkle                   *Instance
	RightAnkleRangeMax           Vector3
	RightAnkleRangeMin           Vector3
	RightAnkleSize               float64
	RightAnkleTposeAdjustment    CFrame
	RightClavicle                *Instance
	RightClavicleRangeMax        Vector3
	RightClavicleRangeMin        Vector3
	RightClavicleSize            float64
	RightClavicleTposeAdjustment CFrame
	RightElbow                   *Instance
	RightElbowRangeMax           Vector3
	RightElbowRangeMin           Vector3
	RightElbowSize               float64
	RightElbowTposeAdjustment    CFrame
	RightHip                     *Instance
	RightHipRangeMax             Vector3
	RightHipRangeMin             Vector3
	RightHipSize                 float64
	RightHipTposeAdjustment      CFrame
	RightKnee                    *Instance
	RightKneeRangeMax            Vector3
	RightKneeRangeMin            Vector3
	RightKneeSize                float64
	RightKneeTposeAdjustment     CFrame
	RightShoulder                *Instance
	RightShoulderRangeMax        Vector3
	RightShoulderRangeMin        Vector3
	RightShoulderSize            float64
	RightShoulderTposeAdjustment CFrame
	RightToeBase                 *Instance
	RightToeBaseRangeMax         Vector3
	RightToeBaseRangeMin         Vector3
	RightToeBaseSize             float64
	RightToeBaseTposeAdjustment  CFrame
	RightWrist                   *Instance
	RightWristRangeMax           Vector3
	RightWristRangeMin           Vector3
	RightWristSize               float64
	RightWristTposeAdjustment    CFrame
	Root                         *Instance
	RootRangeMax                 Vector3
	RootRangeMin                 Vector3
	RootSize                     float64
	RootTposeAdjustment          CFrame
	Spine                        *Instance
	SpineRangeMax                Vector3
	SpineRangeMin                Vector3
	SpineSize                    float64
	SpineTposeAdjustment         CFrame
	Waist                        *Instance
	WaistRangeMax                Vector3
	WaistRangeMin                Vector3
	WaistSize                    float64
	WaistTposeAdjustment         CFrame
}

type IKControl struct {
	Instance
	ChainRoot         *Instance
	Enabled           bool
	EndEffector       *Instance
	EndEffectorOffset CFrame
	Offset            CFrame
	Pole              *Instance
	Priority          int
	SmoothTime        float64
	Target            *Instance
	Type              EnumIKControlType
	Weight            float64
}

type ILegacyStudioBridge struct {
	Instance
}

type IXPService struct {
	Instance
	OnBrowserTrackerLayerLoadingStatusChanged *RBXScriptSignal
	OnCreatorLayerLoadingStatusChanged        *RBXScriptSignal
	OnUserLayerLoadingStatusChanged           *RBXScriptSignal
}

type ImageButton struct {
	GuiButton
	ContentImageSize      Vector2
	HoverImage            string
	HoverImageContent     string
	Image                 string
	ImageColor3           Color3
	ImageContent          string
	ImageRectOffset       Vector2
	ImageRectSize         Vector2
	ImageTransparency     float64
	IsLoaded              bool
	LocalizedImageContent string
	PressedImage          string
	PressedImageContent   string
	ResampleMode          EnumResamplerMode
	ScaleType             EnumScaleType
	SliceCenter           Rect
	SliceScale            float64
	TileSize              UDim2
}

type ImageHandleAdornment struct {
	HandleAdornment
	DoubleSided  bool
	Image        string
	ImageContent string
	Size         Vector2
}

type ImageLabel struct {
	GuiLabel
	ContentImageSize      Vector2
	Image                 string
	ImageColor3           Color3
	ImageContent          string
	ImageRectOffset       Vector2
	ImageRectSize         Vector2
	ImageTransparency     float64
	IsLoaded              bool
	LocalizedImageContent string
	ResampleMode          EnumResamplerMode
	ScaleType             EnumScaleType
	SliceCenter           Rect
	SliceScale            float64
	TileSize              UDim2
}

type ImageScreenCaptureService struct {
	Instance
}

type ImportSession struct {
	Instance
	UploadSource   string
	UploadComplete *RBXScriptSignal
	UploadProgress *RBXScriptSignal
}

type IncrementalPatchBuilder struct {
	Instance
	AddPathsToBundle                      bool
	BuildDebouncePeriod                   float64
	HighCompression                       bool
	SerializePatch                        bool
	UseFileLevelCompressionInsteadOfChunk bool
	ZstdCompression                       bool
}

type InputAction struct {
	Instance
	BoolState             bool
	Direction1DState      float64
	Direction2DState      Vector2
	Direction3DState      Vector3
	DisplayName           string
	Editor                bool
	Enabled               bool
	PreferredBinding      *InputBinding
	Type                  EnumInputActionType
	ViewportPositionState Vector2
	InputBindingsChanged  *RBXScriptSignal
	Pressed               *RBXScriptSignal
	Released              *RBXScriptSignal
	StateChanged          *RBXScriptSignal
}

type InputActionLabel struct {
	GuiObject
	FontFace             Font
	ImageColor3          Color3
	ImageTransparency    float64
	InputAction          *InputAction
	ResolvedImageContent string
	ResolvedText         string
	TextColor3           Color3
	TextSize             float64
	TextTransparency     float64
	TextWrapped          bool
	TextXAlignment       EnumTextXAlignment
	TextYAlignment       EnumTextYAlignment
}

type InputBinding struct {
	Instance
	Backward                 EnumKeyCode
	ClampMagnitudeToOne      bool
	Deadzone                 NumberRange
	DisplayImage             string
	DisplayName              string
	Down                     EnumKeyCode
	Editor                   bool
	Forward                  EnumKeyCode
	KeyCode                  EnumKeyCode
	Left                     EnumKeyCode
	PointerIndex             int
	PressedThreshold         float64
	PrimaryModifier          EnumKeyCode
	ReleasedThreshold        float64
	ReleasedThresholdStorage float64
	ResponseCurve            float64
	Right                    EnumKeyCode
	Scale                    float64
	SecondaryModifier        EnumKeyCode
	Type                     EnumInputBindingType
	UIButton                 *GuiButton
	UIModifier               *GuiButton
	Up                       EnumKeyCode
	Vector2Scale             Vector2
	Vector3Scale             Vector3
}

type InputContext struct {
	Instance
	Editor              bool
	Enabled             bool
	Priority            int
	Sink                bool
	InputActionsChanged *RBXScriptSignal
}

type InputDebugService struct {
	Instance
}

type InputObject struct {
	Instance
	Delta          Vector3
	KeyCode        EnumKeyCode
	Position       Vector3
	UserInputState EnumUserInputState
	UserInputType  EnumUserInputType
}

type InputReplayService struct {
	Instance
}

type InsertService struct {
	Instance
	AllowInsertFreeModels bool
	InternalDelete        *RBXScriptSignal
}

type Instance struct {
	Object
	Archivable                bool
	Attributes                string
	AttributesReplicate       string
	AttributesSerialize       string
	Capabilities              SecurityCapabilities
	DataCost                  int
	DefinesCapabilities       bool
	HistoryId                 string
	IsInSandbox               bool
	Name                      string
	Parent                    *Instance
	PredictionMode            EnumPredictionMode
	PropertyStatusStudio      EnumPropertyStatus
	RobloxLocked              bool
	Sandboxed                 bool
	SerializedOverrides       string
	SourceAssetId             int64
	Tags                      SharedString
	UniqueId                  string
	NumExpectedDirectChildren int
	AncestryChanged           *RBXScriptSignal
	AttributeChanged          *RBXScriptSignal
	ChildAdded                *RBXScriptSignal
	ChildRemoved              *RBXScriptSignal
	DescendantAdded           *RBXScriptSignal
	DescendantRemoving        *RBXScriptSignal
	Destroying                *RBXScriptSignal
	StyledPropertiesChanged   *RBXScriptSignal
}

type InstanceAdornment struct {
	GuiBase3d
	Adornee *Instance
}

type InstanceExtensionsService struct {
	Instance
}

type InstanceFileSyncService struct {
	Instance
	StatusChanged               *RBXScriptSignal
	SyncingCollaboratorsChanged *RBXScriptSignal
}

type InstanceRegistryService struct {
	Instance
}

type IntConstrainedValue struct {
	ValueBase
	ConstrainedValue int64
	MaxValue         int64
	MinValue         int64
	Value            int64
	Changed          *RBXScriptSignal
}

type IntValue struct {
	ValueBase
	Value   int64
	Changed *RBXScriptSignal
}

type IntegrityService struct {
	Instance
	EvaluatePlayerDeviceTrust func(player *Player, measures map[string]any) any
}

type IntentService struct {
	Instance
}

type InternalMessagingService struct {
	Instance
}

type InternalMessagingServiceVerifier struct {
	Instance
}

type InternalSyncItem struct {
	Instance
	AutoSync bool
	Enabled  bool
	Path     string
	Target   *Instance
}

type InternalSyncService struct {
	Instance
}

type IntersectOperation struct {
	PartOperation
}

type InventoryPages struct {
	Pages
}

type JointImportData struct {
	BaseImportData
}

type JointInstance struct {
	Instance
	Active  bool
	C0      CFrame
	C1      CFrame
	Enabled bool
	Part0   *BasePart
	Part1   *BasePart
}

type JointsService struct {
	Instance
}

type KeyboardService struct {
	Instance
}

type Keyframe struct {
	Instance
	Time float64
}

type KeyframeMarker struct {
	Instance
	Value string
}

type KeyframeSequence struct {
	AnimationClip
	AuthoredHipHeight float64
}

type KeyframeSequenceProvider struct {
	Instance
}

type LanguageService struct {
	Instance
}

type LayerCollector struct {
	GuiBase2d
	Enabled               bool
	InputSinkEnabled      EnumRolloutState
	ResetOnSpawn          bool
	TabKeyboardNavigation bool
	ZIndexBehavior        EnumZIndexBehavior
}

type LegacyStudioBridge struct {
	ILegacyStudioBridge
}

type Light struct {
	Instance
	Brightness float64
	Color      Color3
	Enabled    bool
	Shadows    bool
}

type Lighting struct {
	Instance
	Ambient                   Color3
	AmbientOcclusionIntensity float64
	Brightness                float64
	ClockTime                 float64
	ColorShift_Bottom         Color3
	ColorShift_Top            Color3
	EnvironmentDiffuseScale   float64
	EnvironmentSpecularScale  float64
	ExposureCompensation      float64
	ExtendLightRangeTo120     EnumRolloutState
	FogColor                  Color3
	FogEnd                    float64
	FogStart                  float64
	GeographicLatitude        float64
	GlobalShadows             bool
	LightAttenuationMode      EnumLightAttenuationMode
	LightingStyle             EnumLightingStyle
	OutdoorAmbient            Color3
	Outlines                  bool
	PrioritizeLightingQuality bool
	ShadowColor               Color3
	ShadowSoftness            float64
	Technology                EnumTechnology
	TimeOfDay                 string
	LightingChanged           *RBXScriptSignal
}

type LineForce struct {
	Constraint
	ApplyAtCenterOfMass  bool
	InverseSquareLaw     bool
	Magnitude            float64
	MaxForce             float64
	ReactionForceEnabled bool
}

type LineHandleAdornment struct {
	HandleAdornment
	Length    float64
	Thickness float64
}

type LinearVelocity struct {
	Constraint
	ForceLimitMode         EnumForceLimitMode
	ForceLimitsEnabled     bool
	LineDirection          Vector3
	LineVelocity           float64
	MaxAxesForce           Vector3
	MaxForce               float64
	MaxPlanarAxesForce     Vector2
	PlaneVelocity          Vector2
	PrimaryTangentAxis     Vector3
	ReactionForceEnabled   bool
	RelativeTo             EnumActuatorRelativeTo
	SecondaryTangentAxis   Vector3
	VectorVelocity         Vector3
	VelocityConstraintMode EnumVelocityConstraintMode
}

type LinkedInstanceService struct {
	Instance
	OverrideStateChanged *RBXScriptSignal
	OverridesCleared     *RBXScriptSignal
}

type LinkingService struct {
	Instance
	OnLuaUrl *RBXScriptSignal
}

type LiveScriptingService struct {
	Instance
	ServerLiveEditingMode          EnumServerLiveEditingMode
	BeginEdit                      *RBXScriptSignal
	BeginEditWithUri               *RBXScriptSignal
	BroadcastMessage               *RBXScriptSignal
	EndEdit                        *RBXScriptSignal
	FailedToOpen                   *RBXScriptSignal
	KickFromEdit                   *RBXScriptSignal
	LiveEditingClientConfiguration *RBXScriptSignal
	OpenedWithSource               *RBXScriptSignal
	SendAtomicOperation            *RBXScriptSignal
	SendAtomicOperationWithUri     *RBXScriptSignal
	SendAtomicUpdateResponse       *RBXScriptSignal
	SendOperation                  *RBXScriptSignal
}

type LiveSyncService struct {
	Instance
	HasSyncedInstances bool
	SyncStatusChanged  *RBXScriptSignal
}

type LoadedFile struct {
	Object
}

type LoadedFileService struct {
	Instance
}

type LocalDebuggerConnection struct {
	DebuggerConnection
}

type LocalScript struct {
	Script
}

type LocalStorageService struct {
	Instance
	ItemWasSet      *RBXScriptSignal
	StoreWasCleared *RBXScriptSignal
}

type LocalizationService struct {
	Instance
	ForcePlayModeGameLocaleId                string
	ForcePlayModeRobloxLocaleId              string
	GameSourceLanguageId                     string
	IsImageCaptureEnabled                    bool
	IsTextScraperRunning                     bool
	LocaleManifest                           string
	RobloxForcePlayModeGameLocaleId          string
	RobloxForcePlayModeRobloxLocaleId        string
	RobloxLocaleId                           string
	ShouldUseCloudTable                      bool
	ShouldUseImageLocalizationTable          bool
	SystemLocaleId                           string
	AutoTranslateWillRun                     *RBXScriptSignal
	DynamicTranslationServerToClientResponse *RBXScriptSignal
	TextScraperClientMessageWithPlayerSignal *RBXScriptSignal
}

type LocalizationTable struct {
	Instance
	Contents                 string
	DevelopmentLanguage      string
	IsExemptFromUGCAnalytics bool
	Root                     *Instance
	SourceLocaleId           string
}

type LodDataEntity struct {
	Instance
	EntityData                  SharedString
	EntityLodEnabled            bool
	EntityModelSize             Vector3
	EntityPosition              CFrame
	EntityScale                 Vector3
	EntitySource                *Instance
	EntityVisible               bool
	IsSlimEnabled               bool
	NormalizationScale          Vector3
	SlimAnimationSource         *SlimAnimationDataEntity
	SlimReplicationTimestampSec float64
	TranscoderFailureReason     string
	TranscoderStatus            EnumSlimTranscoderStatus
}

type LodDataService struct {
	Instance
	RequestTranscoderStatusTracking *RBXScriptSignal
}

type LogReporterService struct {
	Instance
}

type LogService struct {
	Instance
	HttpResultOut                   *RBXScriptSignal
	MessageOut                      *RBXScriptSignal
	OnHttpResultApproved            *RBXScriptSignal
	RequestHttpResultApprovedSignal *RBXScriptSignal
	RequestScriptExecutionSignal    *RBXScriptSignal
	RequestServerHttpResultSignal   *RBXScriptSignal
	RequestServerOutputSignal       *RBXScriptSignal
	RequestSettingsChange           *RBXScriptSignal
	ServerContextOut                *RBXScriptSignal
	ServerHttpResultOut             *RBXScriptSignal
	ServerMessageOut                *RBXScriptSignal
	ServerVariantMessageOut         *RBXScriptSignal
}

type Logger struct {
	Object
	FullPath   string
	Name       string
	MessageOut *RBXScriptSignal
}

type LoginService struct {
	Instance
	LoginFailed    *RBXScriptSignal
	LoginSucceeded *RBXScriptSignal
}

type LuaSettings struct {
	Instance
}

type LuaSourceContainer struct {
	Instance
	CachedRemoteSource          string
	CachedRemoteSourceLoadState int
	HasAssociatedDrafts         bool
	IsDifferentFromFileSystem   bool
	SandboxedSource             string
	ScriptFlags                 int
	ScriptGuid                  string
	IsPlayerScript              bool
}

type LuaWebService struct {
	Instance
}

type LuauExpression struct {
	Object
}

type LuauExpressionService struct {
	Instance
}

type LuauScriptAnalyzerService struct {
	Instance
}

type MLModelDeliveryService struct {
	Instance
}

type MLService struct {
	Instance
}

type MLSession struct {
	Object
}

type MakeupDescription struct {
	Instance
	AssetId    int64
	MakeupType EnumMakeupType
	Order      int
}

type ManualGlue struct {
	ManualSurfaceJointInstance
}

type ManualSurfaceJointInstance struct {
	JointInstance
}

type ManualWeld struct {
	ManualSurfaceJointInstance
}

type MarkerCurve struct {
	Instance
	Length         int
	ValuesAndTimes string
}

type MarketplaceService struct {
	Instance
	AssetTypePurchased                                               *RBXScriptSignal
	ClientLuaDialogRequested                                         *RBXScriptSignal
	ClientPurchaseSuccess                                            *RBXScriptSignal
	ConfirmPlayerHasRobloxSubscription                               *RBXScriptSignal
	ConfirmPlayerMembership                                          *RBXScriptSignal
	ConfirmUserSubscriptionPurchase                                  *RBXScriptSignal
	GamePassFreeTrialRedeemed                                        *RBXScriptSignal
	LuaDialogCallbackSignal                                          *RBXScriptSignal
	MockConfirmUserSubscriptionPurchase                              *RBXScriptSignal
	MockPurchasePremium                                              *RBXScriptSignal
	MockPurchaseRobloxSubscription                                   *RBXScriptSignal
	NativePurchaseFinished                                           *RBXScriptSignal
	NativePurchaseFinishedV2                                         *RBXScriptSignal
	NativePurchaseFinishedWithLocalPlayer                            *RBXScriptSignal
	NativePurchaseFinishedWithLocalPlayerV2                          *RBXScriptSignal
	OpenShopRequested                                                *RBXScriptSignal
	PrepareCollectiblesPurchaseRequested                             *RBXScriptSignal
	PromptBulkPurchaseFinished                                       *RBXScriptSignal
	PromptBulkPurchaseRefreshed                                      *RBXScriptSignal
	PromptBulkPurchaseRequested                                      *RBXScriptSignal
	PromptBulkPurchaseRequestedV2                                    *RBXScriptSignal
	PromptBulkPurchaseRequestedV3                                    *RBXScriptSignal
	PromptBundlePurchaseFinished                                     *RBXScriptSignal
	PromptBundlePurchaseRequested                                    *RBXScriptSignal
	PromptCancelSubscriptionRequested                                *RBXScriptSignal
	PromptCollectibleBundlePurchaseRequested                         *RBXScriptSignal
	PromptCollectiblesPurchaseRequested                              *RBXScriptSignal
	PromptGamePassPurchaseFinished                                   *RBXScriptSignal
	PromptGamePassPurchaseRequested                                  *RBXScriptSignal
	PromptNativePurchaseRequested                                    *RBXScriptSignal
	PromptNativePurchaseRequestedWithContext                         *RBXScriptSignal
	PromptNativePurchaseRequestedWithLocalPlayer                     *RBXScriptSignal
	PromptNativePurchaseRequestedWithLocalPlayerWithPaymentSessionId *RBXScriptSignal
	PromptNativePurchaseRequestedWithPaymentSessionId                *RBXScriptSignal
	PromptPremiumPurchaseFinished                                    *RBXScriptSignal
	PromptPremiumPurchaseRequested                                   *RBXScriptSignal
	PromptProductPurchaseFinished                                    *RBXScriptSignal
	PromptProductPurchaseRequested                                   *RBXScriptSignal
	PromptPurchaseFinished                                           *RBXScriptSignal
	PromptPurchaseRequested                                          *RBXScriptSignal
	PromptPurchaseRequestedV2                                        *RBXScriptSignal
	PromptRobloxPurchaseRequested                                    *RBXScriptSignal
	PromptRobloxSubscriptionPurchaseFinished                         *RBXScriptSignal
	PromptRobloxSubscriptionPurchaseRequested                        *RBXScriptSignal
	PromptRobuxTransferRequested                                     *RBXScriptSignal
	PromptRobuxTransferSubscriptionUpsellRequested                   *RBXScriptSignal
	PromptRobuxTransferSubscriptionUpsellRequestedV2                 *RBXScriptSignal
	PromptSubscriptionPurchaseFinished                               *RBXScriptSignal
	PromptSubscriptionPurchaseRequested                              *RBXScriptSignal
	PromptThirdPartyPurchaseRequested                                *RBXScriptSignal
	PromptVIPServerPurchaseRequested                                 *RBXScriptSignal
	RefreshBulkPurchaseRequested                                     *RBXScriptSignal
	RobuxTransferCompleted                                           *RBXScriptSignal
	ServerPurchaseVerification                                       *RBXScriptSignal
	ThirdPartyPurchaseFinished                                       *RBXScriptSignal
	UserSubscriptionStatusChanged                                    *RBXScriptSignal
	ProcessReceipt                                                   func(receiptInfo map[string]any) EnumProductPurchaseDecision
}

type MatchmakingService struct {
	Instance
}

type MaterialGenerationService struct {
	Instance
}

type MaterialImportData struct {
	BaseImportData
	DiffuseFilePath           string
	DiffuseVersionedAssetId   int64
	EmissiveFilePath          string
	EmissiveVersionedAssetId  int64
	IsPbr                     bool
	MetalnessFilePath         string
	MetalnessVersionedAssetId int64
	NormalFilePath            string
	NormalVersionedAssetId    int64
	RoughnessFilePath         string
	RoughnessVersionedAssetId int64
}

type MaterialService struct {
	Instance
	AsphaltName                    string
	BasaltName                     string
	BrickName                      string
	CardboardName                  string
	CarpetName                     string
	CeramicTilesName               string
	ClayRoofTilesName              string
	CobblestoneName                string
	ConcreteName                   string
	CorrodedMetalName              string
	CrackedLavaName                string
	DiamondPlateName               string
	FabricName                     string
	FoilName                       string
	GlacierName                    string
	GraniteName                    string
	GrassName                      string
	GroundName                     string
	IceName                        string
	LeafyGrassName                 string
	LeatherName                    string
	LimestoneName                  string
	MarbleName                     string
	MetalName                      string
	MudName                        string
	PavementName                   string
	PebbleName                     string
	PlasterName                    string
	PlasticName                    string
	RockName                       string
	RoofShinglesName               string
	RubberName                     string
	SaltName                       string
	SandName                       string
	SandstoneName                  string
	SlateName                      string
	SmoothPlasticName              string
	SnowName                       string
	Use2022Materials               bool
	Use2022MaterialsXml            bool
	WoodName                       string
	WoodPlanksName                 string
	MaterialFillToolEnabledChanged *RBXScriptSignal
	OverrideStatusChanged          *RBXScriptSignal
}

type MaterialVariant struct {
	Instance
	AlphaMode                EnumAlphaMode
	AvgMetalness             int
	AvgRoughness             int
	BaseMaterial             EnumMaterial
	ColorMap                 string
	ColorMapContent          string
	CustomPhysicalProperties PhysicalProperties
	EmissiveMaskContent      string
	EmissiveStrength         float64
	EmissiveTint             Color3
	MaterialPattern          EnumMaterialPattern
	MetalnessMap             string
	MetalnessMapContent      string
	NormalMap                string
	NormalMapContent         string
	RoughnessMap             string
	RoughnessMapContent      string
	StudsPerTile             float64
	TexturePack              string
	TexturePackContent       string
}

type MemStorageConnection struct {
	Instance
}

type MemStorageService struct {
	Instance
}

type MemoryStoreDistributedCounter struct {
	Instance
}

type MemoryStoreHashMap struct {
	Instance
}

type MemoryStoreHashMapPages struct {
	Pages
}

type MemoryStoreQueue struct {
	Instance
}

type MemoryStoreService struct {
	Instance
}

type MemoryStoreSortedMap struct {
	Instance
}

type MeshContentProvider struct {
	CacheableContentProvider
}

type MeshImportData struct {
	BaseImportData
	Anchored                            bool
	CageManifold                        bool
	CageMeshIntersectedPreview          bool
	CageMeshNotIntersected              bool
	CageNoOverlappingVertices           bool
	CageNonManifoldPreview              bool
	CageOverlappingVerticesPreview      bool
	CageUVMatched                       bool
	CageUVMisMatchedPreview             bool
	Dimensions                          Vector3
	DoubleSided                         bool
	IgnoreVertexColors                  bool
	IrrelevantCageModifiedPreview       bool
	MeshHoleDetectedPreview             bool
	MeshNoHoleDetected                  bool
	NoIrrelevantCageModified            bool
	NoOuterCageFarExtendedFromMesh      bool
	OuterCageFarExtendedFromMeshPreview bool
	PolygonCount                        float64
	UseImportedPivot                    bool
	VersionedAssetId                    int64
}

type MeshPart struct {
	TriangleMeshPart
	AlternateMeshHash       int64
	DoubleSided             bool
	HasJointOffset          bool
	HasSkinnedMesh          bool
	InitialSize             Vector3
	JointOffset             Vector3
	MeshContent             string
	MeshID                  string
	MeshId                  string
	PhysicsData             string
	RenderFidelity          EnumRenderFidelity
	RenderFidelityReplicate EnumRenderFidelity
	SolidMeshHolder         NetAssetRef
	TextureContent          string
	TextureID               string
	VertexCount             int
}

type Message struct {
	Instance
	Text string
}

type MessageBusConnection struct {
	Instance
}

type MessageBusService struct {
	Instance
}

type MessagingService struct {
	Instance
}

type MetaBreakpoint struct {
	Instance
	Condition         string
	ContinueExecution bool
	Enabled           bool
	Id                int
	IsLogpoint        bool
	Line              int
	LogMessage        string
	RemoveOnHit       bool
	Script            string
	Valid             bool
}

type MetaBreakpointContext struct {
	Instance
	ContextDataInternal string
}

type MetaBreakpointManager struct {
	Instance
	MetaBreakpointAdded      *RBXScriptSignal
	MetaBreakpointChanged    *RBXScriptSignal
	MetaBreakpointRemoved    *RBXScriptSignal
	MetaBreakpointSetChanged *RBXScriptSignal
}

type MicroProfilerService struct {
	Instance
	ContextLabel string
	DataChanged  *RBXScriptSignal
}

type Model struct {
	PVInstance
	ExplorerIconContent   string
	LevelOfDetail         EnumModelLevelOfDetail
	LodEntity             *LodDataEntity
	ModelMeshCFrame       CFrame
	ModelMeshData         SharedString
	ModelMeshSize         Vector3
	ModelStreamingMode    EnumModelStreamingMode
	NeedsPivotMigration   bool
	PrimaryPart           *BasePart
	Scale                 float64
	ScaleFactor           float64
	SlimAnimationTarget   *SlimAnimationDataEntity
	SlimHash              SharedString
	SlimNormalizationData SharedString
	WorldPivot            CFrame
	WorldPivotData        OptionalCoordinateFrame
}

type ModelInfoService struct {
	Instance
}

type ModerationService struct {
	Instance
	TriggeredCaptureUpload *RBXScriptSignal
}

type ModuleScript struct {
	LuaSourceContainer
	Confidential               bool
	LinkedSource               string
	Source                     string
	UnrestrictedRequireAllowed bool
}

type MomentsService struct {
	Instance
}

type Motor struct {
	JointInstance
	CurrentAngle          float64
	DesiredAngle          float64
	MaxVelocity           float64
	ReplicateCurrentAngle float64
}

type Motor6D struct {
	Motor
	ChildName                string
	EnableSkinning           bool
	ParentName               string
	ReplicateCurrentAngle6D  Vector3
	ReplicateCurrentOffset6D Vector3
	Transform                CFrame
}

type MotorFeature struct {
	Feature
}

type Mouse struct {
	Instance
	Hit           CFrame
	Icon          string
	IconContent   string
	Origin        CFrame
	Target        *BasePart
	TargetFilter  *Instance
	TargetSurface EnumNormalId
	UnitRay       Ray
	ViewSizeX     int
	ViewSizeY     int
	X             int
	Y             int
	Button1Down   *RBXScriptSignal
	Button1Up     *RBXScriptSignal
	Button2Down   *RBXScriptSignal
	Button2Up     *RBXScriptSignal
	Idle          *RBXScriptSignal
	KeyDown       *RBXScriptSignal
	KeyUp         *RBXScriptSignal
	Move          *RBXScriptSignal
	WheelBackward *RBXScriptSignal
	WheelForward  *RBXScriptSignal
}

type MouseService struct {
	Instance
	MouseEnterStudioViewport *RBXScriptSignal
	MouseLeaveStudioViewport *RBXScriptSignal
}

type MultipleDocumentInterfaceInstance struct {
	Instance
	FocusedDataModelSession *DataModelSession
	DataModelSessionEnded   *RBXScriptSignal
	DataModelSessionStarted *RBXScriptSignal
}

type NavigationGenerator struct {
	Instance
	CFrame          CFrame
	Enabled         bool
	GenerationScope EnumNavigationGenerationScope
	Position        Vector3
	Radius          int
	WorldCFrame     CFrame
	WorldPosition   Vector3
}

type NavigationLink struct {
	Instance
	Bidirectional   bool
	EndAttachment   *Attachment
	Label           string
	StartAttachment *Attachment
	TraversalType   string
}

type NavigationMeshConfiguration struct {
	Instance
	AgentHeight        float64
	AgentMaxSlopeAngle float64
	AgentMaxStepHeight float64
	AgentRadius        float64
	SupportedMaterials string
}

type NavigationModifier struct {
	Instance
	ClearanceScale float64
	Label          string
	Mode           EnumNavigationModifierMode
}

type NavigationPathFollower struct {
	Instance
	AutoGenerateNavigation bool
	Status                 EnumNavigationPathFollowerStatus
}

type NavigationService struct {
	Instance
}

type NegateOperation struct {
	PartOperation
	PreviousOperation EnumNegateOperationHiddenHistory
}

type NetworkClient struct {
	NetworkPeer
	ConnectionAccepted *RBXScriptSignal
	ConnectionFailed   *RBXScriptSignal
}

type NetworkMarker struct {
	Instance
	Received *RBXScriptSignal
}

type NetworkPeer struct {
	Instance
}

type NetworkReplicator struct {
	Instance
}

type NetworkServer struct {
	NetworkPeer
}

type NetworkSettings struct {
	Instance
	EmulatedTotalMemoryInMB    int
	FreeMemoryMBytes           float64
	HttpProxyEnabled           bool
	HttpProxyURL               string
	InboundNetworkJitterMs     float64
	InboundNetworkLossPercent  float64
	InboundNetworkMinDelayMs   float64
	IncomingReplicationLag     float64
	OpenCertManagerDialog      int
	OutboundNetworkJitterMs    float64
	OutboundNetworkLossPercent float64
	OutboundNetworkMinDelayMs  float64
	PrintJoinSizeBreakdown     bool
	PrintPhysicsErrors         bool
	PrintStreamInstanceQuota   bool
	RandomizeJoinInstanceOrder bool
	RenderStreamedRegions      bool
	ShowActiveAnimationAsset   bool
}

type NoCollisionConstraint struct {
	Instance
	Enabled bool
	Part0   *BasePart
	Part1   *BasePart
}

type Noise struct {
	Instance
	NoiseType EnumNoiseType
	Seed      int
}

type NonReplicatedCSGDictionaryService struct {
	FlyweightService
}

type NotificationService struct {
	Instance
	IsConnected                bool
	IsLuaChatEnabled           bool
	IsLuaGameDetailsEnabled    bool
	SelectedTheme              string
	RccConnectionChanged       *RBXScriptSignal
	RccEventReceived           *RBXScriptSignal
	Roblox17sConnectionChanged *RBXScriptSignal
	Roblox17sEventReceived     *RBXScriptSignal
	RobloxConnectionChanged    *RBXScriptSignal
	RobloxEventReceived        *RBXScriptSignal
	TopicNotificationReceived  *RBXScriptSignal
	TopicSubscriptionError     *RBXScriptSignal
	TopicTokenExpiry           *RBXScriptSignal
}

type NumberPose struct {
	PoseBase
	Value float64
}

type NumberValue struct {
	ValueBase
	Value   float64
	Changed *RBXScriptSignal
}

type Object struct {
	ClassName string
	Changed   *RBXScriptSignal
}

type ObjectValue struct {
	ValueBase
	Value   *Instance
	Changed *RBXScriptSignal
}

type OmniRecommendationsService struct {
	Instance
}

type OpenCloudApiV1 struct {
	Instance
}

type OpenCloudService struct {
	Instance
}

type OperationGraph struct {
	Instance
}

type OrderedDataStore struct {
	GlobalDataStore
}

type OutfitPages struct {
	Pages
}

type OutputLink struct {
	Object
}

type PVAdornment struct {
	GuiBase3d
	Adornee *PVInstance
}

type PVInstance struct {
	Instance
	Origin       CFrame
	Pivot_Offset CFrame
}

type PackageLink struct {
	Instance
	AutoUpdate                  bool
	CanAutoUpdate               bool
	Creator                     string
	DefaultName                 string
	HasNewVersion               bool
	ModifiedState               int
	PackageAssetName            string
	PackageContent              string
	PackageContentSerialize     string
	PackageGuid                 int64
	PackageId                   string
	PackageIdSerialize          string
	SerializedDefaultAttributes string
	VersionIdSerialize          int64
	VersionNumber               int64
	PermissionLevel             EnumPackagePermission
	Status                      string
}

type PackageService struct {
	Instance
	OverrideStateChanged *RBXScriptSignal
	OverridesCleared     *RBXScriptSignal
}

type PackageUIService struct {
	Instance
	OnConvertToPackageResult     *RBXScriptSignal
	OnOpenConvertToPackagePlugin *RBXScriptSignal
}

type Packages struct {
	Instance
	IsDehydrated          bool
	OverridesRecalculated bool
	ShellPackagesCount    int
	SkippedInstancesCount int
}

type Pages struct {
	Instance
	IsFinished bool
}

type Pants struct {
	Clothing
	PantsTemplate        string
	PantsTemplateContent string
}

type ParabolaAdornment struct {
	PVAdornment
	A         float64
	B         float64
	C         float64
	Range     float64
	Thickness float64
}

type Part struct {
	FormFactorPart
	Shape EnumPartType
}

type PartAdornment struct {
	GuiBase3d
	Adornee *BasePart
}

type PartOperation struct {
	TriangleMeshPart
	AssetId                 string
	ChildData               string
	ChildData2              SharedString
	ComponentIndex          int
	Content                 string
	DCDPropertyData         CSGPropertyData
	FormFactor              EnumFormFactor
	InitialSize             Vector3
	ManifoldMesh_DEPRECATED SharedString
	MeshData                string
	MeshData2               SharedString
	OffCentered             bool
	PhysicsData             string
	RenderFidelity          EnumRenderFidelity
	SmoothingAngle          float64
	SolidMeshHolder         NetAssetRef
	TriangleCount           int
	UsePartColor            bool
}

type PartOperationAsset struct {
	Instance
	ChildData string
	MeshData  string
}

type ParticipantHandle struct {
	Object
}

type ParticleEmitter struct {
	Instance
	Acceleration              Vector3
	AlphaErosion              NumberSequence
	BaseWarpStrength          NumberSequence
	Brightness                float64
	Color                     ColorSequence
	DetailContent             string
	DetailEnabled             bool
	DetailRotSpeed            NumberRange
	DetailRotation            NumberRange
	DetailScrollSpeedX        NumberSequence
	DetailScrollSpeedY        NumberSequence
	DetailSize                NumberSequence
	DetailSquash              NumberSequence
	DetailWarpStrength        NumberSequence
	Drag                      float64
	EmissionDirection         EnumNormalId
	Enabled                   bool
	FlipbookBlendFrames       bool
	FlipbookFramerate         NumberRange
	FlipbookIncompatible      string
	FlipbookLayout            EnumParticleFlipbookLayout
	FlipbookMode              EnumParticleFlipbookMode
	FlipbookSizeX             int
	FlipbookSizeY             int
	FlipbookStartRandom       bool
	Lifetime                  NumberRange
	LightEmission             float64
	LightInfluence            float64
	LocalTransparencyModifier float64
	LockedToPart              bool
	Orientation               EnumParticleOrientation
	Rate                      float64
	RotSpeed                  NumberRange
	Rotation                  NumberRange
	Shape                     EnumParticleEmitterShape
	ShapeInOut                EnumParticleEmitterShapeInOut
	ShapePartial              float64
	ShapeStyle                EnumParticleEmitterShapeStyle
	Size                      NumberSequence
	Speed                     NumberRange
	SpreadAngle               Vector2
	Squash                    NumberSequence
	Texture                   string
	TextureContent            string
	TimeScale                 float64
	Transparency              NumberSequence
	VelocityInheritance       float64
	VelocitySpread            float64
	WarpContent               string
	WarpEnabled               bool
	WarpRotSpeed              NumberRange
	WarpRotation              NumberRange
	WarpScrollSpeedX          NumberSequence
	WarpScrollSpeedY          NumberSequence
	WarpSize                  NumberSequence
	WarpSquash                NumberSequence
	WindAffectsDrag           bool
	ZOffset                   float64
	OnClearRequested          *RBXScriptSignal
	OnEmitRequested           *RBXScriptSignal
}

type ParticleEmitter2D struct {
	Instance
	Acceleration        Vector2
	AlphaErosion        NumberSequence
	BaseWarpStrength    NumberSequence
	Blend               float64
	Brightness          float64
	Color               ColorSequence
	DetailContent       string
	DetailEnabled       bool
	DetailRotSpeed      NumberRange
	DetailRotation      NumberRange
	DetailScrollSpeedX  NumberSequence
	DetailScrollSpeedY  NumberSequence
	DetailSize          NumberSequence
	DetailSquash        NumberSequence
	DetailWarpStrength  NumberSequence
	Drag                float64
	EmissionAngle       float64
	EmissionMode        EnumParticleEmitter2DEmissionMode
	EmissionOffset      Vector2
	EmissionSpread      Vector2
	Enabled             bool
	FlipbookBlendFrames bool
	FlipbookFramerate   NumberRange
	FlipbookLayout      EnumParticleFlipbookLayout
	FlipbookMode        EnumParticleFlipbookMode
	FlipbookSizeX       int
	FlipbookSizeY       int
	FlipbookStartRandom bool
	Lifetime            NumberRange
	LightInfluence      float64
	LockedToParent      bool
	Rate                float64
	RotSpeed            NumberRange
	Rotation            NumberRange
	Size                NumberSequence
	Speed               NumberRange
	SpreadAngle         float64
	Squash              NumberSequence
	TextureContent      string
	TimeScale           float64
	Transparency        NumberSequence
	WarpContent         string
	WarpEnabled         bool
	WarpRotSpeed        NumberRange
	WarpRotation        NumberRange
	WarpScrollSpeedX    NumberSequence
	WarpScrollSpeedY    NumberSequence
	WarpSize            NumberSequence
	WarpSquash          NumberSequence
	ZIndex              int
	OnClearRequested    *RBXScriptSignal
	OnEmitRequested     *RBXScriptSignal
}

type PartyEmulatorService struct {
	Instance
	ConfigurationChanged *RBXScriptSignal
}

type PatchBundlerFileWatch struct {
	Instance
}

type PatchMapping struct {
	Instance
	FlattenTree bool
	PatchId     string
	TargetPath  string
}

type Path struct {
	Instance
	Status    EnumPathStatus
	Blocked   *RBXScriptSignal
	Unblocked *RBXScriptSignal
}

type Path2D struct {
	GuiBase
	Closed                   bool
	Color3                   Color3
	PropertiesSerialize      string
	SelectedControlPoint     int
	SelectedControlPointData Path2DControlPoint
	Thickness                float64
	Transparency             float64
	Visible                  bool
	ZIndex                   int
	ControlPointChanged      *RBXScriptSignal
}

type Path3D struct {
	Instance
	ControlPointChanged *RBXScriptSignal
}

type PathfindingLink struct {
	Instance
	Attachment0     *Attachment
	Attachment1     *Attachment
	IsBidirectional bool
	Label           string
}

type PathfindingModifier struct {
	Instance
	Label       string
	PassThrough bool
}

type PathfindingService struct {
	Instance
	EmptyCutoff float64
}

type PausedState struct {
	Instance
	AllThreadsPaused bool
	Reason           EnumDebuggerPauseReason
	ThreadId         int
}

type PausedStateBreakpoint struct {
	PausedState
	Breakpoint *Breakpoint
}

type PausedStateException struct {
	PausedState
	ExceptionText string
}

type PerformanceControlService struct {
	Instance
}

type PermissionsService struct {
	Instance
	PermissionsChanged *RBXScriptSignal
}

type PhysicsActivitySensor struct {
	SensorBase
	Active   bool
	Position Vector3
	Size     Vector3
}

type PhysicsService struct {
	Instance
	CollisionGroupCollidableChanged *RBXScriptSignal
}

type PhysicsSettings struct {
	Instance
	AllowSleep                                             bool
	AreAnchorsShown                                        bool
	AreAssembliesShown                                     bool
	AreAssemblyCentersOfMassShown                          bool
	AreAwakePartsHighlighted                               bool
	AreBodyTypesShown                                      bool
	AreCollisionCostsShown                                 bool
	AreConstraintForcesShownForSelectedOrHoveredInstances  bool
	AreConstraintTorquesShownForSelectedOrHoveredInstances bool
	AreContactForcesShownForSelectedOrHoveredAssemblies    bool
	AreContactIslandsShown                                 bool
	AreContactPointsShown                                  bool
	AreGravityForcesShownForSelectedOrHoveredAssemblies    bool
	AreJointCoordinatesShown                               bool
	AreMagnitudesShownForDrawnForcesAndTorques             bool
	AreMechanismsShown                                     bool
	AreModelCoordsShown                                    bool
	AreNonAnchorsShown                                     bool
	AreOwnersShown                                         bool
	ArePartCoordsShown                                     bool
	AreRegionsShown                                        bool
	AreSolverIslandsShown                                  bool
	AreTerrainReplicationRegionsShown                      bool
	AreTimestepsShown                                      bool
	AreUnalignedPartsShown                                 bool
	AreWorldCoordsShown                                    bool
	CollisionGeomColorByMemory                             bool
	CollisionGeomDrawOriginalParts                         bool
	CollisionGeomMatchPartTransparency                     bool
	CollisionGeomOverlayTransparency                       float64
	CollisionGeomShowCollidableParts                       bool
	CollisionGeomShowCollisionGroup                        string
	CollisionGeomShowQueryableParts                        bool
	CollisionGeomShowTouchableParts                        bool
	DisableCSGv2                                           bool
	DisableCSGv3ForPlugins                                 bool
	DrawConstraintsNetForce                                bool
	DrawContactsNetForce                                   bool
	DrawShapecast                                          bool
	DrawTotalNetForce                                      bool
	EnableForceVisualizationSmoothing                      bool
	FluidForceDrawScale                                    float64
	ForceCSGv2                                             bool
	ForceDrawScale                                         float64
	ForceVisualizationSmoothingSteps                       int
	IsInterpolationThrottleShown                           bool
	IsReceiveAgeShown                                      bool
	IsTreeShown                                            bool
	PhysicsEnvironmentalThrottle                           EnumEnviromentalPhysicsThrottle
	ShowDecompositionGeometry                              bool
	ShowFluidForcesForSelectedOrHoveredMechanisms          bool
	ShowInstanceNamesForDrawnForcesAndTorques              bool
	SolverConvergenceMetricType                            EnumSolverConvergenceMetricType
	SolverConvergenceVisualizationMode                     EnumSolverConvergenceVisualizationMode
	ThrottleAdjustTime                                     float64
	TorqueDrawScale                                        float64
	UseCSGv2                                               bool
}

type PickedFile struct {
	Object
}

type PinShortcutService struct {
	Instance
	OnPinExperienceCompleted *RBXScriptSignal
}

type PitchShiftSoundEffect struct {
	SoundEffect
	Octave float64
}

type PlaceAssetIdsService struct {
	Instance
}

type PlaceSettings struct {
	Instance
}

type PlaceStatsService struct {
	Instance
}

type PlacesService struct {
	Instance
}

type Plane struct {
	PlaneConstraint
}

type PlaneConstraint struct {
	Constraint
}

type Platform struct {
	Part
	RemoteCreateMotor6D  *RBXScriptSignal
	RemoteDestroyMotor6D *RBXScriptSignal
}

type PlatformCloudStorageService struct {
	Instance
}

type PlatformFriendsService struct {
	Instance
}

type PlatformLibraries struct {
	Instance
	RemoteRequireRequest  *RBXScriptSignal
	RemoteRequireResponse *RBXScriptSignal
}

type Player struct {
	Instance
	AccountAge                                    int
	AccountAgeReplicate                           int
	AgeChecked                                    EnumAgeCheckStatus
	AppearanceDidLoad                             bool
	AutoJumpEnabled                               bool
	CameraFieldOfView                             float64
	CameraFrustumRequested                        bool
	CameraMaxZoomDistance                         float64
	CameraMinZoomDistance                         float64
	CameraMode                                    EnumCameraMode
	CameraViewportSize                            Vector2
	CanLoadCharacterAppearance                    bool
	Character                                     *Model
	CharacterAppearance                           string
	CharacterAppearanceId                         int64
	ChararacterRegionId                           Vector3
	ChatAvailabilityStatus                        string
	ChatMode                                      EnumChatMode
	ChatPrivacyMode                               EnumChatPrivacyMode
	CloudEditCameraCoordinateFrame                CFrame
	CloudEditPlayerActive                         bool
	CountryRegionCodeReplicate                    string
	DataComplexity                                int
	DataComplexityLimit                           int
	DataReady                                     bool
	DevCameraOcclusionMode                        EnumDevCameraOcclusionMode
	DevComputerCameraMode                         EnumDevComputerCameraMovementMode
	DevComputerMovementMode                       EnumDevComputerMovementMode
	DevEnableMouseLock                            bool
	DevTouchCameraMode                            EnumDevTouchCameraMovementMode
	DevTouchMovementMode                          EnumDevTouchMovementMode
	DeviceTrustLevel                              EnumPlayerDeviceTrustLevel
	DisplayName                                   string
	FollowUserId                                  int64
	FollowUserIdReplicated                        int64
	FrustumStreaming                              EnumFrustumStreamingMode
	GameplayPaused                                bool
	Guest                                         bool
	HasRobloxSubscription                         bool
	HasVerifiedBadge                              bool
	HealthDisplayDistance                         float64
	InputLatency                                  int
	InternalCharacterAppearanceLoaded             bool
	InternalSpawnEffectPlayed                     bool
	LocaleId                                      string
	MaxSimulationRadius                           float64
	MaximumSimulationRadius                       float64
	MembershipType                                EnumMembershipType
	MembershipTypeReplicate                       EnumMembershipType
	NameDisplayDistance                           float64
	NeedRegionalFallback                          bool
	Neutral                                       bool
	OsPlatform                                    string
	PartyId                                       string
	PendingRequestedTool                          *Instance
	PlatformName                                  string
	Presence                                      EnumPlayerPresence
	RawJoinData                                   string
	ReplicationFocus                              *Instance
	RespawnLocation                               *SpawnLocation
	SimulationRadius                              float64
	SuperSafeChatReplicate                        bool
	Team                                          *Team
	TeamColor                                     BrickColor
	Teleported                                    bool
	TeleportedIn                                  bool
	ThirdPartyTextChatRestrictionStatus           EnumChatRestrictionStatus
	UnfilteredChat                                bool
	User                                          User
	UserId                                        int64
	UserIdModeReplicate                           EnumUserIdMode
	VRDevice                                      string
	VREnabled                                     bool
	VoiceChatVolume                               float64
	BlockListChanged                              *RBXScriptSignal
	CharacterAdded                                *RBXScriptSignal
	CharacterAppearanceLoaded                     *RBXScriptSignal
	CharacterRemoving                             *RBXScriptSignal
	Chatted                                       *RBXScriptSignal
	ClientLoaded                                  *RBXScriptSignal
	CloudEditSelectionChanged                     *RBXScriptSignal
	DeviceTrustLevelReplicated                    *RBXScriptSignal
	EmotesLoaded                                  *RBXScriptSignal
	FriendStatusChanged                           *RBXScriptSignal
	Idled                                         *RBXScriptSignal
	InitialSpawnPredicted                         *RBXScriptSignal
	InstancePinned                                *RBXScriptSignal
	InstanceUnpinned                              *RBXScriptSignal
	JoinAdFinished                                *RBXScriptSignal
	Kill                                          *RBXScriptSignal
	NotifyAgeCheckPassedReplicated                *RBXScriptSignal
	NotifyStreamingUnpinned                       *RBXScriptSignal
	OnTeleport                                    *RBXScriptSignal
	OnTeleportInternal                            *RBXScriptSignal
	OverrideStreamRadii                           *RBXScriptSignal
	PauseTeleports                                *RBXScriptSignal
	PlayerCharacterLoaded                         *RBXScriptSignal
	PlayerChatTranslationSettingsLocaleSetFromLua *RBXScriptSignal
	PlayerExperienceSettingsLocaleSetFromLua      *RBXScriptSignal
	RemoteFriendRequestSignal                     *RBXScriptSignal
	RemoteInsert                                  *RBXScriptSignal
	RequestStreamingPin                           *RBXScriptSignal
	RequestStreamingPinByUniqueId                 *RBXScriptSignal
	ScopeCheckInitiated                           *RBXScriptSignal
	ScriptSecurityError                           *RBXScriptSignal
	SendCameraFrustum                             *RBXScriptSignal
	SendMaxClientBandwidthBps                     *RBXScriptSignal
	ServerToClientUnfilteredChatReplicate         *RBXScriptSignal
	ServerUpdatedHead                             *RBXScriptSignal
	SetShutdownMessage                            *RBXScriptSignal
	SimulationRadiusChanged                       *RBXScriptSignal
	StatsAvailable                                *RBXScriptSignal
	StreamingPinComplete                          *RBXScriptSignal
	UnpinStreaming                                *RBXScriptSignal
	IradDebugServerReceivedIradRequest            *RBXScriptSignal
}

type PlayerData struct {
	Instance
}

type PlayerDataService struct {
	Instance
}

type PlayerEmulatorService struct {
	Instance
	CustomPoliciesEnabled        bool
	EmulatedCountryCode          string
	EmulatedGameLocale           string
	PlayerEmulationEnabled       bool
	PrerollAdEnabled             bool
	PseudolocalizationEnabled    bool
	SerializedEmulatedPolicyInfo string
	TextElongationFactor         int
}

type PlayerGui struct {
	BasePlayerGui
	CurrentScreenOrientation        EnumScreenOrientation
	InputBindingMappingsRaw         string
	ScreenOrientation               EnumScreenOrientation
	SelectionImageObject            *GuiObject
	TopbarTransparencyChangedSignal *RBXScriptSignal
}

type PlayerHydrationService struct {
	Instance
	PlayerHydration *RBXScriptSignal
}

type PlayerListConfiguration struct {
	BaseCoreGuiConfiguration
	Open bool
}

type PlayerMouse struct {
	Mouse
}

type PlayerRole struct {
	Instance
	Color    Color3
	Priority int
	Text     string
}

type PlayerScripts struct {
	Instance
	ComputerCameraMovementModeRegistered *RBXScriptSignal
	ComputerMovementModeRegistered       *RBXScriptSignal
	TouchCameraMovementModeRegistered    *RBXScriptSignal
	TouchMovementModeRegistered          *RBXScriptSignal
}

type PlayerViewService struct {
	Instance
}

type Players struct {
	Instance
	BanningEnabled                               bool
	BubbleChat                                   bool
	CharacterAutoLoads                           bool
	ClassicChat                                  bool
	LocalPlayer                                  *Player
	MaxPlayers                                   int
	MaxPlayersInternal                           int
	NumPlayers                                   int
	PreferredPlayers                             int
	PreferredPlayersInternal                     int
	RespawnTime                                  float64
	ServerGitHash                                string
	ServerLogPrefix                              string
	UseStrafingAnimations                        bool
	AdPlayingChanged                             *RBXScriptSignal
	CloudEditApplyEditsMessage                   *RBXScriptSignal
	FriendRequestEvent                           *RBXScriptSignal
	PlayerAdded                                  *RBXScriptSignal
	PlayerChatted                                *RBXScriptSignal
	PlayerConnecting                             *RBXScriptSignal
	PlayerDisconnecting                          *RBXScriptSignal
	PlayerMembershipChanged                      *RBXScriptSignal
	PlayerRejoining                              *RBXScriptSignal
	PlayerRemoving                               *RBXScriptSignal
	PromptAgeCheckRequested                      *RBXScriptSignal
	PromptGameServerAvatarReportEnrichment       *RBXScriptSignal
	PromptGameServerReportEnrichment             *RBXScriptSignal
	PromptGameServerTargetedChatReportEnrichment *RBXScriptSignal
	PromptReportServerEnrichmentAndScan          *RBXScriptSignal
	RequestCloudEditKick                         *RBXScriptSignal
	RequestCloudEditShutdown                     *RBXScriptSignal
	TeamCreateServerMessage                      *RBXScriptSignal
	UserSubscriptionStatusChanged                *RBXScriptSignal
}

type Plugin struct {
	Instance
	CollisionEnabled                  bool
	DisableUIDragDetectorDrags        bool
	GridSize                          float64
	HostDataModelType                 EnumStudioDataModelType
	HostDataModelTypeIsCurrent        bool
	IsDebuggable                      bool
	MultipleDocumentInterfaceInstance *MultipleDocumentInterfaceInstance
	UsesAssetInsertionDrag            bool
	Deactivation                      *RBXScriptSignal
	Ready                             *RBXScriptSignal
	Unloading                         *RBXScriptSignal
	ViewportDragDropped               *RBXScriptSignal
	ViewportDragEntered               *RBXScriptSignal
	ViewportDragLeft                  *RBXScriptSignal
	ProcessAssetInsertionDrag         func(assetId string, assetTypeId int, instances []*Instance) []*Instance
	ProcessAssetInsertionDrop         func() any
}

type PluginAction struct {
	Instance
	ActionId        string
	AllowBinding    bool
	Checked         bool
	DefaultShortcut string
	Enabled         bool
	StatusTip       string
	Text            string
	Visible         bool
	Triggered       *RBXScriptSignal
}

type PluginCapabilities struct {
	Instance
	Manifest string
}

type PluginConnection struct {
	Object
	Connected bool
	GroupId   string
	TargetId  string
	Type      EnumPluginConnectionTargetType
}

type PluginConnectionService struct {
	Instance
	Connected *RBXScriptSignal
}

type PluginDebugService struct {
	Instance
}

type PluginDragEvent struct {
	Instance
	Data     string
	MimeType string
	Position Vector2
	Sender   string
}

type PluginGui struct {
	LayerCollector
	Plugin              *Plugin
	Title               string
	InputBegan          *RBXScriptSignal
	InputChanged        *RBXScriptSignal
	InputEnded          *RBXScriptSignal
	MouseEnter          *RBXScriptSignal
	MouseLeave          *RBXScriptSignal
	PluginDragDropped   *RBXScriptSignal
	PluginDragEntered   *RBXScriptSignal
	PluginDragLeft      *RBXScriptSignal
	PluginDragMoved     *RBXScriptSignal
	PointerAction       *RBXScriptSignal
	WindowFocusReleased *RBXScriptSignal
	WindowFocused       *RBXScriptSignal
}

type PluginGuiService struct {
	Instance
}

type PluginManagementService struct {
	Instance
}

type PluginManager struct {
	Instance
}

type PluginManagerInterface struct {
	Instance
}

type PluginMenu struct {
	Instance
	Icon    string
	Title   string
	Visible bool
}

type PluginMouse struct {
	Mouse
	DragEnter *RBXScriptSignal
}

type PluginPolicyService struct {
	Instance
}

type PluginService struct {
	Instance
}

type PluginToolbar struct {
	Instance
}

type PluginToolbarButton struct {
	Instance
	ClickableWhenViewportHidden bool
	Enabled                     bool
	Icon                        string
	IconContent                 string
	Click                       *RBXScriptSignal
	DropdownClick               *RBXScriptSignal
}

type PointLight struct {
	Light
	Range float64
}

type PointsService struct {
	Instance
	PointsAwarded *RBXScriptSignal
}

type PolicyService struct {
	Instance
	IsLuobuServer    EnumTriStateBoolean
	LuobuWhitelisted EnumTriStateBoolean
}

type PopLatencyService struct {
	Instance
}

type Pose struct {
	PoseBase
	CFrame     CFrame
	MaskWeight float64
}

type PoseBase struct {
	Instance
	EasingDirection EnumPoseEasingDirection
	EasingStyle     EnumPoseEasingStyle
	Weight          float64
}

type PostEffect struct {
	Instance
	Enabled bool
}

type Preloaded struct {
	Instance
}

type PrismaticConstraint struct {
	SlidingBallConstraint
}

type ProceduralBehaviorSchedulerService struct {
	Instance
}

type ProceduralModel struct {
	Model
	Dirty           bool
	GenerationError string
	Generator       *ModuleScript
	Size            Vector3
}

type ProcessInstancePhysicsService struct {
	Instance
}

type ProjectService struct {
	Instance
	ContentMap                      NetAssetRef
	ContentMapCreateFolderRequested *RBXScriptSignal
	ContentMapMoveRequested         *RBXScriptSignal
	ContentMapOutcomesAcknowledged  *RBXScriptSignal
	ContentMapRemovePathRequested   *RBXScriptSignal
	ContentMapSetContentRequested   *RBXScriptSignal
	EffectivePathsChanged           *RBXScriptSignal
	MutationFailed                  *RBXScriptSignal
	PathAdded                       *RBXScriptSignal
	PathChanged                     *RBXScriptSignal
	PathMoved                       *RBXScriptSignal
	PathRemoved                     *RBXScriptSignal
}

type ProximityPrompt struct {
	Instance
	ActionText                      string
	AutoLocalize                    bool
	ClickablePrompt                 bool
	CollisionGroup                  string
	Enabled                         bool
	Exclusivity                     EnumProximityPromptExclusivity
	GamepadKeyCode                  EnumKeyCode
	HoldDuration                    float64
	KeyboardKeyCode                 EnumKeyCode
	MaxActivationDistance           float64
	MaxIndicatorDistance            float64
	ObjectText                      string
	RequiresLineOfSight             bool
	RootLocalizationTable           *LocalizationTable
	Style                           EnumProximityPromptStyle
	UIOffset                        Vector2
	ButtonHoldBeganActionReplicated *RBXScriptSignal
	ButtonHoldEndedActionReplicated *RBXScriptSignal
	IndicatorHidden                 *RBXScriptSignal
	IndicatorShown                  *RBXScriptSignal
	PromptButtonHoldBegan           *RBXScriptSignal
	PromptButtonHoldEnded           *RBXScriptSignal
	PromptHidden                    *RBXScriptSignal
	PromptShown                     *RBXScriptSignal
	TriggerEnded                    *RBXScriptSignal
	TriggerEndedActionReplicated    *RBXScriptSignal
	Triggered                       *RBXScriptSignal
	TriggeredActionReplicated       *RBXScriptSignal
}

type ProximityPromptService struct {
	Instance
	Enabled               bool
	MaxIndicatorsVisible  int
	MaxPromptsVisible     int
	IndicatorHidden       *RBXScriptSignal
	IndicatorShown        *RBXScriptSignal
	PromptButtonHoldBegan *RBXScriptSignal
	PromptButtonHoldEnded *RBXScriptSignal
	PromptHidden          *RBXScriptSignal
	PromptShown           *RBXScriptSignal
	PromptTriggerEnded    *RBXScriptSignal
	PromptTriggered       *RBXScriptSignal
}

type PublishService struct {
	Instance
}

type PyramidHandleAdornment struct {
	HandleAdornment
	DoubleSided bool
	Height      float64
	Shading     EnumAdornShading
	Sides       int
	Size        float64
}

type QWidgetPluginGui struct {
	PluginGui
	CloseButtonEnabled bool
}

type QueueMessage struct {
	Instance
	Id              string
	IsFinalDelivery bool
	Key             string
	PublishedAt     int64
}

type QueueService struct {
	Instance
}

type RTAnimationTracker struct {
	Instance
	Active                   bool
	EnableFallbackAudioInput bool
	SessionName              string
	TrackerMode              EnumTrackerMode
	TrackerType              EnumTrackerType
	TrackerError             *RBXScriptSignal
	TrackerPrompt            *RBXScriptSignal
}

type RayValue struct {
	ValueBase
	Value   Ray
	Changed *RBXScriptSignal
}

type RbxAnalyticsService struct {
	Instance
}

type RealtimeMedia struct {
	Instance
	AudioInputActive    bool
	ForwardInput        bool
	IsConnected         bool
	IsConnectionWeak    bool
	AudioInputRequested *RBXScriptSignal
	Disconnected        *RBXScriptSignal
	OnMessage           *RBXScriptSignal
	WiringChanged       *RBXScriptSignal
}

type RecommendationPages struct {
	Pages
}

type RecommendationService struct {
	Instance
}

type ReflectionMetadata struct {
	Instance
}

type ReflectionMetadataCallbacks struct {
	Instance
}

type ReflectionMetadataClass struct {
	ReflectionMetadataItem
	ExplorerImageIndex int
	ExplorerOrder      int
	Insertable         bool
	PreferredParent    string
	ServiceVisibility  EnumServiceVisibility
}

type ReflectionMetadataClasses struct {
	Instance
}

type ReflectionMetadataEnum struct {
	ReflectionMetadataItem
}

type ReflectionMetadataEnumItem struct {
	ReflectionMetadataItem
}

type ReflectionMetadataEnums struct {
	Instance
}

type ReflectionMetadataEvents struct {
	Instance
}

type ReflectionMetadataFunctions struct {
	Instance
}

type ReflectionMetadataItem struct {
	Instance
	Browsable       bool
	ClassCategory   string
	ClientOnly      bool
	Constraint      string
	Deprecated      bool
	EditingDisabled bool
	EditorType      string
	FFlag           string
	IsBackend       bool
	PropertyOrder   int
	ScriptContext   string
	ServerOnly      bool
	SliderScaling   string
	UIMaximum       float64
	UIMinimum       float64
	UINumTicks      float64
}

type ReflectionMetadataMember struct {
	ReflectionMetadataItem
}

type ReflectionMetadataProperties struct {
	Instance
}

type ReflectionMetadataYieldFunctions struct {
	Instance
}

type ReflectionService struct {
	Instance
}

type RelativeGui struct {
	GuiObject
}

type RemoteCommandService struct {
	Instance
	CommandSentFromStudio        *RBXScriptSignal
	OneshotCommandErrorFromRcc   *RBXScriptSignal
	OneshotCommandResultFromRcc  *RBXScriptSignal
	OneshotCommandSentFromStudio *RBXScriptSignal
	StandardOutMessageFromRcc    *RBXScriptSignal
	StopSentFromStudio           *RBXScriptSignal
	UpdateSentFromRcc            *RBXScriptSignal
	UpdateSentFromStudio         *RBXScriptSignal
}

type RemoteCursorService struct {
	Instance
	BroadcastRemoteCursorPositions                 *RBXScriptSignal
	BroadcastRemoteCursorPositionsWithConnectionId *RBXScriptSignal
	RequestAllRemoteCursorPositionForScript        *RBXScriptSignal
	RequestAllRemoteCursorPositionForScriptWithUri *RBXScriptSignal
	UpdateClientRemoteCursorPosition               *RBXScriptSignal
	UpdateClientRemoteCursorPositionWithUri        *RBXScriptSignal
}

type RemoteDebuggerServer struct {
	Instance
}

type RemoteEvent struct {
	BaseRemoteEvent
	OnClientEvent       *RBXScriptSignal
	OnRemoteServerEvent *RBXScriptSignal
	OnServerEvent       *RBXScriptSignal
}

type RemoteFunction struct {
	Instance
	RemoteOnInvokeClient  *RBXScriptSignal
	RemoteOnInvokeError   *RBXScriptSignal
	RemoteOnInvokeServer  *RBXScriptSignal
	RemoteOnInvokeSuccess *RBXScriptSignal
	OnClientInvoke        func(arguments any) any
	OnServerInvoke        func(player *Player, arguments any) any
}

type RenderSettings struct {
	Instance
	AutoFRMLevel            int
	EagerBulkExecution      bool
	EditQualityLevel        EnumQualityLevel
	EnableFRM               bool
	Enable_VR_Mode          bool
	ExportMergeByMaterial   bool
	FrameRateManager        EnumFramerateManagerMode
	GraphicsMode            EnumGraphicsMode
	MeshCacheSize           int
	MeshPartDetailLevel     EnumMeshPartDetailLevel
	QualityLevel            EnumQualityLevel
	ReloadAssets            bool
	RenderCSGTrianglesDebug bool
	ShowBoundingBoxes       bool
	ViewMode                EnumViewMode
}

type RenderingTest struct {
	Instance
	CFrame                          CFrame
	ComparisonDiffThreshold         int
	ComparisonMethod                EnumRenderingTestComparisonMethod
	ComparisonPsnrThreshold         float64
	Description                     string
	FieldOfView                     float64
	Orientation                     Vector3
	PerfTest                        bool
	Position                        Vector3
	QualityAuto                     bool
	QualityLevel                    int
	RenderingTestFrameCount         int
	ShouldSkip                      bool
	Ticket                          string
	Timeout                         int
	TestFramesCountdownAboutToStart *RBXScriptSignal
}

type ReplicatedFirst struct {
	Instance
	DefaultLoadingGuiRemoved      *RBXScriptSignal
	FinishedReplicating           *RBXScriptSignal
	RemoveDefaultLoadingGuiSignal *RBXScriptSignal
}

type ReplicatedStorage struct {
	Instance
}

type RequestOrchestratorService struct {
	Instance
	BatchCreated          *RBXScriptSignal
	BatchExhausted        *RBXScriptSignal
	BatchResponseReceived *RBXScriptSignal
	BatchRetrying         *RBXScriptSignal
	BatchSent             *RBXScriptSignal
	CacheHit              *RBXScriptSignal
	CacheItemAdded        *RBXScriptSignal
	JitterStarted         *RBXScriptSignal
	OperationCoalesced    *RBXScriptSignal
	OperationEnqueued     *RBXScriptSignal
}

type ReverbSoundEffect struct {
	SoundEffect
	DecayTime float64
	Density   float64
	Diffusion float64
	DryLevel  float64
	WetLevel  float64
}

type RibbonNotificationService struct {
	Instance
	AllNotificationsReadFromRibbon *RBXScriptSignal
	NewNotificationFromRibbon      *RBXScriptSignal
	NotificationReadFromRibbon     *RBXScriptSignal
	ToggleNotificationTray         *RBXScriptSignal
}

type RigidConstraint struct {
	Constraint
	EnableSkinning bool
}

type RobloxPluginGuiService struct {
	Instance
}

type RobloxReplicatedStorage struct {
	Instance
}

type RobloxSerializableInstance struct {
	Instance
	Data string
}

type RobloxServerStorage struct {
	Instance
}

type RocketPropulsion struct {
	BodyMover
	Active        bool
	CartoonFactor float64
	MaxSpeed      float64
	MaxThrust     float64
	MaxTorque     Vector3
	Target        *BasePart
	TargetOffset  Vector3
	TargetRadius  float64
	ThrustD       float64
	ThrustP       float64
	TurnD         float64
	TurnP         float64
	ReachedTarget *RBXScriptSignal
}

type RodConstraint struct {
	Constraint
	CurrentDistance float64
	Length          float64
	LimitAngle0     float64
	LimitAngle1     float64
	LimitsEnabled   bool
	Thickness       float64
}

type RolloutValidation struct {
	Instance
	AdditionalFluffOne        int
	AdditionalFluffThree      float64
	AdditionalFluffTwo        bool
	CreationVersion           int
	FirstBinaryExpectedValue  string
	FirstBinaryString         string
	FirstSharedExpectedValue  string
	FirstSharedString         SharedString
	GenerationStrategy        int
	SecondBinaryExpectedValue string
	SecondBinaryString        string
	SecondSharedExpectedValue string
	SecondSharedString        SharedString
	ThirdBinaryExpectedValue  string
	ThirdBinaryString         string
	ThirdSharedExpectedValue  string
	ThirdSharedString         SharedString
}

type RolloutValidationService struct {
	Instance
}

type RomarkRbxAnalyticsService struct {
	Instance
}

type RomarkService struct {
	Instance
	RomarkEndOfTest *RBXScriptSignal
}

type RootImportData struct {
	BaseImportData
	AddModelToInventory     bool
	Anchored                bool
	AnimationIdForRestPose  float64
	ExistingPackageId       string
	FileDimensions          Vector3
	ImportAsModelAsset      bool
	ImportAsPackage         bool
	InsertInWorkspace       bool
	InsertWithScenePosition bool
	InvertNegativeFaces     bool
	KeepZeroInfluenceBones  bool
	MergeMeshes             bool
	PhysicalConstraintType  EnumPhysicalConstraintType
	PolygonCount            float64
	PreferredUploadId       int64
	RestPose                EnumRestPose
	RigScale                EnumRigScale
	RigType                 EnumRigType
	RigVisualization        bool
	ScaleFactor             float64
	ScaleUnit               EnumMeshScaleUnit
	UseSceneOriginAsPivot   bool
	UsesCages               bool
	VersionedAssetId        int64
	WorldForward            EnumNormalId
	WorldUp                 EnumNormalId
}

type RopeConstraint struct {
	Constraint
	CurrentDistance     float64
	Length              float64
	Restitution         float64
	Thickness           float64
	WinchEnabled        bool
	WinchForce          float64
	WinchResponsiveness float64
	WinchSpeed          float64
	WinchTarget         float64
}

type Rotate struct {
	JointInstance
}

type RotateP struct {
	DynamicRotate
}

type RotateV struct {
	DynamicRotate
}

type RotationCurve struct {
	Instance
	Length         int
	ValuesAndTimes string
}

type RtMessagingService struct {
	Instance
}

type RunService struct {
	Instance
	ClientGitHash           string
	FrameNumber             int64
	RunState                EnumRunState
	Heartbeat               *RBXScriptSignal
	Misprediction           *RBXScriptSignal
	PostSimulation          *RBXScriptSignal
	PreAnimation            *RBXScriptSignal
	PreRender               *RBXScriptSignal
	PreSimulation           *RBXScriptSignal
	RenderStepped           *RBXScriptSignal
	RobloxGuiFocusedChanged *RBXScriptSignal
	Rollback                *RBXScriptSignal
	Stepped                 *RBXScriptSignal
}

type RunningAverageItemDouble struct {
	StatsItem
}

type RunningAverageItemInt struct {
	StatsItem
}

type RunningAverageTimeIntervalItem struct {
	StatsItem
}

type RuntimeContentService struct {
	Instance
	RuntimeContentFail  *RBXScriptSignal
	RuntimeContentQuery *RBXScriptSignal
	RuntimeContentShare *RBXScriptSignal
}

type RuntimeScriptService struct {
	Instance
}

type SafetyService struct {
	Instance
	IsCaptureModeForReport bool
	FSTriggeredSignal      *RBXScriptSignal
	ScreenshotContentReady *RBXScriptSignal
	ScreenshotUploaded     *RBXScriptSignal
}

type SceneAnalysisService struct {
	Instance
}

type SceneSnapshot struct {
	Object
}

type ScreenGui struct {
	LayerCollector
	ClipToDeviceSafeArea       bool
	DisplayOrder               int
	IgnoreGuiInset             bool
	IgnoresTitleBarReservation bool
	OnTopOfCoreBlur            bool
	SafeAreaCompatibility      EnumSafeAreaCompatibility
	ScreenInsets               EnumScreenInsets
}

type ScreenshotCapture struct {
	Capture
}

type ScreenshotHud struct {
	Instance
	CameraButtonIcon             string
	CameraButtonIconContent      string
	CameraButtonPosition         UDim2
	CloseButtonPosition          UDim2
	CloseWhenScreenshotTaken     bool
	ExperienceNameOverlayEnabled bool
	HideCoreGuiForCaptures       bool
	HidePlayerGuiForCaptures     bool
	OverlayFont                  EnumFont
	UsernameOverlayEnabled       bool
	Visible                      bool
}

type Script struct {
	BaseScript
	Source string
}

type ScriptBuilder struct {
	Instance
}

type ScriptChangeService struct {
	Instance
	ScriptAdded           *RBXScriptSignal
	ScriptBeingRemoved    *RBXScriptSignal
	ScriptChanged         *RBXScriptSignal
	ScriptFullNameChanged *RBXScriptSignal
	ScriptSourceChanged   *RBXScriptSignal
}

type ScriptCloneWatcher struct {
	Instance
}

type ScriptCloneWatcherHelper struct {
	Instance
}

type ScriptCommitService struct {
	Instance
}

type ScriptContext struct {
	Instance
	ScriptsDisabled bool
	Error           *RBXScriptSignal
	ErrorDetailed   *RBXScriptSignal
}

type ScriptDebugger struct {
	Instance
	CoreScriptIdentifier string
	CurrentLine          int
	IsDebugging          bool
	IsPaused             bool
	Script               *Instance
	ScriptGuid           string
	BreakpointAdded      *RBXScriptSignal
	BreakpointRemoved    *RBXScriptSignal
	EncounteredBreak     *RBXScriptSignal
	Resuming             *RBXScriptSignal
	WatchAdded           *RBXScriptSignal
	WatchRemoved         *RBXScriptSignal
}

type ScriptDebuggerService struct {
	Instance
	Resumed   *RBXScriptSignal
	OnStopped func(stopped map[string]any) map[string]any
}

type ScriptDiagnosticsService struct {
	Instance
	ActiveDocumentChanged *RBXScriptSignal
	DiagnosticsChanged    *RBXScriptSignal
}

type ScriptDocument struct {
	Instance
	SelectionChanged *RBXScriptSignal
	ViewportChanged  *RBXScriptSignal
}

type ScriptEditorService struct {
	Instance
	ActiveScriptDocumentChanged *RBXScriptSignal
	TextDocumentDidChange       *RBXScriptSignal
	TextDocumentDidClose        *RBXScriptSignal
	TextDocumentDidOpen         *RBXScriptSignal
}

type ScriptProfilerService struct {
	Instance
	OnNewData         *RBXScriptSignal
	RequestData       *RBXScriptSignal
	SetProfilingState *RBXScriptSignal
}

type ScriptRegistrationService struct {
	Instance
}

type ScriptRuntime struct {
	Instance
}

type ScriptScannerService struct {
	Instance
	MoveScriptsCompleted         *RBXScriptSignal
	RequestKnownScriptGuids      *RBXScriptSignal
	RequestMoveSuspiciousScripts *RBXScriptSignal
	SendKnownScriptGuids         *RBXScriptSignal
}

type ScriptService struct {
	Instance
}

type ScrollingFrame struct {
	GuiObject
	AbsoluteCanvasSize         Vector2
	AbsoluteWindowSize         Vector2
	AutomaticCanvasSize        EnumAutomaticSize
	BottomImage                string
	BottomImageContent         string
	CanvasPosition             Vector2
	CanvasSize                 UDim2
	DraggingScrollBar          EnumDraggingScrollBar
	ElasticBehavior            EnumElasticBehavior
	HorizontalBarRect          Rect
	HorizontalScrollBarInset   EnumScrollBarInset
	MaxCanvasPosition          Vector2
	MidImage                   string
	MidImageContent            string
	ScrollBarImageColor3       Color3
	ScrollBarImageTransparency float64
	ScrollBarThickness         int
	ScrollRate                 float64
	ScrollVelocity             Vector2
	ScrollingDirection         EnumScrollingDirection
	ScrollingEnabled           bool
	SmoothScroll               bool
	TopImage                   string
	TopImageContent            string
	VerticalBarRect            Rect
	VerticalScrollBarInset     EnumScrollBarInset
	VerticalScrollBarPosition  EnumVerticalScrollBarPosition
}

type Seat struct {
	Part
	Disabled              bool
	Occupant              *Humanoid
	RemoteCreateSeatWeld  *RBXScriptSignal
	RemoteDestroySeatWeld *RBXScriptSignal
}

type Selection struct {
	Instance
	ActiveInstance              *Instance
	RenderMode                  EnumSelectionRenderMode
	SelectionBoxThickness       float64
	SelectionLineThickness      int
	SelectionThickness          float64
	ShowActiveInstanceHighlight bool
	SelectionChanged            *RBXScriptSignal
	SelectionChangedThisFrame   *RBXScriptSignal
}

type SelectionBox struct {
	InstanceAdornment
	LineThickness       float64
	StudioSelectionBox  bool
	SurfaceColor        BrickColor
	SurfaceColor3       Color3
	SurfaceTransparency float64
}

type SelectionHighlightManager struct {
	Instance
}

type SelectionLasso struct {
	GuiBase3d
	Humanoid *Humanoid
}

type SelectionPartLasso struct {
	SelectionLasso
	Part *BasePart
}

type SelectionPointLasso struct {
	SelectionLasso
	Point Vector3
}

type SelectionSphere struct {
	PVAdornment
	SurfaceColor        BrickColor
	SurfaceColor3       Color3
	SurfaceTransparency float64
}

type SelfViewConfiguration struct {
	BaseCoreGuiConfiguration
	Open bool
}

type SensorBase struct {
	Instance
	UpdateType            EnumSensorUpdateType
	OnSensorOutputChanged *RBXScriptSignal
}

type SerializationService struct {
	Instance
}

type ServerReplicator struct {
	NetworkReplicator
}

type ServerScriptService struct {
	Instance
	LoadStringEnabled bool
}

type ServerStorage struct {
	Instance
}

type ServiceProvider struct {
	Instance
	Close           *RBXScriptSignal
	CloseLate       *RBXScriptSignal
	ServiceAdded    *RBXScriptSignal
	ServiceRemoving *RBXScriptSignal
}

type ServiceVisibilityService struct {
	Instance
	HiddenServices           string
	VisibleServices          string
	ServiceVisibilityChanged *RBXScriptSignal
}

type SessionCheckService struct {
	Instance
}

type SessionService struct {
	Instance
	SessionChanged *RBXScriptSignal
}

type SessionStorage struct {
	Instance
}

type SharedTableRegistry struct {
	Instance
}

type Shirt struct {
	Clothing
	ShirtTemplate        string
	ShirtTemplateContent string
}

type ShirtGraphic struct {
	CharacterAppearance
	Color3         Color3
	Graphic        string
	TextureContent string
}

type SkateboardController struct {
	Controller
	Steer       float64
	Throttle    float64
	AxisChanged *RBXScriptSignal
}

type SkateboardPlatform struct {
	Part
	Controller           *SkateboardController
	ControllingHumanoid  *Humanoid
	MoveState            EnumMoveState
	Steer                int
	StickyWheels         bool
	Throttle             int
	Equipped             *RBXScriptSignal
	MoveStateChanged     *RBXScriptSignal
	RemoteCreateMotor6D  *RBXScriptSignal
	RemoteDestroyMotor6D *RBXScriptSignal
	Unequipped           *RBXScriptSignal
}

type Skin struct {
	CharacterAppearance
	SkinColor BrickColor
}

type Sky struct {
	Instance
	CelestialBodiesShown bool
	MoonAngularSize      float64
	MoonTextureContent   string
	MoonTextureId        string
	SkyboxBackContent    string
	SkyboxBk             string
	SkyboxDn             string
	SkyboxDownContent    string
	SkyboxFrontContent   string
	SkyboxFt             string
	SkyboxLeftContent    string
	SkyboxLf             string
	SkyboxOrientation    Vector3
	SkyboxRightContent   string
	SkyboxRt             string
	SkyboxUp             string
	SkyboxUpContent      string
	StarCount            int
	SunAngularSize       float64
	SunTextureContent    string
	SunTextureId         string
}

type SlidingBallConstraint struct {
	Constraint
	ActuatorType                    EnumActuatorType
	CurrentPosition                 float64
	LimitsEnabled                   bool
	LinearResponsiveness            float64
	LowerLimit                      float64
	MotorMaxAcceleration            float64
	MotorMaxForce                   float64
	Restitution                     float64
	ServoMaxForce                   float64
	Size                            float64
	SoftlockServoUponReachingTarget bool
	Speed                           float64
	TargetPosition                  float64
	UpperLimit                      float64
	Velocity                        float64
}

type SlimAnimationDataEntity struct {
	Instance
	BoneParentIndices           string
	EntityScale                 float64
	EntitySource                *Instance
	Handle                      int
	IsSlimEnabled               bool
	NumBones                    int
	RootIndex                   int
	SlimInstanceHashes          string
	SlimReplicationTimestampSec float64
}

type SlimAnimationReplicationService struct {
	Instance
}

type SlimContentProvider struct {
	CacheableContentProvider
}

type SlimDebugSettings struct {
	Instance
}

type SlimReplicationService struct {
	Instance
	ServerUpdateEntities *RBXScriptSignal
}

type SlimService struct {
	Instance
}

type Smoke struct {
	Instance
	Color                     Color3
	Enabled                   bool
	LocalTransparencyModifier float64
	Opacity                   float64
	RiseVelocity              float64
	Size                      float64
	TimeScale                 float64
	Opacity_xml               float64
	RiseVelocity_xml          float64
	Size_xml                  float64
}

type SmoothVoxelsUpgraderService struct {
	Instance
	Status *RBXScriptSignal
}

type Snap struct {
	JointInstance
}

type SocialService struct {
	Instance
	CallInviteStateChanged        *RBXScriptSignal
	GameInvitePromptClosed        *RBXScriptSignal
	IrisInviteInitiated           *RBXScriptSignal
	OpenShareSheetWithLink        *RBXScriptSignal
	PhoneBookPromptClosed         *RBXScriptSignal
	PlayerPartyDataChanged        *RBXScriptSignal
	PromptInviteRequested         *RBXScriptSignal
	PromptIrisInviteRequested     *RBXScriptSignal
	SelfViewHidden                *RBXScriptSignal
	SelfViewVisible               *RBXScriptSignal
	ShareSheetClosed              *RBXScriptSignal
	ShowPromptFeedbackSubmission  *RBXScriptSignal
	ShowPromptFeedbackUnavailable *RBXScriptSignal
	ShowPromptRsvpToEvent         *RBXScriptSignal
	ShowRateExperiencePrompt      *RBXScriptSignal
	OnCallInviteInvoked           func(tag string, callParticipantIds []any) *Instance
}

type SolidModelContentProvider struct {
	CacheableContentProvider
}

type Sound struct {
	Instance
	AcousticSimulationEnabled     bool
	AssetRepresentation           EnumAssetRepresentation
	AudioContent                  string
	ChannelCount                  int
	EmitterSize                   float64
	IsLoaded                      bool
	IsPaused                      bool
	IsPlaying                     bool
	IsSpatial                     bool
	LoopRegion                    NumberRange
	Looped                        bool
	MaxDistance                   float64
	MinDistance                   float64
	Pitch                         float64
	PlayOnRemove                  bool
	PlaybackLoudness              float64
	PlaybackRegion                NumberRange
	PlaybackRegionsEnabled        bool
	PlaybackSpeed                 float64
	Playing                       bool
	PlayingReplicator             bool
	RollOffGain                   float64
	RollOffMaxDistance            float64
	RollOffMinDistance            float64
	RollOffMode                   EnumRollOffMode
	SoundGroup                    *SoundGroup
	SoundId                       string
	TimeLength                    float64
	TimePosition                  float64
	TimePositionReplicator        float64
	UsageContextPermission        EnumUsageContext
	Volume                        float64
	XmlRead_MaxDistance_3         float64
	XmlRead_MinDistance_3         float64
	DidLoop                       *RBXScriptSignal
	Ended                         *RBXScriptSignal
	Loaded                        *RBXScriptSignal
	Paused                        *RBXScriptSignal
	Played                        *RBXScriptSignal
	PlayingUpdatedFromClient      *RBXScriptSignal
	PlayingUpdatedFromServer      *RBXScriptSignal
	Resumed                       *RBXScriptSignal
	Stopped                       *RBXScriptSignal
	TimePositionUpdatedFromClient *RBXScriptSignal
	TimePositionUpdatedFromServer *RBXScriptSignal
	PlaybackActionSync            *RBXScriptSignal
}

type SoundEffect struct {
	Instance
	Enabled  bool
	Priority int
}

type SoundGroup struct {
	Instance
	Volume float64
}

type SoundService struct {
	Instance
	AcousticSimulationEnabled        bool
	AmbientReverb                    EnumReverbType
	AudioApiByDefault                EnumRolloutState
	CharacterSoundsUseNewApi         EnumRolloutState
	DefaultListenerLocation          EnumListenerLocation
	DiffractionEnabled               bool
	DistanceFactor                   float64
	DopplerScale                     float64
	IsNewExpForAudioApiByDefault     bool
	ListenerCFrame                   CFrame
	ListenerObject                   *Instance
	ListenerType                     EnumListenerType
	OcclusionEnabled                 bool
	RespectFilteringEnabled          bool
	ReverbEnabled                    bool
	RolloffScale                     float64
	VolumetricAudio                  EnumVolumetricAudio
	AudioDeviceInputAdded            *RBXScriptSignal
	AudioInstanceAdded               *RBXScriptSignal
	ClientLoggedEvent                *RBXScriptSignal
	DeviceListChanged                *RBXScriptSignal
	OpenAttenuationCurveEditorSignal *RBXScriptSignal
	OpenAudioCompressorEditorSignal  *RBXScriptSignal
	OpenAudioEqualizerEditorSignal   *RBXScriptSignal
	OpenDirectionalCurveEditorSignal *RBXScriptSignal
	RequestSttPlatformToken          *RBXScriptSignal
	SttPlatformToken                 *RBXScriptSignal
}

type SoundShimService struct {
	Instance
}

type Sparkles struct {
	Instance
	Color                     Color3
	Enabled                   bool
	LocalTransparencyModifier float64
	SparkleColor              Color3
	TimeScale                 float64
}

type SpawnLocation struct {
	Part
	AllowTeamChangeOnTouch bool
	Duration               int
	Enabled                bool
	Neutral                bool
	TeamColor              BrickColor
}

type SpawnerService struct {
	Instance
}

type SpecialMesh struct {
	FileMesh
	MeshType EnumMeshType
}

type SphereHandleAdornment struct {
	HandleAdornment
	DoubleSided bool
	Radius      float64
	Shading     EnumAdornShading
}

type SpotLight struct {
	Light
	Angle float64
	Face  EnumNormalId
	Range float64
}

type SpringConstraint struct {
	Constraint
	Coils         float64
	CurrentLength float64
	Damping       float64
	FreeLength    float64
	LimitsEnabled bool
	MaxForce      float64
	MaxLength     float64
	MinLength     float64
	Radius        float64
	Stiffness     float64
	Thickness     float64
}

type StackFrame struct {
	Instance
	FrameId   int
	FrameName string
	FrameType EnumDebuggerFrameType
	Globals   *DebuggerVariable
	Line      int
	Locals    *DebuggerVariable
	Populated bool
	Script    string
	Upvalues  *DebuggerVariable
}

type StandalonePluginScripts struct {
	Instance
}

type StandardPages struct {
	Pages
}

type StandardQueue struct {
	Instance
}

type StartPageService struct {
	Instance
	ImageImportedSignal                     *RBXScriptSignal
	LocalGamesFromRegistryUpdatedSignal     *RBXScriptSignal
	RecentApiGamesFromRegistryUpdatedSignal *RBXScriptSignal
}

type StarterCharacterScripts struct {
	StarterPlayerScripts
}

type StarterGear struct {
	Instance
	Loaded bool
}

type StarterGui struct {
	BasePlayerGui
	ClipsDescendantsSupportsRotation                   EnumRolloutState
	InteractionMode                                    EnumUIInteractionMode
	ProcessUserInput                                   bool
	ResetPlayerGuiOnSpawn                              bool
	RtlTextSupport                                     EnumRtlTextSupport
	ScreenOrientation                                  EnumScreenOrientation
	ShowDevelopmentGui                                 bool
	StudioDefaultStyleSheet                            *StyleSheet
	StudioInsertWidgetLayerCollectorAutoLinkStyleSheet *StyleSheet
	VirtualCursorMode                                  EnumVirtualCursorMode
	CoreGuiChangedSignal                               *RBXScriptSignal
}

type StarterPack struct {
	Instance
}

type StarterPlayer struct {
	Instance
	AllowCustomAnimations                bool
	AutoJumpEnabled                      bool
	AvatarJointUpgrade                   EnumRolloutState
	AvatarJointUpgrade_SerializedRollout EnumRolloutState
	CameraMaxZoomDistance                float64
	CameraMinZoomDistance                float64
	CameraMode                           EnumCameraMode
	CharacterBreakJointsOnDeath          bool
	CharacterJumpHeight                  float64
	CharacterJumpPower                   float64
	CharacterMaxSlopeAngle               float64
	CharacterUseJumpPower                bool
	CharacterWalkSpeed                   float64
	ClassicDeath                         bool
	CreateDefaultPlayerModule            bool
	DevCameraOcclusionMode               EnumDevCameraOcclusionMode
	DevComputerCameraMovementMode        EnumDevComputerCameraMovementMode
	DevComputerMovementMode              EnumDevComputerMovementMode
	DevTouchCameraMovementMode           EnumDevTouchCameraMovementMode
	DevTouchMovementMode                 EnumDevTouchMovementMode
	EnableDynamicHeads                   EnumLoadDynamicHeads
	EnableMouseLockOption                bool
	GameSettingsAvatar                   EnumGameAvatarType
	GameSettingsR15Collision             EnumR15CollisionType
	HealthDisplayDistance                float64
	LoadCharacterAppearance              bool
	LoadCharacterLayeredClothing         EnumLoadCharacterLayeredClothing
	LoadCharacterLayeredClothing_        EnumLoadCharacterLayeredClothing
	LuaCharacterController               EnumCharacterControlMode
	NameDisplayDistance                  float64
	PlaceAvatarRules                     *Instance
	PlayerModuleStatus                   int
	UseImprovedCharacterEvents           EnumRolloutState
	UserEmotesEnabled                    bool
}

type StarterPlayerScripts struct {
	Instance
}

type StartupMessageService struct {
	Instance
}

type StateMachineDefinition struct {
	Instance
	NodeId string
}

type StateMachineTransitionDefinition struct {
	Instance
	From         *Instance
	Priority     int
	To           *Instance
	TransitionId string
}

type Stats struct {
	Instance
	ContactsCount         int
	DataReceiveKbps       float64
	DataSendKbps          float64
	FrameTime             float64
	HeartbeatTime         float64
	HeartbeatTimeMs       float64
	InstanceCount         int
	MemoryTrackingEnabled bool
	MovingPrimitivesCount int
	PhysicsReceiveKbps    float64
	PhysicsSendKbps       float64
	PhysicsStepTime       float64
	PhysicsStepTimeMs     float64
	PrimitivesCount       int
	RenderCPUFrameTime    float64
	RenderGPUFrameTime    float64
	SceneDrawcallCount    int
	SceneTriangleCount    int
	ShadowsDrawcallCount  int
	ShadowsTriangleCount  int
	UI2DDrawcallCount     int
	UI2DTriangleCount     int
	UI3DDrawcallCount     int
	UI3DTriangleCount     int
}

type StatsItem struct {
	Instance
	DisplayName string
}

type Status struct {
	Model
}

type StopWatchReporter struct {
	Instance
}

type StringValue struct {
	ValueBase
	Value   string
	Changed *RBXScriptSignal
}

type Studio struct {
	Instance
	ActionOnAutoResumeSync                       EnumActionOnAutoResumeSync
	ActionOnStopSync                             EnumActionOnStopSync
	Active_Color                                 Color3
	Active_Hover_Over_Color                      Color3
	Allow_Local_Plugins_To_Create_Assets         bool
	Always_Save_Script_Changes                   bool
	Animate_Hover_Over                           bool
	Animation_Skeleton_Scale                     float64
	Animation_Skeleton_Transparency              float64
	AutoPlayAnimatedImages                       bool
	AutoResumeSyncOnPlaceOpen                    bool
	AutoUpdateEnabled                            bool
	Auto_Clean_Empty_Line                        bool
	Auto_Closing_Brackets                        bool
	Auto_Closing_Quotes                          bool
	Auto_Delete_Closing_Brackets_and_Quotes      bool
	Auto_Indent_Rule                             EnumAutoIndentRule
	Auto_Recovery_Enabled                        bool
	Auto_Recovery_Interval_Minutes               int
	AutocompleteAcceptanceBehavior               EnumCompletionAcceptanceBehavior
	Automatically_trigger_AI_Code_Completion     bool
	Background_Color                             Color3
	Basic_Objects_Display_Mode                   EnumListDisplayMode
	Bool_Color                                   Color3
	Bracket_Color                                Color3
	Built_in_Function_Color                      Color3
	CameraAltLeftMouseToRotate                   bool
	CameraFocusFillPercent                       float64
	CameraKeyMoveSmoothing                       bool
	CameraLogarithmicZoom                        bool
	CameraMode                                   EnumStudioCameraMode
	CameraMouseMultiplier                        float64
	CameraNavigationModel                        EnumCameraNavigationModel
	CameraNavigationModelLocked                  bool
	CameraRotateCursorLock                       EnumCameraRotateCursorLock
	CameraRotateShiftFactor                      float64
	CameraShiftFactor                            float64
	CameraTweenFocus                             bool
	CameraZoomStep                               float64
	CameraZoomToMousePosition                    bool
	Camera_Mouse_Wheel_Speed                     float64
	Camera_Orbit_Speed                           float64
	Camera_Pan_Speed                             float64
	Camera_Shift_Speed                           float64
	Camera_Speed                                 float64
	Camera_Speed_Adjust_Binding                  EnumCameraSpeedAdjustBinding
	Camera_Zoom_to_Mouse_Position                bool
	Clear_Output_On_Start                        bool
	CommandBarEnterExec                          bool
	CommandBarFont                               any
	CommandBarHistoryLen                         int
	CommandBarLocalState                         bool
	Comment_Color                                Color3
	Current_Line_Highlight_Color                 Color3
	Debugger_Current_Line_Color                  Color3
	Debugger_Error_Line_Color                    Color3
	DefaultInstancesDir                          any
	DefaultScriptSyncFileType                    EnumDefaultScriptSyncFileType
	DeprecatedObjectsShown                       bool
	DisplayLanguage                              string
	Doc_View_Code_Background_Color               Color3
	DraggerActiveColor                           Color3
	DraggerLengthFactor                          float64
	DraggerMajorGridIncrement                    int
	DraggerMaxSoftSnaps                          int
	DraggerPassiveColor                          Color3
	DraggerScaleFactor                           float64
	DraggerShowAxisTicks                         bool
	DraggerShowDraggedPoint                      bool
	DraggerShowHoverRuler                        bool
	DraggerShowMeasurement                       bool
	DraggerShowNegativeAxes                      bool
	DraggerShowPlanes                            bool
	DraggerShowTargetSnap                        bool
	DraggerShowTrackball                         bool
	DraggerShowWhileDragging                     bool
	DraggerSoftSnapMarginFactor                  float64
	DraggerSummonMarginFactor                    float64
	DraggerTiltRotateDuration                    float64
	EnableCodeAssist                             bool
	EnableFindOnType                             bool
	EnableIndentationRulers                      bool
	EnableOnTypeAutocomplete                     bool
	EnableOvertypeMode                           bool
	EnableSelectionTooltips                      bool
	EnableStudioStreaming                        bool
	Enable_Autocomplete                          bool
	Enable_Autocomplete_Doc_View                 bool
	Enable_Client_Server_MDI                     bool
	Enable_CoreScript_Debugger                   bool
	Enable_Flag_Editor                           bool
	Enable_Http_Sandboxing                       bool
	Enable_Internal_Beta_Features                bool
	Enable_Internal_Features                     bool
	Enable_Script_Analysis                       bool
	Enable_Scrollbar_Markers                     bool
	Enable_Signature_Help                        bool
	Enable_Signature_Help_Doc_View               bool
	Enable_Temporary_Tabs                        bool
	Enable_Temporary_Tabs_In_Explorer            bool
	Enable_Type_Hover                            bool
	Error_Color                                  Color3
	ExternalEditorMode                           EnumExternalEditorMode
	ExternalEditorSelection                      any
	Find_Selection_Background_Color              Color3
	Font                                         any
	Format_On_Paste                              bool
	Format_On_Type                               bool
	Function_Name_Color                          Color3
	Highlight_Current_Line                       bool
	Highlight_Occurances                         bool
	HintColor                                    Color3
	Hover_Animate_Speed                          EnumHoverAnimateSpeed
	Hover_Box_Thickness                          float64
	Hover_Line_Thickness                         int
	Hover_Over_Color                             Color3
	IconOverrideDir                              any
	Indent_Using_Spaces                          bool
	IndentationRulerColor                        Color3
	InformationColor                             Color3
	Keyword_Color                                Color3
	LargeFileLineCountThreshold                  int
	LargeFileThreshold                           int
	Line_Thickness                               float64
	LoadAllBuiltinPluginsInRunModes              bool
	LoadInternalPlugins                          bool
	LoadUserPluginsInRunModes                    bool
	LocalAssetsFolder                            any
	LuaDebuggerEnabled                           bool
	LuaDebuggerEnabledAtStartup                  bool
	Luau_Keyword_Color                           Color3
	Main_Volume                                  float64
	Matching_Word_Background_Color               Color3
	MaxFindReplaceAllResults                     int
	Maximum_Output_Lines                         int
	Menu_Item_Background_Color                   Color3
	Method_Color                                 Color3
	Number_Color                                 Color3
	Only_Play_Audio_from_Window_in_Focus         bool
	Operator_Color                               Color3
	Output_Font                                  any
	Output_Layout_Mode                           EnumOutputLayoutMode
	PermissionLevelShown                         EnumPermissionLevelShown
	Physical_Draggers_Select_Scope_By_Default    bool
	Pivot_Snap_To_Geometry_Color                 Color3
	PluginDebuggingEnabled                       bool
	PluginsDir                                   any
	PreferredTextSize                            EnumPreferredTextSize
	Primary_Text_Color                           Color3
	Property_Color                               Color3
	ReloadBuiltinPluginsOnChange                 bool
	ReloadLocalPluginsOnChange                   bool
	Respect_Studio_shortcuts_when_game_has_focus bool
	ReviewableChangeAddedTextColor               Color3
	ReviewableChangeRemovedTextColor             Color3
	Ruler_Color                                  Color3
	Rulers                                       string
	RuntimeUndoBehavior                          EnumRuntimeUndoBehavior
	ScriptEditorMenuBorderColor                  Color3
	ScriptEditorShouldShowPluginMethods          bool
	ScriptTimeoutLength                          int
	Script_Editor_Color_Preset                   EnumStudioScriptEditorColorPresets
	Script_Editor_Scrollbar_Background_Color     Color3
	Script_Editor_Scrollbar_Handle_Color         Color3
	Scroll_Past_Last_Line                        bool
	Secondary_Text_Color                         Color3
	Select_Color                                 Color3
	Select_Hover_Color                           Color3
	Selected_Menu_Item_Background_Color          Color3
	Selected_Text_Color                          Color3
	Selection_Background_Color                   Color3
	Selection_Box_Thickness                      float64
	Selection_Color                              Color3
	Selection_Line_Thickness                     int
	Set_Pivot_of_Imported_Parts                  bool
	ShowCorePackagesInExplorer                   bool
	Show_Animation_Skeleton                      bool
	Show_Animation_Skeleton_Attachments          bool
	Show_Animation_Skeleton_Axes                 bool
	Show_Animation_Skeleton_Rotations            bool
	Show_Animation_Skeleton_Text                 bool
	Show_Core_GUI_in_Explorer_while_Playing      bool
	Show_Diagnostics_Bar                         bool
	Show_FileSyncService                         bool
	Show_Hidden_Objects_in_Explorer              bool
	Show_Hover_Over                              bool
	Show_Light_Guides                            bool
	Show_Navigation_Labels                       bool
	Show_Navigation_Mesh                         bool
	Show_Pathfinding_Links                       bool
	Show_Plugin_GUI_Service_in_Explorer          bool
	Show_Singly_Selected_Attachment_Parent_Frame bool
	Show_Whitespace                              bool
	Show_plus_button_on_hover_in_Explorer        bool
	Skip_Closing_Brackets_and_Quotes             bool
	String_Color                                 Color3
	TODO_Color                                   Color3
	Tab_Width                                    int
	Text_Color                                   Color3
	Text_Wrapping                                bool
	Theme                                        *StudioTheme
	TypeColor                                    Color3
	UI_Theme                                     EnumUITheme
	UseDefaultExternalEditor                     bool
	Use_Bounding_Box_Move_Handles                bool
	VAxisColor                                   Color3
	Warning_Color                                Color3
	Whitespace_Color                             Color3
	XAxisColor                                   Color3
	YAxisColor                                   Color3
	ZAxisColor                                   Color3
	Function_Color                               Color3
	Local_Color                                  Color3
	Nil_Color                                    Color3
	Self_Color                                   Color3
	ThemeChanged                                 *RBXScriptSignal
}

type StudioActionOverride struct {
	Object
	Enabled      bool
	Released     bool
	StudioAction EnumStudioAction
	Triggered    *RBXScriptSignal
}

type StudioAssetService struct {
	Instance
	OnConvertToPackageResult          *RBXScriptSignal
	OnPromptSaveInstanceToRobloxAsync *RBXScriptSignal
	OnPublishPackageResult            *RBXScriptSignal
	OnSaveToRoblox                    *RBXScriptSignal
	OnUGCSubmitCompleted              *RBXScriptSignal
}

type StudioAttachment struct {
	Instance
	AutoHideParent    bool
	IsArrowVisible    bool
	Offset            Vector2
	SourceAnchorPoint Vector2
	TargetAnchorPoint Vector2
}

type StudioCallout struct {
	Instance
	AnchorPoint    Vector2
	IsArrowVisible bool
	IsNextVisible  bool
	RowName        string
	Text           string
	Title          string
}

type StudioCameraService struct {
	Instance
	FocusDistance       float64
	GraspDistance       float64
	LockCameraSpeed     bool
	LoggingEnabled      bool
	FocusStateChanged   *RBXScriptSignal
	OnMouseCaptureBegin *RBXScriptSignal
	OnMouseCaptureEnd   *RBXScriptSignal
	PointFocused        *RBXScriptSignal
	ShowCameraSpeed     *RBXScriptSignal
	UpdateUI            *RBXScriptSignal
}

type StudioCaptureService struct {
	Instance
}

type StudioData struct {
	Instance
	EnableScriptCollabByDefaultOnLoad bool
}

type StudioDeviceEmulatorService struct {
	Instance
	CurrentDeviceIdChanged *RBXScriptSignal
	OrientationChanged     *RBXScriptSignal
}

type StudioDeviceSimulatorService struct {
	Instance
	ConfigurationChanged *RBXScriptSignal
}

type StudioObjectBase struct {
	Instance
}

type StudioPublishService struct {
	Instance
	PublishLocked                bool
	GameNameUpdated              *RBXScriptSignal
	GamePublishCancelled         *RBXScriptSignal
	GamePublishFinished          *RBXScriptSignal
	OnPublishAttempt             *RBXScriptSignal
	OnSaveOrPublishPlaceToRoblox *RBXScriptSignal
}

type StudioScreenshotCapture struct {
	Instance
	BufferFormat  EnumStudioCaptureScreenshotFormat
	BufferStatus  EnumStudioCaptureBufferStatus
	OriginalSize  Vector2
	Position      Vector2
	Resolution    Vector2
	UICaptureMode EnumUICaptureMode
}

type StudioScriptDebugEventListener struct {
	Instance
}

type StudioSdkService struct {
	Instance
}

type StudioService struct {
	Instance
	ActiveScript                     *Instance
	AlignDraggedObjects              bool
	DraggerSolveConstraints          bool
	DrawConstraintsOnTop             bool
	GridSize                         float64
	HoverInstance                    *Instance
	InstalledPluginData              string
	PivotSnapToGeometry              bool
	RotateIncrement                  float64
	Secrets                          string
	ShowConstraintDetails            bool
	ShowWeldDetails                  bool
	StudioLocaleId                   string
	UseLocalSpace                    bool
	AccessRevoked                    *RBXScriptSignal
	OnImportFromRoblox               *RBXScriptSignal
	OnOpenGameSettings               *RBXScriptSignal
	OnOpenManagePackagePlugin        *RBXScriptSignal
	OnPluginInstalledFromToolbox     *RBXScriptSignal
	OnPluginInstalledFromWeb         *RBXScriptSignal
	OnPublishAsPlugin                *RBXScriptSignal
	OnSaveToRoblox                   *RBXScriptSignal
	PromptTransformPluginCheckEnable *RBXScriptSignal
	SaveLocallyAsComplete            *RBXScriptSignal
}

type StudioTestService struct {
	Instance
	EditModeActive bool
}

type StudioTheme struct {
	Instance
}

type StudioUserService struct {
	Instance
	IsLoggedIn bool
}

type StudioWidget struct {
	StudioObjectBase
}

type StudioWidgetsService struct {
	Instance
}

type StyleBase struct {
	Instance
	StyleRulesChanged *RBXScriptSignal
}

type StyleDerive struct {
	Instance
	Index      int
	Priority   int
	StyleSheet *StyleSheet
}

type StyleLink struct {
	Instance
	StyleSheet *StyleSheet
}

type StyleQuery struct {
	Instance
	AspectRatioRange     NumberRange
	ConditionsSerialize  string
	IsActive             bool
	MaxSize              Vector2
	MinSize              Vector2
	PreferredInput       EnumPreferredInput
	PreferredTextSize    EnumPreferredTextSize
	ReducedMotionEnabled bool
	ViewportDisplaySize  EnumDisplaySize
}

type StyleRule struct {
	StyleBase
	Index                        int
	Priority                     int
	PropertiesSerialize          string
	PropertyTransitionsSerialize string
	Selector                     string
	SelectorError                string
	StyleRulePropertyChanged     *RBXScriptSignal
}

type StyleSheet struct {
	StyleBase
}

type StylingService struct {
	Instance
}

type SunRaysEffect struct {
	PostEffect
	Intensity float64
	Spread    float64
}

type SurfaceAppearance struct {
	Instance
	AlphaMode           EnumAlphaMode
	Color               Color3
	ColorMap            string
	ColorMapContent     string
	EmissiveMaskContent string
	EmissiveStrength    float64
	EmissiveTint        Color3
	MetalnessMap        string
	MetalnessMapContent string
	NormalMap           string
	NormalMapContent    string
	ResampleMode        EnumResamplerMode
	RoughnessMap        string
	RoughnessMapContent string
	SurfaceSlot         int
	TexturePack         string
	TexturePackContent  string
}

type SurfaceGui struct {
	SurfaceGuiBase
	AlwaysOnTop              bool
	Brightness               float64
	CanvasSize               Vector2
	ClipsDescendants         bool
	HorizontalCurvature      float64
	LightInfluence           float64
	MaxDistance              float64
	PixelsPerStud            float64
	Shape                    EnumSurfaceGuiShape
	SizingMode               EnumSurfaceGuiSizingMode
	ToolPunchThroughDistance float64
	ZOffset                  float64
}

type SurfaceGuiBase struct {
	LayerCollector
	Active  bool
	Adornee *Instance
	Face    EnumNormalId
}

type SurfaceLight struct {
	Light
	Angle float64
	Face  EnumNormalId
	Range float64
}

type SurfaceSelection struct {
	PartAdornment
	TargetSurface EnumNormalId
}

type SwimController struct {
	ControllerBase
	AccelerationTime float64
	PitchMaxTorque   float64
	PitchSpeedFactor float64
	RollMaxTorque    float64
	RollSpeedFactor  float64
}

type SyncScriptBuilder struct {
	ScriptBuilder
	CompileTarget EnumCompileTarget
	CoverageInfo  bool
	DebugInfo     bool
	PackAsSource  bool
	RawBytecode   bool
}

type SystemThemeService struct {
	Instance
	OnLuaThemeUpdated *RBXScriptSignal
}

type TaskScheduler struct {
	Instance
	SchedulerDutyCycle float64
	SchedulerRate      float64
	ThreadPoolConfig   EnumThreadPoolConfig
	ThreadPoolSize     int
}

type Team struct {
	Instance
	AutoAssignable      bool
	AutoColorCharacters bool
	ChildOrder          int
	Score               int
	TeamColor           BrickColor
	PlayerAdded         *RBXScriptSignal
	PlayerRemoved       *RBXScriptSignal
}

type TeamCreateData struct {
	Instance
	InitialCameraCFrame CFrame
}

type TeamCreatePublishService struct {
	Instance
	TeamCreateErrorStatus         *RBXScriptSignal
	TeamCreatePlaceUploadRequest  *RBXScriptSignal
	TeamCreatePlaceUploadResponse *RBXScriptSignal
}

type TeamCreateService struct {
	Instance
}

type Teams struct {
	Instance
}

type TelemetryService struct {
	Instance
}

type TeleportAsyncResult struct {
	Instance
	PrivateServerId          string
	ReservedServerAccessCode string
}

type TeleportOptions struct {
	Instance
	ForcePublicServer        bool
	ReservedServerAccessCode string
	ReservedServerId         string
	ServerInstanceId         string
	ShouldReserveServer      bool
	VipServerId              string
}

type TeleportService struct {
	Instance
	CustomizedTeleportUI           bool
	LocalPlayerArrivedFromTeleport *RBXScriptSignal
	MenuTeleportAttempt            *RBXScriptSignal
	OpenExperienceDetailsPrompt    *RBXScriptSignal
	ReconnectTeleportInitFailed    *RBXScriptSignal
	SendVIPData                    *RBXScriptSignal
	TeleportInProgress             *RBXScriptSignal
	TeleportInitFailed             *RBXScriptSignal
	TeleportInitFailedInternal     *RBXScriptSignal
}

type TemporaryCageMeshProvider struct {
	Instance
}

type TemporaryScriptService struct {
	Instance
}

type Terrain struct {
	BasePart
	AcquisitionMethod                                 EnumTerrainAcquisitionMethod
	ClusterGrid                                       string
	ClusterGridV2                                     string
	ClusterGridV3                                     string
	Decoration                                        bool
	ExpandedTerrainResolved                           bool
	GrassLength                                       float64
	IsSmooth                                          bool
	LastUsedModificationMethod                        EnumTerrainAcquisitionMethod
	MaterialColors                                    string
	Materials                                         SharedString
	MaxExtents                                        Region3int16
	PhysicsGrid                                       string
	SmoothGrid                                        string
	SmoothVoxelsUpgraded                              bool
	TerrainDelta                                      string
	VoxelGridAssetContentMap                          AssetContentMap
	WaterColor                                        Color3
	WaterReflectance                                  float64
	WaterTransparency                                 float64
	WaterWaveSize                                     float64
	WaterWaveSpeed                                    float64
	ExpandedTerrainRestartAnnounced                   *RBXScriptSignal
	ExpandedTerrainRestartCancelled                   *RBXScriptSignal
	GridBackendReloadRequired                         *RBXScriptSignal
	ServerExpandedTerrainRestartAnnouncementRequested *RBXScriptSignal
	ServerExpandedTerrainRestartCancellationRequested *RBXScriptSignal
}

type TerrainDetail struct {
	Instance
	ColorMap            string
	ColorMapContent     string
	EmissiveMaskContent string
	EmissiveStrength    float64
	EmissiveTint        Color3
	Face                EnumTerrainFace
	MaterialPattern     EnumMaterialPattern
	MetalnessMap        string
	MetalnessMapContent string
	NormalMap           string
	NormalMapContent    string
	RoughnessMap        string
	RoughnessMapContent string
	StudsPerTile        float64
	TexturePack         string
	TexturePackContent  string
}

type TerrainIterateOperation struct {
	Object
	Ready *RBXScriptSignal
}

type TerrainModifyOperation struct {
	Object
	Ready *RBXScriptSignal
}

type TerrainReadOperation struct {
	Object
	Ready *RBXScriptSignal
}

type TerrainRegion struct {
	Instance
	ExtentsMax  Vector3int16
	ExtentsMin  Vector3int16
	GridV3      string
	IsSmooth    bool
	SizeInCells Vector3
	SmoothGrid  string
}

type TerrainWriteOperation struct {
	Object
}

type TestCase struct {
	Object
	SuiteName  string
	TestId     string
	TestName   string
	TimeoutSec float64
}

type TestCoordinatorService struct {
	Instance
}

type TestDiscovery struct {
	Object
}

type TestExecutionContext struct {
	Object
}

type TestFailure struct {
	Object
	Line       int
	Matcher    string
	Message    string
	StackTrace string
}

type TestResult struct {
	Object
	Duration      float64
	FailedChecks  int
	PassedChecks  int
	SkipReason    string
	Status        EnumTestCaseStatus
	SuiteName     string
	TestId        string
	TestName      string
	UncaughtError string
}

type TestRunRequest struct {
	Object
}

type TestRunResult struct {
	Object
	Cancelled   int
	Duration    float64
	Failed      int
	Passed      int
	Skipped     int
	Status      EnumTestRunStatus
	Summary     string
	TimedOut    int
	Total       int
	Unsupported int
}

type TestService struct {
	Instance
	AutoRuns                        bool
	Description                     string
	Enabled                         bool
	ErrorCount                      int
	ExecuteWithStudioRun            bool
	Is30FpsThrottleEnabled          bool
	IsPhysicsEnvironmentalThrottled bool
	IsSleepAllowed                  bool
	NumberOfPlayers                 int
	SimulateSecondsLag              float64
	TestCount                       int
	ThrottlePhysicsToRealtime       bool
	Timeout                         float64
	WarnCount                       int
	ServerCollectConditionalResult  *RBXScriptSignal
	ServerCollectResult             *RBXScriptSignal
	TestRegistryChanged             *RBXScriptSignal
}

type TestSuite struct {
	Object
	SuiteName  string
	TimeoutSec float64
}

type TextBox struct {
	GuiObject
	ClearTextOnFocus                  bool
	Confidential                      bool
	ContentText                       string
	CursorPosition                    int
	Font                              EnumFont
	FontFace                          Font
	FontSize                          EnumFontSize
	HasFocus                          bool
	LineHeight                        float64
	LocalizationMatchIdentifier       string
	LocalizationMatchedSourceText     string
	LocalizedPlaceholderText          string
	ManualFocusRelease                bool
	MaxVisibleGraphemes               int
	MultiLine                         bool
	OpenTypeFeatures                  string
	OpenTypeFeaturesError             string
	OverlayNativeInput                bool
	PlaceholderColor3                 Color3
	PlaceholderText                   string
	ReturnKeyType                     EnumReturnKeyType
	RichText                          bool
	SelectionStart                    int
	ShouldEmitReturnEvents            bool
	ShouldEmitTabEvents               bool
	ShouldEmitUpAndDownArrowEvents    bool
	ShowNativeInput                   bool
	Text                              string
	TextBounds                        Vector2
	TextColor                         BrickColor
	TextColor3                        Color3
	TextDirection                     EnumTextDirection
	TextEditable                      bool
	TextFits                          bool
	TextInputType                     EnumTextInputType
	TextScaled                        bool
	TextSize                          float64
	TextStrokeColor3                  Color3
	TextStrokeTransparency            float64
	TextTransparency                  float64
	TextTruncate                      EnumTextTruncate
	TextWrap                          bool
	TextWrapped                       bool
	TextXAlignment                    EnumTextXAlignment
	TextYAlignment                    EnumTextYAlignment
	FocusLost                         *RBXScriptSignal
	Focused                           *RBXScriptSignal
	ReturnPressedFromOnScreenKeyboard *RBXScriptSignal
}

type TextBoxService struct {
	Instance
}

type TextButton struct {
	GuiButton
	Confidential                  bool
	ContentText                   string
	Font                          EnumFont
	FontFace                      Font
	FontSize                      EnumFontSize
	LineHeight                    float64
	LocalizationMatchIdentifier   string
	LocalizationMatchedSourceText string
	LocalizedText                 string
	MaxVisibleGraphemes           int
	OpenTypeFeatures              string
	OpenTypeFeaturesError         string
	RichText                      bool
	Text                          string
	TextBounds                    Vector2
	TextColor                     BrickColor
	TextColor3                    Color3
	TextDirection                 EnumTextDirection
	TextFits                      bool
	TextScaled                    bool
	TextSize                      float64
	TextStrokeColor3              Color3
	TextStrokeTransparency        float64
	TextTransparency              float64
	TextTruncate                  EnumTextTruncate
	TextWrap                      bool
	TextWrapped                   bool
	TextXAlignment                EnumTextXAlignment
	TextYAlignment                EnumTextYAlignment
}

type TextChannel struct {
	Instance
	AddPlayersOnJoin      bool
	DirectChatRequester   *Player
	IsDefaultTextChannel  bool
	MessageReceived       *RBXScriptSignal
	OnIncomingMessage     func(message *TextChatMessage) any
	ShouldDeliverCallback func(message *TextChatMessage, textSource *TextSource) any
}

type TextChannelWindow struct {
	GuiObject
	FontFace       Font
	IsRendering    bool
	ShowAvatars    bool
	Target         *TextChannel
	UseDefaultFont bool
}

type TextChatCommand struct {
	Instance
	AutocompleteVisible bool
	DeliverMessage      bool
	Enabled             bool
	MatchMode           EnumTextChatCommandMatchMode
	PrimaryAlias        string
	SecondaryAlias      string
	Triggered           *RBXScriptSignal
}

type TextChatConfigurations struct {
	Instance
}

type TextChatMessage struct {
	Instance
	BubbleChatMessageProperties *BubbleChatMessageProperties
	ChatActionType              string
	ChatWindowMessageProperties *ChatWindowMessageProperties
	ForModeration               bool
	IsHiddenMessage             bool
	IsHistorical                bool
	MessageId                   string
	Metadata                    string
	OriginalText                string
	PrefixText                  string
	PrefixTextInternal          string
	PresetChatVersion           string
	PresetId                    string
	RewrittenText               string
	RewrittenTranslation        string
	Status                      EnumTextChatMessageStatus
	Text                        string
	TextChannel                 *TextChannel
	TextInternal                string
	TextSource                  *TextSource
	Timestamp                   DateTime
	Translation                 string
	TranslationInternal         string
	Verified                    bool
	WasRewritten                bool
}

type TextChatMessageProperties struct {
	Instance
	PrefixText  string
	Text        string
	Translation string
}

type TextChatService struct {
	Instance
	ChatTranslationEnabled                             bool
	ChatTranslationFTUXShown                           bool
	ChatTranslationToggleEnabled                       bool
	ChatVersion                                        EnumChatVersion
	CreateDefaultCommands                              bool
	CreateDefaultTextChannels                          bool
	HasSeenDeprecationDialog                           bool
	IsLegacyChatDisabled                               bool
	PlatformIntegratedChat                             EnumRolloutState
	BubbleDisplayed                                    *RBXScriptSignal
	ChatActionReceived                                 *RBXScriptSignal
	ClientToServerChatIsLoadedSignal                   *RBXScriptSignal
	ClientToServerChatableUserCountRequestSignal       *RBXScriptSignal
	ClientToServerMessageReplicateSignalV2             *RBXScriptSignal
	ClientToServerMessageReplicateSignalV3             *RBXScriptSignal
	ClientToServerMessageReplicateSignalV4             *RBXScriptSignal
	ClientToServerUniverseChatMessageSignalV1          *RBXScriptSignal
	ClientToServerUniverseChatMessageSignalV2          *RBXScriptSignal
	CoreMessageReceived                                *RBXScriptSignal
	ExpChatFeatureValueChanged                         *RBXScriptSignal
	MessageReceived                                    *RBXScriptSignal
	OnIncomingMessageEvent                             *RBXScriptSignal
	OnUserChatSettingUpdateServer                      *RBXScriptSignal
	SendingMessage                                     *RBXScriptSignal
	SendingUniverseChatMessage                         *RBXScriptSignal
	ServerToClientChatActionReplicateSignal            *RBXScriptSignal
	ServerToClientChatableUserCountResponseSignal      *RBXScriptSignal
	ServerToClientMessageReplicateSignal               *RBXScriptSignal
	ServerToClientMessageReplicateSignalV2             *RBXScriptSignal
	ServerToClientPresetChatConfigChangedSignal        *RBXScriptSignal
	ServerToClientPresetChatUserAccessChangedSignal    *RBXScriptSignal
	ServerToClientUniverseChatChannelAllocatedSignalV1 *RBXScriptSignal
	ServerToClientUniverseChatMessageSignalV1          *RBXScriptSignal
	TextChannelWindowAdded                             *RBXScriptSignal
	TextChannelWindowRemoved                           *RBXScriptSignal
	UniverseChatChannelAllocated                       *RBXScriptSignal
	UniverseChatMessageReceived                        *RBXScriptSignal
	UserMessageIntentSent                              *RBXScriptSignal
	UserMessageIntentSentRemote                        *RBXScriptSignal
	OnBubbleAdded                                      func(message *TextChatMessage, adornee *Instance) any
	OnChatWindowAdded                                  func(message *TextChatMessage) any
	OnIncomingMessage                                  func(message *TextChatMessage) any
}

type TextDocument struct {
	Instance
	TextContent string
}

type TextFilterResult struct {
	Instance
}

type TextFilterTranslatedResult struct {
	Instance
	SourceLanguage string
	SourceText     *TextFilterResult
}

type TextGenerator struct {
	Instance
	Seed         int
	SystemPrompt string
	Temperature  float64
	TopP         float64
}

type TextLabel struct {
	GuiLabel
	Confidential                  bool
	ContentText                   string
	Font                          EnumFont
	FontFace                      Font
	FontSize                      EnumFontSize
	LineHeight                    float64
	LocalizationMatchIdentifier   string
	LocalizationMatchedSourceText string
	LocalizedText                 string
	MaxVisibleGraphemes           int
	OpenTypeFeatures              string
	OpenTypeFeaturesError         string
	RichText                      bool
	Text                          string
	TextBounds                    Vector2
	TextColor                     BrickColor
	TextColor3                    Color3
	TextDirection                 EnumTextDirection
	TextFits                      bool
	TextScaled                    bool
	TextSize                      float64
	TextStrokeColor3              Color3
	TextStrokeTransparency        float64
	TextTransparency              float64
	TextTruncate                  EnumTextTruncate
	TextWrap                      bool
	TextWrapped                   bool
	TextXAlignment                EnumTextXAlignment
	TextYAlignment                EnumTextYAlignment
}

type TextService struct {
	Instance
}

type TextSource struct {
	Instance
	CanSend          bool
	DisplayName      string
	UserId           int64
	UserIdReplicated int64
	Username         string
}

type Texture struct {
	Decal
	OffsetStudsU  float64
	OffsetStudsV  float64
	StudsPerTileU float64
	StudsPerTileV float64
}

type TextureGenerationPartGroup struct {
	Instance
}

type TextureGenerationService struct {
	Instance
	GenerationNotificationSignal *RBXScriptSignal
	PreviewNotificationSignal    *RBXScriptSignal
}

type TextureGenerationUnwrappingRequest struct {
	Instance
}

type ThirdPartyUserService struct {
	Instance
	FriendCommunicationRestrictionStatus EnumChatRestrictionStatus
	HasActiveUser                        bool
	VoiceChatRestrictionStatus           EnumChatRestrictionStatus
	ActiveUserSignedOut                  *RBXScriptSignal
}

type ThreadState struct {
	Instance
	FrameCount int
	Populated  bool
	ThreadId   int
	ThreadName string
}

type TimerService struct {
	Instance
}

type ToastNotificationService struct {
	Instance
}

type Tool struct {
	BackpackItem
	CanBeDropped          bool
	Enabled               bool
	Grip                  CFrame
	GripForward           Vector3
	GripPos               Vector3
	GripRight             Vector3
	GripUp                Vector3
	ManualActivationOnly  bool
	RequiresHandle        bool
	ToolTip               string
	Activated             *RBXScriptSignal
	Deactivated           *RBXScriptSignal
	Equipped              *RBXScriptSignal
	Unequipped            *RBXScriptSignal
	VRLaserPointerClicked *RBXScriptSignal
}

type Torque struct {
	Constraint
	RelativeTo EnumActuatorRelativeTo
}

type TorsionSpringConstraint struct {
	Constraint
	Coils         float64
	CurrentAngle  float64
	Damping       float64
	LimitEnabled  bool
	LimitsEnabled bool
	MaxAngle      float64
	MaxTorque     float64
	Radius        float64
	Restitution   float64
	Stiffness     float64
}

type TotalCountTimeIntervalItem struct {
	StatsItem
}

type TouchInputService struct {
	Instance
}

type TouchTransmitter struct {
	Instance
}

type TraceRouteService struct {
	Instance
}

type TracerService struct {
	Instance
}

type TrackerLodController struct {
	Instance
	AudioMode              EnumTrackerLodFlagMode
	VideoExtrapolationMode EnumTrackerExtrapolationFlagMode
	VideoLodMode           EnumTrackerLodValueMode
	VideoMode              EnumTrackerLodFlagMode
	UpdateState            *RBXScriptSignal
}

type TrackerStreamAnimation struct {
	Instance
}

type Trail struct {
	Instance
	Attachment0               *Attachment
	Attachment1               *Attachment
	Brightness                float64
	Color                     ColorSequence
	Enabled                   bool
	FaceCamera                bool
	Lifetime                  float64
	LightEmission             float64
	LightInfluence            float64
	LocalTransparencyModifier float64
	MaxLength                 float64
	MinLength                 float64
	Texture                   string
	TextureContent            string
	TextureLength             float64
	TextureMode               EnumTextureMode
	Transparency              NumberSequence
	WidthScale                NumberSequence
	OnClearRequested          *RBXScriptSignal
}

type Translator struct {
	Instance
	LocaleId string
}

type TremoloSoundEffect struct {
	SoundEffect
	Depth     float64
	Duty      float64
	Frequency float64
}

type TriangleMeshPart struct {
	BasePart
	AeroMeshData               SharedString
	CollisionFidelity          EnumCollisionFidelity
	CollisionPrecision         float64
	ConvexDecompHolder         NetAssetRef
	FluidFidelity              EnumFluidFidelity
	FluidFidelityInternal      EnumFluidFidelity
	InertiaMigrated            bool
	MeshSize                   Vector3
	PCDRequestId               int
	PhysicalConfigData         SharedString
	UnscaledCofm               Vector3
	UnscaledVolInertiaDiags    Vector3
	UnscaledVolInertiaOffDiags Vector3
	UnscaledVolume             float64
}

type TrussPart struct {
	BasePart
	Style EnumStyle
}

type TutorialService struct {
	Instance
}

type Tween struct {
	TweenBase
	Instance  *Instance
	TweenInfo TweenInfo
}

type TweenBase struct {
	Instance
	PlaybackState EnumPlaybackState
	Completed     *RBXScriptSignal
}

type TweenService struct {
	Instance
}

type UGCAvatarService struct {
	Instance
}

type UGCValidationService struct {
	Instance
}

type UIAspectRatioConstraint struct {
	UIConstraint
	AspectRatio  float64
	AspectType   EnumAspectType
	DominantAxis EnumDominantAxis
}

type UIBase struct {
	Instance
}

type UIBlur struct {
	UIComponent
	Color        Color3
	Enabled      bool
	Strength     EnumUIBlurStrength
	Transparency float64
}

type UIComponent struct {
	UIBase
}

type UIConstraint struct {
	UIComponent
}

type UICorner struct {
	UIComponent
	BottomLeftRadius  UDim
	BottomRightRadius UDim
	CornerRadius      UDim
	TopLeftRadius     UDim
	TopRightRadius    UDim
}

type UIDragDetector struct {
	UIComponent
	ActivatedCursorIcon        string
	ActivatedCursorIconContent string
	BoundingBehavior           EnumUIDragDetectorBoundingBehavior
	BoundingUI                 *GuiBase2d
	CursorIcon                 string
	CursorIconContent          string
	DragAxis                   Vector2
	DragRelativity             EnumUIDragDetectorDragRelativity
	DragRotation               float64
	DragSpace                  EnumUIDragDetectorDragSpace
	DragStyle                  EnumUIDragDetectorDragStyle
	DragUDim2                  UDim2
	Enabled                    bool
	MaxDragAngle               float64
	MaxDragTranslation         UDim2
	MinDragAngle               float64
	MinDragTranslation         UDim2
	ReferenceUIInstance        *GuiObject
	ResponseStyle              EnumUIDragDetectorResponseStyle
	Selectable                 bool
	SelectionModeDragSpeed     UDim2
	SelectionModeRotateSpeed   float64
	UIDragSpeedAxisMapping     EnumUIDragSpeedAxisMapping
	DragContinue               *RBXScriptSignal
	DragEnd                    *RBXScriptSignal
	DragStart                  *RBXScriptSignal
}

type UIDragDetectorService struct {
	Instance
}

type UIFlexItem struct {
	UIComponent
	FlexMode          EnumUIFlexMode
	GrowRatio         float64
	ItemLineAlignment EnumItemLineAlignment
	ShrinkRatio       float64
}

type UIGradient struct {
	UIComponent
	Color        ColorSequence
	Enabled      bool
	Offset       Vector2
	Rotation     float64
	Scale        float64
	TileMode     EnumGradientTileMode
	Transparency NumberSequence
	Type         EnumGradientType
}

type UIGridLayout struct {
	UIGridStyleLayout
	AbsoluteCellCount     Vector2
	AbsoluteCellSize      Vector2
	CellPadding           UDim2
	CellSize              UDim2
	FillDirectionMaxCells int
	StartCorner           EnumStartCorner
}

type UIGridStyleLayout struct {
	UILayout
	AbsoluteContentSize Vector2
	FillDirection       EnumFillDirection
	HorizontalAlignment EnumHorizontalAlignment
	SortOrder           EnumSortOrder
	VerticalAlignment   EnumVerticalAlignment
}

type UILayout struct {
	UIComponent
}

type UIListLayout struct {
	UIGridStyleLayout
	HorizontalFlex    EnumUIFlexAlignment
	HorizontalPadding UDim
	ItemLineAlignment EnumItemLineAlignment
	Padding           UDim
	VerticalFlex      EnumUIFlexAlignment
	VerticalPadding   UDim
	Wraps             bool
}

type UIPadding struct {
	UIComponent
	PaddingBottom UDim
	PaddingLeft   UDim
	PaddingRight  UDim
	PaddingTop    UDim
}

type UIPageLayout struct {
	UIGridStyleLayout
	Animated                bool
	Circular                bool
	CurrentPage             *GuiObject
	EasingDirection         EnumEasingDirection
	EasingStyle             EnumEasingStyle
	GamepadInputEnabled     bool
	Padding                 UDim
	ScrollWheelInputEnabled bool
	TouchInputEnabled       bool
	TweenTime               float64
	PageEnter               *RBXScriptSignal
	PageLeave               *RBXScriptSignal
	Stopped                 *RBXScriptSignal
}

type UIScale struct {
	UIComponent
	Scale float64
}

type UIShadow struct {
	UIComponent
	BlurRadius       UDim
	Color            Color3
	Enabled          bool
	Inset            bool
	Mode             EnumApplyShadowMode
	Offset           UDim2
	ShowBehindParent bool
	Spread           UDim2
	Transparency     float64
	ZIndex           int
}

type UISizeConstraint struct {
	UIConstraint
	MaxSize Vector2
	MinSize Vector2
}

type UIStroke struct {
	UIComponent
	ApplyStrokeMode      EnumApplyStrokeMode
	BorderOffset         UDim
	BorderStrokePosition EnumBorderStrokePosition
	Color                Color3
	Enabled              bool
	LineJoinMode         EnumLineJoinMode
	StrokeSizingMode     EnumStrokeSizingMode
	Thickness            float64
	Transparency         float64
	ZIndex               int
}

type UITableLayout struct {
	UIGridStyleLayout
	FillEmptySpaceColumns bool
	FillEmptySpaceRows    bool
	MajorAxis             EnumTableMajorAxis
	Padding               UDim2
}

type UITextSizeConstraint struct {
	UIConstraint
	MaxTextSize int
	MinTextSize int
}

type UnionOperation struct {
	PartOperation
}

type UniqueIdLookupService struct {
	Instance
}

type UniversalConstraint struct {
	Constraint
	LimitsEnabled bool
	MaxAngle      float64
	Radius        float64
	Restitution   float64
}

type UnreliableRemoteEvent struct {
	BaseRemoteEvent
	OnClientEvent       *RBXScriptSignal
	OnRemoteServerEvent *RBXScriptSignal
	OnServerEvent       *RBXScriptSignal
}

type UnvalidatedAssetService struct {
	Instance
	CachedData string
}

type UserGameSettings struct {
	Instance
	AllTutorialsDisabled                      bool
	BadgeVisible                              bool
	CameraMode                                EnumCustomCameraMode
	CameraYInverted                           bool
	ChatTranslationEnabled                    bool
	ChatTranslationFTUXShown                  bool
	ChatTranslationLocale                     string
	ChatTranslationToggleEnabled              bool
	ChatVisible                               bool
	CompletedTutorials                        string
	ComputerCameraMovementChanged             bool
	ComputerCameraMovementMode                EnumComputerCameraMovementMode
	ComputerMovementChanged                   bool
	ComputerMovementMode                      EnumComputerMovementMode
	ControlMode                               EnumControlMode
	DefaultCameraID                           string
	FramerateCap                              int
	Fullscreen                                bool
	GamepadCameraSensitivity                  float64
	GraphicsOptimizationMode                  EnumGraphicsOptimizationMode
	GraphicsQualityLevel                      int
	HapticStrength                            float64
	HasEverUsedVR                             bool
	IsUsingCameraYInverted                    bool
	IsUsingGamepadCameraSensitivity           bool
	MasterVolume                              float64
	MasterVolumeStudio                        float64
	MaxQualityEnabled                         bool
	MicroProfilerWebServerEnabled             bool
	MicroProfilerWebServerIP                  string
	MicroProfilerWebServerPort                int
	MouseSensitivity                          float64
	MouseSensitivityFirstPerson               Vector2
	MouseSensitivityThirdPerson               Vector2
	OnScreenProfilerEnabled                   bool
	OnboardingsCompleted                      string
	PartyVoiceVolume                          float64
	PeoplePageLayout                          EnumPeoplePageLayout
	PerformanceStatsVisible                   bool
	PlayerHeight                              float64
	PlayerListVisible                         bool
	PlayerNamesEnabled                        bool
	PreferredTextSize                         EnumPreferredTextSize
	PreferredTransparency                     float64
	QualityResetLevel                         int
	RCCProfilerRecordFrameRate                int
	RCCProfilerRecordTimeFrame                int
	ReadAloud                                 bool
	ReducedMotion                             bool
	RotationType                              EnumRotationType
	SavedQualityLevel                         EnumSavedQualitySetting
	StartMaximized                            bool
	StartScreenPosition                       Vector2
	StartScreenSize                           Vector2
	StudioPreferredTextSize                   EnumPreferredTextSize
	TouchCameraMovementChanged                bool
	TouchCameraMovementMode                   EnumTouchCameraMovementMode
	TouchMovementChanged                      bool
	TouchMovementMode                         EnumTouchMovementMode
	UIScaleMultiplierHundredths               int
	UiNavigationKeyBindEnabled                bool
	UsedCoreGuiIsVisibleToggle                bool
	UsedCustomGuiIsVisibleToggle              bool
	UsedHideHudShortcut                       bool
	VRComfortSetting                          EnumVRComfortSetting
	VREnabled                                 bool
	VRRotationIntensity                       int
	VRSafetyBubbleMode                        EnumVRSafetyBubbleMode
	VRSmoothRotationEnabled                   bool
	VRSmoothRotationEnabledCustomOption       bool
	VRThirdPersonFollowCamEnabled             bool
	VRThirdPersonFollowCamEnabledCustomOption bool
	VignetteEnabled                           bool
	VignetteEnabledCustomOption               bool
	VoiceChatVolume                           float64
	GaID                                      string
	FullscreenChanged                         *RBXScriptSignal
	PerformanceStatsVisibleChanged            *RBXScriptSignal
	StudioModeChanged                         *RBXScriptSignal
}

type UserInputService struct {
	Instance
	AccelerometerEnabled              bool
	BottomBarSize                     Vector2
	GamepadEnabled                    bool
	GyroscopeEnabled                  bool
	KeyboardEnabled                   bool
	LegacyInputEventsEnabled          bool
	ModalEnabled                      bool
	MouseBehavior                     EnumMouseBehavior
	MouseDeltaSensitivity             float64
	MouseEnabled                      bool
	MouseIcon                         string
	MouseIconContent                  string
	MouseIconEnabled                  bool
	NavBarSize                        Vector2
	OnScreenKeyboardAnimationDuration float64
	OnScreenKeyboardPosition          Vector2
	OnScreenKeyboardSize              Vector2
	OnScreenKeyboardVisible           bool
	OverrideMouseIconBehavior         EnumOverrideMouseIconBehavior
	PreferredInput                    EnumPreferredInput
	RightBarSize                      Vector2
	StatusBarSize                     Vector2
	TouchEnabled                      bool
	TouchScreenEnabled                bool
	UserHeadCFrame                    CFrame
	VREnabled                         bool
	DeviceAccelerationChanged         *RBXScriptSignal
	DeviceGravityChanged              *RBXScriptSignal
	DeviceRotationChanged             *RBXScriptSignal
	GamepadConnected                  *RBXScriptSignal
	GamepadDisconnected               *RBXScriptSignal
	InputBegan                        *RBXScriptSignal
	InputChanged                      *RBXScriptSignal
	InputEnded                        *RBXScriptSignal
	JumpRequest                       *RBXScriptSignal
	LastInputTypeChanged              *RBXScriptSignal
	PointerAction                     *RBXScriptSignal
	StatusBarTapped                   *RBXScriptSignal
	TextBoxFocusReleased              *RBXScriptSignal
	TextBoxFocused                    *RBXScriptSignal
	TouchDrag                         *RBXScriptSignal
	TouchEnded                        *RBXScriptSignal
	TouchLongPress                    *RBXScriptSignal
	TouchMoved                        *RBXScriptSignal
	TouchPan                          *RBXScriptSignal
	TouchPinch                        *RBXScriptSignal
	TouchRotate                       *RBXScriptSignal
	TouchStarted                      *RBXScriptSignal
	TouchSwipe                        *RBXScriptSignal
	TouchTap                          *RBXScriptSignal
	TouchTapInWorld                   *RBXScriptSignal
	UserCFrameChanged                 *RBXScriptSignal
	WindowFocusReleased               *RBXScriptSignal
	WindowFocused                     *RBXScriptSignal
}

type UserService struct {
	Instance
}

type UserSettings struct {
	GenericSettings
}

type UserStorageService struct {
	LocalStorageService
}

type VRService struct {
	Instance
	AutomaticScaling            EnumVRScaling
	AvatarGestures              bool
	ControllerModels            EnumVRControllerModelMode
	DidPointerHit               bool
	FadeOutViewOnCollision      bool
	GuiInputUserCFrame          EnumUserCFrame
	LaserDistance               float64
	LaserPointer                EnumVRLaserPointerMode
	PointerHitCFrame            CFrame
	PresentationMode            EnumVRPresentationMode
	QuestASWState               bool
	QuestDisplayRefreshRate     float64
	ThirdPersonFollowCamEnabled bool
	VRDeviceAvailable           bool
	VRDeviceName                string
	VREnabled                   bool
	VRSessionActive             bool
	VRSessionState              EnumVRSessionState
	LaserPointerTriggered       *RBXScriptSignal
	NavigationRequested         *RBXScriptSignal
	TouchpadModeChanged         *RBXScriptSignal
	UserCFrameChanged           *RBXScriptSignal
	UserCFrameEnabled           *RBXScriptSignal
}

type VRStatusService struct {
	Instance
}

type ValueBase struct {
	Instance
}

type ValueCurve struct {
	Instance
	Length         int
	ValueType      string
	ValuesAndTimes string
}

type Vector3Curve struct {
	Instance
}

type Vector3Value struct {
	ValueBase
	Value   Vector3
	Changed *RBXScriptSignal
}

type VectorForce struct {
	Constraint
	ApplyAtCenterOfMass bool
	Force               Vector3
	RelativeTo          EnumActuatorRelativeTo
}

type VehicleController struct {
	Controller
}

type VehicleSeat struct {
	BasePart
	AreHingesDetected     int
	Disabled              bool
	HeadsUpDisplay        bool
	MaxSpeed              float64
	Occupant              *Humanoid
	Steer                 int
	SteerFloat            float64
	Throttle              int
	ThrottleFloat         float64
	Torque                float64
	TurnSpeed             float64
	RemoteCreateSeatWeld  *RBXScriptSignal
	RemoteDestroySeatWeld *RBXScriptSignal
}

type VelocityMotor struct {
	JointInstance
	CurrentAngle float64
	DesiredAngle float64
	Hole         *Hole
	MaxVelocity  float64
}

type VersionControlService struct {
	Instance
	ScriptCollabEnabled               bool
	ScriptCollabVersionHistoryEnabled bool
	BroadcastScriptChangesSubmitted   *RBXScriptSignal
	CommitRejectedInfo                *RBXScriptSignal
	LockedScriptBatchCommit           *RBXScriptSignal
	RequestAllEditorsSignal           *RBXScriptSignal
	ScriptBatchCommit                 *RBXScriptSignal
	ScriptChangesSubmitted            *RBXScriptSignal
	ScriptEditorAdded                 *RBXScriptSignal
	ScriptEditorRemoved               *RBXScriptSignal
	ScriptStartEdit                   *RBXScriptSignal
	ScriptStopEdit                    *RBXScriptSignal
}

type VideoCapture struct {
	Capture
	FilePath   string
	TimeLength float64
}

type VideoCaptureService struct {
	Instance
	Active         bool
	CameraID       string
	DevicesChanged *RBXScriptSignal
	Error          *RBXScriptSignal
	Started        *RBXScriptSignal
	Stopped        *RBXScriptSignal
}

type VideoDeviceInput struct {
	Instance
	Active         bool
	CameraId       string
	CaptureQuality EnumVideoDeviceCaptureQuality
	IsReady        bool
}

type VideoDisplay struct {
	GuiObject
	ResampleMode      EnumResamplerMode
	ScaleType         EnumScaleType
	TileSize          UDim2
	VideoColor3       Color3
	VideoRectOffset   Vector2
	VideoRectSize     Vector2
	VideoTransparency float64
	WiringChanged     *RBXScriptSignal
}

type VideoFrame struct {
	GuiObject
	InternalVideoUsage            EnumInternalVideoUsage
	InternalVideoUsageLabel       string
	IsLoaded                      bool
	Looped                        bool
	MaximumResolution             EnumVideoSampleSize
	Playing                       bool
	PlayingReplicating            bool
	Resolution                    Vector2
	RollOffMaxDistance            float64
	RollOffMinDistance            float64
	RollOffMode                   EnumRollOffMode
	TimeLength                    float64
	TimePosition                  float64
	TimePositionReplicating       float64
	Video                         string
	VideoContent                  string
	Volume                        float64
	DidLoop                       *RBXScriptSignal
	Ended                         *RBXScriptSignal
	Loaded                        *RBXScriptSignal
	Paused                        *RBXScriptSignal
	Played                        *RBXScriptSignal
	PlayingUpdatedFromServer      *RBXScriptSignal
	SubtitlesChanged              *RBXScriptSignal
	TimePositionUpdatedFromServer *RBXScriptSignal
}

type VideoPlayer struct {
	Instance
	AutoLoadInStudio        bool
	AutoPlayInStudio        bool
	InternalVideoUsage      EnumInternalVideoUsage
	InternalVideoUsageLabel string
	IsLoaded                bool
	IsPlaying               bool
	Looping                 bool
	MaximumResolution       EnumVideoSampleSize
	PlaybackSpeed           float64
	PlayingReplicating      bool
	Resolution              Vector2
	TimeLength              float64
	TimePosition            float64
	VideoContent            string
	Volume                  float64
	DidEnd                  *RBXScriptSignal
	DidLoop                 *RBXScriptSignal
	PlayFailed              *RBXScriptSignal
	WiringChanged           *RBXScriptSignal
}

type VideoSampler struct {
	Object
	TimeLength   float64
	VideoContent string
}

type VideoScreenCaptureService struct {
	Instance
}

type VideoService struct {
	Instance
	GameStreamingResolutionReady *RBXScriptSignal
	PlaybackReport               *RBXScriptSignal
}

type ViewportCamera struct {
	Camera
}

type ViewportFrame struct {
	GuiObject
	Ambient           Color3
	CameraCFrame      CFrame
	CameraFieldOfView float64
	CurrentCamera     *Camera
	ImageColor3       Color3
	ImageTransparency float64
	IsMirrored        bool
	LightColor        Color3
	LightDirection    Vector3
}

type VirtualFileSystem struct {
	Instance
}

type VirtualInput struct {
	Object
	ScreenInsets EnumScreenInsets
}

type VirtualInputManager struct {
	Instance
	AdditionalLuaState string
	PlaybackCompleted  *RBXScriptSignal
	RecordingCompleted *RBXScriptSignal
}

type VirtualUser struct {
	Instance
}

type VisibilityCheckDispatcher struct {
	Instance
}

type Visit struct {
	Instance
}

type VisualizationMode struct {
	Instance
	Enabled bool
	Title   string
	ToolTip string
}

type VisualizationModeCategory struct {
	Instance
	Enabled bool
	Title   string
}

type VisualizationModeService struct {
	Instance
}

type VoiceChatInternal struct {
	Instance
	VoiceChatState                EnumVoiceChatState
	LocalPlayerModerated          *RBXScriptSignal
	ParticipantsStateChanged      *RBXScriptSignal
	PlayerMicActivitySignalChange *RBXScriptSignal
	StateChanged                  *RBXScriptSignal
	TempSetMicMutedToggleMic      *RBXScriptSignal
}

type VoiceChatService struct {
	Instance
	DefaultDistanceAttenuation                      EnumVoiceChatDistanceAttenuationType
	EnableDefaultVoice                              bool
	EnableVoiceVolumeControls                       EnumRolloutState
	UseAudioApi                                     EnumAudioApiRollout
	UseNewAudioApi                                  bool
	UseNewControlPaths                              bool
	UseNewJoinFlow                                  bool
	UseStreamSwitching                              bool
	VoiceChatEnabledForPlaceOnRcc                   bool
	VoiceChatEnabledForUniverseOnRcc                bool
	ACSCleanup                                      *RBXScriptSignal
	ClientRetryJoin                                 *RBXScriptSignal
	ClientRetryJoinWithConfig                       *RBXScriptSignal
	ClientStreamSwitchAck                           *RBXScriptSignal
	FetchUserTurnAuthOperationFailed                *RBXScriptSignal
	JoinedVoice                                     *RBXScriptSignal
	JoinedVoiceV2                                   *RBXScriptSignal
	PublishStateChange                              *RBXScriptSignal
	PublishingHandshakeAcked                        *RBXScriptSignal
	PublishingHandshakeAckedWithBothSdp             *RBXScriptSignal
	PublishingHandshakeAckedWithCompressedSdp       *RBXScriptSignal
	PublishingHandshakeCompleted                    *RBXScriptSignal
	PublishingHandshakeInitiated                    *RBXScriptSignal
	PublishingHandshakeInitiatedWithBothSdp         *RBXScriptSignal
	PublishingHandshakeInitiatedWithCompressedSdp   *RBXScriptSignal
	ReJoinedVoice                                   *RBXScriptSignal
	ReJoinedVoiceV2                                 *RBXScriptSignal
	RelayCandidatesGathered                         *RBXScriptSignal
	SsrcUserIdMappingUpdate                         *RBXScriptSignal
	SubscribeStateChange                            *RBXScriptSignal
	SubscriberAudioQualitySample                    *RBXScriptSignal
	SubscriptionFeedStarted                         *RBXScriptSignal
	SubscriptionHandshakeAcked                      *RBXScriptSignal
	SubscriptionHandshakeAckedWithBothSdp           *RBXScriptSignal
	SubscriptionHandshakeAckedWithCompressedSdp     *RBXScriptSignal
	SubscriptionHandshakeCompleted                  *RBXScriptSignal
	SubscriptionHandshakeInitiated                  *RBXScriptSignal
	SubscriptionHandshakeInitiatedWithBothSdp       *RBXScriptSignal
	SubscriptionHandshakeInitiatedWithCompressedSdp *RBXScriptSignal
	SubscriptionReset                               *RBXScriptSignal
	UpdateTurnAuthInfoRequest                       *RBXScriptSignal
	UserTurnAuth                                    *RBXScriptSignal
	UserTurnAuthV2                                  *RBXScriptSignal
	VoiceChatClientVoiceCapability                  *RBXScriptSignal
	VoiceChatClientVoiceCapabilityWithConfig        *RBXScriptSignal
	VoiceChatPlayerMuteStateChangedClientToServer   *RBXScriptSignal
	VoiceChatPlayerMuteStateChangedServerToClient   *RBXScriptSignal
	VoiceChatSampleTaggedEventClientToServer        *RBXScriptSignal
	VoiceChatSampleTaggedEventServerToClient        *RBXScriptSignal
	VoiceChatStatsCollected                         *RBXScriptSignal
	VoiceChatSubscriptionInitialBatchEmpty          *RBXScriptSignal
	VoiceChatplayerMuteStatusChangedEvent           *RBXScriptSignal
	VoiceMigration                                  *RBXScriptSignal
	VoiceSetupFailed                                *RBXScriptSignal
}

type VoxelBuffer struct {
	Object
}

type WebSocketClient struct {
	Instance
	ConnectionState EnumWebSocketState
	Closed          *RBXScriptSignal
	MessageReceived *RBXScriptSignal
	Opened          *RBXScriptSignal
}

type WebSocketService struct {
	Instance
}

type WebStreamClient struct {
	Object
	ConnectionState EnumWebStreamClientState
	Closed          *RBXScriptSignal
	Error           *RBXScriptSignal
	MessageReceived *RBXScriptSignal
	Opened          *RBXScriptSignal
}

type WebViewService struct {
	Instance
	OnJavaScriptCall *RBXScriptSignal
	OnWindowClosed   *RBXScriptSignal
}

type WedgePart struct {
	FormFactorPart
}

type Weld struct {
	JointInstance
	EnableSkinning bool
}

type WeldConstraint struct {
	Instance
	Active        bool
	CFrame0       CFrame
	CFrame1       CFrame
	Enabled       bool
	Part0         *BasePart
	Part0Internal *BasePart
	Part1         *BasePart
	Part1Internal *BasePart
	State         int
}

type WindowProtocolService struct {
	Instance
	OnFullscreenChanged  *RBXScriptSignal
	OnWindowStateChanged *RBXScriptSignal
}

type Wire struct {
	Instance
	Connected      bool
	SourceInstance *Instance
	SourceName     string
	TargetInstance *Instance
	TargetName     string
}

type WireframeHandleAdornment struct {
	HandleAdornment
	Scale     Vector3
	Thickness float64
}

type Workspace struct {
	WorldRoot
	AirDensity                               float64
	AirTurbulenceIntensity                   float64
	AllowThirdPartySales                     bool
	AuthorityMode                            EnumAuthorityMode
	AvatarUnificationMode                    EnumAvatarUnificationMode
	ClientAnimatorThrottling                 EnumClientAnimatorThrottlingMode
	CollisionGroups                          string
	CurrentCamera                            *Camera
	DataModelPlaceVersion                    int
	DistributedGameTime                      float64
	EnableSLIMAvatars                        EnumRolloutState
	ExpandedTerrain                          EnumRolloutState
	ExplicitAutoJoints                       bool
	FallHeightEnabled                        bool
	FallenPartsDestroyHeight                 float64
	FilteringEnabled                         bool
	FluidForces                              EnumFluidForces
	GlobalWind                               Vector3
	Gravity                                  float64
	IKControlConstraintSupport               EnumIKControlConstraintSupport
	ImprovedPhysicsReplication               EnumRolloutState
	InputSinkEnabled                         EnumRolloutState
	InsertPoint                              Vector3
	InterpolationThrottling                  EnumInterpolationThrottlingMode
	LayeredClothingCacheOptimizations        EnumRolloutState
	LuauTypeCheckMode                        EnumLuauTypeCheckMode
	MapTVRemoteToGamepadKeycodes             EnumRolloutState
	MeshPartHeadsAndAccessories              EnumMeshPartHeadsAndAccessories
	MeshStreamingAndImprovedLods             EnumRolloutState
	ModelStreamingBehavior                   EnumModelStreamingBehavior
	NextGenerationPhysicsSolver              EnumRolloutState
	NextGenerationReplication                EnumRolloutState
	NextGenerationReplicationAlias           EnumRolloutState
	NextGenerationReplicationStorage         EnumRolloutState
	ParticlesUseDynamicWind                  EnumRolloutState
	PathfindingUseImprovedSearch             EnumPathfindingUseImprovedSearch
	PhysicsSteppingMethod                    EnumPhysicsSteppingMethod
	PlayerCharacterDestroyBehavior           EnumPlayerCharacterDestroyBehavior
	PlayerScriptsUseInputActionSystem        EnumRolloutState
	PlayerScriptsUseInputActionSystemAlias   EnumRolloutState
	PlayerScriptsUseInputActionSystemStorage EnumRolloutState
	PredictiveStreamingMode                  EnumPredictiveStreamingMode
	RejectCharacterDeletions                 EnumRejectCharacterDeletions
	RenderingCacheOptimizations              EnumRenderingCacheOptimizationMode
	ReplicationFrequency                     EnumReplicationMode
	ReplicationThroughput                    EnumReplicationMode
	Retargeting                              EnumAnimatorRetargetingMode
	SandboxedInstanceMode                    EnumSandboxedInstanceMode
	SignalBehavior                           EnumSignalBehavior
	SignalBehavior2                          EnumSignalBehavior
	SignalBehaviorAlias                      EnumSignalBehavior
	SignalBehaviorStorage                    EnumSignalBehavior
	StreamOutBehavior                        EnumStreamOutBehavior
	StreamingAdaptiveRadius                  bool
	StreamingEnabled                         bool
	StreamingEnabledAlias                    bool
	StreamingEnabledStorage                  bool
	StreamingIntegrityMode                   EnumStreamingIntegrityMode
	StreamingMinRadius                       int
	StreamingPauseMode                       EnumStreamingPauseMode
	StreamingTargetRadius                    int
	Terrain                                  *Terrain
	TerrainWeldsFixed                        bool
	ThrottleLevel                            int
	TouchEventsUseCollisionGroups            EnumRolloutState
	TouchesUseCollisionGroups                bool
	UseFixedSimulation                       EnumRolloutState
	UseFixedSimulationAlias                  EnumRolloutState
	UseFixedSimulationStorage                EnumRolloutState
	UseNewLuauTypeSolver                     EnumRolloutState
	ValidateEnabledProximityPrompt           EnumRolloutState
	WatermarkHash                            string
	PersistentLoaded                         *RBXScriptSignal
	SendServerTime                           *RBXScriptSignal
}

type WorkspaceAnnotation struct {
	Annotation
	Adornee       *PVInstance
	AdorneeOffset Vector3
}

type WorldModel struct {
	WorldRoot
	UseWorkspaceCollisionGroups bool
}

type WorldRoot struct {
	Model
	AutoSimulate                    bool
	CollisionGroupData              string
	GravityDirection                Vector3
	PhysicsStepTime                 float64
	SimulationRate                  float64
	Wind                            float64
	WindDirection                   Vector3
	CollisionGroupCollidableChanged *RBXScriptSignal
}

type WrapContentProvider struct {
	CacheableContentProvider
}

type WrapDeformer struct {
	BaseWrap
}

type WrapLayer struct {
	BaseWrap
	AutoSkin                      EnumWrapLayerAutoSkin
	BindOffset                    CFrame
	Color                         Color3
	DebugMode                     EnumWrapLayerDebugMode
	Enabled                       bool
	MaxSize                       Vector3
	NonUniformScaleContent        string
	Offset                        Vector3
	Order                         int
	Puffiness                     float64
	ReferenceMeshContent          string
	ReferenceMeshId               string
	ReferenceOrigin               CFrame
	ReferenceOriginWorld          CFrame
	RotateUniformScaleContent     string
	ShrinkFactor                  float64
	TargetShaping                 float64
	TemporaryReferenceId          string
	TemporaryReferenceMeshContent string
	UniformScaleContent           string
}

type WrapTarget struct {
	BaseWrap
	Color     Color3
	DebugMode EnumWrapTargetDebugMode
	Stiffness float64
}

type WrapTextureTransfer struct {
	Instance
	ReferenceCageMeshContent string
	UVMaxBound               Vector2
	UVMinBound               Vector2
}

func (self *AccessoryDescription) GetAppliedInstance() *Instance {
	return nil
}
func (self *AccountService) DeviceAccessTokenAvailable() bool {
	return false
}
func (self *AccountService) DeviceIntegrityAvailable() bool {
	return false
}
func (self *AccountService) GetDeviceIntegrityToken(data string) string {
	return ""
}
func (self *AccountService) MagicLogin(data string) any {
	return nil
}
func (self *AccountService) GetCredentialsHeaders() string {
	return ""
}
func (self *AccountService) GetDeviceAccessToken() string {
	return ""
}
func (self *AccountService) GetDeviceIntegrityTokenYield(data string) string {
	return ""
}
func (self *AchievementService) IsAchievementAvailable(achievementName string) bool {
	return false
}
func (self *AchievementService) IsAvailable() bool {
	return false
}
func (self *AchievementService) GrantAchievement(achievementName string) bool {
	return false
}
func (self *AchievementService) HasAchieved(achievementName string) bool {
	return false
}
func (self *Actor) BindToMessage(topic string, function any) *RBXScriptConnection {
	return nil
}
func (self *Actor) BindToMessageParallel(topic string, function any) *RBXScriptConnection {
	return nil
}
func (self *Actor) SendMessage(topic string, message any) any {
	return nil
}
func (self *AdGui) GetSingleReportAdInfo() map[string]any {
	return nil
}
func (self *AdGui) HandleLuaUIEvent(eventType EnumAdUIEventType) any {
	return nil
}
func (self *AdGui) ForwardStateToLuaUI() any {
	return nil
}
func (self *AdService) CompleteRewardedVideoGrant(userId int64, productId int64) any {
	return nil
}
func (self *AdService) CreateAdRewardFromDevProductId(devProductId int64) AdReward {
	return AdReward{}
}
func (self *AdService) GetAdTeleportInfo() any {
	return nil
}
func (self *AdService) GetInterstitialAdStatus() string {
	return ""
}
func (self *AdService) GetReportAdInfo() []any {
	return nil
}
func (self *AdService) GetUniversalAppAdsEligibility() map[string]any {
	return nil
}
func (self *AdService) HandleWhyThisAdClicked(advertiserName string, payerName string) any {
	return nil
}
func (self *AdService) HideEudsaDisclosure() any {
	return nil
}
func (self *AdService) IsAdLoaded(adFormat EnumAdFormat) bool {
	return false
}
func (self *AdService) OnDemandVideoCompleteFromUI(result EnumShowAdResult, encryptedAdTrackingData string, encryptionMetadata string, rewardDetails string) any {
	return nil
}
func (self *AdService) PlayRewardedVideoAdOnClient(player *Player, rewardDetails map[string]any, placementId int64) any {
	return nil
}
func (self *AdService) RegisterDisclosureButton(disclosureButton *GuiButton, adIntegrationPlacementId string) any {
	return nil
}
func (self *AdService) RegisterImpressionSource(instance *Instance, adIntegrationPlacementId string) any {
	return nil
}
func (self *AdService) ReturnToPublisherExperience(adTeleportMethod EnumAdTeleportMethod) any {
	return nil
}
func (self *AdService) SetAdGuiInteractivityHandlerInitialized() any {
	return nil
}

func (self *AdService) ShowVideoAd() any {
	return nil
}
func (self *AdService) SubmitAdNotification(universeId int64, isShowAdSuccessful bool, earnedReward bool, rewardProductName string, rewardProductImageAssetId int64) any {
	return nil
}
func (self *AdService) UnregisterAdOpportunity(instance *Instance) any {
	return nil
}
func (self *AdService) GetAdAvailabilityNowAsync(adFormat EnumAdFormat) map[string]any {
	return nil
}
func (self *AdService) GetAdAvailabilityNowForUniverseAsync(adFormat EnumAdFormat, universeId int64, isUniversalAppDM bool) map[string]any {
	return nil
}
func (self *AdService) GetCampaignEligibilityAsync(campaignId string, player *Player) map[string]any {
	return nil
}
func (self *AdService) RegisterAdOpportunityAsync(instance *Instance, placementId int64) any {
	return nil
}
func (self *AdService) ShowRewardedVideoAdAsync(player *Player, reward AdReward, placementId int64) EnumShowAdResult {
	return EnumShowAdResult{}
}
func (self *AdService) ShowRewardedVideoAdAtClientAsync(universeId int64) EnumShowAdResult {
	return EnumShowAdResult{}
}

func (self *AnalyticsService) FireCustomEvent(player *Instance, eventCategory string, customData any) any {
	return nil
}

func (self *AnalyticsService) FireEvent(category string, value any) any {
	return nil
}

func (self *AnalyticsService) FireInGameEconomyEvent(player *Instance, itemName string, economyAction EnumAnalyticsEconomyAction, itemCategory string, amount int, currency string, location any, customData any) any {
	return nil
}

func (self *AnalyticsService) FireLogEvent(player *Instance, logLevel EnumAnalyticsLogLevel, message string, debugInfo any, customData any) any {
	return nil
}

func (self *AnalyticsService) FirePlayerProgressionEvent(player *Instance, category string, progressionStatus EnumAnalyticsProgressionStatus, location any, statistics any, customData any) any {
	return nil
}
func (self *AnalyticsService) GetDurationLoggerTimestamp() int {
	return 0
}
func (self *AnalyticsService) LogCustomEvent(player *Player, eventName string, value float64, customFields map[string]any) any {
	return nil
}
func (self *AnalyticsService) LogEconomyEvent(player *Player, flowType EnumAnalyticsEconomyFlowType, currencyType string, amount float64, endingBalance float64, transactionType string, itemSku string, customFields map[string]any) any {
	return nil
}
func (self *AnalyticsService) LogFunnelStepEvent(player *Player, funnelName string, funnelSessionId string, step int, stepName string, customFields map[string]any) any {
	return nil
}
func (self *AnalyticsService) LogJourneyEvent(player *Player, journeyName string, nodeName string, journeySessionId string, customFields map[string]any) any {
	return nil
}
func (self *AnalyticsService) LogOnboardingFunnelStepEvent(player *Player, step int, stepName string, customFields map[string]any) any {
	return nil
}
func (self *AnalyticsService) LogProgressionCompleteEvent(player *Player, progressionPathName string, level int, levelName string, customFields map[string]any) any {
	return nil
}
func (self *AnalyticsService) LogProgressionEvent(player *Player, progressionPathName string, status EnumAnalyticsProgressionType, level int, levelName string, customFields map[string]any) any {
	return nil
}
func (self *AnalyticsService) LogProgressionFailEvent(player *Player, progressionPathName string, level int, levelName string, customFields map[string]any) any {
	return nil
}
func (self *AnalyticsService) LogProgressionStartEvent(player *Player, progressionPathName string, level int, levelName string, customFields map[string]any) any {
	return nil
}
func (self *AnalyticsService) GetPlayerSegmentsAsync(player *Player) map[string]any {
	return nil
}
func (self *AnimationClipProvider) GetAnimatedImageClipsChangedSignal(content string) *RBXScriptSignal {
	return nil
}

func (self *AnimationClipProvider) GetAnimationClip(assetId string) *AnimationClip {
	return nil
}

func (self *AnimationClipProvider) GetAnimationClipById(assetId int64, useCache bool) *AnimationClip {
	return nil
}
func (self *AnimationClipProvider) GetAnimationNodeDefinition(type_ EnumAnimationNodeType) map[string]any {
	return nil
}
func (self *AnimationClipProvider) GetAnimationNodeTypes() []any {
	return nil
}
func (self *AnimationClipProvider) GetAnimationValueNodeDefinition(type_ EnumAnimationValueNodeType) map[string]any {
	return nil
}
func (self *AnimationClipProvider) GetAnimationValueNodeTypes() []any {
	return nil
}
func (self *AnimationClipProvider) GetMemStats() map[string]any {
	return nil
}
func (self *AnimationClipProvider) RegisterActiveAnimationClip(animationClip *AnimationClip) string {
	return ""
}
func (self *AnimationClipProvider) RegisterAnimationClip(animationClip *AnimationClip) string {
	return ""
}
func (self *AnimationClipProvider) AddAnimatedImageClipAsync(content string, clipName string, frames []any) any {
	return nil
}
func (self *AnimationClipProvider) GetAnimatedImageClipFramesAsync(content string, clipName string) []any {
	return nil
}
func (self *AnimationClipProvider) GetAnimatedImageClipsAsync(content string) []any {
	return nil
}
func (self *AnimationClipProvider) GetAnimatedImageFrameIndexAtTimeAsync(content string, clipName string, timePosition float64) int {
	return 0
}
func (self *AnimationClipProvider) GetAnimationClipAsync(assetId string) *AnimationClip {
	return nil
}

func (self *AnimationClipProvider) GetAnimations(userId User) *Instance {
	return nil
}
func (self *AnimationClipProvider) GetAnimationsAsync(userId User) *Instance {
	return nil
}
func (self *AnimationClipProvider) GetClipEvaluatorAsync(assetId string) ClipEvaluator {
	return ClipEvaluator{}
}
func (self *AnimationClipProvider) ReloadAnimationClipAsync(assetId string) *AnimationClip {
	return nil
}

func (self *AnimationController) GetPlayingAnimationTracks() []any {
	return nil
}

func (self *AnimationController) LoadAnimation(animation *Animation) *AnimationTrack {
	return nil
}
func (self *AnimationFromVideoCreatorService) CreateJob(filePath string) string {
	return ""
}
func (self *AnimationFromVideoCreatorService) DownloadJobResult(jobId string, outputFilePath string) string {
	return ""
}
func (self *AnimationFromVideoCreatorService) FullProcess(videoFilePath string, progressCallback any) string {
	return ""
}
func (self *AnimationFromVideoCreatorService) GetJobStatus(jobId string) string {
	return ""
}
func (self *AnimationFromVideoCreatorStudioService) IsAgeRestricted() bool {
	return false
}
func (self *AnimationFromVideoCreatorStudioService) CreateAnimationByUploadingVideo(progressCallback any) string {
	return ""
}
func (self *AnimationFromVideoCreatorStudioService) ImportVideoWithPrompt() string {
	return ""
}
func (self *AnimationNodeDefinition) AddInputPin(pin string) any {
	return nil
}
func (self *AnimationNodeDefinition) GetOrderedInputPinNames() []any {
	return nil
}
func (self *AnimationNodeDefinition) RemoveInputPin(pin string) any {
	return nil
}
func (self *AnimationNodeDefinition) SetOrderedInputPinNames(pins []any) any {
	return nil
}
func (self *AnimationPlayer) GetParameter(name string) any {
	return nil
}
func (self *AnimationPlayer) GetParameterDefaults() map[string]any {
	return nil
}
func (self *AnimationPlayer) Pause() any {
	return nil
}
func (self *AnimationPlayer) Play() any {
	return nil
}
func (self *AnimationPlayer) SetParameter(name string, value any) any {
	return nil
}
func (self *AnimationPlayer) Stop() any {
	return nil
}
func (self *AnimationRigData) Dump() string {
	return ""
}
func (self *AnimationRigData) GetLabels() []any {
	return nil
}
func (self *AnimationRigData) GetNames() []any {
	return nil
}
func (self *AnimationRigData) GetParents() []any {
	return nil
}
func (self *AnimationRigData) GetPostTransforms() []any {
	return nil
}
func (self *AnimationRigData) GetPreTransforms() []any {
	return nil
}
func (self *AnimationRigData) GetTransforms() []any {
	return nil
}
func (self *AnimationRigData) Inspect() []any {
	return nil
}
func (self *AnimationRigData) IsValidR15() bool {
	return false
}
func (self *AnimationRigData) IsValidR15Plus() bool {
	return false
}
func (self *AnimationRigData) LoadFromModel(model *Instance) bool {
	return false
}
func (self *AnimationStreamTrack) AdjustWeight(weight float64, fadeTime float64) any {
	return nil
}
func (self *AnimationStreamTrack) GetActive() bool {
	return false
}
func (self *AnimationStreamTrack) GetTrackerData() any {
	return nil
}
func (self *AnimationStreamTrack) Play(fadeTime float64, weight float64) any {
	return nil
}
func (self *AnimationStreamTrack) Stop(fadeTime float64) any {
	return nil
}
func (self *AnimationStreamTrack) TogglePause(paused bool) any {
	return nil
}
func (self *AnimationTrack) AdjustSpeed(speed float64) any {
	return nil
}
func (self *AnimationTrack) AdjustWeight(weight float64, fadeTime float64) any {
	return nil
}
func (self *AnimationTrack) GetDebugData() map[string]any {
	return nil
}
func (self *AnimationTrack) GetInternalDebugData() map[string]any {
	return nil
}
func (self *AnimationTrack) GetMarkerReachedSignal(name string) *RBXScriptSignal {
	return nil
}
func (self *AnimationTrack) GetParameter(key string) any {
	return nil
}
func (self *AnimationTrack) GetParameterDefaults() map[string]any {
	return nil
}
func (self *AnimationTrack) GetTargetInstance(name string) *Instance {
	return nil
}
func (self *AnimationTrack) GetTargetNames() []any {
	return nil
}
func (self *AnimationTrack) GetTimeOfKeyframe(keyframeName string) float64 {
	return 0
}
func (self *AnimationTrack) Play(fadeTime float64, weight float64, speed float64) any {
	return nil
}
func (self *AnimationTrack) ResetGraph() any {
	return nil
}
func (self *AnimationTrack) SetParameter(key string, value any) any {
	return nil
}
func (self *AnimationTrack) SetTargetInstance(name string, target *Instance) any {
	return nil
}
func (self *AnimationTrack) Stop(fadeTime float64) any {
	return nil
}
func (self *AnimationTrack) UpdateGraphNodeDefinition(nodeId string, nodeDefinition *Instance) bool {
	return false
}
func (self *AnimationTrack) UpdateGraphNodeProperty(nodeId string, propertyName string, value any, inputPinName string) bool {
	return false
}
func (self *Animator) ApplyJointVelocities(motors any) any {
	return nil
}
func (self *Animator) GetPlayingAnimationTracks() []any {
	return nil
}
func (self *Animator) GetPlayingAnimationTracksCoreScript() []any {
	return nil
}
func (self *Animator) GetTrackByAnimationId(animationId string) *AnimationTrack {
	return nil
}
func (self *Animator) LoadAnimation(animation *Animation) *AnimationTrack {
	return nil
}
func (self *Animator) LoadAnimationCoreScript(animation *Animation) *AnimationTrack {
	return nil
}
func (self *Animator) LoadStreamAnimation(animation *TrackerStreamAnimation) *AnimationStreamTrack {
	return nil
}
func (self *Animator) LoadStreamAnimationForSelfieView_deprecated(animation *TrackerStreamAnimation, player *Player) *AnimationStreamTrack {
	return nil
}
func (self *Animator) LoadStreamAnimationV2(animation *TrackerStreamAnimation, player *Player, shouldLookupPlayer bool, shouldReplicate bool) *AnimationStreamTrack {
	return nil
}
func (self *Animator) RegisterEvaluationParallelCallback(callback any) any {
	return nil
}
func (self *Animator) StepAnimations(deltaTime float64) any {
	return nil
}
func (self *Animator) StepAnimationsInternal(deltaTime float64, options map[string]any) any {
	return nil
}
func (self *Animator) SynchronizeWith(otherAnimator *Animator) any {
	return nil
}
func (self *Annotation) GetRequests() map[string]any {
	return nil
}
func (self *Annotation) GetStringUniqueId() string {
	return ""
}
func (self *Annotation) IsThreadParent() bool {
	return false
}
func (self *AnnotationsService) CreateAnnotation(annotation *Annotation) any {
	return nil
}
func (self *AnnotationsService) CreateOrUpdatePlacePreference(placeId int64, userId int64, placeContentPreference EnumPlaceContentPreference) any {
	return nil
}
func (self *AnnotationsService) DeleteAnnotation(annotation *Annotation) any {
	return nil
}
func (self *AnnotationsService) EditAnnotation(uniqueId string, contents string, taggedUsers string) any {
	return nil
}
func (self *AnnotationsService) GetAnnotationThreads() []*Instance {
	return nil
}
func (self *AnnotationsService) GetPlacePreference(placeId int64, userId int64) EnumPlaceContentPreference {
	return EnumPlaceContentPreference{}
}
func (self *AnnotationsService) LoadAnnotationReplies(annotation *Annotation, reverseOrder bool, loadAll bool) any {
	return nil
}
func (self *AnnotationsService) LoadAnnotations(resolved bool) any {
	return nil
}

func (self *AnnotationsService) LoadResolvedAnnotations(count int) any {
	return nil
}
func (self *AnnotationsService) ResolveAnnotation(annotation *Annotation, resolved bool) any {
	return nil
}
func (self *AnnotationsService) CreateOrUpdateChannelPreferenceAsync(userId int64, channelId string, placeId int64, channelContentPreference EnumAnnotationChannelContentPreference) any {
	return nil
}
func (self *AnnotationsService) CreateOrUpdatePlacePreferenceAsync(userId int64, placeContentPreference EnumAnnotationPlaceContentPreference, placeId int64) any {
	return nil
}
func (self *AnnotationsService) GetChannelPreferenceAsync(userId int64, channelId string, placeId int64) EnumAnnotationChannelContentPreference {
	return EnumAnnotationChannelContentPreference{}
}
func (self *AnnotationsService) GetPlacePreferenceAsync(userId int64, placeId int64) EnumAnnotationPlaceContentPreference {
	return EnumAnnotationPlaceContentPreference{}
}
func (self *AppAgeSignalsService) IsAvailable() bool {
	return false
}
func (self *AppAgeSignalsService) GetAppAgeSignalsAsync() map[string]any {
	return nil
}
func (self *AppHandle) Call(name string, args map[string]any) string {
	return ""
}
func (self *AppHandle) Close() string {
	return ""
}
func (self *AppHandle) ExecuteLuau(source string) string {
	return ""
}
func (self *AppHandle) RunTest(testName string, args map[string]any) string {
	return ""
}
func (self *AppLifecycleObserverService) GetCurrentState() EnumAppLifecycleManagerState {
	return EnumAppLifecycleManagerState{}
}
func (self *AppLifecycleObserverService) IsDidDetachSupported() bool {
	return false
}
func (self *AppLifecycleObserverService) TriggerOnLandingPageMount() any {
	return nil
}
func (self *AppLifecycleObserverService) TriggerOnLuaAppInteractive() any {
	return nil
}
func (self *AppLifecycleObserverService) TriggerOnLuaAppReadyToRender() any {
	return nil
}
func (self *AppLifecycleObserverService) TriggerOnPageMilestone(page EnumPageType, milestone EnumPageMilestoneType) any {
	return nil
}
func (self *AppRatingPromptService) IsAppRatingPromptAvailable() bool {
	return false
}
func (self *AppRatingPromptService) ShowAppRatingPrompt() any {
	return nil
}
func (self *AppUpdateService) CanPerformBinaryUpdate() bool {
	return false
}
func (self *AppUpdateService) CheckForUpdate(handler any) any {
	return nil
}
func (self *AppUpdateService) GetProtocolLaunchUpdateName() string {
	return ""
}
func (self *AppUpdateService) GetProtocolLaunchUpdateType() string {
	return ""
}
func (self *AppUpdateService) PerformManagedUpdate() bool {
	return false
}
func (self *AssetImportService) GetAllPresets() map[string]any {
	return nil
}
func (self *AssetImportService) GetPreset(name string) map[string]any {
	return nil
}
func (self *AssetImportService) RemovePreset(name string) any {
	return nil
}
func (self *AssetImportService) SavePreset(name string, preset map[string]any) bool {
	return false
}
func (self *AssetImportService) StartSessionWithPath(filePath string) *AssetImportSession {
	return nil
}
func (self *AssetImportService) StartSingleFileWatch(filePath string) any {
	return nil
}
func (self *AssetImportService) StopSingleFileWatch(filePath string) any {
	return nil
}
func (self *AssetImportService) GetFilesInDirAsync(path string) []any {
	return nil
}
func (self *AssetImportService) PickAnimatedImageFileWithPromptAsync() string {
	return ""
}
func (self *AssetImportService) PickFileWithPromptAsync() string {
	return ""
}
func (self *AssetImportService) PickImageFileWithPrompt() string {
	return ""
}
func (self *AssetImportService) PickMeshFileWithPrompt() string {
	return ""
}
func (self *AssetImportService) PickMultipleFilesWithPrompt() []any {
	return nil
}
func (self *AssetImportService) PickTextDocumentFileWithPromptAsync() string {
	return ""
}
func (self *AssetImportService) StartSessionWithPathAsync(filePath string) *AssetImportSession {
	return nil
}

func (self *AssetImportService) UploadAssetFromContentAsync(content string, createAssetRequest map[string]any) any {
	return nil
}

func (self *AssetImportService) UploadAssetFromPathAsync(filepath string, createAssetRequest map[string]any, progressCallback any) any {
	return nil
}
func (self *AssetImportService) UploadVersionedAssetFromContentAsync(content string, createAssetRequest map[string]any, assetId int64) any {
	return nil
}
func (self *AssetImportService) UploadVersionedAssetFromPathAsync(filepath string, createAssetRequest map[string]any, assetId int64, progressCallback any) any {
	return nil
}
func (self *AssetImportSession) ApplyPreset(preset map[string]any) any {
	return nil
}
func (self *AssetImportSession) CreatePresetFromData(importData *Instance) map[string]any {
	return nil
}
func (self *AssetImportSession) GetImportTree() *Instance {
	return nil
}
func (self *AssetImportSession) GetKeyframeSequences() []*Instance {
	return nil
}
func (self *AssetImportSession) GetKeyframeSequencesForSelectedRestPose(modelInstance *Instance, restPoseSource EnumRestPoseModel) []*Instance {
	return nil
}
func (self *AssetImportSession) GetKeyframeSequencesForSelectedRestPoseWithClip(modelInstance *Instance, restPoseSource EnumRestPoseModel, animationIndex int) []*Instance {
	return nil
}
func (self *AssetImportSession) GetPlaceholderInstanceTree() *Instance {
	return nil
}
func (self *AssetImportSession) GetRigVisualization(importDataInstance *Instance) *Instance {
	return nil
}
func (self *AssetImportSession) GetUploadStatus() map[string]any {
	return nil
}
func (self *AssetImportSession) HasAnimation() bool {
	return false
}
func (self *AssetImportSession) IsAvatar() bool {
	return false
}
func (self *AssetImportSession) IsGltf() bool {
	return false
}
func (self *AssetImportSession) IsR15() bool {
	return false
}
func (self *AssetImportSession) Reset() any {
	return nil
}
func (self *AssetImportSession) UsesCustomRestPoseLua() bool {
	return false
}
func (self *AssetManagerService) GetMeshIdFromAliasName(aliasName string) int64 {
	return 0
}
func (self *AssetManagerService) GetMeshIdFromAssetId(assetId int64) int64 {
	return 0
}
func (self *AssetManagerService) GetTextureIdFromAliasName(aliasName string) int64 {
	return 0
}
func (self *AssetManagerService) GetTextureIdFromAssetId(assetId int64) int64 {
	return 0
}
func (self *AssetManagerService) InsertAudio(assetId int64, assetName string) any {
	return nil
}
func (self *AssetManagerService) InsertImage(assetId int64) any {
	return nil
}
func (self *AssetManagerService) InsertImages(assetIds []any) any {
	return nil
}
func (self *AssetManagerService) InsertMesh(aliasName string, insertWithLocation bool, sourceAssetId int64) any {
	return nil
}
func (self *AssetManagerService) InsertMeshesWithLocation(aliasNames []any, meshIds []any) any {
	return nil
}
func (self *AssetManagerService) InsertModel(modelId int64) any {
	return nil
}
func (self *AssetManagerService) InsertPackage(packageId int64) any {
	return nil
}
func (self *AssetManagerService) InsertVideo(assetId int64, assetName string) any {
	return nil
}
func (self *AssetManagerService) OpenPlace(placeId int64) any {
	return nil
}
func (self *AssetManagerService) ShowPackageDetails(packageId int64) any {
	return nil
}
func (self *AssetManagerService) UpdateAllPackages(packageId int64) any {
	return nil
}
func (self *AssetManagerService) ViewPackageOnWebsite(packageId int64) any {
	return nil
}
func (self *AssetManagerService) AddNewPlace() int64 {
	return 0
}
func (self *AssetManagerService) CreateAlias(assetType int, assetId int64, aliasName string) any {
	return nil
}
func (self *AssetManagerService) DeleteAlias(aliasName string) any {
	return nil
}
func (self *AssetManagerService) RemovePlace(placeId int64) any {
	return nil
}
func (self *AssetManagerService) RenameAlias(assetType int, assetId int64, oldAliasName string, newAliasName string) any {
	return nil
}
func (self *AssetManagerService) RenameModel(modelId int64, newName string) any {
	return nil
}
func (self *AssetManagerService) RenamePlace(placeId int64, newName string) any {
	return nil
}
func (self *AssetQualityService) CloneAndFixUpForUpload(root *Instance) *Instance {
	return nil
}
func (self *AssetQualityService) GetBundleUploadParts(root *Instance, bundleTypeId int) []any {
	return nil
}
func (self *AssetQualityService) FetchAssetQualitySummaryFromGltfAsync(gltfData string, desiredQualityChecks []any) map[string]any {
	return nil
}
func (self *AssetQualityService) FetchAssetQualitySummaryFromJobIdAsync(jobId string, desiredQualityChecks []any) map[string]any {
	return nil
}
func (self *AssetQualityService) FetchAssetQualitySummaryFromJobIdV2Async(jobId string, desiredQualityChecks []any) map[string]any {
	return nil
}
func (self *AssetQualityService) FetchAssetQualitySummaryFromUrlAsync(summaryUrl string, jobId string, desiredQualityChecks []any) map[string]any {
	return nil
}
func (self *AssetQualityService) FetchAssetQualityValidationEntriesFromModelsAsync(models []any, assetTypeIds []any, settings map[string]any) map[string]any {
	return nil
}
func (self *AssetQualityService) FetchAssetQualityValidationRawFromModelsAsync(models []any, assetTypeIds []any, settings map[string]any) map[string]any {
	return nil
}
func (self *AssetQualityService) FetchAssetQualityVisualizationDataFromUrlAsync(visualizationUrl string) map[string]any {
	return nil
}
func (self *AssetQualityService) GenerateAssetQualityGltfFromInstanceAsync(uploadModel *Model) string {
	return ""
}
func (self *AssetQualityService) ValidateForUploadAsync(instances []any, assetTypeIds []any, bundleTypeId int, consumerName string) map[string]any {
	return nil
}
func (self *AssetService) CreateEditableImage(editableImageOptions map[string]any) *EditableImage {
	return nil
}
func (self *AssetService) CreateEditableMesh(editableMeshOptions map[string]any) *EditableMesh {
	return nil
}
func (self *AssetService) DeserializeInstance(serializedInstance string) *Instance {
	return nil
}
func (self *AssetService) GetComposedDecalLayers(decal *Decal) []any {
	return nil
}
func (self *AssetService) GetOpaqueContentMetadataMap(opaqueContent string) map[string]any {
	return nil
}
func (self *AssetService) CachePartOperationsAsync(partOperations []any) any {
	return nil
}
func (self *AssetService) CanEditAssetAsync(content string) bool {
	return false
}
func (self *AssetService) ComposeDecalAsync(decal *Decal, layers []any) any {
	return nil
}
func (self *AssetService) CreateAssetAsync(object *Object, assetType EnumAssetType, requestParameters map[string]any) any {
	return nil
}
func (self *AssetService) CreateAssetVersionAsync(object *Object, assetType EnumAssetType, assetId int64, requestParameters map[string]any) any {
	return nil
}
func (self *AssetService) CreateDataModelContentAsync(content string, options map[string]any) any {
	return nil
}
func (self *AssetService) CreateDecalAsync(content map[string]any) *Decal {
	return nil
}
func (self *AssetService) CreateEditableImageAsync(content string, editableImageOptions map[string]any) *EditableImage {
	return nil
}
func (self *AssetService) CreateEditableImageFromDownloadAsync(url string) *EditableImage {
	return nil
}
func (self *AssetService) CreateEditableMeshAsync(content string, editableMeshOptions map[string]any) *EditableMesh {
	return nil
}
func (self *AssetService) CreateMeshPartAsync(meshContent string, options map[string]any) *MeshPart {
	return nil
}
func (self *AssetService) CreatePlaceAsync(placeName string, templatePlaceID int64, description string) int64 {
	return 0
}
func (self *AssetService) CreatePlaceInPlayerInventoryAsync(player *Instance, placeName string, templatePlaceID int64, description string) int64 {
	return 0
}
func (self *AssetService) CreatePlatformContentAsync(object *Object, assetType EnumAssetType, options map[string]any) string {
	return ""
}
func (self *AssetService) CreateSurfaceAppearanceAsync(content map[string]any) *SurfaceAppearance {
	return nil
}
func (self *AssetService) CreateTextContentAsync(text string) string {
	return ""
}
func (self *AssetService) CreateTextureAsync(content map[string]any) *Texture {
	return nil
}
func (self *AssetService) FetchAssetWithFormat(url string, assetFormat string, options map[string]any) []*Instance {
	return nil
}

func (self *AssetService) GetAssetIdsForPackage(packageAssetId int64) []any {
	return nil
}
func (self *AssetService) GetAssetIdsForPackageAsync(packageAssetId int64) []any {
	return nil
}
func (self *AssetService) GetAudioMetadataAsync(idList []any) []any {
	return nil
}
func (self *AssetService) GetBundleDetailsAsync(bundleId int64) map[string]any {
	return nil
}

func (self *AssetService) GetCreatorAssetID(creationID int64) int64 {
	return 0
}
func (self *AssetService) GetGamePlacesAsync() *Instance {
	return nil
}
func (self *AssetService) GetLatestVersionUriAsync(asset string) string {
	return ""
}
func (self *AssetService) LoadAssetAsync(assetId int64) *Instance {
	return nil
}
func (self *AssetService) PromptCreatePlatformContentAsync(player *Player, object *Object, assetType EnumAssetType) any {
	return nil
}
func (self *AssetService) PromptImportAnimationClipFromVideoAsync(player *Player, progressCallback any) any {
	return nil
}
func (self *AssetService) ReadImageContentAsync(content string) Buffer {
	return Buffer{}
}
func (self *AssetService) ReadTextContentAsync(content string) string {
	return ""
}
func (self *AssetService) SavePlaceAsync(requestParameters map[string]any) any {
	return nil
}

func (self *AssetService) SearchAudio(searchParameters *AudioSearchParams) *AudioPages {
	return nil
}
func (self *AssetService) SearchAudioAsync(searchParameters *AudioSearchParams) *AudioPages {
	return nil
}

func (self *Attachment) GetAxis() Vector3 {
	return Vector3{}
}
func (self *Attachment) GetConstraints() []*Instance {
	return nil
}

func (self *Attachment) GetSecondaryAxis() Vector3 {
	return Vector3{}
}

func (self *Attachment) SetAxis(axis Vector3) any {
	return nil
}

func (self *Attachment) SetSecondaryAxis(axis Vector3) any {
	return nil
}
func (self *AudioAnalyzer) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioAnalyzer) GetInputPins() []any {
	return nil
}
func (self *AudioAnalyzer) GetOutputPins() []any {
	return nil
}
func (self *AudioAnalyzer) GetSpectrum() []any {
	return nil
}
func (self *AudioChannelMixer) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioChannelMixer) GetInputPins() []any {
	return nil
}
func (self *AudioChannelMixer) GetOutputPins() []any {
	return nil
}
func (self *AudioChannelSplitter) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioChannelSplitter) GetInputPins() []any {
	return nil
}
func (self *AudioChannelSplitter) GetOutputPins() []any {
	return nil
}
func (self *AudioChorus) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioChorus) GetInputPins() []any {
	return nil
}
func (self *AudioChorus) GetOutputPins() []any {
	return nil
}
func (self *AudioCompressor) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioCompressor) GetInputPins() []any {
	return nil
}
func (self *AudioCompressor) GetOutputPins() []any {
	return nil
}
func (self *AudioDeviceInput) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioDeviceInput) GetInputPins() []any {
	return nil
}
func (self *AudioDeviceInput) GetOutputPins() []any {
	return nil
}
func (self *AudioDeviceInput) GetUserIdAccessList() []any {
	return nil
}
func (self *AudioDeviceInput) SetUserIdAccessList(userIds []any) any {
	return nil
}
func (self *AudioDeviceOutput) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioDeviceOutput) GetInputPins() []any {
	return nil
}
func (self *AudioDeviceOutput) GetOutputPins() []any {
	return nil
}
func (self *AudioDistortion) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioDistortion) GetInputPins() []any {
	return nil
}
func (self *AudioDistortion) GetOutputPins() []any {
	return nil
}
func (self *AudioEcho) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioEcho) GetInputPins() []any {
	return nil
}
func (self *AudioEcho) GetOutputPins() []any {
	return nil
}
func (self *AudioEcho) Reset() any {
	return nil
}
func (self *AudioEmitter) GetAngleAttenuation() map[string]any {
	return nil
}
func (self *AudioEmitter) GetAudibilityFor(listener *AudioListener) float64 {
	return 0
}
func (self *AudioEmitter) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioEmitter) GetDistanceAttenuation() map[string]any {
	return nil
}
func (self *AudioEmitter) GetInputPins() []any {
	return nil
}
func (self *AudioEmitter) GetInteractingListeners() []*Instance {
	return nil
}
func (self *AudioEmitter) GetOutputPins() []any {
	return nil
}
func (self *AudioEmitter) GetWorldCFrame() CoordinateFrame {
	return CoordinateFrame{}
}
func (self *AudioEmitter) SetAngleAttenuation(curve map[string]any) any {
	return nil
}
func (self *AudioEmitter) SetDistanceAttenuation(curve map[string]any) any {
	return nil
}
func (self *AudioEqualizer) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioEqualizer) GetInputPins() []any {
	return nil
}
func (self *AudioEqualizer) GetOutputPins() []any {
	return nil
}
func (self *AudioFader) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioFader) GetInputPins() []any {
	return nil
}
func (self *AudioFader) GetOutputPins() []any {
	return nil
}
func (self *AudioFilter) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioFilter) GetGainAt(frequency float64) float64 {
	return 0
}
func (self *AudioFilter) GetInputPins() []any {
	return nil
}
func (self *AudioFilter) GetOutputPins() []any {
	return nil
}
func (self *AudioFlanger) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioFlanger) GetInputPins() []any {
	return nil
}
func (self *AudioFlanger) GetOutputPins() []any {
	return nil
}
func (self *AudioFocusService) AcquireFocus(contextId int) bool {
	return false
}
func (self *AudioFocusService) GetFocusedContextId() int {
	return 0
}
func (self *AudioFocusService) GetRegisteredContexts() []any {
	return nil
}
func (self *AudioFocusService) RegisterContextIdFromLua(contextId int) any {
	return nil
}
func (self *AudioFocusService) RequestFocus(contextId int, priority int) bool {
	return false
}
func (self *AudioGate) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioGate) GetInputPins() []any {
	return nil
}
func (self *AudioGate) GetOutputPins() []any {
	return nil
}
func (self *AudioGate) Reset() any {
	return nil
}
func (self *AudioLimiter) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioLimiter) GetInputPins() []any {
	return nil
}
func (self *AudioLimiter) GetOutputPins() []any {
	return nil
}
func (self *AudioListener) GetAngleAttenuation() map[string]any {
	return nil
}
func (self *AudioListener) GetAudibilityFor(emitter *AudioEmitter) float64 {
	return 0
}
func (self *AudioListener) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioListener) GetDistanceAttenuation() map[string]any {
	return nil
}
func (self *AudioListener) GetInputPins() []any {
	return nil
}
func (self *AudioListener) GetInteractingEmitters() []*Instance {
	return nil
}
func (self *AudioListener) GetOutputPins() []any {
	return nil
}
func (self *AudioListener) GetWorldCFrame() CoordinateFrame {
	return CoordinateFrame{}
}
func (self *AudioListener) Reset() any {
	return nil
}
func (self *AudioListener) SetAngleAttenuation(curve map[string]any) any {
	return nil
}
func (self *AudioListener) SetDistanceAttenuation(curve map[string]any) any {
	return nil
}
func (self *AudioPitchShifter) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioPitchShifter) GetInputPins() []any {
	return nil
}
func (self *AudioPitchShifter) GetOutputPins() []any {
	return nil
}
func (self *AudioPlayer) Cancel(actionId int64) bool {
	return false
}
func (self *AudioPlayer) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioPlayer) GetInputPins() []any {
	return nil
}
func (self *AudioPlayer) GetOutputPins() []any {
	return nil
}
func (self *AudioPlayer) GetPlaybackState() string {
	return ""
}
func (self *AudioPlayer) Play(atTime float64) int64 {
	return 0
}
func (self *AudioPlayer) Stop(atTime float64) int64 {
	return 0
}
func (self *AudioPlayer) GetWaveformAsync(timeRange NumberRange, samples int) []any {
	return nil
}
func (self *AudioRecorder) Clear() any {
	return nil
}
func (self *AudioRecorder) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioRecorder) GetInputPins() []any {
	return nil
}
func (self *AudioRecorder) GetOutputPins() []any {
	return nil
}
func (self *AudioRecorder) GetTemporaryContent() string {
	return ""
}
func (self *AudioRecorder) Stop() any {
	return nil
}
func (self *AudioRecorder) CanRecordAsync() bool {
	return false
}
func (self *AudioRecorder) GetUnrecordableInstancesAsync() []*Instance {
	return nil
}
func (self *AudioRecorder) RecordAsync() any {
	return nil
}
func (self *AudioReverb) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioReverb) GetInputPins() []any {
	return nil
}
func (self *AudioReverb) GetOutputPins() []any {
	return nil
}
func (self *AudioReverb) Reset() any {
	return nil
}
func (self *AudioSpeechToText) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioSpeechToText) GetInputPins() []any {
	return nil
}
func (self *AudioSpeechToText) GetOutputPins() []any {
	return nil
}
func (self *AudioStreamReader) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioStreamReader) GetInputPins() []any {
	return nil
}
func (self *AudioStreamReader) GetOutputPins() []any {
	return nil
}
func (self *AudioStreamReader) Peek(into []any) int {
	return 0
}
func (self *AudioStreamReader) Read(into []any) int {
	return 0
}
func (self *AudioStreamWriter) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioStreamWriter) GetInputPins() []any {
	return nil
}
func (self *AudioStreamWriter) GetOutputPins() []any {
	return nil
}
func (self *AudioStreamWriter) Space() int {
	return 0
}
func (self *AudioStreamWriter) Write(audioBuffer []any) int {
	return 0
}
func (self *AudioTextToSpeech) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioTextToSpeech) GetInputPins() []any {
	return nil
}
func (self *AudioTextToSpeech) GetOutputPins() []any {
	return nil
}
func (self *AudioTextToSpeech) Pause() any {
	return nil
}
func (self *AudioTextToSpeech) Play() any {
	return nil
}
func (self *AudioTextToSpeech) Unload() any {
	return nil
}
func (self *AudioTextToSpeech) GetWaveformAsync(timeRange NumberRange, samples int) []any {
	return nil
}
func (self *AudioTextToSpeech) LoadAsync() EnumAssetFetchStatus {
	return EnumAssetFetchStatus{}
}
func (self *AudioTextToSpeech) LoadPlatformAsync() EnumAssetFetchStatus {
	return EnumAssetFetchStatus{}
}
func (self *AudioTremolo) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioTremolo) GetInputPins() []any {
	return nil
}
func (self *AudioTremolo) GetOutputPins() []any {
	return nil
}
func (self *AudioWindSynthesizer) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *AudioWindSynthesizer) GetInputPins() []any {
	return nil
}
func (self *AudioWindSynthesizer) GetOutputPins() []any {
	return nil
}
func (self *AuroraScript) AddTo(instance *Instance, parameters map[string]any) any {
	return nil
}
func (self *AuroraScript) GetSchema() map[string]any {
	return nil
}
func (self *AuroraScript) IsOnInstance(instance *Instance) bool {
	return false
}
func (self *AuroraScript) RemoveFrom(instance *Instance) any {
	return nil
}
func (self *AuroraScript) SignalFired(instance *Instance, topic string) *RBXScriptSignal {
	return nil
}
func (self *AuroraScriptObject) GetCurrentState() map[string]any {
	return nil
}
func (self *AuroraScriptObject) SetStateFieldValue(fieldName string, value any) any {
	return nil
}
func (self *AuroraScriptService) FindBinding(instance *Instance, scriptName string) *Object {
	return nil
}
func (self *AuroraScriptService) FindBindings(instance *Instance) map[string]any {
	return nil
}
func (self *AuroraScriptService) GetAllCollections() []any {
	return nil
}
func (self *AuroraScriptService) GetLocalFrameId() int {
	return 0
}
func (self *AuroraScriptService) SendMessage(instance *Instance, behaviorName string, functionName string, args any) any {
	return nil
}
func (self *AuroraScriptService) GetBehaviorObjects() []*Instance {
	return nil
}
func (self *AuroraScriptService) GetBehaviors() []*Instance {
	return nil
}
func (self *AuroraScriptService) GetBehaviorsForInstance(instance *Instance) []*Instance {
	return nil
}
func (self *AuroraScriptService) GetInstancesForBehavior(behavior *AuroraScript) []*Instance {
	return nil
}
func (self *AuroraService) GetPredictedInstances() []any {
	return nil
}
func (self *AuroraService) GetRemoteWorldStepId() int {
	return 0
}
func (self *AuroraService) GetServerView(target *Instance) *Instance {
	return nil
}
func (self *AuroraService) GetWorldStepId() int {
	return 0
}
func (self *AuroraService) IsInstancePredicted(target *Instance) bool {
	return false
}
func (self *AuroraService) PlayInputRecording() any {
	return nil
}
func (self *AuroraService) SetReplicationLag(seconds float64) any {
	return nil
}
func (self *AuroraService) ShowDebugVisualizer(state bool) any {
	return nil
}
func (self *AuroraService) StartInputRecording() any {
	return nil
}
func (self *AuroraService) StartPrediction(target *Instance) any {
	return nil
}
func (self *AuroraService) StepPhysics(worldSteps int, parts []*Instance) any {
	return nil
}
func (self *AuroraService) StopInputRecording() any {
	return nil
}
func (self *AuroraService) StopPrediction(target *Instance) any {
	return nil
}
func (self *AuroraService) UpdateProperties(target *Instance) any {
	return nil
}
func (self *AuthService) CanPromptAccountLinkAsync() EnumAccountLinkAvailability {
	return EnumAccountLinkAvailability{}
}
func (self *AuthService) PromptAccountLinkAsync(authorizeUrl string) EnumPromptAccountLinkResult {
	return EnumPromptAccountLinkResult{}
}
func (self *AvatarAccessoryRules) WillRemoveAccessory(humanoid *Humanoid, accessory *Accoutrement) bool {
	return false
}
func (self *AvatarChatService) DebugCounterGet(label string, playerId int64) int64 {
	return 0
}
func (self *AvatarChatService) EnableVoice() bool {
	return false
}
func (self *AvatarChatService) IsEnabled(mask int, feature EnumAvatarChatServiceFeature) bool {
	return false
}
func (self *AvatarChatService) IsPlaceEnabled() bool {
	return false
}
func (self *AvatarChatService) IsUniverseEnabled() bool {
	return false
}
func (self *AvatarChatService) PollClientFeatures() int {
	return 0
}
func (self *AvatarChatService) PollServerFeatures() int {
	return 0
}
func (self *AvatarChatService) DeviceMeetsRequirementsForFeature(feature EnumDeviceFeatureType) bool {
	return false
}
func (self *AvatarChatService) GetClientFeaturesAsync() int {
	return 0
}
func (self *AvatarChatService) GetServerFeaturesAsync() int {
	return 0
}
func (self *AvatarClothingRules) WillLimitLayeredAccessoryAsync(humanoid *Humanoid, accessory *Accoutrement) bool {
	return false
}
func (self *AvatarCreationService) ClearMockSelfieInput() any {
	return nil
}
func (self *AvatarCreationService) DeserializeAvatarModel(serializedModel string) *Instance {
	return nil
}
func (self *AvatarCreationService) GetValidationRules() map[string]any {
	return nil
}
func (self *AvatarCreationService) HandleSelfieConsentResult(consentAccepted bool) any {
	return nil
}
func (self *AvatarCreationService) HandleSelfieQRResult(success bool, resultString string) any {
	return nil
}
func (self *AvatarCreationService) SetMockSelfieInput(mockImage *EditableImage) any {
	return nil
}
func (self *AvatarCreationService) AutoSetupAvatarAsync(player *Player, autoSetupParams map[string]any, progressCallback any) string {
	return ""
}
func (self *AvatarCreationService) CreateCageMeshPartsWithScaleForExportAsync(model *Model) *Folder {
	return nil
}
func (self *AvatarCreationService) GenerateAvatar2DPreviewAsync(avatarGeneration2dPreviewParams map[string]any, progressCallback any) string {
	return ""
}
func (self *AvatarCreationService) GenerateAvatarAsync(avatarGenerationParams map[string]any, progressCallback any) string {
	return ""
}
func (self *AvatarCreationService) GetBatchTokenDetailsAsync(tokenIds []any) []any {
	return nil
}
func (self *AvatarCreationService) LoadAvatar2DPreviewAsync(previewId string) *EditableImage {
	return nil
}
func (self *AvatarCreationService) LoadGeneratedAvatarAsync(generationId string) *HumanoidDescription {
	return nil
}
func (self *AvatarCreationService) PrepareAvatarForPreviewAsync(humanoidModel *Model) any {
	return nil
}
func (self *AvatarCreationService) PromptCreateAvatarAssetAsync(tokenId string, player *Player, assetInstance *Instance, assetType EnumAvatarAssetType) any {
	return nil
}
func (self *AvatarCreationService) PromptCreateAvatarAsync(tokenId string, player *Player, humanoidDescription *HumanoidDescription) any {
	return nil
}
func (self *AvatarCreationService) PromptCreateMakeupAsync(player *Player, makeupAssetEntries []any, thumbnailHeadColor Color3) any {
	return nil
}
func (self *AvatarCreationService) PromptSelectAvatarGenerationImageAsync(player *Player) string {
	return ""
}
func (self *AvatarCreationService) RequestAvatarGenerationSessionAsync(player *Player, callback any) any {
	return nil
}
func (self *AvatarCreationService) ValidateUGCAccessoryAsync(player *Player, accessory *Instance, accessoryType EnumAccessoryType) any {
	return nil
}
func (self *AvatarCreationService) ValidateUGCBodyPartAsync(player *Player, instance *Instance, bodyPart EnumBodyPart) any {
	return nil
}
func (self *AvatarCreationService) ValidateUGCFullBodyAsync(player *Player, humanoidDescription *HumanoidDescription) any {
	return nil
}
func (self *AvatarEditorService) BustAvatarFetchCache() any {
	return nil
}
func (self *AvatarEditorService) GetAccessoryType(avatarAssetType EnumAvatarAssetType) EnumAccessoryType {
	return EnumAccessoryType{}
}
func (self *AvatarEditorService) NoPromptApplyProfileConfiguration(profileConfiguration map[string]any) bool {
	return false
}
func (self *AvatarEditorService) NoPromptCreateOutfit(humanoidDescription *HumanoidDescription, rigType EnumHumanoidRigType, name string, gearAssetId int64, outfitOptions map[string]any, outfitType any) bool {
	return false
}
func (self *AvatarEditorService) NoPromptDeleteOutfit(outfitId int64) bool {
	return false
}
func (self *AvatarEditorService) NoPromptRenameOutfit(outfitId int64, name string) bool {
	return false
}
func (self *AvatarEditorService) NoPromptSaveAvatar(humanoidDescription *HumanoidDescription, rigType EnumHumanoidRigType, saveDict map[string]any, gearAssetId int64, profileConfiguration map[string]any) bool {
	return false
}
func (self *AvatarEditorService) NoPromptSaveAvatarThumbnailCustomization(thumbnailType EnumAvatarThumbnailCustomizationType, emoteAssetId int64, cameraDistanceScale float64, yRotDeg float64, fieldOfViewDeg float64) bool {
	return false
}
func (self *AvatarEditorService) NoPromptSetFavorite(itemId int64, itemType EnumAvatarItemType, shouldFavorite bool) bool {
	return false
}
func (self *AvatarEditorService) NoPromptUpdateOutfit(outfitId int64, humanoidDescription *HumanoidDescription, rigType EnumHumanoidRigType, gearAssetId int64, outfitOptions map[string]any) bool {
	return false
}
func (self *AvatarEditorService) PerformCreateOutfitWithDescription(humanoidDescription *HumanoidDescription, name string, profileConfiguration map[string]any) any {
	return nil
}
func (self *AvatarEditorService) PerformDeleteOutfit() any {
	return nil
}
func (self *AvatarEditorService) PerformRenameOutfit(name string) any {
	return nil
}
func (self *AvatarEditorService) PerformSaveAvatarWithDescription(humanoidDescription *HumanoidDescription, addedAssets []any, removedAssets []any) any {
	return nil
}
func (self *AvatarEditorService) PerformSetFavorite() any {
	return nil
}
func (self *AvatarEditorService) PerformUpdateOutfit(humanoidDescription *HumanoidDescription, profileConfiguration map[string]any) any {
	return nil
}
func (self *AvatarEditorService) PromptAllowInventoryReadAccess() any {
	return nil
}
func (self *AvatarEditorService) PromptCreateOutfit(outfit *HumanoidDescription, rigType EnumHumanoidRigType, outfitOptions map[string]any, outfitType any) any {
	return nil
}
func (self *AvatarEditorService) PromptDeleteOutfit(outfitId int64) any {
	return nil
}
func (self *AvatarEditorService) PromptRenameOutfit(outfitId int64) any {
	return nil
}
func (self *AvatarEditorService) PromptSaveAvatar(humanoidDescription *HumanoidDescription, rigType EnumHumanoidRigType) any {
	return nil
}
func (self *AvatarEditorService) PromptSetFavorite(itemId int64, itemType EnumAvatarItemType, shouldFavorite bool) any {
	return nil
}
func (self *AvatarEditorService) PromptUpdateOutfit(outfitId int64, updatedOutfit *HumanoidDescription, rigType EnumHumanoidRigType) any {
	return nil
}
func (self *AvatarEditorService) SetAllowInventoryReadAccess(inventoryReadAccessGranted bool) any {
	return nil
}
func (self *AvatarEditorService) SignalCreateOutfitFailed() any {
	return nil
}
func (self *AvatarEditorService) SignalCreateOutfitPermissionDenied() any {
	return nil
}
func (self *AvatarEditorService) SignalDeleteOutfitFailed() any {
	return nil
}
func (self *AvatarEditorService) SignalDeleteOutfitPermissionDenied() any {
	return nil
}
func (self *AvatarEditorService) SignalRenameOutfitFailed() any {
	return nil
}
func (self *AvatarEditorService) SignalRenameOutfitPermissionDenied() any {
	return nil
}
func (self *AvatarEditorService) SignalSaveAvatarFailed() any {
	return nil
}
func (self *AvatarEditorService) SignalSaveAvatarPermissionDenied() any {
	return nil
}
func (self *AvatarEditorService) SignalSetFavoriteFailed() any {
	return nil
}
func (self *AvatarEditorService) SignalSetFavoritePermissionDenied() any {
	return nil
}
func (self *AvatarEditorService) SignalUpdateOutfitFailed() any {
	return nil
}
func (self *AvatarEditorService) SignalUpdateOutfitPermissionDenied() any {
	return nil
}
func (self *AvatarEditorService) RefreshAvatarThumbnails(thumbnailTypes []any) any {
	return nil
}

func (self *AvatarEditorService) CheckApplyDefaultClothing(humanoidDescription *HumanoidDescription) *HumanoidDescription {
	return nil
}
func (self *AvatarEditorService) CheckApplyDefaultClothingAsync(humanoidDescription *HumanoidDescription) *HumanoidDescription {
	return nil
}

func (self *AvatarEditorService) ConformToAvatarRules(humanoidDescription *HumanoidDescription) *HumanoidDescription {
	return nil
}
func (self *AvatarEditorService) ConformToAvatarRulesAsync(humanoidDescription *HumanoidDescription) *HumanoidDescription {
	return nil
}

func (self *AvatarEditorService) GetAvatarRules() map[string]any {
	return nil
}
func (self *AvatarEditorService) GetAvatarRulesAsync() map[string]any {
	return nil
}

func (self *AvatarEditorService) GetBatchItemDetails(itemIds []any, itemType EnumAvatarItemType) []any {
	return nil
}
func (self *AvatarEditorService) GetBatchItemDetailsAsync(itemIds []any, itemType EnumAvatarItemType) []any {
	return nil
}
func (self *AvatarEditorService) GetBundlesByAssetIdAsync(assetId int64, limit int64) *CatalogPages {
	return nil
}

func (self *AvatarEditorService) GetFavorite(itemId int64, itemType EnumAvatarItemType) bool {
	return false
}
func (self *AvatarEditorService) GetFavoriteAsync(itemId int64, itemType EnumAvatarItemType) bool {
	return false
}
func (self *AvatarEditorService) GetHeadShapesAsync() []any {
	return nil
}

func (self *AvatarEditorService) GetInventory(assetTypes []any) *InventoryPages {
	return nil
}
func (self *AvatarEditorService) GetInventoryAsync(assetTypes []any) *InventoryPages {
	return nil
}

func (self *AvatarEditorService) GetItemDetails(itemId int64, itemType EnumAvatarItemType) map[string]any {
	return nil
}
func (self *AvatarEditorService) GetItemDetailsAsync(itemId int64, itemType EnumAvatarItemType) map[string]any {
	return nil
}

func (self *AvatarEditorService) GetOutfitDetails(outfitId int64) map[string]any {
	return nil
}
func (self *AvatarEditorService) GetOutfitDetailsAsync(outfitId int64) map[string]any {
	return nil
}

func (self *AvatarEditorService) GetOutfits(outfitSource EnumOutfitSource, outfitType EnumOutfitType) *OutfitPages {
	return nil
}
func (self *AvatarEditorService) GetOutfitsAsync(outfitSource EnumOutfitSource, outfitType EnumOutfitType) *OutfitPages {
	return nil
}

func (self *AvatarEditorService) GetRecommendedAssets(assetType EnumAvatarAssetType, contextAssetId int64) []any {
	return nil
}
func (self *AvatarEditorService) GetRecommendedAssetsAsync(assetType EnumAvatarAssetType, contextAssetId int64) []any {
	return nil
}

func (self *AvatarEditorService) GetRecommendedBundles(bundleId int64) []any {
	return nil
}
func (self *AvatarEditorService) GetRecommendedBundlesAsync(bundleId int64) []any {
	return nil
}

func (self *AvatarEditorService) SearchCatalog(searchParameters CatalogSearchParams) *CatalogPages {
	return nil
}
func (self *AvatarEditorService) SearchCatalogAsync(searchParameters CatalogSearchParams) *CatalogPages {
	return nil
}
func (self *AvatarImportService) ImportFBXAnimationFromFilePathUserMayChooseModel(fbxFilePath string, selectedRig *Instance, userChooseModelThenImportCB any) *Instance {
	return nil
}
func (self *AvatarImportService) ImportFBXAnimationUserMayChooseModel(selectedRig *Instance, userChooseModelThenImportCB any) *Instance {
	return nil
}
func (self *AvatarImportService) ImportFbxRigWithoutSceneLoad(isR15 bool) *Instance {
	return nil
}
func (self *AvatarImportService) ImportLoadedFBXAnimation(useFBXModel bool) *Instance {
	return nil
}
func (self *AvatarImportService) LoadRigAndDetectType(promptR15Callback any) *Instance {
	return nil
}
func (self *AvatarSettings) Discard() any {
	return nil
}
func (self *AvatarSettings) Publish() any {
	return nil
}
func (self *AvatarSettings) PublishAsync() any {
	return nil
}

func (self *BadgeService) AwardBadge(userId User, badgeId int64) bool {
	return false
}
func (self *BadgeService) AwardBadgeAsync(userId User, badgeId int64) bool {
	return false
}

func (self *BadgeService) CheckUserBadgesAsync(userId User, badgeIds []any) []any {
	return nil
}
func (self *BadgeService) GetBadgeInfoAsync(badgeId int64) map[string]any {
	return nil
}
func (self *BadgeService) GetUserBadgesAsync(userId User, badgeIds []any) []any {
	return nil
}

func (self *BadgeService) IsDisabled(badgeId int64) bool {
	return false
}

func (self *BadgeService) IsLegal(badgeId int64) bool {
	return false
}

func (self *BadgeService) UserHasBadge(userId User, badgeId int64) bool {
	return false
}
func (self *BadgeService) UserHasBadgeAsync(userId User, badgeId int64) bool {
	return false
}
func (self *BaseImportData) CreatePresetFromData() map[string]any {
	return nil
}
func (self *BaseImportData) GetPreview() *Instance {
	return nil
}
func (self *BaseImportData) GetStatuses() map[string]any {
	return nil
}
func (self *BasePart) AngularAccelerationToTorque(angAcceleration Vector3, angVelocity Vector3) Vector3 {
	return Vector3{}
}
func (self *BasePart) ApplyAngularImpulse(impulse Vector3) any {
	return nil
}
func (self *BasePart) ApplyImpulse(impulse Vector3) any {
	return nil
}
func (self *BasePart) ApplyImpulseAtPosition(impulse Vector3, position Vector3) any {
	return nil
}
func (self *BasePart) BindToCollisionSummaries(callback any) *RBXScriptConnection {
	return nil
}

func (self *BasePart) BreakJoints() any {
	return nil
}
func (self *BasePart) CanCollideWith(part *BasePart) bool {
	return false
}
func (self *BasePart) CanSetNetworkOwnership() any {
	return nil
}
func (self *BasePart) GetClosestPointOnSurface(position Vector3) Vector3 {
	return Vector3{}
}
func (self *BasePart) GetConnectedParts(recursive bool) []*Instance {
	return nil
}
func (self *BasePart) GetJoints() []*Instance {
	return nil
}
func (self *BasePart) GetMass() float64 {
	return 0
}
func (self *BasePart) GetNetworkOwner() *Instance {
	return nil
}
func (self *BasePart) GetNetworkOwnershipAuto() bool {
	return false
}
func (self *BasePart) GetNoCollisionConstraints() []*Instance {
	return nil
}
func (self *BasePart) GetPhysicsCost() float64 {
	return 0
}

func (self *BasePart) GetRenderCFrame() CFrame {
	return CFrame{}
}

func (self *BasePart) GetRootPart() *Instance {
	return nil
}
func (self *BasePart) GetTouchingParts() []*Instance {
	return nil
}
func (self *BasePart) GetVelocityAtPosition(position Vector3) Vector3 {
	return Vector3{}
}
func (self *BasePart) IsGrounded() bool {
	return false
}

func (self *BasePart) MakeJoints() any {
	return nil
}
func (self *BasePart) Resize(normalId EnumNormalId, deltaAmount int) bool {
	return false
}
func (self *BasePart) SetNetworkOwner(playerInstance *Player) any {
	return nil
}
func (self *BasePart) SetNetworkOwnershipAuto() any {
	return nil
}
func (self *BasePart) TorqueToAngularAcceleration(torque Vector3, angVelocity Vector3) Vector3 {
	return Vector3{}
}
func (self *BasePart) IntersectAsync(parts []*Instance, collisionfidelity EnumCollisionFidelity, renderFidelity EnumRenderFidelity) *Instance {
	return nil
}
func (self *BasePart) SubtractAsync(parts []*Instance, collisionfidelity EnumCollisionFidelity, renderFidelity EnumRenderFidelity) *Instance {
	return nil
}
func (self *BasePart) UnionAsync(parts []*Instance, collisionfidelity EnumCollisionFidelity, renderFidelity EnumRenderFidelity) *Instance {
	return nil
}
func (self *BasePlayerGui) GetGuiObjectsAtPosition(x int, y int) []*Instance {
	return nil
}
func (self *BasePlayerGui) GetGuiObjectsInCircle(position Vector2, radius float64) []*Instance {
	return nil
}
func (self *BaseWrap) GetCageOffset() Vector3 {
	return Vector3{}
}
func (self *BaseWrap) GetFaces(cageType EnumCageType) []any {
	return nil
}
func (self *BaseWrap) GetUVs(cageType EnumCageType) []any {
	return nil
}
func (self *BaseWrap) GetVertices(cageType EnumCageType) []any {
	return nil
}
func (self *BaseWrap) IsHSRReady() bool {
	return false
}
func (self *BaseWrap) ModifyVertices(cageType EnumCageType, vertices []any) any {
	return nil
}
func (self *Beam) SetTextureOffset(offset float64) any {
	return nil
}
func (self *BillboardGui) GetScreenSpaceBounds() any {
	return nil
}
func (self *BindableEvent) Fire(arguments any) any {
	return nil
}
func (self *BindableFunction) Invoke(arguments any) any {
	return nil
}
func (self *BodyPosition) GetLastForce() Vector3 {
	return Vector3{}
}

func (self *BodyPosition) LastForce() Vector3 {
	return Vector3{}
}
func (self *BodyVelocity) GetLastForce() Vector3 {
	return Vector3{}
}
func (self *BodyVelocity) LastForce() Vector3 {
	return Vector3{}
}
func (self *BranchService) CancelMerge() any {
	return nil
}
func (self *BranchService) CompleteMerge() any {
	return nil
}
func (self *BranchService) FindInstanceByIdentity(identity ScopedInstanceIdentity) *Instance {
	return nil
}
func (self *BranchService) GetInstanceConflicts() []any {
	return nil
}
func (self *BranchService) GetMergeChanges() *DataModelDiff {
	return nil
}
func (self *BranchService) GetMergeResolution(identity ScopedInstanceIdentity, propName string) EnumMergeResolution {
	return EnumMergeResolution{}
}
func (self *BranchService) GetMergeSideEffectChanges() *DataModelDiff {
	return nil
}
func (self *BranchService) GetMergeStatus() EnumMergeStatus {
	return EnumMergeStatus{}
}
func (self *BranchService) SetMergeResolution(identity ScopedInstanceIdentity, propName string, resolution EnumMergeResolution) any {
	return nil
}
func (self *BranchService) ArchiveBranchAsync(branchPlaceId int64) any {
	return nil
}
func (self *BranchService) ComputeDiffAsync(ancestorUrl string, sourceUrl string, uploadUrl string) map[string]any {
	return nil
}
func (self *BranchService) CreateBranchAsync(sourcePlaceId int64, sourceVersionNumber int64, name string) map[string]any {
	return nil
}
func (self *BranchService) GetBranchesAsync(placeId int64, archived bool) map[string]any {
	return nil
}
func (self *BranchService) GetDiffAsync(placeId int64, baseVersion int64, targetVersion int64) *DataModelDiff {
	return nil
}
func (self *BranchService) GetMergeDetailsAsync(identities []any, maxValueBytes int) []any {
	return nil
}
func (self *BranchService) GetMergeSideCopyAsync(identity ScopedInstanceIdentity, side EnumMergeResolution) *Instance {
	return nil
}
func (self *BranchService) RestoreBranchAsync(branchPlaceId int64) any {
	return nil
}
func (self *BranchService) StartMergeAsync(sourcePlaceId int64, ancestorVersion int64) any {
	return nil
}
func (self *BranchService) UpdateBranchAsync(branchPlaceId int64, status EnumBranchStatus, name string) map[string]any {
	return nil
}
func (self *BrowserService) CloseBrowserWindow() any {
	return nil
}
func (self *BrowserService) CopyAuthCookieFromBrowserToEngine() any {
	return nil
}
func (self *BrowserService) EmitHybridEvent(moduleName string, eventName string, params string) any {
	return nil
}
func (self *BrowserService) ExecuteJavaScript(javascript string) any {
	return nil
}
func (self *BrowserService) OpenBrowserWindow(url string) any {
	return nil
}
func (self *BrowserService) OpenNativeOverlay(title string, url string) any {
	return nil
}
func (self *BrowserService) OpenWeChatAuthWindow() any {
	return nil
}
func (self *BrowserService) ReturnToJavaScript(callbackId string, success bool, params string) any {
	return nil
}
func (self *BrowserService) SendCommand(command string) any {
	return nil
}
func (self *BugReporterService) IsAvailable() bool {
	return false
}
func (self *CallingService) AnswerIncomingCall(callId string) any {
	return nil
}
func (self *CallingService) EndCall(callId string, reason string) any {
	return nil
}
func (self *CallingService) GetCallingState(callId string) map[string]any {
	return nil
}
func (self *CallingService) ReceiveIncomingCall(pushPayloadJson string) any {
	return nil
}
func (self *CallingService) CreateCallAsync(participantIds []any, chatChannelId string) map[string]any {
	return nil
}
func (self *CalloutService) AttachCallout(definitionId string, locationId string, target *Instance) any {
	return nil
}
func (self *CalloutService) DefineCallout(definitionId string, title string, description string, learnMoreURL string) any {
	return nil
}
func (self *CalloutService) DetachCalloutsByDefinitionId(definitionId string) any {
	return nil
}

func (self *Camera) GetLargestCutoffDistance(ignoreList []*Instance) float64 {
	return 0
}

func (self *Camera) GetPanSpeed() float64 {
	return 0
}
func (self *Camera) GetPartsObscuringTarget(castPoints []any, ignoreList []*Instance) []*Instance {
	return nil
}
func (self *Camera) GetRenderCFrame() CFrame {
	return CFrame{}
}
func (self *Camera) GetRoll() float64 {
	return 0
}

func (self *Camera) GetTiltSpeed() float64 {
	return 0
}

func (self *Camera) Interpolate(endPos CFrame, endFocus CFrame, duration float64) any {
	return nil
}

func (self *Camera) PanUnits(units int) any {
	return nil
}
func (self *Camera) ScreenPointToRay(x float64, y float64, depth float64) Ray {
	return Ray{}
}

func (self *Camera) SetCameraPanMode(mode EnumCameraPanMode) any {
	return nil
}
func (self *Camera) SetImageServerView(modelCoord CFrame) any {
	return nil
}
func (self *Camera) SetRoll(rollAngle float64) any {
	return nil
}

func (self *Camera) TiltUnits(units int) bool {
	return false
}
func (self *Camera) ViewportPointToRay(x float64, y float64, depth float64) Ray {
	return Ray{}
}
func (self *Camera) WorldToScreenPoint(worldPoint Vector3) any {
	return nil
}
func (self *Camera) WorldToViewportPoint(worldPoint Vector3) any {
	return nil
}
func (self *Camera) Zoom(distance float64) bool {
	return false
}
func (self *Camera) ZoomToExtents(boundingBoxCFrame CFrame, boundingBoxSize Vector3) any {
	return nil
}
func (self *CaptureService) ApplySnapshotEnvironment(snapshot *SceneSnapshot) *Instance {
	return nil
}
func (self *CaptureService) CanCaptureVideo() bool {
	return false
}
func (self *CaptureService) CaptureScreenshot(onCaptureReady any) any {
	return nil
}
func (self *CaptureService) CloneForSnapshot(instances []*Instance, includeNonArchivable bool, includeEnvironment bool, terrainRegion Region3) *SceneSnapshot {
	return nil
}
func (self *CaptureService) DeleteCapture(capturePath string) any {
	return nil
}
func (self *CaptureService) DeleteVideoCapture(videoCapture *VideoCapture) any {
	return nil
}
func (self *CaptureService) GetDeviceInfo() map[string]any {
	return nil
}
func (self *CaptureService) GetScreenshotCaptureObject(capturePath string) *Capture {
	return nil
}
func (self *CaptureService) GetTerrainRegionExtents(region *TerrainRegion) map[string]any {
	return nil
}
func (self *CaptureService) HasSnapshot(capture *Capture) bool {
	return false
}
func (self *CaptureService) IsCapturingVideo() bool {
	return false
}
func (self *CaptureService) OnCaptureBegan() any {
	return nil
}
func (self *CaptureService) OnCaptureEnded() any {
	return nil
}
func (self *CaptureService) OnCaptureObjectShared(capture *Capture) any {
	return nil
}
func (self *CaptureService) OnCapturePermissionsPromptFinished(promptId int64, wasAccepted bool) any {
	return nil
}
func (self *CaptureService) OnCaptureShared(capturePath string) any {
	return nil
}
func (self *CaptureService) OnSavePromptFinished(promptId int64, results map[string]any) any {
	return nil
}
func (self *CaptureService) OnSharePromptFinished(promptId int64, accepted bool) any {
	return nil
}
func (self *CaptureService) OnVideoCaptureShared(videoCapture *VideoCapture) any {
	return nil
}
func (self *CaptureService) PreCaptureShared(capture *Capture) string {
	return ""
}
func (self *CaptureService) PreVideoCaptureShared(videoCapture *VideoCapture) string {
	return ""
}
func (self *CaptureService) PromptSaveCapturesToGallery(captures []any, resultCallback any) any {
	return nil
}
func (self *CaptureService) PromptShareCapture(captureContent string, launchData string, onAcceptedCallback any, onDeniedCallback any) any {
	return nil
}
func (self *CaptureService) RetrieveCaptures() []any {
	return nil
}
func (self *CaptureService) RevertSnapshotEnvironment(handle *Instance) any {
	return nil
}
func (self *CaptureService) SaveCaptureObjectToExternalStorage(capture *Capture) any {
	return nil
}
func (self *CaptureService) SaveCaptureToExternalStorage(capturePath string) any {
	return nil
}
func (self *CaptureService) SaveScreenshotCapture(additionalInfo string) any {
	return nil
}
func (self *CaptureService) SaveScreenshotCaptureWithId(additionalInfo string) int64 {
	return 0
}
func (self *CaptureService) SaveVideoCaptureToExternalStorage(videoCapture *VideoCapture) any {
	return nil
}
func (self *CaptureService) StopVideoCapture() any {
	return nil
}
func (self *CaptureService) StopVideoCaptureForMCP() any {
	return nil
}
func (self *CaptureService) StopVideoCaptureInternal() any {
	return nil
}
func (self *CaptureService) TakeScreenshotCaptureAsync(onCaptureReady any, captureParams map[string]any) any {
	return nil
}
func (self *CaptureService) UploadCaptureAndPostMoment(capture *Capture, momentMetadata map[string]any, feedRegistrationInfo map[string]any) any {
	return nil
}
func (self *CaptureService) AttachSnapshotAsync(capture *Capture, snapshot *SceneSnapshot, extraRoots []*Instance) bool {
	return false
}
func (self *CaptureService) CheckMomentTextStatusAsync(token string) any {
	return nil
}
func (self *CaptureService) CheckUploadCaptureStatusAsync(token string) any {
	return nil
}
func (self *CaptureService) CheckUploadCaptureStatusForSupportTicketAsync(operationId string) any {
	return nil
}
func (self *CaptureService) CreatePostAsync(pathArr []any, caption string) map[string]any {
	return nil
}
func (self *CaptureService) DeleteCapturesAsync(pathArr []any) int64 {
	return 0
}
func (self *CaptureService) DeleteVideoCaptureAsync(videoCapture *VideoCapture) bool {
	return false
}
func (self *CaptureService) GenerateMomentTextAsync(capture *Capture, tone string) any {
	return nil
}
func (self *CaptureService) GetCaptureFilePathAsync(captureContent string) string {
	return ""
}
func (self *CaptureService) GetCaptureSizeAsync(captureContent string) Vector2 {
	return Vector2{}
}
func (self *CaptureService) GetCaptureStorageSizeAsync(pathArr []any) int64 {
	return 0
}
func (self *CaptureService) GetCaptureUploadDataAsync(capturePath string) map[string]any {
	return nil
}
func (self *CaptureService) InternalCheckPlayabilityAsync(universeId int64) bool {
	return false
}
func (self *CaptureService) InternalGetStartPlaceIdAsync(universeId int64) int64 {
	return 0
}
func (self *CaptureService) LoadSnapshotAsync(capture *Capture) map[string]any {
	return nil
}
func (self *CaptureService) PromptCaptureGalleryPermissionAsync(captureGalleryPermission EnumCaptureGalleryPermission) bool {
	return false
}
func (self *CaptureService) ReadCapturesFromGalleryAsync(captureTypeFilters []any, readFromAllEligibleExperiences bool) any {
	return nil
}
func (self *CaptureService) SaveCapturesToExternalStorageAsync(pathArr []any) int64 {
	return 0
}
func (self *CaptureService) StartUploadCaptureAsync(capture *Capture) any {
	return nil
}
func (self *CaptureService) StartUploadCaptureForSupportTicketAsync(capture *Capture) any {
	return nil
}
func (self *CaptureService) StartVideoCaptureAsync(onCaptureReady any, captureParams map[string]any) EnumVideoCaptureStartedResult {
	return EnumVideoCaptureStartedResult{}
}
func (self *CaptureService) StartVideoCaptureForMCPAsync(onCaptureReady any) EnumVideoCaptureStartedResult {
	return EnumVideoCaptureStartedResult{}
}
func (self *CaptureService) StartVideoCaptureInternalAsync() EnumVideoCaptureStartedResult {
	return EnumVideoCaptureStartedResult{}
}
func (self *CaptureService) UploadCaptureAsync(capture *Capture) any {
	return nil
}
func (self *CaptureService) UploadPostAsync(capture *Capture, postMetadata map[string]any) map[string]any {
	return nil
}
func (self *ChangeHistoryService) FinishRecording(identifier string, operation EnumFinishRecordingOperation, finalOptions map[string]any) any {
	return nil
}
func (self *ChangeHistoryService) GetCanRedo() any {
	return nil
}
func (self *ChangeHistoryService) GetCanUndo() any {
	return nil
}
func (self *ChangeHistoryService) IsRecordingInProgress(identifier string) bool {
	return false
}
func (self *ChangeHistoryService) Redo() any {
	return nil
}
func (self *ChangeHistoryService) ResetWaypoints() any {
	return nil
}
func (self *ChangeHistoryService) SetEnabled(state bool) any {
	return nil
}
func (self *ChangeHistoryService) SetWaypoint(name string) any {
	return nil
}
func (self *ChangeHistoryService) TryBeginRecording(name string, displayName string) string {
	return ""
}
func (self *ChangeHistoryService) Undo() any {
	return nil
}
func (self *ChannelTabsConfiguration) SetAbsolutePosition(value Vector2) any {
	return nil
}
func (self *ChannelTabsConfiguration) SetAbsoluteSize(value Vector2) any {
	return nil
}
func (self *Chat) ChatLocal(partOrCharacter *Instance, message string, color EnumChatColor) any {
	return nil
}
func (self *Chat) GetShouldUseLuaChat() bool {
	return false
}
func (self *Chat) InvokeChatCallback(callbackType EnumChatCallbackType, callbackArguments any) any {
	return nil
}
func (self *Chat) ReconcileCommunicationAccess() any {
	return nil
}
func (self *Chat) RegisterChatCallback(callbackType EnumChatCallbackType, callbackFunction any) any {
	return nil
}
func (self *Chat) RequestModerationModeEnabled(enabled bool) any {
	return nil
}
func (self *Chat) SetBubbleChatSettings(settings any) any {
	return nil
}
func (self *Chat) CanUserChatAsync(userId int64) bool {
	return false
}
func (self *Chat) CanUsersChatAsync(userIdFrom int64, userIdTo int64) bool {
	return false
}
func (self *Chat) FilterStringAsync(stringToFilter string, playerFrom *Player, playerTo *Player) string {
	return ""
}
func (self *Chat) FilterStringForBroadcast(stringToFilter string, playerFrom *Player) string {
	return ""
}

func (self *Chat) FilterStringForPlayerAsync(stringToFilter string, playerToFilterFor *Player) string {
	return ""
}
func (self *ChatWindowConfiguration) DeriveNewMessageProperties() *ChatWindowMessageProperties {
	return nil
}
func (self *ClientReplicator) IsStreamedOut(instance *Instance) bool {
	return false
}
func (self *ClientReplicator) RequestRCCProfilerData(frameRate int, timeFrame int) any {
	return nil
}
func (self *ClientReplicator) RequestServerStats(request bool) any {
	return nil
}
func (self *ClientStorageService) Clear() any {
	return nil
}
func (self *ClientStorageService) GetItem(key string) string {
	return ""
}
func (self *ClientStorageService) RemoveItem(key string) any {
	return nil
}
func (self *ClientStorageService) SetItem(key string, value string, options map[string]any) any {
	return nil
}
func (self *CloudClientService) CheckOfferEligibility(offerType string) bool {
	return false
}
func (self *CloudClientService) GetSessionElapsedTime() float64 {
	return 0
}
func (self *CloudClientService) ReleaseReservation(reservationToken string) any {
	return nil
}
func (self *CloudClientService) ReportOfferDecision(reservationToken string, decision string) any {
	return nil
}
func (self *CloudClientService) CheckEligibilityAsync(pool string) bool {
	return false
}
func (self *CloudClientService) CheckOfferEligibilityAsync(offerType string) bool {
	return false
}
func (self *CloudClientService) MakeOfferReservationAsync(placeId int64, offerType string) string {
	return ""
}
func (self *CloudClientService) MakeReservationAsync(placeId int64, pool string) string {
	return ""
}
func (self *CollaboratorsService) GetCollaboratorsList() []*Instance {
	return nil
}
func (self *CollaboratorsService) GetSelectionHighlightsEnabled() bool {
	return false
}
func (self *CollaboratorsService) MultiGetCanCollaborate(userIds string) any {
	return nil
}
func (self *CollaboratorsService) RequestFlyToCollaborator(collaboratorId int64) any {
	return nil
}
func (self *CollaboratorsService) ToggleSelectionHighlights(showHighlights bool) any {
	return nil
}
func (self *CollaboratorsService) ToggleTeamCreate(on bool) any {
	return nil
}
func (self *CollectionService) AddTag(instance *Instance, tag string) any {
	return nil
}
func (self *CollectionService) CreateCollection(query string, root *Instance) CollectionHandle {
	return CollectionHandle{}
}
func (self *CollectionService) GetAllCollections() []any {
	return nil
}
func (self *CollectionService) GetAllTags() []any {
	return nil
}

func (self *CollectionService) GetCollection(class string) []*Instance {
	return nil
}
func (self *CollectionService) GetCollections(instance *Instance) []any {
	return nil
}
func (self *CollectionService) GetInstanceAddedSignal(tag string) *RBXScriptSignal {
	return nil
}
func (self *CollectionService) GetInstanceRemovedSignal(tag string) *RBXScriptSignal {
	return nil
}
func (self *CollectionService) GetTagAddedSignal(instance *Instance) *RBXScriptSignal {
	return nil
}
func (self *CollectionService) GetTagRemovedSignal(instance *Instance) *RBXScriptSignal {
	return nil
}
func (self *CollectionService) GetTagged(tag string) []*Instance {
	return nil
}
func (self *CollectionService) GetTags(instance *Instance) []any {
	return nil
}
func (self *CollectionService) HasTag(instance *Instance, tag string) bool {
	return false
}
func (self *CollectionService) RemoveTag(instance *Instance, tag string) any {
	return nil
}
func (self *CommerceService) PromptCommerceProductPurchase(user *Player, commerceProductId string) any {
	return nil
}
func (self *CommerceService) PromptRealWorldCommerceBrowser(player *Player, url string) any {
	return nil
}
func (self *CommerceService) SignalPromptCommerceProductPurchaseFinished(productId string, didTryPurchase bool, checkoutSessionId string) any {
	return nil
}
func (self *CommerceService) GetCommerceProductInfoAsync(commerceProductId string) map[string]any {
	return nil
}
func (self *CommerceService) PrepareCommerceProductPurchase(commerceProductId string) map[string]any {
	return nil
}
func (self *CommerceService) UserEligibleForRealWorldCommerceAsync() bool {
	return false
}
func (self *CompositeValueCurve) GetComponentCurves() []*Instance {
	return nil
}
func (self *CompositeValueCurve) GetValueAtTime(time float64) any {
	return nil
}
func (self *ComputeFunctionService) Exists(computeFunctionId string, path string) bool {
	return false
}
func (self *ComputeFunctionService) GetComputeFunctions() []any {
	return nil
}
func (self *ComputeFunctionService) GetPaths(computeFunctionId string) []any {
	return nil
}
func (self *ComputeFunctionService) CreateComputeFunctionAsync(name string) string {
	return ""
}
func (self *ComputeFunctionService) MoveAsync(computeFunctionId string, fromPath string, toPath string) any {
	return nil
}
func (self *ComputeFunctionService) RemoveComputeFunctionAsync(computeFunctionId string) any {
	return nil
}
func (self *ComputeFunctionService) RemovePathAsync(computeFunctionId string, path string) any {
	return nil
}
func (self *ComputeFunctionService) RenameComputeFunctionAsync(computeFunctionId string, name string) any {
	return nil
}
func (self *ConfigService) ClearTestingValue(key string) any {
	return nil
}
func (self *ConfigService) SetTestingValue(key string, value any) any {
	return nil
}
func (self *ConfigService) GetConfigAsync() *ConfigSnapshot {
	return nil
}
func (self *ConfigService) GetConfigForPlayerAsync(player *Player) *ConfigSnapshot {
	return nil
}
func (self *ConfigSnapshot) GetValue(key string) any {
	return nil
}
func (self *ConfigSnapshot) GetValueChangedSignal(key string) *RBXScriptSignal {
	return nil
}
func (self *ConfigSnapshot) Refresh() any {
	return nil
}
func (self *ConnectivityService) IsNetworkStateAvailable() bool {
	return false
}

func (self *Constraint) GetDebugAppliedForce(bodyId int) Vector3 {
	return Vector3{}
}

func (self *Constraint) GetDebugAppliedTorque(bodyId int) Vector3 {
	return Vector3{}
}
func (self *ContentProvider) GetAssetFetchStatus(contentId string) EnumAssetFetchStatus {
	return EnumAssetFetchStatus{}
}
func (self *ContentProvider) GetAssetFetchStatusChangedSignal(contentId string) *RBXScriptSignal {
	return nil
}
func (self *ContentProvider) GetDependencyContentIds(root *Instance) []any {
	return nil
}
func (self *ContentProvider) GetDetailedFailedRequests() []any {
	return nil
}
func (self *ContentProvider) GetFailedRequests() []any {
	return nil
}
func (self *ContentProvider) ListEncryptedAssets() []any {
	return nil
}

func (self *ContentProvider) Preload(contentId string) any {
	return nil
}
func (self *ContentProvider) RegisterDefaultEncryptionKey(encryptionKey string) any {
	return nil
}
func (self *ContentProvider) RegisterDefaultSessionKey(sessionKey string) any {
	return nil
}
func (self *ContentProvider) RegisterEncryptedAsset(assetId string, encryptionKey string) any {
	return nil
}
func (self *ContentProvider) RegisterSessionEncryptedAsset(contentId string, sessionKey string) any {
	return nil
}
func (self *ContentProvider) SetBaseUrl(url string) any {
	return nil
}
func (self *ContentProvider) UnregisterDefaultEncryptionKey() any {
	return nil
}
func (self *ContentProvider) UnregisterEncryptedAsset(assetId string) any {
	return nil
}
func (self *ContentProvider) PreloadAsync(contentIdList []any, callbackFunction any) any {
	return nil
}
func (self *ContextActionService) BindAction(actionName string, functionToBind any, createTouchButton bool, inputTypes any) any {
	return nil
}
func (self *ContextActionService) BindActionAtPriority(actionName string, functionToBind any, createTouchButton bool, priorityLevel int, inputTypes any) any {
	return nil
}

func (self *ContextActionService) BindActionToInputTypes(actionName string, functionToBind any, createTouchButton bool, inputTypes any) any {
	return nil
}
func (self *ContextActionService) BindActivate(userInputTypeForActivation EnumUserInputType, keyCodesForActivation any) any {
	return nil
}
func (self *ContextActionService) BindCoreAction(actionName string, functionToBind any, createTouchButton bool, inputTypes any) any {
	return nil
}
func (self *ContextActionService) BindCoreActionAtPriority(actionName string, functionToBind any, createTouchButton bool, priorityLevel int, inputTypes any) any {
	return nil
}
func (self *ContextActionService) BindCoreActivate(userInputTypeForActivation EnumUserInputType, keyCodesForActivation any) any {
	return nil
}
func (self *ContextActionService) CallFunction(actionName string, state EnumUserInputState, inputObject *Instance) any {
	return nil
}
func (self *ContextActionService) FireActionButtonFoundSignal(actionName string, actionButton *Instance) any {
	return nil
}
func (self *ContextActionService) GetAllBoundActionInfo() map[string]any {
	return nil
}
func (self *ContextActionService) GetAllBoundCoreActionInfo() map[string]any {
	return nil
}
func (self *ContextActionService) GetBoundActionInfo(actionName string) map[string]any {
	return nil
}
func (self *ContextActionService) GetBoundCoreActionInfo(actionName string) map[string]any {
	return nil
}
func (self *ContextActionService) GetCurrentLocalToolIcon() string {
	return ""
}
func (self *ContextActionService) GetInputContexts() []*Instance {
	return nil
}
func (self *ContextActionService) GetInputSchemaKeyCodeTree() map[string]any {
	return nil
}
func (self *ContextActionService) SetDescription(actionName string, description string) any {
	return nil
}
func (self *ContextActionService) SetImage(actionName string, image string) any {
	return nil
}
func (self *ContextActionService) SetPosition(actionName string, position UDim2) any {
	return nil
}
func (self *ContextActionService) SetTitle(actionName string, title string) any {
	return nil
}
func (self *ContextActionService) UnbindAction(actionName string) any {
	return nil
}
func (self *ContextActionService) UnbindActivate(userInputTypeForActivation EnumUserInputType, keyCodeForActivation EnumKeyCode) any {
	return nil
}
func (self *ContextActionService) UnbindAllActions() any {
	return nil
}
func (self *ContextActionService) UnbindCoreAction(actionName string) any {
	return nil
}
func (self *ContextActionService) UnbindCoreActivate(userInputTypeForActivation EnumUserInputType, keyCodeForActivation EnumKeyCode) any {
	return nil
}
func (self *ContextActionService) GetButton(actionName string) *Instance {
	return nil
}
func (self *ControlState) AddBoolField(name string, defaultValue bool) any {
	return nil
}
func (self *ControlState) AddCFrameField(name string, defaultValue CFrame) any {
	return nil
}
func (self *ControlState) AddInstanceField(name string) any {
	return nil
}
func (self *ControlState) AddIntField(name string, defaultValue float64, min_ float64, max_ float64) any {
	return nil
}
func (self *ControlState) AddNumberField(name string, defaultValue float64, min_ float64, max_ float64) any {
	return nil
}
func (self *ControlState) AddUnitVector3Field(name string, defaultValue Vector3) any {
	return nil
}
func (self *ControlState) AddVector2Field(name string, defaultValue Vector2, maxMagnitude float64) any {
	return nil
}
func (self *ControlState) AddVector3Field(name string, defaultValue Vector3, maxMagnitude float64) any {
	return nil
}
func (self *ControlState) GetChangedState(prev EnumStateReferenceFrame, next EnumStateReferenceFrame) map[string]any {
	return nil
}
func (self *ControlState) GetReplicationWeight() float64 {
	return 0
}
func (self *ControlState) GetState(ref EnumStateReferenceFrame) map[string]any {
	return nil
}
func (self *ControlState) HasField(name string) bool {
	return false
}
func (self *ControlState) SetField(name string, value any) any {
	return nil
}
func (self *ControlState) UpdateFields(state map[string]any) any {
	return nil
}
func (self *Controller) BindButton(button EnumButton, caption string) any {
	return nil
}
func (self *Controller) GetButton(button EnumButton) bool {
	return false
}
func (self *Controller) UnbindButton(button EnumButton) any {
	return nil
}
func (self *ControllerPartSensor) GetExtents() (Vector3, Vector3) {
	return Vector3{}, Vector3{}
}
func (self *CoreGui) SetUserGuiRendering(enabled bool, guiAdornee *Instance, faceId EnumNormalId, horizontalCurvature float64) any {
	return nil
}
func (self *CoreGui) TakeScreenshot() any {
	return nil
}
func (self *CoreGui) ToggleRecording() any {
	return nil
}
func (self *CoreScriptSyncService) GetScriptFilePath(script *Instance) any {
	return nil
}
func (self *CreatorStoreService) GetAssetInfoAsync(assetId int64) map[string]any {
	return nil
}
func (self *CreatorStoreService) GetCreatorStoreProductInfoAsync(productTargetId int64, assetType string) map[string]any {
	return nil
}
func (self *CreatorStoreService) PerformCreatorStorePurchase(productTargetId int64, assetType string) map[string]any {
	return nil
}
func (self *CrossDMCommandService) GetActivePlaceSession() any {
	return nil
}
func (self *CrossDMCommandService) InstallAsync(target any, commandModule *Instance) any {
	return nil
}
func (self *CrossDMCommandService) Uninstall(handle any) any {
	return nil
}
func (self *CrossDMScriptChangeListener) IsWatchingScriptLine(scriptRef string, lineNumber int) bool {
	return false
}
func (self *CrossDMScriptChangeListener) StartWatchingScriptLine(scriptRef string, debuggerConnectionId int, lineNumber int) any {
	return nil
}
func (self *CustomEvent) GetAttachedReceivers() []*Instance {
	return nil
}
func (self *CustomEvent) SetValue(newValue float64) any {
	return nil
}
func (self *CustomEventReceiver) GetCurrentValue() float64 {
	return 0
}
func (self *CustomFaceControls) GetControl(name string) float64 {
	return 0
}
func (self *CustomFaceControls) GetControlNames() []any {
	return nil
}
func (self *CustomFaceControls) SetControl(name string, value float64) any {
	return nil
}
func (self *CustomLog) Close() any {
	return nil
}
func (self *CustomLog) GetLogPath() string {
	return ""
}
func (self *CustomLog) Open() any {
	return nil
}
func (self *CustomLog) WriteAppend(append_ string) any {
	return nil
}
func (self *DataModel) GetGameTime() float64 {
	return 0
}
func (self *DataModel) SetPlaceId(placeId int64) any {
	return nil
}
func (self *DataModel) SetUniverseId(universeId int64) any {
	return nil
}
func (self *DataModel) GetObjects(url string) []*Instance {
	return nil
}
func (self *DataModel) GetObjectsAllOrNone(url string) []*Instance {
	return nil
}
func (self *DataModel) GetObjectsList(urls []any) []any {
	return nil
}
func (self *DataModel) BindToClose(function any) any {
	return nil
}
func (self *DataModel) DefineFastFlag(name string, defaultValue bool) bool {
	return false
}
func (self *DataModel) DefineFastInt(name string, defaultValue int) int {
	return 0
}
func (self *DataModel) DefineFastString(name string, defaultValue string) string {
	return ""
}
func (self *DataModel) GetEngineFeature(name string) bool {
	return false
}
func (self *DataModel) GetFastFlag(name string) bool {
	return false
}
func (self *DataModel) GetFastInt(name string) int {
	return 0
}
func (self *DataModel) GetFastString(name string) string {
	return ""
}
func (self *DataModel) GetJobsInfo() []any {
	return nil
}

func (self *DataModel) GetMessage() string {
	return ""
}
func (self *DataModel) GetPioneerRootPlaceId() int64 {
	return 0
}
func (self *DataModel) GetPioneerSource() EnumPioneerSource {
	return EnumPioneerSource{}
}
func (self *DataModel) GetPlaySessionId() string {
	return ""
}

func (self *DataModel) GetRemoteBuildMode() bool {
	return false
}
func (self *DataModel) GetVipServerNumericId() int64 {
	return 0
}
func (self *DataModel) IsContentLoaded() bool {
	return false
}

func (self *DataModel) IsGearTypeAllowed(gearType EnumGearType) bool {
	return false
}
func (self *DataModel) IsLoaded() bool {
	return false
}
func (self *DataModel) IsPioneerApp() bool {
	return false
}
func (self *DataModel) IsUniverseMetadataLoaded() bool {
	return false
}
func (self *DataModel) Load(url string) any {
	return nil
}
func (self *DataModel) OpenLogsFolder() any {
	return nil
}
func (self *DataModel) OpenScreenshotsFolder() any {
	return nil
}
func (self *DataModel) OpenVideosFolder() any {
	return nil
}
func (self *DataModel) SetFlagVersion(name string, version int) any {
	return nil
}
func (self *DataModel) SetIsLoaded(value bool, placeSizeInBytes int) any {
	return nil
}
func (self *DataModel) Shutdown() any {
	return nil
}
func (self *DataModel) SetFastFlagForTesting(name string, newValue bool) bool {
	return false
}
func (self *DataModel) SetFastIntForTesting(name string, newValue int) int {
	return 0
}
func (self *DataModel) SetFastStringForTesting(name string, newValue string) string {
	return ""
}
func (self *DataModel) GetObjectsAsync(url string) []*Instance {
	return nil
}
func (self *DataModel) InsertObjectsAndJoinIfLegacyAsync(url string) []*Instance {
	return nil
}

func (self *DataModel) SavePlace(saveFilter EnumSaveFilter) bool {
	return false
}
func (self *DataModel) HttpGetAsync(url string, httpRequestType EnumHttpRequestType) string {
	return ""
}
func (self *DataModel) HttpPostAsync(url string, data string, contentType string, httpRequestType EnumHttpRequestType) string {
	return ""
}
func (self *DataModelDiff) GetAttributeNames(identity ScopedInstanceIdentity) []any {
	return nil
}
func (self *DataModelDiff) GetChangeType(identity ScopedInstanceIdentity) EnumDataModelChangeType {
	return EnumDataModelChangeType{}
}
func (self *DataModelDiff) GetIdentities() []any {
	return nil
}
func (self *DataModelDiff) GetPropertyNames(identity ScopedInstanceIdentity) []any {
	return nil
}
func (self *DataStore) GetVersionAsync(key string, version string) any {
	return nil
}
func (self *DataStore) GetVersionAtTimeAsync(key string, timestamp int64) any {
	return nil
}
func (self *DataStore) ListKeysAsync(prefix string, pageSize int, cursor string, excludeDeleted bool) *DataStoreKeyPages {
	return nil
}
func (self *DataStore) ListVersionsAsync(key string, sortDirection EnumSortDirection, minDate int64, maxDate int64, pageSize int) *DataStoreVersionPages {
	return nil
}

func (self *DataStore) RemoveVersionAsync(key string, version string) any {
	return nil
}
func (self *DataStoreIncrementOptions) GetMetadata() map[string]any {
	return nil
}
func (self *DataStoreIncrementOptions) SetMetadata(attributes map[string]any) any {
	return nil
}
func (self *DataStoreKeyInfo) GetMetadata() map[string]any {
	return nil
}
func (self *DataStoreKeyInfo) GetUserIds() []any {
	return nil
}
func (self *DataStoreOptions) SetExperimentalFeatures(experimentalFeatures map[string]any) any {
	return nil
}
func (self *DataStoreService) GetDataStore(name string, scope string, options *Instance) *DataStore {
	return nil
}
func (self *DataStoreService) GetGlobalDataStore() *DataStore {
	return nil
}
func (self *DataStoreService) GetOrderedDataStore(name string, scope string) *OrderedDataStore {
	return nil
}
func (self *DataStoreService) GetRequestBudgetForRequestType(requestType EnumDataStoreRequestType) int {
	return 0
}
func (self *DataStoreService) SetRateLimitForRequestType(requestType EnumDataStoreRequestType, baseLimit int, perPlayerLimit int) any {
	return nil
}
func (self *DataStoreService) ListDataStoresAsync(prefix string, pageSize int, cursor string) *DataStoreListingPages {
	return nil
}
func (self *DataStoreSetOptions) GetMetadata() map[string]any {
	return nil
}
func (self *DataStoreSetOptions) SetMetadata(attributes map[string]any) any {
	return nil
}
func (self *Debris) AddItem(item *Instance, lifetime float64) any {
	return nil
}
func (self *Debris) SetLegacyMaxItems(enabled bool) any {
	return nil
}
func (self *DebuggerConnection) AddBreakpoint(script string, line int, breakpoint *Breakpoint) any {
	return nil
}
func (self *DebuggerConnection) Close() any {
	return nil
}
func (self *DebuggerConnection) EvaluateWatch(expression string, frame *StackFrame, callback any) int {
	return 0
}
func (self *DebuggerConnection) GetFrameById(id int) *StackFrame {
	return nil
}
func (self *DebuggerConnection) GetSource(scriptRef string, status any) int {
	return 0
}
func (self *DebuggerConnection) GetThreadById(id int) *ThreadState {
	return nil
}
func (self *DebuggerConnection) GetThreads(callback any) int {
	return 0
}
func (self *DebuggerConnection) GetVariableById(id int) *DebuggerVariable {
	return nil
}
func (self *DebuggerConnection) Pause(thread *ThreadState, status any) int {
	return 0
}
func (self *DebuggerConnection) Populate(instance *Instance, callback any) int {
	return 0
}
func (self *DebuggerConnection) RemoveBreakpoint(breakpoint *Breakpoint) any {
	return nil
}
func (self *DebuggerConnection) Resume(thread *ThreadState, status any) int {
	return 0
}
func (self *DebuggerConnection) SetExceptionBreakMode(breakMode EnumDebuggerExceptionBreakMode, callback any) int {
	return 0
}
func (self *DebuggerConnection) SetVariable(variable *DebuggerVariable, value string, callback any) int {
	return 0
}
func (self *DebuggerConnection) Step(thread *ThreadState, callback any) int {
	return 0
}
func (self *DebuggerConnection) StepIn(thread *ThreadState, callback any) int {
	return 0
}
func (self *DebuggerConnection) StepOut(thread *ThreadState, callback any) int {
	return 0
}
func (self *DebuggerConnection) UpdateSelectedFrame(threadId int, frameNumber int) any {
	return nil
}
func (self *DebuggerConnectionManager) ConnectLocal(dataModel *DataModel) int {
	return 0
}
func (self *DebuggerConnectionManager) FocusConnection(connection *DebuggerConnection) any {
	return nil
}
func (self *DebuggerConnectionManager) GetAvailableConnection() *DebuggerConnection {
	return nil
}
func (self *DebuggerConnectionManager) GetConnectionById(id int) *DebuggerConnection {
	return nil
}
func (self *DebuggerLuaResponse) GetArg() any {
	return nil
}
func (self *DebuggerManager) AddDebugger(script *Instance) *Instance {
	return nil
}
func (self *DebuggerManager) EnableDebugging() any {
	return nil
}
func (self *DebuggerManager) GetDebuggers() []*Instance {
	return nil
}
func (self *DebuggerManager) Resume() any {
	return nil
}

func (self *DebuggerManager) StepIn() any {
	return nil
}

func (self *DebuggerManager) StepOut() any {
	return nil
}

func (self *DebuggerManager) StepOver() any {
	return nil
}
func (self *DebuggerUIService) EditBreakpoint(metaBreakpointId int) any {
	return nil
}
func (self *DebuggerUIService) EditWatch(expression string) any {
	return nil
}
func (self *DebuggerUIService) IsConnectionForPlayDataModel(debuggerConnectionId int) bool {
	return false
}
func (self *DebuggerUIService) OpenExceptionMessagePopup(exceptionMessage string, pausedLine int) any {
	return nil
}
func (self *DebuggerUIService) OpenScriptAtLine(guid string, debuggerConnectionId int, line int, showErrorOnFail bool) any {
	return nil
}
func (self *DebuggerUIService) Pause() any {
	return nil
}
func (self *DebuggerUIService) RemoveScriptLineMarkers(debuggerConnectionId int, allMarkers bool) any {
	return nil
}
func (self *DebuggerUIService) Resume() any {
	return nil
}
func (self *DebuggerUIService) SetCurrentThreadId(debuggerThreadId int) any {
	return nil
}
func (self *DebuggerUIService) SetScriptLineMarker(guid string, debuggerConnectionId int, line int, lineMarkerType bool) any {
	return nil
}
func (self *DebuggerUIService) SetWatchExpressions(expressions []any) any {
	return nil
}
func (self *DebuggerVariable) GetVariableByIndex(index int) *DebuggerVariable {
	return nil
}
func (self *DebuggerVariable) GetVariableByName(name string) *DebuggerVariable {
	return nil
}
func (self *DeferredAssetManagerService) CancelPrefetch() any {
	return nil
}
func (self *DeferredAssetManagerService) GetPrefetchDownloadStatus() EnumPrefetchDownloadStatus {
	return EnumPrefetchDownloadStatus{}
}
func (self *DeferredAssetManagerService) SetSwitchToGameHeld(held bool) any {
	return nil
}
func (self *DesignFoundationsService) ClearTokens() any {
	return nil
}
func (self *DesignFoundationsService) SetTokens(payload map[string]any) any {
	return nil
}
func (self *DeviceDisplayService) AcquireWakeLock(name string) *DisplayWakeLock {
	return nil
}
func (self *DeviceIdService) GetDeviceId() string {
	return ""
}
func (self *Dialog) GetCurrentPlayers() []*Instance {
	return nil
}
func (self *Dialog) SetGuiObject(gui *BillboardGui) any {
	return nil
}
func (self *Dialog) SetPlayerIsUsing(player *Instance, isUsing bool) any {
	return nil
}
func (self *Dialog) SignalDialogChoiceSelected(player *Instance, dialogChoice *Instance) any {
	return nil
}
func (self *DigitsRigDescription) GetFingerControl(fingerIndex int) Vector3 {
	return Vector3{}
}
func (self *DigitsRigDescription) GetFingerTip(fingerIndex int) Vector3 {
	return Vector3{}
}
func (self *DigitsRigDescription) GetJoint(label EnumRigLabel) *Instance {
	return nil
}
func (self *DigitsRigDescription) GetJointLabels() []any {
	return nil
}
func (self *DigitsRigDescription) GetTposeAdjustment(label EnumRigLabel) CFrame {
	return CFrame{}
}
func (self *DigitsRigDescription) SetFingerControl(fingerIndex int, control Vector3) any {
	return nil
}
func (self *DigitsRigDescription) SetFingerTip(fingerIndex int, point Vector3) any {
	return nil
}
func (self *DigitsRigDescription) SetJoint(label EnumRigLabel, joint *Instance) any {
	return nil
}
func (self *DigitsRigDescription) SetTposeAdjustment(label EnumRigLabel, transform CFrame) any {
	return nil
}
func (self *DockWidgetPluginGui) RequestRaise() any {
	return nil
}
func (self *DraftsService) DiscardEdits(scripts []*Instance) any {
	return nil
}
func (self *DraftsService) GetDraftStatus(script *Instance) EnumDraftStatusCode {
	return EnumDraftStatusCode{}
}
func (self *DraftsService) GetEditors(script *Instance) []*Instance {
	return nil
}
func (self *DraftsService) RestoreScripts(scripts []*Instance) any {
	return nil
}
func (self *DraftsService) ShowDiffsAgainstBase(scripts []*Instance) any {
	return nil
}
func (self *DraftsService) ShowDiffsAgainstServer(scripts []*Instance) any {
	return nil
}
func (self *DraftsService) ShowSourceDiffsAgainstCurrent(sources []any, scripts []*Instance) any {
	return nil
}
func (self *DraftsService) CommitEdits(scripts []*Instance) any {
	return nil
}
func (self *DraftsService) GetDrafts() []*Instance {
	return nil
}
func (self *DraftsService) UpdateToLatestVersion(scripts []*Instance) any {
	return nil
}
func (self *DragDetector) AddConstraintFunction(priority int, function any) *RBXScriptConnection {
	return nil
}
func (self *DragDetector) GetReferenceFrame() CFrame {
	return CFrame{}
}
func (self *DragDetector) RestartDrag() any {
	return nil
}
func (self *DragDetector) SetDragStyleFunction(function any) any {
	return nil
}
func (self *DragDetector) SetPermissionPolicyFunction(function any) any {
	return nil
}
func (self *Dragger) AxisRotate(axis EnumAxis) any {
	return nil
}
func (self *Dragger) MouseDown(mousePart *Instance, pointOnMousePart Vector3, parts []*Instance) any {
	return nil
}
func (self *Dragger) MouseMove(mouseRay Ray) any {
	return nil
}
func (self *Dragger) MouseUp() any {
	return nil
}
func (self *EditableImage) Destroy() any {
	return nil
}
func (self *EditableImage) DrawCircle(center Vector2, radius int, color Color3, transparency float64, combineType EnumImageCombineType, antiAliasing EnumAntiAliasing, alphaBlendType EnumImageAlphaType) any {
	return nil
}
func (self *EditableImage) DrawImage(position Vector2, image *EditableImage, combineType EnumImageCombineType, alphaBlendType EnumImageAlphaType) any {
	return nil
}
func (self *EditableImage) DrawImageProjected(projectionSource *Object, projection map[string]any, brushConfig map[string]any) any {
	return nil
}
func (self *EditableImage) DrawImageTransformed(position Vector2, scale Vector2, rotation float64, image *EditableImage, options map[string]any) any {
	return nil
}
func (self *EditableImage) DrawLine(p1 Vector2, p2 Vector2, color Color3, transparency float64, combineType EnumImageCombineType, antiAliasing EnumAntiAliasing, alphaBlendType EnumImageAlphaType) any {
	return nil
}
func (self *EditableImage) DrawRectangle(position Vector2, size Vector2, color Color3, transparency float64, combineType EnumImageCombineType, alphaBlendType EnumImageAlphaType) any {
	return nil
}
func (self *EditableImage) DrawTriangle(p1 Vector2, p2 Vector2, p3 Vector2, color Color3, transparency float64) any {
	return nil
}
func (self *EditableImage) ReadPixelsBuffer(position Vector2, size Vector2) Buffer {
	return Buffer{}
}
func (self *EditableImage) SampleImageProjected(projectionSource *Object, sourceTexture *EditableImage, projectionConfig map[string]any, brushConfig map[string]any) any {
	return nil
}
func (self *EditableImage) WritePixelsBuffer(position Vector2, size Vector2, buffer Buffer) any {
	return nil
}
func (self *EditableMesh) AddBone(boneProperties map[string]any) int64 {
	return 0
}
func (self *EditableMesh) AddColor(color Color3, alpha float64) int64 {
	return 0
}
func (self *EditableMesh) AddFace(vertexIds any) int64 {
	return 0
}
func (self *EditableMesh) AddNormal(normal Vector3) int64 {
	return 0
}
func (self *EditableMesh) AddTriangle(vertexId0 int64, vertexId1 int64, vertexId2 int64) int64 {
	return 0
}
func (self *EditableMesh) AddUV(uv Vector2) int64 {
	return 0
}
func (self *EditableMesh) AddVertex(p Vector3) int64 {
	return 0
}
func (self *EditableMesh) BatchAdd(attr EnumMeshAttribute, data []any) []any {
	return nil
}
func (self *EditableMesh) BatchGetFaceAttributes(attr EnumMeshAttribute, faceIds []any) []any {
	return nil
}
func (self *EditableMesh) BatchGetValues(ids []any) any {
	return nil
}
func (self *EditableMesh) BatchGetVertexAttributes(attr EnumMeshAttribute, vertexIds []any) []any {
	return nil
}
func (self *EditableMesh) BatchGetVertexFaceAttributes(attr EnumMeshAttribute, vertexIds []any, faceIds []any) []any {
	return nil
}
func (self *EditableMesh) BatchRemove(ids []any) any {
	return nil
}
func (self *EditableMesh) BatchSetFaceAttributes(faceIds []any, attrIdArrays []any) any {
	return nil
}
func (self *EditableMesh) BatchSetValues(ids []any, values []any) any {
	return nil
}
func (self *EditableMesh) BatchSetVertexFaceAttributes(vertexIds []any, faceIds []any, attrIds []any) any {
	return nil
}
func (self *EditableMesh) Clear() any {
	return nil
}
func (self *EditableMesh) Destroy() any {
	return nil
}
func (self *EditableMesh) FindClosestPointOnSurface(point Vector3) any {
	return nil
}
func (self *EditableMesh) FindClosestVertex(toThisPoint Vector3) int64 {
	return 0
}
func (self *EditableMesh) FindVerticesWithinSphere(center Vector3, radius float64) []any {
	return nil
}
func (self *EditableMesh) GetAdjacentFaces(faceId int64) []any {
	return nil
}
func (self *EditableMesh) GetAdjacentVertices(vertexId int64) []any {
	return nil
}
func (self *EditableMesh) GetBoneByName(boneName string) int64 {
	return 0
}
func (self *EditableMesh) GetBoneCFrame(boneId int64) CFrame {
	return CFrame{}
}
func (self *EditableMesh) GetBoneIsVirtual(boneId int64) bool {
	return false
}
func (self *EditableMesh) GetBoneName(boneId int64) string {
	return ""
}
func (self *EditableMesh) GetBoneParent(boneId int64) int64 {
	return 0
}
func (self *EditableMesh) GetBones() []any {
	return nil
}
func (self *EditableMesh) GetCenter() Vector3 {
	return Vector3{}
}
func (self *EditableMesh) GetColor(colorId int64) Color3 {
	return Color3{}
}
func (self *EditableMesh) GetColorAlpha(colorId int64) float64 {
	return 0
}
func (self *EditableMesh) GetColors() []any {
	return nil
}
func (self *EditableMesh) GetFaceColors(faceId int64) []any {
	return nil
}
func (self *EditableMesh) GetFaceNormals(faceId int64) []any {
	return nil
}
func (self *EditableMesh) GetFaceUVs(faceId int64) []any {
	return nil
}
func (self *EditableMesh) GetFaceVertices(faceId int64) []any {
	return nil
}
func (self *EditableMesh) GetFaces() []any {
	return nil
}

func (self *EditableMesh) GetFacesWithAttribute(id int64) []any {
	return nil
}
func (self *EditableMesh) GetFacesWithColor(colorId int64) []any {
	return nil
}
func (self *EditableMesh) GetFacesWithNormal(normalId int64) []any {
	return nil
}
func (self *EditableMesh) GetFacesWithUV(uvId int64) []any {
	return nil
}
func (self *EditableMesh) GetFacsCorrectivePose(actions []any) any {
	return nil
}
func (self *EditableMesh) GetFacsCorrectivePoses() []any {
	return nil
}
func (self *EditableMesh) GetFacsPose(action EnumFacsActionUnit) any {
	return nil
}
func (self *EditableMesh) GetFacsPoses() []any {
	return nil
}
func (self *EditableMesh) GetNormal(normalId int64) Vector3 {
	return Vector3{}
}
func (self *EditableMesh) GetNormals() []any {
	return nil
}
func (self *EditableMesh) GetPosition(vertexId int64) Vector3 {
	return Vector3{}
}
func (self *EditableMesh) GetSize() Vector3 {
	return Vector3{}
}
func (self *EditableMesh) GetUV(uvId int64) Vector2 {
	return Vector2{}
}
func (self *EditableMesh) GetUVs() []any {
	return nil
}
func (self *EditableMesh) GetVertexBoneWeights(vertexId int64) []any {
	return nil
}
func (self *EditableMesh) GetVertexBones(vertexId int64) []any {
	return nil
}
func (self *EditableMesh) GetVertexColors(vertexId int64) []any {
	return nil
}
func (self *EditableMesh) GetVertexFaceColor(vertexId int64, faceId int64) int64 {
	return 0
}
func (self *EditableMesh) GetVertexFaceNormal(vertexId int64, faceId int64) int64 {
	return 0
}
func (self *EditableMesh) GetVertexFaceUV(vertexId int64, faceId int64) int64 {
	return 0
}
func (self *EditableMesh) GetVertexFaces(vertexId int64) []any {
	return nil
}
func (self *EditableMesh) GetVertexNormals(vertexId int64) []any {
	return nil
}
func (self *EditableMesh) GetVertexUVs(vertexId int64) []any {
	return nil
}
func (self *EditableMesh) GetVertices() []any {
	return nil
}

func (self *EditableMesh) GetVerticesWithAttribute(id int64) []any {
	return nil
}
func (self *EditableMesh) GetVerticesWithColor(colorId int64) []any {
	return nil
}
func (self *EditableMesh) GetVerticesWithNormal(normalId int64) []any {
	return nil
}
func (self *EditableMesh) GetVerticesWithUV(uvId int64) []any {
	return nil
}
func (self *EditableMesh) IdDebugString(id int64) string {
	return ""
}
func (self *EditableMesh) MergeVertices(mergeTolerance float64) map[string]any {
	return nil
}
func (self *EditableMesh) RaycastLocal(origin Vector3, direction Vector3) any {
	return nil
}
func (self *EditableMesh) RemoveBone(boneId int64) any {
	return nil
}
func (self *EditableMesh) RemoveFace(faceId int64) any {
	return nil
}
func (self *EditableMesh) RemoveUnused() []any {
	return nil
}
func (self *EditableMesh) ResetNormal(normalId int64) any {
	return nil
}
func (self *EditableMesh) SetBoneCFrame(boneId int64, cframe CFrame) any {
	return nil
}
func (self *EditableMesh) SetBoneIsVirtual(boneId int64, virtual bool) any {
	return nil
}
func (self *EditableMesh) SetBoneName(boneId int64, name string) any {
	return nil
}
func (self *EditableMesh) SetBoneParent(boneId int64, parentBoneId int64) any {
	return nil
}
func (self *EditableMesh) SetColor(colorId int64, color Color3) any {
	return nil
}
func (self *EditableMesh) SetColorAlpha(colorId int64, alpha float64) any {
	return nil
}
func (self *EditableMesh) SetFaceColors(faceId int64, ids []any) any {
	return nil
}
func (self *EditableMesh) SetFaceNormals(faceId int64, ids []any) any {
	return nil
}
func (self *EditableMesh) SetFaceUVs(faceId int64, ids []any) any {
	return nil
}
func (self *EditableMesh) SetFaceVertices(faceId int64, ids []any) any {
	return nil
}
func (self *EditableMesh) SetFacsBonePose(action EnumFacsActionUnit, boneId int64, cframe CFrame) any {
	return nil
}
func (self *EditableMesh) SetFacsCorrectivePose(actions []any, boneIds []any, cframes []any) any {
	return nil
}
func (self *EditableMesh) SetFacsPose(action EnumFacsActionUnit, boneIds []any, cframes []any) any {
	return nil
}
func (self *EditableMesh) SetNormal(normalId int64, normal Vector3) any {
	return nil
}
func (self *EditableMesh) SetPosition(vertexId int64, p Vector3) any {
	return nil
}
func (self *EditableMesh) SetUV(uvId int64, uv Vector2) any {
	return nil
}
func (self *EditableMesh) SetVertexBoneWeights(vertexId int64, boneWeights []any) any {
	return nil
}
func (self *EditableMesh) SetVertexBones(vertexId int64, boneIDs []any) any {
	return nil
}
func (self *EditableMesh) SetVertexFaceColor(vertexId int64, faceId int64, colorId int64) any {
	return nil
}
func (self *EditableMesh) SetVertexFaceNormal(vertexId int64, faceId int64, normalId int64) any {
	return nil
}
func (self *EditableMesh) SetVertexFaceUV(vertexId int64, faceId int64, uvId int64) any {
	return nil
}
func (self *EditableMesh) Triangulate() any {
	return nil
}
func (self *EncodingService) Base64Decode(input Buffer) Buffer {
	return Buffer{}
}
func (self *EncodingService) Base64Encode(input Buffer) Buffer {
	return Buffer{}
}
func (self *EncodingService) CompressBuffer(input Buffer, algorithm EnumCompressionAlgorithm, compressionLevel int) Buffer {
	return Buffer{}
}
func (self *EncodingService) ComputeBufferHash(input Buffer, algorithm EnumHashAlgorithm) Buffer {
	return Buffer{}
}
func (self *EncodingService) ComputeStringHash(input string, algorithm EnumHashAlgorithm) string {
	return ""
}
func (self *EncodingService) DecompressBuffer(input Buffer, algorithm EnumCompressionAlgorithm) Buffer {
	return Buffer{}
}
func (self *EncodingService) GetDecompressedBufferSize(input Buffer, algorithm EnumCompressionAlgorithm) int {
	return 0
}
func (self *EulerRotationCurve) GetAnglesAtTime(time float64) []any {
	return nil
}
func (self *EulerRotationCurve) GetRotationAtTime(time float64) CFrame {
	return CFrame{}
}
func (self *EulerRotationCurve) X() *FloatCurve {
	return nil
}
func (self *EulerRotationCurve) Y() *FloatCurve {
	return nil
}
func (self *EulerRotationCurve) Z() *FloatCurve {
	return nil
}
func (self *EventIngestService) SendEventDeferred(target string, eventContext string, eventName string, additionalArgs map[string]any) any {
	return nil
}
func (self *EventIngestService) SendEventImmediately(target string, eventContext string, eventName string, additionalArgs map[string]any) any {
	return nil
}
func (self *EventIngestService) SetRBXEvent(target string, eventContext string, eventName string, additionalArgs map[string]any) any {
	return nil
}
func (self *EventIngestService) SetRBXEventStream(target string, eventContext string, eventName string, additionalArgs map[string]any) any {
	return nil
}
func (self *ExampleV2Service) PrintHello() any {
	return nil
}
func (self *ExecutedRemoteCommand) RunMoreCode(code string, args any) any {
	return nil
}
func (self *ExecutedRemoteCommand) SendUpdate(args any) any {
	return nil
}
func (self *ExecutedRemoteCommand) Stop() any {
	return nil
}
func (self *ExperienceAuthService) ScopeCheckUIComplete(guid string, scopes []any, result EnumScopeCheckResult, metadata map[string]any) any {
	return nil
}
func (self *ExperienceNotificationService) InvokeOptInPromptClosed() any {
	return nil
}
func (self *ExperienceNotificationService) PromptOptIn() any {
	return nil
}
func (self *ExperienceNotificationService) CanPromptOptInAsync() bool {
	return false
}
func (self *ExperienceService) ConsumePendingExperienceLeaveWithReason() map[string]any {
	return nil
}
func (self *ExperienceService) ExecuteCrossExperienceCall(callId string, params map[string]any, successCallback any, errorCallback any) any {
	return nil
}
func (self *ExperienceService) GetConnectedServerInfo() map[string]any {
	return nil
}
func (self *ExperienceService) GetConnectedServerProbeSnapshot() []any {
	return nil
}
func (self *ExperienceService) GetFollowUserId() int64 {
	return 0
}
func (self *ExperienceService) GetPendingJoinAttempt() map[string]any {
	return nil
}
func (self *ExperienceService) GetPlaceJoinState() string {
	return ""
}
func (self *ExperienceService) GetQueuePosition() int {
	return 0
}
func (self *ExperienceService) IsInExperience() bool {
	return false
}
func (self *ExperienceService) LaunchExperience(params map[string]any) string {
	return ""
}
func (self *ExperienceService) LaunchExperienceFromSource(params map[string]any, source string) string {
	return ""
}
func (self *ExperienceService) LaunchExperienceFromSourceWithCallback(params map[string]any, source string, callback any) any {
	return nil
}
func (self *ExperienceService) LeaveExperienceWithReason(reason string) any {
	return nil
}
func (self *ExperienceService) RegisterForExperienceJoin(callback any) *RBXScriptConnection {
	return nil
}
func (self *ExperienceService) RegisterForExperienceLeave(callback any) *RBXScriptConnection {
	return nil
}
func (self *ExperienceService) SetConnectedServerProbingActive(active bool) bool {
	return false
}
func (self *ExperienceService) StartCrossExperience(type_ string, params map[string]any) any {
	return nil
}
func (self *ExperienceService) StopCrossExperience(type_ string, params map[string]any) any {
	return nil
}
func (self *ExperienceStateCaptureService) CanEnterCaptureMode() bool {
	return false
}
func (self *ExperienceStateCaptureService) ResetHighlight() any {
	return nil
}
func (self *ExperienceStateCaptureService) ToggleCaptureMode() any {
	return nil
}
func (self *ExperienceStateRecordingService) ExitPlayback() any {
	return nil
}
func (self *ExperienceStateRecordingService) GetCurrentPlaybackRestartFrames() []any {
	return nil
}
func (self *ExperienceStateRecordingService) GetPlaybackCurrentFrame() int64 {
	return 0
}
func (self *ExperienceStateRecordingService) GetPlaybackMode() EnumExperienceStateRecordingPlaybackMode {
	return EnumExperienceStateRecordingPlaybackMode{}
}
func (self *ExperienceStateRecordingService) SetPlaybackFrame(frame int64) any {
	return nil
}
func (self *ExperienceStateRecordingService) SetPlaybackFramesPerStep(framesPerStep int) any {
	return nil
}
func (self *ExperienceStateRecordingService) SetPlaybackMode(mode EnumExperienceStateRecordingPlaybackMode) any {
	return nil
}
func (self *ExperienceStateRecordingService) SetPlaybackPercentage(percentage float64) any {
	return nil
}
func (self *ExperienceStateRecordingService) LoadPlaybackAsync(uri string, placeFileUri string, mode EnumExperienceStateRecordingLoadMode, sourceType EnumExperienceStateRecordingLoadSourceType) map[string]any {
	return nil
}
func (self *ExplorerFilter) BeginSearch(root *Instance) any {
	return nil
}
func (self *ExplorerFilter) GetAutocompleter() *ExplorerFilterAutocompleter {
	return nil
}
func (self *ExplorerFilter) GetErrors() []any {
	return nil
}
func (self *ExplorerFilter) GetLexemes() []any {
	return nil
}
func (self *ExplorerFilter) GetSearchResults(maxCandidatesToExplore int) []*Instance {
	return nil
}
func (self *ExplorerFilter) HasMoreResults() bool {
	return false
}
func (self *ExplorerFilter) InstancePassesFilter(instance *Instance) bool {
	return false
}
func (self *ExplorerFilter) SetFilter(search string) any {
	return nil
}
func (self *ExplorerFilterAutocompleter) GetSuggestions() []any {
	return nil
}
func (self *ExplorerServiceVisibilityService) GetServiceVisibility(service *Instance) bool {
	return false
}
func (self *ExternalIdentityService) CancelActiveOperation() any {
	return nil
}
func (self *ExternalIdentityService) AcquireProofAsync(provider string, nonce string, browserStartUrl string) any {
	return nil
}
func (self *ExternalIdentityService) GetCapabilitiesAsync() map[string]any {
	return nil
}
func (self *FaceAnimatorService) GetTrackerLodController() *TrackerLodController {
	return nil
}
func (self *FaceAnimatorService) Init(videoEnabled bool, audioEnabled bool) any {
	return nil
}
func (self *FaceAnimatorService) IsStarted() bool {
	return false
}
func (self *FaceAnimatorService) Start() any {
	return nil
}
func (self *FaceAnimatorService) Step() any {
	return nil
}
func (self *FaceAnimatorService) Stop() any {
	return nil
}
func (self *FaceControls) GetStaticFacialPose() *FaceControls {
	return nil
}
func (self *FaceControls) HasOverrideFACSData() bool {
	return false
}
func (self *FaceControls) SetStaticFacialPose(pose *Instance) any {
	return nil
}
func (self *FacialAgeEstimationService) IsAvailable() bool {
	return false
}
func (self *FacialAgeEstimationService) InquiryAsync(inquiryRequest map[string]any) map[string]any {
	return nil
}
func (self *FacialAnimationRecordingService) IsAgeRestricted() bool {
	return false
}
func (self *FacialAnimationRecordingService) CheckOrRequestCameraPermission() string {
	return ""
}
func (self *FacialAnimationStreamingServiceStats) Get(label string) int64 {
	return 0
}
func (self *FacialAnimationStreamingServiceStats) GetWithPlayerId(label string, playerId int64) int64 {
	return 0
}
func (self *FacialAnimationStreamingServiceV2) GetStats() *FacialAnimationStreamingServiceStats {
	return nil
}
func (self *FacialAnimationStreamingServiceV2) IsAudioEnabled(mask int) bool {
	return false
}
func (self *FacialAnimationStreamingServiceV2) IsPlaceEnabled(mask int) bool {
	return false
}
func (self *FacialAnimationStreamingServiceV2) IsServerEnabled(mask int) bool {
	return false
}
func (self *FacialAnimationStreamingServiceV2) IsVideoEnabled(mask int) bool {
	return false
}
func (self *FacialAnimationStreamingServiceV2) ResolveStateForUser(userId int64) int {
	return 0
}
func (self *FeatureMatchingService) CreateSearchParams() *FeatureSearchParams {
	return nil
}
func (self *FeatureMatchingService) CreateTable(schema map[string]any, rawFeatures any, offset any, scale any, metadataColumns map[string]any) *FeatureMatchingTable {
	return nil
}
func (self *FeatureMatchingService) Load(featureTable *FeatureMatchingTable) *FeatureMatchingSession {
	return nil
}
func (self *FeatureMatchingService) LoadAsync(source string) *FeatureMatchingSession {
	return nil
}
func (self *FeatureMatchingSession) GetChannels() []any {
	return nil
}
func (self *FeatureMatchingSession) GetDimensionCount() int {
	return 0
}
func (self *FeatureMatchingSession) GetFeatureRow(row int) Buffer {
	return Buffer{}
}
func (self *FeatureMatchingSession) GetFeatureRows(rows []any) []any {
	return nil
}
func (self *FeatureMatchingSession) GetMetadataRow(row int) map[string]any {
	return nil
}
func (self *FeatureMatchingSession) GetRowCount() int {
	return 0
}
func (self *FeatureMatchingSession) GetSchemaName() string {
	return ""
}
func (self *FeatureMatchingSession) GetTagColumns() []any {
	return nil
}
func (self *FeatureMatchingSession) Search(query Buffer, params *FeatureSearchParams) map[string]any {
	return nil
}
func (self *FeatureMatchingSession) SearchBatch(queries []any, sharedParams *FeatureSearchParams, perQueryParams []any) []any {
	return nil
}
func (self *FeatureMatchingSession) StandardizeQuery(query Buffer) Buffer {
	return Buffer{}
}
func (self *FeatureMatchingTable) GetSchema() map[string]any {
	return nil
}
func (self *FeatureSearchParams) GetChannelWeights() map[string]any {
	return nil
}
func (self *FeatureSearchParams) GetCostBiases() []any {
	return nil
}
func (self *FeatureSearchParams) GetFilters() map[string]any {
	return nil
}
func (self *FeatureSearchParams) GetReturnedFields() []any {
	return nil
}
func (self *FeatureSearchParams) SetChannelWeights(weights map[string]any) any {
	return nil
}
func (self *FeatureSearchParams) SetCostBiases(costBiases []any) any {
	return nil
}
func (self *FeatureSearchParams) SetFilters(filters map[string]any) any {
	return nil
}
func (self *FeatureSearchParams) SetReturnedFields(fieldNames []any) any {
	return nil
}
func (self *File) GetBinaryContents() string {
	return ""
}
func (self *File) GetTemporaryId() string {
	return ""
}
func (self *FileManagerService) OpenFileInWebBrowser(folder EnumEngineFolder, fileName string) any {
	return nil
}
func (self *FileManagerService) OpenFolder(folder EnumEngineFolder) any {
	return nil
}
func (self *FileManagerService) RevealFileInFolder(folder EnumEngineFolder, fileName string) any {
	return nil
}
func (self *FileManagerService) ListFilesInFolderAsync(folder EnumEngineFolder) []any {
	return nil
}
func (self *FilePickerService) IsSupported(options map[string]any) bool {
	return false
}
func (self *FilePickerService) PickFilesAsync(options map[string]any) map[string]any {
	return nil
}
func (self *Fire) FastForward(numFrames int) any {
	return nil
}
func (self *FloatCurve) GetKeyAtIndex(index int) FloatCurveKey {
	return FloatCurveKey{}
}
func (self *FloatCurve) GetKeyIndicesAtTime(time float64) []any {
	return nil
}
func (self *FloatCurve) GetKeys() []any {
	return nil
}
func (self *FloatCurve) GetValueAtTime(time float64) float64 {
	return 0
}
func (self *FloatCurve) InsertKey(key FloatCurveKey) []any {
	return nil
}
func (self *FloatCurve) RemoveKeyAtIndex(startingIndex int, count int) int {
	return 0
}
func (self *FloatCurve) SetKeys(keys []any) int {
	return 0
}
func (self *FluidForceSensor) EvaluateAsync(linearVelocity Vector3, angularVelocity Vector3, cframe CFrame) any {
	return nil
}
func (self *FriendService) GetPlatformFriends() []any {
	return nil
}
func (self *FriendsCallingService) AnswerCall(callId string) any {
	return nil
}
func (self *FriendsCallingService) EndCall(callId string, reason string) any {
	return nil
}
func (self *FriendsCallingService) ReceiveCall(pushPayloadJson string) any {
	return nil
}
func (self *FriendsCallingService) SetMuted(muted bool) any {
	return nil
}
func (self *FriendsCallingService) SetVolume(volume float64) any {
	return nil
}
func (self *FriendsCallingService) StartCall(params map[string]any) any {
	return nil
}
func (self *FunctionalTest) Error(message string) any {
	return nil
}
func (self *FunctionalTest) Failed(message string) any {
	return nil
}
func (self *FunctionalTest) Pass(message string) any {
	return nil
}
func (self *FunctionalTest) Passed(message string) any {
	return nil
}
func (self *FunctionalTest) Warn(message string) any {
	return nil
}
func (self *GameDownloaderService) CancelGameDownload(universeId int64) any {
	return nil
}
func (self *GameDownloaderService) DownloadGame(universeId int64) EnumGameDownloadStartResult {
	return EnumGameDownloadStartResult{}
}
func (self *GameDownloaderService) GetGameDownloadStatus(universeId int64) map[string]any {
	return nil
}

func (self *GamePassService) PlayerHasPass(player *Player, gamePassId int64) bool {
	return false
}
func (self *GamepadService) AutoSelectGui() any {
	return nil
}
func (self *GamepadService) DisableGamepadCursor() any {
	return nil
}
func (self *GamepadService) EnableGamepadCursor(guiObject *GuiObject) any {
	return nil
}
func (self *GamepadService) GetGamepadCursorPosition() Vector2 {
	return Vector2{}
}
func (self *GamepadService) SetGamepadCursorPosition(position Vector2) any {
	return nil
}
func (self *GeneratedFolder) SetPrimaryPart(part *BasePart) any {
	return nil
}
func (self *GenerationService) GetModelGenerationStatus(jobIdOrKey string) map[string]any {
	return nil
}
func (self *GenerationService) ConnectAsync(sessionId string, sdp string, type_ string, relay string) any {
	return nil
}
func (self *GenerationService) DisconnectAsync(sessionId string) bool {
	return false
}
func (self *GenerationService) ExportInstanceToGlbAsync(rootInstance *Instance, userId int64) string {
	return ""
}
func (self *GenerationService) ExportMeshToGlbAsync(meshPart *MeshPart) string {
	return ""
}
func (self *GenerationService) GenerateAnimationAsync(inputs map[string]any, options map[string]any, progressCallback any) any {
	return nil
}
func (self *GenerationService) GenerateMeshAsync(inputs map[string]any, player *Player, options map[string]any, intermediateResultCallback any) any {
	return nil
}
func (self *GenerationService) GenerateModelAsync(inputs map[string]any, schema map[string]any, options map[string]any) any {
	return nil
}
func (self *GenerationService) GetGenerationBalanceAsync() string {
	return ""
}
func (self *GenerationService) GetGenerationDetailsAsync(modelIds []any, input map[string]any) string {
	return ""
}
func (self *GenerationService) GetGenerationModelSchemaAsync(modelId string) string {
	return ""
}
func (self *GenerationService) GetVideoGenSessionAsync() any {
	return nil
}
func (self *GenerationService) GetVideoGenTriggersAsync(sessionId string, lookbackSeconds int) map[string]any {
	return nil
}
func (self *GenerationService) InternalGenerateMeshAsync(inputs map[string]any, userId int64, options map[string]any, intermediateResultCallback any) any {
	return nil
}
func (self *GenerationService) ListGenerationModelsAsync(query map[string]any) string {
	return ""
}
func (self *GenerationService) LoadGeneratedMeshAsync(generationId string) *MeshPart {
	return nil
}
func (self *GenerationService) LoadModelFromGlbAsync(glbPath string) *Model {
	return nil
}
func (self *GenerationService) LoadModelFromUrlAsync(url string) *Model {
	return nil
}
func (self *GenerationService) LoadModelGenerationResultAsync(jobIdOrKey string) *Instance {
	return nil
}
func (self *GenerationService) SegmentMeshAsync(meshPart *MeshPart, schema map[string]any, options map[string]any) any {
	return nil
}
func (self *GenerationService) StartModelGenerationAsync(request map[string]any) string {
	return ""
}
func (self *GenerationService) StartVideoGenSessionAsync(sessionId string, prompt string, imageData string, imageS3Reference string, triggers map[string]any) bool {
	return false
}
func (self *GenerationService) UpdateVideoGenSessionPromptAsync(sessionId string, prompt string, imageData string, imageS3Reference string, mode string) bool {
	return false
}
func (self *GenerationService) UpdateVideoGenSessionTriggersAsync(sessionId string, triggers map[string]any) bool {
	return false
}
func (self *GenericChallengeService) SignalChallengeAbandoned(challengeID string) any {
	return nil
}
func (self *GenericChallengeService) SignalChallengeCompleted(challengeID string, challengeType string, challengeMetadata string) any {
	return nil
}
func (self *GenericChallengeService) SignalChallengeInvalidated(challengeID string) any {
	return nil
}
func (self *GenericChallengeService) SignalChallengeLoaded(challengeID string, success bool) any {
	return nil
}
func (self *GenericChallengeService) SignalChallengeRequired(challengeID string, challengeType string, challengeMetadata string) any {
	return nil
}
func (self *GeometryService) CalculateConstraintsToPreserve(source *Instance, destination []any, options map[string]any) []any {
	return nil
}
func (self *GeometryService) CreateBasicMeshPart(shape EnumBasicMeshPartShape, options map[string]any) *MeshPart {
	return nil
}
func (self *GeometryService) GenerateFragmentSites(part *BasePart, options map[string]any) []any {
	return nil
}
func (self *GeometryService) TranscodeMesh(instance *Instance) any {
	return nil
}
func (self *GeometryService) TranscodeModel(instance *Instance) []any {
	return nil
}
func (self *GeometryService) BakeToMeshAsync(input *Instance, options map[string]any) *MeshPart {
	return nil
}
func (self *GeometryService) FragmentAsync(part *BasePart, sites []any, options map[string]any) []any {
	return nil
}
func (self *GeometryService) HashMeshAsync(meshId string) string {
	return ""
}
func (self *GeometryService) IntersectAsync(part *Instance, parts []any, options map[string]any) []any {
	return nil
}
func (self *GeometryService) NegateAsync(parts []*Instance) []any {
	return nil
}
func (self *GeometryService) SeparateAsync(parts []*Instance) []any {
	return nil
}
func (self *GeometryService) SplitApartAsync(parts []any, options map[string]any) []any {
	return nil
}
func (self *GeometryService) SubtractAsync(part *Instance, parts []any, options map[string]any) []any {
	return nil
}
func (self *GeometryService) SweepPartAsync(part *BasePart, cframes []any, options map[string]any) *MeshPart {
	return nil
}
func (self *GeometryService) UnionAsync(part *Instance, parts []any, options map[string]any) []any {
	return nil
}

func (self *GlobalDataStore) OnUpdate(key string, callback any) *RBXScriptConnection {
	return nil
}
func (self *GlobalDataStore) BatchGetAsync(keys []any, options map[string]any) map[string]any {
	return nil
}
func (self *GlobalDataStore) GetAsync(key string, options *DataStoreGetOptions) any {
	return nil
}
func (self *GlobalDataStore) IncrementAsync(key string, delta int, userIds []any, options *DataStoreIncrementOptions) any {
	return nil
}
func (self *GlobalDataStore) RemoveAsync(key string) any {
	return nil
}
func (self *GlobalDataStore) SetAsync(key string, value any, userIds []any, options *DataStoreSetOptions) any {
	return nil
}
func (self *GlobalDataStore) UpdateAsync(key string, transformFunction any) any {
	return nil
}
func (self *GlobalSettings) GetFFlag(name string) bool {
	return false
}
func (self *GlobalSettings) GetFFlagOverrides() string {
	return ""
}
func (self *GlobalSettings) GetFFlags() string {
	return ""
}
func (self *GlobalSettings) GetFVariable(name string) string {
	return ""
}
func (self *GlobalSettings) SetFFlagOverrides(overrides string, applyFlagsDangerous bool) bool {
	return false
}
func (self *GroupService) PromptJoinCompleted(groupId int64, success bool, groupMembershipStatus EnumGroupMembershipStatus, errorMessage string) any {
	return nil
}
func (self *GroupService) GetAlliesAsync(groupId int64) *StandardPages {
	return nil
}
func (self *GroupService) GetEnemiesAsync(groupId int64) *StandardPages {
	return nil
}
func (self *GroupService) GetGroupInfoAsync(groupId int64) any {
	return nil
}
func (self *GroupService) GetGroupsAsync(userId User) []any {
	return nil
}
func (self *GroupService) GetRolesInGroupAsync(userId User, groupId int64) any {
	return nil
}
func (self *GroupService) PromptJoinAsync(groupId int64) EnumGroupMembershipStatus {
	return EnumGroupMembershipStatus{}
}

func (self *GuiObject) TweenPosition(endPosition UDim2, easingDirection EnumEasingDirection, easingStyle EnumEasingStyle, time float64, override bool, callback any) bool {
	return false
}
func (self *GuiObject) TweenPositionInternal(endPosition UDim2, easingDirection EnumEasingDirection, easingStyle EnumEasingStyle, time float64, override bool, callback any) bool {
	return false
}

func (self *GuiObject) TweenSize(endSize UDim2, easingDirection EnumEasingDirection, easingStyle EnumEasingStyle, time float64, override bool, callback any) bool {
	return false
}

func (self *GuiObject) TweenSizeAndPosition(endSize UDim2, endPosition UDim2, easingDirection EnumEasingDirection, easingStyle EnumEasingStyle, time float64, override bool, callback any) bool {
	return false
}
func (self *GuiObject) TweenSizeAndPositionInternal(endSize UDim2, endPosition UDim2, easingDirection EnumEasingDirection, easingStyle EnumEasingStyle, time float64, override bool, callback any) bool {
	return false
}
func (self *GuiObject) TweenSizeInternal(endSize UDim2, easingDirection EnumEasingDirection, easingStyle EnumEasingStyle, time float64, override bool, callback any) bool {
	return false
}
func (self *GuiService) AddCenterDialog(dialog *Instance, centerDialogType EnumCenterDialogType, showFunction any, hideFunction any) any {
	return nil
}
func (self *GuiService) AddKey(key string) any {
	return nil
}

func (self *GuiService) AddSelectionParent(selectionName string, selectionParent *Instance) any {
	return nil
}

func (self *GuiService) AddSelectionTuple(selectionName string, selections any) any {
	return nil
}
func (self *GuiService) AddSpecialKey(key EnumSpecialKey) any {
	return nil
}
func (self *GuiService) BroadcastNotification(data string, notificationType int) any {
	return nil
}
func (self *GuiService) ClearError() any {
	return nil
}
func (self *GuiService) CloseInspectMenu() any {
	return nil
}
func (self *GuiService) CloseStatsBasedOnInputString(input string) bool {
	return false
}
func (self *GuiService) DismissNotification(notificationId string) bool {
	return false
}
func (self *GuiService) ForceTenFootInterface(isForced bool) any {
	return nil
}
func (self *GuiService) GetAutoUIScaleHundredths() int {
	return 0
}
func (self *GuiService) GetBrickCount() int {
	return 0
}
func (self *GuiService) GetClosestDialogToPosition(position Vector3) *Instance {
	return nil
}
func (self *GuiService) GetClosestVisibleDialogToPosition(position Vector3) *Dialog {
	return nil
}
func (self *GuiService) GetEffectiveUIScaleHundredths() int {
	return 0
}
func (self *GuiService) GetEmotesMenuOpen() bool {
	return false
}
func (self *GuiService) GetErrorCode() EnumConnectionError {
	return EnumConnectionError{}
}
func (self *GuiService) GetErrorDetails() map[string]any {
	return nil
}

func (self *GuiService) GetErrorMessage() string {
	return ""
}
func (self *GuiService) GetErrorType() EnumConnectionError {
	return EnumConnectionError{}
}
func (self *GuiService) GetGameplayPausedNotificationEnabled() bool {
	return false
}
func (self *GuiService) GetGuiInset() any {
	return nil
}
func (self *GuiService) GetGuiIsVisible(guiType EnumGuiType) bool {
	return false
}
func (self *GuiService) GetHardwareSafeViewport() Vector2 {
	return Vector2{}
}
func (self *GuiService) GetInsetArea(screenInsets EnumScreenInsets) Rect {
	return Rect{}
}
func (self *GuiService) GetInspectMenuEnabled() bool {
	return false
}
func (self *GuiService) GetNotificationTypeList() map[string]any {
	return nil
}
func (self *GuiService) GetRawScreenScale() float64 {
	return 0
}
func (self *GuiService) GetResolutionScale() int {
	return 0
}
func (self *GuiService) GetSafeZoneOffsets() map[string]any {
	return nil
}
func (self *GuiService) GetUIScaleOptions() map[string]any {
	return nil
}
func (self *GuiService) GetUiMessage() string {
	return ""
}
func (self *GuiService) InspectPlayerFromHumanoidDescription(humanoidDescription *Instance, name string) any {
	return nil
}
func (self *GuiService) InspectPlayerFromUserId(userId User) any {
	return nil
}
func (self *GuiService) InspectPlayerFromUserIdWithCtx(userId User, ctx string) any {
	return nil
}
func (self *GuiService) IsMemoryTrackerEnabled() bool {
	return false
}
func (self *GuiService) IsTenFootInterface() bool {
	return false
}
func (self *GuiService) OnNotificationDisplayed(notificationId string) any {
	return nil
}
func (self *GuiService) OnNotificationInteraction(notificationId string, buttonIndex int) any {
	return nil
}

func (self *GuiService) OpenBrowserWindow(url string) any {
	return nil
}

func (self *GuiService) OpenNativeOverlay(title string, url string) any {
	return nil
}
func (self *GuiService) RemoveCenterDialog(dialog *Instance) any {
	return nil
}
func (self *GuiService) RemoveKey(key string) any {
	return nil
}

func (self *GuiService) RemoveSelectionGroup(selectionName string) any {
	return nil
}
func (self *GuiService) RemoveSpecialKey(key EnumSpecialKey) any {
	return nil
}
func (self *GuiService) Select(selectionParent *Instance) any {
	return nil
}
func (self *GuiService) SendNotification(notificationInfo map[string]any) string {
	return ""
}
func (self *GuiService) SendUIOcclusionMetricsForQueryRegion(position UDim2, size UDim2, regionName string) any {
	return nil
}
func (self *GuiService) SetEmotesMenuOpen(isOpen bool) any {
	return nil
}
func (self *GuiService) SetGameplayPausedNotificationEnabled(enabled bool) any {
	return nil
}
func (self *GuiService) SetGlobalGuiInset(x1 int, y1 int, x2 int, y2 int) any {
	return nil
}
func (self *GuiService) SetHardwareSafeAreaInsets(left float64, top float64, right float64, bottom float64) any {
	return nil
}
func (self *GuiService) SetInspectMenuEnabled(enabled bool) any {
	return nil
}
func (self *GuiService) SetMenuIsOpen(open bool, menuName string) any {
	return nil
}
func (self *GuiService) SetPurchasePromptIsShown(isShown bool) any {
	return nil
}
func (self *GuiService) SetSafeZoneOffsets(top float64, bottom float64, left float64, right float64) any {
	return nil
}
func (self *GuiService) SetTopbarInset(topbarInset Rect) any {
	return nil
}
func (self *GuiService) SetUIScaleMultiplier(multiplierHundredths int) any {
	return nil
}
func (self *GuiService) SetUiMessage(msgType EnumUiMessageType, uiMessage string) any {
	return nil
}
func (self *GuiService) ShowStatsBasedOnInputString(input string) bool {
	return false
}
func (self *GuiService) ToggleFullscreen() any {
	return nil
}
func (self *GuiService) ToggleGuiIsVisibleForCaptures(guiType EnumGuiType) any {
	return nil
}
func (self *GuiService) ToggleGuiIsVisibleIfAllowed(guiType EnumGuiType) any {
	return nil
}
func (self *GuiService) GetScreenResolution() Vector2 {
	return Vector2{}
}
func (self *HapticEffect) GetWaveformKeys() []any {
	return nil
}
func (self *HapticEffect) Play() any {
	return nil
}
func (self *HapticEffect) SetWaveformKeys(keys []any) any {
	return nil
}
func (self *HapticEffect) Stop() any {
	return nil
}
func (self *HapticService) GetMotor(inputType EnumUserInputType, vibrationMotor EnumVibrationMotor) any {
	return nil
}
func (self *HapticService) IsMotorSupported(inputType EnumUserInputType, vibrationMotor EnumVibrationMotor) bool {
	return false
}
func (self *HapticService) IsVibrationSupported(inputType EnumUserInputType) bool {
	return false
}
func (self *HapticService) SetMotor(inputType EnumUserInputType, vibrationMotor EnumVibrationMotor, vibrationValues any) any {
	return nil
}
func (self *HeapProfilerService) ClientRequestDataAsync(player *Player) string {
	return ""
}
func (self *HeapProfilerService) ServerRequestDataAsync() string {
	return ""
}
func (self *HeightmapImporterService) CancelImportHeightmap() any {
	return nil
}
func (self *HeightmapImporterService) IsValidColormap(colormapAssetId string) any {
	return nil
}
func (self *HeightmapImporterService) IsValidHeightmap(heightmapAssetId string) any {
	return nil
}
func (self *HeightmapImporterService) SetImportHeightmapPaused(paused bool) any {
	return nil
}
func (self *HeightmapImporterService) GetHeightmapPreviewAsync(heightmapAssetId string) any {
	return nil
}
func (self *HeightmapImporterService) ImportHeightmap(region Region3, heightmapAssetId string, colormapAssetId string, defaultMaterial EnumMaterial) any {
	return nil
}
func (self *HeightmapImporterService) ImportHeightmapWithMaterialSlotsAsync(region Region3, heightmapAssetId string, colormapAssetId string, defaultMaterialIndex int) any {
	return nil
}
func (self *HopperBin) Disable() any {
	return nil
}
func (self *HopperBin) ToggleSelect() any {
	return nil
}
func (self *HttpRbxApiService) GetAsync(apiUrlPath string, priority EnumThrottlingPriority, httpRequestType EnumHttpRequestType) string {
	return ""
}
func (self *HttpRbxApiService) GetAsyncFullUrl(apiUrl string, priority EnumThrottlingPriority, httpRequestType EnumHttpRequestType) string {
	return ""
}
func (self *HttpRbxApiService) PostAsync(apiUrlPath string, data string, priority EnumThrottlingPriority, content_type EnumHttpContentType, httpRequestType EnumHttpRequestType) string {
	return ""
}
func (self *HttpRbxApiService) PostAsyncFullUrl(apiUrl string, data string, priority EnumThrottlingPriority, content_type EnumHttpContentType, httpRequestType EnumHttpRequestType) string {
	return ""
}
func (self *HttpRbxApiService) RequestAsync(requestOptions map[string]any, priority EnumThrottlingPriority, content_type EnumHttpContentType, httpRequestType EnumHttpRequestType) string {
	return ""
}
func (self *HttpRbxApiService) RequestLimitedAsync(requestOptions map[string]any, priority EnumThrottlingPriority, content_type EnumHttpContentType, httpRequestType EnumHttpRequestType) string {
	return ""
}
func (self *HttpRequest) Cancel() any {
	return nil
}
func (self *HttpRequest) Start(callback any) any {
	return nil
}
func (self *HttpService) CreateWebStreamClient(streamClientType EnumWebStreamClientType, requestOptions map[string]any) *WebStreamClient {
	return nil
}
func (self *HttpService) CreateWebStreamClientInternal(streamClientType EnumWebStreamClientType, requestOptions map[string]any) *WebStreamClient {
	return nil
}
func (self *HttpService) GenerateGUID(wrapInCurlyBraces bool) string {
	return ""
}
func (self *HttpService) GetHttpEnabled() bool {
	return false
}
func (self *HttpService) GetSecret(key string) Secret {
	return Secret{}
}
func (self *HttpService) GetUserAgent() string {
	return ""
}
func (self *HttpService) JSONDecode(input string) any {
	return nil
}
func (self *HttpService) JSONEncode(input any) string {
	return ""
}
func (self *HttpService) RequestInternal(options map[string]any) *Instance {
	return nil
}
func (self *HttpService) SetHttpEnabled(enabled bool) any {
	return nil
}
func (self *HttpService) UrlEncode(input string) string {
	return ""
}
func (self *HttpService) GetAsync(url any, nocache bool, headers any) string {
	return ""
}
func (self *HttpService) JSONDecodeAsync(input string) any {
	return nil
}
func (self *HttpService) JSONEncodeAsync(obj any) string {
	return ""
}
func (self *HttpService) PostAsync(url any, data string, content_type EnumHttpContentType, compress bool, headers any) string {
	return ""
}
func (self *HttpService) RequestAccessTokenScopesAsync(requiredScopes []any) Secret {
	return Secret{}
}
func (self *HttpService) RequestAsync(requestOptions map[string]any) map[string]any {
	return nil
}
func (self *Humanoid) AddAccessory(accessory *Instance) any {
	return nil
}

func (self *Humanoid) AddCustomStatus(status string) bool {
	return false
}

func (self *Humanoid) AddStatus(status EnumStatus) bool {
	return false
}
func (self *Humanoid) BuildRigFromAttachments() any {
	return nil
}
func (self *Humanoid) ChangeState(state EnumHumanoidStateType) any {
	return nil
}
func (self *Humanoid) ComputeOriginalSizeForPart(part *Instance) Vector3 {
	return Vector3{}
}
func (self *Humanoid) ComputeR15BodyBoundingBox() (CFrame, Vector3) {
	return CFrame{}, Vector3{}
}
func (self *Humanoid) EquipTool(tool *Instance) any {
	return nil
}
func (self *Humanoid) GetAccessories() []any {
	return nil
}
func (self *Humanoid) GetAccessoryHandleScale(instance *Instance, partType EnumBodyPartR15) Vector3 {
	return Vector3{}
}
func (self *Humanoid) GetAppliedDescription() *HumanoidDescription {
	return nil
}
func (self *Humanoid) GetBodyPartR15(part *Instance) EnumBodyPartR15 {
	return EnumBodyPartR15{}
}
func (self *Humanoid) GetCanCollideOnDeath(part *BasePart, fallback bool) bool {
	return false
}
func (self *Humanoid) GetLimb(part *Instance) EnumLimb {
	return EnumLimb{}
}
func (self *Humanoid) GetMoveVelocity() Vector3 {
	return Vector3{}
}

func (self *Humanoid) GetPlayingAnimationTracks() []any {
	return nil
}
func (self *Humanoid) GetRelativeVelocityAtFloor() Vector3 {
	return Vector3{}
}
func (self *Humanoid) GetState() EnumHumanoidStateType {
	return EnumHumanoidStateType{}
}
func (self *Humanoid) GetStateEnabled(state EnumHumanoidStateType) bool {
	return false
}

func (self *Humanoid) GetStatuses() []any {
	return nil
}

func (self *Humanoid) HasCustomStatus(status string) bool {
	return false
}

func (self *Humanoid) HasStatus(status EnumStatus) bool {
	return false
}

func (self *Humanoid) LoadAnimation(animation *Animation) *AnimationTrack {
	return nil
}
func (self *Humanoid) Move(moveDirection Vector3, relativeToCamera bool) any {
	return nil
}
func (self *Humanoid) MoveTo(location Vector3, part *Instance) any {
	return nil
}
func (self *Humanoid) RemoveAccessories() any {
	return nil
}

func (self *Humanoid) RemoveCustomStatus(status string) bool {
	return false
}

func (self *Humanoid) RemoveStatus(status EnumStatus) bool {
	return false
}
func (self *Humanoid) ReplaceBodyPartR15(bodyPart EnumBodyPartR15, part *BasePart) bool {
	return false
}
func (self *Humanoid) SetClickToWalkEnabled(enabled bool) any {
	return nil
}
func (self *Humanoid) SetStateEnabled(state EnumHumanoidStateType, enabled bool) any {
	return nil
}
func (self *Humanoid) TakeDamage(amount float64) any {
	return nil
}
func (self *Humanoid) UnequipTools() any {
	return nil
}
func (self *Humanoid) CacheDefaults() any {
	return nil
}

func (self *Humanoid) ApplyAvatarRules(avatarRules any) any {
	return nil
}
func (self *Humanoid) ApplyAvatarRulesAsync(avatarRules any) any {
	return nil
}

func (self *Humanoid) ApplyDescription(humanoidDescription *HumanoidDescription, assetTypeVerification EnumAssetTypeVerification) any {
	return nil
}
func (self *Humanoid) ApplyDescriptionAsync(humanoidDescription *HumanoidDescription, assetTypeVerification EnumAssetTypeVerification) any {
	return nil
}

func (self *Humanoid) ApplyDescriptionReset(humanoidDescription *HumanoidDescription, assetTypeVerification EnumAssetTypeVerification) any {
	return nil
}
func (self *Humanoid) ApplyDescriptionResetAsync(humanoidDescription *HumanoidDescription, assetTypeVerification EnumAssetTypeVerification) any {
	return nil
}
func (self *Humanoid) PlayAvatarEffectAsync(assetId int64) []*Instance {
	return nil
}

func (self *Humanoid) PlayEmote(emoteName string) bool {
	return false
}
func (self *Humanoid) PlayEmoteAndGetAnimTrackById(emoteId int64) any {
	return nil
}
func (self *Humanoid) PlayEmoteAsync(emoteName string) bool {
	return false
}
func (self *HumanoidDescription) AddEmote(name string, assetId int64) any {
	return nil
}
func (self *HumanoidDescription) GetAccessories(includeRigidAccessories bool) []any {
	return nil
}
func (self *HumanoidDescription) GetEmotes() map[string]any {
	return nil
}
func (self *HumanoidDescription) GetEquippedEmotes() []any {
	return nil
}
func (self *HumanoidDescription) RemoveEmote(name string) any {
	return nil
}
func (self *HumanoidDescription) SetAccessories(accessories []any, includeRigidAccessories bool) any {
	return nil
}
func (self *HumanoidDescription) SetEmotes(emotes map[string]any) any {
	return nil
}
func (self *HumanoidDescription) SetEquippedEmotes(equippedEmotes []any) any {
	return nil
}
func (self *HumanoidRigDescription) AutoRig(character *Instance) any {
	return nil
}
func (self *HumanoidRigDescription) GetContainedJointLabels(bodyMeshPartName string) []any {
	return nil
}
func (self *HumanoidRigDescription) GetJoint(label EnumRigLabel) *Instance {
	return nil
}
func (self *HumanoidRigDescription) GetJointFromName(name string) *Instance {
	return nil
}
func (self *HumanoidRigDescription) GetJointLabels() []any {
	return nil
}
func (self *HumanoidRigDescription) GetJointNames() []any {
	return nil
}
func (self *HumanoidRigDescription) GetJointRangeMax(rigLabel EnumRigLabel) Vector3 {
	return Vector3{}
}
func (self *HumanoidRigDescription) GetJointRangeMin(rigLabel EnumRigLabel) Vector3 {
	return Vector3{}
}
func (self *HumanoidRigDescription) GetJointSize(label EnumRigLabel) float64 {
	return 0
}
func (self *HumanoidRigDescription) GetR15JointLabels() []any {
	return nil
}
func (self *HumanoidRigDescription) GetR15JointNames() []any {
	return nil
}
func (self *HumanoidRigDescription) GetR6JointLabels() []any {
	return nil
}
func (self *HumanoidRigDescription) GetR6JointNames() []any {
	return nil
}
func (self *HumanoidRigDescription) GetTposeAdjustment(label EnumRigLabel) CFrame {
	return CFrame{}
}
func (self *HumanoidRigDescription) SetJoint(label EnumRigLabel, joint *Instance) any {
	return nil
}
func (self *HumanoidRigDescription) SetJointRangeMax(rigLabel EnumRigLabel, rangeMax Vector3) any {
	return nil
}
func (self *HumanoidRigDescription) SetJointRangeMin(rigLabel EnumRigLabel, rangeMin Vector3) any {
	return nil
}
func (self *HumanoidRigDescription) SetJointSize(label EnumRigLabel, size float64) any {
	return nil
}
func (self *HumanoidRigDescription) SetTposeAdjustment(label EnumRigLabel, transform CFrame) any {
	return nil
}
func (self *HumanoidRigDescription) ShowVolumes(show bool) any {
	return nil
}
func (self *IKControl) GetChainCount() int {
	return 0
}
func (self *IKControl) GetChainLength() float64 {
	return 0
}
func (self *IKControl) GetNodeLocalCFrame(index int) CFrame {
	return CFrame{}
}
func (self *IKControl) GetNodeWorldCFrame(index int) CFrame {
	return CFrame{}
}
func (self *IKControl) GetRawFinalTarget() CFrame {
	return CFrame{}
}
func (self *IKControl) GetSmoothedFinalTarget() CFrame {
	return CFrame{}
}
func (self *IKControl) Solve() any {
	return nil
}
func (self *IXPService) ClearCreatorLayers() any {
	return nil
}
func (self *IXPService) ClearUserLayers() any {
	return nil
}
func (self *IXPService) GetBrowserTrackerLayerLoadingStatus() EnumIXPLoadingStatus {
	return EnumIXPLoadingStatus{}
}
func (self *IXPService) GetBrowserTrackerLayerVariables(layerName string) map[string]any {
	return nil
}
func (self *IXPService) GetBrowserTrackerStatusForLayer(layerName string) EnumIXPLoadingStatus {
	return EnumIXPLoadingStatus{}
}
func (self *IXPService) GetCreatorLayerLoadingStatus() EnumIXPLoadingStatus {
	return EnumIXPLoadingStatus{}
}
func (self *IXPService) GetCreatorLayerVariables(layerName string) map[string]any {
	return nil
}
func (self *IXPService) GetCreatorStatusForLayer(layerName string) EnumIXPLoadingStatus {
	return EnumIXPLoadingStatus{}
}
func (self *IXPService) GetRegisteredCreatorLayersToStatus() map[string]any {
	return nil
}
func (self *IXPService) GetRegisteredUserLayersToStatus() map[string]any {
	return nil
}
func (self *IXPService) GetUserLayerLoadingStatus() EnumIXPLoadingStatus {
	return EnumIXPLoadingStatus{}
}
func (self *IXPService) GetUserLayerVariables(layerName string) map[string]any {
	return nil
}
func (self *IXPService) GetUserStatusForLayer(layerName string) EnumIXPLoadingStatus {
	return EnumIXPLoadingStatus{}
}
func (self *IXPService) InitializeCreatorLayers(creatorId int64) any {
	return nil
}
func (self *IXPService) InitializeUserLayers(userId int64) any {
	return nil
}
func (self *IXPService) LogBrowserTrackerLayerExposure(layerName string) any {
	return nil
}
func (self *IXPService) LogCreatorLayerExposure(layerName string) any {
	return nil
}
func (self *IXPService) LogFlagLinkedUserLayerExposure(layerName string) any {
	return nil
}
func (self *IXPService) LogUserLayerExposure(layerName string) any {
	return nil
}
func (self *IXPService) RegisterCreatorLayers(creatorLayers any) any {
	return nil
}
func (self *IXPService) RegisterUserLayers(userLayers any) any {
	return nil
}
func (self *ImageButton) SetEnableContentImageSizeChangedEvents(enabled bool) any {
	return nil
}
func (self *ImageLabel) SetEnableContentImageSizeChangedEvents(enabled bool) any {
	return nil
}
func (self *ImportSession) Cancel() any {
	return nil
}
func (self *ImportSession) GetFilename() string {
	return ""
}
func (self *ImportSession) GetStatuses() map[string]any {
	return nil
}
func (self *ImportSession) Upload() any {
	return nil
}

func (self *InputAction) Fire(state any) any {
	return nil
}
func (self *InputAction) GetInputBindings() []*Instance {
	return nil
}
func (self *InputAction) GetPreferredBindingList(count int) []*Instance {
	return nil
}
func (self *InputAction) GetState() any {
	return nil
}
func (self *InputBinding) Fire(state any) any {
	return nil
}
func (self *InputBinding) Recalibrate() any {
	return nil
}
func (self *InputContext) GetInputActions() []*Instance {
	return nil
}
func (self *InputDebugService) GetDeviceStates() map[string]any {
	return nil
}
func (self *InputDebugService) GetDevices() []any {
	return nil
}
func (self *InputDebugService) SetDeviceMonitoringEnabled(enabled bool) any {
	return nil
}
func (self *InputObject) IsModifierKeyDown(modifierKey EnumModifierKey) bool {
	return false
}

func (self *InsertService) ApproveAssetId(assetId int64) any {
	return nil
}

func (self *InsertService) ApproveAssetVersionId(assetVersionId int64) any {
	return nil
}
func (self *InsertService) GetLocalFileContents(contentId string) string {
	return ""
}

func (self *InsertService) Insert(instance *Instance) any {
	return nil
}
func (self *InsertService) LoadLocalAsset(assetPath string) *Instance {
	return nil
}
func (self *InsertService) CreateMeshPartAsync(meshId string, collisionFidelity EnumCollisionFidelity, renderFidelity EnumRenderFidelity) *MeshPart {
	return nil
}

func (self *InsertService) GetBaseCategories() []any {
	return nil
}

func (self *InsertService) GetBaseSets() []any {
	return nil
}

func (self *InsertService) GetCollection(categoryId int64) []any {
	return nil
}

func (self *InsertService) GetFreeDecals(searchText string, pageNum int) []any {
	return nil
}
func (self *InsertService) GetFreeDecalsAsync(searchText string, pageNum int) []any {
	return nil
}

func (self *InsertService) GetFreeModels(searchText string, pageNum int) []any {
	return nil
}
func (self *InsertService) GetFreeModelsAsync(searchText string, pageNum int) []any {
	return nil
}
func (self *InsertService) GetLatestAssetVersionAsync(assetId int64) int64 {
	return 0
}

func (self *InsertService) GetUserCategories(userId User) []any {
	return nil
}

func (self *InsertService) GetUserSets(userId User) []any {
	return nil
}
func (self *InsertService) LoadAsset(assetId int64) *Instance {
	return nil
}
func (self *InsertService) LoadAssetVersion(assetVersionId int64) *Instance {
	return nil
}
func (self *InsertService) LoadAssetWithBytecodeAsync(content string) *Instance {
	return nil
}
func (self *InsertService) LoadAssetWithFormat(assetId int64, format string) []*Instance {
	return nil
}
func (self *InsertService) LoadPackageAssetAsync(url string) []*Instance {
	return nil
}
func (self *Instance) AddTag(tag string) any {
	return nil
}
func (self *Instance) ClearAllChildren() any {
	return nil
}
func (self *Instance) Clone() *Instance {
	return nil
}
func (self *Instance) Destroy() any {
	return nil
}
func (self *Instance) FindFirstAncestor(name string) *Instance {
	return nil
}
func (self *Instance) FindFirstAncestorOfClass(className string) *Instance {
	return nil
}
func (self *Instance) FindFirstAncestorWhichIsA(className string) *Instance {
	return nil
}
func (self *Instance) FindFirstChild(name string, recursive bool) *Instance {
	return nil
}
func (self *Instance) FindFirstChildOfClass(className string) *Instance {
	return nil
}
func (self *Instance) FindFirstChildWhichIsA(className string, recursive bool) *Instance {
	return nil
}
func (self *Instance) FindFirstDescendant(name string) *Instance {
	return nil
}
func (self *Instance) GetActor() *Actor {
	return nil
}
func (self *Instance) GetAttribute(attribute string) any {
	return nil
}
func (self *Instance) GetAttributeChangedSignal(attribute string) *RBXScriptSignal {
	return nil
}
func (self *Instance) GetAttributes() map[string]any {
	return nil
}
func (self *Instance) GetChildren() []*Instance {
	return nil
}
func (self *Instance) GetDebugId(scopeLength int) string {
	return ""
}
func (self *Instance) GetDescendants() []*Instance {
	return nil
}
func (self *Instance) GetFullName() string {
	return ""
}
func (self *Instance) GetStyled(name string, selector string) any {
	return nil
}
func (self *Instance) GetStyledPropertyChangedSignal(property string) *RBXScriptSignal {
	return nil
}
func (self *Instance) GetTags() []any {
	return nil
}
func (self *Instance) HasTag(tag string) bool {
	return false
}
func (self *Instance) IsAncestorOf(descendant *Instance) bool {
	return false
}
func (self *Instance) IsDescendantOf(ancestor *Instance) bool {
	return false
}
func (self *Instance) IsPropertyModified(property string) bool {
	return false
}
func (self *Instance) QueryDescendants(selector string) []*Instance {
	return nil
}

func (self *Instance) Remove() any {
	return nil
}
func (self *Instance) RemoveTag(tag string) any {
	return nil
}
func (self *Instance) ResetPropertyToDefault(property string) any {
	return nil
}
func (self *Instance) SetAttribute(attribute string, value any) any {
	return nil
}
func (self *Instance) WaitForChild(childName string, timeOut float64) *Instance {
	return nil
}

func (self *Instance) Children() []*Instance {
	return nil
}
func (self *InstanceExtensionsService) CountChildren(instance *Instance) int {
	return 0
}
func (self *InstanceFileSyncService) GetAllInstances() []*Instance {
	return nil
}
func (self *InstanceFileSyncService) GetStatus(instance *Instance) EnumInstanceFileSyncStatus {
	return EnumInstanceFileSyncStatus{}
}
func (self *InstanceFileSyncService) GetSyncedInstance(filePath string) *Instance {
	return nil
}
func (self *InstanceFileSyncService) GetSyncingCollaborators(instance *Instance) []any {
	return nil
}
func (self *InstanceFileSyncService) GetTooltip(instance *Instance) string {
	return ""
}
func (self *InstanceFileSyncService) ResumeSyncAsync(instance *Instance, conflictResolution EnumSyncConflictResolution) string {
	return ""
}
func (self *InstanceFileSyncService) StartSyncAsync(instance *Instance, path string, conflictResolution EnumSyncConflictResolution) string {
	return ""
}
func (self *InstanceFileSyncService) StopSyncAsync(instance *Instance) any {
	return nil
}
func (self *InstanceRegistryService) GetIdentity(scopeRoot *Instance, instance *Instance) ScopedInstanceIdentity {
	return ScopedInstanceIdentity{}
}
func (self *JointsService) ClearJoinAfterMoveJoints() any {
	return nil
}
func (self *JointsService) CreateJoinAfterMoveJoints() any {
	return nil
}
func (self *JointsService) SetJoinAfterMoveInstance(joinInstance *Instance) any {
	return nil
}
func (self *JointsService) SetJoinAfterMoveTarget(joinTarget *Instance) any {
	return nil
}
func (self *JointsService) ShowPermissibleJoints() any {
	return nil
}
func (self *Keyframe) AddMarker(marker *Instance) any {
	return nil
}
func (self *Keyframe) AddPose(pose *Instance) any {
	return nil
}
func (self *Keyframe) GetMarkers() []*Instance {
	return nil
}
func (self *Keyframe) GetPoses() []*Instance {
	return nil
}
func (self *Keyframe) RemoveMarker(marker *Instance) any {
	return nil
}
func (self *Keyframe) RemovePose(pose *Instance) any {
	return nil
}
func (self *KeyframeSequence) AddKeyframe(keyframe *Instance) any {
	return nil
}
func (self *KeyframeSequence) GetKeyframes() []*Instance {
	return nil
}
func (self *KeyframeSequence) RemoveKeyframe(keyframe *Instance) any {
	return nil
}

func (self *KeyframeSequenceProvider) GetKeyframeSequence(assetId string) *Instance {
	return nil
}

func (self *KeyframeSequenceProvider) GetKeyframeSequenceById(assetId int64, useCache bool) *Instance {
	return nil
}
func (self *KeyframeSequenceProvider) GetMemStats() map[string]any {
	return nil
}
func (self *KeyframeSequenceProvider) RegisterActiveKeyframeSequence(keyframeSequence *Instance) string {
	return ""
}
func (self *KeyframeSequenceProvider) RegisterKeyframeSequence(keyframeSequence *Instance) string {
	return ""
}

func (self *KeyframeSequenceProvider) GetAnimations(userId User) *Instance {
	return nil
}
func (self *KeyframeSequenceProvider) GetAnimationsAsync(userId User) *Instance {
	return nil
}
func (self *KeyframeSequenceProvider) GetKeyframeSequenceAsync(assetId string) *Instance {
	return nil
}
func (self *LanguageService) GetCapabilitiesUsedInPackageAsync(instances []*Instance) map[string]any {
	return nil
}
func (self *LayerCollector) GetGuiObjectsAtPosition(x int, y int) []*Instance {
	return nil
}

func (self *LayerCollector) GetLayoutNodeTree() map[string]any {
	return nil
}
func (self *Lighting) GetMinutesAfterMidnight() float64 {
	return 0
}
func (self *Lighting) GetMoonDirection() Vector3 {
	return Vector3{}
}
func (self *Lighting) GetMoonPhase() float64 {
	return 0
}
func (self *Lighting) GetSunDirection() Vector3 {
	return Vector3{}
}
func (self *Lighting) SetMinutesAfterMidnight(minutes float64) any {
	return nil
}
func (self *LinkedInstanceService) GetLinkedInstances(source string, options map[string]any) []any {
	return nil
}
func (self *LinkedInstanceService) GetOverrides(scopeRoot *Instance) *DataModelDiff {
	return nil
}
func (self *LinkedInstanceService) IsLinked(instance *Instance) bool {
	return false
}
func (self *LinkedInstanceService) Unlink(root *Instance) any {
	return nil
}
func (self *LinkedInstanceService) PublishToAssetAsync(root *Instance, options map[string]any) string {
	return ""
}
func (self *LinkedInstanceService) RevertAttributeOverridesAsync(scopeRoot *Instance, identities []any, attributeNames []any) any {
	return nil
}
func (self *LinkedInstanceService) RevertInstanceOverridesAsync(scopeRoot *Instance, identities []any) any {
	return nil
}
func (self *LinkedInstanceService) RevertPackageOverridesAsync(packageRoots []any) any {
	return nil
}
func (self *LinkedInstanceService) RevertPropertyOverridesAsync(scopeRoot *Instance, identities []any, propertyNames []any) any {
	return nil
}
func (self *LinkingService) CreateInternalDlic(url string, source string) string {
	return ""
}
func (self *LinkingService) DetectDlic(deeplinkId string) any {
	return nil
}
func (self *LinkingService) DetectUrl(url string) any {
	return nil
}
func (self *LinkingService) GetAndClearLastPendingUrl() map[string]any {
	return nil
}
func (self *LinkingService) GetLastLuaUrl() string {
	return ""
}
func (self *LinkingService) IsUrlRegistered(url string) bool {
	return false
}
func (self *LinkingService) RegisterLuaUrl(url string) any {
	return nil
}
func (self *LinkingService) RegisterLuaUrlWithPolicy(url string, policy string) any {
	return nil
}
func (self *LinkingService) StartLuaUrlDelivery() map[string]any {
	return nil
}
func (self *LinkingService) StopLuaUrlDelivery() any {
	return nil
}
func (self *LinkingService) OpenUrl(url string) bool {
	return false
}
func (self *LinkingService) SupportsSwitchToSettingsApp() bool {
	return false
}
func (self *LinkingService) SwitchToSettingsApp(route string) any {
	return nil
}
func (self *LiveSyncService) GetSyncState(instance *Instance) any {
	return nil
}
func (self *LoadedFile) Destroy() any {
	return nil
}
func (self *LoadedFile) GetMimeType() string {
	return ""
}
func (self *LoadedFile) GetSizeBytes() int64 {
	return 0
}
func (self *LoadedFile) CreateDataModelContentAsync() string {
	return ""
}
func (self *LoadedFile) ReadBytesAsync(start int64, length int64) Buffer {
	return Buffer{}
}
func (self *LoadedFileService) CompressImageAsync(loadedFile *LoadedFile, options map[string]any) map[string]any {
	return nil
}
func (self *LocalStorageService) Flush() any {
	return nil
}
func (self *LocalStorageService) GetItem(key string) string {
	return ""
}
func (self *LocalStorageService) SetItem(key string, value string) any {
	return nil
}
func (self *LocalStorageService) WhenLoaded(callback any) any {
	return nil
}
func (self *LocalizationService) GetCorescriptLocalizations() []*Instance {
	return nil
}
func (self *LocalizationService) GetIsLoadingInternalTranslations() bool {
	return false
}
func (self *LocalizationService) GetTableEntries(instance *Instance) []any {
	return nil
}

func (self *LocalizationService) GetTranslatorForPlayer(player *Instance) *Instance {
	return nil
}
func (self *LocalizationService) IsLoadingInternalTranslationsSettingChanged(newIsLoadingInternalTranslations bool) any {
	return nil
}
func (self *LocalizationService) SetRobloxLocaleId(locale string) any {
	return nil
}
func (self *LocalizationService) StartTextScraper() any {
	return nil
}
func (self *LocalizationService) StopTextScraper() any {
	return nil
}
func (self *LocalizationService) GetCountryRegionForPlayerAsync(player *Instance) string {
	return ""
}
func (self *LocalizationService) GetTranslatorForLocaleAsync(locale string) *Instance {
	return nil
}
func (self *LocalizationService) GetTranslatorForPlayerAsync(player *Instance) *Instance {
	return nil
}
func (self *LocalizationService) PromptDownloadGameTableToCSV(table *Instance) any {
	return nil
}
func (self *LocalizationService) PromptExportToCSVs() any {
	return nil
}
func (self *LocalizationService) PromptImportFromCSVs() any {
	return nil
}
func (self *LocalizationService) PromptUploadCSVToGameTable() *Instance {
	return nil
}

func (self *LocalizationTable) GetContents() string {
	return ""
}
func (self *LocalizationTable) GetEntries() []any {
	return nil
}

func (self *LocalizationTable) GetString(targetLocaleId string, key string) string {
	return ""
}
func (self *LocalizationTable) GetTranslator(localeId string) *Instance {
	return nil
}
func (self *LocalizationTable) RemoveEntry(key string, source string, context string) any {
	return nil
}
func (self *LocalizationTable) RemoveEntryValue(key string, source string, context string, localeId string) any {
	return nil
}

func (self *LocalizationTable) RemoveKey(key string) any {
	return nil
}
func (self *LocalizationTable) RemoveTargetLocale(localeId string) any {
	return nil
}

func (self *LocalizationTable) SetContents(contents string) any {
	return nil
}
func (self *LocalizationTable) SetEntries(entries any) any {
	return nil
}

func (self *LocalizationTable) SetEntry(key string, targetLocaleId string, text string) any {
	return nil
}
func (self *LocalizationTable) SetEntryContext(key string, source string, context string, newContext string) any {
	return nil
}
func (self *LocalizationTable) SetEntryExample(key string, source string, context string, example string) any {
	return nil
}
func (self *LocalizationTable) SetEntryKey(key string, source string, context string, newKey string) any {
	return nil
}
func (self *LocalizationTable) SetEntrySource(key string, source string, context string, newSource string) any {
	return nil
}
func (self *LocalizationTable) SetEntryValue(key string, source string, context string, localeId string, text string) any {
	return nil
}
func (self *LocalizationTable) SetIsExemptFromUGCAnalytics(value bool) any {
	return nil
}
func (self *LogReporterService) ReportLog(fingerprint string, uuid string, desc string, attributes map[string]any, annotations map[string]any) bool {
	return false
}
func (self *LogReporterService) ReportMultipleLogs(fingerprint string, uuid string, desc string, attributes map[string]any, annotations map[string]any, numLogs int) bool {
	return false
}
func (self *LogReporterService) SubmitStratusBugReport(description string, username string) bool {
	return false
}
func (self *LogService) ClearOutput() any {
	return nil
}
func (self *LogService) Error(message string, context map[string]any) any {
	return nil
}
func (self *LogService) ExecuteScript(source string) any {
	return nil
}
func (self *LogService) GetHttpResultHistory() []any {
	return nil
}
func (self *LogService) GetLogHistory() []any {
	return nil
}
func (self *LogService) GetLogger(name string) *Logger {
	return nil
}
func (self *LogService) Info(message string, context map[string]any) any {
	return nil
}
func (self *LogService) Log(messageType EnumMessageType, message string, context map[string]any) any {
	return nil
}
func (self *LogService) Output(message string, context map[string]any) any {
	return nil
}
func (self *LogService) RequestHttpResultApproved() any {
	return nil
}
func (self *LogService) RequestServerHttpResult() any {
	return nil
}
func (self *LogService) RequestServerOutput() any {
	return nil
}
func (self *LogService) Warn(message string, context map[string]any) any {
	return nil
}
func (self *LogService) GetLogHistoryAsync(user User) []any {
	return nil
}
func (self *Logger) Error(message string, context map[string]any) any {
	return nil
}
func (self *Logger) GetLogger(name string) *Logger {
	return nil
}
func (self *Logger) Info(message string, context map[string]any) any {
	return nil
}
func (self *Logger) Log(messageType EnumMessageType, message string, context map[string]any) any {
	return nil
}
func (self *Logger) Output(message string, context map[string]any) any {
	return nil
}
func (self *Logger) Warn(message string, context map[string]any) any {
	return nil
}
func (self *LoginService) Logout() any {
	return nil
}
func (self *LoginService) PromptLogin() any {
	return nil
}
func (self *LuauExpression) Evaluate(args map[string]any) map[string]any {
	return nil
}
func (self *LuauExpression) References(variableName string) bool {
	return false
}
func (self *LuauExpressionService) CreateExpression(code string) any {
	return nil
}
func (self *MLService) IsPostProcessReady() bool {
	return false
}
func (self *MLService) SetPostProcessEnabled(enabled bool) any {
	return nil
}
func (self *MLService) CreateSessionAsync(assetId string) *MLSession {
	return nil
}
func (self *MLService) LoadPostProcessModelAsync(assetId int64) any {
	return nil
}
func (self *MLSession) ForwardAsync(data map[string]any) map[string]any {
	return nil
}
func (self *MakeupDescription) GetAppliedInstance() *Instance {
	return nil
}
func (self *MarkerCurve) GetMarkerAtIndex(index int) map[string]any {
	return nil
}
func (self *MarkerCurve) GetMarkers() []any {
	return nil
}
func (self *MarkerCurve) InsertMarkerAtTime(time float64, marker string) []any {
	return nil
}
func (self *MarkerCurve) RemoveMarkerAtIndex(startingIndex int, count int) int {
	return 0
}
func (self *MarketplaceService) BindReceiptHandler(transactionType EnumReceiptType, handler any, filter []any) *RBXScriptConnection {
	return nil
}
func (self *MarketplaceService) ClearProductInfoCaches() any {
	return nil
}
func (self *MarketplaceService) IsPurchaseSimulated() bool {
	return false
}
func (self *MarketplaceService) OpenShop(player *Player) any {
	return nil
}
func (self *MarketplaceService) PlayerCanMakePurchases(player *Instance) bool {
	return false
}
func (self *MarketplaceService) PrepareCollectiblesPurchase(player *Instance, assetId int64, collectibleItemId string, collectibleItemInstanceId string, collectibleProductId string, expectedPrice int) any {
	return nil
}
func (self *MarketplaceService) PromptBulkPurchase(player *Player, lineItems []any, options map[string]any) any {
	return nil
}
func (self *MarketplaceService) PromptBundlePurchase(player *Instance, bundleId int64) any {
	return nil
}
func (self *MarketplaceService) PromptCancelSubscription(user *Player, subscriptionId string) any {
	return nil
}
func (self *MarketplaceService) PromptCollectiblesPurchase(player *Instance, assetId int64, collectibleItemId string, collectibleItemInstanceId string, collectibleProductId string, expectedPrice int) any {
	return nil
}
func (self *MarketplaceService) PromptGamePassPurchase(player *Instance, gamePassId int64) any {
	return nil
}
func (self *MarketplaceService) PromptNativePurchase(player *Instance, productId string) any {
	return nil
}
func (self *MarketplaceService) PromptNativePurchaseWithContext(productId string, context map[string]any) any {
	return nil
}
func (self *MarketplaceService) PromptNativePurchaseWithLocalPlayer(productId string) any {
	return nil
}
func (self *MarketplaceService) PromptNativePurchaseWithLocalPlayerWithPaymentSessionId(productId string, paymentSessionId string) any {
	return nil
}
func (self *MarketplaceService) PromptNativePurchaseWithPaymentSessionId(player *Instance, productId string, paymentSessionId string) any {
	return nil
}

func (self *MarketplaceService) PromptPremiumPurchase(player *Instance) any {
	return nil
}
func (self *MarketplaceService) PromptProductPurchase(player *Instance, productId int64, equipIfPurchased bool, currencyType EnumCurrencyType) any {
	return nil
}
func (self *MarketplaceService) PromptPurchase(player *Instance, assetId int64, equipIfPurchased bool, currencyType EnumCurrencyType) any {
	return nil
}
func (self *MarketplaceService) PromptRobloxPurchase(assetId int64, equipIfPurchased bool) any {
	return nil
}
func (self *MarketplaceService) PromptRobloxSubscriptionPurchase(user *Player) any {
	return nil
}
func (self *MarketplaceService) PromptSubscriptionPurchase(user *Player, subscriptionId string) any {
	return nil
}
func (self *MarketplaceService) PromptThirdPartyPurchase(player *Instance, productId string) any {
	return nil
}
func (self *MarketplaceService) PromptVIPServerPurchase(player *Player) any {
	return nil
}
func (self *MarketplaceService) RedeemGamePassFreeTrial(user *Player, gamePassId int64, startTime string, endTime string) any {
	return nil
}
func (self *MarketplaceService) RefreshBulkPurchase(batchPurchaseAuthToken string, options map[string]any) any {
	return nil
}
func (self *MarketplaceService) ReportAssetSale(assetId string, robuxAmount int) any {
	return nil
}
func (self *MarketplaceService) ReportRobuxUpsellStarted() any {
	return nil
}
func (self *MarketplaceService) SignalAssetTypePurchased(player *Instance, assetType EnumAssetType) any {
	return nil
}
func (self *MarketplaceService) SignalCheckPlayerHasRobloxSubscription() any {
	return nil
}
func (self *MarketplaceService) SignalClientPurchaseSuccess(ticket string, playerId int64, productId int64) any {
	return nil
}
func (self *MarketplaceService) SignalMockPurchasePremium() any {
	return nil
}
func (self *MarketplaceService) SignalMockPurchaseRobloxSubscription() any {
	return nil
}
func (self *MarketplaceService) SignalPromptBulkPurchaseFinished(status EnumMarketplaceBulkPurchasePromptStatus, results map[string]any) any {
	return nil
}
func (self *MarketplaceService) SignalPromptBundlePurchaseFinished(player *Instance, bundleId int64, success bool) any {
	return nil
}
func (self *MarketplaceService) SignalPromptGamePassPurchaseFinished(player *Instance, gamePassId int64, success bool) any {
	return nil
}
func (self *MarketplaceService) SignalPromptPremiumPurchaseFinished(didTryPurchasing bool) any {
	return nil
}
func (self *MarketplaceService) SignalPromptProductPurchaseFinished(userId int64, productId int64, success bool) any {
	return nil
}
func (self *MarketplaceService) SignalPromptPurchaseFinished(player *Instance, assetId int64, success bool) any {
	return nil
}
func (self *MarketplaceService) SignalPromptRobloxSubscriptionPurchaseFinished(subscriptionId string, didTryPurchasing bool) any {
	return nil
}
func (self *MarketplaceService) SignalPromptSubscriptionPurchaseFinished(subscriptionId string, didTryPurchasing bool) any {
	return nil
}
func (self *MarketplaceService) SignalRobuxTransferCompleted(userId int64) any {
	return nil
}
func (self *MarketplaceService) SignalServerLuaDialogClosed(value bool) any {
	return nil
}
func (self *MarketplaceService) SignalUserSubscriptionStatusChanged(subscriptionId string) any {
	return nil
}
func (self *MarketplaceService) CanUsersTransferRobuxAsync(sender *Player, receiverUser User) EnumRobuxTransferEligibility {
	return EnumRobuxTransferEligibility{}
}
func (self *MarketplaceService) GetAvailableSubscriptionProductsAsync(productType string) []any {
	return nil
}
func (self *MarketplaceService) GetDeveloperProductsAsync() *Instance {
	return nil
}
func (self *MarketplaceService) GetPassOwnershipAsync(user *Player, gamePassId int64) map[string]any {
	return nil
}

func (self *MarketplaceService) GetProductInfo(assetId int64, infoType EnumInfoType) map[string]any {
	return nil
}
func (self *MarketplaceService) GetProductInfoAsync(assetId int64, infoType EnumInfoType) map[string]any {
	return nil
}
func (self *MarketplaceService) GetRobloxSubscriptionDetailsAsync(user *Player) map[string]any {
	return nil
}
func (self *MarketplaceService) GetRobuxBalance() int {
	return 0
}
func (self *MarketplaceService) GetSubscriptionProductInfoAsync(subscriptionId string) map[string]any {
	return nil
}
func (self *MarketplaceService) GetSubscriptionPurchaseInfoAsync(subscriptionId string) map[string]any {
	return nil
}
func (self *MarketplaceService) GetUserSubscriptionDetailsAsync(user *Player, subscriptionId string) map[string]any {
	return nil
}
func (self *MarketplaceService) GetUserSubscriptionDetailsInternalAsync(subscriptionId string) map[string]any {
	return nil
}
func (self *MarketplaceService) GetUserSubscriptionPaymentHistoryAsync(user *Player, subscriptionId string) []any {
	return nil
}
func (self *MarketplaceService) GetUserSubscriptionStatusAsync(user *Player, subscriptionId string) map[string]any {
	return nil
}
func (self *MarketplaceService) GetUsersPriceLevelsAsync(userIds []any) []any {
	return nil
}
func (self *MarketplaceService) PerformBulkPurchase(orderRequest map[string]any, options map[string]any) map[string]any {
	return nil
}
func (self *MarketplaceService) PerformCancelSubscription(subscriptionId string) any {
	return nil
}
func (self *MarketplaceService) PerformPurchase(infoType EnumInfoType, productId int64, expectedPrice int, requestId string, isRobloxPurchase bool, collectibleItemId string, collectibleProductId string, idempotencyKey string, purchaseAuthToken string, timedOptionsDays int64, purchasePayload string, purchaseOptions map[string]any) map[string]any {
	return nil
}
func (self *MarketplaceService) PerformPurchaseV2(infoType EnumInfoType, productId int64, expectedPrice int, requestId string, isRobloxPurchase bool, collectiblesProductDetails map[string]any) map[string]any {
	return nil
}
func (self *MarketplaceService) PerformSubscriptionPurchase(subscriptionId string) string {
	return ""
}
func (self *MarketplaceService) PerformSubscriptionPurchaseV2(subscriptionId string, paymentProvider string) any {
	return nil
}
func (self *MarketplaceService) PerformSubscriptionPurchaseV3Async(productType string, productId string, paymentProvider string, paymentSessionId string, referrerId int64) any {
	return nil
}
func (self *MarketplaceService) PerformSubscriptionPurchaseWithRobuxAsync(subscriptionId string, priceInRobux int) any {
	return nil
}

func (self *MarketplaceService) PlayerOwnsAsset(player *Instance, assetId int64) bool {
	return false
}
func (self *MarketplaceService) PlayerOwnsAssetAsync(player *Instance, assetId int64) bool {
	return false
}

func (self *MarketplaceService) PlayerOwnsBundle(player *Player, bundleId int64) bool {
	return false
}
func (self *MarketplaceService) PlayerOwnsBundleAsync(player *Player, bundleId int64) bool {
	return false
}
func (self *MarketplaceService) PromptRobuxTransferAsync(sender *Player, receiverUserId int64, amount int64) string {
	return ""
}
func (self *MarketplaceService) RankProductsAsync(productIdentifiers []any) []any {
	return nil
}
func (self *MarketplaceService) RecommendTopProductsAsync(infoTypes []any) []any {
	return nil
}
func (self *MarketplaceService) UserOwnsGamePassAsync(userId User, gamePassId int64) bool {
	return false
}
func (self *MatchmakingService) GetServerAttribute(name string) any {
	return nil
}
func (self *MatchmakingService) InitializeServerAttributesForStudio(serverAttributes map[string]any) any {
	return nil
}
func (self *MatchmakingService) SetServerAttribute(name string, value any) any {
	return nil
}
func (self *MaterialGenerationService) GenerateMaterialVariantsAsync(prompt string, samples int64) map[string]any {
	return nil
}
func (self *MaterialService) GetBaseMaterialOverride(material EnumMaterial) string {
	return ""
}
func (self *MaterialService) GetIsMaterialActionAsToolEnabled() bool {
	return false
}
func (self *MaterialService) GetMaterialOverrideChanged(material EnumMaterial) *RBXScriptSignal {
	return nil
}
func (self *MaterialService) GetMaterialVariant(material EnumMaterial, name string) *MaterialVariant {
	return nil
}
func (self *MaterialService) GetOverrideStatus(material EnumMaterial) EnumPropertyStatus {
	return EnumPropertyStatus{}
}
func (self *MaterialService) SetBaseMaterialOverride(material EnumMaterial, name string) any {
	return nil
}
func (self *MaterialService) SetCurrentMaterial(baseMaterial EnumMaterial, materialVariant string) any {
	return nil
}
func (self *MaterialService) SetUse2022Materials(enabled bool) any {
	return nil
}
func (self *MaterialService) ToggleMaterialFillToolEnabled() any {
	return nil
}
func (self *MemStorageConnection) Disconnect() any {
	return nil
}
func (self *MemStorageService) Bind(key string, callback any) *MemStorageConnection {
	return nil
}
func (self *MemStorageService) BindAndFire(key string, callback any) *MemStorageConnection {
	return nil
}
func (self *MemStorageService) Call(key string, input any) any {
	return nil
}
func (self *MemStorageService) Fire(key string, value string) any {
	return nil
}
func (self *MemStorageService) GetItem(key string, defaultValue string) string {
	return ""
}
func (self *MemStorageService) HasItem(key string) bool {
	return false
}
func (self *MemStorageService) RemoveItem(key string) bool {
	return false
}
func (self *MemStorageService) SetItem(key string, value string) any {
	return nil
}
func (self *MemoryStoreDistributedCounter) GetAsync() int64 {
	return 0
}
func (self *MemoryStoreDistributedCounter) IncrementAsync(delta int64, expiration int64) int64 {
	return 0
}
func (self *MemoryStoreHashMap) GetAsync(key string) any {
	return nil
}
func (self *MemoryStoreHashMap) ListItemsAsync(count int) *MemoryStoreHashMapPages {
	return nil
}
func (self *MemoryStoreHashMap) RemoveAsync(key string) any {
	return nil
}
func (self *MemoryStoreHashMap) SetAsync(key string, value any, expiration int64) bool {
	return false
}
func (self *MemoryStoreHashMap) UpdateAsync(key string, transformFunction any, expiration int64) any {
	return nil
}
func (self *MemoryStoreQueue) AddAsync(value any, expiration int64, priority float64) any {
	return nil
}
func (self *MemoryStoreQueue) GetSizeAsync(excludeInvisible bool) int {
	return 0
}
func (self *MemoryStoreQueue) ReadAsync(count int, allOrNothing bool, waitTimeout float64) any {
	return nil
}
func (self *MemoryStoreQueue) RemoveAsync(id string) any {
	return nil
}
func (self *MemoryStoreService) GetDistributedCounter(name string) *MemoryStoreDistributedCounter {
	return nil
}
func (self *MemoryStoreService) GetHashMap(name string) *MemoryStoreHashMap {
	return nil
}
func (self *MemoryStoreService) GetQueue(name string, invisibilityTimeout int) *MemoryStoreQueue {
	return nil
}
func (self *MemoryStoreService) GetSortedMap(name string) *MemoryStoreSortedMap {
	return nil
}
func (self *MemoryStoreSortedMap) GetAsync(key string) any {
	return nil
}
func (self *MemoryStoreSortedMap) GetRangeAsync(direction EnumSortDirection, count int, exclusiveLowerBound any, exclusiveUpperBound any) []any {
	return nil
}
func (self *MemoryStoreSortedMap) GetSizeAsync() int {
	return 0
}
func (self *MemoryStoreSortedMap) RemoveAsync(key string) any {
	return nil
}
func (self *MemoryStoreSortedMap) SetAsync(key string, value any, expiration int64, sortKey any) bool {
	return false
}
func (self *MemoryStoreSortedMap) UpdateAsync(key string, transformFunction any, expiration int64) any {
	return nil
}
func (self *MeshContentProvider) GetContentMemoryData() map[string]any {
	return nil
}
func (self *MeshPart) ApplyMesh(meshPart *Instance) any {
	return nil
}
func (self *MeshPart) GetSurfaceSlotsAsync() []any {
	return nil
}
func (self *MessageBusConnection) Disconnect() any {
	return nil
}
func (self *MessageBusService) Call(key string, input any) any {
	return nil
}
func (self *MessageBusService) GetLast(mid string) any {
	return nil
}
func (self *MessageBusService) GetMessageId(domainName string, messageName string) string {
	return ""
}
func (self *MessageBusService) GetProtocolMethodRequestMessageId(protocolName string, methodName string) string {
	return ""
}
func (self *MessageBusService) GetProtocolMethodResponseMessageId(protocolName string, methodName string) string {
	return ""
}
func (self *MessageBusService) MakeRequest(protocolName string, methodName string, message any, callback any, customTelemetryData any) any {
	return nil
}
func (self *MessageBusService) Publish(mid string, params any) any {
	return nil
}
func (self *MessageBusService) PublishProtocolMethodRequest(protocolName string, methodName string, message any, customTelemetryData any) any {
	return nil
}
func (self *MessageBusService) PublishProtocolMethodResponse(protocolName string, methodName string, message any, responseCode int, customTelemetryData any) any {
	return nil
}
func (self *MessageBusService) SetRequestHandler(protocolName string, methodName string, callback any) any {
	return nil
}
func (self *MessageBusService) Subscribe(mid string, callback any, once bool, sticky bool) *Instance {
	return nil
}
func (self *MessageBusService) SubscribeToProtocolMethodRequest(protocolName string, methodName string, callback any, once bool, sticky bool) *Instance {
	return nil
}
func (self *MessageBusService) SubscribeToProtocolMethodResponse(protocolName string, methodName string, callback any, once bool, sticky bool) *Instance {
	return nil
}
func (self *MessagingService) PublishAsync(topic string, message any) any {
	return nil
}
func (self *MessagingService) SubscribeAsync(topic string, callback any) *RBXScriptConnection {
	return nil
}
func (self *MetaBreakpoint) GetContextBreakpoints() map[string]any {
	return nil
}
func (self *MetaBreakpoint) Remove(status any) int {
	return 0
}
func (self *MetaBreakpoint) SetChildBreakpointEnabledByScriptAndContext(script string, contextGST int, enabled bool) any {
	return nil
}
func (self *MetaBreakpoint) SetContextEnabled(context int, enabled bool) any {
	return nil
}
func (self *MetaBreakpoint) SetContinueExecution(enabled bool) any {
	return nil
}
func (self *MetaBreakpoint) SetEnabled(enabled bool) any {
	return nil
}
func (self *MetaBreakpoint) SetLine(line int, status any) int {
	return 0
}
func (self *MetaBreakpoint) SetRemoveOnHit(enabled bool) any {
	return nil
}
func (self *MetaBreakpointManager) AddBreakpoint(script *Instance, line int, condition *Instance) *Instance {
	return nil
}
func (self *MetaBreakpointManager) GetBreakpointById(metaBreakpointId int) *MetaBreakpoint {
	return nil
}
func (self *MetaBreakpointManager) RemoveBreakpointById(metaBreakpointId int) any {
	return nil
}
func (self *MicroProfilerService) GetDataInRange(slotId int, offset int, size int, destBuffer Buffer, destBufferOffset int) int {
	return 0
}
func (self *MicroProfilerService) GetDataSize(slotId int) int {
	return 0
}
func (self *MicroProfilerService) ProcessCommand(cmdBuf Buffer, cmdOffset int, cmdSize int, respBuf Buffer, respOffset int, respSize int) int {
	return 0
}
func (self *MicroProfilerService) DumpToFileAsync(secondsToDelay int, framesToDump int) string {
	return ""
}
func (self *Model) AddPersistentPlayer(playerInstance *Player) any {
	return nil
}

func (self *Model) BreakJoints() any {
	return nil
}
func (self *Model) GetBoundingBox() (CFrame, Vector3) {
	return CFrame{}, Vector3{}
}
func (self *Model) GetExtentsSize() Vector3 {
	return Vector3{}
}

func (self *Model) GetModelCFrame() CFrame {
	return CFrame{}
}

func (self *Model) GetModelSize() Vector3 {
	return Vector3{}
}
func (self *Model) GetPersistentPlayers() []*Instance {
	return nil
}

func (self *Model) GetPrimaryPartCFrame() CFrame {
	return CFrame{}
}
func (self *Model) GetScale() float64 {
	return 0
}

func (self *Model) MakeJoints() any {
	return nil
}
func (self *Model) MoveTo(position Vector3) any {
	return nil
}
func (self *Model) RemovePersistentPlayer(playerInstance *Player) any {
	return nil
}

func (self *Model) ResetOrientationToIdentity() any {
	return nil
}
func (self *Model) ScaleTo(newScaleFactor float64) any {
	return nil
}

func (self *Model) SetIdentityOrientation() any {
	return nil
}

func (self *Model) SetPrimaryPartCFrame(cframe CFrame) any {
	return nil
}
func (self *Model) TranslateBy(delta Vector3) any {
	return nil
}

func (self *Model) Move(location Vector3) any {
	return nil
}
func (self *ModelInfoService) GetModelTriangleCount(model *Model) int {
	return 0
}
func (self *ModelInfoService) GetSlimEligibilityProblems(model *Model) []any {
	return nil
}
func (self *ModerationService) BindReviewableContentEventProcessor(priority int, callback any) *RBXScriptConnection {
	return nil
}
func (self *ModerationService) BindViolationProcessor(priority int, callback any) *RBXScriptConnection {
	return nil
}
func (self *ModerationService) CreateReviewableContentKey(content string) string {
	return ""
}
func (self *ModerationService) MockViolationCallbackAsync(report map[string]any) any {
	return nil
}
func (self *ModerationService) CreateReviewableContentAsync(config map[string]any) string {
	return ""
}
func (self *ModerationService) InternalRequestReviewableContentReviewAsync(config map[string]any) any {
	return nil
}
func (self *MomentsService) CheckMomentTextStatusAsync(token string) any {
	return nil
}
func (self *MomentsService) CreatePostAsync(postRequest map[string]any) map[string]any {
	return nil
}
func (self *MomentsService) FetchPostAsync(assetId int64) Buffer {
	return Buffer{}
}
func (self *MomentsService) GenerateMomentTextAsync(capture *Capture, tone string) any {
	return nil
}
func (self *Motor) SetDesiredAngle(value float64) any {
	return nil
}
func (self *NavigationGenerator) AddNavigationMeshConfiguration(configuration *NavigationMeshConfiguration) any {
	return nil
}
func (self *NavigationGenerator) RemoveNavigationMeshConfiguration(configuration *NavigationMeshConfiguration) any {
	return nil
}
func (self *NavigationPathFollower) AllowAllTraversalTypes() any {
	return nil
}
func (self *NavigationPathFollower) EnterLink() bool {
	return false
}
func (self *NavigationPathFollower) ExitLink() any {
	return nil
}
func (self *NavigationPathFollower) GetNextPosition() Vector3 {
	return Vector3{}
}
func (self *NavigationPathFollower) GetNextWaypoint() map[string]any {
	return nil
}
func (self *NavigationPathFollower) GetPreviousWaypoint() map[string]any {
	return nil
}
func (self *NavigationPathFollower) Reset() any {
	return nil
}
func (self *NavigationPathFollower) SetAllowedTraversalTypes(types []any) any {
	return nil
}
func (self *NavigationPathFollower) SetCosts(costs map[string]any) any {
	return nil
}
func (self *NavigationPathFollower) SetDestination(destination Vector3, arrivalRadius float64) any {
	return nil
}
func (self *NavigationPathFollower) Update(position Vector3) any {
	return nil
}
func (self *NavigationService) CreatePathFollower(options map[string]any) *NavigationPathFollower {
	return nil
}
func (self *NavigationService) ProjectToNavMesh(position Vector3, options map[string]any) Vector3 {
	return Vector3{}
}
func (self *NavigationService) SnapToNavMesh(position Vector3, options map[string]any) Vector3 {
	return Vector3{}
}
func (self *NavigationService) FindPathAsync(start Vector3, destination Vector3, options map[string]any) map[string]any {
	return nil
}
func (self *NetworkPeer) InitializeRemoteAllowList(names []any) any {
	return nil
}
func (self *NetworkPeer) SetOutgoingKBPSLimit(limit int) any {
	return nil
}
func (self *NetworkReplicator) GetPlayer() *Instance {
	return nil
}
func (self *NetworkServer) EncryptStringForPlayerId(toEncrypt string, playerId int64) string {
	return ""
}
func (self *Noise) SampleDirectional(position Vector3, direction Vector3) float64 {
	return 0
}
func (self *Noise) SampleUniform(position Vector3) float64 {
	return 0
}
func (self *NotificationService) ActionEnabled(actionType EnumAppShellActionType) any {
	return nil
}
func (self *NotificationService) ActionTaken(actionType EnumAppShellActionType) any {
	return nil
}
func (self *NotificationService) CancelAllNotification(userId int64) any {
	return nil
}
func (self *NotificationService) CancelNotification(userId int64, alertId int) any {
	return nil
}
func (self *NotificationService) ScheduleNotification(userId int64, alertId int, alertMsg string, minutesToFire int) any {
	return nil
}
func (self *NotificationService) SubscribeToRccEventNamespace(eventNamespace string) any {
	return nil
}
func (self *NotificationService) SubscribeToTopic(token string, replaceToken string) any {
	return nil
}
func (self *NotificationService) SwitchedToAppShellFeature(appShellFeature EnumAppShellFeature) any {
	return nil
}
func (self *NotificationService) UnsubscribeFromTopic(token string) any {
	return nil
}
func (self *NotificationService) GetScheduledNotifications(userId int64) []any {
	return nil
}
func (self *Object) GetPropertyChangedSignal(property string) *RBXScriptSignal {
	return nil
}
func (self *Object) IsA(className string) bool {
	return false
}
func (self *OmniRecommendationsService) ClearSessionId() any {
	return nil
}
func (self *OmniRecommendationsService) GetSessionId() string {
	return ""
}
func (self *OmniRecommendationsService) MakeRequest(nextPageToken string) *HttpRequest {
	return nil
}

func (self *OpenCloudApiV1) CreateModel(name string) OpenCloudModel {
	return OpenCloudModel{}
}

func (self *OpenCloudApiV1) CreateUserNotificationAsync(user string, userNotification OpenCloudModel) OpenCloudModel {
	return OpenCloudModel{}
}

func (self *OpenCloudService) GetApiV1() *OpenCloudApiV1 {
	return nil
}
func (self *OpenCloudService) RegisterOpenCloud(version string, methodName string, method any) any {
	return nil
}
func (self *OpenCloudService) RegistrationComplete() any {
	return nil
}
func (self *OpenCloudService) HttpRequestAsync(options map[string]any) map[string]any {
	return nil
}

func (self *OpenCloudService) InvokeAsync(version string, methodName string, arguments map[string]any, headers map[string]any) map[string]any {
	return nil
}
func (self *OrderedDataStore) GetSortedAsync(ascending bool, pagesize int, minValue any, maxValue any) *DataStorePages {
	return nil
}
func (self *OutputLink) Print(messageType EnumMessageType, message string, urlText string) any {
	return nil
}
func (self *PVInstance) GetPivot() CFrame {
	return CFrame{}
}
func (self *PVInstance) PivotTo(targetCFrame CFrame) any {
	return nil
}
func (self *PackageService) GetOverrides(scopeRoot *Instance) *DataModelDiff {
	return nil
}
func (self *PackageService) RevertAttributeOverridesAsync(scopeRoot *Instance, identities []any, attributeNames []any) any {
	return nil
}
func (self *PackageService) RevertInstanceOverridesAsync(scopeRoot *Instance, identities []any) any {
	return nil
}
func (self *PackageService) RevertPropertyOverridesAsync(scopeRoot *Instance, identities []any, propertyNames []any) any {
	return nil
}
func (self *PackageService) UpdateAsync(packageRoot *Instance, version int64) *Instance {
	return nil
}
func (self *PackageUIService) ConvertToMockPackage(instance *Instance) any {
	return nil
}
func (self *PackageUIService) ConvertToPackageClosedCallback(sourceRoot *Instance) any {
	return nil
}
func (self *PackageUIService) ConvertToPackageUpload(uploadUrl string, cloneInstances []*Instance, originalInstances []*Instance) any {
	return nil
}
func (self *PackageUIService) ConvertToPackageAsync(sourceRoot *Instance, name string, cloneRoot *Instance) *Instance {
	return nil
}
func (self *PackageUIService) GetPackageInfo(packageAssetId int64) map[string]any {
	return nil
}
func (self *PackageUIService) PublishPackage(packageInstance *Instance, addUndoWayPoint bool) any {
	return nil
}
func (self *PackageUIService) SetPackageVersion(packageInstance *Instance, versionNumber int64) *Instance {
	return nil
}
func (self *Pages) GetCurrentPage() []any {
	return nil
}
func (self *Pages) AdvanceToNextPageAsync() any {
	return nil
}
func (self *ParabolaAdornment) FindPartOnParabola(ignoreDescendentsTable []*Instance) any {
	return nil
}
func (self *PartOperation) SubstituteGeometry(source *Instance) any {
	return nil
}
func (self *ParticipantHandle) Click(x float64, y float64) string {
	return ""
}
func (self *ParticipantHandle) InputText(text string, enter bool) string {
	return ""
}
func (self *ParticipantHandle) InvokePluginCommand(command string, args map[string]any) string {
	return ""
}
func (self *ParticipantHandle) Launch(options map[string]any) string {
	return ""
}
func (self *ParticipantHandle) Screenshot(name string) string {
	return ""
}
func (self *ParticipantHandle) Scroll(direction string, power float64) string {
	return ""
}
func (self *ParticipantHandle) Shutdown() string {
	return ""
}
func (self *ParticleEmitter) Clear() any {
	return nil
}
func (self *ParticleEmitter) Emit(particleCount int) any {
	return nil
}
func (self *ParticleEmitter) FastForward(numFrames int) any {
	return nil
}
func (self *ParticleEmitter2D) Clear() any {
	return nil
}
func (self *ParticleEmitter2D) Emit(particleCount int) any {
	return nil
}
func (self *ParticleEmitter2D) FastForward(numFrames int) any {
	return nil
}
func (self *PartyEmulatorService) CreateNewParty() string {
	return ""
}
func (self *PartyEmulatorService) DeleteParty(partyId string) any {
	return nil
}
func (self *PartyEmulatorService) GetEmulatedPartyConfiguration() map[string]any {
	return nil
}
func (self *PartyEmulatorService) GetIsEmulationEnabled() bool {
	return false
}
func (self *PartyEmulatorService) OnTestPlayerCountChanged(newPlayerCount int) any {
	return nil
}
func (self *PartyEmulatorService) SetIsEmulationEnabled(isEnabled bool) any {
	return nil
}
func (self *PartyEmulatorService) SetPlayerPartyId(userId int64, partyId string) any {
	return nil
}
func (self *PartyEmulatorService) ApplyPartyIdToPlayer(player *Player) any {
	return nil
}
func (self *PartyEmulatorService) GetEmulatedPartyAsync(partyId string) []any {
	return nil
}

func (self *Path) GetPointCoordinates() []any {
	return nil
}
func (self *Path) GetWaypoints() []any {
	return nil
}
func (self *Path) CheckOcclusionAsync(start int) int {
	return 0
}
func (self *Path) ComputeAsync(start Vector3, finish Vector3) any {
	return nil
}
func (self *Path2D) GetBoundingRect() Rect {
	return Rect{}
}
func (self *Path2D) GetControlPoint(index int) Path2DControlPoint {
	return Path2DControlPoint{}
}
func (self *Path2D) GetControlPoints() []any {
	return nil
}
func (self *Path2D) GetLength() float64 {
	return 0
}
func (self *Path2D) GetMaxControlPoints() int {
	return 0
}
func (self *Path2D) GetPositionOnCurve(t float64) UDim2 {
	return UDim2{}
}
func (self *Path2D) GetPositionOnCurveArcLength(t float64) UDim2 {
	return UDim2{}
}
func (self *Path2D) GetSegmentCount() int {
	return 0
}
func (self *Path2D) GetTangentOnCurve(t float64) Vector2 {
	return Vector2{}
}
func (self *Path2D) GetTangentOnCurveArcLength(t float64) Vector2 {
	return Vector2{}
}
func (self *Path2D) InsertControlPoint(index int, point Path2DControlPoint) any {
	return nil
}
func (self *Path2D) RemoveControlPoint(index int) any {
	return nil
}
func (self *Path2D) SetControlPoints(controlPoints []any) any {
	return nil
}
func (self *Path2D) UpdateControlPoint(index int, point Path2DControlPoint) any {
	return nil
}
func (self *Path3D) GetControlPoint(index int) map[string]any {
	return nil
}
func (self *Path3D) GetControlPoints() []any {
	return nil
}
func (self *Path3D) GetLength() float64 {
	return 0
}
func (self *Path3D) GetMaxControlPoints() int {
	return 0
}
func (self *Path3D) GetPositionOnCurve(t float64) Vector3 {
	return Vector3{}
}
func (self *Path3D) GetPositionOnCurveArcLength(t float64) Vector3 {
	return Vector3{}
}
func (self *Path3D) GetSegmentCount() int {
	return 0
}
func (self *Path3D) GetTangentOnCurve(t float64) Vector3 {
	return Vector3{}
}
func (self *Path3D) GetTangentOnCurveArcLength(t float64) Vector3 {
	return Vector3{}
}
func (self *Path3D) InsertControlPoint(index int, point map[string]any) any {
	return nil
}
func (self *Path3D) RemoveControlPoint(index int) any {
	return nil
}
func (self *Path3D) SetControlPoints(path3DControlPoints []any) any {
	return nil
}
func (self *Path3D) UpdateControlPoint(index int, point map[string]any) any {
	return nil
}
func (self *PathfindingService) CreatePath(agentParameters map[string]any) *Path {
	return nil
}

func (self *PathfindingService) ComputeRawPathAsync(start Vector3, finish Vector3, maxDistance float64) *Path {
	return nil
}

func (self *PathfindingService) ComputeSmoothPathAsync(start Vector3, finish Vector3, maxDistance float64) *Path {
	return nil
}
func (self *PathfindingService) FindPathAsync(start Vector3, finish Vector3) *Path {
	return nil
}
func (self *PerformanceControlService) IsCrossExperienceLaunchFeasible(type_ string) bool {
	return false
}
func (self *PerformanceControlService) SetUserActivity(state EnumScrollState) any {
	return nil
}
func (self *PermissionsService) GetIsThirdPartyAssetAllowed() bool {
	return false
}
func (self *PermissionsService) GetIsThirdPartyPurchaseAllowed() bool {
	return false
}
func (self *PermissionsService) GetIsThirdPartyTeleportAllowed() bool {
	return false
}
func (self *PermissionsService) GetPermissions(assetId string) []any {
	return nil
}
func (self *PermissionsService) SetPermissions(assetId string, permissions []any) any {
	return nil
}
func (self *PermissionsService) GetAgentFileAccessGrantsAsync() []any {
	return nil
}
func (self *PermissionsService) GetFileAccessGrantsAsync() []any {
	return nil
}
func (self *PermissionsService) RemoveFileAccessGrantAsync(pluginId string, path string) bool {
	return false
}

func (self *PhysicsService) CollisionGroupContainsPart(name string, part *BasePart) bool {
	return false
}
func (self *PhysicsService) CollisionGroupSetCollidable(name1 string, name2 string, collidable bool) any {
	return nil
}
func (self *PhysicsService) CollisionGroupsAreCollidable(name1 string, name2 string) bool {
	return false
}

func (self *PhysicsService) CreateCollisionGroup(name string) int {
	return 0
}

func (self *PhysicsService) GetCollisionGroupId(name string) int {
	return 0
}

func (self *PhysicsService) GetCollisionGroupName(name int) string {
	return ""
}

func (self *PhysicsService) GetCollisionGroups() []any {
	return nil
}
func (self *PhysicsService) GetMaxCollisionGroups() int {
	return 0
}
func (self *PhysicsService) GetRegisteredCollisionGroups() []any {
	return nil
}
func (self *PhysicsService) IkSolve(part *BasePart, target CFrame, translateStiffness float64, rotateStiffness float64) any {
	return nil
}
func (self *PhysicsService) IsCollisionGroupRegistered(name string) bool {
	return false
}
func (self *PhysicsService) LocalIkSolve(part *BasePart, target CFrame, translateStiffness float64, rotateStiffness float64) any {
	return nil
}
func (self *PhysicsService) RegisterCollisionGroup(name string) any {
	return nil
}

func (self *PhysicsService) RemoveCollisionGroup(name string) any {
	return nil
}
func (self *PhysicsService) RenameCollisionGroup(from string, to string) any {
	return nil
}

func (self *PhysicsService) SetPartCollisionGroup(part *BasePart, name string) any {
	return nil
}
func (self *PhysicsService) UnregisterCollisionGroup(name string) any {
	return nil
}
func (self *PickedFile) Destroy() any {
	return nil
}
func (self *PickedFile) GetExtension() string {
	return ""
}
func (self *PickedFile) GetMimeType() string {
	return ""
}
func (self *PickedFile) GetName() string {
	return ""
}
func (self *PickedFile) LoadAsync(options map[string]any) map[string]any {
	return nil
}
func (self *PinShortcutService) IsAvailable() bool {
	return false
}
func (self *PinShortcutService) IsRevealPinnedExperienceAvailable() bool {
	return false
}
func (self *PinShortcutService) PinExperience(placeId int64, universeId int64, experienceName string) any {
	return nil
}
func (self *PinShortcutService) RevealPinnedExperience(placeId int64) any {
	return nil
}
func (self *PinShortcutService) ShouldShowLuaNotificationOnPinExperienceCompleted() bool {
	return false
}
func (self *PlaceSettings) GetActiveRollouts() []any {
	return nil
}
func (self *PlaceSettings) GetCustomBodyTypeScale() NumberRange {
	return NumberRange{}
}
func (self *PlaceSettings) GetCustomHeadScale() NumberRange {
	return NumberRange{}
}
func (self *PlaceSettings) GetCustomHeight() NumberRange {
	return NumberRange{}
}
func (self *PlaceSettings) GetCustomHeightScale() NumberRange {
	return NumberRange{}
}
func (self *PlaceSettings) GetCustomProportionsScale() NumberRange {
	return NumberRange{}
}
func (self *PlaceSettings) GetCustomWidthScale() NumberRange {
	return NumberRange{}
}
func (self *PlaceSettings) GetEnableClimbing() bool {
	return false
}
func (self *PlaceSettings) GetEnableCrouching() bool {
	return false
}
func (self *PlaceSettings) GetEnableFallingDown() bool {
	return false
}
func (self *PlaceSettings) GetEnableGettingUp() bool {
	return false
}
func (self *PlaceSettings) GetEnableJumping() bool {
	return false
}
func (self *PlaceSettings) GetEnableRunning() bool {
	return false
}
func (self *PlaceSettings) GetEnableSitting() bool {
	return false
}
func (self *PlaceSettings) GetEnableSprinting() bool {
	return false
}
func (self *PlaceSettings) GetEnableSwimming() bool {
	return false
}
func (self *PlaceSettings) GetEnableTurning() bool {
	return false
}
func (self *PlaceSettings) GetHitAndTouchDetectionMode() EnumAvatarSettingsHitAndTouchDetectionMode {
	return EnumAvatarSettingsHitAndTouchDetectionMode{}
}
func (self *PlaceSettings) GetRolloutState(rolloutName string) any {
	return nil
}
func (self *PlaceSettings) PublishToExperience() any {
	return nil
}
func (self *PlaceSettings) SetCustomBodyTypeScale(value NumberRange) any {
	return nil
}
func (self *PlaceSettings) SetCustomHeadScale(value NumberRange) any {
	return nil
}
func (self *PlaceSettings) SetCustomHeight(value NumberRange) any {
	return nil
}
func (self *PlaceSettings) SetCustomHeightScale(value NumberRange) any {
	return nil
}
func (self *PlaceSettings) SetCustomProportionsScale(value NumberRange) any {
	return nil
}
func (self *PlaceSettings) SetCustomWidthScale(value NumberRange) any {
	return nil
}
func (self *PlaceSettings) SetEnableClimbing(enabled bool) any {
	return nil
}
func (self *PlaceSettings) SetEnableCrouching(enabled bool) any {
	return nil
}
func (self *PlaceSettings) SetEnableFallingDown(enabled bool) any {
	return nil
}
func (self *PlaceSettings) SetEnableGettingUp(enabled bool) any {
	return nil
}
func (self *PlaceSettings) SetEnableJumping(enabled bool) any {
	return nil
}
func (self *PlaceSettings) SetEnableRunning(enabled bool) any {
	return nil
}
func (self *PlaceSettings) SetEnableSitting(enabled bool) any {
	return nil
}
func (self *PlaceSettings) SetEnableSprinting(enabled bool) any {
	return nil
}
func (self *PlaceSettings) SetEnableSwimming(enabled bool) any {
	return nil
}
func (self *PlaceSettings) SetEnableTurning(enabled bool) any {
	return nil
}
func (self *PlaceSettings) SetHitAndTouchDetectionMode(hitAndTouchDetectionMode EnumAvatarSettingsHitAndTouchDetectionMode) any {
	return nil
}
func (self *PlaceSettings) SetRolloutState(rolloutName string, state any) any {
	return nil
}
func (self *PlacesService) StartPlaySolo() any {
	return nil
}
func (self *PlacesService) StopPlaySolo() any {
	return nil
}
func (self *PlatformCloudStorageService) IsUserDataAvailable() bool {
	return false
}
func (self *PlatformCloudStorageService) GetUserDataAsync(key string) map[string]any {
	return nil
}
func (self *PlatformCloudStorageService) SetUserDataAsync(key string, data map[string]any) any {
	return nil
}
func (self *PlatformFriendsService) IsInviteFriendsEnabled() bool {
	return false
}
func (self *PlatformFriendsService) IsProfileEnabled() bool {
	return false
}
func (self *PlatformFriendsService) ShowInviteFriendsUI() any {
	return nil
}
func (self *PlatformFriendsService) ShowProfile(platformUserId string) any {
	return nil
}
func (self *PlatformFriendsService) GetPartyMembers() []any {
	return nil
}
func (self *Player) AddReplicationFocus(part *BasePart) any {
	return nil
}
func (self *Player) AddReplicationFocusPosition(center Vector3, radius int) any {
	return nil
}
func (self *Player) AddToBlockList(userIds []any) any {
	return nil
}
func (self *Player) ClearCachedAvatarAppearance() any {
	return nil
}
func (self *Player) ClearCharacterAppearance() any {
	return nil
}
func (self *Player) DistanceFromCharacter(point Vector3) float64 {
	return 0
}
func (self *Player) GetBlockListInitialized() bool {
	return false
}
func (self *Player) GetCameraState() map[string]any {
	return nil
}
func (self *Player) GetFriendStatus(player *Player) EnumFriendStatus {
	return EnumFriendStatus{}
}
func (self *Player) GetGameSessionID() string {
	return ""
}
func (self *Player) GetGlobalUserId() int64 {
	return 0
}
func (self *Player) GetJoinData() map[string]any {
	return nil
}
func (self *Player) GetMouse() *Mouse {
	return nil
}
func (self *Player) GetNetworkPing() float64 {
	return 0
}
func (self *Player) GetSeatRequested() *Instance {
	return nil
}
func (self *Player) GetToolRequested() *Instance {
	return nil
}
func (self *Player) GetUnder13() bool {
	return false
}
func (self *Player) HasAppearanceLoaded() bool {
	return false
}
func (self *Player) HasBlockedPlayer(fromPlayer int64) bool {
	return false
}
func (self *Player) HasSpawnEffectPlayed() bool {
	return false
}
func (self *Player) IsVerified(level EnumVerifiedLevel) bool {
	return false
}
func (self *Player) Kick(message string) any {
	return nil
}

func (self *Player) LoadBoolean(key string) bool {
	return false
}

func (self *Player) LoadCharacterAppearance(assetInstance *Instance) any {
	return nil
}

func (self *Player) LoadData() any {
	return nil
}

func (self *Player) LoadInstance(key string) *Instance {
	return nil
}

func (self *Player) LoadNumber(key string) float64 {
	return 0
}

func (self *Player) LoadString(key string) string {
	return ""
}
func (self *Player) Move(walkDirection Vector3, relativeToCamera bool) any {
	return nil
}
func (self *Player) NotifyAgeCheckPassed() any {
	return nil
}
func (self *Player) OverrideStreamingRadii(minRadius int, targetRadius int) any {
	return nil
}
func (self *Player) PinStreamingForInstance(instance *Instance, depth int) any {
	return nil
}
func (self *Player) PinStreamingForInstanceByUniqueId(uniqueIdString string, depth int) any {
	return nil
}
func (self *Player) PromptAgeCheck() any {
	return nil
}
func (self *Player) RemoveCharacter() any {
	return nil
}
func (self *Player) RemoveReplicationFocus(part *BasePart) any {
	return nil
}
func (self *Player) RemoveReplicationFocusPosition(center Vector3, radius int) any {
	return nil
}
func (self *Player) RequestFriendship(player *Player) any {
	return nil
}
func (self *Player) RequestSeat(instance *Instance) any {
	return nil
}
func (self *Player) RequestTool(instance *Instance) any {
	return nil
}
func (self *Player) RevokeFriendship(player *Player) any {
	return nil
}

func (self *Player) SaveBoolean(key string, value bool) any {
	return nil
}

func (self *Player) SaveData() any {
	return nil
}

func (self *Player) SaveInstance(key string, value *Instance) any {
	return nil
}

func (self *Player) SaveNumber(key string, value float64) any {
	return nil
}

func (self *Player) SaveString(key string, value string) any {
	return nil
}
func (self *Player) SetAccountAge(accountAge int) any {
	return nil
}
func (self *Player) SetBlockListInitialized() any {
	return nil
}
func (self *Player) SetCharacterAppearanceJson(jsonBlob string) any {
	return nil
}
func (self *Player) SetChatTranslationSettingsLocaleId(locale string) any {
	return nil
}
func (self *Player) SetExperienceSettingsLocaleId(locale string) any {
	return nil
}
func (self *Player) SetHasRobloxSubscription(hasRobloxSubscription bool) any {
	return nil
}
func (self *Player) SetMembershipType(membershipType EnumMembershipType) any {
	return nil
}
func (self *Player) SetModerationAccessKey(moderationAccessKey string) any {
	return nil
}
func (self *Player) SetSuperSafeChat(value bool) any {
	return nil
}

func (self *Player) SetUnder13(value bool) any {
	return nil
}
func (self *Player) UnpinStreamingForInstance(instance *Instance, depth int) any {
	return nil
}
func (self *Player) UpdatePlayerBlocked(userId int64, blocked bool) any {
	return nil
}
func (self *Player) GetCanManageAsync() bool {
	return false
}
func (self *Player) GetFriendsInServerAsync() []any {
	return nil
}
func (self *Player) GetFriendsInUniverseAsync() []any {
	return nil
}

func (self *Player) GetFriendsOnline(maxFriends int) []any {
	return nil
}
func (self *Player) GetFriendsOnlineAsync(maxFriends int) []any {
	return nil
}
func (self *Player) GetFriendsWhoPlayedAsync() []any {
	return nil
}

func (self *Player) GetRankInGroup(groupId int64) int {
	return 0
}

func (self *Player) GetRankInGroupAsync(groupId int64) int {
	return 0
}

func (self *Player) GetRoleInGroup(groupId int64) string {
	return ""
}

func (self *Player) GetRoleInGroupAsync(groupId int64) string {
	return ""
}

func (self *Player) IsBestFriendsWith(userId User) bool {
	return false
}

func (self *Player) IsFriendsWith(userId User) bool {
	return false
}
func (self *Player) IsFriendsWithAsync(userId User) bool {
	return false
}

func (self *Player) IsInGroup(groupId int64) bool {
	return false
}
func (self *Player) IsInGroupAsync(groupId int64) bool {
	return false
}

func (self *Player) LoadCharacter() any {
	return nil
}
func (self *Player) LoadCharacterAsync() any {
	return nil
}

func (self *Player) LoadCharacterBlocking() any {
	return nil
}
func (self *Player) LoadCharacterWithAvatarRulesAsync(avatarRules any) any {
	return nil
}

func (self *Player) LoadCharacterWithHumanoidDescription(humanoidDescription *HumanoidDescription, assetTypeVerification EnumAssetTypeVerification) any {
	return nil
}
func (self *Player) LoadCharacterWithHumanoidDescriptionAsync(humanoidDescription *HumanoidDescription, assetTypeVerification EnumAssetTypeVerification) any {
	return nil
}
func (self *Player) PromptSecurityChallengeAsync() bool {
	return false
}
func (self *Player) RequestStreamAroundAsync(position Vector3, timeOut float64) any {
	return nil
}

func (self *Player) WaitForDataReady() bool {
	return false
}
func (self *PlayerEmulatorService) GetEmulatedPolicyInfo() map[string]any {
	return nil
}
func (self *PlayerEmulatorService) RegionCodeWillHaveAutomaticNonCustomPolicies(regionCode string) bool {
	return false
}
func (self *PlayerEmulatorService) SetEmulatedPolicyInfo(emulatedPolicyInfo map[string]any) any {
	return nil
}

func (self *PlayerGui) GetTopbarTransparency() float64 {
	return 0
}

func (self *PlayerGui) SetTopbarTransparency(transparency float64) any {
	return nil
}
func (self *PlayerScripts) ClearComputerCameraMovementModes() any {
	return nil
}
func (self *PlayerScripts) ClearComputerMovementModes() any {
	return nil
}
func (self *PlayerScripts) ClearTouchCameraMovementModes() any {
	return nil
}
func (self *PlayerScripts) ClearTouchMovementModes() any {
	return nil
}
func (self *PlayerScripts) GetRegisteredComputerCameraMovementModes() []any {
	return nil
}
func (self *PlayerScripts) GetRegisteredComputerMovementModes() []any {
	return nil
}
func (self *PlayerScripts) GetRegisteredTouchCameraMovementModes() []any {
	return nil
}
func (self *PlayerScripts) GetRegisteredTouchMovementModes() []any {
	return nil
}
func (self *PlayerScripts) RegisterComputerCameraMovementMode(cameraMovementMode EnumComputerCameraMovementMode) any {
	return nil
}
func (self *PlayerScripts) RegisterComputerMovementMode(movementMode EnumComputerMovementMode) any {
	return nil
}
func (self *PlayerScripts) RegisterTouchCameraMovementMode(cameraMovementMode EnumTouchCameraMovementMode) any {
	return nil
}
func (self *PlayerScripts) RegisterTouchMovementMode(movementMode EnumTouchMovementMode) any {
	return nil
}
func (self *PlayerViewService) GetDeviceCameraCFrame(player *Player) CFrame {
	return CFrame{}
}
func (self *PlayerViewService) GetDeviceCameraCFrameForSelfView() CFrame {
	return CFrame{}
}
func (self *PlayerViewService) OnCameraCFrameReplicationRequest() any {
	return nil
}
func (self *PlayerViewService) UpdateDeviceCFrame(player *Player, cframe CFrame, timestamp int64) any {
	return nil
}
func (self *Players) Chat(message string) any {
	return nil
}
func (self *Players) CreateLocalPlayer() *Player {
	return nil
}
func (self *Players) CreateThumbnailPlayer() *Player {
	return nil
}
func (self *Players) GetPlayerByUserId(userId User) *Player {
	return nil
}
func (self *Players) GetPlayerFromCharacter(character *Model) *Player {
	return nil
}
func (self *Players) GetPlayers() []*Instance {
	return nil
}
func (self *Players) IsAdPlaying() bool {
	return false
}
func (self *Players) ReportAbuse(player *Player, reason string, optionalMessage string) any {
	return nil
}
func (self *Players) ReportAbuseV3(player *Player, jsonTags string) any {
	return nil
}
func (self *Players) ReportAvatarAbuse(targetUserId int64, tags map[string]any) any {
	return nil
}
func (self *Players) ReportChatAbuse(eligibleChatLines []any, targetChatLines []any, tags map[string]any) any {
	return nil
}
func (self *Players) ResetLocalPlayer() any {
	return nil
}
func (self *Players) SetChatStyle(style EnumChatStyle) any {
	return nil
}
func (self *Players) SetLocalPlayerInfo(userId int64, userName string, displayName string, membershipType EnumMembershipType, isUnder13 bool, hasRobloxSubscription bool, ageCheckedStatus EnumAgeCheckStatus) any {
	return nil
}
func (self *Players) TeamChat(message string) any {
	return nil
}
func (self *Players) WhisperChat(message string, player *Instance) any {
	return nil
}

func (self *Players) PlayerFromCharacter(character *Model) *Player {
	return nil
}
func (self *Players) BanAsync(config map[string]any) any {
	return nil
}

func (self *Players) CreateHumanoidModelFromDescription(description *HumanoidDescription, rigType EnumHumanoidRigType, assetTypeVerification EnumAssetTypeVerification) *Model {
	return nil
}
func (self *Players) CreateHumanoidModelFromDescriptionAsync(description *HumanoidDescription, rigType EnumHumanoidRigType, assetTypeVerification EnumAssetTypeVerification) *Model {
	return nil
}

func (self *Players) CreateHumanoidModelFromUserId(userId User) *Model {
	return nil
}
func (self *Players) CreateHumanoidModelFromUserIdAsync(userId User) *Model {
	return nil
}
func (self *Players) GetBanHistoryAsync(userId User) *BanHistoryPages {
	return nil
}

func (self *Players) GetCharacterAppearanceAsync(userId User) *Model {
	return nil
}
func (self *Players) GetCharacterAppearanceInfoAsync(userId User) map[string]any {
	return nil
}
func (self *Players) GetFriendsAsync(userId User) *FriendPages {
	return nil
}

func (self *Players) GetHumanoidDescriptionFromOutfitId(outfitId int64) *HumanoidDescription {
	return nil
}
func (self *Players) GetHumanoidDescriptionFromOutfitIdAsync(outfitId int64) *HumanoidDescription {
	return nil
}

func (self *Players) GetHumanoidDescriptionFromUserId(userId User) *HumanoidDescription {
	return nil
}
func (self *Players) GetHumanoidDescriptionFromUserIdAsync(userId User) *HumanoidDescription {
	return nil
}
func (self *Players) GetNameFromUserIdAsync(userId User) string {
	return ""
}
func (self *Players) GetProfileConfigurationFromUserIdAsync(userId User) map[string]any {
	return nil
}
func (self *Players) GetUserIdFromNameAsync(userName string) int64 {
	return 0
}
func (self *Players) GetUserThumbnailAsync(userId User, thumbnailType EnumThumbnailType, thumbnailSize EnumThumbnailSize) any {
	return nil
}
func (self *Players) UnbanAsync(config map[string]any) any {
	return nil
}
func (self *Plugin) Activate(exclusiveMouse bool) any {
	return nil
}
func (self *Plugin) CreatePluginAction(actionId string, text string, statusTip string, iconName string, allowBinding bool) *PluginAction {
	return nil
}
func (self *Plugin) CreatePluginMenu(id string, title string, icon string) *PluginMenu {
	return nil
}
func (self *Plugin) CreateToolbar(name string) *PluginToolbar {
	return nil
}
func (self *Plugin) Deactivate() any {
	return nil
}
func (self *Plugin) FinishFullLoading(payload any) any {
	return nil
}
func (self *Plugin) GetItem(key string, defaultValue any) any {
	return nil
}
func (self *Plugin) GetJoinMode() EnumJointCreationMode {
	return EnumJointCreationMode{}
}
func (self *Plugin) GetMouse() *PluginMouse {
	return nil
}
func (self *Plugin) GetPluginComponent(name string) any {
	return nil
}
func (self *Plugin) GetPreinitPayload() any {
	return nil
}
func (self *Plugin) GetSelectedRibbonTool() EnumRibbonTool {
	return EnumRibbonTool{}
}
func (self *Plugin) GetSetting(key string) any {
	return nil
}

func (self *Plugin) GetStudioUserId() int64 {
	return 0
}
func (self *Plugin) GetUri() map[string]any {
	return nil
}
func (self *Plugin) Intersect(objects []*Instance) *Instance {
	return nil
}
func (self *Plugin) Invoke(key string, arguments any) any {
	return nil
}
func (self *Plugin) IsActivated() bool {
	return false
}
func (self *Plugin) IsActivatedWithExclusiveMouse() bool {
	return false
}
func (self *Plugin) IsLoadedFromProject() bool {
	return false
}
func (self *Plugin) Negate(objects []*Instance) []*Instance {
	return nil
}
func (self *Plugin) OnInvoke(key string, callback any) *Instance {
	return nil
}
func (self *Plugin) OnInvokeSuspendOverride(key string, callback any) *Instance {
	return nil
}
func (self *Plugin) OnSetItem(key string, callback any) *Instance {
	return nil
}

func (self *Plugin) OpenScript(script *LuaSourceContainer, lineNumber int) any {
	return nil
}
func (self *Plugin) OpenWikiPage(url string) any {
	return nil
}
func (self *Plugin) PauseSound(sound *Instance) any {
	return nil
}
func (self *Plugin) PlaySound(sound *Instance, normalizedTimePosition float64) any {
	return nil
}
func (self *Plugin) ResumeSound(sound *Instance) any {
	return nil
}
func (self *Plugin) SaveSelectedToRoblox() any {
	return nil
}
func (self *Plugin) SelectRibbonTool(tool EnumRibbonTool, position UDim2) any {
	return nil
}
func (self *Plugin) Separate(objects []*Instance) []*Instance {
	return nil
}
func (self *Plugin) SetItem(key string, value any) any {
	return nil
}
func (self *Plugin) SetReady() any {
	return nil
}
func (self *Plugin) SetSetting(key string, value any) any {
	return nil
}
func (self *Plugin) StartDecalDrag(decal *Instance) any {
	return nil
}
func (self *Plugin) StartDrag(dragData map[string]any) any {
	return nil
}
func (self *Plugin) StopAllSounds() any {
	return nil
}
func (self *Plugin) Union(objects []*Instance) *Instance {
	return nil
}

func (self *Plugin) CreateDockWidgetPluginGui(pluginGuiId string, dockWidgetPluginGuiInfo DockWidgetPluginGuiInfo) *DockWidgetPluginGui {
	return nil
}
func (self *Plugin) CreateDockWidgetPluginGuiAsync(pluginGuiId string, dockWidgetPluginGuiInfo DockWidgetPluginGuiInfo) *DockWidgetPluginGui {
	return nil
}
func (self *Plugin) CreateQWidgetPluginGui(pluginGuiId string, pluginGuiOptions map[string]any) *QWidgetPluginGui {
	return nil
}
func (self *Plugin) GetSettingAsync(key string) any {
	return nil
}

func (self *Plugin) ImportFbxAnimation(rigModel *Instance, isR15 bool) *Instance {
	return nil
}
func (self *Plugin) ImportFbxAnimationAsync(rigModel *Instance, isR15 bool) *Instance {
	return nil
}

func (self *Plugin) ImportFbxRig(isR15 bool) *Instance {
	return nil
}
func (self *Plugin) ImportFbxRigAsync(isR15 bool) *Instance {
	return nil
}
func (self *Plugin) PromptForExistingAssetId(assetType string) int64 {
	return 0
}
func (self *Plugin) PromptForExistingAssetIdAsync(assetType string) int64 {
	return 0
}

func (self *Plugin) PromptSaveSelection(suggestedFileName string) bool {
	return false
}
func (self *Plugin) PromptSaveSelectionAsync(suggestedFileName string) bool {
	return false
}
func (self *Plugin) SetSettingAsync(key string, value any) any {
	return nil
}
func (self *PluginConnection) BindToMessage(callbackFunction any) *RBXScriptConnection {
	return nil
}
func (self *PluginConnection) SendMessage(message any) any {
	return nil
}
func (self *PluginConnectionService) CanHaveConnectionType(type_ EnumPluginConnectionTargetType) bool {
	return false
}
func (self *PluginConnectionService) GetPluginConnectionsOfType(type_ EnumPluginConnectionTargetType) []any {
	return nil
}
func (self *PluginDebugService) DebugPluginAsync(pluginId string) any {
	return nil
}
func (self *PluginDebugService) DiscardPluginAsync(pluginId string) any {
	return nil
}
func (self *PluginDebugService) ReloadPluginAsync(pluginId string) any {
	return nil
}
func (self *PluginDebugService) SavePluginAsync(pluginId string, expectedRevision string) any {
	return nil
}
func (self *PluginGui) BindToClose(function any) any {
	return nil
}
func (self *PluginGui) GetRelativeMousePosition() Vector2 {
	return Vector2{}
}
func (self *PluginGui) OverrideStudioAction(studioAction EnumStudioAction) *StudioActionOverride {
	return nil
}
func (self *PluginManagementService) SetAutoUpdate(pluginId int64, state bool) any {
	return nil
}
func (self *PluginManagementService) GetOTAPluginVersion(pluginName string) int64 {
	return 0
}
func (self *PluginManagementService) ListPluginGuisAsync() map[string]any {
	return nil
}

func (self *PluginManager) CreatePlugin() *Instance {
	return nil
}
func (self *PluginManager) ExportPlace(filePath string) any {
	return nil
}
func (self *PluginManager) ExportSelection(filePath string) any {
	return nil
}

func (self *PluginManagerInterface) CreatePlugin() *Instance {
	return nil
}
func (self *PluginManagerInterface) ExportPlace(filePath string) any {
	return nil
}
func (self *PluginManagerInterface) ExportSelection(filePath string) any {
	return nil
}
func (self *PluginMenu) AddAction(action *Instance) any {
	return nil
}
func (self *PluginMenu) AddMenu(menu *Instance) any {
	return nil
}
func (self *PluginMenu) AddNewAction(actionId string, text string, icon string) *Instance {
	return nil
}
func (self *PluginMenu) AddSeparator() any {
	return nil
}
func (self *PluginMenu) Clear() any {
	return nil
}
func (self *PluginMenu) ShowAsync() *Instance {
	return nil
}
func (self *PluginPolicyService) GetPluginPolicy(pluginName string) map[string]any {
	return nil
}
func (self *PluginService) CreatePluginAsync(name string) string {
	return ""
}
func (self *PluginService) DeleteLocalPluginAsync(pluginId string, expectedRevision string) any {
	return nil
}
func (self *PluginService) GetLocalPluginRevisionAsync(pluginId string) string {
	return ""
}
func (self *PluginService) InstallCloudPluginAsync(assetId int64) any {
	return nil
}
func (self *PluginService) ListBuiltInPluginsAsync() []any {
	return nil
}
func (self *PluginService) ListCloudPluginsAsync() []any {
	return nil
}
func (self *PluginService) ListLocalPluginsAsync() []any {
	return nil
}
func (self *PluginService) UninstallCloudPluginAsync(pluginId string) any {
	return nil
}
func (self *PluginToolbar) CreateButton(buttonId string, tooltip string, iconname string, text string) *PluginToolbarButton {
	return nil
}
func (self *PluginToolbar) CreatePopupButton(buttonId string, tooltip string, iconname string, text string) *PluginToolbarButton {
	return nil
}
func (self *PluginToolbarButton) SetActive(active bool) any {
	return nil
}
func (self *PluginToolbarButton) SetDropdownActive(active bool) any {
	return nil
}

func (self *PointsService) GetAwardablePoints() int {
	return 0
}

func (self *PointsService) AwardPoints(userId int64, amount int) any {
	return nil
}

func (self *PointsService) GetGamePointBalance(userId int64) int {
	return 0
}

func (self *PointsService) GetPointBalance(userId int64) int {
	return 0
}
func (self *PolicyService) CanViewBrandProjectAsync(player *Player, brandProjectId string) bool {
	return false
}
func (self *PolicyService) GetPolicyInfoForPlayerAsync(player *Instance) map[string]any {
	return nil
}
func (self *PolicyService) GetPolicyInfoForServerRobloxOnlyAsync() map[string]any {
	return nil
}
func (self *PopLatencyService) GetForcedPop() string {
	return ""
}
func (self *PopLatencyService) GetSnapshot() any {
	return nil
}
func (self *PopLatencyService) IsEnabled() bool {
	return false
}
func (self *PopLatencyService) SetForcedPop(popCode string) any {
	return nil
}
func (self *Pose) AddSubPose(pose *Instance) any {
	return nil
}
func (self *Pose) GetSubPoses() []*Instance {
	return nil
}
func (self *Pose) RemoveSubPose(pose *Instance) any {
	return nil
}
func (self *ProceduralModel) ForceGeneration() bool {
	return false
}
func (self *ProceduralModel) WaitForGenerationAsync() bool {
	return false
}
func (self *ProjectService) CreateFolder(path string) any {
	return nil
}
func (self *ProjectService) Exists(path string) bool {
	return false
}
func (self *ProjectService) GetContentMapMemoryBytes() int64 {
	return 0
}
func (self *ProjectService) GetOrphanPathSubscribers() []any {
	return nil
}
func (self *ProjectService) GetPathSubscribers(path string) []any {
	return nil
}
func (self *ProjectService) GetPaths(folderPath string) []any {
	return nil
}
func (self *ProjectService) Move(fromPath string, toPath string) any {
	return nil
}
func (self *ProjectService) RemovePath(path string) any {
	return nil
}
func (self *ProjectService) RemovePathSubscribers(path string) any {
	return nil
}
func (self *ProjectService) ResolveContent(path string) string {
	return ""
}
func (self *ProjectService) SetContent(path string, value string) any {
	return nil
}
func (self *ProjectService) GetMetaDataAsync(path string) []any {
	return nil
}
func (self *ProximityPrompt) InputHoldBegin() any {
	return nil
}
func (self *ProximityPrompt) InputHoldEnd() any {
	return nil
}
func (self *PublishService) PublishDescendantAssets(instance *Instance) bool {
	return false
}
func (self *PublishService) TagEmoteAnimation(instance *Instance) any {
	return nil
}
func (self *PublishService) CreateAssetAndWaitForAssetId(instances []*Instance, operationId string, creatorType EnumAssetCreatorType, creatorId int64, assetType string, name string, description string, expectedPrice int, additionalParameters map[string]any) int64 {
	return 0
}
func (self *PublishService) CreateAssetOrAssetVersionAndPollAssetWithTelemetryAsync(serializedInstance string, creatorType EnumAssetCreatorType, creatorId int64, assetType string, assetId int64, name string, description string, token string, contentType string, expectedPrice int) map[string]any {
	return nil
}
func (self *PublishService) CreateAssetOrAssetVersionAndPollAssetWithTelemetryAsyncWithAddParam(serializedInstance string, publishInfo map[string]any) map[string]any {
	return nil
}
func (self *PublishService) CreateAssetOrAssetVersionAndPollAssetWithTelemetryAsyncWithAddParamErrorJson(serializedInstance string, publishInfo map[string]any) map[string]any {
	return nil
}
func (self *PublishService) PublishCageMeshAsync(wrap *Instance, cageType EnumCageType) string {
	return ""
}
func (self *PublishService) PublishDescendantAssetsAsync(instance *Instance) bool {
	return false
}
func (self *QueueMessage) GetValue() any {
	return nil
}
func (self *QueueService) GetStandardQueue(name string) *StandardQueue {
	return nil
}
func (self *RTAnimationTracker) Step() any {
	return nil
}
func (self *RbxAnalyticsService) AddGlobalPointsField(key string, value int) any {
	return nil
}
func (self *RbxAnalyticsService) AddGlobalPointsTag(key string, value string) any {
	return nil
}
func (self *RbxAnalyticsService) DEPRECATED_TrackEvent(category string, action string, label string, value int64) any {
	return nil
}
func (self *RbxAnalyticsService) DEPRECATED_TrackEventWithArgs(category string, action string, label string, args map[string]any, value int64) any {
	return nil
}
func (self *RbxAnalyticsService) GetClientId() string {
	return ""
}
func (self *RbxAnalyticsService) GetPlaySessionId() string {
	return ""
}
func (self *RbxAnalyticsService) GetSessionId() string {
	return ""
}
func (self *RbxAnalyticsService) ReleaseRBXEventStream(target string) any {
	return nil
}
func (self *RbxAnalyticsService) RemoveGlobalPointsField(key string) any {
	return nil
}
func (self *RbxAnalyticsService) RemoveGlobalPointsTag(key string) any {
	return nil
}
func (self *RbxAnalyticsService) ReportCounter(counterName string, amount int) any {
	return nil
}
func (self *RbxAnalyticsService) ReportInfluxSeries(seriesName string, points map[string]any, throttlingPercentage int) any {
	return nil
}
func (self *RbxAnalyticsService) ReportStats(category string, value float64) any {
	return nil
}
func (self *RbxAnalyticsService) ReportToDiagByCountryCode(featureName string, measureName string, seconds float64) any {
	return nil
}
func (self *RbxAnalyticsService) SendEventDeferred(target string, eventContext string, eventName string, additionalArgs map[string]any) any {
	return nil
}
func (self *RbxAnalyticsService) SendEventImmediately(target string, eventContext string, eventName string, additionalArgs map[string]any) any {
	return nil
}
func (self *RbxAnalyticsService) SetRBXEvent(target string, eventContext string, eventName string, additionalArgs map[string]any) any {
	return nil
}
func (self *RbxAnalyticsService) SetRBXEventStream(target string, eventContext string, eventName string, additionalArgs map[string]any) any {
	return nil
}
func (self *RbxAnalyticsService) TrackEvent(category string, action string, label string, value int64) any {
	return nil
}
func (self *RbxAnalyticsService) TrackEventWithArgs(category string, action string, label string, args map[string]any, value int64) any {
	return nil
}
func (self *RbxAnalyticsService) UpdateHeartbeatObject(args map[string]any) any {
	return nil
}
func (self *RealtimeMedia) Disconnect() any {
	return nil
}
func (self *RealtimeMedia) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *RealtimeMedia) GetInputPins() []any {
	return nil
}
func (self *RealtimeMedia) GetOutputPins() []any {
	return nil
}
func (self *RealtimeMedia) SendMessage(message string, binary bool) bool {
	return false
}
func (self *RealtimeMedia) ConnectAsync(serverUrl string, connectParams map[string]any) bool {
	return false
}
func (self *RecommendationService) LogActionEvent(actionType EnumRecommendationActionType, itemId string, tracingId string, actionEventDetails map[string]any) any {
	return nil
}
func (self *RecommendationService) LogImpressionEvent(impressionType EnumRecommendationImpressionType, itemId string, tracingId string, impressionEventDetails map[string]any) any {
	return nil
}
func (self *RecommendationService) LogPreferenceEvent(preferenceType EnumRecommendationPreferenceType, targetType EnumRecommendationPreferenceTargetType, targetId string, tracingId string, itemId string) any {
	return nil
}
func (self *RecommendationService) GenerateItemListAsync(generateRecommendationItemListRequest map[string]any) *RecommendationPages {
	return nil
}
func (self *RecommendationService) GetRecommendationItemAsync(itemId string) map[string]any {
	return nil
}
func (self *RecommendationService) RegisterItemAsync(player *Player, registerRecommendationItemsRequest map[string]any) map[string]any {
	return nil
}
func (self *RecommendationService) RemoveItemAsync(itemId string) any {
	return nil
}
func (self *RecommendationService) UpdateItemAsync(updateRecommendationItemRequest map[string]any) any {
	return nil
}
func (self *ReflectionService) GetClass(className string, filter map[string]any) map[string]any {
	return nil
}
func (self *ReflectionService) GetClasses(filter map[string]any) []any {
	return nil
}
func (self *ReflectionService) GetEventsOfClass(className string, filter map[string]any) []any {
	return nil
}
func (self *ReflectionService) GetMethodsOfClass(className string, filter map[string]any) []any {
	return nil
}
func (self *ReflectionService) GetPropertiesOfClass(className string, filter map[string]any) []any {
	return nil
}
func (self *ReflectionService) GetPropertyNames(name string) []any {
	return nil
}
func (self *ReflectionService) GetStyledPropertyNames(name string) []any {
	return nil
}
func (self *RemoteCommandService) ExecuteCommand(code string, args any) *ExecutedRemoteCommand {
	return nil
}
func (self *RemoteCommandService) GetExecutingPlayer() *Player {
	return nil
}
func (self *RemoteCommandService) GetReceivedUpdateSignal() *RBXScriptSignal {
	return nil
}
func (self *RemoteCommandService) GetStoppingSignal() *RBXScriptSignal {
	return nil
}
func (self *RemoteCommandService) SendUpdate(args any) any {
	return nil
}
func (self *RemoteCommandService) ExecuteCommandAsync(code string, args any) any {
	return nil
}
func (self *RemoteEvent) FireAllClients(arguments any) any {
	return nil
}
func (self *RemoteEvent) FireClient(player *Player, arguments any) any {
	return nil
}
func (self *RemoteEvent) FireServer(arguments any) any {
	return nil
}
func (self *RemoteFunction) InvokeClient(player *Player, arguments any) any {
	return nil
}
func (self *RemoteFunction) InvokeServer(arguments any) any {
	return nil
}
func (self *RenderSettings) GetMaxQualityLevel() int {
	return 0
}
func (self *RenderingTest) RenderdocTriggerCapture() any {
	return nil
}
func (self *ReplicatedFirst) IsDefaultLoadingGuiRemoved() bool {
	return false
}
func (self *ReplicatedFirst) IsFinishedReplicating() bool {
	return false
}
func (self *ReplicatedFirst) RemoveDefaultLoadingScreen() any {
	return nil
}
func (self *ReplicatedFirst) SetDefaultLoadingGuiRemoved() any {
	return nil
}
func (self *RequestOrchestratorService) ClearCache(name string) any {
	return nil
}
func (self *RequestOrchestratorService) GetBatchWindowDelayMax(name string) int {
	return 0
}
func (self *RequestOrchestratorService) GetBatchWindowDelayMin(name string) int {
	return 0
}
func (self *RequestOrchestratorService) GetRegisteredOrchestrators() []any {
	return nil
}
func (self *RequestOrchestratorService) GetResponseDelayMax(name string) int {
	return 0
}
func (self *RequestOrchestratorService) GetResponseDelayMin(name string) int {
	return 0
}
func (self *RequestOrchestratorService) SetBatchWindowDelay(name string, minMs int, maxMs int) any {
	return nil
}
func (self *RequestOrchestratorService) SetResponseDelay(name string, minMs int, maxMs int) any {
	return nil
}
func (self *RibbonNotificationService) OnNotificationUpdateFromPlugin(newNotificationId string, seenNotificationId string) any {
	return nil
}
func (self *RocketPropulsion) Abort() any {
	return nil
}
func (self *RocketPropulsion) Fire() any {
	return nil
}
func (self *RomarkService) EndRemoteRomarkTest() any {
	return nil
}
func (self *RotationCurve) GetKeyAtIndex(index int) RotationCurveKey {
	return RotationCurveKey{}
}
func (self *RotationCurve) GetKeyIndicesAtTime(time float64) []any {
	return nil
}
func (self *RotationCurve) GetKeys() []any {
	return nil
}
func (self *RotationCurve) GetValueAtTime(time float64) CoordinateFrame {
	return CoordinateFrame{}
}
func (self *RotationCurve) InsertKey(key RotationCurveKey) []any {
	return nil
}
func (self *RotationCurve) RemoveKeyAtIndex(startingIndex int, count int) int {
	return 0
}
func (self *RotationCurve) SetKeys(keys []any) int {
	return 0
}
func (self *RunService) BindToAnimation(function any, frequency EnumStepFrequency, priority int) *RBXScriptConnection {
	return nil
}
func (self *RunService) BindToAnimationParallel(function any, frequency EnumStepFrequency, priority int) *RBXScriptConnection {
	return nil
}
func (self *RunService) BindToRenderStep(name string, priority int, function any) any {
	return nil
}
func (self *RunService) BindToSimulation(function any, frequency EnumStepFrequency, priority int) *RBXScriptConnection {
	return nil
}
func (self *RunService) BindToSimulationParallel(function any, frequency EnumStepFrequency, priority int) *RBXScriptConnection {
	return nil
}
func (self *RunService) GetControlAndVariantRolloutFlags() any {
	return nil
}
func (self *RunService) GetCoreScriptVersion() string {
	return ""
}
func (self *RunService) GetPhysicsStepId() int64 {
	return 0
}
func (self *RunService) GetPredictionStatus(context *Instance) EnumPredictionStatus {
	return EnumPredictionStatus{}
}
func (self *RunService) GetRobloxArchitecture() string {
	return ""
}
func (self *RunService) GetRobloxClientChannel() string {
	return ""
}
func (self *RunService) GetRobloxClientIxpEnrolledExperiments() string {
	return ""
}
func (self *RunService) GetRobloxGuiFocused() bool {
	return false
}
func (self *RunService) GetRobloxVersion() string {
	return ""
}
func (self *RunService) GetTotalScriptPlusExecutionTime() float64 {
	return 0
}
func (self *RunService) IsClient() bool {
	return false
}
func (self *RunService) IsEdit() bool {
	return false
}
func (self *RunService) IsResimulating() bool {
	return false
}
func (self *RunService) IsRunMode() bool {
	return false
}
func (self *RunService) IsRunning() bool {
	return false
}
func (self *RunService) IsServer() bool {
	return false
}
func (self *RunService) IsStudio() bool {
	return false
}
func (self *RunService) IsTeamCreateViewer() bool {
	return false
}
func (self *RunService) IsTeamTest() bool {
	return false
}
func (self *RunService) Pause() any {
	return nil
}

func (self *RunService) Reset() any {
	return nil
}
func (self *RunService) Run() any {
	return nil
}
func (self *RunService) Set3dRenderingEnabled(enable bool) any {
	return nil
}
func (self *RunService) SetPredictionMode(context *Instance, mode EnumPredictionMode) any {
	return nil
}
func (self *RunService) SetRobloxGuiFocused(focus bool) any {
	return nil
}
func (self *RunService) Stop() any {
	return nil
}
func (self *RunService) UnbindFromRenderStep(name string) any {
	return nil
}
func (self *RunService) GetThrottleFramerateEnabled() bool {
	return false
}
func (self *RunService) SetThrottleFramerateEnabled(enable bool) any {
	return nil
}
func (self *SafetyService) DecodeAvatarMovementProto(avatarMovementProtoString string) map[string]any {
	return nil
}
func (self *SafetyService) ReportBuildUIClose() any {
	return nil
}
func (self *SafetyService) ReportBuildUIOpen() any {
	return nil
}
func (self *SafetyService) ReportCapturesUIClose() any {
	return nil
}
func (self *SafetyService) ReportCapturesUIOpen() any {
	return nil
}
func (self *SafetyService) ReportChatLineReportingClose() any {
	return nil
}
func (self *SafetyService) ReportChatLineReportingOpen() any {
	return nil
}
func (self *SafetyService) ReportChatSuspensionDialogClose() any {
	return nil
}
func (self *SafetyService) ReportChatSuspensionDialogOpen() any {
	return nil
}
func (self *SafetyService) ReportMenuTabClose() any {
	return nil
}
func (self *SafetyService) ReportMenuTabOpen() any {
	return nil
}
func (self *SafetyService) ReportPartyChatWindowClose() any {
	return nil
}
func (self *SafetyService) ReportPartyChatWindowOpen() any {
	return nil
}
func (self *SafetyService) TakeScreenshot(screenshotOptions map[string]any) int64 {
	return 0
}
func (self *SceneAnalysisService) GetAnimationMemoryAsync() map[string]any {
	return nil
}
func (self *SceneAnalysisService) GetAudioMemoryAsync() map[string]any {
	return nil
}
func (self *SceneAnalysisService) GetCollisionGeometryMemoryAsync() map[string]any {
	return nil
}
func (self *SceneAnalysisService) GetInstanceCompositionAsync() map[string]any {
	return nil
}
func (self *SceneAnalysisService) GetScriptMemoryAsync() map[string]any {
	return nil
}
func (self *SceneAnalysisService) GetTriangleCompositionAsync() map[string]any {
	return nil
}
func (self *SceneAnalysisService) GetUnparentedInstancesAsync() map[string]any {
	return nil
}
func (self *SceneSnapshot) GetEnvironment() map[string]any {
	return nil
}
func (self *SceneSnapshot) GetRoots() []*Instance {
	return nil
}
func (self *SceneSnapshot) GetSourceGuid(instance *Instance) string {
	return ""
}
func (self *Script) GetHash() string {
	return ""
}
func (self *ScriptContext) AddCoreScriptLocal(name string, parent *Instance) any {
	return nil
}
func (self *ScriptContext) CompressLuaApp() any {
	return nil
}
func (self *ScriptContext) EnableCoverage(instance *Instance) any {
	return nil
}
func (self *ScriptContext) GetCoverageStats() []any {
	return nil
}
func (self *ScriptContext) GetLuauHeapInstanceReferenceReport(target string) map[string]any {
	return nil
}
func (self *ScriptContext) GetLuauHeapMemoryReport(target string) map[string]any {
	return nil
}
func (self *ScriptContext) ReportLuaRequireCount() any {
	return nil
}
func (self *ScriptContext) SetTimeout(seconds float64) any {
	return nil
}
func (self *ScriptDebugger) AddWatch(expression string) *Instance {
	return nil
}
func (self *ScriptDebugger) GetBreakpoints() []*Instance {
	return nil
}
func (self *ScriptDebugger) GetGlobals(stackFrame int) map[string]any {
	return nil
}
func (self *ScriptDebugger) GetLocals(stackFrame int) map[string]any {
	return nil
}
func (self *ScriptDebugger) GetStack() []any {
	return nil
}
func (self *ScriptDebugger) GetUpvalues(stackFrame int) map[string]any {
	return nil
}
func (self *ScriptDebugger) GetWatchValue(watch *Instance) any {
	return nil
}
func (self *ScriptDebugger) GetWatches() []*Instance {
	return nil
}
func (self *ScriptDebugger) SetBreakpoint(line int, isContextDependentBreakpoint bool) *Instance {
	return nil
}
func (self *ScriptDebugger) SetGlobal(name string, value any, stackFrame int) any {
	return nil
}
func (self *ScriptDebugger) SetLocal(name string, value any, stackFrame int) any {
	return nil
}
func (self *ScriptDebugger) SetUpvalue(name string, value any, stackFrame int) any {
	return nil
}
func (self *ScriptDebuggerService) AddBreakpoint(scriptInstance *LuaSourceContainer, breakpoint map[string]any) map[string]any {
	return nil
}
func (self *ScriptDebuggerService) ClearBreakpoints() any {
	return nil
}
func (self *ScriptDebuggerService) Evaluate(expression string, frameId int) map[string]any {
	return nil
}
func (self *ScriptDebuggerService) GetRootVariables(frameId int) []any {
	return nil
}
func (self *ScriptDebuggerService) GetStackTrace(threadId int, startFrame int) map[string]any {
	return nil
}
func (self *ScriptDebuggerService) GetThreads() []any {
	return nil
}
func (self *ScriptDebuggerService) GetVariables(variablesReference int) []any {
	return nil
}
func (self *ScriptDebuggerService) Pause() any {
	return nil
}
func (self *ScriptDebuggerService) RemoveBreakpoint(scriptInstance *LuaSourceContainer, line int) bool {
	return false
}
func (self *ScriptDebuggerService) SetExceptionBreakMode(breakMode EnumDebugBreakModeType) any {
	return nil
}
func (self *ScriptDiagnosticsService) GetActiveDocumentUri() string {
	return ""
}
func (self *ScriptDiagnosticsService) GetDiagnostics() []any {
	return nil
}
func (self *ScriptDiagnosticsService) OpenDiagnostic(uri string, diagnosticIndex int, tempTab bool) any {
	return nil
}
func (self *ScriptDiagnosticsService) OpenDiagnosticLink(uri string, diagnosticIndex int) any {
	return nil
}
func (self *ScriptDocument) GetInternalUri() string {
	return ""
}
func (self *ScriptDocument) GetLine(lineIndex int) string {
	return ""
}
func (self *ScriptDocument) GetLineCount() int {
	return 0
}
func (self *ScriptDocument) GetReadOnlyReasons() []any {
	return nil
}
func (self *ScriptDocument) GetScript() *LuaSourceContainer {
	return nil
}
func (self *ScriptDocument) GetSelectedText() string {
	return ""
}
func (self *ScriptDocument) GetSelection() any {
	return nil
}
func (self *ScriptDocument) GetSelectionEnd() any {
	return nil
}
func (self *ScriptDocument) GetSelectionStart() any {
	return nil
}
func (self *ScriptDocument) GetText(startLine int, startCharacter int, endLine int, endCharacter int) string {
	return ""
}
func (self *ScriptDocument) GetViewport() any {
	return nil
}
func (self *ScriptDocument) HasSelectedText() bool {
	return false
}
func (self *ScriptDocument) IsCommandBar() bool {
	return false
}
func (self *ScriptDocument) IsReadOnly() bool {
	return false
}
func (self *ScriptDocument) AddReadOnlyReasonsAsync(reasons []any) any {
	return nil
}
func (self *ScriptDocument) CloseAsync() any {
	return nil
}
func (self *ScriptDocument) EditTextAsync(newText string, startLine int, startCharacter int, endLine int, endCharacter int) any {
	return nil
}
func (self *ScriptDocument) ForceSetSelectionAsync(cursorLine int, cursorCharacter int, anchorLine int, anchorCharacter int) any {
	return nil
}
func (self *ScriptDocument) MultiEditTextAsync(edits []any) any {
	return nil
}
func (self *ScriptDocument) RemoveReadOnlyReasonsAsync(reasons []any) any {
	return nil
}
func (self *ScriptDocument) RequestSetSelectionAsync(cursorLine int, cursorCharacter int, anchorLine int, anchorCharacter int) any {
	return nil
}
func (self *ScriptDocument) ReviewableTextEditsAsync(changes []any) any {
	return nil
}
func (self *ScriptEditorService) ClearUriScript(uri string) any {
	return nil
}
func (self *ScriptEditorService) DeregisterAutocompleteCallback(name string) any {
	return nil
}
func (self *ScriptEditorService) DeregisterScriptAnalysisCallback(name string) any {
	return nil
}
func (self *ScriptEditorService) FindScriptDocument(script *LuaSourceContainer) *ScriptDocument {
	return nil
}
func (self *ScriptEditorService) ForceReloadSource(uri string, newsrc string) any {
	return nil
}
func (self *ScriptEditorService) GetActiveScriptDocument() *ScriptDocument {
	return nil
}
func (self *ScriptEditorService) GetEditorSource(script *LuaSourceContainer) string {
	return ""
}
func (self *ScriptEditorService) GetScriptDocuments() []*Instance {
	return nil
}
func (self *ScriptEditorService) IsAutocompleteCallbackRegistered(name string) bool {
	return false
}
func (self *ScriptEditorService) IsScriptAnalysisCallbackRegistered(name string) bool {
	return false
}
func (self *ScriptEditorService) RegisterAutocompleteCallback(name string, priority int, callbackFunction any) any {
	return nil
}
func (self *ScriptEditorService) RegisterScriptAnalysisCallback(name string, priority int, callbackFunction any) any {
	return nil
}
func (self *ScriptEditorService) SetUriScript(uri string, source string) any {
	return nil
}
func (self *ScriptEditorService) StripComments(code string) string {
	return ""
}
func (self *ScriptEditorService) EditSourceAsyncWithRanges(script *LuaSourceContainer, newText string, startLine int, startCharacter int, endLine int, endCharacter int) any {
	return nil
}
func (self *ScriptEditorService) OpenContentMapTextAsync(path string, options map[string]any) any {
	return nil
}
func (self *ScriptEditorService) OpenScriptDocumentAsync(script *LuaSourceContainer, options map[string]any) any {
	return nil
}
func (self *ScriptEditorService) OpenStringValueDocumentAsync(stringValue *StringValue, options map[string]any) any {
	return nil
}
func (self *ScriptEditorService) OpenTemporaryDocumentAsync(scriptId string, initialContent string, options map[string]any) any {
	return nil
}
func (self *ScriptEditorService) OpenTextDocumentAsync(textDocument *TextDocument, options map[string]any) any {
	return nil
}
func (self *ScriptEditorService) UpdateSourceAsync(script *LuaSourceContainer, callback any) any {
	return nil
}
func (self *ScriptProfilerService) ClientRequestData(player *Player) any {
	return nil
}
func (self *ScriptProfilerService) ClientStart(player *Player, frequency int) any {
	return nil
}
func (self *ScriptProfilerService) ClientStop(player *Player) any {
	return nil
}
func (self *ScriptProfilerService) DeserializeJSON(jsonString string) map[string]any {
	return nil
}
func (self *ScriptProfilerService) SaveScriptProfilingData(jsonString string, filename string) string {
	return ""
}
func (self *ScriptProfilerService) ServerRequestData() any {
	return nil
}
func (self *ScriptProfilerService) ServerStart(frequency int) any {
	return nil
}
func (self *ScriptProfilerService) ServerStop() any {
	return nil
}
func (self *ScriptRegistrationService) GetSourceContainerByScriptGuid(guid string) *LuaSourceContainer {
	return nil
}
func (self *ScriptService) ResolveModulePath(relativeTo *Instance, path string) *Instance {
	return nil
}
func (self *ScrollingFrame) ClearInertialScrolling() any {
	return nil
}
func (self *ScrollingFrame) GetSampledInertialVelocity() Vector2 {
	return Vector2{}
}
func (self *ScrollingFrame) GetScrollVelocity() Vector2 {
	return Vector2{}
}
func (self *ScrollingFrame) ResetScrollVelocity() any {
	return nil
}
func (self *ScrollingFrame) ScrollToTop() any {
	return nil
}
func (self *Seat) Sit(humanoid *Instance) any {
	return nil
}
func (self *Selection) Add(instancesToAdd []*Instance) any {
	return nil
}
func (self *Selection) AddFocusCallback(priority int, function any) *RBXScriptConnection {
	return nil
}
func (self *Selection) ClearTerrainSelectionHack() any {
	return nil
}
func (self *Selection) Get() []*Instance {
	return nil
}
func (self *Selection) Remove(instancesToRemove []*Instance) any {
	return nil
}
func (self *Selection) Set(selection []*Instance) any {
	return nil
}
func (self *Selection) SetTerrainSelectionHack(center Vector3, size Vector3) any {
	return nil
}

func (self *SensorBase) Sense() any {
	return nil
}
func (self *SerializationService) DeserializeValue(buffer Buffer, format EnumSerializationFormat) any {
	return nil
}
func (self *SerializationService) SerializeValue(value any, format EnumSerializationFormat) Buffer {
	return Buffer{}
}
func (self *SerializationService) DeserializeInstancesAsync(buffer Buffer) []*Instance {
	return nil
}
func (self *SerializationService) ExportContentToBufferAsync(instances []*Instance, format EnumContentExportFormat, params map[string]any) map[string]any {
	return nil
}
func (self *SerializationService) SerializeInstancesAsync(inputInstances []*Instance) Buffer {
	return Buffer{}
}
func (self *ServiceProvider) FindService(className string) *Instance {
	return nil
}
func (self *ServiceProvider) GetService(className string) *Instance {
	return nil
}

func (self *ServiceProvider) Service(className string) *Instance {
	return nil
}
func (self *ServiceVisibilityService) SetServiceVisibilityPreference(service *Instance, visible bool) any {
	return nil
}
func (self *SessionService) AcquireContextFocus(context string) any {
	return nil
}
func (self *SessionService) GenerateSessionInfoString(includeArbitrarySessions bool, includeTag bool, includeTimestamps bool, includeMetadata bool) string {
	return ""
}
func (self *SessionService) GetBreadcrumbs() []any {
	return nil
}
func (self *SessionService) GetCreatedTimestampUtcMs(sid string) int64 {
	return 0
}
func (self *SessionService) GetHistory() []any {
	return nil
}
func (self *SessionService) GetMetadata(sid string, key string) any {
	return nil
}
func (self *SessionService) GetRootSID() string {
	return ""
}
func (self *SessionService) GetSessionID(structuralId string) string {
	return ""
}
func (self *SessionService) GetSessionTag(sid string) string {
	return ""
}
func (self *SessionService) IsContextFocused(context string) bool {
	return false
}
func (self *SessionService) ReleaseContextFocus(context string) any {
	return nil
}
func (self *SessionService) RemoveMetadata(sid string, key string, context string) any {
	return nil
}
func (self *SessionService) RemoveSession(sid string, context string) any {
	return nil
}
func (self *SessionService) RemoveSessionsWithMetadataKey(key string) any {
	return nil
}
func (self *SessionService) ReplaceSession(sid string, tag string) any {
	return nil
}
func (self *SessionService) SessionExists(sid string) bool {
	return false
}
func (self *SessionService) SetMetadata(sid string, key string, value any, context string) any {
	return nil
}
func (self *SessionService) SetSession(parentSid string, childSid string, tag string, context string) any {
	return nil
}
func (self *SharedTableRegistry) GetSharedTable(name string) SharedTable {
	return SharedTable{}
}
func (self *SharedTableRegistry) SetSharedTable(name string, st SharedTable) any {
	return nil
}
func (self *SkateboardPlatform) ApplySpecificImpulse(impulseWorld Vector3) any {
	return nil
}
func (self *SlimContentProvider) GetContentMemoryData() map[string]any {
	return nil
}
func (self *SlimDebugSettings) GetAvailableTintModes(context EnumSlimViewContext, isRunning bool) []any {
	return nil
}
func (self *SlimDebugSettings) GetTintMode() EnumSlimTintMode {
	return EnumSlimTintMode{}
}
func (self *SlimDebugSettings) SetTintMode(mode EnumSlimTintMode) any {
	return nil
}
func (self *Smoke) FastForward(numFrames int) any {
	return nil
}
func (self *SmoothVoxelsUpgraderService) Cancel() any {
	return nil
}
func (self *SmoothVoxelsUpgraderService) Start() any {
	return nil
}
func (self *SocialService) GetPlayersByPartyId(partyId string) []*Instance {
	return nil
}
func (self *SocialService) HideSelfView() any {
	return nil
}
func (self *SocialService) InvokeGameInvitePromptClosed(player *Instance, recipientIds []any) any {
	return nil
}
func (self *SocialService) InvokeIrisInvite(player *Instance, tag string, irisParticipants []any) any {
	return nil
}
func (self *SocialService) InvokeIrisInvitePromptClosed(player *Instance) any {
	return nil
}
func (self *SocialService) InvokeShareSheetClosed() any {
	return nil
}
func (self *SocialService) PromptGameInvite(player *Instance, experienceInviteOptions *Instance) any {
	return nil
}

func (self *SocialService) PromptPhoneBook(player *Instance, tag string) any {
	return nil
}
func (self *SocialService) PromptRsvpToEventCompleted(eventId string, success bool, rsvpStatus EnumRsvpStatus, previousRsvpStatus EnumRsvpStatus) any {
	return nil
}
func (self *SocialService) RateExperiencePromptCompleted(result EnumExperienceRatingResult) any {
	return nil
}
func (self *SocialService) ShowSelfView(selfViewPosition EnumSelfViewPosition) any {
	return nil
}
func (self *SocialService) SignalFeedbackSubmissionCompleted(feedback string, options map[string]any) any {
	return nil
}
func (self *SocialService) SignalFeedbackSubmissionPermissionDenied() any {
	return nil
}
func (self *SocialService) UpdatePlayerPartyData(partyId string) any {
	return nil
}

func (self *SocialService) CanSendCallInviteAsync(player *Instance) bool {
	return false
}
func (self *SocialService) CanSendGameInviteAsync(player *Instance, recipientId User) bool {
	return false
}
func (self *SocialService) GetEventRsvpStatusAsync(eventId string) EnumRsvpStatus {
	return EnumRsvpStatus{}
}
func (self *SocialService) GetExperienceEventAsync(eventId string) map[string]any {
	return nil
}
func (self *SocialService) GetPartyAsync(partyId string) []any {
	return nil
}
func (self *SocialService) GetUpcomingExperienceEventsAsync() []any {
	return nil
}
func (self *SocialService) PromptFeedbackSubmissionAsync(options map[string]any) any {
	return nil
}

func (self *SocialService) PromptLinkSharing(player *Player, options map[string]any) any {
	return nil
}
func (self *SocialService) PromptLinkSharingAsync(player *Player, options map[string]any) any {
	return nil
}
func (self *SocialService) PromptRateExperienceAsync() EnumExperienceRatingResult {
	return EnumExperienceRatingResult{}
}
func (self *SocialService) PromptRsvpToEventAsync(eventId string) EnumRsvpStatus {
	return EnumRsvpStatus{}
}
func (self *Sound) GetPlaybackState() string {
	return ""
}
func (self *Sound) GetUnderlyingAudioPlayer() *AudioPlayer {
	return nil
}
func (self *Sound) GetWorldCFrame() CoordinateFrame {
	return CoordinateFrame{}
}
func (self *Sound) Pause() any {
	return nil
}
func (self *Sound) Play() any {
	return nil
}
func (self *Sound) Resume() any {
	return nil
}
func (self *Sound) Stop() any {
	return nil
}
func (self *SoundService) BeginRecording() bool {
	return false
}
func (self *SoundService) DebugClearDetachedPlaybacks() any {
	return nil
}
func (self *SoundService) EnableDetachedPlaybackMetadata() any {
	return nil
}
func (self *SoundService) GetAudioApiByDefault() bool {
	return false
}
func (self *SoundService) GetAudioInstances() []any {
	return nil
}
func (self *SoundService) GetDetachedPlaybackData() map[string]any {
	return nil
}
func (self *SoundService) GetInputDevice() any {
	return nil
}
func (self *SoundService) GetInputDevices() any {
	return nil
}
func (self *SoundService) GetListener() any {
	return nil
}
func (self *SoundService) GetListenerWorldCFrame() CoordinateFrame {
	return CoordinateFrame{}
}
func (self *SoundService) GetMixerTime() float64 {
	return 0
}
func (self *SoundService) GetOutputDevice() any {
	return nil
}
func (self *SoundService) GetOutputDevices() any {
	return nil
}
func (self *SoundService) GetPeakLevel() float64 {
	return 0
}
func (self *SoundService) GetSoundMemoryData() map[string]any {
	return nil
}
func (self *SoundService) InsertAsset(assetId string, assetName string, useSelection bool) []*Instance {
	return nil
}
func (self *SoundService) OpenAttenuationCurveEditor(selectedCurveObjects []*Instance) any {
	return nil
}
func (self *SoundService) OpenDirectionalCurveEditor(selectedCurveObjects []*Instance) any {
	return nil
}
func (self *SoundService) PlayLocalSound(sound *Instance) any {
	return nil
}
func (self *SoundService) SetAudioApiByDefault(enabled bool) any {
	return nil
}
func (self *SoundService) SetInputDevice(nameOrInstance any, guidOrPin string) any {
	return nil
}
func (self *SoundService) SetListener(listenerType EnumListenerType, listener any) any {
	return nil
}
func (self *SoundService) SetOutputDevice(name string, guid string) any {
	return nil
}
func (self *SoundService) SetRecordingDevice(deviceIndex int) bool {
	return false
}
func (self *SoundService) SetSoundEnabled(enabled bool) any {
	return nil
}
func (self *SoundService) EndRecording() map[string]any {
	return nil
}
func (self *SoundService) GetRecordingDevices() map[string]any {
	return nil
}
func (self *Sparkles) FastForward(numFrames int) any {
	return nil
}
func (self *StandardQueue) BatchCommitAsync(group string, messageIds []any) any {
	return nil
}
func (self *StandardQueue) PublishAsync(messageValue any, messageKey string) any {
	return nil
}
func (self *StandardQueue) SubscribeAsync(group string, callback any) *RBXScriptConnection {
	return nil
}
func (self *StartPageService) GenerateTempUrlInContentProvider(url string) any {
	return nil
}
func (self *StartPageService) GetDaysSinceFirstUserLogin() int {
	return 0
}
func (self *StartPageService) GetLocalGamesFromRegistry() []any {
	return nil
}
func (self *StartPageService) GetRecentAPIGamesFromRegistry() []any {
	return nil
}
func (self *StartPageService) GetTempUrlInContentProvider(url string) string {
	return ""
}
func (self *StartPageService) IsTutorialBannerClosed() bool {
	return false
}
func (self *StartPageService) IsTutorialPopupClosed() bool {
	return false
}
func (self *StartPageService) OpenLink(link string) any {
	return nil
}
func (self *StartPageService) OpenLocalFile(filePath string) any {
	return nil
}
func (self *StartPageService) OpenPlace(placeId int64, universeId int64, launchTutorial bool, shouldSkipSafetyChecks bool, openAsLocalCopy bool) any {
	return nil
}
func (self *StartPageService) RemoveAPIGameFromRegistry(gameId int64) any {
	return nil
}
func (self *StartPageService) RemoveLocalFileFromRegistry(fileName string) any {
	return nil
}
func (self *StartPageService) SetTutorialBannerClosed(closed bool) any {
	return nil
}
func (self *StartPageService) SetTutorialPopupClosed(closed bool) any {
	return nil
}
func (self *StartPageService) ShouldShowMacOSDeprecationWarning() bool {
	return false
}
func (self *StartPageService) ShouldShowWinOSDeprecationWarning() bool {
	return false
}
func (self *StartPageService) StartTutorial() any {
	return nil
}
func (self *StarterGui) GetCoreGuiEnabled(coreGuiType EnumCoreGuiType) bool {
	return false
}
func (self *StarterGui) RegisterGetCore(parameterName string, getFunction any) any {
	return nil
}
func (self *StarterGui) RegisterSetCore(parameterName string, setFunction any) any {
	return nil
}
func (self *StarterGui) SetCore(parameterName string, value any) any {
	return nil
}
func (self *StarterGui) SetCoreGuiEnabled(coreGuiType EnumCoreGuiType, enabled bool) any {
	return nil
}
func (self *StarterGui) GetCore(parameterName string) any {
	return nil
}
func (self *StarterPlayer) GetLoadCharacterLayeredClothing() EnumLoadCharacterLayeredClothing {
	return EnumLoadCharacterLayeredClothing{}
}
func (self *StarterPlayer) SetLoadCharacterLayeredClothing(mode EnumLoadCharacterLayeredClothing) any {
	return nil
}
func (self *StarterPlayer) ClearDefaults() any {
	return nil
}
func (self *StartupMessageService) ExecuteActionButton() any {
	return nil
}
func (self *StartupMessageService) GetStartupMessage() any {
	return nil
}
func (self *Stats) GetBrowserTrackerId() string {
	return ""
}
func (self *Stats) GetHarmonyQualityLevel() int {
	return 0
}
func (self *Stats) GetMemoryCategoryNames() []any {
	return nil
}
func (self *Stats) GetMemoryUsageMbAllCategories() []any {
	return nil
}
func (self *Stats) GetMemoryUsageMbAllCategoriesFiltered(dmId int, vmClass int) []any {
	return nil
}
func (self *Stats) GetMemoryUsageMbFiltered(dmId int, vmClass int) float64 {
	return 0
}
func (self *Stats) GetMemoryUsageMbForTag(tag EnumDeveloperMemoryTag) float64 {
	return 0
}
func (self *Stats) GetTotalMemoryUsageMb() float64 {
	return 0
}
func (self *Stats) ResetHarmonyMemoryTarget() any {
	return nil
}
func (self *Stats) SetHarmonyMemoryTarget(targetMB int) any {
	return nil
}
func (self *Stats) GetPaginatedMemoryByTexture(queryType EnumTextureQueryType, pageIndex int, pageSize int) map[string]any {
	return nil
}
func (self *StatsItem) GetValue() float64 {
	return 0
}
func (self *StatsItem) GetValueString() string {
	return ""
}
func (self *StopWatchReporter) FinishTask(taskId int) any {
	return nil
}
func (self *StopWatchReporter) SendReport(reportName string) any {
	return nil
}
func (self *StopWatchReporter) StartTask(reportName string, taskName string) int {
	return 0
}
func (self *Studio) GetAvailableThemes() []any {
	return nil
}
func (self *StudioActionOverride) Release() any {
	return nil
}
func (self *StudioAssetService) ConvertToPackageUpload(uploadUrl string, cloneInstances []*Instance, originalInstances []*Instance) any {
	return nil
}
func (self *StudioAssetService) FireOnUGCSubmitCompleted(cancelled bool) any {
	return nil
}
func (self *StudioAssetService) PublishPackage(instance *Instance, publishInfo map[string]any) any {
	return nil
}
func (self *StudioAssetService) ResolveSaveInstanceToRoblox(requestId string, assetId int64, assetName string, errorMessage string) any {
	return nil
}
func (self *StudioAssetService) ShowSaveToRoblox(instances []*Instance, assetType any, hasSubsequent bool) any {
	return nil
}
func (self *StudioAssetService) UpdatePublishedPackage(assetmetadata map[string]any, rootInstance *Instance, isConvert bool, addUndoWaypoint bool) any {
	return nil
}
func (self *StudioAssetService) AutoSetupAvatarAsync(modelId string, progressCallback any, notificationCallback any, options map[string]any) *Instance {
	return nil
}
func (self *StudioAssetService) AutoSetupSerializedAvatarAsync(serializedInstance string, publishInfo map[string]any, telemetryMetadata map[string]any, progressCallback any, notificationCallback any, options map[string]any) *Instance {
	return nil
}
func (self *StudioAssetService) CancelAutoSetupAvatarAsync(jobId string) any {
	return nil
}
func (self *StudioAssetService) DEPRECATED_SerializeInstances(instances []*Instance) string {
	return ""
}
func (self *StudioAssetService) PromptSaveInstanceToRobloxAsync(instance *Instance, assetType any, groupId int64) any {
	return nil
}
func (self *StudioAssetService) RequestAvatarAutosetupAsync(meshId string, textureId string, progressCallback any) *Instance {
	return nil
}
func (self *StudioAssetService) SerializeInstances(instances []*Instance, groupId int64, isPackage bool) string {
	return ""
}
func (self *StudioAssetService) UploadAndInsertAssetForJobAsync(jobId string) *Instance {
	return nil
}
func (self *StudioCallout) SetOnNextClicked(onClick any) any {
	return nil
}
func (self *StudioCameraService) InFocusMode() bool {
	return false
}
func (self *StudioCameraService) InterpolateView(target CFrame) any {
	return nil
}
func (self *StudioCameraService) SetFocusLock(value bool) any {
	return nil
}
func (self *StudioCaptureService) CanCaptureScreenshot() bool {
	return false
}
func (self *StudioCaptureService) CapturePluginGui(pluginGui *PluginGui) *StudioScreenshotCapture {
	return nil
}
func (self *StudioCaptureService) CaptureScreenshot(screenshotOptions map[string]any) *StudioScreenshotCapture {
	return nil
}
func (self *StudioCaptureService) CapturePluginGuiByPluginGuiIdAsync(pluginGuiId string) *StudioScreenshotCapture {
	return nil
}
func (self *StudioCaptureService) RequestScreenshotPermissionAsync() bool {
	return false
}
func (self *StudioDeviceEmulatorService) EmulatePCDeviceWithResolution(deviceId string, resolution Vector2) bool {
	return false
}
func (self *StudioDeviceEmulatorService) GetCurrentDeviceId() string {
	return ""
}
func (self *StudioDeviceEmulatorService) GetCurrentOrientation() EnumScreenOrientation {
	return EnumScreenOrientation{}
}
func (self *StudioDeviceEmulatorService) HasDeviceWithId(deviceId string) bool {
	return false
}
func (self *StudioDeviceEmulatorService) SetCurrentDeviceId(deviceId string) any {
	return nil
}
func (self *StudioDeviceEmulatorService) SetCurrentOrientation(orientation EnumScreenOrientation) any {
	return nil
}
func (self *StudioDeviceSimulatorService) CreateDeviceAsync(config map[string]any) string {
	return ""
}
func (self *StudioDeviceSimulatorService) GetDeviceAsync() string {
	return ""
}
func (self *StudioDeviceSimulatorService) GetDeviceInfoAsync(deviceId string) map[string]any {
	return nil
}
func (self *StudioDeviceSimulatorService) GetDeviceListAsync() []any {
	return nil
}
func (self *StudioDeviceSimulatorService) GetOrientationAsync() EnumScreenOrientation {
	return EnumScreenOrientation{}
}
func (self *StudioDeviceSimulatorService) GetPixelDensityAsync() float64 {
	return 0
}
func (self *StudioDeviceSimulatorService) GetResolutionAsync() Vector2 {
	return Vector2{}
}
func (self *StudioDeviceSimulatorService) GetScalingModeAsync() EnumDeviceSimulatorScalingMode {
	return EnumDeviceSimulatorScalingMode{}
}
func (self *StudioDeviceSimulatorService) GetSimulatorStateAsync(simulatorName string) map[string]any {
	return nil
}
func (self *StudioDeviceSimulatorService) RemoveDeviceAsync(deviceId string) any {
	return nil
}
func (self *StudioDeviceSimulatorService) SetDeviceAsync(deviceId string) any {
	return nil
}
func (self *StudioDeviceSimulatorService) SetOrientationAsync(orientation EnumScreenOrientation) any {
	return nil
}
func (self *StudioDeviceSimulatorService) SetPixelDensityAsync(density float64) any {
	return nil
}
func (self *StudioDeviceSimulatorService) SetResolutionAsync(width int, height int) any {
	return nil
}
func (self *StudioDeviceSimulatorService) SetScalingModeAsync(mode EnumDeviceSimulatorScalingMode) any {
	return nil
}
func (self *StudioDeviceSimulatorService) SetSimulatorControlAsync(simulatorName string, controlId string, value any) any {
	return nil
}
func (self *StudioDeviceSimulatorService) StopSimulationAsync() any {
	return nil
}
func (self *StudioDeviceSimulatorService) UpdateDeviceAsync(deviceId string, config map[string]any) any {
	return nil
}
func (self *StudioPublishService) ClearUploadNames() any {
	return nil
}
func (self *StudioPublishService) CloseAfterPublish(closeMode EnumStudioCloseMode) any {
	return nil
}
func (self *StudioPublishService) PublishAs(universeId int64, placeId int64, groupId int64, isPublish bool, publishParameters any, willRetryOnConflict bool, allowOpeningNewPlace bool) any {
	return nil
}
func (self *StudioPublishService) PublishThenTurnOnTeamCreate() any {
	return nil
}
func (self *StudioPublishService) RefreshDocumentDisplayName() any {
	return nil
}
func (self *StudioPublishService) RegisterPublishHold(priority int, callback any) *RBXScriptConnection {
	return nil
}
func (self *StudioPublishService) SaveOrPublishPlaceToRobloxIsCanceled() any {
	return nil
}
func (self *StudioPublishService) SetTeamCreateOnPublishInfo(shouldTurnOnTcOnPublish bool, newPlaceName string) any {
	return nil
}
func (self *StudioPublishService) SetUniverseDisplayName(newName string) any {
	return nil
}
func (self *StudioPublishService) SetUploadNames(placeName string, universeName string) any {
	return nil
}
func (self *StudioPublishService) ShowSaveOrPublishPlaceToRoblox(showGameSelect bool, isPublish bool, closeMode EnumStudioCloseMode) any {
	return nil
}
func (self *StudioScreenshotCapture) GetBuffer() Buffer {
	return Buffer{}
}
func (self *StudioScreenshotCapture) GetErrors() []any {
	return nil
}
func (self *StudioScreenshotCapture) ScaleAsync(strategy EnumResamplerMode, newSize Vector2) *StudioScreenshotCapture {
	return nil
}
func (self *StudioSdkService) GetSdk() *Instance {
	return nil
}
func (self *StudioSdkService) SetSdk(sdk *Instance) any {
	return nil
}
func (self *StudioService) AnimationIdSelected(id int64) any {
	return nil
}
func (self *StudioService) CopyToClipboard(stringToCopy string) any {
	return nil
}
func (self *StudioService) GetBadgeConfigureUrl(badgeId int64) string {
	return ""
}
func (self *StudioService) GetBadgeUploadUrl() string {
	return ""
}
func (self *StudioService) GetClassIcon(className string) map[string]any {
	return nil
}
func (self *StudioService) GetResourceByCategory(category string) map[string]any {
	return nil
}
func (self *StudioService) GetStartupAssetId() string {
	return ""
}
func (self *StudioService) GetStartupPluginId() string {
	return ""
}
func (self *StudioService) GetTermsOfUseUrl() string {
	return ""
}
func (self *StudioService) GetUserId() int64 {
	return 0
}
func (self *StudioService) GizmoRaycast(origin Vector3, direction Vector3, raycastParams RaycastParams) RaycastResult {
	return RaycastResult{}
}
func (self *StudioService) HasInternalPermission() bool {
	return false
}
func (self *StudioService) IsPluginInstalled(assetId int64) bool {
	return false
}
func (self *StudioService) IsPluginUpToDate(assetId int64, currentAssetVersion int64) bool {
	return false
}
func (self *StudioService) OpenInBrowser_DONOTUSE(url string) any {
	return nil
}
func (self *StudioService) SetPluginEnabled(assetId int64, state bool) any {
	return nil
}
func (self *StudioService) ShowPublishToRoblox() any {
	return nil
}
func (self *StudioService) UninstallPlugin(assetId int64) any {
	return nil
}
func (self *StudioService) UpdatePluginManagement() any {
	return nil
}
func (self *StudioService) PromptAccessDirectoryAsync(reason string, mountDir string, options map[string]any) string {
	return ""
}
func (self *StudioService) PromptAccessFilesAsync(reason string, mountDir string, options map[string]any) []any {
	return nil
}

func (self *StudioService) PromptImportFile(fileTypeFilter []any) *Instance {
	return nil
}
func (self *StudioService) PromptImportFileAsync(fileTypeFilter []any) *Instance {
	return nil
}

func (self *StudioService) PromptImportFiles(fileTypeFilter []any) []*Instance {
	return nil
}
func (self *StudioService) PromptImportFilesAsync(fileTypeFilter []any) []*Instance {
	return nil
}
func (self *StudioService) TryInstallPlugin(assetId int64, assetVersionId int64) any {
	return nil
}
func (self *StudioTestService) AddPlayers(numPlayers int) any {
	return nil
}
func (self *StudioTestService) CanLeaveTest() bool {
	return false
}
func (self *StudioTestService) EndTest(value any) any {
	return nil
}
func (self *StudioTestService) GetTestArgs() any {
	return nil
}
func (self *StudioTestService) LeaveTest() any {
	return nil
}
func (self *StudioTestService) ExecuteMultiplayerTestAsync(numPlayers int, args any) any {
	return nil
}
func (self *StudioTestService) ExecutePlayModeAsync(args any) any {
	return nil
}
func (self *StudioTestService) ExecuteRunModeAsync(args any) any {
	return nil
}
func (self *StudioTheme) GetColor(styleguideitem EnumStudioStyleGuideColor, modifier EnumStudioStyleGuideModifier) Color3 {
	return Color3{}
}
func (self *StudioWidget) Resize(width int, height int) any {
	return nil
}
func (self *StudioWidget) SetFixedSize(width int, height int) any {
	return nil
}
func (self *StudioWidget) SetMinSize(width int, height int) any {
	return nil
}
func (self *StudioWidgetsService) ApplyFillInBox(target *StudioWidget) any {
	return nil
}
func (self *StudioWidgetsService) ApplyHighlight(target *StudioWidget, rowName string) any {
	return nil
}
func (self *StudioWidgetsService) ApplyShadows() any {
	return nil
}
func (self *StudioWidgetsService) ApplySpotlight(target *StudioWidget, rowName string) any {
	return nil
}
func (self *StudioWidgetsService) GetWidgetFromLabel(label string) *StudioWidget {
	return nil
}
func (self *StudioWidgetsService) GetWidgetFromPluginGui(gui *PluginGui) *StudioWidget {
	return nil
}
func (self *StudioWidgetsService) HideSpotlight() any {
	return nil
}
func (self *StyleBase) GetStyleRules() []*Instance {
	return nil
}
func (self *StyleBase) InsertStyleRule(rule *StyleRule, priority int) any {
	return nil
}
func (self *StyleBase) SetStyleRules(rules []*Instance) any {
	return nil
}
func (self *StyleQuery) GetCondition(name string) any {
	return nil
}
func (self *StyleQuery) GetConditions() map[string]any {
	return nil
}
func (self *StyleQuery) SetCondition(name string, value any) any {
	return nil
}
func (self *StyleQuery) SetConditions(conditions map[string]any) any {
	return nil
}
func (self *StyleRule) GetDefaultPropertyTransition() any {
	return nil
}
func (self *StyleRule) GetProperties() map[string]any {
	return nil
}
func (self *StyleRule) GetPropertiesResolved() map[string]any {
	return nil
}
func (self *StyleRule) GetProperty(name string) any {
	return nil
}
func (self *StyleRule) GetPropertyResolved(name string) any {
	return nil
}
func (self *StyleRule) GetPropertyTransitions() map[string]any {
	return nil
}
func (self *StyleRule) SetDefaultPropertyTransition(transitionParams any) any {
	return nil
}
func (self *StyleRule) SetProperties(styleProperties map[string]any) any {
	return nil
}
func (self *StyleRule) SetProperty(name string, value any) any {
	return nil
}
func (self *StyleRule) SetPropertyTransition(property string, transitionParams any) any {
	return nil
}
func (self *StyleRule) SetPropertyTransitions(properties map[string]any) any {
	return nil
}
func (self *StyleSheet) GetDerives() []*Instance {
	return nil
}
func (self *StyleSheet) SetDerives(derives []*Instance) any {
	return nil
}
func (self *StylingService) GetAppliedStyles(instance *Instance) []any {
	return nil
}
func (self *StylingService) GetStyleInfo(style *StyleRule) map[string]any {
	return nil
}
func (self *StylingService) GetStyleSheetDerivesChain(styleSheet *StyleSheet) []*Instance {
	return nil
}
func (self *StylingService) GetStyleSheetInfo(styleSheet *StyleSheet) map[string]any {
	return nil
}
func (self *StylingService) UpdateUnitTestOnly() any {
	return nil
}
func (self *SystemThemeService) GetSystemTheme() EnumSystemThemeValue {
	return EnumSystemThemeValue{}
}
func (self *SystemThemeService) IsSystemThemeAvailable() bool {
	return false
}
func (self *SystemThemeService) SetAppIcon(iconName string) any {
	return nil
}
func (self *SystemThemeService) SetClassicThemeActive(active bool) any {
	return nil
}
func (self *SystemThemeService) SetTheme(theme EnumSystemThemeValue) any {
	return nil
}
func (self *SystemThemeService) GetSystemThemeAsync() EnumSystemThemeValue {
	return EnumSystemThemeValue{}
}
func (self *Team) GetPlayers() []*Instance {
	return nil
}
func (self *TeamCreateService) CloseGameIfUserDoesntHavePerms() any {
	return nil
}
func (self *Teams) GetTeams() []*Instance {
	return nil
}

func (self *Teams) RebalanceTeams() any {
	return nil
}
func (self *TelemetryService) LogCounter(config map[string]any, data map[string]any, value float64) any {
	return nil
}
func (self *TelemetryService) LogDurationEvent(key string) any {
	return nil
}
func (self *TelemetryService) LogDurationEventWithTimestamp(key string, timestamp int64) any {
	return nil
}
func (self *TelemetryService) LogEvent(config map[string]any, data map[string]any) any {
	return nil
}
func (self *TelemetryService) LogStat(config map[string]any, data map[string]any, value float64) any {
	return nil
}
func (self *TeleportOptions) GetTeleportData() any {
	return nil
}
func (self *TeleportOptions) SetTeleportData(teleportData any) any {
	return nil
}
func (self *TeleportService) Block() any {
	return nil
}
func (self *TeleportService) GetArrivingTeleportGui() *Instance {
	return nil
}
func (self *TeleportService) GetLocalPlayerTeleportData() any {
	return nil
}
func (self *TeleportService) GetTeleportSetting(setting string) any {
	return nil
}
func (self *TeleportService) GetThirdPartyTeleportInfo(goForth bool) any {
	return nil
}
func (self *TeleportService) PromptExperienceDetailsCompleted(resultEnum EnumPromptExperienceDetailsResult, errorMessage string) any {
	return nil
}
func (self *TeleportService) SetTeleportGui(gui *Instance) any {
	return nil
}
func (self *TeleportService) SetTeleportSetting(setting string, value any) any {
	return nil
}
func (self *TeleportService) Teleport(placeId int64, player *Instance, teleportData any, customLoadingScreen *Instance) any {
	return nil
}
func (self *TeleportService) TeleportCancel() any {
	return nil
}
func (self *TeleportService) TeleportReconnect() any {
	return nil
}
func (self *TeleportService) TeleportSwitchServer(gameIdsToExclude []any) any {
	return nil
}

func (self *TeleportService) TeleportToPlaceInstance(placeId int64, instanceId string, player *Instance, spawnName string, teleportData any, customLoadingScreen *Instance) any {
	return nil
}

func (self *TeleportService) TeleportToPrivateServer(placeId int64, reservedServerAccessCode string, players []*Instance, spawnName string, teleportData any, customLoadingScreen *Instance) any {
	return nil
}

func (self *TeleportService) TeleportToSpawnByName(placeId int64, spawnName string, player *Instance, teleportData any, customLoadingScreen *Instance) any {
	return nil
}
func (self *TeleportService) TeleportTrustedBackForth(goForth bool) any {
	return nil
}
func (self *TeleportService) TeleportTrustedBackHistory(placeId int64) any {
	return nil
}
func (self *TeleportService) TeleportedPlacesBackHistory() []any {
	return nil
}
func (self *TeleportService) TeleportedUniversesBackHistory() []any {
	return nil
}
func (self *TeleportService) GetPlayerPlaceInstanceAsync(userId User) any {
	return nil
}
func (self *TeleportService) PromptExperienceDetailsAsync(player *Player, universeId int64) EnumPromptExperienceDetailsResult {
	return EnumPromptExperienceDetailsResult{}
}

func (self *TeleportService) ReserveServer(placeId int64) any {
	return nil
}

func (self *TeleportService) ReserveServerAsync(placeId int64) any {
	return nil
}
func (self *TeleportService) TeleportAsync(placeId int64, players []*Instance, teleportOptions *Instance) *Instance {
	return nil
}

func (self *TeleportService) TeleportPartyAsync(placeId int64, players []*Instance, teleportData any, customLoadingScreen *Instance) string {
	return ""
}
func (self *TeleportService) UnblockAsync() any {
	return nil
}
func (self *Terrain) AnnounceExpandedTerrainRestart(disconnectAt float64) any {
	return nil
}

func (self *Terrain) AutowedgeCell(x int, y int, z int) bool {
	return false
}

func (self *Terrain) AutowedgeCells(region Region3int16) any {
	return nil
}
func (self *Terrain) CanSmoothVoxelsBeUpgraded() bool {
	return false
}
func (self *Terrain) CancelExpandedTerrainRestart() any {
	return nil
}
func (self *Terrain) CellCenterToWorld(x int, y int, z int) Vector3 {
	return Vector3{}
}
func (self *Terrain) CellCornerToWorld(x int, y int, z int) Vector3 {
	return Vector3{}
}
func (self *Terrain) Clear() any {
	return nil
}
func (self *Terrain) ClearVoxelsAsync_beta(region Region3, channelIds []any) any {
	return nil
}

func (self *Terrain) ConvertToSmooth() any {
	return nil
}
func (self *Terrain) CopyRegion(region Region3int16) *TerrainRegion {
	return nil
}
func (self *Terrain) CountCells() int {
	return 0
}
func (self *Terrain) CreateVoxelBuffer_beta() *VoxelBuffer {
	return nil
}
func (self *Terrain) FillBall(center Vector3, radius float64, material EnumMaterial) any {
	return nil
}
func (self *Terrain) FillBallSlot(center Vector3, radius float64, solidMaterialIndex int) any {
	return nil
}
func (self *Terrain) FillBlock(cframe CFrame, size Vector3, material EnumMaterial) any {
	return nil
}
func (self *Terrain) FillBlockSlot(cframe CFrame, size Vector3, solidMaterialIndex int) any {
	return nil
}
func (self *Terrain) FillCylinder(cframe CFrame, height float64, radius float64, material EnumMaterial) any {
	return nil
}
func (self *Terrain) FillCylinderSlot(cframe CFrame, height float64, radius float64, solidMaterialIndex int) any {
	return nil
}
func (self *Terrain) FillRegion(region Region3, resolution float64, material EnumMaterial) any {
	return nil
}
func (self *Terrain) FillRegionSlot(region Region3, resolution float64, solidMaterialIndex int) any {
	return nil
}
func (self *Terrain) FillWedge(cframe CFrame, size Vector3, material EnumMaterial) any {
	return nil
}
func (self *Terrain) FillWedgeSlot(cframe CFrame, size Vector3, solidMaterialIndex int) any {
	return nil
}
func (self *Terrain) GenerateWaterFlowMap(generateFoam bool) any {
	return nil
}

func (self *Terrain) GetCell(x int, y int, z int) any {
	return nil
}
func (self *Terrain) GetMaterialColor(material EnumMaterial) Color3 {
	return Color3{}
}
func (self *Terrain) GetMaterialSlot(slotIndex int) any {
	return nil
}
func (self *Terrain) GetTerrainWireframe(cframe CFrame, size Vector3) []any {
	return nil
}

func (self *Terrain) GetWaterCell(x int, y int, z int) any {
	return nil
}
func (self *Terrain) IsMaterialSlotInvalid(slotIndex int) bool {
	return false
}
func (self *Terrain) IterateVoxelsAsync_beta(region Region3, resolution int, channelIds []any) *TerrainIterateOperation {
	return nil
}
func (self *Terrain) ModifyVoxelsAsync_beta(region Region3, resolution int, channelIds []any) *TerrainModifyOperation {
	return nil
}
func (self *Terrain) PasteRegion(region *TerrainRegion, corner Vector3int16, pasteEmptyCells bool) any {
	return nil
}
func (self *Terrain) ReadVoxelChannels(region Region3, resolution float64, channelIds []any) map[string]any {
	return nil
}
func (self *Terrain) ReadVoxels(region Region3, resolution float64) any {
	return nil
}
func (self *Terrain) ReadVoxelsAsync_beta(region Region3, resolution int, channelIds []any) *TerrainReadOperation {
	return nil
}
func (self *Terrain) ReplaceMaterial(region Region3, resolution float64, sourceMaterial EnumMaterial, targetMaterial EnumMaterial) any {
	return nil
}
func (self *Terrain) ReplaceMaterialInTransform(cframe CFrame, size Vector3, sourceMaterial EnumMaterial, targetMaterial EnumMaterial) any {
	return nil
}
func (self *Terrain) ReplaceMaterialInTransformSubregion(cframe CFrame, size Vector3, sourceMaterial EnumMaterial, targetMaterial EnumMaterial, targetRegion Region3int16) any {
	return nil
}
func (self *Terrain) ReplaceMaterialInTransformSubregionSlot(cframe CFrame, size Vector3, sourceMaterialIndex int, targetMaterialIndex int, targetRegion Region3int16) any {
	return nil
}
func (self *Terrain) ResetMaterialSlot(slotIndex int) any {
	return nil
}
func (self *Terrain) ResetWaterFlowMap() any {
	return nil
}

func (self *Terrain) SetCell(x int, y int, z int, material EnumCellMaterial, block EnumCellBlock, orientation EnumCellOrientation) any {
	return nil
}

func (self *Terrain) SetCells(region Region3int16, material EnumCellMaterial, block EnumCellBlock, orientation EnumCellOrientation) any {
	return nil
}
func (self *Terrain) SetMaterialColor(material EnumMaterial, value Color3) any {
	return nil
}
func (self *Terrain) SetMaterialInTransform(cframe CFrame, size Vector3, targetMaterial EnumMaterial) any {
	return nil
}
func (self *Terrain) SetMaterialInTransformSubregion(cframe CFrame, size Vector3, targetMaterial EnumMaterial, targetRegion Region3int16) any {
	return nil
}
func (self *Terrain) SetMaterialInTransformSubregionSlot(cframe CFrame, size Vector3, targetMaterialIndex int, targetRegion Region3int16) any {
	return nil
}
func (self *Terrain) SetMaterialSlot(slotIndex int, baseMaterial EnumMaterial, materialVariant string, color Color3) any {
	return nil
}

func (self *Terrain) SetWaterCell(x int, y int, z int, force EnumWaterForce, direction EnumWaterDirection) any {
	return nil
}
func (self *Terrain) SmoothRegion(region Region3, resolution float64, strength float64) any {
	return nil
}
func (self *Terrain) SmoothRegionMaterialSlots(region Region3, resolution float64, strength float64) any {
	return nil
}
func (self *Terrain) WorldToCell(position Vector3) Vector3 {
	return Vector3{}
}
func (self *Terrain) WorldToCellPreferEmpty(position Vector3) Vector3 {
	return Vector3{}
}
func (self *Terrain) WorldToCellPreferSolid(position Vector3) Vector3 {
	return Vector3{}
}
func (self *Terrain) WriteVoxelChannels(region Region3, resolution float64, channels map[string]any) any {
	return nil
}
func (self *Terrain) WriteVoxels(region Region3, resolution float64, materials []any, occupancy []any) any {
	return nil
}
func (self *Terrain) WriteVoxelsAsync_beta(region Region3, resolution int, channelIds []any) *TerrainWriteOperation {
	return nil
}
func (self *Terrain) DrawBufferAsync(cframe CFrame, scale float64, resolution int, source *VoxelBuffer, mergeConfig map[string]any) any {
	return nil
}
func (self *Terrain) ReadBufferAsync(region Region3, resolution int) *VoxelBuffer {
	return nil
}
func (self *TerrainIterateOperation) CommitBlock(block map[string]any) *RBXScriptSignal {
	return nil
}
func (self *TerrainModifyOperation) CommitBlock(block map[string]any) *RBXScriptSignal {
	return nil
}
func (self *TerrainRegion) ApplyTransform(rotation CFrame, size Vector3) any {
	return nil
}
func (self *TerrainRegion) ApplyTransformSubregion(rotation CFrame, size Vector3, region Region3int16) *TerrainRegion {
	return nil
}

func (self *TerrainRegion) ConvertToSmooth() any {
	return nil
}
func (self *TerrainRegion) GetRegionWireframe() []any {
	return nil
}
func (self *TerrainWriteOperation) CommitBlock(block map[string]any) *RBXScriptSignal {
	return nil
}
func (self *TerrainWriteOperation) GetBlock() map[string]any {
	return nil
}
func (self *TestCase) Assert(condition bool, message string, source *Instance, line int) any {
	return nil
}
func (self *TestCase) AssertLegacy(condition bool, message string, source *Instance, line int) any {
	return nil
}
func (self *TestCase) Check(actualValue any, expectedValue any, message string) any {
	return nil
}
func (self *TestCase) EndTest(message string, source *Instance, line int) any {
	return nil
}
func (self *TestCase) GetTestTags() []any {
	return nil
}
func (self *TestCase) Message(text string, source *Instance, line int) any {
	return nil
}
func (self *TestCase) Require(actualValue any, expectedValue any, message string) any {
	return nil
}
func (self *TestCase) RequireLegacy(condition bool, message string, source *Instance, line int) any {
	return nil
}
func (self *TestCoordinatorService) Participant(id string) *ParticipantHandle {
	return nil
}
func (self *TestCoordinatorService) Signal(topic string, payload map[string]any) any {
	return nil
}
func (self *TestCoordinatorService) AwaitAllAsync(pendingIds []any) []any {
	return nil
}
func (self *TestCoordinatorService) AwaitAnyAsync(pendingIds []any) map[string]any {
	return nil
}
func (self *TestCoordinatorService) AwaitSignalAsync(topic string) map[string]any {
	return nil
}
func (self *TestCoordinatorService) BarrierAsync(name string, participantIds []any) any {
	return nil
}
func (self *TestDiscovery) DeclareTest(test map[string]any) string {
	return ""
}
func (self *TestDiscovery) IsOpen() bool {
	return false
}
func (self *TestDiscovery) ReportError(source *Instance, message string) string {
	return ""
}
func (self *TestExecutionContext) Skip(reason string) any {
	return nil
}
func (self *TestFailure) GetActual() any {
	return nil
}
func (self *TestFailure) GetExpected() any {
	return nil
}
func (self *TestFailure) GetSource() *Instance {
	return nil
}
func (self *TestResult) GetFailures() []any {
	return nil
}
func (self *TestResult) GetTestTags() []any {
	return nil
}
func (self *TestRunRequest) GetTests() []any {
	return nil
}
func (self *TestRunRequest) ReportResult(testId string, result map[string]any) any {
	return nil
}
func (self *TestRunRequest) ReportStarted(testId string) any {
	return nil
}
func (self *TestRunResult) GetTests() []any {
	return nil
}
func (self *TestService) Check(condition bool, description string, source *Instance, line int) any {
	return nil
}
func (self *TestService) Checkpoint(text string, source *Instance, line int) any {
	return nil
}
func (self *TestService) ConvertSlimAcrToObj(acrFullFilePath string, objFileName string) string {
	return ""
}
func (self *TestService) CreateAndSavePropertySet(source *Instance) string {
	return ""
}
func (self *TestService) CreateExtraAssetsFileFromPropertySet(psetFileName string) string {
	return ""
}
func (self *TestService) Done() any {
	return nil
}
func (self *TestService) Error(description string, source *Instance, line int) any {
	return nil
}
func (self *TestService) Fail(description string, source *Instance, line int) any {
	return nil
}
func (self *TestService) FetchExtraAssets(extraAssetsFileName string) string {
	return ""
}
func (self *TestService) GetTestControlSchema(providerName string) map[string]any {
	return nil
}
func (self *TestService) GetTestControls(providerName string) map[string]any {
	return nil
}
func (self *TestService) ListTests() []any {
	return nil
}
func (self *TestService) Message(text string, source *Instance, line int) any {
	return nil
}
func (self *TestService) RegisterRunner(name string, runner map[string]any) any {
	return nil
}
func (self *TestService) RegisterSuite(suiteName string, options map[string]any) *TestSuite {
	return nil
}
func (self *TestService) RegisterTest(testName string, callback any, options map[string]any) *TestCase {
	return nil
}

func (self *TestService) RegisterTestLegacy(testOptions map[string]any) *TestCase {
	return nil
}
func (self *TestService) Require(condition bool, description string, source *Instance, line int) any {
	return nil
}
func (self *TestService) ResetTestControl(providerName string, controlName string) any {
	return nil
}
func (self *TestService) ResetTestRegistry() any {
	return nil
}
func (self *TestService) ScopeTime() map[string]any {
	return nil
}
func (self *TestService) SetTestControl(providerName string, controlName string, value any) any {
	return nil
}
func (self *TestService) SignalProfilingCapture(target string, options map[string]any) any {
	return nil
}
func (self *TestService) SignalProfilingStart(target string, options map[string]any) any {
	return nil
}
func (self *TestService) SignalProfilingStop(target string) any {
	return nil
}
func (self *TestService) StartTestSession() any {
	return nil
}
func (self *TestService) StopTestSession() any {
	return nil
}
func (self *TestService) TakeSnapshot(snapshotname string, source *Instance) any {
	return nil
}
func (self *TestService) TranscodePropertySet(extraAssetsFileName string, psetFileName string) string {
	return ""
}
func (self *TestService) Warn(condition bool, description string, source *Instance, line int) any {
	return nil
}
func (self *TestService) GetTestSessionProviderStats(providerName string) map[string]any {
	return nil
}
func (self *TestService) IsFeatureEnabled(name string) bool {
	return false
}
func (self *TestService) CaptureScreenshotAsync(artifactName string, options map[string]any) any {
	return nil
}
func (self *TestService) FetchTestControlsAsync(category string) any {
	return nil
}
func (self *TestService) RequestValidationAsync(module string, artifactName string, options any) any {
	return nil
}

func (self *TestService) Run() any {
	return nil
}
func (self *TestService) RunAsync() any {
	return nil
}
func (self *TestService) RunTestsAsync(filter map[string]any) *TestRunResult {
	return nil
}
func (self *TestService) StartAudioCaptureAsync(artifactName string, options map[string]any) any {
	return nil
}
func (self *TestService) StartVideoCaptureAsync(artifactName string, options map[string]any) any {
	return nil
}
func (self *TestService) StopAudioCaptureAsync() any {
	return nil
}
func (self *TestService) StopVideoCaptureAsync() any {
	return nil
}
func (self *TestSuite) GetTestTags() []any {
	return nil
}
func (self *TestSuite) RegisterTest(testName string, callback any, options map[string]any) *TestCase {
	return nil
}
func (self *TextBox) CaptureFocus() any {
	return nil
}
func (self *TextBox) IsFocused() bool {
	return false
}
func (self *TextBox) ReleaseFocus(submitted bool) any {
	return nil
}
func (self *TextBox) ResetKeyboardMode() any {
	return nil
}
func (self *TextBox) SetTextFromInput(text string) any {
	return nil
}
func (self *TextButton) SetTextFromInput(text string) any {
	return nil
}
func (self *TextChannel) DisplaySystemMessage(systemMessage string, metadata string) *TextChatMessage {
	return nil
}
func (self *TextChannel) SetDirectChatRequester(requester *Player) any {
	return nil
}
func (self *TextChannel) AddUserAsync(userId User) any {
	return nil
}
func (self *TextChannel) SendAsync(message string, metadata string) *TextChatMessage {
	return nil
}
func (self *TextChannel) SendDictatedSpeechAsync(message string, telemetryData map[string]any) *TextChatMessage {
	return nil
}
func (self *TextChannel) SendInternalAsync(message string, metadata string, telemetryData map[string]any) *TextChatMessage {
	return nil
}
func (self *TextChannel) SendPresetAsync(presetId string, telemetryData map[string]any) *TextChatMessage {
	return nil
}
func (self *TextChatService) ChatIsLoaded() any {
	return nil
}
func (self *TextChatService) DisplayBubble(partOrCharacter *Instance, message string) any {
	return nil
}
func (self *TextChatService) GetTextChannelWindows() []any {
	return nil
}
func (self *TextChatService) HasAllocatedUniverseChatContext(context string) bool {
	return false
}
func (self *TextChatService) IsProtectedChatEnabled() bool {
	return false
}
func (self *TextChatService) SendEnableChatButtonClicked() any {
	return nil
}
func (self *TextChatService) SendEnableChatButtonShown() any {
	return nil
}
func (self *TextChatService) SendExpChatLoadSuccess(loadingLatency int, extras map[string]any, chatWindowType string, textChannelWindowName string) any {
	return nil
}
func (self *TextChatService) SendExpChatMessageClientRendered(textChatMessage *TextChatMessage, messageRenderedSurface string, selectedChannelTab int64, textChannelWindowName string, specialEffects []any) any {
	return nil
}
func (self *TextChatService) SendExpChatWindowScroll(chatWindowType string, textChannelWindowName string) any {
	return nil
}
func (self *TextChatService) SendExpChatWindowStatusChange(timeClosed int, timeOpen int, timeBackgroundIdle int, timeTextIdle int, chatWindowType string, textChannelWindowName string) any {
	return nil
}
func (self *TextChatService) SendTextChatCommandClientSent(textChatCommandName string, chatWindowType string, textChannelWindowName string) any {
	return nil
}
func (self *TextChatService) SetModerationModeEnabled(userId int64, enabled bool) bool {
	return false
}
func (self *TextChatService) CanUserChatAsync(userId User) bool {
	return false
}
func (self *TextChatService) CanUsersChatAsync(userIdFrom User, userIdTo User) bool {
	return false
}
func (self *TextChatService) CanUsersDirectChatAsync(requesterUserId User, userIds []any) []any {
	return nil
}
func (self *TextChatService) CanUsersWhisperAsync(fromUserId User, toUserId User) bool {
	return false
}
func (self *TextChatService) GetChatGroupsAsync(players []*Instance) []any {
	return nil
}
func (self *TextChatService) GetChatableUserCountAsync(userId User, context string) int {
	return 0
}
func (self *TextChatService) GetPresetsAsync() map[string]any {
	return nil
}
func (self *TextChatService) OnUserChatSettingUpdateAsync(featureName string, featureValue string) bool {
	return false
}
func (self *TextChatService) SendDictatedSpeechUniverseChatAsync(text string, telemetryData map[string]any) *TextChatMessage {
	return nil
}
func (self *TextChatService) SendUniverseChatMessageAsync(text string, metadata string, telemetryData map[string]any) *TextChatMessage {
	return nil
}
func (self *TextChatService) SendUniverseChatPresetAsync(presetId string, telemetryData map[string]any) *TextChatMessage {
	return nil
}
func (self *TextDocument) ReadAsync() string {
	return ""
}

func (self *TextFilterResult) GetChatForUserAsync(toUserId int64) string {
	return ""
}
func (self *TextFilterResult) GetNonChatStringForBroadcastAsync() string {
	return ""
}
func (self *TextFilterResult) GetNonChatStringForUserAsync(toUserId int64) string {
	return ""
}
func (self *TextFilterTranslatedResult) GetTranslationForLocale(locale string) *TextFilterResult {
	return nil
}
func (self *TextFilterTranslatedResult) GetTranslations() map[string]any {
	return nil
}
func (self *TextGenerator) GenerateTextAsync(request map[string]any) map[string]any {
	return nil
}
func (self *TextLabel) SetTextFromInput(text string) any {
	return nil
}
func (self *TextService) GetFontMemoryData() map[string]any {
	return nil
}
func (self *TextService) GetTextSize(string_ string, fontSize int, font EnumFont, frameSize Vector2) Vector2 {
	return Vector2{}
}
func (self *TextService) SetResolutionScale(scale float64) any {
	return nil
}
func (self *TextService) FilterAndTranslateStringAsync(stringToFilter string, fromUserId int64, targetLocales []any, textContext EnumTextFilterContext) *TextFilterTranslatedResult {
	return nil
}
func (self *TextService) FilterStringAsync(stringToFilter string, fromUserId int64, textContext EnumTextFilterContext) *TextFilterResult {
	return nil
}
func (self *TextService) GetFamilyInfoAsync(assetId string) map[string]any {
	return nil
}
func (self *TextService) GetTextBoundsAsync(params *GetTextBoundsParams) Vector2 {
	return Vector2{}
}
func (self *TextService) GetTextSizeOffsetAsync(fontSize int, font Font) float64 {
	return 0
}
func (self *TextureGenerationPartGroup) GetInstances() []*Instance {
	return nil
}
func (self *TextureGenerationPartGroup) GetMeshIdsHash() string {
	return ""
}
func (self *TextureGenerationService) CancelGenerationRequest(jobUuid string) any {
	return nil
}
func (self *TextureGenerationService) CreatePartGroup(instances []*Instance) *TextureGenerationPartGroup {
	return nil
}
func (self *TextureGenerationService) GenerateTexture(previewJobId string) map[string]any {
	return nil
}
func (self *TextureGenerationService) PreviewTexture(partGroup *TextureGenerationPartGroup, prompt string, options map[string]any) map[string]any {
	return nil
}
func (self *TextureGenerationService) GetQuotasAsync() map[string]any {
	return nil
}
func (self *TextureGenerationUnwrappingRequest) ApplyToDataModel(partGroup *TextureGenerationPartGroup) *TextureGenerationPartGroup {
	return nil
}
func (self *TextureGenerationUnwrappingRequest) GetPartGroup() *TextureGenerationPartGroup {
	return nil
}
func (self *ThirdPartyUserService) GetUserPlatformName() string {
	return ""
}
func (self *ThirdPartyUserService) GetVoiceChatRestrictionStatus() EnumChatRestrictionStatus {
	return EnumChatRestrictionStatus{}
}
func (self *ThirdPartyUserService) HaveActiveUser() bool {
	return false
}
func (self *ThirdPartyUserService) IsAccountSwitchingSupported() bool {
	return false
}
func (self *ThirdPartyUserService) IsChatRestrictionSupported() bool {
	return false
}
func (self *ThirdPartyUserService) IsSingleSignOnSupported() bool {
	return false
}
func (self *ThirdPartyUserService) ShowAccountPicker() any {
	return nil
}
func (self *ThreadState) GetFrame(index int) *Instance {
	return nil
}
func (self *ToastNotificationService) HideNotification(notificationId string) any {
	return nil
}
func (self *ToastNotificationService) ShowNotification(message string, notificationId string) any {
	return nil
}
func (self *Tool) Activate() any {
	return nil
}
func (self *Tool) Deactivate() any {
	return nil
}
func (self *TracerService) FinishSpan(spanId string) any {
	return nil
}
func (self *TracerService) StartSpan(name string, parentId string) string {
	return ""
}
func (self *TrackerLodController) GetExtrapolation() int {
	return 0
}
func (self *TrackerLodController) GetVideoLod() int {
	return 0
}
func (self *TrackerLodController) IsAudioEnabled() bool {
	return false
}
func (self *TrackerLodController) IsVideoEnabled() bool {
	return false
}
func (self *Trail) Clear() any {
	return nil
}
func (self *Translator) FormatByKey(key string, args any) string {
	return ""
}
func (self *Translator) RobloxOnlyTranslate(context *Instance, text string) string {
	return ""
}
func (self *Translator) Translate(context *Instance, text string) string {
	return ""
}
func (self *TutorialService) GetMainViewSessionId() string {
	return ""
}
func (self *TutorialService) HasUserCompletedTutorial() bool {
	return false
}
func (self *TutorialService) HideWidgets(commaSeparatedNames string) bool {
	return false
}
func (self *TutorialService) PromptClosePlace() any {
	return nil
}
func (self *TutorialService) SetTutorialCompletionStatus(completed bool) any {
	return nil
}
func (self *TutorialService) ShouldLaunchTutorial() bool {
	return false
}
func (self *TutorialService) ShowWidgets(commaSeparatedNames string) bool {
	return false
}
func (self *TweenBase) Cancel() any {
	return nil
}
func (self *TweenBase) Pause() any {
	return nil
}
func (self *TweenBase) Play() any {
	return nil
}
func (self *TweenService) Create(instance *Instance, tweenInfo TweenInfo, propertyTable map[string]any) *Tween {
	return nil
}
func (self *TweenService) GetValue(alpha float64, easingStyle EnumEasingStyle, easingDirection EnumEasingDirection) float64 {
	return 0
}
func (self *TweenService) GetValueFromTweenInfo(tweenInfo TweenInfo, alpha float64) float64 {
	return 0
}
func (self *TweenService) SmoothDamp(current any, target any, velocity any, smoothTime float64, maxSpeed float64, dt float64) (any, any) {
	return nil, nil
}
func (self *UGCValidationService) AreInstanceTreesEquivalent(expectedTree *Instance, candidateTree *Instance) bool {
	return false
}
func (self *UGCValidationService) CalculateAverageEditableCageMeshDistance(innerCage *EditableMesh, outerCage *EditableMesh, refMesh *EditableMesh, innerTransform CFrame, outerTransform CFrame) float64 {
	return 0
}
func (self *UGCValidationService) CalculateEditableMeshInsideMeshPercentage(editableMeshRoot *EditableMesh, editableMeshQuery *EditableMesh, meshQueryTransform CFrame, meshQueryScale Vector3) float64 {
	return 0
}
func (self *UGCValidationService) CalculateEditableMeshModifiedCageBoundingBox(referenceUVValues []any, innerCage *EditableMesh, innerTransform CFrame, outerCage *EditableMesh, outerTransform CFrame) any {
	return nil
}
func (self *UGCValidationService) CalculateEditableMeshNumModifiedCageUVsInSet(referenceUVValues []any, innerCage *EditableMesh, innerTransform CFrame, outerCage *EditableMesh, outerTransform CFrame) any {
	return nil
}
func (self *UGCValidationService) CalculateEditableMeshTotalSurfaceArea(editableMesh *EditableMesh, meshScale Vector3) float64 {
	return 0
}
func (self *UGCValidationService) CalculateEditableMeshUniqueUVCount(editableMesh *EditableMesh) int {
	return 0
}
func (self *UGCValidationService) CheckEditableMeshInCameraFrustum(editableMesh *EditableMesh, meshScale Vector3, handleWorldCF CFrame, cameraWorldCF CFrame) bool {
	return false
}
func (self *UGCValidationService) CreateEditableImageFromBinaryStringRobloxOnly(value *BinaryStringValue) *EditableImage {
	return nil
}
func (self *UGCValidationService) CreateEditableMeshFromBinaryStringRobloxOnly(value *BinaryStringValue) *EditableMesh {
	return nil
}
func (self *UGCValidationService) GetBoundingBoxManipulationData(partMeshObjects []any, partCFs []any, meshScales []any) map[string]any {
	return nil
}
func (self *UGCValidationService) GetCurveAnimationRenderedFrames(curveAnimation *Instance, templateRig *Model, classicTemplateRig *Model, maxDuration float64) map[string]any {
	return nil
}
func (self *UGCValidationService) GetDynamicHeadEditableMeshInactiveControls(editableMesh *EditableMesh, controlNames []any) any {
	return nil
}
func (self *UGCValidationService) GetEditableCagingRelevancyMetrics(innerCage *EditableMesh, outerCage *EditableMesh, refMesh *EditableMesh, offsetInner Vector3, offsetOuter Vector3) any {
	return nil
}
func (self *UGCValidationService) GetEditableImageSize(editableImage *EditableImage) Vector2 {
	return Vector2{}
}
func (self *UGCValidationService) GetEditableMeshMaxNearbyVerticesCollisions(editableMesh *EditableMesh, meshScale Vector3) int {
	return 0
}
func (self *UGCValidationService) GetEditableMeshSkinningTransferJointsInfo(editableMesh *EditableMesh) map[string]any {
	return nil
}
func (self *UGCValidationService) GetEditableMeshTriCount(editableMesh *EditableMesh) int {
	return 0
}
func (self *UGCValidationService) GetEditableMeshVertColors(editableMesh *EditableMesh) []any {
	return nil
}
func (self *UGCValidationService) GetEditableMeshVerticesSimilarityRate(editableMesh *EditableMesh, meshScale Vector3) float64 {
	return 0
}
func (self *UGCValidationService) GetEditableMeshVerts(editableMesh *EditableMesh) []any {
	return nil
}
func (self *UGCValidationService) GetExpectedTposeRotation(jointLabel EnumRigLabel, partsFolder *Instance) CFrame {
	return CFrame{}
}
func (self *UGCValidationService) GetFacsDrivenJointNamesFromEditableMesh(editableMesh *EditableMesh) any {
	return nil
}
func (self *UGCValidationService) GetLayeredClothingPostDeformationSize(accessory *Accessory, editableMesh *EditableMesh, meshScale Vector3) Vector3 {
	return Vector3{}
}
func (self *UGCValidationService) GetMaximalJointDistancesWithinFacs(editableMesh *EditableMesh) []any {
	return nil
}
func (self *UGCValidationService) GetMinAndMaxMeshSizeAcrossAllFacs(editableMesh *EditableMesh) []any {
	return nil
}
func (self *UGCValidationService) GetPropertyValue(instance *Instance, property string) any {
	return nil
}
func (self *UGCValidationService) GetSkinnedJointNamesFromEditableMesh(editableMesh *EditableMesh) any {
	return nil
}
func (self *UGCValidationService) IsEditableMeshNumCoplanarIntersectionsOverLimit(editableMesh *EditableMesh, limit int, meshScale Vector3, intersectBackFaces bool) bool {
	return false
}
func (self *UGCValidationService) RegisterAlternateMesh(alternateId string, binaryStringValue *BinaryStringValue) any {
	return nil
}
func (self *UGCValidationService) RegisterUGCValidationFunction(setFunction any) any {
	return nil
}
func (self *UGCValidationService) ReportUGCValidationCounter(success bool, validationType string) any {
	return nil
}
func (self *UGCValidationService) ReportUGCValidationFailureTelemetry(errorType string) any {
	return nil
}
func (self *UGCValidationService) ReportUGCValidationTelemetry(assetType string, data map[string]any) any {
	return nil
}
func (self *UGCValidationService) ResetCollisionFidelity(meshPart *Instance, collisionFidelity EnumCollisionFidelity) any {
	return nil
}
func (self *UGCValidationService) ResetCollisionFidelityWithEditableMeshDataLua(meshPart *MeshPart, editableMesh *EditableMesh, collisionFidelity EnumCollisionFidelity) any {
	return nil
}
func (self *UGCValidationService) SetMeshIdBlocking(meshPart *Instance, meshId string) any {
	return nil
}
func (self *UGCValidationService) ValidateDynamicHeadEditableMesh(editableMesh *EditableMesh) bool {
	return false
}
func (self *UGCValidationService) ValidateEditableMeshCageMeshIntersection(innerCage *EditableMesh, outerCage *EditableMesh, refMesh *EditableMesh) any {
	return nil
}
func (self *UGCValidationService) ValidateEditableMeshCageUVCoincident(editableMesh *EditableMesh) bool {
	return false
}
func (self *UGCValidationService) ValidateEditableMeshCageUVTriangleArea(editableMesh *EditableMesh) bool {
	return false
}
func (self *UGCValidationService) ValidateEditableMeshFacialBounds(editableMesh *EditableMesh, boundsScale float64, partSize Vector3) bool {
	return false
}
func (self *UGCValidationService) ValidateEditableMeshFacialExpressiveness(editableMesh *EditableMesh, minDelta float64, partSize Vector3) float64 {
	return 0
}
func (self *UGCValidationService) ValidateEditableMeshMisMatchUV(innerCage *EditableMesh, outerCage *EditableMesh) bool {
	return false
}
func (self *UGCValidationService) ValidateEditableMeshOverlappingVertices(editableMesh *EditableMesh) bool {
	return false
}
func (self *UGCValidationService) ValidateEditableMeshTriangleArea(editableMesh *EditableMesh) bool {
	return false
}
func (self *UGCValidationService) ValidateEditableMeshUVDuplicates(referenceValues []any, editableMesh *EditableMesh) int {
	return 0
}
func (self *UGCValidationService) ValidateEditableMeshUVSpace(editableMesh *EditableMesh) bool {
	return false
}
func (self *UGCValidationService) ValidateEditableMeshUVValuesInReference(referenceValues []any, editableMesh *EditableMesh) bool {
	return false
}
func (self *UGCValidationService) ValidateEditableMeshUniqueUVCount(editableMesh *EditableMesh, numRequired int) bool {
	return false
}
func (self *UGCValidationService) ValidateEditableMeshVertColors(editableMesh *EditableMesh, includeAlpha bool) bool {
	return false
}
func (self *UGCValidationService) ValidateHSRMeshIds(wrapLayerInstance *Instance, hsrInstance *Instance) bool {
	return false
}
func (self *UGCValidationService) ValidateLeaderSkinnedVertsNearCageIslands(renderMesh *EditableMesh, innerCage *EditableMesh, cageUVs []any, referenceOrigin CFrame, distanceThreshold float64) bool {
	return false
}
func (self *UGCValidationService) ValidatePartBBoxAfterFullFacs(headEditableMesh *EditableMesh, partEditableMesh *EditableMesh, headScale Vector3, partScale Vector3, boundsMaxMultiplier float64) bool {
	return false
}
func (self *UGCValidationService) ValidatePropertiesSensible(instance *Instance, stringLenRestrictions map[string]any) any {
	return nil
}
func (self *UGCValidationService) ValidateSkinnedEditableMesh(editableMesh *EditableMesh) bool {
	return false
}
func (self *UGCValidationService) CalculateBodyMaxCageDistance(inputBodyParts []any) any {
	return nil
}
func (self *UGCValidationService) CanLoadAsset(assetId string) bool {
	return false
}
func (self *UGCValidationService) CreateEditableImageOriginalSizeAsync(textureId string) *EditableImage {
	return nil
}
func (self *UGCValidationService) DoesMeshHaveSkinningData(meshId string) bool {
	return false
}
func (self *UGCValidationService) DoesSurfaceAppearanceMatchTexturePackAsync(surfaceAppearance *SurfaceAppearance) bool {
	return false
}
func (self *UGCValidationService) FetchAssetWithFormat(url string, assetFormat string) []*Instance {
	return nil
}
func (self *UGCValidationService) GetLayeredClothingPostDeformationSizeAsync(accessory *Accessory, editableMesh *EditableMesh, meshScale Vector3) Vector3 {
	return Vector3{}
}
func (self *UGCValidationService) GetMeshDataBinaryString(meshId string) *BinaryStringValue {
	return nil
}
func (self *UGCValidationService) GetMeshVerts(meshId string) []any {
	return nil
}
func (self *UGCValidationService) GetSerializedSizeExcludingCollisionAsync(inputInstances []*Instance) float64 {
	return 0
}
func (self *UGCValidationService) IsDeformedLayeredClothingOutOfRenderBounds(accessory *Accessory) bool {
	return false
}
func (self *UIDragDetector) AddConstraintFunction(priority int, function any) *RBXScriptConnection {
	return nil
}
func (self *UIDragDetector) GetReferencePosition() UDim2 {
	return UDim2{}
}
func (self *UIDragDetector) GetReferenceRotation() float64 {
	return 0
}
func (self *UIDragDetector) SetDragStyleFunction(function any) any {
	return nil
}

func (self *UIGridStyleLayout) ApplyLayout() any {
	return nil
}

func (self *UIGridStyleLayout) SetCustomSortFunction(function any) any {
	return nil
}
func (self *UIPageLayout) JumpTo(page *Instance) any {
	return nil
}
func (self *UIPageLayout) JumpToIndex(index int) any {
	return nil
}
func (self *UIPageLayout) Next() any {
	return nil
}
func (self *UIPageLayout) Previous() any {
	return nil
}
func (self *UniqueIdLookupService) GetInstanceByRfc4122String(id string) *Instance {
	return nil
}
func (self *UniqueIdLookupService) GetOrCreateUniqueId(instance *Instance) string {
	return ""
}
func (self *UniqueIdLookupService) GetOrCreateUniqueIdRemoteCommand(instance *Instance) string {
	return ""
}
func (self *UnreliableRemoteEvent) FireAllClients(arguments any) any {
	return nil
}
func (self *UnreliableRemoteEvent) FireClient(player *Player, arguments any) any {
	return nil
}
func (self *UnreliableRemoteEvent) FireServer(arguments any) any {
	return nil
}
func (self *UnvalidatedAssetService) AppendTempAssetId(userId int64, id int64, lookAt Vector3, camPos Vector3, usage string) any {
	return nil
}
func (self *UnvalidatedAssetService) AppendVantagePoint(userId int64, id int64, lookAt Vector3, camPos Vector3) bool {
	return false
}
func (self *UnvalidatedAssetService) UpgradeTempAssetId(userId int64, tempId int64, assetId int64) bool {
	return false
}
func (self *UserGameSettings) GetCameraYInvertValue() int {
	return 0
}
func (self *UserGameSettings) GetDefaultFramerateCap() int {
	return 0
}
func (self *UserGameSettings) GetOnboardingCompleted(onboardingId string) bool {
	return false
}
func (self *UserGameSettings) GetTutorialState(tutorialId string) bool {
	return false
}
func (self *UserGameSettings) InFullScreen() bool {
	return false
}
func (self *UserGameSettings) InStudioMode() bool {
	return false
}
func (self *UserGameSettings) ResetOnboardingCompleted(onboardingId string) any {
	return nil
}
func (self *UserGameSettings) SetCameraYInvertVisible() any {
	return nil
}
func (self *UserGameSettings) SetGamepadCameraSensitivityVisible() any {
	return nil
}
func (self *UserGameSettings) SetOnboardingCompleted(onboardingId string) any {
	return nil
}
func (self *UserGameSettings) SetTutorialState(tutorialId string, value bool) any {
	return nil
}
func (self *UserInputService) CreateVirtualInput(target *Instance) *Object {
	return nil
}
func (self *UserInputService) CreateVirtualInputForPluginGuiId(pluginGuiId string) *Object {
	return nil
}
func (self *UserInputService) GamepadSupports(gamepadNum EnumUserInputType, gamepadKeyCode EnumKeyCode) bool {
	return false
}
func (self *UserInputService) GetConnectedGamepads() []any {
	return nil
}
func (self *UserInputService) GetDeviceAcceleration() *InputObject {
	return nil
}
func (self *UserInputService) GetDeviceGravity() *InputObject {
	return nil
}
func (self *UserInputService) GetDeviceLevel() EnumDeviceLevel {
	return EnumDeviceLevel{}
}
func (self *UserInputService) GetDeviceRotation() any {
	return nil
}
func (self *UserInputService) GetDeviceType() EnumDeviceType {
	return EnumDeviceType{}
}
func (self *UserInputService) GetFocusedTextBox() *TextBox {
	return nil
}
func (self *UserInputService) GetGamepadConnected(gamepadNum EnumUserInputType) bool {
	return false
}
func (self *UserInputService) GetGamepadState(gamepadNum EnumUserInputType) []*Instance {
	return nil
}
func (self *UserInputService) GetImageForKeyCode(keyCode EnumKeyCode) string {
	return ""
}
func (self *UserInputService) GetKeysPressed() []*Instance {
	return nil
}
func (self *UserInputService) GetLastInputType() EnumUserInputType {
	return EnumUserInputType{}
}
func (self *UserInputService) GetMouseButtonsPressed() []*Instance {
	return nil
}
func (self *UserInputService) GetMouseDelta() Vector2 {
	return Vector2{}
}
func (self *UserInputService) GetMouseLocation() Vector2 {
	return Vector2{}
}
func (self *UserInputService) GetNavigationGamepads() []any {
	return nil
}
func (self *UserInputService) GetPasteText() string {
	return ""
}
func (self *UserInputService) GetPlatform() EnumPlatform {
	return EnumPlatform{}
}
func (self *UserInputService) GetStringForKeyCode(keyCode EnumKeyCode, format EnumKeyCodeStringFormat) string {
	return ""
}
func (self *UserInputService) GetSupportedGamepadKeyCodes(gamepadNum EnumUserInputType) []any {
	return nil
}

func (self *UserInputService) GetUserCFrame(type_ EnumUserCFrame) CFrame {
	return CFrame{}
}
func (self *UserInputService) IsGamepadButtonDown(gamepadNum EnumUserInputType, gamepadKeyCode EnumKeyCode) bool {
	return false
}
func (self *UserInputService) IsKeyDown(keyCode EnumKeyCode) bool {
	return false
}
func (self *UserInputService) IsMouseButtonPressed(mouseButton EnumUserInputType) bool {
	return false
}
func (self *UserInputService) IsNavigationGamepad(gamepadEnum EnumUserInputType) bool {
	return false
}
func (self *UserInputService) RecenterUserHeadCFrame() any {
	return nil
}
func (self *UserInputService) SendAppUISizes(statusBarSize Vector2, navBarSize Vector2, bottomBarSize Vector2, rightBarSize Vector2) any {
	return nil
}
func (self *UserInputService) SetNavigationGamepad(gamepadEnum EnumUserInputType, enabled bool) any {
	return nil
}
func (self *UserService) GetUserFromGlobalUserIdAsync(userId int64) User {
	return User{}
}
func (self *UserService) GetUserInfosByUserIdsAsync(userIds []any) []any {
	return nil
}
func (self *UserSettings) IsUserFeatureEnabled(name string) bool {
	return false
}
func (self *UserSettings) Reset() any {
	return nil
}
func (self *UserSettings) SaveState() any {
	return nil
}
func (self *VRService) GetTouchpadMode(pad EnumVRTouchpad) EnumVRTouchpadMode {
	return EnumVRTouchpadMode{}
}
func (self *VRService) GetUserCFrame(type_ EnumUserCFrame) CFrame {
	return CFrame{}
}
func (self *VRService) GetUserCFrameEnabled(type_ EnumUserCFrame) bool {
	return false
}
func (self *VRService) IsMaquettes() bool {
	return false
}
func (self *VRService) IsVRAppBuild() bool {
	return false
}
func (self *VRService) RecenterUserHeadCFrame() any {
	return nil
}
func (self *VRService) RequestNavigation(cframe CFrame, inputUserCFrame EnumUserCFrame) any {
	return nil
}
func (self *VRService) SetTouchpadMode(pad EnumVRTouchpad, mode EnumVRTouchpadMode) any {
	return nil
}
func (self *ValueCurve) GetKeyAtIndex(index int) ValueCurveKey {
	return ValueCurveKey{}
}
func (self *ValueCurve) GetKeyIndicesAtTime(time float64) []any {
	return nil
}
func (self *ValueCurve) GetKeys() []any {
	return nil
}
func (self *ValueCurve) GetValueAtTime(time float64) any {
	return nil
}
func (self *ValueCurve) InsertKey(key ValueCurveKey) []any {
	return nil
}
func (self *ValueCurve) InsertKeyValue(time float64, value any, keyInterpolationMode EnumKeyInterpolationMode) []any {
	return nil
}
func (self *ValueCurve) RemoveKeyAtIndex(startingIndex int, count int) int {
	return 0
}
func (self *ValueCurve) SetKeys(keys []any) int {
	return 0
}
func (self *Vector3Curve) GetValueAtTime(time float64) []any {
	return nil
}
func (self *Vector3Curve) X() *FloatCurve {
	return nil
}
func (self *Vector3Curve) Y() *FloatCurve {
	return nil
}
func (self *Vector3Curve) Z() *FloatCurve {
	return nil
}
func (self *VehicleSeat) Sit(humanoid *Instance) any {
	return nil
}
func (self *VideoCaptureService) ClearMockInput() any {
	return nil
}
func (self *VideoCaptureService) GetCameraDevices() map[string]any {
	return nil
}
func (self *VideoCaptureService) SetMockInputAsync(videoContent string) any {
	return nil
}
func (self *VideoDisplay) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *VideoDisplay) GetInputPins() []any {
	return nil
}
func (self *VideoDisplay) GetOutputPins() []any {
	return nil
}
func (self *VideoFrame) Pause() any {
	return nil
}
func (self *VideoFrame) Play() any {
	return nil
}
func (self *VideoFrame) SetStudioPreview(isPreview bool) any {
	return nil
}
func (self *VideoPlayer) GetConnectedWires(pin string) []*Instance {
	return nil
}
func (self *VideoPlayer) GetInputPins() []any {
	return nil
}
func (self *VideoPlayer) GetOutputPins() []any {
	return nil
}
func (self *VideoPlayer) Pause() any {
	return nil
}
func (self *VideoPlayer) Play() any {
	return nil
}
func (self *VideoPlayer) SetStudioPreview(isPreview bool) any {
	return nil
}
func (self *VideoPlayer) Unload() any {
	return nil
}
func (self *VideoPlayer) LoadAsync() EnumAssetFetchStatus {
	return EnumAssetFetchStatus{}
}
func (self *VideoSampler) GetSamplesAtTimesAsync(times []any) []any {
	return nil
}
func (self *VideoService) GameStreamingEnabled() bool {
	return false
}
func (self *VideoService) CreateVideoSamplerAsync(content string, options map[string]any) *VideoSampler {
	return nil
}
func (self *ViewportFrame) CaptureSnapshotAsync() string {
	return ""
}
func (self *VirtualFileSystem) CreateDirectoryAsync(path string, options map[string]any) any {
	return nil
}
func (self *VirtualFileSystem) ExistsAsync(path string) bool {
	return false
}
func (self *VirtualFileSystem) GetInfoAsync(path string) map[string]any {
	return nil
}
func (self *VirtualFileSystem) GetMountsAsync() []any {
	return nil
}
func (self *VirtualFileSystem) GetRealPathAsync(path string) string {
	return ""
}
func (self *VirtualFileSystem) ListAsync(path string) []any {
	return nil
}
func (self *VirtualFileSystem) ListInfoAsync(path string) []any {
	return nil
}
func (self *VirtualFileSystem) MountAsync(realPath string, pluginPath string, options map[string]any) string {
	return ""
}
func (self *VirtualFileSystem) ReadAsync(path string) Buffer {
	return Buffer{}
}
func (self *VirtualFileSystem) RemoveAsync(path string, options map[string]any) any {
	return nil
}
func (self *VirtualFileSystem) UnmountAsync(pluginPath string) any {
	return nil
}
func (self *VirtualFileSystem) WriteAsync(path string, contents Buffer, options map[string]any) any {
	return nil
}
func (self *VirtualInput) SendKey(isPressed bool, keyCode EnumKeyCode, isRepeatedKey bool) any {
	return nil
}
func (self *VirtualInput) SendMouseButton(position Vector2, button EnumUserInputType, isDown bool, repeatCount int) any {
	return nil
}
func (self *VirtualInput) SendMouseDelta(positionDelta Vector2) any {
	return nil
}
func (self *VirtualInput) SendMousePosition(position Vector2) any {
	return nil
}
func (self *VirtualInput) SendPointerAction(position Vector2, pointerAction map[string]any) any {
	return nil
}
func (self *VirtualInput) SendTextInput(text string) any {
	return nil
}
func (self *VirtualInput) SendTouch(touchId int, state EnumUserInputState, position Vector2) any {
	return nil
}
func (self *VirtualInputManager) Dump() any {
	return nil
}
func (self *VirtualInputManager) HandleGamepadAxisInput(objectId int, keyCode EnumKeyCode, x float64, y float64, z float64) any {
	return nil
}
func (self *VirtualInputManager) HandleGamepadButtonInput(deviceId int, keyCode EnumKeyCode, buttonState int) any {
	return nil
}
func (self *VirtualInputManager) HandleGamepadConnect(deviceId int) any {
	return nil
}
func (self *VirtualInputManager) HandleGamepadDisconnect(deviceId int) any {
	return nil
}
func (self *VirtualInputManager) SendAccelerometerEvent(x float64, y float64, z float64) any {
	return nil
}
func (self *VirtualInputManager) SendGravityEvent(x float64, y float64, z float64) any {
	return nil
}
func (self *VirtualInputManager) SendGyroscopeEvent(quatX float64, quatY float64, quatZ float64, quatW float64) any {
	return nil
}
func (self *VirtualInputManager) SendKeyEvent(isPressed bool, keyCode EnumKeyCode, isRepeatedKey bool, layerCollector *Instance) any {
	return nil
}
func (self *VirtualInputManager) SendMouseButtonEvent(x int, y int, mouseButton int, isDown bool, layerCollector *Instance, repeatCount int) any {
	return nil
}
func (self *VirtualInputManager) SendMouseMoveDeltaEvent(deltaX float64, deltaY float64, layerCollector *Instance) any {
	return nil
}
func (self *VirtualInputManager) SendMouseMoveEvent(x float64, y float64, layerCollector *Instance) any {
	return nil
}
func (self *VirtualInputManager) SendMouseWheelEvent(x float64, y float64, isForwardScroll bool, layerCollector *Instance) any {
	return nil
}
func (self *VirtualInputManager) SendScroll(x float64, y float64, deltaX float64, deltaY float64, options map[string]any, layerCollector *Instance) any {
	return nil
}
func (self *VirtualInputManager) SendTextInputCharacterEvent(str string, layerCollector *Instance) any {
	return nil
}
func (self *VirtualInputManager) SendTouchEvent(touchId int64, state int, x float64, y float64) any {
	return nil
}
func (self *VirtualInputManager) SetInputTypesToIgnore(inputTypesToIgnore any) any {
	return nil
}
func (self *VirtualInputManager) StartPlaying(fileName string) any {
	return nil
}
func (self *VirtualInputManager) StartPlayingJSON(string_ string) any {
	return nil
}
func (self *VirtualInputManager) StartRecording() any {
	return nil
}
func (self *VirtualInputManager) StopPlaying() any {
	return nil
}
func (self *VirtualInputManager) StopRecording() any {
	return nil
}
func (self *VirtualInputManager) SendRobloxEvent(namespace string, detail string, detailType string) any {
	return nil
}
func (self *VirtualInputManager) SendThemeChangeEvent(themeName string) any {
	return nil
}
func (self *VirtualInputManager) WaitForInputEventsProcessed() any {
	return nil
}
func (self *VirtualUser) Button1Down(position Vector2, camera CFrame) any {
	return nil
}
func (self *VirtualUser) Button1Up(position Vector2, camera CFrame) any {
	return nil
}
func (self *VirtualUser) Button2Down(position Vector2, camera CFrame) any {
	return nil
}
func (self *VirtualUser) Button2Up(position Vector2, camera CFrame) any {
	return nil
}
func (self *VirtualUser) CaptureController() any {
	return nil
}
func (self *VirtualUser) ClickButton1(position Vector2, camera CFrame) any {
	return nil
}
func (self *VirtualUser) ClickButton2(position Vector2, camera CFrame) any {
	return nil
}
func (self *VirtualUser) MoveMouse(position Vector2, camera CFrame) any {
	return nil
}
func (self *VirtualUser) SetKeyDown(key string) any {
	return nil
}
func (self *VirtualUser) SetKeyUp(key string) any {
	return nil
}
func (self *VirtualUser) StartRecording() any {
	return nil
}
func (self *VirtualUser) StopRecording() string {
	return ""
}
func (self *VirtualUser) TypeKey(key string) any {
	return nil
}

func (self *VoiceChatInternal) GetAndClearCallFailureMessage() string {
	return ""
}

func (self *VoiceChatInternal) GetAudioProcessingSettings() any {
	return nil
}
func (self *VoiceChatInternal) GetChannelId() string {
	return ""
}
func (self *VoiceChatInternal) GetGroupId() string {
	return ""
}

func (self *VoiceChatInternal) GetMicDevices() any {
	return nil
}

func (self *VoiceChatInternal) GetParticipants() []any {
	return nil
}
func (self *VoiceChatInternal) GetSessionId() string {
	return ""
}

func (self *VoiceChatInternal) GetVoiceChatApiVersion() int {
	return 0
}

func (self *VoiceChatInternal) GetVoiceChatAvailable() int {
	return 0
}
func (self *VoiceChatInternal) GetVoiceExperienceId() string {
	return ""
}
func (self *VoiceChatInternal) IsContextVoiceEnabled() bool {
	return false
}

func (self *VoiceChatInternal) IsPublishPaused() bool {
	return false
}

func (self *VoiceChatInternal) IsSubscribePaused(userId int64) bool {
	return false
}

func (self *VoiceChatInternal) JoinByGroupId(groupId string, isMicMuted bool) bool {
	return false
}

func (self *VoiceChatInternal) JoinByGroupIdToken(groupId string, isMicMuted bool, isRetry bool) bool {
	return false
}

func (self *VoiceChatInternal) Leave() any {
	return nil
}
func (self *VoiceChatInternal) LogPublisherWebRTCStats() bool {
	return false
}
func (self *VoiceChatInternal) LogSubscriptionWebRTCStats() bool {
	return false
}

func (self *VoiceChatInternal) PublishPause(paused bool) bool {
	return false
}

func (self *VoiceChatInternal) SetMicDevice(micDeviceName string, micDeviceGuid string) any {
	return nil
}
func (self *VoiceChatInternal) SubscribeBlock(userId int64) bool {
	return false
}

func (self *VoiceChatInternal) SubscribePause(userId int64, paused bool) bool {
	return false
}

func (self *VoiceChatInternal) SubscribePauseAll(paused bool) bool {
	return false
}
func (self *VoiceChatInternal) SubscribeRetry(userId int64) bool {
	return false
}
func (self *VoiceChatInternal) SubscribeUnblock(userId int64) bool {
	return false
}
func (self *VoiceChatInternal) IsVoiceEnabledForUserIdAsync(userId int64) bool {
	return false
}
func (self *VoiceChatService) GetInternalChannelId() string {
	return ""
}
func (self *VoiceChatService) GetInternalGroupId() string {
	return ""
}
func (self *VoiceChatService) GetInternalPublishPause() bool {
	return false
}
func (self *VoiceChatService) GetInternalSessionId() string {
	return ""
}
func (self *VoiceChatService) GetInternalSubscribePause(userId int64) bool {
	return false
}
func (self *VoiceChatService) GetInternalSubscribePauseAll() bool {
	return false
}
func (self *VoiceChatService) GetInternalVoiceChatApiVersion() int {
	return 0
}
func (self *VoiceChatService) IsInternalPublishPaused() bool {
	return false
}
func (self *VoiceChatService) JoinVoice() any {
	return nil
}
func (self *VoiceChatService) LastVoiceChatConnectivity() map[string]any {
	return nil
}
func (self *VoiceChatService) LastVoiceChatRemoteOperations() map[string]any {
	return nil
}
func (self *VoiceChatService) LastVoiceChatStats() map[string]any {
	return nil
}
func (self *VoiceChatService) LastVoiceChatSubscriptions() map[string]any {
	return nil
}
func (self *VoiceChatService) LeaveVoice(leaveReason EnumVoiceClientLeaveReasons) any {
	return nil
}
func (self *VoiceChatService) NotifyServerACSCleanup() any {
	return nil
}
func (self *VoiceChatService) RejoinVoice() any {
	return nil
}
func (self *VoiceChatService) GetChatGroupsAsync(players []*Instance) []any {
	return nil
}
func (self *VoiceChatService) IsVoiceEnabledForUserIdAsync(userId User) bool {
	return false
}
func (self *VoxelBuffer) GetSizeInVoxels() Vector3 {
	return Vector3{}
}
func (self *VoxelBuffer) ReadVoxels(channelIds []any) map[string]any {
	return nil
}
func (self *VoxelBuffer) WriteVoxels(channels map[string]any) any {
	return nil
}
func (self *VoxelBuffer) ClearAsync(sizeInVoxels Vector3) any {
	return nil
}
func (self *VoxelBuffer) DrawBufferAsync(cframe CFrame, scale float64, source *VoxelBuffer, mergeConfig map[string]any) any {
	return nil
}
func (self *VoxelBuffer) FromHeightmapAsync(heightMap Buffer, width int, height int, heightMapRect Rect, offset float64, scale float64, material int) any {
	return nil
}
func (self *VoxelBuffer) NormalizeAsync() any {
	return nil
}
func (self *VoxelBuffer) UnclampAsync() any {
	return nil
}
func (self *WebSocketClient) Close() any {
	return nil
}
func (self *WebSocketClient) Send(data string) any {
	return nil
}
func (self *WebSocketService) CreateClient(uri string) *WebSocketClient {
	return nil
}
func (self *WebStreamClient) Close() any {
	return nil
}
func (self *WebStreamClient) Send(data string) any {
	return nil
}
func (self *WebViewService) CloseWindow() any {
	return nil
}
func (self *WebViewService) MutateWindow(url string, title string, isVisible bool, searchType string, transitionAnimation string, showDomainAsTitle bool, backButtonVisible bool) any {
	return nil
}
func (self *WebViewService) OpenWindow(url string, title string, isVisible bool, searchType string, transitionAnimation string, showDomainAsTitle bool, backButtonVisible bool) any {
	return nil
}
func (self *WebViewService) OpenWindowV2(url string, params WebViewParams) any {
	return nil
}
func (self *WebViewService) IsAvailable() bool {
	return false
}
func (self *WindowProtocolService) BeginDrag(windowId int) any {
	return nil
}
func (self *WindowProtocolService) Close(windowId int) any {
	return nil
}
func (self *WindowProtocolService) EndDrag(windowId int) any {
	return nil
}
func (self *WindowProtocolService) GetLogicalCaptionButtonsBounds(windowId int) Rect {
	return Rect{}
}
func (self *WindowProtocolService) GetNativeTitleBarControlsPosition() EnumTitleBarControlsPosition {
	return EnumTitleBarControlsPosition{}
}
func (self *WindowProtocolService) GetTitleBarMode(windowId int) EnumTitleBarMode {
	return EnumTitleBarMode{}
}
func (self *WindowProtocolService) GetWindowState(windowId int) EnumWindowState {
	return EnumWindowState{}
}
func (self *WindowProtocolService) IsAvailable() bool {
	return false
}
func (self *WindowProtocolService) IsFullscreen(windowId int) bool {
	return false
}
func (self *WindowProtocolService) Maximize(windowId int) any {
	return nil
}
func (self *WindowProtocolService) Minimize(windowId int) any {
	return nil
}
func (self *WindowProtocolService) OnDragAreaDoubleClicked(windowId int) any {
	return nil
}
func (self *WindowProtocolService) OnDragAreaRightClicked(windowId int) any {
	return nil
}
func (self *WindowProtocolService) Restore(windowId int) any {
	return nil
}
func (self *WindowProtocolService) SetCustomTitleBarHeight(windowId int, height int) any {
	return nil
}
func (self *WindowProtocolService) SetFullscreen(windowId int, enabled bool, context map[string]any) bool {
	return false
}
func (self *WindowProtocolService) SetTitleBarMode(windowId int, mode EnumTitleBarMode) any {
	return nil
}
func (self *WindowProtocolService) ShouldRenderTitleBarControlsNatively() bool {
	return false
}
func (self *Wire) RenameToDefault() any {
	return nil
}
func (self *WireframeHandleAdornment) AddLine(from Vector3, to Vector3) any {
	return nil
}
func (self *WireframeHandleAdornment) AddLines(points []any) any {
	return nil
}
func (self *WireframeHandleAdornment) AddPath(points []any, loop bool) any {
	return nil
}
func (self *WireframeHandleAdornment) AddText(point Vector3, text string, size int) any {
	return nil
}
func (self *WireframeHandleAdornment) Clear() any {
	return nil
}
func (self *Workspace) ApplyRecommendedStreamingSettings() bool {
	return false
}

func (self *Workspace) BreakJoints(objects []*Instance) any {
	return nil
}
func (self *Workspace) CalculateJumpDistance(gravity float64, jumpPower float64, walkSpeed float64) float64 {
	return 0
}
func (self *Workspace) CalculateJumpHeight(gravity float64, jumpPower float64) float64 {
	return 0
}
func (self *Workspace) CalculateJumpPower(gravity float64, jumpHeight float64) float64 {
	return 0
}
func (self *Workspace) ExperimentalSolverIsEnabled() bool {
	return false
}
func (self *Workspace) GetNumAwakeParts() int {
	return 0
}
func (self *Workspace) GetPhysicsThrottling() int {
	return 0
}
func (self *Workspace) GetRealPhysicsFPS() float64 {
	return 0
}
func (self *Workspace) GetServerTimeNow() float64 {
	return 0
}
func (self *Workspace) JoinToOutsiders(objects []*Instance, jointType EnumJointCreationMode) any {
	return nil
}

func (self *Workspace) MakeJoints(objects []*Instance) any {
	return nil
}
func (self *Workspace) PGSIsEnabled() bool {
	return false
}
func (self *Workspace) SetAvatarUnificationMode(value EnumAvatarUnificationMode) any {
	return nil
}
func (self *Workspace) SetMeshPartHeadsAndAccessories(value EnumMeshPartHeadsAndAccessories) any {
	return nil
}
func (self *Workspace) SetPhysicsThrottleEnabled(value bool) any {
	return nil
}
func (self *Workspace) UnjoinFromOutsiders(objects []*Instance) any {
	return nil
}
func (self *Workspace) ZoomToExtents() any {
	return nil
}
func (self *WorkspaceAnnotation) GetAbsolutePosition() Vector3 {
	return Vector3{}
}
func (self *WorkspaceAnnotation) SetAdorneeOffsetFromAbsolutePosition(position Vector3) any {
	return nil
}
func (self *WorldRoot) ArePartsTouchingOthers(partList []*Instance, overlapIgnored float64) bool {
	return false
}
func (self *WorldRoot) Blockcast(cframe CFrame, size Vector3, direction Vector3, params RaycastParams) RaycastResult {
	return RaycastResult{}
}
func (self *WorldRoot) BulkMoveTo(partList []*Instance, cframeList []any, eventMode EnumBulkMoveMode) any {
	return nil
}
func (self *WorldRoot) CacheCurrentTerrain(id string, center Vector3, radius float64) string {
	return ""
}
func (self *WorldRoot) ClearCachedTerrain(id string) bool {
	return false
}
func (self *WorldRoot) CollisionGroupSetCollidable(name1 string, name2 string, collidable bool) any {
	return nil
}
func (self *WorldRoot) CollisionGroupsAreCollidable(name1 string, name2 string) bool {
	return false
}

func (self *WorldRoot) FindPartOnRay(ray Ray, ignoreDescendantsInstance *Instance, terrainCellsAreCubes bool, ignoreWater bool) any {
	return nil
}

func (self *WorldRoot) FindPartOnRayWithIgnoreList(ray Ray, ignoreDescendantsTable []*Instance, terrainCellsAreCubes bool, ignoreWater bool) any {
	return nil
}

func (self *WorldRoot) FindPartOnRayWithWhitelist(ray Ray, whitelistDescendantsTable []*Instance, ignoreWater bool) any {
	return nil
}

func (self *WorldRoot) FindPartsInRegion3(region Region3, ignoreDescendantsInstance *Instance, maxParts int) []*Instance {
	return nil
}

func (self *WorldRoot) FindPartsInRegion3WithIgnoreList(region Region3, ignoreDescendantsTable []*Instance, maxParts int) []*Instance {
	return nil
}

func (self *WorldRoot) FindPartsInRegion3WithWhiteList(region Region3, whitelistDescendantsTable []*Instance, maxParts int) []*Instance {
	return nil
}
func (self *WorldRoot) GetAwakeContactNormals() []any {
	return nil
}
func (self *WorldRoot) GetAwakeContactParts() []any {
	return nil
}
func (self *WorldRoot) GetAwakeContactPositions() []any {
	return nil
}
func (self *WorldRoot) GetAwakeRootParts() []*Instance {
	return nil
}
func (self *WorldRoot) GetMaxCollisionGroups() int {
	return 0
}
func (self *WorldRoot) GetPartBoundsInBox(cframe CFrame, size Vector3, overlapParams OverlapParams) []*Instance {
	return nil
}
func (self *WorldRoot) GetPartBoundsInRadius(position Vector3, radius float64, overlapParams OverlapParams) []*Instance {
	return nil
}
func (self *WorldRoot) GetPartsInPart(part *BasePart, overlapParams OverlapParams) []*Instance {
	return nil
}
func (self *WorldRoot) GetRegisteredCollisionGroups() []any {
	return nil
}
func (self *WorldRoot) IKMoveTo(part *BasePart, target CFrame, translateStiffness float64, rotateStiffness float64, collisionsMode EnumIKCollisionsMode) any {
	return nil
}
func (self *WorldRoot) IsCollisionGroupRegistered(name string) bool {
	return false
}

func (self *WorldRoot) IsRegion3Empty(region Region3, ignoreDescendentsInstance *Instance) bool {
	return false
}

func (self *WorldRoot) IsRegion3EmptyWithIgnoreList(region Region3, ignoreDescendentsTable []*Instance) bool {
	return false
}
func (self *WorldRoot) Raycast(origin Vector3, direction Vector3, raycastParams RaycastParams) RaycastResult {
	return RaycastResult{}
}
func (self *WorldRoot) RaycastCachedTerrain(id string, origin Vector3, direction Vector3, ignoreWater bool) RaycastResult {
	return RaycastResult{}
}
func (self *WorldRoot) RegisterCollisionGroup(name string) any {
	return nil
}
func (self *WorldRoot) RenameCollisionGroup(from string, to string) any {
	return nil
}
func (self *WorldRoot) SetInsertPoint(point Vector3) any {
	return nil
}
func (self *WorldRoot) Shapecast(part *BasePart, direction Vector3, params RaycastParams, cframeOverride CoordinateFrame, sizeOverride Vector3) RaycastResult {
	return RaycastResult{}
}
func (self *WorldRoot) Simulate(dt float64) any {
	return nil
}
func (self *WorldRoot) Spherecast(position Vector3, radius float64, direction Vector3, params RaycastParams) RaycastResult {
	return RaycastResult{}
}
func (self *WorldRoot) StepPhysics(dt float64, parts []*Instance) any {
	return nil
}
func (self *WorldRoot) UnregisterCollisionGroup(name string) any {
	return nil
}
func (self *WrapDeformer) SetCageMeshContent(content string, cageOrigin CoordinateFrame) any {
	return nil
}
func (self *WrapDeformer) CreateEditableMeshAsync() *EditableMesh {
	return nil
}
func (self *WrapDeformer) GetDeformedCFrameAsync(originalCFrame CFrame) CFrame {
	return CFrame{}
}
func (self *WrapLayer) BeginReferenceFaceBindingPreview() int {
	return 0
}
func (self *WrapLayer) CancelReferenceFaceBindingPreview(previewToken int) bool {
	return false
}
func (self *WrapLayer) PreviewReferenceFaceBindingBatch(previewToken int, operations []any) bool {
	return false
}
func (self *WrapTarget) CreateTextureInCageSpaceAsync(texture *EditableImage, options map[string]any) *EditableImage {
	return nil
}
func (self *WrapTarget) CreateTextureInTargetSpaceAsync(texture *EditableImage, wrapTextureTransfer *WrapTextureTransfer) *EditableImage {
	return nil
}
func (self *WrapTextureTransfer) PrepareProjectionMeshDataAsync() any {
	return nil
}
