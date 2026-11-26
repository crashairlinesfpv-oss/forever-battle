-- Forever Battle sends one tagged line per event on a passworded channel.
-- A launcher on this computer reads the chat log and forwards it.
-- The line is kept out of the chat windows. The game still writes it to the log.
local PREFIX = "FB1|"
local VERSION = "0.1.11"
local CHANNEL = "ForeverBattle"
local CHANNEL_PASS = "foreverbattle"

ForeverBattleDB = ForeverBattleDB or {}

local frame = CreateFrame("Frame")
local queue = {}

local SLOTS = {
	1, 2, 3, 15, 5, 4, 19, 9,
	10, 6, 7, 8, 11, 12, 13, 14,
	16, 17, 18,
}

local function say(text)
	print("|cffd4af37Forever Battle|r " .. text)
end

local function sanitize(text)
	text = text or ""
	text = text:gsub("|", "/")
	text = text:gsub('"', "'")
	text = text:gsub("[\r\n]", " ")
	return text
end

local function plainNumber(value, fallback)
	if type(issecretvalue) == "function" and issecretvalue(value) then
		return fallback
	end
	if type(value) ~= "number" then
		return fallback
	end
	return value
end

local function remember(line)
	ForeverBattleDB.lines = ForeverBattleDB.lines or {}
	ForeverBattleDB.lines[#ForeverBattleDB.lines + 1] = line
	while #ForeverBattleDB.lines > 40 do
		table.remove(ForeverBattleDB.lines, 1)
	end
end

local function channelID()
	if type(GetChannelName) ~= "function" then
		return 0
	end
	local id = GetChannelName(CHANNEL)
	if type(id) ~= "number" or id < 1 then
		return 0
	end
	return id
end

local function ensureChannel()
	local id = channelID()
	if id > 0 then
		return id
	end
	local join = JoinChannelByName
	if type(join) ~= "function" and type(C_ChatInfo) == "table" then
		join = C_ChatInfo.JoinChannelByName
	end
	if type(join) == "function" then
		pcall(join, CHANNEL, CHANNEL_PASS)
	end
	return channelID()
end

local playerName
-- True only while a slash command or a mouse click is running.
-- C_ChatInfo.SendChatMessage to CHANNEL requires that hardware event, indoors too,
-- and the target is the channel number as a string. The call returns nothing.
local hardware = false

local function speak(line)
	local id = channelID()
	ForeverBattleDB = ForeverBattleDB or {}
	if type(id) ~= "number" or id < 1 then
		ForeverBattleDB.lastTry = "no channel"
		return false
	end
	local send = C_ChatInfo and C_ChatInfo.SendChatMessage or SendChatMessage
	if type(send) ~= "function" then
		ForeverBattleDB.lastTry = "no send"
		return false
	end
	send(line, "CHANNEL", nil, tostring(id))
	ForeverBattleDB.lastTry = "CHANNEL " .. tostring(id)
	return true
end

local clickArmed = false

local function onWorldClick()
	if #queue == 0 then
		return
	end
	hardware = true
	local sent = speak(queue[1])
	hardware = false
	if sent then
		table.remove(queue, 1)
	end
end

local function armClick()
	if clickArmed then
		return
	end
	clickArmed = true
	if type(WorldFrame) == "table" and type(WorldFrame.HookScript) == "function" then
		WorldFrame:HookScript("OnMouseDown", onWorldClick)
	end
end

local function emitNow(line)
	remember(line)
	if hardware and speak(line) then
		return
	end
	queue[#queue + 1] = line
	while #queue > 40 do
		table.remove(queue, 1)
	end
	armClick()
end

local function enqueue(line)
	remember(line)
end

function playerName()
	local first, surname = UnitName("player")
	if type(first) ~= "string" or first == "" then
		return "Unknown"
	end
	local separator = " "
	local consts = Constants and Constants.CharacterNameSeparatorConsts
	if type(consts) == "table" and type(consts.CHARACTERNAME_SURNAME_SEPARATOR) == "string" and consts.CHARACTERNAME_SURNAME_SEPARATOR ~= "" then
		separator = consts.CHARACTERNAME_SURNAME_SEPARATOR
	end
	first = sanitize(first)
	if type(surname) == "string" and surname ~= "" and not first:find(surname, 1, true) then
		first = first .. separator .. sanitize(surname)
	end
	return first
end

local function identity()
	local name = playerName()
	local _, class = UnitClass("player")
	local level = plainNumber(UnitLevel("player"), 0)
	local zone = sanitize(GetZoneText() or "")
	return name, class or "UNKNOWN", level, zone
end

local function newID()
	return string.format("%08x%04x", time(), math.random(0, 65535))
end

local function enableLog()
	if type(LoggingChat) == "function" then
		LoggingChat(true)
	end
end

local function sendHello()
	local name, class, level, zone = identity()
	emitNow(string.format("%sH|%s|%s|%s|%d|%s", PREFIX, VERSION, name, class, level, zone))
end

local function sendLevel(level, test)
	level = plainNumber(level, 0)
	if level < 1 then
		return
	end
	if not test and ForeverBattleDB.lastLevel == level then
		return
	end
	local name, class, _, zone = identity()
	local op = test and "T" or "L"
	emitNow(string.format("%s%s|%s|%d|%s|%s|%d|%s", PREFIX, op, newID(), time(), name, class, level, zone))
	if not test then
		ForeverBattleDB.lastLevel = level
	end
end

local function itemName(itemID, link)
	local name
	if type(C_Item) == "table" and type(C_Item.GetItemNameByID) == "function" then
		name = C_Item.GetItemNameByID(itemID)
	end
	if type(name) ~= "string" or name == "" then
		if type(link) == "string" then
			name = link:match("%[(.-)%]")
		end
	end
	if type(name) ~= "string" or name == "" then
		name = "item " .. tostring(itemID)
	end
	return sanitize(name)
end

local function itemQuality(itemID)
	if type(C_Item) == "table" and type(C_Item.GetItemQualityByID) == "function" then
		return plainNumber(C_Item.GetItemQualityByID(itemID), 1)
	end
	return 1
end

local function itemLevel(link)
	if type(link) ~= "string" then
		return 0
	end
	if type(C_Item) == "table" and type(C_Item.GetDetailedItemLevelInfo) == "function" then
		return plainNumber(C_Item.GetDetailedItemLevelInfo(link), 0)
	end
	return 0
end

local function itemEnchant(link)
	if type(link) ~= "string" then
		return 0
	end
	return tonumber(link:match("item:%d+:(%d+)")) or 0
end

local function sendGear()
	if type(GetInventoryItemID) ~= "function" then
		return
	end
	local name = identity()
	local id = newID()
	enqueue(string.format("%sC|%s|%s", PREFIX, id, name))
	for _, slot in ipairs(SLOTS) do
		local ok, itemID = pcall(GetInventoryItemID, "player", slot)
		itemID = ok and plainNumber(itemID, 0) or 0
		if itemID > 0 then
			local link
			if type(GetInventoryItemLink) == "function" then
				local linkOK, value = pcall(GetInventoryItemLink, "player", slot)
				if linkOK then
					link = value
				end
			end
			local line = string.format(
				"%sS|%s|%s|%d|%d|%d|%d|%d|%s",
				PREFIX,
				id,
				name,
				slot,
				itemID,
				itemQuality(itemID),
				itemLevel(link),
				itemEnchant(link),
				itemName(itemID, link)
			)
			if #line > 250 then
				line = string.sub(line, 1, 250)
			end
			enqueue(line)
		end
	end
end

local gearWaiting = false
local function scheduleGear()
	if gearWaiting then
		return
	end
	gearWaiting = true
	local function fire()
		gearWaiting = false
		sendGear()
	end
	if type(C_Timer) == "table" and type(C_Timer.After) == "function" then
		C_Timer.After(5, fire)
	else
		fire()
	end
end

local function versionParts(text)
	local parts = {}
	for number in tostring(text):gmatch("%d+") do
		parts[#parts + 1] = tonumber(number)
	end
	return parts
end

local function versionNewer(remote, localVersion)
	local remoteParts = versionParts(remote)
	local localParts = versionParts(localVersion)
	local count = #remoteParts
	if #localParts > count then
		count = #localParts
	end
	for i = 1, count do
		local remotePart = remoteParts[i] or 0
		local localPart = localParts[i] or 0
		if remotePart ~= localPart then
			return remotePart > localPart
		end
	end
	return false
end

local function updateReady()
	return type(ForeverBattleOffer) == "string" and versionNewer(ForeverBattleOffer, VERSION)
end

local reminded = false
local function remindUpdate()
	if not updateReady() then
		return
	end
	say("Version " .. ForeverBattleOffer .. " is ready. Type /battle update, then /reload.")
	if reminded then
		return
	end
	reminded = true
	local function again()
		if not updateReady() then
			return
		end
		say("Version " .. ForeverBattleOffer .. " is ready. Type /battle update, then /reload.")
		if type(C_Timer) == "table" and type(C_Timer.After) == "function" then
			C_Timer.After(30 * 60, again)
		end
	end
	if type(C_Timer) == "table" and type(C_Timer.After) == "function" then
		C_Timer.After(30 * 60, again)
	end
end

local function status()
	local _, class, level, zone = identity()
	local queued = ForeverBattleDB.lines and #ForeverBattleDB.lines or 0
	say(string.format("v%s, %s level %d, %s. %d lines saved for the launcher.", VERSION, class, level, zone, queued))
end

local function hideLine(_, _, message)
	if type(message) == "string" and message:sub(1, #PREFIX) == PREFIX then
		return true
	end
	return false
end

local function hideNotice(...)
	for i = 1, select("#", ...) do
		if select(i, ...) == CHANNEL then
			return true
		end
	end
	return false
end

-- A channel-message filter on this client keeps the line out of WoWChatLog.txt.
-- The channel is removed from the chat windows instead. Whisper lines stay hidden.
ChatFrame_AddMessageEventFilter("CHAT_MSG_WHISPER_INFORM", hideLine)
ChatFrame_AddMessageEventFilter("CHAT_MSG_CHANNEL_NOTICE", hideNotice)

SLASH_BATTLE1 = "/battle"
SlashCmdList.BATTLE = function(raw)
	local text = string.lower(raw or "")
	text = text:match("^%s*(.-)%s*$") or ""
	if text == "" or text == "status" then
		status()
	elseif text == "update" then
		emitNow(PREFIX .. "U|" .. VERSION .. "|" .. newID())
		say("Reload the UI, then reload once more. The second reload says the result in this chat.")
	elseif text == "test" then
		hardware = true
		sendLevel(UnitLevel("player") or 1, true)
		hardware = false
		if ForeverBattleDB.lastTry and ForeverBattleDB.lastTry:sub(1, 8) == "CHANNEL " then
			say("Sent a test level-up. It goes to the admin, not the group.")
		else
			say("Click once in the world. A channel message has to come from a click or a command.")
		end
	elseif text == "gear" then
		say("Gear updates are off in this version.")
	else
		say("Commands: /battle, /battle update, /battle test")
	end
end

frame:SetScript("OnEvent", function(_, event, ...)
	if event == "ADDON_LOADED" then
		local name = ...
		if name ~= "ForeverBattle" then
			return
		end
		ForeverBattleDB = ForeverBattleDB or {}
		ForeverBattleDB.seenVersion = VERSION
		return
	end
	if event == "PLAYER_LOGIN" then
		enableLog()
		ensureChannel()
		sendHello()
		say("Forever Battle " .. VERSION .. " loaded.")
		if type(ForeverBattleReportID) == "string" and ForeverBattleReportID ~= "" and ForeverBattleDB.seenReport ~= ForeverBattleReportID then
			ForeverBattleDB.seenReport = ForeverBattleReportID
			if type(ForeverBattleReport) == "string" and ForeverBattleReport ~= "" then
				say(ForeverBattleReport)
			end
		end
		remindUpdate()
		return
	end
	if event == "PLAYER_LEVEL_UP" then
		local level = ...
		sendLevel(level, false)
	end
end)

frame:RegisterEvent("ADDON_LOADED")
frame:RegisterEvent("PLAYER_LOGIN")
frame:RegisterEvent("PLAYER_LEVEL_UP")