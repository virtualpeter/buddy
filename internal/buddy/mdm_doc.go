package buddy

import "buddy/internal/docspec"

func init() {
	docspec.Register(MdmTopic)
}

// MdmTopic is the structured doc source for docs/mdm.
// Edit here, then run `make gendocs`.
var MdmTopic = docspec.Topic{
	ID:      `docs/mdm`,
	Title:   `MDM command history`,
	Section: `Resources`,
	Keywords: []string{
		`mdm`,
		`mdm_commands`,
		`mdm_renew_profile`,
		`mdm_renewal_details`,
		`mdm_renewal_strategies`,
		`command`,
		`commands`,
		`history`,
		`renew`,
	},
	Summary: `Query Jamf Pro MDM **command history** with RSQL filters, and renew an MDM enrollment profile. Other device **actions** (reboot, lock, erase) live on [computers](/docs/docs/computers) (Pro) or [devices](/docs/docs/devices) (Platform).`,
	Surfaces: []docspec.SurfaceRow{
		{Action: "List / find", BuddyScript: "`mdm_commands(filter=…)`", CLI: "`buddy mdm list --filter=…`", Notes: "Bare term → `status==\"term\"`, or full RSQL"},
		{Action: "Renew MDM profile", BuddyScript: "`mdm_renew_profile(udids)`", CLI: "`buddy mdm renew <udid>…`", Notes: "One POST /api/v1/mdm/renew-profile; returns UDIDs Jamf did not queue"},
		{Action: "Renewal status", BuddyScript: "`mdm_renewal_details` / `mdm_renewal_strategies`", CLI: "`buddy mdm renewal-details|renewal-strategies`", Notes: "Keyed by management UUID. 404 details → None; 404 strategies → []"},
	},
	Notes: []string{
		"Device **actions** other than MDM profile renewal (reboot, lock, erase) live on [computers](/docs/docs/computers) or Platform [devices](/docs/docs/devices).",
		"Renewal strategies are Jamf's record of how to retry a profile renewal after a device rejected one. A strategy is not the renew command.",
		"There is no list of renewal records. `management_id` is `computers()` `managementId`, or `general.managementId` from `buddy computer get`. On a mobile device it is `managementId`.",
		"MDM certificate expiry is `general.mdmCertificateExpiration` on `buddy computer get` or `buddy computer list --json`. The list table and the `computers()` summary omit it. It is an inventory RSQL field (`=le=` with an unquoted UTC time).",
		"`mdm_renewal_details` flags: `mdmProfileNeedsRenewalDueToCaRenewed` (the built-in CA was renewed) and `mdmProfileNeedsRenewalDueToDeviceIdentityCertExpiring` (the device identity certificate is nearing expiry). Jamf omits a flag when it is unset. `examples/mdm-renew.buddy` prints those as OldCA and Soon.",
	},
	AgentNotes: []string{
		"Issue reboot, lock, and erase with `computer_*` or Platform device action builtins. MDM profile renewal is `mdm_renew_profile(udids)` (or `computer_renew_mdm` / `mobile_device_renew_mdm`, which resolve ids to UDIDs and call it once).",
		"`mdm_renewal_details(management_id)` and `mdm_renewal_strategies(management_id)` take the management UUID from inventory (`computers()` `managementId`, or `general.managementId` on `computer(id)`). Not a Jamf id and not an Apple UDID. There is no renewal list endpoint.",
		"Certificate expiry is inventory `general.mdmCertificateExpiration` (`buddy computer get` or `computers(raw=True)` / `buddy computer list --json`). It is not on the `computers()` summary dict. `mdm_renewal_details` flags are `mdmProfileNeedsRenewalDueToCaRenewed` and `mdmProfileNeedsRenewalDueToDeviceIdentityCertExpiring`; Jamf omits a flag when unset.",
		"Do not invent date filters without RSQL range operators (see api-endpoints MDM + RSQL notes).",
	},
	Builtins: []docspec.Builtin{
		{
			Name:    `mdm_commands`,
			Summary: `List MDM command history`,
			Returns: `list of dicts`,
			Params: []docspec.Param{
				{Name: `filter`, Type: `string`, Required: true, Description: `filter`},
			},
		},
		{
			Name:    `mdm_renew_profile`,
			Summary: `Queue MDM profile renewal for Apple UDIDs`,
			Returns: `list of str (UDIDs not queued)`,
			Params: []docspec.Param{
				{Name: `udids`, Type: `list`, Required: true, Description: `Apple UDIDs`},
			},
		},
		{
			Name:    `mdm_renewal_details`,
			Summary: `Read MDM renewal state for one management UUID`,
			Returns: `dict or None`,
			Params: []docspec.Param{
				{Name: `management_id`, Type: `string`, Required: true, Description: `client management UUID`},
			},
		},
		{
			Name:    `mdm_renewal_strategies`,
			Summary: `Read MDM renewal errors and strategies`,
			Returns: `list of dicts`,
			Params: []docspec.Param{
				{Name: `management_id`, Type: `string`, Required: true, Description: `client management UUID`},
			},
		},
	},
	ExamplesBuddy: []string{
		`def main():
    return mdm_commands(filter="Pending")`,
	},
	Related: []docspec.RelatedLink{
		{Title: `Computers`, Ref: `/docs/docs/computers`},
		{Title: `API endpoints`, Ref: `/docs/docs/api-endpoints`},
	},
	HelpExport: `mdm`,
	BuiltinsHelp: `MDM
  mdm_commands(filter, sort?, page?, page_size?, limit?, tenant?, surface?, auth?)
      Does: Query Jamf Pro MDM command history (not send commands).
      → value: list of MDM command dicts
      Params: filter: str required — bare term → status=="term" (exact), or full RSQL;
        sort?: str; page?: int (omit = all); page_size?: int; limit?: int (0 = no cap).
  mdm_renew_profile(udids, tenant?, surface?, auth?)
      Does: Queue MDM profile renewal, including the device identity certificate, for Apple UDIDs.
      → value: list of str (UDIDs Jamf did not queue; empty when all were queued). None if the confirm is declined.
      Params: udids: list of str. One POST for the whole list. Prompts unless -y.
      Notes: Not POST /api/v2/mdm/commands. 202 means the action was queued with APNs.
  mdm_renewal_details(management_id, tenant?, surface?, auth?)
      Does: Read whether a device's MDM profile needs renewal, and the check-in and server URLs.
      → value: dict, or None when Jamf has no record (404).
      Params: management_id: str. computers()["managementId"], or general.managementId from computer get.
        Not a Jamf id and not an Apple UDID. There is no list of these records.
      Notes: mdmProfileNeedsRenewalDueToCaRenewed — the built-in CA was renewed.
        mdmProfileNeedsRenewalDueToDeviceIdentityCertExpiring — the device identity certificate is nearing expiry.
        Jamf omits a flag when it is unset. Also returns renewMdmProfileStartDate, mdmCheckinUrl, mdmServerUrl when set.
  mdm_renewal_strategies(management_id, tenant?, surface?, auth?)
      Does: Read renewal errors and the retry strategy Jamf stored for each.
      → value: list of {error, strategies}. Empty list when there are no errors (404).
      Params: management_id: str (client management UUID).

`,
	CLIHelp: `buddy mdm - Query MDM command history and renew MDM profiles

Usage:
  buddy [global-flags] mdm <subcommand> [args...]

Subcommands:
  list                              List MDM commands matching an RSQL filter
  renew <udid> [udid...]            Renew the MDM profile (one POST for the set)
  renewal-details <management-id>   Renewal flags for one management UUID
  renewal-strategies <management-id>  Renewal errors and strategies for one management UUID

Flags for 'list':
  --filter=<term|rsql>  Bare term → status=="term" (exact); or full RSQL (required)
  --sort=<expr>         Sort expression (default: dateSent:asc)
  --count               Fetch all matching records and print only the total count (table suppressed)
  --page-size=<n>       Records per API request (default 200; pagination fetches all)
  --limit=<n>           Maximum total records to return (0 = no limit)
  --json                Print matching rows as JSON (instead of the table)

RSQL filterable fields:
  uuid, clientManagementId, command, status, clientType, dateSent,
  validAfter, dateCompleted, profileId, profileIdentifier, active

  Date fields require gt/lt/ge/le operators (not ==).
  Bare --filter=Pending is sugar for status=="Pending"; use RSQL for other fields.

Notes:
  renewal-details and renewal-strategies take the management UUID from inventory
  (buddy computer get → general.managementId, or computers()["managementId"]).
  There is no list of renewal records.
  The two flags are mdmProfileNeedsRenewalDueToCaRenewed and
  mdmProfileNeedsRenewalDueToDeviceIdentityCertExpiring. Jamf omits a flag when unset.
  Certificate expiry is general.mdmCertificateExpiration on buddy computer get
  (and list --json). The computer list table does not show it.
  examples/mdm-renew.buddy lists computers by that expiry date. Its OldCA column is
  the CA flag and its Soon column is the certificate flag.

Examples:
  buddy mdm list --filter=Pending
  buddy mdm list --filter="status==Pending"
  buddy mdm list --filter="clientManagementId==00000000-0000-4000-8000-000000000002"
  buddy mdm list --filter="status==Pending;clientType==COMPUTER" --sort="dateSent:desc"
  buddy mdm list --filter="dateCompleted=ge=2024-01-01T00:00:00Z;status==Acknowledged"
  buddy mdm list --filter=Pending --count
  buddy mdm list --filter=Pending --limit=50
  buddy mdm renew 00000000-0000-4000-8000-000000000001
  buddy mdm renewal-details 00000000-0000-4000-8000-000000000002
  buddy mdm renewal-strategies 00000000-0000-4000-8000-000000000002
`,
}
