package themes

import "testing"

// Semua tema bawaan harus lolos validasi registry yang sama dengan panel admin.
func TestDefaultsValid(t *testing.T) {
	seen := map[string]bool{}
	for _, th := range Defaults {
		th := th
		if err := th.Validate(KnownLayouts); err != nil {
			t.Errorf("%s: %v", th.Slug, err)
		}
		if seen[th.Slug] {
			t.Errorf("slug ganda %s", th.Slug)
		}
		seen[th.Slug] = true
	}
	for _, s := range []string{"botanikal", "mewah", "kawung-emas"} {
		if !seen[s] {
			t.Errorf("tema klasik %s belum terdaftar", s)
		}
	}
}
