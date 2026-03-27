# PBXware API Incompatibilities & Documentation Deficiencies

A comprehensive audit of discrepancies between the PBXware API documentation (Postman collections), the actual API behavior, and the web portal. These gaps directly impact automation tooling and make reliable provisioning difficult without reverse-engineering the web UI.

---

## 1. Ghost Fields — Web Portal Sets Them, API Silently Drops Them

The `pbxware.tenant.configuration` endpoint returns a subset of tenant settings. The web portal (`tenants:edit` form) submits **significantly more fields** that the configuration endpoint silently omits from its response. This means:

- **You cannot read these values via the API** — the config endpoint doesn't return them
- **You cannot write them via the REST API** — `tenant.edit` accepts the field name and returns success, but **does not apply the change**
- **Blanket-copy from a template tenant is impossible** for these fields

### Confirmed ghost fields (sent by web portal, not in REST API at all):

These fields have no match in the documented `tenant.add` or `tenant.edit` endpoints. Both underscore and no-underscore variants (e.g., `tr_enable` / `trenable`) and both value formats (`"yes"`/`"no"` and `"1"`/`"0"`) were tested — all return success but none take effect.

| Web Portal Field | UI Label | Web Portal Sends |
|---|---|---|
| `tr_enable` | Enable Transcription | `yes`/`no` |
| `tr_default` | Transcribe by Default | `yes`/`no` |
| `enable_dsm` | Enable Directory Sync Management | (checkbox) |
| `hide_ip_address` | Hide IP address in CLIR | (checkbox) |
| `show_trunks_ip_address` | Show IP address for Trunks | (checkbox) |
| `page_dnd_enabled` | Do not Page DND Extensions | (checkbox) |
| `enable_tts` | Enable Text-to-Speech | `no`/`yes` |
| `ecn_enable` | Emergency Call Notification | (checkbox) |
| `ecn_notify_single` | ECN Notify First Only | (checkbox) |
| `ecn_dest` | ECN Notify Destinations | extension number |
| `enable_dispatch_locations` | Dispatchable Locations | (checkbox) |
| `stir_shaken_call_filtering` | STIR/SHAKEN Call Filtering | `no`/`yes` |
| `drop_calls_statuses` | Drop Calls by STIR/SHAKEN Status | status list |
| `pass_pai_header` | Pass PAI Header | `no`/`yes` |
| `pai_param_name` | PAI Parameter Name | string (e.g., `verstat`) |
| `tfa_expiry_time` | 2FA Token Expiry | seconds |
| `tfa_max_inactivity` | 2FA Max Inactivity | seconds |
| `ext_force_tfa_osc` | Force 2FA on OSC | (checkbox) |
| `hide_mos` | Hide MOS Scores | (checkbox) |
| `proxy_config` | Proxy Configuration | string |
| `gen_secret` | Auto-generate SIP Secret | `1`/`0` |
| `gen_srv_code` | Auto-generate Server Code | `1`/`0` |
| `glocom_upload_limit` | Communicator Upload File Limit | integer |
| `glocom_sip_proxy_2` | Communicator SIP Proxy 2 | hostname |
| `emergency_callerid_tenant` | Emergency CallerID (Tenant) | string |

Note: The `ap_http_username` / `ap_http_password` fields are NOT ghost fields — they exist in the API as `apusername` / `appassword` (see Section 2).

Note: `map_e164` and `force_e164_callerid` were initially suspected ghost fields, but testing showed `map_e164` **does accept** `"no"` via the REST API without error — indicating it is a real API field (see Section 1b).

> **CRITICAL DISCOVERY**: The `tenant.edit` REST API **silently ignores** unknown field names. It returns `{"success":"..."}` regardless, giving a false sense of success. However, **real API fields with strict validation reject invalid value formats** (see Section 1b), which provides a reliable method to distinguish ghost fields from real ones.

### 1a. How Ghost Fields Were Verified

We developed a systematic test (`pbx-deploy tenant test-fields`) that sends individual `field=value` pairs to `tenant.edit` and checks responses. The key insight:

- **Real API fields with `/^(1|0|2)$/` validation** → reject `"yes"`/`"no"` with a clear error: `Required field 'X=yes' contains invalid data (Regex: /^(1|0|2)$/).`
- **Real API fields with flexible validation** → accept `"yes"`/`"no"` AND `"1"`/`"0"`
- **Ghost fields** → accept ALL values (`"yes"`, `"no"`, `"1"`, `"0"`, any string) without error, because they're silently dropped

