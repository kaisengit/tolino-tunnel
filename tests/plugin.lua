package.loaded["ui/widget/container/widgetcontainer"]={extend=function(_,t) return t end}
package.loaded["ui/uimanager"]={}
package.loaded["ui/widget/infomessage"]={}
package.loaded.android={openLink=true}
G_reader_settings={isTrue=function(t,k)return t[k]==true end,saveSetting=function(t,k,v)t[k]=v end}
local T=dofile("koreader/tolinotunnel.koplugin/main.lua")
local footer,header={},{}
local function add(t,f) assert(not t.f) t.f=f end
local function remove(t,f) assert(t.f==f) t.f=nil end
local function noop() end
footer.addAdditionalFooterContent,footer.removeAdditionalFooterContent,footer.onUpdateFooter=add,remove,noop
header.addAdditionalHeaderContent,header.removeAdditionalHeaderContent,header.onUpdateHeader=add,remove,noop
T.ui={menu={registerToMainMenu=noop},document={},crelistener=header,view={footer=footer}}
local lines={}
io.open=function(p) assert(p=="/proc/net/route") return {close=noop,lines=function()local i=0 return function() i=i+1 return lines[i] end end} end
T:init()
assert(not footer.f and not header.f)
local menu={}
T:addToMainMenu(menu)
local options=menu.tolinotunnel.sub_item_table
options[1].callback()
options[2].callback()
assert(options[1].checked_func() and options[2].checked_func())
assert(not footer.f() and not header.f())
lines={"wlan0 00000000 0 3 0 0 0 00000000","wgtolino 00000000 0 3 0 0 0 00000080"}
assert(not footer.f() and not header.f())
lines[3]="wlan0 01020304 0 3 0 0 42761 FFFFFFFF"
assert(footer.f()==string.char(239,130,132) and header.f()=="WG")
lines[1]=""
assert(not footer.f() and not header.f())
options[2].callback()
assert(not footer.f and header.f)
options[1].callback()
assert(not header.f)
T.ui.document=nil
options[2].callback()
assert(not footer.f)
T.ui.document={}
T:init()
assert(footer.f and not header.f)
print("KOReader indicator toggles, settings restore, route states passed")
