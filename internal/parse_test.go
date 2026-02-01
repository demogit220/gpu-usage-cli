package internal

import "testing"

func TestParseNvidiaSMIOutput_Multiple(t *testing.T) {
	sample := "12, 1024\n0, 512\n"
	stats, err := ParseNvidiaSMIOutput(sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(stats) != 2 {
		t.Fatalf("expected 2 stats, got %d", len(stats))
	}
	if stats[0].Util != 12 || stats[0].MemMB != 1024 {
		t.Fatalf("unexpected first stat: %+v", stats[0])
	}
	if stats[1].Util != 0 || stats[1].MemMB != 512 {
		t.Fatalf("unexpected second stat: %+v", stats[1])
	}
}

func TestParseNvidiaSMIOutput_Malformed(t *testing.T) {
	sample := "12\n"
	_, err := ParseNvidiaSMIOutput(sample)
	if err == nil {
		t.Fatalf("expected error for malformed input")
	}
}