A real field that accepts `"yes"` will reject a truly invalid value. A ghost field accepts *everything* because it's never validated — the API ignores it entirely.

### 1b. Fields Confirmed Real — Previously Suspected as Ghost

The following fields were initially thought to be ghost fields, but testing proved they are real REST API fields. Some accept `"yes"`/`"no"` strings; others strictly require `1`/`0`/`2`.

**Accepts `"yes"`/`"no"` strings (flexible validation):**

| Field | Tested Value | Result |
|---|---|---|
| `tenant_callerid_local` | `yes` | ✅ accepted |
| `tenant_callerid_local_dids` | `no` | ✅ accepted |
| `map_e164` | `no` | ✅ accepted |
| `show_dir_osc` | `yes` | ✅ accepted |
| `use_dyn_features` | `yes` | ✅ accepted |
| `forwarding_billing_disable` | `no` | ✅ accepted |
| `voice_skip_pin` | `no` | ✅ accepted |
| `hd_attempts_check` | `no` | ✅ accepted |
| `force_unknown` | `no` | ✅ accepted |
| `tenant_calls_enabled` | `no` | ✅ accepted |
| `limit_notify_play_sound` | `no` | ✅ accepted |
| `limit_notify_send_email` | `no` | ✅ accepted |

**Strict `/^(1|0|2)$/` validation — rejects `"yes"`/`"no"`, requires numeric:**

| Field | Tested Value | Error |
|---|---|---|
| `recordglobal` | `no` | ❌ Regex: `/^(1\|0\|2)$/` |
| `recordsilent` | `yes` | ❌ Regex: `/^(1\|0\|2)$/` |
| `setcidforgrouphunt` | `yes` | ❌ Regex: `/^(1\|0\|2)$/` |
| `allow_ext_ip_auth` | `no` | ❌ Regex: `/^(1\|0\|2)$/` |
| `hidecallerid` | `no` | ❌ Regex: `/^(1\|0\|2)$/` |
| `allowescallerid` | `no` | ❌ Regex: `/^(1\|0\|2)$/` |
| `enablecnamlookup` | `no` | ❌ Regex: `/^(1\|0\|2)$/` |
| `dropanonymous` | `no` | ❌ Regex: `/^(1\|0\|2)$/` |
| `cidmatchdid` | `no` | ❌ Regex: `/^(1\|0\|2)$/` |

> The web portal sends `"yes"`/`"no"` for ALL of the above fields in its own form POST, meaning the web portal's internal backend translates `"yes"→"1"` / `"no"→"0"` before writing to the database. The REST API does not perform this translation — you must send numeric values directly.

**Impact**: These fields can **only** be set through the web portal's internal form-based API (`POST index.php` with `e=pbx_settings&app=pbxware&v=tenants:edit`), not through the REST API (`?action=pbxware.tenant.edit`). Automation of these settings requires either:
1. Simulating the web portal's multipart form POST (different API surface entirely)
2. Manual configuration through the web portal after automated provisioning
3. Bicom adding these fields to the REST API in a future release

---

## 2. Field Name Mismatches — Config Response vs Edit API

The `tenant.configuration` response uses **different key names** than `tenant.edit` expects for the same settings. Additionally, the web portal uses yet another set of field names.

### Config Response → Edit API Key Remapping:

| Config Response Key | Edit API Key | Setting |
|---|---|---|
| `local_codecs` | `localcodecs` | Local codec list |
| `remote_codecs` | `remotecodecs` | Remote codec list |
| `network_codecs` | `networkcodecs` | Network codec list |
| `server_name` | `tenant_name` | Tenant display name |
| `tenantcode` | `tenant_code` | 3-digit code |
| `package_id` | `package` | Package assignment |
| `incominglimit` | (read-only?) | Incoming channel limit |
| `outgoinglimit` | (read-only?) | Outgoing channel limit |
| `conch` | `conferences` | Conference channels |
| `quech` | `queues` | Queue channels |
| `ergch` | (unknown) | ERG channels |
| `aach` | `auto_attendants` | Auto-attendant channels |
| `zapch` | `dahdi` | DAHDI channels |

### Web Portal → API Field Remapping (Confirmed):

These fields exist in both the web portal and the REST API, but under **different names**. The web portal uses underscored/verbose names; the API uses compressed names:

