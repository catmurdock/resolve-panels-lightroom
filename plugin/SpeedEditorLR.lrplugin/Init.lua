-- Speed Editor LR – opstarten bij het starten van Lightroom.
local LrDialogs = import 'LrDialogs'
local ok, err = pcall(function()
  require 'Bridge'
  SELR.start('Lightroom gestart')
end)
if ok then
  LrDialogs.showBezel('Speed Editor LR ' .. tostring(SELR and SELR.version) .. ' actief', 2)
else
  SELR = SELR or {}
  SELR.initError = tostring(err)
  LrDialogs.showBezel('Speed Editor LR: fout bij starten (zie Plug-in Extra\'s)', 4)
end
