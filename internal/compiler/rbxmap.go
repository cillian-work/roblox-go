package compiler

import (
	"fmt"
	"strings"
)

var robloxColonMethods = map[string]bool{

	"FindFirstChild":            true,
	"FindFirstChildOfClass":     true,
	"FindFirstChildWhichIsA":    true,
	"FindFirstAncestor":         true,
	"FindFirstAncestorOfClass":  true,
	"WaitForChild":              true,
	"Clone":                     true,
	"Destroy":                   true,
	"ClearAllChildren":          true,
	"IsA":                       true,
	"IsDescendantOf":            true,
	"IsAncestorOf":              true,
	"GetChildren":               true,
	"GetDescendants":            true,
	"GetAttribute":              true,
	"SetAttribute":              true,
	"GetAttributes":             true,
	"GetAttributeChangedSignal": true,
	"GetPropertyChangedSignal":  true,
	"GetFullName":               true,
	"AddTag":                    true,
	"RemoveTag":                 true,
	"HasTag":                    true,
	"GetTags":                   true,
	"GetTagged":                 true,
	"GetInstanceAddedSignal":    true,
	"GetInstanceRemovedSignal":  true,

	"Connect":         true,
	"ConnectParallel": true,
	"Once":            true,
	"Wait":            true,
	"Disconnect":      true,

	"GetService":            true,
	"IsLoaded":              true,
	"BindToClose":           true,
	"Raycast":               true,
	"GetPartBoundsInBox":    true,
	"GetPartBoundsInRadius": true,
	"GetPartsInPart":        true,
	"GetServerTimeNow":      true,

	"GetPlayers":             true,
	"GetPlayerByUserId":      true,
	"GetPlayerFromCharacter": true,
	"GetUserIdFromNameAsync": true,
	"GetNameFromUserIdAsync": true,
	"Kick":                   true,
	"LoadCharacter":          true,
	"DistanceFromCharacter":  true,
	"IsFriendsWith":          true,
	"GetRankInGroup":         true,
	"GetRoleInGroup":         true,
	"GetTeams":               true,

	"ApplyImpulse":         true,
	"ApplyAngularImpulse":  true,
	"GetTouchingParts":     true,
	"GetMass":              true,
	"SetNetworkOwner":      true,
	"GetNetworkOwner":      true,
	"PivotTo":              true,
	"GetPivot":             true,
	"SetPrimaryPartCFrame": true,
	"GetPrimaryPartCFrame": true,
	"MoveTo":               true,
	"GetBoundingBox":       true,
	"GetExtentsSize":       true,
	"ScaleTo":              true,
	"GetScale":             true,

	"TakeDamage":                true,
	"Move":                      true,
	"ChangeState":               true,
	"GetState":                  true,
	"EquipTool":                 true,
	"UnequipTools":              true,
	"LoadAnimation":             true,
	"GetPlayingAnimationTracks": true,
	"Play":                      true,
	"Stop":                      true,
	"Pause":                     true,
	"Resume":                    true,
	"Cancel":                    true,
	"AdjustSpeed":               true,

	"ScreenPointToRay":     true,
	"ViewportPointToRay":   true,
	"WorldToScreenPoint":   true,
	"WorldToViewportPoint": true,

	"FireServer":     true,
	"FireClient":     true,
	"FireAllClients": true,
	"InvokeServer":   true,
	"InvokeClient":   true,
	"Fire":           true,
	"FireAll":        true,
	"OnServer":       true,
	"OnClient":       true,
	"Use":            true,
	"RateLimit":      true,
	"Invoke":         true,
	"Get":            true,
	"Set":            true,
	"Subscribe":      true,

	"IsServer":             true,
	"IsClient":             true,
	"IsStudio":             true,
	"IsRunning":            true,
	"BindToRenderStep":     true,
	"UnbindFromRenderStep": true,
	"IsKeyDown":            true,
	"GetMouseLocation":     true,
	"GetFocusedTextBox":    true,
	"BindAction":           true,
	"UnbindAction":         true,

	"Create":        true,
	"GetValue":      true,
	"TweenPosition": true,
	"TweenSize":     true,
	"GetGuiInset":   true,

	"JSONEncode":          true,
	"JSONDecode":          true,
	"GenerateGUID":        true,
	"UrlEncode":           true,
	"GetAsync":            true,
	"SetAsync":            true,
	"UpdateAsync":         true,
	"RemoveAsync":         true,
	"IncrementAsync":      true,
	"PostAsync":           true,
	"RequestAsync":        true,
	"GetDataStore":        true,
	"GetOrderedDataStore": true,
	"GetGlobalDataStore":  true,
	"GetSortedAsync":      true,

	"UserOwnsGamePassAsync":       true,
	"PromptGamePassPurchase":      true,
	"PromptProductPurchase":       true,
	"GetProductInfo":              true,
	"PlayLocalSound":              true,
	"AddItem":                     true,
	"Teleport":                    true,
	"TeleportAsync":               true,
	"PublishAsync":                true,
	"SubscribeAsync":              true,
	"FilterStringAsync":           true,
	"GetTextSize":                 true,
	"CreatePath":                  true,
	"RegisterCollisionGroup":      true,
	"CollisionGroupSetCollidable": true,
	"AwardBadge":                  true,
	"UserHasBadgeAsync":           true,
	"GetGroupInfoAsync":           true,
	"Emit":                        true,

	"Dot":                 true,
	"Cross":               true,
	"Lerp":                true,
	"Abs":                 true,
	"Floor":               true,
	"Ceil":                true,
	"Sign":                true,
	"FuzzyEq":             true,
	"Angle":               true,
	"Inverse":             true,
	"PointToWorldSpace":   true,
	"PointToObjectSpace":  true,
	"VectorToWorldSpace":  true,
	"VectorToObjectSpace": true,
	"ToWorldSpace":        true,
	"ToObjectSpace":       true,
	"ToEulerAnglesXYZ":    true,
	"ToOrientation":       true,
	"ToHSV":               true,
	"ToHex":               true,
	"ClosestPoint":        true,
	"Distance":            true,
	"AddToFilter":         true,
	"NextNumber":          true,
	"NextInteger":         true,
	"NextUnitVector":      true,
	"FormatUniversalTime": true,
	"FormatLocalTime":     true,
	"ToIsoDate":           true,
}

