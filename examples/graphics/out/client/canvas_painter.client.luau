-- Compiled with roblox-go (rbxgoc)

local RadarCanvas = {}
RadarCanvas.__index = RadarCanvas
function RadarCanvas.new(props)
	local self = setmetatable({}, RadarCanvas)
	props = props or {}
	self.Image = if props.Image ~= nil then props.Image else nil
	self.Size = if props.Size ~= nil then props.Size else 0
	self.Center = if props.Center ~= nil then props.Center else nil
	self.Angle = if props.Angle ~= nil then props.Angle else 0
	return self
end


function RadarCanvas:ClearAndDrawRings()
	local rc = self
	local bg = Color3.fromRGB(10, 18, 28)
	local gridColor = Color3.fromRGB(28, 180, 120)
	local combine = Enum.ImageCombineType.Overwrite
	local aa = Enum.AntiAliasing.Enabled
	local alpha = Enum.ImageAlphaType.Default
	rc.Image:DrawRectangle(Vector2.new(0, 0), Vector2.new((rc.Size), (rc.Size)), bg, 0, combine, alpha)
	do
		local ring = 1
		while ring <= 4 do
			local radius = ring * 26
			rc.Image:DrawCircle(rc.Center, radius, gridColor, 0.45, combine, aa, alpha)
			ring += 1
		end
	end
	local maxCoord = (rc.Size - 1)
	local half = (rc.Size) / 2
	rc.Image:DrawLine(Vector2.new(0, half), Vector2.new(maxCoord, half), gridColor, 0.6, combine, aa, alpha)
	rc.Image:DrawLine(Vector2.new(half, 0), Vector2.new(half, maxCoord), gridColor, 0.6, combine, aa, alpha)
end

function RadarCanvas:DrawSweep(dt)
	local rc = self
	rc.Angle += dt * 2.2
	local sweepColor = Color3.fromRGB(70, 255, 165)
	local combine = Enum.ImageCombineType.AlphaBlend
	local aa = Enum.AntiAliasing.Enabled
	local alpha = Enum.ImageAlphaType.Default
	local lenR = (rc.Size) * 0.45
	local x2 = rc.Center.X + math.cos(rc.Angle) * lenR
	local y2 = rc.Center.Y + math.sin(rc.Angle) * lenR
	rc.Image:DrawLine(rc.Center, Vector2.new(x2, y2), sweepColor, 0, combine, aa, alpha)
	local tx = rc.Center.X + math.cos(rc.Angle - 0.18) * lenR
	local ty = rc.Center.Y + math.sin(rc.Angle - 0.18) * lenR
	rc.Image:DrawLine(rc.Center, Vector2.new(tx, ty), sweepColor, 0.55, combine, aa, alpha)
	rc.Image:DrawCircle(Vector2.new(x2, y2), 6, sweepColor, 0.15, combine, aa, alpha)
end

local function main()
	local canvasSize = 256

	local as = game:GetService("AssetService")
	local img = nil

	local ok, err = pcall(function()
		img = as:CreateEditableImage({ ["Size"] = Vector2.new(canvasSize, canvasSize) })
	end)
	if not ok then
		warn("EditableImage unavailable (enable 'Allow Mesh / Image APIs' in Game Settings):", err)
		return
	end
	local radar = RadarCanvas.new({ Image = img, Size = canvasSize, Center = Vector2.new(canvasSize // 2, canvasSize // 2) })
	radar:ClearAndDrawRings()
	local localPlayer = game:GetService("Players").LocalPlayer
	local playerGui = localPlayer:WaitForChild("PlayerGui")
	local gui = Instance.new("ScreenGui")
	gui.Name = "GoRadarHUD"
	gui.Parent = playerGui
	local label = Instance.new("ImageLabel")
	label.Name = "RadarImage"
	label.Parent = gui
	local ui = nil

	_ = ui
	local okGui, errGui = pcall(function()
		label:SetAttribute("Note", "Driven by roblox-go EditableImage")
		local lblAny = label

		local lbl = lblAny
		lbl.Position = UDim2.new(0, 20, 0, 20)
		lbl.Size = UDim2.new(0, canvasSize, 0, canvasSize)
		lbl.ImageContent = Content.fromObject(img)
	end)
	if not okGui then
		warn("Failed to mount RadarImage:", errGui)
	end
	print("Initialized EditableImage radar canvas:", canvasSize, "x", canvasSize)
	local rs = game:GetService("RunService")
	rs.RenderStepped:Connect(function(dt)
		radar:ClearAndDrawRings()
		radar:DrawSweep(dt)
	end)
end


main()
