## Resolved (fixed in this session)
- [x] Auto Provisioning Username/Password Missing → added to copyKeys
- [x] Country defaults to Bosnia → normalizeValue expanded
- [x] Call Groups / Pickup Groups → added callgroups + pickupgroups to copyKeys
- [x] PSTN Numbering Mode → added pstn_mode + pstn_national_prefix + pstn_international_prefix
- [x] Voicemail From Email → already in copyKeys (vm_email_from)
- [x] Default Extension Location (remote) → already in copyKeys (default_location)
- [x] Show Advanced Options by Default → added show_advanced
- [x] Tenant to Tenant Calls → enabletcalls in copyKeys, normalizeValue handles word→0
- [x] General Settings word values (0/1/2 mapping) → normalizeValue expanded
- [x] Call Recording Settings weird → added recordcalls, record_type, record_hold

## Remaining Deployment Gaps
### Must-Have
- [ ] Operation Times (7 API endpoints, zero coverage) — blocks business hours
- [ ] License refresh (pbxware.license.refresh + license.info + license.last_refreshed)
- [ ] Extension edit helpers: set UAD type, auto-provisioning toggle, MAC address
- [ ] Extension SSO toggle (per-user sso enable via ext edit)
- [ ] CSV import TUI wizard (CLI works, TUI is a TODO stub)
- [ ] DID import TUI wizard

### Nice-to-Have
- [ ] SMS trunk/tenant assignment
- [ ] Service plan assignment to extensions
- [ ] Greeting file management (file upload - may not be API)
- [ ] Conference Group (not in PBXware API)
- [ ] BLF key programming (may be UAD template level)