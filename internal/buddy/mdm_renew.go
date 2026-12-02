package buddy

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
)

const (
	uriRenewMDMProfile      = "/api/v1/mdm/renew-profile"
	uriMDMRenewalDetails    = "/api/v1/mdm-renewal/device-common-details/"
	uriMDMRenewalStrategies = "/api/v1/mdm-renewal/renewal-strategies/"

	// renewComputerIDChunk is the largest id=in= list sent in one inventory GET.
	// A chunk is split again when the encoded filter would be too long for a URL.
	renewComputerIDChunk = 100
	renewFilterMaxLen    = 6000
)

type renewMDMBody struct {
	UDIDs []string `json:"udids"`
}

type renewMDMResponse struct {
	UDIDsNotProcessed struct {
		UDIDs []string `json:"udids"`
	} `json:"udidsNotProcessed"`
}

// renewMDMProfiles POSTs every UDID in one call to /api/v1/mdm/renew-profile.
// The returned list is udidsNotProcessed (empty when every device was queued).
func renewMDMProfiles(credName string, udids []string) ([]string, error) {
	if len(udids) == 0 {
		return nil, fmt.Errorf("at least one udid required")
	}
	payload, err := json.Marshal(renewMDMBody{UDIDs: udids})
	if err != nil {
		return nil, err
	}
	resp, err := jamfPOST(credName, uriRenewMDMProfile, payload, "application/json")
	if err != nil {
		return nil, fmt.Errorf("renew MDM profile: %w", err)
	}
	missed := []string{}
	if len(strings.TrimSpace(string(resp))) == 0 {
		return missed, nil
	}
	var parsed renewMDMResponse
	if err := json.Unmarshal(resp, &parsed); err != nil {
		return nil, fmt.Errorf("parse renew MDM profile response: %w", err)
	}
	if parsed.UDIDsNotProcessed.UDIDs != nil {
		missed = parsed.UDIDsNotProcessed.UDIDs
	}
	return missed, nil
}

// RenewMDMProfile queues MDM profile renewal for Apple UDIDs.
// A declined confirm returns nil, nil and does not POST.
// On success the list is UDIDs Jamf did not queue (empty when all were queued).
func RenewMDMProfile(credName string, opts Opts, udids []string, logger *slog.Logger) ([]string, error) {
	udids, err := cleanUDIDs(udids)
	if err != nil {
		return nil, err
	}
	return finishRenew(opts, fmt.Sprintf("\nRenew MDM profile for %d device(s)", len(udids)), len(udids), "device(s)", logger, func() ([]string, error) {
		return renewMDMProfiles(credName, udids)
	})
}

// ComputerRenewMDM resolves computer ids to UDIDs with one or more inventory
// list calls, then queues renewal in a single POST.
func ComputerRenewMDM(credName string, opts Opts, computerIDs []int, logger *slog.Logger) ([]string, error) {
	if len(computerIDs) == 0 {
		return nil, errComputerIDsRequired
	}
	return finishRenew(opts, fmt.Sprintf("\nRenew MDM profile on %d computer(s): %v", len(computerIDs), computerIDs), len(computerIDs), "computer(s)", logger, func() ([]string, error) {
		udids, err := computerUDIDs(credName, computerIDs, logger)
		if err != nil {
			return nil, err
		}
		return renewMDMProfiles(credName, udids)
	})
}

// MobileDeviceRenewMDM resolves mobile-device ids to UDIDs, then queues renewal in a single POST.
func MobileDeviceRenewMDM(credName string, opts Opts, deviceIDs []int, logger *slog.Logger) ([]string, error) {
	if len(deviceIDs) == 0 {
		return nil, errMobileDeviceIDsRequired
	}
	return finishRenew(opts, fmt.Sprintf("\nRenew MDM profile on %d mobile device(s): %v", len(deviceIDs), deviceIDs), len(deviceIDs), "mobile device(s)", logger, func() ([]string, error) {
		udids, err := mobileUDIDs(credName, deviceIDs)
		if err != nil {
			return nil, err
		}
		return renewMDMProfiles(credName, udids)
	})
}

// MDMRenewalDetails fetches renewal state for one management UUID.
// A 404 (no record) returns nil, nil.
func MDMRenewalDetails(credName, managementID string) (map[string]interface{}, error) {
	id, err := cleanManagementID(managementID)
	if err != nil {
		return nil, err
	}
	body, err := jamfGET(credName, uriMDMRenewalDetails+url.PathEscape(id))
	if jamfErrorHasStatus(err, 404) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("mdm renewal details: %w", err)
	}
	var out map[string]interface{}
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("parse mdm renewal details: %w", err)
	}
	return out, nil
}

// MDMRenewalDetailsPrint prints renewal state as JSON. No record prints null.
func MDMRenewalDetailsPrint(credName, managementID string) error {
	out, err := MDMRenewalDetails(credName, managementID)
	if err != nil {
		return err
	}
	return printJSONValue(out)
}

