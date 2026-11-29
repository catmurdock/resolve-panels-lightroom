-- Speed Editor LR bridge
-- Exe -> Lightroom: TCP op localhost:58771 (LrSocket "receive"), één regel per opdracht.
-- Lightroom -> exe: bestand link.txt in deze pluginmap (hartslag, status, waarden).
-- (Alleen binnen deze pc; de Speed Editor zelf is via USB/Bluetooth met de exe verbonden.)
-- Logbestand: SpeedEditorLR.log in deze pluginmap.

local LrTasks             = import 'LrTasks'
local LrFunctionContext   = import 'LrFunctionContext'
local LrSocket            = import 'LrSocket'
local LrApplication       = import 'LrApplication'
local LrApplicationView   = import 'LrApplicationView'
local LrDevelopController = import 'LrDevelopController'
local LrLogger            = import 'LrLogger'
local LrDate              = import 'LrDate'

local VERSION   = '2.2.2'
local PORT_IN   = 58771

local log = LrLogger('SpeedEditorLR')
log:enable('logfile')
-- Daarnaast een eigen logbestand in de pluginmap (makkelijk terug te vinden).
local LOGFILE = _PLUGIN.path .. '/SpeedEditorLR.log'
pcall(function() local f = io.open(LOGFILE, 'w'); if f then f:close() end end)
local function L(...)
  local msg = table.concat({...}, ' ')
  log:info(msg)
  SELR.log = SELR.log or {}
  table.insert(SELR.log, os.date('%H:%M:%S  ') .. msg)
  if #SELR.log > 30 then table.remove(SELR.log, 1) end
  pcall(function()
    local f = io.open(LOGFILE, 'a')
    if f then f:write(os.date('%H:%M:%S  ') .. msg .. '\n'); f:close() end
  end)
end

-- gedeeld met Init.lua, Status.lua en Shutdown.lua (zelfde plugin-omgeving)
SELR = SELR or {}
SELR.version = VERSION
SELR.log = {}

-- Instellingen-namen buiten Ontwikkelen (procesversie 2012 en nieuwer)
local KEY = {
  Exposure = 'Exposure2012', Contrast = 'Contrast2012', Highlights = 'Highlights2012',
  Shadows = 'Shadows2012', Whites = 'Whites2012', Blacks = 'Blacks2012',
  Clarity = 'Clarity2012', Texture = 'Texture', Dehaze = 'Dehaze',
  Vibrance = 'Vibrance', Saturation = 'Saturation', Temperature = 'Temperature', Tint = 'Tint',
}
-- Stap per tik buiten Ontwikkelen, en grenzen
local STEP  = { Exposure = 0.05, Tint = 1 }
local RANGE = { Exposure = { -5, 5 }, Tint = { -150, 150 }, Temperature = { 2000, 50000 } }

local queue = {}
local lastState = nil

local function clamp(v, lo, hi)
  if v < lo then return lo end
  if v > hi then return hi end
  return v
end

-- stappen op een raster (bijv. 0,05): de eerste stap gaat naar het
-- dichtstbijzijnde rasterpunt in die richting (0,33 -> 0,35 / 0,30),
-- daarna precies 0,05 per stap.
local function stepGrid(v, delta, amt)
  local q = v / amt
  local base = delta > 0 and math.floor(q + 1e-6) or math.ceil(q - 1e-6)
  local r = (base + delta) * amt
  return math.floor(r * 1e6 + 0.5) / 1e6
end

local function fmt(v)
  return string.format('%.4g', v)
end

-- Nieuwe waarde voor één foto (relatief, zoals Snelle ontwikkeling)
local function newValue(param, v, delta, amt)
  local step, lo, hi = amt or STEP[param] or 1, -100, 100
  if param == 'Temperature' and v > 1000 then      -- raw: Kelvin; jpg: relatief -100..100
    step, lo, hi = amt or 50, RANGE.Temperature[1], RANGE.Temperature[2]
  elseif RANGE[param] then
    lo, hi = RANGE[param][1], RANGE[param][2]
  end
  local nv = amt and stepGrid(v, delta, step) or (v + delta * step)
  return clamp(nv, lo, hi)
end

