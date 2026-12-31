package compiler

const RuntimeLibSource = `-- Compiled with roblox-go (rbxgoc)

local HttpService = game:GetService("HttpService")

local RuntimeLib = {}

function RuntimeLib.import(scriptRef, ...)
	local current = scriptRef
	for i = 1, select("#", ...) do
		local segment = select(i, ...)
		if segment == ".." then
			current = current.Parent
		else
			current = current:WaitForChild(segment)
		end
	end
	return require(current)
end

function RuntimeLib.instanceof(obj, classOrName)
	if obj == nil then
		return false
	end
	if typeof(obj) == "Instance" and typeof(classOrName) == "string" then
		return obj:IsA(classOrName)
	end
	if typeof(obj) == "table" and typeof(classOrName) == "table" then
		local mt = getmetatable(obj)
		while mt ~= nil do
			if mt == classOrName then
				return true
			end
			mt = getmetatable(mt)
		end
	end
	return false
end

function RuntimeLib.len(value)
	local t = typeof(value)
	if t == "string" then
		return #value
	elseif t == "table" then
		if #value > 0 then
			return #value
		end
		local count = 0
		for _ in pairs(value) do
			count += 1
		end
		return count
	end
	return 0
end

function RuntimeLib.append(slice, ...)
	local result = table.clone(slice)
	for i = 1, select("#", ...) do
		table.insert(result, (select(i, ...)))
	end
	return result
end

function RuntimeLib.slice(value, low, high)
	local n = #value
	local startIdx = (low or 0) + 1
	local endIdx = if high ~= nil then high else n
	if typeof(value) == "string" then
		return string.sub(value, startIdx, endIdx)
	end
	local result = {}
	for i = startIdx, endIdx do
		table.insert(result, value[i])
	end
	return result
end

function RuntimeLib.sliceIndex(slice, value)
	local idx = table.find(slice, value)
	if idx == nil then
		return -1
	end
	return idx - 1
end

function RuntimeLib.copy(dst, src)
	local count = math.min(#dst, #src)
	for i = 1, count do
		dst[i] = src[i]
	end
	return count
end

function RuntimeLib.makeSlice(length, defaultValue)
	local result = table.create(length)
	if defaultValue ~= nil then
		for i = 1, length do
			result[i] = defaultValue
		end
	end
	return result
end

function RuntimeLib.mapKeys(m)
	local keys = {}
	for k in pairs(m) do
		table.insert(keys, k)
	end
	return keys
end

function RuntimeLib.mapValues(m)
	local values = {}
	for _, v in pairs(m) do
		table.insert(values, v)
	end
	return values
end

function RuntimeLib.deferRun(stack)
	for i = #stack, 1, -1 do
		stack[i]()
	end
end

local Channel = {}
Channel.__index = Channel

function RuntimeLib.makeChannel(capacity)
	local self = setmetatable({}, Channel)
	self._cap = capacity or 0
	self._queue = {}
	self._closed = false
	self._recvWaiters = {}
	self._sendWaiters = {}
	return self
end

function Channel:send(value)
	if self._closed then
		error("send on closed channel")
	end
	local receiver = table.remove(self._recvWaiters, 1)
	if receiver then
		task.spawn(receiver, value, true)
		return
	end
	if #self._queue < self._cap then
		table.insert(self._queue, value)
		return
	end
	local co = coroutine.running()
	table.insert(self._sendWaiters, { co = co, value = value })
	coroutine.yield()
end

function Channel:recv()
	if #self._queue > 0 then
		local value = table.remove(self._queue, 1)
		local sender = table.remove(self._sendWaiters, 1)
		if sender then
			table.insert(self._queue, sender.value)
			task.spawn(sender.co)
		end
		return value, true
	end
	local sender = table.remove(self._sendWaiters, 1)
	if sender then
		task.spawn(sender.co)
		return sender.value, true
	end
	if self._closed then
		return nil, false
	end
	local co = coroutine.running()
	table.insert(self._recvWaiters, co)
	return coroutine.yield()
end

function Channel:close()
	if self._closed then
		error("close of closed channel")
	end
	self._closed = true
	for _, co in ipairs(self._recvWaiters) do
		task.spawn(co, nil, false)
	end
	table.clear(self._recvWaiters)
end

function Channel:trySend(value)
	if self._closed then
		error("send on closed channel")
	end
	local receiver = table.remove(self._recvWaiters, 1)
	if receiver then
		task.spawn(receiver, value, true)
		return true
	end
	if #self._queue < self._cap then
		table.insert(self._queue, value)
		return true
	end
	return false
end

function Channel:tryRecv()
	if #self._queue > 0 then
		local value = table.remove(self._queue, 1)
		local sender = table.remove(self._sendWaiters, 1)
		if sender then
			table.insert(self._queue, sender.value)
			task.spawn(sender.co)
		end
		return true, value, true
	end
	local sender = table.remove(self._sendWaiters, 1)
	if sender then
		task.spawn(sender.co)
		return true, sender.value, true
	end
	if self._closed then
		return true, nil, false
	end
	return false, nil, false
end

function RuntimeLib.select(cases, defaultFn)
	while true do
		for _, c in ipairs(cases) do
			if c.kind == "recv" then
				local ready, val, ok = c.ch:tryRecv()
				if ready then
					c.fn(val, ok)
					return
				end
			elseif c.kind == "send" then
				if c.ch:trySend(c.value) then
					c.fn()
					return
				end
			end
		end
		if defaultFn ~= nil then
			defaultFn()
			return
		end
		task.wait()
	end
end

function RuntimeLib.strContains(s, substr)
	return string.find(s, substr, 1, true) ~= nil
end

function RuntimeLib.strIndex(s, substr)
	local idx = string.find(s, substr, 1, true)
	if idx == nil then
		return -1
	end
	return idx - 1
end

function RuntimeLib.strHasPrefix(s, prefix)
	return string.sub(s, 1, #prefix) == prefix
end

function RuntimeLib.strHasSuffix(s, suffix)
	if #suffix == 0 then
		return true
	end
	return string.sub(s, -#suffix) == suffix
end

function RuntimeLib.strTrimSpace(s)
	return (string.gsub(s, "^%s*(.-)%s*$", "%1"))
end

function RuntimeLib.strReplaceAll(s, old, new)
	local escaped = string.gsub(old, "([%(%)%.%%%+%-%*%?%[%]%^%$])", "%%%1")
	return (string.gsub(s, escaped, new))
end

function RuntimeLib.atoi(s)
	local n = tonumber(s)
	if n == nil then
		return 0, "invalid syntax: " .. tostring(s)
	end
	return math.floor(n), nil
end

function RuntimeLib.parseFloat(s)
	local n = tonumber(s)
	if n == nil then
		return 0, "invalid syntax: " .. tostring(s)
	end
	return n, nil
end

function RuntimeLib.sortSlice(slice, lessFn)
	table.sort(slice, function(a, b)
		local ia = table.find(slice, a) or 1
		local ib = table.find(slice, b) or 1
		return lessFn(ia - 1, ib - 1)
	end)
end

function RuntimeLib.jsonEncode(value)
	local ok, result = pcall(function()
		return HttpService:JSONEncode(value)
	end)
	if ok then
		return result, nil
	end
	return "", result
end

function RuntimeLib.jsonDecode(str)
	local ok, result = pcall(function()
		return HttpService:JSONDecode(str)
	end)
	if ok then
		return result, nil
	end
	return nil, result
end

function RuntimeLib.rangeSlice(slice)
	local i = 0
	local n = #slice
	return function()
		i += 1
		if i <= n then
			return i - 1, slice[i]
		end
		return nil
	end
end

function RuntimeLib.cloneStruct(s)
	if typeof(s) ~= "table" then
		return s
	end
	local copy = table.clone(s)
	local mt = getmetatable(s)
	if mt then
		setmetatable(copy, mt)
	end
	return copy
end

function RuntimeLib.rangeString(str)
	local items = {}
	for pos, code in utf8.codes(str) do
		table.insert(items, { pos - 1, code })
	end
	local i = 0
	return function()
		i += 1
		local pair = items[i]
		if pair then
			return pair[1], pair[2]
		end
		return nil
	end
end

local CollectionService = game:GetService("CollectionService")
local ReplicatedStorage = game:GetService("ReplicatedStorage")
local RunService = game:GetService("RunService")

local violet = {
	_registry = {},
	_deps = {},
	_order = {},
	_events = {},
	_functions = {},
	_components = {},
	_started = false,
}

local function getNetFolder()
	if RunService:IsServer() then
		local folder = ReplicatedStorage:FindFirstChild("__VioletNet")
		if not folder then
			folder = Instance.new("Folder")
			folder.Name = "__VioletNet"
			folder.Parent = ReplicatedStorage
		end
		return folder
	end
	return ReplicatedStorage:WaitForChild("__VioletNet")
end

local function getRemote(name, className)
	local folder = getNetFolder()
	if RunService:IsServer() then
		local existing = folder:FindFirstChild(name)
		if existing then
			return existing
		end
		local remote = Instance.new(className)
		remote.Name = name
		remote.Parent = folder
		return remote
	end
	return folder:WaitForChild(name)
end

local EventMT = {}
EventMT.__index = EventMT

function EventMT:Fire(player, payload)
	self._remote:FireClient(player, payload)
end

function EventMT:FireAll(payload)
	self._remote:FireAllClients(payload)
end

function EventMT:FireServer(payload)
	self._remote:FireServer(payload)
end

function EventMT:Use(fn)
	self._middleware = self._middleware or {}
	table.insert(self._middleware, fn)
	return self
end

function EventMT:RateLimit(minSeconds)
	local lastFired = {}
	return self:Use(function(player)
		local now = os.clock()
		local prev = lastFired[player]
		if prev ~= nil and (now - prev) < minSeconds then
			return false
		end
		lastFired[player] = now
		return true
	end)
end

function EventMT:OnServer(fn)
	return self._remote.OnServerEvent:Connect(function(player, payload)
		if self._middleware then
			for _, mw in ipairs(self._middleware) do
				if mw(player, payload) == false then
					return
				end
			end
		end
		fn(player, payload)
	end)
end

function EventMT:OnClient(fn)
	return self._remote.OnClientEvent:Connect(fn)
end

function violet.event(name)
	if violet._events[name] then
		return violet._events[name]
	end
	local obj = setmetatable({
		Name = name,
		_remote = getRemote(name, "RemoteEvent"),
	}, EventMT)
	violet._events[name] = obj
	return obj
end

function violet.unreliableEvent(name)
	if violet._events[name] then
		return violet._events[name]
	end
	local obj = setmetatable({
		Name = name,
		_remote = getRemote(name, "UnreliableRemoteEvent"),
	}, EventMT)
	violet._events[name] = obj
	return obj
end

local StoreMT = {}
StoreMT.__index = StoreMT

function violet.store(initial)
	return setmetatable({
		_value = initial,
		_subs = {},
	}, StoreMT)
end

function StoreMT:Get()
	return self._value
end

function StoreMT:Set(value)
	self._value = value
	for _, fn in ipairs(table.clone(self._subs)) do
		fn(value)
	end
end

function StoreMT:Subscribe(fn)
	table.insert(self._subs, fn)
	return function()
		local idx = table.find(self._subs, fn)
		if idx then
			table.remove(self._subs, idx)
		end
	end
end

local FuncMT = {}
FuncMT.__index = FuncMT

function FuncMT:InvokeServer(req)
	return self._remote:InvokeServer(req)
end

function FuncMT:InvokeClient(player, req)
	return self._remote:InvokeClient(player, req)
end

function FuncMT:Use(fn)
	self._middleware = self._middleware or {}
	table.insert(self._middleware, fn)
	return self
end

function FuncMT:RateLimit(minSeconds)
	local lastCalled = {}
	return self:Use(function(player)
		local now = os.clock()
		local prev = lastCalled[player]
		if prev ~= nil and (now - prev) < minSeconds then
			return false
		end
		lastCalled[player] = now
		return true
	end)
end

function FuncMT:OnServer(fn)
	self._remote.OnServerInvoke = function(player, req)
		if self._middleware then
			for _, mw in ipairs(self._middleware) do
				if mw(player, req) == false then
					return nil
				end
			end
		end
		return fn(player, req)
	end
end

function FuncMT:OnClient(fn)
	self._remote.OnClientInvoke = fn
end

function violet.func(name)
	if violet._functions[name] then
		return violet._functions[name]
	end
	local obj = setmetatable({
		Name = name,
		_remote = getRemote(name, "RemoteFunction"),
	}, FuncMT)
	violet._functions[name] = obj
	return obj
end

function violet.registerService(name, service)
	if violet._registry[name] == nil then
		table.insert(violet._order, name)
	end
	violet._registry[name] = service
	return service
end

function violet.registerServiceWithDeps(name, service, ...)
	violet.registerService(name, service)
	violet._deps[name] = { ... }
	return service
end

violet.registerController = violet.registerService

local function resolveStartOrder()
	local ordered = {}
	local visited = {}
	local function visit(name)
		if visited[name] then
			return
		end
		visited[name] = true
		local deps = violet._deps[name]
		if deps then
			for _, dep in ipairs(deps) do
				visit(dep)
			end
		end
		table.insert(ordered, name)
	end
	for _, name in ipairs(violet._order) do
		visit(name)
	end
	return ordered
end

function violet.get(name)
	return violet._registry[name]
end

function violet.registerComponent(tag, ctor)
	local active = {}
	violet._components[tag] = active

	local function attach(inst)
		if active[inst] ~= nil then
			return
		end
		local comp = ctor(inst)
		active[inst] = comp
		if typeof(comp) == "table" and typeof(comp.OnStart) == "function" then
			task.spawn(function()
				comp:OnStart()
			end)
		end
	end

	local function detach(inst)
		local comp = active[inst]
		if comp == nil then
			return
		end
		active[inst] = nil
		if typeof(comp) == "table" and typeof(comp.Destroy) == "function" then
			comp:Destroy()
		end
	end

	for _, inst in ipairs(CollectionService:GetTagged(tag)) do
		attach(inst)
	end
	CollectionService:GetInstanceAddedSignal(tag):Connect(attach)
	CollectionService:GetInstanceRemovedSignal(tag):Connect(detach)
end

function violet.start()
	if violet._started then
		return
	end
	violet._started = true

	local startOrder = resolveStartOrder()

	for _, name in ipairs(startOrder) do
		local obj = violet._registry[name]
		if typeof(obj) == "table" and typeof(obj.OnInit) == "function" then
			obj:OnInit()
		end
	end

	local tickers = {}
	for _, name in ipairs(startOrder) do
		local obj = violet._registry[name]
		if typeof(obj) == "table" then
			if typeof(obj.OnStart) == "function" then
				task.spawn(function()
					obj:OnStart()
				end)
			end
			if typeof(obj.OnTick) == "function" then
				table.insert(tickers, obj)
			end
		end
	end

	if #tickers > 0 then
		RunService.Heartbeat:Connect(function(dt)
			for _, obj in ipairs(tickers) do
				obj:OnTick(dt)
			end
		end)
	end
end

RuntimeLib.violet = violet

return RuntimeLib
`
