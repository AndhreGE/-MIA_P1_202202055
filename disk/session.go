package disk

import "fmt"

type Session struct {
	Active   bool
	ID       string
	Username string
	UID      int32
	Group    string
	GID      int32
	Mounted  MountedPartition
}

var currentSession *Session

func HasActiveSession() bool {
	mutex.Lock()
	defer mutex.Unlock()

	return currentSession != nil && currentSession.Active
}

func StartSession(session Session) error {
	mutex.Lock()
	defer mutex.Unlock()

	if currentSession != nil && currentSession.Active {
		return fmt.Errorf("ya existe una sesión activa; ejecute logout antes de iniciar otra")
	}

	session.Active = true
	currentSession = &session

	return nil
}

func GetCurrentSession() (Session, bool) {
	mutex.Lock()
	defer mutex.Unlock()

	if currentSession == nil || !currentSession.Active {
		return Session{}, false
	}

	return *currentSession, true
}

func EndSession() (Session, error) {
	mutex.Lock()
	defer mutex.Unlock()

	if currentSession == nil || !currentSession.Active {
		return Session{}, fmt.Errorf("no existe una sesión activa")
	}

	closedSession := *currentSession
	currentSession = nil

	return closedSession, nil
}
