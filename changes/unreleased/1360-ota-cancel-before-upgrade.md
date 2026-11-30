---
section: Fixed
user: Cancelling an update while TasmoFleet sets the OTA URL no longer flashes the device
---
A cancel pressed while an update job was still setting the device's OTA URL, or checking the image for a push, no longer sends `Upgrade 1` or uploads the image afterwards (#1360): the job ends cancelled with "cancelled before the update was sent, nothing was flashed". A push through safeboot that is cancelled while the device switches into safeboot is not uploaded either, and the device is switched back to its app as before. A cancel after the update was sent still lets the device finish the stage.
