---
section: Fixed
user: A network scan no longer proposes a device that reports an all-zero Wi-Fi MAC
---
A network scan ignores a device whose Status 5 reports the all-zero Wi-Fi MAC (an ESP32 with Wi-Fi off) instead of proposing it with that MAC, where several such devices collapsed into one proposal and a stored zero MAC matched unrelated devices later, as the MQTT path already refuses it (#1364, thanks @Beehtrix)
