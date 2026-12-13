package render

import (
	"errors"
	"io"
	"sync/atomic"
	"testing"
	"time"

	"beroot.com/logo/logo"
)

// lance le programme de demarrage dans la tache de fond, attend sa fin
func runProgram(t *testing.T, s *Screen) {
	t.Helper()
	s.workerDone = make(chan struct{})
	go s.worker()
	s.dispatch(s.program)
	select {
	case <-s.progDone:
	case <-time.After(3 * time.Second):
		t.Fatal("le programme ne finit pas")
	}
}

// fin du programme de demarrage : code de sortie et attente d'une touche
func TestFinProgramme(t *testing.T) {
	cas := []struct {
		nom     string
		err     error
		preview bool
		stop    bool
		code    int
		attend  bool
		quitte  bool
	}{
		{"ok", nil, true, false, 0, true, false},
		{"erreur", errors.New("COMMENT FAIRE F"), true, false, 1, true, false},
		{"interrompu", logo.ErrInterrompu, true, false, 130, true, false},
		{"quitte", logo.ErrQuitter, true, false, 0, true, false},
		{"arret sans erreur", nil, true, true, 130, true, false},
		{"arret puis erreur", errors.New("COMMENT FAIRE F"), true, true, 130, true, false},
		{"sans preview", errors.New("COMMENT FAIRE F"), false, false, 0, false, false},
		{"quitte sans preview", logo.ErrQuitter, false, false, 0, false, true},
	}
	for _, c := range cas {
		s := New()
		s.SetRunner(func(string) error { return c.err })
		s.SetProgram("X", c.preview)
		if c.stop {
			s.stopped.Store(true)
		}
		runProgram(t, s)
		if s.ExitCode() != c.code || s.waitClose.Load() != c.attend || s.quit.Load() != c.quitte {
			t.Errorf("%s : code %d attente %v quitte %v, veut %d %v %v", c.nom,
				s.ExitCode(), s.waitClose.Load(), s.quit.Load(), c.code, c.attend, c.quitte)
		}
		s.shutdown()
	}
}

// fenetre fermee pendant que le programme tourne : interrompu
func TestFermeturePendantProgramme(t *testing.T) {
	s := New()
	s.SetProgram("X", true)
	s.shutdown()
	if s.ExitCode() != 130 {
		t.Errorf("code %d, veut 130", s.ExitCode())
	}
	// une erreur qui arrive ensuite ne remplace pas l'interruption
	s.setExitCode(1)
	if s.ExitCode() != 130 {
		t.Errorf("code %d apres erreur, veut 130", s.ExitCode())
	}
}

// STOP arrive avant le lancement, que le lancement remet l'interruption a zero
// comme RunString : la demande est repetee jusqu'a l'arret
func TestStopAvantLancement(t *testing.T) {
	var brk atomic.Bool
	s := New()
	s.SetInterrupt(func() { brk.Store(true) })
	s.SetRunner(func(string) error {
		brk.Store(false)
		for !brk.Load() {
			time.Sleep(time.Millisecond)
		}
		return logo.ErrInterrompu
	})
	s.SetProgram("X", true)
	s.RequestStop()
	time.Sleep(50 * time.Millisecond)
	runProgram(t, s)
	if s.ExitCode() != 130 {
		t.Errorf("code %d, veut 130", s.ExitCode())
	}
	s.shutdown()
}

// une sortie que personne ne lit ne bloque pas le programme
func TestEchoNonBloquant(t *testing.T) {
	s := New()
	pr, pw := io.Pipe()
	defer pr.Close()
	s.SetEcho(pw, io.Discard)
	done := make(chan struct{})
	go func() {
		for k := 0; k < 5000; k++ {
			s.Write([]byte("LIGNE\n"))
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("l'ecriture bloque sur une sortie non lue")
	}
	start := time.Now()
	s.FlushEcho(100 * time.Millisecond)
	if time.Since(start) > time.Second {
		t.Error("FlushEcho depasse son delai")
	}
}

// premier plan : une seule demande par processus, en preview seulement, gardee
// tant que la boucle d'evenements ne l'a pas servie (pas de fenetre ici)
func TestPremierPlanDemande(t *testing.T) {
	s := New()
	s.SetProgram("X", false)
	s.ShowGraphics()
	if s.devantDem.Load() {
		t.Error("sans preview : pas de demande")
	}
	s = New()
	s.SetProgram("X", true)
	s.ShowGraphics()
	if !s.devantDem.Load() {
		t.Fatal("preview : demande attendue")
	}
	s.devantDem.Store(false) // servie
	s.ShowGraphics()
	if s.devantDem.Load() {
		t.Error("une seule demande par processus")
	}
}
