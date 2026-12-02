package nats

const (
	BitLockerEncrypt           = "encrypt"
	BitLockerSuspend           = "suspend"
	BitLockerResume            = "resume"
	BitLockerDecrypt           = "decrypt"
	BitLockerEnableAutoUnlock  = "enable_autounlock"
	BitLockerDisableAutoUnlock = "disable_autounlock"
	BitLockerChangePassphrase  = "change_passphrase"
)

type BitLockerAction struct {
	Action        string `json:"action,omitempty"`
	Drive         string `json:"drive,omitempty"`
	Passphrase    string `json:"passphrase,omitempty"`
	NewPassphrase string `json:"new_passphrase,omitempty"`
}

type BitLockerResult struct {
	Action  string `json:"action,omitempty"`
	Drive   string `json:"drive,omitempty"`
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}