| Web Portal Field | API Param | UI Label |
|---|---|---|
| `ap_http_username` | `apusername` | Auto-Provisioning HTTP User |
| `ap_http_password` | `appassword` | Auto-Provisioning HTTP Pass |
| `glocom_sip_proxy` | `glocomproxy` | Communicator SIP Proxy |
| `tenant_calls_enabled` | `enabletcalls` | Inter-tenant Calls |
| `tenant_callerid` | `tenantcid` | Tenant CallerID |
| `tenant_callerid_disabled` | `disabletcid` | Disable Tenant CID |
| `tenant_fax_callerid` | `tenant_faxcid` | Fax CallerID |
| `national_leave` | `leavenational` | Leave National Code |
| `hd_attempts_check` | `hdcheck` | Login Attempts Check |
| `hd_auto_logout` | `hdautologout` | HD Auto Logout |
| `show_dir_osc` | `showdirosc` | Show Directory in OSC |
| `hide_ext_no_dir` | `hideextnodir` | Hide Ext w/o Dept |
| `custom_presence_time` | `custompresencetime` | Presence Timeout |
| `allow_ext_ip_auth` | `allowextipauth` | IP Address Auth |
| `voice_skip_pin` | `voiceskippin` | Skip VM PIN |

**Impact**: A naive blanket-copy that reads config keys and sends them back to `tenant.edit` will fail or silently have no effect for any mismatched keys. The tool must maintain an explicit remapping table, which is fragile and undocumented.

---

## 3. Value Format Inconsistencies

The API is wildly inconsistent about how boolean/tri-state values are represented. Testing (March 2026) revealed three distinct categories of field validation:

### Category A: Strict numeric fields — Reject `"yes"`/`"no"`, demand `/^(1|0|2)$/`

These fields enforce a regex and return an explicit error if given string booleans:

| Field | Accepts | Rejects |
|---|---|---|
| `recordglobal` | `1`/`0`/`2` | `"yes"`, `"no"` |
| `recordsilent` | `1`/`0`/`2` | `"yes"`, `"no"` |
| `setcidforgrouphunt` | `1`/`0`/`2` | `"yes"`, `"no"` |
| `allow_ext_ip_auth` | `1`/`0`/`2` | `"yes"`, `"no"` |
| `hidecallerid` | `1`/`0`/`2` | `"yes"`, `"no"` |
| `allowescallerid` | `1`/`0`/`2` | `"yes"`, `"no"` |
| `enablecnamlookup` | `1`/`0`/`2` | `"yes"`, `"no"` |
| `dropanonymous` | `1`/`0`/`2` | `"yes"`, `"no"` |
| `cidmatchdid` | `1`/`0`/`2` | `"yes"`, `"no"` |
| `enabletcalls` | `1`/`0`/`2` | `"yes"`, `"no"` |
| `default_location` | `1`/`2` | `0` (not a valid option!) |
| `cdrvoicemail` | `0`/`1`/`2` | `"yes"`, `"no"` |

### Category B: Flexible string fields — Accept both `"yes"`/`"no"` AND `"1"`/`"0"`

These accept string boolean values without error:

| Field | Both `"yes"`/`"no"` and `"1"`/`"0"` Work |
|---|---|
| `tenant_callerid_local` | ✅ |
| `tenant_callerid_local_dids` | ✅ |
| `map_e164` | ✅ |
| `show_dir_osc` | ✅ |
| `use_dyn_features` | ✅ |
| `forwarding_billing_disable` | ✅ |
| `voice_skip_pin` | ✅ |
| `hd_attempts_check` | ✅ |
| `force_unknown` | ✅ |
| `tenant_calls_enabled` | ✅ |
| `limit_notify_play_sound` | ✅ |
| `limit_notify_send_email` | ✅ |

### Category C: Literal string fields — Not booleans at all

| Field | Expects | Values |
|---|---|---|
| `status` | `1`/`0`/`2` | Config returns `"active"`, `"not active"`, `"suspended"` |
| `jbimpl` | literal string | `"disabled"`, `"fixed"`, `"adaptive"`, `"inherit"` |
| `faxformat` | literal string | `"letter"`, `"legal"`, `"A4"`, `"auto"` |
| `recordformat` | literal string | `"wav"`, `"gsm"`, `"wav49"`, `"ogg"`, `"g729"` |
| `mp3_auto_conv` | literal string | `"yes"`, `"keep"`, `"no"` |
| `currencypos` | literal string | `"left"`, `"right"` |
| `ldap_search_type` | literal string | `"starts_with"`, `"contains"` |

**Impact**: A universal normalization function (e.g., `"active"` → `"1"`) corrupts Category C fields. But NOT normalizing breaks Category A fields where the config returns `"active"` but the edit API demands `"1"`. Every field requires individual knowledge of its category.

