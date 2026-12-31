-- Compiled with roblox-go (rbxgoc)

local function WaveHeight(x, z, t)
	local w1 = math.sin(x * 0.45 + t * 1.8) * 1.4
	local w2 = math.cos(z * 0.35 - t * 1.2) * 1.1
	local w3 = math.sin((x + z) * 0.25 + t) * 0.6
	return w1 + w2 + w3
end

local function SmoothStep(edge0, edge1, x)
	local t = (x - edge0) / (edge1 - edge0)
	if t < 0 then
		t = 0
	elseif t > 1 then
		t = 1
	end
	return t * t * (3 - 2 * t)
end

local function Normalize01(val, minVal, maxVal)
	local t = (val - minVal) / (maxVal - minVal)
	if t < 0 then
		return 0
	end
	if t > 1 then
		return 1
	end
	return t
end


return {
	WaveHeight = WaveHeight,
	SmoothStep = SmoothStep,
	Normalize01 = Normalize01,
}
