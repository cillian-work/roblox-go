-- Compiled with roblox-go (rbxgoc)

local function Clamp(v, min, max)
	return math.max(min, math.min(max, v))
end

local function Greeting(name)
	return "Welcome, " .. name .. "!"
end


return {
	Clamp = Clamp,
	Greeting = Greeting,
}