-- Buiten Ontwikkelen (bijv. Bibliotheek): alle geselecteerde foto's, elk relatief
local function adjustPhotos(send, param, delta, reset, amt)
  local key = KEY[param]
  if not key then return end
  local catalog = LrApplication.activeCatalog()
  local active = catalog:getTargetPhoto()
  if not active then return end           -- niets geselecteerd: niets doen
  local photos = catalog:getTargetPhotos()
  local changes, activeValue = {}, nil
  for _, photo in ipairs(photos) do
    local s = photo:getDevelopSettings()
    local v = s and s[key]
    if type(v) == 'number' then
      local nv
      if reset then
        if param == 'Temperature' or param == 'Tint' then nv = v else nv = 0 end
      else
        nv = newValue(param, v, delta, amt)
      end
      if nv ~= v then changes[#changes + 1] = { photo, nv } end
      if photo == active then activeValue = nv end
    end
  end
  if #changes == 0 then return end
  -- waarde meteen in beeld; Lightroom heeft daarna nog even nodig voor het voorbeeld
  if activeValue then send('VAL ' .. param .. ' ' .. fmt(activeValue)) end
  local t0 = LrDate.currentTime()
  catalog:withWriteAccessDo('Speed Editor: ' .. param, function()
    for _, c in ipairs(changes) do
      c[1]:applyDevelopSettings({ [key] = c[2] })
    end
  end, { timeout = 1 })
  local ms = math.floor((LrDate.currentTime() - t0) * 1000)
  if ms > 250 then L('bibliotheek traag:', #changes, "foto('s)", param, ms .. ' ms') end
end

local helloCount = 0

local function handle(send, msg, ctl)
  local cmd, a, b = string.match(msg, '^(%S+)%s*(%S*)%s*(%S*)')
  if not cmd then return end
  local n = tonumber(b) or 1
  local inDevelop = LrApplicationView.getCurrentModuleName() == 'develop'

  if cmd == 'SESSION' then
    ctl.log('nieuwe verbinding van de exe')
  elseif cmd == 'PING' then
    send('HELLO ' .. VERSION)
    helloCount = helloCount + 1

  elseif cmd == 'RESET' then
    if inDevelop then
      LrDevelopController.resetToDefault(a)
      local v = LrDevelopController.getValue(a)
      if type(v) == 'number' then send('VAL ' .. a .. ' ' .. fmt(v)) end
    else
      LrTasks.startAsyncTask(function() LrTasks.pcall(adjustPhotos, send, a, 0, true) end)
    end
  elseif cmd == 'CMD' then
    if not inDevelop then LrApplicationView.switchToModule('develop') end
    if a == 'autotone' then LrDevelopController.setAutoTone()
    elseif a == 'autowb' then LrDevelopController.setAutoWhiteBalance()
    elseif a == 'resetall' then LrDevelopController.resetAllDevelopAdjustments() end
  elseif cmd == 'MODULE' then
    LrApplicationView.switchToModule(a)
  end
end

local function currentState()
  local module = LrApplicationView.getCurrentModuleName() or ''
  local photo = LrApplication.activeCatalog():getTargetPhoto()
  if not photo then
    return 'STATE ' .. module .. ' -1 none 0'
  end
  local rating = photo:getRawMetadata('rating') or 0
  local label = photo:getRawMetadata('colorNameForLabel')
  if label == nil or label == '' or label == 'grey' or label == 'gray' then label = 'none' end
  local pick = photo:getRawMetadata('pickStatus') or 0
  return string.format('STATE %s %d %s %d', module, rating, label, pick)
end

-- Terugkanaal naar de exe: een klein bestand in de pluginmap.
-- (De "send"-socket van Lightroom is onbetrouwbaar bij opnieuw verbinden.)
local LINKFILE = _PLUGIN.path .. '/link.txt'
local link = { state = 'STATE  -1 none 0', valSeq = 0, val = '' }

local function writeLink()
  pcall(function()
    local f = io.open(LINKFILE, 'w')
    if not f then return end
    f:write('HB ', tostring(os.time()), ' ', VERSION, '\n')
    f:write(link.state, '\n')
    if link.val ~= '' then f:write('VAL ', tostring(link.valSeq), ' ', link.val, '\n') end
    f:write('END\n')
    f:close()
  end)
end

-- send(): zelfde berichten als voorheen, nu naar het bestand
local function send(line)
  local cmd, rest = string.match(line, '^(%S+)%s*(.*)$')
  if cmd == 'STATE' then
    link.state = line
  elseif cmd == 'VAL' then
    link.valSeq = link.valSeq + 1
    link.val = rest
  elseif cmd == 'ERR' then
    L('fout gemeld:', rest)
    return
  else
    return                       -- HELLO e.d.: hartslag staat al in het bestand
  end
  writeLink()
end

-- ---- draaien zonder achterstand ----
-- Elke draai-opdracht telt op bij "pending"; de lus past per regelaar in één
-- keer toe. Zo ontstaat er geen wachtrij van taken die Lightroom (en daarna de
-- knoppen) laat achterlopen.
local pending, libPending, libBusy = {}, {}, false
local stepOf = {}            -- geleerde stap per regelaar in Ontwikkelen
local STEPWISE = { Temperature = true }   -- niet-lineair: per stap blijven doen

local function addPending(param, delta, amt)
  if not param or param == '' then return end
  local e = pending[param] or { d = 0 }
  e.d = e.d + delta
  e.amt = amt            -- vaste waarde per stap (nil = stap van Lightroom)
  pending[param] = e
end

local function applyDevelop(param, delta, amt)
  local function one(d) if d > 0 then LrDevelopController.increment(param) else LrDevelopController.decrement(param) end end
  if amt then
    -- vaste waarde per stap, afgerond op het raster: voorspelbaar
    local v = LrDevelopController.getValue(param)
    if type(v) == 'number' then
      local nv = stepGrid(v, delta, amt)
      local ok, lo, hi = LrTasks.pcall(LrDevelopController.getRange, param)
      if ok and type(lo) == 'number' and nv < lo then nv = lo end
      if ok and type(hi) == 'number' and nv > hi then nv = hi end
      send('VAL ' .. param .. ' ' .. fmt(nv))   -- meteen tonen
      LrDevelopController.setValue(param, nv)
    end
    return
  end
  local done = 0
  local s = stepOf[param]
  if not s and not STEPWISE[param] then
    -- eerste keer: één gewone stap zetten en meten hoe groot die is
    local v0 = LrDevelopController.getValue(param)
    one(delta); done = delta > 0 and 1 or -1
    local v1 = LrDevelopController.getValue(param)
    if type(v0) == 'number' and type(v1) == 'number' and v1 ~= v0 then
      s = math.abs(v1 - v0); stepOf[param] = s
    end
  end
  local rest = delta - done
  if rest ~= 0 then
    if s then
      local v = LrDevelopController.getValue(param)
      if type(v) == 'number' then
        local nv = v + rest * s
        local ok, lo, hi = LrTasks.pcall(LrDevelopController.getRange, param)
        if ok and type(lo) == 'number' and nv < lo then nv = lo end
        if ok and type(hi) == 'number' and nv > hi then nv = hi end
        LrDevelopController.setValue(param, nv)
      end
    else
      for _ = 1, math.min(math.abs(rest), 20) do one(rest) end
    end
  end
  local v = LrDevelopController.getValue(param)
  if type(v) == 'number' then send('VAL ' .. param .. ' ' .. fmt(v)) end
end

local flushing, flushQueued = false, false
local function doFlush()
  local batch = pending; pending = {}
  local inDevelop = LrApplicationView.getCurrentModuleName() == 'develop'
  for param, e in pairs(batch) do
    if e.d ~= 0 then
      if inDevelop then
        local ok, err = LrTasks.pcall(applyDevelop, param, e.d, e.amt)
        if not ok then L('fout bij', param, tostring(err)) end
      else
        local l = libPending[param] or { d = 0 }
        l.d = l.d + e.d; l.amt = e.amt
        libPending[param] = l
      end
    end
  end
  -- buiten Ontwikkelen: catalogus schrijven in één taak tegelijk; wat er
  -- intussen bij komt, wordt samengevoegd tot de volgende keer
  if next(libPending) and not libBusy then
    local b = libPending; libPending = {}; libBusy = true
    LrTasks.startAsyncTask(function()
      for param, e in pairs(b) do
        local ok, err = LrTasks.pcall(adjustPhotos, send, param, e.d, false, e.amt)
        if not ok then L('fout bij', param, tostring(err)) end
      end
      libBusy = false
    end)
  end
end

-- flushPending: toepassen wat er klaarstaat; nooit twee tegelijk.
local function flushPending()
  if flushing or (not next(pending) and not next(libPending)) then return end
  flushing = true
  local ok, err = LrTasks.pcall(doFlush)
  flushing = false
  if not ok then L('fout bij toepassen', tostring(err)) end
end

-- direct na een draai-opdracht één taak starten (niet per opdracht een taak):
-- reageert meteen, ook als de lus door een drukke Lightroom traag loopt
local function kickFlush()
  if flushQueued then return end
  flushQueued = true
  LrTasks.startAsyncTask(function() flushQueued = false; flushPending() end)
end

function SELR.start(reason)
  if SELR.started then return false end
  SELR.started = true
  SELR.running = true
  SELR.startReason = reason
  LrTasks.startAsyncTask(function()
    LrFunctionContext.callWithContext('SpeedEditorLR', function(context)
      L('start versie', VERSION, '(' .. tostring(SELR.startReason) .. ')')
      writeLink()

      local ctl = { log = L, resetSender = function() end }

      local receiver = LrSocket.bind {
        functionContext = context,
        plugin = _PLUGIN,
        port = PORT_IN,
        mode = 'receive',
        onConnecting = function(socket, port) end,
        onConnected = function(socket, port) L('exe verbonden') end,
        onMessage = function(socket, message)
          -- direct verwerken (zoals MIDI2LR); catalogus-schrijfacties starten zelf een taak
          for line in string.gmatch(message, '[^\r\n]+') do
            SELR.lastMsg = os.date('%H:%M:%S') .. '  ' .. line
            if not SELR.gotMsg then SELR.gotMsg = true; L('eerste bericht ontvangen:', line) end
            local c, a, b, d = string.match(line, '^(%S+)%s*(%S*)%s*(%S*)%s*(%S*)')
            if c == 'INC' or c == 'DEC' then
              local n = tonumber(b) or 1
              local amt = tonumber(d)
              if amt and amt <= 0 then amt = nil end
              addPending(a, c == 'INC' and n or -n, amt)
              kickFlush()
            else
              if c == 'RESET' and a then pending[a] = nil; libPending[a] = nil end
              LrTasks.startAsyncTask(function()
                local ok, err = LrTasks.pcall(handle, send, line, ctl)
                if not ok then L('fout bij', line, tostring(err)) end
              end)
            end
          end
        end,
        onClosed = function(socket)
          L('exe verbinding gesloten')
          if SELR.running then socket:reconnect() end
        end,
        onError = function(socket, err)
          if err ~= 'timeout' then L('receive fout', tostring(err)) end
          if SELR.running then socket:reconnect() end
        end,
      }

      L('luistert op poort', tostring(PORT_IN), '- terugkanaal', LINKFILE)
      local tick = 0
      local lastHB, loopStart, loops = 0, LrDate.currentTime(), 0
      local firstMsg = true
      while SELR.running do
        while #queue > 0 do
          local line = table.remove(queue, 1)
          if firstMsg then firstMsg = false; L('eerste bericht ontvangen:', line) end
          SELR.lastMsg = os.date('%H:%M:%S') .. '  ' .. line
          local ok, err = LrTasks.pcall(handle, send, line, ctl)
          if not ok then
            L('fout bij', line, tostring(err))
          end
        end
        flushPending()
        local t0 = LrDate.currentTime()
        if t0 - tick >= 0.2 then  -- elke 0,2 s de status van de actieve foto
          tick = t0
          local ok, st = LrTasks.pcall(currentState)
          if ok and st ~= link.state then
            send(st)
            if not SELR.loggedState then SELR.loggedState = true; L('status:', st) end
          elseif not ok and SELR.lastStateErr ~= tostring(st) then
            SELR.lastStateErr = tostring(st)
            L('status uitlezen mislukt:', tostring(st))
          end
        end
        local now = LrDate.currentTime()
        if now - lastHB >= 1 then  -- elke seconde een hartslag (op de klok)
          lastHB = now
          writeLink()
        end
        loops = loops + 1
        if now - loopStart >= 10 then
          if loops < 60 then L('lus traag: ' .. loops .. ' rondes in 10 s (Lightroom druk)') end
          loopStart, loops = now, 0
        end
        LrTasks.sleep(0.02)
      end
      L('stop')
      SELR.started = false
      pcall(function() receiver:close() end)
      pcall(function() os.remove(LINKFILE) end)
    end)
  end)
  return true
end
