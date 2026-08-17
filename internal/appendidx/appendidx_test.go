package appendidx_test
import ("os"; "path/filepath"; "testing"; "github.com/LYH2263/go-append-idx/internal/appendidx")
func TestRebuildKeepsTail(t *testing.T) {
	dir := t.TempDir()
	if err := appendidx.Rebuild(dir, []string{"a", "b", "c"}); err != nil { t.Fatal(err) }
	b, _ := os.ReadFile(filepath.Join(dir, "idx"))
	if len(b) < 5 { t.Fatalf("truncated: %q", b) }
}
