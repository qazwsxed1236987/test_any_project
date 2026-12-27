package httpapi

import "net/http"

func (a *api) backupStatus(w http.ResponseWriter, r *http.Request) error {
	status, err := a.backups.Status()
	return respond(a, w, http.StatusOK, status, err)
}

// runBackup 是「立即備份」按鈕。
func (a *api) runBackup(w http.ResponseWriter, r *http.Request) error {
	file, err := a.backups.Run(r.Context())
	if err == nil {
		a.log.Info("手動備份完成", "file", file.Name, "user", currentUser(r).Username)
	}
	return respond(a, w, http.StatusCreated, file, err)
}