var rbxTypedServiceGetters = map[string]string{
	"Players":                "Players",
	"ReplicatedStorage":      "ReplicatedStorage",
	"ServerStorage":          "ServerStorage",
	"ServerScriptService":    "ServerScriptService",
	"StarterGui":             "StarterGui",
	"StarterPack":            "StarterPack",
	"StarterPlayer":          "StarterPlayer",
	"RunService":             "RunService",
	"UserInputService":       "UserInputService",
	"TweenService":           "TweenService",
	"HttpService":            "HttpService",
	"DataStoreService":       "DataStoreService",
	"CollectionService":      "CollectionService",
	"MarketplaceService":     "MarketplaceService",
	"Lighting":               "Lighting",
	"SoundService":           "SoundService",
	"Debris":                 "Debris",
	"Teams":                  "Teams",
	"TeleportService":        "TeleportService",
	"MessagingService":       "MessagingService",
	"ContextActionService":   "ContextActionService",
	"TextService":            "TextService",
	"PathfindingService":     "PathfindingService",
	"PhysicsService":         "PhysicsService",
	"BadgeService":           "BadgeService",
	"GroupService":           "GroupService",
	"GuiService":             "GuiService",
	"ProximityPromptService": "ProximityPromptService",
	"AssetService":           "AssetService",
}

