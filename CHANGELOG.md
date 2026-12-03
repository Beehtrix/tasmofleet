# Changelog

All notable changes. Breaking changes are marked **breaking**. tasmofleet has no
compatibility shims (see CLAUDE.md), so read this before upgrading. Database migrations
always upgrade automatically.

## 0.53.0 "Point Reyes" (2026-12-03)

### Changed

- **Restart and Power on or off from the device list ask in a dialog instead of a page of their own.** Restart, Power on and Power off of the bulk bar open a dialog on the list: it names the skipped devices once ("2 devices are skipped: not reachable now."), shows the options with their defaults, and its button runs the action, so a plain bulk action is two steps: tick, confirm. Operators get the dialog for Power as well. Send command and Back up keep their page (they have a command or a label to enter), and without JavaScript the bar's buttons still lead to the page. A bulk result offers "Audit log" to administrators only, "Back to devices" returns to the list as you left it (filter and sort), and the page no longer says "skipped" a third time under the list. The number of selected devices is announced politely when it changes, and "Update firmware" and "Send command" keep one accessible name on a phone (#1145, #1076)
- **Bulk results say in plain words what happened, and the devices that need attention come first.** Each device shows "Done", "Settings changed", "Power is on" or "Power is off" instead of the raw reply, which stays behind "Show reply" (a query still shows its answer). A "Succeeded" badge no longer repeats on every row: the tiles count it, and the badges mark the exceptions. Once a bulk run has finished, failed devices are listed first, then skipped ones, then succeeded ones, each group by name; while it runs the order stays as it was. The Restart, Power on and Send command forms use plain labels and help ("Restart a few at a time", "Save settings first", "First relay only", "Switch on one after the other (1 s apart)") and the restart page warns once (#1131, #1339, thanks @Noschvie)
- **Activity pages show why a device failed on its row, and a running job is listed once.** A failed device shows its error under the version, "1 failed" opens the first failed device, and its log starts with the error once (it was shown twice). A click on a row opens its log without jumping to the top (the scroll position stays, the row is highlighted and the address follows), the device's name in the row opens the device, and on a phone the log opens directly under its row. A running job is its card only and no longer a History row too, the empty list has one New update, and the dialog asks "Cancel the remaining devices?". On wider screens (tablet width and up) the page head and the progress stay in view while the list scrolls, and a page opened on a lower row shows it. A screen reader hears one short status line ("4 of 18 done, 1 failed") when the counts change, and the page no longer replaces its whole body every 3 seconds, so keyboard focus and a text selection in the log stay (#1147, #1243, #1076, thanks @Noschvie)
- **The device header stays in view while you scroll, and the overview tiles are one compact row.** The header sticks under the top bar once you scroll and shrinks to one line with the name, the status, the tabs and the actions (on a phone the name, the status and the tabs); the address, hostname, chip and firmware stay at the top. The overview tiles became a compact row with colour only for a value that needs attention, so the relays and the stability card start in the first screen of a laptop (#1305, thanks @Noschvie)

### Fixed

- **A device that moved to another address now shows its new IP within about ten minutes.** After another device answered at a device's stored address, TasmoFleet reads the device's identity again every ten minutes over MQTT alone until a read works, instead of waiting for the daily read. Nothing of that retry goes to the old address, and forged restart messages can no longer trigger identity reads there (#1410, #1333, thanks @Noschvie)
- **A network scan no longer proposes a device that reports an all-zero Wi-Fi MAC.** A scan ignores a device whose Status 5 reports the all-zero Wi-Fi MAC (an ESP32 with Wi-Fi off), as the MQTT path already does. Before, several such devices collapsed into one proposal and a stored zero MAC matched unrelated devices later (#1364, thanks @Beehtrix)
- **A topic check that lost the broker connection no longer reports a short list of replies as complete.** The check that listens for every reply on a device's topic (the Status 5 identity check before a transfer) now fails with a timeout when the broker connection dropped or was re-established while it listened, instead of returning the replies it got. A broker restart causes such a gap; so can anyone with broker access who connects with TasmoFleet's client ID (#1439, thanks @Beehtrix)
- **Restore keeps the risks you already accepted when another risk shows up before it starts.** When a second risk appears between the confirmation page and Start, the new confirmation keeps the risks already accepted instead of replacing them, so the restore no longer loops between two risks (#1415, thanks @Beehtrix)
- **A device name with a comma can be added as one policy exception.** Picking a device named "Lamp, left" from the list, or pasting the exact name and pressing Enter or leaving the field, adds one exception with that name instead of two exceptions "Lamp" and "left", which wrongly exempted other devices or tags. Any other text still separates exceptions at commas, and the exceptions field without JavaScript still splits at commas (#1366, thanks @Beehtrix) (#1484, thanks @Noschvie)

## 0.52.1 "Roter Sand" (2026-12-03)

### Upgrade notes: action may be required

- **A device stored by its Tasmota hostname and reached through NAT or a reverse proxy needs SetOption128 1.** TasmoFleet now sends the device's own IPv4 address, looked up from the stored name, as the Referer of every HTTP request (#1456). A device that is reached through NAT or a reverse proxy at an address that is not its own, and that is stored by its Tasmota hostname (a bare name without a domain), is refused from this version on, because the Referer no longer carries that name: on that device switch the Referer check off with SetOption128 1, which needs a web password. A device stored by its own IP address, or by a name that resolves to it, needs nothing

### Added

- **A rule's page can make its deviating devices compliant.** In the Deviate view of a rule's page, admins get a box per device that was read live, Select all and a "Make compliant… (N selected)" button that opens the same plan as the Deviating devices tab, so an Advisory rule can be fixed by hand from its own page. Required rules start ticked, Advisory rules unticked; devices known only from a backup have no box. Cancel on the plan returns to the rule page (#1241, thanks @Noschvie)

### Changed

- **Make compliant says in plain words what it does and its job page shows the progress.** The Make compliant plan says "TasmoFleet changes these settings on N devices now. Devices where it doesn't know the right value are skipped." and its confirming button reads "Make compliant", the verb of the button that opened it. The job page of a Make compliant run has a status line ("Changing 2 devices · 1 done", then "Finished · 2 of 2 devices changed"); while it runs nothing is primary and "Cancel remaining" is a quiet danger link, and once it has finished "Back to policy" is the primary button (#1139)
- **The GPIO templates tab and its apply preview speak plainly.** The tab leads with "Devices of the same model should have the same pin layout.", says Model layout, Same and Different pins instead of Reference, Matches and Differs, and offers "Make 2 devices match tpl-1…". FLAG and BASE show in the pin table only when they differ, devices that cannot be compared are one "Nothing to compare" card, the refresh on open is a ring beside Read again, the tick column is labelled "Include" and each box names its device, and New rule is no longer in this tab's header. The apply preview now says first that the devices restart, then lists what changes on each ("GPIO2: Led_i1 → Relay1"), keeps the exact Template command behind "Show the exact command", names one power-on sentence per device, and is confirmed once with "Apply and restart N devices" instead of a tick box plus a long button.
- **The Make compliant plan explains each setting and its footer lines up.** Every row of the Make compliant plan, Required or Advisory, has a muted second line with a short description of the setting and a link to the Tasmota docs; a click on it does not tick the box. The footer is one centred line with the hint first, then Cancel, Update plan and the primary Make compliant, and on a phone the hint wraps above the buttons. The rule editor's help knows more SetOptions (1, 55, 56, 57, 103 and 128) (#1239, thanks @Noschvie)
- **GPIO templates are the last tab under Devices.** The GPIO templates moved from a Policy tab to their own tab under Devices (#1457): the order is List, Policy, Device backups, Templates, and Policy keeps Rules, Deviating devices, History and Import / export. The page is at `/devices/templates` with its own "GPIO templates" header (no Policy header or summary), and its apply pages trail Devices / Templates / Apply. A GPIO template run's page says it was started from GPIO templates and leads back to them. Simple mode leaves Templates out of the menu, as it does Policy. Old links keep working: every address under `/policy/templates` answers a permanent redirect (308) to the same address below `/devices/templates`, query included, and the redirect is planned to go in 0.60.0.

### Fixed

- **A device that runs its safeboot or minimal firmware is now said so on its page, and what cannot work there is greyed out.** The device page of a device on the safeboot image (ESP32) or the minimal firmware (ESP8266) shows a "Safeboot" or "Minimal firmware" badge and an Overview banner that says how the device leaves that firmware (a plain restart starts safeboot again; a firmware upload or an update leaves it) and links the update wizard. Back up, Settings and Changes are disabled with the reason "Not available while the device runs safeboot firmware", the relay switches and the Policy tile say why they are off, and the Console says that safeboot knows only a few commands; Restart, the Console and Replace device stay. The Settings page and its save no longer read or write such a device when opened directly (they say that the device runs limited firmware, that its settings can be changed once the normal firmware is back, and lead back to the device page), so "The settings could not be read" is gone. Everything comes back by itself once TasmoFleet has seen regular firmware from the device again. Settings from the latest backup, a badge and filter in the device list and a "Restart into normal firmware" action are tracked in a follow-up issue (#1328, thanks @Noschvie)
- **Changing a device's address no longer leaves the network facts of the old address in the device page.** Changing a device's address or port (the Edit form, Discovery's address change, Replace device) makes its network facts (IP, gateway, Wi-Fi) count as unknown until the background reader has read them again at the new address (until then the Overview shows no IP or gateway from an older backup either); before, the device header compared the new address with facts read at the old one. The "The device reports ..." note therefore states the direction (the device reports one address, TasmoFleet uses the other) and links admins to "Change the address". Devices whose address was changed before this release keep their facts until the next read (#1404)
- **Restore explains why it cannot start when the device became unreachable after the confirmation page.** When the way to the device vanishes between the confirmation page and Start, TasmoFleet answers with the plain refusal (422) instead of an internal error (#1416, thanks @Beehtrix)
- **Devices added by a name with a domain or on a port other than 80 keep their HTTP API with the next Tasmota release.** Devices added by a name with a domain (for example `plug.home.internal` for the Tasmota hostname `plug`) or on a port other than 80 keep working over HTTP with the next Tasmota release instead of showing "HTTP API off (SetOption128 0)": that release accepts a request only when the device's own hostname or IP is followed by `/` in the Referer (GHSA-v6w4-vfv4-g4jr). TasmoFleet now sends `http://` plus the device's IPv4 address, looked up from the stored name for every request, never with a port or credentials (#1456).

### Security

- **A change sent over HTTP now goes only to the device it is meant for, and the web password goes only to a host that asks for it.** A write over HTTP (a Settings save, a console command, Make compliant, a GPIO template job, a power switch over HTTP) first asks the host at the device's address for its MAC, without the web password, and is not sent when that host reports another MAC or none, or when no MAC is stored for the device; the page says why, and Refresh identity stores a missing MAC. Writes over MQTT, reads and backups are unchanged. Firmware updates and the recovery commands of a device on minimal or safeboot firmware, which cannot report its MAC (Restart, OtaUrl, Upgrade, Upload, SerialLog, one at a time), go without that proof, and without the web password unless the host at the address asks for one. The health poll, and the HTTP check before a change of a device's MQTT connection or a backup only MQTT can carry, likewise ask without the stored web password first and send it only after the host demands one (#1395, #1438)
- **The size limit on the backup decoder's output now holds.** The 8 MiB limit on the output of the backup decoder (decode-config) was not applied, so more than 8 MiB of valid JSON was accepted. It is enforced now, and so is the 4 KiB limit on its error output (#1406, thanks @Beehtrix)

## 0.52.0 "Roter Sand" (2026-12-02)

### Changed

- **The New update page and its preview use plain words, and the release you pick is easier to see.** New update: the options are named for what they do ("Which devices", "How devices get the file", "Build override") with their explanation on the page, in a closed Advanced fold that opens when you chose something other than the defaults; the quick selection is called Quick select and starts with "Devices that can be updated"; the release choice shows a real radio button with a border that reaches 3:1 against the card, in both themes. The preview says how the update is sent once, in What happens, instead of on every device row (a device that goes another way keeps its own note), and shows file names, cache and download address in a closed Details (#1134, #1135)
- **The Firmware and release pages say each thing once, in plain words.** Firmware pages: the release notes have one name and one place, the release page ("Released 6 Oct 2026 · Release notes" on the Firmware page links to it; the notes dialog and "Upstream release page" are gone, the link to GitHub is always "View on GitHub"); release cards say "32 devices on this version" and the older releases are compact rows with version, date and device count instead of grey tags; the release page has one Update button and no longer repeats the files of the Firmware page; "Changes since" shows each chip in full and every row starts at one x; the prefetch page uses the Firmware page's badge words ("Fetching…", "Download failed") and a named progress bar; the delete page counts the devices and names the first five ("and 29 more"); the upload form says what it does in one sentence (#1136)
- **The policy rules table says in words how many devices meet each rule, and the warning about devices that break a required rule comes first.** Policy rules table, in words (#1137): the compliance column reads "48 of 56 meet it · 2 deviate · 6 not judged" instead of "48 / 56 · 2 deviate · 6 ?", and the bar carries the same sentence as its accessible name. The column "When it deviates" and the rule editor's group of the same name are called "Level", with the options Advisory and Required and what each means under the control. The banner about devices that deviate from a required rule stands above the table, under the tabs, and on a phone its Show button moves under the text. An empty Policy page keeps its tabs (Import / export is one of them), has no Import…, Export or second New rule button next to the empty card's one; the empty History page likewise.
- **New rule starts with the templates, each card says what it does for you, and the other two ways to start sit in a fold with their own buttons.** New rule, templates first (#1141): the page opens on the template cards at full width. A card names the template, says what it does for you ("Switches to and from summer time on its own", "Relays come back as they were after a power cut") and shows the command in smaller text below; a template that is already a rule is muted, says "Already a rule" and stays a link. Any command and Copy from a device moved into a closed fold, "Other ways to start", with the buttons "Set up a rule for this command" and "Copy a device's setting" (both "Continue" before, the first one primary); the fold opens by itself when a command is refused, so the reason is never hidden. The help under Any command reads "Not allowed: Status commands, secrets, and commands that act without a value." The empty Policy page draws the same cards in the same order.
- **The Deviating devices page is shorter on a phone, and the devices that cannot be judged are listed on it.** "Not judged" is a section below the list of deviations, with its devices and the reason for each, instead of a filter chip that switched to an empty table (an old `?show=unknown` link shows All). A row reads "300, now 60" on one line, "Device →" sits once on the device's header instead of on every row, and on a phone the family and address take their own line under the name. A long host name breaks at its dots and dashes, not inside a word (#1142, #907)
- **The policy history and its revert dialog are written in plain words.** A version imported from the configuration variable reads "Imported from the configuration file" by "System", a change reads "Expected value set to 60", "Expected value 60 → 300" or "Disabled" instead of the stored `expected "60" -> "300"`, and the revert dialog is titled "Revert rules to version N". The note about folded quick saves now sits above the list of versions, and typing "System" in the audit filter finds the import too (#1144)

### Fixed

- **You can reorder policy rules with the keyboard and by touch, and a drag starts only from the handle, so selecting a rule's text or following its link no longer moves the rule.** Policy rule order (#1138): the drag handle is a real button named after its rule ("Move Rule A"). It opens Move up and Move down, so the order can be set with the keyboard and by touch, and a drag starts only from the handle: a press on the rule's link or text no longer drags the row. The Move up and Move down entries keep their visible text and are named after the rule for a screen reader ("Move up: Rule A"). The hint under the table says how to reorder, and drops the drag half on a phone, where there is no handle.
- **The dashboard no longer offers New update when updates are switched off, and the switched-off pages lead an admin straight to the Firmware source setting.** With no firmware base URL set, the dashboard's New update button led to a page that only said updates are switched off; the button now shows only where the update page works. The switched-off pages (Updates, Firmware, Transactions) give an admin one button, Open the firmware settings, which opens the Firmware source card on the Advanced tab instead of the General tab (#1326, thanks @Noschvie)
- **Retrying a device's stored MQTT password no longer clears a newer refusal.** "Retry the stored MQTT password", and a blank own MQTT password on the Edit form, now take back only the refusal the page showed. A tab opened before another admin's change, or a form sent again after the device refused the password once more, used to clear that newer refusal, and the refused password went out again with the next transfer. Now the form sends the time of the password and of the refusal it showed, and the save says that the password part was not applied when either changed; a ticked Retry beside an untouched option no longer answers "saved" when a refusal arrived during the save. A page opened before this update answers once that it was out of date when you tick Retry or keep a blank own password: open the Edit form again (#1405)
- **A second device on the same MQTT topic is no longer missed when the topic is busy.** The check that listens for every device on an MQTT topic could miss a second device when many other messages arrived on the topic at the same time. It now learns nothing when it had to drop messages: the topic stays marked and a restore over MQTT is refused, instead of reporting the device alone on its topic (#1407)
- **A bulk command or an update no longer skips a device because a background read was running.** The background read of a device's broker host and identity kept the device busy for about five seconds, longer than a command waits for it, so a command that arrived early in that read was refused for the device with "Another operation on this device is running (broker read)". The read now lets go of the device between its two parts, so a command gets the device as soon as the first part is over, typically within a couple of seconds (a slow device can take longer) (#1441)

### Security

- **A device's stored web password is no longer sent to a host that does not ask for one before the device is recognised.** The identity check behind the background reads (network facts, broker, Settings and policy values) used to send a device's stored web password to whatever host answered at its address before the MAC was compared. It now asks without the password first, as the identity probe does, and sends it only to a host that demands it; a device that answers without a password also gets none on the Wi-Fi read (Status 11) of the network facts that follows (#1409)

## 0.51.2 "Cape Bruny" (2026-12-02)

### Changed

- **Devices → Device backups opens on the devices that need attention** These are the devices with no backup, a backup older than the limit, or a failed last run; while there are none, the page opens on All, and All has its own address (`?filter=all`). The device table shows 25 devices per page, and filter chips that count 0 are hidden (All and the one you are on stay). The columns read Backups, Files, Last backup and Result, "No backup" is plain text instead of a badge, and the Partial and Settings only badges open the device's Backups tab. The Storage card is one line of totals with a link to the devices without a backup, the three cleanup cards open with "Show affected devices (N)", "Show backups (N)" and "Show files (N)", and the Last run card points to the Schedule card. With 60 devices the page on a phone is about half as tall as before (#1127)

## 0.51.1 "Cape Bruny" (2026-12-02)

### Changed

- **The device Settings form is in plain words and shows what you usually change** The device Settings tab is in plain words and reads top to bottom (Names, MQTT, Network, Time, Power), in two columns on a wide screen and in the same order on a phone. The Tasmota options (SetOption0, 3, 4 and 19) sit in a closed "Advanced Tasmota options" fold with plain labels ("Home Assistant discovery") and the option as a small mono name after them; every help text is one sentence that says what the setting does. A device shows one friendly-name field per relay it reports, and the others wait in a closed "Add a name" fold. The bar says "Saved to the device when you press Save." and "No changes" or "N settings changed", and Reset and Save stay disabled until a field differs from the device (typing the old value back counts as no change, and so does the refresh that follows it); a fold you opened stays open when the form refreshes, and a fold holding a change you made opens when a save is refused, so no pending change is hidden. A settings tab that cannot be read says "Settings can't be read." with the cause and the way out, and "Back to the overview" is the main button. "tasmofleet's" in two help texts is now "TasmoFleet's" (#1120)
- **Replace device is one card with three steps, and the Edit form is in plain words** Replace device is one card with three numbered steps: the new device's address (with an example), what to copy (the four options now sit inside the form, with a line that these always come along) and Preview. "What happens" is three short steps, and the rule that the old device must stay switched off is said once, in bold, above the button. A refusal is a banner above the card that says "older backup" instead of "config dump" and links the Backups tab, or, when exactly one other entry sits at that address, that entry (the button says "Open the entry at this address", because it is the address that matches, not proven to be the board that answered). The preview's Backup row now names the backup's time and Tasmota version. The Edit form says "MQTT password" with the options "Not set", "TasmoFleet default", "This device's own" and "No password", names "File access" instead of two Tasmota commands, and "Skip in firmware updates" replaces "Exclude from OTA updates" (also on Add by address). "Delete device" moved below the form, away from Cancel and Save, and asks in the same dialog as the device header. "Remove the stored web password" now removes it, and "Retry the stored MQTT password" now clears the refused mark: both boxes posted a value the server did not read, so ticking them did nothing. Retry also retries the stored mode, never the one the form showed. A refused save with an invalid port keeps the web user, name, tags, notes and the firmware box you typed, and a ticked "Remove the stored web password" stays ticked. Add by address spells "host name" one way, the import summary counts devices it could not probe as "could not be checked yet", and System settings shows the default web user as text (#1122, #1130)
- **The Backups tab says which backups can be compared.** A backup that cannot be compared says why on its row before anything is ticked ("Can’t be compared: newer than the decoder", or that the decoder could not read it, or that it has no decoded copy; where no backup of the device can be compared, the reason is in its Details fold instead). Its box stays enabled, because Delete selected uses the same boxes and such backups pile up (backups of development firmware taken before this release, and every other version gap); while such a backup is ticked, Compare is off and the selection bar says why. Comparing two backups that cannot be compared used to end on a page about the decoder; when the decoder is older than the firmware, that page now names both versions (#1125)
- **Deleting backups names which ones, and "nothing to do" no longer opens a dead-end page.** Delete selected on a device's Backups tab, and Prune now as a page, list every backup that goes (its date, size and firmware, one row each) instead of only the count, so an irreversible deletion no longer has unnamed targets; the dates show in your own time zone like the list. The single delete asks once, in its question, instead of repeating the date in a row below. Delete selected with nothing ticked, Prune now with nothing to prune, and their twins on Devices, Backups (no backup or no file selected, only kept backups selected, no unreferenced file left) used to open a page of their own titled "Nothing deleted", with a button to the dashboard. They now go back to the list you were on, which says it in a banner ("No backup selected. Pick one in the list."); the banner stays until your next click and shows only while it is still true. A link with an id that is no number now answers 404 on Devices, Backups too, as on the device's own page (#1126)
- **Backups of development builds can be compared.** A new backup of a device whose firmware is newer than the decoder in the build part only, for example 16.0.0.7 with decode-config 16.0.0.0, is decoded now (with `--ignore-warnings`) instead of being kept as a .dmp only. Its row says "Decoded with older decoder (16.0.0.0 < 16.0.0.7)". Compare and the restore preview say that values may be off and show only which settings differ, not their values, for every role, because a password could stand under the name of another setting (unless the other copy is exact and holds the same value). Every other gap stays "decoder outdated", and backups taken before are not decoded again. Nothing but these pages and the check after a restore (which says so in its result) uses such a copy: a restore still asks what it asks for a backup without a decoded copy, no MQTT password is taken from it, and the policy passes it over (#1334, thanks @Noschvie)

### Fixed

- **A device's header names both addresses when the IP the device last reported differs from the address TasmoFleet uses.** While the IP a device reported at its last identity read contradicts the stored address, the header of every device tab says so and how old that reading is ("Reports 10.0.0.28 (read 5m ago). TasmoFleet uses 192.168.1.111."). The note takes no side and can be old: after the address was changed it shows the reading from before the change until the next identity read that works (#1404), and Refresh identity reads at once. No device is read more often than before and nothing is looked up for the note: a device whose new IP was not read yet gets no note (#1333, thanks @Noschvie)
- **A device that TasmoFleet reaches only over MQTT can take its New address, after you confirm it.** Discovered, New address: Apply no longer fails for a device that TasmoFleet cannot reach over HTTP at the new address. It asks the device for its MAC and addresses on its MQTT topic and then asks you, with or without a stored web password: "Apply" when the device proved itself over MQTT, "Apply without proof" when it did not. The question says what was found at the address and what goes there later. Nothing is applied without your confirmation, and the answer counts only for the device as it was when you were asked: if its name, address, port, MACs, topic or web login changed since (another admin, or discovery moved it), or the question expired or TasmoFleet restarted, it asks again and says so, unless the address needs no question any more (no password, proven over HTTP). The audit marks such a move `mac_unverified`, and another MAC at the address, another device on the topic or another address reported over MQTT refuses it, with a link to the device's Edit page. "Last seen" of a New address row shows when the device was last heard, not when the proposal was made, and a New address that discovery has overtaken with a proven one leaves the list (#1338, thanks @Noschvie)

### Security

- **Retrying the stored MQTT password never writes back an older one** Ticking "Retry the stored MQTT password", or leaving the own password blank, on the Edit form no longer writes the MQTT password that was read when the save started. If another admin or a backup changed it in that moment, the old value came back and a removed password was restored, or the next transfer sent TasmoFleet's broker password to the device's topic. Now neither writes a password: only the refused mark is cleared, and only while the password and the refusal are the ones that were read. If the password changed, or the device refused it again before a retry, the form says that the other changes were saved and the password part was not, and the audit log records it as refused; if the mark was already gone, the save simply succeeds. A form that does not say which password option it showed (a page opened before an old update) changes the option only when an own password was typed; if it posts another option than the stored one, the form says that the page was out of date and the option was not changed (#1122)

## 0.51.0 "Cape Bruny" (2026-11-30)

### Added

- **The Files list of a backup shows what was deleted since the last one** The Files fold of a backup run on the Backups tab now lists the files the previous run had and this one lacks, as muted, struck-through "Deleted" rows without a size, in a closed "Show deleted files (N)" fold inside the Files section (a rename shows as Deleted plus New; a folder that could not be read this time does not count as deleted). The download is a small "Download .tar" button beside the "5 stored · 6.6 KiB" summary, so it can be used while the fold is closed (#1246, thanks @Noschvie)

### Changed

- **The device console is easier to read: replies are indented and fold, the quick buttons say what they do, and Power TOGGLE says which relay is now on or off.** Console (#1121): a JSON reply is indented and folds into its first line (a native `details`, no script), where it was one long wrapped line. The quick buttons sit inside the panel above the prompt and carry a short description (`Status 5 · network`, `Power TOGGLE · switch the relay`, `Status 11 · state`, `TelePeriod 300 · report every 5 min`); what they send is unchanged, and Restart 1 still asks first. A reply that holds only relay states (`{"POWER":"ON"}`) is followed by a plain line such as `Relay 1 is now on`. A line under the header says what the console is for, the log is announced politely to screen readers, the focus ring inside the terminal reaches 4.5:1 in both themes, and Clear history is a real button. The panel is as tall as its lines (at least 320 px) instead of a fixed 440 px with empty space below.
- **Restart says when the device is back, and Delete is a dialog with one question.** Restart says what happens next: "Restarts Attic Plug. It is back in about 10 seconds; relays switch off meanwhile." in the dialog, the list's dialog and the page without JavaScript (#1123). Delete opens a dialog like Restart, from the device header, the phone's menu and the list's row menu, with one choice, "Also delete its backups" (off), and no acknowledgement; without JavaScript the same words and box are the page `/devices/{id}/delete`, whose blocked button is outlined. A delete request without `backups=delete` now keeps the device's backups (it used to delete them when the field was missing)
- **Backups of a device are short rows again, with two actions** The Backups tab lists each backup as its date and one line (size, Tasmota version, what started it), with Download and Restore… as the two visible actions. Keep forever and Delete… moved into a row menu, a kept backup shows a Kept badge, and the notes about an incomplete snapshot or missing files, and the file name, are in a Details fold on the row. A Settings only badge shows only on a backup that lacks the files the device's other backups have. The retention line reads "Keeps the last 10 backups, everything from the last 30 days, and backups you keep forever.", and the tab has no second Back up button: the header's Back up is the only one, and its answer now shows on the tab (#1124)
- **A network scan that finds nothing now says what to try next** The network scan's results page no longer ends in a dead end when nothing answered: it names the scanned ranges and offers "Add by address" and "Change range". The summary line leaves out zero counters ("254 addresses scanned, no Tasmota device found."), the ranges field, status and results sit in a card like the Add page's scan box, "Back to Add devices" is a button, a scan you stopped says how many addresses it probed, and a filter without matches no longer claims that nothing answered (#1129)
- **Add by address and the TasmoAdmin import say what they mean** Add by address shows the web user as text ("admin") instead of a read-only box that looked editable but sent nothing; "Use other login" opens a field for a device whose web user is not admin, and the address field says "For example 192.168.1.80 or plug.local". The web password is empty with "Uses the default device password" instead of 16 dots that hid where it came from. Setup's first-admin username is text too. The TasmoAdmin import shows its plan and its result in a full-width section below the cards, so a long name is no longer clipped: each row has the badge and the name on one line and the address and the reason under them. The words are New, Matched an existing device and Not imported, and a row that repeats another one says which device ("same address as Attic Plug"), not a row number (#1130)

### Fixed

- **Retry only appears on the latest failed backup** A failed backup attempt offers Retry only while it is the device's latest attempt. Once a newer backup or attempt exists, the failure becomes a muted "Superseded" entry whose error message stays readable (#1196, thanks @Noschvie)
- **A backup that is missing its files now says so** A backup whose files could not be taken (the device did not answer, its HTTP was down, the archive could not be built) no longer looks complete. Its row on the Backups tab shows a warning "Partial" badge and the reason, with a link to the device's MQTT password form or its Edit page on the newest one, and the Devices, Backups table reads "Partial" in the device files column instead of "Needs HTTP". The Last run line and the Backed up tile count partial backups apart ("32 backed up, 3 of them partial · 4 failed"). A device that has no file access at all (no file system, firmware older than 14.6.0) stays "Settings only", as that is normal for it (#1197, thanks @Noschvie)
- **The console's confirmation shows the command it is about to send, value included, unless the value may be a secret.** Console confirmation (#1329, thanks @Noschvie): the card showed the log's text, so `MqttHost mqtt.example.lan` read `MqttHost ***` and a typo could not be seen before sending. It now shows the exact command that is sent, in mono on its own line. The value stays masked (`Name ***`) for a password, key, token or Wi-Fi name, and for any command whose argument names one (a `Rule`, `Json`, `Publish`, `Br`, `Script` or `Backlog` part holding `WebPassword`, for example); a pasted `user:pass@` is masked too. The console log, history and audit log are unchanged.

## 0.50.2 "Sambro Island" (2026-11-30)

### Added

- **Simple mode, a lighter TasmoFleet for everyday use, switched with one button under Settings, General.** Simple and Full mode (#1051): Simple hides Policy, TasmoFleet backup, the Audit log, the Sign-in and Advanced settings tabs, the Roles card of Users and the policy words on the dashboard, the device list and the device page; Full shows everything. The mode only hides: every page still opens by its address and every check (update locks, the chip-family check, CSRF, sign-in, secret masking) works the same. A new installation starts in Simple when its setup is finished; an upgraded one stays in Full. The Mode card at the top of Settings, General switches at once, and `TASMOFLEET_UI_MODE` (`simple` or `full`) fixes the mode instead. Reset settings brings Full back.

### Fixed

- **A setting that is not a number, a duration, a network list or true/false now says what to enter.** Settings (#1357): a value that does not parse is refused with a plain sentence next to the field and in the start-up error of an environment variable ("Enter a whole number, such as 5.", "Enter a duration such as 720h (30 days).", "10.0.0.300/24 is not a network. Enter networks such as 192.168.1.0/24, separated by commas.", "Enter true or false."), no longer with the text of the Go parser (`time: invalid duration "abc"`). A days field (audit retention, backup minimum age) says "Enter a whole number of days, such as 30."
- **After a refused save, the Settings page still shows your unsaved changes.** Settings (#1358): the save bar compared a field with what the page loaded with, and after a refused save the page loads with the rejected value, so it read "No unsaved changes" with no dot on the tab and no warning on leaving. The server now draws the stored value next to every field (the broker host, port and TLS too) and the bar compares with it: a refused edit stays unsaved, leaving asks, and Discard shows what is stored.
- The audit log says what happened in words (#1359): an SSO sign-in reads "Signed in as admin", a changed role "Role is now operator" or "Role changed to operator", a new account "Added as admin", and an edited device "Changed the name and the tags" instead of the field names ("Nothing changed" when a save changed nothing); the log still never shows old or new values.
- **Cancelling an update while TasmoFleet sets the OTA URL no longer flashes the device** A cancel pressed while an update job was still setting the device's OTA URL, or checking the image for a push, no longer sends `Upgrade 1` or uploads the image afterwards (#1360): the job ends cancelled with "cancelled before the update was sent, nothing was flashed". A push through safeboot that is cancelled while the device switches into safeboot is not uploaded either, and the device is switched back to its app as before. A cancel after the update was sent still lets the device finish the stage.
- **A password or secret typed again for a new broker, sign-in provider, webhook or mail server is used there** A stored secret typed again with its old value in the same save that changes its target (#1361) is now stored for the new target: before, the MQTT password typed again next to a new broker address (likewise the client secret with a new sign-in provider address, the webhook secret with a new webhook address, the mail password with a new mail server or user) was dropped without a hint, so the new broker was used without a password, the webhook without its secret and the mail server without a login, and after a restart the page asked for it again. The audit log lists the secret as changed, masked.

## 0.50.1 "Sambro Island" (2026-11-30)

### Changed

- **Settings speak plain words, with retention in days and the configuration in one place** Settings in plain words (#1114): the health checks, firmware and update settings drop Tasmota's own terms ("Check devices over HTTP every", "Reread device settings every", "Devices updating at the same time", "Check for new firmware every", "Keep the newest firmware versions"), "Serve /metrics" is "Metrics for Prometheus" and the web password for new devices reads "Default web password". The audit retention and the minimum age of a backup are typed and shown in whole days ("Keep audit entries for 365 days", "Keep every backup at least 30 days: younger backups are never deleted, even above the count per device"); the stored value and the environment variables keep their form (`8760h`), and a value that is not whole days is shown as stored, never rounded. "Restart" badges are one "Needs restart" in the label row, and the banner reads "Restart the TasmoFleet container" with the running and the stored value of each waiting setting (a secret only says that a new value is stored). Settings, Advanced lists the container's configuration once, as one table of key, value and source, with keys that never break inside a word; About no longer repeats all of it, links to that table, uses the shared page header and says where its links open a new tab. A setting has one name on the settings page, in the audit log and on the Backups page.
- **MQTT, notifications and discovery settings read in plain words, and the broker looks the same in the setup and in Settings** Settings in plain words for MQTT, Notifications and discovery (#1115): the connection tests answer in sentences ("Connected to tcp://broker:1883 as tasmofleet", "Could not connect: ...", "Could not reach the sign-in provider: ...") instead of "MQTT connection test: failed: ...", a refused broker address says what is wrong with it (a loopback address is not used by the test), and the sign-in test is one button, "Test sign-in provider", that stays off while the issuer is empty. The setup and Settings draw the broker the same way (one label, "Broker host", TLS as a switch, and "Leave empty to poll devices over HTTP"). The topic field is "Topic pattern". Each webhook format shows a one-line example under the select instead of a long help text, "Blocked by this browser" is said once (by the Browser card), the channels say "Send a test", "Send by e-mail", "Sender" and "Send to", and the discovery card names Add devices, prints no topic wildcard and hides the scan fields while the scan is off.
- **The Sign-in settings use plain names, and the confirmation dialog says what it asks for** The Sign-in settings tab speaks plain words (#1116): "Sign-in provider address", "Client ID", "Client secret", "Groups that are admins" and "Groups that are operators" replace the OpenID Connect terms (the audit log and the restart banner use the same names), the identity provider is spelled out once, and the four settings that are set once and rarely changed (scopes and the three claims) sit in a closed "Advanced mapping" fold that opens by itself while one of them holds an error or waits for the confirmation. A setting that the container configuration fixes shows its value as plain text with "Set outside the app." instead of the dashed box and the variable name; Advanced, "Set by the container", lists those variables with the others, secrets as stars. The "Confirm it's you" dialog is one sentence: "To change Client ID (Sign-in tab) TasmoFleet asks for your password once. You will not be asked again for 5 minutes." names the first protected setting and its tab (after a wrong password, and for the snapshot download, the user pages and the style guide it names the whole action, "To download a snapshot of the database, ..."); with single sign-on it asks you to sign in with your identity provider's name. After a wrong password on the Snapshots page the dialog no longer says it is about the sign-in settings.

## 0.50.0 "Sambro Island" (2026-11-29)

### Changed

- **System settings has six tabs, a refused save opens the tab of the first problem, and the save bar names the changed tabs on phones too** System settings has six tabs: General, Network & discovery (the device networks with MQTT discovery and the network scan), MQTT, Notifications, Sign-in and Advanced (the firmware source, cross-check and update settings moved here from "Firmware & updates"). General links the device backups schedule and the TasmoFleet backup schedule, which live on their own pages. A save refused for a wrong value opens the tab of the first problem (before: the last one) and focuses its field, and a save that needs a confirmation shows it over the tab of the setting that needs it and comes back there; the save bar names the tabs with unsaved changes on phones too, its dot sits inside the page edge, and screen readers hear "Unsaved changes" on a changed tab; a field scrolled into view stops above the save bar instead of under it. The old addresses `?tab=discovery` and `?tab=firmware` open General, no redirect (#1113)
- **The Device MQTT passwords card groups devices by reason and shows only the ones that need you** On System, MQTT the Device MQTT passwords card says each reason once, with the count ("55 devices have no backup yet, so their password is read after the first backup."), instead of one row per device: a reason that resolves by itself is a closed fold of device names, and only devices that need your action are open rows with "Enter password" (with 60 devices the tab is about 1,500 px tall instead of 4,500). The four tiles are On this broker, From backups, Entered by you and Password missing, and each one filters the list through a link that also works without scripts. The refusal page for "Use the broker password" without a broker password is titled "No broker password set" and has one button, "Back to MQTT settings", to the Broker card (#1117)
- **The Audit log and a user's recent activity say what happened in words** Audit log and user pages in plain words: every action has a name a person reads ("Signed in", "Firmware reachability check", "TasmoAdmin import check"), and the Summary column is a sentence built from the details ("Imported 30 devices: 27 new, 3 updated", "Changed setting: Default device password") or "-", never a dump of field names; the raw action stays in the row's Details. A user's Recent activity reads the same words. The user page shows one banner instead of two for a proxy user and "Created ... by the admin command"; "Set a password instead" sits under the action buttons; the Account page is one card with the name and email as fields and the password form below; the Users page's safeguards read "Admins can't remove their own admin role." and "You'll confirm your password once every 5 minutes." (#1118)
- **The TasmoFleet backup page says it in short sentences, and the day picker stays on one line** On System, TasmoFleet backup the stored snapshots lead with the time they were taken in your browser's time zone (the file name moves to the line under it), and the UTC explanation is gone. The schedule names the server's clock once, the snapshots folder is named once ("Saved in ... Same disk as the database: protects against bad upgrades, not disk failure."), and the box about the file's contents is its warning plus a closed "What's inside" fold. The weekday picker of the snapshot schedule and of the Device backups schedule is one row of seven two-letter boxes ("Mo" to "Su", read out as the whole day) that never wraps (#1119)
- **Adding a user keeps what you typed when TasmoFleet asks for your password first** Users: "Add user" is a button that always sends the form. When the admin's confirmation is due, the add page comes back with the values kept (never a password) and the "Confirm it's you" dialog open; after a local password confirmation the form is ready to send (an initial password is typed again), after an SSO re-authentication it comes back empty. Behind a header-authenticating proxy the add page shows why it is view only and "Back to users", no form. The field is "Display name" on every page, and the users list's second line shows the username and the email only where they add something, no bare dash (#1148)

### Fixed

- The first-run setup no longer suggests a network its own scan cannot cover. A container on Docker's default bridge was offered the bridge's /16 with "Scan these networks" ticked, and Finish then scanned nothing and said nothing. The setup now suggests only private networks of /22 or smaller (a bridge from a custom address pool of that size can still be suggested), leaves the field empty and the scan box unticked when there is nothing to suggest, and refuses a range above /22 at the field when the scan is ticked, before anything is saved (#1325). The Docker hint now also says to use your container's name if you named it differently.

## 0.49.2 "South Stack" (2026-11-27)

### Changed

- A first run has an order: the empty Devices page shows administrators three steps (connect the MQTT broker in System, Settings, MQTT; add devices on the Add devices page; back them up with Back up all now) with Add devices and MQTT settings as the buttons, and operators keep "No devices yet". The setup asks for the MQTT broker before the device networks and says that HTTP is only the fallback, its connection test says "Saves nothing." where it said "Optional.", and the README Quick start and the Unraid template Overview walk the same steps and say where the setup link is (the container log). The dashboard heading is "Dashboard", the name the menu and the tab already used, where it said "Fleet overview" (#1050)

### Fixed

- The shell on a keyboard and a phone: the first Tab stop is "Skip to content", which jumps over the header and the navigation into the page. The phone drawer has a close button and keeps Account, the theme switch and Sign out in view while the list scrolls. The avatar no longer opens the same drawer as the menu button: it opens an account sheet with what the desktop user menu holds, and the account entry is called Account everywhere ("Account & password" and "Account · name" are gone). The line under the name says the role only (Admin, Operator), not how you signed in. The phone status bar says "Status" next to its caret and reads "No devices yet" instead of "All good" before the first device is added (#1077)
- Keyboard focus no longer ends under a pinned column of a table that scrolls sideways: Tab onto a sort link, a resize handle or a link in a column that has scrolled under the pinned ones now scrolls the table just far enough to show it with its focus ring, while Tab onto a pinned cell leaves the table where it is (#1275). The filter chips and tabs on a phone do the same inside their own strip: a focused chip is centred, so neither a sliver at the edge nor the fade cuts it (#1133, #1275)
- What's new now shows the 0.49.0 note about the new titles of the update messages as a warning at the top of that release instead of behind Details, and a changelog fragment can ask for action with the section "Upgrade notes: action may be required" (#1301)
- The browser tab of the Activity page reads "Activity" like its heading instead of "Updates", and the tab of the list filtered to one device reads "Activity of" and the device name (#1302)
- Needs attention lists a device once: a device with a pending address change, which was shown as that proposal and again under Offline, Differs from policy or another reason (and counted twice in the heading), is now listed as the address change only. The proposals (new devices and address changes) have a title now, "Waiting for a decision", like every other group of the card (#1303)
- A device that was restarted on purpose outside TasmoFleet (plugged in, MQTT settings sent over HTTP, a template change) is no longer shown as "Boot loop" when it ran for 2 minutes or more before each restart. A crash, watchdog or brown-out restart, short runs and the Wi-Fi config reboot cycle still count (#1308)
- Rules stored by `tasmofleet settings import` while the server runs now apply at once: Run now and the background reads judge the stored rules, so a new rule no longer stays "?" with its devices held back as "read recently". The server used to learn of a rule change only from the Policy page's own editor (#1309)

## 0.49.1 "South Stack" (2026-11-26)

### Added

- The device page opens the device's own web page: the Address row of the Connection card has an "Open web UI" link that opens it in a new tab, the same address the Devices list links to (never with the device's login in it), with a line saying it opens only where the address is reachable, such as your home network or a VPN. While a device is offline the address reads "(last known)", and the link stays, because its page may still answer (#1204, thanks @Noschvie)

### Changed

- **Add devices says where to start, and a discovered device has one Add that opens it.** Add devices: one line under the title says where to start, the manual box is "Add by address", and the TasmoAdmin import is folded once the fleet has devices. A discovered row has Ignore and Add only (the "Add…" twin is gone); Add opens the added device, and a device that answers with 401 is no longer added without its password: Add opens the address form filled from it with "This device needs its web password." ("Add N selected" adds the others and links each such device to its form; several added leave a banner with a link to the device list). The ignored help shows only with Show ignored, the doubled "discovery is off" text is one sentence, and the lookup is "Find a device by address" (#1110)
- **The device overview says each fact once and in plain words.** Device overview: each fact stands in one place. Stability keeps the restart numbers ("None in the last 24 hours, once in the last 7 days"), "Last restart" is the Uptime tile's, and the 24 hour signal and the Wi-Fi drops ("None since the last restart") moved to the Wi-Fi card, which is titled by its medium (Wi-Fi or Ethernet). The card with the paths is called Connection and starts with the address and IP address. What the device reports about its firmware sits in a closed "Firmware details" fold under plain labels (Build date, CPU speed, Settings memory used 445 of 699), the Tasmota names beside them. A fact that was not read is a dash, a Wi-Fi channel nobody reported is no row, relays show only their names, a device without sensors has no Sensors card and one without an energy meter no "no energy meter". On a phone a long Identity value (hostname, topic, OTA URL) sits below its label, and a date in Recent restarts stays on one line (#1112)
- The Devices list in plain words: the "MQTT · HTTP" column is "Reachable via" and names the channels that carry a device now ("MQTT", "Web", "MQTT, Web") instead of check marks, the search field shows an example ("Name, address or MAC"), Offline and Unknown are two chips that match the dashboard tiles (the tiles open them; the old "Offline / unknown" chip is gone, and a device whose version was only read over MQTT and that never answered is Unknown everywhere), and "Back up now" within the cooldown shows one warn banner, "Too many requests. Try again in a few seconds.", instead of a red toast with timing words (#1132). The row menu has "Open web UI", which opens the device's own page in a new tab (#1204, thanks @Noschvie)
- On a phone the Devices list gets to the devices faster: the filter chips are one strip that scrolls sideways (the edge that has more fades), Chip, Tag and Sort are folded into one "Filters" button that counts the Chip and Tag filters that are on, and "Select all" is a button of the bulk bar instead of a row above the cards, so the first device starts above 400 px on a 60-device fleet instead of 550 px. The Columns menu of every table opens on one checkbox per column; Pin left, Pin right, the arrows and dragging are in a closed "Customize order" fold inside it. Saved layouts and filter addresses are unchanged (part of #1133)

### Fixed

- The Devices list no longer cuts what it shows: the Address column is wide enough for a 15-character address or a 5-digit port with its link icon (#906), and in a saved layout a column that is too narrow for its own content (Last restart cut the end of its date) takes the room it lacks from columns that have more than they need, while the table keeps its width and a column you resize keeps the width you give it while you work on the page (#912). The tooltip of the OTA URL no longer covers the row above; that was fixed with the tooltip placement of #1073, and a test now guards it (#908)

## 0.49.0 "South Stack" (2026-11-26)

### Upgrade notes: action may be required

- The titles of the update messages changed: a finished update now reads "Job TX-0041: 11 ok, 1 failed" instead of "Update job #41: 11 ok, 1 failed", and the delivery status reads "job TX-0041 (partial)". This is the title of a webhook, ntfy or Gotify message and the subject of the e-mail, so a filter or rule that matches the old text needs the new one. The link in the message and the JSON fields stay as they were. The switch in Settings, Notifications is now called "Update finished" (#1107)

### Changed

- Navigation: one name per page. The Dashboard is a plain top-bar link without a one-item sub-navigation row; breadcrumbs show only from three steps on (a device's page keeps its Devices crumb back to the filtered list); the menu offers each role only the pages it may open, so operators no longer see System; "Add" left the Devices menu and the Devices list has one "Add devices · N new" button (Scan network left the header, and an empty list's header has no buttons); the style guide is linked from About instead of the System menu; Devices > Backups is now "Device backups" and System > Snapshots "TasmoFleet backup". Addresses do not change (#1106)
- Activity instead of Transactions: the page under Updates and the dashboard card are now called Activity, with the subtitle "Updates and other changes sent to devices, with a log for each device." Every entry is a job and has one name everywhere, TX-0143, and in a sentence "job TX-0143": on the device page, in the audit log, in the messages after Back up, Send command and Make compliant, in the retry and cancel pages and in the firmware cache. "Transaction #141" and "update job #41" are gone. The address /transactions does not change, so old links keep working (#1107)
- **What's new lists one headline per change and shows the last five releases** Each release names its changes in one line each, without migration names, column names, issue numbers or credits, and keeps the full text behind a "Details" fold, so the page is short enough to read. A Breaking change is a warning at the top of its release. The page shows the newest five releases, and when more than five are new it says how many older ones the full changelog holds; the jump card lists the same five and the "Older releases" fold is gone. A changelog line gets its headline from an optional `user:` line in its fragment, else from its first clause (#1108)
- Dashboard: an empty fleet shows one button, Add devices, and no header buttons (an operator reads "No devices yet. An admin adds them." instead of a card with nothing to click). The tiles and the device list's chips use the same words, Update available and Differs from policy, and the policy tile reads "3 devices differ from 2 rules; 6 not checked yet". Needs attention counts its entries in the heading and says what it holds; it is grouped by reason, each group shows at most five devices and says "Show all 7" (a link to the matching device list) or "2 more", so a long Offline list no longer hides the devices that differ from the policy. On a phone the tiles are compact and Needs attention starts in the first screen (#1109, #1247, thanks @Noschvie)
- Setup and sign-in speak plainly. The first setup screen says "Open the setup link from the TasmoFleet log. It is printed once at start." with the Docker command (`docker logs tasmofleet`, with a Copy button) and "Unraid: open the container's log", instead of a shell line with a placeholder, and a wrong link gets "That link is not valid. Use the newest setup link in the log." With single sign-on on, the sign-in page leads with "Sign in with <provider>" (or "Sign in with single sign-on") and keeps the local form behind "Sign in with a local account", which opens again with the answer to a local attempt; every local form says "Forgot your password? Ask an admin to reset it." The generated password is a "temporary password" everywhere (the add form, the reset dialog, the user's page, the expired sign-in message "This temporary password has expired. Ask an admin for a new one."); the forced change explains the rule under New password instead of a list that looked like a live checklist; and the page that shows it is titled "Password reset" (or "Account created"), shows the value in a read-only field that selects itself and copies exactly, and has Back to users besides Done (#1111)

## 0.48.1 "Kannonzaki" (2026-11-26)

### Changed

- The stylesheet switches layouts only at the widths the design system lists (phone below 45 rem, tablet from 45 rem, desktop from 75 rem, and four named component widths), and a test fails on a media query in px or on a width off the list. The 16 other widths folded into it, so a few layouts change at a neighbouring width: the relay boxes of a device (two columns up to 1199 px, one up to 719 px), the template grid of the new rule page (two columns up to 1199 px), the rule page's editor and devices card (side by side from 1200 px instead of 1344), its Applies to columns (from 720 px instead of 832), the separator in the device list's toolbar (from 1200 px instead of 1120) and the two phone rules at 719 and 640 px, which now follow the 720 px phone switch. All tones are one set now, `.t-ok`, `.t-warn`, `.t-danger`, `.t-neutral` and `.t-accent`, read by badges, banners, toasts, notes and the status bar; the `.tone-*` classes, `.t-bad` and the `--banner-*` and `--note-*` variables are gone, and a tone is called danger or accent where it was called bad or info. Colours do not change (#1102)
- A link looks one way: accent text that is underlined in running text and on hover. In a table cell it is weight 500 with no underline at rest, whether it is a device name, an address or an external link (device names were the text colour in 600, addresses grey in 400), and a card header's link ("All devices", "History") and "Show N older releases" get an underline on hover instead of a darker colour. The mono font is for addresses, MACs, versions, ids and commands only: device names on the policy pages (a rule's Devices table, the deviations, the GPIO templates) and in the Identity card, the dates of the activity lists and the Recent restarts, and the "MQTT ✓ · HTTP ✓" of the Devices list are in the page font now (#1103)

### Fixed

- Six WCAG 2.2 AA failures that the design review found are fixed. The label of a hovered or pressed red button (Delete, Restart and the like) reads at 7.5:1 in the dark theme instead of 3.1:1 (#1266). The switch knob is dark in the dark theme and the checked warn switch has a darker track, so both show on their track at 3:1 or more (#1267). The fleet health bar and a rule's compliance bar fill with the text colour of their tone, 6:1 or more on the track, and a line in the track's colour divides online from offline from unknown, so they no longer differ by hue only (#1268). The sort links in a table header are at least 24 x 24 px (#1272). The device list shows a long name in full instead of cutting it after two lines (#1273). A control that takes the focus by keyboard scrolls clear of the sticky header and the status bar instead of under them (#1274). Focus under the pinned columns of a table (#1275) is not fixed yet

## 0.48.0 "Kannonzaki" (2026-11-26)

### Changed

- The stylesheet writes the design system's values as tokens, and a test now fails when a colour, shadow, layer, duration, radius or focus ring is written as a literal again. Every bar fixed to the bottom edge (status bar, phone action bar, bulk bar) has the same shadow, where three of them had their own; the phone status sheet takes the menu shadow. Every modal dims the page by the same amount (the navigation drawer was 5 % lighter than the dialogs). The keyboard focus ring is one ring on every control: text fields now draw it 1 px further inside, and the narrow marks (a locked checkbox, the backup pin, the column handle's focus) share one 2 px radius. Switch knobs, the white text of a filled danger button, the live dot's pulse and the transition times come from tokens; under "reduce motion" the switch knob, the chevrons and the progress bars no longer animate (#1099)
- Every font size and weight in the stylesheet comes from the type scale, and a test now fails when a size is written as px or rem, or a weight other than 400, 500 or 600 is used. Four sizes the design system had planned exist as tokens (dialog title 16, empty state heading 17, sign-in title 20, error page title 26). Headings collapse to the scale: card and section headings are 14 px (the firmware card "Tasmota 14.3.0" was 16, the replace-device cards and the update run title 15), 15 px is left to the release notes, and headings in the device overview cards stay 13 px. Sizes between the steps move to the nearest one: the 10 and 11 px badges and carets are 11.5, 14.5 and 15 px text is 14, the dense audit and job rules written in rem (12.8 to 14.4 px) follow the scale, and the 24 px count in the backup tiles is 22. Bold, extra bold and the 550 label weight are 600 or 500 (#1100)
- Every gap, padding and margin in the stylesheet comes from the spacing tokens, and a test now fails when one is written as px or rem. The space between sibling cards is one value, 16 px, on every page: it was 12 px from the tile row to the Relays card and from there to the cards below on the device overview, 16 px in the card stacks, and 20 to 24 px on the new rule page and the rule page (a card's own margin added to the gap of the grid that holds it). Spacing written in rem moves by at most half a pixel to the nearest token, and the unused rule page layout styles are gone (#1101)
- Every date and time is written one way, from one set of named formats: a date ("20 Nov 2026"), a date with its time ("20 Nov 2026, 14:17"), a month and day, and a relative day ("Today 14:17", "Yesterday 21:10", else the date with its time, without the year in this year). The same instant used to read "11/20/2026, 02:17:25 PM" in one table and "20 Nov, 14:17" in the next, because twelve formats were picked per place. The seconds are gone from the text (the tooltip keeps the full instant with its zone), hours have no leading zero in a 12-hour locale ("3:00 AM"), the browser's locale still decides the order and 12 or 24 hours, and a bare clock time stays only on a line that already names the day. The restarts list on a device and the "Next try" line now say "Today" before today's clock time, and the storage and subscription lines show the time with the date (#1104, part 1)
- One word per result across the app: a finished success reads Succeeded (it was Completed, OK and Done in different places), a job that waits for a free slot reads Waiting (it was Queued), and a transaction whose devices ended differently says it in the same words as counts ("30 succeeded · 1 failed", "Succeeded on 3 of 5"). The user page's activity, the backups table and its restore list, the result of a device setting, the transaction page's progress line and cancel text, the bulk result and the firmware download badges follow, the firmware badges in sentence case (Cached, Failed, Fetching). Stored values do not change, and Refused, Not started and a device's Done step keep their words (#1105)

### Fixed

- Dates that the server wrote into a sentence are now drawn like every other date, in the browser's own language, order and time zone: the release cards of a new update, the date of a release and of a cached file, the rule history (its day titles and the Revert dialog), where a value in a policy came from, the delete and restore confirmations of a backup, the "has not answered yet" banner of a device, the comparison of two backups, the restore and replace pages, a user's creation date and one-time password. The last-contact tooltip of a connection channel no longer shows a server-zone date and says how long ago instead. Sizes are written one way, in KiB and MiB, on the Firmware page, the update preview and the transaction page (#1104)

## 0.47.2 "Pigeon Point" (2026-11-26)

### Changed

- Data tables share one header style, one pager and the markup a screen reader needs: every table has the same 38 px header band in sentence case (the plain tables of About, Backups, Policy and the system settings and the GPIO pin tables joined the band the keyed tables had), the header cells of the device list, audit log and policy rule tables say they head a column, and the audit and policy rule tables carry a caption that names them. The policy rule table now fills its card edge to edge. The pager is a design system component used by the audit log and a device's history (part of #1094)
- Filter chips and tags look and size the same on every page: a chip is a 28 px pill (44 px on a phone) and a tag an outlined label, where eight different styles drew them before (34 px or 28 px, a 7 px radius or a pill, a selected look that was inverted on some pages and tinted on others). The chip in use is tinted, never inverted, on the device list, the Backups and Policy filters, Add devices, the policy rule's scope, the weekdays of a schedule and the update's quick picks. The source of a discovered device on Add devices ("MQTT discovery", "Network scan") is a tag instead of an accent badge, because it says where a device came from, not what state it is in (#1095)
- A selected or pressed control is the accent tint everywhere and nothing is drawn inverted any more: the pressed buttons, the open row menu, the bulk bar of the device list and the selection bar of the Backups tab, which are surface bars now. There are two switches: a setting switch (38 x 22, System settings and the rule editor's Enabled, which was a bare checkbox) and a power switch (34 x 20 in a 44 px high target in the device list, on the cards and in the relay box, where the list row's target was only 32 px high), with one off look. The Backups tab and the list of orphaned backups say "Select" in the bar and below the list, and a rule's "History of this rule" says how many versions it holds. The Reset to default control of a setting (A6-046) was already real text since #1075 (#1096)
- A device's connection status looks the same everywhere: the device list, its phone cards, the device header and the dashboard's "Needs attention" list all show one tinted badge with a dot and the word (Online, Offline, Stale, Unknown, Auth failed). The header badge is 20 px like the list's and says "Updating" in the accent tone while an update holds the device; an attention entry that is not a connection state (weak signal, policy deviation, the broker's ACL) keeps its dot, and an offline entry now reads "Last seen 5h ago" beside its badge instead of repeating the word. The tiles of the device overview and the rule page are one component: a word as a value ("MQTT · HTTP", "Login refused", "Ethernet") is set at 18 px instead of the 28 px of a number. On the policy page a paused live check is amber instead of grey, and the deviating count says "(values from 02:28 PM)" so a number that is no longer refreshed is marked where it stands (#1097)

### Fixed

- Destructive actions confirm the same way everywhere: the confirming button is red and repeats the action with its object ("Power off 6 devices", "Restore backup", "Cancel remaining") in the dialog and on the page without JavaScript, which used to disagree (Cancel remaining was blue in the dialog and red on its page; Restart, Restore and Power off were blue). The dialog and its page ask the same question, a confirmation page no longer repeats its title in a card heading, and a destructive dialog opens with the focus on Cancel instead of on the first button in it. The console's quick Restart 1 opens the restart confirmation instead of sending at once (the typed command line is unchanged), the rules list has one delete dialog instead of one per rule, a cached firmware file is deleted from its row menu with "Delete N unused" below the list, and Deactivate is a default button in the user page and the row menu alike. The triggers of Reset settings, Restart, Restore, Delete and Deactivate lose the "…" they never needed (#1093)
- The lists of firmware files no longer shift their columns with the state of each file: on the Firmware page the chip, the device count and the size start at the same place in every row whether a file is cached, failed or still to prefetch, the release page and the prefetch run put the state in one column too, and on the prefetch run a failure shows a short "failed" badge with its reason on a line under the file (#1094, part 3)
- The transaction history is a table with a column of its own for the result, so the badges no longer start at a different place on every row on a phone, and a tap anywhere on a row still opens the transaction. The status badges of a user's recent activity and of a device's activity stay in one column at the end of the row instead of dropping under the text, the badge no longer touches the transaction link, and a state change seen on the device's LWT topic reads "MQTT LWT topic" instead of "mqtt lwt" (part of #1094)
- System settings and the setup mark every refused setting, not only the first one: a setting that cannot be read at all (for example "abc" as an interval) or two intervals below 1s no longer hide each other, so the summary "Fix 2 fields. Nothing was saved yet." appears when two fields are refused. A wrong broker port or TLS value is still reported on its own (#1236)
- The Source column of a policy rule page no longer says "no backup yet" for a device that has backups but whose backups cannot answer the setting: it says "not in backup", and an offline device is marked "offline ·" first (#1240, thanks @Noschvie)
- The drift view no longer reports the free PSRAM of ESP32 devices (`Status4.StatusMEM.PsrFree`) as a change: the list of ignored memory readings named a key Tasmota never sends (#1245, thanks @Noschvie)
- A switch on the device list that could not be sent now always says so ("<device> relay 1 was not sent: no connection"), also when a live update redraws the switch while the click is on its way; before, the message could be missing and the switch silently stayed as it was

### Security

- github.com/gorilla/websocket at the fixed commit d67f418 (GO-2026-6278, a weak random source for the WebSocket mask key; reachable through the MQTT-over-WebSocket client, found by the nightly govulncheck) (#1249)

## 0.47.1 "Pigeon Point" (2026-11-22)

### Changed

- Every banner is the one banner component, with at most one action: the policy overview's deviation banner keeps Show (Make compliant is on the Deviating devices tab, where its dialog on the overview is gone), the device name offer keeps "Use device name" and Keep moves into the Device name row of the Identity card, the add-devices address confirmation says "go back" as a link, and rules that overlap are one banner with the conflicts as a list. The shell's flash, setup notice and connection banners stay under the breadcrumb, above the page's own title, as the design system says (#1091)

### Fixed

- A long value on the Make compliant plan (a firmware URL) wraps inside its card instead of widening the page (#1091)
- A form never shows the same error twice: a wrong sign-in puts its message and the attempts left under the password field and no longer in a banner as well, and one refused field on Add user, the first admin account, Edit device, the setup, System settings and the device Settings tab shows only its own message. When two or more fields are refused, one summary says "Fix 2 fields. Nothing was saved yet." everywhere in the same words; a refusal that has no input on the page (the role of a new user, a setting of another page) is named in a banner instead of being lost (#1098)

### Security

- Ending all sessions of an SSO user now checks that the acting local admin is still an admin when the sessions are deleted, like ending the sessions of a local user does; a stale admin gets "Your account changed while the request ran" and nothing is deleted (#1227, follow-up of #1203)

## 0.47.0 "Pigeon Point" (2026-11-22)

### Changed

- The Copy button is one small button everywhere: the one-time password page no longer draws it as a primary button, and the policy export's Copy is as small as the other Copy buttons (#1092)
- Phone controls are 44 px tall instead of 40 px, the size Apple's guidelines and WCAG 2.5.5 ask for a thumb (#1169); desktop sizes stay

### Fixed

- The dashboard shows a finished transaction as a compact row with its result and the time it ran, and keeps the expanded progress card for transactions that are still running, which now say when they started; the dashboard switches on its own when a transaction ends (#1199, thanks @Noschvie)
- Status 9 on a device without energy monitoring that has SetOption4 1 is now the same Command Error over MQTT as over HTTP: the read no longer waits for the timeout, the device's next reads are no longer switched to HTTP, and a backup no longer lists Status 9 as not read when HTTP is unavailable. A failure of another Status (another client's, another index) no longer answers or fails TasmoFleet's own Status read or the Status 11 that confirms a light change. The simulator publishes such a failure where the firmware does, on RESULT (#1209)
- The Sign-in tab now says "In use now: Single sign-on." (or Local accounts) while the mode can be changed, and keeps saying it until the restart that applies a saved change (#1220, follow-up of #1087)

### Security

- Ending a single session of another local user now checks that the acting admin is still an admin (#1203)

## 0.46.2 "Cape Agulhas" (2026-11-22)

### Fixed

- A refused, missing or switched-off page keeps its place and offers a next step. A person who signs in without any role now gets a card with Sign out and no navigation (the shell used to offer links that all answered 403 again): "You can sign in, but your account has no access to TasmoFleet yet. Ask an admin to give you a role." An operator who opens an admin page by a bookmark stays in its group (a device's page inside the device's header with its tabs, Add on Devices, the policy pages on Policy, the settings pages on System), the first button leads back to what they can open there and the second to the dashboard, and the text says "Only admins can do this" and what to do instead of listing admin areas. A switched-off feature tells an operator "This feature is switched off. An admin can turn it on." and shows an admin the setting's name. Error pages are a card centred on the page, the 404 reads "This page doesn’t exist" with "Check the address, or go back to the dashboard." instead of guessing a cause, and the browser tab's title is the heading (#1085).
- The Sign-in settings tell the truth about the active mode: behind a proxy the mode reads "Sign-in is handled by your proxy (header)" instead of the raw value, the Identity provider card says "Only used when sign-in mode is Single sign-on." and is inactive unless that mode is on (also when the environment fixes the mode, and without JavaScript), the Roles and claims card is inactive only with local accounts, and a mode card with nothing to change no longer says "Asks you to confirm" (#1087)
- The connection banners no longer float over the page: "Reconnecting…" and "Connection to the server lost" sit under the breadcrumbs and push the page down by their height once, so they never cover the title or the first rows, and Offline does not move the page again. The Reconnecting banner no longer counts attempts, and the Offline countdown is no longer read out by screen readers every second. The Dashboard's subtitle no longer claims that state streams in live while the stream is down: it says "12 devices", and "12 devices · Values from 14:20" while there is no connection (#1089).
- A failed release check on the Firmware page is one warning banner, "Could not check for new releases.", that says what still works and has one Try again, instead of the same error three times in red with two Try again buttons and the raw error text (a source address and status code); the details are in the server log. The header only says "Last check failed", "Upload custom firmware" has one entry (the drop zone's "choose a file") instead of two, and "Update 0 devices…" on the Firmware and release pages is a blocked button with its reason as text instead of a link that still opened the update form (#1090).
- The device Changes tab's browser title reads "<name> changes" instead of "<name> drift"; the address stays /drift (#1211)

## 0.46.1 "Cape Agulhas" (2026-11-21)

### Fixed

- The Changes tab (was Drift) no longer shows read errors as changed settings, and says in plain words what differs from the last backup (#1083).
- The Policy page shows its fleet counts as one summary line with the live check on Rules and Deviating devices only, so the rule list starts higher on a phone, and History and GPIO templates no longer show rule counts above content they do not describe; the templates page says "Can’t be compared" instead of "Not judged", and a rule's page counts its devices one way ("applies to 56 of 60 devices", "In scope 59") (#1086).
- The policy rules file uses the words of the page: the export says `"level": "required"` or `"advisory"` and `"expected"` instead of `severity` (`warn` / `info`) and `want`, and the import and `TASMOFLEET_POLICY_RULES` read both spellings, so files written before keep working (a file that gives both with different values is refused). Import / export is now a tab of the Policy page instead of a page of its own; the import preview lists every rule as New, Changed, Unchanged or Removed (removed rules by name), says in a warning above the button that the file replaces all current rules, and the button reads "Replace rules with these 5". A file exported by this version cannot be imported by 0.46.0 or older, and the same goes for the policy rules inside a settings file written by `tasmofleet settings export` (#1088).

## 0.46.0 "Cape Agulhas" (2026-11-21)

### Changed

- Admins can end all sessions of a local user (#1162)

### Fixed

- An offline or never-answered device says so once and shows no stale Stable or 2 / 2 (#1082).
- A form left open past a sign-in change and an SSO account without access end on a styled page with a way forward (#1084).

## 0.45.2 "Rubjerg Knude" (2026-11-21)

### Fixed

- Meaning that was only in a tooltip or only in a colour is now on screen. On the Devices list the update badge says which version ("Update 14.3.0"), a device whose settings differ from the policy says "1 off policy" or "3 off policy", and every status but Online shows its reason as text ("no message for over 11m", "no answer", "login refused", "not heard from yet", "MQTT down · HTTP only"), in the table and on the phone cards. A firmware download that failed says why in a line under the file, on the Firmware page and on the release page. The import plan's Create, Merge and Reject badges carry a glyph, and Reject is a warning instead of a failure. The Actual value of a deviating setting carries a "≠" and "Differs" for screen readers. The transaction progress bar reaches 3:1 against its track in both themes, and done, running and failed differ by shape: a solid bar, stripes, a checker. A tooltip in a table is centred on its badge wherever the previous one stood (#1073)
- Controls that repeat per row now say which row they belong to, for screen readers: a power switch on the Devices list is named "<device> relay 1" and reports on or off as a switch instead of repeating "Toggle relay 1, currently ON" for every device, the row menus are named "Actions for <name>" and no longer claim a menu role whose arrow keys never worked, the Add and Ignore buttons of Needs attention name their device, each audit Details button names its event and controls its detail row, Use as reference and the pin tables on the GPIO templates page name their device, the rule editor's change note has a visible label, and the username field no longer capitalises or spell-checks. "Keep me signed in" is no longer ticked by default (#1074)
- Tab rows and filter chips that scroll sideways on a phone fade the side that has more, so "History" on Policy and "Replace device" on a device page can be found; the phone header names the area (Devices, System) instead of cutting the page title mid-word; the setup steps show the current step's label whole; and the device header keeps Restart and Back up with Edit, Replace device and Delete in a menu, and wraps a long hostname (#1079)
- The Backups card no longer reloads on every device change, so focus and open folds stay; its Runs and Files headers now say "Backups" and "Device files" in text (#1153).
- On a phone, a user with a second badge (Password change due, Deactivated) in the Users list shows its badges on a line under the name, so the name is no longer squeezed into a few characters and broken inside words (#1182)
- The offline banner on a device page no longer says that Restart, Back up and Refresh identity "are disabled": it says Restart and Back up wait until the device answers again, because since 0.45.1 those buttons are blocked with a visible reason instead of disabled. Switching and Refresh identity give their own reason, so the banner does not repeat them (#1183)
- The device list on the page of every bulk action (Back up all now, Restart, Power, Send command) is sorted by name, ignoring case and umlauts, equal names by address, instead of an arbitrary order (#1188, thanks @Noschvie)

## 0.45.1 "Rubjerg Knude" (2026-11-21)

### Fixed

- A button that cannot act now says why as text on the page, and keyboard and touch users reach it: Restart, Back up and Refresh identity on the device page (offline, no way to reach the device, HTTP API off), Retry failed while a transaction runs, the actions of a user page and Back up now on the Backups tab. A device that cannot be backed up says so in the empty Backups tab instead of offering a disabled button (#1072)
- The info buttons (ⓘ), the settings "Reset to default" controls and the new update's "Select", "Older releases" and log links are 24 px or larger targets, and "Reset to default" says so in words on every field width instead of showing a bare arrow on narrow fields; ticked it reads "Undo" (the field already shows the default), and the count inside a filter chip keeps its full strength instead of being dimmed by opacity (#1075, #1174)
- The users list keeps every badge in its column; "Must change password" is now "Password change due" (#1080)
- Devices → Add → Discovered: the IP column shows a full address instead of cutting it, and the name column wraps instead of ending in an ellipsis (#905). "Show ignored" is a real checkbox with an Apply button for browsers without JavaScript, known devices that announced a new address or a conflict are rows of the same table with a badge instead of separate cards, the topic, the old address and what Add… does are written on the page instead of in a tooltip, the heading counts everything the table holds ("Waiting for a decision"), and one pair of words is used everywhere: Ignore and Show again (#1081).

## 0.45.0 "Rubjerg Knude" (2026-11-21)

### Fixed

- Offline devices, rules that are not judged or disabled, and switched-off settings keep readable text and say their state in words (#1071).
- Inline banners keep their 820 px reading width on every page (the System MQTT page showed the broker ACL warning across the whole content width), and the setup's broker ACL help link is a text link inside its sentence (#1078)
- The broker ACL warning is one short warn banner and shows only where a broker is configured (#1078).

### Security

- A broker or sign-in URL whose password holds an unencoded `#` or `/` is now hidden whole on the About page, in the settings form and in the audit trail; before, it was shown with the password. The hidden user information reads `***@` instead of `%2A%2A%2A@` (#1055)
- A webhook URL whose password holds an unencoded `#` or `/` is now hidden whole in the webhook settings audit; before, the audit showed the part of the password before the `#` or `/` (#1167)

## 0.44.0 "Montauk Point" (2026-11-20)

### Changed

- The audit log's result, its pager and the About and What's new buttons use the design system's badge and buttons; the result's colour now always agrees with its word (an event with no result or "role changed" is green, a refusal that only the detail names is amber), and table headers no longer fall back to upper case (#1069).

### Fixed

- SetOption19's label and help say what the firmware does: On stops the announcement Home Assistant's Tasmota integration needs (#1063).
- Setting help texts no longer present one power-loss policy as the fleet policy (#1064).

## 0.43.0 "Les Eclaireurs" (2026-11-20)

### Added

- The shared-topic check before an MQTT write is now visible: a Topic check card under System → Settings → MQTT says whether all device topics are unique, lists every collision with the devices involved (a GroupTopic equal to another device's Topic, two equal Topics, overlapping command topics, a Topic equal to `tasmotas`) and, apart from them, the devices not fully read yet; the Identity card of a device whose MQTT writes are held back names the colliding topic and the other device. A GroupTopic several devices share, such as `tasmotas`, is no collision. Right after a start or an upgrade the card lists devices as not fully read yet until the background reader has asked each one (one device every 2 seconds) (#1047, thanks @Noschvie)

### Changed

- One rule now builds the breadcrumb trail of every page, and it always agrees with the lit tab of the sub-navigation: a page under a tab names that tab (`Devices / List / Bulk action`, `Updates / Transactions / TX-0012`, `System / Settings / Advanced / Reset`), a device hangs directly under Devices (`Devices / kitchen / Edit`, never "Device"), the list and the Transactions page read `Devices / List` and `Updates / Transactions`, and a transaction started from Policy now lives on the Transactions tab. System confirmations start with System. Visible change: a device page (tabs, edit, restore, delete) no longer lights the List tab, because a device belongs to the whole Devices area; its Devices crumb leads back to the list as you left it on every device page (#1000, thanks @Noschvie)

### Fixed

- A refresh of a device on Ethernet no longer queues a background network read that could only repeat the Status 5 the refresh had just stored. Over MQTT that read held the device's topic for the 1.5 second hear-all window and could delay the next refresh. A device that moves from Ethernet to Wi-Fi still gets its Wi-Fi facts, because the decision follows the refresh's fresh Status 5 and not the stored facts (#1015)
- For a few seconds after TasmoFleet first found out that a device's HTTP API is off, the device page said "HTTP API off" but still offered the relay switches, Restart and Refresh identity, which then failed: the page decided the buttons from the health tracker's record, the Reachability tile from the router's newer finding. The buttons now follow the tile at once (#1043)
- The test of the Ethernet card (subnet mask and DNS after Refresh identity) could pass although the refresh read nothing, because earlier tests had already stored the same values: the simulated device now reports other values right before the refresh, and the test expects exactly those. No change to the app itself (#1044)
- The device console, the audit log and the bulk command preview now show the value of `GroupTopic1` to `GroupTopic4` like they show `Topic` (`GroupTopic2 tf-livetest` instead of `GroupTopic2 ***`), so you can see what you are about to send and what was sent; a login pasted into it (`user:pass@`) is still masked, the command stays admin-only, and the console no longer names the transport for it before sending (#1046).
- When a device refuses the HTTP API, the hint now leads with adding the device by its own IP or hostname, which always ends the refusal and weakens nothing. SetOption128 1 comes second, with what it costs: it switches off Tasmota's Referer check, so a web password is advised (#1062)

## 0.42.0 "Cape Otway" (2026-11-20)

### Upgrade notes

- Migration 0054 adds the columns `more_group_topics`, `more_group_topics_read_at` and `more_group_topics_gen` to `devices` (GroupTopic2 to GroupTopic4 of each device, #1005). No data is changed.
- Right after the upgrade, GroupTopic2 to GroupTopic4 are unread for every device. Like any unread group topic, that holds back writes and transfers over MQTT for the whole fleet until TasmoFleet has asked each device once (one device every 2 seconds, so about a minute and a half for 45 devices); in that window they go over HTTP where HTTP reaches the device (#1005, thanks @Noschvie).

### Added

- Bulk result: a click on the Succeeded, Failed or Skipped tile shows only those devices (a second click shows all again), the tiles stay in view below the header while the list scrolls, and every device in the list links to its own page (#998, thanks @Noschvie).

### Changed

- Updates > Transactions, and the Dashboard card of the same name, are now titled "Transactions" (they list every bulk transaction, not only updates). The status bar says "Scheduled backup", because it shows the last scheduled run only and a "Back up" from the device list is a transaction of its own, and it counts like the Last run card: "36 backed up · 5 failed · 3 skipped", three numbers that add up to the devices of the run instead of "36 of 41 backed up" (#992, thanks @Noschvie).
- Backups: every backup run now starts its devices in name order, A to Z (case-insensitive, then by device ID), the same way the scheduled run always did. "Back up all now" used to start them in the order the devices were added and "Back up selected" in the order of the device list. The result page of a backup run lists the devices in that start order (the run still does two at a time, so the finish times can differ slightly), and the run's rows and the Backups table show the device ID as a small muted "#N" next to the name (#993, thanks @Noschvie).
- Backups: the Last run card is now its four tiles (Started, Backed up, Failed, Skipped) and no longer lists the failed devices again, with "and N more" and "Show all", or the skipped ones. The devices with their reasons are in the table below, which the Failed and Skipped tiles open filtered. The note that skipped devices are not failures and not in the notification now sits on the Skipped tile (#996, thanks @Noschvie).
- The Identity card shows the TasmoFleet ID with a copy button, and the log line of every audited action on a device carries the device as `"device":<id>` like all other lines, so one filter finds everything about a device (#1004, thanks @Noschvie).

### Fixed

- Device page: the Policy tile counts only the rules that apply to this device (not every rule in the fleet), and a device that no rule applies to says "No rules apply to this device" instead of "2 / 2 Matches all rules" (#986).
- The device page, the update preview and the first line of an update's log now word an update's path the same way, and no longer say the firmware download goes over MQTT: only the commands (OtaUrl and Upgrade) go over MQTT, the device fetches the image over HTTP from TasmoFleet's firmware server. The path's badge on the device page names the commands' transport ("Commands over MQTT" or "Commands over HTTP"), the note under it and the preview row say both parts ("commands over MQTT, the image over HTTP from TasmoFleet's firmware server"), and the preview now shows this note for the HTTP paths as well (#987).
- Saving a device without changing any of its fields (for example when only the MQTT password mode changes) no longer writes the device again or adds an empty `device.update` row to the audit log; the password-mode entry stays, and a device without tags that is announced again unchanged no longer adds one either (#988).
- Run now and Check now say when the per-device read cooldown (5 minutes) left a device alone and from when it can be read again, and the cooldown counts only a read that delivered every setting the device's rules judge: an MQTT message, a Make compliant check or a half-failed read no longer holds a check back or pushes it back, so a rule no longer stays "Not judged" because of an unrelated read. A device that never returns one judged setting is now read on every Run now (at most once a minute) instead of every 5 minutes (#989).
- The save bar of System, Settings and System, Snapshots now shows only while the form has unsaved changes, as it already did on the Backups page. Before, it stayed on screen all the time and covered the lower part of the Device MQTT passwords card on the MQTT tab. After a refused save, a step-up request or a test answer without script the bar stays on screen, because the page then shows values that were not saved (#990).
- Backups: the answer to Back up now and Retry (a refusal during the cooldown, a failed backup, the API turned off, a missing MQTT password) now appears directly under the bar of the Backups tab, under the empty card when there are no backups, and the page scrolls to it. With a long list it used to land below "Recent restores", off-screen. The wait in a refusal rounds up to the next full second, so it never says "possible in 0 s" (#994, thanks @Noschvie).
- Backups: a device that only MQTT can back up (no answer over HTTP, for example in another LAN) and whose MQTT password is not set or was refused is no longer sent a backup over HTTP that can only time out with "The device took too long to answer". The backup ends at once with "Needs an MQTT password", for Back up now, Retry, Back up selected, Back up all now, the scheduled run (counted as failed, so it stays in the notification) and the backups before an update, of a template job and of Replace. When TasmoFleet knows of no recent HTTP answer, it asks the device once over HTTP (Status 11) first. A device that answers over HTTP keeps backing up over HTTP without the password, and when such a backup fails, the error now also says why MQTT could not take it. The Backups table, the device's Backups tab and the result of a backup transaction link to the device's MQTT password form, and with several such devices the Backups page links to Device MQTT passwords on System › MQTT. A backup transaction's result now shows the same reason sentence as the backup history instead of the internal error text (#997, thanks @Noschvie).
- Console: a `Status 0` typed for a device reached over MQTT only is refused right away with the reason (Status 0 never goes over MQTT, and the device's HTTP is not known to work) and the hint to ask `Status 1` to `Status 11` instead, instead of being sent over HTTP and ending in "The device did not answer in time"; nothing is sent. Over a working HTTP it is sent as before after the confirmation. A bulk `Status 0` lists such devices as "Not sent" and leaves them out (#1001, thanks @Noschvie).
- Make compliant page: a device that deviates from Advisory rules only is no longer counted as "0 devices" or blocked by a hint; the title names the one selected device (or counts the selected devices), the subtitle says "Nothing to run yet" while no command is planned, Update plan is enabled only while a tick differs from the drawn plan, and Cancel returns to the device page the plan was opened from (#1002, thanks @Noschvie).
- After a firmware update done outside TasmoFleet (for example `OtaUrl` and `Upgrade 1` in the console, which on an ESP8266 goes through the minimal image), the device page shows the new version and OTA URL within a minute of the boot instead of up to an hour later: a restart read that met the minimal image no longer counts as the restart's read, and a live INFO1 or a backup that names another version, or a console write the device accepted of the OTA URL, a group topic, the topic, a name or the hostname, now reads the identity at once (nothing of the message, backup or answer is stored without the identity read's checks). A device in a boot loop on one version is still read about once an hour. The Identity card now refreshes live like the header when what it shows changed (#1003, thanks @Noschvie).
- A restart read whose identity check was refused because another device answers at the device's address no longer lets every further restart read the identity again: the next restart's identity and data read waits 10 minutes after the refusal. Restart messages can be published by any client on the broker, so a refusal that lasts no longer turns each of them into a full identity read. The first refusal by minimal firmware in an hour does not wait, so the boot into the new firmware after an update is still read in full at once (#1003).
- The check that keeps a write or a transfer off MQTT when another device could receive it now knows all four group topics of every device, not only GroupTopic1: TasmoFleet reads GroupTopic1 to GroupTopic4 with one bare `GroupTopic` (MQTT first), stores them, and the device list's Group topic column shows the first one with "+N" for the others (all of them on hover), the list filter finds a device by any of them, and the Identity card lists them all. After TasmoFleet itself sets a group topic (console, bulk command) or restores a configuration, the device's group topics count as unread until they have been read again, a few seconds later (#1005, thanks @Noschvie).
- Refreshing a device's identity after several refreshes in a row no longer waits behind a pile of identical background reads of the network facts: a device waits for at most one such read (#1015).

## 0.41.0 "Longstone" (2026-11-17)

### Upgrade notes

- Migrations 0051 to 0053: 0051 moves the stored broker ACL confirmation to its new name `MQTT_ACL_WARNING_HIDDEN` (a hidden warning stays hidden for the same broker), 0052 adds the columns `heap_kb` and `uptime_sec` to `backup_attempts` (the device's free heap and uptime at a failed backup), 0053 adds where each device's MQTT password came from and when, and when the device last accepted it, to `devices`. Nothing to do (#962, #887, #609).
- The first start of this version reads each device's MqttPassword from its newest decoded backup and audits every change as `device.mqtt_password` (source `backup`). A password typed before the upgrade counts as typed at the device's last change, so only a backup taken after that replaces it. To keep every password exactly as it is, start this version with `TASMOFLEET_MQTT_PASSWORD_FROM_BACKUPS=false` (imported into the setting once, then edited on System, MQTT). Devices whose MQTT password was "Not set" then back up and restore over MQTT, so their settings dumps (with their Wi-Fi, web and MQTT passwords, only obfuscated) cross the broker: check the broker ACL (System, MQTT) before the upgrade, or start with the switch off as above (#609)

### Added

- Backups and restores over MQTT need each device's MqttPassword, and TasmoFleet now takes it from the device's newest decoded backup: after every backup, and once over the existing backups at start. A password equal to TasmoFleet's broker password becomes "Same as the broker's", an empty one the new choice "No password" (a device without an MqttPassword could not be backed up over MQTT before), anything else is stored sealed like a typed one. The newer fact wins: a password typed after the backup stays until the next backup. Only the source and the backup's date are shown in the audit, never the value. On by default; System, MQTT, "Take device passwords from backups" turns it off (#609)
- The device page's "Device MQTT password" row now says one word (Works, Refused, Not set, Not known, Not tested, Not needed), where the password came from and when, and what it enables (back up, restore, read files and upload firmware over MQTT), with Test and Change…. A password typed or set in bulk shows "Not tested" until the device accepts it: Test asks it, and so does the next finished backup over MQTT. System, MQTT has a new card with the counts, the devices without a password (with the reason and Set…) and "Use the broker password for these…", which sets several devices in one step and tests each one in the background; the password itself is never shown, logged or audited (#609, #457)
- After a change on a device's Settings tab and after Make compliant, TasmoFleet reads every written value back from the device and shows it: "Verified", or "Differs" with the value the device reports. A Make compliant job whose device keeps another value now succeeds and marks that value as policy drift instead of failing; a value it cannot read back still fails the job. Secrets (the MQTT password and user) are never read back: the tab and the Make compliant card say they were set, and they never fail the job when the device answered the write or a value written with them is read back; a secret sent alone to a device that does not answer fails the job. A setting that restarts the device is read back once it answers again, and only from the device TasmoFleet confirms is the one it wrote to. Timezone values are now compared in the form the device reports them (+01:00 for 1), so a policy rule for Timezone no longer shows a device as deviating that has the value (#947)

### Changed

- A firmware update now sends its commands (OtaUrl and Upgrade) over MQTT first whenever the device is online on TasmoFleet's broker and its topic is its own, also while its HTTP works; the device still downloads the firmware from TasmoFleet over HTTP, and the firmware check runs right before each command as before. A push upload and the steps through safeboot stay on HTTP while HTTP works, and Upgrade or OtaUrl typed in the console keep their way. The first line of an update's log now says which path it took ("commands over MQTT, firmware download over HTTP"), and the backup before an update over MQTT may go over HTTP, as every other backup of a device without a usable MQTT password does. A job that keeps MQTT reads nothing on a topic another device was found answering on, so it stores no identity from it; the Settings tab of such a device shows no values read there while its HTTP fails (#608)
- A device whose group topic has not been read no longer keeps the changes, backups and restores of every other device on HTTP when it is provably not on TasmoFleet's broker (its MQTT settings name another broker or none, and nothing from it was ever heard on TasmoFleet's): the others go over MQTT first again. A device that may be on the broker still holds the others back, since its group topic could be any device's topic; the "How TasmoFleet reaches this device" card now names the devices that hold a device back, so you know whose identity to refresh. That exemption holds only while TasmoFleet's MQTT connection has heard devices at all (not a broker that lets TasmoFleet send but not read) and no device outside the inventory is online on the broker (it may be one of yours that came back under a new topic): otherwise the device holds the other devices' changes, backups and updates back to HTTP until its group topic is read (#812, #972)
- A restore over MQTT asks the device on its topic whether it has a file system, as the backup does, before it asks anything over HTTP: a device without one (or with firmware too old for files) is asked nothing over HTTP, and the confirmation page and the job say "the device has no flash file system" instead of "files need HTTP"; the files themselves still go over HTTP (#875)
- A backup that fails because the device sent an empty data chunk now says that the device ran short of contiguous memory and that a restart usually helps, instead of "did not hand over its configuration"; a failed backup that the device answered records its free heap and uptime, read with one Status 11 right after the failure, and the Backups page shows them on the failed row (#887)
- The files of a backup over MQTT now come over MQTT too when the device's firmware was built with `USE_UFILESYS_MQTT` (Tasmota arendst/Tasmota#25278, not in the stock builds) and has no SD card: the listing and every file on the device's topic, with no request to its address, so remote devices reached only over MQTT keep their files. A stock firmware still sends its files over HTTP only; when that address cannot be reached, the backup now says why ("they need HTTP (this firmware sends no files over MQTT), and HTTP could not be used: …") instead of only "the device took too long to answer", although a device whose HTTP has never answered still waits for that one timeout per backup. The Files fold says which way the files were read. File contents and the MQTT password then cross the broker like the settings dump, and the broker ACL notices and the device's Back up line say so: restrict the device topics with a broker ACL (#924, thanks @Noschvie)
- Devices, Backups follows a running backup without a reload: the backups per device, the last run, the Storage card and the status bar change as backups are stored. Ticked rows stay, and the update waits while a row menu, the Storage fold or a dialog is open (#950)
- The red broker ACL notice can be hidden with one option, "Hide the broker ACL warning" on System, MQTT (the old "This broker has an ACL" checkbox, reworded: TasmoFleet cannot see an ACL, and the option no longer says the broker has one). Its hint says what it means: every client of the broker can read device backups, passwords included, and the warning comes back when you change the broker. The notice's second line now reads "Hide it under System → MQTT", and for admins "Hide it" is a link that scrolls to the option and highlights it (#962)

### Fixed

- MQTT: the identity checks that vouch for reads over MQTT (the background data refresh and broker read, the network facts read, the Settings tab and the policy poller) now hear every reply on the device's topic within the 1.5 s identity window instead of the first one, so a second device answering on the same topic (with an error too, as a board in minimal firmware does, or without a MAC) refuses the read, nothing of it is cached, the device is marked as sharing its topic and the device page says why its data was not refreshed; when that check learns nothing, the check goes to the device's address alone (#804, #878)
- MQTT: a light change (Dimmer, Color, Channel, HSBColor, White, CT) sent over MQTT is no longer reported done on the strength of another light change on the same device; TasmoFleet reads the light's state with Status 11 right after it and reports that. Channel2, Color2, HSBColor2 and Dimmer2/3 over MQTT no longer time out and send the device's next commands over HTTP for ten minutes. A Backlog with a light change gets a Status 11 as its last part, or goes over HTTP once when there is no room for it (#813)
- MQTT: a discovery config that announces another MAC on a stored device's topic now makes the broker reader check that topic (the router's own check, which hears every reply, at most once per device per 10 minutes and two per 30 s pass), so a second board there marks the device and keeps its writes and transfers off the topic, while a forged config that only the device answers marks nothing (#876)
- MQTT: a check that hears every device on a topic (the end of a "topic taken" mark, the restore's check before its upload) now fails when the MQTT channel closes inside its reply window, instead of taking the replies heard so far as all of them (#877)
- The connection card on the device page no longer repeats the long "another device answers on the device's MQTT topic" sentence in every action row while the topic is marked as taken: the MQTT row says it once, and the rows for reading, changing, Back up, Restore and Update say only "the MQTT topic is taken (see MQTT above)" next to their own path or cause (#879)
- On Devices, Backups the save bar shows only while the schedule has unsaved changes, so it no longer sits over the last rows of the device table when nothing was edited. A refused save keeps it on screen (#949)
- The delete device page reads "The backup is removed." for a single backup instead of "All 1 backup are removed." (#951)
- The lookup field on Add devices is labelled "Not listed? Look it up" (it had grown to ten words); the placeholder still names what it takes: an IP address, a MAC or a topic (#961)

### Breaking

- The setting behind "Hide the broker ACL warning" (System, MQTT) is renamed from `MQTT_ACL_CONFIRMED` to `MQTT_ACL_WARNING_HIDDEN`, without an alias. A value stored in the database moves to the new name with the upgrade (a hidden warning stays hidden for the same broker); the variable `TASMOFLEET_MQTT_ACL_CONFIRMED` is ignored, with a warning at start. Delete it (#962)

### Security

- One rule decides what is secret, for the console, its replies and the audit as for the backup comparison, the drift view and the restore preview. Wi-Fi names (SSId, BSSId, RgxSSId) and the MQTT user are no longer shown in a backup comparison or the drift view; MqttUser, BSSId, WCAuth, TmChatId, IfxOrg, KeeloqSet, DzKeyIdx, RfKey and ZbNameKey now have their replies masked like the passwords, over HTTP as over MQTT, and are refused as bulk commands. TLS fingerprints are shown and compared: a fingerprint is no secret. The Settings tab and the restore's MQTT check read the MQTT user from Status 6; a device with MQTT switched off does not report it there, so the Settings tab shows it as not reported (#809)

## 0.40.0 "La Jument" (2026-11-17)

### Upgrade notes

- Migration 0049 adds the tables `push_vapid` (the one VAPID key TasmoFleet signs Web Push with, sealed with `secret.key`, made on the first start) and `push_subscriptions` (one row per subscribed browser), migration 0050 adds the column `label` to `push_subscriptions`. Both start empty. Nothing to do (#610, #611).

### Added

- Web Push, server side: TasmoFleet makes its own VAPID key (sealed at rest with `secret.key`), stores one push subscription per browser for admins and pushes the same events as the browser notifications, encrypted for the browser (RFC 8291), so they can show with no TasmoFleet tab open. A subscription is removed when the push service says it is gone (404, 410) or its owner is no longer an admin (for single sign-on and header users: as recorded at their last sign-in). This is a new outbound HTTPS connection to the browser vendors' push services (#610)
- Web Push, in the browser: Settings → Notifications has a Web Push card. A browser subscribes with one click (the permission question comes from the button), sends itself a test and unsubscribes again. The card lists every subscribed browser with its owner, push service and last delivery, and any admin can test or remove any of them. Over plain HTTP, where browsers refuse push, the page says that HTTPS or localhost is needed instead of offering the button. Pushes now show with no TasmoFleet tab open. New migration: a label per subscription (#611, #541)
- Native release archives: every GitHub release now carries static Linux binaries for amd64 and arm64 (`tasmofleet_X.Y.Z_linux_<arch>.tar.gz` with a systemd unit, plus `SHA256SUMS`), for running TasmoFleet without a container. The setup is in the installation guide, "Native install"; decode-config for decoded backups is a separate install there (#472)
- Devices, Backups cleans up in bulk (#622). Backups of deleted devices can be ticked and deleted together, with a Select all that leaves the kept ones out; the unreferenced files have a Delete all; and Prune now in the Storage card deletes at once what the "Pruned at the next run" list shows, instead of at each device's next backup. Each action asks once, naming the count and the size, and writes one audit entry that lists every backup or file. Prune now never takes the newest backup of a device (with a retention of 1 the list used to include it), a kept backup, or a backup an unfinished restore is using, and it leaves out devices whose last scheduled run failed or was skipped, because they get no new backups to replace the old ones. Only admins see the controls; operators see the counts.
- The Dashboard and the status bar now say when updates are planned, for example "2 scheduled · next Sat, Nov 7 at 03:00" (counted per planned update, not per device), and link to the Scheduled section of Transactions. A plan that is cancelled or has started disappears from both (#707)
- Keycloak setup guide next to the Authentik one (`deploy/keycloak/`): client settings, the Group Membership mapper that puts the groups into the ID token, the issuer form without a trailing slash, sign-out and re-check behaviour, checked against a running Keycloak. It links the community login theme `tasmofleet-keycloak-theme`, which is not part of TasmoFleet (#722, thanks @Noschvie)
- The Settings tab of a device now says why the last background refresh of its data failed, next to how old the values are: "Last background refresh failed 12m ago: the device did not answer. Next try 14:05." (also: the device went offline before it answered, another device answered where this one was asked, minimal firmware, credentials refused, HTTP API off). It shows only while the failure is newer than the values on the page (#818)
- System, Snapshots has a "Create snapshot now" button: it stores a snapshot in the same folder, with the same name and the same retention as a scheduled one (so it counts toward the number you keep), shows the result and lists the new file, without waiting for the schedule. It does not change the schedule's status (#921, thanks @Noschvie).

### Changed

- Devices, Backups is rearranged so it no longer needs long scrolling. Back up all now moved to the page header, with the broker notice below it. On a phone the device table comes last, after the last run, the storage totals, the backups of deleted devices, the unreferenced files and the schedule. The last run names its first three failed devices and links the rest (and the skipped ones) to the filtered table, the prune list, the deleted devices' backups and the unreferenced files sit in folds, and the schedule fields are folded behind a one-line summary (they open by themselves on an error). A table row is one line on a desktop, a long name or reason is cut with its full text as a tooltip (#684, thanks @Noschvie).

### Fixed

- The Reachability tile no longer reads "HTTP Reachable" from an answer that is older than the last failed HTTP attempt: after the ten minutes in which that failure steers commands to MQTT, it says "Not checked lately" until HTTP answers again, instead of "Reachable" for up to five more minutes (#818)
- On the New rule page, a command suggestion list that is invisible while a press is still down no longer takes ArrowDown or Enter, and a press that turns into a native drag (a link, selected text) now ends that state: before, Enter could silently replace the typed command with a suggestion nobody could see (#869)
- The Back up result on the device page, the bulk result, the transaction page and the Activity box no longer say "over MQTT" for a backup whose files were read over HTTP: the text names both, "Backup taken over MQTT, files over HTTP (config, status, decoded, files)", and keeps "over HTTP" or "over MQTT" alone when the whole backup used one transport or stored no files archive (#926).
- The status bar at the bottom of every page no longer garbles its text when its items together are wider than the window, as on Devices, Backups while a backup run is going: the Broker host, the running job, the last backup run and the version used to run under each other, and the next item's colour cut a word in two. Each item now stays in its own box and ends a text that does not fit in an ellipsis, while its dot and bold label stay; the rows of the phone sheet are unchanged (#934, thanks @Noschvie)

## 0.39.0 "Boston Light" (2026-11-16)

### Added

- Add devices can now say why a device that is on the broker is not offered as new: "Not listed? Look up by IP address, MAC or topic" in the Discovered box names the place it is in (ignored, with Restore; already in the device list, also when discovery bound it to a stored record without MAC and it keeps that record's name; listed as an address change or conflict; or seen on MQTT but not identified yet, with the reason), and sends nothing to a device or the broker. "Show ignored" now says that an ignored device stays hidden while the data it announces stays the same, and comes back when that changes or after 30 days without a sighting (#713, thanks @Noschvie)

### Changed

- The CI revert check no longer passes just because the tests do not build without the change: a package that does not build is run again with the PR's API kept and only the behaviour reverted, and a test has to fail on behaviour. A feature whose tests pass either way now fails the check (opt out with `revert-check: skip - <reason>`), and a change the check cannot rewrite is reported as inconclusive, never as a pass (#681)
- A device on TasmoFleet's broker now has its identity (firmware version, chip, flash size, language) read over MQTT first, also while its web server is on, by Refresh identity and by the background identity refresh, which now also reaches a device whose HTTP API is off, every 24 hours and after a restart. The identity is taken from MQTT only when exactly one device answers the MAC check on the topic, with the stored MAC; otherwise the device's address is asked as before. A device whose web server was switched off after it was added therefore no longer keeps the version, flash size and language of its last HTTP probe. Every such refresh waits 1.5 s for a second answer on the topic (#682)
- A device's language build is now read from the locale ID it reports in Status 4, over HTTP and over MQTT alike, instead of from its main page, so the identity probe and the update preview read no main page for normal firmware, and a device updated over MQTT no longer needs a language choice. Minimal and safeboot firmware are named by the INFO1 they publish after boot, and an update job through them by the chip it read at its start; the main page is read only for such a device outside a job when no INFO1 is there (#686, thanks @Noschvie)
- Updates stop a device that runs firmware older than 10.0.0.3 at Tasmota 16.0.0, on every chip family: later releases no longer migrate its settings. The update preview says why and offers a separate preview of 16.0.0 for exactly those devices; the safety check refuses anything newer for it. Firmware older than 8.1.0 is refused anything after 8.5.1, 16.0.0 included, because Tasmota no longer migrates it and 16.0.0 would reset its configuration: such a device is offered no step and takes 8.5.1 first (Tasmota's migration path, from an uploaded image). The firmware index keeps 16.0.0 from both sources after newer releases are out (#892)

### Fixed

- A device running a self-compiled safeboot image, whose version reads `16.0.0(safeboot)` with no `release-` or hash prefix, is now identified as safeboot over the main page, over INFO1 and in an update job, like the official image. Before, it stayed "unknown hardware" and a job through it stopped. Every other bare tag (`tasmota32`, `solo1`, `minimal`) still stays unknown and needs an explicit variant choice (#584)
- The nightly test of the Home Assistant app no longer fails at random when the Supervisor names the test backup with a slug of only digits: the test took the slug from the YAML output of the `ha` CLI, which quotes such a slug, and asked for a backup that does not exist. No change to the app itself (#833)
- The update preview no longer refuses a device whose firmware footer leaves out the image name, as some vendor builds do ("Tasmota 14.3.0 von Theo Arends" plus a "Flashed by" line): the language build comes from the device's Status 4 locale. A build that also reports an unrecognised image in Status 2 (like tasmota-NOUS_A1T_DE) is still only replaced when you enter a Variant override (#872, thanks @rhasselbusch)
- Back up all now and Back up selected on the Backups page no longer answer 404 "Device not found" when no firmware base URL is set (#881). The transaction engine now runs without a firmware server, because only an update needs a firmware file; with the engine, Send command, the bulk Restart, Make compliant, Apply template and the Transactions page work without `FIRMWARE_BASE_URL` too, while updates, the Firmware pages and the "Update firmware" buttons stay off and `/updates/new` still says what to configure. An update that was queued or under way when the URL was removed is no longer frozen until it returns: it is resumed and ends failed with the reason "firmware updates are switched off", and a device on the minimal image of a staged update stays there until the URL is back and the update is retried.
- The Back up button on the device page now says what happened, in the words of the bulk result and the transaction page: "Backup taken over MQTT (config, status, decoded, files)" instead of only "Backup taken.", and the Activity box shows the same note for a succeeded backup. A restore that checks one file now reads "the 1 file matches the backup" and "1 file differs from the backup" instead of "match" and "differ" (#882).
- Scheduled backups and snapshots no longer report a run as missed, and no longer repeat it, after the container's time zone changed between the run and the restart (#884). The run record stores a moment, not the clock it was settled on, so a run of 03:00 under `TZ=CET` (02:00 UTC) read as one hour early when the container came back without `TZ` and looked at 03:00 UTC. TasmoFleet now remembers the clock it reads its schedules on and treats a change of `TZ` like saving the schedule: nothing starts, nothing is skipped, nobody is notified, and the next run is the next time of day on the new clock. Winter and summer time are not a change.
- The update preview now says what to do for every device that is refused because its firmware is custom or unrecognised (an ESP8266 vendor build such as tasmota-NOUS_A1T_DE, a single-core ESP32, an ESP32-P4): go Back and enter the Variant override "tasmota". Before, only an ESP32-S2 row said so, and the other rows showed just the raw refusal (#889)
- An update job through minimal or safeboot reads the device's main page again when no INFO1 names the image (an HTTP-only device, MQTT down) and always when the job runs over HTTP: the image at the address is the only proof during the job that another chip has not taken the address while the device restarted, and an image of another chip family stops the job. A job over MQTT with an INFO1 still needs no page (#918)
- A device fine on MQTT whose HTTP failed once while it restarted no longer shows "cannot reach the device over HTTP" for ten minutes: opening its page checks HTTP again, even when the last HTTP answer or the last probe is only minutes old, because both came before the failure (#919)

## 0.38.0 "Cape Reinga" (2026-11-15)

### Added

- System → MQTT has a checkbox "This broker has an ACL: clients read only their own topics (hides the ACL notice)", for admins. It hides the red broker ACL notice everywhere (console, bulk command and restore confirmations, the device's Back up button, Back up all now, the backup pages) for the broker it was given for: host, port and user. Change any of them and the notice returns. The notice now also says where to confirm (#880)

### Changed

- Text inputs, selects and default buttons have a darker border that meets the 3:1 contrast of WCAG 1.4.11, in the light and the dark theme (#829, #858, thanks @Noschvie)
- A backup's result says "Backup taken over MQTT (config, status, decoded, files)": one backup per device with its parts named, instead of a count of stored files ("3 backup files taken") that read like three backups; the bulk result and the transaction page show it (#838)
- The identity probe reads the device's MQTT broker, OTA URL, GroupTopic, DeviceName and relay names over MQTT first once a Status 5 on the device's topic reports its MAC; the firmware and hardware identity (Status 2, Status 4, the main page) and the MAC check of the address stay on HTTP (#851)
- The red broker ACL notice now also stands by the places that start a backup over MQTT, which carries every secret of the device through the broker: the device's Back up button (when its backup goes over MQTT) and "Back up all now" on Devices → Backups (once, not on the schedule card). It shows while a broker is configured. The notice by a device's MQTT password field no longer shows when no broker is configured (#853)
- Filter chips, clickable chips, policy pills, switches in their off state and segment controls use the same darker boundary as inputs and selects, so the Devices toolbar no longer looks uneven and these controls meet the 3:1 contrast of WCAG 1.4.11 (#860, #866, thanks @Noschvie)

### Fixed

- A background refresh of a device's settings or identity that failed because the device restarted is tried again after about ten minutes, as intended; the restart read that follows no longer pushes the retry to the end of the hour (#817)
- A planned update that starts is now in the audit log as a start by the system, with the time it was planned for and how late it began, and its backup is booked to the system instead of the person who planned it; every cancel of an update or any other transaction, planned or not, is audited naming who cancelled (#824)
- Small display faults of planned updates: "Plan again…" opens the preview on the time choice of the plan, never on "Start now", and a recheck keeps the time you chose, History shows the real start of an update that began late, the run log no longer reads one firmware download and one restart as two reboots (the download of the image, the short answer of the old firmware before the restart, the loader image of a two-step update and the final download of a staged update are worded for what they are, and a "Not on the new version yet" line names what the device runs, with its build and language), and a request the browser cancelled is no longer logged as an error (#825)
- Add devices: "Add selected" no longer answers 409 with every device it just added listed again as "no longer listed", and "Ignore selected" no longer ignores each device twice; a ticked device is now handled once, and the notice after "Add selected" says how many devices were added (#836)
- A restore over MQTT of a device whose topic holds placeholders (Tasmota's default tasmota_%06X, %hostname% and the others) compares the backup's topic setting with the one the device reports, placeholders and all (and the hostname when the topic holds %hostname%), so its own topic no longer counts as a change of the MQTT connection (#844)
- A restore over MQTT reads the device's TLS settings (SetOption103, SetOption132) also on a device with its own StateText words such as AUS/AN, so it no longer asks a lockout question or marks the device for a backup with the device's own settings (#845)
- A backup over MQTT of a device with no MAC in the inventory says "the inventory has no MAC for this device (probe it first)", as the restore does, instead of "the device at its address is not this device", and asks nothing over HTTP then, also while HTTP is known to fail; a host that reports a MAC made only of separators is never taken for the device by the MAC check of a backup or a restore (#846)
- When another device answers on a device's MQTT topic, TasmoFleet now stops sending the device's commands there: its reads go over HTTP while HTTP works, and changes, backups and restores never go to that topic, until the device answers alone on its topic again (TasmoFleet asks the topic every 10 minutes until it is free, with a check that hears every reply; Refresh identity asks too) or its topic changes. A restore over MQTT that hears another device on the topic marks it the same way, and the device page's MQTT row then says "Topic taken by another device". The log warns about it with the topic's name, also from the data refresh, which wrongly said "another device answers at the address" at debug level (#852)
- After a restore over MQTT that changed the MQTT connection, the check backup and the backups of the next ten minutes keep the device's files again: the HTTP polls the restarting device leaves unanswered no longer mark its HTTP as failing (#854)
- Four backup and restore texts that were wrong or misleading: a backup over MQTT asks the device on its topic whether it has a file system, so a device without one says "no filesystem" and is asked nothing over HTTP (it was said to need HTTP for its files when HTTP was down), a restore that cannot compare the settings names which backup lacks the decoded copy (or that the copy could not be read) instead of "decoder missing", the restore confirmation says "The 1 file is written", and the audit entry of a backup names the transport of the dump ("mqtt") and lists the HTTP calls beside it (MAC check, files) apart (#855)
- The project page and the README no longer show screenshots of an old version: the pictures are now built from the same demo run that publishes the live demo, in every release, instead of being committed copies (#859)
- The command suggestion list on New rule (Any command, Copy from a device) no longer floats over the Continue button below it: a click on Continue used to pick a suggestion and replace the typed command instead of continuing; the list now sits in the card above the button (#867, thanks @Noschvie)

## 0.37.0 "Kullen" (2026-11-15)

### Upgrade notes

- Set up an ACL on your MQTT broker before you update: since this release MQTT is the first way TasmoFleet talks to a device that is online on its broker, so the broker delivers every command, every password in it and the whole configuration dump of every backed-up or restored device to every client that may subscribe to the device's topics (Home Assistant, Node-RED, MQTT Explorer, other devices), and without an ACL that is every client of the broker. docs/mqtt-broker-acl.md has a tested rule set. The Mosquitto app of Home Assistant does not enforce the `acl_file` of its documented recipe in version 7.1.3 (reported since 7.0.0, upstream app-mosquitto#5): with it, use another broker for the devices until it is fixed (#840)
- The switches of a device on TasmoFleet's broker whose group topic has not been read yet (or while another device's has not) now go over HTTP, like every other change: its topic might be shared, and a switch over MQTT could reach other devices. If HTTP does not reach such a device either, switching it fails with the reason until that group topic is read. Refreshing the identity of the device it belongs to reads it; the device page's "How TasmoFleet reaches this device" card says whether that is this device or another one (#605)

### Added

- A big red notice says, wherever MQTT settings and MQTT-carried secrets appear, that without an ACL on the broker every MQTT client can read the commands, passwords and device backups TasmoFleet sends through it: on System, MQTT and the setup's broker section, by the device's MQTT password, on the confirmation of a console or bulk command that goes over MQTT, of a restore over MQTT and on the page that starts bulk backups. The new guide docs/mqtt-broker-acl.md has a ready ACL for TasmoFleet, the devices and Home Assistant with the reason for every line, a way to check it, a stricter one-login-per-device variant and sections for plain Mosquitto and EMQX; its rules were run against a real Mosquitto 2.1.2 (make mqtt-acl-check) (#840)
- The README has a "Community projects" section for unofficial projects by other people; the first entry is tasmofleet-keycloak-theme, a Keycloak login theme in the TasmoFleet look (#848, thanks @Noschvie)

### Changed

- Changes go over MQTT first, like reads since 0.30.0: console and settings writes, Restart, bulk commands and the switches of a device that is online on TasmoFleet's broker with its own topic (its group topic read, and every other device's) are sent over MQTT, and over HTTP only when MQTT cannot carry them or nothing could be published. That holds whatever a change carries: a password, a Wi-Fi name, a login inside a command, a GPIO template and a change of the device's MQTT connection (topic, broker, login) go over MQTT first too. HTTP to a Tasmota is plain text as well, but over MQTT the broker hands a command and its reply to every client subscribed to the device's topics: give the broker an ACL that lets only TasmoFleet and the device read them. The audit log, the console history and the replies keep hiding secrets as before. While HTTP reaches the device (it answers a quick Status 11 TasmoFleet asks right before), a change of its MQTT connection (MqttTLS and MqttTLSFingerprint included, which Tasmota runs as SetOption103 and SetOption132) is sent without a question, and the device's next commands then go over HTTP for about ten minutes, whichever way the change went, so a device that does not come back to the broker after the change, a mistyped MQTT password for instance, is still reached and can be corrected; otherwise the console asks first, a bulk command or Make compliant leaves that device out and the settings page reports it as not sent. The bulk preview and Make compliant's plan refuse such a change up front only for devices whose HTTP is known to fail. Opening a device's console now checks its HTTP, as its page does. Commands that run other commands (Json, If, WebSend, a rule text, DevGroupSend, LoRaCommand, a GPIO template with a CMND part and the like) and Backlog2/Backlog3 still go over HTTP: MQTT does not carry them (If, DevGroupSend, LoRaCommand and a template with CMND are now refused over MQTT like the others). A change MQTT sent and the device did not confirm is reported as an unknown outcome and never sent again; the device's next commands then go over HTTP for a while. A device reply no longer shows the Zigbee network key (KeyL, KeyH) or the BLE bind keys (MIKeys). The audit names the transport, and the device page's "How TasmoFleet reaches this device" card says which way changes go and why; the console's title names the transports ("MQTT + HTTP", "MQTT" or "HTTP") instead of always "HTTP". The console and bulk commands now ask for a confirmation before they set RgxPassword or RgxSSId (the range extender's Wi-Fi password and name) or WiFiTest (a Wi-Fi name and password to try), as for the other passwords and Wi-Fi names, and before MI32Key, MI32Keys or ZbConfig with a value, naming what a wrong key or a changed Zigbee network does (#605)
- Make compliant goes over MQTT first like every other change: for a device that is online on TasmoFleet's broker with its own topic, the settings are sent over MQTT in chunks of at most 8 settings that fit what the MQTT channel takes (255 bytes per Backlog, before 300), followed by the one save. A change of the device's MQTT connection (its topic, broker or login) goes over MQTT too while HTTP reaches the device (it answers a quick Status 11 right before, once every other setting of the run has been sent, so a setting that closes HTTP is not missed), without a question, and the device's next commands then go over HTTP for a while, as for every other change; when HTTP does not answer such a line is left out and listed as skipped, as before. A chunk MQTT sent and the device did not confirm is reported as an unknown outcome and never sent again; when a step fails, the error names its settings without their values. A rule that writes a restarting SetOption as ON (SetOption103 ON) is now sent after the other settings, like the same rule written as 1. The audit's "via" now says "mqtt" for these runs. A policy rule that names a setting with a number it does not take (Topic1, MqttHost0) is now refused with "write the setting as Topic", and a stored one is left out with that reason: Tasmota drops the number and sets the setting, but TasmoFleet did not know that the line restarts the device or changes its MQTT connection, and did not check its value. The same goes for a SetOption under another name: a rule with a SetOption synonym (MqttTLS, MqttNoRetain, DiscoverOff, ChannelRemap, ...) is refused with "write the setting as SetOption103", and a SetOption number or value with a leading 0 is refused: Tasmota reads SetOption003 as SetOption3 (refused with "write the setting as SetOption3") and a value such as 08 as octal (refused with "write the value as a plain decimal") (#606)
- Backups and restores go over MQTT first, like every other change: a device that is online on TasmoFleet's broker with its own topic and has a usable MQTT password is backed up with FileDownload and restored with FileUpload, also while its HTTP API works. That holds for every backup: scheduled, before an update (also an update over HTTP), manual, bulk, and the backups a restore takes before and after the upload. HTTP carries a backup or restore only when MQTT cannot: no usable MQTT password, the topic not the device's own, MQTT commands of the device going unanswered, or a backup that MQTT provably did not send at all. A backup or restore that sent anything over MQTT never goes on over HTTP. A config dump holds the Wi-Fi, MQTT and web passwords; it is not better protected over HTTP (plain text there too), but over MQTT the broker hands it to every client subscribed to the device's topics, so give the broker an ACL that lets only TasmoFleet and the device read them. The files of a backup still go over HTTP, because Tasmota has no file transfer over MQTT: after a dump over MQTT the files are read over HTTP from the device's address, but only when the device there reports the device's own MAC (asked before the web password is sent), and when HTTP does not answer the backup is kept without them and says so. A restore over MQTT writes the backup's files over HTTP the same way, and says when they were not restored. A restore whose backup changes the device's MQTT connection (topic, prefixes, broker, login, client ID, TLS or its fingerprints, or MQTT off) no longer asks the lockout question while the device's HTTP API answers (checked when the restore starts and again right before the upload); the device's next commands then go over HTTP for a while, and the wait for the restart also asks HTTP, so such a restore no longer ends with "did not restart in time" when the device came back under its new topic. The device page's "How TasmoFleet reaches this device" card and the restore page say which way the backup, the restore and the files go (#607)
- A console or bulk command whose arguments the audit hides (it logs them as "Name ***") now says in its confirmation which way it goes to the device, before anything is sent: over MQTT "The command goes to the device over the MQTT broker, unencrypted; the broker also delivers it to every client subscribed to this device's commands (a broker ACL prevents that)." (with an ssl://, tls:// or mqtts:// broker URL "encrypted from TasmoFleet to the broker" instead of "unencrypted"), over HTTP "The command goes to the device over HTTP, unencrypted.". The console asks for every such command, also one that sent at once before; the bulk preview shows one row per transport with how many of the chosen devices take it (and a "Not sent" row for devices whose HTTP is not reachable when MQTT does not carry the command, such as Json or a rule text). The command goes only the way it named: if the way to the device or the broker URL changes before the send, nothing is sent and the console asks again (a bulk run sends nothing and asks you to start again from the device list); a bulk job and its retry keep the way their preview named (#826)
- Reads follow the same rule as changes: a device online on TasmoFleet's broker is read over MQTT first. The background read of the broker a device reports to (Status 6, SetOption3) and the identity check before it now go over MQTT first, and the restart reason the health tracker reads after a restart (Status 1) does too, so it is also read for a device whose HTTP is blocked or that refuses the stored web password. A foreign device that answers on a device's topic is logged as a warning. HTTP still carries a read when MQTT is not usable for the device or leaves the read unanswered, and where MQTT cannot do it: the health poll (it measures HTTP), the identity probe of "Refresh identity", of a newly added device and of the background identity refresh after every restart and every 24 hours (the firmware language is only on the device's web page; its other reads, Status 5 included, stay on HTTP with it for now, #418), the discovery scan, the files of a backup, and the replies the MQTT channel cannot match (`State`, a bare `Gpio`, `Gpios`, `Modules`). The list, with the Tasmota source that proves each case, is in the MQTT transport security notes (#839)

### Fixed

- The identity check after a read of a device's values now asks over the transport the read used: when a read of the Settings tab or of the policy check fell back from MQTT to HTTP, it could be answered by another device that now holds the address while the check over MQTT was answered by the right device, and the other device's values were shown and judged as this device's (and the same the other way round). A read answered over both transports is checked over both; a read no check vouches for is refused and nothing of it is kept. The Wi-Fi facts of a device (`Status 11`) are read over the transport its MAC check was answered on (#810)
- A relay switch over MQTT that the device does not answer now sends the device's next switches and commands over HTTP for a while, like any other unanswered change over MQTT, instead of publishing every further switch into the void while the device's last will still says Online (#842)

### Security

- A `Template` whose JSON has a `CMND` key (any letter case) is logged as `Template ***` in the audit log and the server log, is not kept in the console's command history, and its console confirmation names the way it goes to the device, like the commands it runs: before, a password inside its `CMND` (`WebPassword ...`) was kept there in clear. A `Backlog` with a part whose braces do not balance (`{` and `}`) is now refused as a malformed command: the device joins such a part with the next one, so a `;` inside a `Template`'s JSON hid its `CMND` from the masking and from the MQTT channel (#843)

## 0.36.2 "Fisgard" (2026-11-14)

### Fixed

- Devices list: every column keeps the width you give it, in pixels, at every window width. A double-click on a column edge makes that one column as wide as its content and leaves every other column alone, a drag or an arrow key changes only the column it acts on, and the last data column can now be made narrower too. A window wider than the table leaves the room left over empty before Power and the row menu instead of stretching every column; a saved layout wider than the window now scrolls sideways instead of being squeezed, so no column is cut below its content (#828)
- Devices list: the row menu column has a fixed width, as wide as its button; it no longer takes the room the other columns need, has no resize handle and is not part of the saved layout. A layout saved by an earlier version comes back without a reset, with no column narrower than its content wherever the window holds them (#828)

## 0.36.1 "Fisgard" (2026-11-14)

### Fixed

- A device with SetOption4 1 now answers Upgrade over MQTT at once: TasmoFleet reads its reply on `stat/<topic>/UPGRADE` (never the later download report there), so an update sent over MQTT keeps its firmware URL check instead of waiting 8 s for an unknown outcome. On such a device a Power command for a relay it does not have now fails with its Command Error instead of a timeout (#648)
- Last known values: a device whose HTTP API is off but that is online over MQTT now gets its last-known Settings values, policy values and GPIO template reading refreshed in the background; before, they stayed empty or old for as long as the API was off. The check that the answering device is the stored one goes through MQTT for such a device and is asked once per refresh instead of up to three times; the rest of that refresh stays on MQTT and never falls back to HTTP, where another device could hold the address. A restore (and the takeover of an entry by a replacement board), the OtaUrl an update sets and puts back, and a GPIO template job now tell the Settings tab that they wrote to the device, as the console and Make compliant already did, so a read that was under way when they wrote is no longer shown as the device's current values ("just read"). The Reachability tile of an offline device is no longer dimmed: its "Offline" is the current state, and the dim made it too faint to read; the other tiles still show the last reported state dimmed (#676)
- With a saved column layout wider than the page (for example with OTA URL and Group topic switched on), the column next to the pinned columns on the right no longer looks half covered by them when the list is scrolled to the left (it was Wi-Fi at 1280 px and Last restart at 1440 px): where columns run on under the pinned columns, their edge now casts a shade, as the edge of any scrolling box does, on the left after scrolling too. No column width is changed for it, so every column still follows a drag or an arrow key exactly (#790)
- Devices list: a saved column layout that fits the window no longer comes back 1 px too wide after a reload (a scrollbar that scrolled by one pixel), and showing a column in the Columns menu adds that column's width instead of saving every other column at the width the window stretched it to, so the table no longer scrolls sideways where the columns fit, even at 1920 px. A layout saved with an earlier version keeps its column proportions but not its total width, which could hold the stretch of the window it was saved in: it now fits the window until its columns reach their minimum width and scrolls only below that; the next change to the layout saves it in the new form, and Reset to default brings back the default widths (#805)
- Devices list: a live reload no longer throws a table that scrolls sideways back to its left edge, and no longer draws the pinned columns at other widths for a frame; a reload during a column drag keeps the widths being dragged (#806)
- The Network scan result table lists every device of the chosen filter (All no longer stops at six known devices behind an "and N more" line), gives the Name column the free width instead of cutting Firmware off, shows the firmware as the number the Devices list shows with the build in a tooltip, and has no empty selection column while no row can be selected. A tooltip that only repeats a table cell's text now shows only when the text is cut off, and a tooltip of a table cell sits beside its row instead of over the next row's text, in every table (#811)

## 0.36.0 "Fisgard" (2026-11-13)

### Upgrade notes

- Migration 0048 adds the columns `start_at` and `not_started` to `ota_jobs`, so an update job can wait for a start time; every existing job keeps starting at once. Nothing to do (#603).

### Added

- You can plan an update for later. The update preview has a "5 · When" card: start now (the default) or at a chosen time, with the quick picks Tonight 03:00, Tomorrow night 03:00 and "Like last time", or any other date and time. The time is read in your browser's time zone (in the server's without JavaScript), a time that is not in the future is refused and the button reads "Schedule update"; the audit log records the planned start. The help of the "Send when" notification setting now says that "problems" also sends a scheduled update that was not started (#604)
- Update jobs can wait for a start time. At the start TasmoFleet checks every device again (the safety guard, the device lock, a firmware update still running, OTA exclusion). If TasmoFleet was down at the start time, the update starts as soon as it is back, but only within 60 minutes; later it is not started at all and a "Scheduled update not started" notification is sent (also with "only problems"). A planned update can be cancelled until it starts (#603)
- Planned updates show up in Transactions. A "Scheduled" section above the history lists them soonest first with their start, the time left and who planned them, and a Cancel that says nothing on the devices changes. The page of a plan shows its start, what happens if TasmoFleet is down then and its devices as "Planned"; an update that started says how close to its time it started. A plan that TasmoFleet was down for shows "Not started" with the reason and the notification text, a cancelled plan "Cancelled before start", and both offer "Plan again…" (the update preview with the same devices and release) instead of Retry. Until it starts a plan is never shown as queued or running (not in the status bar, the Dashboard or About), the device stays usable, and the device picker, Make compliant and deleting the device name the plan that holds it; a delete is refused before "Delete the backups too" runs. A device that was busy for the whole late-start window, or excluded from updates after planning, now reads "Device was busy" or "Excluded from updates since the plan" instead of "Guard refused" (#604, #326)

### Changed

- The built-in SQLite is now 3.54.1 (was 3.53.4); System, About shows the version.

### Fixed

- Every control a person starts now shows that it runs, and a failed request says what failed: a file chosen for the import, a field and the live rule preview show a ring while they wait (they are never disabled, so the newest value is still sent), a request that got no answer shows a toast naming the control ("Refresh identity was not sent: no connection", "… timed out"), the "Still working" note closes as soon as its request ends, and the links and buttons into the restore, drift and replace pages, which read a device before they answer, show a ring until the page arrives (#634)
- The Devices list after a live reload: the table is fitted in the same step that the reload swaps it in (the Power column used to lie on the row menu in every row until the page had settled), and resizing a column with the arrow keys while the list refreshed no longer resets the whole table to equal-width columns, because the width is saved from the table that is on the page (#727)
- The Firmware page no longer shows tooltips of several hundred characters that list every device name, over the device count of a file and over a cached file that many devices use: they name as many devices as fit in 160 characters and say how many more there are (#727)
- Pages no longer scroll about 120 px past their content: the leftover bottom padding of the page container is gone, so a long page such as Devices ends one normal gap above the status bar, and the device list's selection bar rests one gap above the status bar at the end of the scroll as it does while scrolling (#773)

### Removed

- The old container package `ghcr.io/nofuturekid/tasmofleet` is deleted. It stopped at 0.34.1; pull `ghcr.io/hellwand/tasmofleet` instead. The Docker Hub image `nofuturekid/tasmofleet` is not affected (#738)

## 0.35.0 "Bishop Rock" (2026-11-13)

### Upgrade notes

- Migration 0047 adds the table `id_high_water`, seeded with the highest device and transaction id that the database or the audit log knows, so the ids of devices and transactions deleted before the upgrade are not taken again either. Nothing to do. Ids that were already reused before the upgrade cannot be repaired: such a device or transaction keeps showing the older audit rows of its predecessor (#498).
- The old container package `ghcr.io/nofuturekid/tasmofleet` will be deleted with 0.36.0. It stopped at 0.34.1; pull `ghcr.io/hellwand/tasmofleet` instead. The Docker Hub image `nofuturekid/tasmofleet` is not affected (#738)

### Changed

- The rule editor's hint for Latitude and Longitude now says that the value is compared to 4 decimals (so 48.2082 and 48.208200 are the same), gives the range, and that a whole number such as 48 means 48.0000, not a prefix (#382, thanks @Noschvie)
- The tooltip table holds only the words a badge can show; unreachable entries, including the retired Warn wording, are gone (#516)
- GPIO templates: the reference device of a group is always its first row, with its own Reference chip and a tinted row, whether it was chosen or is the most common layout; the other devices keep their id order (#547)
- System, Snapshots now says that the times in the snapshot file names are UTC (the trailing Z), with an example, and the configuration and backup docs explain the same; the names themselves are unchanged (#683, thanks @Noschvie)
- The message about a failed scheduled backup now lists each failed device with its hostname, address and the reason it failed, so you can tell from the message whether you need to act, and its link opens the failed devices on the Backups page (#685, thanks @Noschvie)
- A failed Settings read of a device now writes one warning to the log with the device id, the query that failed and the reason as a short class (timeout, unreachable, auth and so on); the page text is unchanged and the line never holds a setting value or a credential (#712)
- Start warning when a sign-in variable (`AUTH_MODE`, `PUBLIC_URL`, `OIDC_*`, `ADMIN_GROUPS`, `OPERATOR_GROUPS`, `OIDC_CLIENT_SECRET_FILE`) is set in the environment without the `TASMOFLEET_` prefix: such a variable was ignored without a word; the warning names the key that works, the value is still ignored and never logged (#721)

### Fixed

- A deleted device or a transaction removed by the retention (`AUDIT_RETENTION`) no longer frees its id for the next new one: a new device took the id of the newest deleted device and showed its console history and audit rows, and old links and notifications opened it; a new transaction could show another one's audit rows the same way. Ids only grow now (#498)
- The style guide's Severity sample is built from the app's own severity control, so it no longer shows the stronger level (warn) as Advisory (#514)
- The style guide page has one h1, one Breadcrumb landmark and unique ids: the samples of the page header, crumbs, error page and sign-in card draw their title and trail without the page-level identity (#515)
- The backup age metric of a device no longer counts the safety backup of replacement hardware that "Replace device" files under it: it shows the device's own last backup, and a device with only such runs has no backup age sample (#545)
- The one-time backup layout migration now treats a file system without directory fsync (vboxsf, some 9p and SMB mounts) like the backups themselves do: it updates the row in the same run instead of leaving the entry for the next start, and logs the limitation once per directory; real I/O errors still leave the entry (#548)
- GPIO templates: the group cards no longer jump around when the devices are read again; the groups stay in the order of chip family and template name, and each card keeps its column, whatever a device answered, on a desktop, a tablet and a phone. The summary line and the row chips still show what differs (#549)
- Health: a device on your broker that sends no telemetry no longer flips to Stale and back between its polls when `POLL_INTERVAL` is longer than about 9 minutes (at 15 minutes that wrote about 190 history rows a day, at 2 hours the device showed Stale most of the day), and a start no longer writes two history rows for each such device about 11 minutes later. A poll's answer, or its refused HTTP API, now counts until the next poll is due; a device the poll no longer reaches is Stale from that poll on (#669)
- The Devices list on a phone shows every filter chip and picker without sideways scrolling: the chips wrap onto further lines, the filter field fills its whole line below 720 px, and the separator in front of the Chip and Tag pickers is hidden below 1120 px, where the row can wrap (#678)
- The 24 h Wi-Fi sparkline of a device's Stability card fills the whole width of its column at every screen width instead of stopping at 240 px (#679)
- The info icons of the Identity card's "Reported by the device" fields sit on their label's line instead of below it, and a tap on one opens its explanation (a tap elsewhere or on another icon closes it); on a phone the text could not be read before (#680)
- CI: superseded Go caches no longer pile up on `main` and push the repository over the 10 GB cache limit. A job after `main.yml`, the nightly and the weekly run keeps the newest cache of each series (Go version and `go.sum` hash do not count) and deletes the rest (#692).
- Policy reads of `OtaUrl`, `PowerRetain`, `LogHost` and `SwitchMode1` to `SwitchMode28` go over MQTT first like every other read, so a device that is online on the broker but whose HTTP does not answer can be checked against these rules; who may send them in the console is unchanged (#711, reported in #702, thanks @Noschvie)
- Add devices: "Show ignored" now counts and lists a dismissed address change or conflict too, in its own section (Address changed or Conflicts) with an Ignored badge and Restore as its only action, and Restore puts it back there. Before, such a dismissal could not be undone: the count skipped it, and the device keeps announcing the same data, so the 30-day expiry never removed it (#714)
- Discovery: a device whose `tasmota/discovery/<MAC>/config` message cannot be used (not JSON, no valid MAC or IP address, a MAC that differs from the topic) is now named in the log at the default level, once, with its MAC and the reason, never the message text; before, the debug line named neither. A broker reconnect that replays the same message does not write it again. MQTT messages that find the discovery queue full (discovery configs, LWT, STATE, INFO, Status 5 replies) are counted in `tasmofleet_discovery_proposals_dropped_total{kind="queue_full"}` (#715)
- Audit log: the entries for ignoring and restoring a discovered device now say which device it was. The target shows its name and the number, the summary its kind and address, and the details its MAC; before, they only read "Discovered device #12". Older entries keep their text (#716)
- A button that updates only part of a page (such as Test connection or a relay switch), pressed after the session expired (a tab left open past the idle limit), now leads to the sign-in page instead of putting the text "missing or invalid CSRF token" into the page in place of the row or card (#717)
- Add devices: Ignore, Ignore selected and Restore now carry the version of the device the page showed and are refused with "The form is out of date. Reload the page and try again." when the number has since been given to another device. Before, a page left open could hide (or restore) a device that appeared after it was loaded and that nobody had seen, because the numbers of deleted rows are reused (#745)

### Security

- The hostname a device reports is now cleaned like the rest of its text before it is stored (control and invisible characters removed, at most 100 characters). Before, a device, or anything answering at its address, could store a hostname with line breaks, invisible or direction-changing characters, or of any length, which then showed on its pages. The hostname listed in the message about a failed scheduled backup is cleaned as well, also for hostnames stored by older versions (#747)
- The Unicode line and paragraph separators (U+2028, U+2029) are now removed from device names and hostnames like the other control and invisible characters. Before, a name or hostname containing one was kept and could show as a second line in the message about a failed scheduled backup; discovered devices were affected in the same way (#755)

## 0.34.3 "Split Rock" (2026-11-12)

### Fixed

- The Devices list keeps up with its live updates on larger fleets: a cell is only swapped when its content changed, and the select-all sync no longer runs for every single cell (#726)
- The `:edge` image on ghcr no longer disappears after a re-run of the same commit: replacing the previous edge keeps every manifest that a tagged image still uses (#728)
- CI: the weekly mutation run opens its failure issue when a shard hits the job timeout too, and it deals its files over five shards by fresh weights, so no shard runs into the limit (#729)

## 0.34.2 "Split Rock" (2026-11-12)

### Added

- docs/pitfalls.md: one rule per mistake that already happened, with where it is enforced (#525)

### Changed

- CLAUDE.md is a short router with the enforcing command per rule; the details moved to docs/dev, and `make agent-refs` fails when they name something that does (#526)
- Changelog lines are added as fragment files in `changes/unreleased/` instead of edits to `CHANGELOG.md`, so parallel pull requests no longer conflict there; the release commit assembles them with `make changelog-assemble` (#527)
- A second ruleset on `main`, "main: CI must be green (no bypass)", holds the status check `required` without an admin bypass, so nothing reaches `main` before `required` is green on that commit (#709)

### Fixed

- Settings: the tab could not be read on a device that is online on TasmoFleet's broker but does not answer over HTTP ("The device did not answer in time."); the MQTT user was asked over HTTP first, and that timeout discarded the whole read. A bare `MqttUser` is now read like every other value, MQTT first; in the console it stays admin-only and its reply masked (#702, thanks @Noschvie)
- Settings, Sign-in: "Test discovery" showed the whole settings page inside the Identity provider card; it now answers with its own result line only, like the other test buttons (#705, thanks @Noschvie)
- The Authentik guide printed the sign-in variables without the `TASMOFLEET_` prefix for the container configuration, where a name without the prefix is ignored without a message (the short names are valid only in `/data/tasmofleet.env`); it now uses the prefixed names, says that issuer and client secret must be set in the same place and that a setting comes from the page or from the container configuration, names the "Sign-in" tab, and marks the application icon as an optional Authentik-side step that tasmofleet neither sends nor reads (#706, thanks @Noschvie)
- Settings, Sign-in: the help under Issuer URL no longer says the issuer needs a trailing slash (that is Authentik's form); it must be exactly the issuer the identity provider publishes (#718)
- Settings: every hint that names a container variable now shows the `TASMOFLEET_` name, which is the only form the container environment reads (a short name there is ignored without a message): the help of locked fields, "Needs TASMOFLEET_PUBLIC_URL", the save error, the confirmation banner and the "Set by the container" card (#719, thanks @Noschvie)
- Sign-in: with only the client secret in the environment, the start log now has one warning that `TASMOFLEET_OIDC_ISSUER` is missing because the secret locked it, and the Sign-in tab says so instead of "set by the environment"; the same for an issuer from the environment, which locks the client secret. `docs/configuration.md` states that both are set as variables or neither (#720, thanks @Noschvie)

### Security

- Docker Hub credentials are read only through the `dockerhub` deployment environment (policy: `main` and `v*` tags); pull requests and other branches never receive them, and missing credentials on `main` or a release tag now fail the job instead of silently skipping Docker Hub (#693)

## 0.34.1 "Split Rock" (2026-11-06)

### Upgrade notes

- The repository moved to github.com/hellwand/tasmofleet. Docker Hub users (Unraid included) change nothing. ghcr.io users: switch the image to `ghcr.io/hellwand/tasmofleet`; this release is also published once more under the old name `ghcr.io/nofuturekid/tasmofleet` so you see this note, later releases are not. No database migration.

### Added

- Website: a project page in `site/` (static HTML and CSS, light and dark, with the real UI screenshots, the features, install per platform and links), for GitHub Pages at the root with the demo next to it (#566)

### Changed

- The GitHub Pages site now serves the website at https://hellwand.github.io/tasmofleet/ and the static demo moved to https://hellwand.github.io/tasmofleet/demo/. Links to the old demo address land on the website, whose demo link leads on (Fixes #566).
- The README is a landing page (pitch, features, install in a few lines, links to the website and demo). Installation details, backing up, what TasmoFleet changes on devices and development moved to `docs/` (#565)
- The repository moved to the hellwand organization. The ghcr image is now `ghcr.io/hellwand/tasmofleet`; the old `ghcr.io/nofuturekid/tasmofleet` keeps its existing tags but gets no new ones, so change the image name if you pull from ghcr. The Docker Hub image `nofuturekid/tasmofleet` is unchanged, so Unraid users change nothing (#690)

## 0.34.0 "Split Rock" (2026-11-06)

### Upgrade notes

- Migration 0046 (adds the table `snapshot_runs`; data otherwise): a stored snapshot interval that is not zero becomes every day at 03:00 (`SNAPSHOT_DAYS` all seven days, `SNAPSHOT_TIME` 03:00) and the interval row is deleted; a stored 0 (off) and no stored interval stay off. Nothing to do: look at System, Snapshots, Schedule, and choose other days or another time if 03:00 does not suit you. The migration also stores a marker so that the first start after the upgrade does not take a snapshot (#602, #601).
- `TASMOFLEET_SNAPSHOT_INTERVAL` no longer exists. It is not in the Unraid Community Applications template, so a template install has nothing to change. Where you still set it (Compose, `docker run`, an env file) it is ignored and TasmoFleet logs a warning at start; delete it (#602).

### Changed

- Scheduled database snapshots are taken on chosen weekdays at a time of day, set on System, Snapshots under Schedule (weekday chips and a time, on the server's clock, `TZ`), instead of every so many hours. No day ticked is off. The time stays the same on the wall clock when the clocks change (#602).
- TasmoFleet does not take a scheduled snapshot when it starts, and saving the schedule does not take one either. Until now every start and every change of the interval took one at once, even minutes after the last (#602).
- A scheduled snapshot that TasmoFleet missed because it was not running is taken late when it is back within 60 minutes of the scheduled time. After that it is skipped and a notification is sent (the existing "Database snapshot failed" setting, linking to System, Snapshots), and the Schedule card says so until a newer snapshot exists (#602).

### Fixed

- Reachability: the leftovers of a device whose HTTP API is off (SetOption128 0) and which MQTT cannot serve. `Upgrade <url>` and `WebGetConfig <url>` typed in the console or sent in bulk are refused up front for such a device, by the router's own rule that jobs never go over MQTT, instead of failing with the refusal. Refresh identity is disabled when the refusal is found while the page is open, and enabled again when it ends, without a reload. The GPIO templates refresh, the policy check and the group-topic reader leave such a device alone like an offline one, without an error. One wording everywhere: restore, Replace, the update retry, the import report, the backup history, job notes and logs say "HTTP API off (SetOption128 0)" with the fix. A "no path" for an update no longer advises an upload over MQTT, which no page offers. Cosmetic: Restart's disabled state no longer points at the "Back up:" note, its refusal page is titled "Restart not sent", a refused relay switch shows the reason once, and the text no longer breaks inside "(SetOption128 0)" on a phone (#659)
- A console command, switch, settings save, Make compliant, bulk command or backup, update, restore or Replace device that meets TasmoFleet's own background read of the device waits up to five seconds for it instead of being refused with "Another operation on this device is running (broker read)" (since 0.29.1; since 0.32.0 the read also probes the identity and holds a device about two seconds: after the device restarts, for every device of a fresh installation or after a power cut, and one device every 30 seconds after TasmoFleet starts). Any other busy device still refuses at once (#670).
- UI: the values of the stat tiles on the device overview and in the Policy header are drawn in the tone's text colour instead of its fill, so amber and grey values meet WCAG AA (4.5:1) on the light surface and the dark one; the design system now states the contrast target (#513)
- Import from TasmoAdmin: the plan counts lines and shows a problem that keeps its row (an unusable port, an encrypted password without the key file) as a note on that row. Before, a `devices.csv` with 1000 such rows showed "0 reject" next to a red row "Reject · 1950 more lines with errors", because it counted problems and called warnings rejections. A blank line after exactly 1000 rows is no longer refused as "more than 1000 rows". `tasmofleet import` prints the notes with their line and says how many rejected lines it does not list one by one (#661)
- Last known values: a console command that changes a setting and Make compliant now count as writes, so a read that started before them is no longer shown as the current values on the Settings tab. The background read of a device's values stops when TasmoFleet stops (it kept sending to the device for up to a minute), and values another device answered (a MAC other than the stored one, at the stored address or on the device's MQTT topic) are no longer remembered for the Settings tab or the policy check; the read fails instead The Settings tab of a device on minimal firmware (an update in progress), which cannot show its MAC, says so instead of "could not be read" (#662)

### Breaking

- The setting and variable `SNAPSHOT_INTERVAL` is removed without an alias; use `SNAPSHOT_DAYS` and `SNAPSHOT_TIME` (System, Snapshots). See the upgrade notes above for what happens to an existing interval (#602).
- A settings file written by `tasmofleet settings export` before this version holds `SNAPSHOT_INTERVAL`, and `tasmofleet settings import` refuses the whole file for it (`setting is not editable here`). Delete that line before you import the file, then choose the days on System, Snapshots (#602).

## 0.33.0 "Dondra Head" (2026-11-06)

### Upgrade notes

- Migration 0045 (data only): a stored backup interval that is not zero becomes every day at 03:00 (`BACKUP_DAYS` all seven days, `BACKUP_TIME` 03:00) and the interval row is deleted; a stored 0 (manual only) and no stored interval stay manual only. Nothing to do: look at Devices, Backups, Schedule, and choose other days or another time if 03:00 does not suit you. The migration also stores a marker so that the first start after the upgrade does not run a backup (#601, #612).
- `TASMOFLEET_BACKUP_INTERVAL` no longer exists. It is not in the Unraid Community Applications template, so a template install has nothing to change. Where you still set it (Compose, `docker run`, an env file) it is ignored and TasmoFleet logs a warning at start; delete it. It had only been read once, on the first start that saw it, and the migration has already carried the stored value over (#601).

### Added

- Notifications: browser notifications while a TasmoFleet tab is open. The events of the webhook and e-mail channels (a finished update, a failed scheduled backup or snapshot, as far as Settings, Notifications selects them) also show to admins as desktop notifications. Each browser opts in itself, with "Enable browser notifications" on that tab (the permission is asked for only after the click; the choice stays in the browser, nothing is stored on the server), and with several tabs open one notification comes per event. The card says so when the browser blocks notifications or the page is not HTTPS or localhost, where browsers do not offer them. No service worker: nothing shows while no tab is open (#540)

### Changed

- Spec: the operator role reads the redacted values in config diffs (backup comparison and Drift tab); only free-text settings (rules, scripts, Berry code, `mems`, `rf_code`) show just that they changed. The code and the restore security notes already worked this way; a handler test now pins it (#501)
- Scheduled device backups run on chosen weekdays at a time of day, set on Devices, Backups under Schedule (weekday chips and a time, on the server's clock, `TZ`), instead of every so many hours. No day ticked is manual only. The time stays the same on the wall clock when the clocks change (#601).
- TasmoFleet does not run a fleet-wide backup when it starts, and saving the schedule does not run one either. Until now every start (a container restart, an update, a Home Assistant app restart) and every change of the interval backed up all devices at once, even minutes after the last run (#612, #601).
- A scheduled run that TasmoFleet missed because it was not running starts late when it is back within 60 minutes of the scheduled time. After that it is skipped and a notification is sent (the existing "Scheduled device backup failed" setting), and Devices, Backups says so under Last run (#601).

### Fixed

- Policy: "Show all" under the devices of a rule draft works on the first click right after typing, instead of the form's own preview putting the short list back (#660)
- Health: devices whose retained last will says Offline are no longer all polled on the first tick after a start (the polls are spread over one poll interval), a will that arrives live (a reboot, an OTA) is polled one interval later instead of while the device restarts, and the first poll after a replayed will no longer writes an "Online" history row per device. A device on MQTT whose telemetry is quiet is polled every POLL_INTERVAL like a device without MQTT, so it stays Online instead of going Stale and back every 11 minutes (HTTP API on) or 30 minutes (HTTP API off) while POLL_INTERVAL stays below the stale threshold (as with the defaults), and the back-off cap no longer undercuts a POLL_INTERVAL longer than 30 minutes (#652)

### Breaking

- The setting and variable `BACKUP_INTERVAL` is removed without an alias; use `BACKUP_DAYS` and `BACKUP_TIME` (Devices, Backups). See the upgrade notes above for what happens to an existing interval (#601).
- A settings file written by `tasmofleet settings export` before this version holds `BACKUP_INTERVAL`, and `tasmofleet settings import` refuses the whole file for it (`setting is not editable here`). Delete that line before you import the file, then choose the days on Devices, Backups (#601).

## 0.32.0 "Fastnet" (2026-11-06)

### Added

- Device data stays current on its own: once a day per online device (spread over the fleet, one device at a time) and after a restart (once, 20 seconds after it settled; a device in a boot loop about once an hour), TasmoFleet reads the Settings values, the values the policy rules check and the GPIO template reading, so the Settings tab and Policy → GPIO templates show them without a click, and it probes the identity again over HTTP after a restart and every 24 hours (without renaming anything: names and topics change only on Refresh identity). Offline and busy devices are skipped, the policy values are not read while the live check is paused, and `Status 0` is never sent (#600)

### Fixed

- Import from TasmoAdmin: a row with a problem that does not reject it (an encrypted password without the key file, a bad port) counts once against the 1000-row limit instead of once per problem, so a `devices.csv` with 501 to 1000 encrypted rows is no longer refused with a false "more than 1000 rows" (#500)
- A device whose HTTP API is off (SetOption128 0) and which MQTT cannot serve is now refused up front, with the same reason and fix, by everything that used to try and fail: its relay switches and Restart (disabled on the device page with the reason), Refresh identity, direct posts to Console and Settings, retrying a backup, command or Make compliant transaction, Make compliant on cached values, applying a GPIO template, the Drift tab's live read, and the silent policy read every ten minutes (skipped without an error). One wording everywhere ("HTTP API off (SetOption128 0)" and the fix, also in Copy from a device) replaces "likely refuses HTTP API commands", and the fix no longer reads as if it meant MQTT. The connection card's "Since" shows when the API was first found off, not the latest refusal. Bulk Send command applies the write rule only to commands that write (#645)
- Stopping TasmoFleet (`docker stop`, a restart) with a browser tab open takes a moment instead of 10 s and exits with status 0 instead of 1, so restart policies and monitoring no longer read it as a crash; and a start that fails halfway now waits for the background tasks before it closes the database (#497)
- Policy: "Show all" under the devices of an unsaved rule (from a template, a command or Duplicate) works without JavaScript and keeps what you typed, instead of ending on a white page reading "unknown form field"; a mistyped address of New rule or Duplicate shows the error page too (#512)

## 0.31.0 "Cape Spear" (2026-11-05)

### Changed

- The Settings tab and Policy → GPIO templates show the last values read at once, with their age ("Read 3m ago"), instead of waiting for the device, and read it in the background when they open; values older than an hour carry a "Stale" marker, a refresh that fails keeps the old values and says why, and opening a page while a read runs sends the device nothing more. The values are kept in memory, so after a restart the first open reads the device again (#599)

### Fixed

- Sign out after the session has expired signs out: the sign-out button no longer ends on a white "403 missing or invalid CSRF token" page, the cookie is cleared and you land on the sign-in page (#508)
- A device on TasmoFleet's broker that left it with a retained Offline will (a power cut while switching broker, a restored config for another broker, MQTT switched off) is now asked over HTTP like any other device, at the normal interval while it answers and backing off while it does not, so it is shown online again when it answers and the broker hints and re-reads can reach it; before, it stayed Offline forever. With its HTTP API off as well, the refusal counts as an answer, as for every other device: it is online, the Reachability tile says "HTTP API off", and backups, updates and bulk actions say up front that no path is left (#619, #447, thanks @Noschvie)
- What's new: a long section title such as "Upgrade notes: action may be required" wraps inside its badge instead of running over the first item, paths in code break after a slash instead of inside a word on phones, and the collapsed "Older releases" list no longer reserves 8 px below its title (#510)
- Firmware: a host-style device name such as livingroom-readinglamp.example.internal in the Delete file confirmation breaks between its labels on a phone instead of inside one (#511)
- Layout at tablet widths (720 to 1199 px): the Devices table of Backups uses the full width instead of being cut off in a half column, Settings → MQTT puts TLS on its own row (and Notifications puts the SMTP security on its own row) so "Reset to default" no longer overlaps Port, the Notifications message preview no longer breaks the word "failed", and a policy rule has no double gap above its history; on Backups, device names and "Newest backup" now wrap at every width where they reach the end of the line instead of being clipped (#633)

## 0.30.1 "Eddystone" (2026-11-05)

### Fixed

- Times no longer show in the server's format for a moment while a page loads, for example when switching the Online and All chips on Devices (#635, thanks @Noschvie)
- Devices with SetOption4 1 are read over MQTT without the 8 s wait and the HTTP fallback every 10 minutes, and writes to them over MQTT are confirmed (#632)

## 0.30.0 "Eddystone" (2026-11-05)

### Changed

- Reads go over MQTT first for devices on TasmoFleet's broker that are online there: the console's and bulk commands' read-only commands, the Settings tab, policy reads and the read-back after Make compliant, the GPIO template reads, the Status 1 read of the GroupTopic, the network facts (hostname, IP, Wi-Fi) and the identity check of the update preview are asked over MQTT, so devices HTTP cannot reach (the HTTP API switched off, another network) answer them too, and a device's reads no longer wait for an HTTP check. A device that is not on this broker, is not online on it or whose topic is shared is read over HTTP as before. HTTP is tried once after MQTT when nothing was published (the channel refused the command, or the device was offline) or when the device did not answer a published read (devices with SetOption4 1 answer where TasmoFleet does not listen); such a device is then read over HTTP for ten minutes while HTTP works. Changes (settings, Make compliant, console writes), restores and updates keep their order: HTTP first, MQTT when HTTP fails; a backup reads its status snapshot over the transport that carried its dump (#456)
- HTTP reachability is checked on demand instead of aging unseen: a device that is fine on MQTT is not polled over HTTP, so opening its page now asks for one HTTP check (at most one per device every 5 minutes, never while a job or lock holds the device), and so does the periodic broker re-read for a device whose HTTP fact is not fresh. The Reachability tile, the connection card and the device list word the result the same way ("not checked yet" / "not checked lately", "HTTP API off"), and the HTTP row no longer promises "tries HTTP first" (#456)
- Every action shows at once that it is running: the button you clicked is disabled and shows a spinner (plain forms until the next page arrives, htmx buttons until the answer is there; a switch only dims, and nothing spins when the system asks for reduced motion), so a second click does nothing; after about 10 s a note says it is still working, also for a section that loads from the device by itself (#538)

### Fixed

- About and Settings → Advanced: on a tablet (768 to 1199 px) the two configuration tables no longer sit side by side; the setting names overlapped the values, so they now stack in one column (#592)
- A device whose HTTP API is switched off (SetOption128 0) is no longer counted as offline: a refused call is an answer, so the device stays online in its header and in the device list, the Reachability tile says "HTTP API off" with "The web page answers" (with live MQTT: "Connected · HTTP API off"), and the connection card and the list's HTTP channel name the refused API. With MQTT off as well, its last will keeps it offline, and the offline banner now says that its web page answers and what to switch on. Such a device is polled about every 30 minutes (the page's check gives news on demand). When MQTT cannot serve it either, it has no path: scheduled backups skip it with the reason "HTTP API off (SetOption128 0)" (no failure, no notification), and updates, bulk actions and a manual Back up refuse it up front with that reason and the fix (SetOption128 1, or add the device by its own IP or hostname); a device that MQTT can serve is not refused, and is backed up and changed over MQTT for as long as its HTTP API is off. A check that reaches a device its last will reports offline no longer moves "Offline since" (#447, thanks @Noschvie)
- "Reset to default" in the settings shows the default at once: after the click the field holds the value Save will store and says "Default, set on save", instead of the old value greyed out; a reset switch (a stored on/off setting) turns to its default immediately, and typing in the field afterwards cancels the reset. The schedule intervals (Devices, Backups and System, Snapshots) no longer offer a Reset: their default is off, which is what the schedule switch does, so resetting the interval could silently switch a schedule off while the switch still said On. Without JavaScript a ticked reset now wins over the value posted next to it instead of refusing the save (#623)

## 0.29.1 "Portland Head" (2026-11-05)

### Fixed

- The broker a device reports to is kept current. TasmoFleet used to store it only when it probed the device, so a device moved to another broker outside TasmoFleet (its own web page or console, a restored config that points to an old broker) kept the old one and the "Other broker" hint never appeared until someone clicked Refresh identity. For each device TasmoFleet reaches over HTTP, the broker is now re-read after every restart TasmoFleet notices, after an MqttHost or MqttPort command sent through TasmoFleet (console, bulk command, settings, Make compliant), and about every six hours, one small Status 6 read at a time and never while a restore, update (one typed in the console included) or backup works on the device; a read that fails or says nothing about MQTT changes nothing, so the "Other broker" hint follows a move made outside TasmoFleet or by a restore without Refresh identity (#598)
- Device page and device list: no "Other broker" hint for devices on TasmoFleet's broker under another name (the Home Assistant app's core-mosquitto, Docker service names): a broker counts as TasmoFleet's when devices that use it are heard there (#597)
- Devices on a Tasmota build with a localized web UI (German, French, …) are identified and can be updated; TasmoFleet no longer expects the English footer (#468, thanks @t4nki)
- ESP32 file restore on a Tasmota build with a localized web UI: the device's reply is read without depending on the language, so a restore no longer ends "file lost" when the file was written back (#618)

## 0.29.0 "Portland Head" (2026-11-05)

### Upgrade notes

- Migration 0043 adds the tables `backup_runs` and `backup_run_items`: the last scheduled backup run is stored, so the status bar, the dashboard and Devices, Backups show it after a restart. It starts empty (#409).
- Migration 0044 adds the column `since_at` to `backup_run_items` (when a skipped device went offline). Earlier run records keep their text and show no time (#409).

### Added

- Devices, Backups: one page for how the fleet is backed up (#409). It shows the last scheduled run with the failed and the skipped devices apart, one row per device (newest backup, runs, files, result of the last run) with filters for No backup, Older than, Failed last run and Skipped, the storage totals and what the next run prunes, the schedule, and the backups of deleted devices. Admins can back up the selected devices, or every device that a scheduled run would try ("Back up all now"): the next page lists the devices it leaves out with the reason, and it also leaves out devices that are offline right now or whose web password was refused; operators see the page without the run buttons and the schedule form (they can open backups and devices, and keep or release the backups of deleted devices). Devices has a new sub-navigation entry between Policy and Add.

### Changed

- Device pages follow the card-width rule: Activity is one full-width card with its entries in two columns (three on a large screen), and Replace device puts the form in the wide stack and "What comes along" and "What happens" beside it; on the preview "Copied to the new device" sits under the form and "Not copied" and the start step beside it. The four always-copied options are now only shown on the first Replace page, and the preview no longer lists the files option (the Files row and the confirmation text still name the files); nothing about what Replace does or confirms changed (#419)
- New update, Firmware and release pages: the cards now follow the Dashboard's content width in column stacks instead of leaving half the page empty. The Devices and Options cards each have two inner columns, the Plan no longer sticks while you scroll, cached firmware files take two lines with a short checksum, and the custom firmware drop zone is a card of its own (#419).
- System pages fill the content width. Users shows the list in the wide column with the roles (and how many active people hold each) and the safeguards as cards beside it, and the last sign-in as a day ("Yesterday 21:10") instead of an age. About puts the version and the licence links next to the components. What's new lists the releases in the wide column, with "You are on" and a jump list of every release beside them, staying in view while you scroll. The Settings pages use the whole content width instead of stopping at 1240 px, and General and Discovery use two columns instead of leaving the third empty (#419)
- Scheduled backups skip devices that cannot answer instead of counting them as failed. A run leaves out devices that never answered, devices that are offline (the reason says since when, with the date) and devices another operation or an update is working on; it tries the rest, including devices that refuse the web password (they fail: you have to act). After a restart a device that was offline before is still skipped. The status bar and the failure message count only the devices that were tried ("2 of 5 failed"); a run that skipped everything neither colours the bar nor sends a message. The last run is stored (migration 0043, kept as long as the audit log) and shows again after a restart. A device is locked against other operations while it is backed up (#409)
- The status bar's backup item links to Devices, Backups and counts skipped devices apart ("22 of 24 backed up · 2 failed · 3 skipped"); on a phone the line shows the short form and the sheet the full text. A run that only skipped devices stays calm (#409).
- Dashboard: the "No backup" tile opens Devices, Backups narrowed to the devices without a backup and says when the last scheduled run was. It turns amber only when that run failed for a device, never for skipped ones (#409).

### Fixed

- Settings, Notifications: the preview caption names the whole request, and the preview shows a link only when a message carries one (PUBLIC_URL set); the caption no longer promises a link in the e-mail without PUBLIC_URL (#579)
- Device page: the "Other broker" hint now also shows for a device that used to report to TasmoFleet's broker and moved to another one (a broker migration, or a restored config that points to an old broker). Before, the stored "on our broker" state and the retained last will kept such a device "heard" for good, so the hint never appeared. A device now counts as being on our broker only if it sent something there within the last 2 hours; one that answers HTTP but has been silent longer shows the hint. A device that does not answer HTTP is left alone, since it may just be switched off. After TasmoFleet restarts or reconnects to its broker the retained last will counts as a message, so the hint can take up to 2 hours to appear. It also needs TasmoFleet's record of the device's broker to be current: after a restore or a change made outside TasmoFleet, use Refresh identity (#580, thanks @Noschvie)
- Device page: the Reachability tile says "MQTT on another broker" for a device that reports to another broker, instead of "MQTT not configured", in line with the "Other broker" card (#580, thanks @Noschvie)
- The notification of a failed scheduled database snapshot linked to the device backups (and, since 0.27.0, to a Settings tab that no longer held the snapshot schedule); it now links to System, Snapshots (#409).
- Devices list and other live pages: times, the select-all controls and the transaction log's scroll position no longer flash on each refresh (#594, thanks @Noschvie)

### Breaking

- Settings, Backups is gone: its storage, schedule and deleted-device cards moved to Devices, Backups. The address `/settings/system?tab=backups` now opens the first Settings tab, and a link to the old tab (a bookmark) needs to point to `/devices/backups` (#409).

## 0.28.0 "Cape Byron" (2026-11-05)

### Upgrade notes

- TasmoFleet no longer switches relays back on after a firmware update (#551, thanks @Noschvie). If you relied on that, set `SetOption0 1`, `PowerOnState 3` and `SaveData 1` on those devices (a Policy rule can do it for the fleet and "Make compliant" applies it; the template "Restore power after an outage" covers `PowerOnState 3`). Devices that already keep their relay state are not affected.
- Webhook notifications: if you send to ntfy (or Gotify), open Settings, Notifications and set the webhook Format to ntfy (or Gotify). Until then the webhook keeps sending JSON, which ntfy shows as raw text (#469, thanks @t4nki)
- Migration 0042 (data only): update jobs that were waiting in the state `restore_power` end as `succeeded` with a job event. The power columns of `ota_jobs` stay in the database unused (#551, thanks @Noschvie)

### Added

- Notifications: the webhook Format now offers ntfy and Gotify next to Generic JSON and Home Assistant. ntfy gets a plain-text message with a title, a link to the TasmoFleet page (when PUBLIC_URL is set) and a priority that stands out for failed or partial results; Gotify gets title, message, priority and the link as the click action. The Message card previews what the saved format sends (#469, thanks @t4nki)
- Dashboard: a "No backup" tile counts the devices that have no backup yet, the same number as the device list's "No backup" chip, and opens that list. It is blue, not amber: a device that never answered has no backup either, so the number is not a failure count. The dashboard now also refreshes when a backup is taken or deleted (#438, thanks @Noschvie)

### Changed

- The update dialog has no "Power after update" choice any more, the preview shows no relay line, and a job no longer has a "Restoring power" step. TasmoFleet does not read or switch relays around an update: no `Power` command, no Status 11 reading for relays, no PulseTime/Interlock/ShutterRelay reads, no extra MAC read after the reboot. The README section "What TasmoFleet changes on your devices" says so (#551, thanks @Noschvie)
- Device page: the MQTT broker no longer appears as a row of the Connection card (Wi-Fi or Ethernet). The "How TasmoFleet reaches this device" card names the device's broker only when it is a different one than TasmoFleet's ("Other broker", with the address the device reports to), because such a device does not show up live. Nothing is shown when MQTT is switched off in TasmoFleet, when the device reports to TasmoFleet's broker under another name or address, or when the device has no broker (#441, thanks @Noschvie)

### Fixed

- Devices on the ESP32 safeboot image or the ESP8266 minimal firmware are no longer asked for settings they do not know. They answer `Unknown` to nearly every command, so the hourly policy reads and the live check, "Copy from a device", the changes-since-backup view, the Templates tab's reads, the group topic read and the network facts read each filled their log and MQTT topic with errors (SetOption128, TimeZone, Sleep, Status and the rest of the rule commands), and a backup run sent its 17 snapshot commands after the dump. None of these goes to such a device any more; the health poll and the device page's Settings tab are unchanged. TasmoFleet now notices from a device's `INFO1` message that it booted into safeboot (the `(safeboot)` or `(minimal)` build tag, whatever the version, chip or prefix) or left it, shows the device in the policy as "Not judged" with the firmware named (an older reading or backup never judges it), and checks it again about once an hour with an identity refresh, so a device that is back on regular firmware is read again; a regular `INFO1` ends the state at once. A backup run for such a device ends with the reason instead of failed commands (#558, thanks @Noschvie)
- Applying a GPIO template now refuses a device that runs the safeboot image, like the minimal firmware, with a reason that names safeboot, instead of sending a `Template` command it answers with `Unknown` (#560)
- Deleting a device while a job runs on it no longer makes the update engine log `ERROR ota transition not persisted ... conflict` (or `not found`). The delete is now refused while an update, command, backup, policy or template job or a restore is unfinished on the device: the delete page says what is running, links to the transaction (or the restore) and offers no Delete button, and a post answers 409 and deletes nothing, and the backups you chose to delete with the device stay too, because the check comes first. Only when a job starts in the moment between that check and the delete itself are the backups already gone; the 409 page then says so. The refusal is in the audit log. The database does the check and the delete in one step, so a job that starts at the same moment cannot slip through (the device stays). Before, the delete took the running job's row with it; the job's worker then failed to save its next step, and when SQLite had reused the job's id for a new job it reported a conflict instead. A job whose row is gone is now a single warning, not an error (#466)
- Drift no longer reports sensor readings as differences. The Drift tab compared the whole `Status 10` block (temperatures, power and energy counters, the sensor clock) between the stored snapshot and the live device, so a device with a sensor was always "drifted". Status 10 is now left out of the comparison and of "Show all", like the other live groups (#446, thanks @Noschvie)

### Breaking

- The setting `OTA_POWER_MAX_AGE` (Settings > Firmware & updates > Updates (OTA), `TASMOFLEET_OTA_POWER_MAX_AGE`) is gone. A stored value is deleted by migration 0042; the environment variable is ignored (#551, thanks @Noschvie)
- The drop reason `ota_hint_invalid_relay` of `tasmofleet_mqtt_dropped_total` is gone, because POWER reports no longer go to the update engine (`ota_hint_queue_full` and `ota_hint_unknown_topic` stay). Alert rules or dashboards that match it must drop it (#551, thanks @Noschvie)

## 0.27.4 "Cordouan" (2026-11-05)

### Fixed

- Make compliant no longer reports settings as failed that the device applied, and no longer loses settings at the next power cut. Tasmota runs a `Backlog` from a queue, one line per `SetOption34` delay (200 ms by default), and over HTTP it answers before the queue has run. The read-back right after the send therefore saw the old value of every line but the first ("SetOption0 is 0, expected 1; SaveData is 0, expected 1") on devices that had applied all of them, and "Retry failed" passed only because the values were already set. A value that differs is now read again, first after a quarter second per differing setting, then up to five more times a second apart (the last read counts, so a value the device really refuses still fails, after about six seconds plus a quarter second per differing setting). The save that follows the changes (sent when the change has no `SaveData` of its own and does not restart the device) was a plain command, which Tasmota runs at once, before the queued lines: they ran after the save, so they were not written to flash and were lost at the next power cut on a device with `SaveData 0` (a `Restart 1` saves first). It is now queued behind the lines (`Backlog SaveData <value>`). The simulator now runs a Backlog like Tasmota (#559)

### Security

- GPIO templates: the `Template` command's `NAME` and `ARCH` are now encoded as JSON strings instead of concatenated into the command (CodeQL `go/unsafe-quoting`). Accepted names produce the same command byte for byte; names with a quote or backslash are still refused (#561)

## 0.27.3 "Cordouan" (2026-11-02)

### Upgrade notes

- Metrics: `tasmofleet_backup_last_success_timestamp_seconds` has a new `id` label (the inventory id) next to `device` (#499). Queries and recording rules that join or aggregate this metric by its exact label set (`on(device)`, `ignoring`, `sum by (device)` over devices that share a name) must add `id`; a plain `{device="..."}` selector keeps working. The bundled Grafana dashboard is updated.

### Fixed

- The audit log no longer misses a change when the browser disconnects right after you submit it. The audit row was written with the request's context, which is cancelled when the client goes away, so a device deleted or a setting changed just before a closed tab or a proxy timeout had no audit row (only an error in the log and `tasmofleet_audit_errors_total`). The row is now written independently of the request, with a time limit of its own (#505)
- Make compliant no longer leaves the first part of a change unsaved when a later part fails. A long change is sent in several chunks and saved once at the end; when a later chunk failed, the earlier ones were live on the device but never written to flash, so on a device with `SaveData 0` (or a long save interval) they vanished at the next restart, and the error did not say that part of the change was already sent. The part that went out is now written to flash first (with a time limit of its own, so a run that used up its deadline can still save), and the job's error says which settings were sent (not read back), which step failed and may or may not have arrived, and which were not sent, and says so when the save failed too. When TasmoFleet is stopping, the save is skipped, or ended at once if it is already running, instead of holding up the shutdown; the error says the settings were not written to flash because TasmoFleet was stopping, and the job sends and saves the whole change again at the next start (#503)
- A relay you switch off while a device updates is no longer switched back on by "Power after update" when many MQTT messages arrive at once. Since 0.27.2 a `POWER OFF` report that found the queue of waiting reports full was dropped, and the restore then did not know you had switched the relay off. While TasmoFleet runs, a `POWER OFF` report of a device in the inventory is no longer dropped: waiting reports are kept one per device and relay, the device is matched from the inventory's topics when the report arrives (no database read in between), and the update engine records a report that finds its job busy instead of dropping it. Topics that are no device of the inventory, and relays outside 1 to 32, are dropped and counted in `tasmofleet_mqtt_dropped_total` as `ota_hint_unknown_topic` and `ota_hint_invalid_relay`, so junk on the broker cannot fill the waiting set or crowd out a device. Only an `UPGRADE` report may still be dropped when the queue is full (it only ends a wait early). The reports wait in memory: a restart of TasmoFleet in the middle of an update still loses the ones that had not been handled yet (#534)
- The device list could show a relay in its old state after you switched it, when the list reloaded itself (for example after the first probes of a new device) at the same moment, and kept it until the next poll. A reload that was rendered before the switch finished is now dropped and requested again (#463)
- Backups: the safety backup of a restore or a replace can no longer delete the backup you are restoring. With a full history the chosen run was the oldest, so the retention that follows the safety backup removed it, and a restore the device refused left nothing to retry with. The chosen run now stays through the retention of the backups the restore or replace takes itself. Also, the safety backup of the new hardware in "Replace device" (filed under the dead device) is counted apart from the device's own backups, so failed replace attempts no longer push its real configurations out until "no backup" is left (#494)
- Backups: a backup run that fails while its files are written or indexed (disk full, database refusing a write) no longer leaves the files it had already stored. Before, the run was reported as failed and a "Failed" row appeared, but the device's list also showed a new run with only the dump: it looked like a good backup, could be restored, and counted against `BACKUP_KEEP`, pushing an older complete backup towards pruning. A failed run now stores nothing (#496)
- Backups: a backup file is now flushed into its directory before it is indexed. Before, only the file itself was synced; after a power loss right after a backup the Backups tab could list a run whose file "is missing" when you opened or restored it, because the rename had not reached the disk but the index row had. A file whose directory entry cannot be made durable (a real error such as EIO) is no longer indexed, and the run fails. A file system that has no directory sync at all (some VM and network shares answer EINVAL, ENOTSUP or ENOSYS) is logged once per directory and the backup goes on as before (#506)
- Metrics, label change: `tasmofleet_backup_last_success_timestamp_seconds` now carries an `id` label (the inventory id) next to `device`. Before, the series was keyed by device name only, so two devices with the same name (Tasmota's default is `Tasmota`) shared one series and the last one written won: an alert on backup age watched whichever device came last and missed the other's stale backup. Each device now has its own series, `{device="name",id="7"}`; without "Device names in metric labels" the single fleet series is `{device="fleet",id=""}`. Queries and Grafana panels that match on `device` alone keep working, but a query that compared or joined the series by the exact label set (`on(device)`, `ignoring`, a recording rule) must add `id`; the bundled dashboard's legend now shows `{{device}} {{id}}` (#499)

## 0.27.2 "Cordouan" (2026-11-02)

### Fixed

- An update whose device answers again after the restart but whose firmware cannot be read (Detect or `Status 4` / `Status 11` fail every time) no longer runs for ever. The reboot window never ended it, so it held its update slot and blocked every further job for that device. It now fails when the window is over, with "device is back but its firmware cannot be read" and what failed, and sends no second `Upgrade` (#493).
- An update step no longer fails because the firmware cache is busy. While a firmware index fetch was running (the index expiring, the firmware page opened, Refresh, a slow source: up to two minutes per source), `Ensure` waited for it even for a file that was already cached and ignored its own deadline, so the `OtaUrl` or `Upgrade` that followed ran on an expired 30 s context and failed with a timeout that had nothing to do with the device. A cached file is returned at once now, and waiting for a fetch or for another download of the same file ends with the caller's context (#495).
- An update whose `Upgrade 1` reply names another URL than the one TasmoFleet set (another tool changed `OtaUrl` in between) still fails, but no longer releases a device that is flashing. That reply means the device accepted the upgrade and downloads from the other URL; the failed job let go of it at once, so a new update could start on it and overlap the first flash. The device is held against new updates now until it has restarted or 10 minutes have passed, like after a typed firmware command (#347); the refusal says the flash was started by another tool (#504).
- Recording that a device reports to our MQTT broker no longer overwrites an edit made at the same moment: an admin who saved a new address, password or name just as the device's first message arrived got the old values back, and the audit log showed a `system` update that hid the change. The capability is now written only if the record is still as it was read, and read again otherwise. The other way round, saving the edit form no longer puts back what the application recorded after the form was loaded and the form does not edit (the MQTT capability, the topic): the save is applied again to the fresh record when it changed (#502)
- MQTT reports of a device's `UPGRADE` result and of a relay switched `OFF` are handled by one background worker with a bounded queue, in the order they arrive. Before, every such message started its own goroutine and database lookup that shutdown did not wait for, so a scene or a broker reconnect with many relays reporting `OFF` at once caused a burst of lookups, and a lookup could still run against the store and the update engine while the application was shutting down. A report that does not fit in the queue is dropped and counted in `tasmofleet_mqtt_dropped_total{reason="ota_hint_queue_full"}`; the update engine uses both reports only as hints (#507)
- Language builds: the firmware language of a device is now looked up in a table of the upstream builds instead of being derived by upper-casing the `lang` of its main page. Before, a device on one of eight builds was matched to a file that does not exist (Catalan `AD`, Czech `CZ`, Greek `GR`, Swedish `SE`, Vietnamese `VN`, Chinese simplified `CN` and traditional `TW` looked for `CA`, `CS`, `EL`, `SV`, `VI`, `ZH`, `ZH-HANT-TW`) and could not be updated without choosing the language by hand, and a device on the Brazilian build was updated with the European Portuguese file. Both Portuguese builds report the same code `pt` on the main page; their locale ID in `Status 4` tells them apart (`0416` Brazil, `0816` Portugal), so both are recognised as long as Status 4 answers. If it does not, or a code is not in the table, the device is not guessed: it waits for you to choose its language in the update preview, like a device that only MQTT reaches. The language choice now offers Lithuanian, which was missing, and names the two Portuguese builds "Portuguese (Brazil)" and "Portuguese (Portugal)" (#509)

## 0.27.1 "Cordouan" (2026-11-02)

### Upgrade notes

- No database migration (the schema stays at 0041). Nothing to change in the template.
- Four security fixes (GHSA-fvgh-83hf-5jr9, GHSA-cpfg-6c57-xg33, GHSA-fmj9-3vh6-rq53, GHSA-wq89-cqcx-3h3h), listed under Security below. Update when you can.

### Added

- ESP32-H2 is a known chip family (`esp32h2`). It has no Wi-Fi and upstream builds no image for it, but an own build that runs over Ethernet can now be uploaded as a custom image (chip_id `0x0010`, stored as `tasmota32h2.bin`), offered and updated like any other chip; policy rules can name the family. Before, an H2 showed "The chip family is not known yet" and was never updated (#470, thanks @Noschvie)

### Fixed

- An ESP32-C3 that Tasmota names by its package, `ESP8685` (embedded flash) or `ESP8686` (QFN24), is recognised as ESP32-C3. Before, it showed "The chip family is not known yet" and was never updated (#470, thanks @Noschvie)
- Settings → Notifications: "Send test" is dimmed and cannot be pressed while the switch of its channel (Webhook, E-mail) is off. It follows the switch on the page at once, before anything is saved, and a test posted with the switch off (no scripts) answers "switch the channel on to test it" instead of sending (#471).

### Security

- GHSA-fvgh-83hf-5jr9: a relay state containing a line break (a lone carriage return) could split the live event stream into extra events. The stream now treats every line break as part of one event, and relay states with control characters are dropped.
- GHSA-cpfg-6c57-xg33: the confirmation of a retry that sends a destructive command again was not tied to its transaction: a token issued for another transaction or another confirmation was accepted. It now confirms only the transaction whose retry page issued it, and a retry no longer starts when the transaction cannot be read.
- GHSA-fmj9-3vh6-rq53: cancelling a single job skipped the admin-only check for GPIO template and unknown job kinds when the job could not be read from the database. The cancel now fails when the job cannot be read.
- GHSA-wq89-cqcx-3h3h: an open network scan stream kept sending scan results to an admin who had been demoted meanwhile. It ends at the next session re-check, like the firmware download stream.

## 0.27.0 "Cordouan" (2026-11-01)

### Upgrade notes

- No database migration (the schema stays at 0041). Nothing to change in the template.
- **Navigation moved (#410):** Devices → List · Policy · Add; the four add-devices tabs are one **Add** page with four boxes; the database snapshots moved from Settings → Backups to **System → Snapshots**. The old pages `GET /discovery` and `GET /import/tasmoadmin` are gone without redirects (the Add page is `/devices/new`), so update bookmarks.
- **New: GPIO templates tab on the Policy page (#327).** Only an admin can apply a template; every device gets a backup first ("Before GPIO template"), is changed one at a time and restarts. Operators see the tab read-only.
- The `Template` command may now be 512 bytes (every other command stays at 255).
- Security fix: cancelling and retrying template transactions, and job kinds this build does not know, is admin-only now.

### Added

- GPIO templates: apply transaction and service (part of #327): TasmoFleet can now apply a reference GPIO template to devices of the same template name and chip family as one transaction (job kind `template`, never an update): a blocking backup labelled "Before GPIO template", a fresh read of Module and Template that must still equal the previewed layout, one `Template {json}` command built from the parsed fields, and a read-back that waits for a proven restart (a larger `BootCount` and an uptime shorter than the time since the send, like restore). One device at a time; after the first failure the remaining devices are cancelled with "Nothing was sent". A failed template transaction is not retried (the page makes a fresh preview instead). The `Template` command may be 512 bytes instead of 255 (a classic ESP32 template is 250-300 bytes; Tasmota accepts less than 1200); every other command keeps 255. Devices reached over MQTT only can be read, changed and verified: Tasmota answers a `Template` read and a successful `Template` write with the template itself (no `Template` key), so the reply is matched by its shape (NAME and a GPIO array); a refused write answers `{"Template":"Invalid JSON or Bad Chip Type"}`, which fails the job at once as "nothing was applied". The command may only carry the keys NAME, ARCH, GPIO, FLAG and BASE (no `CMND`)
- Home Assistant app, phase 1 follow-up (#442): a scripted run of the app in a real Supervisor (`tools/ha-app-devcontainer-test.sh`, workflow `ha-app`, nightly and on demand, never on pull requests) installs the app in the Home Assistant devcontainer, starts it, checks `/readyz` and the backup/restore round trip. `tasmofleet-devenv` has a new flag `-allow-download-host` so simulated devices on a non-loopback address can download from a firmware server that is not on loopback (development only)
- Home Assistant app, phase 1 (#442, part of #209): `deploy/homeassistant/tasmofleet/` holds the app (config, documentation, icon) with the web interface on `8080/tcp` (HTTPS, self-signed certificate, local sign-in) and the firmware server on `80/tcp` mapped to host port 8081. It is experimental and not published yet; there is no ingress, no Home Assistant sign-in and no automatic MQTT setup until the later phases. Inside an app (`SUPERVISOR_TOKEN` set) TasmoFleet reads the Supervisor's `/data/options.json` (option `initial_admin_password`) and logs plain text; a missing or malformed options file stops the start. Docker and Unraid installs are unchanged. The Dockerfile has a new target `ha` (root user and Home Assistant labels) that CI builds and smoke-tests; the default image is the same as before
- GPIO templates tab on the Policy page (#327): devices are grouped by template name and chip family and compared with the most common template or one you choose (not stored); each group shows who matches, who differs (pin by pin) and who cannot be changed and why. An admin ticks the devices and opens a preview with the exact `Template` command, the restart and PowerOnState warning and the backup-first line, confirms with a tick, and a transaction applies it to one device at a time (backup, read again, send, verify) and stops the rest after the first failure. Operators see the tab read-only. A failed transaction is not retried: "Check again…" opens the tab for a fresh comparison

### Changed

- The version in the header, About and the startup log shows the commit of CI builds with 7 characters, like GitHub: `0.26.0+edge (41bfd05)`. The build stamp keeps its length: the startup log has a `build` field, `tasmofleet version --full` prints it, and image tags are unchanged (#436, thanks @Noschvie)
- Devices → List · Policy · Add on one page, System → Snapshots (#410): the Devices menu now reads List, Policy, Add ("All devices" became "List", "Add devices" became "Add"; the heading of the list stays "Devices", its breadcrumb says Devices / List). **Add** is one page with four boxes instead of four tabs: Discovered and Network scan in the wide column, Add manually and Import from TasmoAdmin in the narrow one (phones: Discovered, Add manually, Network scan, Import). The Discovered table has no MAC, Hostname or First seen column any more (the phone card keeps the hostname), and its Online/Offline filter chips only appear while the list holds both. The Network scan box is the range, Scan now and one line about the last scan with its date and a link "All results"; the scan itself runs live on the results page. The database snapshot download, the stored snapshots, their schedule and the restore instructions moved from Settings → Backups to the new **System → Snapshots** page (right after Settings; admins), with the schedule saved by the page's own save bar; "Backups of deleted devices" now sits under the device backup schedule. **Moved routes, no redirects:** `GET /discovery` and `GET /import/tasmoadmin` are gone (the page is `/devices/new`); the scan results stay at `/discovery/scan` and `/discovery/scan/{id}`; Settings → Backups no longer holds the snapshots (`/settings/system/snapshots`); the old "Open Discovered" and bookmark addresses answer 404. Update bookmarks. No database migration (#440, thanks @Noschvie)

### Fixed

- The device list's pill row keeps its scroll position again after a Chip or Tag choice on a narrow screen: the current "All" pill was scrolled back into view and threw the row to its start (#428)
- The device list's toolbar is one row again at 1280 px: the "No backup" pill made search, pills and Columns too wide for one line, so the pills dropped under the search box. The search field now shrinks to make room (#428)

### Security

- Cancelling and retrying transactions is admin-only for GPIO template transactions and for job kinds this build does not know; the role is checked before the job kind. Update, Make compliant, Send command and Back up transactions stay open to operators as before

## 0.26.1 "Skerryvore" (2026-11-01)

### Upgrade notes

- No database migration (the schema stays at 0041). Nothing to change in the template.
- The device Overview has a new layout (#421, #420, #422), and devices identified before 0.22.0 now get their Status 2 facts (core, SDK, CPU frequency, build date) read automatically after the update (#417), at most one read per two seconds.

### Changed

- The device Overview arranges its cards in two column stacks (#421): Stability, Connection · Wi-Fi and "How TasmoFleet reaches this device" on the left, Identity and Activity on the right. Stability and Activity no longer stretch over the full width with mostly empty space; phones keep the order Stability, Identity, Connection, reach paths, Activity

### Fixed

- The Identity card no longer says "Most of Status 2 is not read yet" for good on devices identified before 0.22.0 (#417): devices that were probed before the Status 2 facts (core, SDK, CPU frequency, build date) were stored now get them read automatically, over HTTP while it works and over MQTT when it does not. One Status 2 per two seconds on the whole process, at most one per device per ten minutes (a failed read waits as long), only while the device is online. It is a read and writes only those facts; the identity fields stay as the last probe left them. No database migration
- The Overview Reachability tile no longer says "Reachable" for HTTP days after one successful health poll (#416): it reads the same HTTP state as the card "How TasmoFleet reaches this device" (reachable within 15 minutes, not reachable, or not checked lately) and shows how long ago HTTP last answered. No database migration
- The Reachability tile on the device Overview no longer runs past its edge on a phone: "MQTT · HTTP" fits the half-width tile at 320 px (#420)
- Stability's recent restarts show the date for restarts that are not from today ("Oct 28, 12:31 PM"); only today's keep the bare clock time (#422)

## 0.26.0 "Skerryvore" (2026-11-01)

### Upgrade notes

- No database migration (the schema stays at 0041). Nothing to change in the template.
- Restore over HTTP now works on official Tasmota builds (it did not before, see Fixed). It no longer needs the firmware listener or `FIRMWARE_BASE_URL`.

### Added

- Backups include the flash files of an ESP32 (and any build with a file system and firmware 14.6.0 or newer), part of #324: each backup run stores one more file, `<stamp>_<host>.files.tar`, with Berry scripts, folders and `tlskey` (1 MiB per file, 4 MiB and 100 files per run; bigger files are listed in the archive's manifest, not stored). The archive is a secret like the `.dmp`. A device without a file system, with older firmware or reachable over MQTT only gets a note instead. Retention, Keep and delete treat the archive as part of its run. No database migration; the backup pages and restore follow in later changes
- The Backups tab shows the files of each run (part of #324): a run with an archive has a "Files" fold with the stored files and sizes, "Changed" / "New" against the newest earlier run that has files, "Private key" on `tlskey`, the skipped files with the reason, and for admins "Download files (.tar)" (audited like the `.dmp` download). Contents are never shown. A run without files says why in its detail line (no file system, firmware older than 14.6.0, taken over MQTT); a damaged archive shows "archive damaged" in the fold instead of failing the page
- Restore and Replace device put the backup's files back (part of #324): when the backup holds a files archive, the files are written to the device first (read the current file, write, check the size), then the settings, with one restart. Nothing on the device is deleted. The restore pages show the file list before you confirm and a new step "Write the files" with the state of every file; the finished job states the number of flash writes (every upload is one on the device). A file is overwritten only when the backup taken just before holds its current content (so the restore can be undone); otherwise it is skipped and said so. A failed upload puts the old file back; a restore over MQTT, a device without a file system or firmware older than 14.6.0 restores the settings only and says so on the confirmation page. On a fresh replacement board, files in folders it does not have are skipped with the reason. The restore confirmation and progress pages now use the full content width in two card stacks. Verification compares the files with the backup. No database migration
- Groundwork for backing up ESP32 files (part of #324): the device client can list, download and upload files of the flash file system (`UfsList`, `GET /ufsd`, `POST /ufsu`), and the simulator models that file system from live captures.
- The "Devices without a backup" tile on Settings, Backups now opens the device list narrowed to exactly those devices. The list has a new "No backup" chip (`?chip=nobackup`) with the tile's count, so the two always agree. On a phone the active filter chip is scrolled into view in its row, so a filtered list never looks unfiltered (#381, thanks @Noschvie)

### Changed

- Small buttons (`.btn-sm`) and the small control height are one size now: `.btn-sm`, link buttons and the icon-sized small button use the `--ctl-sm` token (32 px on desktop, was 28 px for pagers and toolbars and a separate 32 px for `.btn-sm`), so they can no longer drift apart. On phones all of them are 40 px, the touch size (#329)

### Fixed

- **Restore over HTTP did not work before this release** and works now. Up to 0.25.0 a restore or replace over HTTP asked the device to fetch the backup itself with `WebGetConfig`, a command that no official Tasmota build contains: the job failed at the upload step ("WebGetConfig was not accepted: tasmota: unknown command") and the device stayed unchanged. Only the restore over MQTT worked. TasmoFleet now uses the device's own "Restore configuration" upload (`GET /rs`, then the backup as a multipart `POST /u2`), checked against the Tasmota 16.0.0 source and live on an ESP32. A restore therefore no longer needs the firmware listener or `FIRMWARE_BASE_URL`, and a device that cannot reach the firmware server is restored over HTTP too. A device whose restore page is missing (the minimal firmware) is refused before anything is sent (#430)
- First-run setup works over plain HTTP again (#429): submitting the account form on `http://<ip>:8080/setup/account` in Chrome failed with 403 "cross-origin request rejected". The setup pages sent `Referrer-Policy: no-referrer`, so the browser sent `Origin: null` and, without `Sec-Fetch-Site` on a non-secure origin, the CSRF check rightly refused it. They now send `Referrer-Policy: origin`: the browser sends the real origin, and the setup token in the URL still appears in no Referer header at all (only `scheme://host` is sent). Security note: the CSRF check is unchanged; `Origin: null` and foreign origins are still rejected
- The Unraid Community Applications page no longer shows two broken screenshots: `docs/media/transaction.png` and `docs/media/device-dark.png`, removed by the 0.25.0 media refresh but still linked by the 0.24.0 template the CA feed carries, are back. From the next release on the template links tag-pinned screenshot URLs, and CLAUDE.md now forbids deleting media a published template revision links (#423)
- The status bar no longer reads a partly failed scheduled backup run as "Backup failed". A run that backed up some devices says "Backup · 19 of 27 backed up · 8 failed" in the warning colour, red "Backup failed" is kept for a run that backed up no device, and an all-good run shows "Backup · 27 of 27 backed up" in the normal colour. The phone sheet uses the same counts (#406)
- Sorting by a column ascending no longer looks descending: the sort arrow in table headers was drawn the wrong way round (an ascending column showed the down arrow), and the audit log's Action column sorted by the stored key instead of the label it shows, so the order could look scrambled. The arrow now points up for ascending and down for descending, and Action sorts by the shown label (#407)

### Removed

- The firmware listener no longer serves `/restore/<token>`, and the restore no longer records "reaches the firmware server" when a device fetched its backup: the device-pull restore (`WebGetConfig` with a one-time token) is gone (#430)
- The `details.m-fold` stylesheet rules and the e2e helper `openFolds`: no page has used the phone-only fold since the design v2 port (#329)
- `GET /login/local` no longer redirects to `/login`; it is not a route any more (the sign-in form still posts there). Sign in at `/login` (#329)
- The read-only "rules come from POLICY_RULES" mode of the policy pages: the rules service has always been present, so the mode could never be reached. A `TASMOFLEET_POLICY_RULES` value is still imported once as the first managed version, as before (#329)
- `docs/security/admin-listener.md`, the record of the admin listener removed on 2026-10-19 (#329)

## 0.25.0 "Cape Point" (2026-10-31)

### Upgrade notes

- Database migration 0041 adds two tables for the stability history (restarts and hourly Wi-Fi samples). Nothing to change in the template.

### Added

- Stability per device: a new "Stability" card on the device Overview (between Relays and Identity) says Stable, Boot loop or Weak Wi-Fi. It shows the last restart in plain words (Tasmota's RestartReason, ESP8266 and ESP32 texts mapped by keyword, an unknown text shown as it came), restarts in 1 h, 24 h and 7 days counted from BootCount (so restarts TasmoFleet did not see are included), the Wi-Fi signal with a 24 h sparkline, reconnects since boot (LinkCount, Downtime) and the last five restarts. A boot loop is 3 or more restarts in 1 h or 6 in 24 h; weak Wi-Fi is an average signal below -75 dBm or 10 or more reconnects since boot. The device list shows a "Boot loop" / "Weak Wi-Fi" badge next to Online, and the dashboard's "Needs attention" lists both. Restarts come from the device's own tele/INFO3 over MQTT, or, on a device TasmoFleet reaches over HTTP, from an uptime that dropped between two polls followed by one `Status 1` (never Status 0). TasmoFleet keeps the newest 50 restarts per device and Wi-Fi samples for 7 days; restarts that TasmoFleet causes itself (an update or restore, the Restart button, a bulk or console restart) do not count towards a boot loop. Database migration 0041 adds the two tables (#325)
- The firmware cache now prunes itself. A new setting, Settings, Firmware & updates, "Releases kept" (`FIRMWARE_KEEP_RELEASES`, default 3, `0` = never delete, applies at once), keeps the files of the newest cached releases. After every successful index refresh and in the daily clean-up older releases are deleted, except files a queued or running update needs (a release with one such file stays whole) and uploaded firmware. Every run that deletes something is in the audit log as "Prune firmware cache" with the number of files and the bytes freed (#252)
- Notifications by webhook or e-mail (#249): Settings has a new "Notifications" tab. Pick the events (an update transaction finished, with "any result" or "failed or partial only"; a scheduled device backup run with failures; a failed database snapshot), then a webhook (generic JSON, or the same JSON for a Home Assistant webhook trigger; optional secret header) and/or SMTP e-mail (STARTTLS, TLS or none). "Send test" per channel tests the form without saving, a status line shows the last delivery or test. The header value and the SMTP password are write-only and stored encrypted like the other secrets and only go to the address they were entered for (changing any part of the webhook address, or the mail server, port, security or user asks for them again; "Send test" leaves a stored secret out when the target in the form differs). The last delivery and test are kept in memory only: they are empty after a restart. The new settings are `NOTIFY_*` keys (see `docs/configuration.md`); like all settings they belong on the page, not in the environment

### Changed

- On a short page the strip right of the top bar and the status bar (the scrollbar's reserved room) is the bars' colour instead of the page colour, so the bars no longer look as if they end about 15 px before the window edge. The status bar group also has a divider before its first and after its last item, aligned to the content column (#395)
- Card grids no longer line cards up in rows: in every grid the cards stack directly under each other per column, so a short card next to a tall one leaves no empty gap below it. The System Settings tabs (Notifications included), About, the Dashboard, the device Overview and the device Settings tab share one column-stack component; the reading order on a phone is unchanged. The rule is in the design system (`docs/spec/design-system.md`, "Card stacks") (#391)
- Fresh installs and upgrades start pruning at once: with more than three cached releases the older ones are deleted at the first clean-up after the update. Set "Releases kept" to 0 to keep everything as before (#252)
- Refreshed screenshots in the README and the Community Apps entry: the dashboard, the device list, the device Settings tab and the policy rule editor with catalogue suggestions, from the simulator (#397)
- A firmware command typed in the console or sent as a bulk command (`Upgrade 1`, `OtaUrl`) now holds the device for TasmoFleet updates until it has restarted (LWT offline then online, or an uptime that shows a new boot) or 10 minutes have passed: the update preview marks the device as refused and says that the typed update is probably still running, and a submit or retry for it is refused. Before, the command's job ended as soon as the device answered, so an update started in the following minute of flashing could overlap it. The hold is kept in memory only; a TasmoFleet restart forgets it (#347)

### Fixed

- System, Settings no longer answers 500 when `<data>/snapshots` is a file instead of a folder (#399): the page renders and the "TasmoFleet database" card says the snapshot folder is not a directory; scheduled snapshots fail with that reason until it is fixed
- Settings, Backups, "Download snapshot": after the password or identity-provider confirmation the page comes back with "Include secret.key" still ticked and the Download button focused, so one key press finishes the download. Before, the box was unticked again and the person had to tick and click a second time (#387)

## 0.24.0 "Hook Head" (2026-10-31)

### Upgrade notes

- Database migration 0040 adds a nullable column to `principals` (the chosen display name). Nothing to change in the template.

### Added

- Display name for SSO and proxy-header accounts: single sign-on now shows the identity provider's full name (the `name` claim, configurable as `OIDC_NAME_CLAIM`; for a proxy the existing name header) instead of the user name, at every sign-in. On System → Account every user can override it with a name of their own, shown in the header menu, the avatar, the Users page and as the label of the audit user. The override is kept at the next sign-in, and clearing it brings back the provider's name, then the user name. The identity does not change: audit rows keep naming the stable subject, a name equal to another person's or imitating a system actor or a local account gets the subject suffix, and zero-width, bidirectional and other invisible characters are refused in names. Database migration 0040 adds one nullable column (#283)
- TasmoFleet backs up itself: Settings, Backups, "TasmoFleet database" downloads a consistent snapshot of the database (SQLite `VACUUM INTO`, made while it runs; admins only, after a password confirmation or a sign-in at the identity provider, a proxy-header sign-in ticks a checkbox; every download is audited). Optionally the download is a `.tar` with `secret.key`, which the encrypted values in the file need. A new "Snapshot schedule" card keeps scheduled snapshots in `/data/snapshots` (`SNAPSHOT_INTERVAL`, default off, at least 1h; `SNAPSHOT_KEEP`, default 7) with Download and Delete per file and the last result, including why a run failed. Restoring stays "stop, replace the file, start" (README, "Backing up TasmoFleet") (#301)

### Changed

- The Backups tab's "Schedule & retention" card is now called "Device backup schedule", next to the new snapshot schedule (#301)
- Device settings tab: the fields sit in grouped cards (Names, Options, Network & telemetry, MQTT, Power & flash, Time) in three independent columns from about 1200 px, two balanced columns below and one on a phone; each card has a one-line note, the Save bar spans the full width and stays in view. SetOption0 moved from Options to Power & flash, next to the other flash-write settings (#367)
- Add devices → Network scan starts with the ranges of your device networks already in the field, ready to scan. A range a scan refuses (larger than /22) is not prefilled; a note names it and the limit. The field is wider so two ranges fit (#270)

### Fixed

- The Columns menu now reliably reopens after you pin a column, and stays open when a device event refreshes the list at the same moment. The page that was about to reload could take the reopen note itself, and a refresh right after the menu opened could drop its open state (#273)

### Security

- Single sign-on and proxy-header identities whose subject starts with `local:` are refused at sign-in (403 with a clear message, audit entry `denied: reserved subject`). That prefix is the subject of local accounts, and the audit log, the Users page and the user directory tell local accounts by it, so such an identity could appear as the local admin and share its audit rows. Roles were never affected (#380)

## 0.23.1 "Cape Hatteras" (2026-10-31)

### Added

- Container image for linux/arm64 (Raspberry Pi 4/5) next to linux/amd64: every tag is now a multi-arch image. The arm64 image carries the backup decoder as well (#354, thanks @t4nki)
- Backup decoder in the arm64 image: decode-config is an unofficial aarch64 build of exactly upstream v16.0.0 plus the merged workflow change tasmota/decode-config#127 (LGPL-3.0, built in [nofuturekid/tasmota-decode-config](https://github.com/nofuturekid/tasmota-decode-config/releases/tag/v16.0.0-arm64)), so System → About shows it as available and backups get the decoded JSON view and the comparison on arm64 too. The Dockerfile pins its SHA-256 and goes back to upstream's asset once upstream releases aarch64. The image smoke check decodes a backup under QEMU (#211)

### Changed

- Examples, placeholders and help texts use common home-network addresses (devices 192.168.1.0/24, container 192.168.1.10, proxy 192.168.1.2) instead of homelab-shaped ones, and the Unraid template in `deploy/unraid/` no longer prefills the container IP or the trusted proxies (#368)

### Fixed

- Device settings, Options: the help line of SetOption19 (and SetOption4) no longer repeats the description in the label; each fact is shown once (#363).
- Settings: the yellow "unsaved" dots (on the tab and in the save bar) no longer move their neighbours when they appear or disappear; their space is reserved, so tabs, text and buttons stay where they are (#362).

### Security

- Policy rules can no longer name commands that act when sent without a value (`RC522Reset`, `ClientReset`, `SSPMReset`, `TRVReset`, `WieAllReset`, `DisplayClear`, `I2CScan`, `Scd40Strt` and others: names ending in Reset, Clear, Erase, Restart, Scan, Start, Stop, Init, Test, Save and the like, plus a verified list). Reading such a rule used to reset a peripheral on every policy check. Stored rules that name one are left out and shown as invalid (#358).

## 0.23.0 "Cape Hatteras" (2026-10-31)

### Upgrade notes

- Database migration 0039 adds a nullable column to `devices` (the remembered ESP32-S2 build). Nothing to change in the template.

### Added

- Status bar fixed to the bottom of every page: browser live state, MQTT broker (host and port, since when it is down), running jobs with progress and a link (two named, then "+N more"), the last scheduled backup run (time, OK or how many devices failed) and the version. On a phone it is one collapsed line that opens into a sheet. It refreshes from the existing event stream plus a new `broker` event; nothing polls, and no credentials or error texts are shown. The last backup run is kept in memory, so it is empty after a restart until the next scheduled run ends (#307)
- Console and bulk "Send command": Arrow Up and Arrow Down walk through the last 50 commands of this browser (newest first, duplicates collapsed, shared by every device's console), Escape brings back what you had typed, and "Clear history" empties it. Commands with a credential and commands the policy refused are never kept (#321).
- Policy rule editor: the command field learns from the Tasmota command catalogue (#268) instead of a hand-written list. Suggestions come from the Tasmota versions present in the fleet (one catalogue is pinned per version: 12.5.0, 13.4.0, 14.4.1, 15.6.0, 16.0.0), indexed commands such as `SetOption<n>` offer their index range as a number box, the value field follows the command's kind (number with the range the firmware checks, decimals where it answers one, on/off, text), and a short description with a link to the Tasmota docs is shown (only links to anchors that exist, checked against a pinned list). A check warns when a command does not exist in some Tasmota versions of the fleet, when a build lacks the feature it needs or when an index is out of range, and the devices card says why a device is "Not judged"; saving is refused only for a command that exists in no Tasmota version present in the fleet (#269)
- Update preview: the ESP32-S2 build (s2 or s2cdc) you chose for a device is remembered and preselected next time, shown as "Build s2cdc, remembered from your last update" with Change (ask again) and Forget (clear), and the firmware safety check still verifies the build (#186)

### Changed

- System → About: the page uses the full content width; the version card is a band with only "What's new" (the Styleguide button is gone, it has its own menu entry), the components are a 2×2 grid, and the effective configuration is always visible in two tables side by side with its values in monospace (#351)
- Settings → Advanced: "Set by the container" and "Reset all settings" take the full width; the container settings are no longer behind a disclosure but sit always visible in two key/value tables side by side (one table on a phone) (#350)
- Top bar: the version and the "Live" indicator moved into the new status bar at the bottom (the phone header loses its Live text too); the phone drawer keeps its version link (#307)
- Console and bulk command: `Upgrade` and `OtaUrl` with an argument are refused while a TasmoFleet update job (queued or running) holds the device, with a clear message; the bulk preview names each refused device and the rest still goes (#240)
- Policy rule form: "Applies to" is an always-open, full-width section after "When a device deviates": a summary line, chip families as toggle pills, tags as chips with an input and the tags in use with their device count, picked devices as chips above a search (name, IP, tag) over a fixed-height list, and Exceptions with the same names. Nothing on the page shifts while the scope is edited. The four tiles and the line under the title now follow the draft like the Devices card (#235)
- Policy rule page: the tile "Applies to" and the line under the title count the exceptions listed in the rule (what the form shows), no longer only the devices an exception actually removed (#235)

### Fixed

- Stylesheet: a missing closing brace after the policy "Deviating devices" mobile rules made every rule after it (policy History tab spacing and indented folds, Identity card headings) apply only on narrow screens; the brace is back, and a unit test now fails when braces do not balance (#346)
- Device page: the info text of the Status 2 field "CR" is below the 160-character tooltip limit (#346)

## 0.22.1 "Bell Rock" (2026-10-31)

### Upgrade notes

- No database migration, nothing to change in the template.

### Breaking

- Settings: the tab "Discovery scan" is now "Discovery" (`?tab=discovery`); the old `?tab=scan` opens the first tab, no redirect (#335)

### Changed

- Settings, Discovery tab: the "MQTT discovery" card moved here from the MQTT tab and sits next to "Network scan", which links to the device networks it is limited to. The MQTT tab keeps Broker and Topics (#335)
- Settings, MQTT: "Broker changed: keep the stored password for the new broker" sits under the Host/Port row and shows only while host or port differ from the stored value (always visible without script). Saving works as before (#333)
- Settings: fields that depend on a switch are ordinary fields of their card, no indented block with a rule; they are still dimmed while the switch is off (#334)
- Settings, Backups: the Interval is empty (placeholder 24h) while scheduled backups are off instead of showing "0s"; switching on proposes 24h; off still stores 0 (#336)

### Fixed

- Settings page brought back in line with the approved mockup (#338): Sign-in mode is a full-width card with the two choices side by side and the PUBLIC_URL note below (its Restart / confirm badges sit in its header, no repeated label or lone reset line), Identity provider spans two columns and Roles and claims the third; Firmware source spans two columns and two rows with Cross-check and Updates (OTA) stacked beside it; the card of deleted devices' backups is always shown (with "No backups of deleted devices."); "Set by the container" is a card with a disclosure on Advanced and the save bar sits below it; the TLS switch has its label; the MQTT discovery status is a flat strip with Open Discovered below the switch
- Settings: "Reset to default" shows only when the value differs from the default; the "Restart" and "Asks you to confirm" badges stay once in each card header as in the approved mockup (#337, #338)
- Settings: switching "Scheduled backups" on and off again leaves the tab without unsaved changes (the Interval takes back the proposed 24h; saving with the switch off is 0 whatever the field holds) (#337)
- Settings, Backups: the Storage card was missing when the page was opened on another tab, because the storage facts were loaded only for `?tab=backups`; they are now always loaded. The info icon of "Never prune younger than" stays next to its label (#336)

## 0.22.0 "Bell Rock" (2026-10-31)

### Upgrade notes

- Database migration 0038 adds one column for the raw Status 2 fields. Devices show them after the next identity refresh or probe.

### Breaking

- Settings: the tab addresses changed (`?tab=network`, `mqtt`, `scan`, `backups`, `firmware`, `signin`, `advanced`, `general`); the old `discovery`, `devices`, `fwsource` and `metrics` open the first tab, no redirects (#275)

### Added

- Device page, Identity card: a block with exactly the `StatusFWR` fields of Status 2 under Tasmota's names and with the values as the device sent them (`Version`, `BuildDateTime`, `Core`, `SDK`, `CpuFrequency`, `Hardware`, `CR`), each with a short explanation behind an info icon. What TasmoFleet works out itself (variant, language, self-compiled, flash size) is shown below it as "TasmoFleet's reading". The former "Hardware", "Build" and "Firmware" rows are replaced by these two blocks (#289, thanks @Noschvie)
- The Identity card warns when the settings text area is nearly full ("Settings text area almost full (650/699): longer values such as OtaUrl may not be saved"), and the Make compliant preview warns when the text values of a plan would not fit any more. The threshold is the system setting `CR_WARN_PERCENT` (50 to 100, default 90) (#289, thanks @Noschvie)
- The device header shows the hostname the device reported (#290, thanks @Noschvie)

### Changed

- Backups tab: each backup line shows the stored file name (as on disk, to check the backup output in the file system), and the Download button's hover help names it (#290, thanks @Noschvie)
- The start log names the served TLS certificate (SHA-256 fingerprint and expiry), as the emergency runbook promises; the unused `internal/bulk` package is removed (#250)
- Settings page reworked (#275): cards in a grid of up to three columns instead of one narrow card, eight tabs instead of ten (Metrics joins General, Devices joins Network & devices, Updates (OTA) joins Firmware & updates, MQTT discovery sits on the MQTT tab, the network scan is its own tab "Discovery scan"), one line of help per setting with the longer text behind an info button (click, Escape, works on touch), switches for every on/off setting, settings that depend on a switch are dimmed while it is off, "Reset to default" and the Restart / Environment badges sit in the field's label row, the firmware sources are checkboxes, the backup schedule has an on/off switch (off stores 0 = manual only), the danger zone and the container list sit below the form, and one sticky save bar lists the tabs with unsaved changes (edits survive a tab change; leaving with unsaved changes asks first). On a phone a section picker replaces the tab strip. **breaking:** the tab addresses changed (`?tab=network`, `mqtt`, `scan`, `backups`, `firmware`, `signin`, `advanced`, `general`; the old `discovery`, `devices`, `fwsource` and `metrics` open the first tab, no redirects)
- CI: a release tag now runs a shorter pipeline (the fast checks, the `@core` e2e tests, and race tests of the safety packages); the full e2e, race and mutation runs stay in the nightly build and no longer hold up a release.
- Overview: a discovered device that is offline no longer appears under "Needs attention"; it is listed only on the Discovered page, which now shows how long it has been offline (when known) next to its hostname, and the "New devices found" tile says how many of them are offline (#294, thanks @Noschvie).

### Fixed

- Device page: the Settings tab opens at once with a loading state and reads the device into it, instead of showing nothing until the device had answered; a failed read keeps its reason text. The Activity table is no longer redrawn on every live refresh when nothing in it changed, which made it flicker. The Console and Backups tabs read only local data and already opened at once (#308)
- What's new: releases with a name in their heading (0.21.0 "Tower of Hercules" and later) were missing from the page; they are listed again, with their name
- "Test discovery" on the Sign-in tab answered 400 because the form also carries the broker fields; it now accepts the whole form like the MQTT test (#275)

## 0.21.0 "Tower of Hercules" (2026-10-30)

### Upgrade notes

- No database migration, nothing to change in the template.
- Older patch images of 0.11 to 0.19 are removed from ghcr.io and Docker Hub; pin to the newest patch of a minor or to `latest`.

### Added

- Release names: every minor release is named after a lighthouse (list in `docs/release-names.md`); the CHANGELOG heading may carry the name and the GitHub release title becomes `TasmoFleet X.Y.Z "Name"`
- The registry cleanup keeps only the newest patch of each older minor version on ghcr and Docker Hub (`latest`, `edge` and every patch of the newest minor stay); the older patch images of 0.11 to 0.19 are removed, so pin to the newest patch of a minor or to `latest` (#300)
- Config restore over MQTT (FileUpload Type 2) for devices on our broker, when HTTP fails or the device cannot reach the firmware listener: the safety backup, the identity check, the upload and the verification use the same path, the restart is proven by the boot count, and the restore page names the path and records it on the job. A restore over MQTT whose backup changes the device's topic, broker, user or password (or cannot be compared) needs an extra acceptance, because TasmoFleet could lose the device. `FIRMWARE_BASE_URL` is needed only for the HTTP path and Replace device (#258)

### Breaking

- Restore no longer needs `FIRMWARE_BASE_URL` for the MQTT path: the service starts without it and offers the HTTP restore (WebGetConfig) only with it; it is no longer switched off together with the firmware listener (#258)

## 0.20.0 (2026-10-30)

### Upgrade notes

- Database migrations 0035, 0036 and 0037 run automatically; a `.pre-N` copy of the database is written before each (the newest three are kept).
- Devices that TasmoFleet reaches over MQTT only need their MQTT password set per device (device edit form) for backups over MQTT.
- After the upgrade, the background read of every device's group topic (one device per two seconds) may hold MQTT writes for a few minutes.

### Breaking

- Make compliant does not change Topic, FullTopic, MqttHost and the like on a device TasmoFleet reaches over MQTT only; the job reports them as skipped (use the console, which asks to confirm). Bulk commands that could cut such a device off are refused in the preview (Part of #256)
- Console and bulk commands refuse `FileDownload`, `FileUpload` and `Upload` for every role (their payload carries the device's MQTT password). `cmdpolicy.Prepare` takes `PrepareOpts`
- Audit details of console commands, settings writes and Make compliant gain `"via"` (Part of #256)
- Over MQTT the console refuses commands that run other commands (`Json`, `Publish`, `Publish2`, `Rule` with a rule text, `RuleTimer`, `WebSend`, `WebQuery`, `Br`, `Script`): they could send `Status 0`. Over HTTP they work as before. A device reached over MQTT only asks for a confirmation before a change of Topic, FullTopic, GroupTopic, MqttHost, MqttPort, MqttUser, MqttPassword, MqttClient or `SetOption3 0`
- An update of a device whose language build was never read from its web page (Tasmota shows it only there) is refused until a language is chosen; `fwselect.Select` returns `ErrLanguageUnknown` unless the choice names one ("EN" is allowed), and so does Guard. It applies only where a language build exists (not to ESP32-C3/S3/..., solo1 or the non-plain variants with an official image). Devices whose language an HTTP probe read are unaffected, including those stored before this release (migration 0037); only devices known from MQTT alone need the choice (Part of #259)

### Added

- Devices TasmoFleet cannot reach over HTTP are managed over MQTT when they use our broker: console, Send command, settings reads and writes, policy reads and Make compliant. HTTP stays first; MQTT takes over when HTTP is known to fail, or inside one call only when the request provably never left (connection refused, outside DEVICE_NETWORKS, SetOption128, 401). A timeout or a dropped connection is never followed by a second send on the other transport. The audit details of these writes say `via` http or mqtt. A background read of every device's GroupTopic (`Status 1`, one per two seconds) and the MQTT identity refresh keep the group-topic check of MQTT writes satisfied (Part of #256)
- Firmware updates over MQTT (OtaUrl + Upgrade): a device TasmoFleet cannot reach over HTTP downloads the image from TasmoFleet's firmware server; staged ESP8266 updates included. The path is chosen once in the preview (the row says "Over MQTT" and why, or why there is no path), stored with the job and pins every call of it. The language build, which Tasmota shows only on its web page, is asked for in the preview for devices that cannot be read over HTTP. A job over MQTT keeps the identity stamp and the language fields; the device is backed up over MQTT first when a backup path exists; without one the preview refuses with the reason, or "Back up each device" can be switched off (Part of #259, #292)
- Config backups over MQTT (`FileDownload`) for devices on our broker whose HTTP does not answer, also in scheduled and bulk backups; the device's MQTT password is stored per device on the edit form (not set, the same as TasmoFleet's broker password, or its own; write-only, an empty field keeps it, changing it or ticking Retry clears a "device refused it" mark). The bytes equal `/dl`, size and MD5 are checked, a wrong password (`Error 1`) is remembered and blocks further MQTT transfers until it is changed, and a backup that MQTT cannot carry says why (#257) (#45, thanks @Noschvie)
- Device list: optional columns OTA URL and Group topic (hidden until chosen in Columns, sortable, long values cut off with the whole value on hover), each with the time it was read. The group topic comes from the same read-only `Status 1` as the OTA URL and from the boot announcement `tele/<topic>/INFO1`, so no new device read. Values read before this release show no time until the next probe. Migration 0035 (#239)
- The device page shows how TasmoFleet reaches the device (HTTP, MQTT, device MQTT password, firmware server, experimental upload over MQTT) and why an action is unavailable; disabled Back up, Restore, Update and the Settings and Console tabs carry the same sentence, and the device list marks devices managed over MQTT (#79)
- `fwselect.MQTTUploadFits`: a fixed rule, no try-and-see, for whether an image fits a firmware upload over MQTT (FileUpload Type 1), from Status 4 Free. A known safeboot layout (one app partition) is refused. Nothing uses it yet (Part of #262)
- Internal tooling: Tasmota command catalogue (`internal/tasmotacmd`), generated from the pinned Tasmota v16.0.0 source by `make catalogue`: which RESULT key answers which command, with commands whose key cannot be derived statically listed as loose (#268)

### Changed

- A device that cannot reach the firmware server (`Failed HTTP error: connection failed` on its UPGRADE report) fails the update at once with that reason instead of retrying with a second `Upgrade 1`, and is remembered as not reaching it (Part of #259)
- Repository: removed the v1 design-system bundle (`design/ds-bundle`), its build scripts and the Claude Design sync notes; the app never used them. The v2 prototype and the fixture tools stay
- Images: each push to main deletes the previous `edge` on ghcr.io and Docker Hub, so no untagged images pile up (releases are never deleted)
- README: no longer lists notifications by webhook or e-mail; they were never built (#249)
- Policy: Save rule ends the editor too: the overview names the saved rule and marks its row
- Policy overview: shorter compliance bar, so rule names and scopes do not wrap
- Images are built without provenance attestation: one manifest per build, so a push of `edge` no longer leaves three untagged entries behind on Docker Hub
- Docs: checked against the code. User docs: the metrics setting name, the scan range limit, the operator role description, the build-from-source command, the Authentik refresh-token note, a certificate-fingerprint claim the server does not fulfil. Security notes: renamed test references, the legacy policy-rules variable, the address-change confirmation. Design system and fixtures: folds, breakpoints, simulator timeline, safeboot push. Spec and CLAUDE.md: route list, backup retention, settings that apply live, first-run text, and features that were planned but never built (notifications, development channel, firmware cache pruning)

### Fixed

- The toast after "Back up now" in the device list showed umlauts and other non-ASCII characters garbled (the header was sent as raw UTF-8, which browsers read as Latin-1) (#288, thanks @Noschvie)
- Device list: switching a relay of an HTTP-only device could flip back to its old state when a health poll that read the device just before the toggle finished just after it, and likewise for a state reported over MQTT; the newer state now wins over that poll (#206)
- CI: module downloads fall back to a direct fetch when proxy.golang.org fails, which once failed a full mutation shard (#225); the flaky e2e check of #237 is fixed in the test, and the one of #218 waits for the rows to have a box before it measures (a mitigation, the cause is not proven)
- Policy: Cancel in the rule editor goes back to the policy overview (it reloaded the rule page, or opened the template picker for a new rule)
- Policy: Duplicate opens an unsaved copy; nothing is stored until Save rule

### Security

- The device MQTT password is stored encrypted like the web password, never rendered, logged or audited, and is sent only to that device's topic (#257)
- MQTT command channel: closing it while a command waits for its answer now reports an unknown outcome (the command was published), not "nothing was sent"; a closed channel never publishes
- Command policy: the confirmation for Status 0 (and Reset and other guarded commands) could be bypassed by a Backlog part spelled with a leading `Backlog` (`Backlog BacklogStatus 0`), which Tasmota strips before running it; every part is now judged after the same stripping

## 0.19.2 (2026-10-30)

### Security

- golang.org/x/net 0.62.0 (GO-2026-6860, GO-2026-6866 in the HTML parser; govulncheck finds no call path from TasmoFleet, reported by Docker Scout)

## 0.19.1 (2026-10-30)

### Changed

- Backups: the manual backup cooldown is 1 minute and ends when the last backup of a device is deleted (#208, thanks @Noschvie)

## 0.19.0 (2026-10-29)

### Upgrade notes

- **No database migration, no change to ports, variables or the Unraid template.**
- Policy rules get a stable id on the first save. After that, 0.18 can no longer read the saved
  policy rules: to downgrade, restore the database copy taken before the upgrade.
- Old policy links (`/policy?edit=N`, `?new=1`, `?v=ID`) open the overview; each rule has its own
  page now (`/policy/rules/{id}`).
- The image is also on Docker Hub as `nofuturekid/tasmofleet` (same tags and digest as ghcr.io).

### Added

- Policy: Deviating devices tab (`/policy/deviations`) with the deviations grouped by device, per-row Make compliant (admins tick the rows; Required rows start ticked) and Back up for devices that cannot be judged yet (#197)
- Advisory deviations can be selected by hand for Make compliant (never preselected), on the Deviating devices tab, in the overview dialog and in the device tile's preview (#197)
- Images are also published to Docker Hub (`nofuturekid/tasmofleet`) under the same tags as on ghcr.io (#165)
- Policy rules have a page of their own, `/policy/rules/{id}`: four tiles (applies to, match, deviate, not judged), the editor, and the devices the rule judges with the value each has and where it came from (live or backup); the table updates as you edit without reading any device. Operators see the same page read-only (#197)
- New rule page (`/policy/rules/new`): start from a template, from Any command (refused commands show the reason) or with Copy from a device (a fresh live read of that one command; backup value when the device does not answer, with the source shown). Each opens an unsaved draft; nothing is stored before Save rule (#197)
- Policy rule templates for NTP server, Latitude, Longitude, OTA URL (ESP8266 and ESP32), Retain power state, Status LED and Dynamic sleep, next to the existing ones; each was checked against the Tasmota 16 source (reply format, accepted values, restart behaviour), see `docs/research/tasmota-policy-templates.md` (#197)

### Changed

- The policy page is reworked: five tiles (rules, compliant devices, deviating, not judged, live check), a rule table with a compliance bar per rule, a banner for devices that break a Required rule, and an own page per rule. Rules are reordered by dragging the handle or with Move up and Move down; a disabled rule is dimmed and not checked (#197)
- The bundled decode-config is the upstream Ubuntu 24.04 build (newer Python runtime); the runtime image already had the required glibc
- Policy history is its own tab, `/policy/history`: versions grouped by day, quick saves of one person within 2 minutes folded into one entry (expandable), each entry says what changed, and a rule page lists only the versions that touched it. Reverting lands on the tab (#197)
- Policy rules have a stable id that survives edits, reordering and export/import; rules saved before this version get `r1`, `r2`, ... by position on the first save (#197)

### Fixed

- Saving or deleting a policy rule no longer overwrites a change someone else saved in the meantime (#222)
- One stored policy rule that no longer passes validation (a value from an older, laxer import) no longer switches every rule off: it is flagged on the Policy page ("invalid: …") and left out of the counts, and the other rules keep working (#197)
- Backups: when "Back up now" is refused by the 5-minute cooldown, the message says when the last backup was taken ("Last backup 4 min 40 s ago; a new one is possible in 20 s"), also after that backup was deleted (#208, thanks @Noschvie)
- Downloaded backups keep umlauts and other letters of the device name (`Küche-....dmp`): the header carries an ASCII fallback and the RFC 5987 `filename*`, and a hostile name cannot inject headers (#208, thanks @Noschvie)
- The Download and Delete buttons of a backup row have their borders again, like the other buttons (#208, thanks @Noschvie)
- Backup files left in old numeric folders that no backup entry references are now reported at start and listed under Settings → Backups instead of being silently ignored (#205, thanks @Noschvie)
- Latitude and Longitude rules could never match: a device stores them as float32 and reads back `40.119999` for `40.12`. Readings and the rule's expected value are now compared at four decimals (11 m), whatever the admin typed (`52.52`, `52.520008`); a value that is not a number in range is refused (#197)
- The simulator accepted `LedState 8`, which Tasmota refuses (#197)
- The backup layout migration also moves the kept backups of deleted devices; backups whose files were deleted by hand are shown as missing and can be removed (#205, thanks @Noschvie)
- Make compliant now knows which SetOptions restart the device (3, 15, 37, 55 when set to 0, 68, 69, 75, 85, 88, 97, 102 to 104, 106, 107, 115 when set to 0, 132, 151 to 153): they run last and the restart is not reported as an error (#196)

### Breaking

- Templates no longer save a rule at once: a template opens a draft on the New rule page. `POST /policy/rules/template` is removed (#197)
- `/policy?edit=N`, `/policy?new=1` and `/policy?v=ID` no longer open the editor or a diff; the overview is shown and the parameter is ignored. The rule editor is the rule page, `/policy/rules/{id}` (#197)
- The rule forms name a rule by `id` instead of the list position `idx` (duplicate, enable, disable, move, delete and the delete confirmation `/policy/rules/delete?id=`); `idx` is refused (#197)
- The policy rules export (and `POLICY_RULES` format) gains an optional `id` per rule; exports now include it, and an import with a duplicate or malformed id is refused (#197)

## 0.18.0 (2026-10-29)

### Upgrade notes

- **Backups move to a new layout on the first start, automatically.** Files go from
  `backups/<device-id>/` to `backups/<hostname>/<stamp>_<hostname>.*`; each file is moved only after
  its SHA-256 matches the index, nothing is deleted, and a downgrade to 0.17 still reads them. Only
  scripts that read the data directory directly must follow the new names. See
  [Upgrading to 0.18](docs/upgrading.md#upgrading-to-018-backup-file-layout).
- Migrations 0032 to 0034 run automatically. No change to ports, variables or the Unraid template.

### Added

- Add devices, Discovered: filter the list by state (All, Online, Offline; Offline is the device's MQTT last will) and sort it by clicking the column headers (#130, thanks @Noschvie)
- **Update an ESP32-S2 by choosing its build** (#88). The two S2 builds (`s2` and `s2cdc`) cannot be
  told apart from the device, so an S2 was always refused. The update preview now lists it as
  "Choose the build" with one line on what each build is for; nothing is preselected, and without a
  choice the refusal stays. The choice is per update and kept on the job (visible in the update
  and transaction views, copied by a retry, kept across a restart). A build that does not belong to
  the chip, or contradicts a known chip revision, is refused. Not tested on a real ESP32-S2 yet.
  Migration 0033 adds the job column.
- Policy rules can check any Tasmota command that answers a plain query (`Sleep`, `LedState`,
  ...), not only the settings in the list. The rule editor has a free command field with the
  known settings as suggestions. `Status` in any spelling, secrets, commands that act when sent
  bare and commands that need a confirmation in the console are refused, with the reason.
  Make compliant sets such a rule like any other, admin only (#36).
- **Push upload into safeboot** (#30). An ESP32 with the safeboot layout (one app partition, such as
  the QuinLED boards) cannot take a full image while its firmware runs, so "push where possible"
  used to download there. It now does what the web UI does: restart the device into safeboot once,
  upload the image there, wait for the new version. Every step is guarded (Guard before the restart
  and again right before the upload), the restart is never sent twice, a lost reply is probed, never
  answered with a second upload, and a job that ends with the device in safeboot is sent back once
  (probe first, one request, at most one recovery); if that fails, the job says where the device is
  and what to do by hand. Tested on a real ESP32 (16.0.0 reinstall, and cancel with switch back).
  Migration 0034 adds two job columns.

### Changed

- The bundled decode-config is the upstream Ubuntu 24.04 build (newer Python runtime); the runtime image already had the required glibc
- **Backups are named after the device (#129, thanks @Noschvie), breaking for scripts that read the data directory.**
  Files now live in `backups/<hostname>/` and are called `<stamp>_<hostname>.dmp`
  (`.snapshot.json`, `.decoded.json`) instead of `backups/<device-id>/<stamp>-<kind>.<ext>`.
  Existing backups are **moved automatically on the first start**, each only after its SHA-256
  matches the index, and nothing is deleted; there is nothing to do. A downgrade to 0.17 still
  reads them (the index stores the path). Scripts that read `backups/<id>/` must follow the new
  names. See [Upgrading to 0.18](docs/upgrading.md#upgrading-to-018-backup-file-layout).

- Add devices, Discovered: the never-filled Model and Firmware columns are gone and "Name / hostname" is split into "Device name" and "Hostname". The default order is now last seen, newest first (#130, thanks @Noschvie)

### Fixed

- Device list: the live cells of the phone cards no longer each trigger a full refit of the table, which kept the page busy for tens of seconds to minutes while a large fleet came online
- Add devices, Discovered: the Source column is wide enough for "MQTT discovery" in every font
- Policy rule editor: SetOption32 to SetOption49 take a number (1 to 250 for SetOption32, 33 and 45, otherwise 0 to 255), not an on/off toggle. They are numeric parameters in Tasmota (e.g. SetOption45, bistable relay pulse time), and an out-of-range value is refused
- An ESP32 with the single-app (safeboot) layout never gets the plain upload into its running app, even when Status 4 Free is larger than the image or its upload page could not be read when planning: a push goes through safeboot (or downloads while that is off), and the upload itself refuses such a page (#191)
- An OtaUrl whose password contains `/`, `#` or `?` could be shown or compared in part. The
  URL credential redaction now parses the URL, and a value that cannot be cleaned safely is
  shown as `***` (#168).
- A device that went offline while tasmofleet was starting could stay without its Offline state:
  the broker clears the retained flag on an LWT it delivers live, so the replay for later
  subscribers missed it. Every LWT is now kept for replay, and a replay can no longer be
  overtaken by a live message (#161).
- A correct ESP32-S2 or ESP32-P4 update no longer ends as "not taken": these chips report the shared
  image name afterwards, so the check now compares with what the device can report.
- Policy rules for `Sleep` compared the whole reply and never matched a real device: Tasmota answers
  `{"Sleep":{"50":{"Active":"100"}}}`. The rule now compares the configured value (50), so Make
  compliant no longer resends it forever. `SerialLog` and `SysLog` answer in the same format and are
  read the same way.

### Security

- Dependency: go-jose updated from 4.1.4 to 4.1.6 (#178).
- Passwords in device URLs (OtaUrl) no longer leak through the policy report when they contain
  `/`, `#`, `?` or `@` (#168).

## 0.17.0 (2026-10-29)

### Upgrade notes: action may be required

**The container port of the UI is now always 8080** (it was 8443 in the zero-configuration TLS
mode), and `TASMOFLEET_TLS_SELF_SIGNED` no longer exists. Full steps for Unraid, `docker run` and
Compose, and what happens if you do nothing: [Upgrading to 0.17](docs/upgrading.md).

- **Unraid (Community Applications) and installs with an explicit `TASMOFLEET_LISTEN`
  (`:8443` or `:8080`) keep working without any change** (unless the UI listen row was deleted, see the
  next point). A saved `:8443` is still honoured, and the scheme of the shipped default template
  (self-signed TLS) and of the proxy variant (plain HTTP) is unchanged. On `br0` or a custom IP
  there is no port mapping: the container listens on the saved UI listen port (8443 with the
  template defaults, 8080 in the proxy setup). If you delete UI listen, it listens on 8080 (UI) and
  80 (firmware) of its IP, so update bookmarks and the reverse proxy upstream. The start log warns
  if `TASMOFLEET_TLS_SELF_SIGNED` is still set; delete it.
- **Any container with an `8443:8443` mapping and no (or an empty) `TASMOFLEET_LISTEN` -- `docker
run`, Compose, or an Unraid container whose UI listen row was deleted from its template: the UI is
  unreachable on the old port.** An empty value counts as unset (since 0.16.1), which gave `:8443`
  before and gives `:8080` now. Change the container port to 8080 (`-p 8443:8080`, Compose
  `"8443:8080"`). An Unraid container whose UI listen field is merely emptied keeps working: Unraid
  falls back to the template default `:8443`.
- **`TASMOFLEET_TLS_SELF_SIGNED=true` together with `TASMOFLEET_TRUSTED_PROXIES` (or
  `ALLOW_INSECURE_HTTP=true`)** now serves plain HTTP (before: TLS). Point the proxy at `http://`.
- Outside a container the zero-configuration TLS listener moves from `:8443` to `:8080`; set
  `TASMOFLEET_LISTEN=:8443` to keep the old port.

### Added

- `docs/configuration.md`: every environment variable in one place (purpose, default, kind
  bootstrap/lock/legacy, secret and `_FILE`), how TLS is chosen, the time zone (`TZ`), linked from the
  README and the Unraid templates; a test fails when the code and the document drift apart (#153).
- `docs/upgrading.md`: upgrading to 0.17 step by step (#152).
- Sensor telemetry: the tracker now keeps the numeric readings of every `tele/SENSOR` block besides ENERGY
  (BME280, BH1750, DS18B20, ...) with their units (TempUnit/PressureUnit), bounded in count and name length,
  for the device page's Sensors box. They are not exported as metrics (#145).
- Device facts for the Overview: "Refresh identity" and the background network read now store the subnet
  mask and DNS servers (Wi-Fi and Ethernet), the relay names (the device's FriendlyName array) and the OTA
  URL the device would update from, read with one read-only `Status 1` (never `Status 0`, never the
  `OtaUrl` command; credentials in the URL are removed before it is stored). Minimal firmware keeps the
  stored values. Migration 0031 (#145; OTA URL #127, thanks @Noschvie).

### Changed

- The bundled decode-config is the upstream Ubuntu 24.04 build (newer Python runtime); the runtime image already had the required glibc
- Device page, Overview reworked (#145): a row of live tiles (Power and Energy today for devices with an
  energy meter, Wi-Fi signal with a quality bar or Link for Ethernet, Uptime, Reachability, Policy), a
  relay box that is the same for one relay and four (per-channel watts when the device meters each
  channel), Identity next to Connection, and one Activity list that merges state changes and
  transactions, newest first. An offline device gets an amber banner ("Offline since ..."); everything it
  last reported is dimmed and what needs the device is disabled, while Edit, Delete and Activity stay. The
  "Chip" row and the power sparkline are gone, the header Power button too (switch in the relay box).
  "All activity" opens the complete, paged list.
- The device list, the dashboard and the device page now refresh themselves after the live stream opens
  or reopens when events were missed in between; the stream's address carries the page's event number (#160).
- **breaking**: the UI listens on container port **8080 in every mode**; the zero-configuration
  self-signed TLS no longer moves it to `:8443`. TLS or plain HTTP follows from the mode (nothing
  set: self-signed TLS; trusted proxies or `ALLOW_INSECURE_HTTP`: plain HTTP; certificate files:
  TLS), the port mapping never changes. `TASMOFLEET_LISTEN` and `TASMOFLEET_FIRMWARE_LISTEN` stay
  as bootstrap variables for non-container installs and saved containers, but the Unraid
  templates no longer ship them (#152).
- **breaking**: `TASMOFLEET_TLS_SELF_SIGNED` is removed; a value that is still set is ignored with a
  start warning (it names the one case whose scheme changes, see Upgrade notes) (#152).
- The Unraid templates keep ports only in the port mappings (Web UI host port 8443 to container
  port 8080, link `https://[IP]:[PORT:8080]/`), and the `docker run` and Compose examples use
  `8443:8080` and `TZ` (#152, #153).
- The `/metrics` bearer token is now a setting: System settings, Metrics, "Scrape token" (write-only,
  stored encrypted, applies to the next scrape). `TASMOFLEET_METRICS_TOKEN` (and `_FILE`) stays
  valid and now locks the field: it wins over the page and is never copied into the database, so
  installs that set it, such as the Unraid template, keep working unchanged. An empty variable
  counts as unset (#151).
- Device page: the Identity card shows the OTA URL the device would update from, when it is known (#127,
  thanks @Noschvie); the relay box uses the names the device gives its relays (Tasmota's default names stay
  "Relay N"); the Connection card of an Ethernet device shows subnet mask and DNS.
- Device page: a device without a relay gets a Sensors box with the readings of its MQTT telemetry
  (dimmed while the device is offline), "Last restart" and "Offline since" follow the browser's time
  zone (Today/Yesterday), and the users page's "Last sign-in" does too (#145, #137).
- The "Devices" crumb on a device page returns to the list as you left it, with its filter, search and
  sort, per browser tab; the navigation's "Devices" link still opens the unfiltered list (#127, thanks
  @Noschvie).

### Fixed

- Resizing a column no longer snaps back for a moment when two list updates overlap: an older answer that
  lands after a newer one now still gets the width you just set (it was judged by the newest request's
  start, so the old layout stayed on screen until the next update) (#166).
- The device page follows the device live (a relay switched on the device, going offline, a finished
  transaction) without a reload (#126, thanks @Noschvie).
- A device that went offline between the page render and the opening of the live stream, or during a
  stream outage, no longer keeps showing its old state until another event arrives (#160).
- An empty secret file (`TASMOFLEET_*_FILE` with no content or only a newline) counts as not set,
  like an empty variable: it no longer locks the field with an empty value or clashes with the
  variable (#148).
- "Today" and "Yesterday" (dashboard transactions, transaction history, Add devices "First seen", users page
  sessions and activity), the transaction log's clock times and the policy page's "paused at" now follow the browser's time
  zone like every other timestamp; before, the server's zone decided and one page could show two zones.
  Today/Yesterday also turn over at the browser's midnight without a reload (#137, reported in #128, thanks @Noschvie).

## 0.16.2 (2026-10-29)

### Added

- Device name: a name you set by hand is still never overwritten by "Refresh identity", but the Identity
  card now says what the device calls itself ("Name on the device: ...", on the device page for as long as
  it differs) with "Use device name" and "Keep". Keep is remembered for exactly that DeviceName; the notice
  returns only when the device reports another one. A name tasmofleet filled in itself (the device's own
  DeviceName, its hostname, topic or address) still follows the device. Migration 0030 (#125, thanks @Noschvie).

### Fixed

- "Refresh identity" over MQTT (devices HTTP cannot reach) now reads the DeviceName too, with the plain
  `Status` (never `Status 0`); before it left the name untouched (#125, thanks @Noschvie).
- The Chip of an ESP32 with the package `ESP32-U4WDH` (single-core: `ESP32-U4WDH-S`, e.g. `ESP32-U4WDH-S v3.0`
  on a solo1 build) showed "Unknown" and Guard refused every update; the hardware table now knows it. The
  chip always comes from `StatusFWR.Hardware`, never from the build name (#155, thanks @Noschvie).
- The version label in the header sits on the same line as the brand name (#143, thanks @Noschvie).
- Policy page, empty state: the template cards no longer overlap the intro text, keep their titles and
  "Use template" links inside their borders, and stay within the page width (#131, thanks @Noschvie).
- Add devices, network scan: "Stop scan" works. While a scan runs, only the progress and the results are
  refreshed, no longer the scan bar with the button, so a click is not lost to the refresh. Rows found so far
  can be ticked and added while the scan continues; ticked rows stay ticked and the "Add selected" button no
  longer flickers (#144).

## 0.16.1 (2026-10-28)

### Fixed

- An environment variable that is set but empty (`TASMOFLEET_LOG_LEVEL=`, as the Unraid Community Applications
  template passes unfilled fields) now counts as not set: the default applies, the sign-in field is not locked
  and nothing is imported as a legacy setting. Before, an empty `LOG_LEVEL` stopped the container in a restart
  loop. The same holds for blank values and empty `*_FILE` paths (#148).

## 0.16.0 (2026-10-28)

### Added

- The running version is shown in the page header, small and muted next to the brand (in the navigation
  drawer on a phone), and links to What's new. Builds without a release tag name the release they are
  based on: the CI images read `0.15.2+edge (<commit>)` and `0.15.2+pr (<commit>)`, a plain `docker build`
  `0.15.2+dev`. The same text is on the About page and in the startup log line (#124, thanks @Noschvie).

### Changed

- The bundled decode-config is the upstream Ubuntu 24.04 build (newer Python runtime); the runtime image already had the required glibc
- Log: successful `/healthz` requests (the container health check) are logged at debug instead of info, log
  timestamps have millisecond precision (`2006-01-02T15:04:05.000Z07:00`), and the access log's `duration` is
  now `duration_ms`, a float in milliseconds (#132, thanks @Noschvie).
- Timestamps in the web UI (audit log, state changes, device history, backups, restore jobs, bulk runs,
  console, "Last restart") are shown in the browser's own locale and time zone. The server renders
  `<time datetime>` with a fallback text in its own zone; `time.js` replaces it. Relative texts ("5 min
  ago", "Today 09:41") are unchanged (#128, thanks @Noschvie).

### Fixed

- "State changes" showed the stored UTC time while "Last restart" showed the server's zone; both now agree
  (#126, thanks @Noschvie). The wish for an automatic refresh of the list is not part of this change.

## 0.15.2 (2026-10-27)

### Changed

- The bundled decode-config is the upstream Ubuntu 24.04 build (newer Python runtime); the runtime image already had the required glibc
- The first log line at startup is now `tasmofleet starting version=... go=... decoder=...`, so the running
  version can be read from the log (#73).
- The Devices list puts the "Online" filter pill right after "All", before Offline / unknown, Outdated and
  Not compliant.

### Fixed

- "Refresh identity" now always makes the stored MQTT topic follow the topic the device reports, also for
  devices added before 0.15.0 (a topic changed on the device used to stay unmatched, MQTT "Not connected").
  A topic another device already has is not taken; the device page and the audit log say so. The change is
  audited as `device.topic_changed` (#111).
- After "Refresh identity" the Restart confirmation dialog and the offline banner on the device page are
  swapped together with the header, so the dialog asks about the new name without a reload (#110, #104,
  thanks @Noschvie).
- Devices list on a narrow screen: choosing a filter from the scrolling pill row (for example the Chip
  dropdown at its far end) no longer sends the row back to its start, so the pills stay where they were
  (#116).
- After a topic change picked up by "Refresh identity", a device already heard on its old topic showed
  MQTT "Not connected" until its next telemetry: it kept the Offline that Tasmota sends on the old topic.
  Health now drops what it learned on the old topic and takes the new topic's retained LWT at once (#119).

## 0.15.1 (2026-10-27)

### Fixed

- Device page, Network card: a device added (or deleted and added again, or given its MQTT topic) while
  TasmoFleet runs no longer shows MQTT "Not connected" or "other broker" until it next speaks. TasmoFleet
  keeps the latest LWT per topic and applies it as soon as a device takes that topic (#105, thanks
  @Noschvie).
- The Devices list shows the "Online" filter pill at all times, next to Offline / unknown, Outdated and Not
  compliant; it used to exist only while the Online filter was active, so it could not be picked again after
  switching to All (#102, thanks @Noschvie).
- After "Refresh identity" the device page header, breadcrumb and page title show the refreshed name,
  address, chip and firmware at once, not only the Identity card (#104, thanks @Noschvie).
- A device stored under Tasmota's default name ("Tasmota", filled in when it was added) takes the name the
  device reports at the next "Refresh identity", so the header and the list no longer keep "Tasmota"
  (#104, thanks @Noschvie).

## 0.15.0 (2026-10-26)

### Fixed

- "Refresh identity" now updates every identity field: device name, hardware, build, chip, firmware,
  hostname, MAC and MQTT topic. The hostname and IP are stored with the refresh (they showed Unknown until a
  later background read), and name and topic follow the device while they are still what the device
  reported before (or, for older devices, the hostname tasmofleet named them after). A name or topic you
  chose is kept. A device on our broker that HTTP cannot reach is refreshed over MQTT (`Status 5`, then
  `Status 2`, one at a time, audited); MQTT never replaces an identity read over HTTP (#91, thanks @Noschvie).

### Security

- "Refresh identity" checks the device's MAC first and refuses, audited and explained on the device page,
  when the stored address answers with another device's MAC: nothing is overwritten and nothing more is
  sent to it. A device stored without a MAC gets the reported MAC bound when a person refreshes it
  (audited); automatic refreshes never bind one (#65).

## 0.14.1 (2026-10-26)

### Fixed

- Last seen: an offline device no longer shows a recent "last seen" time (for example "2m ago" in Needs
  attention). The broker's retained or last-will `Offline` message was counted as contact from the device;
  it no longer is, so the time is that of the last real message or poll. After a restart the device list,
  the dashboard and the device page all fall back to the same stored time of the last successful identity
  read (#92, thanks @Noschvie).
- Offline devices and actions: the bulk bar of the device list now says how many selected devices are not
  online and will be skipped, and switches every action off when none of them is online; Back up now and
  Restart in a row's menu, and Restart and Update in the device header, are off for a device that does not
  answer, as are Settings and Console (with the reason as their title). "Online" is the health tracker's
  answer over every transport, so a device that is reachable over MQTT only stays usable. A device that
  is stale (silent for a moment, still being polled) now takes bulk actions like it already took the power
  switch (#93, thanks @Noschvie).

## 0.14.0 (2026-10-26)

### Added

- Identity over MQTT: a device on our broker that HTTP cannot identify (unreachable, refused, not yet
  probed) now shows its firmware version, taken from the `INFO1` message it publishes at every boot, read
  with the same version grammar as `Status 2`. When it still lacks its hardware, tasmofleet asks `Status 2`
  once over MQTT (never `Status 0`; only online devices, once per device per 10 minutes, at most one per
  second on the bus; audited) and gets the full identity. The HTTP probe stays the primary source and always
  replaces what MQTT said; update safety checks are unchanged (#87, thanks @Noschvie).

### Fixed

- Identity: image tags are now read the way upstream Tasmota builds report them (#85). Official ESP32-S3,
  C2, C3, C5, C6 and C61 devices (all report `tasmota32`) and ESP32 `display`/`ir` builds were refused as a
  chip-family mismatch and missing from the fleet; they are now identified and keep their build. ESP32
  `webcam`, `bluetooth`, `lvgl`, `nspanel`, `zbbrdgpro` and ESP8266 `tasmota-4M` are recognised instead of
  `unknown`. ESP32-S2 and P4 (two builds each with the same tag) stay `unknown`; after an explicit variant
  choice the P4 build follows the chip revision (p4 for v0.1-1.99, p4r3 for v3.1-3.99, others refused) and
  ESP32-S2 updates are refused until the build can be chosen, instead of guessing (#85, #45, thanks @Noschvie).
- Identity: a firmware version with the core suffix that single-core ESP32 builds append
  (`16.0.0(solo1)single-core`, also the official `16.0.0(release-solo1)single-core`) no longer aborts the
  identity probe and hides the device. The official solo1 build is recognised as `tasmota` on single-core
  ESP32; a self-compiled one keeps variant `unknown`, so OTA stays refused until a variant is chosen. A
  version that still does not parse no longer aborts the probe either: the device keeps its chip and
  hardware, the version stays empty and the safety guard refuses every update (#45, thanks @Noschvie).

### Security

- Container image: build, decoder and runtime stages move from Debian 12 to Debian 13
  (`gcr.io/distroless/cc-debian13:nonroot`); clears 15 fixable OS findings; the image
  grows by about 4 MB (#77, #78, thanks @Noschvie).

## 0.13.1 (2026-10-26)

### Fixed

- Discovery: devices seen on MQTT with an address outside the device networks (another LAN, e.g. behind a
  VPN) now become proposals as soon as that network is added to Device networks; before, they stayed under
  "Seen on MQTT, not identified yet" until a restart. A device later announced inside the networks no longer
  keeps its old reason in that list (#45, thanks @Noschvie).
- Tests: an audit page test with fixed event dates started failing once they fell out of the default 7-day window; it now uses a fixed test clock (#74, thanks @Noschvie).

### Security

- Dependencies: `golang.org/x/net` v0.59.0 -> v0.60.0 (indirect). Fixes five HTTP/2 findings in
  the Go binary (one HIGH, four MEDIUM: CVE-2026-78669, -78659, -78660, -78663, -97032) (#76, thanks @Noschvie).

## 0.13.0 (2026-10-26)

### Added

- Discovery: with a broker, MQTT is the primary discovery source. Devices that publish no
  `tasmota/discovery` config (SetOption19 1, or a build without `USE_TASMOTA_DISCOVERY`) are found from
  their own topics (LWT, STATE, INFO1..3, using the configured FullTopic): an online topic that is
  neither in the inventory nor announced gets one `Status 5` over MQTT for its MAC (never `Status 0`; once
  per topic per 10 minutes, at most one per second, never to offline topics, logged and audited as
  `discovery.identify`). Switching MQTT discovery off stops it. HTTP scans stay (#47, thanks @Noschvie).
- Discovery: "Seen on MQTT, not identified yet" on the Discovered tab lists the topics that could not
  become a proposal (offline, no answer, address outside the device networks) with the reason (#47, thanks @Noschvie).
- Discovery: each discovered device has a direct "Add" that stores it as seen (MAC, topic, address)
  without an HTTP probe, also while it is offline; rows show "Offline" from the MQTT LWT. A device added
  this way gets its first identity probe when it comes online, after its address answered with its
  MAC (#45, thanks @Noschvie).

### Changed

- The bundled decode-config is the upstream Ubuntu 24.04 build (newer Python runtime); the runtime image already had the required glibc
- README: the Docker Compose example sets `container_name: tasmofleet` (#62, thanks @Noschvie).

### Fixed

- Devices: requests to a device carry a `Referer` naming its address, so devices with Tasmota's default
  `SetOption128 0` accept commands and firmware uploads instead of silently closing the connection (#63, #45, thanks @Noschvie).
- Devices: when a device still refuses HTTP API commands (it answers its main page but not `/cm`, e.g. when
  added by a DNS name other than its hostname), the add flow and the logs say to set `SetOption128 1`
  instead of "No device answered" (#63, thanks @Noschvie).
- Discovery: a network scan of a device that MQTT had already proposed overwrote the proposal's topic, so
  the accepted device had no MQTT topic. Both sources now resolve to one proposal by MAC: MQTT keeps topic
  and source, the scan contributes the HTTP port (#47, thanks @Noschvie).
- Discovery: an announced address outside the device networks is logged and listed instead of being
  dropped silently (#47, thanks @Noschvie).

- Tests: the embedded test broker no longer deadlocks when clients disconnect while it closes (mochi v2.7.9
  locks its client map recursively in `Server.Close`); this hung the first v0.13.0 tag run. It uses its own
  listener, which ends and waits for every accepted connection before mochi's shutdown, so mochi's
  client counter is no longer raced (race detector). A seed-timing flake
  of the pinned-columns e2e check is quarantined (#69).

### Security

- Discovery: the identity probe that a device without identity gets when it comes online (an MQTT
  trigger) no longer sends a stored web password to an address that cannot prove the device's MAC; it is
  audited as `discovery.identify_unverified` and retried every 10 minutes. The probe of a device without a
  stored MAC is audited with the MAC that answered (`discovery.reprobe`) and binds none (#47, thanks @Noschvie).
- Discovery: accepting a device without MAC proof is audited with `mac_unverified`; for an offline device
  the fleet default password is withheld (`default_password_withheld`). A `STATUS5` reply counts only for
  the topic discovery asked and only within 30 s (#47, thanks @Noschvie).

## 0.12.3 (2026-10-25)

### Fixed

- Backup: the downloaded backup file is named after the device instead of a generic name (#55, thanks @Noschvie).
- Backup: a Status 9 "Command Error" from a device without energy monitoring no longer marks a snapshot
  incomplete (#55, thanks @Noschvie).
- Devices: a device's name defaults to Tasmota's DeviceName (labelled "Device name") instead of the
  hostname, in a scan, Discovery and the add flow. Names already stored are kept (#52, thanks @Noschvie).
- Devices: the MQTT topic is the resolved one (`tasmota_2BE970`), not the setting `tasmota_%06X`. The
  unresolved topic never matched a message, so such a device showed "MQTT: Not connected" while it was
  online. A refresh repairs stored topics that still hold a placeholder (#52, thanks @Noschvie).
- Devices: the upgrade resolves a stored `tasmota_%06X` topic from the device's MAC (Tasmota uses the last 6
  hex digits of the Wi-Fi MAC), so existing devices show their MQTT state without a manual refresh. Other
  placeholders are repaired by the next identity refresh. A topic or DeviceName read from a device is
  validated (no wildcards, `/`, `%`, control characters) before it is stored (#52, thanks @Noschvie).
- Devices: self-compiled builds that report `16.0.0(tasmota32)` show "tasmota32 (self-compiled)" as Build instead
  of "unknown". The variant stays unknown, so OTA still needs an explicit variant choice (#52, thanks @Noschvie).
- Devices: Ethernet boards show their Ethernet IP, gateway and MAC; the Wi-Fi card becomes an Ethernet card
  (#52, thanks @Noschvie).
- Devices: the Network card no longer repeats the address as "IP address" (#52, thanks @Noschvie).

## 0.12.2 (2026-10-25)

### Fixed

- Start: a data directory the container user (UID 65532) cannot write to, typically a bind mount that Docker
  created as root, now stops with `data dir /data is not writable by uid 65532: see README (bind mounts)`
  instead of an opaque secretbox error. The README explains `chown -R 65532:65532` / `user:` for bind
  mounts and shows `TZ` in the Compose example (#33, thanks @Noschvie).
- Settings: the MQTT connection test no longer reloads the page and blanks the password field. A password
  typed there passed the test, but the Save that followed saw an empty field and kept the old password, so
  the bus could not connect (#44). The test button now updates only its result line.
- Devices: a device accepted from Discovery is probed right away, and every stored probe result (identity
  refresh, background network read) tells open pages to reload the table. Firmware, module and IP of a new
  device now show up on the open fleet page without a manual refresh (#46).

### Changed

- The bundled decode-config is the upstream Ubuntu 24.04 build (newer Python runtime); the runtime image already had the required glibc
- Devices: the tooltip of "HTTP –" in the MQTT · HTTP column says the channel is on standby while MQTT delivers
  ("only polled when MQTT goes quiet"), so the dash no longer reads as "HTTP is down"; screen readers hear
  "standby". The column itself looks the same.

## 0.12.1 (2026-10-25)

### Fixed

- Policy page: a long value (an `OtaUrl`) no longer squeezes the device name to one letter per line or pushes
  the value out of the card, in the live preview and in the "Make compliant" dialog. The name keeps a readable
  width and the value wraps below it, breaking inside the URL.
- Policy page: two chip-family-limited rules for the same setting (e.g. `OtaUrl` for ESP8266 and for ESP32) no
  longer claim to overlap on devices of unknown chip family, which neither rule can judge.
- CI: `TestDevenvDesignFixture` no longer flakes ("Kitchen Ceiling Light (unknown) answers on 127.0.0.1:…"):
  devenv puts devices that never answer on a privileged loopback port (`127.0.0.1:1`, `:2`, …) instead of a
  released ephemeral port that a simulator started right after it could get again (#39).

## 0.12.0 (2026-10-25)

### Added

- Fleet policy: `OtaUrl` is a supported setting (policy editor, group "Firmware"). A rule can require a device's
  firmware URL, e.g. `http://ota.tasmota.com/tasmota/release/tasmota.bin.gz` for `esp8266` and
  `http://ota.tasmota.com/tasmota32/release/tasmota32.bin` for `esp32`, so devices imported from TasmoAdmin stop
  pointing at a dead host; "Make compliant" sends `OtaUrl <value>`. The value is read live and from backups
  (`ota_url`); credentials in a URL are never shown. The setting is policy-only: the per-device settings form
  neither reads nor writes it.

### Fixed

- The job log reads as the update went: a command that timed out while the device was flashing (ESP32 with the
  safeboot layout) shows "Device busy, still flashing..." instead of "Command failed", a cancel names the person
  instead of the 64-character id, and the verify step says "Updated to <version>" (or "Not on the new version
  yet") instead of "Identity"; a cancel that came too late is said so. The quiet lines of an update name the
  firmware they wait for ("Rebooting into the minimal firmware...", "Waiting for 16.0.0 to answer..."), and a
  staged update says when the minimal image is installed and the final one follows.

## 0.11.6 (2026-10-24)

### Changed

- The bundled decode-config is the upstream Ubuntu 24.04 build (newer Python runtime); the runtime image already had the required glibc
- Push where possible: a device whose free flash (Status 4 `Free`, read with the preview's identity) is too small
  for the image, or unknown, gets the download instead, and the preview says so ("not enough free flash for an
  upload (image 2183 KB, 697 KB free)"). This covers ESP32s with the safeboot partition layout, which can only take
  a full image through the download.

### Fixed

- Push upload: when the device refuses the upload ("Upload Failed", e.g. "Not enough space" on an ESP32 with the
  safeboot layout) or offers no upload form, the job now fails at once ("upload refused, nothing was flashed: ...")
  instead of waiting for the end of the upgrade window. Nothing was flashed and the device kept running.

## 0.11.5 (2026-10-24)

### Changed

- The bundled decode-config is the upstream Ubuntu 24.04 build (newer Python runtime); the runtime image already had the required glibc
- The Delivery choice of an update is "Download (all devices)" (the default, as before) or "Push where possible
  (ESP32; others download)". Push no longer refuses devices that cannot take an upload: an ESP8266, an unknown chip,
  a device on safeboot or minimal, or a two-step plan gets the normal download instead. The preview says per device
  which delivery it gets and why, the job stores the delivery it really uses, and the transaction page marks the
  devices updated by upload. The strict push mode (refuse such devices) is gone.

### Fixed

- A release tag now publishes its image: the publish job in `ci.yml` was skipped because the implicit success check
  counted the skipped jobs before `required` (v0.11.4 shipped no image from its first tag run).
- Push upload: a stalled upload no longer leads to a second upload. The first real ESP32 push hung for the whole
  upgrade window, after which the job timed out without probing once and sent the image again. The window for the
  device to drop off or reboot now starts when the upload has ended, the upload's own error is kept in the job
  history (with how many bytes went out), and a push job sends its image once: at the end of the window it fails
  instead of starting the stage again. The upgrade page (`/up`) has its own short timeout.
- A cancel requested while a device was in its upgrade stage could be followed by a new attempt (OtaUrl and
  `Upgrade 1`, or another upload) when the stage timed out; the job now ends cancelled there.

## 0.11.4 (2026-10-24)

### Added

- Static demo on GitHub Pages (<https://nofuturekid.github.io/tasmofleet/>): `make demo` renders the design fixture
  fleet (60 simulated devices) with the real binaries and saves every page an admin reaches by plain links as static
  HTML in `dist/demo` (forms, htmx requests and the live stream are disabled; addresses are documentation ranges).
  The `pages` workflow builds and publishes it on release tags and by hand. `make demo-media` renews the README's
  screenshots and update animation in `docs/media`.

### Changed

- The bundled decode-config is the upstream Ubuntu 24.04 build (newer Python runtime); the runtime image already had the required glibc
- The network facts (hostname, IP, gateway, SSID, BSSID, channel from Status 5 and Status 11) are read in the
  background and never hold anything up: first contact after an import or add and "Refresh identity" no longer
  wait for them (Status 11 is not sent there at all; Status 5 is still read for the MAC). The server reads them,
  one device and one command at a time, once a device without facts is online and after each identity refresh,
  and the Network card fills in when they arrive.
- CI runs in tiers. Pull requests run the FAST tier (lint, unit and integration tests from the go test cache,
  the `@core` e2e tests in two shards, and the race tests and mutation gate when a safety-critical package
  changed); the nightly run, release tags and manual runs run the FULL tier (every e2e test, the race detector,
  uncached tests, the full mutation run). A release tag publishes its image only after FULL passed.
  Known-flaky tests are quarantined (one `flaky` issue each) and run only in the nightly job, with retries.
  `make check` now includes the integration tests; new targets `make e2e-core`, `make safety`,
  `make test-quarantine` and `make e2e-quarantine`.

### Fixed

- The device list kept the browser busy while device states streamed in: every live cell update (status,
  uptime, power, ... of each device) re-ran the table layout script, which since the pinned-column fitting
  below measures the content of every row. With the 60-device design fleet the list needed over two minutes
  to show every device online (5 s before, 5 s again now); on a slow machine clicks waited tens of seconds.
  Cell updates now refit the table at most every 250 ms, and a cell whose content did not change is not
  measured again.
- The top bar's user menu was drawn below the device list's Columns button, which showed through it.
  The z-index layers are now one documented scale (sticky parts, menus, top bar, top-bar menus, dialogs,
  toasts) in `app.css`, and an e2e check asks the browser what is on top at every point of each open top-bar menu.
- Device list at the default layout: a device with two relays had two Power switches in a column narrower than
  both, so the second was cut off and an ellipsis showed between them. Pinned columns now always get the width of
  their content, also without a saved layout (the 0.10.1 guarantee), and the offsets are measured again once the
  fonts are loaded. The columns pinned to the right no longer cut a scrolling column in half at the
  start of the scroll range (Uptime read "seen 1"): the wide columns before it give up the missing width, so it ends
  where the pinned columns begin. An e2e check keeps pinned columns from clipping or covering content.
- README quick start: the first sign-in used `docker exec tasmofleet cat /data/initial-admin-password`, which fails
  (the image has no shell tools); it now uses the setup link from the container log.

## 0.11.3 (2026-10-24)

### Added

- Device page: State changes and Transactions show the newest 10 (was 20), each with a link to the complete
  list: a new per-device history page with paging (`/devices/{id}/history`), and `/transactions?device=ID`,
  which lists every transaction that device took part in.
- Retention for transactions: finished transactions and their logs older than the audit retention
  (`AUDIT_RETENTION`, default 365 days) are deleted daily. A running transaction, or a transaction with one
  unfinished job, is never touched; a transaction that a kept retry points at stays too.

### Changed

- The bundled decode-config is the upstream Ubuntu 24.04 build (newer Python runtime); the runtime image already had the required glibc
- A device's first observation after the app started is a baseline, not a state change: a restart no longer
  logs "Unknown to Online" for every device. The cost: a change that happened while the app was down is not
  recorded.
- Power & energy card: a device without readings says "No readings yet", and one that drew 0 W the whole time
  says "No load in the last 2 h", instead of an empty or dashed chart.

### Fixed

- Device header: the Power On/Off control was an inverted (light in the dark theme, dark in the light theme)
  pill while the switch was on; it now keeps the look of Restart and Back up in every state and theme, and the
  switch alone shows On. A power switch outside the table and card cells no longer inverts either.
- Device overview: the State changes and Transactions row touched the cards above it (a column box drops its
  last card's bottom margin). All gaps between cards use the new `--card-gap` token, and an e2e check fails
  when two sibling cards come closer than that.
- Device overview: the Columns button of the State changes and Transactions tables sits in the card head, on the
  title's line, instead of a row of its own.
- e2e: the devices toolbar check measures in one in-page step (the table part reloads 0.5 s after the first health
  reports and left a detached frame behind), and the phone audit budget covers the spread of the audit page's
  system rows (3370 to 3414 px on the same seed).
- Device page: Hostname, Gateway, SSID, BSSID and Channel no longer depend on a backup snapshot. Every probe (first
  contact after an import or add, "Refresh identity") reads Status 5 and Status 11, one at a time and never
  Status 0, and stores the facts on the device (migration 0026). The newest snapshot stays the fallback for
  devices not probed since.
- Network card: the row that showed the configured host as "IP address" is now "Address"; the device's real IP
  (Status 5) is its own "IP address" row.

## 0.11.2 (2026-10-23)

### Changed

- The bundled decode-config is the upstream Ubuntu 24.04 build (newer Python runtime); the runtime image already had the required glibc
- The project moved to GitHub (github.com/nofuturekid/tasmofleet) with a fresh history;
  container images are published to `ghcr.io/nofuturekid/tasmofleet`.
- **License: AGPL-3.0-or-later** (was MIT). The About page links to the source code.

### Fixed

- Dark theme: the popups of native selects (the Chip and Tag filters and the Sort menu on the
  device list) showed light option text on the browser's white popup, unreadable. Every option
  now paints the theme's surface and text colours. A new e2e guard checks every page in light,
  dark, Auto and an explicit choice over the system setting: each form control resolves
  `color-scheme` to the theme in force, and every option has an opaque theme-coloured ground
  with readable text (screenshots never show native popups).
- Device list: the "Not compliant" chip read "0+" while part of the fleet was not checked; it
  now shows the known count, with "n not checked yet" in its tooltip (as the dashboard tile
  says it). It still shows "–" while nothing is checked.
- Device list: "All" kept a health filter from a dashboard tile (`?health=online`), so the
  list stayed narrowed. All (and every other chip) now drops the health filter: from any
  dashboard tile, All shows the whole fleet and the URL carries no status filter.
- Behind the HTTPS proxy every live-update stream ended after 20 s (since 0.11.1), so /devices
  kept showing "Live updates interrupted". The stream's periodic session re-check looked for
  the plain-HTTP session cookie; it now sees the request's scheme and base path. The same
  re-check in the discovery and firmware-download streams is fixed too.
- The connection banners wait: a stream that comes back within 15 s (and fewer than three
  failed reconnects) no longer shows "Live updates interrupted" or "Reconnecting" in the top
  bar. When a banner shows, it floats below the header instead of pushing the page down.

## 0.11.1 (2026-10-23)

### Fixed

- Break-glass sign-in over plain HTTP on the container's own address (e.g.
  `http://tasmofleet.example.internal:8080`) failed with "missing or invalid CSRF token" when
  `PUBLIC_URL` was `https://...`: every cookie was Secure and `__Host-` prefixed, so the
  browser dropped them. The Secure flag and the `__Host-` name now follow the scheme of each
  request (own TLS listener, or `X-Forwarded-Proto` from a `TRUSTED_PROXIES` address), never
  `PUBLIC_URL`. The OIDC redirect still uses `PUBLIC_URL`.

### Security

- Behind a reverse proxy, cookies are Secure only when the proxy is listed in
  `TRUSTED_PROXIES` and sends `X-Forwarded-Proto: https`. Without `TRUSTED_PROXIES` the
  public HTTPS site now gets non-Secure cookies; set it for the proxy (the reference
  deployment already does). A plain-HTTP session cookie is sent in clear text on the LAN (accepted for
  break-glass in a homelab).

## 0.11.0 (2026-10-23)

### Added

- Settings → Backups shows the backup storage (design v2 N9, package W5): number of backups,
  total size, kept backups and devices without a backup, the ten largest devices with a link
  to each device's backups, and the backups of deleted devices (kept with "keep the backups")
  with Download, Keep and Delete. Deleting such a backup now returns to Settings → Backups
  instead of a missing `/devices/0/backups` page.
- "Reset settings…" on Settings → Advanced puts every setting stored in the UI back to its
  default after one confirmation and the step-up (`POST /settings/system/reset`, audited as
  "Settings reset"). Settings from the environment, the first-run setup state and a paused
  policy live check are kept; devices, backups and users are untouched.
- Design v2 components (port package F4): `internal/web/ui` gets the design system's components
  with typed props (page header, buttons, badges, status dots, avatar, cards and key/value rows,
  form fields with the server's error, radio cards, segmented controls, switches, stat tiles, the
  fleet health bar, the attention list, transaction card and rows, tabs, row menus with disabled
  reasons, confirmation and step-up dialogs, confirmation pages, banners, toasts, empty / no match
  / loading states, the error page, the sign-in card, the console, the backup comparison and
  release notes). Pages adopt them as they are ported.
- `make styleguide-docs` writes a screenshot of every `/styleguide` section (desktop and phone,
  light and dark) into `docs/design/styleguide/`; `docs/spec/design-system.md` is rewritten for v2
  and embeds them. A test fails when a section has no doc entry or no screenshot.
- Buttons with `data-toast` show that toast (`toast.js`).
- Backups can be kept (design v2, N1): `POST <base>/backups/{id}/keep` with `kept=1|0` (operators
  and admins) keeps or releases a whole backup run. Kept backups are never pruned and do not count
  against `BACKUP_KEEP`. Each backup records what started it (manual, scheduled, before an update
  with the target release, restore, replace, bulk). A failed backup is recorded as an attempt with a
  reason that never contains the device URL or credentials; attempts are pruned with the audit
  retention. "Delete selected": `POST <base>/devices/{id}/backups/delete` (admin, `id` repeated,
  `confirm=1`) deletes whole runs of that device only. A bulk backup takes `keep=1` ("Keep these
  backups") and `label` (stored with each dump). The pages show these with the backups page port.
- Delete a device but keep its backups (design v2, N2): the device delete takes `backups=keep|delete`
  and the acknowledgement `ack=1` (checked on the server). Kept backups stay with the device's name
  and MAC and are listed as backups of a deleted device (Settings, with N9).
- Users v2 backend (design v2, N4; the pages follow with the users page package): local accounts
  get a display name, an e-mail address and "created at / by" (migration 0023). Admins can create
  an account or reset a password with a generated **one-time password** (form field `otp` on
  `POST <base>/users`, action `otp` on `POST <base>/users/local/{name}`): it is shown once, stored
  hashed, never logged or audited, must be changed at the sign-in and is refused after 24 hours.
  `GET <base>/users/{name}` and `GET <base>/users/principal/{subject}` show a user's details, live
  sessions and last 10 audit entries; `POST <base>/users/sessions` with a `session` field ends one
  single session; `POST <base>/account/profile` sets the own profile; the action `profile` sets
  another account's. SSO and proxy users keep the e-mail of their last sign-in.
- Sign-in extras (N11): the sign-in page data carries the attempts left before the rate limiter
  delays sign-in (a count only), a "session expired" flag (the login redirect gets `expired=1`
  when the request's session ran out) and the "Keep me signed in on this device" choice (form
  field `remember`).
- Setup step 1 (N12): at first start the log line that reports the created admin account also
  carries a one-time setup link `<base>/setup/account?token=...`. It sets the admin's password,
  signs the admin in and continues with the setup. The token is valid only while the admin still
  has its first-start password (every start prints a fresh one until then) and is never stored,
  shown in the UI or audited.
- User detail, one-time password and setup step 1 pages (design v2, N4 + N12 UI, package W2): a
  user's page (`/users/{name}`, `/users/principal/{subject}`) shows who, role and state, the
  actions as buttons (each confirmed in a dialog and answered on the same page; a forbidden one
  stays disabled with the reason; while a step-up is due they open "Confirm it's you"), the
  deactivated banner with Reactivate, the SSO / proxy note, Details (with "Edit name and email"
  and "Set a password instead" for local accounts), the live sessions with End session (never on
  your own) and the last 10 audit entries with a link to the audit log. A generated password has
  its own page with Copy, the expiry and Done; it is in the page exactly once and never cached.
  The setup link's page shows step 1 of 3 ("Open the setup link": where the link is, no form)
  and, with the token, the first admin's account form (step 2); the wizard is step 3. Copy
  buttons can read their value from an element (`data-copy-from`, `copy.js`).
- System settings (design v2, N17-N20; the v2 settings page renders them, P8):
  - **Log level** (`LOG_LEVEL`: debug, info, warn, error) is a settings-page field in the
    Logging group (General tab) and applies live through one shared `slog.LevelVar`; every change
    is audited. Set in the environment, it locks the field.
  - **MQTT broker as Host / Port / TLS**: `config.SplitMQTTURL` / `config.JoinMQTTURL` map
    `MQTT_URL` to the three parts and back (round-trip tested). The settings form and the
    connection test accept `mqtt.host`, `mqtt.port`, `mqtt.tls` and compose `MQTT_URL`
    (`tcp://` or `ssl://`); `MQTT_URL` stays the stored value.
  - **`/metrics` master switch** (`METRICS_ENABLED`, default on): off, `/metrics` answers 404;
    applies live.
  - **Fleet default device password** (`DEVICE_DEFAULT_PASSWORD`, write-only secret, sealed like
    device passwords, never shown or audited in clear): adding a device and accepting a discovery
    proposal take it when the form sends `use_default_password=1` and no password was typed; the
    web user stays Tasmota's `admin`.
- Backend for the design v2 counts and options (core group g5; the pages render them later):
  - N7: one-pass fleet counts for the dashboard tiles and the device chips (Unknown apart from
    Offline, devices behind the newest cached release, devices and rules with policy deviations,
    discovery proposals found but not adopted and address changes for admins) and the device list
    filter `?chip=down|outdated|noncompliant`.
  - N8: the health tracker keeps a two-hour, one-sample-per-minute power history per device from
    the ENERGY telemetry it already receives (in memory only).
  - N6: the firmware cache can list the cached feed without contacting a source
    (`CachedReleases`), and "changes since" helpers list every release between the oldest version
    in the fleet and a selected one, with breaking sections flagged.
  - N14: the audit log filters by action family (`action=device.*`), a search box (`q=`, also
    device and SSO user names) and `since=today`, in the store.
  - N15: bulk commands and restarts take `wait=1` (wait up to 5 s for each response),
    `serial=1` (one device at a time) and `parallel=1|3|5` (devices at a time). A capped
    transaction runs against its own cap instead of the fleet-wide limit; migration 0024 stores
    the options on the jobs so a resume and a retry keep them.
- What's new, backend (design v2, N5; the page and the avatar dot follow with the shell's
  user menu): the binary embeds `CHANGELOG.md`, `internal/changelog` parses it into releases,
  sections and items (code, bold and safe links only, everything else stays text), and the user
  preference `news.seen` keeps the newest release a user has seen. Only released versions of the
  running binary are accepted for it; a user who never opened What's new counts one new release.
- About lists more components (design v2, N13): the release feed (last check, stale or failing
  without the fetch error, which can contain a source URL), the database (SQLite version and
  size) and background jobs (running and queued), after the MQTT broker and the backup decoder.
- Theme choice per user (design v2, D11): Light, Dark or Auto (follow the system, the default),
  stored as the user preference `theme` (`POST <base>/prefs/theme`) and rendered by the server,
  so pages open in the chosen theme without a flash.
- `VISUAL_REGION=shell make visual`: compares only the header and the crumbs of every reference
  at the foundation tolerance (summary and `e2e/test-results/visual-shell/report.html`); the
  `logo` references are compared as 6x crops of the top-bar brand.
- `make visual-parity BASE=<commit>`: renders every page without clicks with binaries built from
  BASE and with the current ones and compares the screenshots with tolerance 0, for packages that
  must not change how pages look.
- `make visual`: pixel comparison of the app's pages against the 1312 reference screenshots (prototype render v6) of the
  second Claude Design prototype (design v2 port, work package V0). It renders each page with the
  design fixture, masks the values the app cannot reproduce, compares with `pixelmatch` and writes
  `e2e/test-results/visual/report.html`. The prototype, the SHA-256 manifest of the references and
  the fixture generator are in `design/v2/` and `design/tools/v2-fixture.mjs`. Not part of CI; the
  screens of later packages fail until they land.
- `tasmofleet-devenv -design-fixture`: starts the prototype's 60 devices (names, chips, firmware,
  power state, TelePeriod, PowerOnState) and its release list; `POST /fixture/offline` on the
  control server takes the devices the prototype shows as offline away after the app has seen them.
  `simulator.DeviceSpec` gets `Power` and `Settings` (initial relay and flash state), and a device can be
  `PowerOff`ed (will published, HTTP port closed).
- Add devices, design v2 (port package P6): "Test connection" on the Add manually tab probes the
  address with the typed password and says what answered, without adding the device; "Add…" on a
  discovered device opens the form filled from it (`/devices/new?proposal=<id>`, a scan result
  `?address=&port=`). The Discovered tab selects several new devices: `POST
  <base>/discovery/proposals/accept` and `.../dismiss` with `id=<id>:<version>` repeated (admins;
  each accept is still tied to the version shown; an id without its version is refused as out of
  date and nothing is added). The import result has "Download report"
  (`GET <base>/import/tasmoadmin/report.csv`, the last result of the session, for 10 minutes).
- Add a local user on its own page (design v2, P9): `GET <base>/users/new` (admins) with Name,
  Username, Email, Role, and the choice between a generated one-time password and a typed initial
  password (typed twice; a mismatch is refused). A refused form comes back with what was typed.
- Delete a device on its own page (design v2, N2, package W4): `GET <base>/devices/{id}/delete`
  lists the device's backups (count, total size, newest, kept ones) and asks whether to keep them
  (preselected) or delete them too, with one acknowledgement; it posts `backups` and `ack`. The
  device header's Delete and the list's Delete… lead to it; a refused post shows the page again
  with the field error. Works without JavaScript.
- The device overview draws the power of the last 2 hours as a bar sparkline next to "Watts now"
  (design v2, N8, package W4): one bar per 5 minutes, a gap where no reading came in.
- What's new page (design v2, N5): `GET <base>/whats-new` (every signed-in user) shows the
  changelog of the running binary per release, with the installed release and the releases new
  since the last visit marked; opening it records the visit. The avatar has a dot while releases
  are unseen, the user menu says "N new since last visit" and the phone drawer lists What's new.
  About's "What's new in x.y.z" and its Changelog link open this page instead of GitHub.
- Release page (design v2, N6): `GET <base>/firmware/releases/{version}` (operators) shows a
  release's whole notes with the breaking section in a box, the files this fleet needs with their
  cache state and Prefetch / Retry, and how many devices are on each older version; `?view=since`
  lists every release between the oldest version in the fleet and this one, newest first, with
  breaking changes flagged. It reads only the release list already in memory (an empty state
  before the first check, never a request upstream); an unknown version is a 404. The firmware
  page's selected release links to it ("Release page", "Changes since <oldest>").

### Changed

- The bundled decode-config is the upstream Ubuntu 24.04 build (newer Python runtime); the runtime image already had the required glibc
- The last html/template pages are gone (design v2, Z1): result and refusal notices ("Nothing
  to retry", "Command started", ...) and the transaction retry page are templ pages built from the
  design system's page header, card, banner and buttons; the device list's rows, phone-card cells
  and the cells the event stream pushes are templ components (`cells.templ`), so a live update
  renders exactly like the first paint. `internal/web/templates/`, the `legacyContent` bridge,
  the unused v1 device form, `jump.js` and the `.jump` rules are removed.
- Design v2, the Updates pages (port package P4): `/transactions` shows the running transactions
  as cards with their progress and the history newest first (id `TX-0143`, what it did, devices,
  result, who and when); it is no longer a sortable table with a Columns chooser. A transaction's
  page has the state, the progress bar with done / in progress / queued / failed, one row per
  device with its versions, state and progress, and the log of one device beside it (`?job=`; a
  failed device opens first). "Cancel remaining" and "Retry failed (N)" are the header buttons
  ("Retry failed" waits until no device runs); cancel and retry of one device and "Copy log" sit
  in the log's head (without JavaScript, "Cancel remaining" opens a page with the dialog's
  words). A "Make compliant" transaction shows each device with its changes and their
  state. `/updates/new` is the prototype's "New firmware update": 1 · Devices (opened without a
  selection it ticks every outdated device that can be updated; a "Select" menu replaces the
  quick-selection buttons), 2 · Release as cards (uploads included, older releases folded),
  3 · Options (all visible: "Back up each device before flashing", policy, power after update,
  delivery, variant) and a sticky Plan with the devices, firmware files and an estimated time.
  "Review update" opens step 4, the preview with "What happens", "Start update" and "Change"
  (back to the picker with the same choice).
- **breaking** The transaction page refreshes through one route, `GET <base>/transactions/{batch}/live`
  (`?job=` keeps the open log); `GET <base>/transactions/{batch}/summary`, `/table` and
  `/jobs/{job}/row` are gone. The picker posts `backup=1` with `backup_shown=1` ("Back up each
  device"); `skip_backup=1` is still the preview's field. `POST <base>/updates/new` also takes the
  release and the options (the preview's "Change"). Saved column layouts and sort orders of the
  transactions, update picker and update preview tables are ignored (the tables are gone).
- Add devices, design v2 (port package P6): the screen has the prototype's four tabs, Add manually
  (`/devices/new`), Discovered (`/discovery`), Network scan (`/discovery/scan`, new route) and
  Import from TasmoAdmin; the old "Scan and discovered" page is split. **Breaking** for scripts
  that read the pages: the add form shows the address, the fixed web user `admin` and the web
  password; name, port, tags, notes and the OTA exclusion moved under "More options" (still
  saved). The fleet default password (N20) prefills only a form whose address was typed, never one
  filled from a discovered device. Discovered lists address changes (Dismiss / Apply) above the new
  devices; "Show ignored" lists ignored devices in the same table with "Restore". The scan tab
  shows the latest scan with All / New / Known / Ignored filters and a next step per row; the scan
  history list is gone. The import has one "Choose files" (or drop) for devices.csv, MyConfig.json
  and the key file (form field `files`, sorted by file name; the three named fields still work),
  uploads on choosing, and shows the plan as Create / Merge / Reject rows. The Add devices
  tables have fixed columns: no Columns chooser and no sort links any more. The "Add devices"
  badge counts address changes too.
- Discovery proposals carry the first sighting (`FirstSeen`, the "First seen" column).

- Design v2, system pages (port package P8). **System → Settings** is the prototype's screen:
  "Settings" with its ten tabs (General, Network, MQTT, Discovery, Devices, Backups, Firmware
  source, Metrics, Sign-in, Advanced; `?tab=`) and one card with Discard and Save settings. The
  fields are the real settings in the prototype's components: log level as Error / Warn / Info /
  Debug, the broker as host, port and Use TLS (N18), on/off settings as checkboxes (the metrics
  switch as a switch), the sign-in method as radio cards, the default device password under
  Devices next to the fixed web user admin; the Discovery tab starts with the state of MQTT
  discovery (listening, off, waiting for or missing a broker) and "Open Discovered". Test
  connection and Test discovery show their result next to the button. A sign-in change that needs
  a confirmation opens "Confirm it's you" over the tab: the password for a local account, the
  identity provider for a single sign-on account, back on the same tab with what was typed.
  **Audit log** gets the prototype's header ("kept for N days" from the audit retention) and filter
  row: search, actor, action family, period and result, applied as soon as a select changes (a
  Filter button without JavaScript); the events stay a table with sorting, Columns chooser, inline
  details and the pager. **The first-run setup** is the prototype's last step, "Basic settings",
  on a page of its own: the steps indicator, device networks, broker host, port, user, password and
  TLS with Test connection, and "Scan these networks for Tasmota devices when I finish"; Finish
  setup saves, ends the setup and starts that scan.
- **breaking**: `GET <base>/settings/system` takes `?tab=` (general, network, mqtt, discovery,
  devices, backups, fwsource, metrics, signin, advanced) instead of `?section=`; on/off settings
  are posted as a checkbox `v.KEY=true` with the marker `b.KEY=1` (without `v.KEY` the setting is
  saved as off). `POST <base>/setup/save` is gone: `POST <base>/setup/finish` takes the setup's
  settings (`v.DEVICE_NETWORKS`, `mqtt.host`, `mqtt.port`, `mqtt.tls`, `v.MQTT_USER`,
  `v.MQTT_PASSWORD`) and `scan=1`.
- Design v2, the style guide (port package F4): `/styleguide` is the prototype's UI-states screen
  (inline banners, toasts, the live connection indicator) followed by the gallery of every
  component, and it is open to every signed-in user (it shows sample data only), no longer to
  admins only.
- The navigation is the same for every role: operators see the whole menu (System included) and
  each page enforces its own permission; a group button leads to the first page the role may open
  (an operator's System button opens the style guide).
- The confirmation pages without JavaScript (delete or restart a device, delete a backup or a
  policy rule, cancel a transaction or an update) use the design v2 confirmation look.
- Row menus built with `ui.RowMenu` close on Escape and on a click elsewhere, one open at a time;
  opening a dialog closes the user menu as well as row menus.
- Database migrations 0021 and 0022 (design v2, N1/N2): `backups` gains `kept`, `trigger`,
  `trigger_ref`, `device_name` and `device_mac`, and `backups.device_id` becomes nullable with
  `ON DELETE SET NULL` (the table is rebuilt; the rows keep their ids). New table `backup_attempts`.
  Deleting a device no longer removes its backup rows by cascade: the caller decides. A device
  delete without a choice (the v0.10 dialogs) still deletes its backups, and now also their files,
  which used to stay on disk.
- **breaking** Policy rule order is precedence (design v2, N3): when two enabled rules check the
  same setting on the same device, only the higher one is evaluated there, so a device is no longer
  flagged for two contradicting values. Rules can be disabled (`"disabled": true` in the
  POLICY_RULES format): a disabled rule is kept and versioned but flags nothing. The editor
  preview counts each rule with precedence and returns the overlaps (conflicts with the number of
  shared devices). New form routes (admin, CSRF, version-checked like save):
  `POST <base>/policy/rules/order` (`order=2,0,1` or `idx` + `move=up|down`),
  `/policy/rules/duplicate` (a disabled copy below), `/policy/rules/enable`, `/policy/rules/disable`
  and `/policy/rules/template` (the four starter templates as Advisory rules). The editor form
  accepts `state=enabled|disabled`; without it a saved rule keeps its state. The policy page UI
  for these comes with the page port.
- **breaking** Design v2, the policy page (port package W1, N3 + N21): `<base>/policy` is the
  prototype's page and holds the rules editor. Rules are cards in their stored order (the order is
  the precedence) with a drag handle, Disabled badge, Required / Advisory, the devices they flag now
  and a menu (Duplicate, Enable / Disable, Move up / Move down, History, Delete…; selecting a card
  opens its editor, so the menu has no Edit); the editor
  has the Enabled switch, "Applies to" (chip families, tags, devices), Setting and Expected value,
  Exceptions, Note, "When a device deviates" (Advisory / Required) and the change note; the live
  preview names each device the open rule flags with its value and where the value came from; the
  version history compares a version with the current rules and reverts after a confirmation. A
  banner names every conflict ("… wins for N devices they share"). Without rules the page offers
  the four templates. The live-check status line shows the interval and the last run, "Paused by
  … at …" with Resume (N21), or a failure with Retry now, and keeps Run now. "Make compliant (N)…"
  opens a dialog with the exact commands of every device with a Required deviation read live;
  without JavaScript it posts to the plan page. **Advisory rules are no longer part of Make
  compliant.** The device table of the old page (status chips, Source column, per-device Make
  compliant) is gone: a rule's flagged devices are in its live preview. Import and export moved to
  `<base>/policy/io` (Export tab with Copy and Download .json, Import tab with a preview of the
  changes before anything is saved).
- A local sign-in without "Keep me signed in on this device" now sets a browser-session cookie
  (no `Max-Age`): the session ends when the browser closes. The server-side idle and absolute
  limits are unchanged. Re-issued sessions after a password change are browser-session cookies too.
- **breaking**: an unknown `TASMOFLEET_LOG_LEVEL` now stops the start (it used to fall back to
  info silently). A `LOG_LEVEL` in the environment now locks the settings-page field; the Unraid
  template and the env example leave it empty, so remove `TASMOFLEET_LOG_LEVEL=info` from an
  existing container to choose the level on the page.
- Design v2, the shell (port package F3): a new top bar with the TasmoFleet mark and name, the
  four groups Dashboard, Devices, Updates and System as links, and below it the group's pages
  (Overview; All devices, Add devices with the number of discovered devices, Policy; Transactions,
  Firmware; Settings, Audit log, Users, About, Styleguide). The bar and the sub-navigation keep
  their content in the same 1640 px column as the page, their backgrounds span the window.
  "New transaction" left the menu (the Transactions page has the button). Every page has
  breadcrumbs. On phones a header with the page title opens a navigation drawer; without
  JavaScript the menu button leads to the new page `/nav`. The user menu (avatar) holds the name
  and role, a Light / Dark / Auto theme switch, "Account & password" for local accounts and Sign
  out. Pages with live updates show the connection in the top bar (Live, Reconnecting…, Offline)
  and a banner while the stream is down, with "Retry now" once it is offline. Confirmations after
  a redirect ("Saved.") are toasts bottom right that fade after 4.5 s (an inline banner without
  JavaScript). The About page is the first page built in templ: version card, components (MQTT,
  backup decoder) with their state, and the effective configuration as before; the four summary
  cards (sign-in mode, public URL, base path, poll interval) are gone, the values stay in the
  configuration table.
- The product is written "TasmoFleet" in the UI, the page titles, the README header and the web
  app manifest; identifiers (repository, binary, image, `TASMOFLEET_*`) stay lower case. The logo is
  the design v2 mark, a white ring on a blue tile: favicon, app and home-screen icons, Home
  Assistant add-on icon and logo and the README wordmark are regenerated from
  `assets/branding/logo.svg` by `design/tools/brand-icons.sh`; `logo-dark.svg` is gone (the mark is
  the same in both themes). `internal/web/static/SHA256SUMS` now also lists the icons, and a test
  checks every listed checksum.
- The event stream asks browsers to reconnect after 4 s (`retry:` field), the delay the
  "Reconnecting" banner shows.
- Design v2, templ toolchain (port package F1): every page now renders through a templ page shell
  (`internal/web/ui`); pages that are not ported yet run inside it through a bridge that executes
  their `html/template` content block. No visual change: the page markup is the same as before
  and the pages render pixel-identical to the previous build at 1280 and 375 px in light and dark
  (`make visual-parity`), apart from antialiasing noise at the corners of one select.
  New runtime dependency `github.com/a-h/templ`; the generator is pinned in `tools/go.mod`, its
  output is committed, `make templ` regenerates and `make templ-check` (in `make check` and the CI
  lint job) fails on stale generated files. Inline script and style stay forbidden (lint rule, source
  test, render test over every page family).
- Design v2, step 1 of the port (tokens and fonts): the colours, shadows, radii and fonts are now
  the Claude Design v2 prototype's, in light and dark. The accent turns from teal to blue, surfaces
  and controls get rounded corners, section rules become hairlines, and the text is set in Geist
  (Geist Mono for addresses and versions) instead of Archivo, self-hosted, versioned and preloaded
  like Archivo was. Layout and markup of the pages are unchanged; the shell, components and tables
  follow in the next steps.
- The phone layout now applies below 720 px (45rem) instead of 768 px, as in the prototype.
- Design v2, tables and bulk bar (port package F5). Tables show from 720 px (was 1152 px) with all
  their columns; a table wider than the page scrolls sideways inside its frame instead of hiding
  columns. Columns can be pinned to the left or the right edge ("Pin left" / "Pin right" in the
  Columns chooser, saved per user with the layout) and pinned columns stay in view while the table
  scrolls. In the device list Name is pinned left and Actions right for good (a saved order that
  moved a column in front of Name now starts with Name), Power is pinned right by default (it can
  now be unpinned and moved); in every other table the row actions stay at the right edge. A pinned column is never narrower than its content, and an open row menu is never cut
  off by the scrolling table. The Columns chooser is the prototype's: drag a row by its grip or use
  ↑ ↓, Pin left, Pin right, "Reset to default". On a phone the device list shows cards (name with
  status dot, address, chip and firmware, status, uptime and signal, power and row actions) with
  "Select all N"; ticking a card ticks its table row and the other way round. The bulk bar of the
  device list is the prototype's: a dark bar centred at the bottom on a wide screen, a panel with
  the actions in a grid of three on a phone, without the folded "Actions" menu. It offers Update
  firmware (new: opens New transaction with the selection; `POST <base>/updates/new` takes the
  selection as a form post), Send command, Back up, Restart, Power on and Power off (were "Switch
  on" / "Switch off") and Clear (was "Clear selection").
- Design v2, device list (port package P2). The page is rendered with templ (`devices.templ`;
  `templates/devices.html` is gone) and follows the prototype: the header counts "N online · N
  offline · N unknown" with Scan network and Add devices; one toolbar with the search ("Filter by
  name, IP, chip or firmware"), the filter chips with their counts (All, Offline / unknown,
  Outdated, Not compliant), and Chip and Tag selects listing what the fleet has with a count each
  (they replace the Filters fold; the Health select is gone, a `health=` link still filters); on a
  phone a Sort select. The table's columns are the prototype's: Status (badge with dot and "N
  deviations"), the new MQTT · HTTP column (live, event `reach-<id>`), Firmware with an "update"
  badge, Chip (written ESP32-C3), Address, Uptime, Wi-Fi as a signal bar with dBm, Last restart
  (now shown by default), Power as a switch per relay (disabled while the device does not answer)
  and the "⋯" row menu: Open, Open console, Back up now, Restart…, Delete…. The menu's Settings
  entry is gone (the device's Settings tab), Delete… leads to the delete page instead of a dialog,
  and Back up now answers with a toast ("Backup of Attic Dimmer saved") instead of a line above the
  table. "Select all shown" is gone (the header box selects). Phone cards show "Update available",
  "N deviations" and "MQTT down". Empty fleet: "No devices yet" with Scan network, Add manually and
  Import from TasmoAdmin; no match: "No devices match these filters" with Clear filters. The
  Uptime of an offline device reads "seen 3h ago" (the Status column no longer shows the age). The
  device table keeps the prototype's pixel widths: it scrolls sideways when they need more room,
  and a saved layout keeps the table's size, so widening a column no longer squeezes the others.
  A row menu entry that acts in place (Back up now) closes its menu. The list reloads 0.5 s after the
  last device change of a burst, so a change within 2 s of another is no longer dropped.
- A device that never answered (no identity yet) is listed and counted as Unknown, also after its
  polls failed; Offline means it answered once and stopped (device list, its counts, the dashboard
  and the live updates; the health tracker, alerts and bulk skips are unchanged).
- Design v2, the device pages (port package P3). Every device tab shares the prototype's header:
  the name with its state, the address / chip / firmware line ("Update to x.y.z" when a newer
  release is cached; it opens New transaction with the device), the buttons Power (devices with one
  relay; it asks for the opposite state, never a blind toggle), Restart (a confirmation dialog), Back
  up, Edit and Delete (admins), the offline banner with "last seen", and the tabs Overview,
  Settings, Console, Backups, **Drift** (a tab now; was "Changes since the last backup" on the
  Backups page) and **Replace device** (a tab; was a button). The tabs no longer show the backup
  count; the trail names the device on every tab. The **overview** has the cards Identity,
  Power & energy (watts now, today / yesterday / total, a switch per relay), Network, Wi-Fi (with a
  signal quality bar) and Policy compliance (the device's deviations and "Make compliant…" for
  admins); hostname, gateway, SSID, BSSID and channel come from the newest backup snapshot. The
  state changes and transactions follow below the cards; the backup list is on the Backups tab
  only. The **console** is the prototype's dark panel: the history from the audit log, the reply
  of the command just sent as a line, quick commands Status 5, Power TOGGLE, Status 11,
  TelePeriod 300 and Restart 1 (sent at once and checked like a typed command), and Clear, which
  hides the lines shown so far (`?since=`). **Settings** is one form card with Reset and "Save to
  device"; a field whose value deviates from a policy rule says what the rule expects. **Drift**
  says how many settings changed since the last backup, "Show all" (`?all=1`) lists the unchanged
  ones too, with "Back up live state" and, for admins, "Restore backup…"; a reload within 15 s
  shows the settings read last instead of refusing. **Edit device** is one form card with Delete
  device…, Cancel and Save changes; title and trail keep the saved name while a refused form is
  corrected, and the failing field gets the focus. **Breaking:** `POST <base>/devices/{id}/backup`
  without `from` (the header's Back up) answers with a redirect to the device tab named by `back`
  and the flash "Backup taken." instead of the backup card fragment.
- Design v2, the firmware page (port package P5). The releases are cards (version, "Latest",
  release date, how many devices run it); the newest three are listed, the others behind "Show N
  older releases". The selected release (`?release=`, the newest by default) shows its notes as an
  excerpt, "Release notes" (the whole notes and where the fleet stands, in a dialog; `?notes=1`
  without JavaScript), "Update N devices…" (devices that can take it) and the files this fleet
  needs with chip, devices, size and state: Cached, Prefetch per file (new on this page:
  `POST <base>/firmware/fetch`), Fetching… while a prefetch runs, "Download failed" with Retry.
  "Prefetch for my fleet" is a link above the files. The cached files are a list (file, release
  and size, short checksum, date, Delete in a dialog that says who still needs the file; a file a
  transaction needs links that transaction instead). Uploads are listed among them by their label;
  "Upload custom firmware" and the drop zone below the list open the upload form (a dropped file
  lands in it). The header says where releases come from and when they were last checked, with
  **"Check for new releases now"** (was "Refresh index"); its answer is a toast ("No release newer
  than x", "New release x found"), a failed check shows the reason and that cached files still
  work. The delete confirmation and the prefetch progress pages are restyled the same way.
  **Breaking:** the releases table, its Columns chooser and sort order, the "Prefetch a file" form
  and the cached-files table with checkboxes are gone; "Delete N unused…" replaces "Select unused"
  and the selection (same confirmation page), and the saved layouts and sorts of the firmware tables
  are no longer used.
- Design v2, backups and replace (port package P10). The Backups tab lists one row per backup
  run (dump, snapshot and decoded copy together; the tab counts runs, not files) with the failed
  attempts among them (reason, Retry), the retention line ("Keeping the last 5 backups and anything
  kept · 3 will be pruned at the next run", "Change retention" for admins), the total, Back up now,
  and per row Newest / Kept / Pruned at next run, Keep, Download, Restore… and Delete (one dialog,
  confirmation page without JavaScript). Ticking rows shows the selection bar: Compare (two rows)
  and Delete selected (a confirmation page naming the count and whether the newest goes, `GET
  <base>/devices/{id}/backups/delete`). "Recent restores" stays below the list. The comparison
  (`<base>/devices/{id}/backups/diff`) has Older / Newer pickers, Side by side / Unified, "Show all
  N settings" (unchanged settings too, secrets never shown) and "Restore this backup…" (the older
  one); without parameters it compares the two newest backups, and two ticked rows (`id` twice)
  compare their runs. The restore confirmation shows what will change, the three steps and the one
  acknowledgement ("Restore and restart"); the progress page shows the four steps (backed up,
  uploaded, restarted, verified) with the failed one marked, and after a failure "Retry restore"
  plus, when it failed after the upload, "Restore the HH:MM backup" (the backup taken before). Replace device is a device tab: the new
  device from the discovered list (or typed in), what is always copied, a preview of what moves and
  what does not, then "Start replacement…" with the one acknowledgement. The device tabs gain Drift
  and Replace device (the header button is gone).
- **breaking**: "Delete backups older than a date" is replaced by the prototype's "Prune now…": it
  deletes the runs the next pruning would remove (the ones marked "Pruned at next run"), from a
  dialog or `GET <base>/devices/{id}/backups/prune` (now without a date); `POST
  <base>/devices/{id}/backups/prune` is gone, the deletion goes through `POST
  <base>/devices/{id}/backups/delete`.
- Spacing uses pixel-named tokens (`--sp-N`); the old `--color-success`/`-warning`/`-info`/`-divider`
  names, the generated colour ramps and `--space-*`/`--radius-*` are gone (no aliases).
- Page padding follows the container width (`clamp(12px, 2.4cqw, 32px)`), 12 px on a phone.
- Design v2, the dashboard (port package P1): "Fleet overview" with six stat tiles (Online,
  Offline, Unknown, Firmware behind, Policy deviations, New devices found), each a link to the
  filtered device list or to discovery, the fleet health bar, "Needs attention" (discovery
  proposals with Ignore / Add and Dismiss / Apply, then offline, never answered, refusing the login,
  silent and non-compliant devices, at most eight) and "Update transactions" (the newest as a card
  with its progress, the next three as rows, transactions named "TX-0001"). Buttons Add devices and
  New update; without devices the page shows only the empty state with Scan network, Add manually
  and Import from TasmoAdmin. The dashboard is live: its body reloads when a device changes state, a
  device is added or removed, or a transaction moves (the event stream sends a new `state` event only
  on a real state change).
- The fleet counts (dashboard tiles, health bar and "Needs attention") call a device that never
  answered "Unknown" also after its first polls failed; "Offline" there means seen once, then lost.
- Design v2, bulk actions (port package P7). Every action of the bulk bar (Send command, Back up,
  Restart, Power on, Power off) opens the prototype's scope page: the selected devices in the order
  of the list, each with its address and state, "Will be skipped" for the ones that are not
  online, "×" to take one out and "Change selection"; the options of the action in an aside with
  "N devices run · M skipped" and the run button. Send command: the command box, "Wait up to 5 s
  for each response" (checked by default) and "One device at a time", then the preview as before
  (the token binds command and devices). Back up: "Label (optional)" and "Keep these backups
  (never pruned)"; it starts at once. Restart: the scope page is the confirmation ("Relays switch
  off for a few seconds"), with "Devices at a time" (3, 1, 5) and "Save settings before
  restarting" (always on: `Restart 1` saves). Power on / off: "All relays" or "Relay 1 only
  (POWER1)", relays already in the wanted state are left alone, and Power on can stagger the
  devices by 1 s. The result is a new page, `GET <base>/devices/bulk/result/{batch}` (admin), with
  Succeeded / Failed / Skipped tiles, a row per device with its answer, "Retry failed (N)", "Audit
  log" and "Back to devices"; it follows a running transaction live. Power on / off shows the same
  result page directly and a toast. **Breaking:** the bulk forms no longer take `scope`: the posted
  devices are the scope and "All devices" is gone from these pages (select all in the list
  instead); Power on / off asks first for a single device too; the restart scope page posts to
  `/devices/bulk/restart/run` directly (no "Continue" step); the backup form starts with `run=1`.
- Design v2, sign-in, account and users (port package P9): the sign-in page, the forced password
  change and the short messages are the prototype's sign-in card (brand above, "TasmoFleet x.y.z ·
  host" below); sign-in shows "session expired" and the attempts left after a wrong password, and
  "Keep me signed in on this device" is checked by default. The account page shows the profile of
  every signed-in user (name, e-mail, role, how they sign in) and, for local accounts, Change
  password and the profile form; the user menu and the phone drawer link it for everybody. The
  users page is the prototype's list (you first, then by name) with a "⋯" menu per user: every
  action is confirmed in a dialog, a forbidden one stays visible, disabled, with the reason, and
  while a step-up is due an action opens "Confirm it's you" first. Reset password generates a
  one-time password. The users list has no column chooser or sort links any more.
- Error pages (design v2, P9): not found, not allowed and switched-off features are the
  prototype's error page in the app shell (code line, title, explanation, the address or setting,
  two ways on). A page above your role says which role it needs and what yours allows.

### Fixed

- A retry page with nothing to retry offers "Back to the transaction" instead of ending in a
  warning, and its breadcrumb is "Updates / TX-0007 / Retry" like the transaction's own page.
- The device console wraps a long reply line (Tasmota JSON) inside the panel instead of running
  past its edge, where the end was cut off.
- A partly read policy fleet no longer shows a bare 0: the dashboard's "Policy deviations" tile
  adds "n not checked yet" to the known count, and the device list's "Not compliant" chip shows
  "–" while nothing was read and "3+" (with the number of unchecked devices as its tooltip) while
  part of the fleet was.
- The device list's MQTT · HTTP column is wide enough for both channel states by default (150 px,
  so Uptime still shows in full beside the pinned Power column at 1280).
- `/devices?health=offline` marks its own "Offline" chip as the active filter (it removes the
  filter again) instead of showing "All" as selected over a narrowed list.
- New update: the "Select" quick selection menu opens as a popover over the device list instead of
  in the flow of the "1 · Devices" head, which grew to the menu's height.
- Text no longer breaks in the middle of a word when there is room: the stylesheet used
  `word-break: break-all` in 36 places and now uses `overflow-wrap: anywhere` (hyphens, spaces and
  slashes first, a cut inside a token only when it does not fit). File names, URLs, host:port and
  device JSON replies get break points of their own (`<wbr>`), so "tasmota-minimal.bin.gz",
  "mqtt.example.internal:1883" and a bulk or console reply no longer split inside "bin", the port or
  "Boot". A device name with no break point at all still wraps inside its box. A new layout guard
  (`w`) fails when a word of up to 200 px is cut over two lines.
- Phone: the bulk scope rows have their padding back (the backups page's `.bk-row` rule had
  overridden them), the backup actions line up with the text above, the device card meta breaks
  between address, chip and version, discovery cards no longer show bare dashes, the sign-in
  footer is centred, the audit filters are two selects per row, the transaction list reads id,
  result, title, devices and actor in one order, the device picker of a new update gives names a
  line of their own, the style guide shows two stat tiles per row, the backup comparison fits
  without scrolling, a banner in a narrow card stays inside its border, replace-device checkboxes
  keep their size beside two-line labels, and a dialog that scrolls inside itself shows a shadow
  on the cut edge.
- Phone: a scrolling tab row (device pages, Add devices, system settings) opens with the current tab in view (`tabs.js`) instead of cutting it off.
- Replace device: the locked, checked boxes are readable in the light theme.
- Audit log on a phone: rows have left padding and show the user and the target again.
- Phone touch targets: the older-release chips on the firmware page and the theme switch in the drawer are 40 px.
- Users: a user known only by a subject hash shows the address as its label; the hash is in a tooltip, not page text.
- Back up / Send command / Restart scope pages: the option checkboxes ("Keep these backups", "Wait up
  to 5 s", "Save settings before restarting") no longer collapse into a one-word column that
  overlapped the "devices run" line (a backup-list class `.bk-check` was shadowing them). New layout
  guard `o` fails any text that runs out of its box or is drawn over other text.
- Release-notes dialog on a phone keeps its title and Close in view and scrolls only the notes, with
  edge shadows showing that there is more; device settings' Save bar no longer squeezes its hint into
  a narrow column; New update's device names and the style guide's toasts break at hyphens and spaces
  instead of in the middle of words.
- The dashboard's "Policy deviations" tile shows "–" ("not checked yet") instead of 0 while no
  policy value is known: live values are kept in memory only, so after a restart nothing is known
  until the first background read (spread over up to 10 minutes, none while the live check is
  paused) unless a decoded backup has the setting.
- CI: `TestEditorFieldsAreStateful` (simulator, integration lane) no longer flakes with
  "connection refused" on `/dl`. Hostname, FullTopic and the MQTT settings queue a restart ~2 s
  after they change; when one of them came last in the (random) loop, the backup download could
  meet that reboot gap. The download now waits for the device to run again, as the commands
  already did. Test-only; no production change.
- The progress bar of a transaction (`ui.SegBar`) leaves the devices still waiting empty instead
  of stretching the done, failed and running parts over the whole width.

- System settings: "Reset to default on save" works with JavaScript on; the field's own value no
  longer makes the save fail with "a setting cannot be set and cleared at once" (P8).
- An open dialog dims the whole window: the reserved scrollbar gutter stayed light (P8).
- A typed choice between radio buttons (log level, sign-in method) survives a step-up: the draft
  kept the last radio of a group instead of the chosen one (P8).
- The "device networks" link under a network scan's ranges opens the Network tab of the settings,
  where they are edited, instead of the first tab (`?section=` no longer exists; P8 review).
- "Confirm it's you" still names the change after a wrong password ("Changing the sign-in
  settings") instead of an empty "Changing" (P8 review).
- The "changed field" accent in the Settings forms was never drawn (it used an undefined colour name).
- Dragging a column edge in the device list while a device event reloads the list no longer
  drops the resize: the drag goes on in the new table and the width is saved.
- A push upload (`/u2`) whose image source ends early no longer sends the multipart closing
  boundary: the device answers on that boundary without waiting for the announced length and
  could have taken the cut image.
- Simulator: a rebooting device stops accepting connections before it reports the reboot phase,
  as Tasmota does, and lets requests already in flight finish; before, a request in that gap was
  accepted and then cut.
- UX polish from the design-v2 review (desktop): the audit log describes bulk backup and command
  starts in words ("2 devices · 1 left out") instead of `keep=false label=`; a subject nobody
  recorded reads "Unknown user" everywhere, not "user 9f86d081"; retention periods are written
  as "30 days" (the audit retention hint says what 8760h is); the "Release notes" heading no
  longer doubles the notes' own "Changelog"; the upstream link of a release is "Upstream release
  page" (the card has an own "Release page" link); "Newer than this release (0): none" has its
  space; the artifact delete page explains why it lists more devices than "still need this
  file"; the device settings selects use one "0 (off)" style; "Web user" everywhere.
- Breadcrumbs and navigation: the delete-backup page names the device, "Nothing to prune"
  leads back to the backups, a missing device or transaction keeps Devices or Updates
  highlighted, and the answer to "Run now" no longer shows "Policy / Policy".
- A bulk run page says "running for" (not "took") while it runs, and a device row that is still
  running shows its step, not the finished reply.
- Layout: the device overview cards stack in columns without holes, the drift action bar reaches
  the page edge and Restore is primary only when a setting changed, the edit device form is as
  wide as the add form, the policy rule editor stacks Setting and Expected value, the discovery
  table gives the MAC column its width, the transactions history has column headers, the
  Options of a new update line up in one column, the console's input placeholder is readable
  in light mode, and a view-only Users list shows a Details link instead of a menu of disabled
  actions.

### Breaking

- The policy rules page `<base>/policy/rules` is gone (no redirect): the rules are edited on
  `<base>/policy`. The export moved to `<base>/policy/io/export`, the import to
  `POST <base>/policy/io/import`; `<base>/policy/rules/diff` is replaced by `<base>/policy?v=<id>`.
  The `?status=` filter of the policy page is gone with its device table. (W1)
- The account page moved from `<base>/account/password` to `<base>/account` (no redirect); the
  password form still posts to `<base>/account/password`. A user who must change the password is
  sent to `<base>/account`.

### Security

- Accepting a discovery proposal with the fleet default device password needs a host that proves
  the proposal's MAC without credentials; otherwise the accept is refused (accept without the
  default and set the password in the device edit form). The default password no longer goes to
  an address only a sighting vouched for.
- The setup token (setup step 1) is checked and spent in one step, so two concurrent submits with
  the same link cannot both pass; a form error gives the link back. The setup page sends
  `Referrer-Policy: no-referrer`, so the token in its URL is not passed on in Referer headers.
- The setup link (setup step 1) only works for the `admin` account the first start created. An
  account created later under the same name (by an admin with a one-time password, or by the CLI
  with a forced password change) also waits for its first password; the link already in the
  container log, or a fresh one printed at the next start, could set that account's password and
  sign in as admin. The first-start account now carries a stored mark (migration 0025) that only
  the first start sets and every password change, reset or disable clears; the creator field is
  not used for this, since an SSO or proxy subject can be any string. Accounts that existed before
  this release do not get a setup link; they sign in with the generated password as before.

## 0.10.1 (2026-10-22)

### Fixed

- Row "Actions" menus work again in tables with a saved column layout (desktop). A saved layout
  switches the table to fixed column widths, and its cells cut off what does not fit: the Actions
  button was cut in half and the opened menu was hidden inside its cell, so a click showed nothing.
  The row-actions cell no longer cuts off its menu, and the checkbox, Power and Actions columns
  are never narrower than their controls at any window width, whatever share the saved layout
  gives them (the other columns share the rest). Present since 0.9.0.
- Switching pages no longer makes the page jump or flash. Since 0.10.0 (no reserved scrollbar
  gutter) a page with a scrollbar laid out 15 px narrower than one without, so the top bar and the
  page moved on every switch between a short and a long page (main pages and device tabs alike).
  The scrollbar gutter is reserved on every page again; the price is the empty strip right of the
  top bar on short pages with classic scrollbars, which 0.10.0 had removed. The
  Archivo fonts were the only static files without the version hash: every page revalidated them
  and painted in the fallback font first. The stylesheet now links them with the hash (cached
  immutable, the stylesheet's own hash follows its fonts), and the page preloads the font.

## 0.10.0 (2026-10-22)

### Changed

- The bundled decode-config is the upstream Ubuntu 24.04 build (newer Python runtime); the runtime image already had the required glibc
- Design system spec, Deviation 7: all pages are ported and `knownLayoutIssues` is empty; the
  deviation now lists the pages that still use the legacy CSS block.
- Stylesheet clean-up, no visible change: the old app.css token aliases (`--bg`, `--muted`,
  `--brand`, `--overlay`, ...) are gone and every page rule uses the design-system tokens, and the
  unused `.subnav` rules are removed. The "page rules" block stays: its remaining rules are all in
  use. A test keeps the aliases and `.subnav` from coming back.
- Updates and transactions polish. The update preview counts refused devices as "N refused" (red)
  instead of hiding them in "skipped", its phone rows are labelled lines (Plan, File, Power
  restore, Note) with no bare "-" and no power-restore line for devices that are not updated, and
  the push refusal for an ESP8266 no longer quotes an internal backlog id. New transaction warns,
  as soon as Push upload and an ESP8266 (or unknown) device are both chosen, that those devices
  would be refused. The selected-row highlight and accent bar of the picker are painted by the whole
  row on a phone. A transaction's target, starter, start time and duration are labelled facts in
  the live summary, so the duration keeps counting; logs opened with "Expand all logs" stay open
  while the cards refresh and the button says what the next click does; a job whose cancel is
  pending shows "cancel requested", loses its Cancel button, and the log reads "Cancelled by adam"
  instead of "Cancel cancelled by adam". The bulk Send command preview names the consequence of
  `Restart 1` and its button says "Restart N devices". The retry form uses the full card width.
  Two-column tables (Device, Result) have no Columns chooser.
- One section component: a folded section (Firmware Prefetch a file and Custom images, the Setup
  steps and any other closed card fold) keeps the card frame and its legend title instead of
  turning into a bare 2px rule, so every section on Firmware, Policy and the rest looks alike.
- Without JavaScript, "Delete backup", "Delete rule", "Cancel transaction" and "Cancel update" now
  open a confirmation page (the same wording and the same POST as the dialog) instead of doing
  nothing, like Delete and Restart device. With JavaScript the dialogs open as before.
- Users, System settings and Audit polish. Users: the row Actions menu holds action items only
  ("Make admin" / "Make operator", a labelled new-password field, Disable, Delete); your own row
  says "You" instead of an empty cell; the State chip and its note read as one value; long names
  wrap; the table keeps its Columns chooser and sorting before step-up; the "Proxy"/"SSO" chip no
  longer repeats the Method column; the New local user form has the same width as the other forms;
  the step-up text names creating users. Change password has a breadcrumb trail and no repeated
  card title. System settings: Save returns to the tab that was saved, the Network tab has its
  legend, settings set by the environment use the label pattern of the editable ones, the
  read-only table has no Columns chooser, and "Device names in metric labels" sits in a Metrics
  group instead of Audit. Audit: local users carry a "Local" chip like the other kinds, the MQTT
  and SSO tests have readable names, an actor nobody recorded reads "Unknown user", and "Clear the
  filter" appears once and is a 40 px button on a phone.
- The style guide shows every overlay open and in the flow (top bar group and user menu, phone
  menu, row Actions menu with its danger item and the upward `up` variant, Columns chooser,
  dialog), the device tabs from the real `devtabs` partial with their phone select and a disabled
  tab, and the real bulk bar actions (new `bulkactions` partial, shared with the device list) once
  inline and once folded into the Actions menu. Static examples carry `data-static`, which the menu,
  tooltip and table scripts ignore.
- The dashboard keeps its "Recent transactions" card when there are none: "No transactions yet.",
  with "New transaction" for admins. Its table has no Columns chooser any more.
- Form errors read as sentences and sit at the input they are about: the sentence under the
  input, the input marked invalid (border, `aria-invalid`, `aria-describedby`) and focused, no
  repeated page banner. One shared pattern (`fieldError` / `fieldInvalid` template helpers,
  documented on the style guide and in the design system) now covers the password change and
  forced-change pages, the Users page (create keeps the typed username and role, shows the
  12-character hint; a wrong step-up password marks its input), the policy rule editor (a save
  without a setting says "Choose a setting." once, at the Setting select, instead of
  `policy rules: rule 6: invalid command`), the device form (name, address, port, tags, notes),
  and the System settings values.
- Device pages share one header (name, state badge, Replace device, trail) on Overview, Settings,
  Console and Backups; the tab names the section, so "Settings of ..." and "Backups of ..." headings
  are gone. A device that never answered or is held by a running operation has "Back up now"
  disabled with the reason next to it, the Transactions card is always there (with an empty
  state), and the Overview says why nothing works yet. The Identity card is swapped as a whole
  by "Refresh identity": a failed probe is the error callout (a sentence, not a Go error chain)
  and keeps the button, a good one updates the rows. When the Settings cannot be read the page
  offers Try again and Back to the overview, and the Settings tab keeps the current-tab style.
- Backups tab: with no backup the compare, "Changes since the last backup" and prune controls are
  gone and the empty state has a "Back up now" button; config dumps get a Note column; restore
  jobs show their state as a badge. The delete dialog of the newest backup uses the danger
  callout in sentence case. Restart confirmation uses the primary button (red is for delete).
  An unchecked chip family on Restore and Replace is a warning, not an error. Replace no longer
  shows the "old device still answers" message twice.
- Phone: drift, comparison and replace tables keep their Before / After and Old / New labels;
  the Console reply keeps its tokens whole and scrolls sideways. Replace: select, row headers,
  row rules and card gap fixed; Settings: the General card lines up with Options. The MQTT row no
  longer repeats its own label.
- A failed manual backup says what to try ("The device did not answer ...") instead of showing the
  Go error chain; the details go to the server log. "Select at least one device." starts with a
  capital letter and ends with a full stop.
- Dialogs: opening one from a row's Actions menu closes the menu behind it. The dialog of a
  running transaction or job names its dismiss button "Keep running" instead of a second
  "Cancel". The row menu's "Restart" reads "Restart..." like "Delete...", and the style guide
  shows it. "Expand all logs" is a secondary button, not a link-looking ghost button.

- Add devices, manual tab: a failed probe says what is wrong in a sentence under the field it is about
  (Address, or the web password for a device that asks for one) instead of the Go error chain
  ("Probe failed: tasmota: address outside ..."). "Add without probing" is offered only where it can
  work (not for an address outside the device networks, which the inventory refuses anyway). The button
  reads "Add device", and it is disabled, with its reason, while no device network is configured, like
  Start scan.
- Add devices, scan tab: a refused range ("10.99.0.0/24 is outside the device networks.") sits under the
  Ranges field, which is marked invalid, and the proposals table keeps its sort links after the failed
  request. "Show ignored" is a filter above the table (checkbox plus Filter) instead of a link below it.
  Ignore and Add device stand side by side. A finished scan says "Nothing found.", not "Nothing found so
  far."; with no device network the page no longer says "Start a scan" and names the setup once. The scan
  history is a table instead of a bulleted list.
- Add devices, import: the plan counts rejected lines as skipped and marks a row whose address is outside
  the device networks as skipped, with the reason, instead of listing it as Create and failing on apply.
  With nothing to apply the page says "Nothing to import." and offers no "Apply import". The result uses
  the plan's badges (failed in the danger tone), keeps host:port in Address and gives each failure one
  sentence instead of the inventory error chain. The info button of the key file sits inline after its
  label, and so does the size hint of devices.csv. A row that only has a warning (unusable port,
  password without key) stays planned and is no longer counted as skipped as well; a failed import line
  no longer shows the update hint. The scan Ranges help links to the device networks only when one is set.

### Fixed

- Long unbreakable text (a device name like `AtticHeaterPlugWith...NeverHasABreakAtAll`, an error chain) wraps inside its box instead of widening the page. One shared rule covers the device header and its back link, the retry form's "Last result" text, the bulk back up / restart scope list, the row dialogs (title, text and Close stay inside the frame), and the firmware release dialog. Device names on phone cards and in firmware lists wrap in full instead of being cut or ellipsized. An e2e test opens the key pages at 375 px with such a name and fails on any sideways scroll.
- Pre-v0.10.0 recheck regressions. The rule preview callout in the policy editor keeps room for
  its icon on a phone instead of drawing it over the first word. A row Actions menu opens up or
  down by the space in the viewport when it opens (a short Users list no longer opens upward over
  the top bar); the server's "last two rows up" stays as the fallback without JavaScript. The
  bulk Back up and Restart scope choice has a legend ("Devices") like Send command. The
  transaction header (state, "n of m done", counts, duration, Cancel) re-reads itself every
  3 seconds while the transaction is active, like the job cards, instead of waiting for a throttled
  event. Logs opened with "Expand all logs" stay open when one card is swapped twice at once.
- Policy pages (QA v0.9.0): on a phone a rule card has the rule name as title, the setting as
  subtitle and labelled lines (Expected, Applies to, Severity, Findings); the Note of the rule
  editor has a visible label at every width; the import check result (or refusal) sits inside the
  Import JSON section; the rule preview is green only when every device was judged and none
  would be flagged; "Add rule" is not a second primary button while the editor is open; Policy
  rules uses the same breadcrumb root as Make compliant (Devices > Policy > ...); the version
  diff heading is short enough for a phone; an empty rules or versions list shows no table
  header, "0 deviating" is neutral and Check now is disabled without rules or devices; the
  Source column stays on one line and "checked ... ago (live)" is shown once on a desktop;
  Make compliant labels "Commands" and "Not changed" on a phone and its footer stays inside the card.
- Phone folds on a desktop (QA v0.9.0): section titles that are phone folds (Setup steps 2 to 4,
  Policy Rules, Import JSON) are plain framed card titles from 48rem up, without a chevron and
  without the unframed look of a closed fold; closed card folds on a phone are at least 40 px apart.
- Standalone pages (sign-in, forced password change, access denied) follow the system dark
  mode: their `<html>` lacked the `data-theme-auto` marker. The sign-in button of the SSO
  link now has the width of the form buttons, and the forced password change names the
  signed-in account and aligns its "Sign out" button.
- The sign-in page says why it appeared ("You have been signed out." / "Sign in to continue.").
- "Access denied" names the role the page needs and the one the account has; an account
  without any role gets a standalone page instead of an app shell whose links lead back
  to the denial; that page carries a "Sign out" button so the account can be switched.
- A missing device or transaction shows "Device not found" / "Transaction not found" with a
  link to the list; the "switched off" pages make "Open the system settings" the primary
  action for admins and show `FIRMWARE_BASE_URL` as code. Only a missing device or transaction says so: a missing
  backup of an existing device gets the generic "Not found" page.
- CI: the mqttbus tests no longer flake ("timeout waiting for message", e.g.
  `TestNonDefaultFullTopic`). The test helper returned once the connection was open, before
  the broker had processed the bus's SUBSCRIBE, so messages published right after were lost
  on a loaded runner. It now waits for the broker to hold the subscriptions. Test-only; no
  production change.
- CI: the phone height check of the policy page no longer fails by a few pixels on a slow runner.
  The background policy reads start at random times after the app starts, and each deviating
  device they found made the page taller; the check now runs with those reads off and measures
  the unchecked page its budget is set for. Test-only; no production change.
- Tables keep their sort links and layout on the page a POST answers with (Firmware after
  "Refresh index" or a failed fetch, the policy rules after a refused save, discovery after a
  bad scan range). A table with no row shows no header, select-all box, sort links or Columns
  chooser; the confirmation table of "Delete selected files" and the key/value tables have no
  Columns chooser, and the confirmation row leads with the file name.
- Firmware: the folded "Older releases" table sorts and is laid out like the newest releases
  (one Columns chooser); its meta counts the releases a device can still be updated to ("7,
  none needed by this fleet" instead of "7, 7 needed"). Device names in the release dialog,
  the release detail and "Used by" never break inside a name (a name longer than the line is
  cut with an ellipsis and has its full text as a title) and look like the links in the
  tables. The "recommended" badge is the same in the table and the dialog, a file held by a
  transaction says "Transaction #N" and its disabled checkbox stays visible, and the release
  and chip line of a cached file stays on one run.
- The top bar, its rule and the dialog backdrop reached only 15 px short of the right edge on
  pages without a scrollbar (reserved scrollbar gutter, removed).
- The flash message no longer covers the top bar and the menu button.
- Phone menu: "Sign out" is left-aligned like the other rows, the signed-in user's name keeps its
  case, and the last row has room below it.
- Text such as "HTTP scan" no longer loses the space after a capital letter (font kerning).
- Dashboard zero tiles and the sort icons in table headers are readable (contrast); the
  select-all box lines up with the row boxes; a stat card's title no longer draws a card-coloured
  box above its rule.
- The divider above the buttons of a confirmation page ended 4 px outside the card on phones.
- An action row or form right below a table has a gap; a checkbox label that wraps keeps its box
  on the first line; the device health line no longer breaks inside "wifi 36%".
- Native controls follow the flat design: progress bars (scan, prefetch, restore) are full width
  with the accent colour, job progress bars and rule chips are square, job cards have no shadow,
  a failed job's bar is a full danger bar, file inputs have a button like the others, and an
  unticked confirmation checkbox is outlined instead of struck by a red bar.

## 0.9.0 (2026-10-21)

### Added

- Devices: bulk "Back up" and "Restart" (admin) for the selected devices, or all (chosen
  explicitly, never implied). Offline devices are left out and listed. Both run as a
  transaction like "Send command": a result per device, "Retry failed", audit entries
  (`backup.bulk.start`, `command.bulk.start`). A backup starts at once; a restart sends
  `Restart 1` through the command service (policy, device lock, audit) after one
  confirmation that says the devices go offline briefly.
- **Experimental: not yet tested on a real device; default delivery stays pull; ESP8266
  refused.** OTA push upload as an optional delivery per transaction (update form, "More options",
  "Delivery"): tasmofleet uploads the image to the device's `/u2` instead of the device
  downloading it. ESP32 only; ESP8266 is refused with the reason until it was tested on real
  hardware (F-9). Guard runs before the upload, a lost reply is probed and never resent, and
  the device's OtaUrl is not touched. Default stays the download. New migration 0020.
- New design (the nav-patterns port of the Claude Design system): flat Modernist look with
  local Archivo fonts, light and dark themes that follow the system ("Auto"), a phone menu
  panel, breadcrumb trail, device tabs (Overview, Settings, Console, Backups), one Actions menu
  per table row, a fixed bulk bar with a "Clear selection" button, and a "Columns" button label.
  Applies to the Dashboard, Devices, Device detail and Firmware pages, and to System settings,
  Audit, Users, About, Setup, Login, Change password and the error pages; the other pages follow
  in the same release. Binding reference: `docs/spec/design-system.md` and the admin page
  `/styleguide` (every component and state, light and dark side by side).
- Devices: "Restart" per device (admin) in the row menu. It sends `Restart 1` through the same
  command service as the console (policy, device lock, audit) after one confirmation.
- Devices: a confirmation page for "Delete..." (`/devices/{id}/delete`), the no-JavaScript
  fallback of the dialog. Firmware: "Start update..." in a release's menu opens the update form
  with that release selected.
- Per-device Prometheus gauges while "Device labels in metrics" is on: `tasmofleet_device_up`,
  `_uptime_seconds`, `_wifi_rssi_percent`, `_wifi_signal_dbm`, `_power_watts`,
  `_energy_total_kwh`, `_energy_today_kwh`, `_energy_yesterday_kwh`, `_relay_on` and
  `_last_seen_timestamp_seconds`, labelled `device` and `id` (plus `channel` or `relay`). They
  come from the health cache, never from a device query during a scrape. The Grafana dashboard
  has a panel row for them; see `docs/metrics.md`.
- Devices: bulk "Send command..." (admin) for the selected devices, or all when none is
  selected. One command line, a Backlog included; the preview lists who gets it and who
  is left out (offline), names the consequence of destructive commands, and the send runs
  as a transaction with a result per device, "Retry failed" and an audit trail. The scope
  is chosen explicitly ("Selected devices" or "All devices", nothing preselected). Credential
  commands are not sent in bulk.
- Settings: "Keep the stored password if the broker changes" for the MQTT password.

### Changed

- The bundled decode-config is the upstream Ubuntu 24.04 build (newer Python runtime); the runtime image already had the required glibc
- System settings: seven tabs (Network, MQTT, Firmware, Discovery, Backups, Sign-in, Advanced)
  instead of a side list; "Test MQTT" and "Test discovery" are buttons of the settings form
  (they use only the broker or issuer fields and never save anything); the container-only
  settings are a fold in Advanced. Old `?section=` slugs fall back to the first tab.
- Audit: details open inline in a log box instead of a tooltip, "Clear the filter" sits in the
  filter bar, an empty result shows an empty state, and the pager is the same at every width
  (Previous, position, Next, page sizes; no First/Last/page numbers).
- Users: "Manage" is now "Actions"; proxy-header accounts are shown as display-only rows
  ("Managed by the proxy"); the step-up text mentions ending sessions only where it is offered.
- Setup: step 4 explains the prefilled networks and "Finish the setup" follows the last step.
- The forced password change has a "Sign out" button.
- Sign out moved into the account menu of the top bar. Proxy-header accounts show their name
  as plain text with a Sign out button. Updates menu: Transactions, New transaction, Firmware.
- Firmware page: "Refresh index" is the page action; the three newest releases are listed, the
  rest sit in an "Older releases" fold; the cached-files table drops the Release, Chip and
  SHA-256 columns (release and chip are under the file name). Delete confirmations use dialogs.
- The device list no longer reloads while a row menu or dialog is open or devices are selected.
- Design port, second part: the device pages (Settings, Console, Backups, Restore, Replace, Delete old
  backups, Changes), Add devices (scan, import), Policy, Policy rules, Make compliant, New
  transaction, Preview, Transactions, Transaction detail, Retry, Switch on/off and Send command use
  the new patterns: breadcrumb trail, device tabs, one Actions menu per row, the shared bulk bar,
  confirmation cards, dialogs instead of browser confirms (cancel transaction, cancel update, delete
  backup, delete rule). Policy: "Check now" is the page action, "Select all deviating" plus the bulk
  bar's "Make compliant" replace "Make all compliant" and "Make selected compliant". The update picker's
  "Select none" is the bulk bar's "Clear selection". The console history is a log box.
- Folds that hold what people come for (backups, state changes, transactions, cached files, policy
  rules) are open on a desktop and closed on a phone; secondary ones stay closed.
- Tables with fewer than two rows get no Columns button.
- Console and command policy ("admins may do everything", 2026-10-21): an admin can send
  any Tasmota command: no allowlist, no commands that are refused for everybody
  (Backlog, Rule, Timer, Script, sensor and driver commands, credential commands,
  SetOption85, Reset, WifiConfig, Upgrade, OtaUrl, ...). Destructive and lock-out commands
  (Reset, WifiConfig, firmware, Wi-Fi off, WebServer other than 2, IPAddress, Ethernet,
  Ap, Module, Template, credential commands, Restart other than 1) ask once and name the
  consequence; routine commands no longer ask. The confirmation does not need the command
  typed again. A manual `Status 0` is allowed with a warning; tasmofleet's own code still
  never sends it. Operators stay at read, power and Restart 1.
- TasmoAdmin web import needs no step-up and is available in header mode; the file names
  and counts of every check are audited.
- Changing the address or port of a device with a stored password is allowed for admins:
  the edit form warns that the password goes to the new address. Discovery offers "Update
  address" for such devices. An answer without the password is no proof of identity for a
  password-protected device, so the move always needs a second confirmation for exactly
  that address, which is audited as "MAC unverified"; another MAC stops it. The scan, MQTT
  announcements and imports still only propose.

### Breaking

- `TASMOFLEET_IMPORT_WEB_HEADER_MODE` is removed (no shim); the web import is always on.
- `Backlog`, executors and credential commands are no longer refused: rely on the admin
  role, not on the policy, to keep them away from people.

### Security

- Credential arguments are never logged: audit, history, transaction pages and errors show
  `Name ***`; a Backlog is logged part by part with each part redacted.
- A command transaction is sent as its creator's current role, checked before each step:
  a demoted, disabled or removed creator fails the step (audited); a retry is admin-only
  and runs as the retrying admin. A step found mid-send after a restart is not sent again.

### Fixed

- Devices: bulk "Back up" and "Restart..." are now buttons in the bulk bar and its Actions menu
  (admin, with the feature flags). The scope page pre-selects the picked devices and names
  them, and the backup result links "Transaction #N" as the primary action and lists the
  left-out devices with their reason (they are not part of the transaction).
- Policy: with a device's Details open the list no longer scrolls sideways on a phone; the
  findings wrap inside the card.
- Device page: a running backup says "A backup is running" instead of "being updated"; the
  retry page of a backup transaction has its own text and keeps the failure reason visible on a
  phone; long device names wrap on the bulk restart confirmation.
- Health: devices added by another process (for example `tasmofleet import` while the server
  runs) now show live state within one 5 s tick instead of after up to 30 s; the tracker checks
  SQLite `PRAGMA data_version` per tick and reloads the inventory only when it changed.
- Tables: a live list update no longer undoes a column width set a moment earlier (the save
  was still in flight) and keeps the keyboard focus on the resize handle.
- Tables: a live list update that arrives right after a resize handle got the keyboard
  focus, before the first arrow key, no longer drops the focus.
- Devices: the list no longer freezes while devices are selected: a live update is applied and
  the selection and bulk bar count are restored; with a row menu or dialog open the update
  waits until it closes.
- System settings and Setup: a connection test that ran and failed (MQTT, SSO discovery) is
  shown in the error notice, not the green success one.
- Device settings: Apply without a change shows "Nothing changed." as a neutral notice (HTTP
  200, not 422). The form that comes back is read from the device again, so fields the device
  did not report stay "not reported" and the change counter starts at zero.
- Device console history: the "Proxy" / "SSO" tag no longer overlaps the actor name (the
  hanging indent of the log was inherited into the tag).
- Device Backups tab: the page lists the snapshots (new "Snapshots" section) and the tab
  count is config dumps plus snapshots, so count and list agree.
- Phone row cards no longer hide what identifies a row: a discovery proposal keeps its name on the
  first line and shows MAC, topic, source and seen as labelled lines with Ignore and Add device on
  their own line; policy device names wrap instead of being clipped; cached firmware files show
  "Installed on" and "Needed by" before you delete one.
- Transaction pages: a job card no longer sets the page width. The one-line log summary
  (a whole `Status 2` reply) and the status line are ellipsized inside the card, so Cancel,
  Retry and the badges stay on screen at 1280 and 375 px.
- Devices list: a long device name wraps inside its cell instead of pushing the Actions column
  past the content edge; device chips in the rule editor wrap long names too.

## 0.8.1 (2026-10-21)

### Fixed

- Visual QA of v0.8.x, shared components and the dashboard, firmware, update and
  transaction pages:
  - Menus, row menus, the Columns panel, tooltips and dialogs have one border (3:1
    against the page) and one shadow that shows in the dark theme as well.
  - The automatic tooltip no longer copies the text of a menu or a button row into a
    bubble over the open menu, and the "Show or hide columns" bubble stays away from the
    menu it opened.
  - Cards keep their content 0.75rem below the title on the frame. On a phone a collapsed
    section is one header row with the chevron at the right, not an empty frame under a
    title; the chevron sits on the middle of the line (folds, About, transaction logs).
  - Row actions and the "Show older releases" switch stay inside their rows and centred;
    "Delete..." no longer covers the size of a cached file; checkboxes sit on the middle of
    their row; the Dashboard link of the phone top bar is centred like the other items.
  - Phone cards print no label line for an empty cell. The page scrollbar is always painted,
    so bars and backdrops reach the right edge.
  - Dashboard "Recent transactions": one row per transaction (target, device summary,
    state, started by) instead of one row per device; the target is the release alone.
  - Firmware: fleet counts say "N of M known devices can be updated (K unknown)"; unknown
    hardware is never "to update"; every release shows a figure that is true for it ("22 to
    update", "3 on this release", "5 older", "all 26 newer"); long changelog links wrap
    instead of widening the page; the Cached files table fits its card; lists of devices
    never start a line with a comma.
  - Update preview: a skipped device is neutral and not an error, "0 to update" has no
    success tick, and the power restore line no longer contradicts itself. The retry page
    words "nothing to retry" as a warning. Breadcrumbs sit under the title on every page.
  - Transaction page: the meta line breaks between its parts, queued jobs have a label on
    their log fold, device names are no longer cut in the middle of a word, the Cancel
    buttons of the phone cards line up, a log box shows whole lines.
- e2e: layout guards for the whole signed-in UI (controls inside their row, no overlaps,
  centred labels, no empty collapsed frames, equal button heights, legend spacing,
  delimited overlays) run in `ui-pages.spec.ts` at 375 and 1280, light and dark.
- Visual QA of v0.8.x, part B: the device, policy, audit, user, system and setup pages:
  - A path that does not exist, a 403 and the update pages of an installation without a
    firmware base URL answer with the app's own page (navigation, "Go to the dashboard",
    an explanation) instead of Go's plain "404 page not found". The "Import from TasmoAdmin"
    tab is hidden when the web import is off (header mode).
  - Devices: long names are cut with an ellipsis and never run under the power toggle at
    375; an empty inventory says "No devices yet" and offers Add devices; a filter without
    a match offers "Clear the filters"; an empty list is no table, so the header no longer
    stops short of the card edge; "Select all" is disabled with no rows.
  - Device detail: the Backups table has a real Actions column; on a phone a backup card
    keeps its note and puts Download, Restore and Delete on a line of its own; the header
    buttons share the width; "Compare and restore" is a button. "decoder outdated" is
    explained, the "Pick a date" page has a form, and the drift page offers "Try again".
  - Restore, replace and delete-old-backups: the confirmation box shares a line with its
    sentence, a missing tick is shown at the box, advisories start with a capital, a running
    job is no green success box and has a progress bar, the "Open the device" link no
    longer wraps in a column.
  - Policy and rules: Note folds and status folds no longer overlap their neighbours at
    375, rule cards show their findings, names are cut with an ellipsis, a device with
    unknown values says so next to "N to fix", the empty rule table says "No rules yet", the
    doubled parentheses are gone, the editor's device list shows that it scrolls.
  - Audit: full timestamps and device names fit at 1280; the phone cards keep their user and
    target readable; an empty filter result offers "Clear the filter" and has no pager.
  - Users: the table uses the page width, "Last login" says "ago", the Actions column and its
    label appear only when actions are unlocked, and the step-up text lists what it unlocks.
  - System settings, setup, About: the save hint has room beside the button, the setup
    steps say "(optional)", the Finish button is outside step 4, and the effective
    configuration prints lists and durations for people and tells unset from masked values.
  - Second QA pass: disabled buttons no longer show an endless busy spinner (only a running
    request does); "Switch on/off selected" is off without a selection; the per-release Fleet
    cell on Firmware names unknown devices ("3 to update · 7 unknown"); the drift throttle
    notice is info, not a success box; policy rule rows no longer jump when their menu opens
    and version notes stay readable at 375; menu entries are 40px touch targets; "Old
    credentials come back" and "The old device must stay switched off" are warnings.
  - Users: an admin can no longer disable, delete or lower their own local account (the
    server refuses, audited as denied; the own row has no Manage menu). Demoting the last
    admin stays forbidden.

## 0.8.0 (2026-10-20)

### Added

- Users page (`/users`, System menu): every principal in one list. Local accounts and the
  SSO and proxy-header users seen at sign-in, each with display name (with the
  anti-spoofing suffix when names clash), method, role (for SSO the role of the last
  sign-in, which still comes from the IdP groups), last login and live sessions. The list
  needs no step-up; only changes do. Local accounts are managed on the same page (create,
  role, reset password, disable, enable, delete). SSO users get "End sessions", which
  signs out exactly that user. OIDC admins confirm with the IdP step-up and may now manage
  local accounts; header admins have no step-up and see the page view only (migration
  0016 `principal_logins`: role and last login per principal).
- Replace device: after a hardware swap, a wizard starting from the dead entry puts its
  newest (or a chosen) backup onto new hardware and lets the entry take over the new
  MACs in one transaction. Candidates are devices that are online, inside the device
  networks and bound to no entry; the chip family must match (final), a firmware major
  change needs a tick, the preview shows what the dump sets (hostname, static IP, MQTT
  topic and client, Wi-Fi names, template), and it refuses while the old device still
  answers. The new hardware is backed up first; name, tags, notes and history stay, the old
  MAC goes into the audit (migration 0017 `replace_device`). See docs/security/restore.md (R18-R22).
- Backups: delete a single backup (admin, confirmation, audited; the device's newest backup
  gets an extra warning) and "Delete older than..." per device with a preview of what goes.
  Restore is a button in the backup list and on the device page.
- Policy page: "Make compliant" per device and "Make all / selected compliant" (admins only).
  A preview lists the exact commands per device. Only deviations whose value was read live
  become commands; unknown and backup-only values are listed and skipped, and the ESP32
  exception of the rules applies as on the page. No confirmation tick: preview, then Apply.
  It runs as a transaction like an update (progress per device, "Retry failed", the
  parallelism setting): the commands go to each device batched with Backlog, followed by
  exactly one SaveData (none extra when the batch contains SaveData or a setting that
  restarts the device, which saves by itself), no restart otherwise. Afterwards the values
  are read back and the policy page shows the new state. Devices that are locked or have
  a running job are skipped with the reason. Every change is audited
  (`policy.fix.start`, `policy.fix`). Needs the same job engine as updates, so it is
  available when the firmware server is configured. Migration 0018 `policy_jobs` (job kind
  and commands).

### Changed

- The bundled decode-config is the upstream Ubuntu 24.04 build (newer Python runtime); the runtime image already had the required glibc
- Restore needs no password step-up any more. One confirmation names every risk (restart,
  replaced configuration, old credentials, firmware major change, unchecked chip family);
  the live checks run before the page is shown, and a refused restore shows no form.
  **breaking** for scripts: `POST /backups/{id}/restore/stepup` is gone.
- Restoring a device whose MAC was never stored reads the live MAC and stores it instead of
  refusing.

### Breaking

- `/admin/users` moved to `/users`, the account actions to `/users/local/{name}` and
  `/users/stepup`; the old routes are gone without a redirect.

### Security

- Local account management is no longer restricted to local admins: an OIDC admin who
  re-authenticated at the IdP (5 minute step-up) may manage local accounts. Every change
  still needs a step-up, the "last admin" rule and the forced password change are
  unchanged, and header principals cannot change anything.

## 0.7.0 (2026-10-20)

### Added

- Custom firmware: admins upload their own `.bin` or `.bin.gz` on the Firmware page (label,
  numeric version, build name). The chip family comes from the image header; safeboot,
  factory and full-flash images, unknown chips, corrupt files and files over 4 MiB (ESP8266)
  or 8 MiB (ESP32) are refused. An upload is identified by its SHA-256, so it may carry the
  same version as an upstream release (devices fetch it from its own URL); the same file
  twice is refused. Uploads appear on the update page as "custom: label (version)", never
  preselected, and pass the same chip-family guard; ESP8266 uploads are staged through a
  minimal image borrowed from upstream. Upload, refusal, use and delete are audited
  (migration 0014 `firmware_custom`, `target_custom` on jobs). See
  docs/security/custom-firmware.md.
- Sorting for the remaining tables: transactions, firmware releases and cached files,
  policy devices, settings, rules and versions, discovery and users. Typed keys (versions
  as versions, addresses as addresses, times as times), a header link per column, the
  choice saved per user like on devices and audit.
- System menu: "Users" entry for admins.
- (i) help: long explanations move into a tooltip next to a short label or intro line.

### Changed

- The bundled decode-config is the upstream Ubuntu 24.04 build (newer Python runtime); the runtime image already had the required glibc
- One page header on every signed-in page: the title row is as tall as a button, so the
  title no longer moves between pages; the way back (crumb) sits under the title.
- One card component: the title sits in the frame (like a fieldset legend) on every
  card; plain sections of the dashboard, setup, backups and users are cards now.
- Badges: the icon has its own space before the text everywhere.
- Tooltips explain and never list data: at most 160 characters (also enforced on the
  server by the `tip` template function for titles that carry data), one or two short sentences; the "Refresh identity"
  button lost its tooltip.
- Shorter intro lines and labels with the rest in an (i) tooltip (transactions, console,
  import, firmware prefetch and delete, retry, setup, device form, about).
- Device settings page: full width, one card per group in two columns from 72rem, a compact
  label/value grid with the help in an (i) tooltip, sticky jump links and Apply bar. The intro is
  "Applied immediately and saved to the device once."
- Update options: one select "Power after update" (Restore lights, Restore lights and relays,
  Leave as is) replaces the two power checkboxes, so the meaningless combination cannot be sent.
  The variant override and the discovery address change no longer need a confirmation checkbox
  (the preview shows the variant, the server probes the MAC itself).
- Cached files: row checkboxes with "Select unused" and "Delete selected" replace "Delete all
  unused"; the device column is now "Installed on" (informational) and the new "Needed by" names
  the pending or running transactions. A needed file cannot be selected, and the server refuses it
  too. Uploads are never part of a bulk delete. **Breaking:** the routes `GET/POST
/firmware/unused/delete` are gone (`POST /firmware/delete-selected` replaces them).
- Audit log: Result is a status badge only (ok, failed, refused); the new Summary column (at most
  40 characters, full text in the tooltip) is written per action type and never repeats Action or
  Target; actions and targets read as names. Starting a transaction is audited (`transaction.start`).
- Policy page: summary chips (deviating, compliant, not checked) at the top filter the device
  table; then Rules, then Devices. A device whose only issue is a value that could not be read counts
  as "not checked", not "to fix".
- Page intros are one line and labels at most six words on the settings, update, firmware, audit,
  policy, system settings and discovery pages; the explanation moved into (i) tooltips.
- System settings: the button name and the scopes no longer need a step-up; everything that decides
  who signs in or with which rights still does. Values typed before a step-up come back afterwards.
- Principals: users are shown by the display name captured at sign-in ("alice" with an SSO badge,
  "admin (local)", system actors with their own badge, the full subject in the tooltip) in the audit
  log, the console history, transactions, restores, scans, prefetch runs, custom uploads and policy
  versions. Names that two users share, or that look like a system actor or a local account, are
  shown with the start of the subject; the audit user filter accepts the name and asks when it is
  ambiguous (migration 0015 `principals`).

### Security

- A user cannot pass as "System", "Discovery" or "admin (local)" in the audit log by choosing that
  display name: such names are always shown with a subject suffix (docs/security/system-settings.md,
  docs/security/discovery.md mark the superseded rules).

### Fixed

- Import page: the key-file label points at its file field again, not at the (i) button.

## 0.6.2 (2026-10-20)

### Added

- Discovered list: "Show ignored" with "Un-ignore" for dismissed devices.

### Changed

- The bundled decode-config is the upstream Ubuntu 24.04 build (newer Python runtime); the runtime image already had the required glibc
- Identity rule (spec 11.1): a device is identified by its set of MACs (Wi-Fi plus
  Ethernet where present; migration 0013 `device_macs`, seeded from the existing MAC).
  Discovery, the MQTT known-device index, import, restore and OTA checks match any MAC of
  the set. No automatic path changes the set.

### Fixed

- Discovery no longer treats inventory devices as changed: a stored hostname that resolves
  to the discovered IP is a no-op, a hostname is never replaced by an IP, and an address
  change of a device with a password is a suggestion ("Known device - address changed" with
  "Update address" for admins, or "Dismiss"), not an update. The scheduled scan wrote 255
  refused `device.upsert` audit rows; no-ops now write none and a refused attempt is audited
  at most once per device and day (in memory, so a restart may add one).
- Credentials mean a non-empty password. A web user without a password (all TasmoAdmin
  imports) is loaded as "no credentials", dropped on TasmoAdmin import and when a device is
  saved; the stored `http_user` values are not deleted by the migration. Such devices follow
  DHCP changes again and no longer block moves.
- The Discovered list never lists a device whose MAC is in the inventory as new.

## 0.6.1 (2026-10-20)

### Fixed

- Tooltips: hovering a page no longer copies the whole page text into a tooltip (only cut-off
  table cells get their full text), the browser no longer shows a second, native bubble next
  to the tooltip, and every tooltip is capped at 160 characters. The resize handle is gone
  from the last column and from trailing pinned columns.

## 0.6.0 (2026-10-20)

### Added

- Devices: separate **Uptime** and **Wi-Fi** columns (compact "12h 55m"; signal bars with
  the percentage, dBm on the tooltip) and a hidden-by-default **Last restart** column,
  all in the Columns menu. The Status cell shows MQTT and HTTP per channel ("MQTT ✓ / HTTP –")
  with the last contact of each on the tooltip (the health tracker now keeps the last MQTT
  and HTTP contact separately; the health state itself is unchanged).
- Sortable columns in the shared table component: a header click sorts ascending, the next
  descending (arrow, `aria-sort`). Server-side through `?sort=&dir=` (works without script,
  keeps filters and paging), typed keys (numbers, durations, times, semver-aware firmware
  versions, IP addresses, status by severity), the last sort is saved per user and table.
  On the Devices and Audit tables.
- Columns: double-click (or Enter on) a resize handle fits the column to its widest
  content, capped at 40 characters; saved like a manual resize.
- Columns: reorder by dragging a header or with the move buttons of the Columns menu; the
  order is saved per user and rendered by the server; the selection column stays first and
  Power and row actions stay last. "Reset to defaults" restores the order.

### Changed

- The bundled decode-config is the upstream Ubuntu 24.04 build (newer Python runtime); the runtime image already had the required glibc
- Device settings: the "flash wears out" confirmation and the "Write to flash now" box are
  gone. Applying always ends with exactly one `SaveData` write (so it works with SaveData 0),
  skipped only when a restart or a SaveData change saves anyway; the page says "Saved to the
  device once". The old confirmation decision is marked superseded in the security docs.
- Header tooltips of every table are one short sentence saying what the column shows; the
  other tooltips are shortened. Tooltips have their own layer: at most 32 characters wide,
  normal line height, contrast of at least 7:1 in the light and the dark theme.
- Relative times are compact everywhere ("now", "45s", "5m", "2h", "3d"), the full
  timestamp is on the tooltip; the "seen" prefix is gone where the column says it.
- The Columns button sits in the table toolbar (right end, same height as its buttons), or in
  a bar of its own above tables without a toolbar.
- The Devices "Vitals" column is split into Uptime and Wi-Fi (saved layouts of the old column
  fall back to the defaults for it).

### Fixed

- Phone: on the Devices list the power toggle and the selection box lay partly outside their
  row (a negative margin grew the 40 px target beyond the row). They are centred on the whole
  two-line row now and always inside it; no row action uses a negative margin any more.

## 0.5.0 (2026-10-20)

### Added

- Table columns on every data table: resize by dragging the header edge or with the
  keyboard (arrow keys, Home resets a column), show or hide columns in a Columns menu,
  Reset to defaults. Saved per user on the server (migration 0012 `user_prefs`, endpoint
  `POST /prefs/{key}`), so they follow the user across browsers and sign-in modes; the
  layout is rendered into the HTML, so the page does not jump. The page size of paged
  tables (25/50/100) is saved with them. Desktop layouts only; phones keep the dense list.
- Tooltips: status badges, family and scope chips, relay buttons, update options and
  counters explain themselves (the Stale hint names the configured threshold); a value a
  cell cuts off shows its full text on hover or focus; every system setting has a help text.

### Changed

- The bundled decode-config is the upstream Ubuntu 24.04 build (newer Python runtime); the runtime image already had the required glibc
- UX sweep: one vocabulary ("Transaction", "prefetch",
  "Users"; audit targets read "transaction #3" and device names, as links); plurals agree
  ("1 deviation"); setting labels no longer show raw backticks; durations read "6h", not "6h0m0s".
  Phones: every button, summary, link in a row, toggle and checkbox is a 40 px touch target.
  Users and Change password are part of the app (navigation, sign-out); only sign-in and the
  forced first password change stay centred. Device page: Console, Settings and Edit in the header,
  Delete in its own section. Device settings: jump links, changed fields marked, sticky Apply bar.
  Firmware releases: the changelog is the release link, "Prefetch for my fleet" shows only where
  files are missing. Policy: devices first (those to fix on top, unchecked ones folded), rules below.
  Rules: "Add rule" opens the editor above the table with the name focused. Update: sticky
  "N selected / Preview" bar, shorter policy options, the variant confirmation only with a variant.
  Transaction page: target, starter, start and duration; only non-zero counters. Setup: the
  networks banner is a warning and no longer links to the setup from the setup.
- Phone: tabs (add devices) and the settings sections are one select instead of wrapped
  chips (the links stay without script); a transaction card opens as a whole; cached
  firmware files show a short hash with a copy button; sizes ("6.5 KiB") never wrap.
- The streamed tables (prefetch files, scan results) use the saved column layout too.

### Fixed

- The audit target filter treats `batch:N` and `transaction:N` as one subject, so the
  history from before the rename is found (the rows themselves are not rewritten).
- Setup uses the same device-networks field as System settings; the users table and the
  new-user card have one width; a device's state-change list no longer repeats the source.
- Bulk "Switch on/off selected" were clickable with nothing selected; they stay disabled until a device is
  selected. A failed local sign-in keeps the username and puts the cursor in the password field. A
  backup whose snapshot is incomplete shows a warning badge. Deleting a local user also deletes its
  interface preferences (`user_prefs`).

## 0.4.0 (2026-10-19)

### Changed

- The bundled decode-config is the upstream Ubuntu 24.04 build (newer Python runtime); the runtime image already had the required glibc
- One sign-in page: `/login` shows a "Sign in with <name>" button (OIDC) and the local username/password
  form side by side. The browser goes straight to the IdP only when OIDC is the only method (local
  sign-in off or no local account). The button name is the new sign-in setting `OIDC_DISPLAY_NAME`
  (default "Single sign-on"; any provider). `GET /login/sso` starts the OIDC flow; `GET /login/local`
  redirects to `/login`. In header mode, visitors the proxy did not identify get the local form too.
- Phone density (below 48rem): tables become compact list rows of at most two lines with one
  actions menu per row instead of stacked label/value cards, on devices, device detail, firmware,
  policy, the rules editor, transactions, the update picker, audit, the system settings and about
  pages. Long sections are folded by default (cached files, state changes, update history, backups,
  rule notes, the scope groups of the rule editor, per-device findings, import, setup steps 2 to 4,
  filters, more update options); the audit log shows 25 events with a "show more" toggle. Primary
  actions sit in a bar fixed to the bottom of the screen (device, rule editor, update preview,
  setup). With the realistic seed every page's main view is about two screens or less (was up to
  15). Wide screens are unchanged except as listed under Fixed.
- One pager for paged tables (the audit log now): first, previous, a window of page numbers,
  next, last, "Page X of Y, N events" and a page size of 25, 50 or 100 (`per` parameter, default 25) on wide screens; previous, "X / Y", next on phones. Plain links, filters stay in the URL.
- Audit log: the Details column is a small button; hovering or focusing it shows the JSON as a
  tooltip, clicking expands the full row (the whole Result text and the JSON). Result is the wide
  column and wraps (three lines at most, full text in the title).
- Devices table (1280 px and wider): Name is a fixed column of about 22 characters (longer names
  are cut, the full name is in the title), Status, Family and Firmware are compact, Address is cut
  with a title, Vitals takes the rest and does not wrap, Power has a fixed width.
- `/policy/rules` uses two columns only from 88rem; narrower, the rules and versions tables stack
  (side by side they were wider than a 1280 px window).

### Fixed

- `/policy/rules` was 668 px wide on a phone and 1807 px wide on a desktop: the versions table
  showed a full 40-character identifier (the user of a version, or one quoted in its note) that
  cannot wrap. Such tokens now show their first 8 characters with the full value on hover.
- The navigation row was 5 to 15 px wider than the screen on every phone page (the last group's
  menu button ended at 381 px of 375). It uses less padding and wraps instead of overflowing.
- An opened audit entry could not be closed again: its only child was hidden, so the summary had
  no height. The summary now always shows "Details".
- Fixed action bars on phones no longer cover the last control of the page (bottom padding).
- `/devices` between 768 and 1152 px was up to 280 px too wide (Power column): the Family and
  Vitals columns give way and cells wrap there.
- The overflow e2e check never saw any of this: it compared `scrollWidth` with `innerWidth`, which
  includes the scrollbar (`html` reserves its gutter), so 9 to 15 px of real overflow passed; it
  measured before the fonts loaded, had no 40-character identifiers in its data, and never looked
  inside the navigation row. It now measures against the visible width with zero tolerance after
  `document.fonts.ready`, seeds policy versions with real 40-character hashes, opens the
  navigation menus and fails when the navigation row scrolls inside itself. A new e2e spec
  asserts every page's height budget on the realistic seed.

### Breaking

- **breaking**: the direct admin listener is removed (decision 2026-10-19): `ADMIN_LISTEN`, `ADMIN_NETWORKS`,
  `ADMIN_TLS_CERT_FILE`, `ADMIN_TLS_KEY_FILE` and `ADMIN_TLS_SANS` no longer exist, nor does port 8443 of the
  Unraid template, the `tasmofleet tls fingerprint` command, the `__Host-tasmofleet-admin*` cookies and the
  audit `via: admin-listener` tag. A variable that is still set is ignored with one warning per key at start
  (no crash, data untouched). Break-glass is a local admin on the normal login page plus
  `tasmofleet user passwd`; the only protection is the existing login rate limiting, which no longer has
  an `ADMIN_NETWORKS` exemption. Remove the variables and any firewall rule for 8443. Sessions of the
  removed listener are deleted by a migration; `<DATA_DIR>/tls/admin/` (its certificate) can be deleted. See `docs/runbooks/emergency-access.md`.

## 0.3.2 (2026-10-19)

### Fixed

- With a stored MQTT broker, `/`, `/devices` and `/about` could hang forever after start (v0.3.1): the
  health service asked `mqttbus.Switch.Enabled()` under its own lock while `Switch.Replace` held the
  switch lock across the new connection's retained-message replay into health. `Enabled` is now
  lock-free and the switch no longer holds a lock while calling the connection or handlers.

## 0.3.1 (2026-10-19)

### Fixed

- After a restart, MQTT devices showed Online but without uptime, Wi-Fi and power until their next
  tele/STATE (up to one TelePeriod): a retained LWT made them look healthy, so no poll ran. A device
  that is alive but has no state snapshot now gets one `Status 11` fetch at once (paced to the poll
  concurrency per tick, retries spaced by a minute; never `Status 0`).
- Phone layout: `/policy` (the "Applies to" chips did not wrap), `/firmware` (device link lists in
  the cached-files table made the page twice as wide) and `/policy/rules` no longer scroll
  sideways. A scope that covers a whole chip family reads "ESP32 (all variants)" / "ESP8266" on the
  policy page and in the rules editor. On phones the release list shows the newest three releases
  with one actions menu per row and a "Show older releases" toggle; desktop is unchanged. The
  policy page has a prominent button to the rules editor.
- The navigation dropdown of the last group opens to the left, so it cannot leave the screen; the transactions table scrolls inside its card when it is wider than the space.
- The overflow e2e checks now run on realistic data (27 devices, 10 releases, cached files, the ESP32
  exception rule, audit entries, a retried transaction) and report the widest elements.
- The one-time legacy import now also imports `TASMOFLEET_MQTT_USER` and `TASMOFLEET_MQTT_PASSWORD`
  when they are separate variables (they were dropped, so MQTT connected without credentials);
  the password stays sealed and bound to the broker. `tasmofleet settings import` help now says
  that a running server applies the file only after a restart.

## 0.3.0 (2026-10-19)

### Added

- First-run setup: device networks, MQTT, SSO pointer and a scan; a banner while no device networks are set.

### Changed

- The bundled decode-config is the upstream Ubuntu 24.04 build (newer Python runtime); the runtime image already had the required glibc
- Settings apply live: device networks, MQTT broker, backup retention, update engine and health intervals need no restart.
- The live-check poll interval is the system setting `POLICY_LIVE_INTERVAL` (default 1h, 0 = off).
- Step-up on the System settings page is limited to the sign-in settings; routine settings (device networks,
  MQTT, firmware, retention) no longer ask (proportionate security, docs/security/system-settings.md).

### Fixed

- The one-time import of legacy environment settings is performed by `serve` only; CLI commands
  (`settings`, `user`, ...) no longer set the import marker, so a CLI run before the first start
  (possibly with another environment) cannot silently drop the legacy settings.

### Breaking

- **breaking**: operational environment variables are removed: `DEVICE_NETWORKS`, `FIRMWARE_BASE_URL`,
  `FIRMWARE_SOURCES`, `FIRMWARE_ALLOW_SINGLE_SOURCE`, `FIRMWARE_REFRESH_INTERVAL`,
  `FIRMWARE_KEEP_RELEASES` (was unused), `OTA_*`, `BACKUP_*`, `POLL_INTERVAL`, `TELEPERIOD`, `MQTT_*`,
  `DISCOVERY_*`, `METRICS_DEVICE_LABELS`, `AUDIT_RETENTION`, `POLICY_RULES`. They are settings of the System
  settings page now. On the first start of this version a variable that is still set is imported once into
  the database (only if the database has no value for the key, with a warning per key; credentials in
  `MQTT_URL` move to the sealed password; `POLICY_RULES` becomes the first managed rule version) and
  ignored afterwards, so remove them from the container configuration. `tasmofleet settings export|import <file>`
  moves settings and policy rules as JSON.
- **breaking**: `AUTH_MODE` defaults to `local`, and without `TRUSTED_PROXIES`, certificate or
  `ALLOW_INSECURE_HTTP` the server serves a self-signed certificate (`LISTEN` defaults to `:8443` then). A fresh
  container needs no configuration. The sign-in settings (`AUTH_MODE`, `OIDC_ISSUER`, `OIDC_CLIENT_ID`,
  `OIDC_CLIENT_SECRET`, `OIDC_SCOPES`, `OIDC_*_CLAIM`, `ADMIN_GROUPS`, `OPERATOR_GROUPS`) can be edited on the
  System settings page (step-up, "test SSO"); the environment still wins and then locks them.
- Without `DEVICE_NETWORKS` the server starts and contacts no device.
- Policy rule editor rebuilt: the rules are a table (setting with its label, expected value, scope chips,
  severity, live findings count) with an editor panel for one rule at a time and the versions beside it.
  The expected value uses the control of the setting (dropdown, on/off, number with range, text), the scope
  uses chips from the known chip families and the inventory's tags and devices, and a live preview says how
  many devices the draft would flag. **breaking**: `POST /policy/rules` (save the whole list) is replaced by
  `POST /policy/rules/save` and `/delete` for one rule; importing JSON now compares with the saved rules and
  needs a confirmation step instead of loading into the editor.

### Security

- MQTT broker URLs with `ws://` or `wss://` are refused (live connection, connection test and
  settings validation): paho dials them outside the address filter, so they bypassed the
  always-blocked ranges. Use `tcp://` or `ssl://`.

## 0.2.0 (2026-10-19)

### Added

- Policy checks read live device values first (side-effect-free queries, hourly jittered
  poll, MQTT stat updates); backups are only a labelled fallback.
- Devices: bulk switch on/off for selected devices (confirmation for more than one,
  per-device results).
- Audit log with filters, paging and expandable details; firmware release dialogs;
  guided update page; system settings in sections.

### Changed

- The bundled decode-config is the upstream Ubuntu 24.04 build (newer Python runtime); the runtime image already had the required glibc
- Navigation grouped (Devices, Updates, System menus); one wide page container; stable
  device table and relay switches; static assets are cache-busted.
- Raw HTML in release notes is dropped instead of being shown as text.

## 0.1.0

From this release on tasmofleet follows SemVer (see CLAUDE.md, "Releases").

### Added

- System settings page (`/settings/system`, admin): operational settings stored in SQLite
  (migration 0010), environment values lock their field, bootstrap/security settings stay
  environment-only, many settings apply live (docs/security/system-settings.md). New keys
  `DISCOVERY_MQTT`, `DISCOVERY_SCAN`, `DISCOVERY_SCAN_INTERVAL`, `DISCOVERY_SCAN_CIDRS`.
- Policy rule editor (`/policy/rules`): structured rules with name, severity, tag/device
  scope, preview, versions, diff, revert, JSON import/export.
- Firmware page: release changelog, fleet coverage per release, recommended release,
  prefetch for the fleet, delete one or all unused cached files.
- Transaction retry: retry all failed/cancelled devices of an update or a selection; the
  new transaction links to the original (migration 0009).
- UI design pass: design system, status badges with text and glyph, stacked tables on
  phones, bulk selection, calm transaction page with step bar, `/transactions` list.

### Changed

- The bundled decode-config is the upstream Ubuntu 24.04 build (newer Python runtime); the runtime image already had the required glibc
- `/jobs` is replaced by `/transactions` and `/transactions/{id}`.
- The policy view and its navigation entry always exist (empty state without rules).

### Fixed

- Power toggles and console commands could run during `restore_power`; it now counts as
  an active OTA state for the device lock.
- A retry restores the device's original OtaUrl, not the tasmofleet URL left by the
  failed attempt.
- Direct ESP8266 plans record the minimal artifact they cache.

### Breaking

- Editing a device so that its address or port changes while the stored device password
  stays is refused: type the password again or remove it. Changing the MQTT broker needs
  its password again; an environment `MQTT_PASSWORD`/`MQTT_URL` locks both.
- `DEVICE_NETWORKS` may now come from the stored settings; the start still fails if the
  effective configuration has none. More keys are validated (`FIRMWARE_SOURCES`,
  `MQTT_URL`, `POLL_INTERVAL`/`TELEPERIOD` >= 1s, `AUDIT_RETENTION` >= 24h,
  `BACKUP_INTERVAL` 1s..1m).

### Security

- Stored MQTT password is bound to its broker address and never sent to another one.
- Release-note links only to an allow-list of hosts; hostile Markdown is rendered as text.

## 0.0.6

- **breaking**: CLI `tasmofleet admin set-password|delete` removed. Use
  `tasmofleet user passwd --create --role admin <name>` (also promotes an existing user
  for recovery) and `tasmofleet user delete <name>`.
- OTA power restore after an update: lights by default, relays opt-in per batch, never
  switches anything OFF, fails closed (migrations 0007, 0008; `OTA_POWER_MAX_AGE`).
- MQTT broker classification per device (migration 0006).
- mqttbus: one canonical device key; discovery topics decode only with the canonical
  upper-case MAC (docs/security/mqtt-ingest.md Q11/Q12).
- Address display unified (`internal/netaddr`).

## 0.0.5

- Discovery: MQTT candidates, HTTP autoscan, confirm new address (migration 0004).
- Console and power toggle; command policy is an allowlist.
- Backup diff and one-time-token restore (migration 0005).
- One device lock across restore, OTA, settings and console/power.
- Hardened MQTT ingest; audit `via` tag for the admin listener.

## 0.0.4

- Direct HTTPS admin listener for emergency access (`ADMIN_LISTEN`, `ADMIN_NETWORKS`;
  migration 0003).
- Firmware index refresh at start and periodically (`FIRMWARE_REFRESH_INTERVAL`).
- Branding, settings editor and policy view, TasmoAdmin web import, OIDC step-up.

## 0.0.3

- Firmware index parses the real ota.tasmota.com listing and GitHub index (OTA in 0.0.2
  found no files); factory images refused; minimal image always cached.
- OTA and backup integration suites; MQTT upgrade hints; batch cancel.

## 0.0.2

- OTA UI, standalone mode (`AUTH_MODE=local`, local accounts, self-signed TLS), OIDC
  group re-check (migration 0002 ends existing sessions).

## 0.0.1

- First walking skeleton: inventory, health, backups, OIDC/header/local login.
