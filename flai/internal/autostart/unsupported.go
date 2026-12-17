package autostart

// unsupported refuses the service on a platform with no service manager flai knows.
type unsupported struct{ goos string }

func (u unsupported) refusal() *Refusal {
	r := &Refusal{
		Reason:  "flai host autostart knows systemd on Linux and launchd on macOS, not " + u.goos,
		Remains: "start flai dashboard at logon from the platform's own scheduler",
	}
	if u.goos == "windows" {
		r.Remains = "start flai dashboard at logon from Windows' Task Scheduler"
	}
	return r
}

func (u unsupported) status() (Status, error) {
	st := Status{Platform: u.goos}
	st.refuse(u.refusal())
	return st, nil
}

func (u unsupported) enable([]string, string) (Status, error) {
	st, _ := u.status()
	return st, u.refusal()
}

// disable has nothing to remove: no service could have been installed here.
func (u unsupported) disable() (Status, error) {
	return u.status()
}