> **Note**: The web portal sends `"yes"`/`"no"` for ALL boolean fields (including Category A), meaning the portal's internal backend performs `"yes"→"1"` / `"no"→"0"` translation before writing. The REST API does **not** perform this translation for Category A fields.

### The config API returns words, the edit API demands numbers:

The `tenant.configuration` endpoint returns human-readable strings like `"active"`, `"not active"`, `"disabled"`, `"yes"`, `"no"`. But `tenant.edit` enforces strict regex like `/^(1|0|2)$/` for Category A fields. This requires a translation layer that must know, per-field, whether a value is:
- A Category A field that needs `yes`→`1` / `no`→`0`
- A Category A tri-state that returns `active`/`not active`/`suspended` but needs `1`/`0`/`2`
- A Category C literal string that must be passed through unchanged
- A Category B field where it doesn't matter (both formats work)

---

## 4. Undocumented Queue Architecture

### PBXware has no standalone "Queue" CRUD

Despite having:
- `queues` as a package/channel limit parameter
- `pbxware.otimes.queues.list` / `.set` for queue operation times
- DID destination type `4: Queues` and IVR keymap type `qu: Queue`
- License info reporting queue usage

**There are no API endpoints for queue CRUD:**
- No `pbxware.queue.add`
- No `pbxware.queue.edit`
- No `pbxware.queue.delete`
- No `pbxware.queue.list`
- No `pbxware.queue.configuration`

Queues appear to be implemented as Enhanced Ring Groups (ERGs) with queue-specific fields (`leave_when_empty`, `empty_dest`, `queue_url`, `queue-greeting-*`, `announce_holdtime`, `announce_position`, etc.). But this is never documented — the ERG API docs don't mention that ERGs **are** queues.

**Impact**: Anyone looking for queue management will waste significant time searching for endpoints that don't exist. The ERG endpoints serve dual purpose but this architectural decision is completely undocumented. The `pbxware.otimes.queues.*` endpoints reference "QueueID" but don't explain that this is actually an ERG ID.

---

## 5. The `callgroups` / `pickupgroups` Confusion

### API docs say:
```
callgroups: Call groups/Pickup Groups (comma separated). (Regex: /^[0-9]+(,[0-9]+)*$/)
```

### Web portal sends:
```
callgroups[]=1
callgroups[]=2
```
(repeated array params, not comma-separated)

### There is no `pickupgroups` parameter in `tenant.edit`

The API description says "Call groups/Pickup Groups" — implying one field controls both. But the web portal has separate UI for call groups and pickup groups, yet sends them under the same `callgroups[]` key.

**Impact**: Total confusion about whether call groups and pickup groups are the same thing, separate things, or managed at different levels. The API documentation combines them into one field with no explanation of how pickup groups are separately configured (if they even are).

---

## 6. ERG Configuration Cannot Be Read

The ERG (Enhanced Ring Group) API provides:
- `pbxware.erg.add` — create with 5 parameters
- `pbxware.erg.edit` — edit with 43+ parameters
- `pbxware.erg.list` — returns only name, ext, members
- `pbxware.erg.members` — set members

**There is no `pbxware.erg.configuration` endpoint.**

Unlike IVRs (`pbxware.ivr.configuration`), Ring Groups (`pbxware.ring_group.configuration`), and Tenants (`pbxware.tenant.configuration`), ERGs have no way to read their full configuration.

**Impact**: Cross-tenant ERG cloning is impossible with fidelity. You can read name/ext/members from the list endpoint, create a new ERG, but the 43 edit-only fields (ring strategy, timeouts, announcements, exit digits, notifications, etc.) cannot be read from the source. The only option is to apply hardcoded defaults.

---

## 7. Tri-State Boolean Hell (`1`/`0`/`2`)

Many fields use a tri-state value system:
- `1` = Yes / Enabled
- `0` = No / Disabled  
- `2` = Not Set / Inherit

But this is inconsistent:
- Some fields use `2` for "Not Set" (e.g., `enabletcalls`, `hidecallerid`)
- Some fields use `2` for a completely different meaning (e.g., `cdrvoicemail`: `2`=As Voicemail)
- Some fields use `2` for "Suspended" (e.g., `status`)
- Some fields are true booleans (`1`/`0` only, e.g., `ldap_tls`, `sso_enforced_tenant`)
- The `default_location` field uses `1`=Local, `2`=Remote (Note: not `0`!)

