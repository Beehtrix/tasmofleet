---
section: Added
user: Simple mode, a lighter TasmoFleet for everyday use, switched with one button under Settings, General.
---
Simple and Full mode (#1051): Simple hides Policy, TasmoFleet backup, the Audit log, the Sign-in and Advanced settings tabs, the Roles card of Users and the policy words on the dashboard, the device list and the device page; Full shows everything. The mode only hides: every page still opens by its address and every check (update locks, the chip-family check, CSRF, sign-in, secret masking) works the same. A new installation starts in Simple when its setup is finished; an upgraded one stays in Full. The Mode card at the top of Settings, General switches at once, and `TASMOFLEET_UI_MODE` (`simple` or `full`) fixes the mode instead. Reset settings brings Full back.
