---
section: Fixed
user: A device name with a comma can be added as one policy exception.
---
Picking a device whose name contains a comma (for example "Lamp, left") from the exceptions list of a policy rule now adds one exception with the exact name instead of two exceptions "Lamp" and "left", which wrongly exempted other devices or tags with those names. Typing still separates exceptions at commas, and the exceptions field without JavaScript still splits at commas (#1366)
