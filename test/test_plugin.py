# Draait Init.lua in Lua 5.1-achtige omgeving met nagebootste Lightroom-API.
import sys
from lupa import LuaRuntime
try:
    from lupa import lua51
    lua = lua51.LuaRuntime(unpack_returned_tuples=True)
except Exception:
    lua = LuaRuntime(unpack_returned_tuples=True)
print("Lua:", lua.eval("_VERSION"))
import os
plugdir = os.path.dirname(os.path.abspath(sys.argv[1]))
src = open(sys.argv[1], encoding="utf-8").read()
lua.execute(r'''
LOG = {}
LINKS = {}
sent = {}
module = 'library'
photo = { rating = 3, label = 'red', pick = 1, dev = { Exposure2012 = 0.5, Contrast2012 = 0, Temperature = 5500 } }
photo2dev = { Exposure2012 = -1.0, Contrast2012 = 10, Temperature = 4000 }
devvals = { Exposure = 0.0 }
devcalls, devsets = 0, 0
TASKS = {}
sockets = {}
writes = 0
iterations = 0
function import(name)
  if name == 'LrTasks' then
    -- taken die tijdens de lus gestart worden, draaien pas bij de volgende sleep (zoals in Lightroom)
    return { startAsyncTask = function(f) if INLOOP then table.insert(TASKS, f) else f() end end, pcall = pcall,
             sleep = function(s) INLOOP = true; iterations = iterations + 1; if TICK then TICK(iterations) end
               local q = TASKS; TASKS = {}; for _, f in ipairs(q) do f() end
               local f = io.open('/tmp/selr-plugin/link.txt', 'r'); if f then local c = f:read('*a'); f:close(); if c ~= LASTLINK then LASTLINK = c; table.insert(LINKS, c) end end
               if iterations > 80 then SELR.running = false end end }
  elseif name == 'LrFunctionContext' then
    return { callWithContext = function(n, f) f({}) end }
  elseif name == 'LrSocket' then
    return { bind = function(p)
      local s = { p = p, closed = false }
      function s:send(m) table.insert(sent, m) end
      function s:reconnect() table.insert(LOG, 'reconnect ' .. p.port) end
      function s:close() self.closed = true end
      sockets[p.mode] = s
      return s
    end }
  elseif name == 'LrDate' then
    return { currentTime = function() return iterations * 0.02 end }
  elseif name == 'LrDialogs' then
    return { showBezel = function(m) table.insert(LOG, 'bezel: ' .. m) end,
             message = function(t, m) table.insert(LOG, 'dialog: ' .. m) end }
  elseif name == 'LrLogger' then
    return function(n) return { enable = function() end, info = function(self, m) table.insert(LOG, 'log: ' .. m) end } end
  elseif name == 'LrApplication' then
    return { activeCatalog = function()
      return {
        getTargetPhotos = function(self)
          local p1 = self:getTargetPhoto()
          local p2 = { getDevelopSettings = function() return photo2dev end,
                       applyDevelopSettings = function(_, t) for k, v in pairs(t) do photo2dev[k] = v end end }
          return { p1, p2 }
        end,
        getTargetPhoto = function(self)
          if NOPHOTO then return nil end
          if ACTIVE then return ACTIVE end
          ACTIVE = {
            getRawMetadata = function(self, k)
              if k == 'rating' then return photo.rating elseif k == 'colorNameForLabel' then return photo.label else return photo.pick end
            end,
            getDevelopSettings = function(self) return photo.dev end,
            applyDevelopSettings = function(self, t) for k, v in pairs(t) do photo.dev[k] = v end end,
          }
          return ACTIVE
        end,
        withWriteAccessDo = function(self, name, f, opts) writes = writes + 1; f() end,
      }
    end }
  elseif name == 'LrApplicationView' then
    return { getCurrentModuleName = function() return module end,
             switchToModule = function(m) module = m end }
  elseif name == 'LrDevelopController' then
    return {
      increment = function(p) devcalls = devcalls + 1; devvals[p] = (devvals[p] or 0) + 0.1 end,
      decrement = function(p) devcalls = devcalls + 1; devvals[p] = (devvals[p] or 0) - 0.1 end,
      setValue = function(p, v) devcalls = devcalls + 1; devsets = devsets + 1; devvals[p] = v end,
      getRange = function(p) if p == 'Exposure' then return -5, 5 end return -100, 100 end,
      getValue = function(p) return devvals[p] end,
      resetToDefault = function(p) devvals[p] = 0 end,
      setAutoTone = function() table.insert(LOG, 'autotone') end,
      setAutoWhiteBalance = function() table.insert(LOG, 'autowb') end,
      resetAllDevelopAdjustments = function() table.insert(LOG, 'resetall') end,
    }
  end
end
_PLUGIN = { path = '/tmp/selr-plugin' }
-- scenario per lus-iteratie
function TICK(i)
  local recv = sockets['receive']
  -- i == 1: geen onConnected (zoals op Windows)
  if i == 2 then recv.p.onMessage(recv, 'SESSION\nPING\n') end
  if i == 3 then recv.p.onMessage(recv, 'INC Exposure 2\nDEC Contrast 3\n') end      -- bibliotheek
  if i == 15 then photo.rating = 5 end                                                   -- status wijzigt
  if i == 30 then module = 'develop' end
  if i == 31 then recv.p.onMessage(recv, 'INC Exposure 3\nRESET Exposure\nCMD autotone\n') end
  if i == 33 then devcalls0 = devcalls; for k = 1, 20 do recv.p.onMessage(recv, 'INC Exposure 1\n') end end -- 20 tikken
  if i == 34 then STORM = devcalls - devcalls0; STORMVAL = devvals.Exposure end
  if i == 36 then devvals.Exposure = 0.33; recv.p.onMessage(recv, 'INC Exposure 1 0.05\n'); recv.p.onMessage(recv, 'INC Exposure 1 0.05\n') end
  if i == 37 then SNAP1 = devvals.Exposure; recv.p.onMessage(recv, 'DEC Exposure 3 0.05\n') end
  if i == 38 then SNAP2 = devvals.Exposure end
  if i == 35 then recv.p.onMessage(recv, 'BOGUS\nINC Temperature 2\n') end              -- develop: via controller
  if i == 40 then module = 'library' end
  if i == 41 then recv.p.onMessage(recv, 'INC Temperature 2\n') end                     -- kelvin
  if i == 45 then recv.p.onMessage(recv, 'MODULE develop\n') end
  if i == 50 then NOPHOTO = true end
  if i == 60 then recv.p.onClosed(recv) end
  if i == 61 then recv.p.onMessage(recv, 'PING\n') end                                   -- niet verbonden: niets sturen
end
''')
lua.execute("package.path = [[%s/?.lua]]" % plugdir)
lua.execute(src)
# daarna het status-menu (start opnieuw, want de lus is gestopt)
lua.execute("iterations = 0; TICK = nil; INLOOP = false")
lua.execute(open(os.path.join(plugdir, 'Status.lua'), encoding='utf-8').read())
sent = list(lua.globals().sent.values())
LINK = []
log = list(lua.globals().LOG.values())
for m in sent: print("->", repr(m))
for c in list(lua.globals().LINKS.values()):
    print("link:", c.replace("\n", " | "))
print("log:", log)
dev = lua.globals().photo.dev
print("photo dev:", dict(dev.items()))
print("photo2 dev:", dict(lua.globals().photo2dev.items()))
print("writes:", lua.globals().writes, "module:", lua.globals().module)
print("20 tikken -> aanroepen in Lightroom:", lua.globals().STORM, "belichting:", lua.globals().STORMVAL)
print("raster 0,05: 0,33 +2 stappen ->", lua.globals().SNAP1, "| dan -3 stappen ->", lua.globals().SNAP2)
print("socket closed:", lua.globals().sockets["receive"].closed)
