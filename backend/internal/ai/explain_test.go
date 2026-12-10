package ai

import (
	"strings"
	"testing"
	"time"

	"crontab-analyzer/backend/internal/crontab"
)

func TestBuildPromptRedactsSecrets(t *testing.T) {
	src := `DB_PASSWORD=hunter2
# nightly dump
0 2 * * * /usr/bin/mysqldump -u root -pS3cret shop > /backups/shop.sql`
	r := crontab.Analyze(src, crontab.Options{Now: time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)})
	prompt := buildPrompt(r)

	for _, secret := range []string{"hunter2", "S3cret"} {
		if strings.Contains(prompt, secret) {
			t.Errorf("prompt leaks %q:\n%s", secret, prompt)
		}
	}
	for _, want := range []string{"[job-3]", "nightly dump", "mysqldump", "<crontab_jobs>"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("prompt missing %q:\n%s", want, prompt)
		}
	}
}

func TestNilExplainerIsDisabled(t *testing.T) {
	var e *Explainer
	if _, _, err := e.Explain(t.Context(), &crontab.Report{}); err != ErrDisabled {
		t.Errorf("err = %v, want ErrDisabled", err)
	}
}