// MDMRenewalStrategies fetches renewal errors and strategies for one management UUID.
// A 404 (no errors) returns an empty list.
func MDMRenewalStrategies(credName, managementID string) ([]interface{}, error) {
	id, err := cleanManagementID(managementID)
	if err != nil {
		return nil, err
	}
	body, err := jamfGET(credName, uriMDMRenewalStrategies+url.PathEscape(id))
	if jamfErrorHasStatus(err, 404) {
		return []interface{}{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("mdm renewal strategies: %w", err)
	}
	var out []interface{}
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("parse mdm renewal strategies: %w", err)
	}
	if out == nil {
		out = []interface{}{}
	}
	return out, nil
}

// MDMRenewalStrategiesPrint prints renewal errors and strategies as JSON.
func MDMRenewalStrategiesPrint(credName, managementID string) error {
	out, err := MDMRenewalStrategies(credName, managementID)
	if err != nil {
		return err
	}
	return printJSONValue(out)
}

func finishRenew(opts Opts, prompt string, n int, label string, logger *slog.Logger, run func() ([]string, error)) ([]string, error) {
	if !opts.SkipConfirm {
		if !ConfirmPrompt(prompt, logger) {
			return nil, nil
		}
	}
	missed, err := run()
	if err != nil {
		return nil, err
	}
	if missed == nil {
		missed = []string{}
	}
	fmt.Printf("Renew MDM profile queued for %d %s\n", n, label)
	if len(missed) > 0 {
		fmt.Println("Not processed:")
		for _, u := range missed {
			fmt.Println(u)
		}
	}
	return missed, nil
}

func cleanUDIDs(udids []string) ([]string, error) {
	out := make([]string, 0, len(udids))
	seen := map[string]struct{}{}
	for _, u := range udids {
		u = strings.TrimSpace(u)
		if u == "" {
			continue
		}
		if _, ok := seen[u]; ok {
			continue
		}
		seen[u] = struct{}{}
		out = append(out, u)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("at least one udid required")
	}
	return out, nil
}

func cleanManagementID(id string) (string, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return "", fmt.Errorf("management id is required")
	}
	return id, nil
}

func computerUDIDs(credName string, ids []int, logger *slog.Logger) ([]string, error) {
	order := make([]int, 0, len(ids))
	seenID := map[int]struct{}{}
	for _, id := range ids {
		if id <= 0 {
			return nil, fmt.Errorf("invalid computer id %d", id)
		}
		if _, ok := seenID[id]; ok {
			continue
		}
		seenID[id] = struct{}{}
		order = append(order, id)
	}
	found := map[int]string{}
	for _, chunk := range computerIDChunks(order) {
		filt, err := computerIDInFilter(chunk)
		if err != nil {
			return nil, err
		}
		recs, err := ComputerSearch(credName, ComputerListQuery{Filter: filt, Sections: []string{"GENERAL"}}, PageOpts{Page: PageAll}, logger)
		if err != nil {
			return nil, err
		}
		for _, rec := range recs {
			if _, want := seenID[rec.ID]; want {
				found[rec.ID] = strings.TrimSpace(rec.UDID)
			}
		}
	}
	udids := make([]string, 0, len(order))
	seenUDID := map[string]struct{}{}
	for _, id := range order {
		u, ok := found[id]
		if !ok {
			return nil, fmt.Errorf("computer %d: not found", id)
		}
		if u == "" {
			return nil, fmt.Errorf("computer %d: no udid", id)
		}
		if _, dup := seenUDID[u]; dup {
			continue
		}
		seenUDID[u] = struct{}{}
		udids = append(udids, u)
	}
	return udids, nil
}

func computerIDChunks(ids []int) [][]int {
	var chunks [][]int
	rest := ids
	for len(rest) > 0 {
		n := len(rest)
		if n > renewComputerIDChunk {
			n = renewComputerIDChunk
		}
		for n > 1 {
			filt, err := computerIDInFilter(rest[:n])
			if err == nil && len(filt) <= renewFilterMaxLen {
				break
			}
			n /= 2
		}
		chunks = append(chunks, rest[:n])
		rest = rest[n:]
	}
	return chunks
}

func computerIDInFilter(ids []int) (string, error) {
	vals := make([]interface{}, len(ids))
	for i, id := range ids {
		vals[i] = strconv.Itoa(id)
	}
	return RSQLIn("id", vals)
}

func mobileUDIDs(credName string, ids []int) ([]string, error) {
	udids := make([]string, 0, len(ids))
	seen := map[string]struct{}{}
	seenID := map[int]struct{}{}
	for _, id := range ids {
		if id <= 0 {
			return nil, fmt.Errorf("invalid mobile device id %d", id)
		}
		if _, ok := seenID[id]; ok {
			continue
		}
		seenID[id] = struct{}{}
		body, err := jamfGET(credName, uriMobileDevices+"/"+strconv.Itoa(id))
		if err != nil {
			return nil, fmt.Errorf("mobile device %d: %w", id, err)
		}
		var rec MobileDeviceRecord
		if err := json.Unmarshal(body, &rec); err != nil {
			return nil, fmt.Errorf("parse mobile device %d: %w", id, err)
		}
		u := strings.TrimSpace(rec.UDID)
		if u == "" {
			return nil, fmt.Errorf("mobile device %d: no udid", id)
		}
		if _, dup := seen[u]; dup {
			continue
		}
		seen[u] = struct{}{}
		udids = append(udids, u)
	}
	return udids, nil
}