func isBuiltinImport(path string) bool {
	switch path {
	case "fmt", "math", "math/rand", "strings", "strconv", "sort", "time", "errors",
		"encoding/json", "maps", "slices", "log", "unicode/utf8", "bytes", "regexp":
		return true
	}
	return path == "rbx" || strings.HasSuffix(path, "/pkg/rbx") || strings.HasSuffix(path, "/rbx") ||
		path == "rbxapi" || strings.HasSuffix(path, "/pkg/rbxapi") || strings.HasSuffix(path, "/rbxapi") ||
		path == "violet" || strings.HasSuffix(path, "/pkg/violet") || strings.HasSuffix(path, "/violet")
}

func (e *emitter) mapPackageSelector(pkg, name string) (string, bool) {
	path, imported := e.imports[pkg]
	if !imported {
		return "", false
	}
	switch {
	case path == "rbx" || strings.HasSuffix(path, "/pkg/rbx") || strings.HasSuffix(path, "/rbx") ||
		path == "rbxapi" || strings.HasSuffix(path, "/pkg/rbxapi") || strings.HasSuffix(path, "/rbxapi"):
		switch name {
		case "Game":
			return "game", true
		case "Workspace":
			return "workspace", true
		case "Script":
			return "script", true
		case "Enum":
			return "Enum", true
		case "Vector3Zero":
			return "Vector3.zero", true
		case "Vector3One":
			return "Vector3.one", true
		case "Vector3XAxis":
			return "Vector3.xAxis", true
		case "Vector3YAxis":
			return "Vector3.yAxis", true
		case "Vector3ZAxis":
			return "Vector3.zAxis", true
		case "Vector2Zero":
			return "Vector2.zero", true
		case "Vector2One":
			return "Vector2.one", true
		case "Vector2XAxis":
			return "Vector2.xAxis", true
		case "Vector2YAxis":
			return "Vector2.yAxis", true
		case "CFrameIdentity":
			return "CFrame.identity", true
		}
	case path == "math":
		switch name {
		case "Pi":
			return "math.pi", true
		case "MaxFloat64":
			return "math.huge", true
		case "Inf":
			return "math.huge", true
		}
	case path == "time":
		switch name {
		case "Second":
			return "1", true
		case "Millisecond":
			return "0.001", true
		case "Minute":
			return "60", true
		case "Hour":
			return "3600", true
		}
	}
	return "", false
}

