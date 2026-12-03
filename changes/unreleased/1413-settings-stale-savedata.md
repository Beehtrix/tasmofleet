---
section: Fixed
user: Saving device settings no longer re-sends an outdated SaveData value.
---
Settings: the flash write after a save uses the SaveData value the device reports at that moment, not the one the form carried from when the page loaded (#1413, thanks @Beehtrix)
