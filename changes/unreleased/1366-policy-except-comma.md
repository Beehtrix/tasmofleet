---
section: Fixed
user: A device name with a comma can be added as one policy exception.
---
A device whose name contains a comma (for example "Lamp, left") can now be added to the exceptions of a policy rule as one exception: picking it from the list, or pasting the exact name and pressing Enter or leaving the field, adds one exception with the exact name instead of two exceptions "Lamp" and "left", which wrongly exempted other devices or tags with those names. Any other text still separates exceptions at commas, and the exceptions field without JavaScript still splits at commas (#1366, thanks @Beehtrix)
