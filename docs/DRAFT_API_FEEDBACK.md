# Draft: PBXware REST API — Request for Automation Guidance

**To:** Bicom Systems — PBXware Engineering / API Team
**From:** [Your Name / Company]
**Date:** March 27, 2026
**Subject:** REST API — Gaps Preventing Full Tenant Automation

---

Hi team,

We're building automated provisioning tooling against the PBXware REST API and have been referencing the Postman collection on your GitHub (`PBXware-API-Documentation`, last updated March 2025). We've gotten the core tenant/extension/DID provisioning working well, but we're hitting a wall when it comes to configuring the full feature set that's available through the web portal.

**The core question:** Is there updated API documentation (beyond the GitHub Postman collection) that covers the full feature set available in the web portal? Or is the REST API intentionally a subset of what the portal can do?

We ask because we're running into several categories of issues that suggest the REST API's data model doesn't align with the portal's, and we'd love guidance on whether we're missing something or if these are known limitations.

---

## What We're Running Into

### 1. Fields the Portal Configures That the API Silently Ignores

We can set these in the web portal, but when we send the same fields to `tenant.edit` via the REST API, we get a success response — yet the settings don't actually apply. Example fields:

- `tr_enable` / `tr_default` (Transcription)
- `ecn_enable` / `ecn_dest` (Emergency Call Notification)
- `enable_dsm` (Directory Sync)
- `stir_shaken_call_filtering` / `drop_calls_statuses`
- `tfa_expiry_time` / `tfa_max_inactivity` / `ext_force_tfa_osc` (2FA settings)
- `enable_tts`, `hide_ip_address`, `page_dnd_enabled`, `pass_pai_header`

There are ~25 fields total like this. The tricky part is the API returns `{"success":"..."}` for all of them — there's no error, it just doesn't do anything. We only caught it by comparing the portal state before and after.

**Question:** Are these fields exposed through a different API mechanism we're not aware of? Or are they only configurable through the portal's internal form POST?

### 2. Inconsistent Data Formats Between Read and Write

When we read a tenant's config via `tenant.configuration` and try to write it back via `tenant.edit`, several things break:

- **Different field names**: `local_codecs` (read) → `localcodecs` (write), `server_name` → `tenant_name`, `conch` → `conferences`, etc.
- **Different value formats**: Codecs come back as JSON arrays (`["ulaw","alaw"]`) but edit expects colon-separated strings (`ulaw:alaw`). Boolean-ish fields return `"active"` but edit expects `"1"`.
- **Mixed boolean handling**: Some fields strictly need `1`/`0`/`2` (and reject `"yes"`/`"no"` with a regex error), other fields accept both formats freely. Example — `recordglobal` rejects `"yes"` with `Regex: /^(1|0|2)$/`, but `map_e164` accepts `"yes"` just fine.

This means a straightforward "read config, apply to new tenant" workflow requires per-field translation knowledge that isn't documented anywhere.

**Question:** Is there a field mapping or schema reference that documents the expected input format for each field? The Postman collection describes parameters but doesn't cover these format differences.

### 3. Missing Read Endpoint for ERGs

IVRs have `ivr.configuration`, Ring Groups have `ring_group.configuration`, but Enhanced Ring Groups have no equivalent — `erg.list` only returns name/ext/members, not the 40+ config fields available through `erg.edit`. This blocks us from cloning ERGs across tenants with their actual settings.

---

## What We're Hoping For

Ideally:

1. **Confirmation** of whether the ~25 "ghost fields" are intentionally REST-API-excluded, or if there's a different endpoint/mechanism to set them
2. **Updated documentation** (or a pointer to one) that covers the full field set, including the expected input formats and the read↔write field name mappings
3. **Any plans** for an `erg.configuration` endpoint or broader REST API parity with the portal

We're happy to share our specific test results or tooling if it helps illustrate these issues. We've put real effort into building against your API and want to make it work properly — just need a bit of guidance on the parts that aren't covered in the current docs.

Thanks,
[Your Name]
