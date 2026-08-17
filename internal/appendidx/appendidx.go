package appendidx
import ("os"; "path/filepath")
func Rebuild(dir string, entries []string) error {
	p := filepath.Join(dir, "idx")
	var buf []byte
	for _, e := range entries { buf = append(buf, e...); buf = append(buf, '\n') }
	if err := os.WriteFile(p, buf, 0644); err != nil { return err }
	return os.Truncate(p, int64(len(buf)))
}
