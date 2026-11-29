-- Speed Editor LR – Lightroom Classic plug-in
-- Ontvangt opdrachten van SpeedEditorLR.exe en meldt module, sterren,
-- kleurlabel en pick-status terug (voor de lampjes op de Speed Editor).
return {
  LrSdkVersion = 10.0,
  LrSdkMinimumVersion = 6.0,
  LrToolkitIdentifier = 'nl.speededitorlr.bridge',
  LrPluginName = 'Speed Editor LR',
  LrInitPlugin = 'Init.lua',
  LrForceInitPlugin = true,   -- direct bij het opstarten van Lightroom starten (anders pas 'als nodig')
  LrShutdownPlugin = 'Shutdown.lua',
  LrPluginInfoUrl = 'https://github.com/smunaut/blackmagic-misc',
  LrLibraryMenuItems = { { title = 'Speed Editor LR – status', file = 'Status.lua' } },
  LrExportMenuItems  = { { title = 'Speed Editor LR – status', file = 'Status.lua' } },
  VERSION = { major = 2, minor = 2, revision = 2, build = 0 },
}
