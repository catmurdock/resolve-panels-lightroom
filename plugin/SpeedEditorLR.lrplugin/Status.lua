-- Menu: Bibliotheek/Bestand > Plug-in Extra's > Speed Editor LR – status
local LrDialogs = import 'LrDialogs'
local LrTasks   = import 'LrTasks'

LrTasks.startAsyncTask(function()
  local lines = {}
  local started = false
  local ok, err = pcall(function()
    require 'Bridge'
    started = SELR.start('gestart via menu')
  end)
  if not ok then table.insert(lines, 'Fout bij laden: ' .. tostring(err)) end
  if SELR and SELR.initError then table.insert(lines, 'Fout bij opstarten Lightroom: ' .. SELR.initError) end
  if started then
    table.insert(lines, 'De verbinding was niet gestart bij het opstarten van Lightroom en is nu alsnog gestart.')
    LrTasks.sleep(1)
  end
  if SELR then
    table.insert(lines, 'Versie: ' .. tostring(SELR.version))
    table.insert(lines, 'Actief: ' .. tostring(SELR.started) .. ' (' .. tostring(SELR.startReason) .. ')')
    table.insert(lines, 'Laatste bericht van SpeedEditorLR2.exe: ' .. tostring(SELR.lastMsg or 'nog geen'))
    table.insert(lines, '')
    for _, l in ipairs(SELR.log or {}) do table.insert(lines, l) end
  end
  LrDialogs.message('Speed Editor LR – status', table.concat(lines, '\n'), 'info')
end)
