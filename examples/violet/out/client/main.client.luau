-- Compiled with roblox-go (rbxgoc)
local RuntimeLib = require(game:GetService("ReplicatedStorage"):WaitForChild("include"):WaitForChild("RuntimeLib"))

local HUDController = {}
HUDController.__index = HUDController
function HUDController.new(props)
	local self = setmetatable({}, HUDController)
	props = props or {}
	return self
end


function HUDController:OnStart()
	local c = self
	local coinAdded = RuntimeLib.violet.event("CoinAdded")
	local buyItem = RuntimeLib.violet.func("BuyItem")
	coinAdded:OnClient(function(amount)
		print("Coins updated:", amount)
	end)
	local ok = buyItem:InvokeServer("GoldenSword")
	print("Purchase ok:", ok)
end

local function main()
	RuntimeLib.violet.registerController("HUDController", HUDController.new())
	RuntimeLib.violet.start()
end


main()
