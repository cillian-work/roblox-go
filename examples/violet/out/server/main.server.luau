-- Compiled with roblox-go (rbxgoc)
local RuntimeLib = require(game:GetService("ReplicatedStorage"):WaitForChild("include"):WaitForChild("RuntimeLib"))

local CoinService = {}
CoinService.__index = CoinService
function CoinService.new(props)
	local self = setmetatable({}, CoinService)
	props = props or {}
	self.Balances = if props.Balances ~= nil then props.Balances else {}
	return self
end


function CoinService:OnInit()
	local s = self
	s.Balances = {}
	print("[CoinService] initialized")
end

function CoinService:OnStart()
	local s = self
	local coinAdded = RuntimeLib.violet.event("CoinAdded")
	local buyItem = RuntimeLib.violet.func("BuyItem")
	buyItem:OnServer(function(player, item)
		print(player.DisplayName, "buying:", item)
		coinAdded:Fire(player, 10)
		return true
	end)
	print("[CoinService] started")
end

local SpinComponent = {}
SpinComponent.__index = SpinComponent
function SpinComponent.new(props)
	local self = setmetatable({}, SpinComponent)
	props = props or {}
	self.Target = if props.Target ~= nil then props.Target else nil
	return self
end


function SpinComponent:OnStart()
	local c = self
	print("SpinComponent attached to:", c.Target.Name)
end

function SpinComponent:Destroy()
	local c = self
	print("SpinComponent detached from:", c.Target.Name)
end

local function main()
	RuntimeLib.violet.registerService("CoinService", CoinService.new())
	RuntimeLib.violet.registerComponent("SpinningCoin", function(inst)
		return SpinComponent.new({ Target = inst })
	end)
	RuntimeLib.violet.start()
end


main()
