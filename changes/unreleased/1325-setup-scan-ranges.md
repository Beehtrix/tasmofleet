---
section: Fixed
---
The first-run setup no longer suggests a network its own scan cannot cover. A container on Docker's default bridge was offered the bridge's /16 with "Scan these networks" ticked, and Finish then scanned nothing and said nothing. The setup now suggests only private networks of /22 or smaller (a bridge from a custom address pool of that size can still be suggested), leaves the field empty and the scan box unticked when there is nothing to suggest, and refuses a range above /22 at the field when the scan is ticked, before anything is saved (#1325). The Docker hint now also says to use your container's name if you named it differently.
