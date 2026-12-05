package zoem

import "testing"

func storyProject(t *testing.T, huStatus string, linked bool) *Project {
	t.Helper()
	tc := validTC("TC-FUN-001-A", "REQ-FUN-001", false, "")
	if linked {
		tc = withStory(tc, "HU-001", "Login válido")
	}
	return project(t, map[string]string{
		reqPath:   validReq("REQ-FUN-001", "Aprobado"),
		storyPath: validStory("HU-001", huStatus, "REQ-FUN-001"),
		tcPath:    tc,
	})
}

func TestFreezeIncludesStory(t *testing.T) {
	p := storyProject(t, "Aprobada", true)
	mustFreeze(t, p, nil)
	lock, _ := readLock(p.Root)
	if _, ok := lock[storyPath]; !ok {
		t.Fatalf("%v", lock)
	}
}

func TestFreezeRefusesDraftStory(t *testing.T) {
	p := storyProject(t, "En revisión", true)
	if _, problems, _ := Freeze(p, nil); !has(problems, Error, "TC-FUN-001-A", "HU-001 no está aprobada") {
		t.Fatalf("%+v", problems)
	}
}

func TestValidateDetectsModifiedStory(t *testing.T) {
	p := storyProject(t, "Aprobada", true)
	mustFreeze(t, p, nil)
	rewrite(t, p, storyPath, "quiero: iniciar sesión", "quiero: cerrar sesión")
	if fs := Validate(reload(t, p), Options{}); !has(fs, Error, "HU-001", "historia modificada tras congelar") {
		t.Fatalf("%+v", fs)
	}
}

func TestPhaseTestsNeedsApprovedStories(t *testing.T) {
	p := storyProject(t, "En revisión", false)
	if fs := Validate(p, Options{Phase: PhaseTests}); !has(fs, Error, "HU-001", "fase pruebas: HU-001 no está aprobada") {
		t.Fatalf("%+v", fs)
	}
}

func TestPhaseBuildEveryScenarioHasCase(t *testing.T) {
	p := storyProject(t, "Aprobada", false)
	mustFreeze(t, p, nil)
	fs := Validate(reload(t, p), Options{Phase: PhaseBuild})
	if !has(fs, Error, "HU-001", "INVEST-Testeable: el escenario 'Login válido' de HU-001 no tiene caso de prueba") {
		t.Fatalf("%+v", fs)
	}
}

func TestStatusCountsStories(t *testing.T) {
	if rows := StatusRows(storyProject(t, "Aprobada", true), nil); rows[0].Stories != 1 {
		t.Fatalf("%+v", rows)
	}
}
