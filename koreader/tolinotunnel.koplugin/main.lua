local WidgetContainer = require("ui/widget/container/widgetcontainer")
local UIManager = require("ui/uimanager")
local InfoMessage = require("ui/widget/infomessage")
local ok, android = pcall(require, "android")
if not ok or not android.openLink then return { disabled = true } end
local Tunnel = WidgetContainer:extend{ name = "tolinotunnel", is_doc_only = false }

local function status()
    local file = io.open("/proc/net/route", "r")
    if not file then return "Status unavailable" end
    local tunnel, split, wifi, bypass = false, false, false, false
    for line in file:lines() do
        local dev, dst, metric, mask = line:match("^(%S+)%s+(%x+)%s+%x+%s+%x+%s+%d+%s+%d+%s+(%d+)%s+(%x+)")
        if dev == "wgtolino" then
            tunnel = true
            if mask == "00000080" then split = true end
        elseif dev == "wlan0" then
            if dst == "00000000" and mask == "00000000" then wifi = true end
            if metric == "42761" and mask == "FFFFFFFF" then bypass = true end
        end
    end
    file:close()
    if not wifi then return "No Wi-Fi route" end
    if not tunnel then return "No IPv4 tunnel" end
    if split and not bypass then return "Check VPN route" end
    return "Route present"
end

-- Only sample routes when KOReader draws an enabled item.
-- The header uses the book engine, which excludes the UI's Nerd Font.
local function footerKey()
    if status() == "Route present" then return "\239\130\132" end -- U+F084
end
local function headerLabel()
    if status() == "Route present" then return "WG" end
end

function Tunnel:setIndicator(where, enabled, repaint)
    if not self.ui.document then return end
    if where == "header" then
        local header = self.ui.crelistener
        if not header or not header.addAdditionalHeaderContent then return end
        if enabled then header:addAdditionalHeaderContent(headerLabel)
        else header:removeAdditionalHeaderContent(headerLabel) end
        if repaint then header:onUpdateHeader() end
    else
        local footer = self.ui.view and self.ui.view.footer
        if not footer or not footer.addAdditionalFooterContent then return end
        if enabled then footer:addAdditionalFooterContent(footerKey)
        else footer:removeAdditionalFooterContent(footerKey) end
        if repaint then footer:onUpdateFooter(true) end
    end
end

function Tunnel:indicatorOption(where, label)
    local setting = "tolinotunnel_" .. where
    return {
        text = label,
        checked_func = function() return G_reader_settings:isTrue(setting) end,
        callback = function()
            local enabled = not G_reader_settings:isTrue(setting)
            G_reader_settings:saveSetting(setting, enabled)
            self:setIndicator(where, enabled, true)
        end,
    }
end

function Tunnel:init()
    for _, where in ipairs({"header", "footer"}) do
        if G_reader_settings:isTrue("tolinotunnel_" .. where) then
            self:setIndicator(where, true, false)
        end
    end
    self.ui.menu:registerToMainMenu(self)
end
function Tunnel:addToMainMenu(menu)
    menu.tolinotunnel = {
        text_func = function() return "Tolino Tunnel - " .. status() end,
        sorting_hint = "network",
        sub_item_table = {
            self:indicatorOption("header", "Show WG in reading header"),
            self:indicatorOption("footer", "Show key in reading footer"),
            { text = "Check WireGuard routes", callback = function()
                UIManager:show(InfoMessage:new{ text = status() .. "\n\nA route does not confirm a handshake. Open Tolino Tunnel for details." })
            end },
            { text = "Open connection controls", callback = function()
                local called, opened = pcall(android.openLink, "tolinotunnel://control")
                if not called or not opened then
                    UIManager:show(InfoMessage:new{ text = "Open Tolino Tunnel 0.5 or later from the launcher." })
                end
            end },
        },
    }
end
return Tunnel
