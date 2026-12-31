-- Compiled with roblox-go (rbxgoc)
local RuntimeLib = require(game:GetService("ReplicatedStorage"):WaitForChild("include"):WaitForChild("RuntimeLib"))

local PlayerData = {}
PlayerData.__index = PlayerData
function PlayerData.new(props)
	local self = setmetatable({}, PlayerData)
	props = props or {}
	self.Name = if props.Name ~= nil then props.Name else ""
	self.Score = if props.Score ~= nil then props.Score else 0
	return self
end


function PlayerData:AddScore(points)
	local p = self
	p.Score += points
	return p.Score
end

local function worker(label)
	task.wait(0.5)
	print("background task:", label)
end

local function main()
	print("roblox-go server started!")
	local p = PlayerData.new({ Name = "Builder", Score = 10 })
	p:AddScore(25)
	print(p.Name, "score:", p.Score)
	local part = Instance.new("Part")
	part.Name = "GoPart"
	part.Parent = workspace
	local players = game:GetService("Players")
	print("Players service:", players.Name)
	task.spawn(function()
		worker("init-map")
	end)
	local scores = { 10, 20, 30 }
	scores = RuntimeLib.append(scores, 40)
	for i, s in RuntimeLib.rangeSlice(scores) do
		print(i, s)
	end
end


main()