func (e *emitter) mapPackageCall(pkg, fn string, args []string) (string, bool) {
	path, imported := e.imports[pkg]
	if !imported {
		return "", false
	}
	argStr := strings.Join(args, ", ")

	switch {
	case path == "rbx" || strings.HasSuffix(path, "/pkg/rbx") || strings.HasSuffix(path, "/rbx") ||
		path == "rbxapi" || strings.HasSuffix(path, "/pkg/rbxapi") || strings.HasSuffix(path, "/rbxapi"):
		if serviceName, ok := rbxTypedServiceGetters[fn]; ok {
			return fmt.Sprintf(`game:GetService(%q)`, serviceName), true
		}
		switch fn {

		case "GetService":
			return fmt.Sprintf("game:GetService(%s)", argStr), true
		case "NewInstance":
			return fmt.Sprintf("Instance.new(%s)", argStr), true
		case "Print":
			return fmt.Sprintf("print(%s)", argStr), true
		case "Warn":
			return fmt.Sprintf("warn(%s)", argStr), true
		case "Error":
			return fmt.Sprintf("error(%s)", argStr), true
		case "Assert":
			return fmt.Sprintf("assert(%s)", argStr), true
		case "Tick":
			return "tick()", true
		case "Time":
			return "time()", true
		case "ElapsedTime":
			return "elapsedTime()", true
		case "Clock":
			return "os.clock()", true
		case "TypeOf":
			return fmt.Sprintf("typeof(%s)", argStr), true
		case "ToString":
			return fmt.Sprintf("tostring(%s)", argStr), true
		case "ToNumber":
			return fmt.Sprintf("tonumber(%s)", argStr), true
		case "PCall":
			return fmt.Sprintf("pcall(%s)", argStr), true
		case "XPCall":
			return fmt.Sprintf("xpcall(%s)", argStr), true
		case "Require":
			return fmt.Sprintf("require(%s)", argStr), true
		case "ContentFromObject":
			return fmt.Sprintf("Content.fromObject(%s)", argStr), true

		case "Wait":
			return fmt.Sprintf("task.wait(%s)", argStr), true
		case "Spawn":
			return fmt.Sprintf("task.spawn(%s)", argStr), true
		case "Defer":
			return fmt.Sprintf("task.defer(%s)", argStr), true
		case "Delay":
			return fmt.Sprintf("task.delay(%s)", argStr), true
		case "Cancel":
			return fmt.Sprintf("task.cancel(%s)", argStr), true
		case "Synchronize":
			return "task.synchronize()", true
		case "Desynchronize":
			return "task.desynchronize()", true

		case "NewVector3":
			return fmt.Sprintf("Vector3.new(%s)", argStr), true
		case "NewVector2":
			return fmt.Sprintf("Vector2.new(%s)", argStr), true
		case "NewCFrame":
			return fmt.Sprintf("CFrame.new(%s)", argStr), true
		case "CFrameAngles":
			return fmt.Sprintf("CFrame.Angles(%s)", argStr), true
		case "CFrameLookAt":
			return fmt.Sprintf("CFrame.lookAt(%s)", argStr), true
		case "CFrameFromEulerAnglesXYZ":
			return fmt.Sprintf("CFrame.fromEulerAnglesXYZ(%s)", argStr), true
		case "CFrameFromAxisAngle":
			return fmt.Sprintf("CFrame.fromAxisAngle(%s)", argStr), true
		case "NewColor3":
			return fmt.Sprintf("Color3.new(%s)", argStr), true
		case "Color3RGB":
			return fmt.Sprintf("Color3.fromRGB(%s)", argStr), true
		case "Color3HSV":
			return fmt.Sprintf("Color3.fromHSV(%s)", argStr), true
		case "Color3Hex":
			return fmt.Sprintf("Color3.fromHex(%s)", argStr), true
		case "NewBrickColor":
			return fmt.Sprintf("BrickColor.new(%s)", argStr), true
		case "BrickColorRandom":
			return "BrickColor.random()", true
		case "NewUDim":
			return fmt.Sprintf("UDim.new(%s)", argStr), true
		case "NewUDim2":
			return fmt.Sprintf("UDim2.new(%s)", argStr), true
		case "UDim2FromScale":
			return fmt.Sprintf("UDim2.fromScale(%s)", argStr), true
		case "UDim2FromOffset":
			return fmt.Sprintf("UDim2.fromOffset(%s)", argStr), true
		case "NewRect":
			return fmt.Sprintf("Rect.new(%s)", argStr), true
		case "NewRay":
			return fmt.Sprintf("Ray.new(%s)", argStr), true
		case "NewRegion3":
			return fmt.Sprintf("Region3.new(%s)", argStr), true
		case "NewNumberRange":
			return fmt.Sprintf("NumberRange.new(%s)", argStr), true
		case "NewNumberSequence":
			return fmt.Sprintf("NumberSequence.new(%s)", argStr), true
		case "NewColorSequence":
			return fmt.Sprintf("ColorSequence.new(%s)", argStr), true
		case "NewTweenInfo":
			return fmt.Sprintf("TweenInfo.new(%s)", argStr), true
		case "NewRaycastParams":
			return "RaycastParams.new()", true
		case "NewOverlapParams":
			return "OverlapParams.new()", true
		case "NewRandom":
			return fmt.Sprintf("Random.new(%s)", argStr), true
		case "NewPhysicalProperties":
			return fmt.Sprintf("PhysicalProperties.new(%s)", argStr), true
		case "DateTimeNow":
			return "DateTime.now()", true
		case "DateTimeFromUnixTimestamp":
			return fmt.Sprintf("DateTime.fromUnixTimestamp(%s)", argStr), true
		case "DateTimeFromUnixTimestampMillis":
			return fmt.Sprintf("DateTime.fromUnixTimestampMillis(%s)", argStr), true
		case "DateTimeFromIsoDate":
			return fmt.Sprintf("DateTime.fromIsoDate(%s)", argStr), true
		}

	case path == "violet" || strings.HasSuffix(path, "/pkg/violet") || strings.HasSuffix(path, "/violet"):
		e.needsRuntime = true
		switch fn {
		case "NewEvent":
			return fmt.Sprintf("RuntimeLib.violet.event(%s)", argStr), true
		case "NewUnreliableEvent":
			return fmt.Sprintf("RuntimeLib.violet.unreliableEvent(%s)", argStr), true
		case "NewFunction":
			return fmt.Sprintf("RuntimeLib.violet.func(%s)", argStr), true
		case "NewStore":
			return fmt.Sprintf("RuntimeLib.violet.store(%s)", argStr), true
		case "RegisterService":
			return fmt.Sprintf("RuntimeLib.violet.registerService(%s)", argStr), true
		case "RegisterServiceWithDeps":
			return fmt.Sprintf("RuntimeLib.violet.registerServiceWithDeps(%s)", argStr), true
		case "RegisterController":
			return fmt.Sprintf("RuntimeLib.violet.registerController(%s)", argStr), true
		case "Get":
			return fmt.Sprintf("RuntimeLib.violet.get(%s)", argStr), true
		case "RegisterComponent":
			return fmt.Sprintf("RuntimeLib.violet.registerComponent(%s)", argStr), true
		case "Start":
			return "RuntimeLib.violet.start()", true
		}

	case path == "fmt":
		switch fn {
		case "Println", "Print":
			return fmt.Sprintf("print(%s)", argStr), true
		case "Sprintf":
			return fmt.Sprintf("string.format(%s)", argStr), true
		case "Printf":
			return fmt.Sprintf("print(string.format(%s))", argStr), true
		case "Errorf":
			return fmt.Sprintf("string.format(%s)", argStr), true
		}

	case path == "errors":
		switch fn {
		case "New":
			return argStr, true
		}

	case path == "math":
		switch fn {
		case "Abs", "Sqrt", "Floor", "Ceil", "Sin", "Cos", "Tan", "Asin", "Acos", "Atan", "Min", "Max", "Exp", "Log", "Pow", "Round":
			return fmt.Sprintf("math.%s(%s)", strings.ToLower(fn), argStr), true
		case "Atan2":
			return fmt.Sprintf("math.atan2(%s)", argStr), true
		case "Mod":
			return fmt.Sprintf("math.fmod(%s)", argStr), true
		case "Log10":
			return fmt.Sprintf("math.log10(%s)", argStr), true
		case "Signbit":
			if len(args) == 1 {
				return fmt.Sprintf("(%s < 0)", args[0]), true
			}
		}

	case path == "strings":
		switch fn {
		case "ToUpper":
			return fmt.Sprintf("string.upper(%s)", argStr), true
		case "ToLower":
			return fmt.Sprintf("string.lower(%s)", argStr), true
		case "Split":
			return fmt.Sprintf("string.split(%s)", argStr), true
		case "Join":
			return fmt.Sprintf("table.concat(%s)", argStr), true
		case "Repeat":
			return fmt.Sprintf("string.rep(%s)", argStr), true
		case "Contains":
			e.needsRuntime = true
			return fmt.Sprintf("RuntimeLib.strContains(%s)", argStr), true
		case "HasPrefix":
			e.needsRuntime = true
			return fmt.Sprintf("RuntimeLib.strHasPrefix(%s)", argStr), true
		case "HasSuffix":
			e.needsRuntime = true
			return fmt.Sprintf("RuntimeLib.strHasSuffix(%s)", argStr), true
		case "TrimSpace":
			e.needsRuntime = true
			return fmt.Sprintf("RuntimeLib.strTrimSpace(%s)", argStr), true
		case "ReplaceAll":
			e.needsRuntime = true
			return fmt.Sprintf("RuntimeLib.strReplaceAll(%s)", argStr), true
		case "Index":
			e.needsRuntime = true
			return fmt.Sprintf("RuntimeLib.strIndex(%s)", argStr), true
		}

	case path == "strconv":
		switch fn {
		case "Itoa":
			return fmt.Sprintf("tostring(%s)", argStr), true
		case "Atoi":
			e.needsRuntime = true
			return fmt.Sprintf("RuntimeLib.atoi(%s)", argStr), true
		case "ParseFloat":
			e.needsRuntime = true
			return fmt.Sprintf("RuntimeLib.parseFloat(%s)", argStr), true
		case "FormatBool":
			return fmt.Sprintf("tostring(%s)", argStr), true
		}

	case path == "sort":
		switch fn {
		case "Ints", "Float64s", "Strings":
			return fmt.Sprintf("table.sort(%s)", argStr), true
		case "Slice":
			e.needsRuntime = true
			return fmt.Sprintf("RuntimeLib.sortSlice(%s)", argStr), true
		}

	case path == "slices":
		switch fn {
		case "Contains":
			return fmt.Sprintf("(table.find(%s) ~= nil)", argStr), true
		case "Index":
			e.needsRuntime = true
			return fmt.Sprintf("RuntimeLib.sliceIndex(%s)", argStr), true
		case "Clone":
			return fmt.Sprintf("table.clone(%s)", argStr), true
		case "Sort":
			return fmt.Sprintf("table.sort(%s)", argStr), true
		}

	case path == "maps":
		switch fn {
		case "Clone":
			return fmt.Sprintf("table.clone(%s)", argStr), true
		case "Clear":
			return fmt.Sprintf("table.clear(%s)", argStr), true
		case "Keys":
			e.needsRuntime = true
			return fmt.Sprintf("RuntimeLib.mapKeys(%s)", argStr), true
		case "Values":
			e.needsRuntime = true
			return fmt.Sprintf("RuntimeLib.mapValues(%s)", argStr), true
		}

	case path == "time":
		switch fn {
		case "Sleep":
			return fmt.Sprintf("task.wait(%s)", argStr), true
		case "Now":
			return "os.clock()", true
		}

	case path == "encoding/json":
		switch fn {
		case "Marshal":
			e.needsRuntime = true
			return fmt.Sprintf("RuntimeLib.jsonEncode(%s)", argStr), true
		case "Unmarshal":
			e.needsRuntime = true
			return fmt.Sprintf("RuntimeLib.jsonDecode(%s)", argStr), true
		}

	case path == "math/rand":
		switch fn {
		case "Intn":
			if len(args) == 1 {
				return fmt.Sprintf("math.random(0, (%s) - 1)", args[0]), true
			}
		case "Float64":
			return "math.random()", true
		case "Int":
			return "math.random(0, 2147483647)", true
		}

	case path == "log":
		switch fn {
		case "Println", "Print":
			return fmt.Sprintf("print(%s)", argStr), true
		case "Printf":
			return fmt.Sprintf("print(string.format(%s))", argStr), true
		case "Fatal", "Fatalln":
			return fmt.Sprintf("error(%s)", argStr), true
		case "Fatalf":
			return fmt.Sprintf("error(string.format(%s))", argStr), true
		}

	case path == "unicode/utf8":
		switch fn {
		case "RuneCountInString":
			return fmt.Sprintf("(utf8.len(%s) or 0)", argStr), true
		}

	case path == "bytes":
		switch fn {
		case "Join":
			return fmt.Sprintf("table.concat(%s)", argStr), true
		case "Contains":
			e.needsRuntime = true
			return fmt.Sprintf("RuntimeLib.strContains(%s)", argStr), true
		}

	case path == "regexp":
		switch fn {
		case "MatchString":
			if len(args) == 2 {
				return fmt.Sprintf("(string.match(%s, %s) ~= nil)", args[1], args[0]), true
			}
		}
	}

	return "", false
}
