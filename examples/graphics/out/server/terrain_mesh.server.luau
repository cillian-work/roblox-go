-- Compiled with roblox-go (rbxgoc)
local RuntimeLib = require(game:GetService("ReplicatedStorage"):WaitForChild("include"):WaitForChild("RuntimeLib"))

local WaveMesh = {}
WaveMesh.__index = WaveMesh
function WaveMesh.new(props)
	local self = setmetatable({}, WaveMesh)
	props = props or {}
	self.Mesh = if props.Mesh ~= nil then props.Mesh else nil
	self.VertIds = if props.VertIds ~= nil then props.VertIds else {}
	self.Grid = if props.Grid ~= nil then props.Grid else 0
	self.Spacing = if props.Spacing ~= nil then props.Spacing else 0
	return self
end


function WaveMesh:Build(t)
	local w = self
	for z = 0, (w.Grid) - 1 do
		for x = 0, (w.Grid) - 1 do
			local fx = (x) * w.Spacing
			local fz = (z) * w.Spacing
			local y = math.sin(fx * 0.35 + t) * 1.5 + math.cos(fz * 0.35 - t * 0.7) * 1.2
			local vid = w.Mesh:AddVertex(Vector3.new(fx, y, fz))
			w.VertIds = RuntimeLib.append(w.VertIds, vid)
			local norm = (y + 2.7) / 5.4
			local col = Color3.fromHSV(0.55 - norm * 0.35, 0.8, 0.95)
			w.Mesh:AddColor(col, 1.0)
		end
	end
	for z = 0, (w.Grid - 1) - 1 do
		for x = 0, (w.Grid - 1) - 1 do
			local i00 = w.VertIds[(z * w.Grid + x) + 1]
			local i10 = w.VertIds[(z * w.Grid + x + 1) + 1]
			local i01 = w.VertIds[((z + 1) * w.Grid + x) + 1]
			local i11 = w.VertIds[((z + 1) * w.Grid + x + 1) + 1]
			w.Mesh:AddTriangle(i00, i11, i10)
			w.Mesh:AddTriangle(i00, i01, i11)
			w.Mesh:AddTriangle(i00, i10, i11)
			w.Mesh:AddTriangle(i00, i11, i01)
		end
	end
end

local function main()
	local as = game:GetService("AssetService")
	local mesh = nil

	local ok, err = pcall(function()
		mesh = as:CreateEditableMesh({})
	end)
	if not ok then
		warn("EditableMesh unavailable (enable 'Allow Mesh / Image APIs' in Game Settings):", err)
		return
	end
	local wm = WaveMesh.new({ Mesh = mesh, VertIds = {}, Grid = 16, Spacing = 1.5 })
	wm:Build(0)
	local ok2, err2 = pcall(function()
		local mp = as:CreateMeshPartAsync(Content.fromObject(mesh), {})
		mp.Name = "GoWaveTerrain"
		mp.Anchored = true
		mp.Color = Color3.fromRGB(80, 210, 255)
		mp.Material = Enum.Material.SmoothPlastic
		mp.Size = Vector3.new(24, 6, 24)
		mp.Position = Vector3.new(0, 6, -16)
		mp.Parent = workspace
	end)
	if not ok2 then
		warn("Failed to create MeshPart from EditableMesh:", err2)
	else
		print("Mounted GoWaveTerrain MeshPart into Workspace at (-12, 8, -12)!")
	end
	print("Built procedural EditableMesh with", RuntimeLib.len(wm.VertIds), "vertices")
end


main()
