-- Compiled with roblox-go (rbxgoc)
local RuntimeLib = require(game:GetService("ReplicatedStorage"):WaitForChild("include"):WaitForChild("RuntimeLib"))

local FlagNone = 0
local FlagCanMove = bit32.lshift(1, 0)
local FlagCanJump = bit32.lshift(1, 1)
local FlagCanBuild = bit32.lshift(1, 2)
local FlagAdmin = bit32.lshift(1, 3)
local FlagGodMode = bit32.lshift(1, 4)

local function HasFlag(mask, flag)
	return (bit32.band(mask, flag)) ~= 0
end

local function ToggleFlag(mask, flag)
	return bit32.bxor(mask, flag)
end

local function ClearFlag(mask, flag)
	return bit32.band(mask, bit32.bnot(flag))
end

local function PackRGBA(r, g, b, a)
	return bit32.bor(bit32.bor(bit32.bor((bit32.lshift((bit32.band(r, 0xFF)), 24)), (bit32.lshift((bit32.band(g, 0xFF)), 16))), (bit32.lshift((bit32.band(b, 0xFF)), 8))), (bit32.band(a, 0xFF)))
end

local function UnpackRGBA(packed)
	local r = 0
	local g = 0
	local b = 0
	local a = 0
	r = bit32.band((bit32.rshift(packed, 24)), 0xFF)
	g = bit32.band((bit32.rshift(packed, 16)), 0xFF)
	b = bit32.band((bit32.rshift(packed, 8)), 0xFF)
	a = bit32.band(packed, 0xFF)
	return r, g, b, a
end

local function XorShift32(state)
	local x = state
	x = bit32.bxor(x, bit32.lshift(x, 13))
	x = bit32.bxor(x, bit32.rshift(x, 17))
	x = bit32.bxor(x, bit32.lshift(x, 5))
	return bit32.band(x, 0x7FFFFFFF)
end

local function HashString(s)
	local h = 2166136261
	for _, r in RuntimeLib.rangeString(s) do
		h = bit32.bxor(h, (r))
		h = bit32.band((h * 16777619), 0x7FFFFFFF)
	end
	return h
end

local function main()
	local perms = bit32.bor(bit32.bor(FlagCanMove, FlagCanJump), FlagCanBuild)
	print("[BitTest] initial CanBuild:", HasFlag(perms, FlagCanBuild), "Admin:", HasFlag(perms, FlagAdmin))
	perms = ToggleFlag(perms, FlagAdmin)
	print("[BitTest] after toggle Admin:", HasFlag(perms, FlagAdmin))
	perms = ClearFlag(perms, FlagCanBuild)
	print("[BitTest] after clear CanBuild:", HasFlag(perms, FlagCanBuild))
	local packed = PackRGBA(80, 210, 255, 255)
	local r, g, b, a = UnpackRGBA(packed)
	print(string.format("[BitTest] PackRGBA -> %d | Unpack -> (%d, %d, %d, %d)\n", packed, r, g, b, a))
	local seed = 1337
	local seq = {}
	for _ = 0, (5) - 1 do
		seed = XorShift32(seed)
		seq = RuntimeLib.append(seq, seed)
	end
	print("[BitTest] XorShift32:", seq[(0) + 1], seq[(1) + 1], seq[(2) + 1], seq[(3) + 1], seq[(4) + 1])
	print("[BitTest] Hash('roblox-go'):", HashString("roblox-go"))
end


main()
