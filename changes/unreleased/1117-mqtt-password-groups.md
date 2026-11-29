---
section: Changed
user: The Device MQTT passwords card groups devices by reason and shows only the ones that need you
---
On System, MQTT the Device MQTT passwords card says each reason once, with the count ("55 devices have no backup yet, so their password is read after the first backup."), instead of one row per device: a reason that resolves by itself is a closed fold of device names, and only devices that need your action are open rows with "Enter password" (with 60 devices the tab is about 1,500 px tall instead of 4,500). The four tiles are On this broker, From backups, Entered by you and Password missing, and each one filters the list through a link that also works without scripts. The refusal page for "Use the broker password" without a broker password is titled "No broker password set" and has one button, "Back to MQTT settings", to the Broker card (#1117)