**Impact**: There is no consistent way to handle "Not Set" vs "No" vs a third option. Each field must be individually researched.

---

## 8. Missing from Postman Collection (Undocumented Endpoints)

The Postman API documentation collection covers **26 top-level categories** but is missing several features visible in the web portal:

| Feature | Web Portal Has It | API Coverage |
|---|---|---|
| Queues (standalone) | Yes (full UI) | **None** — must use ERG |
| Conference Rooms | Yes | **None** |
| Parking Lots | Yes | **None** |
| Music on Hold | Yes | **None** |
| Greeting Management | Yes (file upload) | **None** |
| Speed Dial Templates | Yes | **None** |
| BLF Key Programming | Yes | **None** |
| Extension Templates | Yes | **None** |
| Bulk Operations | Yes (bulk edit) | **None** |
| Network Configuration | Yes (advanced) | **None** |
| Backup/Restore | Yes | **None** |

---

## 9. The Web Portal Uses a Different API Than the REST API

The web portal form submission uses `multipart/form-data` POST to `index.php` with internal parameters:
```
e=pbx_settings
app=pbxware
v=tenants:edit
t=servers
```

This is a **completely separate internal API** from the documented REST API (`?action=pbxware.tenant.edit`). The internal API:
- Accepts different field names (e.g., `ap_http_username` vs `apusername`)
- Accepts additional fields the REST API doesn't document
- Uses `old_*` prefix fields for change detection
- Has form-specific toggles (`save`, `show_advanced_opts`)

**Impact**: The REST API is a subset of what the web portal can do. Features added to PBXware's web UI are not necessarily exposed through the REST API, creating a permanent gap that grows with each release.

---

## 10. Codec Format Inconsistency

### Config response returns:
```json
{
  "local_codecs": ["ulaw", "alaw", "g722"]
}
```
(JSON array with underscored key name)

### Edit API expects:
```
localcodecs=ulaw:alaw:g722
```
(colon-separated string with no-underscore key name)

**Impact**: Requires both key remapping AND value format conversion for every codec field.

---

## 11. Auto-Provisioning Credentials Are Write-Only

The `apusername` and `appassword` fields can be set via `tenant.add` and `tenant.edit`, but the `tenant.configuration` endpoint either:
- Doesn't return them at all, or
- Returns them under different key names (`ap_http_username` / `ap_http_password`)

Either way, credentials set on a template tenant cannot be reliably read and copied to new tenants via the API.

---

## 12. Channel Limit Field Name Chaos

The same concept (channel allocation) uses completely different field names depending on context:

| Setting | `tenant.add`/`edit` param | `tenant.configuration` response | `package.add` param |
|---|---|---|---|
| Local channels | `local_channels` | (unknown) | `extensions` |
| Remote channels | `remote_channels` | (unknown) | (not in package) |
| Conferences | `conferences` | `conch` | `cfs` |
| Queues | `queues` | `quech` | `queues` |
| Auto Attendants | `auto_attendants` | `aach` | `ivrs` |
| DAHDI | `dahdi` | `zapch` | (not in package) |
| ERGs | (unknown) | `ergch` | (not in package) |
| Ring Groups | (unknown) | (unknown) | `rgroups` |
| Hot Desking | (unknown) | (unknown) | `hot_desking` |

---

## Summary

The PBXware API has significant architectural issues that make full automation difficult:

1. **Ghost fields**: ~25 web portal fields are silently dropped by the REST API — no error, no effect
2. **Read/write asymmetry**: Fields writable via `tenant.edit` are not readable via `tenant.configuration`
3. **Name inconsistency**: The same setting uses different key names in different endpoints
4. **Three-tier value format**: Strict numeric fields, flexible string fields, and literal fields — each requires different handling, none documented
5. **Hidden translation layer**: The web portal translates `"yes"`→`"1"`/`"no"`→`"0"` internally; the REST API does not, causing silent data corruption if you send string booleans to strict numeric fields
6. **Undocumented architecture**: Queues are ERGs, but nobody tells you that
7. **Web portal superiority**: The internal web API can do more than the REST API
8. **Missing endpoints**: No configuration read for ERGs, no CRUD for queues/conferences/parking

**Recommendation**: For any new PBXware deployment automation, always test against a live system. Use the `test-fields` command pattern (send individual fields with both `"yes"`/`"no"` and `"1"`/`"0"` values) to determine which fields are real vs ghost, and which value format each real field requires. Do not trust the Postman collection as a complete or accurate reference.
