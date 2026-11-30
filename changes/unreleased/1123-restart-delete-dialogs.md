---
section: Changed
user: Restart says when the device is back, and Delete is a dialog with one question.
---
Restart says what happens next: "Restarts Attic Plug. It is back in about 10 seconds; relays switch off meanwhile." in the dialog, the list's dialog and the page without JavaScript (#1123). Delete opens a dialog like Restart, from the device header, the phone's menu and the list's row menu, with one choice, "Also delete its backups" (off), and no acknowledgement; without JavaScript the same words and box are the page `/devices/{id}/delete`, whose blocked button is outlined. A delete request without `backups=delete` now keeps the device's backups (it used to delete them when the field was missing)
