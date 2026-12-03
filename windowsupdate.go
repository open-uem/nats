package nats

import "time"

// WindowsUpdateInstallAction is sent from the console to an agent to request
// the installation of pending Windows updates. If UpdateIDs is empty, all
// pending updates are installed.
type WindowsUpdateInstallAction struct {
	AgentID   string    `json:"agent_id,omitempty"`
	UpdateIDs []string  `json:"update_ids,omitempty"`
	When      time.Time `json:"when,omitempty"`
}

// WindowsUpdateInstallResult holds the result of a single update installation attempt.
type WindowsUpdateInstallResult struct {
	UpdateID string `json:"update_id,omitempty"`
	Title    string `json:"title,omitempty"`
	KB       string `json:"kb,omitempty"`
	Success  bool   `json:"success"`
	Error    string `json:"error,omitempty"`
}

// WindowsUpdateInstallReport is sent from the agent back to the worker once
// an installation request finishes, with the per-update results.
type WindowsUpdateInstallReport struct {
	AgentID        string                       `json:"agent_id,omitempty"`
	When           time.Time                    `json:"when,omitempty"`
	Results        []WindowsUpdateInstallResult `json:"results,omitempty"`
	Failed         bool                         `json:"failed,omitempty"`
	Info           string                       `json:"info,omitempty"`
	RebootRequired bool                         `json:"reboot_required,omitempty"`
}
