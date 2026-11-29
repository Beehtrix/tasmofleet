---
section: Changed
user: Adding a user keeps what you typed when TasmoFleet asks for your password first
---
Users: "Add user" is a button that always sends the form. When the admin's confirmation is due, the add page comes back with the values kept (never a password) and the "Confirm it's you" dialog open; after a local password confirmation the form is ready to send (an initial password is typed again), after an SSO re-authentication it comes back empty. Behind a header-authenticating proxy the add page shows why it is view only and "Back to users", no form. The field is "Display name" on every page, and the users list's second line shows the username and the email only where they add something, no bare dash (#1148)
